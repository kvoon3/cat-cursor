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
- shader language workarounds and uniform array limits
- overlay window options / transparency / input region behavior on Windows
- Win32 hook mechanisms and cursor hiding method
- tray/menu/audio/shortcut exact APIs
- Studio widget signatures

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
