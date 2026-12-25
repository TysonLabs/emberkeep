package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The things of a quest. Each keeper has their own: what one takes, carries
// or lights is so for them, and for the friends who share the step, and for
// nobody else. A thing in hand is of the moment: whoever leaves with one in
// hand finds it at its place again.

const (
	questArm   = 5.0 // how near a thing must be to take or use it, in blocks
	questThrow = 6.0 // how far from the keeper a thing may be put down
	hopNear    = 4.0 // a thing that hops away does so when a keeper is this near
	hopFar     = 4.0 // how far it hops
	hopMost    = 3   // and how often: then it is out of breath
	hopRest    = 0.6 // seconds between two hops
)

// questHand is the thing a keeper carries.
type questHand struct {
	questThing
	// turn is how many quarters it is turned, and flip that it is upside
	// down (quest_turn.go).
	turn int
	flip bool
}

// questHop is a thing that hops away from a keeper.
type questHop struct {
	at   [3]float64
	yaw  float64
	n    int
	next float64
}

// stepUse is what a step does with a prop.
type stepUse int

const (
	propIdle    stepUse = iota
	propTaken           // found, or caught: it is away after
	propBrought         // carried or matched: it is where it goes after
	propUsed            // used where it is, and done after
	propAimed           // a mirror, that is turned (quest_aim.go)
	propLed             // leads the way, and waits at its end after (quest_trail.go)
	propLit             // lit as a keeper comes to its place, and stays lit (quest_trail.go)
)

// uses says what a step does with a prop, and for a thing that is brought
// where to.
func uses(st *quest.Step, prop string) (stepUse, quest.Place) {
	switch {
	case st.Find != nil && st.Find.Prop == prop, st.Chase != nil && st.Chase.Prop == prop:
		return propTaken, quest.Place{}
	case st.Carry != nil && st.Carry.Prop == prop:
		return propBrought, st.Carry.To
	case st.Use != nil && st.Use.Prop == prop, st.Order != nil && st.Order.Prop == prop:
		return propUsed, quest.Place{}
	case st.Use != nil && st.Use.Aim == prop && prop != "":
		return propAimed, quest.Place{}
	case st.Scene != nil && st.Scene.Mends != nil && st.Scene.Mends.Prop == prop:
		return propUsed, quest.Place{} // mended where it stands (quest_mends.go)
	case st.Follow != nil && st.Follow.Prop == prop && prop != "":
		return propLed, quest.Place{}
	case st.Go != nil && st.Go.Lights == prop && prop != "":
		return propLit, quest.Place{}
	case st.Match != nil:
		for _, m := range st.Match.Pairs {
			if m.Prop == prop {
				return propBrought, m.To
			}
		}
	}
	return propIdle, quest.Place{}
}

