package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestAreaFormsAreTheProtocols(t *testing.T) {
	if Circle != proto.Circle || Strip != proto.Strip || Sector != proto.Sector || Ring != proto.Ring {
		t.Errorf("forms %d and %d, and the protocol's %d and %d", Circle, Strip, proto.Circle, proto.Strip)
	}
}

func TestACircleHoldsWhatTouchesIt(t *testing.T) {
	a := Area{Form: Circle, At: [3]float64{100, 8, 100}, Radius: 1.5}
	for _, c := range []struct {
		pos   [3]float64
		girth float64
		in    bool
	}{
		{[3]float64{100, 8, 100}, 0, true},
		{[3]float64{101.5, 8, 100}, 0, true},      // on the edge
		{[3]float64{101.6, 8, 100}, 0, false},     // just out
		{[3]float64{101.6, 8, 100}, 0.2, true},    // its side touches
		{[3]float64{100, 8, 98.1}, 0.3, false},    // 1.9 away, girth 0.3
		{[3]float64{100.9, 8, 100.9}, 0.05, true}, // 1.27 away, across
		{[3]float64{100, 8 + Tall + 0.1, 100}, 0.5, false},
		{[3]float64{100, 8 - Tall, 100}, 0.5, true},
	} {
		if got := a.Inside(c.pos, c.girth); got != c.in {
			t.Errorf("%v with girth %v: in is %v", c.pos, c.girth, got)
		}
	}
}

func TestAStripRunsFromItsStartAlongItsFacing(t *testing.T) {
	at := [3]float64{100, 8, 100}
	// The Cinderhound's lunge: 6 long, 1.5 wide.
	for _, c := range []struct {
		facing float64
		pos    [3]float64
		in     bool
	}{
		{0, [3]float64{103, 8, 100}, true},            // along +X
		{0, [3]float64{106, 8, 100.75}, true},         // the far corner
		{0, [3]float64{106.1, 8, 100}, false},         // past the end
		{0, [3]float64{99.9, 8, 100}, false},          // behind the start
		{0, [3]float64{103, 8, 100.8}, false},         // beside it
		{0, [3]float64{103, 8, 99.3}, true},           // the other side, in
		{0, [3]float64{100, 8, 103}, false},           // off to +Z
		{math.Pi / 2, [3]float64{100, 8, 103}, true},  // facing +Z
		{math.Pi / 2, [3]float64{103, 8, 100}, false}, // and not +X
		{math.Pi, [3]float64{97, 8, 100}, true},
		{-math.Pi / 2, [3]float64{100, 8, 94.5}, true},
		{-math.Pi / 2, [3]float64{100, 8, 105}, false},
		{math.Pi / 4, [3]float64{102, 8, 102}, true},
		{math.Pi / 4, [3]float64{102, 8, 100}, false},
	} {
		a := Area{Form: Strip, At: at, Length: 6, Width: 1.5, Facing: c.facing}
		if got := a.Inside(c.pos, 0); got != c.in {
			t.Errorf("facing %v, %v: in is %v", c.facing, c.pos, got)
		}
	}
	// A body's side reaches in.
	a := Area{Form: Strip, At: at, Length: 6, Width: 1.5}
	if !a.Inside([3]float64{103, 8, 101.2}, 0.5) || a.Inside([3]float64{103, 8, 101.3}, 0.5) {
		t.Error("the girth of a body beside a strip does not count right")
	}
	if !a.Inside([3]float64{99.6, 8, 100}, 0.5) || !a.Inside([3]float64{106.4, 8, 100}, 0.5) {
		t.Error("a body at either end of a strip, with its side in, is not in")
	}
}

// A strip is judged as the shield slam's rectangle is: the same ground,
// the same yaw.
func TestAStripIsTheSlamsRectangle(t *testing.T) {
	from := [3]float64{50, 8, 50}
	reach := pose.Slam.ReachWith(SwordAndShield.Length)
	for _, yaw := range []float64{0, 0.7, math.Pi / 2, 2.5, -1.2} {
		a := Area{Form: Strip, At: from, Length: reach, Width: pose.Slam.Wide, Facing: yaw}
		for x := -9.0; x <= 9; x += 0.37 {
			for z := -9.0; z <= 9; z += 0.41 {
				to := [3]float64{50 + x, 8, 50 + z}
				if a.Inside(to, DummyGirth) != Lands(pose.Slam, reach, from, yaw, to, DummyGirth) {
					t.Fatalf("yaw %v at %v: the strip and the slam differ", yaw, to)
				}
			}
		}
	}
}

