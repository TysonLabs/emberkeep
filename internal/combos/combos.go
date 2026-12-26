// Package combos is what the bosses do in a fight (#635): the order of their
// single blows and combos, the wait after each, and what changes at half
// their health. It reads data/world/combos.json strictly. No graphics library
// dependency.
package combos

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is the file in data/world.
const File = "world/combos.json"

const version = 1

// The rules of every combo.
const (
	Most      = 3    // blows in one
	LeastRest = 1.2  // seconds between the last hit and the next wind-up, a Heroic boss's too
	LeastWarn = 0.65 // seconds of warning before each blow
	LeastRoar = 1.0  // seconds of the pause at half health
)

// Tuning is the file.
type Tuning struct {
	Schema int     `json:"$schema_version"`
	Note   string  `json:"note"`
	Roar   float64 `json:"roar_s"`
	Bosses []Boss  `json:"bosses"`
}

// Boss is one creature's moves, made in their order again and again: Whole
// from the start of a fight, and Half after its roar at half health.
type Boss struct {
	Creature string `json:"creature"`
	Whole    []Move `json:"whole"`
	Half     []Move `json:"half"`
}

// Move is a single blow or a combo.
type Move struct {
	// Harm multiplies the harm of each blow, or is 0 for the blow's own.
	Harm float64 `json:"harm,omitempty"`
	// Rest is how long after its last hit it stays open, in seconds: no
	// wind-up starts before that.
	Rest  float64 `json:"rest_s"`
	Steps []Step  `json:"steps"`
}

// Step is one blow.
type Step struct {
	Attack int `json:"attack"` // its number
	// After is how long after the hit of the step before its wind-up starts,
	// in seconds: where that attack is cut.
	After float64 `json:"after_s,omitempty"`
	// Delay is how much longer than its own its wind-up is, in seconds: the
	// creature waits with its blow raised.
	Delay float64 `json:"delay_s,omitempty"`
	// Aim turns it to where its target stands as its wind-up starts. Without
	// it the step goes the way of the one before.
	Aim bool `json:"aim,omitempty"`
	// Gaps puts a splash of three into the two gaps of the one before.
	Gaps bool `json:"gaps,omitempty"`
}

// Blow gives the step's attack.
func (s *Step) Blow() *creature.Attack { return creature.AttackNumbered(s.Attack) }

// Moves gives what the boss does before its half health, or after.
func (b *Boss) Moves(half bool) []Move {
	if half {
		return b.Half
	}
	return b.Whole
}

// Of gives the moves of the creature with an id, or nil.
func (t *Tuning) Of(id string) *Boss {
	if i := slices.IndexFunc(t.Bosses, func(b Boss) bool { return b.Creature == id }); i >= 0 {
		return &t.Bosses[i]
	}
	return nil
}

// HarmOf gives the harm of one of the move's blows, before its boss's power.
func (m *Move) HarmOf(a *creature.Attack) int {
	if m.Harm == 0 {
		return a.Harm
	}
	return max(1, int(math.Round(float64(a.Harm)*m.Harm)))
}

// Read reads the file strictly.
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
	if !(t.Roar >= LeastRoar && t.Roar <= 5) {
		return fmt.Errorf("roar_s: %v is not from %v to 5", t.Roar, LeastRoar)
	}
	for i := range t.Bosses {
		b := &t.Bosses[i]
		if b.Creature == "" || t.Of(b.Creature) != b {
			return fmt.Errorf("bosses[%d]: a creature is needed, once", i)
		}
		at := slices.IndexFunc(creature.Kinds, func(k *creature.Kind) bool { return k.Folder == b.Creature })
		if at < 0 {
			return fmt.Errorf("bosses[%d]: no creature is called %q", i, b.Creature)
		}
		k := creature.Kinds[at]
		for _, half := range []bool{false, true} {
			moves := b.Moves(half)
			if len(moves) == 0 || len(moves[0].Steps) != 1 {
				return fmt.Errorf("%s: its first move is a single blow", b.Creature)
			}
			if !slices.ContainsFunc(moves, func(m Move) bool { return len(m.Steps) > 1 }) {
				return fmt.Errorf("%s: it has no combo", b.Creature)
			}
			for j := range moves {
				if err := moves[j].check(); err != nil {
					return fmt.Errorf("%s: move %d: %w", b.Creature, j, err)
				}
				for _, s := range moves[j].Steps {
					if a := s.Blow(); a != k.Attack && a != k.Special && !a.Own {
						return fmt.Errorf("%s: move %d: %s is not one of its attacks", b.Creature, j, a.Name)
					}
				}
			}
		}
	}
	return nil
}

func (m *Move) check() error {
	if len(m.Steps) == 0 || len(m.Steps) > Most {
		return fmt.Errorf("it has 1 to %d steps", Most)
	}
	if m.Harm != 0 && !(m.Harm >= 0.1 && m.Harm <= 1) {
		return fmt.Errorf("harm: %v is not from 0.1 to 1", m.Harm)
	}
	var before *creature.Attack
	for i := range m.Steps {
		s := &m.Steps[i]
		a := s.Blow()
		if a == nil {
			return fmt.Errorf("step %d: no attack has the number %d", i, s.Attack)
		}
		if !(s.Delay >= 0 && s.Delay <= 1.5) || s.Delay > 0 && a.Lob == 0 && a.Hold == 0 {
			return fmt.Errorf("step %d: delay_s is 0 to 1.5, of an attack that can hold its blow raised", i)
		}
		if a.WindUp+s.Delay < LeastWarn {
			return fmt.Errorf("step %d: it warns for less than %v s", i, LeastWarn)
		}
		if s.Gaps && a != creature.Splash {
			return fmt.Errorf("step %d: only a splash of three has gaps", i)
		}
		if i == 0 && (s.After != 0 || s.Gaps) {
			return fmt.Errorf("step 0: it follows nothing")
		}
		if i > 0 && !(s.After >= 0.2 && s.After < before.RecoverEnd-before.WindUp) {
			return fmt.Errorf("step %d: after_s is from 0.2 to before the end of the attack it cuts", i)
		}
		before = a
	}
	if least := max(LeastRest, before.RecoverEnd-before.WindUp); !(m.Rest >= least && m.Rest <= 10) {
		return fmt.Errorf("rest_s: %v is not from %v to 10", m.Rest, least)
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

// Built gives the moves that are in the program.
func Built() *Tuning { return built() }
