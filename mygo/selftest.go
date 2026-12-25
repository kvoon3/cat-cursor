package main

import (
	"encoding/json"
	"fmt"
	"math"
	mrand "math/rand/v2"
	"os"

	"github.com/egoist/mygo"
)

// RunLogicTest ports SelfTest.logic: every follower reaction checked with
// a scripted mouse, printing PASS/FAIL lines. Returns overall success.
func RunLogicTest() bool {
	ok := true
	check := func(name string, cond bool, note ...any) {
		status := "PASS"
		if !cond {
			status = "FAIL"
			ok = false
		}
		if len(note) > 0 {
			fmt.Printf("%s %s %v\n", status, name, note[0])
		} else {
			fmt.Printf("%s %s\n", status, name)
		}
	}
	run := func(secs float64, f *Follower, g func(t float64, i int) MouseSample) map[Act]bool {
		s := map[Act]bool{}
		for i := 0; i < int(secs*60); i++ {
			f.Step(1.0/60, g(float64(i)/60, i))
			s[f.Anim.Act()] = true
		}
		return s
	}
	at := func(x, y float32) MouseSample { return MouseSample{P: V2{x, y}} }
	fresh := func() *Follower {
		f := NewFollower()
		f.Size = 0.72
		f.Jump(V2{500, 500})
		run(1.5, f, func(t float64, i int) MouseSample { return at(500, 500) })
		return f
	}

	f := fresh()
	check("settles to idle", f.Anim.Act() == ActIdle, f.Anim.Act())
	paw := ProjectGround(cos32(f.Anim.Heading)*33, sin32(f.Anim.Heading)*33)
	check("paws rest on the pointer",
		math.Hypot(float64(f.Pos.X)+float64(paw.X)*0.72-500, float64(f.Pos.Y)+float64(paw.Y)*0.72-501) < 2)
	for _, d := range []struct {
		name string
		x, y float32
	}{
		{"right", 900, 500}, {"left", 100, 500}, {"up", 500, 900}, {"down", 500, 100},
	} {
		f = fresh()
		s := run(0.6, f, func(t float64, i int) MouseSample { return at(d.x, d.y) })
		check("runs "+d.name, s[ActRun])
		check("catches up "+d.name, math.Hypot(float64(f.Pos.X)-float64(d.x), float64(f.Pos.Y)-float64(d.y)) < 45, "gap "+fmt.Sprint(int(f.Gap)))
	}
	f = fresh()
	check("slow move walks", run(1, f, func(t float64, i int) MouseSample {
		return at(float32(500+90*t), 500)
	})[ActWalk])
	click := func(name string, set func(m *MouseSample, i int), want Act) {
		f = fresh()
		s := run(0.1, f, func(t float64, i int) MouseSample {
			m := at(500, 500)
			set(&m, i)
			return m
		})
		check(name, s[want])
	}
	click("left click", func(m *MouseSample, i int) {
		if i == 2 {
			m.LeftClicks = 1
		}
	}, ActLeftPaw)
	click("right click", func(m *MouseSample, i int) {
		if i == 2 {
			m.RightClicks = 1
		}
	}, ActRightPaw)
	click("middle click", func(m *MouseSample, i int) {
		if i == 2 {
			m.OtherClicks = 1
		}
	}, ActBothPaws)
	f = fresh()
	check("drag", run(0.5, f, func(t float64, i int) MouseSample {
		m := at(float32(500+100*t), 500)
		m.Left = true
		if i == 0 {
			m.LeftClicks = 1
		}
		return m
	})[ActDrag])
	run(1, f, func(t float64, i int) MouseSample { return at(550, 500) })
	check("drag ends", f.Anim.Act() == ActIdle, f.Anim.Act())
	f = fresh()
	check("scroll rolls", run(0.4, f, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Scroll = 4
		return m
	})[ActRoll])
	run(1, f, func(t float64, i int) MouseSample { return at(500, 500) })
	check("roll ends", f.Anim.Act() == ActIdle, f.Anim.Act())
	f = fresh()
	check("volume talks", run(0.1, f, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 1 {
			v := float32(0.5)
			m.Volume = &v
		}
		return m
	})[ActMeow])
	f = fresh()
	check("busy waits", run(0.2, f, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Busy = true
		return m
	})[ActLoading])
	f = fresh()
	s := run(1.6, f, func(t float64, i int) MouseSample {
		return at(float32(500+35*math.Sin(t*2*math.Pi*3)), 500)
	})
	check("gentle shake purrs", s[ActPurr] && !s[ActFall])
	f = fresh()
	s = run(1.6, f, func(t float64, i int) MouseSample {
		return at(float32(500+150*math.Sin(t*2*math.Pi*4)), 500)
	})
	check("hard shake falls", s[ActFall] && !s[ActPurr])
	f = fresh()
	s = run(60, f, func(t float64, i int) MouseSample { return at(500, 500) })
	check("sits, then sleeps", s[ActSit] && f.Anim.Act() == ActSleep, f.Anim.Act())
	check("wakes", run(0.3, f, func(t float64, i int) MouseSample { return at(530, 500) })[ActWake])
	f = fresh()
	f.AllowSleep = false
	check("no nap when off", !run(60, f, func(t float64, i int) MouseSample { return at(500, 500) })[ActSleep])

	cues := func(secs float64, g func(t float64, i int) MouseSample) []Act {
		f := fresh()
		var l []Act
		for i := 0; i < int(secs*60); i++ {
			f.Step(1.0/60, g(float64(i)/60, i))
			if f.Cue != nil {
				l = append(l, *f.Cue)
			}
		}
		return l
	}
	eq := func(a, b []Act) bool {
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
	check("one sound per click", eq(cues(1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 2 {
			m.LeftClicks = 1
		}
		return m
	}), []Act{ActLeftPaw}))
	check("one sound per scroll", eq(cues(1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		m.Scroll = 4
		return m
	}), []Act{ActRoll}))
	check("one sound per volume change", eq(cues(1, func(t float64, i int) MouseSample {
		m := at(500, 500)
		if i == 1 {
			v := float32(0.5)
			m.Volume = &v
		}
		return m
	}), []Act{ActMeow}))
	check("hard shake sounds once", eq(cues(1.6, func(t float64, i int) MouseSample {
		return at(float32(500+150*math.Sin(t*2*math.Pi*4)), 500)
	}), []Act{ActFall}))
	check("moving and resting are silent", len(cues(60, func(t float64, i int) MouseSample {
		return at(float32(500+math.Min(400, 300*t)), 500)
	})) == 0)

	broken := NewSounds().Broken()
	check("every sound file plays", len(broken) == 0, fmt.Sprint(broken))

	styleOK := true
	for i := 0; i < 200; i++ {
		r := RandomStyle(mrand.New(mrand.NewPCG(uint64(i)+1, 0x9E3779B97F4A7C15)))
		data, err := json.Marshal(r)
		if err != nil {
			styleOK = false
			break
		}
		var back Style
		if err := json.Unmarshal(data, &back); err != nil || !back.Equal(r) {
			styleOK = false
			break
		}
	}
	check("200x style JSON round-trip", styleOK)

	f = fresh()
	run(0.6, f, func(t float64, i int) MouseSample { return at(900, 500) })
	run(1.5, f, func(t float64, i int) MouseSample { return at(900, 500) })
	check("turns back to face you", math.Abs(float64(wrapAngle(f.Anim.Heading+0.8))) < 0.1, f.Anim.Heading)

	if os.Getenv("CATCURSOR_DIR") != "" {
		q := NewModel()
		wasSounds, wasVol := q.Sounds(), q.SoundVolume()
		q.SetSounds(false)
		q.SetSoundVolume(0.3)
		r := NewModel()
		check("sound settings are remembered", !r.Sounds() && r.SoundVolume() == 0.3)
		q.SetSounds(wasSounds)
		q.SetSoundVolume(wasVol)

		a := NewModel()
		a.SetSelected("marmalade")
		a.Edit(func(s *Style) { s.Fur = "3366FF" })
		a.Edit(func(s *Style) { s.Name = "Blue" })
		check("editing a built-in makes one copy",
			len(a.Custom()) == 1 && a.Current().Name == "Blue" && Builtins[1].Fur == "F08C2E",
			fmt.Sprint(len(a.Custom()), a.Current().Name))
		_ = a.Save()
		b := NewModel()
		same := len(b.Custom()) == len(a.Custom())
		if same {
			for i := range a.Custom() {
				if !a.Custom()[i].Equal(b.Custom()[i]) {
					same = false
				}
			}
		}
		check("custom style survives a restart", same && a.Current().Equal(b.Current()))
		b.Remove(b.Current())
		check("delete falls back to Midnight", len(b.Custom()) == 0 && b.Current().ID == "midnight")
	}
	return ok
}

