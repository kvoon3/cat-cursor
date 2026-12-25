package main

import (
	"bytes"
	"image"
	"image/png"
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StillOpts selects one still picture. Zero fields take the defaults in
// DefaultStillOpts (ActIdle, heading -2.3, scale 2, full-canvas crop,
// shadow 1); note Heading 0 and Shadow 0 therefore cannot be requested
// through StillOpts — internal callers pass explicit values instead.
type StillOpts struct {
	Act     Act
	T       float32
	Heading float32
	Scale   float32
	Crop    CropRect
	Shadow  float32
	Bones   bool
	Tweak   func(*Pose)
}

func DefaultStillOpts() StillOpts {
	return StillOpts{Act: ActIdle, Heading: -2.3, Scale: 2, Crop: fullCrop(), Shadow: 1}
}

// StillImage renders one still: the CPU rasterizer for rig characters
// (effects composited on top), the sticker for picture characters.
func StillImage(st Style, o StillOpts) *image.RGBA {
	act := o.Act
	if act == ActNone {
		act = ActIdle
	}
	heading := o.Heading
	if heading == 0 {
		heading = -2.3
	}
	scale := o.Scale
	if scale == 0 {
		scale = 2
	}
	crop := o.Crop
	if crop.W == 0 && crop.H == 0 {
		crop = fullCrop()
	}
	shadow := o.Shadow
	if shadow == 0 {
		shadow = 1
	}
	return stillImage(st, act, o.T, heading, scale, crop, shadow, o.Bones, o.Tweak)
}

func stillImage(st Style, act Act, t, heading, scale float32, crop CropRect, shadow float32, bones bool, tweak func(*Pose)) *image.RGBA {
	w := max(1, int(crop.W*scale))
	h := max(1, int(crop.H*scale))
	if st.Animal == AnimalPicture {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		// Sticker into canvas box (60, 46, 120, 120), y up.
		x0 := int((60 - crop.X) * scale)
		y0 := int((crop.Y + crop.H - 166) * scale)
		sz := int(120 * scale)
		drawImageScaled(img, StickerImage(st), image.Rect(x0, y0, x0+sz, y0+sz))
		return img
	}
	a := NewAnimator()
	a.Heading = heading
	if act == ActWalk {
		a.Gait = 1.6
	} else if act == ActRun {
		a.Gait = 2.6
	}
	a.Play(act)
	a.Seek(t)
	pose := a.Pose()
	if tweak != nil {
		tweak(&pose)
	}
	spinner := float32(-1)
	if act == ActLoading {
		spinner = frac(t)
	}
	f := BuildRig(pose, st, heading+a.Spin(), a.Eyes(), spinner, t, shadow)
	img := renderRigCPU(f, crop, scale)
	if EffectsActive(a) || bones {
		layer := effectsStillLayer(w, h, crop, scale, a, f, st, bones)
		compositeOver(img, layer)
	}
	return img
}

// recoverStraight solves straight RGBA from the same drawing composited
// over opaque white and opaque black: W-B = 255*(1-a), C = B/a per channel.
func recoverStraight(overW, overB *image.RGBA) *image.RGBA {
	b := overW.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			wi := overW.PixOffset(b.Min.X+x, b.Min.Y+y)
			bi := overB.PixOffset(b.Min.X+x, b.Min.Y+y)
			var aSum float32
			for c := 0; c < 3; c++ {
				aSum += float32(int(overW.Pix[wi+c])-int(overB.Pix[bi+c])) / 255
			}
			a := clamp01(1 - aSum/3)
			if a <= 0.004 {
				continue
			}
			oi := out.PixOffset(x, y)
			for c := 0; c < 3; c++ {
				v := float32(overB.Pix[bi+c]) / 255 / a
				out.Pix[oi+c] = byte(clamp01(v)*255 + 0.5)
			}
			out.Pix[oi+3] = byte(a*255 + 0.5)
		}
	}
	return out
}

// effectsStillLayer draws DrawEffects into a crop-sized straight-alpha
// layer via two RenderDraw passes over white/black (alpha recovery).
func effectsStillLayer(w, h int, crop CropRect, scale float32, a *Animator, f RigFrame, st Style, bones bool) *image.RGBA {
	r := ui.Rect{
		X: -crop.X * scale,
		Y: (crop.Y + crop.H - CanvasH) * scale,
		W: CanvasW * scale, H: CanvasH * scale,
	}
	render := func(bg s.Color) *image.RGBA {
		return ui.RenderDraw(w, h, 1, func(p *ui.Painter, _ ui.Rect) {
			p.Fill(ui.Rect{W: float32(w), H: float32(h)}, bg, 0)
			DrawEffects(p, r, a, f, st, bones)
		})
	}
	return recoverStraight(render(s.RGB(255, 255, 255)), render(s.RGB(0, 0, 0)))
}