func TestAnAreaThatIsNotOneHoldsNothing(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	at := [3]float64{0, 0, 0}
	for name, c := range map[string]struct {
		a     Area
		girth float64
	}{
		"a form it does not know":    {Area{Form: 7, Radius: 9, Length: 9, Width: 9}, 1},
		"a negative radius":          {Area{Form: Circle, Radius: -1}, 0.5},
		"a radius that is no number": {Area{Form: Circle, Radius: nan}, 0.5},
		"a negative length":          {Area{Form: Strip, Length: -1, Width: 2}, 0.5},
		"a width that is no number":  {Area{Form: Strip, Length: 3, Width: nan}, 0.5},
		"an endless strip":           {Area{Form: Strip, Length: inf, Width: 2}, 0.5},
		"a facing that is no number": {Area{Form: Strip, Length: 3, Width: 2, Facing: nan}, 0.5},
		"a middle that is no number": {Area{Form: Circle, At: [3]float64{nan, 0, 0}, Radius: 2}, 0.5},
		"a negative girth":           {Area{Form: Circle, Radius: 2}, -1},
		"a girth that is no number":  {Area{Form: Circle, Radius: 2}, nan},
	} {
		if c.a.Inside(at, c.girth) {
			t.Errorf("%s holds a body", name)
		}
	}
	if (Area{Form: Circle, At: [3]float64{nan, 0, 0}, Radius: 2}).Inside([3]float64{0, nan, 0}, 0) {
		t.Error("a body at no height is in")
	}
}

func TestASectorIsAFanAlongItsFacing(t *testing.T) {
	at := [3]float64{100, 8, 100}
	a := Area{Form: Sector, At: at, Radius: 6, Arc: math.Pi / 2} // 90°, facing +X
	for _, c := range []struct {
		dx, dz, girth float64
		in            bool
	}{
		{3, 0, 0, true},
		{5.9, 0, 0, true},
		{6.2, 0, 0, false},
		{6.2, 0, 0.3, true},
		{3, 2.9, 0, true},    // inside the 45° edge
		{3, 3.2, 0, false},   // just past it
		{3, 3.2, 0.3, true},  // its side touches the edge
		{-1, 0, 0, false},    // behind the tip: the safe side
		{-1, 0, 1.1, true},   // a body that reaches the tip
		{0, 4, 0, false},     // beside it
		{4.3, 4.3, 0, false}, // on the edge's line, but past the reach
	} {
		if got := a.Inside([3]float64{at[0] + c.dx, at[1], at[2] + c.dz}, c.girth); got != c.in {
			t.Errorf("%v, %v with girth %v: in is %v", c.dx, c.dz, c.girth, got)
		}
	}
	if (Area{Form: Sector, At: at, Radius: 6}).Inside(at, 0) {
		t.Error("a sector with no arc holds something")
	}
}

func TestARingHasASafeMiddle(t *testing.T) {
	at := [3]float64{100, 8, 100}
	a := Area{Form: Ring, At: at, Radius: 6, Inner: 2.5}
	for _, c := range []struct {
		d, girth float64
		in       bool
	}{
		{0, 0, false}, // the safe middle
		{1.5, 0.3, false},
		{2.4, 0, false},
		{2.4, 0.3, true}, // its side touches the inner edge
		{4, 0, true},
		{6, 0, true},
		{6.4, 0.3, false}, // outside: also safe
	} {
		if got := a.Inside([3]float64{at[0], at[1], at[2] + c.d}, c.girth); got != c.in {
			t.Errorf("%v from the middle with girth %v: in is %v", c.d, c.girth, got)
		}
	}
	if (Area{Form: Ring, At: at, Radius: 2, Inner: 3}).Inside([3]float64{at[0] + 2.5, at[1], at[2]}, 0) {
		t.Error("a ring inside out holds something")
	}
}
