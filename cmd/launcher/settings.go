package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// settings is what the launcher remembers between runs. A password is
// never one of them.
type settings struct {
	Name string `json:"name"` // the player's name
	Join string `json:"join"` // the address last joined
}

const settingsFile = "launcher.json"

// loadSettings reads what the launcher remembered. A file that is not
// there, or cannot be read, gives empty settings: nothing in it is needed.
func loadSettings(dir string) settings {
	var s settings
	f, err := os.Open(filepath.Join(dir, settingsFile))
	if err != nil {
		return s
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil || json.Unmarshal(b, &s) != nil {
		return settings{}
	}
	s.Name, s.Join = clip(s.Name, nameMax), clip(s.Join, addrMax)
	return s
}

// save keeps the settings. The file is replaced in one step.
func (s settings) save(dir string) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".launcher-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(append(b, '\n'))
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		if werr != nil {
			return werr
		}
		return cerr
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, settingsFile)); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

// clip keeps the letters of a text that can be typed in a field, up to max
// of them.
func clip(text string, max int) string {
	return typeInto("", []rune(text), 0, max)
}

// typeInto gives the text of a field after letters are typed and backspace
// is pressed some number of times. Letters that cannot be shown are left
// out, and the text holds at most max letters.
func typeInto(text string, typed []rune, backspaces, max int) string {
	r := []rune(text)
	for ; backspaces > 0 && len(r) > 0; backspaces-- {
		r = r[:len(r)-1]
	}
	for _, c := range typed {
		if c < 32 || c > 126 || len(r) >= max {
			continue
		}
		r = append(r, c)
	}
	return string(r)
}
