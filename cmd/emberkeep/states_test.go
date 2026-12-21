package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// placeOf gives a skill's place in a weapon by its id, or fails the test.
func placeOf(t *testing.T, w *combat.Weapon, id string) int {
	t.Helper()
	for i, s := range w.Skills {
		if s.ID == id {
			return i + 1
		}
	}
	t.Fatalf("%s has no %s", w.Name, id)
	return 0
}

// Raise Shield (#371 S3): its key raises the shield at once; from its hit
// the walk slows to the attack share, and a dodge roll lowers it and
// tells the server, though no blow was cancelled.
func TestRaiseShieldSlowsTheWalkAndARollLowersIt(t *testing.T) {
	g, asked := comboGame(t)
	clock := 100.0
	g.wall = func() float64 { return clock }
	g.progress.Character.Weapons[progress.SwordShield].Level = 2
	raise := placeOf(t, g.fight.Weapon(), "raise_shield")
	g.tryAim(raise)
	if s := strikes(*asked); len(s) != 1 || s[0].Skill != raise {
		t.Fatalf("Strikes told: %+v", s)
	}
	if g.guarding() {
		t.Error("the shield is up before the block's hit")
	}
	clock += 0.3
	g.pass(0.3)
	if !g.guarding() || g.guardShare() != fluidity.Tuned().Attack.MoveShare {
		t.Fatalf("after the hit: up %v, walk share %v", g.guarding(), g.guardShare())
	}
	*asked = nil
	g.rollCancels()
	rolls := 0
	for _, r := range *asked {
		if _, ok := r.(proto.Roll); ok {
			rolls++
		}
	}
	if rolls != 1 || g.guarding() || g.guardShare() != 0 {
		t.Errorf("after a roll: %d Rolls told, up %v", rolls, g.guarding())
	}
	// A roll with no shield up and no blow tells nothing.
	*asked = nil
	g.pass(1)
	g.rollCancels()
	if len(*asked) != 0 {
		t.Errorf("a roll with nothing to cancel told %+v", *asked)
	}
}

// Putting the weapon away lowers the predicted shield at once, rather
// than slowing build-mode movement until the server's Guarded arrives.
func TestPuttingTheWeaponAwayLowersTheShield(t *testing.T) {
	g := fighter()
	clock := 100.0
	g.wall = func() float64 { return clock }
	g.mode = fighting
	g.guards = map[int]guardSeen{me: {from: clock - 1, until: clock + 1}}
	if !g.guarding() {
		t.Fatal("the shield is not up before putting the weapon away")
	}
	g.changeMode()
	if g.mode != building || g.guarding() || g.guardShare() != 0 {
		t.Errorf("after putting the weapon away: mode %d, up %v, walk share %v", g.mode, g.guarding(), g.guardShare())
	}
}

// Another keeper's raised shield shows as a gold half-circle in front of
// them, as wide as its arc, until it is lowered (#371 S3).
func TestAnotherKeepersShieldShows(t *testing.T) {
	g := fighter()
	clock := 50.0
	g.wall = func() float64 { return clock }
	o := &other{pos: [3]float64{1, 2, 3}, shown: [3]float64{1, 2, 3}, yaw: 0.7, turned: 0.4, weapon: progress.SwordShield}
	g.others = map[int]*other{me + 1: o}
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.Guarded{Who: me + 1, From: now - 0.1, Until: now + 2}})
	shapes := g.statesAt(now)
	raise := combat.Of(progress.SwordShield).Skills[placeOf(t, combat.Of(progress.SwordShield), "raise_shield")-1]
	if len(shapes) != 1 || shapes[0].at != o.shown || shapes[0].yaw != o.turned || math.Abs(shapes[0].arc-raise.Guard.Arc/2) > 1e-9 || shapes[0].radius != guardRadius || shapes[0].heal {
		t.Fatalf("the shield shown: %+v", shapes)
	}
	g.hear([]proto.Event{proto.Guarded{Who: me + 1, From: now, Until: now}})
	if shapes := g.statesAt(now); len(shapes) != 0 {
		t.Errorf("a lowered shield shows: %+v", shapes)
	}
}

// A ward shows as a sky-blue circle at its keeper's feet, and the
// player's own beside their health, until it is used up or over (#371
// S3).
func TestAWardShows(t *testing.T) {
	g := fighter()
	clock := 50.0
	g.wall = func() float64 { return clock }
	now := g.sclock.server(g.now())
	g.hear([]proto.Event{proto.Warded{Who: me, By: me + 1, Left: 31, Until: now + 6}})
	if v := g.shownVitals(); v.ward != 31 {
		t.Errorf("the health shows a ward of %d, want 31", v.ward)
	}
	if shapes := g.statesAt(now); len(shapes) != 1 || !shapes[0].heal || !shapes[0].ward || shapes[0].at != g.player.Pos {
		t.Errorf("the ward shown: %+v", shapes)
	}
	g.hear([]proto.Event{proto.Warded{Who: me, Left: 6, Until: now + 6}})
	if v := g.shownVitals(); v.ward != 6 {
		t.Errorf("after a hit the health shows a ward of %d, want 6", v.ward)
	}
	clock += 7
	if v := g.shownVitals(); v.ward != 0 {
		t.Errorf("after its time the health shows a ward of %d", v.ward)
	}
	g.hear([]proto.Event{proto.Warded{Who: me, Left: 10, Until: g.sclock.server(g.now()) + 6}, proto.Warded{Who: me, Until: g.sclock.server(g.now())}})
	if v := g.shownVitals(); v.ward != 0 || len(g.statesAt(g.sclock.server(g.now()))) != 0 {
		t.Errorf("a used-up ward still shows: %d", v.ward)
	}
}