// questProps gives every thing of a quest there is for a keeper in the world they
// are in: those of the step they look at, what earlier steps left, and what
// no step touches. What only a later step wants is not there yet.
func (s *Server) questProps(p *player, v questView) []proto.QuestProp {
	var out []proto.QuestProp
	for i := range v.q.Props {
		pr := &v.q.Props[i]
		v := v.about(pr.ID) // of steps in any order, the one that wants it
		if s.ofTheKeep(pr) {
			continue // the Keep has one (quest_keep.go)
		}
		if moved, is := s.peopleProps(p, v, pr); is {
			out = append(out, moved...)
			continue
		}
		// The step that says how it is: this one, else the last before it
		// that did something with it.
		k, use, to := -1, propIdle, quest.Place{}
		later := false
		for j := range v.q.Steps {
			u, t := uses(&v.q.Steps[j], pr.ID)
			switch {
			case u == propIdle:
			case v.s.AnyOrder == "" && j <= v.i || v.q.Past(v.e, j) || opened(v.q, v.e, j):
				k, use, to = j, u, t
			default:
				later = true
			}
		}
		if use == propIdle && later {
			continue
		}
		scene := v.q.SceneOf(v.i)
		if k >= 0 {
			scene = v.q.SceneOf(k)
		}
		for n := 1; n <= len(pr.Spots); n++ {
			if !s.isFor(p, pr.Spots[n-1].When) {
				continue // quest_feast.go
			}
			t := questThing{v.q.ID, pr.ID, n}
			e := proto.QuestProp{Quest: t.quest, Prop: t.prop, Spot: n}
			here, ok := s.questPlace(p, v.q, scene, pr.Spots[n-1].Place)
			e.Pos = here.at
			if use == propLed || use == propLit {
				if s.trailProp(p, v, k, use, scene, &e, &here, &ok) && ok && here.in == p.in {
					out = append(out, e)
				}
				continue
			}
			s.ownChair(p, v.q, pr.ID, &e)
			if use == propIdle || v.over(k) {
				// Scenery, or what an earlier step left.
				switch {
				case use == propTaken:
					continue
				case use == propBrought:
					if n > v.q.Steps[k].Of() || v.q.Steps[k].Match != nil && n > 1 {
						continue
					}
					here, ok = s.brought(p, v.q, scene, to, n+v.q.Steps[k].Shares(pr.ID))
					e.State, e.Pos = proto.PropDone, here.at
				case use == propUsed:
					if o := v.q.Steps[k].Order; o == nil || slices.Contains(o.Spots, n) {
						e.State = proto.PropDone
					}
				}
				if ok && here.in == p.in {
					out = append(out, e)
				}
				continue
			}
			done := slices.Contains(v.e.Marks, pr.Mark(n)) || s.isMended(p, v, pr.ID, n)
			switch {
			case v.s.Chase != nil && runaways(v):
				if done || !s.runawayAt(p, v, n, &e) {
					continue
				}
				here.in, ok = p.in, true
			case v.s.Chase != nil:
				if n > 1 || p.q.walk == nil || p.q.walk.key != v.key() {
					continue
				}
				here, ok = questSpot{in: p.q.walk.in}, true
				e.Pos, e.Yaw = p.q.walk.pos, p.q.walk.yaw
			case v.s.Match != nil && n > 1:
				continue
			case done && use == propTaken:
				continue
			case done && use == propBrought:
				here, ok = s.brought(p, v.q, scene, to, n+v.s.Shares(pr.ID))
				e.State, e.Pos = proto.PropDone, here.at
			case done:
				e.State = proto.PropDone
			case p.q.hand != nil && p.q.hand.questThing == t:
				here, ok = questSpot{in: p.in}, true
				e.State, e.Who, e.Pos = proto.PropCarried, p.number, p.pos
				e.Yaw, e.Flip = float64(p.q.hand.turn)*math.Pi/2, p.q.hand.flip
			default:
				if o := s.carrier(p, v, t); o != nil {
					here, ok = questSpot{in: p.in}, true
					e.State, e.Who, e.Pos = proto.PropCarried, o.number, o.pos
				} else if at, down := p.q.dropped[t]; down {
					here, ok = questSpot{in: p.in}, true
					e.Pos = at
				} else if h := p.q.hops[t]; h != nil {
					here, ok = questSpot{in: p.in}, true
					e.Pos, e.Yaw = h.at, h.yaw
				} else if v.s.Match != nil && s.hadBefore(v, pr.ID) {
					// It came along: it waits by the place it goes to.
					here, ok = s.brought(p, v.q, scene, to, 2+v.s.Shares(pr.ID))
					e.Pos = here.at
				}
				if !s.moreProp(p, v, pr, n, &e) {
					continue // quest_more.go
				}
			}
			if ok && here.in == p.in {
				if sp := pr.Spots[n-1].Place; sp.In == quest.InBuild && e.Yaw == 0 {
					e.Yaw = here.yaw
				}
				out = append(out, e)
			}
		}
	}
	return out
}

// brought gives where the n-th thing brought to a place is: beside those
// before it, so that none stand in one another.
func (s *Server) brought(p *player, q *quest.Quest, scene string, to quest.Place, n int) (questSpot, bool) {
	at, ok := s.questPlace(p, q, scene, to)
	if n > 1 {
		a := float64(n) * 2.4
		at.at[0] += math.Cos(a) * 1.2
		at.at[2] += math.Sin(a) * 1.2
	}
	return at, ok
}

// carrier gives the friend who shares a keeper's step and has one of its
// things in hand, or nil.
func (s *Server) carrier(p *player, v questView, t questThing) *player {
	if c := v.s.Carry; c != nil && c.How == "worn" {
		return nil // there is one for each keeper
	}
	for _, o := range partyOf(p) {
		if o.q.hand != nil && o.q.hand.questThing == t && s.shares(p, o, v) {
			return o
		}
	}
	return nil
}

