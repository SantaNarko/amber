package main

import (
	"log"
	"os"
	"regexp"
	"sync"
	"time"
)

// Amber updates itself from GitHub Releases: a check once a day, the amber menu shows
// "Update Amber…" when there is a new version, and Settings → About can check by hand.

const amberVersion = "1.2.0"

var (
	updMu       sync.Mutex
	updLast     UpdateInfo
	updBusy     bool
	amberAsset  = regexp.MustCompile(`(?i)^Amber-Windows\.zip$`)
)

func checkAmberUpdate() UpdateInfo {
	info := checkForUpdate("Vakajank-cy/amber", amberVersion, amberAsset)
	if info.Error == "" {
		updMu.Lock()
		updLast = info
		updMu.Unlock()
		if info.Newer {
			broadcast("update", info)
		}
	}
	return info
}

func lastAmberUpdate() UpdateInfo {
	updMu.Lock()
	defer updMu.Unlock()
	return updLast
}

func updateLoop() {
	cleanupOldUpdate()
	time.Sleep(40 * time.Second)
	for {
		checkAmberUpdate()
		time.Sleep(12 * time.Hour)
	}
}

// installAmberUpdate downloads the new Amber.exe, swaps it in and starts it.
func installAmberUpdate() {
	updMu.Lock()
	if updBusy {
		updMu.Unlock()
		return
	}
	updBusy = true
	info := updLast
	updMu.Unlock()
	defer func() { updMu.Lock(); updBusy = false; updMu.Unlock() }()
	if !info.Newer || info.Asset == "" {
		info = checkAmberUpdate()
	}
	if !info.Newer || info.Asset == "" {
		broadcast("update-progress", map[string]any{"error": "no update"})
		return
	}
	last := -1
	next, err := downloadUpdate(info.Asset, "Amber.exe", func(f float64) {
		if p := int(f * 100); p != last && p%5 == 0 {
			last = p
			broadcast("update-progress", map[string]any{"p": p})
		}
	})
	if err != nil {
		log.Println("update:", err)
		broadcast("update-progress", map[string]any{"error": err.Error()})
		return
	}
	self, err := swapInUpdate(next)
	if err != nil {
		log.Println("update:", err)
		os.Remove(next)
		broadcast("update-progress", map[string]any{"error": err.Error()})
		return
	}
	broadcast("update-progress", map[string]any{"p": 100, "restart": true})
	restartAfterUpdate(self, nil)
	time.Sleep(300 * time.Millisecond)
	quit()
}
