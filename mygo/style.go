package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	mrand "math/rand/v2"
	"strconv"
	"strings"
)

// Animal is one species of character. Swift raw values are the lowercase strings.
type Animal string

const (
	AnimalCat     Animal = "cat"
	AnimalFox     Animal = "fox"
	AnimalBunny   Animal = "bunny"
	AnimalBear    Animal = "bear"
	AnimalDog     Animal = "dog"
	AnimalPicture Animal = "picture"
)

// AllAnimals is Animal.allCases in declaration order.
var AllAnimals = []Animal{AnimalCat, AnimalFox, AnimalBunny, AnimalBear, AnimalDog, AnimalPicture}

func (a Animal) Label() string {
	if a == AnimalPicture {
		return "Picture / emoji"
	}
	s := string(a)
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func (a Animal) Word() string {
	switch a {
	case AnimalCat:
		return "MEOW!"
	case AnimalFox:
		return "YIP!"
	case AnimalBunny:
		return "SQUEAK!"
	case AnimalBear:
		return "ROAR!"
	case AnimalDog:
		return "WOOF!"
	case AnimalPicture:
		return "HEY!"
	}
	return "MEOW!"
}

func AnimalIndex(a Animal) int {
	for i, x := range AllAnimals {
		if x == a {
			return i
		}
	}
	return 0
}

// Pattern is the fur marking, drawn procedurally by the shader.
type Pattern int

const (
	PatternSolid Pattern = iota
	PatternTabby
	PatternTuxedo
	PatternPatches
	PatternPoints
	PatternSpots
)

var AllPatterns = []Pattern{PatternSolid, PatternTabby, PatternTuxedo, PatternPatches, PatternPoints, PatternSpots}

func (p Pattern) Label() string {
	return [...]string{"Solid", "Tabby stripes", "Tuxedo", "Patches", "Dark points", "Spots"}[p]
}

// Accessory is drawn on top of the body by BuildRig.
type Accessory string

const (
	AccessoryNone   Accessory = "none"
	AccessoryCollar Accessory = "collar"
	AccessoryBow    Accessory = "bow"
	AccessorySanta  Accessory = "santa"
)

var AllAccessories = []Accessory{AccessoryNone, AccessoryCollar, AccessoryBow, AccessorySanta}

func (a Accessory) Label() string {
	switch a {
	case AccessoryCollar:
		return "Collar and bell"
	case AccessoryBow:
		return "Bow"
	case AccessorySanta:
		return "Santa hat"
	}
	return "None"
}

// Style is everything that makes one character look different from another.
// Colours are "RRGGBB". JSON keys match Swift's synthesized Codable exactly.
type Style struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Animal         Animal    `json:"animal"`
	Pattern        Pattern   `json:"pattern"`
	Fur            string    `json:"fur"`
	Fur2           string    `json:"fur2"`
	Eye            string    `json:"eye"`
	Pupil          string    `json:"pupil"`
	PupilSize      float32   `json:"pupilSize"`
	EyeSize        float32   `json:"eyeSize"`
	Outline        string    `json:"outline"`
	OutlineWidth   float32   `json:"outlineWidth"`
	Inner          string    `json:"inner"`
	Nose           bool      `json:"nose"`
	Accent         string    `json:"accent"`
	Accessory      Accessory `json:"accessory"`
	AccessoryColor string    `json:"accessoryColor"`
	Chub           float32   `json:"chub"`
	Head           float32   `json:"head"`
	Ears           float32   `json:"ears"`
	Tail           float32   `json:"tail"`
	Fluff          float32   `json:"fluff"`
	Word           string    `json:"word"`
	Emoji          string    `json:"emoji"`
	ImageFile      *string   `json:"imageFile,omitempty"`
}

// Equal compares like Swift's Equatable: by content, not by ImageFile pointer.
func (s Style) Equal(o Style) bool {
	if s.ImageFile == nil || o.ImageFile == nil {
		if (s.ImageFile == nil) != (o.ImageFile == nil) {
			return false
		}
	} else if *s.ImageFile != *o.ImageFile {
		return false
	}
	s.ImageFile, o.ImageFile = nil, nil
	return s == o
}

// DefaultStyle is Style() in Swift: a fresh identity and the Midnight look.
func DefaultStyle() Style {
	return Style{
		ID:             NewUUID(),
		Name:           "Midnight",
		Animal:         AnimalCat,
		Pattern:        PatternSolid,
		Fur:            "050505",
		Fur2:           "2A2A2A",
		Eye:            "E5B437",
		Pupil:          "050505",
		PupilSize:      0.68,
		EyeSize:        1,
		Outline:        "FAFAF7",
		OutlineWidth:   1,
		Inner:          "161616",
		Nose:           false,
		Accent:         "E5B437",
		Accessory:      AccessoryNone,
		AccessoryColor: "D8392F",
		Chub:           1,
		Head:           1,
		Ears:           1,
		Tail:           1,
		Fluff:          1,
		Word:           "MEOW!",
		Emoji:          "\U0001F438",
	}
}

