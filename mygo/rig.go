package main

// Canvas: 240 x 220 units, ground point of the cat at (120, 58), y up.
const (
	CanvasW float32 = 240
	CanvasH float32 = 220
)

var OriginU = V2{120, 58}

const (
	camS float32 = 0.42 // camera looks down about 25 degrees
	camC float32 = 0.9075
)

// Prim is one rounded bone, already projected to the screen.
type Prim struct {
	A    [4]float32 // x, y, depth, radius
	B    [4]float32
	Sh   [4]float32 // shadow end points on the ground
	Up   [4]float32 // "back of the cat" direction in view space, w = blend softness
	Info [4]float32 // part, t0, t1, shadow radius scale
}

type Uniforms struct {
	View    [4]float32 // px per unit, height px, prim count, time
	HeadC   [4]float32
	HeadF   [4]float32
	HeadL   [4]float32
	HeadU   [4]float32
	Fur     [4]float32
	Fur2    [4]float32
	Eye     [4]float32
	Pupil   [4]float32
	Outline [4]float32
	Line    [4]float32
	Inner   [4]float32
	Acc     [4]float32
	P1      [4]float32 // pattern, outline width, eye mode, eye open
	P2      [4]float32 // mouth, spinner (-1 = none), nose, eye size
	P3      [4]float32 // shadow alpha, pupil size, animal, unused
}

// Part tags which shader branch draws a prim.
type Part float32

const (
	PartBody    Part = 0
	PartNeck    Part = 1
	PartHead    Part = 2
	PartForeleg Part = 3
	PartForelow Part = 4
	PartHindleg Part = 5
	PartHindlow Part = 6
	PartPaw     Part = 7
	PartEar     Part = 8
	PartTail    Part = 9
	PartAcc     Part = 10
	PartWhite   Part = 11
	PartMuzzle  Part = 12
)

type RigFrame struct {
	Prims  []Prim
	U      Uniforms
	Head   V2
	EarTop V2
	Paw    V2
	Bones  [][]V2
}

func ProjectGround(x, y float32) V2 { return V2{x, y * camS} }

func simd4V3(v V3, w float32) [4]float32 { return [4]float32{v.X, v.Y, v.Z, w} }

// primOpts carries BuildRig's optional per-prim arguments (Swift default parameters).
type primOpts struct {
	up     V3 // default V3{0, 0, 1}
	t0, t1 float32
	shadow float32
}

