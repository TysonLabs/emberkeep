package smallmap

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// flat lays grass at height 10 over a square round (x, z).
func flat(w *world.World, x, z, half int) {
	for i := x - half; i < x+half; i++ {
		for j := z - half; j < z+half; j++ {
			w.Set(i, 9, j, world.Grass)
		}
	}
}

// pixel gives the picture's pixel for the column (x, z).
// at gives the top of the column (x, z), and how high it is.
func at(w *world.World, x, z int) (world.BlockID, int) {
	c := read(w, x/world.ChunkSize, z/world.ChunkSize, Skipped)
	i := (z%world.ChunkSize)*world.ChunkSize + x%world.ChunkSize
	return c.top[i], int(c.high[i])
}

func TestTheTopOfAColumn(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 20)
	for y := 10; y < 16; y++ { // a tree: a trunk with leaves over it
		w.Set(500, y, 500, world.Log)
	}
	w.Set(500, 16, 500, world.Leaves)
	w.Set(501, 15, 500, world.Leaves)
	w.Set(505, 10, 505, world.Brick)
	w.Set(40, 300, 40, world.Stone) // a height past 255 is kept whole (#368)
	w.Set(40, world.WorldSizeY-1, 41, world.Stone)
	for _, c := range []struct {
		x, z  int
		block world.BlockID
		high  int
	}{{500, 500, world.Grass, 10}, {501, 500, world.Grass, 10}, {505, 505, world.Brick, 11}, {560, 560, world.Air, 0},
		{40, 40, world.Stone, 301}, {40, 41, world.Stone, world.WorldSizeY}} {
		if b, h := at(w, c.x, c.z); b != c.block || h != c.high {
			t.Errorf("the top at %d, %d is %v at %d, want %v at %d", c.x, c.z, b, h, c.block, c.high)
		}
	}
}

func TestReliefShowsSteps(t *testing.T) {
	g := atlas.Average(world.TileGrassTop)
	if got := Colour(world.Grass, 10, 10); got != g {
		t.Errorf("flat grass %v, want %v", got, g)
	}
	up, down := Colour(world.Grass, 12, 10), Colour(world.Grass, 8, 10)
	if up.G <= g.G || down.G >= g.G {
		t.Errorf("a step up %v and down %v from %v: want lighter and darker", up, down, g)
	}
	if got := Colour(world.Grass, 40, 10); got != Colour(world.Grass, 13, 10) {
		t.Errorf("a cliff %v is not capped at reliefMost %v", got, Colour(world.Grass, 13, 10))
	}
	if got := Colour(world.Water, 12, 10); got != atlas.Average(world.TileWater) {
		t.Errorf("water with a step %v, want flat", got)
	}
}

func TestPlace(t *testing.T) {
	for _, c := range []struct {
		dx, dz, half float64
		x, z         float64
		out          bool
	}{
		{10, -20, 64, 10, -20, false},
		{64, 64, 64, 64, 64, false},
		{200, 0, 64, 64, 0, true},
		{-100, 50, 64, -64, 32, true},
		{30, -300, 60, 6, -60, true},
	} {
		x, z, out := Place(c.dx, c.dz, c.half)
		if x != c.x || z != c.z || out != c.out {
			t.Errorf("Place(%v, %v, %v) = %v, %v, %v, want %v, %v, %v", c.dx, c.dz, c.half, x, z, out, c.x, c.z, c.out)
		}
	}
}
