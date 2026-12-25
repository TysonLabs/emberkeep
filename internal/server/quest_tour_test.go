package server

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const tour = "scene_tour"

// tourOn puts keepers on a step of the scene tour, as one party.
func tourOn(t *testing.T, step string, names ...string) (*Server, []*robot) {
	t.Helper()
	s := oldQuestServer(t, len(names)+1)
	var rs []*robot
	for _, n := range names {
		rs = append(rs, newRobot(t, s, n))
	}
	if len(rs) > 1 {
		befriend(rs...)
	}
	for _, r := range rs {
		r.onStep(tour, step)
	}
	return s, rs
}

func (r *robot) entry() quest.Entry { e, _ := r.p().journal.Quest(tour); return e }

// goesIn plays until the keepers are in the scene of their step, and
// creatures are out if it has some.
func goesIn(t *testing.T, s *Server, foes bool, rs ...*robot) {
	t.Helper()
	for range 200 {
		ok := true
		for _, r := range rs {
			r.talk = nil
			if r.p().q.scene == nil && len(r.marker.Marks) > 0 {
				r.walk(r.marker.Marks[0])
			}
			ok = ok && r.p().q.scene != nil && (!foes || len(r.things) > 0)
		}
		if ok {
			return
		}
		s.Tick(0.1)
		for _, r := range rs {
			r.hear()
		}
	}
	t.Fatalf("no way in: %+v", rs[0].marker)
}

// The tour is played to its end by one alone, over a restart in every step,
// and by four together.
func TestTheSceneTourAlone(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 1)
	ann := newRobot(t, s, "Ann")
	ann.finish(tour, 6000)
	if len(ann.rewards) != 1 || ann.rewards[0].Type != progress.WardingBell || ann.rewards[0].Piece == 0 {
		t.Errorf("the rewards are %+v", ann.rewards)
	}
	pass(s, 1)
	if len(s.questFights) != 0 || len(s.questScenesOn) != 0 {
		t.Errorf("left over: %d fights, %d scenes", len(s.questFights), len(s.questScenesOn))
	}
}

func TestTheSceneTourOverRestarts(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 1)
	ann := newRobot(t, s, "Ann")
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: tour})
	var was quest.Entry
	for range 9000 {
		e := ann.entry()
		if e.Done {
			return
		}
		if !reflect.DeepEqual(e, was) {
			was = e
			s = again(t, s)
			ann.enter(s)
			if n := ann.entry(); !reflect.DeepEqual(n, e) {
				t.Fatalf("after a restart %+v is %+v", e, n)
			}
		}
		ann.play()
		s.Tick(0.1)
		ann.hear()
	}
	t.Fatalf("stuck on %+v", ann.entry())
}

func TestTheSceneTourWithFourAndOneWhoLeaves(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 4)
	var rs []*robot
	for _, n := range []string{"Ann", "Bob", "Cat", "Dan"} {
		rs = append(rs, newRobot(t, s, n))
	}
	befriend(rs...)
	for _, r := range rs {
		r.ask(proto.QuestAct{Act: proto.QuestTake, Quest: tour})
	}
	left := map[string]bool{}
	for turn := range 9000 {
		done := true
		for i, r := range rs {
			e := r.entry()
			done = done && e.Done
			// Dan leaves the game in the middle of each step, and is back at once.
			if i == 3 && e.Count > 0 && !left[e.Step] {
				left[e.Step] = true
				s.Leave(r.who)
				s.Tick(0.1)
				r.enter(s)
				if n := r.entry(); !reflect.DeepEqual(n, e) {
					t.Fatalf("Dan came back to %+v from %+v", n, e)
				}
				rs[0].ask(proto.PartyAct{Act: proto.PartyInvite, Who: r.who})
				r.ask(proto.PartyAct{Act: proto.PartyJoin, Who: rs[0].who})
			}
			r.play()
			s.Tick(0.05)
			for _, o := range rs {
				o.hear()
			}
		}
		if done {
			return
		}
		if turn == 8999 {
			for _, r := range rs {
				t.Errorf("%s: %+v at %v in %d, marker %+v", r.name, r.entry(), r.p().pos, r.in, r.marker)
			}
		}
	}
}

