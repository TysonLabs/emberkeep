package main

import (
	"maps"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What shows on a keeper who is healed (#606): a sky ring with a plus at
// their feet that goes with them, and over another keeper "+n". The player's
// own +n is by the health bar (learnMended).

// mendRing is how long the ring shows, in seconds, and mendWide its radius in
// blocks.
const (
	mendRing = 0.6
	mendWide = 0.9
)

// showMended shows a heal on the keeper who had it. The small heals of healing
// ground make no ring: that has one of its own.
func (g *game) showMended(e proto.Mended) {
	if e.Heal <= 0 {
		return
	}
	at, _, ok := g.standsAt(e.Who)
	if !ok {
		return
	}
	if e.Heal >= mendShows {
		now := g.sclock.server(g.now())
		keep := g.blowSpots[:0]
		for _, s := range g.blowSpots {
			if s.seed != mendSeed || s.who != e.Who { // one at a time
				keep = append(keep, s)
			}
		}
		g.blowSpots = append(keep, blowSpot{look: spotLook{at: at, radius: mendWide, heal: true, friend: friend(e.Who)},
			who: e.Who, seed: mendSeed, from: now, until: now + mendRing, follow: true, ride: true})
	}
	if e.Who == me {
		return
	}
	if g.mended == nil {
		g.mended = map[int]*seen{}
	}
	t := g.mended[e.Who]
	if t == nil {
		t = &seen{struck: neverHit}
		g.mended[e.Who] = t
	}
	if len(t.marks) == maxMarks {
		t.marks = t.marks[1:]
	}
	t.pos = at
	t.marks = append(t.marks, mark{harm: e.Heal, heal: true, side: nextSide(t.marks)})
}

// mendShows is the least heal that shows a ring, and mendSeed the seed of the
// rings, which no blow has.
const (
	mendShows = 8
	mendSeed  = 0
)

// markedThings gives the things numbers rise from: the enemies, and the
// friends who were healed (below 0, by their numbers).
func (g *game) markedThings() map[int]*seen {
	if len(g.mended) == 0 {
		return g.things
	}
	out := maps.Clone(g.things)
	if out == nil {
		out = map[int]*seen{}
	}
	for who, t := range g.mended {
		if at, _, ok := g.standsAt(who); ok {
			t.pos = at
			out[-who] = t
		}
	}
	return out
}

// ageMended lets time pass for the numbers over friends.
func (g *game) ageMended(dt float64) {
	for who, t := range g.mended {
		keep := t.marks[:0]
		for _, m := range t.marks {
			if m.age += dt; m.age < markTime {
				keep = append(keep, m)
			}
		}
		if t.marks = keep; len(keep) == 0 {
			delete(g.mended, who)
		}
	}
}

// drawMendOrb draws the Ember Censer's Hearth-Mend (#606): a sky ball with a
// cream heart, and a plus when it flies to a friend. Its sparkles are the
// ability effect hearth_mend.
func drawMendOrb(s shotLook) {
	at := v3(s.at)
	orb(at, 0.17, 8, 10, partCream)
	if s.mends {
		box(at, 0.7, 0.13, 0.13, ui.Sky)
		box(at, 0.13, 0.7, 0.13, ui.Sky)
		box(at, 0.13, 0.13, 0.7, ui.Sky)
	}
	orb(at, 0.3, 8, 10, faint(ui.Sky, 110))
}
