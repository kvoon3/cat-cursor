# Cat Cursor on mygo — architecture and verification record

Port of the Swift/Metal app in `../Sources` to one Go native-UI app on
`github.com/egoist/mygo` v1.0.0-beta.16. Windows 11 is verified on the
development machine; macOS and Linux build from the same tree and fall
back to the portable platform implementation.

## Ownership (one owner per piece of state)

| State | Owner | Lives on | Notes |
|---|---|---|---|
| Prefs + custom styles + selection | `Model` | main thread | persisted to `settings.json` / `styles.json` |
| Live cursor runtime (follower, animator, dot, yarn, window bounds) | `Overlay` | main thread, `ui.OnFrame` loop on the cat window | reads `Model` each frame |
| Studio view state | `Studio` signals | main thread | writes through `Model`; `SyncFromModel` pulls state back |
| OS input counters (clicks, scroll, keys, volume) | `Platform` hooks | atomic counters | hooks never call UI; `Poll` consumes them per frame |
| Rendered stills / thumbnails / icons | `Still` + `Sticker` | pure functions + caches | always the CPU rasterizer |

Rules:
- Signals are written only in handlers / effects on the main thread. Background
  goroutines post via `ui.Context.Post` or `Window.Update`.
- Platform hooks only bump atomics; `Follower`, `Animator`, `Rig`, `Yarn` and
  `Overlay.frame` stay deterministic with scripted `MouseSample`s.
- `Model`, `Follower`, `Animator`, `Rig`, `Yarn` use only the standard library.

## File map

Core (stdlib only):
- `style.go` — `Style`, `Animal`, `Pattern`, `Accessory`, `Builtins`, `RandomStyle`, hex helpers
- `pose.go` — `V2`/`V3`, `Act`, `Pose`, `EyeMode`, `Animator`
- `rig.go` — `Prim`, `Uniforms`, `Part`, `RigFrame`, `BuildRig`
- `follower.go` — `MouseSample`, `Follower`
- `yarn.go` — yarn physics (`ScreenRect`, `Yarn`)
- `model.go` — `Model`, persistence, store folder, copy-on-write edits

Rendering:
- `shader.go` — Kage port of the `Renderer.swift` fragment shader (48 prims as uniform arrays)
- `raster.go` — float32 Go CPU rasterizer of the same math (stills, thumbnails, icons, goldens)
- `renderer.go` — `DrawCat` (GPU shader when accelerated, CPU bitmap otherwise, sticker for pictures)
- `effects.go` — speech bubble, Zzz, hearts, stars, tap marks, bones (`ui.Painter`)
- `sticker.go` — emoji / picture sticker bitmaps with 32-direction outline, live transforms
- `still.go` — `StillImage`, `StillHead`, `StillAppIcon`, `StillThumb`, `StillSheet`, `PNGEncode`

Runtime / shell:
- `platform.go` — `InputState`, `Platform` interface
- `platform_windows.go` — Win32: WH_MOUSE_LL/WH_KEYBOARD_LL hooks, GetCursorPos + DPI,
  transparent system cursor hide/restore, COM volume + volume-key fallback, foreground/menu heuristics
- `platform_other.go` — portable fallback (`mygo.Screen.CursorScreenPoint`, no global hooks)
- `sounds.go` — embedded `sounds/*.wav` decode + `Sounds.Play`
- `overlay.go` — `Overlay`: cat window, dot window, frame loop, scripted selftest
- `yarnwin.go` — yarn window, input region, painter ball
- `tray.go` — dynamic tray menu (toggle, Style submenu with thumbnails, yarn, sounds, Customize, Quit)
- `icons.go` — cached tray icon, app icon and menu icon PNGs from the CPU stills
- `main.go` — CLI flags, single instance, hotkey, tray, Studio window, lifecycle
- `selftest.go` — `--logictest` checks, scripted pointer for `--selftest`

Studio:
- `studio.go` — window view: header, body (stage + panel), gallery, delete confirmation
- `studio_stage.go` — animated clipped preview, drag-to-turn, Show bones, 16 act pills
- `studio_style.go` — style editor and cursor settings panels; async thumbnail/head caches

Tests: `core_test.go`, `render_test.go`, `sounds_test.go`, `platform_windows_test.go`,
`shell_test.go`, `ui_test.go`.

## Rendering

Coordinate note: screen points (pointer, follower Pos, window positions) are
y-down as mygo/Win32 use them, while the rig, canvas and shader stay y-up as in
Swift. `Follower` flips at that boundary: `wanted = atan2(-dy/0.62, dx)`, and
`pawOffset` flips the ground projection's y (`1 - g.Y*k`). `catWindowGeometry`
places the window top-left at `pos - (OriginU.x, CanvasH - OriginU.y) * k`, so
the canvas ground point (OriginU.y above the bottom, i.e. CanvasH-OriginU.y
below the top) lands on the feet.

