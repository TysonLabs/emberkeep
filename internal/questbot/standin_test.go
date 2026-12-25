package questbot

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// standIn is a real server with the quests' messages answered by a few plain
// rules of its own, for the robot's tests: they hold the robot, and that it
// notices what a server does wrong, and never the server's own rules. Those
// are played in play_test.go.
type standIn struct {
	*server.Server
	t    *testing.T
	book *quest.Book
	q    *quest.Quest
	on   map[int]*puppet
	fail string // a fault to make: see TestTheRobotSeesAFault
}

// puppet is what the stand-in knows of a keeper.
type puppet struct {
	who    int
	realm  int
	pos    [3]float64
	j      quest.Journal
	out    []proto.Event
	told   string // the step told
	hand   string // the thing carried, by its mark
	hop    int    // how far along a path the cast are
	foes   map[int]bool
	hold   progress.Type
	placed [3]int // planks, bricks and fittings
	past   []string
}

func newStandIn(t *testing.T, book *quest.Book, id string, keepers int) *standIn {
	t.Helper()
	s, err := server.New(server.Config{Generate: MadeLand, Seed: 3, Capacity: keepers, Armed: true})
	if err != nil {
		t.Fatal(err)
	}
	return &standIn{Server: s, t: t, book: book, q: book.Quest(id), on: map[int]*puppet{}}
}

func (s *standIn) Join(h proto.Hello) (int, error) {
	who, err := s.Server.Join(h)
	if err != nil {
		return who, err
	}
	p := s.on[who]
	if p == nil {
		p = &puppet{who: who, foes: map[int]bool{}}
		s.on[who] = p
	}
	p.realm, p.told, p.hand = proto.Land, "", ""
	if s.fail == "forgets" && len(p.j.Quests) > 0 && p.j.Quests[0].Count > 0 {
		e := p.j.Quests[0]
		e.Count, e.Marks = 0, nil
		p.j = p.j.With(e)
	}
	p.out = []proto.Event{proto.Journal{Journal: p.j}}
	return who, nil
}

func (s *standIn) Events(who int) []proto.Event {
	p := s.on[who]
	var out []proto.Event
	for _, e := range s.Server.Events(who) {
		// Its foes are dummies in a sproutling's name: the server lets
		// nobody else put a creature on the land.
		if t, ok := e.(proto.Thing); ok && p.foes[t.ID] {
			t.Kind = proto.Sproutling
			e = t
		}
		switch e := e.(type) {
		case proto.Journal, proto.QuestNote, proto.QuestMarker, proto.QuestProp, proto.CastAt, proto.TalkOpened, proto.QuestReward, proto.SceneState:
			continue // the server's own, which plays none of the robot's quests
		case proto.Welcome:
			p.pos = e.At
		case proto.Entered:
			p.realm, p.pos, p.told = e.World, e.At, ""
		case proto.Progress:
			p.hold = e.Character.Hand
		case proto.Hurt:
			if p.foes[e.ID] { // a dummy is whole again at once, so one blow is enough
				delete(p.foes, e.ID)
				p.out = append(p.out, proto.Vanished{ID: e.ID})
				s.count(p, "")
			}
		}
		out = append(out, e)
	}
	s.look(p)
	out = append(out, p.out...)
	p.out = nil
	return out
}

func (s *standIn) step(p *puppet) (*quest.Step, quest.Entry) {
	e, ok := p.j.Quest(s.q.ID)
	if !ok || e.Done {
		return nil, e
	}
	return &s.q.Steps[s.q.Step(e.Step)], e
}

// at gives where a place is.
func (s *standIn) at(p *puppet, place quest.Place) [3]float64 {
	place, _ = s.book.Cast.Settle(place)
	if place.At == nil {
		x, z := s.Land().Grid().Centre(hexgrid.Old.Place(p.who))
		return [3]float64{x, float64(s.Land().Ground(int(x), int(z))), z}
	}
	if place.In == quest.InGrounds {
		return *place.At
	}
	x, y, z := s.Land().KeepOrigin()
	return [3]float64{float64(x) + place.At[0], float64(y) + place.At[1], float64(z) + place.At[2]}
}

