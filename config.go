package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Config is everything the user can change in Nustatymai. It is saved as
// %APPDATA%\Amber\config.json.
type Config struct {
	Theme        string   `json:"theme"`        // "auto" | "light" | "dark"
	Accent       string   `json:"accent"`       // css colour
	Pinned       []string `json:"pinned"`       // app ids (AppsFolder ids or "amber:*")
	DockSize     int      `json:"dockSize"`     // icon size in css px
	Magnify      bool     `json:"magnify"`      // dock magnification
	MagnifySize  int      `json:"magnifySize"`  // max icon size when magnified
	DockAutoHide bool     `json:"dockAutoHide"` //
	DockRecents  bool     `json:"dockRecents"`  // show running, unpinned apps
	HideTaskbar  bool     `json:"hideTaskbar"`  // hide the Windows taskbar while Amber runs
	ShowSeconds  bool     `json:"showSeconds"`
	ShowDate     bool     `json:"showDate"`
	ShowBattery  bool     `json:"showBatteryPct"`
	ShowLang     bool     `json:"showLang"`
	SearchKey    string   `json:"searchKey"` // "alt+space" | "ctrl+space" | "alt+s"
	LaunchKey    string   `json:"launchKey"` // "alt+a" | ""
	SearchWeb    string   `json:"searchWeb"` // "google" | "bing" | "duckduckgo"
	Autostart    bool     `json:"autostart"`
	IsletPath    string   `json:"isletPath"`
	IsletStart   bool     `json:"isletStart"`
	Transparency bool     `json:"transparency"`
	Language     string   `json:"language"` // "auto" (same as Windows) | "lt" | "en"
	FinderView   string   `json:"finderView"`
	ShowHidden   bool     `json:"showHidden"`
	FirstRun     bool     `json:"firstRunDone"`

	// 1.1
	HotCorners  map[string]string `json:"hotCorners"`  // "tl" "tr" "bl" "br" → "", "launchpad", "spotlight", "desktop", "taskview", "lock", "settings"
	DynamicWall bool              `json:"dynamicWall"` // the wallpaper follows the time of day
	WeatherOn   bool              `json:"weatherOn"`
	WeatherCity string            `json:"weatherCity"`
	WeatherLat  float64           `json:"weatherLat"`
	WeatherLon  float64           `json:"weatherLon"`
}

// uiEnglish tells whether Amber speaks English: the setting, or Windows' own language when "auto".
func uiEnglish() bool {
	switch getConfig().Language {
	case "en":
		return true
	case "lt":
		return false
	}
	return !systemLithuanian()
}

func defaultConfig() Config {
	return Config{
		Theme:        "auto",
		Accent:       "#e8930c",
		Pinned:       []string{"amber:finder", "amber:launchpad"},
		DockSize:     50,
		Magnify:      true,
		MagnifySize:  78,
		DockRecents:  true,
		HideTaskbar:  true,
		ShowDate:     true,
		ShowBattery:  true,
		ShowLang:     true,
		SearchKey:    "alt+space",
		LaunchKey:    "",
		SearchWeb:    "google",
		Transparency: true,
		Language:     "auto",
		FinderView:   "icons",
		HotCorners:   map[string]string{"tl": "", "tr": "", "bl": "", "br": "desktop"},
		WeatherOn:    true,
		WeatherCity:  "Vilnius",
		WeatherLat:   54.6872,
		WeatherLon:   25.2797,
	}
}

var (
	cfgMu sync.Mutex
	cfg   = defaultConfig()
)

func dataDir() string {
	d := filepath.Join(os.Getenv("APPDATA"), "Amber")
	os.MkdirAll(d, 0o755)
	return d
}

func loadConfig() {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	b, err := os.ReadFile(filepath.Join(dataDir(), "config.json"))
	if err != nil {
		return
	}
	c := defaultConfig()
	if json.Unmarshal(b, &c) == nil {
		if c.DockSize < 32 || c.DockSize > 96 {
			c.DockSize = 50
		}
		if c.MagnifySize < c.DockSize {
			c.MagnifySize = c.DockSize
		}
		if c.MagnifySize > 128 {
			c.MagnifySize = 128
		}
		cfg = c
	}
}

func saveConfig() {
	cfgMu.Lock()
	b, _ := json.MarshalIndent(cfg, "", "  ")
	cfgMu.Unlock()
	p := filepath.Join(dataDir(), "config.json")
	tmp := p + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, p)
	}
}

func getConfig() Config {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	c := cfg
	c.Pinned = append([]string(nil), cfg.Pinned...)
	c.HotCorners = map[string]string{}
	for k, v := range cfg.HotCorners {
		c.HotCorners[k] = v
	}
	return c
}

// updateConfig applies a JSON patch (only the fields present) and saves.
func updateConfig(patch []byte) (Config, error) {
	cfgMu.Lock()
	c := cfg
	c.Pinned = append([]string(nil), cfg.Pinned...)
	err := json.Unmarshal(patch, &c)
	if err == nil {
		cfg = c
	}
	cfgMu.Unlock()
	if err == nil {
		saveConfig()
	}
	return getConfig(), err
}
