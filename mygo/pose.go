package main

import (
	"math"
	mrand "math/rand/v2"
)

const Pi32 = float32(math.Pi)

type V3 struct{ X, Y, Z float32 }

func (v V3) Add(o V3) V3        { return V3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v V3) Sub(o V3) V3        { return V3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v V3) Scale(k float32) V3 { return V3{v.X * k, v.Y * k, v.Z * k} }
func (v V3) Dot(o V3) float32   { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }
func (v V3) Cross(o V3) V3 {
	return V3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}
func (v V3) Len() float32 { return float32(math.Sqrt(float64(v.Dot(v)))) }
func (v V3) Normalize() V3 {
	l := v.Len()
	return V3{v.X / l, v.Y / l, v.Z / l}
}
func (v V3) Mix(o V3, t float32) V3 {
	return V3{mix(v.X, o.X, t), mix(v.Y, o.Y, t), mix(v.Z, o.Z, t)}
}

type V2 struct{ X, Y float32 }

func (v V2) Add(o V2) V2            { return V2{v.X + o.X, v.Y + o.Y} }
func (v V2) Sub(o V2) V2            { return V2{v.X - o.X, v.Y - o.Y} }
func (v V2) Scale(k float32) V2     { return V2{v.X * k, v.Y * k} }
func (v V2) Len() float32           { return float32(math.Hypot(float64(v.X), float64(v.Y))) }
func (v V2) Mix(o V2, t float32) V2 { return V2{mix(v.X, o.X, t), mix(v.Y, o.Y, t)} }

func mix(a, b, t float32) float32 { return a + (b-a)*t }
func clamp01(x float32) float32   { return min(max(x, 0), 1) }
func smooth(x float32) float32 {
	t := clamp01(x)
	return t * t * (3 - 2*t)
}
func frac(x float32) float32 { return x - float32(math.Floor(float64(x))) }
func wrapAngle(a float32) float32 {
	x := float32(math.Mod(float64(a), float64(2*Pi32)))
	if x > Pi32 {
		x -= 2 * Pi32
	}
	if x < -Pi32 {
		x += 2 * Pi32
	}
	return x
}

func sin32(x float32) float32 { return float32(math.Sin(float64(x))) }
func cos32(x float32) float32 { return float32(math.Cos(float64(x))) }
func exp32(x float32) float32 { return float32(math.Exp(float64(x))) }
func abs32(x float32) float32 { return float32(math.Abs(float64(x))) }

// randRange32 mirrors Float.random(in: lo...hi) on the global math/rand/v2 source.
func randRange32(lo, hi float32) float32 { return lo + mrand.Float32()*(hi-lo) }
func randRange64(lo, hi float64) float64 { return lo + mrand.Float64()*(hi-lo) }

// Act is one thing the cat can do. ActNone marks "no act" (e.g. no cue this frame).
type Act uint8

const (
	ActNone Act = iota
	ActIdle
	ActWalk
	ActRun
	ActSit
	ActLoading
	ActSleep
	ActWake
	ActLeftPaw
	ActRightPaw
	ActBothPaws
	ActDrag
	ActFall
	ActPurr
	ActStretch
	ActMeow
	ActRoll
)

var AllActs = []Act{ActIdle, ActWalk, ActRun, ActSit, ActLoading, ActSleep, ActWake, ActLeftPaw, ActRightPaw, ActBothPaws, ActDrag, ActFall, ActPurr, ActStretch, ActMeow, ActRoll}

func (a Act) String() string {
	switch a {
	case ActIdle:
		return "idle"
	case ActWalk:
		return "walk"
	case ActRun:
		return "run"
	case ActSit:
		return "sit"
	case ActLoading:
		return "loading"
	case ActSleep:
		return "sleep"
	case ActWake:
		return "wake"
	case ActLeftPaw:
		return "leftPaw"
	case ActRightPaw:
		return "rightPaw"
	case ActBothPaws:
		return "bothPaws"
	case ActDrag:
		return "drag"
	case ActFall:
		return "fall"
	case ActPurr:
		return "purr"
	case ActStretch:
		return "stretch"
	case ActMeow:
		return "meow"
	case ActRoll:
		return "roll"
	}
	return "none"
}

