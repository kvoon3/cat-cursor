# Cat Cursor on mygo — architecture

Port of the Swift/Metal app in `../Sources` to one Go native-UI app on
`github.com/egoist/mygo` v1.0.0-beta.16. Windows is verified on the
development machine; macOS and Linux build from the same tree and fall
back to the portable platform implementation (see Platform below).

## Ownership (one owner per piece of state)

| State | Owner | Lives on | Notes |
|---|---|---|---|
| Prefs + custom styles + selection | `Model` | main thread | persisted to `settings.json` / `styles.json` |
| Live cursor runtime (follower, animator, dot, yarn, window bounds) | `Overlay` | main thread, driven by its own `ui.OnFrame` loop | reads `Model` each frame |
| Studio view state | `Studio` signals | main thread | writes through `Model`; refreshes from `Model.OnStyle` / `OnPrefs` via `Window.Update` |
| OS input counters (clicks, scroll, keys, volume) | `Platform` hooks | atomic counters | hooks never call UI; overlay reads per frame |
| Rendered stills / thumbnails / icons | `Still` + `Sticker` | pure functions + small caches | keyed by style content |

Rules:
- Signals are written only in handlers / effects on the main thread. Background
  goroutines (hooks, audio, dialogs) post via `Window.Update` or `ui.Context.Post`.
- Platform hooks only bump atomics; `Follower` and animation math stay pure and
  testable with scripted `MouseSample`s (same contract as `SelfTest.logic`).
- `Model`, `Follower`, `Animator`, `Rig`, `Yarn` depend only on the standard
  library, so logic tests run without a window or GPU.

## File map

Core (stdlib only):
- `style.go` — `Style`, `Animal`, `Pattern`, `Accessory`, `Builtins`, `RandomStyle`, hex helpers
- `pose.go` — `V2`/`V3`, `Act`, `Pose`, `EyeMode`, `Animator`
- `rig.go` — `Prim`, `Uniforms`, `Part`, `RigFrame`, `BuildRig`
- `follower.go` — `MouseSample`, `Follower`
- `yarn.go` — yarn physics (`ScreenRect`, `Yarn`)
- `model.go` — `Model`, persistence, store folder

Rendering:
- `shader.go` — Kage port of the `Renderer.swift` fragment shader
- `raster.go` — Go CPU rasterizer of the same math (stills, thumbnails, icons, goldens)
- `renderer.go` — `renderCat` (shader/raster), `drawSticker`, preview/overlay canvas element
- `effects.go` — speech bubble, Zzz, hearts, stars, tap marks, bones (`ui.Painter`)
- `sticker.go` — emoji / picture sticker bitmaps with outline
- `still.go` — `StillImage`, `Head`, `AppIcon`, `Thumb`, `Sheet`, PNG helpers

Runtime / shell:
- `platform.go` — `Platform` interface + `SystemState` read by the overlay
- `platform_windows.go` — Win32 hooks: cursor, mouse buttons/wheel, keyboard, volume, busy/menu heuristics, hide cursor
- `platform_other.go` — portable fallback (mygo `Screen` cursor, no global hooks)
- `sounds.go` — wav decode + `Sound.Play`, `Sounds.Name(act, animal)`
- `overlay.go` — `Overlay`: cat window, dot window, frame loop, script/selftest mode
- `yarnwin.go` — yarn window + `Paint` (input region, grab/throw)
- `tray.go` — tray icon + dynamic menu (`buildMenu`)
- `icons.go` — tray head PNG, app icon PNG
- `main.go` — CLI flags, wiring, single instance, hotkey, Studio window, quit

Studio:
- `studio.go` — window view: header, stage column, editor/cursor tabs, gallery
- `studio_stage.go` — preview stage element, act buttons (wrap flow)
- `studio_style.go` — style editor + cursor settings panels

Tests / harness:
- `core_test.go` — port of `SelfTest.logic`
- `render_test.go` — raster golden + shader compile + still comparisons
- `ui_test.go` — `ui.Tester` tests for Studio
- `selftest.go` — `--logictest`, `--selftest <dir>`, `--shot <dir>`, `--icon`, `--sheet`

## Rendering

