package main

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"

	"github.com/TysonLabs/emberkeep/cmd/internal/prefs"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The Sound page of the Settings pane, and how loud everything is. The
// game plays sound by docs/audio.md; see "Settings" in docs/ui.md.

// soundSettings are the player's choices about sound, kept with the other
// settings. The zero value is the default, so a file from before them
// gives it.
type soundSettings struct {
	// Off is no sound at all. The sliders keep where they are.
	Off bool `json:"off,omitempty"`
	// PlayAway keeps the sound while another window is used. The default
	// is quiet then: "Quiet when away" is on.
	PlayAway bool `json:"play_away,omitempty"`
	// Reader is who reads a talk's answers aloud as they are pointed at, one
	// of quest.Readers. It is left out of the file for the default, nobody.
	Reader string `json:"reader,omitempty"`
	// How loud everything is, and each part of it.
	Overall loudness `json:"overall,omitzero"`
	Effects loudness `json:"effects,omitzero"`
	Voices  loudness `json:"voices,omitzero"`
	Music   loudness `json:"music,omitzero"`
	Places  loudness `json:"places,omitzero"`
}

// loudness is where a slider is. The zero value was never moved, which
// is not the same as moved to 0. The file has it as a number, 0 to 100.
type loudness struct {
	moved   bool
	percent int
}

func (l loudness) MarshalJSON() ([]byte, error) { return json.Marshal(l.percent) }

// UnmarshalJSON reads a slider's number. One past an end is at that end,
// and null is one never moved.
func (l *loudness) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var v float64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*l = loudness{moved: true, percent: int(math.Round(min(100, max(0, v))))}
	return nil
}

// or gives where the slider is, in percent, or where it starts.
func (l loudness) or(start int) int {
	if l.moved {
		return l.percent
	}
	return start
}

// Where the sliders start. Everything has some room to go up.
const (
	overallStart = prefs.VolumeStart
	partStart    = 100
	soundStep    = 0.05 // one step of a slider
)

// gain gives what a slider at a percent multiplies the sound by. The ear
// hears halfway down as about half as loud when the gain is the square.
func gain(percent int) float64 {
	share := float64(percent) / 100
	return share * share
}

// mixerGains gives how loud the mixer plays everything and each group.
// focused says the game's window is the one in use. Menus follow the
// Effects slider.
func (s soundSettings) mixerGains(focused bool) (master float64, groups [audio.Groups]float64) {
	groups[audio.Effects] = gain(s.Effects.or(partStart))
	groups[audio.Menus] = groups[audio.Effects]
	groups[audio.Voices] = gain(s.Voices.or(partStart))
	groups[audio.Music] = gain(s.Music.or(partStart))
	groups[audio.Places] = gain(s.Places.or(partStart))
	if s.Off || (!focused && !s.PlayAway) {
		return 0, groups
	}
	return gain(s.Overall.or(overallStart)), groups
}

// tune gives the mixer the loudness the player chose. The director calls
// it each frame, so a slider is heard as it moves and the sound goes
// quiet when the player goes to another window.
func (s soundSettings) tune(m audio.Mixer, focused bool) {
	master, groups := s.mixerGains(focused)
	m.SetMaster(master)
	for g, v := range groups {
		m.SetGroup(audio.Group(g), v)
	}
}

const (
	soundDescription   = "Off makes the whole game silent. The sliders stay where you put them."
	overallDescription = "Makes the whole game louder or quieter."
	readerDescription  = "For players who are learning to read. In a talk, point at an answer to hear it. Sound must be on."
	awayDescription    = "On makes the game silent while you use another window."
	// noDeviceDescription takes the place of soundDescription when the
	// game found nothing to play on.
	noDeviceDescription = "No speakers found. Connect some and start the game again."
	effectsLoudAbout    = "Fights, footsteps, building and buttons."
	voicesDescription   = "Pip, the giants and everyone else who talks."
	musicDescription    = "The tunes that play."
	placesDescription   = "Birds, wind, water and fires around you."
)

// soundList is the rows of the Sound page, top to bottom.
var soundList = []settingRow{
	{"SOUND", setSound, "Sound", settingButton, soundDescription},
	{"", setOverall, "Everything", 0, overallDescription},
	{"", setAway, "Quiet when away", settingButton, awayDescription},
	{"HOW LOUD IS EACH PART?", setEffectsLoud, "Effects", 0, effectsLoudAbout},
	{"", setVoices, "Voices", 0, voicesDescription},
	{"", setMusic, "Music", 0, musicDescription},
	{"", setPlaces, "Places", 0, placesDescription},
}

