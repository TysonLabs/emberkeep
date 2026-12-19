package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheBarHasAPageOfBlocksThenMyBlocks(t *testing.T) {
	g := &game{}
	lava := myblock.Blank(myblock.Small)
	lava.Name = "Lava"
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 9, Block: lava})
	g.learnMyBlock(proto.MyBlock{Who: me + 1, Slot: 0, Block: lava}) // another player's
	if len(g.changedBlocks) != 2 {
		t.Fatalf("%d blocks to paint again, want 2", len(g.changedBlocks))
	}
	g.slot = 3
	if g.block() != build.Palette[3] || g.blockPages() != "My Blocks" {
		t.Fatal("the first page is not the blocks")
	}
	g.turnBlockPage(1)
	if g.block() != world.Air {
		t.Error("an own slot not painted gives a block to place")
	}
	g.turnBlockPage(1) // slots 8 to 15
	g.pickBar(1)
	mine, _ := world.Custom(me-1, 9)
	if g.block() != mine || g.blockPages() != "My Blocks 2/13" {
		t.Errorf("slot 9 gives %d on %q", g.block(), g.blockPages())
	}
	items := g.myItems()
	if items[1].name != "Lava" || items[1].block != mine || items[0].name != "Empty" || !items[0].empty {
		t.Errorf("the page's slots are %+v", items[:2])
	}

	// The last page has 4 slots: the choice stays on them.
	g.slot = 7
	g.turnBlockPage(-3) // round to the last page
	if g.blockPage != myPages || g.slot != 3 {
		t.Fatalf("on the last page the choice is slot %d of page %d", g.slot, g.blockPage)
	}
	g.pickBar(6)
	g.turnBar(1)
	if g.slot != 0 {
		t.Errorf("turning past the last slot gives slot %d", g.slot)
	}
	if it := g.myItems(); it[4].name != "" || !it[4].empty {
		t.Error("a slot past the last own block is not blank")
	}
	g.turnBlockPage(1)
	if g.blockPage != 0 {
		t.Error("the pages do not go round")
	}

	// A forgotten block is gone; a bad one is not kept.
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 9})
	if _, b := g.mine(9); b != nil {
		t.Error("a forgotten block is kept")
	}
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 9, Block: myblock.Block{Size: 16, Same: true}})
	if _, b := g.mine(9); b != nil {
		t.Error("a block with no pixels is kept")
	}
}

func TestTheBuildPreviewUsesThePaintedCustomColour(t *testing.T) {
	g := &game{}
	b := myblock.Blank(myblock.Small)
	for i := range b.Pixels {
		b.Pixels[i] = myblock.Red
	}
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 0, Block: b})
	id, _ := world.Custom(me-1, 0)
	got := g.previewColour(id)
	want := myblock.Palette[myblock.Red]
	if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
		t.Errorf("a red custom block previews as %#v, want %#v", got, want)
	}
}