func BuildRig(pose Pose, s Style, heading float32, eyes EyeMode, spinner float32, time float32, shadow float32) RigFrame {
	out := RigFrame{}
	ch := cos32(heading)
	sh := sin32(heading)
	cx := cos32(pose.RollX)
	sx := sin32(pose.RollX)
	cy := cos32(pose.RollY)
	sy := sin32(pose.RollY)
	const pivot float32 = 23
	rolling := abs32(pose.RollX) > 0.01 || abs32(pose.RollY) > 0.01

	rot := func(v V3) V3 {
		if !rolling {
			return v
		}
		a := V3{v.X*cy + v.Z*sy, v.Y, -v.X*sy + v.Z*cy}
		return V3{a.X, a.Y*cx - a.Z*sx, a.Y*sx + a.Z*cx}
	}
	world := func(p V3) V3 {
		q := p
		q.Z -= pivot
		q = rot(q)
		q.Z += pivot + pose.Lift
		return V3{q.X*ch - q.Y*sh, q.X*sh + q.Y*ch, q.Z}
	}
	viewDir := func(d V3) V3 {
		q := rot(d)
		w := V3{q.X*ch - q.Y*sh, q.X*sh + q.Y*ch, q.Z}
		return V3{w.X, w.Y*camS + w.Z*camC, -w.Y*camC + w.Z*camS}
	}
	proj := func(w V3) V3 {
		return V3{w.X + OriginU.X, w.Y*camS + w.Z*camC + OriginU.Y, -w.Y*camC + w.Z*camS}
	}
	ground := func(w V3) V2 {
		return V2{w.X + w.Z*0.30 + OriginU.X, (w.Y-w.Z*0.02)*camS + OriginU.Y - 1}
	}
	flat := func(p V3) V2 {
		q := proj(world(p))
		return V2{q.X, q.Y}
	}
	add := func(a V3, ra float32, b V3, rb float32, part Part, k float32, o *primOpts) {
		up := V3{0, 0, 1}
		t0, t1, shd := float32(0), float32(1), float32(1)
		if o != nil {
			up = o.up
			t0, t1, shd = o.t0, o.t1, o.shadow
		}
		wa, wb := world(a), world(b)
		pa, pb := proj(wa), proj(wb)
		ga, gb := ground(wa), ground(wb)
		u := viewDir(up)
		out.Prims = append(out.Prims, Prim{
			A:    simd4V3(pa, ra),
			B:    simd4V3(pb, rb),
			Sh:   [4]float32{ga.X, ga.Y, gb.X, gb.Y},
			Up:   simd4V3(u, k),
			Info: [4]float32{float32(part), t0, t1, shd},
		})
	}

	// Torso
	axis := (pose.Chest.Sub(pose.Hip)).Normalize()
	dorsal := (V3{-axis.Z, 0, axis.X}.Add(V3{0, 0, 0.001})).Normalize()
	hr := pose.HipR * s.Chub
	cr := pose.ChestR * s.Chub
	add(pose.Hip, hr, pose.Chest, cr, PartBody, 0, &primOpts{up: dorsal})

	// Head frame
	cyaw := cos32(pose.HeadYaw)
	syaw := sin32(pose.HeadYaw)
	cp := cos32(pose.HeadPitch)
	sp := sin32(pose.HeadPitch)
	cr2 := cos32(pose.HeadRoll)
	sr := sin32(pose.HeadRoll)
	F := V3{cyaw * cp, syaw * cp, sp}
	L0 := V3{-syaw, cyaw, 0}
	U0 := F.Cross(L0)
	L := L0.Scale(cr2).Add(U0.Scale(sr))
	U := U0.Scale(cr2).Sub(L0.Scale(sr))
	hs := s.Head
	// H = pose.head + (F*f + L*l + U*u) * hs
	H := func(f, l, u float32) V3 {
		return pose.Head.Add(F.Scale(f).Add(L.Scale(l)).Add(U.Scale(u)).Scale(hs))
	}
	neckEnd := pose.Chest.Mix(pose.Head, 0.6)
	add(pose.Chest, cr*0.92, neckEnd, 13*hs, PartNeck, 6, &primOpts{up: dorsal})
	R := 19 * hs
	add(H(-1.5, 0, 2), 18*hs, H(3, 0, -3), 16*hs, PartHead, 5, &primOpts{up: U})
	if s.Animal == AnimalFox || s.Animal == AnimalDog {
		l := float32(19)
		r2 := float32(7)
		if s.Animal == AnimalFox {
			l = 23
			r2 = 3.2
		}
		add(H(8, 0, -6), 10*hs, H(l, 0, -7), r2*hs, PartMuzzle, 5, &primOpts{up: U})
	}
	if s.Animal == AnimalBear {
		add(H(8, 0, -6), 9*hs, H(15, 0, -6), 7*hs, PartMuzzle, 3, &primOpts{up: U})
	}

	// Ears
	e := s.Ears
	back := pose.EarBack
	for _, side := range [2]float32{1, -1} {
		switch s.Animal {
		case AnimalBunny:
			flop := 0.12 + back*0.7
			mid := H(-3-18*flop, side*9, 12+22*e)
			tip := H(-4-46*flop, side*(11+6*flop), 10+46*e*(1-flop*0.5))
			add(H(-1, side*7, 11), 5, mid, 6.2, PartEar, 4, &primOpts{up: F, t0: 0, t1: 0.5})
			add(mid, 6.2, tip, 3.4, PartEar, 2, &primOpts{up: F, t0: 0.5, t1: 1})
		case AnimalBear:
			add(H(-2, side*12, 12), 7*e, H(-3-4*back, side*14, 17), 7*e, PartEar, 2, &primOpts{up: F})
		case AnimalDog:
			add(H(-2, side*13, 12), 6, H(-3-6*back, side*20, 6), 7.5*e, PartEar, 3, &primOpts{up: F, t1: 0.5})
			add(H(-3-6*back, side*20, 6), 7.5*e, H(-2-12*back, side*21, 6-15*e), 6*e, PartEar, 2, &primOpts{up: F, t0: 0.5})
		default:
			add(H(-2, side*8.6, 8), 10, H(-3-11*back, side*(13+5*back), 9+(25-6*back)*e*(1-pose.Tuck*0.55)), 1.7+pose.Tuck*3, PartEar, 4.5, &primOpts{up: F})
		}
	}

	// Legs: shoulder -> knee -> paw
	leg := func(root, pawV V3, front bool) {
		bend := float32(-2)
		if !front {
			bend = 4
		}
		knee := root.Mix(pawV, 0.52).Add(V3{bend, 0, 0})
		foot := pawV.Add(V3{3.2, 0, 0})
		if front {
			add(root, 7.2, knee, 6.1, PartForeleg, 4, &primOpts{t1: 0.5})
			add(knee, 6.1, pawV, 5.5, PartForelow, 3, &primOpts{t0: 0.5})
		} else {
			add(root, 8.2, knee, 6.1, PartHindleg, 4, &primOpts{t1: 0.5})
			add(knee, 6.1, pawV, 5.5, PartHindlow, 3, &primOpts{t0: 0.5})
		}
		add(pawV, 5.6, foot, 5.3, PartPaw, 1.5, nil)
		out.Bones = append(out.Bones, []V2{flat(root), flat(knee), flat(pawV), flat(foot)})
	}
	leg(pose.Chest.Add(V3{0, 6, -3}), pose.Fl, true)
	leg(pose.Chest.Add(V3{0, -6, -3}), pose.Fr, true)
	leg(pose.Hip.Add(V3{-1, 7, -3}), pose.Hl, false)
	leg(pose.Hip.Add(V3{-1, -7, -3}), pose.Hr, false)

	// Tail
	tp := pose.Hip.Add(pose.TailBase)
	el := pose.TailUp
	sd := pose.TailSide
	tailBones := []V2{flat(pose.Hip), flat(tp)}
	short := s.Animal == AnimalBunny || s.Animal == AnimalBear
	if short {
		n := pose.Hip.Add(V3{-hr * 0.95, 0, 4})
		part := PartTail
		if s.Animal == AnimalBunny {
			part = PartWhite
		}
		add(n, 7*s.Tail, n.Add(V3{-1, 0, 1}), 7*s.Tail, part, 1, nil)
	} else {
		const n = 7
		seg := 60 * s.Tail * (1 - pose.Tuck*0.55) / 7
		rad := func(t float32) float32 {
			thin := 4.8 - 2*t
			extra := float32(0)
			if t == 0 {
				extra = 0.8
			}
			return thin + (s.Fluff-1)*4.2*sin32(Pi32*min(1, 0.12+t*0.86)) + extra
		}
		for i := 0; i < n; i++ {
			dir := V3{-cos32(el) * cos32(sd), cos32(el) * sin32(sd), sin32(el)}
			q := tp.Add(dir.Scale(seg))
			if !rolling {
				q.Z = max(q.Z, 4.5)
			}
			t0 := float32(i) / float32(n)
			t1 := float32(i+1) / float32(n)
			k := float32(0)
			if i == 0 {
				k = 5
			}
			add(tp, rad(t0), q, rad(t1), PartTail, k, &primOpts{up: V3{-1, 0, 0}, t0: t0, t1: t1})
			tp = q
			tailBones = append(tailBones, flat(q))
			el += pose.TailCurl * 7 / 6
			sd += pose.TailSideCurl
		}
	}

	// Accessories
	switch s.Accessory {
	case AccessoryNone:
	case AccessoryCollar, AccessoryBow:
		n := pose.Chest.Mix(pose.Head, 0.42)
		f := (pose.Head.Sub(pose.Chest)).Normalize()
		fw := (V3{f.Z, 0, -f.X}.Add(V3{0.001, 0, 0})).Normalize()
		r := 12.6 * max(s.Chub, hs)
		prev := n.Add(fw.Scale(r * 0.9))
		for i := 1; i <= 10; i++ {
			a := float32(i) / 10 * 2 * Pi32
			q := n.Add(fw.Scale(cos32(a) * 0.9).Add(V3{0, 1, 0}.Scale(sin32(a))).Scale(r))
			add(prev, 2.6, q, 2.6, PartAcc, 0, nil)
			prev = q
		}
		c := n.Add(fw.Scale(r + 2.5)).Sub(f.Scale(1))
		if s.Accessory == AccessoryCollar {
			add(c.Sub(f.Scale(2.5)), 4, c.Sub(f.Scale(3)), 4, PartWhite, 0, nil)
		} else {
			for _, y := range [2]float32{1, -1} {
				add(c.Add(V3{0, y * 1, 0}), 1.6, c.Add(V3{0, y * 8.5, 0}).Add(f.Scale(0.5)), 5, PartAcc, 0, nil)
			}
			add(c.Add(fw.Scale(2)), 2.6, c.Add(fw.Scale(2)), 2.5, PartWhite, 0, nil)
		}
	case AccessorySanta:
		tilt := sin32(time*2) * 2
		prev := H(1, 12.5, 14.5)
		for i := 1; i <= 10; i++ {
			a := float32(i) / 10 * 2 * Pi32
			q := H(1+10*-sin32(a), 12.5*cos32(a), 14.5)
			add(prev, 3.6, q, 3.6, PartWhite, 0, nil)
			prev = q
		}
		add(H(0, 0, 17), 11.5, H(-5, 4, 33), 5.5, PartAcc, 0, nil)
		add(H(-5, 4, 33), 5.5, H(-12, 14+tilt, 34), 2.6, PartAcc, 1, nil)
		add(H(-13, 18+tilt, 30), 4.8, H(-13, 18+tilt, 30.1), 4.8, PartWhite, 0, nil)
	}

	// Face frame, colours and switches for the shader
	hc := proj(world(H(1.2, 0, 0)))
	furC := RGBA(s.Fur)
	lum := V3{furC[0], furC[1], furC[2]}.Dot(V3{0.3, 0.59, 0.11})
	out.U.HeadC = simd4V3(hc, R)
	out.U.HeadF = simd4V3(viewDir(F), 0)
	out.U.HeadL = simd4V3(viewDir(L), 0)
	out.U.HeadU = simd4V3(viewDir(U), 0)
	out.U.Fur = furC
	out.U.Fur2 = RGBA(s.Fur2)
	out.U.Eye = RGBA(s.Eye)
	out.U.Pupil = RGBA(s.Pupil)
	out.U.Outline = RGBA(s.Outline)
	out.U.Inner = RGBA(s.Inner)
	out.U.Acc = RGBA(s.AccessoryColor)
	l3 := V3{furC[0], furC[1], furC[2]}
	if lum < 0.25 {
		out.U.Line = simd4V3(l3.Add(V3{1, 1, 1}.Sub(l3).Scale(0.26)), 1)
	} else {
		out.U.Line = simd4V3(l3.Scale(0.72), 1)
	}
	out.U.P1 = [4]float32{float32(s.Pattern), 3.4 * s.OutlineWidth, float32(eyes), pose.EyeOpen}
	out.U.P2 = [4]float32{pose.Mouth, spinner, boolToF32(s.Nose), s.EyeSize}
	out.U.P3 = [4]float32{0.17 * shadow, s.PupilSize, float32(AnimalIndex(s.Animal)), 0}
	out.U.View[2] = float32(len(out.Prims))
	out.U.View[3] = time
	out.Head = V2{hc.X, hc.Y}
	e1 := flat(H(-4, 13, 38))
	e2 := flat(H(-4, -13, 38))
	out.EarTop = V2{hc.X, max(e1.Y, e2.Y)}
	lead := clamp01((pose.Fr.X-pose.Fl.X)/12 + 0.5)
	out.Paw = flat(pose.Fl.Mix(pose.Fr, lead).Add(V3{5, 0, -4}))
	out.Bones = append(out.Bones, tailBones)
	out.Bones = append(out.Bones, []V2{flat(pose.Hip), flat(pose.Hip.Mix(pose.Chest, 0.5)), flat(pose.Chest), flat(neckEnd), flat(pose.Head)})
	out.Bones = append(out.Bones, []V2{flat(pose.Head), flat(H(-2, 9, 14)), flat(H(-4, 13, 36))})
	out.Bones = append(out.Bones, []V2{flat(pose.Head), flat(H(-2, -9, 14)), flat(H(-4, -13, 36))})
	return out
}

func boolToF32(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
