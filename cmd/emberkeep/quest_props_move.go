package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// How the things of a quest move (#467, docs/quests.md "How a thing looks"):
// the server says where each is a few times a second, and here they go there
// smoothly, turn, hop, shake their head at a wrong guess, slide after who
// pulls them and lie in who carries them. Each is a body of its own
// (quest_props_body.go); what only stands there stays one mesh with the rest.

const (
	thingSnap  = 9.0  // a thing farther from where it was than this is simply there, in blocks
	thingRate  = 11.0 // how fast one catches up, in shares a second
	thingGoing = 0.3  // so long after it last moved it still goes, in seconds
	thingShake = 0.55 // how long a wrong one shakes, in seconds
	ropeLong   = 3.4  // from a keeper to what slides after them
	sneezeWide = 3.0  // the circle of a sneeze: it hurts nobody
	headHigh   = 3.4  // what is held up over the head, for all to see
)

// questMoved is what the game keeps of the things that move.
type questMoved struct {
	things map[questThing]*questMotion
	shaken map[questThing]float64 // when each last was the wrong one, by age
}

type questMotion struct {
	at    [3]float64
	yaw   float64
	to    [3]float64
	ever  bool    // it moved since it was first seen: it has a way it faces
	going float64 // when it last moved, by age
}

func (m *questMoved) shake(at questThing, age float64) {
	if at.prop == "" {
		return
	}
	if m.shaken == nil {
		m.shaken = map[questThing]float64{}
	}
	m.shaken[at] = age
}

// passThings moves the things on by dt seconds.
func (g *game) passThings(dt float64) {
	q := &g.quests
	m := &q.moved
	for at := range m.things {
		if _, ok := q.props[at]; !ok {
			delete(m.things, at)
		}
	}
	for at, then := range m.shaken {
		if q.age-then > thingShake {
			delete(m.shaken, at)
		}
	}
	o, on := g.objective()
	for key, p := range q.props {
		w := m.things[key]
		if w == nil {
			w = &questMotion{at: p.Pos, yaw: p.Yaw, to: p.Pos, going: math.Inf(-1)}
			if m.things == nil {
				m.things = map[questThing]*questMotion{}
			}
			m.things[key] = w
		}
		if p.State == proto.PropCarried {
			g.pullThing(p, w)
			continue
		}
		if far := dist(p.Pos, w.to); far > 0.01 {
			w.ever, w.going = true, q.age
			if far > thingSnap {
				w.at = p.Pos
			}
		}
		w.to = p.Pos
		k := 1 - math.Exp(-thingRate*dt)
		yaw := p.Yaw
		if k2 := &q.keyed; k2.turns && k2.thing == key && on && aimed(o.step, key.prop) {
			yaw, w.yaw = k2.yaw, k2.yaw // it turns under the keeper's own hand
		}
		w.yaw += math.Remainder(yaw-w.yaw, 2*math.Pi) * k
		for a := range w.at {
			w.at[a] += (w.to[a] - w.at[a]) * k
		}
	}
}

// pullThing keeps a thing that is carried with its keeper: on a rope behind
// them, or where they are.
func (g *game) pullThing(p proto.QuestProp, w *questMotion) {
	at, _ := g.carrierAt(p)
	if dist(at, w.to) > 0.01 {
		w.going = g.quests.age
	}
	w.to, w.ever = at, true
	if q := g.questBook().Quest(p.Quest); q == nil {
		return
	} else if l := propLook(q, p.Prop); l == nil || l.Held != questprop.Behind {
		w.at = at
		return
	}
	dx, dz := at[0]-w.at[0], at[2]-w.at[2]
	long := math.Hypot(dx, dz)
	switch {
	case long > thingSnap:
		w.at = at
	case long > ropeLong:
		w.at[0] += dx / long * (long - ropeLong)
		w.at[2] += dz / long * (long - ropeLong)
		w.yaw = math.Atan2(dz, dx)
	}
	w.at[1] = at[1]
	if g.valley != nil {
		w.at[1] = floorUnder(g.valley, w.at[0], at[1]+1.2, w.at[2])
	}
}

