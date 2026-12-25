package main

import (
	"math"
	"testing"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 0.001 }

// TestCatWindowGeometry pins the feet-anchored window placement, including
// the shrink-around-feet branch used over menus.
func TestCatWindowGeometry(t *testing.T) {
	pos := V2{500, 300}
	ox, oy, w, h := catWindowGeometry(pos, 72, 1)
	// k = 0.72; top-left = pos - (OriginU.x, CanvasH-OriginU.y)*k.
	const drop = 220 - 58 // CanvasH - OriginU.y
	if !approx(w, 172.8) || !approx(h, 158.4) {
		t.Errorf("size = %v x %v, want 172.8 x 158.4", w, h)
	}
	if !approx(ox, 500-120*0.72) || !approx(oy, 300-drop*0.72) {
		t.Errorf("origin = %v,%v want %v,%v", ox, oy, 500-120*0.72, 300-drop*0.72)
	}
	// Feet stay fixed under shrink: origin + (OriginU.x, drop)*q == pos.
	ox, oy, w, h = catWindowGeometry(pos, 72, 0.62)
	q := 0.72 * 0.62
	if !approx(ox+120*q, 500) || !approx(oy+drop*q, 300) {
		t.Errorf("shrunk origin %v,%v does not keep feet at %v,%v", ox, oy, pos.X, pos.Y)
	}
	if !approx(w, 172.8*0.62) || !approx(h, 158.4*0.62) {
		t.Errorf("shrunk size = %v x %v", w, h)
	}
	// Shrink within the 0.5% tolerance takes the unshrunk branch.
	ox, oy, w, h = catWindowGeometry(pos, 100, 0.997)
	if !approx(w, 240) || !approx(ox, 380) {
		t.Errorf("near-1 shrink = origin %v size %v, want unshrunk", ox, w)
	}
	// Different model sizes scale linearly.
	_, _, w2, _ := catWindowGeometry(pos, 36, 1)
	if !approx(w2, 86.4) {
		t.Errorf("half size width = %v, want 86.4", w2)
	}
}

// TestSelfTestSampleAt pins the scripted-pointer timeline.
func TestSelfTestSampleAt(t *testing.T) {
	const cx, cy = 960, 540
	m, ok := selfTestSampleAt(cx, cy, 0)
	if !ok || m.P.X != cx+300 || m.P.Y != cy {
		t.Errorf("t=0: %v ok=%v, want (%v,%v)", m.P, ok, cx+300, cy)
	}
	m, ok = selfTestSampleAt(cx, cy, 0.5)
	if !ok || m.LeftClicks != 0 || m.Scroll != 0 {
		t.Errorf("t=0.5: %+v ok=%v", m, ok)
	}
	m, _ = selfTestSampleAt(cx, cy, 2.2)
	if m.LeftClicks != 1 {
		t.Errorf("t=2.2 clicks = %d, want 1", m.LeftClicks)
	}
	m, _ = selfTestSampleAt(cx, cy, 2.0)
	if m.LeftClicks != 0 {
		t.Errorf("t=2.0 clicks = %d, want 0", m.LeftClicks)
	}
	m, _ = selfTestSampleAt(cx, cy, 3.5)
	if m.Scroll != 5 {
		t.Errorf("t=3.5 scroll = %v, want 5", m.Scroll)
	}
	m, _ = selfTestSampleAt(cx, cy, 4.4)
	if m.Volume == nil || *m.Volume != 0.8 {
		t.Errorf("t=4.4 volume = %v, want 0.8", m.Volume)
	}
	m, _ = selfTestSampleAt(cx, cy, 6)
	if m.P.Y != cy || math.Abs(float64(m.P.X-cx)) > 160 {
		t.Errorf("t=6 shake pos = %v", m.P)
	}
	m, _ = selfTestSampleAt(cx, cy, 8)
	if m.P.X != cx || m.P.Y != cy {
		t.Errorf("t=8 rest = %v, want centre", m.P)
	}
	if _, ok := selfTestSampleAt(cx, cy, 10); ok {
		t.Error("t=10 should end the script")
	}
	if _, ok := selfTestSampleAt(cx, cy, 11); ok {
		t.Error("t=11 should end the script")
	}
}

// TestRunLogicTest runs the full ported logic suite headlessly.
func TestRunLogicTest(t *testing.T) {
	t.Setenv("CATCURSOR_DIR", t.TempDir())
	if !RunLogicTest() {
		t.Fatal("RunLogicTest reported failures")
	}
}

// TestStyleKey checks the icon cache key follows style content.
func TestStyleKey(t *testing.T) {
	a := Builtins[0]
	b := a
	if styleKey(a) != styleKey(b) {
		t.Error("equal styles must share a key")
	}
	b.Fur = "3366FF"
	if styleKey(a) == styleKey(b) {
		t.Error("different fur must change the key")
	}
}