// Builtins mirrors Style.builtins: twelve fixed characters the app always ships with.
var Builtins = []Style{
	builtin("midnight", "", nil),
	builtin("marmalade", "Marmalade", func(s *Style) {
		s.Pattern = PatternTabby
		s.Fur = "F08C2E"
		s.Fur2 = "B9531A"
		s.Eye = "FFFFFF"
		s.Pupil = "1A1210"
		s.PupilSize = 0.84
		s.Inner = "F6B07A"
	}),
	builtin("tuxedo", "Tuxedo", func(s *Style) {
		s.Pattern = PatternTuxedo
		s.Fur = "17181C"
		s.Fur2 = "FBFAF6"
		s.Eye = "8CCB5E"
		s.Pupil = "0B0B0B"
		s.PupilSize = 0.7
		s.Outline = "D9DCE3"
		s.Inner = "E9A7A7"
		s.Nose = true
		s.Accessory = AccessoryBow
	}),
	builtin("calico", "Calico", func(s *Style) {
		s.Pattern = PatternPatches
		s.Fur = "FBF5EA"
		s.Fur2 = "E58A3A"
		s.Eye = "5B9E6B"
		s.Pupil = "171310"
		s.PupilSize = 0.74
		s.Outline = "C9BBA6"
		s.Inner = "F2B6AC"
		s.Nose = true
	}),
	builtin("siamese", "Siamese", func(s *Style) {
		s.Pattern = PatternPoints
		s.Fur = "EFE2CC"
		s.Fur2 = "4A382F"
		s.Eye = "6FB6E8"
		s.Pupil = "14202B"
		s.PupilSize = 0.62
		s.Inner = "6B5145"
	}),
	builtin("smoke", "Smoke", func(s *Style) {
		s.Pattern = PatternTabby
		s.Fur = "8E97A3"
		s.Fur2 = "59626F"
		s.Eye = "F2D24B"
		s.Pupil = "15181C"
		s.PupilSize = 0.66
		s.Inner = "C8A3A6"
		s.Nose = true
		s.Accessory = AccessoryCollar
		s.Chub = 1.1
	}),
	builtin("fox", "Fox", func(s *Style) {
		s.Animal = AnimalFox
		s.Pattern = PatternTuxedo
		s.Fur = "E2642B"
		s.Fur2 = "FFF6EA"
		s.Eye = "2A1712"
		s.Pupil = "1A0E0A"
		s.PupilSize = 0.9
		s.EyeSize = 0.85
		s.Inner = "3A2019"
		s.Nose = true
		s.Ears = 1.05
		s.Tail = 1.05
		s.Fluff = 2.6
		s.Word = "YIP!"
	}),
	builtin("bunny", "Bunny", func(s *Style) {
		s.Animal = AnimalBunny
		s.Pattern = PatternSolid
		s.Fur = "FFF9F3"
		s.Fur2 = "F3DCD3"
		s.Eye = "3A2B2B"
		s.Pupil = "241919"
		s.PupilSize = 0.9
		s.Outline = "D9C6BF"
		s.Inner = "F6B8BE"
		s.Nose = true
		s.Accent = "F08CA0"
		s.Word = "SQUEAK!"
	}),
	builtin("bear", "Bear", func(s *Style) {
		s.Animal = AnimalBear
		s.Pattern = PatternSolid
		s.Fur = "8A5A3A"
		s.Fur2 = "D9B48C"
		s.Eye = "20130C"
		s.Pupil = "160C07"
		s.PupilSize = 0.9
		s.EyeSize = 0.8
		s.Inner = "D9B48C"
		s.Nose = true
		s.Chub = 1.18
		s.Word = "ROAR!"
	}),
	builtin("puppy", "Puppy", func(s *Style) {
		s.Animal = AnimalDog
		s.Pattern = PatternPatches
		s.Fur = "FFF4E2"
		s.Fur2 = "A86A3D"
		s.Eye = "2A1B12"
		s.Pupil = "1B110B"
		s.PupilSize = 0.9
		s.Outline = "CDB79C"
		s.Inner = "A86A3D"
		s.Nose = true
		s.Accessory = AccessoryCollar
		s.AccessoryColor = "3E8EDE"
		s.Word = "WOOF!"
	}),
	builtin("santa", "Santa Paws", func(s *Style) {
		s.Fur = "050505"
		s.Accessory = AccessorySanta
	}),
	builtin("frog", "Emoji", func(s *Style) {
		s.Animal = AnimalPicture
		s.Word = "RIBBIT!"
	}),
}

func builtin(id, name string, apply func(*Style)) Style {
	s := DefaultStyle()
	s.ID = id
	if name != "" {
		s.Name = name
	}
	if apply != nil {
		apply(&s)
	}
	return s
}