// compositeOver source-over composites same-size straight-alpha src on dst.
func compositeOver(dst, src *image.RGBA) {
	b := dst.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			di := dst.PixOffset(b.Min.X+x, b.Min.Y+y)
			si := src.PixOffset(x, y)
			sa := float32(src.Pix[si+3]) / 255
			if sa <= 0 {
				continue
			}
			da := float32(dst.Pix[di+3]) / 255
			oa := sa + da*(1-sa)
			if oa <= 0 {
				continue
			}
			inv := 1 - sa
			for c := 0; c < 3; c++ {
				v := (float32(src.Pix[si+c])/255*sa + float32(dst.Pix[di+c])/255*da*inv) / oa
				dst.Pix[di+c] = byte(clamp01(v)*255 + 0.5)
			}
			dst.Pix[di+3] = byte(clamp01(oa)*255 + 0.5)
		}
	}
}

func scaleToPx(src image.Image, px float32) *image.RGBA {
	n := max(1, int(px))
	out := image.NewRGBA(image.Rect(0, 0, n, n))
	drawImageScaled(out, src, image.Rect(0, 0, n, n))
	return out
}

// StillHead is just the head, for icons and tray pictures.
func StillHead(st Style, px float32) *image.RGBA {
	if st.Animal == AnimalPicture {
		return scaleToPx(StickerImage(st), px)
	}
	side := float32(72)
	if st.Animal == AnimalBunny {
		side = 100
	}
	return stillImage(st, ActSit, 0, -1.75, px/side,
		CropRect{120 - side/2, 58 + 34, side, side}, 0, false,
		func(p *Pose) { p.HeadPitch = 0.3; p.HeadRoll = 0.1; p.EyeOpen = 1; p.EarBack = 0 })
}

// StillThumb is the gallery thumbnail (142px crop at 1.4x).
func StillThumb(st Style) *image.RGBA {
	crop := CropRect{52, 38, 142, 142}
	if st.Animal == AnimalPicture {
		crop = CropRect{52, 40, 136, 136}
	}
	return stillImage(st, ActIdle, 0, -2.2, 1.4, crop, 1, false, nil)
}

func sdRoundRect(x, y, cx, cy, hw, hh, r float32) float32 {
	qx := abs32(x-cx) - (hw - r)
	qy := abs32(y-cy) - (hh - r)
	ax := max(qx, 0)
	ay := max(qy, 0)
	return rSqrt(ax*ax+ay*ay) + min(max(qx, qy), 0) - r
}

// StillAppIcon draws the rounded-square gold icon with the head (or sticker).
func StillAppIcon(st Style, px int) *image.RGBA {
	if px <= 0 {
		px = 1024
	}
	S := float32(px) / 1024
	out := image.NewRGBA(image.Rect(0, 0, px, px))
	// Icon rect in 1024-space: (100,100,824,824) corner 186.
	cx, cy := float32(512), float32(512)
	hw := float32(412)
	corner := float32(186)
	blur := float32(24) * S
	for y := 0; y < px; y++ {
		py1024 := (float32(y) + 0.5) / S // from top
		// y-up canvas coordinate for rect tests: 1024 - py1024.
		vy := 1024 - py1024
		for x := 0; x < px; x++ {
			vx := (float32(x) + 0.5) / S
			d := sdRoundRect(vx, vy, cx, cy, hw, hw, corner) * S
			// Shadow: rect shifted down 10*S (rows), soft falloff.
			ds := sdRoundRect(vx, vy+10, cx, cy, hw, hw, corner) * S
			sa := float32(0.3) * clamp01(0.5-ds/(2*blur))
			if px > 0 {
				sa *= sa / 0.3 // gentle ease (0.3 * t^2 form, peak 0.3 at ds=-blur)
				if sa > 0.3 {
					sa = 0.3
				}
			}
			cov := clamp01(0.5 - d)
			i := out.PixOffset(x, y)
			// Gold gradient: F3CB57 at top -> DDA526 at bottom of the rect.
			frac := clamp01((py1024 - 100) / 824)
			gr := rMix(0xF3, 0xDD, frac) / 255
			gg := rMix(0xCB, 0xA5, frac) / 255
			gb := rMix(0x57, 0x26, frac) / 255
			a := cov + sa*(1-cov)
			if a <= 0 {
				continue
			}
			out.Pix[i+0] = byte(clamp01(gr*cov/a)*255 + 0.5)
			out.Pix[i+1] = byte(clamp01(gg*cov/a)*255 + 0.5)
			out.Pix[i+2] = byte(clamp01(gb*cov/a)*255 + 0.5)
			out.Pix[i+3] = byte(clamp01(a)*255 + 0.5)
		}
	}
	iconRect := image.Rect(int(100*S), int(100*S), int(924*S), int(924*S))
	if st.Animal == AnimalPicture {
		inset := image.Rect(int(210*S), int(210*S), int(814*S), int(814*S))
		drawImageScaled(out, StickerImage(st), inset)
	} else {
		side := float32(84)
		if st.Animal == AnimalBunny {
			side = 125
		}
		head := stillImage(st, ActSit, 0, -1.85, 824*S/side,
			CropRect{120 - side/2, 58 + 22, side, side}, 0, false,
			func(p *Pose) {
				p.HeadRoll = 0.1
				p.HeadPitch = 0.3
				p.TailSide = 0
				p.TailUp = 0
				p.EyeOpen = 1
				p.EarBack = 0
			})
		drawImageScaled(out, head, iconRect)
	}
	return out
}

