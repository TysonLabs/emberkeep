package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The weapon skills' own effects (#371 S5, docs/skills.md): each skill of
// levels 2 to 8 plays its own effect from data/effects/abilities.json,
// on top of the gold and sky shapes that show what it reaches. Every game
// is told of the same shots, spots, blows, shields, wards and holds, so
// every keeper sees the same effects.

// The effects' names in abilities.json.
const (
	shieldRaise   = "shield_raise"
	emberWard     = "ember_ward"
	snareVines    = "snare"
	meteorFall    = "meteor_fall"
	fireballBurst = "fireball_burst"

	sanctuaryPulse = "sanctuary_pulse" // the skill, and its effect (#606)
)

// skillLook names a skill's own effects, by the part of the skill each
// shows. An empty name keeps the family's own (shotAbility, spotAbility)
// or shows nothing.
type skillLook struct {
	shot   string // its shot in flight
	spot   string // its placed circle or strip
	burst  string // where its shot bursts (a Spot with Patch, #371 S4)
	around string // its circle round the body, at the hit
	move   string // its dash, from its start to its end
	fall   string // its cast: what falls on the circle until it lands
	pin    string // an enemy its shot holds (Pinned)
	// rounds says that its circle round the body is drawn by its weapon's
	// drawSpot, which has it by family and skill (#469).
	rounds bool
	// ride says that its dash is drawn too, by its weapon's drawSpot: what
	// the keeper rides on (#469).
	ride bool
}

// skillLooks are the skills' looks, by skill id: the first four weapons'
// here, and a later one's from its own file (lookAs). A data
// folder's skill with another id plays its family's effects.
var skillLooks = map[string]skillLook{
	"shield_bang":    {around: "shield_bang"},
	"spin_slash":     {around: "spin_slash"},
	"shield_charge":  {move: "shield_charge"},
	"leap_back":      {move: "leap_back"},
	"volley":         {shot: "volley"},
	"triple_shot":    {shot: "triple_shot"},
	"piercing_arrow": {shot: "piercing_arrow"},
	"snare_arrow":    {pin: snareVines},
	"fire_ring":      {around: "fire_ring"},
	"arcane_nova":    {around: "arcane_nova"},
	"flame_line":     {spot: "flame_line"},
	"fireball":       {shot: "fireball", burst: fireballBurst},
	"meteor":         {spot: "meteor", fall: meteorFall},
	"warm_glow":      {spot: "warm_glow"},
	"ember_shield":   {spot: "ember_shield"},
	"drowsy_smoke":   {spot: "drowsy_smoke"},
	"rekindle":       {spot: "rekindle"},
	sanctuaryPulse:   {around: sanctuaryPulse},
}

// lookOf gives the look of the skill at a place in a family's weapon (1
// the signature; 0, the basic attack, and a place out of range have none).
func lookOf(f progress.Type, place int) skillLook {
	if place < 1 {
		return skillLook{}
	}
	if s := combat.Of(f).Pick(place); s != nil {
		return skillLooks[s.ID]
	}
	return skillLook{}
}

// pinSeen is an enemy a Snare Arrow holds, until a server time.
type pinSeen struct{ until float64 }

// learnPinned keeps a hold the server tells of (#371 S5): the vines show
// round the enemy until its end, or until it is gone.
func (g *game) learnPinned(e proto.Pinned) {
	if !finite(e.Until) {
		return
	}
	if g.pins == nil {
		g.pins = map[int]pinSeen{}
	}
	g.pins[e.Thing] = pinSeen{until: e.Until}
}

// pinsAt gives the vines of the enemies held at a server moment, and
// forgets the holds over or of things gone. Each is an effect alone: no
// shape is drawn.
func (g *game) pinsAt(now float64) []spotLook {
	var out []spotLook
	for id, p := range g.pins {
		t := g.things[id]
		if t == nil || now >= p.until {
			delete(g.pins, id)
			continue
		}
		if g.ownPeg(id) {
			continue // a later weapon shows the hold its own way (#469)
		}
		out = append(out, spotLook{at: t.pos, radius: snareRadius, id: id, ability: snareVines, fxOnly: true})
	}
	return out
}

// snareRadius is the radius of the ring of vines round a held enemy's
// feet, in blocks.
const snareRadius = 1.1

// dashLook follows a keeper's dash with its own effect (#371 S5: Shield
// Charge's dust, Leap Back's puffs), from the blow's start to the dash's
// end, in every game.
func (g *game) dashLook(who int, seed uint32, at [3]float64, yaw float64, s *combat.Skill) {
	g.rocketLook(who, seed, at, s)
	g.twistDash(who, seed, at, yaw, s) // #481
	if s == nil || s.Move == nil {
		return
	}
	name := skillLooks[s.ID].move
	if name == "" {
		return
	}
	from := g.sclock.server(g.now())
	look := spotLook{at: at, radius: 1, yaw: yaw, id: int(seed), ability: name, fxOnly: true,
		friend: g.faint(who), level: g.weaponLevel(who, g.familyOf(who))}
	if skillLooks[s.ID].ride {
		look.family, look.fxOnly, look.patch = laterFamily(s.ID), false, true
	}
	g.blowSpots = append(g.blowSpots, blowSpot{look: look,
		who: who, seed: seed, from: from, until: from + s.Move.Seconds, follow: true, ride: true})
}

// handNear gives where a keeper's shield hand is, near enough for a glint
// or sparks: ahead of the chest the way they face.
func handNear(at [3]float64, yaw float64) [3]float64 {
	sin, cos := math.Sincos(yaw)
	return [3]float64{at[0] + cos*0.7, at[1] + 1.3, at[2] + sin*0.7}
}

// fallFrom is where a falling star starts, over its circle: high, and to
// one side, the same in every game.
var fallFrom = [3]float64{-4, 20, -2}

// fallAnchor gives where Meteor's falling star is at a share u (0 to 1)
// of its cast: from fallFrom over the circle down to its middle.
func fallAnchor(at [3]float64, u float64) impact.Anchor {
	u = math.Max(0, math.Min(1, u))
	left := 1 - u
	return impact.Anchor{
		At:    [3]float64{at[0] + fallFrom[0]*left, at[1] + fallFrom[1]*left, at[2] + fallFrom[2]*left},
		Dir:   [3]float64{-fallFrom[0], -fallFrom[1], -fallFrom[2]},
		Width: 1.5,
	}
}
