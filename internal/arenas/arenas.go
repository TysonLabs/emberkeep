// Package arenas reads world/arenas.json (#670): how the arenas of bosses
// close, open and look. See "world/arenas.json" in docs/tooling.md.
//
// It does not use the graphics library.
package arenas

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "world/arenas.json"

// version is the version of arenas.json this code reads.
const version = 1

// Tuning is an arenas.json as it is read. Times are in seconds, lengths in
// blocks.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	// Retry is how long after a knockout a keeper is up at the fog gate, when
	// nobody inside is up.
	Retry float64 `json:"retry_s"`
	// GateOut is how far outside the edge the gate is. A keeper's last safe
	// ground is their gate when it is within GateNear of the edge.
	GateOut  float64 `json:"gate_out"`
	GateNear float64 `json:"gate_near"`
	// Enter is how far inside the edge a keeper is in the arena.
	Enter float64 `json:"enter"`
	// Calm is how long the edge stays open after a boss is whole again, and
	// Idle how long a fight goes on with no blow either way.
	Calm float64 `json:"calm_s"`
	Idle float64 `json:"idle_s"`
	// Wall is how high the edge is drawn, and Looks its colours, by the
	// boss's creature id.
	Wall  float64           `json:"wall"`
	Looks map[string]Colour `json:"looks"`
}

// Colour is a "#RRGGBB".
type Colour [3]uint8

// UnmarshalText reads a "#RRGGBB".
func (c *Colour) UnmarshalText(b []byte) error {
	if len(b) != 7 || b[0] != '#' {
		return fmt.Errorf("colour %q: want #RRGGBB", b)
	}
	n, err := strconv.ParseUint(string(b[1:]), 16, 32)
	if err != nil {
		return fmt.Errorf("colour %q: want #RRGGBB", b)
	}
	*c = Colour{uint8(n >> 16), uint8(n >> 8), uint8(n)}
	return nil
}

// muted says whether a colour is soft, and not one of danger's: strong
// colours, and those that are red before all else, are the enemies'.
func (c Colour) muted() bool {
	hi, lo := max(c[0], c[1], c[2]), min(c[0], c[1], c[2])
	return hi-lo <= 80 && c[0] <= max(c[1], c[2])
}

// Read reads an arenas.json. name is the file's name, for messages.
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
		{"retry_s", t.Retry, 1, 12},
		{"gate_out", t.GateOut, 0.5, 6},
		{"gate_near", t.GateNear, 2, 24},
		{"enter", t.Enter, 0.2, 1}, // "Try again" puts them 1.5 blocks inside a room
		{"calm_s", t.Calm, 1, 10},
		{"idle_s", t.Idle, 20, 300},
		{"wall", t.Wall, 0.5, 4},
	} {
		if !(v.v >= v.lo && v.v <= v.hi) {
			return fmt.Errorf("%s %g: want %g to %g", v.field, v.v, v.lo, v.hi)
		}
	}
	for id, c := range t.Looks {
		if !c.muted() {
			return fmt.Errorf("looks: %s: want a muted colour with no more red than green or blue: orange and red are danger's", id)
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
