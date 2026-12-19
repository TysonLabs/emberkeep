package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestAnOwnBlockOnTheBarPlacesItWhilePainted(t *testing.T) {
	g := &game{bar: proto.DefaultBar()}
	lava := myblock.Blank(myblock.Small)
	lava.Name = "Lava"
	g.learnMyBlock(proto.MyBlock{Who: me, Slot: 9, Block: lava})
	g.learnMyBlock(proto.MyBlock{Who: me + 1, Slot: 0, Block: lava}) // another player's
	if len(g.changedBlocks) != 2 {
		t.Fatalf("%d blocks to paint again, want 2", len(g.changedBlocks))
	}
	g.pickBar(3)
	if g.block() != build.Palette[3] {
		t.Fatal("slot 4 of a new bar is not the fourth block")
	}
	g.bar[1] = proto.BarSlot{Kind: proto.BarMyBlock, Index: 9}
	g.bar[2] = proto.BarSlot{Kind: proto.BarMyBlock, Index: 0} // not painted
	g.pickBar(1)
	mine, _ := world.Custom(me-1, 9)
	if g.block() != mine || g.planning() {
		t.Errorf("an own block's slot gives %d, planning %v", g.block(), g.planning())
	}
	items := g.barItems()
	if items[1].name != "Lava" || items[1].block != mine || items[1].empty || items[1].plan {
		t.Errorf("the own block's slot is drawn as %+v", items[1])
	}
	if !items[2].empty || items[2].name != "My Block" {
		t.Errorf("an own block not painted is drawn as %+v", items[2])
	}
	g.pickBar(2)
	if g.block() != world.Air {
		t.Error("an own slot not painted gives a block to place")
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
