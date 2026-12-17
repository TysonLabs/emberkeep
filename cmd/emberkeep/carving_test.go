package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestTheGameTakesCarving: a Carved of the world the game is in changes its
// copy and names the chunks to draw again, the one beside a block on a
// chunk's edge too; a Healed makes the blocks whole; a carve of another
// world changes nothing.
func TestTheGameTakesCarving(t *testing.T) {
	g := fighter()
	g.at.realm = proto.Grounds
	b := [3]int{ownX, 10, ownZ}
	cell := proto.CarvedCell{Block: b, Top: 0xFF, Second: 0x0F}
	if got := g.hear([]proto.Event{proto.Carved{World: proto.Land, Cells: []proto.CarvedCell{cell}}}); got != nil || g.valley.PartAt(b[0], b[1], b[2]) != nil {
		t.Fatalf("a carve of another world: draw %v, and the block changed", got)
	}
	got := g.hear([]proto.Event{proto.Carved{World: proto.Grounds, Seed: 3, Cells: []proto.CarvedCell{cell}}})
	if top, second := g.valley.TopLayers(b[0], b[1], b[2]); top != cell.Top || second != cell.Second {
		t.Fatalf("the block's top is %x, %x", top, second)
	}
	own := [3]int{b[0] / world.ChunkSize, b[1] / world.ChunkSize, b[2] / world.ChunkSize}
	if len(got) == 0 || got[0] != own {
		t.Errorf("chunks to draw again: %v, want %v first", got, own)
	}
	// The same again changes nothing, so nothing is drawn again.
	if again := g.hear([]proto.Event{proto.Carved{World: proto.Grounds, Cells: []proto.CarvedCell{cell}}}); again != nil {
		t.Errorf("the same carve again: draw %v", again)
	}
	if got := g.hear([]proto.Event{proto.Healed{World: proto.Grounds, Blocks: [][3]int{b}}}); len(got) == 0 || g.valley.PartAt(b[0], b[1], b[2]) != nil {
		t.Errorf("after Healed: draw %v, and the block is whole: %v", got, g.valley.PartAt(b[0], b[1], b[2]) == nil)
	}
}
