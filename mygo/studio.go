package main

import (
	"fmt"
	"image"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	colGold      = s.Hex("#E5B437")
	colGold45    = s.Hex("#E5B43773")
	colPage      = s.Hex("#E8E8E8")
	colCard      = s.Hex("#F5F5F3")
	colBlack     = s.Hex("#000000")
	colMuted     = s.Hex("#707070")
	colDangerTxt = s.Hex("#D92D20")
)

type StudioOptions struct{ InitialTab int } // 0 = Style, 1 = Cursor (--cursortab)

type Studio struct {
	model *Model
	win   *mygo.Window
	ctx   *ui.Context

	enabled    *ui.Signal[bool]
	tab        *ui.Signal[int]
	actSig     *ui.Signal[Act]
	bones      *ui.Signal[bool]
	selectedID *ui.Signal[string]
	stylesSig  *ui.Signal[[]Style]
	asking     *ui.Signal[bool]

	isBuiltin     *ui.Signal[bool]
	isPic         *ui.Signal[bool]
	showSecond    *ui.Signal[bool]
	showNose      *ui.Signal[bool]
	showTailFluff *ui.Signal[bool]
	showAccColor  *ui.Signal[bool]

	nameSig      *ui.Signal[string]
	animalSig    *ui.Signal[string]
	patternSig   *ui.Signal[string]
	wordSig      *ui.Signal[string]
	emojiSig     *ui.Signal[string]
	accessorySig *ui.Signal[string]

	furSig      *ui.Signal[s.Color]
	fur2Sig     *ui.Signal[s.Color]
	eyeSig      *ui.Signal[s.Color]
	pupilSig    *ui.Signal[s.Color]
	innerSig    *ui.Signal[s.Color]
	outlineSig  *ui.Signal[s.Color]
	accentSig   *ui.Signal[s.Color]
	accColorSig *ui.Signal[s.Color]

	pupilSizeSig    *ui.Signal[float64]
	eyeSizeSig      *ui.Signal[float64]
	outlineWidthSig *ui.Signal[float64]
	chubSig         *ui.Signal[float64]
	headSig         *ui.Signal[float64]
	earsSig         *ui.Signal[float64]
	tailSig         *ui.Signal[float64]
	fluffSig        *ui.Signal[float64]
	noseSig         *ui.Signal[bool]

	sizeSig        *ui.Signal[float64]
	opacitySig     *ui.Signal[float64]
	volumeSig      *ui.Signal[float64]
	hidePointerSig *ui.Signal[bool]
	showDotSig     *ui.Signal[bool]
	hideTypingSig  *ui.Signal[bool]
	napsSig        *ui.Signal[bool]
	soundsSig      *ui.Signal[bool]
	loginSig       *ui.Signal[bool]
	loginErrSig    *ui.Signal[string]
	picErrSig      *ui.Signal[string]

	anim     *Animator
	stageEl  ui.Element
	dragging bool
	lastX    float32

	thumbs      map[string]*ui.Bitmap
	thumbKey    map[string]string
	thumbGen    map[string]uint64
	thumbCancel map[string]func()
	headBmp     *ui.Bitmap
	headKey     string
	headGen     uint64
	headPending bool

	emojiGuard bool
	viewed     bool
	themed     bool
}