func (a Act) Label() string {
	switch a {
	case ActIdle:
		return "Idle"
	case ActWalk:
		return "Walk"
	case ActRun:
		return "Run"
	case ActSit:
		return "Sit"
	case ActLoading:
		return "Loading"
	case ActSleep:
		return "Sleep"
	case ActWake:
		return "Wake up"
	case ActLeftPaw:
		return "Left paw"
	case ActRightPaw:
		return "Right paw"
	case ActBothPaws:
		return "Both paws"
	case ActDrag:
		return "Drag"
	case ActFall:
		return "Spin and fall"
	case ActPurr:
		return "Purr and turn"
	case ActStretch:
		return "Stretch"
	case ActMeow:
		return "Talk"
	case ActRoll:
		return "Roll"
	}
	return "None"
}

// Duration is the length of one play; false = lasts as long as the situation does.
func (a Act) Duration() (float32, bool) {
	switch a {
	case ActLeftPaw, ActRightPaw:
		return 0.42, true
	case ActBothPaws:
		return 0.5, true
	case ActFall:
		return 2.6, true
	case ActPurr:
		return 2.0, true
	case ActStretch:
		return 1.3, true
	case ActWake:
		return 0.9, true
	case ActMeow:
		return 1.1, true
	}
	return 0, false
}

// Pose holds joint positions in cat space: x forward, y left, z up, in units
// where a standing cat is about 100 tall. All plain floats, so two poses can
// be blended field by field.
type Pose struct {
	Hip, Chest, Head V3
	Fl, Fr, Hl, Hr   V3
	TailBase         V3
	HeadYaw          float32
	HeadPitch        float32
	HeadRoll         float32
	EarBack          float32
	TailUp           float32
	TailCurl         float32
	TailSide         float32
	TailSideCurl     float32
	RollX            float32
	RollY            float32
	Lift             float32
	HipR             float32
	ChestR           float32
	EyeOpen          float32
	Mouth            float32
	Tuck             float32
}

func DefaultPose() Pose {
	return Pose{
		Hip:       V3{-17, 0, 33},
		Chest:     V3{11, 0, 34},
		Head:      V3{23, 0, 58},
		Fl:        V3{13, 7, 5},
		Fr:        V3{13, -7, 5},
		Hl:        V3{-20, 7.5, 5},
		Hr:        V3{-20, -7.5, 5},
		TailBase:  V3{-11, 0, 7},
		HeadPitch: 0.24,
		TailUp:    1.2,
		TailCurl:  0.1,
		HipR:      14.5,
		ChestR:    13.5,
		EyeOpen:   1,
	}
}

// BlendPose lerps every field, matching Swift's memory blend of Pose.
func BlendPose(a, b Pose, t float32) Pose {
	r := a
	r.Hip = a.Hip.Mix(b.Hip, t)
	r.Chest = a.Chest.Mix(b.Chest, t)
	r.Head = a.Head.Mix(b.Head, t)
	r.Fl = a.Fl.Mix(b.Fl, t)
	r.Fr = a.Fr.Mix(b.Fr, t)
	r.Hl = a.Hl.Mix(b.Hl, t)
	r.Hr = a.Hr.Mix(b.Hr, t)
	r.TailBase = a.TailBase.Mix(b.TailBase, t)
	r.HeadYaw = mix(a.HeadYaw, b.HeadYaw, t)
	r.HeadPitch = mix(a.HeadPitch, b.HeadPitch, t)
	r.HeadRoll = mix(a.HeadRoll, b.HeadRoll, t)
	r.EarBack = mix(a.EarBack, b.EarBack, t)
	r.TailUp = mix(a.TailUp, b.TailUp, t)
	r.TailCurl = mix(a.TailCurl, b.TailCurl, t)
	r.TailSide = mix(a.TailSide, b.TailSide, t)
	r.TailSideCurl = mix(a.TailSideCurl, b.TailSideCurl, t)
	r.RollX = mix(a.RollX, b.RollX, t)
	r.RollY = mix(a.RollY, b.RollY, t)
	r.Lift = mix(a.Lift, b.Lift, t)
	r.HipR = mix(a.HipR, b.HipR, t)
	r.ChestR = mix(a.ChestR, b.ChestR, t)
	r.EyeOpen = mix(a.EyeOpen, b.EyeOpen, t)
	r.Mouth = mix(a.Mouth, b.Mouth, t)
	r.Tuck = mix(a.Tuck, b.Tuck, t)
	return r
}

