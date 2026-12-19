# Amber

**A Mac-style shell for Windows 10 and 11.** Start one program, `Amber.exe`, and Windows gets a menu bar, a Dock, Launchpad-style apps, Spotlight-style search, a Finder-style file browser and its own Settings — while it stays Windows underneath.

In English and Lithuanian ([lietuviškai](README.lt.md)).

![Weather in the menu bar](docs/weather.png)

## Download

Get **`Amber-Windows.zip`** from **[Releases](../../releases/latest)**, unzip it and run `Amber.exe`.

- If Windows says "Windows protected your PC", choose **More info → Run anyway** (the app is not code-signed).
- Amber needs the **Microsoft Edge WebView2 Runtime**, which Windows 10 / 11 almost always already has.
- **Quit:** amber drop menu (top left) → *Quit Amber*. The Windows taskbar comes back; a small watchdog brings it back even if Amber crashes.

## What you get

- **Menu bar** — the amber drop menu, the active app's name and menus (File, Edit, View, Window), Wi‑Fi, sound, battery, keyboard language, **weather**, clock and calendar, and a **Control Centre** (brightness, volume, dark mode)
- **Dock** — magnification, dots under running apps, drag to reorder, right-click menus, Trash
- **Apps** — every app on the computer full-screen, with search (like Launchpad)
- **Search** (`Alt + Space`) — apps, files, settings, a calculator, **unit conversion** and web search
- **Files** — sidebar, icon and list views, Quick Look (`Space`), rename (`F2`), copy, drag into folders
- **Settings** — appearance and accent colour, Dock, wallpapers (6 of Amber's own), sound, display, Wi‑Fi, battery, shortcuts, about this computer

### New in 1.2

- **Updates by itself** — Amber checks GitHub once a day; when there is a new version the amber menu shows *Update Amber…*, and *Settings → About → Check for Updates* checks right away. Amber downloads the new version, swaps it in and restarts.

### New in 1.1

- **English** — Amber follows the Windows language; change it in *Settings → General → Language*
- **Weather in the menu bar** — the temperature next to the clock, click it for a 5-day forecast. Pick your city in *Settings → Menu Bar* (data from [Open-Meteo](https://open-meteo.com), no account needed)
- **Hot corners** — rest the pointer in a screen corner to open Apps or Search, show the desktop, open Task View, lock the screen or open Settings (*Settings → Desktop & Dock*)
- **Wallpaper that changes through the day** — fog in the morning, the Baltic sea by day, amber in the evening, night after dark (*Settings → Wallpaper*)
- **Unit conversion in Search** — type `10 km in mi`, `30 c to f`, `5 kg to lb`, `100 km/h mph`, `2 gb in mb`, `90 min in h` … (length, weight, temperature, volume, speed, data, time, area)

![Settings](docs/settings.png)

## Islet

If `Islet.exe` ([Islet](https://github.com/Vakajank-cy/Islet-WinIsland), a Dynamic Island for Windows) is next to `Amber.exe` or in Downloads, Desktop or Documents, Amber can start it too: *Settings → General*.

## How it's built

Go + Win32 + WebView2, no Electron. The interface is HTML/CSS/JS in `web/`, embedded in the exe. Settings and data live in `%APPDATA%\Amber`.

Build from Linux or macOS with Go 1.24+: `./build.sh` (dependencies are in `third_party/`). Tests: `go test ./...`.

## License

[MIT](LICENSE) © 2026 Vakaris Jonas Jankauskas (Vakajank-cy)
