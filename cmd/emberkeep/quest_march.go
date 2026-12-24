package main

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A parade (#470, quest 9): the things of a prop whose model names creatures
// (questprop.Model.Beasts) are drawn as those creatures. On a step that is
// done in so many presses one more comes with each, and marches on the spot
// with its eyes on the keeper. On a step where the prop follows the keeper
// they walk behind, two by two. At each flag they bow, and a brambleback
// rolls over by mistake. They are no foes: nobody can hit them.

const (
	marchPace  = 2.6 // how fast they lift their feet on the spot, in blocks a second
	marchAside = 0.9 // how far from the middle of the line each of a pair walks
	marchGrow  = 0.5 // how long one takes to come out of the grass, in seconds
	bowLong    = 0.9
	bowDeep    = 0.35 // how much of its height a bow takes
)

// marcher is one of the parade, from frame to frame.
type marcher struct {
	anim   creature.Animator
	stance rig.Stance
	age    float64    // since it came
	at     [3]float64 // where it was in the last frame
	aside  float64
}

// march is the parade.
type march struct {
	them map[questThing]*marcher
	step string  // what the last frame's step was, and how much of it was done
	done int     //
	bow  float64 // seconds since the last flag
}

// marches says whether one of a prop of creatures is there yet: with each
// press one more comes, and all of them walk behind the keeper.
func marches(s *quest.Step, prop string, spot, count int) bool {
	if s.Use != nil && s.Use.Beat > 0 {
		return spot <= count
	}
	return slices.ContainsFunc(s.People, func(p quest.Person) bool { return p.Prop == prop && p.Follows })
}

// parade gives the bodies of those who march, dt seconds on.
func (g *game) parade(dt float64) (out []*figure.Figure) {
	m := &g.quests.march
	o, on := g.objective()
	if !on || g.busy() || !(dt >= 0) {
		m.them = nil
		return nil
	}
	e, _ := g.quests.journal.Quest(o.quest.ID)
	m.bow += dt
	flag := m.step == o.step.ID && e.Count > m.done && o.step.Go != nil
	if flag {
		m.bow = 0
	}
	m.step, m.done = o.step.ID, e.Count
	keys := slices.SortedFunc(maps.Keys(g.quests.props), func(a, b questThing) int { return cmp.Or(cmp.Compare(a.prop, b.prop), a.spot-b.spot) })
	now := map[questThing]*marcher{}
	for _, key := range keys {
		pr, ok := o.quest.Prop(key.prop)
		if !ok || key.quest != o.quest.ID {
			continue
		}
		look := questprop.Built()[pr.Model]
		if look == nil || key.spot > len(look.Beasts) || !marches(o.step, key.prop, key.spot, e.Count) {
			continue
		}
		w := m.them[key]
		if w == nil {
			w = &marcher{anim: creature.Animator{Kind: creature.Named(look.Beasts[key.spot-1])}, at: g.quests.props[key].Pos}
		}
		now[key] = w
		if f := g.marcherNow(w, key, g.quests.props[key], o.step, flag, dt); f != nil {
			out = append(out, f)
		}
	}
	m.them = now
	return out
}

func (g *game) marcherNow(w *marcher, key questThing, p proto.QuestProp, s *quest.Step, flag bool, dt float64) *figure.Figure {
	k := w.anim.Kind
	body := modelOf(k)
	if body == nil {
		return nil
	}
	at, yaw, side, pace := p.Pos, math.Atan2(g.player.Pos[2]-p.Pos[2], g.player.Pos[0]-p.Pos[0]), 0.0, marchPace
	if thing := g.quests.moved.things[key]; thing != nil && s.Use == nil {
		at, yaw, side = thing.at, thing.yaw, marchAside
		if key.spot%2 == 0 {
			side = -side
		}
		if dt > 0 {
			pace = max(pace, min(12, math.Hypot(at[0]-w.at[0], at[2]-w.at[2])/dt))
		}
	}
	w.at = at
	w.age += dt
	w.aside += (side - w.aside) * (1 - math.Exp(-3*dt))
	if flag && k.Folder == "brambleback" {
		w.anim.StartAttack() // by mistake
	}
	w.anim.Advance(creature.Input{Forward: pace}, dt)
	stance, lift := w.anim.Stance(w.stance)
	w.stance = stance
	squash := w.anim.Squash()
	if b := g.quests.march.bow; b < bowLong {
		squash *= 1 - bowDeep*math.Sin(b/bowLong*math.Pi)
	}
	sin, cos := math.Sincos(yaw)
	return &figure.Figure{
		Model: body,
		X:     float32(at[0] - sin*w.aside), Y: float32(at[1]), Z: float32(at[2] + cos*w.aside),
		Yaw: float32(yaw), Stance: stance, Lift: lift, Squash: float32(squash), Sun: 1,
		Scale: float32(max(0.05, eased(w.age/marchGrow))),
	}
}