// EyeMode drives the face drawing in the shader.
type EyeMode float32

const (
	EyeModeOpen   EyeMode = 0
	EyeModeHappy  EyeMode = 1
	EyeModeClosed EyeMode = 2
	EyeModeDizzy  EyeMode = 3
)

// Animator turns "what the cat is doing" into a pose, blending smoothly
// between moves.
type Animator struct {
	act       Act
	t         float32
	time      float32
	pose      Pose
	Heading   float32 // ground angle; 0 = right, -pi/2 = towards the viewer
	Phase     float32 // walk cycle
	Gait      float32 // cycles per second, set by the follower
	Held      bool    // button still down: keep the paw on the ground
	RollAngle float32
	RollSpeed float32
	Loudness  float32
	blinkAt   float32
	twitchAt  float32
}

func NewAnimator() *Animator {
	return &Animator{
		pose:      DefaultPose(),
		Heading:   -2.3,
		Gait:      1.3,
		RollSpeed: 5,
		Loudness:  0.7,
		blinkAt:   2,
		twitchAt:  3,
	}
}

func (a *Animator) Act() Act      { return a.act }
func (a *Animator) T() float32    { return a.t }
func (a *Animator) Time() float32 { return a.time }
func (a *Animator) Pose() Pose    { return a.pose }

func (a *Animator) Finished() bool {
	d, ok := a.act.Duration()
	return ok && a.t >= d
}

func (a *Animator) Play(act Act, restart ...bool) {
	if act == a.act && !(len(restart) > 0 && restart[0]) {
		return
	}
	a.act = act
	a.t = 0
	if act == ActRoll {
		a.RollAngle = 0
	}
}

func (a *Animator) Snap() { a.pose = a.target() }

func (a *Animator) Seek(x float32) {
	a.t = x
	a.time = x
	a.Phase = x * a.Gait
	a.RollAngle = x * a.RollSpeed
	a.Snap()
}

func (a *Animator) Step(dt float32) {
	a.time += dt
	dur, hasDur := a.act.Duration()
	// While the button is held, freeze the tap at the moment of contact.
	if a.Held && (a.act == ActLeftPaw || a.act == ActRightPaw || a.act == ActBothPaws) && a.t > 0.16 {
		a.t = 0.16
	} else {
		a.t += dt
	}
	if hasDur && a.t > dur {
		a.t = dur
	}
	a.Phase = frac(a.Phase + a.Gait*dt)
	if a.act == ActRoll {
		a.RollAngle += a.RollSpeed * dt
	}
	if a.time > a.blinkAt+0.16 {
		a.blinkAt = a.time + randRange32(1.8, 4.5)
	}
	if a.time > a.twitchAt+0.25 {
		a.twitchAt = a.time + randRange32(2.5, 6)
	}
	var rate float32
	switch a.act {
	case ActLeftPaw, ActRightPaw, ActBothPaws:
		rate = 34
	case ActWalk, ActRun, ActDrag, ActRoll:
		rate = 24
	case ActSleep, ActSit, ActLoading:
		rate = 7
	default:
		rate = 13
	}
	// Whole-body rotations wrap, so unwind them before blending back.
	if a.act != ActRoll && abs32(a.pose.RollY) > Pi32 {
		a.pose.RollY = wrapAngle(a.pose.RollY)
	}
	goal := a.target()
	keepRoll := a.act == ActRoll
	a.pose = BlendPose(a.pose, goal, 1-exp32(-rate*dt))
	if keepRoll {
		a.pose.RollY = goal.RollY
	}
}