// PNGEncode encodes img as PNG. Our *image.RGBA carries straight alpha, so
// it is handed to the encoder as *image.NRGBA (same Pix layout).
func PNGEncode(img image.Image) []byte {
	if rgba, ok := img.(*image.RGBA); ok {
		img = &image.NRGBA{Pix: rgba.Pix, Stride: rgba.Stride, Rect: rgba.Rect}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// StillSheet writes the full test sheet (16 acts x 4 times plus heading and
// character rows) on an E8E8E8 background, like Swift's Still.sheet.
func StillSheet(path string) error {
	acts := []struct {
		act Act
		ts  []float32
	}{
		{ActIdle, []float32{0, 0.6, 1.2, 1.7}},
		{ActWalk, []float32{0, 0.15, 0.3, 0.45}},
		{ActRun, []float32{0, 0.1, 0.2, 0.3}},
		{ActSit, []float32{0, 0.8, 1.6, 2.4}},
		{ActLoading, []float32{0, 0.4, 0.9, 1.3}},
		{ActSleep, []float32{0.6, 1.5, 2.4, 3.3}},
		{ActLeftPaw, []float32{0.03, 0.12, 0.2, 0.4}},
		{ActRightPaw, []float32{0.03, 0.12, 0.2, 0.4}},
		{ActBothPaws, []float32{0.03, 0.12, 0.2, 0.4}},
		{ActFall, []float32{0.2, 0.5, 1.4, 2.4}},
		{ActPurr, []float32{0.2, 0.7, 1.0, 1.5}},
		{ActStretch, []float32{0.1, 0.3, 0.6, 1.0}},
		{ActMeow, []float32{0.08, 0.3, 0.6, 1.0}},
		{ActRoll, []float32{0, 0.3, 0.7, 1.0}},
		{ActDrag, []float32{0, 0.2, 0.4, 0.6}},
		{ActWake, []float32{0.05, 0.3, 0.5, 0.8}},
	}
	const cw, chh = 200, 184
	W, H := cw*8, chh*13
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 0xE8, 0xE8, 0xE8, 0xFF
	}
	put := func(src image.Image, col, row int) {
		r := image.Rect(col*cw, row*chh, col*cw+cw, row*chh+chh)
		drawImageScaled(img, src, r)
	}
	mid := Builtins[0]
	for n, a := range acts {
		for k, t := range a.ts {
			put(stillImage(mid, a.act, t, -2.3, 1, fullCrop(), 1, false, nil), (n%2)*4+k, n/2)
		}
	}
	for k := 0; k < 8; k++ {
		put(stillImage(mid, ActWalk, 0.2, float32(k)*Pi32/4, 1, fullCrop(), 1, false, nil), k, 8)
	}
	for k := 0; k < 8; k++ {
		put(stillImage(Builtins[1], ActWalk, 0.2, float32(k)*Pi32/4, 1, fullCrop(), 1, false, nil), k, 9)
	}
	for k, st := range Builtins {
		act := ActIdle
		if k >= 8 {
			act = ActSit
		}
		put(stillImage(st, act, 0, -2.3, 1, fullCrop(), 1, false, nil), k%8, 10+k/8)
	}
	for k := 0; k < 4; k++ {
		put(stillImage(Builtins[6+k], ActWalk, 0.2, -0.6, 1, fullCrop(), 1, false, nil), 4+k, 11)
	}
	mixActs := []Act{ActSit, ActSleep, ActMeow, ActRun}
	for k := 0; k < 8; k++ {
		idx := k + 2
		if idx > 10 {
			idx = k
		}
		act := mixActs[k%4]
		t := float32(1.5)
		if k%4 == 2 {
			t = 0.3
		}
		put(stillImage(Builtins[idx], act, t, -2.3, 1, fullCrop(), 1, k == 7, nil), k, 12)
	}
	return os.WriteFile(path, PNGEncode(img), 0o644)
}
