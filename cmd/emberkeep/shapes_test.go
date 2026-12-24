package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A self skill's key uses it at once, with no aim (#371): Spin Slash
// starts its blow and tells the server, and shows its circle in gold.
func TestASelfSkillIsUsedAtOnce(t *testing.T) {
	g, asked := comboGame(t)
	g.progress.Character.Weapons[progress.SwordShield].Level = 6
	w := g.fight.Weapon()
	spin := 0
	for i, s := range w.Skills {
		if s.ID == "spin_slash" {
			spin = i + 1
		}
	}
	if spin == 0 {
		t.Fatal("the sword and shield has no Spin Slash")
	}
	g.tryAim(spin)
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Error("a self skill was aimed")
	}
	var struck bool
	for _, r := range *asked {
		if s, ok := r.(proto.Strike); ok && s.Skill == spin {
			struck = true
		}
	}
	if !struck {
		t.Fatal("no Strike of Spin Slash")
	}
	if left, _ := g.fight.Waiting(spin); left <= 0 {
		t.Error("Spin Slash does not wait after its use")
	}
	if len(g.blowSpots) != 2 || g.blowSpots[1].look.ability != "gather_sword_shield" || g.blowSpots[0].look.radius != w.Skills[spin-1].Around || !g.blowSpots[0].look.patch {
		t.Errorf("the circle shown: %+v", g.blowSpots)
	}
}

// Meteor's target is shown through its cast in every game, so friends
// can see where it will fall (#371).
func TestMeteorTargetShowsThroughItsCast(t *testing.T) {
	g := fighter()
	o := &other{pos: [3]float64{1, 2, 3}, shown: [3]float64{1, 2, 3}}
	g.others = map[int]*other{me + 1: o}
	w := combat.Of(progress.FireStaff)
	meteor := 0
	for i, s := range w.Skills {
		if s.ID == "meteor" {
			meteor = i + 1
		}
	}
	if meteor == 0 {
		t.Fatal("the Fire Staff has no Meteor")
	}
	at := [3]float64{8, 2, 9}
	g.hear([]proto.Event{proto.Blow{Who: me + 1, Family: progress.FireStaff, Skill: meteor, Seed: 41, Point: at}})
	now := g.sclock.server(g.now())
	v := g.volleyAt(now)
	v.spots = shapesOnly(v.spots)
	if len(v.spots) != 1 || v.spots[0].at != at || v.spots[0].radius != w.Skills[meteor-1].Spot.Radius || !v.spots[0].aimed {
		t.Fatalf("Meteor's cast target: %+v", v.spots)
	}
}

// An around flash belongs to the hit: it follows the body until that
// moment, and a blow cancelled before then shows no flash (#371).
func TestAroundFlashFollowsTheHitAndIsCancelledWithIt(t *testing.T) {
	g := fighter()
	w := combat.Of(progress.SwordShield)
	spin := 0
	for i, s := range w.Skills {
		if s.ID == "spin_slash" {
			spin = i + 1
		}
	}
	if spin == 0 {
		t.Fatal("the sword and shield has no Spin Slash")
	}
	who := me + 1
	o := &other{pos: [3]float64{1, 2, 3}, shown: [3]float64{1, 2, 3}}
	g.others = map[int]*other{who: o}
	g.hear([]proto.Event{proto.Blow{Who: who, Family: progress.SwordShield, Skill: spin, Seed: 42}})
	if len(g.blowSpots) != 2 || g.blowSpots[1].look.ability != "gather_sword_shield" { // its circle and its gather (#479)
		t.Fatalf("around previews %+v", g.blowSpots)
	}
	land := g.blowSpots[0].from
	o.pos = [3]float64{5, 2, 6}
	v := g.volleyAt(land)
	v.spots = shapesOnly(v.spots)
	if len(v.spots) != 1 || v.spots[0].at != o.pos || math.Abs(v.spots[0].radius-w.Skills[spin-1].Around) > 1e-9 {
		t.Fatalf("around flash at the hit: %+v", v.spots)
	}

	g = fighter()
	o = &other{pos: [3]float64{1, 2, 3}, shown: [3]float64{1, 2, 3}}
	g.others = map[int]*other{who: o}
	g.hear([]proto.Event{proto.Blow{Who: who, Family: progress.SwordShield, Skill: spin, Seed: 43}})
	land = g.blowSpots[0].from
	g.hear([]proto.Event{proto.BlowCancelled{Who: who, Seed: 43}})
	if v := g.volleyAt(land); len(v.spots) != 0 {
		t.Fatalf("cancelled around flash: %+v", v.spots)
	}
}

// A strip the server tells of is kept and drawn as a strip, with the fire
// along it (#371: Flame Line); one with a circle's radius as well, or no
// width, is not kept.
func TestAStripSpotIsKept(t *testing.T) {
	g := &game{}
	g.learnSpot(proto.Spot{ID: 5, Family: progress.FireStaff, Skill: 3, At: [3]float64{1, 2, 3}, From: 0, Until: 3, Length: 10, Width: 2, Yaw: 0.3})
	g.learnSpot(proto.Spot{ID: 6, Family: progress.FireStaff, Skill: 3, At: [3]float64{1, 2, 3}, From: 0, Until: 3, Radius: 2, Length: 10, Width: 2})
	g.learnSpot(proto.Spot{ID: 7, Family: progress.FireStaff, Skill: 3, At: [3]float64{1, 2, 3}, From: 0, Until: 3, Length: 10})
	if len(g.spots) != 1 || g.spots[0].ID != 5 {
		t.Fatalf("kept %+v", g.spots)
	}
	v := g.volleyAt(1)
	if len(v.spots) != 1 || v.spots[0].length != 10 || v.spots[0].width != 2 || v.spots[0].yaw != 0.3 {
		t.Fatalf("drawn %+v", v.spots)
	}
	if got := spotAbility(v.spots[0]); got != "flame_line" {
		t.Errorf("the strip plays %q, want Flame Line's own fire (#371 S5)", got)
	}
}

// shapesOnly gives the spots drawn as shapes, without those that only play
// an effect.
func shapesOnly(spots []spotLook) (out []spotLook) {
	for _, s := range spots {
		if !s.fxOnly {
			out = append(out, s)
		}
	}
	return out
}
