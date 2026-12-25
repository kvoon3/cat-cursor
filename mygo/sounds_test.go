package main

import "testing"

func TestSoundNameMapping(t *testing.T) {
	for _, an := range AllAnimals {
		cases := []struct {
			act  Act
			want string
		}{
			{ActLeftPaw, "tap"},
			{ActBothPaws, "tap"},
			{ActRightPaw, "tap2"},
			{ActRoll, "roll"},
			{ActPurr, "purr"},
			{ActFall, "fall"},
			{ActMeow, "voice-" + string(an)},
		}
		for _, c := range cases {
			if got := SoundName(c.act, an); got != c.want {
				t.Errorf("SoundName(%v, %v) = %q, want %q", c.act, an, got, c.want)
			}
		}
	}
	for _, a := range AllActs {
		switch a {
		case ActLeftPaw, ActBothPaws, ActRightPaw, ActRoll, ActPurr, ActFall, ActMeow:
		default:
			if got := SoundName(a, AnimalCat); got != "" {
				t.Errorf("SoundName(%v, cat) = %q, want empty", a, got)
			}
		}
	}
	if got := SoundName(ActNone, AnimalCat); got != "" {
		t.Errorf("SoundName(none) = %q, want empty", got)
	}
}

func TestNewSoundsDecodesAll(t *testing.T) {
	s := NewSounds()
	if got := s.Broken(); len(got) != 0 {
		t.Fatalf("Broken() = %v, want empty", got)
	}
	if len(s.byName) != len(SoundFileNames) {
		t.Fatalf("decoded %d sounds, want %d", len(s.byName), len(SoundFileNames))
	}
	for _, name := range SoundFileNames {
		if s.byName[name] == nil {
			t.Errorf("missing decoded sound %q", name)
		}
	}
}

func TestSoundsPlayNoPanic(t *testing.T) {
	s := NewSounds()
	s.Play(ActLeftPaw, AnimalCat, 0)
	s.Play(ActLeftPaw, AnimalCat, 0.5)
	s.Play(ActMeow, AnimalCat, 0)
	s.Play(ActMeow, AnimalCat, 0.5)
	s.Play(ActIdle, AnimalCat, 0.5)
	s.Play(ActMeow, Animal("nope"), 0.5)
	s.Play(ActRightPaw, AnimalFox, 2)
	var nilSounds *Sounds
	nilSounds.Play(ActLeftPaw, AnimalCat, 0.5)
	if got := nilSounds.Broken(); got != nil {
		t.Errorf("nil Sounds Broken() = %v, want nil", got)
	}
}
