package main

import (
	"encoding/json"
	"fmt"
	"math"
	mrand "math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func check(t *testing.T, name string, ok bool, note ...any) {
	t.Helper()
	if !ok {
		t.Errorf("FAIL %s %s", name, fmt.Sprint(note...))
	}
}

func runFrames(f *Follower, secs float64, g func(t float64, i int) MouseSample) map[Act]bool {
	s := map[Act]bool{}
	for i := 0; i < int(secs*60); i++ {
		f.Step(1.0/60.0, g(float64(i)/60, i))
		s[f.Anim.Act()] = true
	}
	return s
}

func at(x, y float32) MouseSample { return MouseSample{P: V2{x, y}} }

func freshFollower() *Follower {
	f := NewFollower()
	f.Size = 0.72
	f.Jump(V2{500, 500})
	runFrames(f, 1.5, func(t float64, i int) MouseSample { return at(500, 500) })
	return f
}

func cuesOf(secs float64, g func(t float64, i int) MouseSample) []Act {
	f := freshFollower()
	var l []Act
	for i := 0; i < int(secs*60); i++ {
		f.Step(1.0/60.0, g(float64(i)/60, i))
		if f.Cue != nil {
			l = append(l, *f.Cue)
		}
	}
	return l
}

func actSliceEqual(a, b []Act) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestLogic is the port of SelfTest.logic: every reaction, checked with a
// scripted mouse so the real pointer is never moved.
func TestLogic(t *testing.T) {
	f := freshFollower()
	check(t, "settles to idle", f.Anim.Act() == ActIdle, f.Anim.Act())
	paw := ProjectGround(cos32(f.Anim.Heading)*33, sin32(f.Anim.Heading)*33)
	check(t, "paws rest on the pointer",
		math.Hypot(float64(f.Pos.X)+float64(paw.X)*0.72-500, float64(f.Pos.Y)+float64(paw.Y)*0.72-501) < 2,
		f.Pos, paw)

	for _, d := range []struct {
		name string
		x, y float32
	}{
		{"right", 900, 500},
		{"left", 100, 500},
		{"up", 500, 900},
		{"down", 500, 100},
	} {
		f := freshFollower()
		s := runFrames(f, 0.6, func(t float64, i int) MouseSample { return at(d.x, d.y) })
		check(t, "runs "+d.name, s[ActRun])
		check(t, "catches up "+d.name,
			math.Hypot(float64(f.Pos.X)-float64(d.x), float64(f.Pos.Y)-float64(d.y)) < 45, f.Gap)
	}

	f = freshFollower()
	check(t, "slow move walks", runFrames(f, 1, func(t float64, i int) MouseSample {
		return at(float32(500+90*t), 500)
	})[ActWalk])

	clickTest := func(name string, set func(m *MouseSample, i int), act Act) {
		f := freshFollower()
		s := runFrames(f, 0.1, func(t float64, i int) MouseSample {
			m := at(500, 500)
			set(&m, i)
			return m
		})
		check(t, name, s[act])
	}
	clickTest("left click", func(m *MouseSample, i int) {
		if i == 2 {
			m.LeftClicks = 1
		}
	}, ActLeftPaw)
	clickTest("right click", func(m *MouseSample, i int) {
		if i == 2 {
			m.RightClicks = 1
		}
	}, ActRightPaw)
	clickTest("middle click", func(m *MouseSample, i int) {
		if i == 2 {
			m.OtherClicks = 1
		}
	}, ActBothPaws)

	f = freshFollower()
	check(t, "drag", runFrames(f, 0.5, func(t float64, i int) MouseSample {
		m := at(float32(500+100*t), 500)
		m.Left = true
		if i == 0 {
			m.LeftClicks = 1
		}
		return m
	})[ActDrag])
	runFrames(f, 1, func(t float64, i int) MouseSample { return at(550, 500) })
	check(t, "drag ends", f.Anim.Act() == ActIdle, f.Anim.Act())

	f = freshFollower()
	check(t, "scroll rolls", runFrames(f, 0.4, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Scroll = 4
		return m
	})[ActRoll])
	runFrames(f, 1, func(t float64, i int) MouseSample { return at(500, 500) })
	check(t, "roll ends", f.Anim.Act() == ActIdle, f.Anim.Act())

	f = freshFollower()
	check(t, "volume talks", runFrames(f, 0.1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 1 {
			v := float32(0.5)
			m.Volume = &v
		}
		return m
	})[ActMeow])

	f = freshFollower()
	check(t, "busy waits", runFrames(f, 0.2, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Busy = true
		return m
	})[ActLoading])

	f = freshFollower()
	s := runFrames(f, 1.6, func(t float64, i int) MouseSample {
		return at(float32(500+35*math.Sin(t*2*math.Pi*3)), 500)
	})
	check(t, "gentle shake purrs", s[ActPurr] && !s[ActFall])
	f = freshFollower()
	s = runFrames(f, 1.6, func(t float64, i int) MouseSample {
		return at(float32(500+150*math.Sin(t*2*math.Pi*4)), 500)
	})
	check(t, "hard shake falls", s[ActFall] && !s[ActPurr])

	f = freshFollower()
	s = runFrames(f, 60, func(t float64, i int) MouseSample { return at(500, 500) })
	check(t, "sits, then sleeps", s[ActSit] && f.Anim.Act() == ActSleep, f.Anim.Act())
	check(t, "wakes", runFrames(f, 0.3, func(t float64, i int) MouseSample {
		return at(530, 500)
	})[ActWake])

	f = freshFollower()
	f.AllowSleep = false
	check(t, "no nap when off", !runFrames(f, 60, func(t float64, i int) MouseSample {
		return at(500, 500)
	})[ActSleep])

	cueTest := func(name string, want []Act, secs float64, g func(t float64, i int) MouseSample) {
		check(t, name, actSliceEqual(cuesOf(secs, g), want))
	}
	cueTest("one sound per click", []Act{ActLeftPaw}, 1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 2 {
			m.LeftClicks = 1
		}
		return m
	})
	cueTest("one sound per scroll", []Act{ActRoll}, 1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Scroll = 4
		return m
	})
	cueTest("one sound per volume change", []Act{ActMeow}, 1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 1 {
			v := float32(0.5)
			m.Volume = &v
		}
		return m
	})
	cueTest("hard shake sounds once", []Act{ActFall}, 1.6, func(t float64, i int) MouseSample {
		return at(float32(500+150*math.Sin(t*2*math.Pi*4)), 500)
	})
	cueTest("moving and resting are silent", nil, 60, func(t float64, i int) MouseSample {
		return at(float32(500+math.Min(400, 300*t)), 500)
	})

	for i := 0; i < 200; i++ {
		r := RandomStyle(mrand.New(mrand.NewPCG(uint64(i)+1, 0x9E3779B97F4A7C15)))
		data, err := json.Marshal(r)
		if err != nil {
			t.Errorf("style round trip marshal: %v", err)
			continue
		}
		var back Style
		if err := json.Unmarshal(data, &back); err != nil {
			t.Errorf("style round trip unmarshal: %v", err)
			continue
		}
		if !back.Equal(r) {
			t.Errorf("style round trip %d mismatch", i)
		}
	}

	f = freshFollower()
	runFrames(f, 0.6, func(t float64, i int) MouseSample { return at(900, 500) })
	runFrames(f, 1.5, func(t float64, i int) MouseSample { return at(900, 500) })
	check(t, "turns back to face you", math.Abs(float64(wrapAngle(f.Anim.Heading+0.8))) < 0.1, f.Anim.Heading)
}

