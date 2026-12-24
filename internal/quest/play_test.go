package quest

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// What a wrong or a second go does to each kind of step: nothing is lost but
// an order's row, and nothing counts twice.
func TestTheRulesOfAStep(t *testing.T) {
	t.Parallel()
	find := &Step{Find: &Find{Prop: "sock", Count: 2}}
	order := &Step{Order: &Order{Prop: "lamp", Spots: []int{2, 1, 3}}}
	doors := &Step{Order: &Order{Prop: "lamp", Spots: []int{2, 1, 3}, Back: true}}
	defeat := &Step{Defeat: &Defeat{Foes: []Foe{{Kind: "wolf", Count: 2}, {Kind: "wisp", Count: 1}}}}
	build := &Step{Build: &Build{Checks: []BuildCheck{{What: "door", Count: 1}, {What: "light", Count: 1}}}}
	choose := &Step{Choose: &Choose{Who: "pip", Talk: "which"}}
	match := &Step{Match: &Match{Pairs: []Pair{{Prop: "cup"}, {Prop: "spoon"}}}}
	follow := &Step{Follow: &Follow{Path: make([]Place, 3)}}
	for _, c := range []struct {
		name   string
		s      *Step
		e      Entry
		d      Did
		helped bool
		out    Outcome
		count  int
		marks  []string
	}{
		{"a first sock", find, Entry{}, Did{What: DidTake, Prop: "sock", Spot: 3}, false, Counted, 1, []string{"sock_3"}},
		{"the same sock", find, Entry{Count: 1, Marks: []string{"sock_3"}}, Did{What: DidTake, Prop: "sock", Spot: 3}, false, Nothing, 1, []string{"sock_3"}},
		{"the last sock", find, Entry{Count: 1, Marks: []string{"sock_3"}}, Did{What: DidTake, Prop: "sock", Spot: 1}, false, StepDone, 2, []string{"sock_3", "sock_1"}},
		{"no sock", find, Entry{}, Did{What: DidTake, Prop: "hat", Spot: 1}, false, Nothing, 0, nil},
		{"spot 0", find, Entry{}, Did{What: DidTake, Prop: "sock"}, false, Nothing, 0, nil},
		{"the first lamp", order, Entry{}, Did{What: DidUse, Prop: "lamp", Spot: 2}, false, Counted, 1, []string{"lamp_2"}},
		{"a wrong lamp", order, Entry{Count: 1, Marks: []string{"lamp_2"}}, Did{What: DidUse, Prop: "lamp", Spot: 3}, false, Again, 0, nil},
		{"a wrong lamp after the answer", order, Entry{Count: 1, Marks: []string{"lamp_2"}}, Did{What: DidUse, Prop: "lamp", Spot: 3}, true, Again, 1, []string{"lamp_2"}},
		{"a lamp that burns", order, Entry{Count: 1, Marks: []string{"lamp_2"}}, Did{What: DidUse, Prop: "lamp", Spot: 2}, false, Nothing, 1, []string{"lamp_2"}},
		{"a wrong door shuts one", doors, Entry{Count: 2, Marks: []string{"lamp_2", "lamp_1"}}, Did{What: DidUse, Prop: "lamp", Spot: 4}, false, Again, 1, []string{"lamp_2"}},
		{"a wrong door with none open", doors, Entry{}, Did{What: DidUse, Prop: "lamp", Spot: 3}, false, Again, 0, nil},
		{"a tired door stays open", doors, Entry{Count: 1, Marks: []string{"lamp_2"}}, Did{What: DidUse, Prop: "lamp", Spot: 3}, true, Again, 1, []string{"lamp_2"}},
		{"two foes", defeat, Entry{}, Did{What: DidCalm, N: 2}, false, Counted, 2, nil},
		{"more foes than there are", defeat, Entry{Count: 2}, Did{What: DidCalm, N: 9}, false, StepDone, 3, nil},
		{"less than no foes", defeat, Entry{Count: 2}, Did{What: DidCalm, N: -5}, false, Nothing, 2, nil},
		{"a door", build, Entry{}, Did{What: DidBuild, N: 1}, false, Counted, 1, nil},
		{"the door taken away", build, Entry{Count: 1}, Did{What: DidBuild}, false, Counted, 0, nil},
		{"both", build, Entry{Count: 1}, Did{What: DidBuild, N: 2}, false, StepDone, 2, nil},
		{"a talk without an answer", choose, Entry{}, Did{What: DidTalk, Talk: "which"}, false, Nothing, 0, nil},
		{"an answer", choose, Entry{}, Did{What: DidTalk, Talk: "which", Choice: "soup"}, false, StepDone, 0, nil},
		{"another talk", choose, Entry{}, Did{What: DidTalk, Talk: "hello", Choice: "soup"}, false, Nothing, 0, nil},
		{"a pair", match, Entry{}, Did{What: DidBring, Prop: "spoon", Spot: 1}, false, Counted, 1, []string{"spoon_1"}},
		{"no pair", match, Entry{}, Did{What: DidBring, Prop: "fork", Spot: 1}, false, Nothing, 0, nil},
		{"a place of the path that is past", follow, Entry{Count: 2}, Did{What: DidWalk, N: 1}, false, Nothing, 2, nil},
		{"the end of the path", follow, Entry{Count: 2}, Did{What: DidWalk, N: 3}, false, StepDone, 3, nil},
		{"something of another kind", follow, Entry{}, Did{What: DidScene}, false, Nothing, 0, nil},
	} {
		before := slices.Clone(c.e.Marks)
		got, out := c.s.Do(c.e, c.d, c.helped)
		if out != c.out || got.Count != c.count || !slices.Equal(got.Marks, c.marks) {
			t.Errorf("%s: %+v, outcome %d; want count %d, marks %v, outcome %d", c.name, got, out, c.count, c.marks, c.out)
		}
		if !slices.Equal(c.e.Marks, before) {
			t.Errorf("%s: the entry given was changed", c.name)
		}
	}
}

