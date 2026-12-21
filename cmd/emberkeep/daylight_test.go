package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game shows the server's hour on the land (#400), runs it on between
// the server's Clocks, and keeps the full day in the other worlds.
func TestTheGameShowsTheServersHour(t *testing.T) {
	d := daytime.Built()
	now := 100.0
	g := &game{wall: func() float64 { return now }}
	g.at.realm = proto.Land
	if h := g.hour(); h != d.StartHour {
		t.Fatalf("before the server says, the hour is %g, want the start hour %g", h, d.StartHour)
	}
	g.hearClock(proto.Clock{Phase: d.Phase(21), Length: 1200})
	if h := g.hour(); math.Abs(h-21) > 1e-9 {
		t.Fatalf("the server said 21:00, the game shows %g", h)
	}
	if !g.night() {
		t.Fatal("at 21:00 the night's animals are not out")
	}
	// The clock runs on: a quarter of the night's real time later it is
	// three hours on.
	now += 0.25 * (1 - d.DayShare) * 1200
	if h := g.hour(); math.Abs(h-0) > 1e-9 && math.Abs(h-24) > 1e-9 {
		t.Fatalf("five minutes of night on the hour is %g, want midnight", h)
	}
	// Nonsense from the server is not taken.
	g.hearClock(proto.Clock{Phase: math.NaN(), Length: 1200})
	if h := g.hour(); math.IsNaN(h) {
		t.Fatal("a NaN phase was taken")
	}
	g.at.realm = proto.Workshop
	if h := g.hour(); h != otherWorldHour || g.night() {
		t.Fatalf("in the workshop the hour is %g, want the full day", h)
	}
}

func TestTheServersHourFlagOnlyChangesTheLand(t *testing.T) {
	old := fixedHour
	defer func() { fixedHour = old }()
	fixedHour = 18.5
	g := &game{}
	g.at.realm = proto.Workshop
	if h := g.hour(); h != otherWorldHour {
		t.Fatalf("with -hour 18.5 the workshop hour is %g, want the full day", h)
	}
	g.at.realm = proto.Land
	if h := g.hour(); h != 18.5 {
		t.Fatalf("with -hour 18.5 the land's hour is %g", h)
	}
}

func TestTheFixedHourIsInTheFlagsPromisedRange(t *testing.T) {
	for _, h := range []float64{-1, 0, 18.5, 24} {
		if !validFixedHour(h) {
			t.Errorf("-hour %g was refused", h)
		}
	}
	for _, h := range []float64{-2, 24.1, math.NaN(), math.Inf(1)} {
		if validFixedHour(h) {
			t.Errorf("-hour %g was accepted", h)
		}
	}
}