func NewStudio(m *Model, o StudioOptions) *Studio {
	st := &Studio{
		model:       m,
		thumbs:      map[string]*ui.Bitmap{},
		thumbKey:    map[string]string{},
		thumbGen:    map[string]uint64{},
		thumbCancel: map[string]func(){},
		anim:        NewAnimator(),
		emojiGuard:  true,
	}
	st.anim.Play(ActIdle, true)
	cur := m.Current()
	tab := o.InitialTab
	if tab != 0 && tab != 1 {
		tab = 0
	}
	st.enabled = ui.NewSignal(m.Enabled())
	st.tab = ui.NewSignal(tab)
	st.actSig = ui.NewSignal(ActIdle)
	st.bones = ui.NewSignal(false)
	st.selectedID = ui.NewSignal(m.Selected())
	st.stylesSig = ui.NewSignalFunc(galleryStyles(m), nil)
	st.asking = ui.NewSignal(false)

	st.isBuiltin = ui.NewSignal(cur.IsBuiltin())
	st.isPic = ui.NewSignal(cur.Animal == AnimalPicture)
	st.showSecond = ui.NewSignal(cur.Pattern != PatternSolid || cur.Animal == AnimalBear)
	st.showNose = ui.NewSignal(cur.Animal == AnimalCat || cur.Animal == AnimalBunny || cur.Animal == AnimalBear)
	st.showTailFluff = ui.NewSignal(cur.Animal != AnimalBunny && cur.Animal != AnimalBear)
	st.showAccColor = ui.NewSignal(cur.Accessory != AccessoryNone)

	st.nameSig = ui.NewSignal(cur.Name)
	st.animalSig = ui.NewSignal(cur.Animal.Label())
	st.patternSig = ui.NewSignal(cur.Pattern.Label())
	st.wordSig = ui.NewSignal(cur.Word)
	st.emojiSig = ui.NewSignal(cur.Emoji)
	st.accessorySig = ui.NewSignal(cur.Accessory.Label())

	st.furSig = ui.NewSignal(hexColor(cur.Fur))
	st.fur2Sig = ui.NewSignal(hexColor(cur.Fur2))
	st.eyeSig = ui.NewSignal(hexColor(cur.Eye))
	st.pupilSig = ui.NewSignal(hexColor(cur.Pupil))
	st.innerSig = ui.NewSignal(hexColor(cur.Inner))
	st.outlineSig = ui.NewSignal(hexColor(cur.Outline))
	st.accentSig = ui.NewSignal(hexColor(cur.Accent))
	st.accColorSig = ui.NewSignal(hexColor(cur.AccessoryColor))

	st.pupilSizeSig = ui.NewSignal(float64(cur.PupilSize))
	st.eyeSizeSig = ui.NewSignal(float64(cur.EyeSize))
	st.outlineWidthSig = ui.NewSignal(float64(cur.OutlineWidth))
	st.chubSig = ui.NewSignal(float64(cur.Chub))
	st.headSig = ui.NewSignal(float64(cur.Head))
	st.earsSig = ui.NewSignal(float64(cur.Ears))
	st.tailSig = ui.NewSignal(float64(cur.Tail))
	st.fluffSig = ui.NewSignal(float64(cur.Fluff))
	st.noseSig = ui.NewSignal(cur.Nose)

	st.sizeSig = ui.NewSignal(m.Size())
	st.opacitySig = ui.NewSignal(m.Opacity())
	st.volumeSig = ui.NewSignal(m.SoundVolume())
	st.hidePointerSig = ui.NewSignal(m.HidePointer())
	st.showDotSig = ui.NewSignal(m.ShowDot())
	st.hideTypingSig = ui.NewSignal(m.HideTyping())
	st.napsSig = ui.NewSignal(m.Naps())
	st.soundsSig = ui.NewSignal(m.Sounds())
	st.loginSig = ui.NewSignal(m.AtLogin())
	st.loginErrSig = ui.NewSignal(m.LoginError())
	st.picErrSig = ui.NewSignal("")

	st.headBmp = ui.NewBitmap(transparentImage(64, 64))
	return st
}

func (st *Studio) SetWindow(w *mygo.Window) { st.win = w }

func (st *Studio) SetIcon(png []byte) {
	if st.win != nil {
		_ = st.win.SetIcon(png)
	}
}

// StageAct is the act the preview is playing (for tests).
func (st *Studio) StageAct() Act { return st.actSig.Peek() }

// Heading is the preview animator's heading (for tests).
func (st *Studio) Heading() float32 { return st.anim.Heading }

func colorHex(c s.Color) string { return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B) }

func transparentImage(w, h int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, w, h)) }

// galleryStyles is Swift's gallery order: newest customs first, then builtins.
func galleryStyles(m *Model) []Style {
	custom := m.Custom()
	out := make([]Style, 0, len(custom)+len(Builtins))
	for i := len(custom) - 1; i >= 0; i-- {
		out = append(out, custom[i])
	}
	return append(out, Builtins...)
}

func sameStyles(a, b []Style) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func setSig[T comparable](sig *ui.Signal[T], v T) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}

