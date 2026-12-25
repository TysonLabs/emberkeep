// Package prefs is the few choices of the game's settings file that the
// launcher can change too, before the game starts: how loud it is, how
// large its words are (issue #540), and how it is shown. The file is the
// game's: the launcher changes one choice in it and leaves everything else
// as it is written.
package prefs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
)

// File is the name of the game's settings file, beside its window's.
const File = "settings.json"

// VolumeStart is where the game's Everything slider starts, in percent.
const VolumeStart = 80

// The sizes of the words and the menus, smallest first.
const (
	Small = iota
	Auto
	Large
	ExtraLarge
	Sizes
)

// SizeWords are the sizes as the file keeps them; Auto is left out of it.
// SizeNames are what a player reads, and SizeOffsets what each adds to the
// UI scale the window gives.
var (
	SizeWords   = [Sizes]string{"small", "auto", "large", "extra_large"}
	SizeNames   = [Sizes]string{"Small", "Auto", "Large", "Extra large"}
	SizeOffsets = [Sizes]float32{-0.5, 0, 0.5, 1}
)

// How finely the world is drawn and how much the hits throw up, the most
// first, as the game's own buttons have them: the words the file keeps,
// what a player reads, and where the game starts.
var (
	DetailWords  = []string{"ultra", "high", "medium", "low", "off"}
	DetailNames  = []string{"Ultra", "High", "Medium", "Low", "Off"}
	EffectsWords = []string{"high", "low", "off"}
	EffectsNames = []string{"High", "Low", "Off"}
)

const (
	DetailStart  = 1 // High
	EffectsStart = 0 // High
)

// Prefs are the choices the launcher shows.
type Prefs struct {
	Volume int // 0 to 100; 0 when the game's sound is off
	Size   int // Small to ExtraLarge
	// Windowed is the game in a window. If not it is full screen without
	// a border, which is where it starts.
	Windowed      bool
	Detail        int  // a place in DetailWords
	Effects       int  // a place in EffectsWords
	ThirdPerson   bool // the view the game starts in
	ReducedMotion bool
	// Playtest is Playtest marks (#622), which only the game changes: a
	// world the launcher starts then keeps a journal.
	Playtest bool
}

// starts are the choices of a game that was never played.
func starts() Prefs {
	return Prefs{Volume: VolumeStart, Size: Auto, Detail: DetailStart, Effects: EffectsStart}
}

// Load reads the choices. A file that is missing or broken gives where the
// game starts, as the game itself does.
func Load(path string) Prefs {
	p := starts()
	all, err := read(path)
	if err != nil {
		return p
	}
	p.Size = place(all["ui_size"], SizeWords[:], p.Size)
	p.Detail = place(all["detail"], DetailWords, p.Detail)
	p.Effects = place(all["effects"], EffectsWords, p.Effects)
	p.Windowed = isOn(all["windowed"])
	p.ThirdPerson = isOn(all["third_person"])
	p.ReducedMotion = isOn(all["reduced_motion"])
	p.Playtest = isOn(all["playtest"])
	var sound struct {
		Off     bool     `json:"off"`
		Overall *float64 `json:"overall"`
	}
	if json.Unmarshal(all["sound"], &sound) == nil {
		if sound.Overall != nil {
			p.Volume = int(math.Round(min(100, max(0, *sound.Overall))))
		}
		if sound.Off {
			p.Volume = 0
		}
	}
	return p
}

// place gives where a word of the file is in a list, or start for one that
// is missing or not known.
func place(raw json.RawMessage, words []string, start int) int {
	var word string
	if json.Unmarshal(raw, &word) == nil {
		if i := slices.Index(words, word); i >= 0 {
			return i
		}
	}
	return start
}

// isOn reads a choice that is on or off. One that is missing is off.
func isOn(raw json.RawMessage) bool {
	var on bool
	return json.Unmarshal(raw, &on) == nil && on
}

// SetWindowed keeps whether the game is in a window or full screen.
func SetWindowed(path string, on bool) error { return set(path, "windowed", on) }

// SetThirdPerson keeps the view the game starts in.
func SetThirdPerson(path string, on bool) error { return set(path, "third_person", on) }

// SetReducedMotion keeps whether the game moves the view less.
func SetReducedMotion(path string, on bool) error { return set(path, "reduced_motion", on) }

// SetDetail keeps how finely the world is drawn, a place in DetailWords.
func SetDetail(path string, i int) error { return setWord(path, "detail", DetailWords, i) }

// SetEffects keeps how much the hits throw up, a place in EffectsWords.
func SetEffects(path string, i int) error { return setWord(path, "effects", EffectsWords, i) }

func setWord(path, key string, words []string, i int) error {
	if i < 0 || i >= len(words) {
		return fmt.Errorf("%s has no choice %d", key, i)
	}
	return set(path, key, words[i])
}

// set keeps one choice of the file.
func set(path, key string, to any) error {
	return change(path, func(all map[string]json.RawMessage) error {
		raw, err := json.Marshal(to)
		all[key] = raw
		return err
	})
}

// SetVolume keeps how loud the game is, 0 to 100. More than 0 also turns
// the sound on.
func SetVolume(path string, percent int) error {
	return change(path, func(all map[string]json.RawMessage) error {
		sound := map[string]json.RawMessage{}
		if raw, ok := all["sound"]; ok {
			if err := json.Unmarshal(raw, &sound); err != nil {
				return err
			}
			if sound == nil { // null
				sound = map[string]json.RawMessage{}
			}
		}
		percent = min(100, max(0, percent))
		sound["overall"] = json.RawMessage(fmt.Sprint(percent))
		if percent > 0 {
			delete(sound, "off")
		}
		raw, err := json.Marshal(sound)
		all["sound"] = raw
		return err
	})
}

// SetSize keeps the size of the words and the menus.
func SetSize(path string, size int) error {
	if size < 0 || size >= Sizes {
		return fmt.Errorf("there is no size %d", size)
	}
	return change(path, func(all map[string]json.RawMessage) error {
		if size == Auto {
			delete(all, "ui_size")
			return nil
		}
		raw, err := json.Marshal(SizeWords[size])
		all["ui_size"] = raw
		return err
	})
}

func read(path string) (map[string]json.RawMessage, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]json.RawMessage{}
	}
	return all, nil
}

// change reads the file, changes it and replaces it in one step. A file
// that cannot be read is not written over: it may hold more than this.
func change(path string, with func(map[string]json.RawMessage) error) error {
	if path == "" {
		return errors.New("there is no folder for the settings")
	}
	all, err := read(path)
	if errors.Is(err, fs.ErrNotExist) {
		all, err = map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return err
	}
	if err := with(all); err != nil {
		return err
	}
	b, err := json.Marshal(all)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".settings-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}
