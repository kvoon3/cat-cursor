package main

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// drawImageScaled draws src into dstRect of dst (both *image.RGBA pixel
// space), bilinear-sampling in premultiplied alpha and compositing
// source-over. dstRect may extend outside dst; sampling is clipped.
func drawImageScaled(dst *image.RGBA, src image.Image, dstRect image.Rectangle) {
	db := dst.Bounds()
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || dstRect.Dx() <= 0 || dstRect.Dy() <= 0 {
		return
	}
	// Premultiplied float samples of src, cached per call. Our *image.RGBA
	// images carry straight alpha in Pix (see renderRigCPU), as does
	// *image.NRGBA; read those bytes directly instead of unpremultiplying.
	straight := func(x, y int) color.NRGBA {
		switch im := src.(type) {
		case *image.RGBA:
			i := im.PixOffset(sb.Min.X+x, sb.Min.Y+y)
			return color.NRGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]}
		case *image.NRGBA:
			i := im.PixOffset(sb.Min.X+x, sb.Min.Y+y)
			return color.NRGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]}
		}
		return color.NRGBAModel.Convert(src.At(sb.Min.X+x, sb.Min.Y+y)).(color.NRGBA)
	}
	pm := make([][4]float32, sw*sh)
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			c := straight(x, y)
			a := float32(c.A) / 255
			pm[y*sw+x] = [4]float32{float32(c.R) / 255 * a, float32(c.G) / 255 * a, float32(c.B) / 255 * a, a}
		}
	}
	sample := func(fx, fy float32) [4]float32 {
		x0 := int(floor(fx))
		y0 := int(floor(fy))
		tx, ty := fx-float32(x0), fy-float32(y0)
		var acc [4]float32
		for dy := 0; dy <= 1; dy++ {
			for dx := 0; dx <= 1; dx++ {
				wx, wy := tx, ty
				if dx == 0 {
					wx = 1 - tx
				}
				if dy == 0 {
					wy = 1 - ty
				}
				px := clampInt(x0+dx, 0, sw-1)
				py := clampInt(y0+dy, 0, sh-1)
				v := pm[py*sw+px]
				for c := 0; c < 4; c++ {
					acc[c] += v[c] * wx * wy
				}
			}
		}
		return acc
	}
	x0 := max(dstRect.Min.X, db.Min.X)
	x1 := min(dstRect.Max.X, db.Max.X)
	y0 := max(dstRect.Min.Y, db.Min.Y)
	y1 := min(dstRect.Max.Y, db.Max.Y)
	for y := y0; y < y1; y++ {
		fy := (float32(y-dstRect.Min.Y)+0.5)/float32(dstRect.Dy())*float32(sh) - 0.5
		for x := x0; x < x1; x++ {
			fx := (float32(x-dstRect.Min.X)+0.5)/float32(dstRect.Dx())*float32(sw) - 0.5
			sv := sample(fx, fy)
			di := dst.PixOffset(x, y)
			da := float32(dst.Pix[di+3]) / 255
			oa := sv[3] + da*(1-sv[3])
			if oa <= 0 {
				dst.Pix[di], dst.Pix[di+1], dst.Pix[di+2], dst.Pix[di+3] = 0, 0, 0, 0
				continue
			}
			inv := 1 - sv[3]
			for c := 0; c < 3; c++ {
				dpm := float32(dst.Pix[di+c]) / 255 * da
				v := (sv[c] + dpm*inv) / oa
				dst.Pix[di+c] = byte(clamp01(v)*255 + 0.5)
			}
			dst.Pix[di+3] = byte(clamp01(oa)*255 + 0.5)
		}
	}
}

func floor(f float32) float32 {
	i := int(f)
	if float32(i) > f {
		i--
	}
	return float32(i)
}
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// --- Sticker bitmaps (emoji / user picture with a sticker outline) ---

var (
	stickerMu      sync.Mutex
	stickerCache   = map[string]*image.RGBA{}
	stickerBitmaps = map[string]*ui.Bitmap{}
)

func stickerKey(st Style) string {
	f := ""
	if st.ImageFile != nil {
		f = *st.ImageFile
	}
	return st.Emoji + "|" + f + "|" + st.Outline + "|" + strconv.FormatFloat(float64(st.OutlineWidth), 'g', -1, 32)
}

