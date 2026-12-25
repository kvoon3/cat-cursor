package main

import (
	"image"

	"github.com/egoist/mygo/ui"
)

// DrawCat paints the live character into r (canvas 240x220 mapped to r):
// the GPU shader when the painter is accelerated, else a CPU raster bitmap.
// Picture styles draw the sticker. Effects follow when active (or bones).
func DrawCat(p *ui.Painter, r ui.Rect, a *Animator, st Style, bones bool) {
	if r.W <= 4 || r.H <= 4 {
		return
	}
	spinner := float32(-1)
	if a.Act() == ActLoading {
		spinner = frac(a.Time() * 1.1)
	}
	f := BuildRig(a.Pose(), st, a.Heading+a.Spin(), a.Eyes(), spinner, a.Time(), 1)
	pic := st.Animal == AnimalPicture
	if pic {
		drawSticker(p, r, a, st)
	} else if p.Accelerated() {
		drawCatShader(p, r, f)
	} else {
		// CPU fallback (tester / offscreen): rasterize at the rect's
		// device-pixel size and stretch it into r.
		wpx := int(r.W*p.Scale() + 0.5)
		hpx := int(r.H*p.Scale() + 0.5)
		if wpx < 1 {
			wpx = 1
		}
		if hpx < 1 {
			hpx = 1
		}
		img := renderRigCPU(f, fullCrop(), float32(wpx)/CanvasW)
		bmp := ui.NewBitmap(&image.NRGBA{Pix: img.Pix, Stride: img.Stride, Rect: img.Rect})
		p.Image(bmp, r, ui.FillBox)
	}
	if EffectsActive(a) || (bones && !pic) {
		DrawEffects(p, r, a, f, st, bones && !pic)
	}
}
