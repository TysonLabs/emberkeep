package server

import (
	"maps"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the server does for a part of a skill that only one weapon has
// (combat.OwnPart, docs/weapons.md). It is in a file named after the
// weapon, weapon_ID.go, which puts it on the list by itself:
//
//	var _ = doesOwn("spring_boot", ownHooks{Hit: (*Server).springBoot})
//
// The server calls the hooks below; no switch, no field of Server and no
// other weapon's file changes. What a part keeps is its own type, had with
// keeps.

// ownHooks are what the server calls for one part. Leave out what the part
// does not need.
type ownHooks struct {
	// Strikes gives a blow as it starts, with what the part makes of it. It
	// is called for every blow of every keeper, whatever they hold: a friend
	// who hits harder (March!), a blow in time with the beat.
	Strikes func(s *Server, p *player, r proto.Strike, k *combat.Skill) *combat.Skill
	// Hit is the hit moment of a blow whose skill has the part. true says
	// that this is all the blow does; false lets its shot, its spot, its
	// circle or its blow happen as well, after it.
	Hit func(s *Server, p *player, b blow) bool
	// Touch is for each creature a hit of the skill reached and did not
	// beat: with its blow, its shot, its circle, its spot or its wave.
	Touch func(s *Server, p *player, t *thing, k *combat.Skill, at float64)
	// LetGo is a held skill's end (combat.Held): the button was let go, or
	// its time is over.
	LetGo func(s *Server, p *player, b blow)
	// Struck gives what is left of a creature's hit on a keeper, before
	// their ward. It is called for every keeper, whatever they hold.
	Struck func(s *Server, p *player, by *thing, harm int, at float64) int
	// Stops is a shot of a skill with the part that stopped. true says that
	// it flew on (turnShot), and that its world was told so.
	Stops func(s *Server, f *shot, when float64) bool
	// Hurts is called when a keeper's hit took harm from a creature, by any
	// keeper with any weapon: harm is what the hit had before the creature's
	// level and its glow changed it, and cause is proto's.
	Hurts func(s *Server, p *player, t *thing, harm int, at float64, cause int)
	// Asked is a keeper who pressed Use at a thing they were told of by id
	// (proto.Touch). It is called for every keeper.
	Asked func(s *Server, p *player, id int)
	// Tick is called each Tick, after the shared parts and before the
	// creatures.
	Tick func(s *Server)
	// Drop is a keeper who fell or left: what the part keeps of them goes.
	Drop func(s *Server, p *player)
}

// ownHooked holds the hooks of each part, by name.
var ownHooked = map[string]ownHooks{}

// doesOwn puts a part's hooks on the list. Call it once for a part, from a
// package variable of the weapon's file. A test holds the list to combat's.
func doesOwn(name string, h ownHooks) bool {
	if _, twice := ownHooked[name]; twice {
		panic("server: own part " + name + " is there twice")
	}
	ownHooked[name] = h
	ownOrdered = slices.Sorted(maps.Keys(ownHooked))
	return true
}

// ownOrder gives the parts in the order the server calls them: by name, so
// that a fight goes the same way every time.
func ownOrder() []string { return ownOrdered }

// ownOrdered is sorted as the parts say what they are, before any server
// runs: it is asked many times a tick.
var ownOrdered []string

// keeps gives what a part keeps on a server, a new T the first time. Two
// parts keep different types, or one shares its type with another. None of
// it is saved. Key what is a keeper's or a creature's by its pointer, and
// let it go in Drop, or when the creature is gone (Server.has).
func keeps[T any](s *Server) *T {
	for _, v := range s.parts.own {
		if t, ok := v.(*T); ok {
			return t
		}
	}
	t := new(T)
	s.parts.own = append(s.parts.own, t)
	return t
}

// ownStrikes gives a blow with what every part makes of it as it starts.
func (s *Server) ownStrikes(p *player, r proto.Strike, k *combat.Skill) *combat.Skill {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Strikes; h != nil {
			k = h(s, p, r, k)
		}
	}
	return k
}

// ownHit does the hit of a skill's own parts, and says whether one of them
// is all the blow does.
func (s *Server) ownHit(p *player, b blow) (all bool) {
	for _, name := range b.skill.OwnNames() {
		if h := ownHooked[name].Hit; h != nil && h(s, p, b) {
			all = true
		}
	}
	return all
}

func (s *Server) ownTouch(p *player, t *thing, k *combat.Skill, at float64) {
	for _, name := range k.OwnNames() {
		if h := ownHooked[name].Touch; h != nil {
			h(s, p, t, k, at)
		}
	}
}

func (s *Server) ownStruck(p *player, by *thing, harm int, at float64) int {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Struck; h != nil && harm > 0 {
			harm = h(s, p, by, harm, at)
		}
	}
	return harm
}

func (s *Server) ownStops(f *shot, when float64) bool {
	for _, name := range f.skill.OwnNames() {
		if h := ownHooked[name].Stops; h != nil && h(s, f, when) {
			return true
		}
	}
	return false
}

func (s *Server) ownHurts(p *player, t *thing, harm int, at float64, cause int) {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Hurts; h != nil {
			h(s, p, t, harm, at, cause)
		}
	}
}

func (s *Server) ownAsked(p *player, id int) {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Asked; h != nil {
			h(s, p, id)
		}
	}
}

func (s *Server) ownTick() {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Tick; h != nil {
			h(s)
		}
	}
}

func (s *Server) ownDrop(p *player) {
	for _, name := range ownOrder() {
		if h := ownHooked[name].Drop; h != nil {
			h(s, p)
		}
	}
}
