package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

func TestTheSlotUnderAPoint(t *testing.T) {
	p := planBar(barSlots, 1280, 720)
	for i, r := range p.slots {
		if got := slotAt(p.slots, r.X+r.W/2, r.Y+r.H/2); got != i {
			t.Errorf("the middle of slot %d is slot %d", i, got)
		}
	}
	first, last := p.slots[0], p.slots[len(p.slots)-1]
	for _, c := range [][2]float32{
		{first.X - 1, first.Y + 10},           // left of the first slot
		{first.X + first.W + 1, first.Y + 10}, // in the gap after it
		{first.X + 10, first.Y - 1},           // above it
		{last.X + last.W + 1, last.Y + 10},    // right of the last
		{p.panel.X + 10, p.panel.Y + 10},      // on the panel, not a slot
		{640, 300},                            // the world
	} {
		if got := slotAt(p.slots, c[0], c[1]); got != -1 {
			t.Errorf("(%v, %v) is on slot %d, want none", c[0], c[1], got)
		}
	}
}

func TestThePointerIsFreeInEveryView(t *testing.T) {
	g := &game{third: true}
	if !g.pointerFree(false) {
		t.Error("third person, on foot, no button: the pointer is not free")
	}
	if g.pointerFree(true) {
		t.Error("with a button held the pointer is free")
	}
	g.flying, g.third = true, false
	if !g.pointerFree(false) {
		t.Error("flying with the mouse free (#296), the pointer is not free")
	}
	if g.pointerFree(true) {
		t.Error("flying with the mouse turning the view, the pointer is free")
	}
	g.flying = false
	if !g.pointerFree(false) {
		t.Error("first person with Left Alt held (#318): the pointer is not free")
	}
	if g.pointerFree(true) {
		t.Error("first person with the mouse turning the view: the pointer is free")
	}
	g.third, g.at.menu = true, true
	if g.pointerFree(false) {
		t.Error("with a menu open the bar's pointer is free")
	}
}

func TestAClickOnASkillSlotAimsItAndNeverSwings(t *testing.T) {
	g := &game{}
	g.fight.Hold(combat.SwordAndShield)
	// A press that began off the bar swings as before.
	if hit, away := g.fightBarClick(true, false); !hit || away {
		t.Errorf("off the bar a click gives %v %v", hit, away)
	}
	// A left click on the slam's slot aims it, and swings at nothing.
	g.onSlot = 2
	if hit, away := g.fightBarClick(true, false); hit || away {
		t.Errorf("a click on slot 2 gives %v %v", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 {
		t.Errorf("a click on slot 2 aimed %d, want the slam", aimed)
	}
	// A right click on the bar puts nothing away.
	if hit, away := g.fightBarClick(false, true); hit || away {
		t.Errorf("a right click on the bar gives %v %v", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 {
		t.Error("a right click on the bar put the aimed skill away")
	}
	// The swing's slot and the dodge's do nothing, and swing at nothing.
	g.fight.PutAway()
	for _, n := range []int{1, 3} {
		g.onSlot = n
		if hit, _ := g.fightBarClick(true, false); hit {
			t.Errorf("a click on slot %d swung", n)
		}
		if _, aimed := g.fight.Aimed(); aimed != 0 {
			t.Errorf("a click on slot %d aimed %d", n, aimed)
		}
	}
	// A slot past the bar does nothing either.
	g.onSlot = 9
	if hit, _ := g.fightBarClick(true, false); hit {
		t.Error("a click past the bar swung")
	}
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Error("a click past the bar aimed something")
	}
}

func TestTheSlotUnderAPointOfTheFightingBar(t *testing.T) {
	boxes := barBoxes(fighting, 3, 1280, 720)
	for i, want := range []float32{572, 644, 716} {
		if got := slotAt(boxes, want+32, 690); got != i {
			t.Errorf("the middle of slot %d is slot %d", i, got)
		}
	}
	if got := slotAt(boxes, 640, 690); got != -1 {
		t.Errorf("the gap between slots is slot %d", got)
	}
	// The dodge's pill is smaller than a tile: over it is nothing.
	if got := slotAt(boxes, 716+32, 648); got != -1 {
		t.Errorf("over the dodge is slot %d", got)
	}
	// The build bar's 8 slots, then the Build Library's button (#311).
	if n := len(barBoxes(building, 3, 1280, 720)); n != barSlots+1 {
		t.Errorf("the build bar has %d cells", n)
	}
}