// thingAt gives one of a quest's things as a keeper sees it.
func (s *Server) thingAt(p *player, v questView, prop string, spot int) (proto.QuestProp, bool) {
	for _, e := range s.questProps(p, v) {
		if e.Prop == prop && e.Spot == spot {
			return e, true
		}
	}
	return proto.QuestProp{}, false
}

// propRequest does something with one of a quest's things, if it may be done.
func (s *Server) propRequest(p *player, r proto.PropAct) {
	if !quest.IDOK(r.Quest) || !quest.IDOK(r.Prop) || !finite(r.At[0], r.At[1], r.At[2]) {
		return
	}
	if !s.doProp(p, r) {
		s.refuseQuest(p, r.Quest)
	}
}

func (s *Server) doProp(p *player, r proto.PropAct) bool {
	v, ok := s.view(p, r.Quest)
	if !ok || p.down {
		return false
	}
	v = v.about(r.Prop) // of steps in any order, the one that wants it
	t := questThing{r.Quest, r.Prop, r.Spot}
	if did, ok := s.doMore(p, v, r); ok {
		return did // quest_more.go
	}
	if r.Act == proto.PropPut {
		return p.q.hand != nil && p.q.hand.questThing == t && isNear(p.pos, r.At, questThrow) && s.putDown(p, v)
	}
	if r.Act != proto.PropTake && r.Act != proto.PropUse {
		return false
	}
	// One of the cast is caught as a thing is.
	if c := v.s.Chase; c != nil && r.Prop == c.Who {
		return s.caught(p, v)
	}
	e, ok := s.thingAt(p, v, r.Prop, r.Spot)
	if !ok || e.State != proto.PropHere || !isNear(p.pos, e.Pos, questArm) {
		return false
	}
	use, _ := uses(v.s, r.Prop)
	switch {
	case v.s.Chase != nil && use == propTaken:
		return s.caught(p, v)
	case use == propTaken:
		return s.credit(p, v, quest.Did{What: quest.DidTake, Prop: r.Prop, Spot: r.Spot}) != quest.Nothing
	case use == propBrought && r.Act == proto.PropTake:
		if p.q.hand != nil {
			s.dropThing(p) // one thing at a time
		}
		p.q.hand = &questHand{questThing: t}
		delete(p.q.dropped, t)
		delete(p.q.hops, t)
		if p.q.key == v.key() {
			p.q.idle = 0
		}
		return true
	case use == propUsed:
		if v.s.Use != nil && (v.s.Use.Hit != nil && !p.q.helped || v.s.Use.Calls) {
			return false // it wants a blow, or its key held (quest_lantern.go)
		}
		if s.heldFast(p, v) {
			return false // somebody holds on to it (quest_fight.go)
		}
		return s.credit(p, v, quest.Did{What: quest.DidUse, Prop: r.Prop, Spot: r.Spot}) != quest.Nothing
	}
	return false
}

// dropThing puts what a keeper carries down where they stand: they could walk
// there, so they can come back for it.
func (s *Server) dropThing(p *player) {
	if p.q.hand == nil {
		return
	}
	if p.q.dropped == nil {
		p.q.dropped = map[questThing][3]float64{}
	}
	p.q.dropped[p.q.hand.questThing] = s.onFloor(p.in, p.pos, 8)
	p.q.hand = nil
}

// putDown puts what a keeper carries down: where it goes, in the place of
// another, which sends it back to its own, or on the ground.
func (s *Server) putDown(p *player, v questView) bool {
	if s.deliver(p, v) {
		return true
	}
	if s.offPlace(p, v) {
		s.wrongGuess(p, v, p.q.hand.prop, p.q.hand.spot) // it wants turning, and stays in hand
		return true
	}
	if v.s.Match != nil {
		for _, m := range v.s.Match.Pairs {
			at, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), m.To)
			if ok && at.in == p.in && isNear(p.pos, at.at, at.reach) {
				h := *p.q.hand
				p.q.hand = nil // it is at its own place again
				s.wrongGuess(p, v, h.prop, h.spot)
				return true
			}
		}
	}
	s.dropThing(p)
	return true
}

// deliver brings what a keeper carries where it goes, if they are there.
func (s *Server) deliver(p *player, v questView) bool {
	h := p.q.hand
	if h == nil || h.quest != v.q.ID {
		return false
	}
	use, to := s.bringTo(v, h.prop)
	if use != propBrought {
		return false
	}
	if on, given := s.giveRound(p, v, to); on {
		return given || len(p.q.talks) > 0 // it stays in hand while one of them speaks
	}
	if !s.isAt(p, v, to) || !s.fitsIn(p, v) {
		return false
	}
	p.q.hand = nil
	return s.credit(p, v, quest.Did{What: quest.DidBring, Prop: h.prop, Spot: h.spot}) != quest.Nothing
}

