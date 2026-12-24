// Package prefs is the few choices of the game's settings file that the
// launcher can change too: how loud the game is and how large its words
// are (issue #540). The file is the game's: the launcher changes one
// choice in it and leaves everything else as it is written.
package prefs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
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

// Prefs are the choices the launcher shows.
type Prefs struct {
	Volume int // 0 to 100; 0 when the game's sound is off
	Size   int // Small to ExtraLarge
}

// Load reads the choices. A file that is missing or broken gives where the
// game starts, as the game itself does.
func Load(path string) Prefs {
	p := Prefs{Volume: VolumeStart, Size: Auto}
	all, err := read(path)
	if err != nil {
		return p
	}
	var word string
	if json.Unmarshal(all["ui_size"], &word) == nil {
		for i, w := range SizeWords {
			if w == word {
				p.Size = i
			}
		}
	}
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