// look tells a keeper a step they are new to, and finishes what is done by
// being somewhere or having something.
func (s *standIn) look(p *puppet) {
	st, e := s.step(p)
	if st == nil {
		return
	}
	if p.told != st.ID {
		p.told, p.hop = st.ID, 0
		s.tell(p, st, e)
	}
	switch {
	case st.Go != nil && (st.Go.To.In == quest.InGrounds) == (p.realm == proto.Grounds) && apart(p.pos, s.at(p, st.Go.To)) <= st.Go.To.Reach():
		s.next(p)
	case st.Follow != nil && apart(p.pos, s.at(p, st.Follow.Path[p.hop])) <= 4:
		if p.hop++; p.hop == len(st.Follow.Path) {
			s.next(p)
			return
		}
		p.out = append(p.out, proto.CastAt{Who: st.Follow.Who, Shown: true, Awake: true, Pos: s.at(p, st.Follow.Path[p.hop])})
	case st.WearOrHold != nil && p.hold.ID() == st.WearOrHold.Weapon:
		s.next(p)
	case st.Build != nil && p.placed[0] > 50 && p.placed[1] == 5 && p.placed[2] == 5: // a door, two chairs and two lanterns
		s.next(p)
	case st.Defeat != nil && p.realm == proto.Land && len(p.foes) == 0 && e.Count < 2:
		for i := range 2 - e.Count {
			at := s.at(p, st.Defeat.At)
			at[0] += float64(6 * i)
			at[2] += float64(6 * p.who)
			p.foes[s.Spawn(proto.Dummy, at, 0)] = true
		}
	}
}

func (s *standIn) tell(p *puppet, st *quest.Step, e quest.Entry) {
	for _, m := range s.book.Cast.Members {
		at := quest.Place{Near: m.ID}
		if m.ID == "pip" && (st.Follow != nil || st.Chase != nil) {
			at, _ = s.q.StartsAt(s.q.Step(st.ID))
		}
		p.out = append(p.out, proto.CastAt{Who: m.ID, Shown: p.realm == proto.Land, Awake: true, Pos: s.at(p, at)})
	}
	for _, pr := range s.q.Props {
		for i, sp := range pr.Spots {
			state := proto.PropHere
			if slices.Contains(e.Marks, pr.Mark(i+1)) {
				state = proto.PropAway
			}
			p.out = append(p.out, proto.QuestProp{Quest: s.q.ID, Prop: pr.ID, Spot: i + 1, State: state, Pos: s.at(p, sp.Place)})
		}
	}
	m := proto.QuestMarker{Quest: s.q.ID, Step: st.ID}
	if place, ok := s.q.StartsAt(s.q.Step(st.ID)); ok && (place.In == quest.InGrounds) == (p.realm == proto.Grounds) {
		m.Marks, m.Within = [][3]float64{s.at(p, place)}, place.Reach()
	}
	if s.fail != "no marks" {
		p.out = append(p.out, m)
	}
}

// next moves the keeper on.
func (s *standIn) next(p *puppet) {
	st, e := s.step(p)
	if st.After != "" {
		p.out = append(p.out, proto.TalkOpened{Quest: s.q.ID, Talk: st.After, Who: "pip"})
	}
	p.past = append(p.past, st.ID)
	e.Count, e.Marks = 0, nil
	i := s.q.Step(st.ID) + 1
	if s.fail == "goes back" && i == 5 {
		s.fail, i = "", 1
	}
	if i < len(s.q.Steps) {
		e.Step = s.q.Steps[i].ID
	} else {
		e.Step, e.Done = "", true
		for _, m := range s.q.Memories {
			p.j, _ = p.j.Remember(m.ID)
		}
		p.j, _ = p.j.Open(s.q.Rewards.Opens[0])
		p.out = append(p.out, proto.QuestReward{Quest: s.q.ID})
		if s.fail == "pays twice" {
			p.out = append(p.out, proto.QuestReward{Quest: s.q.ID})
		}
	}
	p.j = p.j.With(e)
	p.out = append(p.out, proto.Journal{Journal: p.j})
}

// count counts one more of the step, with its mark if it has one.
func (s *standIn) count(p *puppet, mark string) {
	st, e := s.step(p)
	if mark != "" {
		e.Marks = append(slices.Clone(e.Marks), mark)
	}
	e.Count++
	of := 0
	switch {
	case st.Find != nil:
		of = st.Find.Count
	case st.Use != nil:
		of = st.Use.Count
	case st.Order != nil:
		of = len(st.Order.Spots)
	case st.Carry != nil:
		of = st.Carry.Count
	case st.Match != nil:
		of = len(st.Match.Pairs)
	case st.Chase != nil:
		of = st.Chase.Catches
	case st.Defeat != nil:
		of = 2
	}
	if e.Count >= of {
		s.next(p)
		return
	}
	p.j = p.j.With(e)
	p.out = append(p.out, proto.Journal{Journal: p.j})
}

