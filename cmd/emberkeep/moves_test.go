package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Shield Charge (#371 S4) moves the body its 8 blocks the way it faces,
// in the physics ticks, and its aimed shape is the strip along the path.
func TestShieldChargeMovesTheBody(t *testing.T) {
	g, asked := comboGame(t)
	w := g.fight.Weapon()
	charge := placeOf(t, w, "shield_charge")
	g.progress.Character.Weapons[progress.SwordShield].Level = 8
	g.progress.Character.Loadout[progress.SwordShield] = [progress.BarSlots]uint8{8, 0, 0, 0} // by skill level
	g.tryAim(charge)
	s, _ := g.fight.Aimed()
	if s == nil || s.Shape().Reach != 8 || s.Shape().Wide != s.Act.Wide {
		t.Fatalf("aimed %+v", s)
	}
	from := g.player.Pos
	if !g.attack() || g.blow != charge {
		t.Fatalf("the charge did not start: blow %d", g.blow)
	}
	if st := strikes(*asked); len(st) != 1 || st[0].Skill != charge {
		t.Fatalf("Strikes told: %+v", st)
	}
	for range 40 {
		g.tick(physics.Input{})
	}
	yaw := g.blowYaw
	moved := [2]float64{g.player.Pos[0] - from[0], g.player.Pos[2] - from[2]}
	if math.Abs(moved[0]-8*math.Cos(yaw)) > 0.05 || math.Abs(moved[1]-8*math.Sin(yaw)) > 0.05 {
		t.Errorf("the body moved %v facing %.2f, want 8 blocks", moved, yaw)
	}
}

// Leap Back (#371 S4) gives up a blow whose hit has not landed, as a
// dodge roll does, tells the server with a Roll, and moves the body 6
// blocks back.
func TestLeapBackCancelsABlowAndMovesBack(t *testing.T) {
	g, asked := comboGame(t)
	g.fight.Hold(combat.Of(progress.Bow))
	g.tick(physics.Input{})
	leap := placeOf(t, g.fight.Weapon(), "leap_back")
	g.progress.Character.Weapons[progress.Bow].Level = 2
	g.progress.Character.Loadout[progress.Bow] = [progress.BarSlots]uint8{2, 0, 0, 0} // by skill level
	if !g.attack() || g.blow != 0 {
		t.Fatal("the basic shot did not start")
	}
	g.drawWork(false, 0) // a tap lets the arrow go (#341): its Strike is told
	if len(strikes(*asked)) != 1 {
		t.Fatalf("the basic shot was not told: %+v", *asked)
	}
	from := g.player.Pos
	*asked = nil
	g.tryAim(leap)
	rolls := 0
	for _, r := range *asked {
		if _, ok := r.(proto.Roll); ok {
			rolls++
		}
	}
	if st := strikes(*asked); rolls != 1 || len(st) != 1 || st[0].Skill != leap {
		t.Fatalf("told %d Rolls and Strikes %+v", rolls, st)
	}
	yaw := g.blowYaw
	for range 40 {
		g.tick(physics.Input{})
	}
	back := -((g.player.Pos[0]-from[0])*math.Cos(yaw) + (g.player.Pos[2]-from[2])*math.Sin(yaw))
	if math.Abs(back-6) > 0.05 {
		t.Errorf("the body went %.2f blocks back, want 6", back)
	}
	// With no blow under way, a leap tells no Roll.
	g.pass(10)
	*asked = nil
	g.tryAim(leap)
	for _, r := range *asked {
		if _, ok := r.(proto.Roll); ok {
			t.Error("a leap with no blow told a Roll")
		}
	}
}