// Steps in any order: each may be done first, what is done of the others is
// kept, also over a restart, and all of them must be done.
func TestStepsInAnyOrder(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_low", "Ann")
	ann := rs[0]
	prop := func(id string, spot int) bool {
		x, ok := ann.props[questThing{tour, id, spot}]
		if !ok || x.State != proto.PropHere {
			return false
		}
		ann.walk(x.Pos)
		ann.ask(proto.PropAct{Act: proto.PropTake, Quest: tour, Prop: id, Spot: spot, At: x.Pos})
		if x.Prop == "lamp" {
			ann.ask(proto.PropAct{Act: proto.PropUse, Quest: tour, Prop: id, Spot: spot, At: x.Pos})
		}
		pass(s, 0.2)
		ann.hear()
		return true
	}
	if n := len(ann.marker.Marks); n != 4 { // hat, mouse, two lamps
		t.Errorf("%d marks at the start: %+v", n, ann.marker)
	}
	if prop("found_mouse", 1) {
		t.Error("the mouse can be carried before it is found")
	}
	prop("lamp", 2)
	if e := ann.entry(); e.Step != "s_low" || !slices.Equal(e.Marks, []string{"lamp_2"}) {
		t.Fatalf("one lamp of two: %+v", e)
	}
	s = again(t, s)
	ann.enter(s)
	pass(s, 0.2)
	ann.hear()
	prop("lamp", 1)
	if e := ann.entry(); e.Step != "s_low" || !slices.Equal(e.Did, []string{"s_mid"}) || len(e.Marks) != 0 {
		t.Fatalf("both lamps: %+v", e)
	}
	prop("mouse", 1)
	if e := ann.entry(); !slices.Equal(e.Did, []string{"s_mid", "s_lost"}) {
		t.Fatalf("the mouse is found: %+v", e)
	}
	if !prop("found_mouse", 1) || ann.p().q.hand == nil {
		t.Fatal("the mouse cannot be carried")
	}
	for i := 0; i < 20 && ann.entry().Step != "s_two"; i++ {
		ann.play()
		pass(s, 0.1)
		ann.hear()
	}
	if e := ann.entry(); e.Step != "s_two" || len(e.Did) != 0 {
		t.Errorf("all four are done: %+v", e)
	}
}

// The creatures of a set piece come in turns: the next only once all of one
// are calm, each at its own place, and with one more for a friend.
func TestCreaturesComeInTurns(t *testing.T) {
	t.Parallel()
	for _, names := range [][]string{{"Ann"}, {"Ann", "Bob"}} {
		s, rs := tourOn(t, "s_climb", names...)
		goesIn(t, s, true, rs...)
		pass(s, 3)
		stage := rs[0].p().q.scene.stage
		var turns []int
		for range 200 {
			for _, r := range rs {
				r.hear()
			}
			if rs[0].entry().Step != "s_climb" {
				break
			}
			if n := len(rs[0].things); n > 0 {
				turns = append(turns, n)
				kind := 0
				for _, f := range rs[0].things {
					if kind != 0 && f.Kind != kind {
						t.Errorf("two kinds in one turn")
					}
					kind = f.Kind
				}
				floor := stage.Foes[[]int{0, 3, 5}[min(2, len(turns)-1)]][1]
				if m := rs[0].marker.Marks; len(m) != 1 || math.Abs(m[0][1]-floor) > 1 {
					t.Errorf("turn %d: the mark is at %v, and they are at height %v", len(turns), m, floor)
				}
				pass(s, 1.2)
				rs[0].beat()
			}
			pass(s, 0.3)
		}
		want := []int{3, 2, 2}
		if len(names) == 2 {
			want[2] = 3
		}
		if !slices.Equal(turns, want) {
			t.Errorf("%d keepers: turns of %v, want %v", len(names), turns, want)
		}
	}
}

// A quest creature does not keep looking at a friend who has gone on to
// another floor while somebody it can fight is still beside it.
func TestAQuestFoeRetargetsOnItsFloor(t *testing.T) {
	t.Parallel()
	s := &Server{now: 10}
	below := &player{pos: [3]float64{0, 0, 0}}
	beside := &player{pos: [3]float64{5, 30, 0}}
	r := &run{players: []*player{below, beside}, quest: &questFight{}}
	b := &brain{target: below, looked: s.now}
	foe := &thing{pos: [3]float64{0, 30, 0}, brain: b, run: r}
	r.foes = []*thing{foe}

	s.look(foe)

	if b.target != beside {
		t.Fatalf("target is %p, want the keeper beside the foe %p", b.target, beside)
	}
}

