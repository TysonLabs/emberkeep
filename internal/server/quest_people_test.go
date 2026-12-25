package server

import (
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// peopleServer plays the quest with every kind of person of a step.
func peopleServer(t *testing.T, capacity int) *Server {
	t.Helper()
	const name = "testdata/quests/people_day.json"
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	q, err := quest.Read(name, raw)
	if err != nil {
		t.Fatal(err)
	}
	s := oldQuestServer(t, capacity)
	b := *s.quests
	b.Quests = append(slices.Clone(b.Quests), q)
	s.quests = &b
	return s
}

const peopleDay = "people_day"

// put puts a robot who is on the server on a step of the quest.
func (r *robot) put(s *Server, step string) {
	r.t.Helper()
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, s.questBook(), peopleDay, s.questBook().Quest(peopleDay).Step(step)+1); err != nil {
		r.t.Fatal(err)
	}
	r.enter(s)
	pass(s, 0.3)
	r.hear()
}

func (r *robot) dayEntry() quest.Entry {
	e, _ := r.journal.Quest(peopleDay)
	return e
}

func (r *robot) saidNow() string {
	if r.talk == nil {
		return ""
	}
	id := r.talk.Talk
	if !r.talk.Small {
		r.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: peopleDay, Talk: id})
	}
	r.talk = nil
	return id
}

// The whole quest is played by one, and by four of whom each does a part.
func TestADayWithPeople(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 4} {
		s := peopleServer(t, n)
		var all []*robot
		for _, name := range []string{"Ann", "Bob", "Cat", "Dan"}[:n] {
			all = append(all, newRobot(t, s, name))
		}
		befriend(all...)
		all[0].ask(proto.QuestAct{Act: proto.QuestTake, Quest: peopleDay})
		for _, r := range all[1:] {
			r.ask(proto.QuestAct{Act: proto.QuestJoin, Quest: peopleDay, Who: all[0].who})
		}
		all[0].finish(peopleDay, 6000, all[1:]...)
	}
}

// A card goes to each who is awake, then the last of the round, then Pip.
// Nobody is passed over, the next one waits while the last one talks, and a
// game that is closed in the middle keeps who had it.
func TestACardGoesRound(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 1)
	r := newRobot(t, s, "Ann")
	r.put(s, "p_round")
	take := func() {
		c := r.props[questThing{peopleDay, "card", 1}]
		r.walk(c.Pos)
		r.ask(proto.PropAct{Act: proto.PropTake, Quest: peopleDay, Prop: "card", Spot: 1, At: c.Pos})
	}
	at := func(who string) {
		r.walk(r.cast[who].Pos)
		pass(s, 0.3)
		r.hear()
	}
	take()
	at("pip")
	at("old_keeper")
	if e := r.dayEntry(); len(e.Marks) != 0 || e.Step != "p_round" {
		t.Fatalf("out of turn it was given: %+v", e)
	}
	if len(r.marker.Marks) != 1 || dist(r.marker.Marks[0], r.cast["gardener"].Pos) > 0.1 {
		t.Errorf("the mark is at %v, and the Gardener at %v", r.marker.Marks, r.cast["gardener"].Pos)
	}
	at("gardener")
	if e := r.dayEntry(); !slices.Equal(e.Marks, []string{"gardener"}) || r.talk == nil || r.talk.Talk != "to_gardener" {
		t.Fatalf("given to the Gardener: %+v, and %+v is said", e, r.talk)
	}
	n := r.notes[len(r.notes)-1]
	if n.Note != proto.NoteQuestCounted || n.Count != 1 || n.Of != 3 {
		t.Errorf("the note is %+v, want 1 of 3", n)
	}
	at("old_keeper")
	if len(r.dayEntry().Marks) != 1 {
		t.Error("the next one had it while the Gardener was still talking")
	}
	r.saidNow()
	s.Leave(r.who)
	s = again(t, s)
	r.enter(s)
	pass(s, 0.3)
	r.hear()
	if e := r.dayEntry(); !slices.Equal(e.Marks, []string{"gardener"}) {
		t.Fatalf("after a restart: %+v", e)
	}
	take()
	at("old_keeper")
	if id := r.saidNow(); id != "to_keeper" {
		t.Errorf("the Old Keeper says %q", id)
	}
	at("pip")
	if e := r.dayEntry(); e.Step != "p_walk" {
		t.Errorf("after Pip had it: %+v", e)
	}
}

