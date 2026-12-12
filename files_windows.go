package main

import (
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type Place struct {
	Name  string  `json:"name"`
	Path  string  `json:"path"`
	Kind  string  `json:"kind"` // icon hint: desktop, docs, downloads, pictures, music, videos, home, drive, usb, cloud, net
	Free  float64 `json:"free,omitempty"`
	Total float64 `json:"total,omitempty"`
}

func knownFolder(id *windows.KNOWNFOLDERID) string {
	p, err := windows.KnownFolderPath(id, 0)
	if err != nil {
		return ""
	}
	return p
}

func favorites() []Place {
	var out []Place
	add := func(name, kind string, id *windows.KNOWNFOLDERID) {
		if p := knownFolder(id); p != "" {
			out = append(out, Place{Name: name, Path: p, Kind: kind})
		}
	}
	add("Darbalaukis", "desktop", windows.FOLDERID_Desktop)
	add("Atsisiuntimai", "downloads", windows.FOLDERID_Downloads)
	add("Dokumentai", "docs", windows.FOLDERID_Documents)
	add("Paveikslėliai", "pictures", windows.FOLDERID_Pictures)
	add("Muzika", "music", windows.FOLDERID_Music)
	add("Vaizdo įrašai", "videos", windows.FOLDERID_Videos)
	add(os.Getenv("USERNAME"), "home", windows.FOLDERID_Profile)
	if od := os.Getenv("OneDrive"); od != "" {
		if st, err := os.Stat(od); err == nil && st.IsDir() {
			out = append(out, Place{Name: "OneDrive", Path: od, Kind: "cloud"})
		}
	}
	return out
}

func drives() []Place {
	mask, _, _ := pGetLogicalDrives.Call()
	var out []Place
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		t, _, _ := pGetDriveTypeW.Call(u16p(root))
		if t <= 1 || t == 5 { // unknown / no root / CD drive (often empty)
			continue
		}
		label := make([]uint16, 261)
		pGetVolumeInformationW.Call(u16p(root), uintptr(unsafe.Pointer(&label[0])), 261, 0, 0, 0, 0, 0)
		name := syscall.UTF16ToString(label)
		kind := "drive"
		switch t {
		case 2:
			kind = "usb"
			if name == "" {
				name = "USB diskas"
			}
		case 4:
			kind = "net"
		}
		if name == "" {
			name = "Vietinis diskas"
		}
		var free, total, tfree uint64
		pGetDiskFreeSpaceExW.Call(u16p(root), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&tfree)))
		out = append(out, Place{Name: name + " (" + root[:2] + ")", Path: root, Kind: kind,
			Free: float64(free) / 1e9, Total: float64(total) / 1e9})
	}
	return out
}

type FileItem struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Dir    bool    `json:"dir"`
	Size   int64   `json:"size"`
	Mtime  int64   `json:"mtime"`
	Ext    string  `json:"ext"`
	Hidden bool    `json:"hidden,omitempty"`
	Kind   string  `json:"kind"`
	Icon   string  `json:"icon"`
	Thumb  bool    `json:"thumb,omitempty"`
	Link   bool    `json:"link,omitempty"`
	Free   float64 `json:"free,omitempty"`
	Total  float64 `json:"total,omitempty"`
}

var thumbExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".bmp": true}

func fileIconKey(path, ext string, dir bool) string {
	if dir {
		if len(path) == 3 && path[1] == ':' {
			return iconURL("file", path)
		}
		return iconURL("dir", "1")
	}
	if isPerFileIcon(path) {
		return iconURL("file", path)
	}
	if ext == "" {
		ext = ".file"
	}
	return iconURL("ext", strings.ToLower(ext))
}

var (
	typeMu    sync.Mutex
	typeNames = map[string]string{}
)

