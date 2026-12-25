package main

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// CropRect is a rectangle in canvas units, origin bottom-left (CG semantics).
type CropRect struct{ X, Y, W, H float32 }

func fullCrop() CropRect { return CropRect{0, 0, CanvasW, CanvasH} }

// renderRigCPU rasterizes one rig frame into a straight-alpha RGBA image:
// crop.W*scale by crop.H*scale pixels, transparent background. It is a
// direct float32 port of the fragment shader (see shader.go), split across
// row goroutines; each pixel is a pure function of the frame, so output is
// deterministic.
func renderRigCPU(f RigFrame, crop CropRect, scale float32) *image.RGBA {
	if scale <= 0 || crop.W <= 0 || crop.H <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	w := int(crop.W * scale)
	h := int(crop.H * scale)
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	aa := float32(1.3) / scale
	n := len(f.Prims)
	if n > 48 {
		n = 48
	}
	prims := f.Prims[:n]
	U := f.U
	fF := U.HeadF[:3]
	fL := U.HeadL[:3]
	fU := U.HeadU[:3]

	rows := func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			// Canvas point of this pixel centre: x right, y up from the
			// crop's bottom-left corner.
			py := crop.Y + crop.H - (float32(y)+0.5)/scale
			row := img.Pix[y*img.Stride : (y+1)*img.Stride]
			for x := 0; x < w; x++ {
				px := crop.X + (float32(x)+0.5)/scale
				p := [2]float32{px, py}

				D := float32(1e3)
				best := float32(-1e4)
				nearest := float32(1e3)
				S := float32(1e3)
				dh := float32(1e3)
				headZ := float32(-1e4)
				dl := float32(1e3)
				legZ := float32(-1e4)
				win, near := 0, 0
				wt, nt := float32(0), float32(0)
				nrm := [3]float32{0, 0, 1}

				for i := 0; i < n; i++ {
					q := &prims[i]
					d := coneDist(p, q.A[:2], q.B[:2], q.A[3], q.B[3])
					D = sminDist(D, d, q.Up[3])
					ba := [2]float32{q.B[0] - q.A[0], q.B[1] - q.A[1]}
					pq := [2]float32{p[0] - q.A[0], p[1] - q.A[1]}
					bb := rDot2(ba, ba)
					if bb < 1e-3 {
						bb = 1e-3
					}
					t := rClamp(rDot2(pq, ba)/bb, 0, 1)
					r := rMix(q.A[3], q.B[3], t)
					z := rMix(q.A[2], q.B[2], t)
					part := int(q.Info[0])
					if d < nearest {
						nearest, near, nt = d, i, t
					}
					if d < 0 {
						off := [2]float32{p[0] - rMix(q.A[0], q.B[0], t), p[1] - rMix(q.A[1], q.B[1], t)}
						hh2 := rSqrt(rMax(r*r-rDot2(off, off), 0))
						zz := z + hh2
						if zz > best {
							best, win, wt = zz, i, t
							nrm = [3]float32{off[0] / r, off[1] / r, hh2 / r}
						}
					}
					if part == 2 && d < dh {
						dh, headZ = d, z
					}
					if (part == 4 || part == 6) && d > 0 && d < dl {
						dl, legZ = d, z
					}
					ds := coneDist(p, q.Sh[:2], q.Sh[2:], q.A[3]*0.8, q.B[3]*0.8)
					S = rMin(S, ds)
				}
				if best < -9e3 {
					win, wt = near, nt
				}
				wq := &prims[win]
				part := int(wq.Info[0])
				pat := int(U.P1[0])
				T := rMix(wq.Info[1], wq.Info[2], wt)
				dorsal := rDot3(nrm, wq.Up[:3])
				hqx := (p[0] - U.HeadC[0]) / U.HeadC[3]
				hqy := (p[1] - U.HeadC[1]) / U.HeadC[3]
				hh := 1 - hqx*hqx - hqy*hqy
				hv := [3]float32{hqx, hqy, rSqrt(rMax(hh, 0))}
				fv := rDot3(hv, fF)
				l := rDot3(hv, fL)
				uu := rDot3(hv, fU)
				isHead := part == 2 || part == 12

				col := [3]float32{U.Fur[0], U.Fur[1], U.Fur[2]}
				m := float32(0)
				if part <= 9 || part == 12 {
					switch pat {
					case 1: // tabby
						wv := float32(0.04) * rSin(dorsal*5)
						switch {
						case part == 0 || part == 1:
							off := float32(0)
							if part == 1 {
								off = 0.1
							}
							b2 := rAbs(rFract((T+off+wv)*3.4)-0.5) * 2
							m = rSmooth(0, 0.12, b2-rMix(1.02, 0.60, rClamp(dorsal*0.75+0.55, 0, 1)))
						case part == 9:
							b2 := rAbs(rFract(T*5.5)-0.5) * 2
							m = rSmooth(0, 0.15, b2-0.5)
						case part >= 3 && part <= 6:
							b2 := rAbs(rFract(T*4+0.2)-0.5) * 2
							m = rSmooth(0, 0.15, b2-0.72) * rStep(0.2, T)
						case part == 2 && hh > 0:
							for k := -1; k <= 1; k++ {
								ln := float32(0.42)
								if k == 0 {
									ln = 0.30
								}
								m = rMax(m, (1-rSmooth(0.03, 0.065, rAbs(l-float32(k)*0.2)))*rSmooth(ln, ln+0.08, uu))
							}
							if rAbs(l) > 0.72 {
								m = rMax(m, 1-rSmooth(0.03, 0.06, rMin(rAbs(uu-0.02), rAbs(uu+0.24))))
							}
						}
					case 2: // tuxedo
						if part == 0 {
							m = rSmooth(0.12, 0.2, -dorsal-0.1)
						}
						if part == 1 {
							m = rSmooth(0, 0.1, -dorsal-0.15)
						}
						if part == 7 {
							m = 1
						}
						if part == 4 || part == 6 {
							m = rSmooth(0.72, 0.76, T)
						}
						if part == 9 {
							m = rSmooth(0.72, 0.78, T+0.03*rSin(p[0]*1.2))
						}
						if part == 2 && hh > 0 && fv > 0 {
							m2 := rSmooth(0, 0.06, 0.50-rLen2([2]float32{l * 0.95, uu + 0.52}))
							m3 := rSmooth(0, 0.03, 0.10-rAbs(l)-rMax(0, uu)*0.12) * rStep(uu, 0.7) * rStep(-0.5, uu)
							if U.P3[2] == 1.0 {
								m3 = 0
							}
							m = rMax(m2, m3)
						}
						if part == 12 {
							m = rStep(dorsal, 0.25)
						}
					case 3: // patches
						if part == 0 {
							m = rStep(0.42, rSin(T*6.5+1.2)*0.7+dorsal*0.75)
						}
						if part == 2 && hh > 0 {
							m = rStep(0, l*1.1+uu*0.55-0.28+0.06*rSin(uu*9))
						}
						if part == 8 {
							if win%2 == 0 {
								m = 1
							} else {
								m = 0
							}
						}
						if part == 9 {
							m = rStep(0.35, T)
						}
						if part == 5 {
							m = rStep(T, 0.3)
						}
						if U.P3[2] == 4.0 && part == 8 {
							m = 1
						}
					case 4: // points
						if part >= 7 && part <= 9 {
							m = 1
						}
						if part == 4 || part == 6 {
							m = rSmooth(0.45, 1.0, T)
						}
						if part == 2 && hh > 0 {
							fb := float32(0)
							if fv < 0 {
								fb = 1
							}
							m = 1 - rSmooth(0.45, 0.95, rLen2([2]float32{l, uu + 0.22})+fb)
						}
						if part == 12 {
							m = 1
						}
					case 5: // spots
						var g [2]float32
						if part == 2 {
							g = [2]float32{l, uu}
							g[0] = g[0]*2.6 + 7
							g[1] = g[1]*2.6 + 7
						} else {
							g = [2]float32{T*4 + float32(part)*3.1, dorsal*2.1 + 9}
						}
						c := [2]float32{rFloor(g[0]), rFloor(g[1])}
						o := [2]float32{rFract(g[0]) - 0.5, rFract(g[1]) - 0.5}
						r5 := rHash(c)
						if r5 > 0.3 {
							off := [2]float32{o[0] - (r5-0.5)*0.3, o[1] - (r5-0.5)*0.3}
							m = 1 - rSmooth(0.2, 0.28, rLen2(off))
						} else {
							m = 0
						}
						if part == 2 && fv > 0.3 && uu < 0.25 {
							m = 0
						}
						if part == 7 {
							m = 0
						}
					}
					col = rMix3(col, [3]float32{U.Fur2[0], U.Fur2[1], U.Fur2[2]}, rClamp(m, 0, 1))
					if U.P3[2] == 1.0 && part == 7 {
						col = [3]float32{U.Inner[0], U.Inner[1], U.Inner[2]}
					}
					if U.P3[2] == 3.0 && part == 12 {
						col = [3]float32{U.Fur2[0], U.Fur2[1], U.Fur2[2]}
					}
					if part == 8 && U.P3[2] != 4.0 {
						dEar := coneDist(p, wq.A[:2], wq.B[:2], wq.A[3], wq.B[3])
						face := rDot3(nrm, fF)
						inOff := float32(2.4)
						if U.P3[2] == 1.0 {
							inOff = 1.6
						}
						col = rMix3(col, [3]float32{U.Inner[0], U.Inner[1], U.Inner[2]},
							rCover(dEar+inOff, aa*1.5)*rSmooth(0.15, 0.4, fF[2])*rStep(-0.2, face))
					}
				} else if part == 10 {
					col = rScale3([3]float32{U.Acc[0], U.Acc[1], U.Acc[2]}, rMix(0.86, 1.0, rClamp(nrm[1]+0.7, 0, 1)))
				} else if part == 11 {
					col = rScale3([3]float32{0.985, 0.98, 0.96}, rMix(0.9, 1.0, rClamp(nrm[1]+0.8, 0, 1)))
				}
				if part == 11 && U.P2[2] < 5 && U.P3[3] == 1.0 {
					col = rScale3([3]float32{0.95, 0.75, 0.25}, rMix(0.8, 1.05, rClamp(nrm[1]+0.7, 0, 1)))
				}

				if !isHead && part != 8 && part < 10 && headZ > best && dh > 0 {
					col = rMix3(col, [3]float32{U.Line[0], U.Line[1], U.Line[2]}, rCover(rAbs(dh-0.5)-0.3, aa)*0.75)
				}
				if part < 8 && !isHead && legZ+2 > best && dl < 2 {
					col = rMix3(col, [3]float32{U.Line[0], U.Line[1], U.Line[2]}, rCover(rAbs(dl-0.4)-0.25, aa)*0.55)
				}

				if isHead && hh > 0 && fv > 0 {
					es := float32(0.215) * U.P2[3]
					e := [2]float32{(rAbs(l) - 0.42) / es, (uu - 0.03) / es}
					fw := rMax(aa/U.HeadC[3]/es*1.1/rMax(0.3, rAbs(fv)), 0.02)
					if rAbs(l) < 1 {
						mode := int(U.P1[2])
						openV := U.P1[3]
						if mode == 0 && openV < 0.25 {
							mode = 2
						}
						if mode == 0 {
							g := [2]float32{e[0], e[1] / rMix(0.4, 1.0, openV)}
							r := rLen2(g)
							col = rMix3(col, [3]float32{U.Eye[0], U.Eye[1], U.Eye[2]}, rCover(r-1, fw))
							col = rMix3(col, [3]float32{U.Pupil[0], U.Pupil[1], U.Pupil[2]}, rCover(r-U.P3[1], fw))
							if U.P3[1] > 0.8 {
								gx := float32(0.25)
								if l > 0 {
									gx = -0.25
								}
								col = rMix3(col, [3]float32{1, 1, 1}, rCover(rLen2([2]float32{g[0] - gx, g[1] - 0.34})-0.22, fw))
							}
						} else if mode == 3 {
							r := rLen2(e)
							adir := float32(-1)
							if l > 0 {
								adir = 1
							}
							a := rAtan2(e[1], e[0]) / 6.28318 * adir
							sp := rAbs(rFract(r*2.1-a-U.View[3]*1.5)-0.5) * 2
							col = rMix3(col, [3]float32{U.Eye[0], U.Eye[1], U.Eye[2]}, rCover(r-1.05, fw)*rSmooth(0.35, 0.6, sp))
						} else {
							sg := float32(-1)
							if mode == 1 {
								sg = 1
							}
							g := [2]float32{e[0], e[1]*sg + 0.45}
							arc := rMax(rAbs(rLen2(g)-1)-0.17, -(g[1] - 0.25))
							ec := [3]float32{U.Pupil[0], U.Pupil[1], U.Pupil[2]}
							dEyeFur := rAbs(U.Eye[0]-U.Fur[0]) + rAbs(U.Eye[1]-U.Fur[1]) + rAbs(U.Eye[2]-U.Fur[2])
							if dEyeFur > 0.5 && U.P3[1] < 0.8 {
								ec = [3]float32{U.Eye[0], U.Eye[1], U.Eye[2]}
							}
							if rAbs(ec[0]-U.Fur[0])+rAbs(ec[1]-U.Fur[1])+rAbs(ec[2]-U.Fur[2]) < 0.3 {
								ec = [3]float32{U.Eye[0], U.Eye[1], U.Eye[2]}
							}
							col = rMix3(col, ec, rCover(arc, fw))
						}
					}
					fa := aa / U.HeadC[3] * 1.2
					if U.P2[0] > 0.03 {
						k := U.P2[0]
						g := [2]float32{l, uu + 0.42}
						mth := rMax(rLen2([2]float32{g[0] / 0.20, g[1] / (0.30 * k)})-1, (g[1]-0.12*k)/0.2) * 0.2
						col = rMix3(col, [3]float32{0.66, 0.13, 0.18}, rCover(mth, fa))
						tongue := rLen2([2]float32{g[0] / 0.13, (g[1] + 0.22*k) / 0.12})
						col = rMix3(col, [3]float32{0.95, 0.50, 0.52}, rCover(rMax(mth, (tongue-1)*0.12), fa))
						tooth := rMax(rAbs(rAbs(l)-0.09)-0.035*rClamp((g[1]+0.02)/(0.12*k), 0, 1), -g[1]-0.02)
						col = rMix3(col, [3]float32{1, 1, 1}, rCover(rMax(tooth, mth), fa)*rStep(0.4, k))
					}
					if U.P2[1] >= 0 {
						g := [2]float32{l, uu - 0.52}
						r := rLen2(g)
						a := rAtan2(g[0], g[1]) / 6.28318
						cell := rFloor(a*8 + 0.5)
						ca := cell / 8 * 6.28318
						c := [2]float32{rSin(ca) * 0.155, rCos(ca) * 0.155}
						on := rFract(cell/8 - U.P2[1])
						sc := [3]float32{1, 1, 1}
						if (U.Fur[0]+U.Fur[1]+U.Fur[2])*0.33 > 0.5 {
							sc = [3]float32{0.1, 0.1, 0.1}
						}
						col = rMix3(col, sc, rCover(rLen2([2]float32{g[0] - c[0], g[1] - c[1]})-0.036, fa)*rMix(0.15, 1.0, on*on)*rStep(r, 0.3))
					}
				}
				if (U.P2[2] > 0 || U.P3[2] == 1.0 || U.P3[2] == 4.0) && isHead && fF[2] > -0.25 {
					reach := float32(0.97)
					if U.P3[2] == 1.0 {
						reach = 1.34
					}
					if U.P3[2] == 4.0 {
						reach = 1.36
					}
					if U.P3[2] == 3.0 {
						reach = 1.12
					}
					dip := float32(0.26)
					if reach > 1.05 {
						dip = 0.24
					}
					cx := U.HeadC[0] + (fF[0]*reach-fU[0]*dip)*U.HeadC[3]
					cy := U.HeadC[1] + (fF[1]*reach-fU[1]*dip)*U.HeadC[3]
					g := [2]float32{(p[0] - cx) / U.HeadC[3], (p[1] - cy) / U.HeadC[3]}
					nc := [3]float32{0.93, 0.50, 0.55}
					w2 := float32(0.085) * rMax(0.55, rAbs(fF[2]))
					h2 := float32(0.06)
					if reach > 1.05 {
						nc = [3]float32{0.1, 0.07, 0.07}
						w2 = 0.15 * rMax(0.55, rAbs(fF[2]))
						h2 = 0.11
					}
					col = rMix3(col, nc, rCover((rLen2([2]float32{g[0] / w2, g[1] / h2})-1)*h2, aa/U.HeadC[3]))
				}

				inside := rCover(D, aa)
				ow := U.P1[1]
				rim := rCover(D-ow, aa)
				shadow := U.P3[0] * rSmooth(6.0, -11.0, S)
				halo := float32(0.10) * rSmooth(ow+3.5, ow, D)
				af := rMax(shadow, halo)
				af = af*(1-rim) + rim
				af = af*(1-inside) + inside
				// Premultiplied RGB, then unpremultiply to straight alpha.
				rp := rMix(rMix(0, U.Outline[0], rim), col[0], inside)
				gp := rMix(rMix(0, U.Outline[1], rim), col[1], inside)
				bp := rMix(rMix(0, U.Outline[2], rim), col[2], inside)
				var sr, sg, sb float32
				if af > 0.001 {
					sr, sg, sb = rp/af, gp/af, bp/af
				}
				i := x * 4
				row[i+0] = byte(rClamp(sr*255+0.5, 0, 255))
				row[i+1] = byte(rClamp(sg*255+0.5, 0, 255))
				row[i+2] = byte(rClamp(sb*255+0.5, 0, 255))
				row[i+3] = byte(rClamp(af*255+0.5, 0, 255))
			}
		}
	}

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > h {
		workers = h
	}
	if workers <= 1 {
		rows(0, h)
	} else {
		var wg sync.WaitGroup
		per := (h + workers - 1) / workers
		for w0 := 0; w0 < h; w0 += per {
			y1 := w0 + per
			if y1 > h {
				y1 = h
			}
			wg.Add(1)
			go func(a, b int) {
				defer wg.Done()
				rows(a, b)
			}(w0, y1)
		}
		wg.Wait()
	}
	return img
}

