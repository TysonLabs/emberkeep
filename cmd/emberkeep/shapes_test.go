package main

import (
	"testing"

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
	if len(g.spots) != 1 || g.spots[0].Radius != w.Skills[spin-1].Around || !g.spots[0].Patch {
		t.Errorf("the circle shown: %+v", g.spots)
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
	if spotAbility(v.spots[0]) != burningGround {
		t.Error("the strip has no fire")
	}
}
