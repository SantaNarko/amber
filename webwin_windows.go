package main

import (
	"encoding/json"
	"log"
	"math"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
)

// Kinds of windows Amber creates.
const (
	kindBar     = iota // menu bar: top strip, topmost, no frame
	kindDock           // dock: bottom, topmost, shaped by a region
	kindOverlay        // full-screen overlay (Programos / Launchpad)
	kindPanel          // floating panel with real blur (Paieška / Spotlight)
	kindApp            // normal app window with our own title bar (Failai, Nustatymai)
)

// WebWin is a native window hosting one WebView2.
type WebWin struct {
	name    string
	kind    int
	hwnd    uintptr
	web     *edge.Chromium
	ready   bool
	scale   float64
	page    string
	blur    bool // real (DWM) blur behind the window works
	visible bool
	minW    int32
	minH    int32
	onClose func()
}

var (
	wins      = map[uintptr]*WebWin{}
	winByName = map[string]*WebWin{}
	mainHwnd  uintptr
	uiq       = make(chan func(), 512)
	clsReady  bool
	build     = winBuild()
)

func init() { runtime.LockOSThread() }

// ui runs f on the UI thread (the one that owns every window).
func ui(f func()) {
	select {
	case uiq <- f:
	default:
		go func() { uiq <- f }()
	}
	pPostMessageW.Call(mainHwnd, wmAppRun, 0, 0)
}

func drainUI() {
	for {
		select {
		case f := <-uiq:
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Println("ui panic:", r)
					}
				}()
				f()
			}()
		default:
			return
		}
	}
}

var wndProcCb uintptr

