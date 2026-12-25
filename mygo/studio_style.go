package main

import (
	"encoding/json"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func animalLabels() []string {
	out := make([]string, len(AllAnimals))
	for i, a := range AllAnimals {
		out[i] = a.Label()
	}
	return out
}

func animalFromLabel(l string) Animal {
	for _, a := range AllAnimals {
		if a.Label() == l {
			return a
		}
	}
	return AnimalCat
}

func patternLabels() []string {
	out := make([]string, len(AllPatterns))
	for i, p := range AllPatterns {
		out[i] = p.Label()
	}
	return out
}

func patternFromLabel(l string) Pattern {
	for _, p := range AllPatterns {
		if p.Label() == l {
			return p
		}
	}
	return PatternSolid
}

func accessoryLabels() []string {
	out := make([]string, len(AllAccessories))
	for i, a := range AllAccessories {
		out[i] = a.Label()
	}
	return out
}

func accessoryFromLabel(l string) Accessory {
	for _, a := range AllAccessories {
		if a.Label() == l {
			return a
		}
	}
	return AccessoryNone
}

// registerWatches wires every editor signal to the model. Widgets mutate
// their signals; each Watch applies the change unless the model already
// holds the value (initial mount, or SyncFromModel echo), so there is no
// feedback loop.
func (st *Studio) registerWatches() {
	m := st.model

	ui.Watch(st.enabled.Get, func(v bool, _ bool) {
		if v != m.Enabled() {
			m.SetEnabled(v)
		}
	})

	ui.Watch(st.nameSig.Get, func(v string, _ string) {
		if v == m.Current().Name {
			return
		}
		m.Edit(func(st *Style) { st.Name = v })
		st.SyncFromModel()
	})

	ui.Watch(st.wordSig.Get, func(v string, _ string) {
		runes := []rune(v)
		if len(runes) > 10 {
			runes = runes[:10]
		}
		w := string(runes)
		if w == m.Current().Word {
			return
		}
		m.Edit(func(st *Style) { st.Word = w })
		st.SyncFromModel()
	})

	ui.Watch(st.emojiSig.Get, func(v string, _ string) {
		if st.emojiGuard {
			st.emojiGuard = false
			return
		}
		cur := m.Current()
		last := ""
		for _, r := range v {
			last = string(r)
		}
		if last == cur.Emoji && cur.ImageFile == nil {
			return
		}
		m.Edit(func(st *Style) {
			st.Emoji = last
			st.ImageFile = nil
		})
		st.SyncFromModel()
	})

	ui.Watch(st.animalSig.Get, func(v string, _ string) {
		a := animalFromLabel(v)
		if a == m.Current().Animal {
			return
		}
		m.Edit(func(st *Style) {
			old := st.Animal
			if st.Word == old.Word() {
				st.Word = a.Word()
			}
			st.Animal = a
			if a == AnimalFox {
				st.Fluff = 2.4
			} else if old == AnimalFox {
				st.Fluff = 1
			}
		})
		st.SyncFromModel()
	})

	ui.Watch(st.patternSig.Get, func(v string, _ string) {
		p := patternFromLabel(v)
		if p == m.Current().Pattern {
			return
		}
		m.Edit(func(st *Style) { st.Pattern = p })
		st.SyncFromModel()
	})

	ui.Watch(st.accessorySig.Get, func(v string, _ string) {
		a := accessoryFromLabel(v)
		if a == m.Current().Accessory {
			return
		}
		m.Edit(func(st *Style) { st.Accessory = a })
		st.SyncFromModel()
	})

	watchColor := func(sig *ui.Signal[s.Color], get func(Style) string, set func(*Style, string)) {
		ui.Watch(sig.Get, func(c s.Color, _ s.Color) {
			hex := colorHex(c)
			if hex == get(m.Current()) {
				return
			}
			m.Edit(func(st *Style) { set(st, hex) })
			st.SyncFromModel()
		})
	}
	watchColor(st.furSig, func(st Style) string { return st.Fur }, func(st *Style, h string) { st.Fur = h })
	watchColor(st.fur2Sig, func(st Style) string { return st.Fur2 }, func(st *Style, h string) { st.Fur2 = h })
	watchColor(st.eyeSig, func(st Style) string { return st.Eye }, func(st *Style, h string) { st.Eye = h })
	watchColor(st.pupilSig, func(st Style) string { return st.Pupil }, func(st *Style, h string) { st.Pupil = h })
	watchColor(st.innerSig, func(st Style) string { return st.Inner }, func(st *Style, h string) { st.Inner = h })
	watchColor(st.outlineSig, func(st Style) string { return st.Outline }, func(st *Style, h string) { st.Outline = h })
	watchColor(st.accentSig, func(st Style) string { return st.Accent }, func(st *Style, h string) { st.Accent = h })
	watchColor(st.accColorSig, func(st Style) string { return st.AccessoryColor }, func(st *Style, h string) { st.AccessoryColor = h })

	watchFloat := func(sig *ui.Signal[float64], get func(Style) float32, set func(*Style, float32)) {
		ui.Watch(sig.Get, func(v float64, _ float64) {
			if float32(v) == get(m.Current()) {
				return
			}
			m.Edit(func(st *Style) { set(st, float32(v)) })
			st.SyncFromModel()
		})
	}
	watchFloat(st.pupilSizeSig, func(st Style) float32 { return st.PupilSize }, func(st *Style, v float32) { st.PupilSize = v })
	watchFloat(st.eyeSizeSig, func(st Style) float32 { return st.EyeSize }, func(st *Style, v float32) { st.EyeSize = v })
	watchFloat(st.outlineWidthSig, func(st Style) float32 { return st.OutlineWidth }, func(st *Style, v float32) { st.OutlineWidth = v })
	watchFloat(st.chubSig, func(st Style) float32 { return st.Chub }, func(st *Style, v float32) { st.Chub = v })
	watchFloat(st.headSig, func(st Style) float32 { return st.Head }, func(st *Style, v float32) { st.Head = v })
	watchFloat(st.earsSig, func(st Style) float32 { return st.Ears }, func(st *Style, v float32) { st.Ears = v })
	watchFloat(st.tailSig, func(st Style) float32 { return st.Tail }, func(st *Style, v float32) { st.Tail = v })
	watchFloat(st.fluffSig, func(st Style) float32 { return st.Fluff }, func(st *Style, v float32) { st.Fluff = v })

	ui.Watch(st.noseSig.Get, func(v bool, _ bool) {
		if v == m.Current().Nose {
			return
		}
		m.Edit(func(st *Style) { st.Nose = v })
		st.SyncFromModel()
	})

	watchBool := func(sig *ui.Signal[bool], get func() bool, set func(bool)) {
		ui.Watch(sig.Get, func(v bool, _ bool) {
			if v != get() {
				set(v)
			}
		})
	}
	watchBool(st.hidePointerSig, m.HidePointer, m.SetHidePointer)
	watchBool(st.showDotSig, m.ShowDot, m.SetShowDot)
	watchBool(st.hideTypingSig, m.HideTyping, m.SetHideTyping)
	watchBool(st.napsSig, m.Naps, m.SetNaps)

	watchFloatSig := func(sig *ui.Signal[float64], get func() float64, set func(float64)) {
		ui.Watch(sig.Get, func(v float64, _ float64) {
			if v != get() {
				set(v)
			}
		})
	}
	watchFloatSig(st.sizeSig, m.Size, m.SetSize)
	watchFloatSig(st.opacitySig, m.Opacity, m.SetOpacity)
	watchFloatSig(st.volumeSig, m.SoundVolume, m.SetSoundVolume)

	ui.Watch(st.soundsSig.Get, func(v bool, _ bool) {
		if v == m.Sounds() {
			return
		}
		m.SetSounds(v)
		if v {
			m.Sound(ActMeow)
		}
	})

	ui.Watch(st.loginSig.Get, func(v bool, _ bool) {
		if v == m.AtLogin() {
			return
		}
		m.SetAtLogin(v)
		setSig(st.loginSig, m.AtLogin())
		setSig(st.loginErrSig, m.LoginError())
	})
}

func (st *Studio) colorRow(label string, sig *ui.Signal[s.Color]) {
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text(label)
		ui.Spacer()
		ui.ColorWell(sig).Label(label + " picker")
	})
}

