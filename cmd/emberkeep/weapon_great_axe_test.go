package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// realAxe is a fighter with the Great Axe as it is in the game, at its top
// level with some Twists.
func realAxe(t *testing.T, picks ...uint8) *game {
	t.Helper()
	g, _ := axeFighter(t)
	c := &g.progress.Character
	c.Weapons[progress.GreatAxe].Unlocked, c.Weapons[progress.GreatAxe].Level = true, progress.MaxLevel
	copy(c.Weapons[progress.GreatAxe].Twists.Picks[:], picks)
	c.Hand = progress.GreatAxe
	g.wield(progress.GreatAxe)
	return g
}

// The axe leaves the hands in the clip when the server lets it fly, and is
// back in them once it can be: out and home.
func TestTheAxeIsOutWhileItFlies(t *testing.T) {
	s := realAxe(t, 0, 0, 0, 2).fight.Weapon().Skills[axeRound-1]
	k, ok := combat.Own[combat.AxeFlies](&s)
	if !ok || s.Act.Name != axeLetGoClip {
		t.Fatalf("Let Go! plays %s", s.Act.Name)
	}
	_, to, ok := s.Act.Repeats()
	if !ok || math.Abs(axeGoneFrom-(to+0.25)) > 1e-3 { // internal/server's axeOut
		t.Errorf("it leaves the hands at %.3f, and its round ends at %.3f", axeGoneFrom, to)
	}
	if d := math.Abs(axeGoneTo - axeGoneFrom - 2*k.Blocks/k.Speed); d > 0.05 {
		t.Errorf("it is back in the hands %.2f s from when it can be", d)
	}
	m := weaponMade{main: &figure.Item{}}
	holds := lookAt(progress.GreatAxe).holds
	for _, c := range []struct {
		at  float64
		has bool
	}{{0.6, true}, {1.3, true}, {1.4, false}, {2.1, false}, {2.2, true}} {
		if got := holds(m, s.Act, c.at).main != nil; got != c.has {
			t.Errorf("at %.1f s it is in the hands: %v, want %v", c.at, got, c.has)
		}
	}
	if holds(m, pose.SkillClip("great-axe-round-and-round"), 1.5).main == nil {
		t.Error("the plain spin lets go of it")
	}
}

// A Fork shows its three prongs while it is aimed, and the plain chop one.
func TestAForkIsAimedWithThreeProngs(t *testing.T) {
	for pick, more := range []int{0, 2} {
		g := realAxe(t, uint8(pick))
		g.fight.Aim(axeChop)
		s, n := g.fight.Aimed()
		if s == nil {
			t.Fatal("it is not aimed")
		}
		if got := len(g.aimedParts(s, n)); got != more {
			t.Errorf("pick %d shows %d strips besides the middle one, want %d", pick, got, more)
		}
	}
}

// The rope takes its own keeper along, and nobody else.
func TestTheRopeTakesItsKeeper(t *testing.T) {
	rope := proto.Spot{ID: 7, Who: me, Family: progress.GreatAxe, Skill: axeHaul, Length: 7, Width: 1.5, Inner: 4, From: 1, Until: 2, Patch: true}
	g := realAxe(t)
	rope.At = g.player.Pos
	if axeHears(g, rope); !g.stepping.On() {
		t.Error("its keeper stays where they are")
	}
	for name, change := range map[string]func(*game, *proto.Spot){
		"another's":        func(_ *game, e *proto.Spot) { e.Who = me + 1 },
		"no way to go":     func(_ *game, e *proto.Spot) { e.Inner = 0 },
		"longer than it":   func(_ *game, e *proto.Spot) { e.Inner = 40 },
		"no number":        func(_ *game, e *proto.Spot) { e.Inner = math.NaN() },
		"the weapon is in": func(g *game, _ *proto.Spot) { g.mode = building },
	} {
		g, e := realAxe(t), rope
		change(g, &e)
		if axeHears(g, e); g.stepping.On() {
			t.Errorf("%s: it takes the player along", name)
		}
	}
}

// The second scoop of a third helping is seen on its keeper, and a bite
// flies to who has it: after a scoop, and after nothing else.
func TestScoopsAndBitesAreSeen(t *testing.T) {
	g := realAxe(t)
	now := g.sclock.server(g.now())
	scoop := proto.Spot{ID: 9, Who: me, Family: progress.GreatAxe, Skill: axeScoop, At: g.player.Pos, Form: proto.Sector, Radius: 4, Arc: 2, From: now, Until: now + 0.4, Patch: true}
	bites := func() (n int) {
		for _, s := range g.spots {
			if s.Heal {
				n++
			}
		}
		return n
	}
	axeHears(g, proto.Mended{Who: me, By: me, Heal: 8, Health: 50})
	if bites() != 0 {
		t.Error("a mend with no scoop is a spoonful")
	}
	axeHears(g, scoop)
	g.learnSpot(scoop)
	if act, _, _, _ := g.anim.Acting(); act != nil {
		t.Errorf("the first scoop starts %s", act.Name)
	}
	axeHears(g, proto.Mended{Who: me, By: me, Heal: 8, Health: 50})
	if bites() != 1 {
		t.Errorf("%d spoonfuls, want 1", bites())
	}
	scoop.Inner = 1
	axeHears(g, scoop)
	if act, _, _, _ := g.anim.Acting(); act == nil || act.Name != axeBackClip {
		t.Error("the second scoop is not seen")
	}
}
