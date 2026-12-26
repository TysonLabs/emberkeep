// Package rack reads data/rack/rack.json (#609): the weapons on the Starter
// Weapon Rack in the courtyard, from which a new keeper takes their first.
//
// The format is in "rack/rack.json" in docs/tooling.md. The reader is strict
// (internal/strictjson), as the other data readers are.
//
// It does not use the graphics library.
package rack

import (
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

const (
	// File is where the file is, in the data folder.
	File = "rack/rack.json"
	// Places is how many weapons the rack has room for.
	Places = 4

	version = 1  // of rack.json this code reads
	maxLine = 60 // letters of a line, so it fits on a card
)

// Choice is one weapon on the rack.
type Choice struct {
	Type progress.Type
	Line string // what it does, for a child of 6
}

// file is a rack.json as it is read.
type file struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	Weapons []struct {
		Weapon string `json:"weapon"`
		Line   string `json:"line"`
	} `json:"weapons"`
}

// Read reads a rack.json and gives the weapons on the rack from left to
// right. A weapon type that is planned and not built yet (progress.Type.Built)
// is left out. name is the file's name, for messages.
func Read(name string, b []byte) ([]Choice, error) {
	c, err := read(b, progress.Type.Built)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

func read(b []byte, built func(progress.Type) bool) ([]Choice, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	var f file
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	if n := len(f.Weapons); n < 1 || n > Places {
		return nil, fmt.Errorf("weapons has %d: want 1 to %d", n, Places)
	}
	var out []Choice
	seen := map[progress.Type]bool{}
	for i, w := range f.Weapons {
		t, ok := progress.TypeByID(w.Weapon)
		switch n := utf8.RuneCountInString(w.Line); {
		case !ok:
			return nil, fmt.Errorf("weapons[%d].weapon: there is no weapon type %q", i, w.Weapon)
		case seen[t]:
			return nil, fmt.Errorf("weapons[%d].weapon: %q is on the rack twice", i, w.Weapon)
		case strings.TrimSpace(w.Line) == "" || n > maxLine:
			return nil, fmt.Errorf("weapons[%d].line has %d letters: want 1 to %d", i, n, maxLine)
		}
		if seen[t] = true; built(t) {
			out = append(out, Choice{t, w.Line})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("weapons: none of them is in the game")
	}
	return out, nil
}

// Built gives the weapons on the game's own rack. The list is shared: do not
// change it.
var Built = sync.OnceValue(func() []Choice {
	b, err := data.Rack.ReadFile(File)
	if err != nil {
		panic(err)
	}
	c, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return c
})

// Has says whether a weapon type is on the game's own rack.
func Has(t progress.Type) bool {
	for _, c := range Built() {
		if c.Type == t {
			return true
		}
	}
	return false
}