// StickerImage returns the cached 360x360 sticker for a picture style:
// the user's image fitted in a 300px box, or the emoji at ~230px, with a
// solid outline dilation behind it. Straight alpha.
func StickerImage(st Style) *image.RGBA {
	key := stickerKey(st)
	stickerMu.Lock()
	defer stickerMu.Unlock()
	if img, ok := stickerCache[key]; ok {
		return img
	}
	base := stickerBase(st)
	out := stickerOutline(base, st)
	if len(stickerCache) > 30 {
		stickerCache = map[string]*image.RGBA{}
		stickerBitmaps = map[string]*ui.Bitmap{}
	}
	stickerCache[key] = out
	return out
}

func stickerBitmap(st Style) *ui.Bitmap {
	key := stickerKey(st)
	stickerMu.Lock()
	defer stickerMu.Unlock()
	if b, ok := stickerBitmaps[key]; ok {
		return b
	}
	img := StickerImage(st)
	// Our *image.RGBA carries straight alpha; hand the bitmap an NRGBA view
	// (same Pix layout) so conversions premultiply correctly.
	b := ui.NewBitmap(&image.NRGBA{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect})
	stickerBitmaps[key] = b
	return b
}

func stickerBase(st Style) *image.RGBA {
	const N = 360
	base := image.NewRGBA(image.Rect(0, 0, N, N))
	if st.ImageFile != nil {
		if data, err := os.ReadFile(filepath.Join(StoreDir(), *st.ImageFile)); err == nil {
			if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
				sb := img.Bounds()
				k := 300.0 / float32(max(sb.Dx(), 1))
				if float32(sb.Dy())*k > 300 {
					k = 300.0 / float32(max(sb.Dy(), 1))
				}
				w := int(float32(sb.Dx())*k + 0.5)
				h := int(float32(sb.Dy())*k + 0.5)
				if w < 1 {
					w = 1
				}
				if h < 1 {
					h = 1
				}
				// Swift draws at y=30 from the bottom (y-up), x centred.
				drawImageScaled(base, img, image.Rect(180-w/2, N-30-h, 180-w/2+w, N-30))
				return base
			}
		}
	}
	emoji := st.Emoji
	if emoji == "" {
		emoji = "🐾"
	}
	return emojiBase(emoji)
}

// emojiBase renders the emoji text with mygo, recovering straight alpha
// from white/black background passes (RenderDraw flattens over its bg):
// overWhite = C*a + 255*(1-a), overBlack = C*a, per channel.
func emojiBase(emoji string) *image.RGBA {
	const N = 360
	render := func(bg s.Color) *image.RGBA {
		return ui.RenderDraw(N, N, 1, func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, bg, 0)
			l := p.ShapeText(emoji, s.Of(s.FontSize(230)), 0)
			p.Text(l, (float32(N)-l.Width)/2, (float32(N)-l.Height)/2, s.RGB(0, 0, 0))
		})
	}
	overW := render(s.RGB(255, 255, 255))
	overB := render(s.RGB(0, 0, 0))
	return recoverStraight(overW, overB)
}

// stickerOutline dilates the base alpha in the outline colour (32 shifted
// stamps at radius 10*outlineWidth, as Swift) and composites base on top.
func stickerOutline(base *image.RGBA, st Style) *image.RGBA {
	const N = 360
	oc := HexRGB(st.Outline)
	rad := 10 * st.OutlineWidth
	out := image.NewRGBA(image.Rect(0, 0, N, N))
	over := func(dst *image.RGBA, x, y int, sr, sg, sb, sa float32) {
		if x < 0 || y < 0 || x >= N || y >= N || sa <= 0 {
			return
		}
		i := dst.PixOffset(x, y)
		da := float32(dst.Pix[i+3]) / 255
		oa := sa + da*(1-sa)
		if oa <= 0 {
			return
		}
		inv := 1 - sa
		dst.Pix[i+0] = byte(clamp01((sr*sa+float32(dst.Pix[i+0])/255*da*inv)/oa)*255 + 0.5)
		dst.Pix[i+1] = byte(clamp01((sg*sa+float32(dst.Pix[i+1])/255*da*inv)/oa)*255 + 0.5)
		dst.Pix[i+2] = byte(clamp01((sb*sa+float32(dst.Pix[i+2])/255*da*inv)/oa)*255 + 0.5)
		dst.Pix[i+3] = byte(clamp01(oa)*255 + 0.5)
	}
	for i := 0; i < 32; i++ {
		g := float32(i) / 32 * 2 * Pi32
		dx := int(cos32(g)*rad + 0.5)
		dy := int(sin32(g)*rad + 0.5)
		if cos32(g)*rad < 0 {
			dx = int(cos32(g)*rad - 0.5)
		}
		if sin32(g)*rad < 0 {
			dy = int(sin32(g)*rad - 0.5)
		}
		for y := 0; y < N; y++ {
			for x := 0; x < N; x++ {
				bi := base.PixOffset(x, y)
				ba := float32(base.Pix[bi+3]) / 255
				if ba > 0 {
					over(out, x+dx, y+dy, oc[0], oc[1], oc[2], ba)
				}
			}
		}
	}
	for y := 0; y < N; y++ {
		for x := 0; x < N; x++ {
			bi := base.PixOffset(x, y)
			ba := float32(base.Pix[bi+3]) / 255
			if ba > 0 {
				over(out, x, y, float32(base.Pix[bi])/255, float32(base.Pix[bi+1])/255, float32(base.Pix[bi+2])/255, ba)
			}
		}
	}
	return out
}

