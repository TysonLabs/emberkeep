package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// speechList is the list of the spoken lines that tools/speech writes beside
// their recordings (docs/speech.md).
const speechList = "speech/manifest.json"

// speech checks that the list and the recordings of the folder are of each
// other: a line whose file is missing or another would be silent, or say
// something else than its bubble.
func (v *validation) speech(read map[string]bool) {
	if !v.has(speechList) {
		return
	}
	read[speechList] = true
	bad := func(what string, a ...any) {
		v.problems = append(v.problems, v.path(speechList)+": "+fmt.Sprintf(what, a...))
	}
	b, err := os.ReadFile(v.path(speechList))
	if err != nil {
		bad("%v", err)
		return
	}
	var lines map[string]struct {
		Sum string `json:"mp3_sha256"`
	}
	if err := json.Unmarshal(b, &lines); err != nil {
		bad("%v", err)
		return
	}
	names, _ := filepath.Glob(v.path("speech/*/*.mp3"))
	for _, n := range names {
		id := strings.TrimSuffix(filepath.Base(n), ".mp3")
		l, ok := lines[id]
		if !ok {
			bad("%s is recorded and not in the list", id)
			continue
		}
		delete(lines, id)
		mp3, err := os.ReadFile(n)
		if sum := sha256.Sum256(mp3); err != nil || hex.EncodeToString(sum[:]) != l.Sum {
			bad("%s is not the recording that was checked", id)
		}
	}
	for id := range lines {
		bad("%s has no recording", id)
	}
}