1. `BuildRig` produces the original `RigFrame`: prims (capsule SDFs, 5 vec4 each),
   the 15 vec4 uniform slots, head/ear/paw anchors and bone polylines.
2. Live overlay and Studio preview draw through `ui/shader` (Kage compiled to
   D3D11/Metal/Vulkan): flattened `PA/PB/PSH/PUP/PINFO [48]vec4` + `Count` + `View`,
   uniforms pushed per frame with one persistent `*shader.Values` (zero alloc).
   Shader coords: `p = vec2(pos.x, rectSize().y - pos.y) / scale`,
   `scale = rectWidth/240` DIPs, `aa = 1.3/(scale*pixelScale())`.
3. Stills (thumbnails, head, app icon, sheet, goldens) use `raster.go`, a float32
   port of the same per-pixel math: deterministic, transparent RGBA, ~60 ms per
   142×142 thumbnail. `ui.RenderDraw` + the shader interpreter matches it within
   1/255 but is ~1.25 s per thumbnail (only effects layers in stills use it, with
   a black/white double pass to recover alpha).
4. Effects are vector overlays after the shader in canvas coordinates mapped to
   the element rect; bones when toggled on non-picture styles.
5. Sticker characters (emoji / user picture) replace the rig: bitmap + outline
   generated once per style key, transformed per act like `CatView.drawSticker`.

## Platform

```go
type InputState struct {
    Mouse        MouseSample // P in screen DIPs; held; clicks/scroll since last Poll; Volume on change; Busy; Small
    TypingEvents uint64      // cumulative key-down count
    CursorArrow  bool        // system cursor is the plain arrow
}
type Platform interface {
    Poll(now time.Time) InputState // consumes click/scroll/volume events; slow checks internally (~5 Hz)
    KeepCursorHidden(hidden bool)  // called every frame; hide/show the system arrow safely
    Shutdown()                     // unhook threads, restore cursor, idempotent
}
func NewPlatform() Platform
```

`platform_windows.go` implements the Win32 mechanisms proven by the feasibility
probe (see below). `platform_other.go` (`//go:build !windows`) polls
`mygo.Screen.CursorScreenPoint()` and reports no global clicks/keys/volume/hide:
the cat still follows the pointer and animates from time and idle; a native
macOS/Linux input layer is future work.

## Verified feasibility findings

- **Overlay windows (F1)**: `Frameless, Transparent, AlwaysOnTop, DisableFocus,
  SkipTaskbar, DisableResize, DisableMinimize/Maximize/Close/FullScreen,
  DisableShadow, IgnoreMouseEvents: true` with root
  `ui.Current().Root().Style(s.Background(s.Transparent))` composites cleanly on
  Windows (CapturePage keeps alpha). **Never set `DisableMove`** — it makes
  `SetPosition`/`SetBounds` silent no-ops. Moving + repainting from `ui.OnFrame`
  holds display rate. Yarn window: `IgnoreMouseEvents:false` + `SetInputRegion`
  (window-local DIPs, works with `DisableFocus`). Show is inactive; windows have
  no taskbar/Alt-Tab entry; hidden windows keep the app alive.
- **Shader (F2)**: Kage has no structs/ternaries; dynamic uniform-array indexing,
  variable-bound loops, `atan2`, reversed `smoothstep`, `int()` casts work.
  Measured 0.50 ms median frame on the AMD iGPU (p95 1.1 ms); GPU vs CPU reference
  differs only on 1-px AA edges; prefetched pipeline cache ~18 ms warm.
- **Win32 input (F3)**: `WH_MOUSE_LL` (14) / `WH_KEYBOARD_LL` (13) on
  `LockOSThread` goroutines with atomic counters; `GetAsyncKeyState & 0x8000` for
  held buttons; raw `GetCursorPos` + monitor DPI (DIPs) at 60 Hz; mid-hook
  timing needs `QueryPerformanceCounter`. Hide arrow via transparent
  `CreateCursor` + `SetSystemCursor(OCR_NORMAL)`, restore with
  `SystemParametersInfo(SPI_SETCURSORS)`; hidden state survives crashes, so
  startup self-heals with `SPI_SETCURSORS`. COM `IAudioEndpointVolume` works in
  pure Go (this VM has no render endpoint → volume-key fallback loudness 0.7).
  Menu open: `FindWindowW("#32768")` + `IsWindowVisible`; foreground exe change
  drives the busy/waiting animation.
