package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---------- COM worker ----------
// Shell and COM calls need an initialised STA thread; they all run here.

var comq = make(chan func(), 64)

func startComWorker() {
	go func() {
		runtime.LockOSThread()
		coInitSTA()
		for f := range comq {
			func() {
				defer func() { recover() }()
				f()
			}()
		}
	}()
}

// com runs f on the COM thread and waits.
func com(f func()) {
	done := make(chan struct{})
	comq <- func() { defer close(done); f() }
	<-done
}

// ---------- app catalog ----------

type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	exe  string // lower-case resolved exe path (desktop apps), if known
	pkg  string // UWP package name (before the publisher hash)
}

var (
	catMu   sync.RWMutex
	catalog []App
	catByID = map[string]*App{}
)

var builtinApps = []App{
	{ID: "amber:finder", Name: "Failai"},
	{ID: "amber:launchpad", Name: "Programos"},
	{ID: "amber:settings", Name: "Nustatymai"},
	{ID: "amber:search", Name: "Paieška"},
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// hiddenCmdVisible starts a program with a normal window.
func hiddenCmdVisible(name string, args ...string) error {
	return exec.Command(name, args...).Start()
}

func powershell(script string) ([]byte, error) {
	return hiddenCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
		"[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;"+script).Output()
}

func loadCatalog() {
	cache := filepath.Join(dataDir(), "apps.json")
	if b, err := os.ReadFile(cache); err == nil {
		var apps []App
		if json.Unmarshal(b, &apps) == nil && len(apps) > 0 {
			setCatalog(apps)
		}
	}
	refreshCatalog()
}

func refreshCatalog() {
	out, err := powershell("Get-StartApps | Select-Object Name,AppID | ConvertTo-Json -Compress")
	if err != nil {
		return
	}
	out = bytes.TrimPrefix(bytes.TrimSpace(out), []byte("\xef\xbb\xbf"))
	var raw []struct {
		Name  string `json:"Name"`
		AppID string `json:"AppID"`
	}
	if json.Unmarshal(out, &raw) != nil {
		var one struct{ Name, AppID string }
		if json.Unmarshal(out, &one) != nil {
			return
		}
		raw = append(raw, struct {
			Name  string `json:"Name"`
			AppID string `json:"AppID"`
		}{one.Name, one.AppID})
	}
	var apps []App
	seen := map[string]bool{}
	for _, r := range raw {
		if r.AppID == "" || r.Name == "" || seen[r.AppID] {
			continue
		}
		low := strings.ToLower(r.AppID)
		ln := strings.ToLower(r.Name)
		if strings.HasPrefix(low, "http") || strings.HasSuffix(low, ".url") || strings.HasSuffix(low, ".chm") ||
			strings.HasSuffix(low, ".txt") || strings.HasSuffix(low, ".pdf") || strings.HasSuffix(low, ".html") ||
			strings.Contains(ln, "uninstall") || strings.Contains(ln, "pašalin") || strings.Contains(ln, "readme") {
			continue
		}
		seen[r.AppID] = true
		apps = append(apps, App{ID: r.AppID, Name: r.Name})
	}
	if len(apps) == 0 {
		return
	}
	setCatalog(apps)
	b, _ := json.Marshal(apps)
	os.WriteFile(filepath.Join(dataDir(), "apps.json"), b, 0o644)
	broadcast("apps", nil)
}

