package quest

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A set piece's other starts are for steps that are played in it.
func TestTheStartsOfASetPieceAreForItsSteps(t *testing.T) {
	b := Written()
	for _, st := range b.Stages {
		for _, o := range st.Starts {
			if !slices.ContainsFunc(b.Quests, func(q *Quest) bool { return q.SceneOf(q.Step(o.Step)) == st.ID }) {
				t.Errorf("%s: no step %q is played in it", st.ID, o.Step)
			}
		}
	}
}

func threeNotes() *Quest {
	at := func(x float64) Place { return Place{In: InHearth, At: &[3]float64{x, 0, 0}} }
	prop := func(id string, xs ...float64) Prop {
		p := Prop{ID: id}
		for _, x := range xs {
			p.Spots = append(p.Spots, Spot{Place: at(x)})
		}
		return p
	}
	any := func(s Step) Step { s.AnyOrder = "g"; return s }
	return &Quest{ID: "q", Props: []Prop{prop("hat", 1), prop("mouse", 2), prop("found", 2), prop("lamp", 3, 4)}, Steps: []Step{
		any(Step{ID: "a", Kind: KindFind, Find: &Find{Prop: "hat", Count: 1}}),
		any(Step{ID: "b", Kind: KindFind, Find: &Find{Prop: "mouse", Count: 1}}),
		any(Step{ID: "c", Kind: KindCarry, Carry: &Carry{Prop: "found", Count: 1, To: at(9)}}),
		any(Step{ID: "d", Kind: KindUse, Use: &Use{Prop: "lamp", Count: 2}}),
		{ID: "e", Kind: KindGo, Go: &Go{To: at(9)}},
	}}
}

// Every order of doing the steps of a group ends at the step after it, and no
// order gives the step after it before all are done.
func TestEveryOrderOfAGroupEnds(t *testing.T) {
	q := threeNotes()
	did := map[string]Did{"a": {What: DidTake, Prop: "hat", Spot: 1}, "b": {What: DidTake, Prop: "mouse", Spot: 1}, "c": {What: DidBring, Prop: "found", Spot: 1}}
	var orders int
	var walk func(e Entry, lamps int, done []string)
	walk = func(e Entry, lamps int, done []string) {
		if e.Step == "e" {
			orders++
			if len(done) != 5 || len(e.Did) != 0 || len(e.Marks) != 0 || e.Count != 0 {
				t.Fatalf("after %v: %+v", done, e)
			}
			return
		}
		if n := q.mend(e); !reflect.DeepEqual(n, e) {
			t.Fatalf("after %v a saved %+v is read as %+v", done, e, n)
		}
		for _, i := range q.Opened(e) {
			id := q.Steps[i].ID
			d, one := did[id]
			if !one {
				d = Did{What: DidUse, Prop: "lamp", Spot: lamps + 1}
			}
			n, out := q.Do(e, i, d, false)
			more := lamps
			if !one {
				more++
			}
			switch {
			case one && out != StepDone, !one && lamps == 0 && out != Counted, !one && lamps == 1 && out != StepDone:
				t.Fatalf("after %v doing %s is %v", done, id, out)
			case out == StepDone:
				n = q.After(n, i)
			}
			walk(n, more, append(slices.Clone(done), id))
		}
	}
	walk(q.Start(), 0, nil)
	// a, b before c, and two times d: 5!/(2!*2) orders.
	if orders != 30 {
		t.Errorf("%d orders", orders)
	}
}

// A group of one kind of step that cannot wait half done is refused.
func TestAGroupOfFightsIsRefused(t *testing.T) {
	q := threeNotes()
	q.Steps[3] = Step{ID: "d", Kind: KindDefeat, AnyOrder: "g", Defeat: &Defeat{Foes: []Foe{{Kind: "sproutling", Count: 1}}}}
	f := &faults{}
	q.checkScenes(f, "steps[4]", 3)
	if f.err == nil || !strings.Contains(f.err.Error(), "any_order") {
		t.Errorf("the checker says %v", f.err)
	}
}

// Those who hold on to the ropes let go at one hit.
func TestThoseAtTheRopesLetGo(t *testing.T) {
	if n := (Foe{}).HealthTimes(); n != 1 {
		t.Errorf("a foe has %v times its health", n)
	}
	for _, q := range Written().Quests {
		for _, s := range q.Steps {
			for _, f := range s.foes() {
				if s.Order != nil && f.HealthTimes() > 0.05 {
					t.Errorf("%s, %s: a %s holds on for %v of its health", q.ID, s.ID, f.Kind, f.HealthTimes())
				}
			}
		}
	}
}

// The creatures of a scene come in as many turns as it says.
func TestTheTurnsOfAScene(t *testing.T) {
	foe := func(kind string, n, friends int) Foe { return Foe{Kind: kind, Count: n, Friends: friends} }
	for _, tc := range []struct {
		c    Scene
		want []int
	}{
		{Scene{}, nil},
		{Scene{Foes: []Foe{foe("x", 5, 1)}}, []int{5}},
		{Scene{Foes: []Foe{foe("x", 3, 0), foe("y", 2, 0), foe("z", 2, 1)}, Waves: 3}, []int{3, 2, 2}},
		{Scene{Foes: []Foe{foe("x", 5, 0)}, Waves: 3}, []int{2, 2, 1}},
		{Scene{Foes: []Foe{foe("x", 2, 0)}, Waves: 3}, []int{1, 1}},
	} {
		var got []int
		for _, w := range tc.c.Turns() {
			got = append(got, len(w))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%+v: turns of %v, want %v", tc.c, got, tc.want)
		}
	}
}
