package main

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui/shader"
)

// Self-goldens: SHA-256 of the straight-alpha Pix of fixed stills rendered
// by raster.go at scale 1. They pin the rig+raster port to itself (the
// Swift original has no byte-identical reference); regenerate only with a
// deliberate rig/shader change.
const (
	goldenMidnightIdle  = "fa86fc8a336140621e927ec11e6928f5987a370caa4120568d05631c01eeb79b"
	goldenMarmaladeIdle = "25e773e595823d2aefc27a98abe9dc5fd18062437d79ea70aec30c1265468d66"
	goldenTuxedoSit     = "acbb142e103c3e8891e7359d508820e40424d8f1e70de3c367f04dfa3ec58810"
	goldenFoxRun        = "81d9dd79d8b60bb9cfd31c7921aae05cd5d2c90696802ad37fc1276b7b709a60"
	goldenSantaIdle     = "cf45219be56048558a276f70d0af1e9099a6e0f69a7103aabedd86d92e4b50bf"
)

func TestShaderCompiles(t *testing.T) {
	if catShader == nil {
		t.Fatal("cat shader is nil")
	}
	if _, err := shader.Compile(catSrc); err != nil {
		t.Fatalf("shader compile: %v", err)
	}
}

func TestPrimCountMax(t *testing.T) {
	maxN := 0
	check := func(st Style) {
		for _, act := range AllActs {
			for _, tt := range []float32{0, 0.35, 1.1, 2.2} {
				a := NewAnimator()
				a.Play(act)
				a.Seek(tt)
				spinner := float32(-1)
				if act == ActLoading {
					spinner = frac(tt)
				}
				f := BuildRig(a.Pose(), st, a.Heading+a.Spin(), a.Eyes(), spinner, tt, 1)
				if len(f.Prims) > maxN {
					maxN = len(f.Prims)
				}
				if len(f.Prims) > 48 {
					t.Fatalf("prims %d > 48 for %s %s %s t=%v", len(f.Prims), st.ID, st.Animal, st.Accessory, tt)
				}
			}
		}
	}
	for _, b := range Builtins {
		check(b)
	}
	for _, an := range AllAnimals {
		for _, acc := range AllAccessories {
			st := DefaultStyle()
			st.Animal = an
			st.Accessory = acc
			check(st)
		}
	}
	if maxN == 0 {
		t.Fatal("no prims counted")
	}
	t.Logf("max prims: %d", maxN)
}

func TestStillBuiltins(t *testing.T) {
	for _, st := range Builtins {
		img := StillImage(st, StillOpts{Scale: 1})
		b := img.Bounds()
		if b.Dx() != 240 || b.Dy() != 220 {
			t.Fatalf("%s: size %v, want 240x220", st.ID, b)
		}
		for _, c := range [][2]int{{0, 0}, {239, 0}, {0, 219}, {239, 219}} {
			if a := img.Pix[img.PixOffset(c[0], c[1])+3]; a != 0 {
				t.Errorf("%s: corner %v alpha %d, want 0", st.ID, c, a)
			}
		}
		opaque := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] == 255 {
				opaque++
			}
		}
		if opaque < 500 {
			t.Errorf("%s: only %d opaque pixels", st.ID, opaque)
		}
	}
}

func goldenHash(t *testing.T, st Style, act Act, tt float32) string {
	t.Helper()
	img := stillImage(st, act, tt, -2.3, 1, fullCrop(), 1, false, nil)
	sum := sha256.Sum256(img.Pix)
	return hex.EncodeToString(sum[:])
}

func TestGoldens(t *testing.T) {
	cases := []struct {
		name string
		st   Style
		act  Act
		tt   float32
		want string
	}{
		{"Midnight idle", Builtins[0], ActIdle, 0.6, goldenMidnightIdle},
		{"Marmalade idle", Builtins[1], ActIdle, 0.6, goldenMarmaladeIdle},
		{"Tuxedo sit", Builtins[2], ActSit, 1.0, goldenTuxedoSit},
		{"Fox run", Builtins[6], ActRun, 0.2, goldenFoxRun},
		{"Santa idle", Builtins[10], ActIdle, 0.6, goldenSantaIdle},
	}
	for _, c := range cases {
		got := goldenHash(t, c.st, c.act, c.tt)
		t.Logf("golden %s: %s", c.name, got)
		if c.want != "" && got != c.want {
			t.Errorf("%s: sha256 %s, want %s", c.name, got, c.want)
		}
	}
	// Determinism: same still twice must match byte for byte.
	a := goldenHash(t, Builtins[0], ActIdle, 0.6)
	b := goldenHash(t, Builtins[0], ActIdle, 0.6)
	if a != b {
		t.Errorf("non-deterministic raster: %s vs %s", a, b)
	}
}

func TestStillDims(t *testing.T) {
	h := StillHead(Builtins[0], 96)
	if h.Bounds().Dx() != 96 || h.Bounds().Dy() != 96 {
		t.Errorf("head %v, want 96x96", h.Bounds())
	}
	icon := StillAppIcon(Builtins[0], 256)
	if icon.Bounds().Dx() != 256 || icon.Bounds().Dy() != 256 {
		t.Fatalf("appicon %v, want 256x256", icon.Bounds())
	}
	if a := icon.Pix[icon.PixOffset(0, 0)+3]; a != 0 {
		t.Errorf("appicon corner alpha %d, want 0", a)
	}
	ci := icon.PixOffset(128, 40)
	if icon.Pix[ci+3] == 0 {
		t.Errorf("appicon top-centre is transparent")
	}
	th := StillThumb(Builtins[0])
	if th.Bounds().Dx() != 198 || th.Bounds().Dy() != 198 {
		t.Errorf("thumb %v, want 198x198", th.Bounds())
	}
	thF := StillThumb(Builtins[11])
	if thF.Bounds().Dx() != 190 || thF.Bounds().Dy() != 190 {
		t.Errorf("frog thumb %v, want 190x190", thF.Bounds())
	}
}