func setCatalog(apps []App) {
	for i := range apps {
		resolveApp(&apps[i])
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	catMu.Lock()
	catalog = apps
	catByID = map[string]*App{}
	for i := range catalog {
		catByID[catalog[i].ID] = &catalog[i]
	}
	for i := range builtinApps {
		catByID[builtinApps[i].ID] = &builtinApps[i]
	}
	catMu.Unlock()
	matchCache = sync.Map{}
}

func resolveApp(a *App) {
	id := a.ID
	if i := strings.Index(id, "!"); i > 0 && !strings.Contains(id, `\`) {
		fam := id[:i]
		if j := strings.LastIndex(fam, "_"); j > 0 {
			a.pkg = strings.ToLower(fam[:j])
		}
		return
	}
	if strings.HasPrefix(id, "{") {
		if end := strings.Index(id, "}"); end > 0 {
			if g, err := windows.GUIDFromString(id[:end+1]); err == nil {
				kf := windows.KNOWNFOLDERID(g)
				if base, err := windows.KnownFolderPath(&kf, 0); err == nil {
					a.exe = strings.ToLower(filepath.Join(base, id[end+1:]))
				}
			}
		}
		return
	}
	if len(id) > 2 && id[1] == ':' {
		a.exe = strings.ToLower(id)
	}
}

func appByID(id string) (App, bool) {
	catMu.RLock()
	defer catMu.RUnlock()
	if a := catByID[id]; a != nil {
		return *a, true
	}
	return App{}, false
}

func allApps() []App {
	catMu.RLock()
	defer catMu.RUnlock()
	return append([]App(nil), catalog...)
}

func launchApp(id string) bool {
	switch id {
	case "amber:finder":
		ui(func() { openAppWindow("finder", "") })
		return true
	case "amber:settings":
		ui(func() { openAppWindow("settings", "") })
		return true
	case "amber:launchpad":
		ui(func() {
			lp := winByName["launchpad"]
			showLaunchpad(lp == nil || !lp.visible)
		})
		return true
	case "amber:search":
		ui(toggleSpotlight)
		return true
	case "amber:trash":
		shellOpen("shell:RecycleBinFolder", "")
		return true
	}
	allowFg()
	if shellOpen("shell:AppsFolder\\"+id, "") {
		return true
	}
	return hiddenCmd("explorer.exe", "shell:AppsFolder\\"+id).Start() == nil
}

// allowFg lets apps we start come to the front.
func allowFg() { pAllowSetForegroundWindow.Call(^uintptr(0)) }

// ---------- windows ----------

type Win struct {
	H     uintptr `json:"h,string"`
	Title string  `json:"title"`
	Min   bool    `json:"min"`
	exe   string
	aumid string
}

func isAltTabWindow(h uintptr) bool {
	if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
		return false
	}
	ex, _, _ := pGetWindowLongPtrW.Call(h, ^uintptr(19)) // GWL_EXSTYLE (-20)
	owner, _, _ := pGetWindow.Call(h, gwOwner)
	if ex&wsExToolWindow != 0 && ex&wsExAppWindow == 0 {
		return false
	}
	if owner != 0 && ex&wsExAppWindow == 0 {
		return false
	}
	var cloaked uint32
	pDwmGetWindowAttribute.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
	if cloaked != 0 {
		return false
	}
	if windowText(h) == "" {
		return false
	}
	switch className(h) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "Windows.UI.Core.CoreWindow":
		return false
	}
	return true
}

func pidExe(pid uint32) string {
	hp, err := windows.OpenProcess(0x1000, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(hp)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	r, _, _ := pQueryFullProcessImageNameW.Call(uintptr(hp), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func windowPID(h uintptr) uint32 {
	var pid uint32
	pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// windowExe returns the program behind a window; for Store apps it looks
// inside the ApplicationFrameHost frame.
func windowExe(h uintptr) string {
	exe := pidExe(windowPID(h))
	if strings.EqualFold(filepath.Base(exe), "ApplicationFrameHost.exe") {
		for _, c := range enumChildren(h) {
			if className(c) == "Windows.UI.Core.CoreWindow" {
				if pid := windowPID(c); pid != 0 {
					if e := pidExe(pid); e != "" {
						return e
					}
				}
			}
		}
	}
	return exe
}

var (
	iidPropertyStore = GUID{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	pkeyAUMID        = struct {
		G   GUID
		Pid uint32
	}{GUID{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}, 5}
)

// windowAUMID reads the window's AppUserModelID (COM thread only).
func windowAUMID(h uintptr) string {
	if pSHGetPropertyStoreForWindow.Find() != nil {
		return ""
	}
	var ps uintptr
	if r, _, _ := pSHGetPropertyStoreForWindow.Call(h, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&ps))); r != 0 || ps == 0 {
		return ""
	}
	defer comRelease(ps)
	var pv [24]byte
	if comCall(ps, 5, uintptr(unsafe.Pointer(&pkeyAUMID)), uintptr(unsafe.Pointer(&pv))) != 0 {
		return ""
	}
	defer pPropVariantClr.Call(uintptr(unsafe.Pointer(&pv)))
	if *(*uint16)(unsafe.Pointer(&pv[0])) != 31 { // VT_LPWSTR
		return ""
	}
	return readWString(*(*uintptr)(unsafe.Pointer(&pv[8])))
}

// Window enumeration uses one callback for the whole program: Windows
// callbacks made with syscall.NewCallback are never freed.
var (
	enumMu  sync.Mutex
	enumOut []uintptr
	enumCb  = syscall.NewCallback(func(h, _ uintptr) uintptr {
		enumOut = append(enumOut, h)
		return 1
	})
)

func enumTop() []uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = nil
	pEnumWindows.Call(enumCb, 0)
	return enumOut
}

func enumChildren(h uintptr) []uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = nil
	pEnumChildWindows.Call(h, enumCb, 0)
	return enumOut
}

// listWindows returns the app windows (like Alt+Tab), front-most first.
func listWindows() []Win {
	var out []Win
	for _, h := range enumTop() {
		if isOurs(h) || !isAltTabWindow(h) {
			continue
		}
		mi, _, _ := pIsIconic.Call(h)
		w := Win{H: h, Title: windowText(h), Min: mi != 0, exe: windowExe(h)}
		out = append(out, w)
	}
	com(func() {
		for i := range out {
			out[i].aumid = windowAUMID(out[i].H)
		}
	})
	return out
}

var matchCache sync.Map

func normName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// appForWindow guesses which catalog app a window belongs to.
func appForWindow(w Win) string {
	key := strings.ToLower(w.exe) + "|" + w.aumid
	if v, ok := matchCache.Load(key); ok {
		return v.(string)
	}
	id := matchApp(w)
	matchCache.Store(key, id)
	return id
}

func matchApp(w Win) string {
	catMu.RLock()
	defer catMu.RUnlock()
	exe := strings.ToLower(w.exe)
	if w.aumid != "" {
		for _, a := range catalog {
			if strings.EqualFold(a.ID, w.aumid) {
				return a.ID
			}
		}
	}
	if exe == "" {
		return ""
	}
	for _, a := range catalog {
		if a.exe != "" && a.exe == exe {
			return a.ID
		}
	}
	if strings.Contains(exe, `\windowsapps\`) {
		for _, a := range catalog {
			if a.pkg != "" && strings.Contains(exe, `\windowsapps\`+a.pkg+"_") {
				return a.ID
			}
		}
	}
	desc := normName(fileDescription(w.exe))
	base := normName(strings.TrimSuffix(filepath.Base(exe), ".exe"))
	cands := []string{}
	for _, a := range catalog {
		n := normName(a.Name)
		if n == "" {
			continue
		}
		if desc != "" && n == desc {
			return a.ID
		}
		if len(base) >= 4 && (n == base || strings.Contains(n, base)) {
			cands = append(cands, a.ID)
		}
	}
	if len(cands) == 1 {
		return cands[0]
	}
	return ""
}

var (
	descMu    sync.Mutex
	descCache = map[string]string{}
)

// fileDescription reads FileDescription from an exe's version info.
func fileDescription(path string) string {
	if path == "" {
		return ""
	}
	descMu.Lock()
	if d, ok := descCache[path]; ok {
		descMu.Unlock()
		return d
	}
	descMu.Unlock()
	d := readVersionString(path, "FileDescription")
	if d == "" {
		d = readVersionString(path, "ProductName")
	}
	descMu.Lock()
	descCache[path] = d
	descMu.Unlock()
	return d
}

func readVersionString(path, field string) string {
	n, _, _ := pGetFileVersionInfoSizeW.Call(u16p(path), 0)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	if r, _, _ := pGetFileVersionInfoW.Call(u16p(path), 0, n, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return ""
	}
	var p uintptr
	var l uint32
	langs := []string{}
	if r, _, _ := pVerQueryValueW.Call(uintptr(unsafe.Pointer(&buf[0])), u16p(`\VarFileInfo\Translation`), uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&l))); r != 0 && l >= 4 {
		lang := *(*uint16)(unsafe.Pointer(p))
		cp := *(*uint16)(unsafe.Pointer(p + 2))
		langs = append(langs, hex4(lang)+hex4(cp))
	}
	langs = append(langs, "040904b0", "040904e4", "000004b0")
	for _, lc := range langs {
		if r, _, _ := pVerQueryValueW.Call(uintptr(unsafe.Pointer(&buf[0])), u16p(`\StringFileInfo\`+lc+`\`+field), uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&l))); r != 0 && l > 0 {
			s := strings.TrimSpace(readWString(p))
			if s != "" {
				return s
			}
		}
	}
	return ""
}

func hex4(v uint16) string {
	const d = "0123456789abcdef"
	return string([]byte{d[v>>12&15], d[v>>8&15], d[v>>4&15], d[v&15]})
}

func appDisplayName(exe, title string) string {
	if exe != "" {
		if id := appForWindow(Win{exe: exe}); id != "" {
			if a, ok := appByID(id); ok {
				return a.Name
			}
		}
		if d := fileDescription(exe); d != "" {
			return d
		}
		b := strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		if b != "" {
			return strings.ToUpper(b[:1]) + b[1:]
		}
	}
	return title
}

// ---------- dock model ----------

type DockItem struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Icon    string `json:"icon"`
	Pinned  bool   `json:"pinned"`
	Running bool   `json:"running"`
	Wins    []Win  `json:"wins"`
	Exe     string `json:"exe,omitempty"`
}

var (
	winMu   sync.Mutex
	winSnap []Win
	winSig  string
)

func windowsChanged() {
	ws := listWindows()
	var b strings.Builder
	for _, w := range ws {
		b.WriteString(w.Title)
		if w.Min {
			b.WriteString("~")
		}
		b.WriteString(strings.ToLower(w.exe))
		b.WriteByte('|')
	}
	sig := b.String()
	winMu.Lock()
	changed := sig != winSig
	winSig, winSnap = sig, ws
	winMu.Unlock()
	if changed {
		broadcast("windows", nil)
	}
}

func snapshotWindows() []Win {
	winMu.Lock()
	defer winMu.Unlock()
	return append([]Win(nil), winSnap...)
}

func dockItems() []DockItem {
	c := getConfig()
	ws := snapshotWindows()
	byApp := map[string][]Win{}
	var order []string
	finder := []Win{}
	for _, w := range ws {
		id := appForWindow(w)
		if id == "" {
			id = "exe:" + strings.ToLower(w.exe)
			if w.exe == "" {
				id = "win:" + w.Title
			}
		}
		if _, ok := byApp[id]; !ok {
			order = append(order, id)
		}
		byApp[id] = append(byApp[id], w)
	}
	finder = append(finder, ourAppWindows("finder")...)

	var items []DockItem
	used := map[string]bool{}
	for _, id := range c.Pinned {
		a, ok := appByID(id)
		if !ok {
			continue
		}
		it := DockItem{ID: id, Name: a.Name, Pinned: true, Icon: iconURL("app", id)}
		switch id {
		case "amber:finder":
			it.Wins, it.Running = finder, len(finder) > 0
		case "amber:settings":
			it.Wins = ourAppWindows("settings")
			it.Running = len(it.Wins) > 0
		default:
			it.Wins = byApp[id]
			it.Running = len(it.Wins) > 0
		}
		used[id] = true
		items = append(items, it)
	}
	if !used["amber:settings"] {
		if sw := ourAppWindows("settings"); len(sw) > 0 {
			a, _ := appByID("amber:settings")
			items = append(items, DockItem{ID: a.ID, Name: a.Name, Icon: iconURL("app", a.ID), Running: true, Wins: sw})
		}
	}
	if c.DockRecents {
		for _, id := range order {
			if used[id] {
				continue
			}
			w := byApp[id]
			it := DockItem{ID: id, Running: true, Wins: w}
			if a, ok := appByID(id); ok {
				it.Name = a.Name
				it.Icon = iconURL("app", id)
			} else {
				it.Exe = w[0].exe
				it.Name = appDisplayName(w[0].exe, w[0].Title)
				if w[0].exe != "" {
					it.Icon = iconURL("file", w[0].exe)
				}
			}
			items = append(items, it)
		}
	}
	return items
}

var ourWins sync.Map // page → []Win, updated on the UI thread

func ourAppWindows(page string) []Win {
	if v, ok := ourWins.Load(page); ok {
		return v.([]Win)
	}
	return nil
}

// refreshOurWins records our own Failai / Nustatymai windows. UI thread.
func refreshOurWins() {
	m := map[string][]Win{}
	ourAppHwnds.Range(func(k, _ any) bool { ourAppHwnds.Delete(k); return true })
	for _, ww := range wins {
		if ww.kind != kindApp {
			continue
		}
		ourAppHwnds.Store(ww.hwnd, true)
		mi, _, _ := pIsIconic.Call(ww.hwnd)
		m[ww.page] = append(m[ww.page], Win{H: ww.hwnd, Title: windowText(ww.hwnd), Min: mi != 0})
	}
	for _, p := range []string{"finder", "settings"} {
		ourWins.Store(p, m[p])
	}
}

// activateItem is what a click on a dock icon does.
func activateItem(id string) {
	var wl []Win
	switch {
	case id == "amber:finder" || id == "amber:settings":
		page := strings.TrimPrefix(id, "amber:")
		wl = ourAppWindows(page)
		if len(wl) == 0 {
			launchApp(id)
			return
		}
	case strings.HasPrefix(id, "amber:"):
		launchApp(id)
		return
	default:
		for _, it := range dockItems() {
			if it.ID == id {
				wl = it.Wins
			}
		}
		if len(wl) == 0 {
			launchApp(id)
			return
		}
	}
	front := lastApp.Load()
	for _, w := range wl {
		if w.H == front && !w.Min && len(wl) == 1 {
			pShowWindow.Call(w.H, swMinimize)
			return
		}
	}
	// bring every window of the app forward, the most recent last
	ui(func() {
		for i := len(wl) - 1; i >= 0; i-- {
			if wl[i].Min && i != 0 {
				continue
			}
			forceForeground(wl[i].H)
		}
	})
}

func focusWin(h uintptr) {
	ui(func() { forceForeground(h) })
}

func closeWins(ws []Win) {
	for _, w := range ws {
		pPostMessageW.Call(w.H, wmClose, 0, 0)
	}
}

// ---------- icons ----------

type shFileInfo struct {
	Icon        uintptr
	IconIndex   int32
	Attributes  uint32
	DisplayName [260]uint16
	TypeName    [80]uint16
}

var (
	iidImageList = GUID{0x46EB5926, 0x582E, 0x4017, [8]byte{0x9F, 0xDF, 0xE8, 0x99, 0x8D, 0xAA, 0x09, 0x50}}
	iconMu       sync.Mutex
	iconMem      = map[string][]byte{}
)

func iconURL(kind, key string) string {
	return "/api/icon?" + kind + "=" + urlQueryEscape(key)
}

// iconPNG returns a 128 px PNG for "app"/"file"/"ext"/"dir" keys.
func iconPNG(kind, key string) []byte {
	ck := kind + ":" + key
	iconMu.Lock()
	if b, ok := iconMem[ck]; ok {
		iconMu.Unlock()
		return b
	}
	iconMu.Unlock()
	disk := ""
	if kind == "app" || (kind == "file" && isPerFileIcon(key)) {
		h := sha1.Sum([]byte(ck))
		disk = filepath.Join(dataDir(), "icons", hex.EncodeToString(h[:10])+".png")
		if b, err := os.ReadFile(disk); err == nil && len(b) > 0 {
			iconPut(ck, b)
			return b
		}
	}
	var b []byte
	com(func() { b = extractIcon(kind, key) })
	if b == nil {
		return nil
	}
	iconPut(ck, b)
	if disk != "" {
		os.MkdirAll(filepath.Dir(disk), 0o755)
		os.WriteFile(disk, b, 0o644)
	}
	return b
}

func iconPut(k string, b []byte) {
	iconMu.Lock()
	if len(iconMem) > 3000 {
		iconMem = map[string][]byte{}
	}
	iconMem[k] = b
	iconMu.Unlock()
}

func isPerFileIcon(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".exe", ".lnk", ".ico", ".url", ".appref-ms", ".msc", ".cpl", ".scr":
		return true
	}
	return false
}

func sysIconIndex(kind, key string) (int32, bool) {
	var sfi shFileInfo
	sz := unsafe.Sizeof(sfi)
	const sysIdx = 0x4000
	switch kind {
	case "app":
		var pidl uintptr
		if r, _, _ := pSHParseDisplayName.Call(u16p("shell:AppsFolder\\"+key), 0, uintptr(unsafe.Pointer(&pidl)), 0, 0); r != 0 || pidl == 0 {
			return 0, false
		}
		defer pCoTaskMemFree.Call(pidl)
		r, _, _ := pSHGetFileInfoW.Call(pidl, 0, uintptr(unsafe.Pointer(&sfi)), sz, sysIdx|0x8) // SHGFI_PIDL
		return sfi.IconIndex, r != 0
	case "file":
		r, _, _ := pSHGetFileInfoW.Call(u16p(key), 0, uintptr(unsafe.Pointer(&sfi)), sz, sysIdx)
		return sfi.IconIndex, r != 0
	case "ext":
		r, _, _ := pSHGetFileInfoW.Call(u16p("x"+key), 0x80, uintptr(unsafe.Pointer(&sfi)), sz, sysIdx|0x10)
		return sfi.IconIndex, r != 0
	case "dir":
		r, _, _ := pSHGetFileInfoW.Call(u16p("folder"), 0x10, uintptr(unsafe.Pointer(&sfi)), sz, sysIdx|0x10)
		return sfi.IconIndex, r != 0
	}
	return 0, false
}

func imageListIcon(list int, idx int32) *image.NRGBA {
	var il uintptr
	if r, _, _ := pSHGetImageList.Call(uintptr(list), uintptr(unsafe.Pointer(&iidImageList)), uintptr(unsafe.Pointer(&il))); r != 0 || il == 0 {
		return nil
	}
	defer comRelease(il)
	var hicon uintptr
	if comCall(il, 10, uintptr(idx), 1, uintptr(unsafe.Pointer(&hicon))) != 0 || hicon == 0 { // GetIcon(ILD_TRANSPARENT)
		return nil
	}
	defer pDestroyIcon.Call(hicon)
	return hiconImage(hicon)
}

func extractIcon(kind, key string) []byte {
	idx, ok := sysIconIndex(kind, key)
	if !ok {
		return nil
	}
	img := imageListIcon(4, idx) // SHIL_JUMBO (256)
	if img != nil {
		bb := alphaBounds(img)
		if bb.Dx() <= 64 && bb.Dy() <= 64 {
			// the program has no big icon: Windows put a small one in the corner
			if small := imageListIcon(2, idx); small != nil { // SHIL_EXTRALARGE (48)
				img = scaleTo(cropTo(small, alphaBounds(small)), 96)
			}
		} else {
			img = scaleTo(img, 128)
		}
	} else if small := imageListIcon(2, idx); small != nil {
		img = scaleTo(small, 96)
	}
	if img == nil {
		return nil
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func hiconImage(hicon uintptr) *image.NRGBA {
	type iconInfo struct {
		FIcon    int32
		XHot     uint32
		YHot     uint32
		HbmMask  uintptr
		HbmColor uintptr
	}
	type bitmap struct {
		Type       int32
		Width      int32
		Height     int32
		WidthBytes int32
		Planes     uint16
		BitsPixel  uint16
		Bits       uintptr
	}
	type bih struct {
		Size          uint32
		Width         int32
		Height        int32
		Planes        uint16
		BitCount      uint16
		Compression   uint32
		SizeImage     uint32
		XPelsPerMeter int32
		YPelsPerMeter int32
		ClrUsed       uint32
		ClrImportant  uint32
		Colors        [256]uint32
	}
	var ii iconInfo
	if r, _, _ := pGetIconInfo.Call(hicon, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil
	}
	defer pDeleteObject.Call(ii.HbmMask)
	if ii.HbmColor == 0 {
		return nil
	}
	defer pDeleteObject.Call(ii.HbmColor)
	var bm bitmap
	pGetObjectW.Call(ii.HbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	w, h := int(bm.Width), int(bm.Height)
	if w <= 0 || h <= 0 || w > 1024 || h > 1024 {
		return nil
	}
	dc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, dc)
	read := func(hbm uintptr) []byte {
		var hdr bih
		hdr.Size = 40
		hdr.Width = int32(w)
		hdr.Height = -int32(h)
		hdr.Planes = 1
		hdr.BitCount = 32
		px := make([]byte, w*h*4)
		pGetDIBits.Call(dc, hbm, 0, uintptr(h), uintptr(unsafe.Pointer(&px[0])), uintptr(unsafe.Pointer(&hdr)), 0)
		return px
	}
	col := read(ii.HbmColor)
	hasAlpha := false
	for i := 3; i < len(col); i += 4 {
		if col[i] != 0 {
			hasAlpha = true
			break
		}
	}
	var mask []byte
	if !hasAlpha && ii.HbmMask != 0 {
		mask = read(ii.HbmMask)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		b, g, r, a := col[i*4], col[i*4+1], col[i*4+2], col[i*4+3]
		if !hasAlpha {
			a = 255
			if mask != nil && mask[i*4] != 0 {
				a = 0
			}
		}
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = r, g, b, a
	}
	return img
}

func alphaBounds(img *image.NRGBA) image.Rectangle {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.Pix[img.PixOffset(x, y)+3] > 8 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return image.Rect(0, 0, 0, 0)
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func cropTo(img *image.NRGBA, r image.Rectangle) *image.NRGBA {
	if r.Empty() {
		return img
	}
	// keep it square so the icon is not stretched
	s := r.Dx()
	if r.Dy() > s {
		s = r.Dy()
	}
	out := image.NewNRGBA(image.Rect(0, 0, s, s))
	ox, oy := (s-r.Dx())/2, (s-r.Dy())/2
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			out.SetNRGBA(ox+x, oy+y, img.NRGBAAt(r.Min.X+x, r.Min.Y+y))
		}
	}
	return out
}

// scaleTo resizes a square-ish image to size×size with bilinear filtering
// (area averaging when shrinking).
func scaleTo(src *image.NRGBA, size int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == size && sh == size {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	if sw >= size {
		// area average
		for y := 0; y < size; y++ {
			y0, y1 := y*sh/size, (y+1)*sh/size
			if y1 <= y0 {
				y1 = y0 + 1
			}
			for x := 0; x < size; x++ {
				x0, x1 := x*sw/size, (x+1)*sw/size
				if x1 <= x0 {
					x1 = x0 + 1
				}
				var r, g, b, a, n float64
				for yy := y0; yy < y1; yy++ {
					for xx := x0; xx < x1; xx++ {
						c := src.NRGBAAt(sb.Min.X+xx, sb.Min.Y+yy)
						af := float64(c.A)
						r += float64(c.R) * af
						g += float64(c.G) * af
						b += float64(c.B) * af
						a += af
						n++
					}
				}
				if a > 0 {
					dst.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / n)})
				}
			}
		}
		return dst
	}
	for y := 0; y < size; y++ {
		fy := (float64(y)+0.5)*float64(sh)/float64(size) - 0.5
		for x := 0; x < size; x++ {
			fx := (float64(x)+0.5)*float64(sw)/float64(size) - 0.5
			dst.SetNRGBA(x, y, bilinear(src, fx, fy))
		}
	}
	return dst
}

func bilinear(src *image.NRGBA, fx, fy float64) color.NRGBA {
	b := src.Bounds()
	clamp := func(v, lo, hi int) int {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	x0 := int(fx)
	if fx < 0 {
		x0 = -1
	}
	y0 := int(fy)
	if fy < 0 {
		y0 = -1
	}
	tx, ty := fx-float64(x0), fy-float64(y0)
	var r, g, bb, a float64
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			c := src.NRGBAAt(b.Min.X+clamp(x0+i, 0, b.Dx()-1), b.Min.Y+clamp(y0+j, 0, b.Dy()-1))
			wx := tx
			if i == 0 {
				wx = 1 - tx
			}
			wy := ty
			if j == 0 {
				wy = 1 - ty
			}
			w := wx * wy
			af := float64(c.A) * w
			r += float64(c.R) * af
			g += float64(c.G) * af
			bb += float64(c.B) * af
			a += af
		}
	}
	if a <= 0 {
		return color.NRGBA{}
	}
	return color.NRGBA{uint8(r/a + 0.5), uint8(g/a + 0.5), uint8(bb/a + 0.5), uint8(a + 0.5)}
}
