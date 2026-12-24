// Package questprop says how the things of the quests look (#467): a prop's
// model, in a quest file, is a name in data/questprops, and the name is a
// list of pieces (data/pieces), each at its own place. It draws nothing. See
// docs/quests.md, "How a thing looks".
package questprop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Dir is where the files are, in package data: one for each set of quests.
const Dir = "questprops"

// version is the files' $schema_version.
const version = 1

// Part is one piece of a thing.
type Part struct {
	// Piece is its name in data/pieces.
	Piece string `json:"piece"`
	// At is where its anchor is, in voxels from the thing's place: 16 to a
	// block. Turn is how many quarters it is turned.
	At   [3]int `json:"at,omitempty"`
	Turn int    `json:"turn,omitempty"`
	// Spot is the only spot of the prop it is at, 0 for all of them.
	Spot int `json:"spot,omitempty"`
	// From is the step of the quest it is there from, and Until the step it
	// is gone at. "" is from the start, and to the end.
	From  string `json:"from,omitempty"`
	Until string `json:"until,omitempty"`
}

// Model is how a thing looks: Here while it is still to do, or is scenery,
// and Done after. A file with no done has it look the same, and an empty one
// has it gone.
type Model struct {
	Here []Part `json:"here"`
	Done []Part `json:"done"`
	// Scenery says that it only stands there: no step asks for it, and the
	// checker of quests does not wonder at that.
	Scenery bool `json:"scenery,omitempty"`
}

// Models are the models, by their names.
type Models map[string]*Model

type file struct {
	Version int               `json:"$schema_version"`
	Note    string            `json:"note"`
	Models  map[string]*Model `json:"models"`
}

// Built gives the game's own models. A file that cannot be read stops the
// tests; the game draws its things as pictures then.
var Built = sync.OnceValue(func() Models {
	m, _ := Load(data.QuestProps)
	return m
})

// Load reads every file of a folder with Dir in it. A name may be in one
// file only.
func Load(files fs.FS) (Models, error) {
	out := Models{}
	names, err := fs.Glob(files, path.Join(Dir, "*.json"))
	if err != nil {
		return out, err
	}
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			return out, err
		}
		var f file
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if err := d.Decode(&f); err != nil {
			return out, fmt.Errorf("%s: %w", name, err)
		}
		if f.Version != version {
			return out, fmt.Errorf("%s: $schema_version is %d, not %d", name, f.Version, version)
		}
		for id, m := range f.Models {
			if out[id] != nil {
				return out, fmt.Errorf("%s: there are two models %q", name, id)
			}
			if m == nil || len(m.Here) == 0 {
				return out, fmt.Errorf("%s: %s: here has no piece", name, id)
			}
			for _, p := range slices.Concat(m.Here, m.Done) {
				if p.Piece == "" || p.Turn < 0 || p.Turn > 3 || p.Spot < 0 {
					return out, fmt.Errorf("%s: %s: %+v wants a piece, a turn from 0 to 3 and a spot from 1", name, id, p)
				}
			}
			out[id] = m
		}
	}
	return out, nil
}

// Parts gives the pieces of a thing of a quest: of its model, at a spot from
// 1, done or not, while the keeper is on step n, from 0. ok is false for a
// model that is not here: it has a picture instead.
func (m Models) Parts(q *quest.Quest, model string, spot int, done bool, n int) (parts []Part, ok bool) {
	is := m[model]
	if is == nil {
		return nil, false
	}
	all := is.Here
	if done && is.Done != nil {
		all = is.Done
	}
	for _, p := range all {
		if p.Spot != 0 && p.Spot != spot || p.From != "" && n < q.Step(p.From) || p.Until != "" && n >= q.Step(p.Until) {
			continue
		}
		parts = append(parts, p)
	}
	return parts, true
}
