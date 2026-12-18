package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/mesh"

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

// TestTravelKeepsTheCarvedSurface: entering a world leaves the new hit
// effects connected to its carved ground, after throwing the old world's
// effects away.
func TestTravelKeepsTheCarvedSurface(t *testing.T) {
	g := fighter()
	g.thrown.Surface = g.surface // as newGame installs it
	if !g.enters(proto.Entered{World: proto.Grounds, At: g.player.Pos}) {
		t.Fatal("the new world was refused")
	}
	if g.thrown.Surface == nil {
		t.Fatal("the new world's crack rings are not connected to its carved ground")
	}
}

// TestTravelKeepsNewWorldRegrow: a remote or local link can return an
// Entered, its chunks, and a Healed made by the following server tick in
// one Events batch. Clearing the old scene must not discard that new-world
// growth.
func TestTravelKeepsNewWorldRegrow(t *testing.T) {
	g := fighter()
	carved := new(world.World)
	b := [3]int{ownX, 10, ownZ}
	carved.Set(b[0], b[1], b[2], world.Stone)
	carved.SetTopLayers(b[0], b[1], b[2], 0xFF, 0x0F)
	c := [3]int{b[0] / world.ChunkSize, b[1] / world.ChunkSize, b[2] / world.ChunkSize}
	g.hear([]proto.Event{
		proto.Entered{World: proto.Grounds, At: g.player.Pos, Chunks: 1},
		proto.Chunk{At: c, Data: carved.AppendChunk(nil, c[0], c[1], c[2])},
		proto.Healed{World: proto.Grounds, Blocks: [][3]int{b}},
	})
	s := &scene{regrow: &g.regrow, where: map[[3]int]int{}}
	s.clear() // main clears the old scene after taking the whole batch
	if !g.regrow.Growing(b) {
		t.Fatal("clearing the old scene discarded a heal from the new world")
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

// A changed chunk from the server can arrive during the player's own place
// pop. Its background mesh already contains the placed block, so it must wait
// for the pop to end or the block is drawn by both the chunk and the overlay.
func TestAPlacePopHoldsBackgroundRemeshing(t *testing.T) {
	w := new(world.World)
	cell := [3]int{40, 20, 40}
	w.Set(cell[0], cell[1], cell[2], world.Stone)
	chunk := [3]int{cell[0] / world.ChunkSize, cell[1] / world.ChunkSize, cell[2] / world.ChunkSize}

	var pops buildfx.Pops
	if !pops.Add(w, [][3]int{cell}, 10, nil) {
		t.Fatal("the place pop did not start")
	}
	s := &scene{where: map[[3]int]int{}, pops: &pops}
	s.queue([][3]int{chunk})
	s.start(w, 1)
	if s.meshing() {
		// Keep a failing version of this test from leaving its worker behind.
		for range s.again.job {
		}
		s.again.job = nil
		t.Fatal("a chunk covered by the pop started background meshing")
	}
	if s.waiting() != 0 {
		t.Fatalf("the held chunk is still in the background queue: %v", s.again.waiting)
	}
	if got := pops.Release(10 + buildfx.GrowSeconds()); len(got) != 1 || got[0] != chunk {
		t.Fatalf("when the pop ended it released %v, want %v", got, chunk)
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

// TestTwoGamesCarveAlike is the co-op check (#203): two games hear the
// same carving events from a server, one at 60 frames a second and one at
// an uneven, slower rate that takes several events at once. Whenever both
// have taken the same events and nothing grows, their worlds and the
// meshes of the carved chunks are the same; and in the end, after the
// run's heal-all, both are whole again.
func TestTwoGamesCarveAlike(t *testing.T) {
	r := carve.Tuned()
	ground := carve.NewGround(r, r.Grounds, proto.Grounds, fighter().valley, carve.Spots{}, nil)
	a, b := fighter(), fighter()
	clockA, clockB := 0.0, 0.0
	a.wall = func() float64 { return clockA }
	b.wall = func() float64 { return clockB }
	a.at.realm, b.at.realm = proto.Grounds, proto.Grounds
	type sent struct {
		at float64
		e  proto.Event
	}
	var wire []sent
	for i := 0; i < 40; i++ {
		now := 0.4 * float64(i)
		// Slams and swings round the middle, now and then on blocks that
		// are growing back.
		at := [3]float64{ownX + 0.5 + float64(i%5-2), 11, ownZ + 0.5 + float64(i%3-1)}
		move := carve.Slam
		if i%3 == 0 {
			move = carve.Swing
		}
		for _, e := range ground.Carve(now, carve.Hit{Move: move, Origin: at, Facing: 0.7 * float64(i), BlowLength: 6, BlowWidth: 3}, uint32(i)) {
			wire = append(wire, sent{now, e})
		}
		if i == 20 {
			now += 25 // a quiet time: the ground grows back
		}
		for _, e := range ground.Tick(now + 0.2) {
			wire = append(wire, sent{now + 0.2, e})
		}
	}
	end := 0.4*40 + 25
	for _, e := range ground.HealAll(end) {
		wire = append(wire, sent{end, e})
	}
	carved := 0
	for _, s := range wire {
		if _, ok := s.e.(proto.Carved); ok {
			carved++
		}
	}
	if carved < 10 {
		t.Fatalf("the server carved %d times; the check needs more", carved)
	}
	// play runs a game's frames up to a time, taking what has arrived.
	play := func(g *game, clock *float64, next *int, until float64, frame func(int) float64) {
		for k := 0; *clock < until; k++ {
			*clock = math.Min(until, *clock+frame(k))
			var got []proto.Event
			for *next < len(wire) && wire[*next].at <= *clock {
				got = append(got, wire[*next].e)
				*next++
			}
			for _, c := range g.regrown(*clock) {
				g.regrow.Drawn(c) // as the remesh does
			}
			g.hear(got)
		}
	}
	steady := func(int) float64 { return 1.0 / 60 }
	uneven := func(k int) float64 { return []float64{0.05, 0.11, 0.033, 0.2}[k%4] }
	same := func(when string) {
		t.Helper()
		for x := ownX - 12; x <= ownX+12; x++ {
			for z := ownZ - 12; z <= ownZ+12; z++ {
				ta, sa := a.valley.TopLayers(x, 10, z)
				tb, sb := b.valley.TopLayers(x, 10, z)
				if ta != tb || sa != sb {
					t.Fatalf("%s: block %d,%d is %x/%x in one game, %x/%x in the other", when, x, z, ta, sa, tb, sb)
				}
			}
		}
		c := [3]int{ownX / world.ChunkSize, 10 / world.ChunkSize, ownZ / world.ChunkSize}
		ma, mb := mesh.BuildLit(a.valley, c[0], c[1], c[2]), mesh.BuildLit(b.valley, c[0], c[1], c[2])
		if !slices.Equal(ma.Opaque.Positions, mb.Opaque.Positions) || !slices.Equal(ma.Opaque.Colors, mb.Opaque.Colors) || !slices.Equal(ma.Opaque.UVs, mb.Opaque.UVs) {
			t.Fatalf("%s: the two games draw the carved chunk differently", when)
		}
	}
	na, nb := 0, 0
	// Up to the quiet time, nothing heals: both see every carve.
	quiet := 0.4*20 + 0.1
	play(a, &clockA, &na, quiet, steady)
	play(b, &clockB, &nb, quiet, uneven)
	if a.valley.PartAt(ownX, 10, ownZ) == nil && a.valley.PartAt(ownX+1, 10, ownZ) == nil {
		t.Fatal("the middle is not carved")
	}
	same("after the first carves")
	// After the run and its heal-all, with time to grow, both are whole.
	play(a, &clockA, &na, end+2, steady)
	play(b, &clockB, &nb, end+2, uneven)
	if na != len(wire) || nb != len(wire) || a.regrow.Len() != 0 || b.regrow.Len() != 0 {
		t.Fatalf("events taken %d and %d of %d; still growing %d and %d", na, nb, len(wire), a.regrow.Len(), b.regrow.Len())
	}
	same("after the run")
	for x := ownX - 12; x <= ownX+12; x++ {
		for z := ownZ - 12; z <= ownZ+12; z++ {
			if a.valley.PartAt(x, 10, z) != nil {
				t.Fatalf("block %d,%d is still carved after the heal-all", x, z)
			}
		}
	}
}
