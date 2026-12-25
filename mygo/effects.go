package main

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EffectsActive reports whether the animator's act draws hand-drawn extras.
func EffectsActive(a *Animator) bool {
	switch a.Act() {
	case ActLeftPaw, ActRightPaw, ActBothPaws, ActSleep, ActMeow, ActPurr, ActFall:
		return true
	}
	return false
}

const fxFontFamily = "Comic Sans MS"

func hexColor(hex string) s.Color {
	c, err := s.ParseHex(hex)
	if err != nil {
		return s.RGB(0, 0, 0)
	}
	return c
}

func fxTextStyle(size float32) s.Attr {
	return s.Of(s.Font(fxFontFamily), s.FontSize(size), s.FontWeight(s.Bold))
}

// fxMap maps canvas coordinates (y up, 240x220) into painter DIPs for rect r.
type fxMap struct {
	r ui.Rect
	s float32
}

func (m fxMap) X(x float32) float32                { return m.r.X + x*m.s }
func (m fxMap) Y(y float32) float32                { return m.r.Y + (CanvasH-y)*m.s }
func (m fxMap) Pt(x, y float32) (float32, float32) { return m.X(x), m.Y(y) }
func (m fxMap) W(w float32) float32                { return w * m.s }

// ellipsePath builds a closed ellipse path in painter coordinates.
func ellipsePath(cx, cy, rx, ry float32) *ui.Path {
	const k = 0.5522847498
	p := &ui.Path{}
	p.MoveTo(cx+rx, cy)
	p.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	p.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.Close()
	return p
}