func coneDist(p [2]float32, a, b []float32, ra, rb float32) float32 {
	ba := [2]float32{b[0] - a[0], b[1] - a[1]}
	l2 := rDot2(ba, ba)
	dr := ra - rb
	if l2 <= dr*dr+1e-4 {
		pa := [2]float32{p[0] - a[0], p[1] - a[1]}
		pb := [2]float32{p[0] - b[0], p[1] - b[1]}
		return rMin(rLen2(pa)-ra, rLen2(pb)-rb)
	}
	l := rSqrt(l2)
	d := [2]float32{ba[0] / l, ba[1] / l}
	q := [2]float32{p[0] - a[0], p[1] - a[1]}
	w := [2]float32{rAbs(d[0]*q[1] - d[1]*q[0]), rDot2(d, q)}
	s := dr / l
	c := rSqrt(1 - s*s)
	k := w[0]*-s + w[1]*c
	if k < 0 {
		return rLen2(w) - ra
	}
	if k > c*l {
		return rLen2([2]float32{w[0], w[1] - l}) - rb
	}
	return w[0]*c + w[1]*s - ra
}

func sminDist(a, b, k float32) float32 {
	if k < 0.01 {
		return rMin(a, b)
	}
	h := rMax(k-rAbs(a-b), 0) / k
	return rMin(a, b) - h*h*k*0.25
}