func (s Style) IsBuiltin() bool {
	for _, b := range Builtins {
		if b.ID == s.ID {
			return true
		}
	}
	return false
}

// RandomStyle ports Style.random(). A nil rng yields the default style.
func RandomStyle(rng *mrand.Rand) Style {
	if rng == nil {
		return DefaultStyle()
	}
	r32 := func(lo, hi float32) float32 { return lo + rng.Float32()*(hi-lo) }
	r64 := func(lo, hi float64) float64 { return lo + rng.Float64()*(hi-lo) }
	pick := func(n int) int { return rng.IntN(n) }

	s := DefaultStyle()
	s.ID = NewUUID()
	s.Name = randomNames[pick(len(randomNames))]
	s.Animal = randomAnimals[pick(len(randomAnimals))]
	s.Word = s.Animal.Word()
	s.Pattern = AllPatterns[pick(len(AllPatterns))]
	h := rng.Float64()
	dark := pick(2) == 1
	var fb float64
	if dark {
		fb = r64(0.1, 0.35)
	} else {
		fb = r64(0.75, 1)
	}
	s.Fur = HSVHex(h, r64(0.15, 0.7), fb)
	var fb2 float64
	if dark {
		fb2 = r64(0.6, 1)
	} else {
		fb2 = r64(0.3, 0.6)
	}
	s.Fur2 = HSVHex(h+r64(-0.08, 0.08), r64(0.2, 0.7), fb2)
	s.Eye = HSVHex(h+0.5, 0.65, 0.95)
	s.Pupil = "101010"
	s.PupilSize = r32(0.6, 0.85)
	s.Inner = HSVHex(0.98, 0.3, 0.92)
	s.Nose = pick(2) == 1
	s.Accent = s.Eye
	s.Accessory = AllAccessories[pick(len(AllAccessories))]
	s.AccessoryColor = HSVHex(h+0.35, 0.75, 0.85)
	s.Chub = r32(0.88, 1.22)
	s.Head = r32(0.9, 1.15)
	s.Ears = r32(0.8, 1.25)
	s.Tail = r32(0.7, 1.2)
	if s.Animal == AnimalFox {
		s.Fluff = 2.4
	} else {
		s.Fluff = r32(0.9, 1.9)
	}
	return s
}

var randomNames = [...]string{"Biscuit", "Pixel", "Mochi", "Noodle", "Waffles", "Pickle", "Comet", "Olive", "Tofu", "Ziggy"}

// randomAnimals is the weighted pool from Style.random(): three cats then one of each.
var randomAnimals = [...]Animal{AnimalCat, AnimalCat, AnimalCat, AnimalFox, AnimalBunny, AnimalBear, AnimalDog}

// NewUUID makes uppercase v4 UUIDs like Swift's UUID().uuidString.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%X-%X-%X-%X-%X", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// HexRGB parses an "RRGGBB" string into sRGB components in 0..1.
// Invalid input yields black, like Swift's UInt32(hex, radix: 16) ?? 0.
func HexRGB(hex string) [3]float32 {
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		v = 0
	}
	return [3]float32{
		float32(v>>16&255) / 255,
		float32(v>>8&255) / 255,
		float32(v&255) / 255,
	}
}

// RGBA is NSColor(hex:).rgba: sRGB components plus alpha 1, ready for the uniforms.
func RGBA(hex string) [4]float32 {
	c := HexRGB(hex)
	return [4]float32{c[0], c[1], c[2], 1}
}

// RGBHex formats sRGB 0..1 components back to "RRGGBB", rounding like Swift's NSColor.hex.
func RGBHex(r, g, b float64) string {
	f := func(x float64) int {
		if x < 0 {
			x = 0
		}
		if x > 1 {
			x = 1
		}
		return int(math.Round(x * 255))
	}
	return fmt.Sprintf("%02X%02X%02X", f(r), f(g), f(b))
}

// HSVHex converts hue/saturation/brightness (all 0..1) to "RRGGBB" like
// NSColor(hue:saturation:brightness:alpha:).hex. The hue wraps into [0, 1).
func HSVHex(h, s, b float64) string {
	r, g, bl := hsvToRGB(h-math.Floor(h), s, b)
	return RGBHex(r, g, bl)
}

func hsvToRGB(h, s, v float64) (float64, float64, float64) {
	i := int(math.Floor(h * 6))
	f := h*6 - float64(i)
	i = ((i % 6) + 6) % 6
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	switch i {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	default:
		return v, p, q
	}
}

// StyleJSON round-trips a Style through Swift-compatible JSON.
func StyleJSON(s Style) ([]byte, error) { return json.Marshal(s) }

func StyleFromJSON(data []byte) (Style, error) {
	var s Style
	err := json.Unmarshal(data, &s)
	return s, err
}