// questThings moves the things of one of a keeper's quests on: what they
// carry gets where it goes, and what hops hops.
func (s *Server) questThings(p *player, v questView) {
	if h := p.q.hand; h != nil && h.quest == v.q.ID {
		v := v.about(h.prop)
		use, _ := uses(v.s, h.prop)
		pr, _ := v.q.Prop(h.prop)
		if use != propBrought || slices.Contains(v.e.Marks, pr.Mark(h.spot)) {
			p.q.hand = nil // the step is over, or a friend brought it
		} else if !p.down && s.deliver(p, v) {
			return
		}
	}
	if p.down {
		return
	}
	for _, pr := range v.q.Props {
		use, _ := uses(v.s, pr.ID)
		if use != propTaken && use != propBrought || v.s.Chase != nil {
			continue
		}
		for n, sp := range pr.Spots {
			if sp.Does != "hops_away" || p.q.helped && p.q.key == v.key() {
				continue
			}
			t := questThing{v.q.ID, pr.ID, n + 1}
			if h := p.q.hops[t]; h != nil && (h.n >= hopMost || s.now < h.next) {
				continue
			}
			if _, down := p.q.dropped[t]; down {
				continue
			}
			e, ok := s.thingAt(p, v, pr.ID, n+1)
			if ok && e.State == proto.PropHere && isNear(p.pos, e.Pos, hopNear) {
				s.hopAway(p, t, e.Pos)
			}
		}
	}
}

// hopAway makes a thing hop away from a keeper, to a floor it can be fetched
// from. With no room to hop it stays, and is out of breath sooner.
func (s *Server) hopAway(p *player, t questThing, from [3]float64) {
	if p.q.hops == nil {
		p.q.hops = map[questThing]*questHop{}
	}
	h := p.q.hops[t]
	if h == nil {
		h = &questHop{at: from}
		p.q.hops[t] = h
	}
	h.n++
	h.next = s.now + hopRest
	away := math.Atan2(from[2]-p.pos[2], from[0]-p.pos[0])
	for _, turn := range [...]float64{0, 0.7, -0.7, 1.4, -1.4} {
		if to, ok := s.stepTo(p.in, from, away+turn, hopFar); ok {
			h.at, h.yaw = to, away+turn
			return
		}
	}
}

// stepTo walks a way from a place, a block up or down at a step, and gives
// where it ends; false when a wall or a drop is in the way.
func (s *Server) stepTo(in int, from [3]float64, yaw, far float64) ([3]float64, bool) {
	sin, cos := math.Sincos(yaw)
	at := from
	for gone := 0.0; gone < far; gone += 0.5 {
		x, z := at[0]+cos*0.5, at[2]+sin*0.5
		y, ok := int(math.Round(at[1])), false
		for _, dy := range [...]int{0, 1, -1} {
			if s.standsIn(in, int(math.Floor(x)), y+dy, int(math.Floor(z))) {
				at, ok = [3]float64{x, float64(y + dy), z}, true
				break
			}
		}
		if !ok {
			return from, false
		}
	}
	return at, true
}

// --- Things that want a blow ---

const (
	questGirth = 1.0 // half the width of a thing, for a blow: forgiving
	partReach  = 4.0 // how far one of the shared skill parts reaches a thing
)