func (st *Studio) sliderRow(label string, sig *ui.Signal[float64], lo, hi, labelW float64) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.Width(float32(labelW)))
		ui.Slider(sig, lo, hi).Label(label + " slider").Style(s.Grow(1))
	})
}

func (st *Studio) sectionTitle(t string) {
	ui.Text(t).Style(s.FontSize(12), s.FontWeight(s.Bold), s.PaddingTop(8))
}

func (st *Studio) styleEditor() {
	ui.Column().Style(s.Gap(9)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("Name")
			ui.TextInput(st.nameSig).Label("Name field").Style(s.Grow(1))
		})
		ui.Show(func() bool { return st.isBuiltin.Get() }, func() {
			ui.Text("Change anything to start your own copy.").Style(
				s.FontSize(11), s.TextColor(colMuted))
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Character").Style(s.FontSize(12), s.TextColor(colMuted))
			ui.Select(st.animalSig, animalLabels()).Label("Character picker")
		})

		ui.Show(func() bool { return st.isPic.Get() }, func() {
			st.pictureSection()
		}, func() {
			st.sectionTitle("Coat")
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("Pattern").Style(s.FontSize(12), s.TextColor(colMuted))
				ui.Select(st.patternSig, patternLabels()).Label("Pattern picker")
			})
			st.colorRow("Main colour", st.furSig)
			ui.Show(func() bool { return st.showSecond.Get() }, func() {
				st.colorRow("Second colour", st.fur2Sig)
			})
			st.colorRow("Inside of ears", st.innerSig)

			st.sectionTitle("Face")
			st.colorRow("Eyes", st.eyeSig)
			st.colorRow("Pupils", st.pupilSig)
			st.sliderRow("Eye size", st.eyeSizeSig, 0.6, 1.4, 84)
			st.sliderRow("Pupil size", st.pupilSizeSig, 0.3, 0.95, 84)
			ui.Show(func() bool { return st.showNose.Get() }, func() {
				ui.Checkbox(st.noseSig, "Nose")
			})

			st.sectionTitle("Shape")
			st.sliderRow("Body", st.chubSig, 0.8, 1.35, 84)
			st.sliderRow("Head", st.headSig, 0.8, 1.25, 84)
			st.sliderRow("Ears", st.earsSig, 0.5, 1.5, 84)
			st.sliderRow("Tail", st.tailSig, 0.4, 1.3, 84)
			ui.Show(func() bool { return st.showTailFluff.Get() }, func() {
				st.sliderRow("Tail fluff", st.fluffSig, 0.8, 3, 84)
			})

			st.sectionTitle("Extras")
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("Wearing").Style(s.FontSize(12), s.TextColor(colMuted))
				ui.Select(st.accessorySig, accessoryLabels()).Label("Wearing picker")
			})
			ui.Show(func() bool { return st.showAccColor.Get() }, func() {
				st.colorRow("Its colour", st.accColorSig)
			})
		})

		st.sectionTitle("Sticker")
		st.colorRow("Edge colour", st.outlineSig)
		st.sliderRow("Edge width", st.outlineWidthSig, 0, 2, 84)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("Says")
			ui.TextInput(st.wordSig).MaxLength(10).Label("Says field").Style(s.Grow(1))
		})
		st.colorRow("Hearts and stars", st.accentSig)
	})
}