// SyncFromModel pulls model state into the signals. Main thread only; safe
// before the window exists. Only changed values are Set.
func (st *Studio) SyncFromModel() {
	if st == nil || st.model == nil || st.enabled == nil {
		return
	}
	m := st.model
	cur := m.Current()

	setSig(st.enabled, m.Enabled())
	setSig(st.selectedID, m.Selected())
	if list := galleryStyles(m); !sameStyles(st.stylesSig.Peek(), list) {
		st.stylesSig.Set(list)
	}
	setSig(st.isBuiltin, cur.IsBuiltin())
	setSig(st.isPic, cur.Animal == AnimalPicture)
	setSig(st.showSecond, cur.Pattern != PatternSolid || cur.Animal == AnimalBear)
	setSig(st.showNose, cur.Animal == AnimalCat || cur.Animal == AnimalBunny || cur.Animal == AnimalBear)
	setSig(st.showTailFluff, cur.Animal != AnimalBunny && cur.Animal != AnimalBear)
	setSig(st.showAccColor, cur.Accessory != AccessoryNone)

	setSig(st.nameSig, cur.Name)
	setSig(st.animalSig, cur.Animal.Label())
	setSig(st.patternSig, cur.Pattern.Label())
	setSig(st.wordSig, cur.Word)
	if st.emojiSig.Peek() != cur.Emoji {
		st.emojiSig.Set(cur.Emoji)
		st.emojiGuard = true
	}
	setSig(st.accessorySig, cur.Accessory.Label())

	setSig(st.furSig, hexColor(cur.Fur))
	setSig(st.fur2Sig, hexColor(cur.Fur2))
	setSig(st.eyeSig, hexColor(cur.Eye))
	setSig(st.pupilSig, hexColor(cur.Pupil))
	setSig(st.innerSig, hexColor(cur.Inner))
	setSig(st.outlineSig, hexColor(cur.Outline))
	setSig(st.accentSig, hexColor(cur.Accent))
	setSig(st.accColorSig, hexColor(cur.AccessoryColor))

	setSig(st.pupilSizeSig, float64(cur.PupilSize))
	setSig(st.eyeSizeSig, float64(cur.EyeSize))
	setSig(st.outlineWidthSig, float64(cur.OutlineWidth))
	setSig(st.chubSig, float64(cur.Chub))
	setSig(st.headSig, float64(cur.Head))
	setSig(st.earsSig, float64(cur.Ears))
	setSig(st.tailSig, float64(cur.Tail))
	setSig(st.fluffSig, float64(cur.Fluff))
	setSig(st.noseSig, cur.Nose)

	setSig(st.sizeSig, m.Size())
	setSig(st.opacitySig, m.Opacity())
	setSig(st.volumeSig, m.SoundVolume())
	setSig(st.hidePointerSig, m.HidePointer())
	setSig(st.showDotSig, m.ShowDot())
	setSig(st.hideTypingSig, m.HideTyping())
	setSig(st.napsSig, m.Naps())
	setSig(st.soundsSig, m.Sounds())
	setSig(st.loginSig, m.AtLogin())
	setSig(st.loginErrSig, m.LoginError())

	st.ensureHead(cur)
	for _, sty := range st.stylesSig.Peek() {
		st.thumbBitmap(sty)
	}
	if st.stageEl.Valid() {
		st.stageEl.Repaint()
	}
}

func pillBase() s.Attr {
	return s.Of(
		s.Height(28), s.Radius(999), s.PaddingX(12),
		s.Background(colCard), s.TextColor(colBlack),
		s.FontSize(12), s.FontWeight(s.Medium),
	)
}

func pillOn(cond func() bool) s.Attr {
	return s.When(cond, s.Background(colGold), s.FontWeight(s.Semibold))
}

