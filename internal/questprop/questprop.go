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
	// When is the state it is there in (looks.go), and Nth the only thing of
	// the step it is there for, as in "look at the third door"; 0 is all.
	When string `json:"when,omitempty"`
	Nth  int    `json:"nth,omitempty"`
	// Frames are further names, shown one after the other after Piece, and
	// Times how many times as large as it is made; 0 is once.
	Frames []string `json:"frames,omitempty"`
	Times  float64  `json:"times,omitempty"`
	// Fixed says that it stays as the thing turns, and Ray that the ray of
	// the mirrors comes from it.
	// Look is the only of its looks a thing that changes as its step goes on
	// has it in, from 1 (proto.QuestProp.Look, from 0); 0 is all of them.
	Look  int  `json:"look,omitempty"`
	Fixed bool `json:"fixed,omitempty"`
	Ray   bool `json:"ray,omitempty"`
	// Layout is the only layout of the world it is there in (#549): "old",
	// with the giant Keep, or "home". "" is both.
	Layout string `json:"layout,omitempty"`
	// Stands says what At's height is over in a Home world, whose ground is
	// not level: "ground" is the ground right under the part, "top" the
	// higher side of a ledge it lies astride of, and the id of another thing of the quest is that thing's floor. "" is the floor of
	// its own thing, as everywhere in the Old layout.
	Stands string `json:"stands,omitempty"`
}

// OnGround is Stands for a part on the ground under it, and OnTop for a low
// one that a ledge would hide.
const (
	OnGround = "ground"
	OnTop    = "top"
)

// layouts are what Layout may be.
var layouts = []string{"", "old", "home"}

// Model is how a thing looks: Here while it is still to do, or is scenery,
// and Done after. A file with no done has it look the same, and an empty one
// has it gone.
type Model struct {
	Here []Part `json:"here"`
	Done []Part `json:"done"`
	// Scenery says that it only stands there: no step asks for it, and the
	// checker of quests does not wonder at that.
	Scenery bool `json:"scenery,omitempty"`
	// Sometimes says that at some steps there is nothing of it, on purpose:
	// a light that comes and goes. Without it, that is a fault.
	Sometimes bool `json:"sometimes,omitempty"`
	// Word is what the key says of it, before its name: "Knock on". "" is
	// the word of the step.
	Word string `json:"word,omitempty"`
	// Held is how it goes with who brings it: "" as the step says, or
	// "behind" them on a rope.
	Held string `json:"held,omitempty"`
	// Own says that it is a keeper's own: it stands the way the server says,
	// with a cushion in the colours of whose it is.
	Own bool `json:"own,omitempty"`
	// Within says that it is part of what another thing already shows, and
	// has no look of its own: Here is empty then.
	Within bool `json:"within,omitempty"`
	// Beasts makes the things creatures that march for the keeper (quest 9):
	// one kind for each spot of the prop, by its folder in models/creatures.
	// Here is empty then too.
	Beasts []string `json:"beasts,omitempty"`
	// Wearer is a creature that has Here on, by its folder in
	// models/creatures. It looks at the keeper, and goes round and round
	// while the key is held on it (use.hold).
	Wearer string `json:"wearer,omitempty"`
	// Thread is a red thread that lies on the floor from place to place of
	// the Keep, to the thing, while the thing is still to do.
	Thread [][3]float64 `json:"thread,omitempty"`
}

// Models are the models, by their names.
type Models map[string]*Model

type file struct {
	Version int               `json:"$schema_version"`
	Note    string            `json:"note"`
	Models  map[string]*Model `json:"models"`
	Cues    Cues              `json:"cues,omitempty"` // cues.go
}

// Built gives the game's own models. A file that cannot be read stops the
// tests; the game draws its things as pictures then.
var Built = sync.OnceValue(func() Models {
	m, _ := Load(data.QuestProps)
	return m
})

// BuiltCues gives the game's own cues (cues.go).
var BuiltCues = sync.OnceValue(func() Cues {
	c, _ := LoadCues(data.QuestProps)
	return c
})

// Load reads every file of a folder with Dir in it. A name may be in one
// file only.
func Load(files fs.FS) (Models, error) {
	out, _, err := load(files)
	return out, err
}

// LoadCues reads the cues of the same files. A quest's are in one file only.
func LoadCues(files fs.FS) (Cues, error) {
	_, out, err := load(files)
	return out, err
}

func load(files fs.FS) (Models, Cues, error) {
	out, cues := Models{}, Cues{}
	names, err := fs.Glob(files, path.Join(Dir, "*.json"))
	if err != nil {
		return out, cues, err
	}
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			return out, cues, err
		}
		var f file
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if err := d.Decode(&f); err != nil {
			return out, cues, fmt.Errorf("%s: %w", name, err)
		}
		if f.Version != version {
			return out, cues, fmt.Errorf("%s: $schema_version is %d, not %d", name, f.Version, version)
		}
		for id, c := range f.Cues {
			if cues[id] != nil {
				return out, cues, fmt.Errorf("%s: the cues of %q are in two files", name, id)
			}
			cues[id] = c
		}
		for id, m := range f.Models {
			if out[id] != nil {
				return out, cues, fmt.Errorf("%s: there are two models %q", name, id)
			}
			if m == nil || (len(m.Here) == 0) != (m.Within || len(m.Beasts) > 0) {
				return out, cues, fmt.Errorf("%s: %s: here has no piece, and it is not within another", name, id)
			}
			for _, p := range slices.Concat(m.Here, m.Done) {
				if p.Piece == "" || p.Turn < 0 || p.Turn > 3 || p.Spot < 0 || p.Nth < 0 || p.Look < 0 || p.Times < 0 || p.Times > 16 || !slices.Contains(states, p.When) || !slices.Contains(layouts, p.Layout) {
					return out, cues, fmt.Errorf("%s: %s: %+v wants a piece, a turn from 0 to 3 and a spot from 1", name, id, p)
				}
			}
			out[id] = m
		}
	}
	return out, cues, nil
}

// Parts gives the pieces of a thing of a quest: of its model, at a spot from
// 1, done or not, while the keeper is on step n, from 0. ok is false for a
// model that is not here: it has a picture instead.
func (m Models) Parts(q *quest.Quest, model string, spot int, done bool, n int) (parts []Part, ok bool) {
	return m.Looks(q, model, Now{Spot: spot, Done: done, Step: n})
}

// Looks gives the pieces of a thing as it is now.
func (m Models) Looks(q *quest.Quest, model string, now Now) (parts []Part, ok bool) {
	is := m[model]
	if is == nil {
		return nil, false
	}
	all, spot, n := is.Here, now.Spot, now.Step
	if now.Done && is.Done != nil {
		all = is.Done
	}
	named := now.State != "" && slices.ContainsFunc(all, func(p Part) bool { return p.When == now.State })
	for _, p := range all {
		if p.Layout != "" && (p.Layout == "home") != q.IsHome() {
			continue
		}
		if named != (p.When == now.State && now.State != "") || p.When != "" && !named || p.Nth != 0 && p.Nth != now.Nth || p.Look != 0 && p.Look != now.Look+1 {
			continue
		}
		if p.Spot != 0 && p.Spot != spot || p.From != "" && n < q.Step(p.From) || p.Until != "" && n >= q.Step(p.Until) {
			continue
		}
		parts = append(parts, p)
	}
	return parts, true
}
