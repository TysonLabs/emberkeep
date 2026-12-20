package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestPutOnBarFindsASlot checks #311's "Put on bar": the item's own slot
// if it is there, else the first empty slot, else the chosen slot.
func TestPutOnBarFindsASlot(t *testing.T) {
	g, link := shopGame(t, false)
	plan := proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}
	g.pickBar(4)
	if i := g.offerToBar(plan); i != 4 || g.bar[4] != plan || g.slot != 4 {
		t.Fatalf("with no empty slot it went to slot %d", i+1)
	}
	g.pickBar(0)
	if i := g.offerToBar(plan); i != 4 || g.slot != 4 || len(link.asked) != 1 {
		t.Errorf("an item already on the bar went to slot %d, %d requests", i+1, len(link.asked))
	}
	g.bar[6] = proto.BarSlot{}
	brick := proto.BarSlot{Kind: proto.BarBlock, Index: 1}
	g.bar[1] = proto.BarSlot{}
	g.pickBar(0)
	if i := g.offerToBar(brick); i != 1 {
		t.Errorf("the first empty slot is 2, it went to %d", i+1)
	}
}

// TestASaveFromTheToolbarOffersPutOnBar checks the offer: only after a
// save from the toolbar, not for a blueprint already on the bar, and its
// button puts it on.
func TestASaveFromTheToolbarOffersPutOnBar(t *testing.T) {
	g, _ := shopGame(t, true)
	g.saveBlueprint(4, "Hut") // from the Guide: its panel has the button
	if g.offer.left != 0 {
		t.Fatal("a save in the Guide offered Put on bar over the bar")
	}
	g.at.menu = false
	g.shop.saving = 0
	g.saveBlueprint(5, "Shed")
	if g.offer.left != offerTime || g.offer.item != (proto.BarSlot{Kind: proto.BarBlueprint, Index: 5}) {
		t.Fatalf("the toolbar's save offered %+v", g.offer)
	}
	measure := func(text string, _ ui.Size, _ ui.Face) float32 { return float32(8 * len(text)) }
	_, b := offerBox(1280, 720, measure(g.offer.words(), 0, 0), measure(offerButton, 0, 0)+6*ui.Grid)
	if g.useOfferAt(1280, 720, b.X-4, b.Y+4, measure) {
		t.Error("a click beside the button was taken")
	}
	if !g.useOfferAt(1280, 720, b.X+4, b.Y+4, measure) || g.onBar(proto.BarSlot{Kind: proto.BarBlueprint, Index: 5}) < 0 || g.offer.left != 0 {
		t.Error("the button did not put the blueprint on the bar, or the offer stayed")
	}
	g.shop.saving = 0
	g.shop.ask = askReplace
	g.saveBlueprint(5, "Shed")
	if g.offer.left != 0 {
		t.Error("saving again a blueprint on the bar offered it again")
	}
}

// TestAnOfferEndsWhenItsBlueprintChanges checks that the per-save surface
// cannot outlive the save it describes, the blueprint, or another way of
// putting that blueprint on the bar.
func TestAnOfferEndsWhenItsBlueprintChanges(t *testing.T) {
	item := proto.BarSlot{Kind: proto.BarBlueprint, Index: 2}

	t.Run("later save", func(t *testing.T) {
		g, _ := shopGame(t, true)
		g.at.menu = false
		g.offerAfterSave(4, "Hut")
		g.bar[0] = item
		g.shop.ask = askReplace
		g.saveBlueprint(2, "Old again")
		if g.offer != (barOffer{}) {
			t.Errorf("saving an on-bar blueprint left the earlier offer %+v", g.offer)
		}
	})

	t.Run("Build Library", func(t *testing.T) {
		g, _ := shopGame(t, false)
		g.offerAfterSave(2, "Old")
		g.putOnBar(0, item)
		if g.offer != (barOffer{}) {
			t.Errorf("putting the offered blueprint on the bar left %+v", g.offer)
		}
	})

	t.Run("delete", func(t *testing.T) {
		g, _ := shopGame(t, false)
		g.offerAfterSave(2, "Old")
		g.deleteBlueprint(2)
		g.deleteBlueprint(2)
		if g.offer != (barOffer{}) {
			t.Errorf("deleting the offered blueprint left %+v", g.offer)
		}
	})
}

// TestTheMiddleButtonPicksABlock checks #311's pick-block.
func TestTheMiddleButtonPicksABlock(t *testing.T) {
	g, _ := shopGame(t, false)
	lava := myblock.Blank(myblock.Small)
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 3, Block: lava})
	g.learnMyBlock(proto.MyBlock{Who: me + 1, Slot: 0, Block: lava})
	mine, _ := world.Custom(me-1, 3)
	theirs, _ := world.Custom(me, 0)
	at := [3]int{workshop.Min + 6, workshop.Floor, workshop.Min + 6}
	aim := func(b world.BlockID) {
		g.valley.Set(at[0], at[1], at[2], b)
		g.target = target{hit: at, ok: true}
	}

	// A block on the bar: its slot is chosen.
	aim(build.Palette[6])
	g.pickBar(0)
	g.pickBlock()
	if g.slot != 6 {
		t.Errorf("a log picked slot %d", g.slot+1)
	}
	// An own block not on the bar: it goes in the chosen slot.
	aim(mine)
	g.pickBar(2)
	g.pickBlock()
	if g.bar[2] != (proto.BarSlot{Kind: proto.BarMyBlock, Index: 3}) || g.block() != mine {
		t.Errorf("an own block picked into slot 3: %+v", g.bar[2])
	}
	// Another player's block: nothing changes, and it says why.
	before := g.bar
	aim(theirs)
	g.pickBlock()
	if g.bar != before || !strings.Contains(g.said, "your own blocks") {
		t.Errorf("another player's block was picked, or nothing was said: %q", g.said)
	}
	// Nothing aimed at: nothing.
	g.target = target{}
	g.pickBlock()
	if g.bar != before {
		t.Error("a pick with nothing aimed changed the bar")
	}
}