// When a quest is there to take: all of quests, one of any, the level, the
// weapon; and "I know all this!" stands for the lessons.
func TestWhatAQuestNeeds(t *testing.T) {
	t.Parallel()
	b := &Book{Quests: []*Quest{{ID: "a", Chapter: "lessons"}, {ID: "b", Chapter: "lessons"}, {ID: "c", Chapter: "odd_jobs"}}}
	done := func(ids ...string) (j Journal) {
		for _, id := range ids {
			j = j.With(Entry{ID: id, Done: true})
		}
		return j
	}
	bow := Keeper{Level: 5, Has: func(t progress.Type) bool { return t == progress.Bow }}
	for _, c := range []struct {
		name  string
		needs Needs
		j     Journal
		k     Keeper
		want  bool
	}{
		{"nothing", Needs{}, Journal{}, Keeper{}, true},
		{"all, one done", Needs{Quests: []string{"a", "c"}}, done("a"), bow, false},
		{"all done", Needs{Quests: []string{"a", "c"}}, done("a", "c"), bow, true},
		{"any, none done", Needs{Any: []string{"a", "c"}}, done("b"), bow, false},
		{"any, one done", Needs{Any: []string{"a", "c"}}, done("c"), bow, true},
		{"the level", Needs{Level: 6}, Journal{}, bow, false},
		{"the weapon", Needs{Weapon: "bow"}, Journal{}, bow, true},
		{"another weapon", Needs{Weapon: "sling"}, Journal{}, bow, false},
		{"lessons, known", Needs{Quests: []string{"a", "b"}}, Journal{KnowsAll: true}, bow, true},
		{"no lesson, known", Needs{Quests: []string{"c"}}, Journal{KnowsAll: true}, bow, false},
	} {
		if got := b.Met(&Quest{ID: "x", Needs: c.needs}, c.j, c.k); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if q := b.Quest("a"); b.Open(q, done("a"), bow) || !b.Open(q, Journal{}, bow) {
		t.Error("a quest done is open, or a new one is not")
	}
}

// A journal from before a quest's file changed is put right, and one that is
// right is left as it is.
func TestAJournalIsMended(t *testing.T) {
	t.Parallel()
	place := Place{In: InHearth}
	q := &Quest{ID: "q", Props: []Prop{{ID: "sock", Spots: []Spot{{Place: place}, {Place: place}}}}, Steps: []Step{
		{ID: "find", Find: &Find{Prop: "sock", Count: 2}},
		{ID: "order", Order: &Order{Prop: "sock", Spots: []int{2, 1}}},
		{ID: "walk", Follow: &Follow{Path: []Place{place, place}}},
	}}
	b := &Book{Quests: []*Quest{q}}
	for _, c := range []struct {
		name      string
		was, want Entry
	}{
		{"right", Entry{ID: "q", Step: "find", Count: 1, Marks: []string{"sock_2"}}, Entry{ID: "q", Step: "find", Count: 1, Marks: []string{"sock_2"}}},
		{"a step that is gone", Entry{ID: "q", Step: "dance", Count: 7, Choices: []string{"soup"}}, Entry{ID: "q", Step: "find", Choices: []string{"soup"}}},
		{"a mark that is gone", Entry{ID: "q", Step: "find", Count: 2, Marks: []string{"sock_9", "sock_1"}}, Entry{ID: "q", Step: "find", Count: 1, Marks: []string{"sock_1"}}},
		{"all done", Entry{ID: "q", Step: "find", Count: 2, Marks: []string{"sock_2", "sock_1"}}, Entry{ID: "q", Step: "find", Count: 1, Marks: []string{"sock_2"}}},
		{"another order", Entry{ID: "q", Step: "order", Count: 1, Marks: []string{"sock_1"}}, Entry{ID: "q", Step: "order"}},
		{"too far", Entry{ID: "q", Step: "walk", Count: 5}, Entry{ID: "q", Step: "walk", Count: 1}},
		{"a quest that is gone", Entry{ID: "old", Step: "x", Count: 5}, Entry{ID: "old", Step: "x", Count: 5}},
		{"done", Entry{ID: "q", Done: true}, Entry{ID: "q", Done: true}},
	} {
		j := b.Mend(Journal{}.With(c.was))
		if got, _ := j.Quest(c.was.ID); !got.same(c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if j := b.Mend(Journal{Following: "gone"}); j.Following != "" {
		t.Error("a quest that was never taken is still followed")
	}
	j := Journal{}.With(Entry{ID: "old", Step: "x"})
	j.Following = "old"
	if !b.Mend(j).Equal(j) {
		t.Error("a quest that is not in this book was changed")
	}
}