The original draws everything in one Metal fragment shader over a 240x220
unit canvas: capsules (`Prim` = 5 vec4), smooth-min union, outline rim,
procedural patterns, face features, shadow and halo, premultiplied alpha.
The port keeps that geometry pipeline intact:

1. `BuildRig` produces the same `RigFrame` (prims + uniforms + anchor points + bones).
2. Live overlay and Studio preview draw via `ui/shader` (Kage) with the prims
   as uniform arrays (`PA`, `PB`, `PSH`, `PUP`, `PINFO`, `Count`) — GPU on D3D11/Metal/Vulkan.
3. Stills (thumbnails, tray/app icons, sheets, golden tests) use `raster.go`, a
   direct Go port of the same per-pixel math, so they run on any goroutine with
   no window and are deterministic.
4. Effects are vector overlays drawn after the shader with `ui.Painter` in
   canvas coordinates mapped into the element rect; stills reuse the same
   effects through `ui.RenderDraw`.
5. Sticker characters (emoji / user picture) replace the rig: bitmap + outline
   generated once per style, transformed per act like `CatView.drawSticker`.

Open details settled by the feasibility probes (fill in when reports land):
- Win32 hook mechanisms and cursor hiding method

### F4 — app shell

- Tray (in `WhenReady`): `mygo.NewTray(TrayOptions{ID, Icon: png, ToolTip})`; rebuild via
  `tray.OnMenuWillOpen(func(){ tray.SetMenu(buildMenu()) })`. Items: `MenuItemCheckbox` /
  `MenuItemRadio` + `Checked`, `Icon: mygo.NewMenuIcon(png32, template)`, `Disabled`,
  `mygo.Separator()`, `Role: mygo.RoleQuit`. Windows left-click only fires `OnClick`; call
  `tray.PopUpMenu()` there for menu-on-click (right-click opens the menu natively). Never
  call `PopUpMenu` re-entrantly from a menu Click handler.
- Global shortcut (inside `WhenReady`; panics before `App.Run`):
  `mygo.GlobalShortcut.Register("CmdOrCtrl+Alt+C", fn)` -> Ctrl+Alt+C on Windows, Cmd+Option+C
  on macOS; `Alt+Super+C` = Win+Alt+C. Callback on main thread; conflict returns error.
- Single instance: `if !mygo.App.RequestSingleInstanceLock() { return }` and
  `mygo.App.OnSecondInstance(func(args []string, workdir string){...})`.
- Audio: `audio.DecodeSound(wavBytes)` (WAV built in, ~0.5 ms per file);
  `snd.NewPlayer().SetVolume(v).Play()` overlaps freely from any goroutine; no App.Run needed.
  This dev VM reports `audio: no audio output` (no WASAPI endpoint) — playback path unverified aurally.
- Login item: `mygo.App.SetOpenAtLogin(bool)` / `OpenAtLogin()` / `WasOpenedAtLogin()` (HKCU Run).
- Paths: `mygo.App.Path(mygo.PathUserData)` = `%AppData%\<App.Name()>`; `SetPath` overrides;
  `CATCURSOR_DIR` env override handled in our Model.
- Lifecycle: tray-only app stays alive; close-to-tray = `win.OnClose` PreventDefault + Hide;
  quit order OnBeforeQuit -> OnClose(e.Quitting) -> OnWillQuit -> OnQuit; headless flags run
  before `App.Run` and `os.Exit`.
- Build: `go tool mygo build` -> `build/windows-amd64/<exe>` + NSIS installer, embeds
  `resources/icon.png`; `go build`; `GOOS=darwin GOARCH=arm64` and `GOOS=linux GOARCH=amd64`
  cross-compile; `go tool mygo vet .` clean. `win.SetIcon(png)` sets title/taskbar icon;
  `SetActivationPolicy(ActivationPolicyAccessory)` is a macOS-only no-op.

### F2 — shader port

- Kage has no structs/ternaries: flatten `Prim` into `var PA, PB, PSH, PUP, PINFO [48]vec4`,
  plus 15 `vec4` scalar uniforms + `Count int` + `Time float`. Dynamic uniform-array indexing,
  variable-bound `for`, `atan2`, `step`/`smoothstep` (reversed edges too), `fract`, `mix`,
  `int()` casts and short-circuit bools all work. Literals need `0.5`, not `.5`.
