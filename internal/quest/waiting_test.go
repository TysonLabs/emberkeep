package quest

import (
	"slices"
	"testing"
)

// The game's book has every quest that is written but those that wait, and a
// quest it offers asks for nothing the engine lacks and for no quest that
// waits. This fails when a line leaves Waiting too early.
func TestAnOfferedQuestCanBePlayed(t *testing.T) {
	for _, id := range Waiting {
		if Written().Quest(id) == nil {
			t.Errorf("Waiting names %q, and there is no such quest", id)
		}
		if Built().Quest(id) != nil {
			t.Errorf("%s waits, and the game offers it", id)
		}
	}
	if n := len(Built().Quests) + len(Waiting); n != len(Written().Quests) {
		t.Errorf("%d quests are offered or wait, and %d are written", n, len(Written().Quests))
	}
	for _, q := range Built().Quests {
		if l := q.Lacks(); len(l) > 0 {
			t.Errorf("%s asks for %v, which the engine does not do yet: put it back on Waiting", q.ID, l)
		}
		for _, id := range slices.Concat(q.Needs.Quests, q.Needs.Any) {
			if Waits(id) {
				t.Errorf("%s needs %s, which waits", q.ID, id)
			}
		}
	}
}

// What the new parts of the format refuse, each in its own group's check.
func TestTheNewPartsAreChecked(t *testing.T) {
	good := func() *Quest {
		return &Quest{Props: []Prop{{ID: "cup", Spots: make([]Spot, 2)}}, Talks: []Talk{{ID: "a"}}}
	}
	for _, c := range []struct {
		name string
		step Step
		ok   bool
	}{
		{"a talk on a count", Step{Says: []Say{{Talk: "a", On: OnCount, N: 3}}}, true},
		{"a talk on a thing", Step{Says: []Say{{Talk: "a", On: OnThing, Prop: "cup", Spot: 2}}}, true},
		{"a talk on a thing that is not there", Step{Says: []Say{{Talk: "a", On: OnThing, Prop: "cup", Spot: 3}}}, false},
		{"a talk that is not there", Step{Says: []Say{{Talk: "b", On: OnWrong}}}, false},
		{"a talk with a count for nothing", Step{Says: []Say{{Talk: "a", On: OnWrong, N: 1}}}, false},
		{"a talk to nobody", Step{Says: []Say{{Talk: "a", On: OnGiven}}}, false},
		{"one who is gone", Step{People: []Person{{Who: "cook", Gone: true}}}, true},
		{"one who is gone and follows", Step{People: []Person{{Who: "cook", Gone: true, Follows: true}}}, false},
		{"jumps", Step{Go: &Go{Jumps: 5}}, true},
		{"jumps without moving", Step{Go: &Go{Jumps: 5, Still: 2}}, false},
		{"a brick turned once", Step{Carry: &Carry{Turns: 1, Flip: true}}, true},
		{"a brick turned all the way", Step{Carry: &Carry{Turns: 4}}, false},
		{"carried on the nose", Step{Carry: &Carry{How: "nose"}}, false},
		{"one mirror", Step{Use: &Use{Aim: "cup", Mirrors: 1}}, true},
		{"mirrors that are not there", Step{Use: &Use{Aim: "cup", Mirrors: 3}}, false},
		{"a group of one", Step{AnyOrder: "notes"}, false},
		{"turns of nobody", Step{Scene: &Scene{Waves: 2}}, false},
	} {
		f, q := &faults{}, good()
		q.Steps = []Step{c.step}
		q.checkPeople(f, "steps[1]", c.step)
		q.checkThings(f, "steps[1]", c.step)
		q.checkScenes(f, "steps[1]", 0)
		if (f.err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, f.err)
		}
	}
}

// A journal of form 1, as 2.2 and 2.3 wrote it, is read with no step done out
// of turn.
func TestAJournalOfFormOne(t *testing.T) {
	old := []byte{1, 0, 1, 'a', 1, 1, 'a', 0, 1, 's', 2, 0, 0, 0, 0, 0}
	j, rest, err := ReadJournal(old)
	if err != nil || len(rest) > 0 {
		t.Fatal(err, rest)
	}
	want := Journal{Following: "a"}.With(Entry{ID: "a", Step: "s", Count: 2})
	if !j.Equal(want) {
		t.Errorf("%+v", j)
	}
	e, _ := j.Quest("a")
	e.Did = []string{"z", "b"}
	j = j.With(e)
	if got, _, err := ReadJournal(j.Append(nil)); err != nil || !got.Equal(j) || got.Equal(want) {
		t.Errorf("written and read again: %+v, %v", got, err)
	}
}

// A talk in the middle of a step is said at its moment and at no other.
func TestWhatIsSaidInTheMiddle(t *testing.T) {
	s := Step{Order: &Order{Prop: "house", Spots: []int{3, 1}}, Says: []Say{
		{Talk: "helmet", On: OnThing, Prop: "house", Spot: 2}, {Talk: "half", On: OnCount, N: 1}, {Talk: "no", On: OnWrong},
	}}
	e := Entry{}
	for _, c := range []struct {
		spot int
		want string
	}{{1, "no"}, {2, "helmet"}, {3, "half"}, {3, ""}, {1, ""}} {
		d := Did{What: DidUse, Prop: "house", Spot: c.spot}
		n, out := s.Do(e, d, false)
		if got := s.SaysAt(d, e.Count, n.Count, out); got != c.want {
			t.Errorf("house %d after %v: %q is said, not %q", c.spot, e.Marks, got, c.want)
		}
		e = n
	}
}
