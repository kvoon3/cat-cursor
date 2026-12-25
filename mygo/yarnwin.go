package main

import (
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Yarn window: 64x64, takes pointer only inside the ball's input region.
// Movement while grabbed comes from the global MouseSample in the frame
// loop (Yarn.Step), not from window event coordinates.

func (o *Overlay) ensureYarnWindow() {
	if o.yarnWin != nil {
		return
	}
	px, py := roundDip(float64(o.yarn.Pos.X)), roundDip(float64(o.yarn.Pos.Y))
	o.yarnWin = mygo.NewWindow(mygo.WindowOptions{
		Title: "Cat Cursor", Frameless: true, Transparent: true, AlwaysOnTop: true,
		DisableFocus: true, SkipTaskbar: true, DisableResize: true,
		DisableShadow: true, IgnoreMouseEvents: false,
		Width: 64, Height: 64, Position: &mygo.Point{X: px - 32, Y: py - 32}, Hidden: true,
		Content: ui.View(func() {
			c := ui.Current()
			c.Root().Style(s.Background(s.Transparent))
			ui.Box().Ref(&o.yarnBox).Style(fillBoxStyle).
				Draw(func(p *ui.Painter, r ui.Rect) {
					o.drawYarn(p, r)
				}).
				OnPointer(func(ev ui.PointerEvent) {
					o.yarnPointer(ev)
				})
		}),
	})
	o.applyYarnInputRegion()
}

func (o *Overlay) applyYarnInputRegion() {
	if o.yarnWin != nil {
		o.yarnWin.SetInputRegion([]mygo.Rectangle{{X: 12, Y: 12, Width: 40, Height: 40}})
	}
}

func (o *Overlay) showYarnWindow() {
	o.ensureYarnWindow()
	if o.yarnWin == nil {
		return
	}
	o.yarnWin.SetPosition(roundDip(float64(o.yarn.Pos.X))-32, roundDip(float64(o.yarn.Pos.Y))-32)
	o.yarnWin.ShowInactive()
	// Region flips can lag the show (F1 outlier); re-assert it.
	o.applyYarnInputRegion()
	o.yarnShown = true
}

func (o *Overlay) hideYarnWindow() {
	if o.yarnWin != nil && o.yarnShown {
		o.yarnWin.Hide()
	}
	o.yarnShown = false
}

func (o *Overlay) yarnPointer(ev ui.PointerEvent) {
	if ev.Kind != ui.PointerPress {
		return
	}
	switch ev.Button {
	case 0:
		o.yarn.Grab()
	case 1:
		o.yarn.Remove()
		o.hideYarnWindow()
	}
}

// drawYarn ports YarnView.draw. Painter is y-down, so Swift's y-up
// coordinates flip as y -> 64-y, and rotations negate (a CCW rotation in
// y-up space is clockwise-negative in y-down space).
func (o *Overlay) drawYarn(p *ui.Painter, r ui.Rect) {
	const size float32 = 64
	const ballR float32 = 16
	gold := s.Hex("#E5B437")
	dark := s.Hex("#B98A1E")
	spin := float32(o.yarn.Spin)
	deg := func(rad float32) float32 { return -rad * 180 / float32(math.Pi) }
	flipY := func(y float32) float32 { return size - y }

	ox, oy := r.X, r.Y
	// Ground shadow ellipse (Swift rect 20,11,34,11 y-up).
	p.Fill(ui.Rect{X: ox + 20, Y: oy + flipY(11) - 11, W: 34, H: 11}, s.RGBA(0, 0, 0, 0.14), 5.5)
	// Tail: white underlay, then gold.
	tail := &ui.Path{}
	tail.MoveTo(ox+38, oy+flipY(18))
	tail.CubeTo(ox+48, oy+flipY(8), ox+52, oy+flipY(22), ox+61, oy+flipY(15))
	p.StrokePath(tail, 4.6, s.RGB(255, 255, 255))
	// White rim.
	rim := (&ui.Path{}).Circle(ox+32, oy+32, ballR+1.8)
	p.FillPath(rim, s.RGB(255, 255, 255))
	p.StrokePath(tail, 2, gold)
	// Gold ball with dark yarn arcs, clipped to the ball.
	ball := (&ui.Path{}).Circle(ox+32, oy+32, ballR)
	p.ClipPath(ball, func() {
		p.FillPath(ball, gold)
		for _, g := range []struct {
			rot float32
			n   int
		}{{0.5, 5}, {-1.0, 4}, {2.2, 4}} {
			p.Transform(ui.Rotation(deg(spin+g.rot)).Around(ox+32, oy+32), func() {
				for i := 0; i < g.n; i++ {
					y := 3 + float32(i)*3.2 // y-up local
					arc := &ui.Path{}
					arc.MoveTo(ox+32-ballR, oy+32-(y-5))
					arc.QuadTo(ox+32, oy+32-(y+7), ox+32+ballR*0.7, oy+32-(y-3))
					p.StrokePath(arc, 1.1, dark)
				}
			})
		}
	})
}
