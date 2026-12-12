package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var debugMode = os.Getenv("AMBER_DEBUG") == "1"

func exePath() string {
	p, _ := os.Executable()
	return p
}

func uintptrOf[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

func lockedCOM(f func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	coInitSTA()
	f()
}

func msgBox(text string) {
	pMB := user32.NewProc("MessageBoxW")
	pMB.Call(0, u16p(text), u16p("Amber"), 0x40)
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--watchdog" {
		watchdog(os.Args[2])
		return
	}
	// one Amber at a time
	if _, _, e := pCreateMutexW.Call(0, 0, u16p("Local\\AmberShellSingleInstance")); e == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		return
	}

	if f, err := os.OpenFile(filepath.Join(dataDir(), "amber.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
		log.SetOutput(f)
	}
	defer func() {
		if r := recover(); r != nil {
			log.Println("panic:", r)
			restoreShell()
			panic(r)
		}
	}()

	if _, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); err != nil {
		if systemLithuanian() {
			msgBox("Amber reikia „Microsoft Edge WebView2 Runtime“.\n\nJį galima nemokamai atsisiųsti iš microsoft.com (ieškokite „WebView2 Runtime“). Įdiegę paleiskite Amber iš naujo.")
		} else {
			msgBox("Amber needs the “Microsoft Edge WebView2 Runtime”.\n\nIt is free from microsoft.com (search for “WebView2 Runtime”). Install it and start Amber again.")
		}
		return
	}

	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)
	}
	pOleInitialize.Call(0)

	loadConfig()
	startComWorker()
	if err := startServer(); err != nil {
		msgBox("Nepavyko paleisti Amber: " + err.Error())
		return
	}
	createMainWindow()
	go loadCatalog()
	go indexLoop()
	go hotCornerLoop()
	go updateLoop()
	go dynamicWallLoop()
	go weatherLoop()

	startWatchdog()
	shellRunning.Store(true)
	lay = computeLayout()
	checkWallpaper()

	l := lay
	m, s := l.Mon, l.Scale
	newWebWin("bar", kindBar, m.Left, m.Top, m.W(), px(l.BarH, s), "bar")
	dh := px(l.DockWinH, s)
	newWebWin("dock", kindDock, m.Left, m.Bottom-dh, m.W(), dh, "dock")
	for _, n := range []string{"bar", "dock"} {
		if w := winByName[n]; w != nil {
			w.show(false)
			w.topmost()
		}
	}
	relayout()
	registerHotkeys()
	go func() {
		// get Paieška and Programos ready so they open instantly
		time.Sleep(2 * time.Second)
		ui(preloadPanels)
	}()
	windowsChanged()
	go watchLoop()

	c := getConfig()
	if c.Autostart {
		setAutostart(true)
	}
	if c.IsletStart {
		startIslet(false)
	}
	if !c.FirstRun {
		updateConfig([]byte(`{"firstRunDone":true}`))
		ui(func() { openAppWindow("settings", "welcome") })
	}

	messageLoop()
	restoreShell()
}

func quit() {
	restoreShell()
	ui(func() {
		for _, w := range wins {
			if w.web != nil {
				w.web.ShuttingDown()
			}
		}
		pPostQuitMessage.Call(0)
	})
	go func() {
		time.Sleep(3 * time.Second)
		os.Exit(0)
	}()
}

// applyConfig reacts to changed settings.
func applyConfig(old, c Config) {
	if old.Autostart != c.Autostart {
		setAutostart(c.Autostart)
	}
	layoutChanged := old.DockSize != c.DockSize || old.MagnifySize != c.MagnifySize || old.DockAutoHide != c.DockAutoHide ||
		old.HideTaskbar != c.HideTaskbar
	keys := old.SearchKey != c.SearchKey || old.LaunchKey != c.LaunchKey
	theme := old.Theme != c.Theme
	ui(func() {
		if layoutChanged {
			relayout()
		}
		if keys {
			registerHotkeys()
		}
		if theme {
			onThemeChanged()
		}
	})
	if old.DynamicWall != c.DynamicWall && c.DynamicWall {
		go applyDynamicWall(true)
	}
	if old.WeatherLat != c.WeatherLat || old.WeatherLon != c.WeatherLon || (c.WeatherOn && !old.WeatherOn) || old.Language != c.Language {
		go refreshWeather()
	}
	if old.DockRecents != c.DockRecents || strings.Join(old.Pinned, "|") != strings.Join(c.Pinned, "|") {
		broadcast("windows", nil)
	}
	broadcast("config", c)
}

// ---------- Islet (the Dynamic Island) ----------

func findIslet() string {
	c := getConfig()
	cands := []string{c.IsletPath, filepath.Join(filepath.Dir(exePath()), "Islet.exe")}
	if home, err := os.UserHomeDir(); err == nil {
		cands = append(cands, filepath.Join(home, "Downloads", "Islet.exe"), filepath.Join(home, "Desktop", "Islet.exe"),
			filepath.Join(home, "Documents", "Islet.exe"))
	}
	for _, p := range cands {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func startIslet(remember bool) bool {
	p := findIslet()
	if p == "" {
		return false
	}
	if remember {
		updateConfig([]byte(fmt.Sprintf(`{"isletPath":%q,"isletStart":true}`, p)))
	}
	return hiddenCmd(p).Start() == nil
}

func unsafePtr(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }

// The watchdog is a second, tiny copy of Amber that waits for the main one
// to end. If Amber ever crashes or is killed in Task Manager, the watchdog
// gives Windows its taskbar back.
func startWatchdog() {
	hiddenCmd(exePath(), "--watchdog", strconv.Itoa(os.Getpid())).Start()
}

func watchdog(pidS string) {
	pid, err := strconv.Atoi(pidS)
	if err != nil {
		return
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return
	}
	windows.WaitForSingleObject(h, windows.INFINITE)
	windows.CloseHandle(h)
	time.Sleep(300 * time.Millisecond)
	shellRunning.Store(false)
	restoreShell()
}

func preloadPanels() {
	l := getLayout()
	if winByName["spotlight"] == nil {
		w, h := px(680, l.Scale), px(64, l.Scale)
		newWebWin("spotlight", kindPanel, l.Mon.Left+(l.Mon.W()-w)/2, l.Mon.Top+l.Mon.H()*22/100, w, h, "spotlight")
	}
	if winByName["launchpad"] == nil {
		newWebWin("launchpad", kindOverlay, l.Mon.Left, l.Mon.Top, l.Mon.W(), l.Mon.H(), "launchpad")
	}
}
