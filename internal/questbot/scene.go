package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// What a robot does in the steps of 2.4 that are about scenes, fights and
// order (#470, #471).

// choose gives the step the robot does now. Of steps in any order each robot
// of a party takes another, and one alone the last: no file is written in the
// order everybody plays it in.
func (k *keeper) choose(e quest.Entry) (*quest.Step, quest.Entry) {
	open := k.p.q.Opened(e)
	i := open[(len(open)-1+k.n)%len(open)]
	return &k.p.q.Steps[i], k.p.q.Part(e, i)
}

// goesIn goes to the gold mark that leads into the set piece a talk is in. The
// one to talk to may stand out in the world as well, and answers there with
// nothing of the quest (#473).
func (k *keeper) goesIn(s *quest.Step) bool {
	if s.Kind != quest.KindTalk && s.Kind != quest.KindChoose || k.realm == proto.Scene || len(k.marks()) == 0 {
		return false
	}
	if k.p.Book.Stage(k.p.q.SceneOf(k.p.q.Step(s.ID))) == nil {
		return false
	}
	k.toMark(1)
	return true
}

// link walks into the stair that comes out where a step goes, if the set piece
// has one, and says whether it does. The gold mark may be on the stair.
func (k *keeper) link(g *quest.Go) bool {
	st := k.p.Book.Stage(k.p.q.SceneOf(k.p.q.Step(k.step)))
	if st == nil || k.realm != proto.Scene || len(k.marks()) == 0 {
		return false
	}
	to := k.marks()[0]
	if at, ok := k.at(g.To); ok {
		to = at
	}
	for _, l := range st.Links {
		if apart(l.To, to) > 3 {
			continue
		}
		in := [3]float64{}
		for a := range in {
			in[a] = float64(l.In[0][a]+l.In[1][a]+1) / 2
		}
		k.walk(in, 0.2)
		return true
	}
	return false
}

// potFrom is how far off a robot stands to throw, and potAgain how long it
// waits before it throws at the same creature again, in seconds.
const (
	potFrom  = 8.0
	potAgain = 6.0
)

// cover wins a fight with the skill it asks for, one creature after another.
func (k *keeper) cover(h *quest.Hit) {
	if w, ok := progress.TypeByID(h.Weapon); ok && k.char.Hand != w {
		return // it is being lent
	}
	if k.covers == nil {
		k.covers = map[int]float64{}
	}
	foe, far := proto.Thing{}, math.Inf(1)
	for _, f := range k.foes {
		if at, did := k.covers[f.ID]; did && k.p.now < at+potAgain {
			continue
		}
		if d := apart(k.pos, f.Pos); d < far {
			foe, far = f, d
		}
	}
	if foe.ID == 0 {
		return
	}
	if !k.fights {
		k.fights = true
		k.handle(proto.Stance{Fighting: true})
	}
	if !k.walk(foe.Pos, potFrom) || k.p.now-k.acted < 0.5 {
		return
	}
	k.yaw = math.Atan2(foe.Pos[2]-k.pos[2], foe.Pos[0]-k.pos[0])
	k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
	s := proto.Strike{Yaw: k.yaw, Point: foe.Pos, Target: middle(foe.Pos), Seed: uint32(foe.ID)}
	if h.Skill != nil {
		s.Skill = *h.Skill
	}
	k.ask(s)
	if h.Skill != nil && *h.Skill > 0 {
		k.covers[foe.ID] = k.p.now
	}
}