// TestModelPersistence ports the Model section of SelfTest.logic.
func TestModelPersistence(t *testing.T) {
	t.Setenv("CATCURSOR_DIR", t.TempDir())

	q := NewModel()
	wasSounds, wasVol := q.Sounds(), q.SoundVolume()
	q.SetSounds(false)
	q.SetSoundVolume(0.3)
	r := NewModel()
	check(t, "sound settings are remembered", !r.Sounds() && r.SoundVolume() == 0.3)
	q.SetSounds(wasSounds)
	q.SetSoundVolume(wasVol)

	a := NewModel()
	a.SetSelected("marmalade")
	a.Edit(func(s *Style) { s.Fur = "3366FF" })
	a.Edit(func(s *Style) { s.Name = "Blue" })
	check(t, "editing a built-in makes one copy",
		len(a.Custom()) == 1 && a.Current().Name == "Blue" && Builtins[1].Fur == "F08C2E",
		len(a.Custom()), a.Current().Name)
	a.Save()
	b := NewModel()
	same := len(b.Custom()) == len(a.Custom())
	if same {
		for i := range a.Custom() {
			if !a.Custom()[i].Equal(b.Custom()[i]) {
				same = false
			}
		}
	}
	check(t, "custom style survives a restart", same && a.Current().Equal(b.Current()))
	b.Remove(b.Current())
	check(t, "delete falls back to Midnight", len(b.Custom()) == 0 && b.Current().ID == "midnight")
}

