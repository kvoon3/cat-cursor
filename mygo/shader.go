package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	shPABuf   [192]float32
	shPBBuf   [192]float32
	shSHBuf   [192]float32
	shUPBuf   [192]float32
	shINFBuf  [192]float32
	shValues  = catShader.NewValues()
	shPA      = catShader.Uniform("PA")
	shPB      = catShader.Uniform("PB")
	shPSH     = catShader.Uniform("PSH")
	shPUP     = catShader.Uniform("PUP")
	shPINFO   = catShader.Uniform("PINFO")
	shCount   = catShader.Uniform("Count")
	shView    = catShader.Uniform("View")
	shHeadC   = catShader.Uniform("HeadC")
	shHeadF   = catShader.Uniform("HeadF")
	shHeadL   = catShader.Uniform("HeadL")
	shHeadU   = catShader.Uniform("HeadU")
	shFur     = catShader.Uniform("Fur")
	shFur2    = catShader.Uniform("Fur2")
	shEye     = catShader.Uniform("Eye")
	shPupil   = catShader.Uniform("Pupil")
	shOutline = catShader.Uniform("Outline")
	shLine    = catShader.Uniform("Line")
	shInner   = catShader.Uniform("Inner")
	shAcc     = catShader.Uniform("Acc")
	shP1      = catShader.Uniform("P1")
	shP2      = catShader.Uniform("P2")
	shP3      = catShader.Uniform("P3")
)

// drawCatShader draws one rig frame into r with the GPU shader. r is the
// canvas rect (240x220 units mapped to r); the shader derives the canvas
// point as p = vec2(pos.x, rectSize().y-pos.y)/scale with
// scale = r.W/240 DIPs per unit, and AA from pixelScale().
// Must be called on the paint thread (it reuses one Values + buffers).
func drawCatShader(p *ui.Painter, r ui.Rect, f RigFrame) {
	n := len(f.Prims)
	if n > 48 {
		n = 48 // guard: uniform arrays hold 48 (tests assert the rig stays under)
	}
	for i := 0; i < n; i++ {
		q := &f.Prims[i]
		copy(shPABuf[i*4:], q.A[:])
		copy(shPBBuf[i*4:], q.B[:])
		copy(shSHBuf[i*4:], q.Sh[:])
		copy(shUPBuf[i*4:], q.Up[:])
		copy(shINFBuf[i*4:], q.Info[:])
	}
	for i := n; i < 48; i++ {
		shPABuf[i*4], shPABuf[i*4+1], shPABuf[i*4+2], shPABuf[i*4+3] = 0, 0, 0, 0
		shPBBuf[i*4], shPBBuf[i*4+1], shPBBuf[i*4+2], shPBBuf[i*4+3] = 0, 0, 0, 0
		shSHBuf[i*4], shSHBuf[i*4+1], shSHBuf[i*4+2], shSHBuf[i*4+3] = 0, 0, 0, 0
		shUPBuf[i*4], shUPBuf[i*4+1], shUPBuf[i*4+2], shUPBuf[i*4+3] = 0, 0, 0, 0
		shINFBuf[i*4], shINFBuf[i*4+1], shINFBuf[i*4+2], shINFBuf[i*4+3] = 0, 0, 0, 0
	}
	pxPerUnit := r.W * p.Scale() / 240
	v := shValues
	v.Floats(shPA, shPABuf[:]...)
	v.Floats(shPB, shPBBuf[:]...)
	v.Floats(shPSH, shSHBuf[:]...)
	v.Floats(shPUP, shUPBuf[:]...)
	v.Floats(shPINFO, shINFBuf[:]...)
	v.Int(shCount, int32(n))
	v.Vec4(shView, pxPerUnit, r.H*p.Scale(), float32(n), f.U.View[3])
	v.Vec4(shHeadC, f.U.HeadC[0], f.U.HeadC[1], f.U.HeadC[2], f.U.HeadC[3])
	v.Vec4(shHeadF, f.U.HeadF[0], f.U.HeadF[1], f.U.HeadF[2], f.U.HeadF[3])
	v.Vec4(shHeadL, f.U.HeadL[0], f.U.HeadL[1], f.U.HeadL[2], f.U.HeadL[3])
	v.Vec4(shHeadU, f.U.HeadU[0], f.U.HeadU[1], f.U.HeadU[2], f.U.HeadU[3])
	v.Vec4(shFur, f.U.Fur[0], f.U.Fur[1], f.U.Fur[2], f.U.Fur[3])
	v.Vec4(shFur2, f.U.Fur2[0], f.U.Fur2[1], f.U.Fur2[2], f.U.Fur2[3])
	v.Vec4(shEye, f.U.Eye[0], f.U.Eye[1], f.U.Eye[2], f.U.Eye[3])
	v.Vec4(shPupil, f.U.Pupil[0], f.U.Pupil[1], f.U.Pupil[2], f.U.Pupil[3])
	v.Vec4(shOutline, f.U.Outline[0], f.U.Outline[1], f.U.Outline[2], f.U.Outline[3])
	v.Vec4(shLine, f.U.Line[0], f.U.Line[1], f.U.Line[2], f.U.Line[3])
	v.Vec4(shInner, f.U.Inner[0], f.U.Inner[1], f.U.Inner[2], f.U.Inner[3])
	v.Vec4(shAcc, f.U.Acc[0], f.U.Acc[1], f.U.Acc[2], f.U.Acc[3])
	v.Vec4(shP1, f.U.P1[0], f.U.P1[1], f.U.P1[2], f.U.P1[3])
	v.Vec4(shP2, f.U.P2[0], f.U.P2[1], f.U.P2[2], f.U.P2[3])
	v.Vec4(shP3, f.U.P3[0], f.U.P3[1], f.U.P3[2], f.U.P3[3])
	catShader.Draw(p, r, shader.Options{Values: v})
}

