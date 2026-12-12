package main

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

// Geometry of the shell, in physical pixels.
type layoutInfo struct {
	Mon      RECT    `json:"-"`
	Scale    float64 `json:"scale"`
	ScreenW  float64 `json:"screenW"` // css px
	ScreenH  float64 `json:"screenH"`
	BarH     float64 `json:"barH"`
	DockWinH float64 `json:"dockWinH"`
	DockBarH float64 `json:"dockBarH"`
	Reserve  float64 `json:"reserve"`
	DockTop  float64 `json:"dockTop"` // css px from the top of the screen
}

var (
	lay         layoutInfo
	layMu       sync.Mutex
	barExpand   bool
	fullscreen  atomic.Bool
	lastApp     atomic.Uintptr // last foreground window that is not ours
	tempTaskbar atomic.Bool
	ourPID      = uint32(syscall.Getpid())
)

const barCSS = 28.0

func primaryMonitor() RECT {
	mon, _, _ := pMonitorFromPoint.Call(0, 1) // (0,0), MONITOR_DEFAULTTOPRIMARY
	mi := MONITORINFO{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	if mi.Monitor.W() == 0 {
		w, _, _ := pGetSystemMetrics.Call(smCxScreen)
		h, _, _ := pGetSystemMetrics.Call(smCyScreen)
		return RECT{0, 0, int32(w), int32(h)}
	}
	return mi.Monitor
}

func computeLayout() layoutInfo {
	c := getConfig()
	mon := primaryMonitor()
	s := dpiScale(0)
	dockBar := float64(c.DockSize) + 14
	l := layoutInfo{
		Mon:      mon,
		Scale:    s,
		ScreenW:  float64(mon.W()) / s,
		ScreenH:  float64(mon.H()) / s,
		BarH:     barCSS,
		DockBarH: dockBar,
		DockWinH: float64(maxInt(c.MagnifySize, c.DockSize)) + 14 + 8 + 210, // room for magnified icons, labels and menus
	}
	if !c.DockAutoHide {
		l.Reserve = dockBar + 8
	}
	return l
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func getLayout() layoutInfo {
	layMu.Lock()
	defer layMu.Unlock()
	return lay
}

// relayout positions every shell window. UI thread.
func relayout() {
	l := computeLayout()
	layMu.Lock()
	lay = l
	layMu.Unlock()
	m, s := l.Mon, l.Scale
	if b := winByName["bar"]; b != nil {
		h := px(l.BarH, s)
		if barExpand {
			h = m.H()
		}
		b.scale = s
		b.move(m.Left, m.Top, m.W(), h)
	}
	if d := winByName["dock"]; d != nil {
		d.scale = s
		h := px(l.DockWinH, s)
		bottom := m.Bottom
		if !getConfig().HideTaskbar {
			bottom = taskbarFreeBottom(m)
		}
		d.move(m.Left, bottom-h, m.W(), h)
		layMu.Lock()
		lay.DockTop = float64(bottom-h-m.Top) / s
		l = lay
		layMu.Unlock()
	}
	if o := winByName["launchpad"]; o != nil {
		o.scale = s
		o.move(m.Left, m.Top, m.W(), m.H())
	}
	applyTaskbar()
	enforceWorkArea()
	broadcast("layout", l)
}

// taskbarFreeBottom is the y where the Windows taskbar starts (when it sits
// at the bottom and is visible).
func taskbarFreeBottom(m RECT) int32 {
	tb, _, _ := pFindWindowW.Call(u16p("Shell_TrayWnd"), 0)
	if tb == 0 {
		return m.Bottom
	}
	r := windowRect(tb)
	if r.Top > m.Top+m.H()/2 && r.Top < m.Bottom {
		return r.Top
	}
	return m.Bottom
}

func wantedWorkArea() RECT {
	l := getLayout()
	m := l.Mon
	wa := m
	wa.Top = m.Top + px(l.BarH, l.Scale)
	bottom := m.Bottom
	if !getConfig().HideTaskbar {
		bottom = taskbarFreeBottom(m)
	}
	wa.Bottom = bottom - px(l.Reserve, l.Scale)
	return wa
}

var lastWA RECT

func enforceWorkArea() {
	if !shellRunning.Load() {
		return
	}
	want := wantedWorkArea()
	var cur RECT
	pSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&cur)), 0)
	if cur == want {
		return
	}
	lastWA = want
	pSystemParametersInfoW.Call(spiSetWorkArea, 0, uintptr(unsafe.Pointer(&want)), spifSendChange)
}