// Those who walk along are beside the walker, those who follow come after
// the keeper and stop short of them, and the next step has them at home.
func TestThoseWhoWalkAlong(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 1)
	r := newRobot(t, s, "Ann")
	r.put(s, "p_walk")
	p, g, b := r.cast["pip"], r.cast["gardener"], r.cast["burglar"]
	if !g.Shown || !b.Shown || dist(p.Pos, g.Pos) > 3 || dist(p.Pos, b.Pos) > 3 || dist(g.Pos, b.Pos) < 2 {
		t.Errorf("Pip is at %v, the Gardener at %v and the burglar at %v", p.Pos, g.Pos, b.Pos)
	}
	r.put(s, "p_parade")
	home := s.hearthOf(r.p())
	duck := func(n int) [3]float64 { return r.props[questThing{peopleDay, "duck", n}].Pos }
	for i := range 60 {
		a := -math.Pi/4 + float64(i)/60*math.Pi // round the far side from the end of the step
		r.walk([3]float64{home[0] + 14*math.Cos(a), home[1], home[2] + 14*math.Sin(a)})
		pass(s, 0.2)
		r.hear()
	}
	if r.dayEntry().Step != "p_parade" {
		t.Fatal("the way round passed the end")
	}
	pass(s, 3)
	r.hear()
	at := r.p().pos
	for name, x := range map[string][3]float64{"the Gardener": r.cast["gardener"].Pos, "a duck": duck(1), "the other duck": duck(2)} {
		if d := dist(at, x); d < 1.5 || d > 14 {
			t.Errorf("%s is %.1f blocks from the keeper", name, d)
		}
	}
	if d := dist(duck(1), duck(2)); d < 0.5 {
		t.Errorf("the ducks are in one another: %.1f", d)
	}
	r.put(s, "p_match")
	if r.cast["gardener"].Shown {
		t.Error("the Gardener is there, and the step has her nowhere")
	}
	if _, ok := r.props[questThing{peopleDay, "duck", 1}]; !ok {
		t.Error("the ducks are not back at their place")
	}
}

// Nobody hides too well: once the answer was shown, the one who seeks comes
// to the keeper, wherever they are, and the step is done.
func TestABadHiderIsFound(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 1)
	r := newRobot(t, s, "Ann")
	r.put(s, "p_hide")
	home := s.hearthOf(r.p())
	r.walk([3]float64{home[0] + 2, home[1], home[2] + 16})
	pass(s, 20)
	r.hear()
	if e := r.dayEntry(); e.Step != "p_hide" {
		t.Fatalf("found before any hint: %+v", e)
	}
	r.p().q.idle = questShow
	pass(s, 8)
	r.hear()
	if e := r.dayEntry(); e.Step != "p_match" || r.saidNow() != "found_you" {
		t.Errorf("after the answer was shown: %+v", e)
	}
}