// TestStyleJSON pins the Swift Codable wire format.
func TestStyleJSON(t *testing.T) {
	data, err := json.Marshal(DefaultStyle())
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "name", "animal", "pattern", "fur", "fur2", "eye", "pupil", "pupilSize", "eyeSize", "outline", "outlineWidth", "inner", "nose", "accent", "accessory", "accessoryColor", "chub", "head", "ears", "tail", "fluff", "word", "emoji"} {
		if _, ok := m[key]; !ok {
			t.Errorf("missing json key %q", key)
		}
	}
	if _, ok := m["imageFile"]; ok {
		t.Error("imageFile should be omitted when nil")
	}
	img := "pic.png"
	s := DefaultStyle()
	s.ImageFile = &img
	data, _ = json.Marshal(s)
	var m2 map[string]any
	json.Unmarshal(data, &m2)
	if m2["imageFile"] != "pic.png" {
		t.Errorf("imageFile = %v, want pic.png", m2["imageFile"])
	}
	if m2["animal"] != "cat" || m2["accessory"] != "none" {
		t.Errorf("animal/accessory should encode as raw strings: %v %v", m2["animal"], m2["accessory"])
	}
	if m2["pattern"] != float64(0) {
		t.Errorf("pattern should encode as int: %v", m2["pattern"])
	}
}

func poseFinite(p Pose) bool {
	ok := func(x float32) bool { return !math.IsNaN(float64(x)) && !math.IsInf(float64(x), 0) }
	for _, v := range []V3{p.Hip, p.Chest, p.Head, p.Fl, p.Fr, p.Hl, p.Hr, p.TailBase} {
		if !ok(v.X) || !ok(v.Y) || !ok(v.Z) {
			return false
		}
	}
	for _, x := range []float32{p.HeadYaw, p.HeadPitch, p.HeadRoll, p.EarBack, p.TailUp, p.TailCurl, p.TailSide, p.TailSideCurl, p.RollX, p.RollY, p.Lift, p.HipR, p.ChestR, p.EyeOpen, p.Mouth, p.Tuck} {
		if !ok(x) {
			return false
		}
	}
	return true
}

func vec4Finite(v [4]float32) bool {
	for _, x := range v {
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return false
		}
	}
	return true
}

func checkRigFinite(t *testing.T, name string, rig RigFrame) {
	t.Helper()
	for i, p := range rig.Prims {
		for _, v := range [][4]float32{p.A, p.B, p.Sh, p.Up, p.Info} {
			if !vec4Finite(v) {
				t.Errorf("%s prim %d has non-finite values: %+v", name, i, v)
			}
		}
	}
	for _, v := range [][4]float32{rig.U.View, rig.U.HeadC, rig.U.HeadF, rig.U.HeadL, rig.U.HeadU, rig.U.Fur, rig.U.Fur2, rig.U.Eye, rig.U.Pupil, rig.U.Outline, rig.U.Line, rig.U.Inner, rig.U.Acc, rig.U.P1, rig.U.P2, rig.U.P3} {
		if !vec4Finite(v) {
			t.Errorf("%s uniform has non-finite values: %+v", name, v)
		}
	}
	if !vec4Finite([4]float32{rig.Head.X, rig.Head.Y, rig.EarTop.X, rig.EarTop.Y}) ||
		!vec4Finite([4]float32{rig.Paw.X, rig.Paw.Y}) {
		t.Errorf("%s anchors are not finite", name)
	}
}