- **Shell (F4)**: tray `OnMenuWillOpen` + `SetMenu(buildMenu())`; Windows
  left-click fires only `OnClick` → call `PopUpMenu` there; `NewMenuIcon(png, t)`
  wants PNG ≥32×32; global shortcut `CmdOrCtrl+Alt+C` inside `WhenReady`
  (main-thread callback); `RequestSingleInstanceLock` + `OnSecondInstance`;
  built-in WAV decode (~0.5 ms per file) and overlapping `NewPlayer().Play()`;
  `SetOpenAtLogin/OpenAtLogin` (HKCU Run); `go tool mygo build` embeds
  `resources/icon.png`; darwin/linux cross-compile.
- **Studio widgets (F5)**: `ui.ColorWell` for swatches, `ui.ColorPicker` is the
  full inline panel; `ui.Slider(*Signal[float64], lo, hi)`, `ui.Select`, `ui.Segmented`,
  `ui.TextInput(...).MaxLength(10)`, `ui.For` keyed galleries with
  `ui.NewBitmap`/`ui.Image(...).Fit(ui.Cover)` + `bitmap.Update`, `s.Wrap(true)`
  pill rows, `ui.ScrollView().Style(s.Grow(1))` in a fixed-height column,
  `ui.AlertDialog`, `ui.OnPointer`, `ui.OnFrame`, `p.Transform`, halo text via
  `ui.TextStroke` + `p.TextSpans`. Tester cannot pointer-drag sliders; test via
  signals/keyboard.

## Verification log (Windows 11, 1920×1080 @100%, AMD Radeon iGPU)

| Check | Command | Result |
|---|---|---|
| Format / static | `gofmt -l .`; `CGO_ENABLED=0 go vet ./...`; `go tool mygo vet .` | clean |
| Unit + UI tests | `CGO_ENABLED=0 go test ./...` | ok (~2.3 s): core/self-test logic, model, rig, yarn, raster goldens, shader compile, platform hook-callback units, shell helpers, Studio tester |
| Logic CLI | `CatCursor.exe --logictest` | 37 PASS, exit 0 |
| Cross-compile | `GOOS=darwin GOARCH=arm64 go build`; `GOOS=linux GOARCH=amd64 go build` | ok |
| Production build | `go tool mygo build` | `build/windows-amd64/Cat Cursor.exe` 14.6 MB + NSIS installer 5.1 MB |
| Visual parity | `render.out` stills vs `../docs/characters.png`, `../docs/reactions.png` | 12 characters + 10 reactions match |
| Studio | `--snapshot` (+ `--cursortab`) `CapturePage` | layout, thumbnails, ColorWells, cursor settings verified |
| Live overlay script | `--selftest <dir>` with external desktop capture (20 frames) | exit 0 in 10.6 s; cat tracks scripted pointer over a real window, clean transparency |
| Real cursor tracking | `--background --quit-after 4` + moved pointer to (1100,520) | dot centred at pointer; cat feet at (1080.4,525.8) ≈ resting target; exit 0 |
| Cursor hide/restore | `--background --quit-after 5` + `GetIconInfo` mask check | before `hbmColor=True ff=0.76`; during `hbmColor=False` (transparent); after `hbmColor=True ff=0.76`; no leftovers |
| Yarn | `--background --yarn --quit-after 3` | ball rendered next to cat over real desktop; exit 0 |
| Platform live hook test | `CATCURSOR_OS_TESTS=1 go test -run TestHooksLive` | wheel event through WH_MOUSE_LL, cursor hide/restore, Shutdown |
| Studio theme | hidden `--snapshot` (`studio-light.png`) | light theme + gold accent forced regardless of desktop dark mode: white fields, gold switch/slider, light segmented control |
| Tray menu | isolated second instance (`CATCURSOR_APP_NAME`, `-tags automation`) driven by `mygo-automation` | `trays` lists icon with menu; `tray-menu` shows Turn On / Style (12 radio + icons) / Yarn disabled / Sound Effects checked / Customize… / Quit; `tray Style Marmalade` → `selected:"marmalade"`; `tray "Sound Effects"` → `sounds:false`; `tray "Quit Cat Cursor"` exits cleanly |

Not verified here: audible sound (VM has no WASAPI endpoint; decode/play path
tested), a literal pointer click on the tray icon opening the menu (menu
registration and item callbacks verified via mygo-automation; left/right click
paths follow mygo's trayMessage → MenuWillOpen/PopUpMenu), yarn drag/right-click
interaction through the real input region (region mechanism proven in F1),
multi-monitor / DPI ≠ 100% coordinates, and macOS/Linux runtime behavior.

Studio appearance: the window locks `ui.LightTheme().WithAccent(colGold)` and
the app forces `mygo.Theme.SetSource(mygo.ThemeLight)`, mirroring the SwiftUI
original's `.preferredColorScheme(.light)` and `.tint(gold)` so controls never
inherit a dark desktop theme on top of the light page and card colors.
