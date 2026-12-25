# Cat Cursor — Go port on mygo

Cat Cursor rebuilt as one native-UI Go app on
[mygo](https://mygo.run) (`github.com/egoist/mygo` v1.0.0-beta.16), the
cross-platform desktop framework. The macOS Swift/Metal app in `../Sources`
remains the reference; this module is the portable implementation.

It keeps the 12 built-in characters, the customize window, the 16 reactions
(click, drag, scroll, volume, shakes, app opening, sitting and sleeping), the
ball of yarn, sound effects with a switch and volume, the menu-bar/tray menu
with style thumbnails, the global shortcut, and custom styles/pictures.

## Run

```sh
cd mygo
go run .               # opens the Studio; the cat follows your pointer
go run . --background  # start in the tray only (the cat still runs)
```

Requirements: Go 1.27.3 or later. No Bun, no Node, no cgo, no Xcode.

## Build

```sh
go build -o CatCursor.exe .
go tool mygo build     # build/windows-amd64/Cat Cursor.exe + NSIS installer
```

`resources/icon.png` (1024×1024) is embedded into the exe by `mygo build`.
Cross-compiles from any OS: `GOOS=darwin GOARCH=arm64 go build`,
`GOOS=linux GOARCH=amd64 go build`.

## Test

```sh
CGO_ENABLED=0 go test ./...   # core logic (ported Swift SelfTest), render goldens, UI tester
go tool mygo vet .            # MyGo native-UI checks
```

CLI helpers used for verification:

| Flag | What it does |
|---|---|
| `--logictest` | runs the scripted follower/model/style checks, prints PASS/FAIL, exits 0/1 |
| `--selftest <dir>` | plays the scripted pointer on screen and saves overlay frames (set `CATCURSOR_SHOTS=0` to run the script without the slow CPU-raster captures) |
| `--snapshot <path>` | opens Studio, waits for thumbnails, saves a `CapturePage` PNG and quits (`--cursortab` selects the Cursor tab) |
| `--background` | don't open Studio at launch |
| `--yarn` | toss the yarn at start (debug/verification) |
| `--quit-after <s>` | quit cleanly after N seconds (verification) |
| `--icon <px> <path>` | write the app icon PNG |
| `--sheet <path>` | write the full pose/style sheet PNG |

Dev helpers:

- `go build -tags automation .` includes mygo's automation plugin so
  `mygo-automation` can list windows, trays and menus of the running app.
- `CATCURSOR_APP_NAME=<name>` gives an instance its own single-instance key
  and mygo data folder, so a test instance can run beside a live one.
- `--snapshot` skips the single-instance lock, tray and hotkey and renders the
  Studio hidden, so it can capture a window while an instance keeps running.

## Data

Settings and custom styles live in `%AppData%\Cat Cursor` (macOS/Linux:
the platform config dir), overridable with `CATCURSOR_DIR`:

- `settings.json` — selected style, enabled, size, opacity, hidePointer,
  showDot, hideTyping, naps, sounds, soundVolume
- `styles.json` — custom styles; the JSON shape matches the Swift app's
  `Codable` `Style` (camelCase keys, animal/accessory raw strings, pattern int)
- user pictures copied beside them

## Platform status

| | Windows 11 | macOS / Linux |
|---|---|---|
| Overlay cat, dot, yarn, Studio, tray, hotkey, audio decode/play, login item, build | verified on this machine | build + portable fallback |
| Global mouse/keyboard hooks, cursor hiding, system volume, foreground/menu detection | implemented with Win32 (`platform_windows.go`) | fallback: follows the pointer via `mygo.Screen`, no global clicks/keys/volume/hide |

On Windows the port maps the original Control-Option-Command-C to
`Ctrl+Alt+C` (`CmdOrCtrl+Alt+C`). The tray menu opens on left click (rebuilt
each time it opens) and on right click natively; on Windows 11 new tray icons
start in the notification-area overflow unless pinned. The Studio is always
light with a gold accent, like the macOS original, whatever the desktop theme.

## Notes and limitations

- The renderer is a faithful port of the Metal SDF shader, now a Kage shader
  compiled to the platform's GPU API (Direct3D 11 here), with a matching Go CPU
  rasterizer for thumbnails, icons, sheets and golden tests.
- Sound effects decode and play through mygo's `audio` package; this dev machine
  has no active audio output endpoint, so audible playback was not verified here.
- Custom "picture" styles support PNG, JPEG, GIF, WebP and TIFF; HEIC is not
  decoded and falls back to the emoji.
- Speech-bubble / Zzz text uses Comic Sans MS (with a bold weight) where macOS
  used Chalkboard SE; emoji come from the platform's emoji font.
- Multi-monitor / non-100% DPI coordinate handling is implemented but was only
  exercised on the single 1920×1080 @100% display.

See [ARCHITECTURE.md](ARCHITECTURE.md) for state ownership, contracts,
verified feasibility findings and the verification log.
