package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// StoreDir is the folder holding settings.json, styles.json and user pictures.
// Tests set CATCURSOR_DIR to get their own folder, so they never touch the real one.
func StoreDir() string {
	if t := os.Getenv("CATCURSOR_DIR"); t != "" {
		_ = os.MkdirAll(t, 0o755)
		return t
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	dir := filepath.Join(base, "Cat Cursor")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

const (
	settingsName = "settings.json"
	stylesName   = "styles.json"
)

// settingsFile is the on-disk shape of settings.json.
type settingsFile struct {
	Selected    *string  `json:"selected"`
	Enabled     *bool    `json:"enabled"`
	Size        *float64 `json:"size"`
	Opacity     *float64 `json:"opacity"`
	HidePointer *bool    `json:"hidePointer"`
	ShowDot     *bool    `json:"showDot"`
	HideTyping  *bool    `json:"hideTyping"`
	Naps        *bool    `json:"naps"`
	Sounds      *bool    `json:"sounds"`
	SoundVolume *float64 `json:"soundVolume"`
}

// Model owns user state: prefs, custom styles and the selection. Stdlib only,
// main-thread use.
type Model struct {
	OnToggle       func(bool)
	OnStyle        func()
	OnPrefs        func()
	PlaySound      func(act Act, animal Animal, volume float64)
	OpenAtLogin    func() bool
	SetOpenAtLogin func(bool) error

	dir         string
	selected    string
	enabled     bool
	size        float64
	opacity     float64
	hidePointer bool
	showDot     bool
	hideTyping  bool
	naps        bool
	sounds      bool
	soundVolume float64
	loginError  string
	custom      []Style
	saveTimer   *time.Timer
}

func NewModel() *Model {
	m := &Model{dir: StoreDir(), custom: []Style{}}
	m.loadSettings()
	m.loadStyles()
	return m
}

func (m *Model) loadSettings() {
	m.selected = "midnight"
	m.enabled = true
	m.size = 72
	m.opacity = 1
	m.hidePointer = true
	m.showDot = true
	m.hideTyping = true
	m.naps = true
	m.sounds = true
	m.soundVolume = 0.5

	data, err := os.ReadFile(filepath.Join(m.dir, settingsName))
	if err != nil {
		return
	}
	var f settingsFile
	if json.Unmarshal(data, &f) != nil {
		return
	}
	if f.Selected != nil {
		m.selected = *f.Selected
	}
	if f.Enabled != nil {
		m.enabled = *f.Enabled
	}
	if f.Size != nil {
		m.size = *f.Size
	}
	if f.Opacity != nil {
		m.opacity = *f.Opacity
	}
	if f.HidePointer != nil {
		m.hidePointer = *f.HidePointer
	}
	if f.ShowDot != nil {
		m.showDot = *f.ShowDot
	}
	if f.HideTyping != nil {
		m.hideTyping = *f.HideTyping
	}
	if f.Naps != nil {
		m.naps = *f.Naps
	}
	if f.Sounds != nil {
		m.sounds = *f.Sounds
	}
	if f.SoundVolume != nil {
		m.soundVolume = *f.SoundVolume
	}
}

func (m *Model) saveSettings() {
	enabled := m.enabled
	size := m.size
	opacity := m.opacity
	hidePointer := m.hidePointer
	showDot := m.showDot
	hideTyping := m.hideTyping
	naps := m.naps
	sounds := m.sounds
	soundVolume := m.soundVolume
	data, err := json.Marshal(settingsFile{
		Selected:    &m.selected,
		Enabled:     &enabled,
		Size:        &size,
		Opacity:     &opacity,
		HidePointer: &hidePointer,
		ShowDot:     &showDot,
		HideTyping:  &hideTyping,
		Naps:        &naps,
		Sounds:      &sounds,
		SoundVolume: &soundVolume,
	})
	if err != nil {
		return
	}
	_ = writeFileAtomic(filepath.Join(m.dir, settingsName), data)
}

func (m *Model) loadStyles() {
	path := filepath.Join(m.dir, stylesName)
	data, err := os.ReadFile(path)
	if err != nil {
		m.custom = []Style{}
		return
	}
	var l []Style
	if err := json.Unmarshal(data, &l); err != nil || l == nil {
		_ = copyFile(path, filepath.Join(m.dir, "styles-unreadable-"+strconv.FormatInt(time.Now().Unix(), 10)+".json"))
		m.custom = []Style{}
		return
	}
	m.custom = l
}

func (m *Model) Selected() string     { return m.selected }
func (m *Model) Enabled() bool        { return m.enabled }
func (m *Model) Size() float64        { return m.size }
func (m *Model) Opacity() float64     { return m.opacity }
func (m *Model) HidePointer() bool    { return m.hidePointer }
func (m *Model) ShowDot() bool        { return m.showDot }
func (m *Model) HideTyping() bool     { return m.hideTyping }
func (m *Model) Naps() bool           { return m.naps }
func (m *Model) Sounds() bool         { return m.sounds }
func (m *Model) SoundVolume() float64 { return m.soundVolume }
func (m *Model) LoginError() string   { return m.loginError }

func (m *Model) SetSelected(v string) {
	m.selected = v
	m.saveSettings()
	m.changed()
}

func (m *Model) SetEnabled(v bool) {
	m.enabled = v
	m.saveSettings()
	if m.OnToggle != nil {
		m.OnToggle(v)
	}
}

func (m *Model) SetSize(v float64)        { m.size = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetOpacity(v float64)     { m.opacity = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetHidePointer(v bool)    { m.hidePointer = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetShowDot(v bool)        { m.showDot = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetHideTyping(v bool)     { m.hideTyping = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetNaps(v bool)           { m.naps = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetSounds(v bool)         { m.sounds = v; m.saveSettings(); m.prefsChanged() }
func (m *Model) SetSoundVolume(v float64) { m.soundVolume = v; m.saveSettings(); m.prefsChanged() }

func (m *Model) All() []Style {
	out := make([]Style, 0, len(Builtins)+len(m.custom))
	out = append(out, Builtins...)
	out = append(out, m.custom...)
	return out
}

func (m *Model) Current() Style {
	for _, s := range m.custom {
		if s.ID == m.selected {
			return s
		}
	}
	for _, b := range Builtins {
		if b.ID == m.selected {
			return b
		}
	}
	return Builtins[0]
}

func (m *Model) Custom() []Style {
	out := make([]Style, len(m.custom))
	copy(out, m.custom)
	return out
}

// Edit applies change to the current style. Changing a built-in style makes a
// copy first, so the originals always stay.
func (m *Model) Edit(change func(*Style)) {
	s := m.Current()
	old := s
	change(&s)
	if s.Equal(old) {
		return
	}
	if s.IsBuiltin() {
		s.ID = NewUUID()
		if s.Name == old.Name {
			s.Name = "My " + old.Name
		}
		m.custom = append(m.custom, s)
		m.SetSelected(s.ID)
	} else if i := m.indexOfCustom(s.ID); i >= 0 {
		m.custom[i] = s
		m.changed()
	}
	m.ScheduleSave()
}

func (m *Model) indexOfCustom(id string) int {
	for i, s := range m.custom {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func (m *Model) Add(s Style) {
	m.custom = append(m.custom, s)
	m.ScheduleSave()
	m.SetSelected(s.ID)
}

func (m *Model) Duplicate() {
	s := m.Current()
	s.ID = NewUUID()
	s.Name = "My " + strings.ReplaceAll(s.Name, "My ", "")
	m.Add(s)
}

func (m *Model) Remove(s Style) {
	kept := m.custom[:0]
	for _, c := range m.custom {
		if c.ID != s.ID {
			kept = append(kept, c)
		}
	}
	m.custom = kept
	m.ScheduleSave()
	if m.selected == s.ID {
		m.SetSelected("midnight")
	}
}

// ChoosePicture copies srcPath into the store folder and makes it the picture
// animal of the current style (copy-on-write like any edit).
func (m *Model) ChoosePicture(srcPath string) error {
	name := NewUUID() + "." + strings.TrimPrefix(filepath.Ext(srcPath), ".")
	if err := copyFile(srcPath, filepath.Join(m.dir, name)); err != nil {
		return err
	}
	m.Edit(func(s *Style) {
		s.Animal = AnimalPicture
		s.ImageFile = &name
	})
	return nil
}

func (m *Model) AtLogin() bool {
	if m.OpenAtLogin != nil {
		return m.OpenAtLogin()
	}
	return false
}

func (m *Model) SetAtLogin(v bool) {
	m.loginError = ""
	if m.SetOpenAtLogin == nil {
		return
	}
	if err := m.SetOpenAtLogin(v); err != nil {
		m.loginError = err.Error()
	}
}

func (m *Model) Sound(a Act) {
	if m.sounds && m.PlaySound != nil {
		m.PlaySound(a, m.Current().Animal, m.soundVolume)
	}
}

func (m *Model) changed() {
	if m.OnStyle != nil {
		m.OnStyle()
	}
}

func (m *Model) prefsChanged() {
	if m.OnPrefs != nil {
		m.OnPrefs()
	}
}

// Save writes the custom styles to styles.json atomically.
func (m *Model) Save() error {
	data, err := json.Marshal(m.custom)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(m.dir, stylesName), data)
}

// ScheduleSave saves the custom styles 400 ms from now, collapsing rapid edits.
func (m *Model) ScheduleSave() {
	if m.saveTimer != nil {
		m.saveTimer.Stop()
	}
	m.saveTimer = time.AfterFunc(400*time.Millisecond, func() { _ = m.Save() })
}

func writeFileAtomic(path string, data []byte) error {
	dir, base := filepath.Split(path)
	if dir == "" {
		dir = "."
	}
	f, err := os.CreateTemp(dir, base+".tmp*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp)
		if werr != nil {
			return werr
		}
		return cerr
	}
	return os.Rename(tmp, path)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
