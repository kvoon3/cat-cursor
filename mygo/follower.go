package main

import "math"

// MouseSample is one frame of mouse state. The live app reads it from the
// system; the self-test feeds a script.
type MouseSample struct {
	P                                    V2
	Left, Right, Other                   bool // currently held
	LeftClicks, RightClicks, OtherClicks int  // new presses since last frame
	Scroll                               float64
	Volume                               *float32 // set when the volume just changed
	Busy, Small                          bool
}

type reversal struct {
	at    float64
	speed float64
}

// Follower decides what the cat does and where it stands. Position is the
// cat's feet, in screen points (y down).
type Follower struct {
	Anim       *Animator
	Pos        V2
	Size       float64 // points per rig unit
	AllowSleep bool
	Shrink     float64
	Idle       float64
	Gap        float64
	Cue        *Act // set for the one frame where a move with a sound begins

	last        *V2
	wanted      float32
	downAt      *V2
	dragging    bool
	scrollIdle  float64
	reversals   []reversal
	dirX        float64
	runX        float64
	runStart    float64
	clock       float64
	cooldown    float64
	nextStretch float64
}

func NewFollower() *Follower {
	return &Follower{
		Anim:        NewAnimator(),
		Pos:         V2{400, 400},
		Size:        1,
		AllowSleep:  true,
		Shrink:      1,
		wanted:      -2.3,
		scrollIdle:  9,
		nextStretch: 14,
	}
}

