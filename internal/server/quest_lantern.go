package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A lesson's lantern (#467, #485): the one of a set piece whose quest has a
// step that calls the Old Keeper (quest.Use.Calls). It is the party's lantern
// of a fight (lantern.go), with the same key, and it is he who comes
// (giant.go). Only what fills it is another thing: each job of the quest
// before that step lights an equal part of it. It is worked out from the
// step, so nothing of it is saved, and a keeper who comes back finds it as
// full as it was.

// A lesson's keepers see all of him, face and hat: he is as tall as a tower,
// so he kneels lessonFar blocks from where they came in, the way they looked,
// and looks over the wall. They talk to him giantSpeaks blocks from there.
const (
	lessonFar   = 30.0
	giantSpeaks = 3.0
)

// before gives the place so many blocks before where keepers come into a set
// piece.
func before(c *questScene, blocks float64) [3]float64 {
	sin, cos := math.Sincos(c.stage.Start.Yaw * math.Pi / 180)
	at := c.stage.Start.At
	return [3]float64{at[0] + cos*blocks, at[1], at[2] + sin*blocks}
}

func lessonPlace(c *questScene) [3]float64 { return before(c, lessonFar) }

// sceneLantern gives the lantern of a set piece, made if it has none yet, or
// nil for one whose quest calls nobody.
func (s *Server) sceneLantern(c *questScene) *lantern {
	for _, l := range s.lanterns {
		if l.scene == c {
			return l
		}
	}
	if q := s.questBook().Quest(c.quest); q == nil || q.Calls() < 0 {
		return nil
	}
	l := newLantern(s.now)
	l.scene, l.free = c, true
	s.lanterns = append(s.lanterns, l)
	return l
}

// lessonFull gives how full a quest's lantern is on a step: each step before
// the calling one that wants a blow is a job, and lights its part.
func lessonFull(q *quest.Quest, step int) float64 {
	calls := q.Calls()
	if calls < 0 || step > calls {
		return 0
	}
	jobs, done := 0, 0
	for i := range q.Steps[:calls] {
		if u := q.Steps[i].Use; u != nil && u.Hit != nil {
			if jobs++; i < step {
				done++
			}
		}
	}
	if step == calls || jobs == 0 {
		return 1
	}
	return float64(done) / float64(jobs)
}

// lessonStep gives the step a keeper looks at, if it is in their set piece.
func (s *Server) lessonStep(p *player) (questView, bool) {
	v, ok := s.current(p)
	c := p.q.scene
	return v, ok && c != nil && c.quest == v.q.ID && c.id == v.q.SceneOf(v.i)
}

// tickLessons lights the lanterns of the set pieces, and has the Old Keeper
// there for a keeper who comes back to talk to him.
func (s *Server) tickLessons() {
	for _, c := range s.questScenesOn {
		l := s.sceneLantern(c)
		if l == nil {
			continue
		}
		for _, p := range c.players {
			v, ok := s.lessonStep(p)
			if !ok {
				continue
			}
			if want := lessonFull(v.q, v.i); want > l.full {
				s.lessonLantern(p, want-l.full)
			}
			if v.i == v.q.Calls() && l.giant != nil && l.giant.said.Phase < proto.OldKeeperLeaves {
				s.lessonDone(p, v) // a friend called him before they came
			}
			if v.i > v.q.Calls() && stepWho(v.s) == oldKeeper {
				s.arrival(p) // nothing, while he is here
			}
		}
	}
}

// lessonCalled has the Old Keeper come to a lesson, and the step that called
// him done for everybody there.
func (s *Server) lessonCalled(l *lantern, called, in []*player) {
	s.giantComes(l, giantVisits, [progress.Families]int{1, 1, 1, 1}, called, in)
	for _, p := range slices.Clone(l.scene.players) {
		if v, ok := s.lessonStep(p); ok && v.i == v.q.Calls() {
			s.lessonDone(p, v)
		}
	}
}

func (s *Server) lessonDone(p *player, v questView) {
	s.apply(p, p, v, quest.Did{What: quest.DidUse, Prop: v.s.Use.Prop, Spot: 1})
}

// oldKeeper is his id in the cast.
const oldKeeper = "old_keeper"

// listens says whether somebody in the set piece still has something to hear
// from him, or to say to him: he goes home after that, and not before.
func (s *Server) listens(l *lantern) bool {
	if l.scene == nil {
		return false
	}
	for _, p := range l.scene.players {
		if v, ok := s.lessonStep(p); ok && (v.i == v.q.Calls() || stepWho(v.s) == oldKeeper) {
			return true
		}
		if len(p.q.talks) == 0 || s.now >= p.q.talkAt+questWait {
			continue
		}
		t := p.q.talks[0]
		if q := s.questBook().Quest(t.quest); q != nil {
			if talk, ok := q.Talk(t.talk); ok && slices.ContainsFunc(talk.Lines, func(l quest.Line) bool { return l.Who == oldKeeper }) {
				return true
			}
		}
	}
	return false
}

// giantHere gives the Old Keeper of a set piece while he is there, or nil.
func (s *Server) giantHere(c *questScene) *giant {
	for _, l := range s.lanterns {
		if l.scene == c && l.giant != nil && l.giant.said.Phase != proto.OldKeeperGone {
			return l.giant
		}
	}
	return nil
}

// giantTalks gives where he is talked to in a set piece: by the lantern that
// called him, once all of him is there.
func (s *Server) giantTalks(c *questScene) (castPlace, bool) {
	g := s.giantHere(c)
	if g == nil || !g.stood || g.said.Phase != proto.OldKeeperStands {
		return castPlace{}, false
	}
	return castPlace{in: c.in, pos: s.onFloor(c.in, before(c, giantSpeaks), 6), yaw: g.said.Yaw}, true
}