func (st *Studio) View() {
	st.ctx = ui.Current()
	if !st.themed {
		// The Studio is light with a gold accent whatever the desktop's
		// appearance (SwiftUI's preferredColorScheme(.light) + tint(gold)).
		st.themed = true
		st.ctx.SetTheme(ui.LightTheme().WithAccent(colGold))
	}
	if !st.viewed {
		st.viewed = true
		st.registerWatches()
		st.registerFrameLoop()
	}
	st.SyncFromModel()

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(colPage), s.TextColor(colBlack),
	).Children(func() {
		// Header.
		ui.Row().Style(
			s.Width(s.Fill), s.Gap(10), s.Align(s.Center),
			s.PaddingTop(14), s.PaddingBottom(6), s.PaddingX(20),
		).Children(func() {
			ui.Image(st.headBmp).Style(s.Width(32), s.Height(32))
			ui.Text("Cat Cursor").Style(s.FontSize(17), s.FontWeight(s.Bold))
			ui.Spacer()
			ui.Text(func() string {
				if st.enabled.Get() {
					return "On"
				}
				return "Off"
			}).Style(s.FontSize(13), s.FontWeight(s.Semibold))
			ui.Switch(st.enabled, "Cat cursor")
		})

		// Body: stage column + tabbed panel.
		ui.Row().Style(
			s.Width(s.Fill), s.Grow(1), s.Gap(18),
			s.Align(s.Stretch), s.MinHeight(0), s.PaddingX(20),
		).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(12)).Children(func() {
				st.stageView()
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Spacer()
					ui.Text("Drag to turn").Style(s.FontSize(11), s.TextColor(colMuted))
					ui.Button("Show bones").Style(
						pillBase(), pillOn(func() bool { return st.bones.Get() }),
					).Disabled(func() bool { return st.isPic.Get() }).OnClick(func() {
						st.bones.Set(!st.bones.Peek())
					})
				})
				st.actPills()
			})

			ui.Column().Style(s.Width(300), s.Height(s.Fill), s.Gap(10)).Children(func() {
				ui.Segmented(st.tab, "Style", "Cursor").FillEqually()
				ui.Box().Style(s.Grow(1), s.Background(colCard), s.Radius(14)).Children(func() {
					ui.ScrollView().Label("editor scroll").Style(s.Grow(1)).Children(func() {
						ui.Column().Style(s.Padding(14), s.Gap(9)).Children(func() {
							ui.DynamicOn(st.tab.Get, func(p int) {
								if p == 0 {
									st.styleEditor()
								} else {
									st.cursorSettings()
								}
							})
						})
					})
				})
			})
		})

		// Gallery.
		ui.Column().Style(s.PaddingTop(12), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.PaddingX(20)).Children(func() {
				ui.Text("Styles").Style(s.FontSize(13), s.FontWeight(s.Bold))
				ui.Spacer()
				ui.Button("Surprise me").Style(pillBase()).OnClick(func() {
					st.model.Add(RandomStyle(nil))
					st.SyncFromModel()
				})
				ui.Button("Copy this style").Style(pillBase()).OnClick(func() {
					st.model.Duplicate()
					st.SyncFromModel()
				})
				ui.Show(func() bool { return !st.isBuiltin.Get() }, func() {
					ui.Button("Delete").Style(pillBase()).OnClick(func() {
						st.asking.Set(true)
					})
				})
			})
			ui.Row().Style(
				s.Wrap(false), s.Overflow(s.ScrollX), s.Gap(8),
				s.PaddingX(20), s.PaddingBottom(16),
			).Children(func() {
				ui.For(st.stylesSig, func(sty Style) string { return sty.ID }, func(sty Style) {
					ui.Box().Label(sty.Name).Style(
						s.Padding(6, 4), s.Gap(2), s.Radius(12), s.Background(colCard),
						s.When(func() bool { return st.selectedID.Get() == sty.ID }, s.Background(colGold45)),
					).OnClick(func() {
						st.model.SetSelected(sty.ID)
						st.SyncFromModel()
					}).Children(func() {
						ui.Image(st.thumbBitmap(sty)).Fit(ui.Cover).Style(s.Width(78), s.Height(72))
						ui.Text(sty.Name).Style(
							s.Width(78), s.FontSize(11),
							s.When(func() bool { return st.selectedID.Get() == sty.ID }, s.FontWeight(s.Bold)),
						)
					})
				})
			})
		})

		ui.AlertDialog(st.asking,
			func() string { return fmt.Sprintf("Delete “%s”?", st.nameSig.Get()) },
			"You can't get it back.",
			ui.AlertButton{Label: "Cancel"},
			ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() {
				st.model.Remove(st.model.Current())
				st.SyncFromModel()
			}},
		)
	})
}
