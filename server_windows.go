package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed web
var webFS embed.FS

var (
	token    string
	srvPort  int
	sseMu    sync.Mutex
	sseConns = map[chan []byte]bool{}
)

var pageTitles = map[string]string{
	"finder":    "Failai",
	"settings":  "Nustatymai",
	"bar":       "Amber meniu juosta",
	"dock":      "Amber dokas",
	"launchpad": "Programos",
	"spotlight": "Paieška",
}

func urlQueryEscape(s string) string { return url.QueryEscape(s) }

func pageURL(page string, ww *WebWin) string {
	blur := 0
	if ww.blur {
		blur = 1
	}
	return fmt.Sprintf("http://127.0.0.1:%d/ui/%s.html?t=%s&w=%s&blur=%d&b=%d", srvPort, page, token, url.QueryEscape(ww.name), blur, build)
}

func broadcast(typ string, data any) {
	b, _ := json.Marshal(map[string]any{"type": typ, "data": data})
	msg := []byte("data: " + string(b) + "\n\n")
	sseMu.Lock()
	for c := range sseConns {
		select {
		case c <- msg:
		default:
		}
	}
	sseMu.Unlock()
}

func startServer() error {
	var b [16]byte
	rand.Read(b[:])
	token = hex.EncodeToString(b[:])
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	srvPort = ln.Addr().(*net.TCPAddr).Port
	mux := http.NewServeMux()
	routes(mux)
	srv := &http.Server{Handler: guard(mux), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	return nil
}

// guard only lets our own pages (which know the token) in.
func guard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if host != "127.0.0.1" {
			http.Error(w, "forbidden", 403)
			return
		}
		t := r.URL.Query().Get("t")
		if t == "" {
			t = r.Header.Get("X-Amber")
		}
		if t != token {
			// assets referenced from our pages (css/js/svg) carry no token in
			// the URL but come with a Referer that has it
			ref, _ := url.Parse(r.Referer())
			if !(strings.HasPrefix(r.URL.Path, "/ui/") && ref != nil && ref.Query().Get("t") == token) {
				http.Error(w, "forbidden", 403)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func readBody(r *http.Request, v any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, v)
}

type req struct {
	ID      string   `json:"id"`
	IDs     []string `json:"ids"`
	H       string   `json:"h"`
	Path    string   `json:"path"`
	Paths   []string `json:"paths"`
	Name    string   `json:"name"`
	Dir     string   `json:"dir"`
	Dest    string   `json:"dest"`
	Move    bool     `json:"move"`
	Page    string   `json:"page"`
	Arg     string   `json:"arg"`
	Open    bool     `json:"open"`
	Pin     bool     `json:"pin"`
	Index   int      `json:"index"`
	What    string   `json:"what"`
	Action  string   `json:"action"`
	Q       string   `json:"q"`
	Level   *float64 `json:"level"`
	Mute    *bool    `json:"mute"`
	V       int      `json:"v"`
	Dark    bool     `json:"dark"`
	Profile string   `json:"profile"`
}

func post(mux *http.ServeMux, path string, f func(r req) any) {
	mux.HandleFunc(path, func(w http.ResponseWriter, hr *http.Request) {
		var r req
		if err := readBody(hr, &r); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res := f(r)
		if res == nil {
			res = map[string]any{"ok": true}
		}
		if err, ok := res.(error); ok {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, res)
	})
}

func parseH(s string) uintptr {
	v, _ := strconv.ParseUint(s, 10, 64)
	return uintptr(v)
}

func routes(mux *http.ServeMux) {
	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))
	mux.Handle("/ui/", http.StripPrefix("/ui/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct := mime.TypeByExtension(filepath.Ext(r.URL.Path)); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		files.ServeHTTP(w, r)
	})))

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		c := make(chan []byte, 64)
		sseMu.Lock()
		sseConns[c] = true
		sseMu.Unlock()
		defer func() {
			sseMu.Lock()
			delete(sseConns, c)
			sseMu.Unlock()
		}()
		w.Write([]byte(": hi\n\n"))
		fl.Flush()
		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()
		for {
			select {
			case m := <-c:
				w.Write(m)
				fl.Flush()
			case <-ping.C:
				w.Write([]byte(": ping\n\n"))
				fl.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		_, v := blurredWallpaper()
		arg := ""
		if n := r.URL.Query().Get("w"); n != "" {
			if a, ok := pendingArg.LoadAndDelete(n); ok {
				arg = a.(string)
			}
		}
		writeJSON(w, map[string]any{
			"config": getConfig(), "layout": getLayout(), "dark": isDark(), "wallV": v,
			"build": build, "hotkeyNote": hotkeyNote, "arg": arg, "user": os.Getenv("USERNAME"),
		})
	})

	mux.HandleFunc("/api/weather", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, getWeather())
	})
	mux.HandleFunc("/api/weather/places", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, findPlaces(r.URL.Query().Get("q")))
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		old := getConfig()
		c, err := updateConfig(b)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		applyConfig(old, c)
		writeJSON(w, c)
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"battery": battery(), "wifi": wifiState(false), "volume": getVolume(),
			"lang": keyboardLang(), "taskbar": tempTaskbar.Load(),
		})
	})
	mux.HandleFunc("/api/wifi", func(w http.ResponseWriter, r *http.Request) {
		s := wifiState(true)
		sort.SliceStable(s.Nets, func(i, j int) bool {
			if s.Nets[i].Connected != s.Nets[j].Connected {
				return s.Nets[i].Connected
			}
			if s.Nets[i].Known != s.Nets[j].Known {
				return s.Nets[i].Known
			}
			return s.Nets[i].Signal > s.Nets[j].Signal
		})
		writeJSON(w, s)
	})
	post(mux, "/api/wifi/connect", func(r req) any {
		if r.Profile == "" {
			shellOpen("ms-availablenetworks:", "")
			return nil
		}
		return map[string]any{"ok": wifiConnect(r.Profile)}
	})
	post(mux, "/api/wifi/disconnect", func(r req) any { wifiDisconnect(); return nil })
	post(mux, "/api/volume", func(r req) any {
		lv := -1.0
		if r.Level != nil {
			lv = *r.Level
		}
		m := -1
		if r.Mute != nil {
			m = 0
			if *r.Mute {
				m = 1
			}
		}
		setVolume(lv, m)
		return getVolume()
	})
	mux.HandleFunc("/api/brightness", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var q req
			readBody(r, &q)
			setBrightness(q.V)
		}
		writeJSON(w, map[string]any{"v": getBrightness()})
	})
	post(mux, "/api/theme", func(r req) any {
		setWindowsTheme(r.Dark)
		return nil
	})
	post(mux, "/api/power", func(r req) any { go powerAction(r.What); return nil })
	post(mux, "/api/lang/next", func(r req) any { nextKeyboardLang(); return nil })
	mux.HandleFunc("/api/sysinfo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, sysInfo()) })
	post(mux, "/api/open", func(r req) any { allowFg(); shellOpen(r.Path, ""); return nil })

	// dock
	mux.HandleFunc("/api/dock", func(w http.ResponseWriter, r *http.Request) {
		n, size := trashInfo()
		writeJSON(w, map[string]any{"items": dockItems(), "trash": map[string]any{"items": n, "size": size}})
	})
	post(mux, "/api/dock/activate", func(r req) any { activateItem(r.ID); return nil })
	post(mux, "/api/dock/focus", func(r req) any { focusWin(parseH(r.H)); return nil })
	post(mux, "/api/dock/new", func(r req) any { launchApp(r.ID); return nil })
	post(mux, "/api/dock/close", func(r req) any {
		for _, it := range dockItems() {
			if it.ID == r.ID {
				closeWins(it.Wins)
			}
		}
		return nil
	})
	post(mux, "/api/dock/pin", func(r req) any {
		c := getConfig()
		var p []string
		for _, id := range c.Pinned {
			if id != r.ID {
				p = append(p, id)
			}
		}
		if r.Pin {
			i := r.Index
			if i < 0 || i > len(p) {
				i = len(p)
			}
			p = append(p[:i], append([]string{r.ID}, p[i:]...)...)
		}
		b, _ := json.Marshal(map[string]any{"pinned": p})
		updateConfig(b)
		broadcast("config", getConfig())
		broadcast("windows", nil)
		return nil
	})
	post(mux, "/api/dock/reorder", func(r req) any {
		b, _ := json.Marshal(map[string]any{"pinned": r.IDs})
		updateConfig(b)
		broadcast("config", getConfig())
		return nil
	})
	post(mux, "/api/dock/reveal", func(r req) any {
		p := r.Path
		if p == "" {
			if a, ok := appByID(r.ID); ok && a.exe != "" {
				p = a.exe
			}
		}
		if p != "" {
			revealInExplorer(p)
		}
		return nil
	})

	// apps
	mux.HandleFunc("/api/apps", func(w http.ResponseWriter, r *http.Request) {
		apps := allApps()
		out := []map[string]any{}
		for _, a := range append([]App{builtinApps[0], builtinApps[2]}, apps...) {
			out = append(out, map[string]any{"id": a.ID, "name": a.Name, "icon": iconURL("app", a.ID)})
		}
		writeJSON(w, out)
	})
	post(mux, "/api/apps/launch", func(r req) any {
		launchApp(r.ID)
		ui(func() { showLaunchpad(false) })
		return nil
	})
	post(mux, "/api/apps/refresh", func(r req) any { go refreshCatalog(); return nil })

	mux.HandleFunc("/api/icon", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var b []byte
		for _, k := range []string{"app", "file", "ext", "dir"} {
			if v := q.Get(k); v != "" {
				if k == "app" && strings.HasPrefix(v, "amber:") {
					http.Redirect(w, r, "/ui/icons/"+strings.TrimPrefix(v, "amber:")+".svg?t="+token, 302)
					return
				}
				b = iconPNG(k, v)
				break
			}
		}
		if b == nil {
			http.Redirect(w, r, "/ui/icons/app.svg?t="+token, 302)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Write(b)
	})

	// wallpaper
	mux.HandleFunc("/api/wallblur", func(w http.ResponseWriter, r *http.Request) {
		b, _ := blurredWallpaper()
		if b == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(b)
	})
	mux.HandleFunc("/api/wallpapers", func(w http.ResponseWriter, r *http.Request) {
		var am []map[string]string
		for _, d := range wallDesigns {
			am = append(am, map[string]string{"id": d.ID, "name": d.Name})
		}
		writeJSON(w, map[string]any{"amber": am, "system": systemWallpapers(), "current": currentWallpaper()})
	})
	mux.HandleFunc("/api/wallpreview", func(w http.ResponseWriter, r *http.Request) {
		b := wallPreview(r.URL.Query().Get("id"))
		if b == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Write(b)
	})
	post(mux, "/api/wallpaper", func(r req) any {
		p := r.Path
		if r.ID != "" {
			p = amberWallpaper(r.ID)
		}
		if r.What == "pick" {
			done := make(chan string)
			go func() {
				lockedCOM(func() { done <- pickFile("Paveikslėliai|*.jpg;*.jpeg;*.png;*.bmp|Visi failai|*.*") })
			}()
			p = <-done
		}
		if p == "" {
			return map[string]any{"ok": false}
		}
		// choosing a wallpaper yourself turns off "changes through the day"
		if c := getConfig(); c.DynamicWall {
			old := c
			if nc, err := updateConfig([]byte(`{"dynamicWall":false}`)); err == nil {
				applyConfig(old, nc)
			}
		}
		return map[string]any{"ok": setWallpaper(p), "path": p}
	})

	// files
	mux.HandleFunc("/api/fs/places", func(w http.ResponseWriter, r *http.Request) {
		n, _ := trashInfo()
		writeJSON(w, map[string]any{"favorites": favorites(), "drives": drives(), "trash": n})
	})
	mux.HandleFunc("/api/fs/list", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		items, err := listDir(p, r.URL.Query().Get("hidden") == "1")
		res := map[string]any{"path": p, "items": items}
		if err != nil {
			res["error"] = friendlyErr(err)
		}
		if p != "" && p != "computer" {
			res["parent"] = parentOf(p)
			var free, total, tfree uint64
			freeSpace(p, &free, &total, &tfree)
			res["free"] = float64(free) / 1e9
		}
		writeJSON(w, res)
	})
	post(mux, "/api/fs/open", func(r req) any {
		allowFg()
		if !shellOpen(r.Path, "") {
			openWith(r.Path)
		}
		return nil
	})
	post(mux, "/api/fs/openwith", func(r req) any { openWith(r.Path); return nil })
	post(mux, "/api/fs/terminal", func(r req) any {
		allowFg()
		if err := hiddenCmdVisible("wt.exe", "-d", r.Dir); err != nil {
			c := exec.Command("powershell.exe", "-NoExit")
			c.Dir = r.Dir
			c.Start()
		}
		return nil
	})
	post(mux, "/api/fs/reveal", func(r req) any { revealInExplorer(r.Path); return nil })
	post(mux, "/api/fs/props", func(r req) any {
		p := r.Path
		ui(func() { shellVerb("properties", p) })
		return nil
	})
	post(mux, "/api/fs/rename", func(r req) any {
		np, err := renamePath(r.Path, r.Name)
		if err != nil {
			return fmt.Errorf("%s", friendlyErr(err))
		}
		return map[string]any{"ok": true, "path": np}
	})
	post(mux, "/api/fs/mkdir", func(r req) any {
		p, err := makeFolder(r.Dir)
		if err != nil {
			return fmt.Errorf("%s", friendlyErr(err))
		}
		return map[string]any{"ok": true, "path": p}
	})
	post(mux, "/api/fs/newtext", func(r req) any {
		p, err := makeTextFile(r.Dir)
		if err != nil {
			return fmt.Errorf("%s", friendlyErr(err))
		}
		return map[string]any{"ok": true, "path": p}
	})
	post(mux, "/api/fs/trash", func(r req) any {
		if err := fileOp(3, r.Paths, ""); err != nil {
			return err
		}
		broadcast("trash", nil)
		return nil
	})
	post(mux, "/api/fs/paste", func(r req) any {
		op := uint32(2)
		if r.Move {
			op = 1
		}
		if err := fileOp(op, r.Paths, r.Dest); err != nil {
			return err
		}
		return nil
	})
	mux.HandleFunc("/api/fs/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		writeJSON(w, map[string]any{"items": searchDir(q.Get("path"), q.Get("q"), 400)})
	})
	mux.HandleFunc("/api/file", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(p))); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		http.ServeContent(w, r, filepath.Base(p), st.ModTime(), f)
	})
	mux.HandleFunc("/api/thumb", func(w http.ResponseWriter, r *http.Request) {
		s, _ := strconv.Atoi(r.URL.Query().Get("s"))
		if s <= 0 || s > 512 {
			s = 256
		}
		b := thumbnail(r.URL.Query().Get("path"), s)
		if b == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "max-age=3600")
		w.Write(b)
	})
	mux.HandleFunc("/api/fs/text", func(w http.ResponseWriter, r *http.Request) {
		f, err := os.Open(r.URL.Query().Get("path"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(io.LimitReader(f, 96<<10))
		if !utf8.Valid(b) {
			// cut a broken rune at the end, then give up on binary files
			for len(b) > 0 && !utf8.Valid(b) && len(b) > 96<<10-4 {
				b = b[:len(b)-1]
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(b)
	})

	// windows, panels
	post(mux, "/api/window", func(r req) any {
		page, arg := r.Page, r.Arg
		ui(func() { openAppWindow(page, arg) })
		return nil
	})
	post(mux, "/api/launchpad", func(r req) any {
		o := r.Open
		ui(func() { showLaunchpad(o) })
		return nil
	})
	post(mux, "/api/spotlight", func(r req) any {
		ui(toggleSpotlight)
		return nil
	})
	post(mux, "/api/taskbar/toggle", func(r req) any {
		tempTaskbar.Store(!tempTaskbar.Load())
		ui(func() {
			applyTaskbar()
			relayout()
		})
		return map[string]any{"on": tempTaskbar.Load()}
	})
	post(mux, "/api/appmenu", func(r req) any { appMenuAction(r.Action); return nil })
	mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fresh") == "1" {
			writeJSON(w, checkAmberUpdate())
			return
		}
		writeJSON(w, lastAmberUpdate())
	})
	post(mux, "/api/update/install", func(r req) any {
		go installAmberUpdate()
		return map[string]any{"ok": true}
	})
	post(mux, "/api/quit", func(r req) any {
		go func() {
			time.Sleep(150 * time.Millisecond)
			quit()
		}()
		return nil
	})
	post(mux, "/api/islet", func(r req) any { return map[string]any{"ok": startIslet(true)} })
	mux.HandleFunc("/api/trash", func(w http.ResponseWriter, r *http.Request) {
		n, size := trashInfo()
		writeJSON(w, map[string]any{"items": n, "size": size})
	})
	post(mux, "/api/trash/empty", func(r req) any {
		done := make(chan bool)
		ui(func() { emptyTrash(); done <- true })
		<-done
		broadcast("trash", nil)
		return nil
	})

	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, spotlightSearch(r.URL.Query().Get("q")))
	})
	post(mux, "/api/search/run", func(r req) any { runResult(r.What, r.ID, r.Path, r.Q); return nil })
}

