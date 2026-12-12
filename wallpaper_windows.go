package main

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/windows/registry"
)

// The menu bar, dock and Programos sit over the desktop, so a blurred copy of
// the wallpaper behind them looks like real frosted glass.

var (
	wallMu   sync.Mutex
	wallSig  string
	wallBlur []byte
	wallVer  int
)

func checkWallpaper() {
	p := currentWallpaper()
	sig := p
	if st, err := os.Stat(p); err == nil {
		sig += "|" + st.ModTime().String() + "|" + strconv.FormatInt(st.Size(), 10)
	} else {
		sig += "|" + regStr(registry.CURRENT_USER, `Control Panel\Colors`, "Background")
	}
	l := getLayout()
	sig += "|" + strconv.Itoa(int(l.Mon.W())) + "x" + strconv.Itoa(int(l.Mon.H()))
	wallMu.Lock()
	same := sig == wallSig
	wallMu.Unlock()
	if same {
		return
	}
	b := makeBlur(p, l)
	wallMu.Lock()
	wallSig, wallBlur = sig, b
	wallVer++
	v := wallVer
	wallMu.Unlock()
	broadcast("wallpaper", map[string]any{"v": v})
}

func blurredWallpaper() ([]byte, int) {
	wallMu.Lock()
	defer wallMu.Unlock()
	return wallBlur, wallVer
}

func solidBackground() color.NRGBA {
	s := regStr(registry.CURRENT_USER, `Control Panel\Colors`, "Background")
	f := strings.Fields(s)
	if len(f) == 3 {
		r, _ := strconv.Atoi(f[0])
		g, _ := strconv.Atoi(f[1])
		b, _ := strconv.Atoi(f[2])
		return color.NRGBA{uint8(r), uint8(g), uint8(b), 255}
	}
	return color.NRGBA{40, 44, 52, 255}
}

func makeBlur(path string, l layoutInfo) []byte {
	sw, sh := float64(l.Mon.W()), float64(l.Mon.H())
	if sw <= 0 || sh <= 0 {
		sw, sh = 1920, 1080
	}
	tw := 192
	th := int(math.Round(float64(tw) * sh / sw))
	var small *image.NRGBA
	if f, err := os.Open(path); err == nil {
		img, _, err := image.Decode(f)
		f.Close()
		if err == nil {
			// crop to the screen's shape (Windows "Fill")
			b := img.Bounds()
			iw, ih := float64(b.Dx()), float64(b.Dy())
			cw, ch := iw, iw*sh/sw
			if ch > ih {
				ch, cw = ih, ih*sw/sh
			}
			x0 := b.Min.X + int((iw-cw)/2)
			y0 := b.Min.Y + int((ih-ch)/2)
			sub := image.Rect(x0, y0, x0+int(cw), y0+int(ch))
			if si, ok := img.(interface {
				SubImage(r image.Rectangle) image.Image
			}); ok {
				small = shrink(si.SubImage(sub), tw, th)
			}
		}
	}
	if small == nil {
		c := solidBackground()
		small = image.NewNRGBA(image.Rect(0, 0, tw, th))
		for i := 0; i < len(small.Pix); i += 4 {
			small.Pix[i], small.Pix[i+1], small.Pix[i+2], small.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
	for i := 0; i < 3; i++ {
		boxBlur(small, 3)
	}
	saturate(small, 1.35)
	var buf bytes.Buffer
	png.Encode(&buf, small)
	return buf.Bytes()
}

func boxBlur(img *image.NRGBA, r int) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	tmp := make([]float64, w*h*3)
	get := func(x, y, c int) float64 {
		if x < 0 {
			x = 0
		}
		if x >= w {
			x = w - 1
		}
		if y < 0 {
			y = 0
		}
		if y >= h {
			y = h - 1
		}
		return float64(img.Pix[(y*w+x)*4+c])
	}
	n := float64(2*r + 1)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for c := 0; c < 3; c++ {
				s := 0.0
				for k := -r; k <= r; k++ {
					s += get(x+k, y, c)
				}
				tmp[(y*w+x)*3+c] = s / n
			}
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			for c := 0; c < 3; c++ {
				s := 0.0
				for k := -r; k <= r; k++ {
					yy := y + k
					if yy < 0 {
						yy = 0
					}
					if yy >= h {
						yy = h - 1
					}
					s += tmp[(yy*w+x)*3+c]
				}
				img.Pix[(y*w+x)*4+c] = uint8(s/n + 0.5)
			}
		}
	}
}

