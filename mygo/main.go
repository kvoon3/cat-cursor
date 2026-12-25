package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// flagValue returns the value after flag in args, if present.
func flagValue(args []string, flag string) (string, bool) {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func main() {
	args := os.Args[1:]

	// Headless modes run before any app or window exists.
	if path, ok := flagValue(args, "--sheet"); ok {
		if err := StillSheet(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if i := indexOf(args, "--icon"); i >= 0 && len(args) > i+2 {
		px, err := strconv.Atoi(args[i+1])
		if err != nil || px <= 0 {
			fmt.Fprintln(os.Stderr, "--icon: bad size", args[i+1])
			os.Exit(1)
		}
		if err := os.WriteFile(args[i+2], PNGEncode(StillAppIcon(Builtins[0], px)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if hasFlag(args, "--logictest") {
		if RunLogicTest() {
			os.Exit(0)
		}
		os.Exit(1)
	}

	selftestDir, selftest := flagValue(args, "--selftest")
	snapshotPath, snapshot := flagValue(args, "--snapshot")
	background := hasFlag(args, "--background")
	yarnAtStart := hasFlag(args, "--yarn")
	quitAfter := 0.0
	if s, ok := flagValue(args, "--quit-after"); ok {
		if v, err := strconv.ParseFloat(s, 64); err == nil && v > 0 {
			quitAfter = v
		}
	}
	initialTab := 0
	if hasFlag(args, "--cursortab") {
		initialTab = 1
	}

	mygo.App.SetName("Cat Cursor")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	model := NewModel()
	sounds := NewSounds()
	model.PlaySound = func(a Act, an Animal, v float64) { sounds.Play(a, an, v) }
	model.OpenAtLogin = mygo.App.OpenAtLogin
	model.SetOpenAtLogin = mygo.App.SetOpenAtLogin

	var plat Platform
	var overlay *Overlay
	var studio *Studio
	var studioWin *mygo.Window

	refresher := newIconRefresher(
		func() *Studio { return studio },
		func() *mygo.Window { return studioWin },
	)

	openStudio := func() {
		if studio == nil {
			studio = NewStudio(model, StudioOptions{InitialTab: initialTab})
			studioWin = mygo.NewWindow(mygo.WindowOptions{
				Title: "Cat Cursor", Width: 940, Height: 730,
				MinWidth: 860, MinHeight: 690, StateKey: "studio",
				Content: ui.View(studio.View),
			})
			studio.SetWindow(studioWin)
			studioWin.OnClose(func(e *mygo.CloseEvent) {
				if !e.Quitting {
					e.PreventDefault()
					studioWin.Hide()
				}
			})
		}
		studioWin.Show()
		studioWin.Focus()
	}

	mygo.App.OnSecondInstance(func(args []string, cwd string) { openStudio() })

	mygo.App.WhenReady(func() {
		plat = NewPlatform()
		overlay = NewOverlay(model, plat, sounds)
		if selftest {
			_ = os.MkdirAll(selftestDir, 0o755)
			// CATCURSOR_SHOTS=0 runs the script without in-app captures:
			// CapturePage re-rasterizes the shader on the CPU (~2 s each),
			// which starves the scripted reactions.
			if os.Getenv("CATCURSOR_SHOTS") != "0" {
				overlay.shotDir = selftestDir
			}
		}

		model.OnToggle = func(on bool) {
			if on {
				overlay.Start()
			} else {
				overlay.Stop()
			}
		}
		model.OnStyle = func() {
			if studio != nil {
				studio.SyncFromModel()
			}
			refresher.refresh(model.Current())
		}
		model.OnPrefs = func() {
			if studio != nil {
				studio.SyncFromModel()
			}
		}

		tr, err := mygo.NewTray(mygo.TrayOptions{
			ID: "main", Icon: trayIconPNG(model.Current()), ToolTip: "Cat Cursor",
		})
		if err != nil {
			log.Printf("catcursor: tray: %v", err)
		} else {
			refresher.setTray(tr)
			tr.OnMenuWillOpen(func() { tr.SetMenu(buildMenu(model, overlay, openStudio)) })
			tr.OnClick(func() {
				if runtime.GOOS == "windows" {
					tr.PopUpMenu()
				}
			})
		}
		if err := mygo.GlobalShortcut.Register("CmdOrCtrl+Alt+C", func() {
			model.SetEnabled(!model.Enabled())
		}); err != nil {
			log.Printf("catcursor: hotkey: %v", err)
		}

		mygo.App.OnWindowAllClosed(func() {})
		mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
			_ = model.Save()
			if overlay != nil {
				overlay.Stop()
			}
			if plat != nil {
				plat.Shutdown()
			}
		})

		if snapshot {
			// Verification mode: open the Studio, let thumbnails render,
			// capture the window as PNG and quit. The overlay stays off.
			openStudio()
			go func() {
				time.Sleep(2200 * time.Millisecond)
				png, err := studioWin.CapturePage()
				if err != nil {
					fmt.Fprintln(os.Stderr, "snapshot:", err)
				} else if err := os.WriteFile(snapshotPath, png, 0o644); err != nil {
					fmt.Fprintln(os.Stderr, "snapshot:", err)
				}
				mygo.App.Quit()
			}()
			return
		}
		if selftest {
			overlay.SetScript(SelfTestScript())
			overlay.Start()
			return
		}
		login := mygo.App.WasOpenedAtLogin()
		if model.Enabled() {
			overlay.Start()
			if yarnAtStart {
				overlay.ToggleYarn()
			}
		}
		if !login && !background && !selftest {
			openStudio()
		}
		if quitAfter > 0 {
			go func() {
				time.Sleep(time.Duration(quitAfter * float64(time.Second)))
				mygo.App.Quit()
			}()
		}
	})

	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func indexOf(args []string, flag string) int {
	for i, a := range args {
		if a == flag {
			return i
		}
	}
	return -1
}
