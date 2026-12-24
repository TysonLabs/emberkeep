package main

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// The things of a quest that are made of pieces (#467, internal/questprop):
// they stand still where they are, in the light of the place. A thing with
// no model is a picture that turns, and so is what a keeper carries
// (quest_mark.go).

// questPieces gives the pieces of a thing, as the step its keeper is on has
// it, and false for one that is a picture.
func (g *game) questPieces(p proto.QuestProp) ([]setPiece, bool) {
	q := g.questBook().Quest(p.Quest)
	if q == nil || p.State == proto.PropCarried {
		return nil, false
	}
	prop, ok := q.Prop(p.Prop)
	if !ok {
		return nil, false
	}
	n := len(q.Steps) // once it is done
	if e, ok := g.quests.journal.Quest(q.ID); ok && !e.Done {
		n = q.Step(e.Step)
	}
	parts, ok := questprop.Built().Parts(q, prop.Model, p.Spot, p.State == proto.PropDone, n)
	if !ok {
		return nil, false
	}
	out := make([]setPiece, 0, len(parts))
	for _, t := range parts {
		at := p.Pos
		for a := range at {
			at[a] += float64(t.At[a]) * propVoxel
		}
		out = append(out, setPiece{name: t.Piece, at: at, turn: t.Turn})
	}
	return out, true
}

// questWants says whether a step has something to do with a prop: only that
// shines, and not the scenery.
func questWants(s *quest.Step, prop string) bool {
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
		at := p.Pos
		if p.State == proto.PropCarried {
			switch o := g.others[p.Who]; {
			case p.Who == me:
				at = g.player.Pos
			case o != nil:
				at = o.shown
			}
			at[1] += 3.4 // held up over the head, for all to see
		}
		if math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) > questThingSeen {
			continue
		}
		if p.State == proto.PropCarried && p.Who == me && !g.third {
			continue // it would be in front of the eyes
		}
		if pieces, ok := g.questPieces(p); ok {
			out.pieces = append(out.pieces, pieces...)
			if on && p.State == proto.PropHere && p.Quest == o.quest.ID && slices.ContainsFunc(g.openSteps(o), func(s *quest.Step) bool { return questWants(s, p.Prop) }) {
				out.wanted = append(out.wanted, at)
			}
			continue
		}
		out.things = append(out.things, questThingShown{art: g.thingArt(p), at: at, yaw: p.Yaw, done: p.State == proto.PropDone})
	}
}
