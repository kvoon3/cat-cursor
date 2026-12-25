package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// One tester for the whole flow: every frame paints the 436x400 stage on
// the CPU fallback, so steps are kept sequential in a single session.
func TestStudioUI(t *testing.T) {
	t.Setenv("CATCURSOR_DIR", t.TempDir())
	m := NewModel()
	var played []Act
	m.PlaySound = func(act Act, _ Animal, _ float64) { played = append(played, act) }
	st := NewStudio(m, StudioOptions{})
	tt := ui.NewTester(st.View, 940, 730)
	t.Cleanup(tt.Close)

	if !m.Enabled() || m.Selected() != "midnight" || len(m.Custom()) != 0 {
		t.Fatalf("fresh model: enabled=%v selected=%q custom=%d", m.Enabled(), m.Selected(), len(m.Custom()))
	}

	// Header power switch.
	if err := tt.Click("Cat cursor"); err != nil {
		t.Fatal(err)
	}
	if m.Enabled() {
		t.Errorf("switch did not turn the cat off")
	}
	if err := tt.Click("Cat cursor"); err != nil {
		t.Fatal(err)
	}
	if !m.Enabled() {
		t.Errorf("switch did not turn the cat back on")
	}

	// Act pill plays the act and sounds it.
	if err := tt.Click("Talk"); err != nil {
		t.Fatal(err)
	}
	if st.StageAct() != ActMeow {
		t.Errorf("act pill: stage act %v, want %v", st.StageAct(), ActMeow)
	}
	if len(played) == 0 || played[len(played)-1] != ActMeow {
		t.Errorf("act pill did not play meow, played %v", played)
	}

	// Drag on the stage turns the heading.
	before := st.Heading()
	box, ok := tt.Find("stage")
	if !ok {
		t.Fatal("stage not found")
	}
	y := box.Y + box.H/2
	tt.Press(ui.Point{X: box.X + box.W/2, Y: y}, 0)
	tt.MoveTo(ui.Point{X: box.X + box.W/2 + 80, Y: y})
	tt.Release(ui.Point{X: box.X + box.W/2 + 80, Y: y})
	if st.Heading() == before {
		t.Errorf("drag did not change heading %v", before)
	}

	// Cursor tab.
	if err := tt.Click("Cursor"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Hide the normal arrow"); !ok {
		t.Errorf("cursor pane missing hide-arrow switch, texts %q", tt.Texts())
	}
	if !tt.HasText("Size") {
		t.Errorf("cursor pane missing Size slider label, texts %q", tt.Texts())
	}
	// Sound effects off, then on again (on plays a meow).
	panel, ok := tt.Find("editor scroll")
	if !ok {
		t.Fatal("editor scroll not found")
	}
	tt.Scroll(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2}, 0, 300)
	tt.Frame()
	playedBefore := len(played)
	if err := tt.Click("Sound effects"); err != nil {
		t.Fatal(err)
	}
	if m.Sounds() {
		t.Errorf("sounds switch did not turn sounds off")
	}
	if err := tt.Click("Sound effects"); err != nil {
		t.Fatal(err)
	}
	if !m.Sounds() {
		t.Errorf("sounds switch did not turn sounds back on")
	}
	foundMeow := false
	for _, a := range played[playedBefore:] {
		if a == ActMeow {
			foundMeow = true
		}
	}
	if !foundMeow {
		t.Errorf("turning sounds on did not play meow, played %v", played)
	}

	// Back to the Style tab; rename the builtin into a custom copy.
	if err := tt.Click("Style"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Focus("Name field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Zelda")
	tt.Frame()
	if len(m.Custom()) != 1 {
		t.Fatalf("rename builtin: custom count %d, want 1", len(m.Custom()))
	}
	if m.Current().Name != "Zelda" || m.Current().IsBuiltin() {
		t.Errorf("rename builtin: current %q builtin=%v", m.Current().Name, m.Current().IsBuiltin())
	}
	if Builtins[0].Name != "Midnight" {
		t.Errorf("builtin Midnight mutated: %q", Builtins[0].Name)
	}

	// Gallery card selects a style.
	if err := tt.Click("Marmalade"); err != nil {
		t.Fatal(err)
	}
	if m.Selected() != "marmalade" {
		t.Errorf("card click: selected %q, want marmalade", m.Selected())
	}

	// Surprise me and Copy this style each add a custom style.
	if err := tt.Click("Surprise me"); err != nil {
		t.Fatal(err)
	}
	if len(m.Custom()) != 2 {
		t.Fatalf("Surprise me: custom count %d, want 2", len(m.Custom()))
	}
	if err := tt.Click("Copy this style"); err != nil {
		t.Fatal(err)
	}
	if len(m.Custom()) != 3 {
		t.Fatalf("Copy this style: custom count %d, want 3", len(m.Custom()))
	}

	// Delete goes through the confirmation alert.
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(m.Custom()) != 2 {
		t.Errorf("delete: custom count %d, want 2", len(m.Custom()))
	}
	if m.Selected() != "midnight" {
		t.Errorf("delete: selected %q, want midnight fallback", m.Selected())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("static effects: %v", e)
	}
}

func TestStudioInitialCursorTab(t *testing.T) {
	t.Setenv("CATCURSOR_DIR", t.TempDir())
	m := NewModel()
	st := NewStudio(m, StudioOptions{InitialTab: 1})
	tt := ui.NewTester(st.View, 940, 730)
	t.Cleanup(tt.Close)
	if _, ok := tt.Find("Hide the normal arrow"); !ok {
		t.Errorf("--cursortab should open on Cursor, texts %q", tt.Texts())
	}
}
