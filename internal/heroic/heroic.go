// Package heroic reads world/heroic.json (#635): which bosses of the open land
// have a Heroic challenge, and how much harder it makes them. See
// "world/heroic.json" in docs/tooling.md.
//
// It does not use the graphics library.
package heroic

import (
	"fmt"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "world/heroic.json"

// version is the version of heroic.json this code reads.
const version = 1

// LeastWarning is the shortest least_warning_s there may be: what a keeper of
// 6 years can still answer (docs/design.md, rule 5: 650 ms in the Spring tier).
const LeastWarning = 0.65

// Tuning is a heroic.json as it is read.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	// These multiply the boss's own: its whole health, its hits' harm, its
	// rest between two attacks and the warning before a hit.
	Health  float64 `json:"health"`
	Harm    float64 `json:"harm"`
	Wait    float64 `json:"wait"`
	Warning float64 `json:"warning"`
	// Least is the shortest warning Heroic makes, in seconds.
	Least  float64 `json:"least_warning_s"`
	Bosses []Boss  `json:"bosses"`
}

// Boss is a boss with a Heroic challenge.
type Boss struct {
	Creature string `json:"creature"` // its id, also in the save and on the wire
	Name     string `json:"name"`
	Zone     string `json:"zone"`
	Site     string `json:"site"` // the role of its site (package encounter)
}

// Boss gives the boss of a creature's id, or nil.
func (t *Tuning) Boss(id string) *Boss {
	if i := slices.IndexFunc(t.Bosses, func(b Boss) bool { return b.Creature == id }); i >= 0 {
		return &t.Bosses[i]
	}
	return nil
}

// WindUp gives the Heroic warning of an attack that has windUp seconds.
func (t *Tuning) WindUp(windUp float64) float64 {
	return min(windUp, max(t.Least, windUp*t.Warning))
}

// Read reads a heroic.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := t.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func (t *Tuning) check() error {
	for _, v := range []struct {
		field     string
		v, lo, hi float64
	}{
		{"health", t.Health, 1, 5},
		{"harm", t.Harm, 1, 3},
		{"wait", t.Wait, 0.5, 1},
		{"warning", t.Warning, 0.5, 1},
		{"least_warning_s", t.Least, LeastWarning, 2},
	} {
		if !(v.v >= v.lo && v.v <= v.hi) {
			return fmt.Errorf("%s %g: want %g to %g", v.field, v.v, v.lo, v.hi)
		}
	}
	if len(t.Bosses) == 0 || len(t.Bosses)*4 > feats.MaxBests {
		return fmt.Errorf("bosses: %d of them, want 1 to %d", len(t.Bosses), feats.MaxBests/4)
	}
	for i, b := range t.Bosses {
		if b.Creature == "" || b.Name == "" || b.Zone == "" || b.Site == "" {
			return fmt.Errorf("bosses[%d]: a creature, a name, a zone and a site are needed", i)
		}
		if t.Boss(b.Creature) != &t.Bosses[i] {
			return fmt.Errorf("bosses[%d]: %q is there twice", i, b.Creature)
		}
	}
	return nil
}

var built = sync.OnceValue(func() *Tuning {
	b, err := data.World.ReadFile(File)
	if err != nil {
		panic(err)
	}
	t, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return t
})

// Built gives the tuning the game is built with. It is shared: do not change it.
func Built() *Tuning { return built() }
