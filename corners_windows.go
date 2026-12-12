package main

import (
	"log"
	"time"
	"unsafe"
)

// Hot corners: rest the pointer in a corner of the main screen and an action runs.

var pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")

func hotCornerLoop() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("corners:", r)
		}
	}()
	t := time.NewTicker(50 * time.Millisecond)
	var inCorner string
	var since time.Time
	fired := false
	for range t.C {
		c := getConfig()
		if len(c.HotCorners) == 0 {
			continue
		}
		var p struct{ X, Y int32 }
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
		m := getLayout().Mon
		corner := cornerAt(p.X, p.Y, m.Left, m.Top, m.Right, m.Bottom)
		if corner != inCorner {
			inCorner, since, fired = corner, time.Now(), false
			continue
		}
		if corner == "" || fired || time.Since(since) < 280*time.Millisecond {
			continue
		}
		action := c.HotCorners[corner]
		if action == "" {
			continue
		}
		// not while dragging, and not over a full-screen game or video
		if l, _, _ := pGetAsyncKeyState.Call(0x01); l&0x8000 != 0 {
			continue
		}
		if fg, _, _ := pGetForegroundWindow.Call(); fg != 0 && !isOurs(fg) && isFullscreenWindow(fg) {
			continue
		}
		fired = true
		ui(func() { runCornerAction(action) })
	}
}

func runCornerAction(a string) {
	switch a {
	case "launchpad":
		lp := winByName["launchpad"]
		showLaunchpad(lp == nil || !lp.visible)
	case "spotlight":
		toggleSpotlight()
	case "desktop", "taskview":
		appMenuAction(a)
	case "lock":
		powerAction("lock")
	case "settings":
		openAppWindow("settings", "")
	}
}

func init() {
	onWeather = func(w Weather) { broadcast("weather", w) }
}
