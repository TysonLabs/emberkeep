package rig

import (
	"math"
	"testing"
)

func near(a, b [3]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return true
}

func TestTurnsGoTheWayTheirNamesSay(t *testing.T) {
	quarter := math.Pi / 2
	ahead, up, right := [3]float64{1, 0, 0}, [3]float64{0, 1, 0}, [3]float64{0, 0, 1}
	for name, c := range map[string]struct {
		turn     Turn
		from, to [3]float64
	}{
		"pitch lifts what points ahead":  {Turn{Pitch, quarter}, ahead, up},
		"tilt tips the top to the right": {Turn{Tilt, quarter}, up, right},
		"yaw turns ahead to the right":   {Turn{Yaw, quarter}, ahead, right},
		"no axis does nothing":           {Turn{None, quarter}, ahead, ahead},
	} {
		if got := Turned(c.turn).Apply(c.from); !near(got, c.to) {
			t.Errorf("%s: %v went to %v, want %v", name, c.from, got, c.to)
		}
	}
}

func TestThenDoesTheSecondFirst(t *testing.T) {
	// Shift then turn: a point at the origin of the inner frame is at the
	// shift, whatever the turn.
	m := Shift(1, 2, 3).Then(Turned(Turn{Yaw, 1}))
	if !near(m.Origin(), [3]float64{1, 2, 3}) || !near(m.Apply([3]float64{}), [3]float64{1, 2, 3}) {
		t.Errorf("origin at %v", m.Origin())
	}
	// Turn then shift: the shift is turned.
	m = Turned(Turn{Pitch, math.Pi / 2}).Then(Shift(1, 0, 0))
	if !near(m.Origin(), [3]float64{0, 1, 0}) {
		t.Errorf("a shift ahead, pitched up a quarter turn, is at %v", m.Origin())
	}
	if Identity.Then(m) != m || !near(m.Then(Identity).Apply([3]float64{2, 3, 4}), m.Apply([3]float64{2, 3, 4})) {
		t.Error("the identity changed a move")
	}
}

// An arm of two bones: the hand follows the shoulder and the elbow.
func TestPlaceCarriesEachBoneWithItsParent(t *testing.T) {
	r, err := New([]Bone{
		{Name: "body", Parent: -1},
		{Name: "upper", Parent: 0, At: [3]float64{0, 2, 0}},
		{Name: "fore", Parent: 1, At: [3]float64{0, -1, 0}},
		{Name: "hand", Parent: 2, At: [3]float64{0, -1, 0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	hand, _ := r.Find("hand")
	at := func(s Stance, root Mat) [3]float64 { return r.Place(s, root, nil)[hand].Origin() }

	if got := at(nil, Identity); !near(got, [3]float64{0, 0, 0}) {
		t.Errorf("hanging down, the hand is at %v", got)
	}
	// The whole arm swung forwards a quarter turn points ahead.
	s := Stance{{}, {{Pitch, math.Pi / 2}}}
	if got := at(s, Identity); !near(got, [3]float64{2, 2, 0}) {
		t.Errorf("swung forwards, the hand is at %v", got)
	}
	// The elbow bent a quarter turn as well: the forearm points up.
	s = Stance{{}, {{Pitch, math.Pi / 2}}, {{Pitch, math.Pi / 2}}}
	if got := at(s, Identity); !near(got, [3]float64{1, 3, 0}) {
		t.Errorf("with the elbow bent, the hand is at %v", got)
	}
	// Turns are made in order: out to the side, then forwards about the
	// arm's own axis.
	s = Stance{{}, {{Tilt, -math.Pi / 2}, {Pitch, math.Pi / 2}}}
	if got := at(s, Identity); !near(got, [3]float64{2, 2, 0}) {
		t.Errorf("out and then forwards, the hand is at %v", got)
	}
	// The root moves everything.
	root := Shift(10, 0, 0).Then(Turned(Turn{Yaw, math.Pi / 2}))
	s = Stance{{}, {{Pitch, math.Pi / 2}}}
	if got := at(s, root); !near(got, [3]float64{10, 2, 2}) {
		t.Errorf("with the body turned right, the hand is at %v", got)
	}
	// out is used again when it is long enough.
	buf := make([]Mat, 8)
	if got := r.Place(nil, Identity, buf); len(got) != 4 || &got[0] != &buf[0] {
		t.Error("Place did not use the room it was given")
	}
}

func TestNewChecksTheBones(t *testing.T) {
	for name, bones := range map[string][]Bone{
		"none":         nil,
		"no name":      {{Parent: -1}},
		"same name":    {{Name: "a", Parent: -1}, {Name: "a", Parent: 0}},
		"parent after": {{Name: "a", Parent: 1}, {Name: "b", Parent: -1}},
		"own parent":   {{Name: "a", Parent: 0}},
		"far parent":   {{Name: "a", Parent: -2}},
		"not a number": {{Name: "a", Parent: -1, At: [3]float64{math.NaN(), 0, 0}}},
	} {
		if _, err := New(bones); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	r, err := New([]Bone{{Name: "a", Parent: -1}, {Name: "b", Parent: 0}})
	if err != nil {
		t.Fatal(err)
	}
	if i, ok := r.Find("b"); !ok || i != 1 {
		t.Errorf("b is at %d, %v", i, ok)
	}
	if _, ok := r.Find("c"); ok {
		t.Error("found a bone that is not there")
	}
}

func TestScaledStretchesFromTheOrigin(t *testing.T) {
	// Squashed about the ground: a point on the ground stays, one above
	// it comes down, and the sides are as wide as asked.
	m := Shift(5, 0, 7).Then(Scaled(1.2, 0.5, 1.2))
	if got := m.Apply([3]float64{0, 0, 0}); !near(got, [3]float64{5, 0, 7}) {
		t.Errorf("the ground point moved to %v", got)
	}
	if got := m.Apply([3]float64{1, 2, -1}); !near(got, [3]float64{6.2, 1, 5.8}) {
		t.Errorf("a point a little up and ahead went to %v", got)
	}
	if Scaled(1, 1, 1) != Identity {
		t.Error("a scale of 1 is not the identity")
	}
}

// A bone that rests pitched hangs so with nothing turning it, carries its
// children along, and its turns come on top.
func TestABoneRestsPitched(t *testing.T) {
	r, err := New([]Bone{{Name: "hand", Parent: -1}, {Name: "club", Parent: 0, Rest: math.Pi}, {Name: "head", Parent: 1, At: [3]float64{0, 2, 0}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		turned float64
		want   [3]float64
	}{{0, [3]float64{0, -2, 0}}, {math.Pi / 2, [3]float64{2, 0, 0}}} {
		at := r.Place(Stance{{}, {{Pitch, c.turned}}}, Identity, nil)[2].Origin()
		for i := range at {
			if math.Abs(at[i]-c.want[i]) > 1e-12 {
				t.Errorf("turned %v, the club's head is at %v, want %v", c.turned, at, c.want)
				break
			}
		}
	}
	if _, err := New([]Bone{{Name: "club", Parent: -1, Rest: math.NaN()}}); err == nil {
		t.Error("a rest that is not a number was taken")
	}
}
