package quest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func met(who ...string) (j Journal) {
	for _, w := range who {
		j, _ = j.Meet(w)
	}
	return j
}

// What goes round goes to each who is awake, then to the last of them, then
// to its place; and a journal read again in the middle keeps who had it.
func TestWhatGoesRound(t *testing.T) {
	note := Prop{ID: "note", Spots: []Spot{{Place: Place{In: InHearth}}}}
	s := Step{ID: "round", Kind: KindCarry, Carry: &Carry{Prop: "note", Count: 1, To: Place{Near: "pip"}, Round: []string{"a", "b", "c", "last"}},
		Says: []Say{{Talk: "for_c", On: OnGiven, Who: "c"}}}
	q := &Quest{ID: "q", Props: []Prop{note}, Steps: []Step{s}}
	j := (&Book{}).There(q, 0, met("c", "a"))
	e := q.Start()
	for _, who := range []string{"a", "c", "last"} {
		if n := s.NextStop(e, j); n != who {
			t.Fatalf("after %v the next is %q, not %q", e.Marks, n, who)
		}
		d := Did{What: DidGive, Who: who}
		n, out := s.Do(e, d, false)
		if out != Counted {
			t.Fatalf("giving it to %s: %v", who, out)
		}
		if said := s.SaysAt(d, e.Count, n.Count, out); (said == "for_c") != (who == "c") {
			t.Errorf("%s: %q is said", who, said)
		}
		if again, out := s.Do(n, d, false); out != Nothing || len(again.Marks) != len(n.Marks) {
			t.Errorf("giving it to %s twice counts", who)
		}
		if e = q.mend(n); !e.same(n) {
			t.Errorf("read again it is %+v, not %+v", e, n)
		}
	}
	if n, of, ok := s.RoundOf(e, j); s.NextStop(e, j) != "" || n != 3 || of != 4 || !ok {
		t.Errorf("at the end %d of %d, %v, and next is %q", n, of, ok, s.NextStop(e, j))
	}
	if _, out := s.Do(e, Did{What: DidGive, Who: "nobody"}, false); out != Nothing {
		t.Error("anybody may have it")
	}
	if _, out := s.Do(e, Did{What: DidBring, Prop: "note", Spot: 1}, false); out != StepDone {
		t.Error("bringing it to its place does not end the step")
	}
	if n := s.Stops((&Book{}).There(q, 0, Journal{})); !slices.Equal(n, []string{"last"}) {
		t.Errorf("with nobody awake it goes to %v", n)
	}
}

// In the Great Hall at supper a round goes to those who sit there: a giant who
// is awake and has no seat yet has nothing to say from an empty chair.
func TestARoundInTheHallIsForThoseWhoSitThere(t *testing.T) {
	b := Written()
	q := b.Quest("nobody_said_stop")
	i := q.Step("round_the_table")
	j := met("gardener", "librarian", "cook").With(Entry{ID: "polite_weeds", Done: true})
	if n := q.Steps[i].Stops(b.There(q, i, j)); !slices.Equal(n, []string{"gardener", "old_keeper"}) {
		t.Errorf("the note goes to %v", n)
	}
	j = j.With(Entry{ID: "soup_of_the_century", Done: true})
	if n := q.Steps[i].Stops(b.There(q, i, j)); !slices.Equal(n, []string{"gardener", "cook", "old_keeper"}) {
		t.Errorf("with the Cook at the table the note goes to %v", n)
	}
}

// The writer's guide agrees with Book.There: supper has the giants whose
// seat-granting quests are done, not giants whose chairs are still empty.
func TestTheQuestGuideSaysWhoIsAtSupper(t *testing.T) {
	b, err := os.ReadFile("../../docs/quests.md")
	if err != nil {
		t.Fatal(err)
	}
	const want = "with `seats` it is who already has a seat there (`Book.There`)"
	if !strings.Contains(string(b), want) {
		t.Errorf("docs/quests.md does not say %q", want)
	}
}

// Two done at once do not jump over what is said at the first of them.
func TestACountThatJumpsIsSaid(t *testing.T) {
	s := Step{Defeat: &Defeat{Foes: []Foe{{Count: 5}}}, Says: []Say{{Talk: "two", On: OnCount, N: 2}}}
	d := Did{What: DidCalm, N: 3}
	n, out := s.Do(Entry{}, d, false)
	if s.SaysAt(d, 0, n.Count, out) != "two" || s.SaysAt(d, 3, 4, Counted) != "" || !s.Aside() {
		t.Error("not said once, as a small one")
	}
}

