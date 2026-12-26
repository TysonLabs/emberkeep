package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Each weapon's own hits are felt by feel.json (#356): an arrow's hit
// holds the body for the Bow's basic hold, a tick of a circle and a burn
// as theirs, and the Sword & Shield's swing as impact.json's light kind.
func TestOwnHitsAreFeltByTheWeapon(t *testing.T) {
	feel := impact.TunedWeaponFeel()
	at := [3]float64{ownX + 3, 11, ownZ}
	for _, c := range []struct {
		name   string
		held   progress.Type
		flying bool // one of the player's shots is in flight
		spot   bool // one of the player's harming circles lies over the thing
		hold   float64
	}{
		{"an arrow", progress.Bow, true, false, feel.Weapons.Bow.Basic.HoldMS / 1000},
		{"a tick of Rain of Arrows", progress.Bow, false, true, feel.Weapons.Bow.Skill.HoldMS / 1000},
		{"a Lantern Bolt", progress.FireStaff, true, false, feel.Weapons.FireStaff.Basic.HoldMS / 1000},
		{"a tick of Burning Ground", progress.FireStaff, false, true, feel.Weapons.FireStaff.Skill.HoldMS / 1000},
		{"a tick of a Lantern Bolt's burn", progress.FireStaff, false, false, feel.Weapons.FireStaff.Burn.HoldMS / 1000},
		{"a Hearth-Mend", progress.EmberCenser, true, false, feel.Weapons.EmberCenser.Basic.HoldMS / 1000},
		{"a swing", progress.SwordShield, false, false, impact.Feels[impact.Light].Hold},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := fighter()
			old := me
			me = 1
			defer func() { me = old }()
			g.wall = func() float64 { return 100 }
			g.wield(c.held)
			g.hear([]proto.Event{proto.Thing{ID: 1, Kind: proto.Dummy, Pos: at, Health: 100, Most: 100}})
			if c.flying {
				g.learnShot(proto.Shot{ID: 7, Who: me, Family: c.held, From: at, Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 20, At: 99.9})
			}
			if c.spot {
				g.learnSpot(proto.Spot{ID: 8, Who: me, Family: c.held, Skill: 1, At: at, Radius: 2.5, From: 99, Until: 101})
			}
			g.hurts(proto.Hurt{ID: 1, By: me, Harm: 5, Health: 95})
			if got := g.impact.Holding(); math.Abs(got-c.hold) > 1e-9 {
				t.Errorf("the body holds %v s, want %v s", got, c.hold)
			}
		})
	}
	// Another keeper's shot in flight does not make the player's tick a
	// hit.
	g := fighter()
	g.wall = func() float64 { return 100 }
	g.wield(progress.FireStaff)
	g.hear([]proto.Event{proto.Thing{ID: 1, Kind: proto.Dummy, Pos: at, Health: 100, Most: 100}})
	g.learnShot(proto.Shot{ID: 7, Who: me + 1, Family: progress.FireStaff, From: at, Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 20, At: 99.9})
	if _, got := g.whichHit(1, g.things[1]); got != impact.BurnHit {
		t.Errorf("a friend's bolt in flight made the player's tick %v", got)
	}
}

// A Hurt keeps the family and target of the shot or spot that caused it.
// Another own projectile elsewhere must not turn the hit into its basic,
// and changing weapons must not retune a spot or a later burn.
func TestOwnHitsKeepTheirWeaponAndTarget(t *testing.T) {
	old := me
	me = 1
	defer func() { me = old }()
	now := 100.0
	at := [3]float64{ownX + 3, 11, ownZ}
	g := fighter()
	g.wall = func() float64 { return now }
	g.wield(progress.FireStaff)
	g.hear([]proto.Event{proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: at, Health: 100, Most: 100}})

	// An arrow ten blocks to the side is in flight while Burning Ground
	// ticks on this target.
	g.learnShot(proto.Shot{ID: 7, Who: me, Family: progress.Bow, From: [3]float64{ownX, 12, ownZ + 10},
		Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 24, At: 99.9})
	g.learnSpot(proto.Spot{ID: 8, Who: me, Family: progress.FireStaff, Skill: 1, At: at, Radius: 2.5, From: 99, Until: 101})
	g.wield(progress.Bow)
	if family, hit := g.whichHit(1, g.things[1]); family != progress.FireStaff || hit != impact.SkillHit {
		t.Errorf("Burning Ground after a weapon change was %v hit %v", family, hit)
	}

	// A bolt records its burn's family. The last tick can arrive after the
	// bolt is gone and after the player has changed weapons.
	g.spots, g.flights = nil, nil
	g.wield(progress.FireStaff)
	g.learnShot(proto.Shot{ID: 9, Who: me, Family: progress.FireStaff, From: at,
		Dir: [3]float64{1, 0, 0}, Speed: 30, Range: 14, At: 99.9})
	if family, hit := g.whichHit(1, g.things[1]); family != progress.FireStaff || hit != impact.BasicHit {
		t.Fatalf("Lantern Bolt was %v hit %v", family, hit)
	}
	g.flights = nil
	g.wield(progress.Bow)
	now += 0.6
	if family, hit := g.whichHit(1, g.things[1]); family != progress.FireStaff || hit != impact.BurnHit {
		t.Errorf("the Lantern Bolt's burn after a weapon change was %v hit %v", family, hit)
	}
}

// Flame Line's spot is a strip, so a tick near its far end is still the
// Fire Staff skill hit, not mistaken for a Lantern Bolt burn (#371).
func TestAFlameLineTickHasSkillHitFeedback(t *testing.T) {
	old := me
	me = 1
	defer func() { me = old }()
	g := fighter()
	g.wall = func() float64 { return 100 }
	g.wield(progress.FireStaff)
	at := [3]float64{ownX, 11, ownZ}
	target := [3]float64{at[0] + 8, at[1], at[2]}
	g.hear([]proto.Event{proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: target, Health: 100, Most: 100}})
	g.learnSpot(proto.Spot{ID: 8, Who: me, Family: progress.FireStaff, Skill: 3, At: at,
		Length: 10, Width: 2, Yaw: 0, From: 99, Until: 101})
	if family, hit := g.whichHit(1, g.things[1]); family != progress.FireStaff || hit != impact.SkillHit {
		t.Errorf("Flame Line was %v hit %v", family, hit)
	}
}