- Per-frame uniforms: one persistent `*shader.Values`; `vals.Floats(UPA, buf...)` over a
  reused `[192]float32` per array (0 allocs, ~1.2 µs for 5 arrays + scalars).
- Shader math: `p = vec2(pos.x, rectSize().y - pos.y) / scale`, `scale = rectWidth/240`
  (DIPs per unit); AA uses `pixelScale()` so `aa = 1.3 / (scale * pixelScale())`.
  Output premultiplied alpha; transparent root keeps alpha in `CapturePage()`.
- Measured: 0.50 ms median frame on D3D11 (p95 1.1 ms); cold GPU init ~212 ms first frame,
  ~18 ms warm cache. First cold frame may render on the CPU interpreter.
- Stills: hand-written Go rasterizer (port of the same math, float32) = 56–72 ms per
  142x142 thumbnail, 148–218 ms per 240x220 frame, deterministic, alpha-preserving.
  `ui.RenderDraw` + shader interpreter matches it within 1/255 but costs 1.25–1.9 s per
  thumbnail (golden tests only). `ui.Tester.Image()` / `RenderDraw` flatten alpha over white.
- Window sizing: a resizable frameless window loses 16x8 px to invisible borders; use
  `DisableResize: true` (and/or `UseContentSize`) so content == requested size.

## Probe findings (settled)

### F1 — overlay windows (Windows)

- Overlay options: `Frameless, Transparent, AlwaysOnTop, DisableFocus, SkipTaskbar,
  DisableResize, DisableMinimize, DisableMaximize, DisableClose, DisableFullScreen,
  DisableShadow, IgnoreMouseEvents: true, Width/Height, Position`, root
  `c.Root().Style(s.Background(s.Transparent))`. With `DisableFocus`, `Show()` is
  inactive; window stays above normal windows, no taskbar/Alt-Tab entry, no focus steal.
- **Never set `DisableMove`**: on Windows it makes `SetPosition`/`SetBounds` silent
  no-ops (SWP_NOMOVE on every SetWindowPos).
- `SetPosition`/`Bounds` are in DIPs (scale 1.0 verified; DPI≠1 / multi-monitor not).
  Moving + repainting from `ui.OnFrame` holds display rate (~0.5 ms work/frame);
  `OnFrame` pauses while hidden. Goroutine `SetPosition` is safe (hops to main).
- Click-through: `IgnoreMouseEvents: true` for cat/dot. Yarn: `IgnoreMouseEvents: false`
  + `win.SetInputRegion([]mygo.Rectangle{{X:8,Y:8,Width:48,Height:48}})` (window-local
  DIPs) works with `DisableFocus`; region flip latency ≤26 ms (re-assert after show).
- `CapturePage()` returns RGBA PNG with alpha preserved. `SetOpacity`, `Hide`,
  `ShowInactive`, `App.Quit` all work; hidden windows keep the app alive when
  `App.OnWindowAllClosed(func(){})` is registered.

### F5 — Studio widgets

- Widgets: `ui.Switch(sig, label)`, `ui.Checkbox`, `ui.Slider(*Signal[float64], min, max)`,
  `ui.Select(*Signal[string], items)`, `ui.Segmented(*Signal[int], labels...)`,
  `ui.TextInput(sig).MaxLength(10).Label(..)`, `ui.ColorPicker(*Signal[s.Color])`
  (`s.Hex` round-trips), `ui.Button(...).Disabled(...)`, `ui.PrimaryButton`,
  `ui.AlertDialog(open, title, msg, ui.AlertButton{...})`, `mygo.Dialog.Open(...)`.
- Gallery: `ui.For(items, key, row)` keyed by id; `ui.NewBitmap(rgba)` + `ui.Image(bmp).Fit(ui.Cover)`;
  refresh pixels with `bmp.Update(img)`; horizontal strip = `ui.Row` with `s.Overflow(s.ScrollX)`.
- Layout: panel column `s.Height(s.Fill)` + `ui.ScrollView().Style(s.Grow(1))`; wrapping pills =
  `ui.Row().Style(s.Wrap(true), s.GapX(6), s.GapY(6))`.
