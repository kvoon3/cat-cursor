package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Overlay owns the live cursor runtime: the cat window, the dot window and
// the yarn window, driven by its own ui.OnFrame loop on the cat window.
// Main-thread use only, like the Swift Overlay it ports.
type Overlay struct {
	model    *Model
	platform Platform
	sounds   *Sounds

	follower *Follower
	yarn     *Yarn

	catWin *mygo.Window
	catBox ui.Element
	loop   *ui.FrameLoop

	dotWin *mygo.Window
	dotBox ui.Element

	yarnWin   *mygo.Window
	yarnBox   ui.Element
	yarnShown bool

	running    bool
	script     func(t float64) (MouseSample, bool)
	scriptT    float64
	lastMouse  MouseSample
	hasLast    bool
	keys       uint64
	typingHide bool
	fade       float64
	tick       int
	haveFrame  bool

	// Last geometry applied to the cat/dot windows, so unchanged frames do
	// no SetSize/SetPosition churn.
	catW, catH, catX, catY int
	catInit                bool
	dotX, dotY             int
	dotInit                bool

	shotDir    string
	shotN      int
	scriptFrom time.Time
}

// selftestShots are the script times (seconds) at which the on-screen
// self-test captures the cat window. CapturePage rasterizes the scene on
// the CPU shader interpreter (~1.2 s), so captures are few and spaced.
var selftestShots = []float64{0.7, 1.2, 2.26, 2.9, 3.5, 4.45, 5.0, 6.15, 6.7, 9.2}

func NewOverlay(m *Model, p Platform, snd *Sounds) *Overlay {
	return &Overlay{
		model:    m,
		platform: p,
		sounds:   snd,
		follower: NewFollower(),
		yarn:     NewYarn(),
		fade:     1,
	}
}

func (o *Overlay) Running() bool { return o.running }

func (o *Overlay) SetScript(fn func(t float64) (MouseSample, bool)) { o.script = fn }

func (o *Overlay) CatWindow() *mygo.Window { return o.catWin }

// catWindowGeometry maps the follower's feet position to the cat window's
// top-left origin and size in DIPs. sizePct is the model size (72 = 0.72
// points per rig unit); shrink (< 1 over menus) scales the whole canvas
// around the feet point (OriginU).
func catWindowGeometry(pos V2, sizePct, shrink float64) (ox, oy, w, h float64) {
	k := sizePct / 100
	q := k * shrink
	w = float64(CanvasW) * k
	h = float64(CanvasH) * k
	// Screen points are y down and window origins are top-left. The canvas
	// ground point sits OriginU.y units above the canvas bottom, i.e.
	// CanvasH-OriginU.y units below the canvas top.
	top := float64(CanvasH) - float64(OriginU.Y)
	if q < k*0.995 {
		return float64(pos.X) - float64(OriginU.X)*q,
			float64(pos.Y) - top*q,
			w * shrink, h * shrink
	}
	return float64(pos.X) - float64(OriginU.X)*k,
		float64(pos.Y) - top*k, w, h
}

func roundDip(v float64) int { return int(math.Round(v)) }

var fillBoxStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))

func (o *Overlay) ensureCatWindow() {
	if o.catWin != nil {
		return
	}
	ox, oy, w, h := catWindowGeometry(o.follower.Pos, o.model.Size(), o.follower.Shrink)
	iw, ih := max(1, roundDip(w)), max(1, roundDip(h))
	ix, iy := roundDip(ox), roundDip(oy)
	model := o.model
	follower := o.follower
	o.catWin = mygo.NewWindow(mygo.WindowOptions{
		Title: "Cat Cursor", Frameless: true, Transparent: true, AlwaysOnTop: true,
		DisableFocus: true, SkipTaskbar: true, DisableResize: true,
		DisableMinimize: true, DisableMaximize: true, DisableClose: true,
		DisableFullScreen: true, DisableShadow: true, IgnoreMouseEvents: true,
		Width: iw, Height: ih, Position: &mygo.Point{X: ix, Y: iy}, Hidden: true,
		Content: ui.View(func() {
			c := ui.Current()
			c.Root().Style(s.Background(s.Transparent))
			ui.Box().Ref(&o.catBox).Style(fillBoxStyle).Draw(func(p *ui.Painter, r ui.Rect) {
				DrawCat(p, r, follower.Anim, model.Current(), false)
			})
			o.loop = ui.OnFrame(func(f ui.Frame) bool { return o.frame(f) })
		}),
	})
	o.catW, o.catH, o.catX, o.catY, o.catInit = iw, ih, ix, iy, true
}

