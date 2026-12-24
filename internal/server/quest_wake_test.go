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
	s, err := New(Config{Seed: 7, Capacity: 2})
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
	s, r := atStep(t, "polite_weeds", "")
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
	if c := r.cast["gardener"]; !met() || !c.Shown || !c.Awake || math.Hypot(c.Pos[0]-cold.Pos[0], c.Pos[2]-cold.Pos[2]) < 8 {
		t.Errorf("after it is lit she is %+v", c)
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