// A closed game keeps the turn, and what was calmed of it.
func TestATurnSurvivesAClosedGame(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_climb", "Ann")
	ann := rs[0]
	p := ann.p()
	p.journal = p.journal.With(quest.Entry{ID: tour, Step: "s_climb", Count: 4})
	s = again(t, s)
	ann.enter(s)
	pass(s, 0.2)
	ann.hear()
	goesIn(t, s, true, ann)
	if len(ann.things) != 1 || ann.entry().Count != 4 {
		t.Errorf("%d creatures on %+v, want the last of turn 2", len(ann.things), ann.entry())
	}
	for _, f := range ann.things {
		if f.Kind != proto.BloomSpitter {
			t.Errorf("it is a %d", f.Kind)
		}
	}
}

// Creatures of one step are shared out over its places, and one more comes
// for a friend, who may come later.
func TestCreaturesAreSharedOutOverPlaces(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_two", "Ann", "Bob")
	ann, bob := rs[0], rs[1]
	if len(ann.marker.Marks) != 2 {
		t.Fatalf("the marks are %+v", ann.marker)
	}
	a, b := ann.marker.Marks[0], ann.marker.Marks[1]
	ann.walk(a)
	pass(s, 2)
	ann.hear()
	if len(ann.things) != 4 {
		t.Fatalf("%d for one keeper", len(ann.things))
	}
	bob.walk(b)
	pass(s, 0.3)
	ann.hear()
	bob.hear()
	at := [2]int{}
	for _, f := range bob.things {
		if flat(f.Pos, a) < flat(f.Pos, b) {
			at[0]++
		} else {
			at[1]++
		}
	}
	if len(bob.things) != 5 || at[0] < 2 || at[1] < 2 {
		t.Errorf("%d for two keepers, at the places %v", len(bob.things), at)
	}
	pass(s, 2)
	// The count says 4 of 4 only when the fifth is calm too.
	for i := range 4 {
		for _, x := range slices.Clone(s.things) {
			if x.run != nil && x.run.quest != nil {
				s.defeat(x, s.now)
				break
			}
		}
		if e := ann.entry(); e.Step != "s_two" || e.Count != min(i+1, 3) {
			t.Fatalf("after %d: %+v", i+1, e)
		}
	}
	ann.hear()
	ann.beat()
	if ann.entry().Step != "s_climb" || bob.entry().Step != "s_climb" {
		t.Errorf("they are on %s and %s", ann.entry().Step, bob.entry().Step)
	}
}

// A wrong rope takes nothing back; after each right one but the last somebody
// holds on to the ropes until they are hit once.
func TestTheRopesAreHeldBetweenNotes(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_song", "Ann")
	ann := rs[0]
	goesIn(t, s, false, ann)
	pull := func(n int) {
		pass(s, 0.3)
		ann.hear()
		x := ann.props[questThing{tour, "rope", n}]
		ann.walk(x.Pos)
		ann.ask(proto.PropAct{Act: proto.PropUse, Quest: tour, Prop: "rope", Spot: n, At: x.Pos})
	}
	pull(1)
	if ann.entry().Count != 1 {
		t.Fatalf("the first: %+v", ann.entry())
	}
	pass(s, 1.5)
	ann.hear()
	if len(ann.things) != 2 {
		t.Fatalf("%d hold on", len(ann.things))
	}
	pull(2)
	if ann.entry().Count != 1 {
		t.Error("the rope could be pulled while they hold it")
	}
	for id := range ann.things {
		for _, x := range slices.Clone(s.things) {
			if x.id == id && s.hurtBy(ann.p(), x, 1, s.now, proto.CauseBlow) {
				s.defeat(x, s.now)
			}
		}
	}
	ann.hear()
	if len(ann.things) != 0 {
		t.Error("one hit each is not enough")
	}
	pull(3)
	if e := ann.entry(); e.Count != 1 || ann.noted(proto.NoteQuestAgain) != 1 {
		t.Errorf("a wrong rope: %+v", e)
	}
	pull(2)
	if ann.entry().Count != 2 {
		t.Fatalf("the second: %+v", ann.entry())
	}
	// The answer was shown: whoever holds on lets go, and nobody else comes.
	ann.p().q.helped = true
	pass(s, 1)
	ann.hear()
	if len(ann.things) != 0 {
		t.Error("they hold on after the answer")
	}
	pull(3)
	if ann.entry().Step != "s_rings" {
		t.Errorf("the last: %+v", ann.entry())
	}
}

