package main

import (
	"sync"
	"time"

	"github.com/egoist/mygo"
)

// buildMenu is the tray menu, rebuilt on every open (Swift menuNeedsUpdate).
func buildMenu(m *Model, ov *Overlay, openStudio func()) *mygo.Menu {
	toggleLabel := "Turn On"
	if m.Enabled() {
		toggleLabel = "Turn Off"
	}
	styleItems := make([]*mygo.MenuItem, 0, len(m.All()))
	for _, s := range m.All() {
		st := s
		styleItems = append(styleItems, &mygo.MenuItem{
			ID:      "style:" + st.ID,
			Label:   st.Name,
			Type:    mygo.MenuItemRadio,
			Checked: st.ID == m.Selected(),
			Icon:    menuIconFor(st),
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				m.SetSelected(st.ID)
			},
		})
	}
	yarnLabel := "Throw a Ball of Yarn"
	if ov.yarn.Present {
		yarnLabel = "Put the Yarn Away"
	}
	items := []*mygo.MenuItem{
		{
			ID:      "toggle",
			Label:   toggleLabel,
			Type:    mygo.MenuItemCheckbox,
			Checked: m.Enabled(),
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				m.SetEnabled(!m.Enabled())
			},
		},
		mygo.Separator(),
		{Label: "Style", Submenu: styleItems},
		{
			ID:       "yarn",
			Label:    yarnLabel,
			Disabled: !m.Enabled(),
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				ov.ToggleYarn()
			},
		},
		{
			ID:      "sounds",
			Label:   "Sound Effects",
			Type:    mygo.MenuItemCheckbox,
			Checked: m.Sounds(),
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				m.SetSounds(!m.Sounds())
				m.Sound(ActMeow)
			},
		},
		mygo.Separator(),
		{
			ID:    "customize",
			Label: "Customize…",
			Click: func(item *mygo.MenuItem, win *mygo.Window) {
				openStudio()
			},
		},
		{ID: "quit", Label: "Quit Cat Cursor", Role: mygo.RoleQuit},
	}
	return mygo.NewMenu(items)
}

// iconRefresher debounces style-driven icon regeneration (~120 ms after
// the last change, like Swift's refreshIcons): rendering happens on a
// goroutine; applying the tray icon is goroutine-safe, and the Studio
// icon is posted to its window when one exists.
type iconRefresher struct {
	mu        sync.Mutex
	gen       uint64
	timer     *time.Timer
	tray      *mygo.Tray
	getStudio func() *Studio
	getWin    func() *mygo.Window
}

func newIconRefresher(getStudio func() *Studio, getWin func() *mygo.Window) *iconRefresher {
	return &iconRefresher{getStudio: getStudio, getWin: getWin}
}

func (r *iconRefresher) setTray(t *mygo.Tray) { r.tray = t }

// refresh schedules an icon regeneration for st, superseding pending ones.
func (r *iconRefresher) refresh(st Style) {
	r.mu.Lock()
	r.gen++
	gen := r.gen
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timer = time.AfterFunc(120*time.Millisecond, func() { r.apply(gen, st) })
	r.mu.Unlock()
}

func (r *iconRefresher) apply(gen uint64, st Style) {
	go func() {
		trayPNG := trayIconPNG(st)
		appPNG := appIconPNG(st)
		r.mu.Lock()
		stale := gen != r.gen
		tray := r.tray
		r.mu.Unlock()
		if stale {
			return
		}
		if tray != nil {
			_ = tray.SetIcon(trayPNG, false)
		}
		studio, win := (*Studio)(nil), (*mygo.Window)(nil)
		if r.getStudio != nil {
			studio = r.getStudio()
		}
		if r.getWin != nil {
			win = r.getWin()
		}
		if studio == nil {
			return
		}
		if win != nil {
			win.Update(func() {
				studio.SetIcon(appPNG)
				_ = win.SetIcon(appPNG)
			})
		} else {
			studio.SetIcon(appPNG)
		}
	}()
}