func (st *Studio) pictureSection() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("Emoji")
		ui.TextInput(st.emojiSig).Placeholder("🐸").Label("Emoji field").Style(s.Width(60))
		ui.Spacer()
	})
	ui.Button("Use my own picture…").OnClick(func() { st.choosePicture() })
	ui.Show(func() bool { return st.picErrSig.Get() != "" }, func() {
		ui.Text(func() string { return st.picErrSig.Get() }).Style(
			s.FontSize(11), s.TextColor(colDangerTxt))
	})
}

func (st *Studio) choosePicture() {
	win := st.win
	ctx := st.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win,
			Filters: []mygo.FileFilter{{
				Name:       "Images",
				Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "tiff"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		path := paths[0]
		post := func(fn func()) {
			if ctx != nil {
				ctx.Post(fn)
			} else if win != nil {
				win.Update(fn)
			}
		}
		post(func() {
			if err := st.model.ChoosePicture(path); err != nil {
				setSig(st.picErrSig, err.Error())
			} else {
				setSig(st.picErrSig, "")
			}
			st.SyncFromModel()
		})
	}()
}

const reactsHelp = "Click: taps with a paw\n" +
	"Drag: pulls with both paws\n" +
	"Scroll: rolls up\n" +
	"Volume keys: talks\n" +
	"Gentle shake: purrs\n" +
	"Hard shake: gets dizzy\n" +
	"An app opening: waits with you\n" +
	"Left alone: sits, then sleeps"

func (st *Studio) cursorSettings() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		st.sliderRow("Size", st.sizeSig, 36, 150, 60)
		st.sliderRow("Opacity", st.opacitySig, 0.3, 1, 60)
		ui.Divider()
		ui.Switch(st.hidePointerSig, "Hide the normal arrow")
		ui.Switch(st.showDotSig, "Show a dot where you click").
			Disabled(func() bool { return !st.hidePointerSig.Get() })
		ui.Switch(st.hideTypingSig, "Step aside while I type")
		ui.Switch(st.napsSig, "Nap when I'm away")
		ui.Divider()
		ui.Switch(st.soundsSig, "Sound effects")
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("Volume").Style(s.Width(60))
			ui.Slider(st.volumeSig, 0.05, 1).Label("Volume slider").
				Style(s.Grow(1)).
				Disabled(func() bool { return !st.soundsSig.Get() })
		})
		ui.Divider()
		ui.Switch(st.loginSig, "Open when I log in")
		ui.Show(func() bool { return st.loginErrSig.Get() != "" }, func() {
			ui.Text(func() string { return st.loginErrSig.Get() }).Style(
				s.FontSize(11), s.TextColor(colDangerTxt))
		})
		ui.Divider()
		ui.Text("What it reacts to").Style(s.FontSize(12), s.FontWeight(s.Bold))
		ui.Text(reactsHelp).Style(s.FontSize(12), s.TextColor(colMuted))
		ui.Text("Control-Option-Command-C (Ctrl-Alt-C on Windows) turns the cat on or off from anywhere.").
			Style(s.FontSize(12), s.TextColor(colMuted))
	})
}

