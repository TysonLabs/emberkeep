package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// realWeapon is a fighter with a later weapon as it is in the game, at its
// top level, and skill place on the bar.
func realWeapon(t *testing.T, f progress.Type, place int, twists progress.Twists) *game {
	t.Helper()
	g, _ := axeFighter(t)
	c := &g.progress.Character
	w := &c.Weapons[f]
	w.Unlocked, w.Level, w.Twists = true, progress.MaxLevel, twists
	c.Hand = f
	c.Loadout[f] = [progress.BarSlots]uint8{uint8(combat.Of(f).Pick(place).Level)}
	g.wield(f)
	return g
}

// A roll before the clip's hit gives the wait back only while the blow has
// done nothing: a dance that has tapped and a face that has stared are paid.
func TestARollKeepsTheWaitOfWhatIsDone(t *testing.T) {
	const dance, through = 5, 1
	first := combat.Of(progress.TwinDaggers).Pick(dance).SpentAt()
	for _, c := range []struct {
		name   string
		f      progress.Type
		place  int
		twists progress.Twists
		at     float64
		waits  bool
	}{
		{"the dance before its first tap", progress.TwinDaggers, dance, progress.Twists{}, first - 0.05, false},
		{"the dance after its first tap", progress.TwinDaggers, dance, progress.Twists{}, first + 0.03, true},
		{"the gang after its first tap", progress.TwinDaggers, dance, progress.Twists{Mastery: 1}, first + 0.03, true},
		{"First One to Blink at once", progress.Spear, through, progress.Twists{Mastery: 1}, 0.1, true},
		{"Straight Through before it goes", progress.Spear, through, progress.Twists{}, 0.1, false},
	} {
		g := realWeapon(t, c.f, c.place, c.twists)
		spearUse(t, g, c.place, c.at, physics.Input{}, nil)
		if left, _ := g.fight.Waiting(c.place); !(left > 0) {
			t.Fatalf("%s: it does not wait at all", c.name)
		}
		g.rollCancels()
		if left, _ := g.fight.Waiting(c.place); (left > 0) != c.waits {
			t.Errorf("%s: after a roll it waits %.1f s", c.name, left)
		}
		if _, ok := g.fight.Pressing(c.place); ok {
			t.Errorf("%s: a second press is open", c.name)
		}
	}
}

// Rolling out of a second press gives nothing back: the first has landed.
func TestARollInASecondPressKeepsTheWait(t *testing.T) {
	const tower = 5
	g := realWeapon(t, progress.StoneWand, tower, progress.Twists{})
	s := g.fight.Weapon().Pick(tower)
	g.tryAim(tower)
	g.attack()
	for range int(60 * (s.Act.Length() + 0.1)) {
		g.animate(1.0 / 60)
		g.fight.Advance(1.0 / 60)
	}
	if _, ok := g.fight.Pressing(tower); !ok {
		t.Fatal("no second press is open")
	}
	if a := g.skillAction(fightSlot{skill: tower}, false); !a.Again || a.Wait != 0 {
		t.Errorf("its slot shows %+v", a)
	}
	g.tryAim(tower)
	if act, _, _, _ := g.anim.Acting(); act != s.Again.Skill.Act {
		t.Fatalf("the second press plays %v", act)
	}
	g.animate(1.0 / 60)
	g.rollCancels()
	if left, _ := g.fight.Waiting(tower); !(left > 0) {
		t.Error("the tower costs no wait")
	}
}