- Preview: `Element.Draw` + `ui.OnFrame` + `el.Repaint()`; `OnPointer` (Press/Move/Release,
  X/Y local, Button) for drag-to-turn. 436x400 redraw ≈ 0.5 ms paint + ~10 ms GPU present.
- Text: `p.ShapeText`/`p.Text` render color emoji; halo text via `ui.ShapeRichText([]ui.Span{{Text, Style: ui.TextStroke(4, white)}}, ...)` + `p.TextSpans`; `s.Font("Comic Sans MS")` available (no Chalkboard SE).
- Images in Draw: `p.Image(bmp, r, ui.FillBox)`, `p.ImageRegion(bmp, srcPx, dst, ui.ImageOptions{FlipX, FlipY})`,
  `p.Transform(ui.Rotation(deg)/ui.Scaling/Translation, fn)`.
- Tester: `ui.NewTester` clicks/types/drags; `tt.Image()`, `tt.Advance`, `tt.Stats()`,
  `tt.Untracked()`, `tt.StaticEffects()`; slider/color-picker popup not pointer-drivable in tester
  (use signals/keys in tests). `go tool mygo vet .` clean.

### F3 — Windows global input / system state

- Cursor: raw `GetCursorPos` (physical px, ~3 µs, no main-thread hop) at 60 Hz on a
  goroutine; convert px -> DIP with the monitor DPI (`GetDpiForMonitor`, 96 fallback) so
  screen points match mygo window positions. `mygo.Screen.CursorScreenPoint()` is DIPs but
  costs a main-thread roundtrip (~117 µs) — use it only outside the frame loop if at all.
- Mouse hook: `SetWindowsHookExW(WH_MOUSE_LL=14, cb, 0, 0)` on a `runtime.LockOSThread()`
  goroutine with a `GetMessageW` loop; callback returns `CallNextHookEx` immediately and
  only bumps atomics: `WM_LBUTTONDOWN/RBUTTONDOWN/MBUTTONDOWN` counters, wheel accumulator
  (`int16(mouseData>>16)`) from `WM_MOUSEWHEEL/WM_MOUSEHWHEEL`. Callback ~20 µs; stop via
  `PostThreadMessageW(tid, WM_APP+1)` then `UnhookWindowsHookEx`. Injected flag `LLMHF_INJECTED=0x1`.
  Held buttons: `GetAsyncKeyState(VK_LBUTTON/RBUTTON/MBUTTON) & 0x8000` (do not rely on bit 0).
- Keyboard hook: `WH_KEYBOARD_LL=13` same pattern; count `WM_KEYDOWN`/`WM_SYSKEYDOWN` for
  typing; volume keys `VK_VOLUME_UP 0xAF / DOWN 0xAE / MUTE 0xAD` for the meow cue. Injected
  flag `LLKHF_INJECTED=0x10` (not 0x1). Do not use mygo `GlobalShortcut` for volume keys
  (RegisterHotKey consumes them).
- Hide arrow: `ShowCursor(false)` does not work across windows. Create a transparent cursor
  (`CreateCursor(hInst, 0,0,32,32, andMask 0xFF, xorMask 0)`) and `SetSystemCursor(h, OCR_NORMAL=32512)`;
  restore with `SystemParametersInfoW(SPI_SETCURSORS=0x57, 0,0,0)` (~0.5 ms, no admin).
  The hidden state persists across process death: call `SPI_SETCURSORS` once at startup to
  self-heal, restore on quit/shutdown, and re-apply after a cursor reset if needed.
- Volume: COM `IMMDeviceEnumerator -> IMMDevice::Activate -> IAudioEndpointVolume::
  GetMasterVolumeLevelScalar` works in pure Go via syscall; this VM has no active render
  endpoint (`ELEMENT_NOT_FOUND`) -> treat unknown volume as nil and fall back to the
  volume-key counter with loudness 0.7. Slow poll at 5 Hz.
- Foreground: poll every ~0.2 s: `GetForegroundWindow -> GetWindowThreadProcessId ->
  QueryFullProcessImageNameW` (26–45 µs). Busy heuristic: foreground exe basename changed
  to a new non-own process -> busy for 12 s. Menu open: `FindWindowW("#32768", 0)` +
  `IsWindowVisible` (works while a popup menu is open; `GetForegroundWindow` does not
  return the menu). Handle `hwnd == 0`.
