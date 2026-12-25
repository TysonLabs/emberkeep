package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Creatures in turns, shared out over places, more of them for more friends,
// and those between the notes of an order (#470).

// fightPlaces gives every place a step's creatures belong to. In a set piece
// with places for them, each belongs to its own.
func (s *Server) fightPlaces(p *player, v questView, at questSpot) []questSpot {
	out := []questSpot{at}
	if d := v.s.Defeat; d != nil {
		for _, a := range d.Also {
			if o, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), a); ok && o.in == at.in {
				out = append(out, o)
			}
		}
	}
	return out
}

// foeRoam is how far from its own place a creature of a set piece with turns
// may go, in blocks: the next turn waits on the next floor.
const foeRoam = 12.0

// placeOf gives where the i-th creature belongs.
func (f *questFight) placeOf(i int) questSpot {
	if c := f.step.Scene; c != nil && c.Waves > 1 && len(f.spots) > 0 {
		return questSpot{at: f.spots[i%len(f.spots)], reach: foeRoam}
	}
	return f.places[i%len(f.places)]
}

// forFriends adds the creatures that come for each friend in a fight to its
// turn (quest.Foe.Friends). They go away again with nobody.
func (f *questFight) forFriends(players int) {
	if f.step.Protect != nil || f.dodging() || len(f.list) == 0 {
		return
	}
	for ; f.extra < players-1; f.extra++ {
		for _, u := range slices.Clone(f.list[:min(f.base, len(f.list))]) {
			for range u.Friends {
				f.list = append(f.list, foeUp{u.Foe, u.i})
			}
		}
	}
}

// most gives the highest a keeper's count may be as a fight stands: the last
// one of a turn counts only when all of it are calm, those for friends too.
func (f *questFight) most(r *run) int {
	left := len(f.list) - f.next + len(r.foes) - len(f.cover)
	if left > 0 {
		return f.before + f.base - 1
	}
	return f.before + f.base
}

// orderFoes brings those out who hold on to the things of an order, once
// after each right one but the last. After the answer was shown nobody does.
func (s *Server) orderFoes(r *run, count int) {
	f := r.quest
	switch {
	case s.answered(r):
		f.wave, f.next = count, len(f.list)
		for _, t := range r.foes {
			s.tellThing(t, proto.Vanished{ID: t.id, At: s.now, Fade: true})
			s.removeThing(t)
			delete(f.homes, t)
		}
		r.foes = nil
	case count > f.wave && len(r.foes) == 0:
		f.wave, f.extra = count, 0
		f.list, f.next = oneByOne(f.step.Order.Foes, 0), 0
		f.base = len(f.list)
		f.forFriends(len(r.players))
		f.rest = s.now
	}
}

// answered says whether anybody in a fight was shown the answer of its step.
func (s *Server) answered(r *run) bool {
	return slices.ContainsFunc(r.players, func(p *player) bool {
		return p.q.helped && p.q.key == r.quest.q.ID+"/"+r.quest.step.ID
	})
}

// heldFast says whether creatures hold on to the things of a keeper's step.
func (s *Server) heldFast(p *player, v questView) bool {
	r := s.questFightOf(p)
	if v.s.Order == nil || len(v.s.Order.Foes) == 0 || r == nil || r.quest.q != v.q || r.quest.i != v.i || s.answered(r) {
		return false
	}
	count, on := r.left()
	return len(r.foes) > 0 || r.quest.next < len(r.quest.list) || on && count > r.quest.wave
}

// fightMarks puts the marks of a step's creatures, and says whether it did:
// at each of its places, at those of this turn, or at those who hold on to
// what the step is about.
func (s *Server) fightMarks(p *player, v questView, put func(questSpot, bool)) bool {
	switch {
	case v.s.Defeat != nil && len(v.s.Defeat.Also) > 0:
		at, ok := s.fightPlace(p, v)
		if !ok {
			return false
		}
		for _, o := range s.fightPlaces(p, v, at) {
			put(o, true)
		}
		return true
	case v.s.Order != nil && s.heldFast(p, v):
		for _, t := range s.questFightOf(p).foes {
			put(questSpot{in: t.in, at: t.pos, reach: quest.DefaultWithin}, true)
		}
		return true
	case v.s.Scene != nil && v.s.Scene.Waves > 1 && p.q.scene != nil && len(p.q.scene.stage.Foes) > 0:
		// The middle of where this turn comes up.
		spots, from := p.q.scene.stage.Foes, 0
		for _, w := range v.s.Scene.Turns() {
			if v.e.Count >= from+len(w) {
				from += len(w)
				continue
			}
			var mid [3]float64
			for i := range w {
				for k, x := range spots[(from+i)%len(spots)] {
					mid[k] += x / float64(len(w))
				}
			}
			put(questSpot{in: p.in, at: mid, reach: fightNear}, true)
			return true
		}
	}
	return false
}

// barkNext is how much later than the one before it each creature of a turn
// attacks for the first time, in seconds: they never leap all at once.
const barkNext = 1.5

// onlyBarks says whether a creature still stands where it came up, looking at
// a keeper (quest.Foe.Barks): time to read, and to see how they stand. It
// waits while its keeper is in a talk (waitOn), and no more once it is hit.
func (s *Server) onlyBarks(t *thing, p *player) bool {
	b := t.brain
	if b.barks == 0 {
		return false
	}
	if t.health < t.most || s.now >= b.barkTo {
		b.barks = 0
		return false
	}
	s.moveTo(t, t.pos, math.Atan2(p.pos[2]-t.pos[2], p.pos[0]-t.pos[0]))
	return true
}

// sameFloor says whether a creature can be bothered with a keeper: one of a
// quest's, or of a pocket on the open land (#567), never is with somebody on
// another floor.
func sameFloor(t *thing, p *player) bool {
	return t.run == nil || t.run.quest == nil && t.den() == nil || math.Abs(t.pos[1]-p.pos[1]) <= questTall
}