// An answer with an if is offered to who did that quest, and nobody is left
// with less than a choice.
func TestAnAnswerForWhoDidAQuest(t *testing.T) {
	talk := Talk{ID: "t", Choices: []Choice{{ID: "a"}, {ID: "b"}, {ID: "c", If: "smith_quest"}}}
	if n := len(talk.Offered(Journal{})); n != 2 {
		t.Errorf("%d answers for one who did nothing", n)
	}
	if n := len(talk.Offered(Journal{}.With(Entry{ID: "smith_quest"}))); n != 2 {
		t.Errorf("%d answers in the middle of it", n)
	}
	if n := len(talk.Offered(Journal{}.With(Entry{ID: "smith_quest", Done: true}))); n != 3 {
		t.Errorf("%d answers for one who did it", n)
	}
	talk.Choices[1].If = "other"
	f := &faults{}
	if talk.checkOffered(f, "t"); f.err == nil {
		t.Error("one answer for most is no choice")
	}
}

// Pip offers a quest until the keeper has met its giver.
func TestWhoOffersAQuest(t *testing.T) {
	q := &Quest{Giver: "librarian"}
	if q.OfferedBy(Journal{}) != "pip" || q.OfferedBy(met("librarian")) != "librarian" {
		t.Error("the wrong one offers it")
	}
	for _, q := range Written().Quests {
		if _, ok := Written().Cast.Member(q.OfferedBy(Journal{})); !ok {
			t.Errorf("%s: nobody offers it", q.ID)
		}
	}
}

// One who is woken by a step and not by their brazier sleeps until it, and
// sleeps in the brazier that was lit in vain.
func TestWokenByAStep(t *testing.T) {
	q := &Quest{ID: "q", Giver: "child", Props: []Prop{{ID: "bowl", Spots: []Spot{{}}}}, Steps: []Step{
		{ID: "light", Use: &Use{Prop: "bowl", Count: 1}},
		{ID: "look", Find: &Find{Prop: "bowl", Count: 1}, People: []Person{{Who: "child", Gone: true}}},
		{ID: "found", Talk: &TalkTo{Who: "child"}, People: []Person{{Who: "child", At: &Place{}, Wakes: true}}},
		{ID: "after"},
	}}
	for i, want := range []bool{false, false, false, true} {
		if got := slices.Contains(Journal{}.Awake(q, i).Met, "child"); got != want {
			t.Errorf("coming to step %d: awake %v", i, got)
		}
	}
	b := &Book{Quests: []*Quest{q}}
	if _, p, ok := b.ColdOf("child"); !ok || p.ID != "bowl" {
		t.Errorf("asleep in %q, %v", p.ID, ok)
	}
}

// What a file may not say of people.
func TestThePeopleOfAStepAreChecked(t *testing.T) {
	at := &Place{In: InHearth}
	carry := &Carry{Prop: "p", Count: 1, To: *at, Round: []string{"a", "b"}}
	for _, c := range []struct {
		s    Step
		want string
	}{
		{Step{People: []Person{{Who: "a", At: at, Finds: true}}}, "finds"},
		{Step{People: []Person{{Prop: "p", Gone: true, Wakes: true}}}, "one of the cast"},
		{Step{People: []Person{{Who: "a", Gone: true, Follows: true}}}, "one of them"},
		{Step{Carry: carry, Says: []Say{{Talk: "t", On: OnGiven, Who: "c"}}}, "not in carry.round"},
		{Step{Carry: &Carry{Count: 1, Round: []string{"a", "a"}}}, "twice"},
		{Step{Carry: &Carry{Count: 2, Round: []string{"a"}}}, "one thing"},
		{Step{Follow: &Follow{Also: []string{"a", "b", "c", "d"}}}, "also"},
		{Step{Carry: carry, Says: []Say{{Talk: "t", On: OnGiven, Who: "b"}}, People: []Person{{Who: "a", At: at, Wakes: true}}}, ""},
		{Step{Go: &Go{To: *at}, People: []Person{{Who: "a", At: at, Finds: true}}}, ""},
	} {
		f := &faults{}
		q := &Quest{Props: []Prop{{ID: "p", Spots: []Spot{{}, {}}}}, Talks: []Talk{{ID: "t"}}}
		q.checkPeople(f, "s", c.s)
		if (c.want == "") != (f.err == nil) || f.err != nil && !strings.Contains(f.err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", c.s, f.err, c.want)
		}
	}
}