func (o *Overlay) ensureDotWindow() {
	if o.dotWin != nil {
		return
	}
	px, py := int(o.follower.Pos.X), int(o.follower.Pos.Y)
	o.dotWin = mygo.NewWindow(mygo.WindowOptions{
		Title: "Cat Cursor", Frameless: true, Transparent: true, AlwaysOnTop: true,
		DisableFocus: true, SkipTaskbar: true, DisableResize: true,
		DisableMinimize: true, DisableMaximize: true, DisableClose: true,
		DisableFullScreen: true, DisableShadow: true, IgnoreMouseEvents: true,
		Width: 96, Height: 96, Position: &mygo.Point{X: px - 48, Y: py - 48}, Hidden: true,
		Content: ui.View(func() {
			c := ui.Current()
			c.Root().Style(s.Background(s.Transparent))
			ui.Box().Ref(&o.dotBox).Style(fillBoxStyle).Draw(func(p *ui.Painter, r ui.Rect) {
				drawDot(p, r)
			})
		}),
	})
	o.dotX, o.dotY, o.dotInit = px-48, py-48, true
}

// drawDot paints the 9px pointer dot at the centre of the 96x96 box.
func drawDot(p *ui.Painter, r ui.Rect) {
	cx, cy := r.X+48, r.Y+48
	circ := (&ui.Path{}).Circle(cx, cy, 4.5)
	p.Shadow(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, 4.5, 0, 0, 3, 0, s.RGBA(0, 0, 0, 0.3))
	p.FillPath(circ, s.RGBA(64, 64, 64, 0.95))
	p.StrokePath(circ, 1.5, s.RGB(255, 255, 255))
}

func (o *Overlay) Start() {
	if o.running {
		return
	}
	o.running = true
	o.haveFrame = false
	if o.script != nil {
		o.scriptFrom = time.Now()
		if s0, ok := o.script(0); ok {
			o.follower.Jump(V2{s0.P.X + 60, s0.P.Y + 30})
		}
	} else {
		in := o.platform.Poll(time.Now())
		o.keys = in.TypingEvents
		o.follower.Jump(V2{in.Mouse.P.X + 60, in.Mouse.P.Y + 30})
		o.lastMouse = in.Mouse
		o.hasLast = true
	}
	o.ensureCatWindow()
	o.ensureDotWindow()
	o.catWin.ShowInactive()
	o.dotWin.ShowInactive()
	if o.yarn.Present {
		o.showYarnWindow()
	}
	if o.loop != nil {
		o.loop.Start()
	}
}

func (o *Overlay) Stop() {
	if !o.running {
		return
	}
	o.running = false
	if o.catWin != nil {
		o.catWin.Hide()
	}
	if o.dotWin != nil {
		o.dotWin.Hide()
	}
	o.yarn.Remove()
	o.hideYarnWindow()
	if o.platform != nil {
		o.platform.KeepCursorHidden(false)
	}
}

// ToggleYarn throws a ball of yarn at the pointer, or puts it away.
func (o *Overlay) ToggleYarn() {
	if o.yarn.Present {
		o.yarn.Remove()
		o.hideYarnWindow()
		return
	}
	at := o.lastMouse.P
	if !o.hasLast {
		if o.script == nil {
			in := o.platform.Poll(time.Now())
			at = in.Mouse.P
			o.lastMouse = in.Mouse
			o.hasLast = true
		} else if s0, ok := o.script(o.scriptT); ok {
			at = s0.P
		}
	}
	o.yarn.Toss(at)
	o.showYarnWindow()
	if o.yarnWin != nil {
		o.yarnWin.SetPosition(roundDip(float64(o.yarn.Pos.X))-32, roundDip(float64(o.yarn.Pos.Y))-32)
	}
}

