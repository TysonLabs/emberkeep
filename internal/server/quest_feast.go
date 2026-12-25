package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The song, the dragon and the feast (#473): group C of
// docs/quests/needs-2.5.md owns this file. Nothing here knows a quest: a
// thing that is there for some keepers only (quest.Spot.When), going softly
// (quest.Go.Quiet), a keeper's own chair in the Great Hall, and going up to
// supper with no quest.

// isFor says whether something is there for a keeper: for what they have
// done themselves, and for what the friends who are with them have.
func (s *Server) isFor(p *player, w *quest.When) bool {
	return w.Holds(p.journal) || slices.ContainsFunc(partyOf(p), func(o *player) bool {
		return o != p && o.here && o.in == p.in && w.Holds(o.journal)
	})
}

// --- Going softly ---

// onTiptoe says whether a keeper is where nobody has a weapon out: on a step
// that is walked on tiptoe, or in a set piece that has one.
func (s *Server) onTiptoe(p *player) bool {
	if c := p.q.scene; c != nil {
		q := s.questBook().Quest(c.quest)
		return q != nil && q.Hushed(c.id)
	}
	v, ok := s.current(p)
	return ok && v.s.Go != nil && v.s.Go.Quiet && p.isWhere(v)
}

// goSoftly puts the weapon away of a keeper who comes in with it out.
func (s *Server) goSoftly(p *player) {
	if p.fighting && s.onTiptoe(p) {
		s.stance(p, false)
		p.out = append(p.out, proto.Stanced{Who: p.number})
	}
}

// --- The hall ---

// cameIn says whether one of the cast took their seat in a scene the quest of
// the hall a keeper is in has had already: they stay, also after a closed
// game, and do not come in twice.
func (s *Server) cameIn(p *player, who string) bool {
	c := p.q.scene
	v, ok := s.view(p, c.quest)
	if !ok || !slices.Contains(v.q.Rewards.Seats, who) {
		return false
	}
	for i := range v.q.Steps[:v.i] {
		if sc := v.q.Steps[i].Scene; sc != nil && sc.ID == c.id {
			return true
		}
	}
	return false
}

// ownSeat is the lasting thing that is a keeper's chair in the hall, and
// chairProp the prop of the quest which gives it.
const (
	ownSeat   = "own_seat"
	chairProp = "keeper_chair"
)

// giving gives the quest that opens a lasting thing, or nil.
func (s *Server) giving(id string) *quest.Quest {
	for _, q := range s.questBook().Quests {
		if slices.Contains(q.Rewards.Opens, id) {
			return q
		}
	}
	return nil
}

// chairApart is how far a chair stands from the next, in blocks, and chairMid
// how far the first two do: the Old Keeper sits between them.
const (
	chairApart = 3.0
	chairMid   = 15.0
)

// chairFrom gives where a keeper's chair stands from the first one, and the
// way it looks: in one row at the head of the hall, before the Old Keeper's
// place, to the left and the right in turn, and down the hall.
func chairFrom(number int) (by [3]float64, yaw float64) {
	k := max(number-1, 0)
	by[0] = -chairApart * float64(k/2)
	if k%2 == 1 {
		by[0] = chairMid + chairApart*float64(k/2)
	}
	return by, math.Pi / 2
}

// ownChair moves the chair of the quest that gives one to where this keeper's
// own is: friends sit down side by side.
func (s *Server) ownChair(p *player, q *quest.Quest, prop string, e *proto.QuestProp) {
	if prop != chairProp || !slices.Contains(q.Rewards.Opens, ownSeat) {
		return
	}
	by, yaw := chairFrom(p.number)
	for a := range by {
		e.Pos[a] += by[a]
	}
	e.Yaw = yaw
}

// hallOf gives the set piece of the hall at supper a quest plays in, and the
// first place of the chairs in it.
func (s *Server) hallOf(q *quest.Quest) *quest.Stage {
	for i := range q.Steps {
		if st := s.questBook().Stage(q.SceneOf(i)); st != nil && st.Seats {
			return st
		}
	}
	return nil
}

// ownSeats gives the chairs of all keepers who have their own, in the hall at
// supper and in the Great Hall itself: everybody sees them, also of those who
// are away.
func (s *Server) ownSeats(p *player) (out []proto.QuestProp) {
	if c := p.q.scene; p.in != proto.Land && (c == nil || !c.stage.Seats) {
		return nil
	}
	if !slices.ContainsFunc(s.players, func(o *player) bool { return slices.Contains(o.journal.Opens, ownSeat) }) {
		return nil
	}
	q := s.giving(ownSeat)
	if q == nil {
		return nil
	}
	pr, _ := q.Prop(chairProp)
	hall := s.hallOf(q)
	if len(pr.Spots) == 0 || pr.Spots[0].Place.At == nil || hall == nil {
		return nil
	}
	first := hall.At(*pr.Spots[0].Place.At)
	if p.in == proto.Land {
		if hall.Copy == nil || hall.Copy.Of != quest.InKeep || !s.land.HasKeep() {
			return nil
		}
		x, y, z := s.land.KeepOrigin()
		for a, v := range [3]int{x, y, z} {
			first[a] += float64(v + hall.Copy.From[a])
		}
	}
	for _, o := range s.players {
		if !slices.Contains(o.journal.Opens, ownSeat) {
			continue
		}
		e := proto.QuestProp{Quest: q.ID, Prop: chairProp, Spot: len(pr.Spots) + o.number, State: proto.PropDone, Who: o.number}
		by, yaw := chairFrom(o.number)
		for a := range by {
			e.Pos[a] = first[a] + by[a]
		}
		e.Yaw = yaw
		out = append(out, e)
	}
	return out
}

// --- Up to supper ---

// supperReach is how near the stair lantern a keeper goes up from, in blocks.
const supperReach = 6.0

// supperWay gives the way up to the hall: that of the quest which opened it.
func (s *Server) supperWay(p *player) (at questSpot, hall *quest.Stage) {
	q := s.giving("supper_any_time")
	if q == nil {
		return at, nil
	}
	for i := range q.Steps {
		m, st := q.Steps[i].Marker, s.questBook().Stage(q.SceneOf(i))
		if m == nil || st == nil || !st.Seats {
			continue
		}
		if at, ok := s.questPlace(p, q, "", *m); ok {
			return at, st
		}
	}
	return at, nil
}

// goToSupper takes a keeper at the stair lantern up to the Hall at supper,
// with no quest, and says whether they were there. Friends of the party who
// are up there are at the same table.
func (s *Server) goToSupper(p *player) bool {
	at, hall := s.supperWay(p)
	if hall == nil || p.q.scene != nil || at.in != p.in || !isNear(p.pos, at.at, supperReach) ||
		s.questFightOf(p) != nil || s.sparring(p) || len(p.q.talks) > 0 {
		return false
	}
	if v, ok := s.current(p); ok && v.q.SceneOf(v.i) == hall.ID {
		p.q.left = "" // their step is up there: they are in it at the next look
		return true
	}
	if !s.stageReady(hall) {
		p.q.pendingSupper = true
		return true
	}
	p.q.pendingSupper = false
	var c *questScene
	for _, o := range partyOf(p) {
		if x := o.q.scene; o != p && x != nil && x.supper && x.id == hall.ID {
			c = x
			break
		}
	}
	if c == nil {
		s.runs++
		c = &questScene{in: sceneBase + s.runs, id: hall.ID, stage: hall, w: s.stageWorld(hall), started: s.now, supper: true}
		s.questScenesOn = append(s.questScenesOn, c)
	}
	s.enterStage(p, c, hall.Start, 0)
	return true
}

// supping says whether a keeper is up at supper, and keeps them in the hall.
// They go home as from any set piece. Who follows a quest whose step is there is
// in that step's scene instead.
func (s *Server) supping(p *player) bool {
	if p.q.pendingSupper {
		p.q.pendingSupper = false
		s.useLasting(p, "supper_any_time")
	}
	c := p.q.scene
	if c == nil || !c.supper {
		return false
	}
	if v, ok := s.current(p); ok && v.q.SceneOf(v.i) == c.id && len(p.q.talks) == 0 {
		// The step they follow is in this very hall: it goes on, and they stay
		// where they stand.
		at, yaw := p.pos, p.yaw
		s.enterScene(p, v, c.id)
		s.putIn(p, p.q.scene, at, yaw)
		return false
	}
	p.q.key, p.q.walk = "", nil
	s.takeLink(p, c)
	if fellOut(p, c) {
		s.putIn(p, c, c.stage.Start.At, c.stage.Start.Yaw*math.Pi/180)
	}
	return true
}
