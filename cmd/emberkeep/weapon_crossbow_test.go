package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// crossbower is a fighter in fighting mode with the Crossbow, on their feet.
func crossbower(tw progress.Twists) (*game, *[]proto.Request) {
	g := fighter()
	g.mode = fighting
	g.wall = func() float64 { return 100 }
	g.fight.Hold(combat.Of(progress.Crossbow).Twisted(tw))
	g.player.OnGround = true
	asked := &[]proto.Request{}
	g.link = linkFunc(func(r proto.Request) { *asked = append(*asked, r) })
	return g, asked
}

// A bolt of the Big Wind-Up is drawn with as many wheels as it had clicks.
func TestCrossbowClicksAreRead(t *testing.T) {
	for _, twist := range []string{"", "all_hands"} {
		k := xbowWith(xbowWindUp, twist)
		w, ok := combat.Own[combat.WindUp](k)
		if !ok {
			t.Fatal("the Big Wind-Up has no wind-up")
		}
		for clicks := 1; clicks <= len(w.Harms); clicks++ {
			if got := xbowClicks(w.Shoots(k, clicks).Shot.Width, twist); got != clicks {
				t.Errorf("%q: %d clicks are drawn as %d", twist, clicks, got)
			}
		}
	}
}

// A shot shoves its own keeper back, the way it did not go: only them, only
// from the ground, and the more clicks the farther.
func TestCrossbowRecoil(t *testing.T) {
	k := combat.Of(progress.Crossbow).Pick(xbowWindUp)
	w, _ := combat.Own[combat.WindUp](k)
	shove := func(e proto.Shot, ground bool) float64 {
		g, _ := crossbower(progress.Twists{})
		g.player.OnGround = ground
		e.Family, e.Dir = progress.Crossbow, [3]float64{1, 0, 0}
		if xbowHears(g, e) {
			t.Error("the shot is kept from the game")
		}
		if !g.stepping.On() {
			return 0
		}
		return 1
	}
	if shove(proto.Shot{Who: me}, true) == 0 {
		t.Error("no recoil")
	}
	if shove(proto.Shot{Who: me + 5}, true) != 0 || shove(proto.Shot{Who: me}, false) != 0 {
		t.Error("another's shot, or one in the air, shoves the player")
	}
	if one, three := xbowClicks(w.Shoots(k, 1).Shot.Width, ""), xbowClicks(w.Shoots(k, 3).Shot.Width, ""); three <= one {
		t.Error("three clicks shove no farther than one")
	}
}

// Back in Stock: their own bolt picked up makes Skewer ready, and nobody
// else's does.
func TestCrossbowBoltPickedUp(t *testing.T) {
	for _, c := range []struct {
		who, by int
		ready   bool
	}{{me, 3, true}, {me + 5, 3, false}, {me, 0, false}} {
		g, _ := crossbower(progress.Twists{Picks: [progress.Perks]uint8{2}})
		if !g.strikeBlow(xbowSkewer) {
			t.Fatal("Skewer does not start")
		}
		g.pass(1)
		if left, _ := g.fight.Waiting(xbowSkewer); !(left > 0) {
			t.Fatal("Skewer does not wait")
		}
		g.learnLaid(proto.Laid{ID: 9, Who: c.who, What: proto.LaidPickup, Type: progress.Crossbow, Skill: xbowSkewer, Pos: g.player.Pos, Size: [3]float64{.6, .6, .6}, Count: 1, From: 1, Until: 20})
		xbowHears(g, proto.LaidGone{ID: 9, By: c.by, At: 2})
		if left, _ := g.fight.Waiting(xbowSkewer); (left == 0) != c.ready {
			t.Errorf("%+v: Skewer waits %.1f s", c, left)
		}
	}
}

// Let go after two clicks, the crank stops at once and the shot's part of the
// clip plays: nobody waits for the third.
func TestCrossbowWindUpLetsGo(t *testing.T) {
	g, asked := crossbower(progress.Twists{})
	if !g.strikeBlow(xbowWindUp) {
		t.Fatal("it does not start")
	}
	act := g.held1.s.Act
	fires, ok := act.LetsGo()
	if !ok {
		t.Fatal("the clip does not say where it lets go")
	}
	for range 80 {
		g.holdWork(true)
		g.animate(1.0 / 60)
	}
	g.holdWork(false)
	g.animate(1.0 / 60)
	if now, _, _, at := g.anim.Acting(); now != act || at < fires-0.01 || at > fires+0.1 {
		t.Errorf("let go, it plays %v at %.2f, want just after %.2f", now, at, fires)
	}
	if !slices.Contains(*asked, proto.Request(proto.Hold{Skill: xbowWindUp})) {
		t.Errorf("the server was told %v", *asked)
	}
}

// Every shape the Crossbow leaves is drawn as itself, and what is aimed is
// drawn plain, so it shows where it goes.
func TestCrossbowSpotsAimedArePlain(t *testing.T) {
	for skill := range xbowCupboard + 1 {
		if drawXbowSpot(spotLook{skill: skill, radius: 2, arc: math.Pi / 3, aimed: true, patch: true}) {
			t.Errorf("skill %d: its aim is not shown plain", skill)
		}
	}
}

// Hitch a Ride: the boot is under its keeper for as long as they fly.
func TestCrossbowRideShowsTheBoot(t *testing.T) {
	g, _ := crossbower(progress.Twists{Picks: [progress.Perks]uint8{2: 2}})
	if !g.fight.Aim(xbowBoot) || !g.attack() {
		t.Fatal("it does not start")
	}
	now := g.sclock.server(g.now())
	rides := func(at float64) bool {
		return slices.ContainsFunc(g.volleyAt(at).spots, func(s spotLook) bool {
			return s.ability == xbowRide && s.family == progress.Crossbow && !s.fxOnly && s.at == g.player.Pos
		})
	}
	flies := xbowWith(xbowBoot, "hitch_a_ride").Move.Seconds
	if !rides(now+0.01) || !rides(now+flies-0.05) {
		t.Errorf("no boot: %+v", g.blowSpots)
	}
	if rides(now + flies + 0.1) {
		t.Error("the boot stays after the flight")
	}
}