func (a *Animator) Eyes() EyeMode {
	switch a.act {
	case ActSleep:
		if a.t > 0.8 {
			return EyeModeClosed
		}
		return EyeModeOpen
	case ActPurr, ActMeow:
		return EyeModeHappy
	case ActFall:
		return EyeModeDizzy
	case ActWake:
		if a.t < 0.55 {
			return EyeModeClosed
		}
		return EyeModeOpen
	case ActStretch:
		if a.t > 0.35 && a.t < 0.95 {
			return EyeModeClosed
		}
		return EyeModeOpen
	default:
		return EyeModeOpen
	}
}

// Spin is the extra turn on top of the heading (spinning, turning while purring).
func (a *Animator) Spin() float32 {
	switch a.act {
	case ActPurr:
		return smooth(a.t/2) * 2 * Pi32
	case ActFall:
		return smooth(a.t/0.8) * 4 * Pi32
	default:
		return 0
	}
}

func (a *Animator) viewSide() float32 {
	if cos32(a.Heading) <= 0 {
		return 1
	}
	return -1
}

func foot(p, amp, lift float32) V3 {
	p = frac(p)
	if p < 0.55 {
		return V3{amp * (1 - 2*p/0.55), 0, 0}
	}
	q := (p - 0.55) / 0.45
	return V3{amp * (-1 + 2*smooth(q)), 0, lift * sin32(Pi32*q)}
}