func (o *Overlay) frame(f ui.Frame) bool {
	dt := 1.0 / 60
	if o.haveFrame {
		dt = f.Delta.Seconds()
		if dt <= 0 {
			dt = 1.0 / 60
		}
		if dt > 0.05 {
			dt = 0.05
		}
	}
	o.haveFrame = true
	o.tick++

	var in InputState
	var m MouseSample
	if o.script != nil {
		// Script time follows the wall clock so slow captures cannot
		// stall the script.
		o.scriptT = time.Since(o.scriptFrom).Seconds()
		sx, ok := o.script(o.scriptT)
		if !ok {
			// Quit is queued onto the event loop and drains on its next
			// native event; keep frames coming until it closes us.
			mygo.App.Quit()
			return true
		}
		m = sx
	} else {
		in = o.platform.Poll(f.Now)
		m = in.Mouse
	}
	o.lastMouse = m
	o.hasLast = true

	if o.model.HidePointer() && o.script == nil {
		if o.tick%6 == 0 {
			o.platform.KeepCursorHidden(true)
		}
	} else {
		o.platform.KeepCursorHidden(false)
	}

	o.follower.Size = o.model.Size() / 100
	o.follower.AllowSleep = o.model.Naps()
	_ = o.follower.Pos // was: Swift throttled the frame rate when quiet; mygo paces by display
	o.follower.Step(dt, m)
	if o.script == nil && o.follower.Cue != nil {
		o.model.Sound(*o.follower.Cue)
	}

	if in.TypingEvents != o.keys {
		o.keys = in.TypingEvents
		if o.model.HideTyping() && o.follower.Idle > 0.3 {
			o.typingHide = true
		}
	}
	if o.follower.Idle < 0.05 {
		o.typingHide = false
	}
	target := 1.0
	if o.typingHide {
		target = 0
	}
	o.fade += (target - o.fade) * (1 - math.Exp(-10*dt))
	o.catWin.SetOpacity(o.fade * o.model.Opacity())

	ox, oy, w, h := catWindowGeometry(o.follower.Pos, o.model.Size(), o.follower.Shrink)
	iw, ih := max(1, roundDip(w)), max(1, roundDip(h))
	ix, iy := roundDip(ox), roundDip(oy)
	k := o.model.Size() / 100
	q := k * o.follower.Shrink
	if q < k*0.995 {
		if !o.catInit || iw != o.catW || ih != o.catH || ix != o.catX || iy != o.catY {
			o.catWin.SetSize(iw, ih)
			o.catWin.SetPosition(ix, iy)
			o.catW, o.catH, o.catX, o.catY, o.catInit = iw, ih, ix, iy, true
		}
	} else if !o.catInit || iw != o.catW || ih != o.catH {
		o.catWin.SetSize(iw, ih)
		o.catWin.SetPosition(ix, iy)
		o.catW, o.catH, o.catX, o.catY, o.catInit = iw, ih, ix, iy, true
	} else if ix != o.catX || iy != o.catY {
		o.catWin.SetPosition(ix, iy)
		o.catX, o.catY = ix, iy
	}
	o.catBox.Repaint()

	showDot := o.model.ShowDot() && o.model.HidePointer() && !o.typingHide && (o.script != nil || in.CursorArrow)
	dotOp := 0.0
	if showDot {
		dotOp = 1
	}
	o.dotWin.SetOpacity(dotOp)
	dx, dy := int(m.P.X)-48, int(m.P.Y)-48
	if !o.dotInit || dx != o.dotX || dy != o.dotY {
		o.dotWin.SetPosition(dx, dy)
		o.dotX, o.dotY, o.dotInit = dx, dy, true
	}

	if o.yarn.Present {
		wa := mygo.Screen.DisplayNearestPoint(mygo.Point{X: int(o.yarn.Pos.X), Y: int(o.yarn.Pos.Y)}).WorkArea
		area := ScreenRect{X: float64(wa.X), Y: float64(wa.Y), W: float64(wa.Width), H: float64(wa.Height)}
		o.yarn.Step(dt, m.P, m.Left, area)
		o.syncYarnWindow()
	} else if o.yarnShown {
		o.hideYarnWindow()
	}

	if o.shotDir != "" && o.shotN < len(selftestShots) && o.scriptT >= selftestShots[o.shotN] {
		o.shotN++
		if png, err := o.catWin.CapturePage(); err == nil && len(png) > 0 {
			_ = os.WriteFile(filepath.Join(o.shotDir, fmt.Sprintf("f%d.png", o.shotN)), png, 0o644)
		}
	}
	return o.running
}

func (o *Overlay) syncYarnWindow() {
	if !o.yarn.Present {
		o.hideYarnWindow()
		return
	}
	if !o.yarnShown {
		o.showYarnWindow()
	}
	if o.yarnWin == nil {
		return
	}
	o.yarnWin.SetPosition(roundDip(float64(o.yarn.Pos.X))-32, roundDip(float64(o.yarn.Pos.Y))-32)
	o.yarnBox.Repaint()
}