// One step tells the whole server, once for a party, and whoever comes later
// is told that it was.
func TestTheWholeServerHearsIt(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 4)
	ann, bob, eve := newRobot(t, s, "Ann"), newRobot(t, s, "Bob"), newRobot(t, s, "Eve")
	befriend(ann, bob)
	ann.onStep(tour, "s_rings")
	bob.onStep(tour, "s_rings")
	told := func(who int) (out []proto.QuestTold) {
		for _, e := range s.Events(who) {
			if e, ok := e.(proto.QuestTold); ok {
				out = append(out, e)
			}
		}
		return out
	}
	for range 100 {
		for _, r := range []*robot{ann, bob} {
			if len(r.marker.Marks) > 0 && r.p().q.scene == nil {
				r.walk(r.marker.Marks[0])
			}
		}
		s.Tick(0.1)
		ann.hear()
		bob.hear()
		if ann.p().q.scene != nil && bob.p().q.scene != nil {
			break
		}
	}
	told(eve.who)
	pass(s, 12)
	got := told(eve.who)
	if len(got) != 1 || got[0].Quest != tour || got[0].Step != "s_rings" || got[0].At <= 0 {
		t.Fatalf("Eve heard %+v", got)
	}
	fay, err := s.Join(hello("Fay"))
	if err != nil {
		t.Fatal(err)
	}
	if got := told(fay); len(got) != 1 || got[0].At != 0 {
		t.Errorf("Fay, who came later, heard %+v", got)
	}
}

// The game is won by covering everybody with the skill it asks for: no blow
// harms them, each counts once, and the last is seen before it is over.
func TestAFightWonByCovering(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_splat", "Ann")
	ann := rs[0]
	goesIn(t, s, true, ann)
	pass(s, 1.5)
	ann.hear()
	p := ann.p()
	if p.char.Hand != progress.Sling || !p.lent {
		t.Fatalf("she holds %v, lent %v", p.char.Hand, p.lent)
	}
	r := s.questFightOf(p)
	if len(r.foes) != 5 {
		t.Fatalf("%d creatures", len(r.foes))
	}
	first := r.foes[0]
	sk := func(n int) *combat.Skill { return &s.weaponOf(progress.Sling).Skills[n-1] }
	throw := func(n int, at [3]float64) {
		p.char.Hand = progress.Sling
		s.hit(p, blow{skill: sk(n), n: n, family: progress.Sling, point: at, lands: s.now, reach: 3})
	}
	if s.hurtBy(p, first, 1000, s.now, proto.CauseBlow) || first.health != first.most {
		t.Error("a blow harmed one")
	}
	throw(2, first.pos)
	if ann.entry().Count != 0 {
		t.Error("another skill covered one")
	}
	for i := range 5 {
		var one *thing
		for _, x := range r.foes {
			if _, done := r.quest.cover[x]; !done {
				one = x
			}
		}
		if one == nil {
			break // two at once
		}
		throw(1, one.pos)
		if _, early := r.quest.cover[one]; early {
			t.Fatal("covered before the pot came down")
		}
		for range 40 {
			s.Tick(0.05)
			if _, done := r.quest.cover[one]; done {
				break
			}
		}
		if _, done := r.quest.cover[one]; !done {
			t.Fatalf("throw %d covered nobody", i+1)
		}
		n := ann.entry().Count
		throw(1, one.pos)
		if ann.entry().Step == "s_splat" && ann.entry().Count < n {
			t.Error("the count fell")
		}
	}
	if ann.entry().Step != "s_own" {
		t.Fatalf("she is on %+v", ann.entry())
	}
	pass(s, 0.3)
	if p.q.scene == nil || len(r.foes) == 0 {
		t.Error("the last one is gone before anybody saw it")
	}
	pass(s, 5)
	if p.q.scene != nil || len(s.questFights) != 0 {
		t.Error("it is not over")
	}
}

// Each friend gives an answer of their own.
func TestEachFriendDoesTheirOwn(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_own", "Ann", "Bob")
	ann, bob := rs[0], rs[1]
	bob.walk(ann.p().pos)
	for range 40 {
		ann.play()
		s.Tick(0.1)
		ann.hear()
	}
	if ann.entry().Step == "s_own" || bob.entry().Step != "s_own" {
		t.Errorf("Ann is on %s and Bob on %s", ann.entry().Step, bob.entry().Step)
	}
}