func registerClass() {
	if clsReady {
		return
	}
	wndProcCb = syscall.NewCallback(wndProc)
	inst, _, _ := pGetModuleHandleW.Call(0)
	cur, _, _ := pLoadCursorW.Call(0, idcArrow)
	icon, _, _ := pLoadIconW.Call(inst, 1) // icon resource #1 (from the .syso)
	wc := WNDCLASSEX{
		Style:     0x0003, // CS_HREDRAW | CS_VREDRAW
		WndProc:   wndProcCb,
		Instance:  inst,
		Cursor:    cur,
		Icon:      icon,
		IconSm:    icon,
		ClassName: u16("AmberWindow"),
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	clsReady = true
}

// createMainWindow makes the hidden window that receives hotkeys and the
// UI-thread queue.
func createMainWindow() {
	registerClass()
	inst, _, _ := pGetModuleHandleW.Call(0)
	h, _, _ := pCreateWindowExW.Call(wsExToolWindow, u16p("AmberWindow"), u16p("Amber"), wsPopup,
		0, 0, 0, 0, 0, 0, inst, 0)
	mainHwnd = h
}

func dpiScale(h uintptr) float64 {
	var dpi uintptr
	if pGetDpiForWindow.Find() == nil && h != 0 {
		dpi, _, _ = pGetDpiForWindow.Call(h)
	}
	if dpi == 0 && pGetDpiForSystem.Find() == nil {
		dpi, _, _ = pGetDpiForSystem.Call()
	}
	if dpi == 0 {
		dpi = 96
	}
	return float64(dpi) / 96
}

func px(v float64, scale float64) int32 { return int32(math.Round(v * scale)) }

func dwmSet(h uintptr, attr uint32, val uint32) bool {
	if pDwmSetWindowAttribute.Find() != nil {
		return false
	}
	r, _, _ := pDwmSetWindowAttribute.Call(h, uintptr(attr), uintptr(unsafe.Pointer(&val)), 4)
	return r == 0
}

// win10Acrylic turns on the Windows 10 acrylic blur (undocumented API).
func win10Acrylic(h uintptr, tint uint32) bool {
	if pSetWindowCompositionAttribute.Find() != nil {
		return false
	}
	type accentPolicy struct {
		State, Flags, Gradient, Anim uint32
	}
	type wcaData struct {
		Attr uint32
		Data unsafe.Pointer
		Size uintptr
	}
	ap := accentPolicy{State: 4, Flags: 2, Gradient: tint} // ACCENT_ENABLE_ACRYLICBLURBEHIND
	d := wcaData{Attr: 19, Data: unsafe.Pointer(&ap), Size: unsafe.Sizeof(ap)}
	r, _, _ := pSetWindowCompositionAttribute.Call(h, uintptr(unsafe.Pointer(&d)))
	return r != 0
}

// transparentBehind enables per-pixel alpha for the window: blur-behind with
// an empty blur region makes DWM honour alpha without blurring anything.
func transparentBehind(h uintptr) {
	p := dwmapi.NewProc("DwmEnableBlurBehindWindow")
	if p.Find() != nil {
		return
	}
	rgn, _, _ := pCreateRectRgn.Call(0, 0, ^uintptr(0), ^uintptr(0)) // (0,0,-1,-1): empty
	type bb struct {
		Flags      uint32
		Enable     int32
		Rgn        uintptr
		Transition int32
	}
	b := bb{Flags: 1 | 2, Enable: 1, Rgn: rgn} // DWM_BB_ENABLE | DWM_BB_BLURREGION
	p.Call(h, uintptr(unsafe.Pointer(&b)))
	pDeleteObject.Call(rgn)
}

func setDarkTitle(h uintptr, dark bool) {
	v := uint32(0)
	if dark {
		v = 1
	}
	if !dwmSet(h, 20, v) { // DWMWA_USE_IMMERSIVE_DARK_MODE
		dwmSet(h, 19, v) // older Windows 10 builds
	}
}

// newWebWin creates a window of the given kind at x,y,w,h (physical pixels)
// and loads page (e.g. "dock") into it.
func newWebWin(name string, kind int, x, y, w, h int32, page string) *WebWin {
	registerClass()
	style := uintptr(wsPopup | wsClipChildren)
	ex := uintptr(wsExToolWindow | wsExTopmost)
	switch kind {
	case kindApp:
		style = wsOverlappedWindow | wsClipChildren
		ex = wsExAppWindow
	case kindPanel:
		ex = wsExToolWindow | wsExTopmost
	}
	inst, _, _ := pGetModuleHandleW.Call(0)
	title := "Amber"
	if t, ok := pageTitles[page]; ok {
		title = t
	}
	hwnd, _, _ := pCreateWindowExW.Call(ex, u16p("AmberWindow"), u16p(title), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, inst, 0)
	if hwnd == 0 {
		return nil
	}
	ww := &WebWin{name: name, kind: kind, hwnd: hwnd, page: page}
	ww.scale = dpiScale(hwnd)
	wins[hwnd] = ww
	winByName[name] = ww

	m := MARGINS{-1, -1, -1, -1}
	pDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(unsafe.Pointer(&m)))
	win11 := build >= 22000
	dark := isDark()
	switch kind {
	case kindBar, kindDock, kindOverlay:
		transparentBehind(hwnd)
		if win11 {
			dwmSet(hwnd, 33, 1)          // DWMWA_WINDOW_CORNER_PREFERENCE = DONOTROUND
			dwmSet(hwnd, 34, 0xFFFFFFFE) // DWMWA_BORDER_COLOR = none
		}
	case kindPanel:
		setDarkTitle(hwnd, dark)
		if win11 {
			dwmSet(hwnd, 33, 2) // round
			if build >= 22621 {
				ww.blur = dwmSet(hwnd, 38, 3) // DWMSBT_TRANSIENTWINDOW (acrylic)
			}
		} else {
			tint := uint32(0xCCF3F3F3)
			if dark {
				tint = 0xCC202020
			}
			ww.blur = win10Acrylic(hwnd, tint)
		}
	case kindApp:
		setDarkTitle(hwnd, dark)
		if win11 {
			dwmSet(hwnd, 33, 2)
			if build >= 22621 {
				ww.blur = dwmSet(hwnd, 38, 2) // DWMSBT_MAINWINDOW (mica)
			}
		}
		pSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged)
	}

	ww.embed()
	if kind == kindApp {
		refreshOurWins()
		go func() { time.Sleep(200 * time.Millisecond); broadcast("windows", nil) }()
	}
	return ww
}