// What is said in a chase is a small bubble, and a wrong place of a match
// has its own words and names the thing.
func TestWhatIsSaidInTheMiddleOfAStep(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 1)
	r := newRobot(t, s, "Ann")
	r.put(s, "p_chase")
	for i := 0; i < 400 && r.talk == nil; i++ {
		r.play()
		pass(s, 0.1)
		r.hear()
	}
	if r.talk == nil || r.talk.Talk != "nearly" || !r.talk.Small || len(r.p().q.talks) != 0 {
		t.Fatalf("at the first catch %+v is said", r.talk)
	}
	r.put(s, "p_match")
	cup := r.props[questThing{peopleDay, "cup", 1}]
	r.walk(cup.Pos)
	r.ask(proto.PropAct{Act: proto.PropTake, Quest: peopleDay, Prop: "cup", Spot: 1, At: cup.Pos})
	hat := s.questBook().Quest(peopleDay).Steps[6].Match.Pairs[1].To
	at, _ := s.questPlace(r.p(), nil, "", hat)
	r.walk(at.at)
	r.ask(proto.PropAct{Act: proto.PropPut, Quest: peopleDay, Prop: "cup", Spot: 1, At: at.at})
	if n := r.notes[len(r.notes)-1]; n.Note != proto.NoteQuestAgain || n.Prop != "cup" || n.Spot != 1 {
		t.Errorf("the note is %+v", n)
	}
	if id := r.saidNow(); id != "not_there" {
		t.Errorf("%q is said to a wrong place", id)
	}
}

// An answer with an if is refused from who did not do that quest, and the
// friends on the quest hear every answer.
func TestAnswersAreTold(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 2)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	befriend(ann, bob)
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: peopleDay})
	bob.ask(proto.QuestAct{Act: proto.QuestJoin, Quest: peopleDay, Who: ann.who})
	pass(s, 0.3)
	ann.hear()
	ann.walk(ann.cast["gardener"].Pos)
	ann.ask(proto.TalkAct{Act: proto.TalkStart, Who: "gardener"})
	ann.ask(proto.TalkAct{Act: proto.TalkAnswer, Quest: peopleDay, Talk: "hello", Choice: "book"})
	if ann.dayEntry().Step != "p_talk" {
		t.Fatal("she knows no book")
	}
	bob.hear()
	p := s.at(ann.who)
	p.journal = p.journal.With(quest.Entry{ID: "late_book", Done: true})
	ann.ask(proto.TalkAct{Act: proto.TalkAnswer, Quest: peopleDay, Talk: "hello", Choice: "book"})
	if ann.dayEntry().Step != "p_round" {
		t.Fatal("now she does")
	}
	told := 0
	for _, e := range s.Events(bob.who) {
		if a, ok := e.(proto.TalkAnswered); ok && a == (proto.TalkAnswered{Who: ann.who, Quest: peopleDay, Talk: "hello", Choice: "book"}) {
			told++
		}
	}
	if told != 1 {
		t.Errorf("Bob was told %d times", told)
	}
}

// Once the answer was shown the one to talk to waves, now and then, and one
// who walks ahead comes back for a keeper who is far behind.
func TestAHintDoesSomething(t *testing.T) {
	t.Parallel()
	s := peopleServer(t, 1)
	r := newRobot(t, s, "Ann")
	r.put(s, "p_talk")
	waved := func(seconds float64) (n int) {
		for i := 0.0; i < seconds; i += 0.2 {
			was := r.cast["gardener"].Clip
			pass(s, 0.2)
			r.hear()
			if c := r.cast["gardener"].Clip; c == "wave" && was != c {
				n++
			}
		}
		return n
	}
	if n := waved(12); n != 0 {
		t.Errorf("she waved %d times before any hint", n)
	}
	r.p().q.idle = questShow
	if n := waved(21); n < 2 || n > 3 {
		t.Errorf("she waved %d times in 21 seconds", n)
	}
	r.put(s, "p_walk")
	pip := r.cast["pip"].Pos
	far := [3]float64{pip[0] + 24, pip[1], pip[2]}
	r.walk(far)
	pass(s, 3)
	r.hear()
	if d := dist(r.cast["pip"].Pos, pip); d > 0.5 {
		t.Errorf("he does not wait, he went %.1f blocks", d)
	}
	r.p().q.idle = questShow
	pass(s, 4)
	r.hear()
	if d := dist(r.cast["pip"].Pos, r.p().pos); d > walkWait+1 {
		t.Errorf("he is still %.1f blocks away", d)
	}
}