func TestStickerCache(t *testing.T) {
	frog := Builtins[11]
	img := StickerImage(frog)
	if img.Bounds().Dx() != 360 || img.Bounds().Dy() != 360 {
		t.Fatalf("sticker %v, want 360x360", img.Bounds())
	}
	for _, c := range [][2]int{{0, 0}, {359, 0}, {0, 359}, {359, 359}} {
		if a := img.Pix[img.PixOffset(c[0], c[1])+3]; a != 0 {
			t.Errorf("sticker corner %v alpha %d, want 0", c, a)
		}
	}
	if a := img.Pix[img.PixOffset(180, 180)+3]; a < 200 {
		t.Errorf("sticker centre alpha %d, want >200", a)
	}
	if again := StickerImage(frog); again != img {
		t.Errorf("sticker cache miss (different pointer)")
	}
}

func TestEffectsActiveMap(t *testing.T) {
	want := map[Act]bool{
		ActIdle: false, ActWalk: false, ActRun: false, ActSit: false,
		ActLoading: false, ActSleep: true, ActWake: false,
		ActLeftPaw: true, ActRightPaw: true, ActBothPaws: true,
		ActDrag: false, ActFall: true, ActPurr: true,
		ActStretch: false, ActMeow: true, ActRoll: false,
	}
	for act, w := range want {
		a := NewAnimator()
		a.Play(act)
		if got := EffectsActive(a); got != w {
			t.Errorf("%s: EffectsActive %v, want %v", act, got, w)
		}
	}
}

func TestBonesCount(t *testing.T) {
	a := NewAnimator()
	a.Play(ActIdle)
	a.Seek(0.5)
	f := BuildRig(a.Pose(), Builtins[0], a.Heading, a.Eyes(), -1, 0.5, 1)
	if len(f.Bones) != 8 {
		t.Fatalf("bone chains %d, want 8 (4 legs, tail, spine, 2 ears)", len(f.Bones))
	}
	for i, b := range f.Bones {
		if len(b) < 2 {
			t.Errorf("bone chain %d has %d points", i, len(b))
		}
	}
}

// TestVisuals writes the parity PNGs into out/ (run with
// CATCURSOR_VISUALS=1). Not part of the normal test run.
func TestVisuals(t *testing.T) {
	if os.Getenv("CATCURSOR_VISUALS") == "" {
		t.Skip("set CATCURSOR_VISUALS=1")
	}
	outDir := filepath.Join("out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, img image.Image) {
		if err := os.WriteFile(filepath.Join(outDir, name), PNGEncode(img), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", name)
	}
	fill := func(img *image.RGBA, r, g, b uint8) {
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, 255
		}
	}
	// characters.png: 12 builtins, 6x2 on E8E8E8.
	{
		const cw, chh = 320, 300
		img := image.NewRGBA(image.Rect(0, 0, cw*6, chh*2))
		fill(img, 0xE8, 0xE8, 0xE8)
		poses := []Act{ActIdle, ActWalk, ActSit, ActIdle, ActIdle, ActSit, ActIdle, ActIdle, ActSit, ActIdle, ActIdle, ActIdle}
		for k, st := range Builtins {
			tt := float32(0.6)
			if poses[k] == ActWalk {
				tt = 0.2
			}
			if poses[k] == ActSit {
				tt = 1.0
			}
			src := stillImage(st, poses[k], tt, -2.3, 1.25, fullCrop(), 1, false, nil)
			col, row := k%6, k/6
			x0 := col*cw + (cw-300)/2
			y0 := row*chh + (chh-275)/2
			drawImageScaled(img, src, image.Rect(x0, y0, x0+300, y0+275))
		}
		write("characters.png", img)
	}
	// reactions.png: 10 acts, 5x2 on E8E8E8, Midnight.
	{
		const cw, chh = 360, 320
		img := image.NewRGBA(image.Rect(0, 0, cw*5, chh*2))
		fill(img, 0xE8, 0xE8, 0xE8)
		type cell struct {
			act     Act
			tt      float32
			heading float32
		}
		cells := []cell{
			{ActWalk, 0.2, -2.3}, {ActLeftPaw, 0.18, -2.3}, {ActRightPaw, 0.18, -2.3},
			{ActDrag, 0.2, -2.3}, {ActWalk, 0.2, -1.5708},
			{ActPurr, 1.9, -2.3}, {ActMeow, 0.3, -2.3}, {ActFall, 1.4, -2.3},
			{ActLoading, 0.9, -2.3}, {ActSleep, 2.4, -2.3},
		}
		for k, c := range cells {
			src := stillImage(Builtins[0], c.act, c.tt, c.heading, 1.4, fullCrop(), 1, false, nil)
			col, row := k%5, k/5
			x0 := col*cw + (cw-336)/2
			y0 := row*chh + (chh-308)/2
			drawImageScaled(img, src, image.Rect(x0, y0, x0+336, y0+308))
		}
		write("reactions.png", img)
	}
	write("thumb-midnight.png", StillThumb(Builtins[0]))
	write("appicon.png", StillAppIcon(Builtins[0], 512))
	write("head.png", StillHead(Builtins[0], 256))
	if err := StillSheet(filepath.Join(outDir, "sheet.png")); err != nil {
		t.Fatal(err)
	}
	t.Log("wrote sheet.png")
}
