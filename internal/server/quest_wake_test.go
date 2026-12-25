package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// atStep is a robot who comes on to a step of a quest of the game, by its id;
// "" is just before the quest.
func atStep(t *testing.T, id, step string) (*Server, *robot) {
	t.Helper()
	return atStepOf(t, Config{Seed: 7, Capacity: 2}, id, step)
}

// atStepOf is atStep in the world of a config.
func atStepOf(t *testing.T, c Config, id, step string) (*Server, *robot) {
	t.Helper()
	s, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	r := newRobot(t, s, "Ann")
	s.Leave(r.who)
	b := s.questBook()
	if _, err := s.SkipToStep(r.who, b, id, b.Quest(id).Step(step)+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	pass(s, 0.5)
	r.hear()
	return s, r
}

// till plays until a quest is on a step.
func (r *robot) till(id, step string) {
	r.t.Helper()
	for range 3000 {
		if r.stepIn(id) == step {
			pass(r.s, 0.5)
			r.hear()
			return
		}
		r.play()
		r.s.Tick(0.1)
		r.hear()
	}
	r.t.Fatalf("%s never came to %s: it is on %q", id, step, r.stepIn(id))
}

// The Gardener sleeps in the cold brazier until it is lit: taking the quest
// does not wake her, and she is never awake beside a brazier that is cold.
func TestTheGardenerWakesByTheBrazier(t *testing.T) {
	t.Parallel()
	// How far her place is from the brazier, at least. In the Home Hex it is
	// nearer than in the giant Keep.
	t.Run("home", func(t *testing.T) { t.Parallel(); gardenerWakes(t, false, 3) })
	t.Run("old", func(t *testing.T) { t.Parallel(); gardenerWakes(t, true, 8) })
}

func gardenerWakes(t *testing.T, old bool, apart float64) {
	t.Helper()
	s, r := atStepOf(t, Config{Seed: 7, Capacity: 2, OldLayout: old}, "polite_weeds", "")
	p := r.p()
	met := func() bool { return slices.Contains(p.journal.Met, "gardener") }
	r.ask(proto.QuestAct{Act: proto.QuestTake, Quest: "polite_weeds"})
	for _, step := range []string{"lantern", "others", "brazier"} {
		r.till("polite_weeds", step)
		if met() {
			t.Fatalf("she is awake on step %s", step)
		}
	}
	for i := 0; i < 50 && r.in != proto.Land; i++ {
		r.ask(proto.Travel{To: proto.Land})
		pass(s, 0.3)
		r.hear()
	}
	c, cold := r.cast["gardener"], r.props[questThing{"polite_weeds", "cold_brazier", 1}]
	if !c.Shown || c.Awake || math.Hypot(c.Pos[0]-cold.Pos[0], c.Pos[2]-cold.Pos[2]) > 0.5 {
		t.Errorf("before it is lit she is %+v, and her brazier %+v", c, cold)
	}
	r.till("polite_weeds", "gardener")
	m, _ := s.questBook().Cast.Member("gardener")
	home, ok := s.questPlace(p, nil, "", *m.Place)
	if c := r.cast["gardener"]; !met() || !c.Shown || !c.Awake || !ok || dist(c.Pos, home.at) > 0.1 || math.Hypot(c.Pos[0]-cold.Pos[0], c.Pos[2]-cold.Pos[2]) < apart {
		t.Errorf("after it is lit she is %+v, her brazier is at %v and her place at %v", c, cold.Pos, home.at)
	}
	// One who is put past it, as a friend who joins there, has her awake.
	b := s.questBook()
	q := b.Quest("polite_weeds")
	for i, st := range q.Steps {
		if j := (quest.Journal{}).Awake(q, i); slices.Contains(j.Met, "gardener") != (i > q.Step("brazier")) {
			t.Errorf("on step %s: %v are awake", st.ID, j.Met)
		}
	}
}

// The last lesson ends by the great stair, and the next quest begins there: a
// keeper who followed the one is on the other.
func TestTheLessonsLeadOn(t *testing.T) {
	t.Parallel()
	_, r := atStep(t, "better_together", "stair")
	r.till("polite_weeds", "lantern")
	if r.journal.Following != "polite_weeds" || !r.journal.Done("better_together") || len(r.rewards) != 1 {
		t.Errorf("the journal is %+v, with %d rewards", r.journal, len(r.rewards))
	}
	done, taken := -1, -1
	for i, n := range r.notes {
		switch {
		case n.Note == proto.NoteQuestDone && n.Quest == "better_together":
			done = i
		case n.Note == proto.NoteQuestTaken && n.Quest == "polite_weeds":
			taken = i
		}
	}
	if done < 0 || taken < done {
		t.Errorf("done was note %d, and the next one taken %d", done, taken)
	}
}

// Each giant of a written quest sleeps in the cold brazier that a step lights,
// Pip offers their quest until then, and they are awake at their own place
// after. The Child was hiding: it wakes as it is found, and not before.
func TestEveryGiantWakesByTheirBrazier(t *testing.T) {
	t.Parallel()
	b := quest.Written()
	s, err := New(Config{Seed: 7, Capacity: 1, Quests: b})
	if err != nil {
		t.Fatal(err)
	}
	r := newRobot(t, s, "Ann")
	at := func(q *quest.Quest, step int) {
		s.Leave(r.who)
		if _, err := s.SkipToStep(r.who, b, q.ID, step); err != nil {
			t.Fatal(err)
		}
		r.enter(s)
		pass(s, 0.5)
		r.hear()
	}
	n := 0
	for _, m := range b.Cast.Members {
		q, bowl, ok := b.ColdOf(m.ID)
		if !ok {
			continue
		}
		n++
		at(q, 0)
		if by := q.OfferedBy(r.journal); by != "pip" {
			t.Errorf("%s: %s offers it asleep", q.ID, by)
		}
		fire, _ := s.questPlace(r.p(), q, "", bowl.Spots[0].Place)
		if c := r.cast[m.ID]; !c.Shown || c.Awake || dist(c.Pos, fire.at) > 0.5 {
			t.Errorf("before %s: %s is %+v", q.ID, m.ID, c)
		}
		s.Leave(r.who)
		at(q, len(q.Steps))
		if by := q.OfferedBy(r.journal); by != q.Giver {
			t.Errorf("%s: %s offers it to one who woke %s", q.ID, by, q.Giver)
		}
		p := r.p()
		p.journal = quest.Journal{}.With(quest.Entry{ID: q.ID, Done: true})
		p.journal, _ = p.journal.Meet(m.ID)
		pass(s, 0.5)
		r.hear()
		home, ok := s.questPlace(p, nil, "", *m.Place)
		if c := r.cast[m.ID]; r.in == proto.Land && (!ok || !c.Shown || !c.Awake || dist(c.Pos, home.at) > 0.1 || c.Clip != m.Rest) {
			t.Errorf("after %s: %s is %+v, and lives at %v", q.ID, m.ID, c, home.at)
		}
	}
	if n < 10 {
		t.Errorf("%d giants have a cold brazier", n)
	}
	q := b.Quest("hide_and_seek")
	for i, st := range q.Steps {
		at(q, i+1)
		if awake := slices.Contains(r.journal.Met, "giant_child"); awake != (i >= q.Step("found")) {
			t.Errorf("on step %s the Child is awake: %v", st.ID, awake)
		}
		if c := r.cast["giant_child"]; i > 0 && i < q.Step("found") && c.Shown {
			t.Errorf("on step %s the Child is seen: %+v", st.ID, c)
		}
	}
}

// Until a quest that wakes a giant is in the game, no cold brazier of theirs
// stands about.
func TestAGiantNobodyCanWakeIsNotThere(t *testing.T) {
	t.Parallel()
	_, r := atStep(t, "polite_weeds", "gardener")
	for _, m := range quest.Built().Cast.Members {
		if _, _, ok := quest.Built().ColdOf(m.ID); !ok && m.Seat > 1 && r.cast[m.ID].Shown {
			t.Errorf("%s is there: %+v", m.ID, r.cast[m.ID])
		}
	}
}
