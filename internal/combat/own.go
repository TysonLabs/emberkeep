package combat

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// A part of a skill that only one weapon has is that weapon's own (#469,
// docs/weapons.md). Its data is under "own" in the skill, by the part's
// name, and a Twist changes it as any other field:
//
//	"own": {"spring_boot": {"blocks": 4}}
//
// The weapon's own file here, weapon_ID.go, says what is in it and checks
// it, and puts it on the list by itself:
//
//	var _ = OwnPart("spring_boot", springBoot{})
//
// The server's half is in internal/server/weapon_ID.go. No list, no
// switch and no other weapon's file changes.

// Part is a weapon's own part of a skill: a struct with JSON names.
type Part interface {
	// Check gives what is wrong with its numbers. at is where it is, for
	// the message.
	Check(at string) error
	// Scaled gives a copy with its harm and its heals changed, for the
	// keeper's levels and gear. Do not change the part itself.
	Scaled(harm, heal func(int) int) Part
}

// EarlyPart is a Part that does something before its clip's hit. SpentAt gives
// how long after the blow began that is, in seconds: from then on a blow that
// is given up has cost its wait (Skill.SpentAt).
type EarlyPart interface {
	Part
	SpentAt(s *Skill) float64
}

// SpentAt gives how long after a blow began it has done something, in
// seconds: at its clip's hit, or sooner for a skill with an EarlyPart. A blow
// given up before that costs no wait.
func (s *Skill) SpentAt() float64 {
	at := s.Act.HitTime()
	for _, o := range s.own {
		if e, ok := o.part.(EarlyPart); ok {
			at = min(at, e.SpentAt(s))
		}
	}
	return at
}

type ownNamed struct {
	name string
	part Part
}

// ownParts reads each part there is, by name.
var ownParts = map[string]func(json.RawMessage) (Part, error){}

// OwnPart puts a weapon's own part on the list, under a name of a to z and
// _ that no other part has. Call it once, from a package variable of the
// weapon's file. like is a value of the part's type.
func OwnPart[T Part](name string, like T) bool {
	if !skillID.MatchString(name) || ownParts[name] != nil {
		panic("combat: own part " + name + " is there twice, or is not 3 to 32 of a to z and _")
	}
	ownParts[name] = func(b json.RawMessage) (Part, error) {
		v := like
		err := strictjson.Decode(b, &v)
		return v, err
	}
	return true
}

// Own gives a skill's own part of a type, and whether it has one.
func Own[T Part](s *Skill) (T, bool) {
	var none T
	if s == nil {
		return none, false
	}
	for _, o := range s.own {
		if v, ok := o.part.(T); ok {
			return v, true
		}
	}
	return none, false
}

// OwnNames gives the names of a skill's own parts, in order.
func (s *Skill) OwnNames() (names []string) {
	for _, o := range s.own {
		names = append(names, o.name)
	}
	return names
}

// OwnParts gives the names of every own part there is, in order.
func OwnParts() []string { return slices.Sorted(maps.Keys(ownParts)) }

func readOwn(at string, file map[string]json.RawMessage) (out []ownNamed, err error) {
	for _, name := range slices.Sorted(maps.Keys(file)) {
		at := at + ".own." + name
		read := ownParts[name]
		if read == nil {
			return nil, fmt.Errorf("%s: there is no such part: the parts are %s", at, strings.Join(OwnParts(), ", "))
		}
		p, err := read(file[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", at, err)
		}
		if err := p.Check(at); err != nil {
			return nil, err
		}
		out = append(out, ownNamed{name, p})
	}
	return out, nil
}
