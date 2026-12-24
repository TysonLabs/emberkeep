package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A quest that waits is not to be had in the game, whoever asks. In a
// playtest (-quest) a keeper stands on any step of the later quests, and what
// a step says in its middle is heard: which giant house somebody knocks on.
func TestAQuestThatWaits(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := newRobot(t, s, "Ann")
	p := s.at(ann.who)
	p.char.Level = 10
	p.journal = quest.Journal{KnowsAll: true}.With(quest.Entry{ID: "polite_weeds", Done: true})
	for _, id := range quest.Waiting {
		ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
	}
	if len(p.journal.Quests) != 1 || ann.noted(proto.NoteQuestRefused) != len(quest.Waiting) {
		t.Errorf("the journal has %+v, and %d of %d were refused", p.journal.Quests, ann.noted(proto.NoteQuestRefused), len(quest.Waiting))
	}

	s, err := New(Config{Seed: 7, Capacity: 1, Quests: quest.Written()})
	if err != nil {
		t.Fatal(err)
	}
	ann = newRobot(t, s, "Ann")
	for _, q := range quest.Written().Quests {
		if q.Chapter == quest.Chapters[0].ID {
			continue // the lessons
		}
		id := q.ID
		for n := range q.Steps {
			s.Leave(ann.who)
			if _, err := s.SkipToStep(ann.who, quest.Written(), id, n+1); err != nil {
				t.Fatalf("%s, step %d: %v", id, n+1, err)
			}
			ann.enter(s)
			pass(s, 0.5)
			ann.hear()
			if e, ok := s.at(ann.who).journal.Quest(id); !ok || e.Done {
				t.Errorf("%s, step %d: the entry is %+v", id, n+1, e)
			}
		}
	}

	q := quest.Written().Quest("one_boot")
	s.Leave(ann.who)
	if _, err := s.SkipToStep(ann.who, quest.Written(), q.ID, q.Step("right_house")+1); err != nil {
		t.Fatal(err)
	}
	ann.enter(s)
	houses, _ := q.Prop("new_house")
	x, y, z := s.land.KeepOrigin()
	var heard []string
	for _, n := range []int{2, 1} {
		at := houses.Spots[n-1].Place.At
		ann.talk = nil
		ann.walk([3]float64{at[0] + float64(x), at[1] + float64(y), at[2] + float64(z)})
		ann.ask(proto.PropAct{Act: proto.PropUse, Quest: q.ID, Prop: "new_house", Spot: n})
		if ann.talk != nil {
			heard = append(heard, ann.talk.Talk)
			ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: q.ID, Talk: ann.talk.Talk})
		}
	}
	if e, _ := s.at(ann.who).journal.Quest(q.ID); !slices.Equal(heard, []string{"new_house_2", "new_house_1"}) || e.Step != "right_house" {
		t.Errorf("heard %v on step %s", heard, e.Step)
	}
}