func (s *standIn) Handle(who int, r proto.Request) int {
	p := s.on[who]
	n := s.Server.Handle(who, r)
	st, e := s.step(p)
	switch r := r.(type) {
	case proto.Moved:
		p.pos = r.Pos
	case proto.Place:
		switch r.Block {
		case world.Planks:
			p.placed[0] += n
		case world.Brick:
			p.placed[1] += n
		}
	case proto.PlaceFitting:
		if c, err := fitting.Shipped(); err != nil || c.Spec(r.Fitting.ID) == nil || n == 0 {
			s.t.Errorf("the fitting %+v was refused after %v", r, p.placed)
		}
		p.placed[2] += n
	case proto.QuestAct:
		if (r.Act == proto.QuestTake || r.Act == proto.QuestJoin) && r.Quest == s.q.ID && e.ID == "" && s.fail != "refuses" {
			p.j = p.j.With(quest.Entry{ID: s.q.ID, Step: s.q.Steps[0].ID})
			p.out = append(p.out, proto.Journal{Journal: p.j})
		}
	case proto.TalkAct:
		if st == nil {
			break
		}
		here := apart(p.pos, s.at(p, quest.Place{Near: r.Who})) <= 4
		switch {
		case r.Act == proto.TalkStart && here && st.Talk != nil:
			p.out = append(p.out, proto.TalkOpened{Quest: s.q.ID, Talk: st.Talk.Talk, Who: r.Who})
		case r.Act == proto.TalkStart && here && st.Choose != nil:
			p.out = append(p.out, proto.TalkOpened{Quest: s.q.ID, Talk: st.Choose.Talk, Who: r.Who})
		case r.Act == proto.TalkEnd && st.Talk != nil && r.Talk == st.Talk.Talk:
			s.next(p)
		case r.Act == proto.TalkAnswer && st.Choose != nil && r.Choice != "":
			e.Choices = append(slices.Clone(e.Choices), r.Choice)
			p.j = p.j.With(e)
			s.next(p)
		}
	case proto.PropAct:
		switch {
		case st == nil:
		case st.Chase != nil:
			if r.Prop == st.Chase.Who && apart(p.pos, s.at(p, st.Chase.Path[0])) <= 4 {
				s.count(p, "")
			}
		default:
			s.prop(p, st, e, r)
		}
	}
	return n
}

func (s *standIn) prop(p *puppet, st *quest.Step, e quest.Entry, r proto.PropAct) {
	pr, _ := s.q.Prop(r.Prop)
	mark, spot := pr.Mark(r.Spot), s.at(p, pr.Spots[r.Spot-1].Place)
	state := func(state int, pos [3]float64, who int) {
		p.out = append(p.out, proto.QuestProp{Quest: s.q.ID, Prop: r.Prop, Spot: r.Spot, State: state, Pos: pos, Who: who})
	}
	near := func(at [3]float64) bool { return math.Hypot(p.pos[0]-at[0], p.pos[2]-at[2]) <= 4 }
	switch {
	case r.Act == proto.PropPut && p.hand == mark:
		to := quest.Place{}
		if st.Carry != nil {
			to = st.Carry.To
		} else {
			for _, pair := range st.Match.Pairs {
				if pair.Prop == r.Prop {
					to = pair.To
				}
			}
		}
		if at := s.at(p, to); near(at) {
			p.hand = ""
			state(proto.PropDone, at, 0)
			s.count(p, mark)
		}
	case slices.Contains(e.Marks, mark) || !near(spot):
	case r.Act == proto.PropTake && st.Find != nil:
		state(proto.PropAway, spot, 0)
		s.count(p, mark)
	case r.Act == proto.PropTake && (st.Carry != nil || st.Match != nil) && p.hand == "":
		p.hand = mark
		state(proto.PropCarried, spot, p.who)
		if st.Carry != nil {
			p.out = append(p.out, proto.QuestMarker{Quest: s.q.ID, Step: st.ID, Marks: [][3]float64{s.at(p, st.Carry.To)}, Within: 4})
		}
	case r.Act == proto.PropUse && st.Use != nil:
		state(proto.PropDone, spot, 0)
		s.count(p, mark)
	case r.Act == proto.PropUse && st.Order != nil:
		if st.Order.Spots[len(e.Marks)] != r.Spot {
			s.t.Errorf("the robot used spot %d of %v after %v", r.Spot, st.Order.Spots, e.Marks)
			return
		}
		state(proto.PropDone, spot, 0)
		s.count(p, mark)
	}
}
