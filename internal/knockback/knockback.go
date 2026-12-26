// Package knockback reads data/knockback/knockback.json (#639): how far the
// basic attacks push creatures, how much each creature resists a push, and
// the poise of the strong ones: what it takes to stagger them, and for how
// long.
//
// Every number in the file is a first guess for Design and the playtest.
// The format is in "knockback/knockback.json" in docs/tooling.md. The reader
// is strict (internal/strictjson), as the other data readers are.
//
// It does not use the graphics library.
package knockback

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "knockback/knockback.json"

// version is the version of knockback.json this code reads.
const version = 1

// Tuning is a knockback.json as it is read. Each name ends in its unit.
type Tuning struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note"`
	// BasicRest is how long after a basic attack's push a creature is not
	// pushed by another basic attack, whoever's it is.
	BasicRest float64 `json:"basic_rest_s"`
	// Weapons are what each weapon type does, by its id: all of them.
	Weapons map[string]Weapon `json:"weapons"`
	Poise   Poise             `json:"poise"`
	// Ranks are what a creature stands for its rank. Creatures are what some
	// kinds stand, by their folder's name. The higher of the two counts.
	Ranks     Ranks            `json:"ranks"`
	Creatures map[string]Stand `json:"creatures"`
}

// Weapon is what a weapon's weight does.
type Weapon struct {
	Push  float64 `json:"push_blocks"` // of its basic attack
	Poise float64 `json:"poise"`       // what each of its hits drains
	// Heavy is what a heavy blow or shot drains besides: a skill, by its id,
	// or the last blow of the basic attack's combo, by the name Finisher.
	Heavy map[string]float64 `json:"heavy,omitempty"`
}

// Finisher is the last blow of a combo in Weapon.Heavy.
const Finisher = "finisher"

// Poise is what every stagger has in common.
type Poise struct {
	On      bool    `json:"on"`
	Window  float64 `json:"window_s"`        // how long a stagger lasts
	Harm    float64 `json:"harm_factor"`     // times the harm of a hit in it
	Immune  float64 `json:"immune_s"`        // how long after it nothing drains
	Refills float64 `json:"refills_after_s"` // full again after so long undrained
	// The shares of a full poise that good timing drains (#635): a perfect
	// parry, the counter after it, and a dodge roll through an attack.
	Parry   float64 `json:"parry_share"`
	Counter float64 `json:"counter_share"`
	Roll    float64 `json:"roll_share"`
}

// Ranks are the ranks a creature is of by what it drops.
type Ranks struct {
	Common  Stand `json:"common"`
	Strong  Stand `json:"strong"`
	Boss    Stand `json:"boss"`
	EndBoss Stand `json:"end_boss"`
}

// Stand is how firmly a creature stands.
type Stand struct {
	// Resists is the share of a push it does not feel: 1 is all of it.
	Resists float64 `json:"resists"`
	// Poise is what is to be drained to stagger it. 0 is no poise: it is
	// never staggered.
	Poise float64 `json:"poise"`
	// Timed is the poise of a creature with Poise 0 that only good timing
	// drains, never a hit. It does not refill while the fight goes on.
	Timed float64 `json:"timed_poise,omitempty"`
}

// Read reads a knockback.json. name is the file's name, for messages.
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
	if err := t.check(); err != nil {
		return nil, err
	}
	return t, nil
}

// in checks a range.
func in(field string, v, lo, hi float64) error {
	if !(v >= lo && v <= hi) {
		return fmt.Errorf("%s %g: want %g to %g", field, v, lo, hi)
	}
	return nil
}

// heavies gives the names a weapon's Heavy may have.
func heavies(id string) map[string]bool {
	names := map[string]bool{}
	for f := range progress.Types {
		w := combat.Of(f)
		if f.ID() != id || w == nil {
			continue
		}
		names[Finisher] = w.Finisher != "" || len(w.Steps) > 0
		for _, k := range w.Skills {
			names[k.ID] = true
		}
	}
	return names
}

// bossResists is the least a boss resists: it stands, or nearly so.
const bossResists = 0.9

// check checks what a type cannot: the names and the ranges.
func (t *Tuning) check() error {
	first := func(errs ...error) error {
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
		return nil
	}
	if err := first(
		in("basic_rest_s", t.BasicRest, 0.25, 10),
		in("poise.window_s", t.Poise.Window, 1.8, 2.5),
		in("poise.harm_factor", t.Poise.Harm, 1, 2),
		in("poise.immune_s", t.Poise.Immune, 3, 60),
		in("poise.refills_after_s", t.Poise.Refills, 1, 60),
		in("poise.parry_share", t.Poise.Parry, 0, 1),
		in("poise.counter_share", t.Poise.Counter, 0, 1),
		in("poise.roll_share", t.Poise.Roll, 0, 1),
	); err != nil {
		return err
	}
	known := map[string]bool{}
	for w := range progress.Types {
		known[w.ID()] = true
		if _, ok := t.Weapons[w.ID()]; !ok {
			return fmt.Errorf("weapons: no %q", w.ID())
		}
	}
	for _, id := range slices.Sorted(maps.Keys(t.Weapons)) {
		w := t.Weapons[id]
		if !known[id] {
			return fmt.Errorf("weapons: %q is no weapon type", id)
		}
		if err := first(in("weapons."+id+".push_blocks", w.Push, 0, 2), in("weapons."+id+".poise", w.Poise, 0, 100)); err != nil {
			return err
		}
		for _, name := range slices.Sorted(maps.Keys(w.Heavy)) {
			if !heavies(id)[name] {
				return fmt.Errorf("weapons.%s.heavy: it has no %q", id, name)
			}
			if err := in("weapons."+id+".heavy."+name, w.Heavy[name], 0, 100); err != nil {
				return err
			}
		}
	}
	stand := func(field string, s Stand, least float64) error {
		return first(in(field+".resists", s.Resists, least, 1), in(field+".poise", s.Poise, 0, 10000), in(field+".timed_poise", s.Timed, 0, 10000))
	}
	if err := first(stand("ranks.common", t.Ranks.Common, 0), stand("ranks.strong", t.Ranks.Strong, 0),
		stand("ranks.boss", t.Ranks.Boss, bossResists), stand("ranks.end_boss", t.Ranks.EndBoss, bossResists)); err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(t.Creatures)) {
		if creature.Named(id) == nil {
			return fmt.Errorf("creatures: %q is no creature", id)
		}
		if err := stand("creatures."+id, t.Creatures[id], 0); err != nil {
			return err
		}
	}
	return nil
}

// Built gives the file built into the program. The tests check that it is
// good.
var Built = sync.OnceValue(func() *Tuning {
	b, err := data.Knockback.ReadFile(File)
	if err != nil {
		panic(err)
	}
	t, err := Read(File, b)
	if err != nil {
		panic(err)
	}
	return t
})
