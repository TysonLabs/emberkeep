package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// breaks tells the ring's creature that its poise broke at a time, as a
// server does.
func (r *ring) breaks(at float64) (until float64) {
	until = at + knockback.Built().Poise.Window
	r.hear([]proto.Event{
		proto.Status{Thing: 5, What: proto.StatusStaggered, Until: until, At: at},
		proto.Status{Thing: 5, What: proto.StatusHeld, Until: until, At: at},
		proto.Status{Thing: 5, What: proto.StatusOpen, Until: until, At: at},
	})
	return until
}

// run draws every frame to a time, and gives the last.
func (r *ring) run(to float64) (yaws []float64) {
	r.t.Helper()
	for r.clock < to-1e-9 {
		if f := r.at(math.Min(to, r.clock+1.0/60)); f != nil {
			yaws = turns(f)
		}
	}
	return yaws
}

// A strong creature whose poise breaks bursts once, hangs in its stagger
// for all of it with a light on its weak spot, and rises before its end. One
// with a hurt clip and one without do.
func TestABreakShows(t *testing.T) {
	for _, kind := range []int{proto.CrystalTrollBoss, proto.MossyRuinGolem} {
		calm, r := ringWith(t, kind), ringWith(t, kind)
		slumped := func(at float64) float64 { return off(r.run(at), calm.run(at)) }
		calm.run(101)
		r.run(101)
		if len(r.weak) != 0 {
			t.Fatalf("%d: a light before the break", kind)
		}
		until := r.breaks(101)
		r.run(101 + 1.0/60)
		if n := len(r.thrown.Motes()); n < 10 {
			t.Errorf("%d: the burst has %d motes", kind, n)
		}
		early := slumped(101.3)
		if early < 0.2 || len(r.weak) == 0 {
			t.Errorf("%d: 0.3 s in, it is turned %.2f with %d lights", kind, early, len(r.weak))
		}
		r.thrown.Pass(5)
		if late := slumped(until - slumpEnds - 0.05); math.Abs(late-early) > early/4 {
			t.Errorf("%d: the stagger does not hold: %.2f, then %.2f", kind, early, late)
		}
		if n := len(r.thrown.Motes()); n != 0 {
			t.Errorf("%d: it burst again: %d motes", kind, n)
		}
		if end := slumped(until - 0.1); end > early/2 {
			t.Errorf("%d: just before the end it is still turned %.2f of %.2f", kind, end, early)
		}
		if len(r.thrown.Motes()) == 0 {
			t.Errorf("%d: no star for the end", kind)
		}
		if after := slumped(until + 0.2); after > 0.05 || len(r.weak) != 0 {
			t.Errorf("%d: after it, it is turned %.2f with %d lights", kind, after, len(r.weak))
		}
	}
}

// A stagger that ends early ends the light at once and lets the body rise,
// and one a keeper only walks in on does not burst.
func TestAStaggerCutShortAndOneWalkedInOn(t *testing.T) {
	r := ringWith(t, proto.CrystalTrollBoss)
	r.breaks(100)
	r.run(100.5)
	r.thrown.Pass(5)
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusStaggered, Until: 100.5, At: 100.5}})
	r.run(103)
	if b := r.things[5].beast; b.reel.slump != 0 || len(r.weak) != 0 || len(r.thrown.Motes()) != 0 {
		t.Errorf("cut short: slump %v, %d lights, %d motes", b.reel.slump, len(r.weak), len(r.thrown.Motes()))
	}

	r = ringWith(t, proto.CrystalTrollBoss)
	r.run(101)
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusStaggered, Until: 102.2, At: 101}})
	r.run(101.2)
	if len(r.thrown.Motes()) != 0 || len(r.weak) == 0 || r.things[5].beast.reel.slump != 1 {
		t.Errorf("walked in on: %d motes, %d lights, slump %v", len(r.thrown.Motes()), len(r.weak), r.things[5].beast.reel.slump)
	}
}

// The shipped looks: these are worn, and hold the parts lost while both
// states are on.
func TestTheShippedLooksOfTheStrong(t *testing.T) {
	for _, c := range []struct {
		kind                  int
		hurt, staggered, both string
	}{
		{proto.CrystalTrollBoss, creature.DamagedLook, creature.StaggeredLook, creature.BothLook},
		{proto.AshenDreadKnight, creature.DamagedLook, creature.StaggeredLook, creature.BothLook},
		{proto.BarfHound, creature.DamagedLook, creature.StaggeredLook, creature.StaggeredLook},
		{proto.SwampBear, creature.DamagedLook, creature.StaggeredLook, creature.StaggeredLook},
		{proto.MossyRuinGolem, creature.DamagedLook, "", creature.DamagedLook},
		{proto.AmberTreant, creature.DamagedLook, "", creature.DamagedLook},
	} {
		k := ringWith(t, c.kind).things[5].beast.kind
		for _, v := range []struct {
			on     bool
			health int
			want   string
		}{{false, 50, ""}, {false, 49, c.hurt}, {true, 50, c.staggered}, {true, 49, c.both}} {
			if got := k.LookOf(v.on, v.health, 100); got != v.want {
				t.Errorf("%s at %d, staggered %v, wears %q, not %q", k.Name, v.health, v.on, got, v.want)
			}
		}
	}
}

