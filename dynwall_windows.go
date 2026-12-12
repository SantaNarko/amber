package main

import (
	"sync"
	"time"
)

var (
	dynMu   sync.Mutex
	dynLast string
)

func dynamicWallLoop() {
	for {
		applyDynamicWall(false)
		time.Sleep(time.Minute)
	}
}

// applyDynamicWall sets the wallpaper for this hour when "changes through the day" is on.
func applyDynamicWall(force bool) {
	if !getConfig().DynamicWall {
		return
	}
	id := wallForHour(time.Now().Hour())
	dynMu.Lock()
	same := id == dynLast
	dynMu.Unlock()
	if same && !force {
		return
	}
	p := amberWallpaper(id)
	if p == "" || !setWallpaper(p) {
		return
	}
	dynMu.Lock()
	dynLast = id
	dynMu.Unlock()
	checkWallpaper()
}