func trayWindows() []uintptr {
	var out []uintptr
	if h, _, _ := pFindWindowW.Call(u16p("Shell_TrayWnd"), 0); h != 0 {
		out = append(out, h)
	}
	var prev uintptr
	for i := 0; i < 8; i++ {
		h, _, _ := pFindWindowExW.Call(0, prev, u16p("Shell_SecondaryTrayWnd"), 0)
		if h == 0 {
			break
		}
		out = append(out, h)
		prev = h
	}
	return out
}

func applyTaskbar() {
	hide := getConfig().HideTaskbar && shellRunning.Load() && !tempTaskbar.Load()
	for _, h := range trayWindows() {
		vis, _, _ := pIsWindowVisible.Call(h)
		if hide && vis != 0 {
			pShowWindow.Call(h, swHide)
		} else if !hide && vis == 0 {
			pShowWindow.Call(h, swShowNA)
		}
	}
}

var shellRunning atomic.Bool

// restoreShell gives Windows its taskbar and work area back.
func restoreShell() {
	shellRunning.Store(false)
	for _, h := range trayWindows() {
		pShowWindow.Call(h, swShowNA)
	}
	m := primaryMonitor()
	wa := m
	wa.Bottom = taskbarFreeBottom(m)
	if wa.Bottom == m.Bottom {
		// taskbar not found at the bottom: let Windows recompute
		wa = m
	}
	pSystemParametersInfoW.Call(spiSetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), spifSendChange)
}

// ---------- foreground tracking & full-screen apps ----------

func isOurs(h uintptr) bool {
	if h == 0 {
		return false
	}
	var pid uint32
	pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid == ourPID
}

func isDesktopWindow(h uintptr) bool {
	c := className(h)
	return c == "Progman" || c == "WorkerW" || c == "Shell_TrayWnd" || c == "Shell_SecondaryTrayWnd"
}

func isFullscreenWindow(h uintptr) bool {
	if h == 0 || isOurs(h) || isDesktopWindow(h) {
		return false
	}
	r := windowRect(h)
	mon, _, _ := pMonitorFromWindow.Call(h, 2)
	mi := MONITORINFO{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	m := mi.Monitor
	if r.Left <= m.Left && r.Top <= m.Top && r.Right >= m.Right && r.Bottom >= m.Bottom {
		// maximized windows with a frame poke out a little; real full-screen
		// windows have no caption
		st, _, _ := pGetWindowLongPtrW.Call(h, ^uintptr(15)) // GWL_STYLE (-16)
		return st&wsCaption != wsCaption
	}
	return false
}

func watchLoop() {
	t := time.NewTicker(400 * time.Millisecond)
	var lastFg uintptr
	tick := 0
	for range t.C {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Println("watch:", r)
				}
			}()
			watchTick(&tick, &lastFg)
		}()
	}
}

func watchTick(tickp *int, lastFgp *uintptr) {
	{
		*tickp++
		tick := *tickp
		lastFg := *lastFgp
		defer func() { *lastFgp = lastFg }()
		fg, _, _ := pGetForegroundWindow.Call()
		if fg != 0 && !isDesktopWindow(fg) && (!isOurs(fg) || isOurAppWindow(fg)) {
			lastApp.Store(fg)
		}
		if fg != lastFg {
			lastFg = fg
			ui(broadcastFront)
		}
		fs := isFullscreenWindow(fg)
		if fs != fullscreen.Load() {
			fullscreen.Store(fs)
			ui(func() { setShellHidden(fs) })
		}
		if tick%3 == 0 {
			ui(func() {
				applyTaskbar()
				enforceWorkArea()
				refreshOurWins()
			})
			windowsChanged()
		}
		if tick%25 == 0 {
			checkWallpaper()
		}
	}
}

var shellHidden bool