// drawSticker ports CatView.drawSticker: per-act transform of the sticker
// bitmap about its anchor, plus the soft shadow ellipse. The painter is
// y-down, so the anchor from the top is (1-anchorY) and rotation flips sign.
func drawSticker(p *ui.Painter, r ui.Rect, a *Animator, st Style) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	u := r.W / CanvasW
	tt := a.T()
	T := a.Time()
	w := a.Phase * 2 * Pi32
	left := float32(-1)
	if cos32(a.Heading) <= 0 {
		left = 1
	}
	var x, y, rot float32
	sx, sy := float32(1), float32(1)
	switch a.Act() {
	case ActWalk, ActDrag:
		y = abs32(sin32(w)) * 9
		rot = sin32(w) * 0.12
		sy = 1 + sin32(w*2)*0.05
		sx = 2 - sy
	case ActRun:
		y = abs32(sin32(w)) * 16
		rot = left*0.2 + sin32(w)*0.08
		sy = 1 + abs32(sin32(w))*0.1
		sx = 2 - sy
	case ActLeftPaw, ActRightPaw, ActBothPaws:
		var k float32
		if tt < 0.07 {
			k = tt / 0.07
		} else {
			k = max(0, 1-(tt-0.07)/0.3)
		}
		sy = 1 - 0.25*k
		sx = 1 + 0.2*k
		rot = left * 0.18 * k
	case ActFall:
		if tt < 0.8 {
			rot = tt / 0.8 * 4 * Pi32
		} else {
			rot = Pi32 * 0.5 * left * min(1, max(0, (2.6-tt)*3))
		}
		if tt < 0.8 {
			y = 8
		}
	case ActPurr:
		rot = sin32(T*12) * 0.12
		x = sin32(T*40) * 0.8
	case ActRoll:
		rot = a.RollAngle * left
	case ActSleep:
		k := min(1, tt*2)
		sy = 1 - 0.28*k + sin32(T*1.6)*0.03
		sx = 1 + 0.14*k
	case ActMeow:
		sy = 1 + sin32(min(1, tt)*Pi32)*0.14
		sx = 2 - sy
	case ActStretch, ActWake:
		sx = 1 + sin32(min(1, tt)*Pi32)*0.22
		sy = 2 - sx
	case ActLoading:
		rot = sin32(T*3) * 0.15
	default:
		sy = 1 + sin32(T*2.4)*0.025
		sx = 2 - sy
	}
	D := 78 * u
	// Shadow ellipse (canvas rect x=122u-28u*sx, y=50u, 60u*sx x 16u, y up).
	scx := r.X + (122+2*sx)*u
	scy := r.Y + (CanvasH-58)*u
	p.FillPath(ellipsePath(scx, scy, 30*u*sx, 8*u), s.RGB(0, 0, 0).Alpha(0.13))

	spin := a.Act() == ActRoll || a.Act() == ActFall
	ay := float32(0.2)
	if spin {
		ay = 0.5
	} else if st.ImageFile != nil {
		ay = 0.08
	}
	posYCanvas := 58 + y
	if spin {
		posYCanvas += 78 * 0.42
	}
	px := r.X + (120+x)*u
	py := r.Y + (CanvasH-posYCanvas)*u
	imgRect := ui.Rect{X: px - 0.5*D, Y: py - (1-ay)*D, W: D, H: D}
	deg := -rot * 180 / Pi32
	m := ui.Scaling(sx, sy).Around(px, py).Then(ui.Rotation(deg).Around(px, py))
	bmp := stickerBitmap(st)
	p.Transform(m, func() {
		p.Image(bmp, imgRect, ui.FillBox)
	})
}