// --- thumbnails and header icon (async, main-thread cache) ---

func studioThumbKey(st Style) string {
	b, _ := json.Marshal(st)
	return string(b)
}

func (st *Studio) thumbBitmap(sty Style) *ui.Bitmap {
	if len(st.thumbs) > 150 {
		st.thumbs = map[string]*ui.Bitmap{}
		st.thumbKey = map[string]string{}
		st.thumbGen = map[string]uint64{}
		st.thumbCancel = map[string]func(){}
	}
	bmp := st.thumbs[sty.ID]
	if bmp == nil {
		bmp = ui.NewBitmap(transparentImage(198, 198))
		st.thumbs[sty.ID] = bmp
	}
	key := studioThumbKey(sty)
	if st.thumbKey[sty.ID] != key {
		st.scheduleThumb(sty.ID, key, sty, bmp)
	}
	return bmp
}

func (st *Studio) scheduleThumb(id, key string, sty Style, bmp *ui.Bitmap) {
	if st.ctx == nil {
		return
	}
	st.thumbKey[id] = key
	st.thumbGen[id]++
	gen := st.thumbGen[id]
	if cancel := st.thumbCancel[id]; cancel != nil {
		cancel()
	}
	ctx := st.ctx
	st.thumbCancel[id] = ctx.After(120*time.Millisecond, func() {
		go func() {
			img := StillThumb(sty)
			ctx.Post(func() {
				if st.thumbGen[id] == gen {
					bmp.Update(img)
				}
			})
		}()
	})
}

func (st *Studio) ensureHead(sty Style) {
	key := studioThumbKey(sty)
	if key == st.headKey && !st.headPending {
		return
	}
	if st.ctx == nil {
		st.headKey = key
		st.headPending = true
		return
	}
	st.headKey = key
	st.headPending = false
	st.headGen++
	gen := st.headGen
	bmp := st.headBmp
	ctx := st.ctx
	go func() {
		img := StillHead(sty, 64)
		ctx.Post(func() {
			if st.headGen == gen {
				bmp.Update(img)
			}
		})
	}()
}
