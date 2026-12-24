package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A lasting thing is refused to who has not earned it, and an id of nothing
// stops no server.
func TestALastingThingIsOnlyForWhoHasIt(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := newRobot(t, s, "Ann")
	at := ann.p().pos
	for _, id := range []string{"high_lantern", "supper_any_time", "", "Nothing!"} {
		was := ann.noted(proto.NoteQuestRefused)
		ann.ask(proto.UseLasting{ID: id})
		if ann.noted(proto.NoteQuestRefused) != was+1 {
			t.Errorf("%q is not refused", id)
		}
	}
	if ann.p().pos != at {
		t.Errorf("she went from %v to %v", at, ann.p().pos)
	}
}

// Who did One Boot takes the blankets' quest at its second step: the
// Quartermaster is awake, and there is no brazier to light.
func TestAQuestIsTakenAtTheFirstStepThatIsTheirs(t *testing.T) {
	t.Parallel()
	for _, did := range []bool{false, true} {
		s := newServer(t, 1)
		s.quests = quest.Written()
		ann := newRobot(t, s, "Ann")
		q := s.quests.Quest("who_took_blankets")
		p := ann.p()
		for _, id := range q.Needs.Quests {
			p.journal = p.journal.With(quest.Entry{ID: id, Done: true})
		}
		want := "brazier"
		if did {
			p.journal, want = p.journal.With(quest.Entry{ID: "one_boot", Done: true}), "forty"
		}
		s.takeQuest(p, q.ID)
		if e, _ := p.journal.Quest(q.ID); e.Step != want {
			t.Errorf("one_boot done is %t, and she is at %q, want %q", did, e.Step, want)
		}
	}
}

// A step says how long its film is, where the set piece's own length is not
// right for it: the Hall at supper has a short one and a long one.
func TestAStepSaysHowLongItsFilmIs(t *testing.T) {
	t.Parallel()
	c := &questScene{stage: &quest.Stage{Seconds: 6}}
	own, long := questView{s: &quest.Step{Scene: &quest.Scene{ID: "a"}}}, questView{s: &quest.Step{Scene: &quest.Scene{ID: "a", Seconds: 30}}}
	if a, b := filmTime(own, c), filmTime(long, c); a != 6 || b != 30 {
		t.Errorf("they are %v and %v seconds", a, b)
	}
}
