package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (st *Studio) registerFrameLoop() {
	ui.OnFrame(func(f ui.Frame) bool {
		dt := f.Delta.Seconds()
		if dt > 0.05 {
			dt = 0.05
		}
		if dt < 0 {
			dt = 0
		}
		st.anim.Gait = 1.5
		if st.actSig.Peek() == ActRun {
			st.anim.Gait = 2.7
		}
		if st.anim.Finished() {
			st.anim.Play(st.actSig.Peek(), true)
		}
		st.anim.Step(float32(dt))
		if st.stageEl.Valid() {
			st.stageEl.Repaint()
		}
		return true
	})
}

func (st *Studio) play(act Act) {
	st.actSig.Set(act)
	st.anim.Play(act, true)
	if st.stageEl.Valid() {
		st.stageEl.Repaint()
	}
}

func (st *Studio) drawStage(p *ui.Painter, r ui.Rect) {
	ew := r.W * 300 / 436
	eh := ew * 126 / 300
	cx := r.X + r.W/2
	ey := r.Y + r.H*0.84
	p.Fill(ui.Rect{X: cx - ew/2, Y: ey - eh/2, W: ew, H: eh}, s.RGBA(0, 0, 0, 0.055), eh/2)
	DrawCat(p, r, st.anim, st.model.Current(), st.bones.Peek())
}

func (st *Studio) onStagePointer(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			st.dragging = true
			st.lastX = ev.X
		}
	case ui.PointerMove:
		if st.dragging {
			st.anim.Heading = wrapAngle(st.anim.Heading + (ev.X-st.lastX)*0.014)
			st.lastX = ev.X
			if st.stageEl.Valid() {
				st.stageEl.Repaint()
			}
		}
	case ui.PointerRelease, ui.PointerCancel:
		st.dragging = false
	}
}

func (st *Studio) stageView() {
	ui.Box().Ref(&st.stageEl).Label("stage").Style(
		s.Width(436), s.Height(326), s.AlignSelf(s.Center), s.NoShrink(true),
		s.Cursor(s.CursorGrab),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		// The stage is a 436x400 canvas shown through a 326 DIP window,
		// raised 20 DIPs as in Studio.swift (clipped).
		p.Clip(r, 0, func() {
			st.drawStage(p, ui.Rect{X: r.X, Y: r.Y - 20, W: 436, H: 400})
		})
	}).OnPointer(func(ev ui.PointerEvent) { st.onStagePointer(ev) })
}

func (st *Studio) actPills() {
	ui.Row().Style(s.Wrap(true), s.GapX(6), s.GapY(6)).Children(func() {
		for _, act := range AllActs {
			a := act
			ui.Button(a.Label()).Style(
				pillBase(), pillOn(func() bool { return st.actSig.Get() == a }),
			).OnClick(func() {
				st.play(a)
				st.model.Sound(a)
			})
		}
	})
}