func (a *Animator) target() Pose {
	p := DefaultPose()
	breathe := sin32(a.time * 2.4)
	switch a.act {
	case ActIdle, ActPurr, ActMeow, ActLeftPaw, ActRightPaw, ActBothPaws:
		p.Head.Z += breathe * 0.7
		p.Chest.Z += breathe * 0.4
		p.TailUp += sin32(a.time*1.7) * 0.14
		p.TailCurl += sin32(a.time*1.7-0.9) * 0.1
		p.TailSide = sin32(a.time*1.1) * 0.3
	case ActWalk:
		a.walk(&p)
	case ActRun:
		a.run(&p)
	case ActSit:
		a.sit(&p)
	case ActLoading:
		a.sit(&p)
		p.HeadRoll = sin32(a.time*2.6) * 0.2
		p.Head.Y = -sin32(a.time*2.6) * 2.5
	case ActSleep:
		if a.t < 0.45 {
			a.sit(&p)
		} else {
			a.loaf(&p)
		}
	case ActWake:
		if a.t < 0.12 {
			a.loaf(&p)
		} else if a.t < 0.65 {
			a.bow(&p)
		}
	case ActStretch:
		if a.t < 1.1 {
			a.bow(&p)
			p.TailUp += sin32(a.time*6) * 0.1
		}
	case ActDrag:
		a.walk(&p)
		hl, hr := p.Hl, p.Hr
		a.bow(&p)
		p.Hl, p.Hr = hl, hr
		p.Hip = V3{-13, 0, 35}
		p.Chest = V3{15, 0, 24}
		p.Head = V3{25, 0, 41}
		p.Fl = V3{32, 5, 7}
		p.Fr = V3{32, -5, 7}
	case ActRoll:
		p.Hip = V3{-6, 0, 21}
		p.Chest = V3{6, 0, 23}
		p.Head = V3{9, 0, 27}
		p.HipR = 18.5
		p.ChestR = 18
		p.Fl = V3{12, 5, 11}
		p.Fr = V3{12, -5, 11}
		p.Hl = V3{3, 7, 7}
		p.Hr = V3{3, -7, 7}
		p.HeadPitch = -0.7
		p.EarBack = 0.8
		p.Tuck = 1
		p.TailBase = V3{-13, 0, -4}
		p.TailUp = -1.2
		p.TailCurl = 0.62
		p.RollY = a.RollAngle
	case ActFall:
		p.TailUp = 0.5
		if a.t < 0.8 {
			a.run(&p)
			p.Head.Z += 4
		} else if a.t < 2.15 {
			k := sin32(a.time*9) * 1.5
			p.RollX = Pi32 * 0.9
			p.Lift = 2
			p.Hip = V3{-16, 0, 33}
			p.Chest = V3{12, 0, 34}
			p.Head = V3{34, 0, 37}
			p.HeadPitch = -0.85
			p.HeadYaw = 0.35 * a.viewSide()
			p.Fl = V3{14 + k, 8, 1}
			p.Fr = V3{10 - k, -8, 1}
			p.Hl = V3{-20 - k, 8, 1}
			p.Hr = V3{-16 + k, -8, 1}
			p.TailUp = 0
			p.TailCurl = 0.02
		} else {
			a.loaf(&p)
			p.Head.Z += 8
		}
	}

	switch a.act {
	case ActLeftPaw, ActRightPaw, ActBothPaws:
		both := a.act == ActBothPaws
		const hit float32 = 0.07
		if a.t < hit { // lift the paw
			up := V3{25, 0, 32}
			if both {
				p.Lift = 9
				p.Fl = up.Add(V3{4, 6, -6})
				p.Fr = up.Add(V3{4, -6, -6})
				p.Chest.Z += 6
				p.Head = p.Head.Add(V3{0, 0, 5})
			} else {
				p.Chest = p.Chest.Add(V3{0, 0, 4})
				p.Head = p.Head.Add(V3{-2, 0, 4})
				if a.act == ActLeftPaw {
					p.Fl = up.Add(V3{0, 7, 0})
				} else {
					p.Fr = up.Add(V3{0, -7, 0})
				}
			}
		} else if a.t < 0.3 { // and slap it down on the pointer
			p.Chest = V3{16, 0, 26}
			p.Head = V3{28, 0, 45}
			p.HeadPitch = 0.05
			if both || a.act == ActLeftPaw {
				p.Fl = V3{32, 4, 5}
			}
			if both || a.act == ActRightPaw {
				p.Fr = V3{32, -4, 5}
			}
			p.TailUp = 1.5
		}
	case ActMeow:
		k := smooth(a.t/0.12) * (1 - smooth((a.t-0.8)/0.25))
		p.HeadPitch = 0.24 + 0.3*k
		p.Head.Z += 3 * k
		p.Mouth = k
		p.EarBack = 0.35 * k
	case ActPurr:
		p.Head.Y = sin32(a.time*40) * 0.5
		p.Hip.Y = -sin32(a.time*40) * 0.5
		p.HeadPitch = 0.22
		f := a.Phase * 1
		p.Fl = p.Fl.Add(foot(f, 3, 4))
		p.Hr = p.Hr.Add(foot(f, 3, 4))
		p.Fr = p.Fr.Add(foot(f+0.5, 3, 4))
		p.Hl = p.Hl.Add(foot(f+0.5, 3, 4))
	}

	// At rest, look towards the person at the screen, and keep the resting tail on the visible side.
	look := wrapAngle(-Pi32/2 - a.Heading)
	switch a.act {
	case ActSit, ActLoading, ActSleep:
		p.HeadYaw = max(-0.5, min(0.5, look))
		p.TailSide *= a.viewSide()
		p.TailSideCurl *= a.viewSide()
	case ActIdle:
		p.HeadYaw = max(-0.25, min(0.25, look))
	}
	if a.act == ActIdle || a.act == ActSit || a.act == ActWalk || a.act == ActLoading {
		if a.time > a.blinkAt {
			p.EyeOpen = 0
		}
		if a.time > a.twitchAt {
			p.EarBack += 0.3
		}
	}
	return p
}

