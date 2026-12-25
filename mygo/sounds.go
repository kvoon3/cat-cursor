package main

import (
	"embed"

	"github.com/egoist/mygo/audio"
)

//go:embed sounds/*.wav
var soundsFS embed.FS

var SoundFileNames = []string{"tap", "tap2", "roll", "purr", "fall", "voice-cat", "voice-fox", "voice-bunny", "voice-bear", "voice-dog", "voice-picture"}

type Sounds struct {
	byName map[string]*audio.Sound
	broken []string
}

func NewSounds() *Sounds {
	s := &Sounds{byName: make(map[string]*audio.Sound, len(SoundFileNames))}
	for _, name := range SoundFileNames {
		data, err := soundsFS.ReadFile("sounds/" + name + ".wav")
		if err != nil {
			s.broken = append(s.broken, name)
			continue
		}
		snd, err := audio.DecodeSound(data)
		if err != nil || snd == nil {
			s.broken = append(s.broken, name)
			continue
		}
		s.byName[name] = snd
	}
	return s
}

func SoundName(a Act, an Animal) string {
	switch a {
	case ActLeftPaw, ActBothPaws:
		return "tap"
	case ActRightPaw:
		return "tap2"
	case ActRoll:
		return "roll"
	case ActPurr:
		return "purr"
	case ActFall:
		return "fall"
	case ActMeow:
		return "voice-" + string(an)
	}
	return ""
}

func (s *Sounds) Play(act Act, animal Animal, volume float64) {
	if s == nil {
		return
	}
	name := SoundName(act, animal)
	if name == "" {
		return
	}
	snd := s.byName[name]
	if snd == nil {
		return
	}
	v := volume
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	if v <= 0 {
		return
	}
	snd.NewPlayer().SetVolume(v).Play()
}

func (s *Sounds) Broken() []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s.broken))
	copy(out, s.broken)
	return out
}
