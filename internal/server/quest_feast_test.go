package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// feastAt gives a server that plays every written quest, and robots of one
// party on a step of one, in an old world: the hall is the giant Keep's.
func feastAt(t *testing.T, id, step string, names ...string) (*Server, *quest.Quest, []*robot) {
	t.Helper()
	s := oldServer(t, len(names))
	s.PlayBook(quest.Written())
	q := s.questBook().Quest(id)
	var out []*robot
	for _, name := range names {
		r := newRobot(t, s, name)
		s.Leave(r.who)
		if _, err := s.SkipToStep(r.who, s.quests, id, q.Step(step)+1); err != nil {
			t.Fatal(err)
		}
		r.enter(s)
		out = append(out, r)
	}
	if len(out) > 1 {
		befriend(out...)
	}
	return s, q, out
}

// Nobody has a weapon out where the dragon sleeps, whatever their game asks,
// and out in the world they may again.
func TestNobodyHasAWeaponOutOnTiptoe(t *testing.T) {
	t.Parallel()
	s, _, rs := feastAt(t, "the_warm_thing", "tiptoe", "Ann")
	ann := rs[0]
	settle(s, 2, ann)
	if ann.in != proto.Scene {
		t.Fatalf("she is in world %d", ann.in)
	}
	ann.ask(proto.Stance{Fighting: true})
	settle(s, 0.5, ann)
	if ann.p().fighting {
		t.Error("she has a weapon out by the sleeping dragon")
	}
}

// A place at the table for a thing they did: it is there for whoever did it
// and for a friend who sits with them, and for nobody else.
func TestAThingThatIsThereForWhatWasDone(t *testing.T) {
	t.Parallel()
	s, _, rs := feastAt(t, "seat_at_the_table", "round_table", "Ann", "Bob")
	ann, bob := rs[0], rs[1]
	w := &quest.When{Done: "small_fire"}
	for _, r := range rs {
		r.p().journal = quest.Journal{}
	}
	if s.isFor(ann.p(), w) {
		t.Error("it is there, and nobody did it")
	}
	bob.p().journal = bob.p().journal.With(quest.Entry{ID: "small_fire", Done: true})
	if bob.p().in = ann.p().in; !s.isFor(ann.p(), w) || !s.isFor(bob.p(), w) {
		t.Error("it is not there for him who did it and for his friend")
	}
	if ann.p().party = nil; s.isFor(bob.p(), w) != true {
		t.Error("he has lost it")
	}
}

// Who has their own chair has it for good: everybody sees it in the real
// hall, also after a closed game and while they are away. They may go up to
// supper from the lantern, with a friend or alone, and go home from there.
func TestTheirOwnSeatAndSupper(t *testing.T) {
	t.Parallel()
	s, q, rs := feastAt(t, "seat_at_the_table", "", "Ann", "Bob")
	ann, bob := rs[0], rs[1]
	chairs := func(r *robot) (n int) {
		for k := range r.props {
			if k.prop == chairProp {
				n++
			}
		}
		return n
	}
	settle(s, 1, ann, bob)
	if chairs(bob) != 0 {
		t.Fatal("there is a chair, and nobody earned one")
	}
	ann.ask(proto.UseLasting{ID: "supper_any_time"})
	if settle(s, 1, ann, bob); ann.in != proto.Land {
		t.Fatal("she is at supper, and did not earn it")
	}
	j := ann.p().journal.With(quest.Entry{ID: q.ID, Done: true})
	j.Opens = append(slices.Clone(j.Opens), ownSeat, "supper_any_time")
	slices.Sort(j.Opens)
	j.Opens = slices.Compact(j.Opens)
	s.setJournal(ann.p(), j)
	settle(s, 1, ann, bob)
	if chairs(ann) != 1 || chairs(bob) != 1 {
		t.Errorf("she sees %d chairs and he %d", chairs(ann), chairs(bob))
	}
	ann.ask(proto.UseLasting{ID: "supper_any_time"})
	if settle(s, 1, ann); ann.in != proto.Land {
		t.Error("she went up from far away")
	}
	at, hall := s.supperWay(ann.p())
	if hall == nil {
		t.Fatal("there is no way up")
	}
	ann.p().pos = at.at
	ann.ask(proto.UseLasting{ID: "supper_any_time"})
	settle(s, 1, ann, bob)
	if ann.in != proto.Scene || ann.p().q.scene == nil || !ann.p().q.scene.supper {
		t.Fatalf("she is in world %d", ann.in)
	}
	if chairs(ann) != 1 {
		t.Errorf("up there she sees %d chairs", chairs(ann))
	}
	if settle(s, 30, ann, bob); ann.in != proto.Scene {
		t.Error("supper ended by itself")
	}
	ann.ask(proto.Travel{To: proto.Land})
	if settle(s, 1, ann, bob); ann.in != proto.Land {
		t.Error("she cannot go home")
	}
	s.Leave(ann.who)
	s = again(t, s)
	bob.enter(s)
	if settle(s, 1, bob); chairs(bob) != 1 {
		t.Errorf("she is away, and after a closed game he sees %d chairs", chairs(bob))
	}
}

