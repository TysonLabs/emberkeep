package main

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The things of a quest that are made of pieces (#467, internal/questprop):
// they stand where they are, in the light of the place, and those that move
// are bodies of their own (quest_props_move.go). A thing with no model is a
// picture that turns (quest_mark.go).

// questWants says whether a step has something to do with a prop: only that
// shines, and not the scenery.
func questWants(s *quest.Step, prop string) bool {
	if s.Use != nil && s.Use.Aim == prop && prop != "" {
		return true // a mirror to turn
	}
	if s.Follow != nil && s.Follow.Prop == prop && prop != "" {
		return true // it leads the way (#473)
	}
	act, _ := stepAct(s, prop)
	return act != 0 || s.Use != nil && s.Use.Prop == prop ||
		s.Scene != nil && s.Scene.Mends != nil && s.Scene.Mends.Prop == prop // to mend (#468)
}

// questThings puts the things of the quests in what is shown this frame.
func (g *game) questThings(out *questShown) {
	o, on := g.objective()
	// In one order, so that the same pieces are the same mesh.
	keys := slices.SortedFunc(maps.Keys(g.quests.props), func(a, b questThing) int {
		return cmp.Or(cmp.Compare(a.quest, b.quest), cmp.Compare(a.prop, b.prop), a.spot-b.spot)
	})
	for _, key := range keys {
		p := g.quests.props[key]
		p.Pos = g.glides(key, p) // one that walks (quest_people.go)
		at := p.Pos
		if w := g.quests.moved.things[key]; w != nil {
			at = w.at
		}
		if p.State == proto.PropCarried {
			at, _ = g.carrierAt(p)
		}
		far := math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z))
		if far > questThingSeen*starsSeen {
			continue
		}
		if pieces, bodies, ok := g.questParts(p); ok {
			for _, b := range bodies {
				if far <= questThingSeen*math.Max(1, math.Min(starsSeen, b.times)) {
					out.bodies = append(out.bodies, b)
				}
			}
			if far > questThingSeen {
				continue
			}
			out.pieces = append(out.pieces, pieces...)
			if on && p.State == proto.PropHere && p.Quest == o.quest.ID && slices.ContainsFunc(g.openSteps(o), func(s *quest.Step) bool { return questWants(s, p.Prop) }) {
				out.wanted = append(out.wanted, at)
			}
			continue
		}
		if far > questThingSeen || p.State == proto.PropCarried && p.Who == me && !g.third {
			continue // it would be in front of the eyes
		}
		if p.State == proto.PropCarried {
			at[1] += headHigh
		}
		out.things = append(out.things, questThingShown{art: g.thingArt(p), at: at, yaw: p.Yaw, done: p.State == proto.PropDone})
	}
	out.bodies = g.fitGhost(out.bodies)
	out.rays = g.questRays()
}

// starsSeen is how many times as far as the others a thing made larger is
// drawn at most.
const starsSeen = 3