// carrierAt gives where the keeper who carries a thing is, and the way they
// face.
func (g *game) carrierAt(p proto.QuestProp) (at [3]float64, yaw float64) {
	if p.Who == me {
		return g.player.Pos, g.turned
	}
	if o := g.others[p.Who]; o != nil {
		return o.shown, o.turned
	}
	return p.Pos, p.Yaw
}

// thingNow says what a thing is like now, for its look.
func (g *game) thingNow(q *quest.Quest, p proto.QuestProp) questprop.Now {
	now := questprop.Now{Look: p.Look, Spot: p.Spot, Done: p.State == proto.PropDone, Step: len(q.Steps)} // once it is done
	var s *quest.Step
	if e, ok := g.quests.journal.Quest(q.ID); ok && !e.Done {
		now.Step, now.Nth = q.Step(e.Step), e.Count+1
		if now.Step >= 0 {
			s = &q.Steps[now.Step]
		}
	}
	server := g.sclock.server(g.now())
	key := questThing{p.Quest, p.Prop, p.Spot}
	chased := s != nil && s.Chase != nil && s.Chase.Prop == p.Prop
	switch w := g.quests.moved.things[key]; {
	case p.State == proto.PropCarried:
		now.State = questprop.Held
	case now.Done:
	case chased && p.Flip:
		now.State = questprop.Dizzy
	case chased && p.Until > 0:
		now.State = questprop.Warns
	case s != nil && s.Use != nil && s.Use.Prop == p.Prop && s.Use.Beat > 0 && ringReady(s.Use, p, server):
		now.State = questprop.Ready
	case w != nil && g.quests.age-w.going < thingGoing:
		now.State = questprop.Moves
	case chased && doesOf(q, p.Prop, p.Spot) == quest.DoesUnseen && g.valley != nil && floorUnder(g.valley, p.Pos[0], p.Pos[1]+0.5, p.Pos[2]) < p.Pos[1]-0.5:
		now.State = questprop.Moves // up in the air
	}
	return now
}

// ringReady says whether a press on a ring counts now. A thing that wants a
// press in time and has no ring waits for one.
func ringReady(u *quest.Use, p proto.QuestProp, server float64) bool {
	return p.Until <= 0 || server >= p.Until-u.Early() && server <= p.Until+0.2
}