func (ww *WebWin) embed() {
	c := edge.NewChromium()
	c.DataPath = filepath.Join(dataDir(), "WebView2")
	c.SetErrorCallback(func(err error) { log.Println("webview:", ww.name, err) })
	c.MessageCallback = func(msg string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		ww.onMessage(msg)
	}
	c.SetPermission(edge.CoreWebView2PermissionKindClipboardRead, edge.CoreWebView2PermissionStateAllow)
	ww.web = c
	c.Embed(ww.hwnd)
	if s, err := c.GetSettings(); err == nil {
		s.PutAreDefaultContextMenusEnabled(debugMode)
		s.PutAreDevToolsEnabled(debugMode)
		s.PutIsZoomControlEnabled(false)
		s.PutIsStatusBarEnabled(false)
		s.PutAreBrowserAcceleratorKeysEnabled(debugMode)
		s.PutIsPinchZoomEnabled(false)
		s.PutIsSwipeNavigationEnabled(false)
		s.PutAreDefaultScriptDialogsEnabled(true)
	}
	c.PutIsGeneralAutofillEnabled(false)
	c.PutIsPasswordAutosaveEnabled(false)
	c.SetBackgroundColour(0, 0, 0, 0)
	ww.setRasterScale()
	c.Resize()
	ww.ready = true
	c.Navigate(pageURL(ww.page, ww))
}

// setRasterScale tells WebView2 the DPI scale (the controller is in raw
// pixel mode and does not follow monitor changes by itself).
func (ww *WebWin) setRasterScale() {
	if ww.web == nil || ww.web.GetController() == nil {
		return
	}
	c3 := ww.web.GetController().GetICoreWebView2Controller3()
	if c3 == nil {
		return
	}
	c3.Vtbl.PutRasterizationScale.Call(uintptr(unsafe.Pointer(c3)), uintptr(math.Float64bits(ww.scale)))
}

func (ww *WebWin) eval(js string) {
	if ww != nil && ww.ready && ww.web != nil {
		ww.web.Eval(js)
	}
}

func (ww *WebWin) show(activate bool) {
	if activate {
		pShowWindow.Call(ww.hwnd, swShow)
		forceForeground(ww.hwnd)
		if ww.web != nil {
			ww.web.Focus()
		}
	} else {
		pShowWindow.Call(ww.hwnd, swShowNoActivate)
	}
	ww.visible = true
}

func (ww *WebWin) hide() {
	pShowWindow.Call(ww.hwnd, swHide)
	ww.visible = false
}

func (ww *WebWin) move(x, y, w, h int32) {
	pSetWindowPos.Call(ww.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate)
}