func friendlyErr(err error) string {
	s := err.Error()
	switch {
	case os.IsPermission(err) || strings.Contains(s, "Access is denied"):
		return "Neturite teisės pasiekti šio aplanko"
	case os.IsNotExist(err):
		return "Tokio aplanko nėra"
	}
	if i := strings.LastIndex(s, ": "); i > 0 {
		s = s[i+2:]
	}
	return s
}

func parentOf(p string) string {
	c := filepath.Clean(p)
	if len(c) <= 3 && strings.HasSuffix(c, `:\`) {
		return "computer"
	}
	d := filepath.Dir(c)
	if d == c {
		return "computer"
	}
	return d
}

func freeSpace(p string, free, total, tfree *uint64) {
	vol := filepath.VolumeName(p) + `\`
	pGetDiskFreeSpaceExW.Call(u16p(vol), uintptrOf(free), uintptrOf(total), uintptrOf(tfree))
}

func init() {
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".css", "text/css; charset=utf-8")
	mime.AddExtensionType(".svg", "image/svg+xml")
	mime.AddExtensionType(".webp", "image/webp")
	mime.AddExtensionType(".mp4", "video/mp4")
	mime.AddExtensionType(".mp3", "audio/mpeg")
	mime.AddExtensionType(".pdf", "application/pdf")
	log.SetFlags(log.Ltime)
}
