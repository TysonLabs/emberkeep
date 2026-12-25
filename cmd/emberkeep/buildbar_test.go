package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestWhereTheBuildBarGoes(t *testing.T) {
	n := barSlots
	for _, screen := range [][2]float32{{1280, 720}, {1920, 1080}, {1280 / 1.5, 720 / 1.5}} {
		w, h := screen[0], screen[1]
		p := planBar(n, w, h)
		// Bottom centre, and all of it on the screen.
		if mid := p.panel.X + p.panel.W/2; mid != w/2 {
			t.Errorf("on %v the bar is centred on %v", screen, mid)
		}
		if p.panel.X < 0 || p.panel.Y < 0 || p.panel.Y+p.panel.H != h-ui.BarMargin {
			t.Errorf("on %v the bar is at %v", screen, p.panel)
		}
		if len(p.slots) != n {
			t.Fatalf("%d slots for %d blocks", len(p.slots), n)
		}
		for i, s := range p.slots {
			// Each slot is the kit's slot, inside the panel, under the
			// first line and clear of the next slot.
			if s.W != ui.SlotSize || s.H != ui.SlotSize {
				t.Errorf("slot %d is %v by %v", i, s.W, s.H)
			}
			if s.X < p.panel.X+barPad || s.X+s.W > p.panel.X+p.panel.W-barPad || s.Y < p.head+barHead {
				t.Errorf("slot %d at %v is not inside the panel %v", i, s, p.panel)
			}
			if i > 0 && s.X-(p.slots[i-1].X+ui.SlotSize) != barGap {
				t.Errorf("slots %d and %d are %v apart", i-1, i, s.X-(p.slots[i-1].X+ui.SlotSize))
			}
		}
		// The names fit under the slots, inside the panel.
		if p.names < p.slots[0].Y+ui.SlotSize || p.names+float32(ui.Small) > p.panel.Y+p.panel.H {
			t.Errorf("the names at %v are not between the slots and the edge of %v", p.names, p.panel)
		}
	}
	// Everything is on the grid.
	p := planBar(n, 1280, 720)
	for _, v := range []float32{p.panel.W, p.panel.H, p.slots[0].X - p.panel.X, p.slots[0].Y - p.panel.Y, p.names - p.panel.Y} {
		if int(v)%ui.Grid != 0 || v != float32(int(v)) {
			t.Errorf("%v is not on the grid", v)
		}
	}
	if title("planks") != "Planks" || title("") != "" || title("Brick") != "Brick" {
		t.Error("a name is not given its large first letter")
	}
}

// TestTheBarHoldsBlocksOwnBlocksAndBlueprints checks #311: one bar of 8
// slots holds any mix, and choosing a slot places what it holds.
func TestTheBarHoldsBlocksOwnBlocksAndBlueprints(t *testing.T) {
	g, link := shopGame(t, false)
	lava := myblock.Blank(myblock.Small)
	lava.Name = "Lava"
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 4, Block: lava})
	bar := proto.DefaultBar()
	bar[1] = proto.BarSlot{Kind: proto.BarMyBlock, Index: 4}
	bar[2] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}
	bar[3] = proto.BarSlot{}
	g.setBar(bar)
	if len(link.asked) != 1 || link.asked[0] != (proto.SetBar{Seq: 1, Slots: bar}) {
		t.Fatalf("asked %#v", link.asked)
	}
	g.setBar(bar) // the same bar: nothing to ask
	if len(link.asked) != 1 {
		t.Error("the same bar was asked again")
	}

	g.pickBar(0)
	if g.block() != build.Palette[0] || g.planning() {
		t.Error("a block's slot does not place the block")
	}
	g.pickBar(1)
	if mine, _ := world.Custom(me-1, 4); g.block() != mine || g.planning() {
		t.Error("an own block's slot does not place it")
	}
	g.chosenPlan = 0
	g.pickBar(2)
	if shape, slot := g.planShape(); !g.planning() || slot != 2 || shape != g.blueprints[2] || g.chosenPlan != 2 {
		t.Errorf("a blueprint's slot: planning %v, slot %d, toolbar's blueprint %d", g.planning(), slot, g.chosenPlan)
	}
	g.pickBar(3)
	if g.block() != world.Air || g.planning() {
		t.Error("an empty slot places something")
	}

	items := g.barItems()
	if !items[2].plan || items[2].shape == nil || items[2].name != "Old" || items[0].plan || items[1].plan {
		t.Errorf("only the blueprint's slot has the badge: %+v", items[:3])
	}
	if !items[3].empty || items[3].name != "" {
		t.Errorf("the empty slot is drawn as %+v", items[3])
	}
	// While its blueprint is being saved the slot keeps its badge.
	g.blueprints[2] = nil
	if it := g.barItems()[2]; !it.plan || !it.empty || it.name != "Blueprint" {
		t.Errorf("a blueprint being saved is drawn as %+v", it)
	}

	// The wheel goes round the 8 slots.
	g.pickBar(7)
	g.turnBar(1)
	if g.slot != 0 {
		t.Errorf("the wheel past slot 8 went to %d", g.slot+1)
	}
	g.turnBar(-1)
	if g.slot != 7 {
		t.Errorf("the wheel before slot 1 went to %d", g.slot+1)
	}
}

// TestABarAnswerIsAppliedOnlyForTheLastSetBar checks that the server's
// Bar answer to an older SetBar does not undo a newer one.
func TestABarAnswerIsAppliedOnlyForTheLastSetBar(t *testing.T) {
	g, _ := shopGame(t, false)
	first, second := proto.DefaultBar(), proto.DefaultBar()
	first[0] = proto.BarSlot{Kind: proto.BarBlueprint, Index: 9} // empty: the server empties it
	second[1] = proto.BarSlot{}
	g.setBar(first)
	g.setBar(second)
	kept := first
	kept[0] = proto.BarSlot{}
	g.hear([]proto.Event{proto.Bar{Seq: 1, Slots: kept}})
	if g.bar != second {
		t.Errorf("an answer to SetBar 1 replaced bar 2: %+v", g.bar)
	}
	g.hear([]proto.Event{proto.Bar{Seq: 2, Slots: kept}})
	if g.bar != kept {
		t.Error("the answer to the last SetBar was not applied")
	}
}

// The bar's first line names the keys for what is in hand, the most useful
// first (docs/fine-building.md, "The player's tools").
func TestTheBarNamesTheKeysOfWhatIsInHand(t *testing.T) {
	keys := func(g *game) (out string) {
		for _, k := range g.barKeys() {
			out += k.key + " "
		}
		return out
	}
	g := &game{bar: proto.DefaultBar(), brush: 1}
	for _, c := range []struct {
		do   func()
		want string
	}{
		{func() {}, "R Ctrl+Z N "},
		{func() { g.paint = true }, "N Ctrl+Z "},
		{func() { g.paint, g.chip = false, true }, "C Ctrl+Z "},
		{func() { g.chip, g.bar[0] = false, proto.BarSlot{Kind: proto.BarBlueprint} }, "G Arrows Ctrl+Z J "},
		{func() { g.bar[0] = proto.BarSlot{Kind: proto.BarFitting, Index: 3000} }, "R Ctrl+Z J Arrows "},
		{func() { g.pasting = true }, "G Arrows Ctrl+Z J "},
	} {
		if c.do(); keys(g) != c.want {
			t.Errorf("the keys are %q, want %q", keys(g), c.want)
		}
	}
}