// selfTestSampleAt is the scripted pointer for the on-screen self-test
// (SelfTest.run), pure so tests can sample known times.
func selfTestSampleAt(cx, cy float32, t float64) (MouseSample, bool) {
	m := MouseSample{P: V2{cx, cy}}
	switch {
	case t < 1.5:
		m.P = V2{cx + float32(300*math.Cos(3*t)), cy + float32(160*math.Sin(3*t))}
	case t < 3:
		if math.Abs(t-2.2) < 0.009 {
			m.LeftClicks = 1
		}
	case t < 4:
		m.Scroll = 5
	case t < 5.5:
		if math.Abs(t-4.4) < 0.009 {
			v := float32(0.8)
			m.Volume = &v
		}
	case t < 7:
		m.P = V2{cx + float32(160*math.Sin(25*t)), cy}
	case t < 10:
		// rest at centre
	default:
		return MouseSample{}, false
	}
	return m, true
}

// SelfTestScript returns the scripted-pointer function centred on the
// primary display's work area. Call on the main thread once app-ready.
func SelfTestScript() func(t float64) (MouseSample, bool) {
	wa := mygo.Screen.PrimaryDisplay().WorkArea
	cx := float32(wa.X + wa.Width/2)
	cy := float32(wa.Y + wa.Height/2)
	return func(t float64) (MouseSample, bool) { return selfTestSampleAt(cx, cy, t) }
}