func rCover(d, aa float32) float32  { return rClamp(0.5-d/aa, 0, 1) }
func rDot2(a, b [2]float32) float32 { return a[0]*b[0] + a[1]*b[1] }
func rDot3(a [3]float32, b []float32) float32 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}
func rLen2(a [2]float32) float32   { return rSqrt(rDot2(a, a)) }
func rMix(a, b, t float32) float32 { return a + (b-a)*t }
func rMix3(a, b [3]float32, t float32) [3]float32 {
	return [3]float32{rMix(a[0], b[0], t), rMix(a[1], b[1], t), rMix(a[2], b[2], t)}
}
func rScale3(a [3]float32, s float32) [3]float32 { return [3]float32{a[0] * s, a[1] * s, a[2] * s} }
func rAbs(x float32) float32                     { return float32(math.Abs(float64(x))) }
func rSqrt(x float32) float32                    { return float32(math.Sqrt(float64(x))) }
func rSin(x float32) float32                     { return float32(math.Sin(float64(x))) }
func rCos(x float32) float32                     { return float32(math.Cos(float64(x))) }
func rAtan2(y, x float32) float32                { return float32(math.Atan2(float64(y), float64(x))) }
func rMin(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
func rMax(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
func rClamp(x, lo, hi float32) float32 { return rMin(rMax(x, lo), hi) }
func rStep(e, x float32) float32 {
	if x < e {
		return 0
	}
	return 1
}
func rFract(x float32) float32 { return x - rFloor(x) }
func rFloor(x float32) float32 { return float32(math.Floor(float64(x))) }
func rHash(p [2]float32) float32 {
	return rFract(rSin(p[0]*41.3+p[1]*289.1) * 43758.5)
}

// rSmooth is GLSL smoothstep: t = clamp((x-e0)/(e1-e0)); t*t*(3-2t).
// Reversed edges (e0>e1) work through the same formula, as in Metal/Kage.
func rSmooth(e0, e1, x float32) float32 {
	t := rClamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}