func hasPart(t *testing.T, name string, rig RigFrame, part Part) {
	t.Helper()
	for _, p := range rig.Prims {
		if p.Info[0] == float32(part) {
			return
		}
	}
	t.Errorf("%s has no prim of part %v", name, part)
}

func TestBuildRig(t *testing.T) {
	if g := ProjectGround(10, 20); g.X != 10 || g.Y != 20*camS {
		t.Errorf("ProjectGround(10, 20) = %v", g)
	}

	rig := BuildRig(DefaultPose(), Builtins[0], -2.3, EyeModeOpen, -1, 0.25, 1)
	checkRigFinite(t, "midnight idle", rig)
	if len(rig.Prims) != 24 {
		t.Errorf("midnight idle prim count = %d, want 24", len(rig.Prims))
	}
	if len(rig.Bones) != 8 {
		t.Errorf("cat bone count = %d, want 8", len(rig.Bones))
	}
	if rig.U.View[2] != float32(len(rig.Prims)) || rig.U.View[3] != 0.25 {
		t.Errorf("View = %v", rig.U.View)
	}
	if rig.U.P1[2] != float32(EyeModeOpen) || rig.U.P1[3] != 1 {
		t.Errorf("P1 = %v", rig.U.P1)
	}
	if rig.U.Fur[3] != 1 || rig.U.Line[3] != 1 {
		t.Errorf("colour alpha must be 1: fur %v line %v", rig.U.Fur, rig.U.Line)
	}
	for _, bone := range rig.Bones {
		if len(bone) < 2 {
			t.Errorf("bone with %d points", len(bone))
		}
	}

	rigFox := BuildRig(DefaultPose(), Builtins[6], -0.8, EyeModeOpen, -1, 0, 1)
	checkRigFinite(t, "fox", rigFox)
	hasPart(t, "fox", rigFox, PartMuzzle)
	rigBunny := BuildRig(DefaultPose(), Builtins[7], -2.3, EyeModeOpen, -1, 0, 1)
	checkRigFinite(t, "bunny", rigBunny)
	hasPart(t, "bunny", rigBunny, PartWhite)
	rigSanta := BuildRig(DefaultPose(), Builtins[9], -2.3, EyeModeOpen, -1, 0, 1)
	checkRigFinite(t, "santa", rigSanta)
	hasPart(t, "santa", rigSanta, PartAcc)

	roll := DefaultPose()
	roll.RollX = Pi32 / 2
	roll.RollY = 1.3
	rigRoll := BuildRig(roll, Builtins[0], -2.3, EyeModeDizzy, -1, 0, 1)
	checkRigFinite(t, "rolled", rigRoll)
	if len(rigRoll.Prims) != 24 {
		t.Errorf("rolled prim count = %d, want 24", len(rigRoll.Prims))
	}

	// picture style with a custom fur colour still builds
	pic := DefaultStyle()
	pic.Animal = AnimalPicture
	rigPic := BuildRig(DefaultPose(), pic, 0.4, EyeModeHappy, 0.5, 3.2, 0.5)
	checkRigFinite(t, "picture", rigPic)
}