// questParts gives the pieces of a thing: those that only stand there, and
// those that are a body of their own. It is false for one that is a picture.
func (g *game) questParts(p proto.QuestProp) (still []setPiece, bodies []questBody, ok bool) {
	q := g.questBook().Quest(p.Quest)
	if q == nil {
		return nil, nil, false
	}
	prop, has := q.Prop(p.Prop)
	if !has {
		return nil, nil, false
	}
	if m := questprop.Built()[prop.Model]; m != nil && len(m.Beasts) > 0 {
		return nil, nil, true // creatures of a parade (quest_march.go)
	}
	if g.ofDragon(p.Prop) {
		return nil, nil, true // drawn with it (quest_dragon.go)
	}
	now := g.thingNow(q, p)
	parts, ok := questprop.Built().Looks(q, prop.Model, now)
	if !ok {
		return nil, nil, false
	}
	key := questThing{p.Quest, p.Prop, p.Spot}
	w := g.quests.moved.things[key]
	age := g.quests.age
	calm := g.settings.ReducedMotion
	base := questBody{at: p.Pos, times: 1, turn: math.NaN()}
	loose := p.State == proto.PropCarried
	if w != nil && w.ever && p.State != proto.PropDone {
		base.at, base.turn, loose = w.at, math.Pi/2-w.yaw, true
	}
	if _, own := g.ownThing(q, p); own {
		base.turn, loose = math.Pi/2-p.Yaw, true // quest_table.go
	}
	o, on := g.objective()
	if on && o.quest == q && aimed(o.step, p.Prop) {
		yaw := p.Yaw
		if w != nil {
			yaw = w.yaw
		}
		base.turn, loose = math.Pi/2-yaw, true
	}
	if turn, is := g.quests.newts.turn(key); is {
		base.turn, loose = turn, true // it goes round with who has it on (quest_newts.go)
	}
	if then, is := g.quests.moved.shaken[key]; is && !calm {
		loose = true
		left := 1 - (age-then)/thingShake
		base.at[0] += 0.16 * left * math.Sin((age-then)*42)
	}
	if p.State == proto.PropCarried {
		if !g.carryBody(q, p, w, &base) {
			return nil, nil, true
		}
	}
	turned := !math.IsNaN(base.turn)
	for _, t := range parts {
		name := t.Piece
		if !calm {
			name = t.Shown(age)
		}
		off := [3]float64{float64(t.At[0]) * propVoxel, float64(t.At[1]) * propVoxel, float64(t.At[2]) * propVoxel}
		if !loose && t.Times <= 1 && len(t.Frames) == 0 && !questprop.IsShape(name) {
			at, turn := base.at, t.Turn
			if n := p.Spot - 1; n >= 0 && n < len(prop.Spots) && prop.Spots[n].Place.In == quest.InBuild {
				// It faces the way the door, the window or the seat does (#472).
				sin, cos := math.Sincos(p.Yaw)
				off[0], off[2] = off[0]*cos-off[2]*sin, off[0]*sin+off[2]*cos
				turn = (turn + int(math.Round(p.Yaw/(math.Pi/2)))%4 + 4) % 4
			}
			for a := range at {
				at[a] += off[a]
			}
			at[1] = g.partFloor(p, t, base.at[1], at) + off[1]
			still = append(still, setPiece{name: name, at: at, turn: turn})
			continue
		}
		b := base
		b.name = name
		b.times *= max(1, t.Times)
		b.turn = 0
		if turned && !t.Fixed {
			b.turn = base.turn
		}
		sin, cos := math.Sincos(b.turn)
		b.at[0] += cos*off[0] + sin*off[2]
		b.at[2] += cos*off[2] - sin*off[0]
		b.at[1] = g.partFloor(p, t, base.at[1], b.at) + off[1]
		b.turn -= float64(t.Turn) * math.Pi / 2
		bodies = append(bodies, b)
	}
	return still, bodies, true
}

// partFloor gives the height a part of a thing counts from: the floor its
// thing is on, or what it stands on in a Home world (questprop.Part.Floor).
func (g *game) partFloor(p proto.QuestProp, t questprop.Part, floor float64, at [3]float64) float64 {
	at[1] = floor
	home := !g.land.HasKeep() && g.at.realm == proto.Land && p.State != proto.PropCarried
	return t.Floor(g.valley, home, at, func(prop string) (float64, bool) {
		o, ok := g.quests.props[questThing{p.Quest, prop, 1}]
		return o.Pos[1], ok
	})
}

