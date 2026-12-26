package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// moodClips are the clips a creature plays for the moods that the server
// tells of it (the server's slinger.go).
var moodClips = map[int]string{
	proto.StatusGloats: "cheeky",
	proto.StatusEmpty:  "empty",
	proto.StatusPanics: "panic",
	proto.StatusDigs:   "dig",
	proto.StatusPuffed: "puffed",
	proto.StatusDazed:  "dazed",
	proto.StatusSpots:  "spots",
	proto.StatusBoasts: "boast",
}

// mood is what a creature is up to, until a server time.
type mood struct {
	what  int
	until float64
}

// hear takes a Status of the creature. The latest mood is the one it is in.
func (m *mood) hear(e proto.Status) {
	if moodClips[e.What] != "" && (e.Until > e.At || e.What == m.what) {
		m.what, m.until = e.What, e.Until
	}
}

// clip gives the clip of its mood, and how far into it the creature is at a
// server time, or nil. A clip ends as its mood does, so one who comes late
// sees the rest of it; a stance goes round until then.
func (m *mood) clip(k *creature.Kind, now float64) (*creature.Clip, float64) {
	if k == nil || !(now < m.until) {
		return nil, 0
	}
	c := k.Clips[moodClips[m.what]]
	if c == nil {
		return nil, 0
	}
	if c.Loop {
		return c, math.Mod(math.Max(now, 0), c.Length())
	}
	return c, math.Max(0, c.Length()-(m.until-now))
}

// grudgeLook is what one who got away before wears.
const grudgeLook = "grudge"

// look gives the look a creature wears, with so much of its health.
func (b *beast) look(health, most int) string {
	if b.grudge && b.kind != nil {
		if _, ok := b.kind.Looks[grudgeLook]; ok {
			return grudgeLook
		}
	}
	return b.kind.LookOf(b.staggered, health, most)
}

// batted is an acorn that a keeper sent back, from a place at a server time.
type batted struct {
	from [3]float64
	at   float64
	// big says it is his giant acorn, or what he dropped: it went off
	// towards to, and comes down on him wherever he is (slinger_tricks.go).
	big bool
	to  [3]float64
}

// lands gives when his giant acorn is back at him, in server seconds.
func (b batted) lands() float64 {
	return b.at + creature.BombHome(math.Hypot(b.from[0]-b.to[0], b.from[2]-b.to[2]))
}

// flies gives where it is on its way to a place, if it still flies.
func (b batted) flies(to [3]float64, now float64) ([3]float64, bool) {
	far := dist(b.from, to)
	if b.big || b.at <= 0 || now < b.at || !(far > 0) || (now-b.at)*creature.BatSpeed >= far {
		return to, false
	}
	at := b.from
	for i := range at {
		at[i] += (to[i] - at[i]) * (now - b.at) * creature.BatSpeed / far
	}
	return at, true
}
