package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Steps, things and places since 2.4 (#462, #467): what the quests 7 to 17
// need besides taking, bringing and using. The quest's file says what a thing
// does; nothing here knows a quest. The parts: quest_go.go (ways, jumps and
// standing still), quest_keep.go (the Keep's own keys, locks and levers),
// quest_press.go (a key in time, held, or on a wrong thing), quest_turn.go
// (turned until it fits), quest_aim.go (mirrors) and quest_runaway.go (things
// that run, each its own way).

// questMore is what those keep of the step a keeper looks at: of the moment,
// and never saved.
type questMore struct {
	key string

	still   float64 // seconds stood still that have not counted yet
	stillAt [3]float64
	jumped  float64 // when they last jumped for the step

	beat   int // the last ring that was pressed on (quest_press.go)
	clonks int // presses at a wrong moment
	hold   questHold

	aims map[int]float64 // the way each mirror throws the ray, by its spot

	runs   map[int]*runaway // by the spot
	creeps map[int]*creeper
}

// moreOf gives what a keeper's step keeps, new for a new step.
func (p *player) moreOf(v questView) *questMore {
	if k := v.key(); p.q.more.key != k {
		p.q.more = questMore{key: k}
	}
	return &p.q.more
}

// looksAt says whether a view is that of the step a keeper looks at: only
// there do things move.
func (p *player) looksAt(v questView) bool { return p.q.key == v.key() }

// eased says that a keeper was shown the answer: everything is easy then.
func (p *player) eased(v questView) bool { return p.q.helped && p.looksAt(v) }

// watchMore lets the things of a keeper's step do what they do.
func (s *Server) watchMore(p *player, v questView, dt float64) {
	p.moreOf(v)
	s.keepsOwn(p, v)
	switch {
	case v.s.Use != nil && v.s.Use.Aim != "":
		s.mirrors(p, v)
	case runaways(v):
		s.runAll(p, v, dt)
	case v.s.Carry != nil:
		s.creepAll(p, v, dt)
	}
}

// moreProp says how a thing of the step is that is at its place, or false
// for one that is not to be seen now.
func (s *Server) moreProp(p *player, v questView, pr *quest.Prop, n int, e *proto.QuestProp) bool {
	if u := v.s.Use; u != nil {
		if u.Aim == pr.ID {
			s.mirrorAt(p, v, n, e)
			return true
		}
		if u.Prop != pr.ID {
			return true
		}
		if u.OneByOne && n != nextOf(v, pr) {
			return false
		}
		s.ringOn(p, v, n, e)
	}
	if v.s.Carry != nil && p.looksAt(v) && p.q.more.key == v.key() {
		if c := p.q.more.creeps[n]; c != nil {
			e.Pos, e.Yaw = c.at, c.yaw
		}
	}
	return true
}

// nextOf gives the first of a prop's spots that the step still wants, or 0.
func nextOf(v questView, pr *quest.Prop) int {
	for n := range pr.Spots {
		if !slices.Contains(v.e.Marks, pr.Mark(n+1)) {
			return n + 1
		}
	}
	return 0
}

// doMore does what a keeper asks of a thing, if it is one of the asks of
// these files; ok is false for any other.
func (s *Server) doMore(p *player, v questView, r proto.PropAct) (did, ok bool) {
	if r.Act == proto.PropTurn {
		if h := p.q.hand; h != nil && h.questThing == (questThing{r.Quest, r.Prop, r.Spot}) {
			return s.turnHand(p, v, r), true
		}
		return s.turnMirror(p, v, r), true
	}
	if r.Act != proto.PropTake && r.Act != proto.PropUse {
		return false, false
	}
	pr, has := v.q.Prop(r.Prop)
	if !has || r.Spot < 1 || r.Spot > len(pr.Spots) || !p.looksAt(v) {
		return false, false
	}
	if pr.Keep != "" {
		return false, true // the Keep's own way to use it does
	}
	does := pr.Spots[r.Spot-1].Does
	use, _ := uses(v.s, r.Prop)
	switch {
	case use == propIdle && does == quest.DoesNothing:
		e, there := s.thingAt(p, v, r.Prop, r.Spot)
		if !there || !isNear(p.pos, e.Pos, questArm) {
			return false, true
		}
		s.wrongGuess(p, v, r.Prop, r.Spot)
		return true, true
	case runaways(v) && use == propTaken:
		return s.catchOne(p, v, r.Spot, questArm), true
	case v.s.Carry != nil && use == propBrought && does == quest.DoesCreeps:
		return false, true // it is not for taking: it comes along
	case v.s.Use == nil || use != propUsed || v.s.Use.Aim == "" && v.s.Use.Beat == 0 && v.s.Use.Hold == 0:
		return false, false
	case v.s.Use.Aim != "":
		return false, true // only the ray reaches it
	}
	e, there := s.thingAt(p, v, r.Prop, r.Spot)
	if !there || e.State != proto.PropHere || !isNear(p.pos, e.Pos, questArm) {
		return false, true
	}
	return s.pressThing(p, v, r, does), true
}

// wrongGuess is a wrong thing tried, or the right one at the wrong moment. It
// costs nothing, and the note says which thing it was, for the small answer
// it gives. The hints go on waiting: somebody who only guesses needs one.
func (s *Server) wrongGuess(p *player, v questView, prop string, spot int) {
	d := quest.Did{What: quest.DidWrong, Prop: prop, Spot: spot}
	n, out := v.s.Do(v.e, d, p.eased(v))
	if out != quest.Again {
		return
	}
	if id := v.s.SaysAt(d, n.Count, out); id != "" {
		s.say(p, v.q, id, "")
	}
	p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestAgain, Quest: v.q.ID, Step: v.s.ID, Count: n.Count, Of: v.s.Of(), At: s.now, Prop: prop, Spot: spot})
}