func TestAnimator(t *testing.T) {
	for _, act := range AllActs {
		a := NewAnimator()
		a.Play(act)
		dur, timed := act.Duration()
		steps := 60
		if timed {
			steps = int(dur*60) + 6
		}
		for i := 0; i < steps; i++ {
			a.Step(1.0 / 60)
		}
		if timed && !a.Finished() {
			t.Errorf("%s never finished", act)
		}
		if !poseFinite(a.Pose()) {
			t.Errorf("%s produced a non-finite pose", act)
		}
		if a.Act() != act {
			t.Errorf("act changed from %v to %v", act, a.Act())
		}
	}

	// Play without restart keeps the clock; with restart it resets it.
	a := NewAnimator()
	a.Play(ActLeftPaw)
	for i := 0; i < 10; i++ {
		a.Step(1.0 / 60)
	}
	tBefore := a.T()
	a.Play(ActLeftPaw)
	if a.T() != tBefore {
		t.Error("re-play without restart reset t")
	}
	a.Play(ActLeftPaw, true)
	if a.T() != 0 {
		t.Error("re-play with restart did not reset t")
	}

	eyes := func(act Act, at float32) EyeMode {
		a := NewAnimator()
		a.Play(act)
		a.Seek(at)
		return a.Eyes()
	}
	if got := eyes(ActSleep, 0.5); got != EyeModeOpen {
		t.Errorf("sleep eyes at 0.5 = %v", got)
	}
	if got := eyes(ActSleep, 1.0); got != EyeModeClosed {
		t.Errorf("sleep eyes at 1.0 = %v", got)
	}
	if got := eyes(ActPurr, 1.0); got != EyeModeHappy {
		t.Errorf("purr eyes = %v", got)
	}
	if got := eyes(ActMeow, 0.5); got != EyeModeHappy {
		t.Errorf("meow eyes = %v", got)
	}
	if got := eyes(ActFall, 1.5); got != EyeModeDizzy {
		t.Errorf("fall eyes = %v", got)
	}
	if got := eyes(ActWake, 0.3); got != EyeModeClosed {
		t.Errorf("wake eyes at 0.3 = %v", got)
	}
	if got := eyes(ActWake, 0.7); got != EyeModeOpen {
		t.Errorf("wake eyes at 0.7 = %v", got)
	}
	if got := eyes(ActStretch, 0.5); got != EyeModeClosed {
		t.Errorf("stretch eyes at 0.5 = %v", got)
	}
	if got := eyes(ActStretch, 1.2); got != EyeModeOpen {
		t.Errorf("stretch eyes at 1.2 = %v", got)
	}
	if got := eyes(ActIdle, 0.5); got != EyeModeOpen {
		t.Errorf("idle eyes = %v", got)
	}

	blend := BlendPose(DefaultPose(), Pose{
		Hip: V3{-8, 0, 17}, Chest: V3{4, 0, 38}, Head: V3{9, 0, 63},
		Fl: V3{12, 5, 5}, Fr: V3{12, -5, 5}, Hl: V3{5, 11, 5}, Hr: V3{5, -11, 5},
		TailBase: V3{-13, 0, -10},
	}, 0)
	if blend != DefaultPose() {
		t.Error("BlendPose with t=0 changed the pose")
	}

	a2 := NewAnimator()
	a2.Play(ActPurr)
	a2.Seek(1.0)
	if a2.Spin() <= 0 {
		t.Errorf("purr spin = %v, want > 0", a2.Spin())
	}
	a3 := NewAnimator()
	a3.Play(ActFall)
	a3.Seek(0.5)
	if a3.Spin() <= 0 {
		t.Errorf("fall spin = %v, want > 0", a3.Spin())
	}
	a4 := NewAnimator()
	if a4.Spin() != 0 {
		t.Errorf("idle spin = %v, want 0", a4.Spin())
	}
	a4.Play(ActRoll)
	for i := 0; i < 30; i++ {
		a4.Step(1.0 / 60)
	}
	if a4.RollAngle <= 0 {
		t.Errorf("roll angle = %v, want > 0", a4.RollAngle)
	}
}