// No two keepers of a full server have their chairs in one place.
func TestEveryChairHasItsOwnPlace(t *testing.T) {
	t.Parallel()
	seen := map[[3]float64]int{}
	for n := 1; n <= 24; n++ {
		by, _ := chairFrom(n)
		if o := seen[by]; o > 0 {
			t.Errorf("the chairs of %d and %d are in one place", o, n)
		}
		seen[by] = n
	}
}

// Who did every quest has all the giants at the table, and a thing for each
// quest before the story's last two.
func TestTheFeastHasEverybodyAndEverything(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	q := s.questBook().Quest("seat_at_the_table")
	ann := newRobot(t, s, "Ann")
	s.Leave(ann.who)
	if _, err := s.SkipToStepOfAll(ann.who, s.questBook(), q.ID, q.Step("round_table")+1); err != nil {
		t.Fatal(err)
	}
	ann.enter(s)
	settle(s, 6, ann)
	if ann.in != proto.Scene {
		t.Fatalf("she is in world %d", ann.in)
	}
	for _, m := range s.hallOf(q).Cast {
		if _, ok := ann.cast[m.Who]; !ok {
			t.Errorf("%s is not at the feast", m.Who)
		}
	}
	for _, m := range s.questBook().Cast.Members {
		if _, ok := ann.cast[m.ID]; m.Seat > 0 && !ok {
			t.Errorf("%s has a seat in the hall and is not at the feast", m.ID)
		}
	}
	pr, _ := q.Prop("friend_glow")
	for i, spot := range pr.Spots {
		if _, ok := ann.props[questThing{q.ID, pr.ID, i + 1}]; !ok {
			t.Errorf("there is nothing of %s", spot.When.Done)
		}
	}
	for _, o := range s.questBook().Quests {
		if o.ID == "the_warm_thing" || o == q {
			continue // nobody comes to the feast without the one, and the other is the feast
		}
		if !slices.ContainsFunc(pr.Spots, func(p quest.Spot) bool { return p.When != nil && p.When.Done == o.ID }) {
			t.Errorf("%s puts nothing on the table", o.ID)
		}
	}
}

// The gold mark is on what the dragon holds for as long as the scene plays.
func TestTheEggHasTheMark(t *testing.T) {
	t.Parallel()
	s, q, rs := feastAt(t, "the_warm_thing", "light_moves", "Ann")
	ann := rs[0]
	settle(s, 2, ann)
	if ann.in != proto.Scene {
		t.Fatalf("she is in world %d", ann.in)
	}
	egg, _ := q.Prop("egg")
	if m := ann.marker; m.Step != "light_moves" || len(m.Marks) != 1 || flat(m.Marks[0], *egg.Spots[0].Place.At) > 1 {
		t.Errorf("the marks are %+v", m)
	}
}

// Who is up at supper and follows a quest whose step is in the same hall is
// in that step: it goes on, and they stay where they stand.
func TestAStepInTheHallGoesOnFromSupper(t *testing.T) {
	t.Parallel()
	s, _, rs := feastAt(t, "moved_the_moon", "", "Ann")
	ann := rs[0]
	settle(s, 1, ann)
	q := s.questBook().Quest("moved_the_moon")
	j := ann.p().journal.With(quest.Entry{ID: "seat_at_the_table", Done: true})
	j.Opens = append(slices.Clone(j.Opens), "supper_any_time")
	j.Following = ""
	s.setJournal(ann.p(), j)
	at, hall := s.supperWay(ann.p())
	if hall == nil {
		t.Fatal("there is no way up")
	}
	ann.p().pos = at.at
	ann.ask(proto.UseLasting{ID: "supper_any_time"})
	settle(s, 1, ann)
	if c := ann.p().q.scene; c == nil || !c.supper {
		t.Fatalf("she is not at supper: %+v", c)
	}
	step := q.Steps[len(q.Steps)-1]
	if q.SceneOf(len(q.Steps)-1) != hall.ID {
		t.Fatalf("%s is not in the hall", step.ID)
	}
	ann.p().pos[0]++
	stood := ann.p().pos
	j = ann.p().journal.With(quest.Entry{ID: q.ID, Step: step.ID})
	j.Following = q.ID
	s.setJournal(ann.p(), j)
	settle(s, 0.5, ann)
	if c := ann.p().q.scene; c == nil || c.supper || c.quest != q.ID {
		t.Fatalf("she is in %+v", c)
	}
	if flat(ann.p().pos, stood) > 1 {
		t.Errorf("she stood at %v, and is at %v", stood, ann.p().pos)
	}
	until(t, s, "the step", 60, func() bool { e, _ := ann.p().journal.Quest(q.ID); return e.Done }, ann)
}