// fxLine strokes a canvas polyline, halo pass first when halo is set.
func fxLine(p *ui.Painter, m fxMap, pts [][2]float32, width float32, col s.Color, halo *s.Color) {
	path := &ui.Path{}
	for i, pt := range pts {
		x, y := m.Pt(pt[0], pt[1])
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	if halo != nil {
		p.StrokePath(path, m.W(width+2.4), *halo)
	}
	p.StrokePath(path, m.W(width), col)
}

// fxHaloText draws centered text with an optional stroke halo, tilted by
// tiltRad (canvas y-up CCW; flipped for the y-down painter).
func fxHaloText(p *ui.Painter, cx, cy float32, text string, size float32, col s.Color, halo *s.Color, tiltRad float32) {
	st := fxTextStyle(size)
	deg := -tiltRad * 180 / math.Pi
	haloW := size * 0.18
	if haloW < 2 {
		haloW = 2
	}
	draw := func() {
		if halo != nil {
			spans := []ui.Span{{Text: text, Style: ui.TextStroke(haloW, *halo)}}
			l := ui.ShapeRichText(spans, st, 0)
			p.TextSpans(l, spans, cx-l.Width/2, cy-l.Height/2, col)
		} else {
			l := p.ShapeText(text, st, 0)
			p.Text(l, cx-l.Width/2, cy-l.Height/2, col)
		}
	}
	if deg != 0 {
		p.Transform(ui.Rotation(deg).Around(cx, cy), draw)
	} else {
		draw()
	}
}

// DrawEffects paints the hand-drawn extras for the animator's act into r,
// plus the skeleton when bones is set. Canvas 240x220 is mapped to r.
func DrawEffects(p *ui.Painter, r ui.Rect, a *Animator, f RigFrame, st Style, bones bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	m := fxMap{r: r, s: r.W / CanvasW}
	t := a.T()
	head := f.Head
	top := f.EarTop.Y
	accent := hexColor(st.Accent)
	white := hexColor("FAFAF7")

	switch a.Act() {
	case ActLeftPaw, ActRightPaw, ActBothPaws:
		k := (t - 0.09) / 0.3
		if k > 0 && k < 1 {
			paw := f.Paw
			dir := a.Heading
			base := float32(math.Atan2(float64(sin32(dir)*0.42), float64(cos32(dir))))
			col := s.RGB(26, 26, 26).Alpha(1 - k)
			halo := white.Alpha(0.8 * (1 - k))
			for i := -2; i <= 2; i++ {
				g := base + float32(i)*0.5
				r0 := 9 + 7*k
				r1 := r0 + 7*(1-k*0.6)
				ux, uy := cos32(g), sin32(g)*0.75
				fxLine(p, m, [][2]float32{
					{paw.X + ux*r0, paw.Y + uy*r0},
					{paw.X + ux*r1, paw.Y + uy*r1},
				}, 1.7, col, &halo)
			}
		}
	case ActSleep:
		if t > 1.2 {
			for i := 0; i < 3; i++ {
				k := frac((t-1.2)/2.7 + float32(i)/3)
				alpha := min(1, k*6) * (1 - k)
				col := s.RGB(38, 38, 38).Alpha(alpha)
				halo := white.Alpha(alpha * 0.9)
				cx, cy := m.Pt(head.X+12+17*k+sin32(k*7)*2, top+2+36*k)
				fxHaloText(p, cx, cy, "Z", (9+9*k)*m.s, col, &halo, 0.15)
			}
		}
	case ActMeow:
		pop := min(1, t/0.13)
		out := max(float32(0), (t-0.88)/0.22)
		kk := float32(1)
		if pop < 1 {
			kk = pop * 1.12
		}
		kk *= 1 - out*0.35
		size := (0.62 + 0.5*a.Loudness) * kk
		alpha := 1 - out
		if size > 0.05 {
			left := float32(-1)
			if cos32(a.Heading) > 0.2 {
				left = 1
			}
			l23 := p.ShapeText(st.Word, fxTextStyle(23), 0)
			w := max(float32(60), l23.Width+28)
			half := w / 2 * size
			cx := min(max(head.X+left*26, half+4), CanvasW-half-4)
			cy := min(top+24, CanvasH-21)
			wob := sin32(t*18)*0.02 + 0.02
			dark := s.RGB(10, 10, 10).Alpha(alpha)
			fillW := s.RGB(255, 255, 255).Alpha(alpha)
			// Local bubble point -> canvas point (rotate by rot, scale, translate).
			bubblePt := func(lx, ly, rot float32) (float32, float32) {
				cr, sr := cos32(rot), sin32(rot)
				return cx + (lx*cr-ly*sr)*size, cy + (lx*sr+ly*cr)*size
			}
			oval := func(lcx, lcy, rx, ry, width float32, rot float32, fill *s.Color, double bool) {
				path := &ui.Path{}
				const seg = 48
				for i := 0; i <= seg; i++ {
					th := float32(i) / seg * 2 * Pi32
					bx, by := bubblePt(lcx+rx*cos32(th), lcy+ry*sin32(th), rot)
					x, y := m.Pt(bx, by)
					if i == 0 {
						path.MoveTo(x, y)
					} else {
						path.LineTo(x, y)
					}
				}
				path.Close()
				if fill != nil {
					p.FillPath(path, *fill)
				}
				p.StrokePath(path, m.W(width*size), dark)
				if double {
					// Second stroke, inset like Swift's oval() double ring.
					path2 := &ui.Path{}
					for i := 0; i <= seg; i++ {
						th := float32(i) / seg * 2 * Pi32
						bx, by := bubblePt(lcx+1.1+(rx+0.6)*cos32(th), lcy-0.8+(ry-1)*sin32(th), rot)
						x, y := m.Pt(bx, by)
						if i == 0 {
							path2.MoveTo(x, y)
						} else {
							path2.LineTo(x, y)
						}
					}
					path2.Close()
					p.StrokePath(path2, m.W(width*0.55*size), dark)
				}
			}
			for _, tl := range [][3]float32{{-left * 14, -24, 4.2}, {-left * 18, -32, 2.6}} {
				oval(tl[0], tl[1], tl[2], tl[2]*0.85, 2, 0, &fillW, false)
			}
			oval(0, 0, w/2, 17, 3, wob, &fillW, true)
			cxp, cyp := m.Pt(cx, cy)
			fxHaloText(p, cxp, cyp, st.Word, 23*size*m.s, dark, nil, wob)
		}
	case ActPurr:
		for i := 0; i < 4; i++ {
			k := t/1.5 - float32(i)*0.16
			if k <= 0 || k >= 1 {
				continue
			}
			side := float32(-1)
			if i%2 == 0 {
				side = 1
			}
			ox := head.X + side*(17+float32(i)*4) + sin32(k*8)*2
			oy := top - 8 + 34*k
			rr := 5.5 + float32(i%3)*1.6
			alpha := 1 - k*k
			q := func(x, y float32) (float32, float32) { return m.Pt(ox+x*rr, oy+y*rr) }
			path := &ui.Path{}
			x0, y0 := q(0, -0.9)
			path.MoveTo(x0, y0)
			c1x, c1y := q(-1.5, 0.1)
			c2x, c2y := q(-0.8, 1.25)
			x1, y1 := q(0, 0.5)
			path.CubeTo(c1x, c1y, c2x, c2y, x1, y1)
			c1x, c1y = q(0.8, 1.25)
			c2x, c2y = q(1.5, 0.1)
			path.CubeTo(c1x, c1y, c2x, c2y, x0, y0)
			path.Close()
			p.StrokePath(path, m.W(2.4), white.Alpha(alpha))
			p.FillPath(path, accent.Alpha(alpha))
		}
		v := sin32(t*45) * 1
		for _, side := range [2]float32{-1, 1} {
			for i, rr := range [2]float32{46, 51} {
				x := float32(120) + side*(rr+v)
				path := &ui.Path{}
				x0, y0 := m.Pt(x, 82)
				cx2, cy2 := m.Pt(x+side*5, 93)
				x1, y1 := m.Pt(x, 104)
				path.MoveTo(x0, y0)
				path.QuadTo(cx2, cy2, x1, y1)
				alpha := float32(0.35)
				if i == 0 {
					alpha = 0.75
				}
				p.StrokePath(path, m.W(1.6), s.RGB(115, 115, 115).Alpha(alpha))
			}
		}
	case ActFall:
		if t > 0.8 {
			fade := min(1, (t-0.8)*5) * min(1, max(0, (2.6-t)*4))
			for i := 0; i < 5; i++ {
				g := float32(i)/5*2*Pi32 + t*4
				ox := head.X + cos32(g)*23
				oy := head.Y + 27 + sin32(g)*7
				rr := 4.2 - sin32(g)
				path := &ui.Path{}
				for j := 0; j < 10; j++ {
					th := float32(j)/10*2*Pi32 + Pi32/2
					kk := rr * 0.48
					if j%2 == 0 {
						kk = rr
					}
					x, y := m.Pt(ox+cos32(th)*kk, oy+sin32(th)*kk)
					if j == 0 {
						path.MoveTo(x, y)
					} else {
						path.LineTo(x, y)
					}
				}
				path.Close()
				p.StrokePath(path, m.W(2.4), white.Alpha(fade))
				p.FillPath(path, accent.Alpha(fade))
			}
		}
	}

	if bones {
		cols := []string{"E8536B", "4FB3E0", "E8536B", "4FB3E0", "9A6BE8", "E5B437", "62D08C", "62D08C"}
		for i, b := range f.Bones {
			col := hexColor(cols[i%len(cols)])
			path := &ui.Path{}
			for j, pt := range b {
				x, y := m.Pt(pt.X, pt.Y)
				if j == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			p.StrokePath(path, m.W(1.3), col)
			for _, pt := range b {
				x, y := m.Pt(pt.X, pt.Y)
				circ := ellipsePath(x, y, m.W(1.5), m.W(1.5))
				p.FillPath(circ, s.RGB(255, 255, 255))
				p.StrokePath(circ, m.W(0.7), col)
			}
		}
	}
}