// carryBody puts a thing where its keeper has it, and is false for one that
// would only be in front of their own eyes.
func (g *game) carryBody(q *quest.Quest, p proto.QuestProp, w *questMotion, b *questBody) bool {
	at, yaw := g.carrierAt(p)
	mine := p.Who == me && !g.third
	var c *quest.Carry
	if i := g.stepIndex(q); i >= 0 {
		c = q.Steps[i].Carry
	}
	if c != nil && c.Prop != p.Prop {
		c = nil
	}
	age, calm := g.quests.age, g.settings.ReducedMotion
	sin, cos := math.Sincos(yaw)
	b.turn = math.Pi/2 - yaw
	switch l := propLook(q, p.Prop); {
	case l != nil && l.Held == questprop.Behind && w != nil:
		b.at, b.turn = w.at, math.Pi/2-w.yaw
	case c != nil && c.How == "worn":
		b.at = at
		if w != nil && age-w.going < thingGoing && !calm {
			b.at[1] += 0.45 * math.Abs(math.Sin(age*8))
		}
		return !mine // it goes up to the eyes
	case c != nil && c.How == "arms":
		b.at = [3]float64{at[0] + cos*0.8, at[1] + 1.9, at[2] + sin*0.8}
		if mine {
			b.at = [3]float64{float64(g.cam.X) + cos*2, float64(g.cam.Y) - 1.45, float64(g.cam.Z) + sin*2}
			b.times = 0.6 // to see past it
		}
		if !calm {
			b.at[1] += 0.03 * math.Sin(age*1.6) // it breathes
		}
	default:
		b.at = [3]float64{at[0], at[1] + headHigh, at[2]}
		if c != nil && c.Fitted() {
			b.roll, b.over = rollOf(c, p)
			if o, on := g.objective(); on && o.quest == q {
				if m, near := g.markNear(o, fitReach); near && p.Who == me {
					b.at, b.turn = g.fitPlace(m)
					return true // before the hole, for its keeper to see
				}
			}
		}
		return !mine
	}
	return true
}

func (g *game) stepIndex(q *quest.Quest) int {
	if e, ok := g.quests.journal.Quest(q.ID); ok && !e.Done {
		return q.Step(e.Step)
	}
	return -1
}

// rollOf gives how a thing in hand is turned from how it fits, in radians,
// and whether it is turned over.
func rollOf(c *quest.Carry, p proto.QuestProp) (roll float64, over bool) {
	return -float64(quartersOf(p.Yaw)-c.Turns) * math.Pi / 2, p.Flip != c.Flip
}

// fitPlace gives where a thing is held before the place it must fit in, and
// how it is turned to its keeper.
func (g *game) fitPlace(mark [3]float64) (at [3]float64, turn float64) {
	p := g.player.Pos
	dx, dz := p[0]-mark[0], p[2]-mark[2]
	l := math.Hypot(dx, dz)
	if l < 0.1 {
		sin, cos := math.Sincos(float64(g.cam.Yaw))
		dx, dz, l = -cos, -sin, 1
	}
	return [3]float64{mark[0] + dx/l*0.5, mark[1] + 2.6, mark[2] + dz/l*0.5}, math.Atan2(dx, dz)
}

// fitGhost gives the light in the shape that a thing in hand must be turned
// to, in the place where it goes.
func (g *game) fitGhost(out []questBody) []questBody {
	o, on := g.objective()
	if !on || o.step.Carry == nil || !o.step.Carry.Fitted() {
		return out
	}
	h, pr, ok := g.carried()
	m, near := g.markNear(o, fitReach)
	if !ok || !near || h.Prop != o.step.Carry.Prop {
		return out
	}
	at, turn := g.fitPlace(m)
	at[0] += (m[0] - at[0]) * 0.75
	at[2] += (m[2] - at[2]) * 0.75
	parts, _ := questprop.Built().Looks(o.quest, pr.Model, questprop.Now{Spot: 1})
	for _, t := range parts {
		out = append(out, questBody{name: t.Piece, at: at, turn: turn, times: 1.12, ghost: true})
	}
	return out
}

// questDangers gives the circles of the things that are about to sneeze.
func (g *game) questDangers() (out []telegraph.Telegraph) {
	o, on := g.objective()
	if !on || o.step.Chase == nil {
		return nil
	}
	server := g.sclock.server(g.now())
	for _, p := range g.quests.props {
		if p.Quest == o.quest.ID && p.Prop == o.step.Chase.Prop && !p.Flip && p.Until > server && p.Until > p.From {
			out = append(out, telegraph.Telegraph{
				Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{float32(p.Pos[0]), float32(p.Pos[1]), float32(p.Pos[2])}, Radius: sneezeWide},
				Start: g.sclock.local(p.From), WindUp: p.Until - p.From,
			})
		}
	}
	return out
}