func typeName(ext string, dir bool) string {
	if dir {
		return "Aplankas"
	}
	ext = strings.ToLower(ext)
	typeMu.Lock()
	if t, ok := typeNames[ext]; ok {
		typeMu.Unlock()
		return t
	}
	typeMu.Unlock()
	var sfi shFileInfo
	t := ""
	com(func() {
		if r, _, _ := pSHGetFileInfoW.Call(u16p("x"+ext), 0x80, uintptr(unsafe.Pointer(&sfi)), unsafe.Sizeof(sfi), 0x400|0x10); r != 0 {
			t = syscall.UTF16ToString(sfi.TypeName[:])
		}
	})
	if t == "" {
		t = strings.ToUpper(strings.TrimPrefix(ext, ".")) + " failas"
	}
	typeMu.Lock()
	typeNames[ext] = t
	typeMu.Unlock()
	return t
}

func listDir(path string, showHidden bool) ([]FileItem, error) {
	if path == "" || path == "computer" {
		var out []FileItem
		for _, d := range drives() {
			out = append(out, FileItem{Name: d.Name, Path: d.Path, Dir: true, Kind: "Diskas", Icon: iconURL("file", d.Path), Free: d.Free, Total: d.Total})
		}
		return out, nil
	}
	ents, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]FileItem, 0, len(ents))
	for _, e := range ents {
		info, err := e.Info()
		if err != nil {
			continue
		}
		name := e.Name()
		full := filepath.Join(path, name)
		attrs := uint32(0)
		if d, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
			attrs = d.FileAttributes
		}
		hidden := attrs&2 != 0 || attrs&4 != 0 || strings.HasPrefix(name, "$") || strings.HasPrefix(name, ".") || strings.EqualFold(name, "desktop.ini") || strings.EqualFold(name, "thumbs.db")
		if hidden && !showHidden {
			continue
		}
		dir := info.IsDir()
		ext := ""
		if !dir {
			ext = strings.ToLower(filepath.Ext(name))
		}
		it := FileItem{Name: name, Path: full, Dir: dir, Size: info.Size(), Mtime: info.ModTime().UnixMilli(), Ext: ext, Hidden: hidden}
		if dir {
			it.Size = 0
		}
		if ext == ".lnk" || ext == ".url" {
			it.Link = true
			it.Name = strings.TrimSuffix(name, filepath.Ext(name))
		}
		it.Kind = typeName(ext, dir)
		it.Icon = fileIconKey(full, ext, dir)
		it.Thumb = thumbExts[ext]
		out = append(out, it)
	}
	return out, nil
}

func validName(n string) bool {
	if n == "" || n == "." || n == ".." || len(n) > 240 {
		return false
	}
	return !strings.ContainsAny(n, `\/:*?"<>|`)
}

func renamePath(path, name string) (string, error) {
	if !validName(name) {
		return "", errors.New("netinkamas pavadinimas")
	}
	nw := filepath.Join(filepath.Dir(path), name)
	if _, err := os.Stat(nw); err == nil && !strings.EqualFold(nw, path) {
		return "", errors.New("toks pavadinimas jau yra")
	}
	return nw, os.Rename(path, nw)
}

func uniqueName(dir, base, ext string) string {
	p := filepath.Join(dir, base+ext)
	for i := 2; i < 1000; i++ {
		if _, err := os.Stat(p); err != nil {
			return p
		}
		p = filepath.Join(dir, base+" "+itoa(i)+ext)
	}
	return p
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func makeFolder(dir string) (string, error) {
	p := uniqueName(dir, "Naujas aplankas", "")
	return p, os.Mkdir(p, 0o755)
}

func makeTextFile(dir string) (string, error) {
	p := uniqueName(dir, "Naujas tekstinis dokumentas", ".txt")
	return p, os.WriteFile(p, nil, 0o644)
}

// fileOp runs a Windows file operation (with its usual progress and conflict
// dialogs). op: 1 move, 2 copy, 3 delete (to the recycle bin).
func fileOp(op uint32, from []string, to string) error {
	if len(from) == 0 {
		return nil
	}
	var b []uint16
	for _, f := range from {
		b = append(b, syscall.StringToUTF16(f)...) // includes the NUL
	}
	b = append(b, 0)
	var tp *uint16
	if to != "" {
		t := append(syscall.StringToUTF16(to), 0)
		tp = &t[0]
	}
	type shfileop struct {
		Hwnd    uintptr
		Func    uint32
		From    *uint16
		To      *uint16
		Flags   uint16
		Aborted int32
		Maps    uintptr
		Title   *uint16
	}
	flags := uint16(0x40) // FOF_ALLOWUNDO
	switch op {
	case 3:
		flags |= 0x10 // FOF_NOCONFIRMATION
	case 2:
		// copying into the same folder makes "name - Copy"
		if len(from) > 0 && strings.EqualFold(filepath.Dir(from[0]), filepath.Clean(to)) {
			flags |= 0x8 // FOF_RENAMEONCOLLISION
		}
	}
	s := shfileop{Func: op, From: &b[0], To: tp, Flags: flags}
	errc := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		coInitSTA()
		r, _, _ := pSHFileOperationW.Call(uintptr(unsafe.Pointer(&s)))
		if r != 0 {
			errc <- errors.New("operacija nepavyko")
			return
		}
		errc <- nil
	}()
	return <-errc
}

