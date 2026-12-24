package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"html"
	"io"
	"os"
	"path/filepath"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

//go:embed listen.html
var page []byte

// heard is one recipe on the page, with all its variations.
type heard struct {
	Name  string   `json:"name"`
	About string   `json:"about"`
	Event string   `json:"event,omitempty"`
	Gain  float64  `json:"gain"` // as loud as in the game
	Loop  bool     `json:"loop"`
	Key   string   `json:"key"` // of its samples: a vote for another take does not count
	Wavs  []string `json:"wavs"`
}

// listen writes a page that holds the sounds themselves, so that the one
// file works from a disk, with no server and no network.
func listen(items []item, title, file string, w io.Writer) error {
	files := make([][]byte, len(items))
	loops := make([]bool, len(items))
	err := each(items, func(i int, s *synth.Sound) error {
		files[i], loops[i] = wav(s), s.Loop
		return nil
	})
	if err != nil {
		return err
	}
	var all []*heard
	by := map[string]*heard{}
	keys := map[string][]byte{}
	for i, it := range items {
		h := by[it.name]
		if h == nil {
			h = &heard{Name: it.name, About: "a file", Gain: 1, Loop: loops[i]}
			if it.recipe != nil {
				h.About = it.recipe.About
				if it.use.as != "" {
					h.Gain, h.Event = it.use.gain, it.use.as+" "+it.use.event
				}
			} else {
				h.Name = filepath.Base(it.name)
				if it.about != "" {
					h.About = it.about
				}
			}
			by[it.name] = h
			all = append(all, h)
		}
		h.Wavs = append(h.Wavs, base64.StdEncoding.EncodeToString(files[i]))
		sum := fnv.New64a()
		sum.Write(files[i])
		keys[it.name] = sum.Sum(keys[it.name])
	}
	for name, h := range by {
		sum := fnv.New64a()
		sum.Write(keys[name])
		h.Key = fmt.Sprintf("%x", sum.Sum64())
	}
	b, err := json.Marshal(all) // it writes < as \u003c, so no text can end the script
	if err != nil {
		return err
	}
	out := bytes.Replace(page, []byte("{{SOUNDS}}"), b, 1)
	out = bytes.ReplaceAll(out, []byte("{{TITLE}}"), []byte(html.EscapeString(title)))
	if err := os.WriteFile(file, out, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s: %d sounds, %.1f MB\n", file, len(all), float64(len(out))/1e6)
	return nil
}
