// Package duel reads data/duel/duel.json (#635): how hard keepers hit each
// other in a friendly duel, how long a round may last, and what a skill that
// stops a creature does to a rival.
//
// The format is in "duel/duel.json" in docs/tooling.md. The reader is strict
// (internal/strictjson), as the other data readers are. It does not use the
// graphics library.
package duel

import (
	"fmt"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "duel/duel.json"

// version is the version of duel.json this code reads.
const version = 1

// Tuning is a duel.json as it is read. Each name ends in its unit.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	// HarmShare is the share of a hit's harm that a rival takes. Weapons are
	// tuned against creatures: this one number makes them fit for a duel.
	HarmShare float64 `json:"harm_share"`
	// Round is the longest a round lasts. Then the side with more health
	// left wins.
	Round float64 `json:"round_s"`
	Slow  Slow    `json:"slow"`
}

// Slow is what a stop, a freeze, a pin, a sleep, a push or a slowing ground
// does to a rival: a short slow, and then a rest in which none takes hold.
type Slow struct {
	Share float64 `json:"share"` // of their speed
	Most  float64 `json:"most_s"`
	Rest  float64 `json:"rest_s"` // from the end of one to the next
}

// Read reads a duel.json, by the name to say in an error.
func Read(name string, b []byte) (*Tuning, error) {
	t, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func read(b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, err
	}
	for _, v := range []struct {
		name        string
		is, low, hi float64
	}{
		{"harm_share", t.HarmShare, 0.05, 2},
		{"round_s", t.Round, 20, 300},
		{"slow.share", t.Slow.Share, 0.3, 1},
		{"slow.most_s", t.Slow.Most, 0, 2},
		{"slow.rest_s", t.Slow.Rest, 1, 30},
	} {
		if !(v.is >= v.low && v.is <= v.hi) {
			return nil, fmt.Errorf("%s %v: want %v to %v", v.name, v.is, v.low, v.hi)
		}
	}
	return t, nil
}

// Built gives the built-in numbers.
var Built = sync.OnceValue(func() *Tuning {
	b, err := data.Duel.ReadFile(File)
	if err != nil {
		panic(err)
	}
	t, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return t
})
