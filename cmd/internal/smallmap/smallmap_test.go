package smallmap

import (
	"image/color"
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
func pixel(m *Map, x, z int) color.RGBA {
	c := m.Centre()
	return m.Pixels[(z-c[1]+Side/2)*Side+(x-c[0]+Side/2)]
}

func TestTreesAreSkipped(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 80)
	// A tree: a trunk with leaves over it, on the grass.
	for y := 10; y < 16; y++ {
		w.Set(500, y, 500, world.Log)
	}
	w.Set(500, 16, 500, world.Leaves)
	w.Set(501, 15, 500, world.Leaves)
	var m Map
	if !m.Update(w, 500.5, 500.5, 0) {
		t.Fatal("the first Update did not build")
	}
	grass := Colour(world.Grass, 10, 10)
	for _, at := range [][2]int{{500, 500}, {501, 500}, {520, 480}} {
		if got := pixel(&m, at[0], at[1]); got != grass {
			t.Errorf("column %v is %v, want the grass under the tree %v", at, got, grass)
		}
	}
}

func TestTopBlockAndEmpty(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 20)
	w.Set(505, 10, 505, world.Brick) // a wall one block high on the grass
	w.Set(495, 9, 495, world.Water)
	var m Map
	m.Update(w, 500, 500, 0)
	if got := pixel(&m, 505, 505); got == pixel(&m, 504, 504) {
		t.Errorf("a brick on the grass has the grass's colour %v", got)
	}
	if got, want := pixel(&m, 495, 495), atlas.Average(world.TileWater); got != want {
		t.Errorf("water is %v, want %v", got, want)
	}
	if got := pixel(&m, 560, 560); got.A != 0 {
		t.Errorf("a column with no ground is %v, want clear", got)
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

func TestUpdateThrottles(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 80)
	var m Map
	m.Update(w, 500, 500, 0)
	if m.Update(w, 500.9, 500.2, 0) {
		t.Error("built again without moving to another column")
	}
	if m.Update(w, 501.1, 500, Every/2) {
		t.Error("built again sooner than Every after the last build")
	}
	if !m.Update(w, 501.1, 500, Every) {
		t.Error("did not build once Every had passed and the player moved a column")
	}
	if c := m.Centre(); c != [2]int{501, 500} {
		t.Errorf("centre %v, want [501 500]", c)
	}
	// Running Pad columns between two builds builds at once.
	if !m.Update(w, 501+Pad, 500, 0.001) {
		t.Error("did not build when the player slid Pad columns from the centre")
	}
}

func TestForgetRebuildsChangedBlocks(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 80)
	var m Map
	m.Update(w, 500, 500, 0)
	before := pixel(&m, 510, 510)
	w.Set(510, 10, 510, world.Stone)
	if m.Update(w, 500, 500, 0) {
		t.Fatal("built with nothing changed")
	}
	m.Forget([][3]int{{510 / world.ChunkSize, 0, 510 / world.ChunkSize}})
	if m.Update(w, 500, 500, Every/2) {
		t.Error("built again sooner than Every after the last build")
	}
	if !m.Update(w, 500, 500, Every) {
		t.Fatal("did not build after a chunk under the picture changed")
	}
	if got := pixel(&m, 510, 510); got == before {
		t.Errorf("the new stone still shows as %v", got)
	}
	// A chunk far from the picture does not make it build.
	m.Forget([][3]int{{0, 0, 0}})
	if m.Update(w, 500, 500, 1) {
		t.Error("built after a chunk far away changed")
	}
}

func TestTrimLetsGoOfFarColumns(t *testing.T) {
	w := new(world.World)
	var m Map
	m.Update(w, 300, 300, 0)
	m.Update(w, 1500, 1500, 1)
	for k := range m.cols {
		if k[0] < 1500/world.ChunkSize-4 {
			t.Fatalf("kept chunk column %v from far behind", k)
		}
	}
}

func TestEdgeOfTheWorld(t *testing.T) {
	w := new(world.World)
	var m Map
	m.Update(w, 2, 2, 0) // the picture reaches past the edge
	if got := m.Pixels[0]; got.A != 0 {
		t.Errorf("outside the world is %v, want clear", got)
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

func TestReset(t *testing.T) {
	w := new(world.World)
	var m Map
	m.Update(w, 500, 500, 0)
	m.Reset()
	if m.Built() || len(m.cols) != 0 {
		t.Error("Reset kept the picture or the columns")
	}
	if !m.Update(w, 500, 500, 0) {
		t.Error("did not build at once after Reset")
	}
}

// The world is 512 blocks tall (#368): a height past 255 is kept whole.
func TestHighGroundKeepsItsHeight(t *testing.T) {
	w := new(world.World)
	for _, y := range []int{300, world.WorldSizeY - 1} {
		w.Set(40, y, 40, world.Stone)
		var m Map
		if b, high := m.top(w, 40, 40); b != world.Stone || high != y+1 {
			t.Errorf("ground at %d reads as %v at %d, want Stone at %d", y, b, high, y+1)
		}
	}
}