func saturate(img *image.NRGBA, f float64) {
	for i := 0; i < len(img.Pix); i += 4 {
		r, g, b := float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])
		l := 0.299*r + 0.587*g + 0.114*b
		img.Pix[i] = clamp8(l + (r-l)*f)
		img.Pix[i+1] = clamp8(l + (g-l)*f)
		img.Pix[i+2] = clamp8(l + (b-l)*f)
	}
}

func clamp8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// ---------- Amber's own wallpapers ----------

type blob struct {
	x, y, r float64
	c       [3]float64
	a       float64
}

type wave struct {
	y, amp, freq, phase float64
	c                   [3]float64
	a                   float64
}

type wallDesign struct {
	ID, Name string
	top, bot [3]float64
	blobs    []blob
	waves    []wave
}

func hexc(s string) [3]float64 {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return [3]float64{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
}

var wallDesigns = []wallDesign{
	{ID: "gintaras", Name: "Gintaras", top: hexc("#2b1055"), bot: hexc("#f7a23b"),
		blobs: []blob{{0.15, 0.85, 0.55, hexc("#ffcf6b"), 0.85}, {0.85, 0.25, 0.5, hexc("#c0306a"), 0.7}, {0.55, 0.6, 0.45, hexc("#ff7b39"), 0.6}}},
	{ID: "baltija", Name: "Baltija", top: hexc("#0b2a4a"), bot: hexc("#5fc3d9"),
		blobs: []blob{{0.8, 0.2, 0.6, hexc("#2d6fb3"), 0.6}},
		waves: []wave{{0.55, 0.05, 2.2, 0.3, hexc("#1d5f8f"), 0.55}, {0.68, 0.04, 3.1, 1.4, hexc("#2f86b0"), 0.6}, {0.8, 0.035, 4.0, 2.2, hexc("#57b3c9"), 0.65}, {0.9, 0.03, 5.0, 0.9, hexc("#e6d3a8"), 0.9}}},
	{ID: "siaure", Name: "Šiaurė", top: hexc("#050b1f"), bot: hexc("#102a3a"),
		blobs: []blob{{0.3, 0.35, 0.45, hexc("#2de38c"), 0.55}, {0.7, 0.25, 0.4, hexc("#7a3cff"), 0.5}, {0.5, 0.15, 0.3, hexc("#36d1c4"), 0.4}},
		waves: []wave{{0.82, 0.04, 2.0, 0.5, hexc("#0a1420"), 1}, {0.9, 0.03, 3.5, 1.7, hexc("#05090f"), 1}}},
	{ID: "kopos", Name: "Kopos", top: hexc("#f3d9b1"), bot: hexc("#b5652e"),
		blobs: []blob{{0.75, 0.15, 0.35, hexc("#fff4dc"), 0.7}},
		waves: []wave{{0.5, 0.07, 1.6, 0.2, hexc("#e2a86b"), 0.9}, {0.63, 0.06, 2.3, 1.9, hexc("#cf8a4f"), 0.92}, {0.77, 0.05, 3.0, 0.8, hexc("#b86d39"), 0.95}, {0.9, 0.04, 3.8, 2.6, hexc("#9a5329"), 1}}},
	{ID: "rukas", Name: "Rūkas", top: hexc("#dfe7f2"), bot: hexc("#9fb3cc"),
		blobs: []blob{{0.25, 0.3, 0.5, hexc("#ffffff"), 0.6}, {0.8, 0.7, 0.5, hexc("#b8c6e6"), 0.6}, {0.5, 0.9, 0.4, hexc("#c9d7e8"), 0.5}}},
	{ID: "naktis", Name: "Naktis", top: hexc("#0a0d1a"), bot: hexc("#1b1f3a"),
		blobs: []blob{{0.2, 0.8, 0.6, hexc("#3a2c7a"), 0.5}, {0.85, 0.2, 0.45, hexc("#e8930c"), 0.25}, {0.6, 0.55, 0.35, hexc("#1f4d8a"), 0.4}}},
}

func smoothstep(e0, e1, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-e0)/(e1-e0)))
	return t * t * (3 - 2*t)
}