func (ww *WebWin) topmost() {
	pSetWindowPos.Call(ww.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
}

// setRegion limits the window (drawing and clicks) to the given rects (css px,
// relative to the window). No rects = the whole window.
func (ww *WebWin) setRegion(rects []cssRect) {
	if len(rects) == 0 {
		pSetWindowRgn.Call(ww.hwnd, 0, 1)
		return
	}
	var rgn uintptr
	for _, r := range rects {
		l, t := px(r.X, ww.scale), px(r.Y, ww.scale)
		rr, bb := px(r.X+r.W, ww.scale), px(r.Y+r.H, ww.scale)
		rad := px(r.R*2, ww.scale)
		var one uintptr
		if rad > 0 {
			one, _, _ = pCreateRoundRectRgn.Call(uintptr(l), uintptr(t), uintptr(rr+1), uintptr(bb+1), uintptr(rad), uintptr(rad))
		} else {
			one, _, _ = pCreateRectRgn.Call(uintptr(l), uintptr(t), uintptr(rr), uintptr(bb))
		}
		if rgn == 0 {
			rgn = one
		} else {
			pCombineRgn.Call(rgn, rgn, one, 2) // RGN_OR
			pDeleteObject.Call(one)
		}
	}
	pSetWindowRgn.Call(ww.hwnd, rgn, 1) // the window owns rgn now
}

type cssRect struct {
	X, Y, W, H, R float64
}

type winMsg struct {
	Cmd   string    `json:"cmd"`
	Edge  string    `json:"edge"`
	On    bool      `json:"on"`
	H     float64   `json:"h"`
	W     float64   `json:"w"`
	Rects []cssRect `json:"rects"`
	Text  string    `json:"text"`
}

// onMessage handles window commands sent with chrome.webview.postMessage.
// It runs on the UI thread, inside a WebView2 callback.
func (ww *WebWin) onMessage(raw string) {
	var m winMsg
	if json.Unmarshal([]byte(raw), &m) != nil {
		return
	}
	switch m.Cmd {
	case "drag":
		pReleaseCapture.Call()
		pPostMessageW.Call(ww.hwnd, wmNcLButtonDown, htCaption, 0)
		return
	case "resize":
		ht := map[string]uintptr{"l": htLeft, "r": htRight, "t": htTop, "b": htBottom,
			"tl": htTopLeft, "tr": htTopRight, "bl": htBottomLeft, "br": htBottomRight}[m.Edge]
		if ht != 0 {
			pReleaseCapture.Call()
			pPostMessageW.Call(ww.hwnd, wmNcLButtonDown, ht, 0)
		}
		return
	}
	// everything else runs after the callback returns
	ui(func() { ww.command(m) })
}

func (ww *WebWin) command(m winMsg) {
	switch m.Cmd {
	case "min":
		pShowWindow.Call(ww.hwnd, swMinimize)
	case "max":
		if z, _, _ := pIsZoomed.Call(ww.hwnd); z != 0 {
			pShowWindow.Call(ww.hwnd, swRestore)
		} else {
			pShowWindow.Call(ww.hwnd, swMaximize)
		}
	case "close":
		if ww.kind == kindApp {
			pPostMessageW.Call(ww.hwnd, wmClose, 0, 0)
		} else {
			ww.hide()
		}
	case "hide":
		ww.hide()
	case "region":
		ww.setRegion(m.Rects)
	case "expand": // menu bar opens a menu: cover the screen to catch outside clicks
		shellExpandBar(ww, m.On)
	case "panelSize":
		shellPanelSize(ww, m.H)
	case "title":
		pSetWindowTextW.Call(ww.hwnd, u16p(m.Text))
	case "ready":
		ww.eval("window.amberReady&&amberReady()")
	case "focusweb":
		if ww.web != nil {
			forceForeground(ww.hwnd)
			ww.web.Focus()
		}
	}
}

func wndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
	if hwnd == mainHwnd {
		switch msg {
		case wmAppRun:
			drainUI()
			return 0
		case wmHotkey:
			onHotkey(int(wp))
			return 0
		case wmDisplayChange, wmDpiChanged:
			ui(relayout)
			return 0
		case wmSettingChange:
			if lp != 0 && readWString(lp) == "ImmersiveColorSet" {
				ui(onThemeChanged)
			}
			if wp == spiSetWorkArea || wp == 0x2F {
				ui(enforceWorkArea)
			}
		case wmQueryEndSession:
			return 1
		case wmEndSession:
			if wp != 0 {
				restoreShell()
			}
			return 0
		case wmTimer:
			onTimer(wp)
			return 0
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
		return r
	}

	ww := wins[hwnd]
	if ww == nil {
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
		return r
	}
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmNcCalcSize:
		if ww.kind == kindApp && wp == 1 {
			// remove the native title bar; keep the frame for snapping and shadow
			if z, _, _ := pIsZoomed.Call(hwnd); z != 0 {
				p := (*NCCALCSIZE_PARAMS)(unsafe.Pointer(lp))
				fx, _, _ := pGetSystemMetrics.Call(smCxFrame)
				fy, _, _ := pGetSystemMetrics.Call(smCyFrame)
				pad, _, _ := pGetSystemMetrics.Call(smCxPaddedBorder)
				p.Rgrc[0].Left += int32(fx + pad)
				p.Rgrc[0].Right -= int32(fx + pad)
				p.Rgrc[0].Top += int32(fy + pad)
				p.Rgrc[0].Bottom -= int32(fy + pad)
			}
			return 0
		}
	case wmNcActivate:
		if ww.kind == kindApp {
			// keep DWM from repainting a native caption
			r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, ^uintptr(0))
			return r
		}
	case wmSize:
		if ww.ready && ww.web != nil {
			ww.web.Resize()
			if ww.kind == kindApp {
				z, _, _ := pIsZoomed.Call(hwnd)
				ww.eval("window.amberMax&&amberMax(" + boolJS(z != 0) + ")")
			}
		}
		return 0
	case wmMove, wmMoving:
		if ww.ready && ww.web != nil {
			ww.web.NotifyParentWindowPositionChanged()
		}
	case wmSetFocus:
		if ww.ready && ww.web != nil {
			ww.web.Focus()
		}
		return 0
	case wmActivate:
		active := wp&0xffff != 0
		if !active {
			onWinDeactivated(ww)
		}
		if ww.kind == kindApp {
			ww.eval("window.amberActive&&amberActive(" + boolJS(active) + ")")
		}
	case wmMouseActivate:
		if ww.kind == kindBar {
			// menu bar clicks should not take focus away from the app the
			// menus act on
			return 3 // MA_NOACTIVATE
		}
	case wmGetMinMaxInfo:
		if ww.kind == kindApp {
			mi := (*MINMAXINFO)(unsafe.Pointer(lp))
			s := ww.scale
			if s == 0 {
				s = 1
			}
			mi.MinTrackSize = POINT{px(560, s), px(380, s)}
			return 0
		}
	case wmDpiChanged:
		ww.scale = float64(hi16(wp)) / 96
		ww.setRasterScale()
		if ww.kind == kindApp {
			r := (*RECT)(unsafe.Pointer(lp))
			pSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.W()), uintptr(r.H()), swpNoZOrder|swpNoActivate)
		}
		return 0
	case wmClose:
		if ww.kind != kindApp {
			ww.hide()
			return 0
		}
		if ww.web != nil {
			ww.web.ShuttingDown()
			if c := ww.web.GetController(); c != nil {
				c.Close()
			}
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmSysCommand:
		if ww.kind != kindApp && wp&0xFFF0 == scClose {
			return 0
		}
	case wmDestroy:
		delete(wins, hwnd)
		if winByName[ww.name] == ww {
			delete(winByName, ww.name)
		}
		if ww.onClose != nil {
			ww.onClose()
		}
		if ww.kind == kindApp {
			refreshOurWins()
			broadcast("windows", nil)
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wp, lp)
	return r
}

func boolJS(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func messageLoop() {
	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// forceForeground brings h to the front even when Windows' focus-stealing
// rules would normally refuse.
func forceForeground(h uintptr) {
	if mini, _, _ := pIsIconic.Call(h); mini != 0 {
		pShowWindow.Call(h, swRestore)
	}
	fg, _, _ := pGetForegroundWindow.Call()
	if fg == h {
		return
	}
	if r, _, _ := pSetForegroundWindow.Call(h); r != 0 {
		return
	}
	// a tap on Alt lets this process take the foreground
	pKeybdEvent.Call(0x12, 0, 0, 0)
	pKeybdEvent.Call(0x12, 0, 2, 0)
	pSetForegroundWindow.Call(h)
	pBringWindowToTop.Call(h)
}
