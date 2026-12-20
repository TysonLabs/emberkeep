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
		held   progress.Family
		flying bool // one of the player's shots is in flight
		spot   bool // one of the player's harming circles lies over the thing
		hold   float64
	}{
		{"an arrow", progress.Bow, true, false, feel.Weapons.Bow.Basic.HoldMS / 1000},
		{"a tick of Rain of Arrows", progress.Bow, false, true, feel.Weapons.Bow.Skill.HoldMS / 1000},
		{"a Fire Bolt", progress.FireStaff, true, false, feel.Weapons.FireStaff.Basic.HoldMS / 1000},
		{"a tick of Burning Ground", progress.FireStaff, false, true, feel.Weapons.FireStaff.Skill.HoldMS / 1000},
		{"a tick of a Fire Bolt's burn", progress.FireStaff, false, false, feel.Weapons.FireStaff.Burn.HoldMS / 1000},
		{"an Ember Wave", progress.EmberCenser, true, false, feel.Weapons.EmberCenser.Basic.HoldMS / 1000},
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
	if got := g.whichHit(g.things[1]); got != impact.BurnHit {
		t.Errorf("a friend's bolt in flight made the player's tick %v", got)
	}
}
