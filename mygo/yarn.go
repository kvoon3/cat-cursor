package main

import (
	"math"
	mrand "math/rand/v2"
)

// ScreenRect is a screen area in points, top-left origin, y down.
type ScreenRect struct {
	X, Y, W, H float64
}

const yarnR float64 = 17

// Yarn is the pure state machine for a ball of yarn that lives on the screen.
// Drag it, throw it, or let the cat bump into it. No drawing here.
type Yarn struct {
	Present bool
	Pos     V2
	Vel     V2
	Spin    float64
	Grabbed bool

	lastP V2
	rng   *mrand.Rand
}

func NewYarn() *Yarn { return &Yarn{} }

func (y *Yarn) f64(lo, hi float64) float64 {
	if y.rng != nil {
		return lo + y.rng.Float64()*(hi-lo)
	}
	return randRange64(lo, hi)
}

func (y *Yarn) coin() bool {
	if y.rng != nil {
		return y.rng.IntN(2) == 1
	}
	return mrand.IntN(2) == 1
}

func (y *Yarn) Toss(from V2) {
	y.Pos = from
	vx := y.f64(380, 620)
	if y.coin() {
		vx = -vx
	}
	y.Vel = V2{float32(vx), float32(y.f64(-300, 300))}
	y.Present = true
	y.Grabbed = false
}

func (y *Yarn) Remove() {
	y.Present = false
	y.Grabbed = false
	y.Vel = V2{}
}

func (y *Yarn) Grab() {
	y.Grabbed = true
	y.Vel = V2{}
}

func (y *Yarn) Moving() bool {
	return y.Present && (y.Grabbed || math.Hypot(float64(y.Vel.X), float64(y.Vel.Y)) > 3)
}

func (y *Yarn) Step(dt float64, pointer V2, held bool, area ScreenRect) {
	if !y.Present {
		return
	}
	pvx := (float64(pointer.X) - float64(y.lastP.X)) / dt
	pvy := (float64(pointer.Y) - float64(y.lastP.Y)) / dt
	y.lastP = pointer
	if y.Grabbed {
		if held {
			y.Vel.X = float32(float64(y.Vel.X) + (pvx-float64(y.Vel.X))*0.35)
			y.Vel.Y = float32(float64(y.Vel.Y) + (pvy-float64(y.Vel.Y))*0.35)
			y.Spin -= (float64(pointer.X) - float64(y.Pos.X)) / yarnR
			y.Pos = pointer
		} else {
			y.Grabbed = false
			s := math.Hypot(float64(y.Vel.X), float64(y.Vel.Y))
			if s > 1600 {
				scale := 1600 / s
				y.Vel.X = float32(float64(y.Vel.X) * scale)
				y.Vel.Y = float32(float64(y.Vel.Y) * scale)
			}
		}
	} else {
		ox := float64(y.Pos.X) - float64(pointer.X)
		oy := float64(y.Pos.Y) - float64(pointer.Y)
		dd := math.Hypot(ox, oy)
		sp := math.Hypot(pvx, pvy)
		if !held && dd < yarnR+4 && sp > 420 {
			n := math.Max(dd, 1)
			push := math.Min(700, sp*0.45)
			y.Vel.X = float32(ox/n*push*0.4 + pvx/sp*push)
			y.Vel.Y = float32(oy/n*push*0.4 + pvy/sp*push)
		}
		y.Pos.X = float32(float64(y.Pos.X) + float64(y.Vel.X)*dt)
		y.Pos.Y = float32(float64(y.Pos.Y) + float64(y.Vel.Y)*dt)
		y.Spin -= float64(y.Vel.X) * dt / yarnR
		fr := math.Exp(-1.5 * dt)
		y.Vel.X = float32(float64(y.Vel.X) * fr)
		y.Vel.Y = float32(float64(y.Vel.Y) * fr)
		if math.Hypot(float64(y.Vel.X), float64(y.Vel.Y)) < 3 {
			y.Vel = V2{}
		}
		minX, maxX := area.X+yarnR, area.X+area.W-yarnR
		minY, maxY := area.Y+yarnR, area.Y+area.H-yarnR
		if float64(y.Pos.X) < minX {
			y.Pos.X = float32(minX)
			y.Vel.X = float32(math.Abs(float64(y.Vel.X)) * 0.7)
		}
		if float64(y.Pos.X) > maxX {
			y.Pos.X = float32(maxX)
			y.Vel.X = float32(-math.Abs(float64(y.Vel.X)) * 0.7)
		}
		if float64(y.Pos.Y) < minY {
			y.Pos.Y = float32(minY)
			y.Vel.Y = float32(math.Abs(float64(y.Vel.Y)) * 0.7)
		}
		if float64(y.Pos.Y) > maxY {
			y.Pos.Y = float32(maxY)
			y.Vel.Y = float32(-math.Abs(float64(y.Vel.Y)) * 0.7)
		}
	}
}
