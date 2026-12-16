package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/combat"
)

func TestTheSlotUnderAPoint(t *testing.T) {
	p := planBar(len(build.Palette), 1280, 720)
	for i, r := range p.slots {
		if got := slotAt(p, r.X+r.W/2, r.Y+r.H/2); got != i {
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
		if got := slotAt(p, c[0], c[1]); got != -1 {
			t.Errorf("(%v, %v) is on slot %d, want none", c[0], c[1], got)
		}
	}
}

func TestAClickOnTheBarIsNotForTheWorld(t *testing.T) {
	g := &game{slot: 2}
	// A press that began off the bar acts in the world.
	if dig, place := g.barClick(true, false); !dig || place || g.slot != 2 {
		t.Errorf("off the bar a click gives %v %v, slot %d", dig, place, g.slot)
	}
	// A left click on slot 8 picks it, and breaks nothing.
	g.onSlot = 8
	if dig, place := g.barClick(true, false); dig || place || g.slot != 7 {
		t.Errorf("a left click on slot 8 gives %v %v, slot %d", dig, place, g.slot)
	}
	// A right click on the bar places nothing, and picks nothing.
	g.slot, g.onSlot = 2, 5
	if dig, place := g.barClick(false, true); dig || place || g.slot != 2 {
		t.Errorf("a right click on the bar gives %v %v, slot %d", dig, place, g.slot)
	}
	// No click: nothing changes.
	if dig, place := g.barClick(false, false); dig || place || g.slot != 2 {
		t.Errorf("no click changed slot to %d", g.slot)
	}
}

func TestThePointerIsFreeOnlyInThirdPersonOnFoot(t *testing.T) {
	g := &game{third: true}
	if !g.pointerFree(false) {
		t.Error("third person, on foot, no button: the pointer is not free")
	}
	if g.pointerFree(true) {
		t.Error("with a button held the pointer is free")
	}
	g.flying = true
	if g.pointerFree(false) {
		t.Error("flying, the pointer is free")
	}
	g.flying, g.third = false, false
	if g.pointerFree(false) {
		t.Error("in first person the pointer is free")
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
	g.onSlot = 1
	if hit, away := g.fightBarClick(true, false); hit || away {
		t.Errorf("a click on slot 1 gives %v %v", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 {
		t.Errorf("a click on slot 1 aimed %d, want the slam", aimed)
	}
	// A right click on the bar puts nothing away.
	if hit, away := g.fightBarClick(false, true); hit || away {
		t.Errorf("a right click on the bar gives %v %v", hit, away)
	}
	if _, aimed := g.fight.Aimed(); aimed != 1 {
		t.Error("a right click on the bar put the aimed skill away")
	}
	// A slot with no skill yet does nothing, and swings at nothing.
	g.fight.PutAway()
	g.onSlot = fightSlots
	if hit, _ := g.fightBarClick(true, false); hit {
		t.Error("a click on an empty slot swung")
	}
	if _, aimed := g.fight.Aimed(); aimed != 0 {
		t.Error("a click on an empty slot aimed something")
	}
	if barSlots(fighting) != fightSlots || barSlots(building) != len(build.Palette) {
		t.Error("the bars have the wrong number of slots")
	}
}