var catShader = shader.MustCompile(catSrc)

const catSrc = `package main

// One rounded bone per index. Metal's struct Prim {a, b, sh, up, info}
// flattened: Kage has no structs, so each field is its own [48]vec4.
var PA [48]vec4    // a.xy position in canvas units, a.z depth, a.w radius
var PB [48]vec4    // b.xy position, b.z depth, b.w radius
var PSH [48]vec4   // shadow end points on the ground (x, y, x, y)
var PUP [48]vec4   // up.xyz direction, w = smin softness
var PINFO [48]vec4 // x part id, y/z t0/t1, w shadow radius scale
var Count int
var View vec4   // x px per unit, y height px, z prim count, w time
var HeadC vec4  // head center xy, z unused, w head radius
var HeadF vec4  // head frame forward xyz
var HeadL vec4  // head frame left xyz
var HeadU vec4  // head frame up xyz
var Fur vec4
var Fur2 vec4
var Eye vec4
var Pupil vec4
var Outline vec4
var Line vec4
var Inner vec4
var Acc vec4
var P1 vec4 // x pattern, y outline width, z eye mode, w eye open
var P2 vec4 // x mouth, y spinner (-1 none), z nose on, w eye size
var P3 vec4 // x shadow alpha, y pupil size, z animal, w unused

func cross2(a vec2, b vec2) float {
	return a.x*b.y - a.y*b.x
}

// Exact distance to a capsule whose ends have different radii.
func cone(p vec2, a vec2, b vec2, ra float, rb float) float {
	ba := b - a
	l2 := dot(ba, ba)
	dr := ra - rb
	if l2 <= dr*dr+1e-4 {
		return min(length(p-a)-ra, length(p-b)-rb)
	}
	l := sqrt(l2)
	d := ba / l
	q := p - a
	w := vec2(abs(cross2(d, q)), dot(d, q))
	s := dr / l
	c := sqrt(1.0-s*s)
	k := dot(w, vec2(-s, c))
	if k < 0.0 {
		return length(w) - ra
	}
	if k > c*l {
		return length(w-vec2(0.0, l)) - rb
	}
	return dot(w, vec2(c, s)) - ra
}

func smin(a float, b float, k float) float {
	if k < 0.01 {
		return min(a, b)
	}
	h := max(k-abs(a-b), 0.0) / k
	return min(a, b) - h*h*k*0.25
}

func cover(d float, aa float) float {
	return clamp(0.5-d/aa, 0.0, 1.0)
}

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(41.3, 289.1))) * 43758.5)
}

func Fragment(dst vec4, pos vec2) vec4 {
	scale := rectSize().x / 240.0 // DIPs per canvas unit
	s := scale * pixelScale()     // pixels per canvas unit
	p := vec2(pos.x, rectSize().y-pos.y) / scale // canvas units, y up
	aa := 1.3 / s

	D := 1e3
	best := -1e4
	nearest := 1e3
	S := 1e3
	dh := 1e3
	headZ := -1e4
	dl := 1e3
	legZ := -1e4
	win := 0
	near := 0
	wt := 0.0
	nt := 0.0
	nrm := vec3(0.0, 0.0, 1.0)
	for i := 0; i < Count; i++ {
		a := PA[i]
		b := PB[i]
		sh := PSH[i]
		up := PUP[i]
		info := PINFO[i]
		d := cone(p, a.xy, b.xy, a.w, b.w)
		D = smin(D, d, up.w)
		ba := b.xy - a.xy
		t := clamp(dot(p-a.xy, ba)/max(dot(ba, ba), 1e-3), 0.0, 1.0)
		r := mix(a.w, b.w, t)
		z := mix(a.z, b.z, t)
		part := int(info.x)
		if d < nearest {
			nearest = d
			near = i
			nt = t
		}
		if d < 0.0 {
			off := p - mix(a.xy, b.xy, t)
			h := sqrt(max(r*r-dot(off, off), 0.0))
			zz := z + h
			if zz > best {
				best = zz
				win = i
				wt = t
				nrm = vec3(off, h) / r
			}
		}
		if part == 2 {
			if d < dh {
				dh = d
				headZ = z
			}
		}
		if (part == 4 || part == 6) && d > 0.0 && d < dl {
			dl = d
			legZ = z
		}
		ds := cone(p, sh.xy, sh.zw, a.w*0.8, b.w*0.8)
		S = min(S, ds)
	}
	if best < -9e3 {
		win = near
		wt = nt
	}
	wa := PA[win]
	wb := PB[win]
	wup := PUP[win]
	winfo := PINFO[win]
	part := int(winfo.x)
	pat := int(P1.x)
	T := mix(winfo.y, winfo.z, wt)
	dorsal := dot(nrm, wup.xyz)
	vF := HeadF.xyz
	vL := HeadL.xyz
	vU := HeadU.xyz
	hq := (p - HeadC.xy) / HeadC.w
	hh := 1.0 - dot(hq, hq)
	hv := vec3(hq, sqrt(max(hh, 0.0)))
	f := dot(hv, vF)
	l := dot(hv, vL)
	uu := dot(hv, vU)
	isHead := part == 2 || part == 12

	col := Fur.rgb
	m := 0.0
	if part <= 9 || part == 12 {
		if pat == 1 {
			wv := 0.04 * sin(dorsal*5.0)
			if part == 0 || part == 1 {
				off := 0.0
				if part == 1 {
					off = 0.1
				}
				bb := abs(fract((T+off+wv)*3.4)-0.5) * 2.0
				m = smoothstep(0.0, 0.12, bb-mix(1.02, 0.60, clamp(dorsal*0.75+0.55, 0.0, 1.0)))
			} else if part == 9 {
				bb := abs(fract(T*5.5)-0.5) * 2.0
				m = smoothstep(0.0, 0.15, bb-0.5)
			} else if part >= 3 && part <= 6 {
				bb := abs(fract(T*4.0+0.2)-0.5) * 2.0
				m = smoothstep(0.0, 0.15, bb-0.72) * step(0.2, T)
			} else if part == 2 && hh > 0.0 {
				for k := -1; k <= 1; k++ {
					ln := 0.42
					if k == 0 {
						ln = 0.30
					}
					m = max(m, (1.0-smoothstep(0.03, 0.065, abs(l-float(k)*0.2)))*smoothstep(ln, ln+0.08, uu))
				}
				if abs(l) > 0.72 {
					m = max(m, 1.0-smoothstep(0.03, 0.06, min(abs(uu-0.02), abs(uu+0.24))))
				}
			}
		} else if pat == 2 {
			if part == 0 {
				m = smoothstep(0.12, 0.2, -dorsal-0.1)
			}
			if part == 1 {
				m = smoothstep(0.0, 0.1, -dorsal-0.15)
			}
			if part == 7 {
				m = 1.0
			}
			if part == 4 || part == 6 {
				m = smoothstep(0.72, 0.76, T)
			}
			if part == 9 {
				m = smoothstep(0.72, 0.78, T+0.03*sin(p.x*1.2))
			}
			if part == 2 && hh > 0.0 && f > 0.0 {
				m2 := smoothstep(0.0, 0.06, 0.50-length(vec2(l*0.95, uu+0.52)))
				m3 := smoothstep(0.0, 0.03, 0.10-abs(l)-max(0.0, uu)*0.12) * step(uu, 0.7) * step(-0.5, uu)
				if P3.z == 1.0 {
					m3 = 0.0
				}
				m = max(m2, m3)
			}
			if part == 12 {
				m = step(dorsal, 0.25)
			}
		} else if pat == 3 {
			if part == 0 {
				m = step(0.42, sin(T*6.5+1.2)*0.7+dorsal*0.75)
			}
			if part == 2 && hh > 0.0 {
				m = step(0.0, l*1.1+uu*0.55-0.28+0.06*sin(uu*9.0))
			}
			if part == 8 {
				if win%2 == 0 {
					m = 1.0
				} else {
					m = 0.0
				}
			}
			if part == 9 {
				m = step(0.35, T)
			}
			if part == 5 {
				m = step(T, 0.3)
			}
			if P3.z == 4.0 && part == 8 {
				m = 1.0
			}
		} else if pat == 4 {
			if part >= 7 && part <= 9 {
				m = 1.0
			}
			if part == 4 || part == 6 {
				m = smoothstep(0.45, 1.0, T)
			}
			if part == 2 && hh > 0.0 {
				fb := 0.0
				if f < 0.0 {
					fb = 1.0
				}
				m = 1.0 - smoothstep(0.45, 0.95, length(vec2(l, uu+0.22))+fb)
			}
			if part == 12 {
				m = 1.0
			}
		} else if pat == 5 {
			g := vec2(T*4.0+float(part)*3.1, dorsal*2.1+9.0)
			if part == 2 {
				g = vec2(l, uu)*2.6 + 7.0
			}
			c := floor(g)
			o := fract(g) - 0.5
			r5 := hash(c)
			if r5 > 0.3 {
				m = 1.0 - smoothstep(0.2, 0.28, length(o-(r5-0.5)*0.3))
			} else {
				m = 0.0
			}
			if part == 2 && f > 0.3 && uu < 0.25 {
				m = 0.0
			}
			if part == 7 {
				m = 0.0
			}
		}
		col = mix(col, Fur2.rgb, clamp(m, 0.0, 1.0))
		if P3.z == 1.0 && part == 7 {
			col = Inner.rgb
		}
		if P3.z == 3.0 && part == 12 {
			col = Fur2.rgb
		}
		if part == 8 && P3.z != 4.0 {
			dEar := cone(p, wa.xy, wb.xy, wa.w, wb.w)
			face := dot(nrm, vF)
			inOff := 2.4
			if P3.z == 1.0 {
				inOff = 1.6
			}
			col = mix(col, Inner.rgb, cover(dEar+inOff, aa*1.5)*smoothstep(0.15, 0.4, vF.z)*step(-0.2, face))
		}
	} else if part == 10 {
		col = Acc.rgb * mix(0.86, 1.0, clamp(nrm.y+0.7, 0.0, 1.0))
	} else if part == 11 {
		col = vec3(0.985, 0.98, 0.96) * mix(0.9, 1.0, clamp(nrm.y+0.8, 0.0, 1.0))
	}
	if part == 11 && P2.z < 5.0 && P3.w == 1.0 {
		col = vec3(0.95, 0.75, 0.25) * mix(0.8, 1.05, clamp(nrm.y+0.7, 0.0, 1.0))
	}

	// Soft crease where the head or a leg overlaps the body
	if !isHead && part != 8 && part < 10 && headZ > best && dh > 0.0 {
		col = mix(col, Line.rgb, cover(abs(dh-0.5)-0.3, aa)*0.75)
	}
	if part < 8 && !isHead && legZ+2.0 > best && dl < 2.0 {
		col = mix(col, Line.rgb, cover(abs(dl-0.4)-0.25, aa)*0.55)
	}

	// Face
	if isHead && hh > 0.0 && f > 0.0 {
		es := 0.215 * P2.w
		ex := 0.42
		e := vec2(abs(l)-ex, uu-0.03) / es
		fw := max(aa/HeadC.w/es*1.1/max(0.3, abs(f)), 0.02)
		if abs(l) < 1.0 {
			mode := int(P1.z)
			openV := P1.w
			if mode == 0 && openV < 0.25 {
				mode = 2
			}
			if mode == 0 {
				g := vec2(e.x, e.y/mix(0.4, 1.0, openV))
				r := length(g)
				col = mix(col, Eye.rgb, cover(r-1.0, fw))
				col = mix(col, Pupil.rgb, cover(r-P3.y, fw))
				if P3.y > 0.8 {
					gx := 0.25
					if l > 0.0 {
						gx = -0.25
					}
					col = mix(col, vec3(1.0), cover(length(g-vec2(gx, 0.34))-0.22, fw))
				}
			} else if mode == 3 {
				r := length(e)
				adir := -1.0
				if l > 0.0 {
					adir = 1.0
				}
				a := atan2(e.y, e.x) / 6.28318 * adir
				sp := abs(fract(r*2.1-a-View.w*1.5)-0.5) * 2.0
				col = mix(col, Eye.rgb, cover(r-1.05, fw)*smoothstep(0.35, 0.6, sp))
			} else {
				sg := -1.0
				if mode == 1 {
					sg = 1.0
				}
				g := vec2(e.x, e.y*sg+0.45)
				arc := max(abs(length(g)-1.0)-0.17, -(g.y-0.25))
				ec := Pupil.rgb
				if dot(abs(Eye.rgb-Fur.rgb), vec3(1.0)) > 0.5 && P3.y < 0.8 {
					ec = Eye.rgb
				}
				if dot(abs(ec-Fur.rgb), vec3(1.0)) < 0.3 {
					ec = Eye.rgb
				}
				col = mix(col, ec, cover(arc, fw))
			}
		}
		fa := aa / HeadC.w * 1.2
		if P2.x > 0.03 { // open mouth
			k := P2.x
			g := vec2(l, uu+0.42)
			mth := max(length(g/vec2(0.20, 0.30*k))-1.0, (g.y-0.12*k)/0.2) * 0.2
			col = mix(col, vec3(0.66, 0.13, 0.18), cover(mth, fa))
			col = mix(col, vec3(0.95, 0.50, 0.52), cover(max(mth, (length((g+vec2(0.0, 0.22*k))/vec2(0.13, 0.12))-1.0)*0.12), fa))
			tooth := max(abs(abs(l)-0.09)-0.035*clamp((g.y+0.02)/(0.12*k), 0.0, 1.0), -g.y-0.02)
			col = mix(col, vec3(1.0), cover(max(tooth, mth), fa)*step(0.4, k))
		}
		if P2.y >= 0.0 { // loading spinner on the forehead
			g := vec2(l, uu-0.52)
			r := length(g)
			a := atan2(g.x, g.y) / 6.28318
			cell := floor(a*8.0 + 0.5)
			ca := cell / 8.0 * 6.28318
			c := vec2(sin(ca), cos(ca)) * 0.155
			on := fract(cell/8.0 - P2.y)
			sc := vec3(1.0)
			if dot(Fur.rgb, vec3(0.33)) > 0.5 {
				sc = vec3(0.1)
			}
			col = mix(col, sc, cover(length(g-c)-0.036, fa)*mix(0.15, 1.0, on*on)*step(r, 0.3))
		}
	}
	if (P2.z > 0.0 || P3.z == 1.0 || P3.z == 4.0) && isHead && vF.z > -0.25 { // nose
		reach := 0.97
		if P3.z == 1.0 {
			reach = 1.34
		}
		if P3.z == 4.0 {
			reach = 1.36
		}
		if P3.z == 3.0 {
			reach = 1.12
		}
		dip := 0.26
		if reach > 1.05 {
			dip = 0.24
		}
		c := HeadC.xy + (vF.xy*reach - vU.xy*dip) * HeadC.w
		g := (p - c) / HeadC.w
		nc := vec3(0.93, 0.50, 0.55)
		w2 := 0.085 * max(0.55, abs(vF.z))
		h2 := 0.06
		if reach > 1.05 {
			nc = vec3(0.1, 0.07, 0.07)
			w2 = 0.15 * max(0.55, abs(vF.z))
			h2 = 0.11
		}
		col = mix(col, nc, cover((length(g/vec2(w2, h2))-1.0)*h2, aa/HeadC.w))
	}

	inside := cover(D, aa)
	ow := P1.y
	rim := cover(D-ow, aa)
	shadow := P3.x * smoothstep(6.0, -11.0, S)
	halo := 0.10 * smoothstep(ow+3.5, ow, D) // keeps the white edge readable on white pages
	c := vec4(0.0, 0.0, 0.0, max(shadow, halo))
	c = c*(1.0-rim) + vec4(Outline.rgb, 1.0)*rim
	c = c*(1.0-inside) + vec4(col, 1.0)*inside
	return c
}
`