// questStrike is a keeper's blow landing: every thing on its ground that
// wants one like it is used.
func (s *Server) questStrike(p *player, b blow) {
	if !s.hitting(p) {
		return
	}
	in := func(a combat.Area) func([3]float64) bool {
		return func(at [3]float64) bool { return a.Inside([3]float64{at[0], a.At[1], at[2]}, questGirth) }
	}
	var on func([3]float64) bool
	at := p.pos
	switch sk := b.skill; {
	case sk.Shot != nil:
		return // questShot
	case sk.Spot != nil:
		g := &spot{skill: sk, at: b.point, yaw: b.yaw}
		if sk.Spot.AtSelf || sk.Spot.Strip != nil {
			g.at = p.pos
		}
		at, on = g.at, in(g.area())
	case sk.Around > 0:
		on = in(combat.Area{Form: combat.Circle, At: p.pos, Radius: sk.Around})
	case sk.Guard != nil:
		return
	case sk.Move != nil:
		if sk.Move.Back {
			return
		}
		at = b.from
		on = in(combat.Area{Form: combat.Strip, At: b.from, Length: sk.Move.Blocks, Width: sk.Act.Wide, Facing: b.yaw})
	default:
		on = func(at [3]float64) bool {
			return combat.Lands(sk.Shape(), b.reach, p.pos, b.yaw, [3]float64{at[0], p.pos[1], at[2]}, questGirth)
		}
		if b.n > 0 {
			// A skill of the shared parts has a ground of its own (parts.go):
			// near is good enough for a pot.
			lands := on
			on = func(at [3]float64) bool { return lands(at) || flat(p.pos, at) <= partReach }
		}
	}
	s.struck(p, b.family.ID(), b.n, b.drawn, func(e [3]float64) bool { return math.Abs(e[1]-at[1]) <= questTall && on(e) })
}

// questShot is a step of a shot's way: the things it passes that want one
// like it.
func (s *Server) questShot(f *shot, from, to [3]float64, wide float64) {
	if f.by.in != f.in || f.step != f.by.q.key || !s.hitting(f.by) {
		return
	}
	s.struck(f.by, f.family.ID(), f.n, f.drawn, func(e [3]float64) bool { _, ok := shotPasses(from, to, e, wide); return ok })
}

// shotPasses gives where a shot's way comes nearest to a quest's thing, as a
// share of it, and whether it hits the thing there: forgiving, up and down
// most of all.
func shotPasses(from, to, e [3]float64, wide float64) (float64, bool) {
	dx, dz := to[0]-from[0], to[2]-from[2]
	k := 0.0
	if l := dx*dx + dz*dz; l > 1e-12 {
		k = max(0, min(1, ((e[0]-from[0])*dx+(e[2]-from[2])*dz)/l))
	} else if dy := to[1] - from[1]; dy != 0 {
		k = max(0, min(1, (e[1]-from[1])/dy))
	}
	return k, math.Hypot(from[0]+dx*k-e[0], from[2]+dz*k-e[2]) <= questGirth+wide && math.Abs(e[1]-from[1]-(to[1]-from[1])*k) <= questTall/2
}

// questMet gives where a shot's way first comes to a thing the keeper's step
// wants shot, as a share of it, and changes nothing (#505).
func (s *Server) questMet(f *shot, from, to [3]float64) (first float64, ok bool) {
	if !s.hitting(f.by) {
		return 0, false
	}
	for _, v := range s.views(f.by) {
		if v.s.Use == nil || v.s.Use.Hit == nil || !f.by.q.helped && !v.s.Use.Hit.Is(f.family.ID(), f.n, f.drawn) {
			continue
		}
		for _, e := range s.questProps(f.by, v) {
			if e.Prop != v.s.Use.Prop || e.State != proto.PropHere {
				continue
			}
			if at, met := shotPasses(from, to, e.Pos, f.skill.Shot.Width/2); met && (!ok || at < first) {
				first, ok = at, true
			}
		}
	}
	return first, ok
}

// hitting says whether a keeper is on a step that wants blows: the quick way
// out for every other blow and shot.
func (s *Server) hitting(p *player) bool {
	for _, v := range s.views(p) {
		if v.s.Use != nil && v.s.Use.Hit != nil {
			return true
		}
	}
	return s.questFightOf(p).covers() != nil
}

// struck uses each thing a blow of a weapon's skill is on, if it is the blow
// the step wants. After the answer was shown any blow is.
func (s *Server) struck(p *player, weapon string, skill int, drawn float64, on func([3]float64) bool) {
	s.coverFoes(p, weapon, skill, drawn, on) // quest_cover.go
	for _, v := range s.views(p) {
		if v.s.Use == nil || v.s.Use.Hit == nil {
			continue
		}
		h := v.s.Use.Hit
		if !p.q.helped && !h.Is(weapon, skill, drawn) {
			continue
		}
		for _, e := range s.questProps(p, v) {
			if e.Prop == v.s.Use.Prop && e.State == proto.PropHere && on(e.Pos) {
				p.q.drawn = drawn
				s.credit(p, v, quest.Did{What: quest.DidUse, Prop: e.Prop, Spot: e.Spot})
				p.q.drawn = 0
			}
		}
	}
}