func renderWall(d wallDesign, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	rnd := rand.New(rand.NewSource(int64(len(d.ID)) * 7919))
	asp := float64(w) / float64(h)
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(w)
			t := smoothstep(0, 1, fy)
			var c [3]float64
			for k := 0; k < 3; k++ {
				c[k] = d.top[k]*(1-t) + d.bot[k]*t
			}
			for _, b := range d.blobs {
				dx, dy := (fx-b.x)*asp, fy-b.y
				dist := math.Sqrt(dx*dx+dy*dy) / b.r
				a := b.a * math.Exp(-dist*dist*2.2)
				for k := 0; k < 3; k++ {
					c[k] = c[k]*(1-a) + b.c[k]*a
				}
			}
			for _, wv := range d.waves {
				edge := wv.y + wv.amp*math.Sin(fx*wv.freq*math.Pi*2+wv.phase) + wv.amp*0.35*math.Sin(fx*wv.freq*5.3+wv.phase*2)
				a := wv.a * smoothstep(edge-0.004, edge+0.004, fy)
				shade := 1 - 0.18*smoothstep(edge, edge+0.12, fy)
				for k := 0; k < 3; k++ {
					c[k] = c[k]*(1-a) + wv.c[k]*shade*a
				}
			}
			n := (rnd.Float64() - 0.5) * 3 // dithering against banding
			i := img.PixOffset(x, y)
			img.Pix[i] = clamp8(c[0] + n)
			img.Pix[i+1] = clamp8(c[1] + n)
			img.Pix[i+2] = clamp8(c[2] + n)
			img.Pix[i+3] = 255
		}
	}
	return img
}

var wallGenMu sync.Mutex

// amberWallpaper returns the file of one of our wallpapers, making it first.
func amberWallpaper(id string) string {
	wallGenMu.Lock()
	defer wallGenMu.Unlock()
	var d *wallDesign
	for i := range wallDesigns {
		if wallDesigns[i].ID == id {
			d = &wallDesigns[i]
		}
	}
	if d == nil {
		return ""
	}
	l := getLayout()
	w, h := int(l.Mon.W()), int(l.Mon.H())
	if w < 800 || h < 600 {
		w, h = 1920, 1080
	}
	dir := filepath.Join(dataDir(), "Wallpapers")
	os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, id+"-"+strconv.Itoa(w)+"x"+strconv.Itoa(h)+".png")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	img := renderWall(*d, w, h)
	var buf bytes.Buffer
	png.Encode(&buf, img)
	if os.WriteFile(p, buf.Bytes(), 0o644) != nil {
		return ""
	}
	return p
}

// wallPreview is a small PNG of one of our wallpapers for the settings grid.
var (
	prevMu    sync.Mutex
	prevCache = map[string][]byte{}
)

func wallPreview(id string) []byte {
	prevMu.Lock()
	defer prevMu.Unlock()
	if b, ok := prevCache[id]; ok {
		return b
	}
	for _, d := range wallDesigns {
		if d.ID == id {
			img := renderWall(d, 320, 200)
			var buf bytes.Buffer
			png.Encode(&buf, img)
			prevCache[id] = buf.Bytes()
			return buf.Bytes()
		}
	}
	return nil
}

// systemWallpapers lists the pictures Windows ships with.
func systemWallpapers() []string {
	var out []string
	root := filepath.Join(os.Getenv("WINDIR"), "Web")
	for _, sub := range []string{"Wallpaper", "4K\\Wallpaper\\Windows"} {
		filepath.WalkDir(filepath.Join(root, sub), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if !d.IsDir() && (ext == ".jpg" || ext == ".png" || ext == ".jpeg") {
				if sub != "Wallpaper" && !strings.Contains(strings.ToLower(p), "3840x2160") {
					return nil
				}
				out = append(out, p)
			}
			if len(out) > 60 {
				return filepath.SkipAll
			}
			return nil
		})
	}
	return out
}

var _ = time.Second