func setShellHidden(h bool) {
	if h == shellHidden {
		return
	}
	shellHidden = h
	for _, n := range []string{"bar", "dock"} {
		if w := winByName[n]; w != nil {
			if h {
				pShowWindow.Call(w.hwnd, swHide)
			} else {
				pShowWindow.Call(w.hwnd, swShowNoActivate)
				w.topmost()
			}
		}
	}
}

// broadcastFront tells the menu bar which app is in front.
func broadcastFront() {
	h := lastApp.Load()
	name := "Failai"
	page := ""
	if ww := wins[h]; ww != nil { // UI thread
		page = ww.page
		if t, ok := pageTitles[ww.page]; ok {
			name = t
		}
	} else if h != 0 && pIsWindowFound(h) {
		exe := windowExe(h)
		name = appDisplayName(exe, windowText(h))
	}
	broadcast("front", map[string]any{"name": name, "page": page})
}

// ---------- menu bar / panels ----------

func shellExpandBar(ww *WebWin, on bool) {
	barExpand = on
	l := getLayout()
	h := px(l.BarH, l.Scale)
	if on {
		h = l.Mon.H()
		ww.topmost()
	}
	pSetWindowPos.Call(ww.hwnd, hwndTopmost, uintptr(l.Mon.Left), uintptr(l.Mon.Top), uintptr(l.Mon.W()), uintptr(h), swpNoActivate)
}

func shellPanelSize(ww *WebWin, hcss float64) {
	l := getLayout()
	w := px(680, l.Scale)
	h := px(hcss, l.Scale)
	x := l.Mon.Left + (l.Mon.W()-w)/2
	y := l.Mon.Top + l.Mon.H()*22/100
	pSetWindowPos.Call(ww.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
	if build < 22000 {
		ww.setRegion([]cssRect{{0, 0, 680, hcss, 12}})
	}
}

func onWinDeactivated(ww *WebWin) {
	switch ww.name {
	case "spotlight":
		ww.hide()
	case "launchpad":
		ww.hide()
		broadcast("launchpad", map[string]any{"open": false})
	}
}

func toggleSpotlight() {
	sp := winByName["spotlight"]
	if sp == nil {
		l := getLayout()
		w, h := px(680, l.Scale), px(64, l.Scale)
		sp = newWebWin("spotlight", kindPanel, l.Mon.Left+(l.Mon.W()-w)/2, l.Mon.Top+l.Mon.H()*22/100, w, h, "spotlight")
		if sp == nil {
			return
		}
	} else if sp.visible {
		sp.hide()
		return
	}
	if lp := winByName["launchpad"]; lp != nil && lp.visible {
		lp.hide()
	}
	shellPanelSize(sp, 64)
	sp.show(true)
	sp.topmost()
	sp.eval("window.amberOpen&&amberOpen()")
}

func showLaunchpad(open bool) {
	lp := winByName["launchpad"]
	if lp == nil {
		if !open {
			return
		}
		l := getLayout()
		lp = newWebWin("launchpad", kindOverlay, l.Mon.Left, l.Mon.Top, l.Mon.W(), l.Mon.H(), "launchpad")
		if lp == nil {
			return
		}
	}
	if open == lp.visible {
		if open {
			lp.hide()
			broadcast("launchpad", map[string]any{"open": false})
		}
		return
	}
	if open {
		l := getLayout()
		lp.move(l.Mon.Left, l.Mon.Top, l.Mon.W(), l.Mon.H())
		lp.show(true)
		lp.topmost()
		if d := winByName["dock"]; d != nil {
			d.topmost()
		}
		lp.eval("window.amberOpen&&amberOpen()")
	} else {
		lp.hide()
	}
	broadcast("launchpad", map[string]any{"open": open})
}

// openAppWindow opens Failai or Nustatymai. Failai can have many windows.
func openAppWindow(page, arg string) {
	if page == "settings" {
		if w := winByName["settings"]; w != nil {
			w.show(true)
			if arg != "" {
				w.eval(fmt.Sprintf("window.amberGo&&amberGo(%q)", arg))
			}
			return
		}
	}
	l := getLayout()
	wcss, hcss := 1000.0, 640.0
	if page == "settings" {
		wcss, hcss = 820, 620
	}
	wa := wantedWorkArea()
	w, h := px(wcss, l.Scale), px(hcss, l.Scale)
	if w > wa.W()-40 {
		w = wa.W() - 40
	}
	if h > wa.H()-40 {
		h = wa.H() - 40
	}
	n := 0
	for _, ww := range wins {
		if ww.page == page {
			n++
		}
	}
	off := int32(n%6) * px(28, l.Scale)
	x := wa.Left + (wa.W()-w)/2 + off
	y := wa.Top + (wa.H()-h)/2 + off
	name := page
	if page == "finder" {
		name = fmt.Sprintf("finder-%d", time.Now().UnixNano())
	}
	pendingArg.Store(name, arg)
	ww := newWebWin(name, kindApp, x, y, w, h, page)
	if ww == nil {
		return
	}
	ww.show(true)
}

func pIsWindowFound(h uintptr) bool {
	r, _, _ := pIsWindow.Call(h)
	return r != 0
}

var ourAppHwnds sync.Map

func isOurAppWindow(h uintptr) bool {
	_, ok := ourAppHwnds.Load(h)
	return ok
}

var pendingArg sync.Map // window name → start argument (folder / settings pane)

// ---------- theme ----------

func systemDark() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("AppsUseLightTheme")
	return err == nil && v == 0
}