// A break is one sound: the pin and the glow that come with it have none of
// their own, and neither has a stagger that broke before the player came.
func TestABreakIsOneSound(t *testing.T) {
	for _, late := range []bool{false, true} {
		g := fighter()
		setNow(g, 100)
		g.sees(proto.Thing{ID: 5, Kind: proto.CrystalTrollBoss, Pos: g.player.Pos, Health: 100, Most: 100})
		h, frame := listening(t, g)
		now := g.sclock.server(g.now())
		until := now + knockback.Built().Poise.Window
		if late {
			until--
		}
		g.hear([]proto.Event{
			proto.Status{Thing: 5, What: proto.StatusStaggered, Until: until, At: now},
			proto.Status{Thing: 5, What: proto.StatusHeld, Until: until, At: now},
			proto.Status{Thing: 5, What: proto.StatusOpen, Amount: 1.25, Until: until, At: now},
		})
		frame(1.0 / 60)
		got := h.take()
		if n := slices.Contains(got, "hits.weak_spot"); n == late {
			t.Errorf("late %v: heard %v", late, got)
		}
		if slices.Contains(got, "hits.pin") || slices.Contains(got, "skills.weak_glow_start") {
			t.Errorf("late %v: more than one sound: %v", late, got)
		}
	}
}

// Reduced motion turned on in a stagger lets the body stand at once.
func TestReducedMotionStopsStaggerSlump(t *testing.T) {
	r := ringWith(t, proto.CrystalTrollBoss)
	calm := ringWith(t, proto.CrystalTrollBoss)
	r.breaks(100)
	r.run(100.2)
	r.settings.ReducedMotion = true
	if diff := off(r.run(100.25), calm.run(100.25)); diff > 0.001 {
		t.Fatalf("reduced motion still turns the body by %v", diff)
	}
}

// One who arrives a moment after the break sees the window, not the break.
func TestRecentStaggerReplay(t *testing.T) {
	r := ringWith(t, proto.CrystalTrollBoss)
	h, frame := listening(t, r.game)
	r.run(100.1)
	r.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusStaggered, At: 100.1, Until: 100 + knockback.Built().Poise.Window}})
	frame(1.0 / 60)
	r.run(100.15)
	if got := h.take(); slices.Contains(got, "hits.weak_spot") || len(r.thrown.Motes()) != 0 || len(r.weak) == 0 {
		t.Fatalf("late keeper heard %v and saw %d motes, %d lights", got, len(r.thrown.Motes()), len(r.weak))
	}
}

// The burst goes with the stagger, however it ends.
func TestStaggerEffectsEndWithCreature(t *testing.T) {
	for _, end := range []proto.Event{
		proto.Status{Thing: 5, What: proto.StatusStaggered, At: 100.2, Until: 100.2},
		proto.Vanished{ID: 5, Fade: true, At: 100.2},
		proto.Vanished{ID: 5, At: 100.2},
	} {
		r := ringWith(t, proto.CrystalTrollBoss)
		r.breaks(100)
		r.run(100.2)
		r.thrown.Pass(0.2)
		if len(r.thrown.Motes()) == 0 {
			t.Fatal("missing break")
		}
		r.hear([]proto.Event{end})
		body := r.at(100.21)
		if len(r.thrown.Motes()) != 0 || len(r.weak) != 0 || r.reels(5, r.clock) || body != nil && (body.Look != "" || r.things[5].beast.reel.slump != 0) {
			t.Errorf("after %+v: %d motes, %d lights, staggered %v", end, len(r.thrown.Motes()), len(r.weak), r.reels(5, r.clock))
		}
	}
}

// Each of two breaks is heard.
func TestTwoBreaksCloseTogether(t *testing.T) {
	r := ringWith(t, proto.CrystalTrollBoss)
	r.sees(proto.Thing{ID: 6, Kind: proto.CragTroll, Pos: r.player.Pos, Health: 100, Most: 100})
	h, frame := listening(t, r.game)
	r.breaks(100)
	frame(1.0 / 60)
	r.run(100.1)
	r.hear([]proto.Event{proto.Status{Thing: 6, What: proto.StatusStaggered, At: r.clock, Until: r.clock + knockback.Built().Poise.Window}})
	frame(1.0 / 60)
	got := h.take()
	if !slices.Equal(got, []string{"hits.weak_spot", "hits.weak_spot"}) {
		t.Fatalf("two breaks heard %v", got)
	}
}