func revealInExplorer(p string) {
	hiddenCmd("explorer.exe", "/select,"+p).Start()
}

func openWith(p string) {
	hiddenCmd("rundll32.exe", "shell32.dll,OpenAs_RunDLL "+p).Start()
}

// searchDir walks a folder looking for names that contain q.
func searchDir(root, q string, limit int) []FileItem {
	q = strings.ToLower(q)
	var out []FileItem
	deadline := time.Now().Add(4 * time.Second)
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if len(out) >= limit || time.Now().After(deadline) || depth > 8 {
			return
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		var subs []string
		for _, e := range ents {
			n := e.Name()
			if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") || n == "node_modules" || n == "AppData" {
				continue
			}
			full := filepath.Join(dir, n)
			if strings.Contains(strings.ToLower(n), q) {
				info, err := e.Info()
				if err == nil {
					ext := ""
					if !e.IsDir() {
						ext = strings.ToLower(filepath.Ext(n))
					}
					out = append(out, FileItem{Name: n, Path: full, Dir: e.IsDir(), Size: info.Size(), Mtime: info.ModTime().UnixMilli(),
						Ext: ext, Kind: typeName(ext, e.IsDir()), Icon: fileIconKey(full, ext, e.IsDir()), Thumb: thumbExts[ext]})
					if len(out) >= limit {
						return
					}
				}
			}
			if e.IsDir() && e.Type()&os.ModeSymlink == 0 {
				subs = append(subs, full)
			}
		}
		for _, s := range subs {
			walk(s, depth+1)
		}
	}
	walk(root, 0)
	return out
}

// ---------- thumbnails ----------

var (
	thumbMu   sync.Mutex
	thumbMem  = map[string][]byte{}
	thumbKeys []string
	thumbSem  = make(chan struct{}, 3)
)

func thumbnail(path string, size int) []byte {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() || st.Size() > 80<<20 {
		return nil
	}
	key := path + "|" + st.ModTime().String() + "|" + itoa(size)
	thumbMu.Lock()
	if b, ok := thumbMem[key]; ok {
		thumbMu.Unlock()
		return b
	}
	thumbMu.Unlock()
	thumbSem <- struct{}{}
	defer func() { <-thumbSem }()
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(io.LimitReader(f, 80<<20))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return nil
	}
	tw, th := size, size*h/w
	if h > w {
		th, tw = size, size*w/h
	}
	if tw < 1 {
		tw = 1
	}
	if th < 1 {
		th = 1
	}
	dst := shrink(img, tw, th)
	var buf bytesBuffer
	jpeg.Encode(&buf, flatten(dst), &jpeg.Options{Quality: 82})
	out := buf.b
	thumbMu.Lock()
	thumbMem[key] = out
	thumbKeys = append(thumbKeys, key)
	if len(thumbKeys) > 600 {
		delete(thumbMem, thumbKeys[0])
		thumbKeys = thumbKeys[1:]
	}
	thumbMu.Unlock()
	return out
}

type bytesBuffer struct{ b []byte }

func (w *bytesBuffer) Write(p []byte) (int, error) { w.b = append(w.b, p...); return len(p), nil }