func isDark() bool {
	switch getConfig().Theme {
	case "dark":
		return true
	case "light":
		return false
	}
	return systemDark()
}

func setWindowsTheme(dark bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.SET_VALUE)
	if err != nil {
		return
	}
	v := uint32(1)
	if dark {
		v = 0
	}
	k.SetDWordValue("AppsUseLightTheme", v)
	k.SetDWordValue("SystemUsesLightTheme", v)
	k.Close()
	pSendMessageTimeoutW.Call(0xFFFF, wmSettingChange, 0, u16p("ImmersiveColorSet"), 2, 200, 0)
}

func onThemeChanged() {
	dark := isDark()
	for _, ww := range wins {
		if ww.kind == kindApp || ww.kind == kindPanel {
			setDarkTitle(ww.hwnd, dark)
		}
	}
	broadcast("theme", map[string]any{"dark": dark})
}

// ---------- hotkeys ----------

const (
	hkSearch = 1
	hkLaunch = 2
)

func parseHotkey(s string) (mods, vk uintptr, ok bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, 0, false
	}
	for _, p := range strings.Split(s, "+") {
		switch p {
		case "alt":
			mods |= modAlt
		case "ctrl":
			mods |= modControl
		case "shift":
			mods |= modShift
		case "win":
			mods |= modWin
		case "space":
			vk = 0x20
		default:
			if len(p) == 1 && p[0] >= 'a' && p[0] <= 'z' {
				vk = uintptr(p[0] - 'a' + 'A')
			} else if len(p) == 1 && p[0] >= '0' && p[0] <= '9' {
				vk = uintptr(p[0])
			} else if strings.HasPrefix(p, "f") && len(p) <= 3 {
				var n int
				fmt.Sscanf(p[1:], "%d", &n)
				if n >= 1 && n <= 12 {
					vk = uintptr(0x70 + n - 1)
				}
			}
		}
	}
	return mods, vk, vk != 0
}

var hotkeyNote string

func registerHotkeys() {
	c := getConfig()
	hotkeyNote = ""
	for id, key := range map[int]string{hkSearch: c.SearchKey, hkLaunch: c.LaunchKey} {
		pUnregisterHotKey.Call(mainHwnd, uintptr(id))
		mods, vk, ok := parseHotkey(key)
		if !ok {
			continue
		}
		r, _, _ := pRegisterHotKey.Call(mainHwnd, uintptr(id), mods|modNoRepeat, vk)
		if r == 0 {
			hotkeyNote = key + " jau užimtas kitos programos"
		}
	}
}

func onHotkey(id int) {
	switch id {
	case hkSearch:
		toggleSpotlight()
	case hkLaunch:
		lp := winByName["launchpad"]
		showLaunchpad(lp == nil || !lp.visible)
	}
}

func onTimer(id uintptr) {}

// ---------- autostart ----------

func setAutostart(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		k.SetStringValue("Amber", `"`+exePath()+`"`)
	} else {
		k.DeleteValue("Amber")
	}
}
