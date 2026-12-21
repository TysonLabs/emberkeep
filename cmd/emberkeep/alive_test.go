package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep's life finds the Great Hall's windows in the land's world, for
// the light shafts, each on the hall's outside and inside its wall's span,
// and its three waterfalls (docs/keep.md "Alive").
func TestTheKeepsLifeFindsTheHallsWindows(t *testing.T) {
	l := worldgen.New(7, 2)
	k := newKeepAlive(l, l.Generate())
	if k == nil {
		t.Fatal("the land's Keep has no life")
	}
	if len(k.falls) != 3 {
		t.Errorf("the Keep has %d waterfalls, want 3", len(k.falls))
	}
	if len(k.windows) < 4 {
		t.Fatalf("the Great Hall has %d windows found, want its windows on each side", len(k.windows))
	}
	sides := map[[3]float64]int{}
	for _, w := range k.windows {
		sides[w.out]++
		if w.wide < 1 || w.high < 2 {
			t.Errorf("a window at %v is %g wide and %g high", w.at, w.wide, w.high)
		}
		for a := range 3 {
			if a == 1 {
				continue
			}
			if w.at[a] < k.hall[0][a]-1 || w.at[a] > k.hall[1][a]+1 {
				t.Errorf("a window at %v is outside the hall %v", w.at, k.hall)
			}
		}
	}
	if len(sides) != 4 {
		t.Errorf("windows found on %d sides of the hall, want 4: %v", len(sides), sides)
	}
	t.Logf("%d windows in the Great Hall: %v", len(k.windows), sides)
}

// The bell startles the flocks from its first toll, holds while it tolls,
// and lets them settle over three tolls after its last; at other hours it
// is still.
func TestTheBellStartlesTheFlocksWhileItTolls(t *testing.T) {
	a, err := keep.ShippedAlive()
	if err != nil {
		t.Fatal(err)
	}
	k := &keepAlive{alive: a}
	b := a.Bell
	d := daytime.Built()
	const daySeconds = 1200.0
	h := b.Hours[0]
	at := func(secs float64) float64 {
		hour := d.Hour(daytime.Wrap(d.Phase(h) + secs/daySeconds))
		return k.bellShare(hour, daySeconds)
	}
	ring := float64(b.Tolls) * b.Every
	for _, c := range []struct {
		secs float64
		want float64
	}{
		{-1, 0}, {0, 0}, {b.Every / 2, 0.5}, {b.Every, 1}, {ring - 0.1, 1},
		{ring + 1.5*b.Every, 0.5}, {ring + 3*b.Every + 0.1, 0}, {daySeconds / 4, 0},
	} {
		if got := at(c.secs); got < c.want-0.01 || got > c.want+0.01 {
			t.Errorf("%g s after the bell's hour the flocks are %.2f startled, want %.2f", c.secs, got, c.want)
		}
	}
	// Over midnight too: an hour just before 24 counts from its own toll.
	k.alive = &keep.Alive{Bell: keep.Bell{Hours: []float64{23.99}, Tolls: 2, Every: 2}}
	hour := d.Hour(daytime.Wrap(d.Phase(23.99) + 3/daySeconds))
	if got := k.bellShare(hour, daySeconds); got != 1 {
		t.Errorf("past midnight the flocks are %.2f startled, want 1", got)
	}
}

// A host may make the land's day longer or shorter than the built-in one.
// The bell's seconds follow that server Clock, including the unequal rates
// of daytime and nighttime hours.
func TestTheBellUsesTheServersDayLength(t *testing.T) {
	a, err := keep.ShippedAlive()
	if err != nil {
		t.Fatal(err)
	}
	now := 100.0
	g := &game{wall: func() float64 { return now }}
	g.at.realm = proto.Land
	d := daytime.Built()
	h := a.Bell.Hours[0]
	const daySeconds = 3600.0
	g.hearClock(proto.Clock{Phase: d.Phase(h), Length: daySeconds})
	now += a.Bell.Every / 2
	got := (&keepAlive{alive: a}).bellShare(g.hour(), g.daySeconds())
	if math.Abs(got-0.5) > 0.01 {
		t.Errorf("halfway through the first toll on a 60-minute server the flocks are %.2f startled, want 0.50", got)
	}
}