func (a *Animator) walk(p *Pose) {
	const amp float32 = 9
	w := a.Phase * 2 * Pi32
	p.Fl = p.Fl.Add(foot(a.Phase, amp, 8))
	p.Hr = p.Hr.Add(foot(a.Phase+0.08, amp, 7))
	p.Fr = p.Fr.Add(foot(a.Phase+0.5, amp, 8))
	p.Hl = p.Hl.Add(foot(a.Phase+0.58, amp, 7))
	bob := sin32(w*2) * 1.1
	p.Hip.Z += bob
	p.Chest.Z -= bob * 0.6
	p.Head.Z -= bob * 0.5
	p.Head.X += sin32(w*2+0.6) * 0.9
	p.Hip.Y = sin32(w) * 1.2
	p.Chest.Y = -sin32(w) * 1
	p.TailUp = 1.2 + sin32(w)*0.12
	p.TailSide = sin32(w) * 0.35
	p.TailCurl = 0.13
}

func (a *Animator) run(p *Pose) {
	w := a.Phase * 2 * Pi32
	s := sin32(w)
	c := cos32(w)
	p.Hip = V3{-18 - s*4, 0, 29 + c*4}
	p.Chest = V3{12 + s*4, 0, 30 - c*3}
	p.Head = V3{27 + s*3, 0, 50 - c*2.5}
	p.Lift = max(0, s) * 7
	p.Fl = V3{14 + s*20, 6, 5 + max(0, c)*9}
	p.Fr = V3{14 + sin32(w-0.5)*20, -6, 5 + max(0, cos32(w-0.5))*9}
	p.Hl = V3{-17 - s*19, 6.5, 5 + max(0, -c)*7}
	p.Hr = V3{-17 - sin32(w-0.4)*19, -6.5, 5 + max(0, -cos32(w-0.4))*7}
	p.TailUp = 0.5 + c*0.25
	p.TailCurl = 0.05 + s*0.07
	p.EarBack = 0.35
	p.HipR = 13.5
	p.ChestR = 12.5
}

func (a *Animator) sit(p *Pose) {
	b := sin32(a.time * 2.1)
	p.Hip = V3{-8, 0, 17}
	p.Chest = V3{4, 0, 38 + b*0.5}
	p.Head = V3{9, 0, 63 + b*0.8}
	p.HipR = 18.5 + b*0.2
	p.ChestR = 13.5
	p.Fl = V3{12, 5, 5}
	p.Fr = V3{12, -5, 5}
	p.Hl = V3{5, 11, 5}
	p.Hr = V3{5, -11, 5}
	p.TailBase = V3{-13, 0, -10}
	p.TailUp = -0.08 + max(0, sin32(a.time*1.3))*0.12
	p.TailCurl = 0.05
	p.TailSide = 0.75 + sin32(a.time*0.9)*0.15
	p.TailSideCurl = 0.03
}

func (a *Animator) loaf(p *Pose) {
	b := sin32(a.time * 1.6)
	p.Hip = V3{-12, 0, 15 + b*0.5}
	p.Chest = V3{6, 0, 14}
	p.Head = V3{17, 3, 20 + b*0.5}
	p.HipR = 16 + b*0.5
	p.ChestR = 14
	p.Fl = V3{14, 7, 5}
	p.Fr = V3{14, -7, 5}
	p.Hl = V3{-6, 11, 5}
	p.Hr = V3{-6, -11, 5}
	p.HeadPitch = 0.1
	p.HeadRoll = 0.13
	p.TailBase = V3{-13, 0, -9}
	p.TailUp = 0
	p.TailCurl = 0
	p.TailSide = 1
	p.TailSideCurl = 0.42
}

func (a *Animator) bow(p *Pose) {
	p.Hip = V3{-14, 0, 37}
	p.Chest = V3{15, 0, 19}
	p.Head = V3{24, 0, 34}
	p.HeadPitch = 0.2
	p.Fl = V3{35, 6, 5}
	p.Fr = V3{35, -6, 5}
	p.TailUp = 1.55
	p.TailCurl = 0.06
}
