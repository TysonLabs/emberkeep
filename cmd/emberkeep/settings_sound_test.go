package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/sound"
	"github.com/TysonLabs/emberkeep/internal/audio"
)

// onSound gives a game with the Sound page open, its settings kept in a
// file.
func onSound(t *testing.T) *game {
	t.Helper()
	g := fighter()
	g.keepAt = filepath.Join(t.TempDir(), settingsFile)
	g.escape()
	g.choose(rowSettings)
	g.press(menuKeys{up: true})
	g.press(menuKeys{right: true})
	if g.menu.set.page != pageSound || g.menu.set.row != onPages {
		t.Fatalf("Up and Right: page %d, row %d; want the Sound page", g.menu.set.page, g.menu.set.row)
	}
	return g
}

func TestTheKeysTurnThePages(t *testing.T) {
	g := onSound(t)
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true}) // stays on the last page
	if g.menu.set.page != pagePip {
		t.Fatal("Right went past the last page")
	}
	g.press(menuKeys{choose: true})
	if g.menu.set.page != pageGame {
		t.Fatal("Enter did not go on to the first page")
	}
	g.press(menuKeys{left: true})
	if g.menu.set.page != pageGame {
		t.Fatal("Left went past the first page")
	}
	g.press(menuKeys{space: true})
	g.press(menuKeys{down: true})
	if g.menu.set.row != setSound {
		t.Fatalf("Down from the page buttons: row %d, want Sound", g.menu.set.row)
	}
	// Round the page and back to its buttons.
	for _, want := range []int{setOverall, setAway, setEffectsLoud, setVoices, setMusic, setPlaces, onPages, setSound} {
		if g.press(menuKeys{next: true}); g.menu.set.row != want {
			t.Fatalf("Tab went to row %d, want %d", g.menu.set.row, want)
		}
	}
	g.escape()
	if g.menu.pane != paneHub || g.menu.row != rowSettings {
		t.Error("Esc on the Sound page did not go back to the hub")
	}
}

func TestTheKeysMoveASliderAndItIsKept(t *testing.T) {
	g := onSound(t)
	for range 6 {
		g.press(menuKeys{down: true})
	}
	if g.menu.set.row != setMusic || !g.onSlider() {
		t.Fatalf("on row %d, slider %v; want Music", g.menu.set.row, g.onSlider())
	}
	g.press(menuKeys{right: true}) // full already: stays, and is not kept
	if g.loudAt(setMusic) != 1 || loadSettings(g.keepAt).Sound != (soundSettings{}) {
		t.Fatalf("Right at the end: %v, kept %+v", g.loudAt(setMusic), loadSettings(g.keepAt).Sound)
	}
	g.press(menuKeys{left: true})
	g.press(menuKeys{left: true})
	g.press(menuKeys{choose: true}) // does nothing on a slider
	if g.loudAt(setMusic) != 0.9 || loadSettings(g.keepAt).Sound.Music.or(partStart) != 90 {
		t.Errorf("Left twice: %v, kept %+v", g.loudAt(setMusic), loadSettings(g.keepAt).Sound)
	}
	if got := loadSettings(g.keepAt).Sound; got.Overall.moved || got.Voices.moved {
		t.Errorf("a slider never moved was kept: %+v", got)
	}
	for range 30 {
		g.press(menuKeys{left: true})
	}
	if got := loadSettings(g.keepAt).Sound; got.Music.or(partStart) != 0 || loudWords(g.loudAt(setMusic)) != "Silent" {
		t.Errorf("all the way left: kept %+v, says %q", got, loudWords(g.loudAt(setMusic)))
	}
}

func TestSoundOffGreysTheRestAndKeepsTheSliders(t *testing.T) {
	g := onSound(t)
	g.setLoud(setVoices, 0.4)
	g.press(menuKeys{down: true})
	g.press(menuKeys{left: true})
	if !g.settings.Sound.Off || g.picked(setSound) {
		t.Fatal("Left on Sound did not turn it off")
	}
	g.press(menuKeys{down: true})
	if g.menu.set.row != onPages {
		t.Errorf("Down went to row %d, past greyed rows to the page buttons", g.menu.set.row)
	}
	g.setLoud(setVoices, 1)
	g.press(menuKeys{down: true})
	g.press(menuKeys{choose: true})
	kept := loadSettings(g.keepAt).Sound
	if kept.Off || kept.Voices.or(partStart) != 40 {
		t.Errorf("on again: kept %+v, want Voices at 40", kept)
	}
}

func TestQuietWhenAwayIsOnUntilItIsTurnedOff(t *testing.T) {
	g := onSound(t)
	if !g.picked(setAway) {
		t.Fatal("Quiet when away is off by default")
	}
	g.pickChoice(setAway, 0)
	if g.picked(setAway) || !loadSettings(g.keepAt).Sound.PlayAway {
		t.Error("Off was not kept")
	}
}

func TestTheSoundSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	s := settings{Sound: soundSettings{Off: true, Overall: loudness{true, 35}, Music: loudness{true, 0}}}
	if err := saveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if want := `"sound":{"off":true,"overall":35,"music":0}}`; !strings.HasSuffix(string(b), want) {
		t.Errorf("the file holds %s, want it to end %s", b, want)
	}
	if got := loadSettings(path); got != s {
		t.Errorf("read back as %+v, want %+v", got, s)
	}
	// Numbers no slider can have, and null.
	if err := os.WriteFile(path, []byte(`{"third_person":true,"sound":{"overall":900,"effects":-3,"voices":null,"places":42.4}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(path)
	if snd := got.Sound; !got.ThirdPerson || snd.Overall.percent != 100 || snd.Effects != (loudness{true, 0}) || snd.Voices.moved || snd.Places.percent != 42 {
		t.Errorf("odd numbers read as %+v", got)
	}
}

// heard is a mixer that keeps the loudness it was given.
type heard struct {
	audio.Mixer
	master float64
	groups [audio.Groups]float64
}

func (h *heard) SetMaster(v float64)               { h.master = v }
func (h *heard) SetGroup(g audio.Group, v float64) { h.groups[g] = v }

func TestTheMixerIsTuned(t *testing.T) {
	var h heard
	soundSettings{}.tune(&h, true)
	if !near(h.master, 0.64, 1e-9) || h.groups != [audio.Groups]float64{1, 1, 1, 1, 1} {
		t.Errorf("the defaults give %v, %v", h.master, h.groups)
	}
	s := soundSettings{Overall: loudness{true, 50}, Effects: loudness{true, 0}, Voices: loudness{true, 90}, Music: loudness{true, 20}, Places: loudness{true, 10}}
	s.tune(&h, true)
	if !near(h.master, 0.25, 1e-9) {
		t.Errorf("everything at 50%% is %v", h.master)
	}
	for g, want := range map[audio.Group]float64{audio.Effects: 0, audio.Menus: 0, audio.Voices: 0.81, audio.Music: 0.04, audio.Places: 0.01} {
		if !near(h.groups[g], want, 1e-9) {
			t.Errorf("%s is %v, want %v", audio.GroupNames[g], h.groups[g], want)
		}
	}
	if s.tune(&h, false); h.master != 0 {
		t.Errorf("away from the window it plays at %v", h.master)
	}
	s.PlayAway = true
	if s.tune(&h, false); !near(h.master, 0.25, 1e-9) {
		t.Errorf("with Quiet when away off it plays at %v", h.master)
	}
	s.Off = true
	if s.tune(&h, true); h.master != 0 {
		t.Errorf("with the sound off it plays at %v", h.master)
	}
}

// With no speakers the page says so: Sound On and silence is a puzzle.
func TestTheSoundPageSaysWhenThereAreNoSpeakers(t *testing.T) {
	g := onSound(t)
	if got := g.soundRows()[0].about; got != soundDescription {
		t.Errorf("a game with sound says %q", got)
	}
	g.snd = &director{player: &sound.Player{}} // what sound.Start gives with no device
	if got := g.soundRows()[0].about; got != noDeviceDescription {
		t.Errorf("a game with no speakers says %q", got)
	}
	if soundList[0].about != soundDescription {
		t.Error("the page's own words changed")
	}
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil || !strings.Contains(string(doc), noDeviceDescription) {
		t.Errorf("docs/ui.md does not say %q (%v)", noDeviceDescription, err)
	}
}

func TestTheSoundWordsMatchTheGuide(t *testing.T) {
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range slices.Concat(soundList, readingList) {
		if !strings.Contains(string(doc), r.about) {
			t.Errorf("docs/ui.md does not say %q of %s", r.about, r.name)
		}
	}
}

// The voice that reads the answers is picked on the Reading page, and kept.
func TestTheReaderIsPickedAndKept(t *testing.T) {
	g := onSound(t)
	g.press(menuKeys{right: true})
	g.press(menuKeys{down: true})
	if g.menu.set.page != pageReading || g.menu.set.row != setReader || g.chosen(setReader) != 0 {
		t.Fatalf("page %d, row %d, choice %d; want Off on the Reading page", g.menu.set.page, g.menu.set.row, g.chosen(setReader))
	}
	for i, want := range []string{"hero", "narrator", "narrator"} {
		g.press(menuKeys{right: true})
		if got := loadSettings(g.keepAt).Sound; got.Reader != want || readerNames[got.reader()] != []string{"Hero", "Narrator", "Narrator"}[i] {
			t.Fatalf("Right %d times: kept %q", i+1, got.Reader)
		}
	}
	g.press(menuKeys{choose: true}) // round to the first
	if got := loadSettings(g.keepAt).Sound; got != (soundSettings{}) {
		t.Errorf("Off: kept %+v", got)
	}
}
