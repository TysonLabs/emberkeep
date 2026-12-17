package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/carve"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// TestTheGameTakesCarving: a Carved of the world the game is in changes its
// copy and names the chunks to draw again, the one beside a block on a
// chunk's edge too; after a Healed the blocks grow back, and are whole
// when they have grown; a carve of another world changes nothing.
func TestTheGameTakesCarving(t *testing.T) {
	g := fighter()
	now := 100.0
	g.wall = func() float64 { return now }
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
	// Healed: the block grows back, and is made whole only when it has.
	if got := g.hear([]proto.Event{proto.Healed{World: proto.Grounds, Blocks: [][3]int{b}}}); got != nil || g.valley.PartAt(b[0], b[1], b[2]) == nil || !g.regrow.Growing(b) {
		t.Fatalf("after Healed: draw %v, the block is whole at once: %v, growing: %v", got, g.valley.PartAt(b[0], b[1], b[2]) == nil, g.regrow.Growing(b))
	}
	grow := carve.Tuned().Regrow.GrowMs / 1000
	now += grow / 2
	if got := g.regrown(now); got != nil || g.valley.PartAt(b[0], b[1], b[2]) == nil {
		t.Errorf("half way: draw %v, and the block is whole: %v", got, g.valley.PartAt(b[0], b[1], b[2]) == nil)
	}
	now += grow / 2
	if got := g.regrown(now); len(got) == 0 || got[0] != own || g.valley.PartAt(b[0], b[1], b[2]) != nil {
		t.Errorf("grown: draw %v, and the block is whole: %v", got, g.valley.PartAt(b[0], b[1], b[2]) == nil)
	}
}

// TestACarveStopsTheGroundGrowingBack: the server carves a block that is
// growing back. The block is as the carve says, and does not become whole
// when the growing would have ended.
func TestACarveStopsTheGroundGrowingBack(t *testing.T) {
	g := fighter()
	now := 5.0
	g.wall = func() float64 { return now }
	g.at.realm = proto.Grounds
	b := [3]int{ownX, 10, ownZ}
	cell := proto.CarvedCell{Block: b, Top: 0xFF, Second: 0x0F}
	g.hear([]proto.Event{proto.Carved{World: proto.Grounds, Cells: []proto.CarvedCell{cell}}})
	g.hear([]proto.Event{proto.Healed{World: proto.Grounds, Blocks: [][3]int{b}}})
	now += 0.3
	again := proto.CarvedCell{Block: b, Top: 0xFFFF, Second: 0xFF}
	g.hear([]proto.Event{proto.Carved{World: proto.Grounds, Cells: []proto.CarvedCell{again}}})
	now += 10
	g.regrown(now)
	if top, second := g.valley.TopLayers(b[0], b[1], b[2]); top != again.Top || second != again.Second || g.regrow.Growing(b) {
		t.Errorf("the block's top is %x, %x, growing %v: want the second carve", top, second, g.regrow.Growing(b))
	}
}

// TestChangedChunksAreMeshedInTheBackground: chunks the server changes
// wait their turn once each, at most remeshPerFrame of them are meshed at
// a time, and the game takes what the server says only while none are
// being meshed. A forgotten world's meshes are dropped.
func TestChangedChunksAreMeshedInTheBackground(t *testing.T) {
	defer impact.SetQuality(impact.CurrentQuality())
	impact.SetQuality(impact.High)
	if remeshPerFrame() != 2 {
		t.Errorf("on High, %d chunks a frame", remeshPerFrame())
	}
	impact.SetQuality(impact.Low)
	if remeshPerFrame() != 1 {
		t.Errorf("on Low, %d chunks a frame", remeshPerFrame())
	}
	impact.SetQuality(impact.High)

	// Chunks of air mesh to nothing, which needs no graphics card.
	w := new(world.World)
	s := &scene{where: map[[3]int]int{}}
	a, b, c := [3]int{0, 5, 0}, [3]int{1, 5, 0}, [3]int{2, 5, 0}
	s.queue([][3]int{a, b, a})
	s.queue([][3]int{c, b})
	if s.waiting() != 3 {
		t.Fatalf("%d chunks waiting, want 3: each once", s.waiting())
	}
	s.start(w, remeshPerFrame())
	if !s.meshing() || s.waiting() != 1 {
		t.Fatalf("meshing %v with %d waiting, want 2 being meshed and 1 waiting", s.meshing(), s.waiting())
	}
	s.start(w, remeshPerFrame()) // one job at a time
	if s.waiting() != 1 {
		t.Errorf("a second job started")
	}
	s.settle()
	if s.meshing() {
		t.Fatal("still meshing after settle")
	}
	s.start(w, remeshPerFrame())
	s.forgetMeshing()
	if !s.meshing() || s.waiting() != 0 || !s.again.stale {
		t.Errorf("forgotten: meshing %v, %d waiting, stale %v", s.meshing(), s.waiting(), s.again.stale)
	}
	for s.meshing() {
		s.collect()
	}
	if s.again.stale {
		t.Error("the next job's meshes would be dropped too")
	}
}

// TestTheCrackRingLiesInTheCrater: the ground's top is lower where it is
// carved, one eighth for each layer, and counts as carved until it starts
// to grow back.
func TestTheCrackRingLiesInTheCrater(t *testing.T) {
	g := fighter()
	g.wall = func() float64 { return 1 }
	g.at.realm = proto.Grounds
	b := [3]int{ownX, 10, ownZ}
	// Column (0, 0) two layers down, (1, 0) one, the rest whole.
	g.hear([]proto.Event{proto.Carved{World: proto.Grounds, Cells: []proto.CarvedCell{{Block: b, Top: 0b11, Second: 0b01}}}})
	x, z := float64(b[0]), float64(b[2])
	for _, c := range []struct {
		dx, want float64
	}{{0.05, 10.75}, {0.2, 10.875}, {0.6, 11}} {
		if y, carved := g.surface(x+c.dx, 11, z+0.05); y != c.want || !carved {
			t.Errorf("at %v the ground is at %v, carved %v; want %v", c.dx, y, carved, c.want)
		}
	}
	if y, carved := g.surface(x+1.5, 11, z); y != 11 || carved {
		t.Errorf("whole ground: %v, carved %v", y, carved)
	}
	g.hear([]proto.Event{proto.Healed{World: proto.Grounds, Blocks: [][3]int{b}}})
	if _, carved := g.surface(x+0.05, 11, z+0.05); carved {
		t.Error("ground growing back still counts as carved")
	}
}