// A door of a set piece is open for the keeper who opened it, and whoever
// comes again finds it so; a wrong one shuts it.
func TestADoorIsOpenForItsKeeper(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_levers", "Ann")
	ann := rs[0]
	goesIn(t, s, false, ann)
	c := ann.p().q.scene
	door := c.stage.Doors[2] // of the first lever
	at := door.From
	opened := func() (open, told bool) {
		for _, e := range s.Events(ann.who) {
			switch e := e.(type) {
			case proto.Cell:
				if e.At == at {
					w := new(world.World)
					if err := w.LoadCell(at[0], at[1], at[2], e.Data); err != nil {
						t.Fatal(err)
					}
					open, told = !w.At(at[0], at[1], at[2]).Solid(), true
				}
			case proto.QuestProp:
				ann.props[questThing{e.Quest, e.Prop, e.Spot}] = e
			}
		}
		return open, told
	}
	pull := func(n int) {
		x := ann.props[questThing{tour, "door_lever", n}]
		ann.p().pos = x.Pos
		s.Handle(ann.who, proto.PropAct{Act: proto.PropUse, Quest: tour, Prop: "door_lever", Spot: n, At: x.Pos})
		pass(s, 0.2)
	}
	pass(s, 0.3)
	opened()
	pull(1)
	if open, told := opened(); !told || !open {
		t.Fatalf("lever 1: told %v, open %v", told, open)
	}
	if !c.w.At(at[0], at[1], at[2]).Solid() {
		t.Error("it is open for everybody")
	}
	s = again(t, s)
	ann.enter(s)
	pass(s, 0.2)
	ann.hear()
	goesIn(t, s, false, ann)
	if d := ann.p().q.doors; len(d) < 3 || !d[2] || d[3] {
		t.Errorf("after a closed game the doors are %v", d)
	}
	pass(s, 0.3)
	opened()
	pull(3)
	if open, told := opened(); !told || open {
		t.Errorf("a wrong lever: told %v, open %v", told, open)
	}
}

// Down the crooked stair is up, and up it is down.
func TestAStairThatComesOutElsewhere(t *testing.T) {
	t.Parallel()
	s, rs := tourOn(t, "s_stair", "Ann")
	ann := rs[0]
	goesIn(t, s, false, ann)
	pass(s, 3)
	ann.hear()
	c := ann.p().q.scene
	up := c.stage.Links[1]
	ann.walk([3]float64{float64(up.In[0][0]) + 0.5, float64(up.In[0][1]), float64(up.In[0][2]) + 0.5})
	pass(s, 0.2)
	if d := flat(ann.p().pos, up.To); d > 1 || ann.entry().Step != "s_stair" {
		t.Errorf("up the stair she is at %v", ann.p().pos)
	}
	down := c.stage.Links[0]
	ann.p().settling = false
	ann.walk([3]float64{float64(down.In[0][0]) + 0.5, float64(down.In[0][1]) + 1, float64(down.In[0][2]) + 0.5})
	pass(s, 0.3)
	if ann.entry().Step != "s_book" {
		t.Errorf("down the stair she is at %v on %s", ann.p().pos, ann.entry().Step)
	}
}

// The hall at supper seats everybody this keeper has helped, and nobody else;
// who takes a seat now comes in, stands, and sits down.
func TestTheHallSeatsWhoWasHelped(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 2)
	b := *s.quests
	b.Quests = append(slices.Clone(b.Quests), quest.Written().Quests...)
	s.quests = &b
	ann := newRobot(t, s, "Ann")
	p := ann.p()
	for _, id := range []string{"slightly_overdue", "until_a_spoon"} {
		p.journal = p.journal.With(quest.Entry{ID: id, Done: true})
	}
	ann.onStep(tour, "s_supper")
	goesIn(t, s, false, ann)
	pass(s, 0.5)
	ann.hear()
	for who, want := range map[string]string{"old_keeper": "", "librarian": "sit", "smith": "sit"} {
		if c := ann.cast[who]; !c.Shown || c.Clip != want {
			t.Errorf("%s: %+v, want %q", who, c, want)
		}
	}
	for _, who := range []string{"gardener", "captain", "cook", "mason", "stargazer"} {
		if ann.cast[who].Shown {
			t.Errorf("%s is there already", who)
		}
	}
	if len(ann.marker.Marks) != 1 {
		t.Errorf("the marks are %+v", ann.marker)
	}
	pass(s, guestAfter)
	ann.hear()
	if c := ann.cast["gardener"]; !c.Shown || c.Clip != "stand" || c.Pos != ann.marker.Marks[0] {
		t.Errorf("the gardener comes: %+v", c)
	}
	pass(s, quest.ComeStandFor+0.2)
	ann.hear()
	if c := ann.cast["gardener"]; c.Clip != "sit" {
		t.Errorf("the gardener sits: %+v", c)
	}
}