// shrink is a fast area-average downscale (samples up to 4x4 points per
// output pixel, so huge photos stay quick and need no full copy).
func shrink(src image.Image, tw, th int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		y0, y1 := y*sh/th, (y+1)*sh/th
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < tw; x++ {
			x0, x1 := x*sw/tw, (x+1)*sw/tw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			stepX, stepY := (x1-x0+3)/4, (y1-y0+3)/4
			if stepX < 1 {
				stepX = 1
			}
			if stepY < 1 {
				stepY = 1
			}
			var r, g, b, a, n uint32
			for yy := y0; yy < y1; yy += stepY {
				for xx := x0; xx < x1; xx += stepX {
					c := color.NRGBAModel.Convert(src.At(sb.Min.X+xx, sb.Min.Y+yy)).(color.NRGBA)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
					a += uint32(c.A)
					n++
				}
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = uint8(r/n), uint8(g/n), uint8(b/n), uint8(a/n)
		}
	}
	return dst
}

// flatten puts transparent images on white for JPEG.
func flatten(img *image.NRGBA) *image.RGBA {
	out := image.NewRGBA(img.Bounds())
	for i := 0; i < len(img.Pix); i += 4 {
		a := int(img.Pix[i+3])
		for c := 0; c < 3; c++ {
			out.Pix[i+c] = uint8((int(img.Pix[i+c])*a + 255*(255-a)) / 255)
		}
		out.Pix[i+3] = 255
	}
	return out
}

// ---------- file index for Paieška ----------

type indexEntry struct {
	lower string
	path  string
	dir   bool
}

var (
	idxMu    sync.RWMutex
	fileIdx  []indexEntry
	idxBuilt time.Time
)

func indexLoop() {
	for {
		buildIndex()
		time.Sleep(10 * time.Minute)
	}
}

func buildIndex() {
	var roots []string
	for _, p := range favorites() {
		if p.Kind != "home" {
			roots = append(roots, p.Path)
		}
	}
	seen := map[string]bool{}
	var out []indexEntry
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if len(out) > 120000 || depth > 7 {
			return
		}
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			n := e.Name()
			if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") || n == "node_modules" || n == "__pycache__" ||
				strings.EqualFold(n, "desktop.ini") || strings.EqualFold(n, "thumbs.db") {
				continue
			}
			full := filepath.Join(dir, n)
			out = append(out, indexEntry{lower: strings.ToLower(n), path: full, dir: e.IsDir()})
			if e.IsDir() && e.Type()&os.ModeSymlink == 0 {
				walk(full, depth+1)
			}
		}
	}
	for _, r := range roots {
		k := strings.ToLower(r)
		if seen[k] {
			continue
		}
		seen[k] = true
		walk(r, 0)
	}
	idxMu.Lock()
	fileIdx = out
	idxBuilt = time.Now()
	idxMu.Unlock()
}

func searchIndex(q string, limit int) []FileItem {
	q = strings.ToLower(strings.TrimSpace(q))
	if len(q) < 2 {
		return nil
	}
	type hit struct {
		e     indexEntry
		score int
	}
	var hits []hit
	idxMu.RLock()
	for _, e := range fileIdx {
		i := strings.Index(e.lower, q)
		if i < 0 {
			continue
		}
		s := 100 - len(e.lower)/4
		if i == 0 {
			s += 60
		} else if c := e.lower[i-1]; c == ' ' || c == '_' || c == '-' || c == '.' {
			s += 30
		}
		if e.dir {
			s += 5
		}
		hits = append(hits, hit{e, s})
	}
	idxMu.RUnlock()
	sort.Slice(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]FileItem, 0, len(hits))
	for _, h := range hits {
		name := filepath.Base(h.e.path)
		ext := ""
		if !h.e.dir {
			ext = strings.ToLower(filepath.Ext(name))
		}
		out = append(out, FileItem{Name: name, Path: h.e.path, Dir: h.e.dir, Ext: ext, Icon: fileIconKey(h.e.path, ext, h.e.dir), Thumb: thumbExts[ext]})
	}
	return out
}