func TestYarn(t *testing.T) {
	area := ScreenRect{0, 0, 1920, 1080}
	y := NewYarn()
	y.rng = mrand.New(mrand.NewPCG(11, 22))
	if y.Moving() {
		t.Error("absent yarn is moving")
	}
	y.Step(1.0/60, V2{0, 0}, false, area)
	if y.Present {
		t.Error("stepping an absent yarn created one")
	}
	y.Remove() // removing an absent yarn is a no-op
	y.Toss(V2{960, 540})
	if !y.Present || y.Grabbed {
		t.Error("toss should present an ungrabbed yarn")
	}
	vx := math.Abs(float64(y.Vel.X))
	if vx < 380 || vx > 620 {
		t.Errorf("toss vx = %v, want 380..620", y.Vel.X)
	}
	if float64(y.Vel.Y) < -300 || float64(y.Vel.Y) > 300 {
		t.Errorf("toss vy = %v, want -300..300", y.Vel.Y)
	}

	// Bounces stay inside the area inset by r.
	y.Vel = V2{2000, -1500}
	for i := 0; i < 600; i++ {
		y.Step(1.0/60, V2{-100, -100}, false, area)
	}
	if float64(y.Pos.X) < area.X+yarnR-0.01 || float64(y.Pos.X) > area.X+area.W-yarnR+0.01 {
		t.Errorf("yarn x out of bounds: %v", y.Pos.X)
	}
	if float64(y.Pos.Y) < area.Y+yarnR-0.01 || float64(y.Pos.Y) > area.Y+area.H-yarnR+0.01 {
		t.Errorf("yarn y out of bounds: %v", y.Pos.Y)
	}

	// Friction brings it to rest.
	steps := 0
	for y.Moving() && steps < 60*20 {
		y.Step(1.0/60, V2{-100, -100}, false, area)
		steps++
	}
	if y.Moving() {
		t.Error("yarn never stopped")
	}
	if y.Vel.X != 0 || y.Vel.Y != 0 {
		t.Errorf("at-rest velocity = %v", y.Vel)
	}

	// Grab follows the pointer and builds speed; throwing caps it at 1600.
	y2 := NewYarn()
	y2.rng = mrand.New(mrand.NewPCG(3, 4))
	y2.Toss(V2{100, 100})
	y2.Grab()
	if !y2.Grabbed {
		t.Fatal("grab did not take")
	}
	last := V2{100, 100}
	for i := 1; i <= 8; i++ {
		last = V2{float32(100 + i*500), 100}
		y2.Step(1.0/60, last, true, area)
	}
	if y2.Pos != last {
		t.Errorf("grabbed yarn did not follow the pointer: %v vs %v", y2.Pos, last)
	}
	if math.Hypot(float64(y2.Vel.X), float64(y2.Vel.Y)) <= 1600 {
		t.Errorf("grab did not build speed: %v", y2.Vel)
	}
	y2.Step(1.0/60, last, false, area)
	v := math.Hypot(float64(y2.Vel.X), float64(y2.Vel.Y))
	if v > 1600.01 {
		t.Errorf("throw speed not capped: %v", v)
	}
	if y2.Grabbed {
		t.Error("release did not ungrab")
	}
}

// TestHexColors covers the hex helpers the rig and random styles rely on.
func TestHexColors(t *testing.T) {
	if c := HexRGB("FF8000"); c[0] != 1 || c[1] != 128.0/255 || c[2] != 0 {
		t.Errorf("HexRGB(FF8000) = %v", c)
	}
	if c := HexRGB("not-hex!"); c != [3]float32{0, 0, 0} {
		t.Errorf("invalid hex should be black, got %v", c)
	}
	if c := RGBA("FFFFFF"); c != [4]float32{1, 1, 1, 1} {
		t.Errorf("RGBA(FFFFFF) = %v", c)
	}
	if h := RGBHex(1, 0.5, 0); h != "FF8000" {
		t.Errorf("RGBHex(1, 0.5, 0) = %q", h)
	}
	// Primary and secondary hues land on known corners.
	if h := HSVHex(0, 1, 1); h != "FF0000" {
		t.Errorf("HSVHex(0, 1, 1) = %q", h)
	}
	if h := HSVHex(1.0/3.0, 1, 1); h != "00FF00" {
		t.Errorf("HSVHex(1/3, 1, 1) = %q", h)
	}
	if h := HSVHex(2.0/3.0, 1, 1); h != "0000FF" {
		t.Errorf("HSVHex(2/3, 1, 1) = %q", h)
	}
	if h := HSVHex(-0.05, 1, 1); h != "FF004D" {
		t.Errorf("wrapped hue -0.05 = %q", h)
	}
}

func TestUUIDFormat(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		u := NewUUID()
		if len(u) != 36 || u[8] != '-' || u[13] != '-' || u[18] != '-' || u[23] != '-' {
			t.Fatalf("bad uuid shape %q", u)
		}
		if u[14] != '4' {
			t.Fatalf("uuid version nibble not 4: %q", u)
		}
		switch u[19] {
		case '8', '9', 'A', 'B':
		default:
			t.Fatalf("uuid variant nibble wrong: %q", u)
		}
		if seen[u] {
			t.Fatal("duplicate uuid")
		}
		seen[u] = true
	}
}

func TestStoreDirEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CATCURSOR_DIR", dir)
	if got := StoreDir(); got != dir {
		t.Errorf("StoreDir() = %q, want %q", got, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, stylesName)); !os.IsNotExist(err) {
		t.Errorf("StoreDir should not create styles.json: %v", err)
	}
}