func (f *Follower) Step(dt float64, m MouseSample) {
	f.clock += dt
	f.cooldown -= dt
	f.Cue = nil
	from := m.P
	if f.last != nil {
		from = *f.last
	}
	p := m.P
	f.last = &p
	dx := float64(m.P.X) - float64(from.X)
	moved := math.Hypot(dx, float64(m.P.Y)-float64(from.Y))
	wasIdle := f.Idle
	if moved > 0.5 || m.LeftClicks+m.RightClicks+m.OtherClicks > 0 || m.Scroll != 0 {
		f.Idle = 0
	} else {
		f.Idle += dt
	}
	if f.Idle < wasIdle {
		f.nextStretch = randRange64(12, 17)
	}
	smallTarget := 1.0
	if m.Small {
		smallTarget = 0.62
	}
	f.Shrink += (smallTarget - f.Shrink) * (1 - math.Exp(-12*dt))
	k := f.Size * f.Shrink
	act := f.Anim.Act()

	// Shake: several quick left-right reversals. Speed tells petting from shaking.
	if dx != 0 {
		if dx*f.dirX < 0 {
			if math.Abs(f.runX) > 14 && f.clock-f.runStart < 0.6 {
				f.reversals = append(f.reversals, reversal{f.clock, math.Abs(f.runX) / math.Max(0.01, f.clock-f.runStart)})
			}
			f.runX = 0
			f.runStart = f.clock
		}
		if f.runX == 0 {
			f.runStart = f.clock - dt
		}
		f.runX += dx
		f.dirX = dx
	}
	kept := f.reversals[:0]
	for _, r := range f.reversals {
		if f.clock-r.at <= 1.3 {
			kept = append(kept, r)
		}
	}
	f.reversals = kept
	var shake Act = ActNone
	if len(f.reversals) >= 5 && f.cooldown <= 0 && !m.Left {
		sum := 0.0
		for _, r := range f.reversals {
			sum += r.speed
		}
		v := sum / float64(len(f.reversals))
		if v > 1100 {
			shake = ActFall
		} else {
			shake = ActPurr
		}
		f.reversals = nil
		f.cooldown = 3
	}

	// Where to look and stand: paws just behind the pointer. Screen points
	// are y down while the canvas and ground plane are y up, so the vertical
	// components flip at this boundary (see pawOffset).
	tox := float64(m.P.X) - float64(f.Pos.X)
	toy := float64(m.P.Y) - float64(f.Pos.Y)
	dist := math.Hypot(tox, toy)
	if dist > 38*k {
		f.wanted = float32(math.Atan2(-float64(toy)/0.62, float64(tox)))
	} else if f.Idle > 0.35 && !m.Left && act != ActFall && act != ActPurr {
		// Settle facing the viewer, so the body never hides what the pointer is on for long.
		if cos32(f.wanted) <= 0 {
			f.wanted = -2.35
		} else {
			f.wanted = -0.8
		}
	}
	locked := (act == ActFall || act == ActPurr) && !f.Anim.Finished()
	if !locked {
		turn := wrapAngle(f.wanted - f.Anim.Heading)
		maxTurn := float32(dt) * 13
		d := turn * float32(1-math.Exp(-18*dt))
		f.Anim.Heading = wrapAngle(f.Anim.Heading + max(-maxTurn, min(maxTurn, d)))
	}
	off := pawOffset(f.Anim.Heading, k)
	goalX := float64(m.P.X) - float64(off.X)
	goalY := float64(m.P.Y) - float64(off.Y)
	ex := goalX - float64(f.Pos.X)
	ey := goalY - float64(f.Pos.Y)
	err := math.Hypot(ex, ey)
	f.Gap = dist
	speed := 0.0
	if !locked || dist > 260 {
		rate := 11.0
		if m.Left {
			rate = 22.0
		}
		fk := 1 - math.Exp(-rate*dt)
		f.Pos.X = float32(float64(f.Pos.X) + ex*fk)
		f.Pos.Y = float32(float64(f.Pos.Y) + ey*fk)
		speed = err * fk / dt
	}
	unit := speed / k // rig units per second

	// Pick the move, most urgent first.
	f.Anim.Held = m.Left || m.Right || m.Other
	if m.LeftClicks > 0 {
		dp := m.P
		f.downAt = &dp
	}
	if !m.Left {
		f.downAt = nil
		f.dragging = false
	} else if f.downAt != nil && math.Hypot(float64(m.P.X)-float64(f.downAt.X), float64(m.P.Y)-float64(f.downAt.Y)) > 6 {
		f.dragging = true
	}
	if m.Scroll != 0 {
		f.scrollIdle = 0
	} else {
		f.scrollIdle += dt
	}
	moving := unit > 26 || err > 9*k
	if shake != ActNone {
		if shake == ActFall {
			if cos32(f.Anim.Heading) <= 0 {
				f.Anim.Heading = -2.75
			} else {
				f.Anim.Heading = -0.4
			}
			f.wanted = f.Anim.Heading
		}
		f.Anim.Play(shake, true)
		s := shake
		f.Cue = &s
	} else if m.LeftClicks > 0 {
		f.Anim.Play(ActLeftPaw, true)
		a := ActLeftPaw
		f.Cue = &a
	} else if m.RightClicks > 0 {
		f.Anim.Play(ActRightPaw, true)
		a := ActRightPaw
		f.Cue = &a
	} else if m.OtherClicks > 0 {
		f.Anim.Play(ActBothPaws, true)
		a := ActBothPaws
		f.Cue = &a
	} else if f.dragging {
		f.Anim.Play(ActDrag)
	} else if m.Volume != nil {
		f.Anim.Loudness = *m.Volume
		again := act == ActMeow
		f.Anim.Play(ActMeow, true)
		a := ActMeow
		f.Cue = &a
		if again {
			f.Anim.Step(0.13) // already talking: skip the pop-in
		}
	} else if _, ok := act.Duration(); ok && !f.Anim.Finished() &&
		!(moving && (act == ActStretch || act == ActWake) && dist > 70*k) {
		// keep playing the timed act
	} else if f.scrollIdle < 0.32 && (math.Abs(m.Scroll) > 0 || act == ActRoll) {
		if act != ActRoll {
			a := ActRoll
			f.Cue = &a
		}
		f.Anim.Play(ActRoll)
	} else if moving {
		if act == ActSleep && f.Anim.T() > 3 && dist < 90*k {
			f.Anim.Play(ActWake)
		} else if unit > mapActRunSpeed(act) {
			f.Anim.Play(ActRun)
		} else {
			f.Anim.Play(ActWalk)
		}
	} else if m.Busy {
		f.Anim.Play(ActLoading)
	} else if act == ActSleep && f.Idle < 0.1 {
		f.Anim.Play(ActWake)
	} else if f.Idle > 40 && f.AllowSleep {
		f.Anim.Play(ActSleep)
	} else if f.Idle > 6 {
		if f.Idle > f.nextStretch {
			f.nextStretch = f.Idle + randRange64(14, 24)
			f.Anim.Play(ActStretch, true)
		} else {
			f.Anim.Play(ActSit)
		}
	} else {
		f.Anim.Play(ActIdle)
	}

	if f.Anim.Act() == ActRun {
		f.Anim.Gait = float32(math.Min(3.4, math.Max(2, unit/120)))
	} else {
		f.Anim.Gait = float32(math.Min(2.6, math.Max(1.1, unit/55)))
	}
	if m.Scroll != 0 {
		rs := math.Max(4, math.Min(16, math.Abs(m.Scroll)*1.1+4))
		if m.Scroll > 0 {
			rs = -rs
		}
		f.Anim.RollSpeed = float32(rs)
	}
	f.Anim.Step(float32(dt))
}

func mapActRunSpeed(act Act) float64 {
	if act == ActRun {
		return 190
	}
	return 260
}

func (f *Follower) Jump(to V2) {
	f.Pos = to
	p := to
	f.last = &p
}

// pawOffset is the screen offset (y down) from the cat's feet at pos to the
// point its front paws touch, for a heading in the canvas's y-up convention.
// It is the ground reach of 33 units ahead of the feet, projected by camS,
// flipped into screen space, and nudged 1 point as in the Swift original.
func pawOffset(heading float32, k float64) V2 {
	g := ProjectGround(cos32(heading)*33, sin32(heading)*33)
	return V2{float32(float64(g.X) * k), float32(1 - float64(g.Y)*k)}
}

// pawContact is where the front paws touch on screen for a cat standing at pos.
func pawContact(pos V2, heading float32, k float64) V2 {
	o := pawOffset(heading, k)
	return V2{pos.X + o.X, pos.Y + o.Y}
}
