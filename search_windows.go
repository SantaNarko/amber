package main

import (
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// ---------- app menus in the menu bar ----------

func keyTap(vks ...uintptr) {
	for _, vk := range vks {
		pKeybdEvent.Call(vk, 0, extFlag(vk), 0)
	}
	for i := len(vks) - 1; i >= 0; i-- {
		pKeybdEvent.Call(vks[i], 0, extFlag(vks[i])|2, 0)
	}
}

func extFlag(vk uintptr) uintptr {
	switch vk {
	case 0x25, 0x26, 0x27, 0x28, 0x5B: // arrows, Win
		return 1
	}
	return 0
}

const (
	vkCtrl  = 0x11
	vkShift = 0x10
	vkWin   = 0x5B
)

func appMenuAction(a string) {
	h := lastApp.Load()
	keys := map[string][]uintptr{
		"new": {vkCtrl, 'N'}, "open": {vkCtrl, 'O'}, "save": {vkCtrl, 'S'}, "saveas": {vkCtrl, vkShift, 'S'},
		"print": {vkCtrl, 'P'}, "undo": {vkCtrl, 'Z'}, "redo": {vkCtrl, 'Y'}, "cut": {vkCtrl, 'X'},
		"copy": {vkCtrl, 'C'}, "paste": {vkCtrl, 'V'}, "selectall": {vkCtrl, 'A'}, "find": {vkCtrl, 'F'},
		"zoomin": {vkCtrl, 0xBB}, "zoomout": {vkCtrl, 0xBD}, "zoomreset": {vkCtrl, '0'}, "fullscreen": {0x7A},
		"help": {0x70}, "newtab": {vkCtrl, 'T'}, "reload": {0x74},
		"newfolder": {vkCtrl, vkShift, 'N'}, "enter": {0x0D}, "delete": {0x2E},
	}
	winKeys := map[string][]uintptr{
		"emoji": {vkWin, 0xBE}, "snapleft": {vkWin, 0x25}, "snapright": {vkWin, 0x27}, "desktop": {vkWin, 'D'},
		"taskview": {vkWin, 0x09}, "screenshot": {vkWin, vkShift, 'S'}, "clipboard": {vkWin, 'V'},
		"notifications": {vkWin, 'N'}, "start": {vkWin}, "project": {vkWin, 'P'},
	}
	if k, ok := winKeys[a]; ok {
		go func() {
			if h != 0 {
				ui(func() { forceForeground(h) })
				time.Sleep(90 * time.Millisecond)
			}
			keyTap(k...)
		}()
		return
	}
	if h == 0 {
		return
	}
	switch a {
	case "close":
		pPostMessageW.Call(h, wmClose, 0, 0)
		return
	case "minimize":
		pShowWindow.Call(h, swMinimize)
		return
	case "maximize":
		if z, _, _ := pIsZoomed.Call(h); z != 0 {
			pShowWindow.Call(h, swRestore)
		} else {
			pShowWindow.Call(h, swMaximize)
		}
		return
	case "quit":
		exe := strings.ToLower(windowExe(h))
		for _, w := range snapshotWindows() {
			if strings.ToLower(w.exe) == exe {
				pPostMessageW.Call(w.H, wmClose, 0, 0)
			}
		}
		return
	case "hideothers":
		for _, w := range snapshotWindows() {
			if w.H != h && !w.Min {
				pShowWindow.Call(w.H, swShowMinNoActive)
			}
		}
		return
	case "showall":
		for _, w := range snapshotWindows() {
			if w.Min {
				pShowWindow.Call(w.H, swShowNoActivate)
			}
		}
		ui(func() { forceForeground(h) })
		return
	}
	if k, ok := keys[a]; ok {
		go func() {
			ui(func() { forceForeground(h) })
			time.Sleep(90 * time.Millisecond)
			keyTap(k...)
		}()
	}
}

// ---------- Paieška (Spotlight) ----------

type Result struct {
	Type  string `json:"type"` // app, setting, file, cmd, calc, web
	Title string `json:"title"`
	Sub   string `json:"sub,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Glyph string `json:"glyph,omitempty"`
	ID    string `json:"id,omitempty"`
	Path  string `json:"path,omitempty"`
	Thumb bool   `json:"thumb,omitempty"`
	score int
}

type settingEntry struct {
	title, id, glyph string
	words            string
}

var settingEntries = []settingEntry{
	{"Išvaizda", "amber:appearance", "appearance", "tema tamsi šviesi spalva akcentas dark light"},
	{"Darbalaukis ir dokas", "amber:dock", "dock", "dokas užduočių juosta taskbar dock dydis"},
	{"Ekrano užsklanda", "amber:wallpaper", "wallpaper", "fonas paveikslėlis wallpaper"},
	{"Meniu juosta", "amber:menubar", "menubar", "laikrodis data baterija"},
	{"Garsas", "amber:sound", "sound", "garsumas volume garsiakalbiai"},
	{"Ekranas", "amber:display", "display", "šviesumas ryškumas brightness ekranas raiška"},
	{"Wi‑Fi", "amber:wifi", "wifi", "tinklas internetas wifi wlan"},
	{"Bluetooth", "amber:bluetooth", "bluetooth", "ausinės bluetooth"},
	{"Baterija", "amber:battery", "battery", "energija maitinimas baterija"},
	{"Klaviatūra ir paieška", "amber:keyboard", "keyboard", "klavišai spartieji hotkey kalba"},
	{"Apie šį kompiuterį", "amber:about", "about", "informacija procesorius atmintis sistema"},
	{"Windows naujinimas", "ms-settings:windowsupdate", "update", "update atnaujinimai"},
	{"Programos ir funkcijos", "ms-settings:appsfeatures", "apps", "pašalinti programas uninstall"},
	{"Spausdintuvai ir skaitytuvai", "ms-settings:printers", "printer", "printer spausdinti"},
	{"Pelė ir jutiklinė planšetė", "ms-settings:mousetouchpad", "mouse", "touchpad pelė"},
	{"Data ir laikas", "ms-settings:dateandtime", "clock", "laikas laiko juosta"},
	{"Kalba ir regionas", "ms-settings:regionlanguage", "language", "kalba klaviatūra"},
	{"Pranešimai", "ms-settings:notifications", "bell", "pranešimai notifications"},
	{"Privatumas ir sauga", "ms-settings:privacy", "lock", "privatumas"},
	{"Saugykla", "ms-settings:storagesense", "disk", "diskas vieta storage"},
	{"Paskyros", "ms-settings:yourinfo", "user", "slaptažodis paskyra"},
	{"Valdymo skydas", "control.exe", "control", "control panel"},
	{"Užduočių tvarkytuvė", "taskmgr.exe", "activity", "task manager procesai"},
}

var commands = []settingEntry{
	{"Užrakinti ekraną", "cmd:lock", "lock", "lock užrakinti"},
	{"Užmigdyti", "cmd:sleep", "moon", "sleep miegas"},
	{"Paleisti iš naujo", "cmd:restart", "restart", "restart perkrauti"},
	{"Išjungti kompiuterį", "cmd:shutdown", "power", "shutdown išjungti"},
	{"Ištuštinti šiukšlinę", "cmd:emptytrash", "trash", "šiukšlinė trash"},
	{"Rodyti darbalaukį", "cmd:desktop", "desktop", "desktop darbalaukis"},
	{"Ekrano nuotrauka", "cmd:screenshot", "camera", "screenshot nuotrauka"},
}

func spotlightSearch(q string) []Result {
	q = strings.TrimSpace(q)
	var out []Result
	if q == "" {
		return out
	}
	if v, ok := calc(q); ok {
		out = append(out, Result{Type: "calc", Title: fmtNumber(v), Sub: q + " =", Glyph: "calc", score: 2000})
	} else if ans, sub, ok := convertUnits(q); ok {
		out = append(out, Result{Type: "calc", Title: ans, Sub: sub, Glyph: "calc", score: 2000})
	}
	for _, a := range append(append([]App(nil), builtinApps...), allApps()...) {
		if a.ID == "amber:search" {
			continue
		}
		if s := matchScore(a.Name, q); s > 0 {
			out = append(out, Result{Type: "app", Title: a.Name, Sub: "Programa", Icon: iconURL("app", a.ID), ID: a.ID, score: s + 100})
		}
	}
	for _, e := range append(append([]settingEntry(nil), settingEntries...), commands...) {
		s := matchScore(e.title, q)
		if s == 0 && len(q) >= 3 && strings.Contains(fold(e.words), fold(q)) {
			s = 300
		}
		if s > 0 {
			t := "setting"
			sub := "Nustatymai"
			if strings.HasPrefix(e.id, "cmd:") {
				t, sub = "cmd", "Veiksmas"
			}
			out = append(out, Result{Type: t, Title: e.title, Sub: sub, Glyph: e.glyph, ID: e.id, score: s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	if len(out) > 12 {
		out = out[:12]
	}
	home, _ := windows.KnownFolderPath(windows.FOLDERID_Profile, 0)
	for _, f := range searchIndex(q, 14) {
		sub := filepath.Dir(f.Path)
		if home != "" && strings.HasPrefix(strings.ToLower(sub), strings.ToLower(home)) {
			sub = "~" + sub[len(home):]
		}
		t := "file"
		if f.Dir {
			t = "folder"
		}
		out = append(out, Result{Type: t, Title: f.Name, Sub: sub, Icon: f.Icon, Path: f.Path, Thumb: f.Thumb})
	}
	out = append(out, Result{Type: "web", Title: "Ieškoti internete: „" + q + "“", Sub: webEngineName(), Glyph: "globe", ID: q})
	return out
}

func webEngineName() string {
	switch getConfig().SearchWeb {
	case "bing":
		return "Bing"
	case "duckduckgo":
		return "DuckDuckGo"
	}
	return "Google"
}

func webSearchURL(q string) string {
	e := url.QueryEscape(q)
	switch getConfig().SearchWeb {
	case "bing":
		return "https://www.bing.com/search?q=" + e
	case "duckduckgo":
		return "https://duckduckgo.com/?q=" + e
	}
	return "https://www.google.com/search?q=" + e
}

// runResult opens a Paieška result.
func runResult(typ, id, path, q string) {
	ui(func() {
		if sp := winByName["spotlight"]; sp != nil {
			sp.hide()
		}
	})
	allowFg()
	switch typ {
	case "app":
		launchApp(id)
	case "file":
		shellOpen(path, "")
	case "folder":
		p := path
		ui(func() { openAppWindow("finder", p) })
	case "reveal":
		revealInExplorer(path)
	case "setting":
		if strings.HasPrefix(id, "amber:") {
			pane := strings.TrimPrefix(id, "amber:")
			ui(func() { openAppWindow("settings", pane) })
		} else {
			shellOpen(id, "")
		}
	case "cmd":
		switch id {
		case "cmd:emptytrash":
			ui(emptyTrash)
		case "cmd:desktop":
			appMenuAction("desktop")
		case "cmd:screenshot":
			go func() {
				time.Sleep(250 * time.Millisecond)
				keyTap(vkWin, vkShift, 'S')
			}()
		default:
			go powerAction(strings.TrimPrefix(id, "cmd:"))
		}
	case "web":
		shellOpen(webSearchURL(id), "")
	}
}

func netInterfaces() (bool, error) {
	var size uint32 = 15000
	for i := 0; i < 3; i++ {
		buf := make([]byte, size)
		aa := (*windows.IpAdapterAddresses)(unsafePtr(&buf[0]))
		err := windows.GetAdaptersAddresses(0, 0, 0, aa, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err != nil {
			return false, err
		}
		for a := aa; a != nil; a = a.Next {
			if a.IfType != 6 || a.OperStatus != windows.IfOperStatusUp {
				continue
			}
			d := strings.ToLower(windows.UTF16PtrToString(a.Description))
			if strings.Contains(d, "virtual") || strings.Contains(d, "hyper-v") || strings.Contains(d, "vmware") ||
				strings.Contains(d, "virtualbox") || strings.Contains(d, "tap-") || strings.Contains(d, "vpn") ||
				strings.Contains(d, "loopback") || strings.Contains(d, "bluetooth") {
				continue
			}
			return true, nil
		}
		return false, nil
	}
	return false, nil
}