// readingList is the rows of the Reading page: help for those who are
// learning to read.
var readingList = []settingRow{
	{"READING", setReader, "Read answers to me", settingButton, readerDescription},
}

// soundRows gives the rows of the Sound page as they are now: with no
// audio device the first says why the game is silent.
func (g *game) soundRows() []settingRow {
	if g.snd.audible() {
		return soundList
	}
	rows := slices.Clone(soundList)
	rows[0].about = noDeviceDescription
	return rows
}

// slider gives the slider of a row and where it starts, or nil for a row
// with buttons.
func (s *soundSettings) slider(row int) (l *loudness, start int) {
	switch row {
	case setOverall:
		return &s.Overall, overallStart
	case setEffectsLoud:
		return &s.Effects, partStart
	case setVoices:
		return &s.Voices, partStart
	case setMusic:
		return &s.Music, partStart
	case setPlaces:
		return &s.Places, partStart
	}
	return nil, 0
}

// slides says whether a row of the Settings pane has a slider.
func slides(row int) bool {
	l, _ := new(soundSettings).slider(row)
	return l != nil
}

// onSlider says the keys are on a slider that can move: holding Left or
// Right then keeps it moving.
func (g *game) onSlider() bool {
	m := &g.menu
	return m.open && m.pane == paneSettings && slides(m.set.row) && g.usable(m.set.row)
}

// loudAt gives where a row's slider is, from 0 to 1.
func (g *game) loudAt(row int) float32 {
	l, start := g.settings.Sound.slider(row)
	return float32(l.or(start)) / 100
}

// setLoud moves a row's slider to a share from 0 to 1, and keeps it.
func (g *game) setLoud(row int, share float32) {
	l, start := g.settings.Sound.slider(row)
	to := int(math.Round(float64(share) * 100))
	if !g.usable(row) || l.or(start) == to {
		return
	}
	*l = loudness{moved: true, percent: to}
	g.keepSettings()
}

// setSoundOn turns all sound on or off, and keeps the choice.
func (g *game) setSoundOn(on bool) {
	if g.settings.Sound.Off == !on {
		return
	}
	g.settings.Sound.Off = !on
	g.keepSettings()
}

// setQuietAway makes the game quiet while another window is used, or not,
// and keeps the choice.
func (g *game) setQuietAway(on bool) {
	if g.settings.Sound.PlayAway == !on {
		return
	}
	g.settings.Sound.PlayAway = !on
	g.keepSettings()
}

// readerNames are the buttons of "Read answers to me": nobody, and then
// quest.Readers in their order.
var readerNames = []string{"Off", "Hero", "Narrator"}

// reader gives the button that is chosen: Off for one that is missing or
// not known.
func (s soundSettings) reader() int { return slices.Index(quest.Readers, s.Reader) + 1 }

// setReader picks who reads the answers, by the button, and keeps the choice.
func (g *game) setReader(i int) {
	who := ""
	if i > 0 {
		who = quest.Readers[i-1]
	}
	if g.settings.Sound.Reader == who {
		return
	}
	g.settings.Sound.Reader = who
	g.keepSettings()
}

// keepSettings writes the settings to their file.
func (g *game) keepSettings() {
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// The slider of a row, in design units: it starts at settingSlideAt from
// the row's left, and the words for where it is have settingSlideWords at
// the right.
const (
	settingSlideAt    = 132
	settingSlideWords = 72
)

// slideBox gives where the slider goes in a row's box.
func slideBox(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + settingSlideAt, Y: r.Y + (r.H-ui.MinTarget)/2, W: r.W - settingSlideAt - settingSlideWords, H: ui.MinTarget}
}

// loudWords says where a slider is.
func loudWords(share float32) string {
	if share <= 0 {
		return "Silent"
	}
	return strconv.Itoa(int(math.Round(float64(share)*100))) + "%"
}

// drawSlider draws the slider of a row in its box, and moves it by the
// pointer.
func (s *scene) drawSlider(g *game, at int, r ui.Rect, ring bool) {
	k, can := s.hud, g.usable(at)
	was := g.loudAt(at)
	if to := k.Slider(slideBox(r), was, soundStep, can, ring); to != was {
		g.menu.keys = false
		g.menu.set.row = at
		g.setLoud(at, to)
	}
	ink := ui.Text
	if !can {
		ink = ui.TextDim
	}
	words := loudWords(g.loudAt(at))
	k.Label(r.X+r.W-16-k.Measure(words, ui.Heading, ui.Strong), r.Y+(r.H-float32(ui.Heading))/2-1, words, ui.Heading, ui.Strong, ink)
}