// hadBefore says whether an earlier step of the quest got hold of a prop, or
// had it walk along.
func (s *Server) hadBefore(v questView, prop string) bool {
	return slices.ContainsFunc(v.q.Steps[:v.i], func(st quest.Step) bool {
		use, _ := uses(&st, prop)
		return use == propTaken || use == propBrought ||
			slices.ContainsFunc(st.People, func(w quest.Person) bool { return w.Prop == prop && w.Follows })
	})
}

// moreMarks puts the gold marks of a step whose mark is not simply on its
// things or its place, and says whether it is one.
func (s *Server) moreMarks(p *player, v questView, put func(questSpot, bool), place func(quest.Place)) bool {
	if g := v.s.Go; g != nil {
		if n, all := g.Way(v.e); !all {
			place(g.Through[n])
			return true
		}
		if len(g.Any) > 0 && v.s.Marker == nil {
			place(g.To)
			for _, pl := range g.Any {
				place(pl)
			}
			return true
		}
		return false
	}
	on := func(e proto.QuestProp) {
		put(questSpot{in: p.in, at: e.Pos, reach: quest.DefaultWithin}, true)
	}
	if u := v.s.Use; u != nil && u.Aim != "" {
		if e, ok := s.thingAt(p, v, u.Aim, s.toTurn(p, v)); ok {
			on(e)
			return true
		}
		return false
	}
	if runaways(v) {
		s.marksRunaways(p, v, on)
		return true
	}
	if s.marksCreeper(p, v, place) {
		return true
	}
	return s.marksKeep(p, v, on, place)
}

// floorBy puts a place on the floor under or over it.
func (s *Server) floorBy(in int, at [3]float64) [3]float64 { return s.onFloor(in, at, 8) }

// sees says whether a keeper looks towards a place that is not far.
func (p *player) sees(at [3]float64, far float64) bool {
	if flat(p.pos, at) > far {
		return false
	}
	return math.Abs(turnTo(p.aim, math.Atan2(at[2]-p.pos[2], at[0]-p.pos[0]))) < lookWide
}

// lookWide is half of what a keeper sees well, in radians.
const lookWide = 0.9

// turnTo gives how far it is from one way to another, from -Pi to Pi.
func turnTo(from, to float64) float64 { return math.Remainder(to-from, 2*math.Pi) }
