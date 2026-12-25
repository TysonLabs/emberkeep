package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
)

// clipEffects looks through the folder's clips for effects and cues at a
// bone (docs/animation.md) that its effect files, or the built-in ones, do
// not have. Whether a clip is good otherwise is for its own reader to say.
func (v *validation) clipEffects() {
	files := os.DirFS(v.dir)
	names, err := impact.ReadClipEffects(files)
	if err != nil {
		return // the effect file is a problem already: the run fails
	}
	_ = fs.WalkDir(files, "animation", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(file) != ".json" {
			return nil
		}
		b, err := fs.ReadFile(files, file)
		if err != nil {
			return nil // its reader says so
		}
		var clip struct {
			Events []struct{ VFX, Cue string }
		}
		if json.Unmarshal(b, &clip) != nil {
			return nil
		}
		for i, e := range clip.Events {
			say := func(what, name string, have []string) {
				v.problems = append(v.problems, fmt.Sprintf("%s: event %d: there is no %s %q: %s", v.path(file), i+1, what, name, strings.Join(have, ", ")))
			}
			if e.VFX != "" && !slices.Contains(names.VFX, e.VFX) {
				say("effect", e.VFX, names.VFX)
			}
			if e.Cue != "" && !slices.Contains(names.Cues, e.Cue) {
				say("look for the cue", e.Cue, names.Cues)
			}
		}
		return nil
	})
}
