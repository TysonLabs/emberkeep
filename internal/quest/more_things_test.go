package quest

import (
	"slices"
	"testing"
)

// did does things to an entry one after the other, and gives how it ended.
func did(s *Step, e Entry, all ...Did) (Entry, Outcome) {
	out := Nothing
	for _, d := range all {
		e, out = s.Do(e, d, false)
	}
	return e, out
}

// The places on the way come one after the other, each counts, and the last
// place is no use before them.
func TestAGoStepWithPlacesOnTheWay(t *testing.T) {
	s := &Step{Go: &Go{Through: make([]Place, 2)}}
	e := Entry{}
	if e, out := did(s, e, Did{What: DidReach}, Did{What: DidReach, N: 2}); out != Nothing || e.Count != 0 {
		t.Errorf("the end, and then the second flag, first: %v, %+v", out, e)
	}
	e, out := did(s, e, Did{What: DidReach, N: 1})
	if out != Counted || e.Count != 1 {
		t.Errorf("the first flag: %v, %+v", out, e)
	}
	if e, out = did(s, e, Did{What: DidReach, N: 2}, Did{What: DidReach}); out != StepDone || s.Of() != 3 {
		t.Errorf("both flags and the end: %v, %+v, of %d", out, e, s.Of())
	}
}

func TestJumpsAndStandingStillCountAtThePlace(t *testing.T) {
	for _, c := range []struct {
		g    Go
		what int
		of   int
	}{{Go{Jumps: 5}, DidJump, 5}, {Go{Still: 9.5}, DidStill, 10}} {
		s := &Step{Go: &c.g}
		if _, out := did(s, Entry{}, Did{What: DidReach}); out != Nothing {
			t.Errorf("%+v: being there is %v", c.g, out)
		}
		if _, out := did(s, Entry{}, Did{What: DidJump + DidStill - c.what}); out != Nothing {
			t.Errorf("%+v: the other thing is %v", c.g, out)
		}
		e, out := Entry{}, Nothing
		for n := 1; n <= c.of; n++ {
			if e, out = did(s, e, Did{What: c.what}); e.Count != n || (out == StepDone) != (n == c.of) {
				t.Fatalf("%+v: after %d: %v, %+v", c.g, n, out, e)
			}
		}
	}
}

// A wrong guess never takes anything away.
func TestAWrongGuessCostsNothing(t *testing.T) {
	s := &Step{Match: &Match{Pairs: []Pair{{Prop: "ship"}, {Prop: "pie"}}}, Says: []Say{{Talk: "wrong", On: OnWrong}}}
	e, _ := did(s, Entry{}, Did{What: DidBring, Prop: "ship", Spot: 1})
	d := Did{What: DidWrong, Prop: "pie", Spot: 1}
	n, out := did(s, e, d)
	if out != Again || !n.same(e) || s.SaysAt(d, e.Count, n.Count, out) != "wrong" {
		t.Errorf("%v, %+v after %+v", out, n, e)
	}
}

// Each runaway is caught once, and a saved journal keeps which.
func TestEachRunawayIsCaughtOnce(t *testing.T) {
	q := &Quest{ID: "q", Props: []Prop{{ID: "book", Spots: make([]Spot, 3)}},
		Steps: []Step{{ID: "s", Chase: &Chase{Prop: "book", Catches: 3}}}}
	s := &q.Steps[0]
	e, out := did(s, q.Start(), Did{What: DidCatch, Prop: "book", Spot: 2}, Did{What: DidCatch, Prop: "book", Spot: 2})
	if out != Nothing || e.Count != 1 {
		t.Errorf("one of them twice: %v, %+v", out, e)
	}
	if m := q.mend(e); !m.same(e) {
		t.Errorf("mended to %+v from %+v", m, e)
	}
	e.Marks = append(slices.Clone(e.Marks), "gone_1")
	if m := q.mend(e); m.Count != 1 || len(m.Marks) != 1 {
		t.Errorf("a mark that is gone is kept: %+v", m)
	}
}

// One key finds every way a thing can sit, and only one of them fits.
func TestOneKeyTurnsAThingUntilItFits(t *testing.T) {
	for _, c := range []Carry{{Turns: 1}, {Turns: 2}, {Turns: 1, Flip: true}, {Flip: true}} {
		turn, flip, fits := 0, false, 0
		for range 8 {
			if c.Fits(turn, flip) {
				fits++
			}
			turn, flip = c.Turned(turn, flip)
		}
		want := 2 // without turning over it comes round twice
		if c.Flip {
			want = 1
		}
		if fits != want || turn != 0 || flip {
			t.Errorf("%+v fits %d times in 8, and is then at %d, %v", c, fits, turn, flip)
		}
	}
	if !(&Carry{}).Fits(3, true) {
		t.Error("a thing that needs no turning does not fit")
	}
}
