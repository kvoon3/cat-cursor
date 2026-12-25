package main

import (
	"math"
	"testing"
)

// headingTowardsPointer checks, in screen space (y down), which way the cat
// should face: the face points from its feet towards the pointer. The rig
// and shader keep the original y-up canvas convention, where heading +pi/2
// faces up-screen (away) and -pi/2 faces down-screen (towards the viewer).
func headingTowardsPointer(dx, dy float64) float32 {
	return float32(math.Atan2(-dy/0.62, dx))
}

func runFollowerTowards(pointer V2, secs float64) *Follower {
	f := NewFollower()
	f.Size = 0.72
	f.Jump(V2{500, 500})
	for i := 0; i < 90; i++ { // settle at the start pointer
		f.Step(1.0/60.0, MouseSample{P: V2{500, 500}})
	}
	for i := 0; i < int(secs*60); i++ {
		f.Step(1.0/60.0, MouseSample{P: pointer})
	}
	return f
}

// TestFacingTowardsPointer is the regression for the y-axis flip: with screen
// points y down, a pointer below the cat must turn it down-screen (-pi/2),
// and one above must turn it up-screen (+pi/2).
func TestFacingTowardsPointer(t *testing.T) {
	// Far pointers keep the cat chasing past 0.42 s, before the settle
	// rule (idle > 0.35 s and close to the pointer) turns it to the viewer.
	const far = 3500
	cases := []struct {
		name string
		p    V2
	}{
		{"right", V2{500 + far, 500}},
		{"left", V2{500 - far, 500}},
		{"below", V2{500, 500 + far}},
		{"above", V2{500, 500 - far}},
		{"right-below", V2{500 + 2475, 500 + 2475}},
		{"left-above", V2{500 - 2475, 500 - 2475}},
	}
	for _, c := range cases {
		f := runFollowerTowards(c.p, 0.42)
		dx := float64(c.p.X) - float64(f.Pos.X)
		dy := float64(c.p.Y) - float64(f.Pos.Y)
		want := headingTowardsPointer(dx, dy)
		diff := math.Abs(float64(wrapAngle(f.Anim.Heading - want)))
		if diff > 0.12 {
			t.Errorf("%s: heading %.3f, want %.3f (off by %.3f rad; pointer at %v, cat at %v)",
				c.name, f.Anim.Heading, want, diff, c.p, f.Pos)
		}
	}
}

// TestPawsTouchPointerInScreenSpace checks the resting pose: the contact
// point in front of the paws lands on the pointer, in y-down screen points.
func TestPawsTouchPointerInScreenSpace(t *testing.T) {
	f := NewFollower()
	f.Size = 0.72
	f.Jump(V2{500, 500})
	for i := 0; i < 90; i++ {
		f.Step(1.0/60.0, MouseSample{P: V2{500, 500}})
	}
	pc := pawContact(f.Pos, f.Anim.Heading, 0.72)
	if d := math.Hypot(float64(pc.X)-500, float64(pc.Y)-500); d >= 2 {
		t.Errorf("paw contact (%.2f, %.2f) is %.2f px from pointer (500, 500); heading %.3f pos %v",
			pc.X, pc.Y, d, f.Anim.Heading, f.Pos)
	}
}

// TestCatWindowGeometryPlacesFeetAtFeet checks the y-down window placement:
// mygo's SetPosition is the top-left corner, while the canvas ground point
// sits OriginU.y units above the canvas bottom.
func TestCatWindowGeometryPlacesFeetAtFeet(t *testing.T) {
	pos := V2{500, 300}
	k := 0.72
	ox, oy, _, _ := catWindowGeometry(pos, 72, 1)
	feetY := oy + (float64(CanvasH)-float64(OriginU.Y))*k
	if math.Abs(feetY-300) > 0.01 {
		t.Errorf("feet y = %.2f, want 300 (window top %.2f)", feetY, oy)
	}
	if math.Abs(ox+float64(OriginU.X)*k-500) > 0.01 {
		t.Errorf("feet x = %.2f, want 500", ox+float64(OriginU.X)*k)
	}
	ox, oy, _, _ = catWindowGeometry(pos, 72, 0.62)
	q := k * 0.62
	if math.Abs(oy+(float64(CanvasH)-float64(OriginU.Y))*q-300) > 0.01 {
		t.Errorf("shrunk feet y = %.2f, want 300", oy+(float64(CanvasH)-float64(OriginU.Y))*q)
	}
}
