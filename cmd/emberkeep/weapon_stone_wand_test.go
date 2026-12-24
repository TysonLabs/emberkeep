package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// realWand is a fighter with the Stone Wand as it is in the game, at its top
// level with some Twists.
func realWand(t *testing.T, picks ...uint8) *game {
	t.Helper()
	g, _ := axeFighter(t)
	c := &g.progress.Character
	w := &c.Weapons[progress.StoneWand]
	w.Unlocked, w.Level = true, progress.MaxLevel
	copy(w.Twists.Picks[:], picks)
	c.Hand = progress.StoneWand
	g.wield(progress.StoneWand)
	return g
}

// A Catapult throws the player whom the server names, and nobody else.
func TestACatapultThrowsWhoIsOnIt(t *testing.T) {
	up := proto.Spot{ID: 7, Who: me + 1, Follow: me, Family: progress.StoneWand, Skill: wandUp, Twist: proto.TwistLook(0, 1), Radius: 1, From: 1, Until: 2, Patch: true}
	g := realWand(t)
	if wandHears(g, up); !g.stepping.On() {
		t.Error("a friend's Catapult leaves the player where they are")
	}
	for name, change := range map[string]func(*proto.Spot){
		"somebody else": func(e *proto.Spot) { e.Follow = me + 1 },
		"the pillar":    func(e *proto.Spot) { e.Follow = 0 },
		"a Lookout":     func(e *proto.Spot) { e.Twist = proto.TwistLook(0, 2) },
		"no number":     func(e *proto.Spot) { e.Yaw = math.NaN() },
	} {
		g, e := realWand(t), up
		change(&e)
		if wandHears(g, e); g.stepping.On() {
			t.Errorf("%s throws the player", name)
		}
	}
}

// The ground where a tower will fall and where the steps will be is shown
// while they are aimed; a Follow Me has none, and comes at once.
func TestTowersAndStepsShowTheirGround(t *testing.T) {
	for _, n := range []int{wandStones, wandTower} {
		g := realWand(t)
		g.fight.Aim(n)
		s, _ := g.fight.Aimed()
		if s == nil {
			t.Fatalf("skill %d is not aimed", n)
		}
		if got := g.aimedParts(s, n); len(got) != 1 || got[0].length != 8 {
			t.Errorf("skill %d shows %+v", n, got)
		}
	}
	if s := realWand(t, 0, 0, 1).fight.Weapon().Pick(wandStones); !s.Self {
		t.Error("a Follow Me wants to be aimed")
	}
}

// What this game draws is what the server does: the spoon flicks as the
// keepers go, the wave of the teeth and the towers of the row.
func TestTheWandIsDrawnAsItFights(t *testing.T) {
	w := combat.Of(progress.StoneWand)
	if c, ok := combat.Own[combat.WandCatapult](wandTwisted(progress.Twists{Picks: [progress.Perks]uint8{1}}, wandUp)); !ok || c.After != catapultFlick {
		t.Errorf("the spoon flicks at %v s, and they go at %v", catapultFlick, c.After)
	}
	if v := w.Pick(wandTeeth).Wave.Speed; v != teethRun {
		t.Errorf("the teeth run at %v, and their wave at %v", teethRun, v)
	}
	for _, look := range []string{"", "domino_day"} {
		p, row := towerPart(look), wandRow(look)
		if len(row) != p.Towers || p.Pull {
			t.Fatalf("%q: %d towers are drawn of %d", look, len(row), p.Towers)
		}
		for i, o := range row {
			if at := p.Length * float64(i) / float64(p.Towers); math.Abs(o.along-at) > 1e-9 {
				t.Errorf("%q: tower %d stands at %v, and falls from %v", look, i, o.along, at)
			}
		}
	}
	if a, b := fallsOver(0.2, 0.5), fallsOver(0.5, 0.5); a > 0.1 || b < 1 {
		t.Errorf("it has gone %v over while it should wait, and %v when it is down", a, b)
	}
}
