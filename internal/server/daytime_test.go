package server

import (
	"bytes"
	"errors"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// clocks gives the Clock events among some events.
func clocks(events []proto.Event) []proto.Clock {
	var out []proto.Clock
	for _, e := range events {
		if c, ok := e.(proto.Clock); ok {
			out = append(out, c)
		}
	}
	return out
}

// The server owns the time of day (#400): a new world starts at the
// start hour, a joining player is told it, and it runs on with Tick at
// the day's length.
func TestTheServerKeepsTheTimeOfDay(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	d := daytime.Built()
	if h := d.Hour(s.Phase()); math.Abs(h-d.StartHour) > 1e-9 {
		t.Fatalf("a new world starts at hour %g, want %g", h, d.StartHour)
	}
	who, err := s.Join(hello("Ann"))
	if err != nil {
		t.Fatal(err)
	}
	got := clocks(s.Events(who))
	if len(got) != 1 || got[0].Phase != s.Phase() || got[0].Length != d.DayMinutes*60 {
		t.Fatalf("a joining player is told %+v, want the time once", got)
	}
	before := s.Phase()
	for range 100 {
		s.Tick(0.1)
	}
	if want := daytime.Wrap(before + 10/(d.DayMinutes*60)); math.Abs(s.Phase()-want) > 1e-9 {
		t.Fatalf("after 10 s the phase is %g, want %g", s.Phase(), want)
	}
	// Every proto.ClockEvery seconds the players are told again, so a
	// game's clock never drifts far.
	s.Events(who)
	for range proto.ClockEvery * 10 {
		s.Tick(0.1)
	}
	if got := clocks(s.Events(who)); len(got) != 1 || math.Abs(got[0].Phase-s.Phase()) > proto.ClockEvery/(d.DayMinutes*60) {
		t.Fatalf("after %d s the player was told %+v, want the time once", proto.ClockEvery, got)
	}
}

func TestTheHostSetsTheDaysLength(t *testing.T) {
	t.Parallel()
	if _, err := New(Config{Seed: 7, Capacity: 1, DayMinutes: 1}); err == nil {
		t.Fatal("a day of 1 minute was taken")
	}
	s, err := New(Config{Seed: 7, Capacity: 1, DayMinutes: 60})
	if err != nil {
		t.Fatal(err)
	}
	who, _ := s.Join(hello("Ann"))
	if got := clocks(s.Events(who)); len(got) != 1 || got[0].Length != 3600 {
		t.Fatalf("told %+v, want a day of 3600 s", got)
	}
	if err := s.SetDayMinutes(daytime.MaxDayMinutes + 1); err == nil {
		t.Fatal("a day too long was taken")
	}
	if err := s.SetDayMinutes(10); err != nil {
		t.Fatal(err)
	}
	if got := clocks(s.Events(who)); len(got) != 1 || got[0].Length != 600 {
		t.Fatalf("after the length changed the player was told %+v", got)
	}
}

// The time of day is saved with the world, and a world saved before
// there was one (form 10) starts at the start hour.
func TestTheTimeOfDayIsSaved(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	s.Tick(0.2)
	s.day = 0.6
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	back, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if back.Phase() != 0.6 {
		t.Fatalf("the phase came back as %g, want 0.6", back.Phase())
	}
	if back.dayLength != daytime.Built().DayMinutes*60 {
		t.Fatalf("a loaded world's day takes %g s", back.dayLength)
	}
	// A form 12 world, from before the time of day, starts at the start
	// hour.
	n := s.Snapshot()
	n.form = 12
	var older bytes.Buffer
	if _, err := n.WriteTo(&older); err != nil {
		t.Fatal(err)
	}
	old, err := Load(bytes.NewReader(older.Bytes()), 0)
	if err != nil {
		t.Fatalf("a form 12 world: %v", err)
	}
	if old.Phase() != startPhase() {
		t.Fatalf("a form 12 world starts at phase %g, want %g", old.Phase(), startPhase())
	}
	// Form 11 was never shipped, and form 10's waterfalls would pour: both
	// are refused as old worlds.
	for _, form := range []uint64{10, 11} {
		if _, err := Load(bytes.NewReader(formOne(form)), 0); !errors.Is(err, ErrOldWorld) {
			t.Errorf("a form %d world gave %v, want refused as old", form, err)
		}
	}
}