- Timing: Go `time.Since` has ~0.5 ms granularity here; use `QueryPerformanceCounter` for
  any µs-scale measurement inside hooks.

## Implementer contracts

### Rendering (`shader.go`, `raster.go`, `renderer.go`, `effects.go`, `sticker.go`, `still.go`)

```go
// DrawCat paints the live character + effects into r (canvas 240x220 mapped to r).
// GPU shader when p.Accelerated(), else CPU raster bitmap. Picture styles draw the sticker.
func DrawCat(p *ui.Painter, r ui.Rect, a *Animator, st Style, bones bool)

type CropRect struct{ X, Y, W, H float32 } // canvas units, origin bottom-left (CG semantics)
type StillOpts struct {
    Act     Act      // ActIdle when ActNone
    T       float32
    Heading float32  // default -2.3
    Scale   float32  // px per canvas unit (default 2)
    Crop    CropRect // default 0,0,240,220
    Shadow  float32  // 0..1 default 1
    Bones   bool
    Tweak   func(*Pose)
}
func StillImage(st Style, o StillOpts) *image.RGBA // transparent straight-alpha RGBA
func StillHead(st Style, px float32) *image.RGBA
func StillAppIcon(st Style, px int) *image.RGBA
func StillThumb(st Style) *image.RGBA
func StickerImage(st Style) *image.RGBA // 360x360, cached by style key
func PNGEncode(img image.Image) []byte
func StillSheet(path string) error
```

### Platform + sounds (`platform.go`, `platform_windows.go`, `platform_other.go`, `sounds.go`)

```go
type InputState struct {
    Mouse        MouseSample // P in screen DIPs; held; clicks/scroll since last Poll; Volume on change; Busy; Small
    TypingEvents uint64      // cumulative key-down count
    CursorArrow  bool        // system cursor is the plain arrow
}
type Platform interface {
    Poll(now time.Time) InputState // pull OS state; consumes click/scroll/volume events; slow checks internal (~0.2 s)
    KeepCursorHidden(hidden bool)  // called every frame; hide/show the system arrow safely
    Shutdown()                     // unhook threads, restore cursor
}
func NewPlatform() Platform // build-tagged: Windows Win32 impl, portable fallback otherwise
func (s *Sounds) Play(act Act, animal Animal, volume float64)
func SoundName(a Act, an Animal) string
func NewSounds() *Sounds   // embeds sounds/*.wav; decode lazily or at init
func (s *Sounds) Broken() []string
```

## Platform

`Platform` is an interface; `Overlay` consumes a `SystemState`-style sample:

```go
type Platform interface {
    CursorPos() V2                  // screen points, y down
    Sample() MouseSample            // fills P, buttons/clicks/scroll/volume/busy/small
    KeepCursorHidden(hidden bool)   // called each frame while enabled
    Shutdown()                      // restore cursor, unhook
}
```

`platform_windows.go` implements it with Win32 (low-level mouse/keyboard hooks
for click/wheel/key counters, `GetCursorPos`, transparent system cursor,
volume endpoint, foreground heuristics). `platform_other.go` uses
`mygo.Screen.CursorScreenPoint` and reports no global clicks/keys — the cat
still follows the pointer and animates from time/idle. Platform files are
build-tagged; `GOOS=darwin` and `GOOS=linux` must compile.

## Verification

- `CGO_ENABLED=0 go test ./...` — core logic (ported SelfTest), raster/golden,
  UI tester tests.
- `go tool mygo vet .` — MyGo native-UI checks.
- `go build -o build/CatCursor.exe .` and `go tool mygo build` — real app.
- Live run: launch with `--selftest <dir>` (scripted pointer, captured frames +
  screen captures), inspect PNGs against `../docs/characters.png`,
  `../docs/reactions.png`; check tray icon, Studio screenshot, cursor hiding,
  synthetic click/scroll via Win32 to confirm hooks.
- `--logictest` prints PASS/FAIL per logic check and exits.
- Cross-compile: `GOOS=darwin GOARCH=arm64 go build`, `GOOS=linux GOARCH=amd64 go build`.
