package mesh

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// tower stands a hollow stone tower 24 blocks across and 60 high, with a
// brick top, in an empty world, and returns the box round it.
func tower(t *testing.T) (*world.World, [3]int, [3]int) {
	t.Helper()
	w := new(world.World)
	lo := [3]int{100, 200, 100}
	for y := 0; y < 60; y++ {
		for z := 0; z < 24; z++ {
			for x := 0; x < 24; x++ {
				wall := x < 3 || x >= 21 || z < 3 || z >= 21
				b := world.Stone
				if y >= 56 {
					b, wall = world.Brick, true
				}
				if wall && !w.Set(lo[0]+x, lo[1]+y, lo[2]+z, b) {
					t.Fatal("the tower is outside the world")
				}
			}
		}
	}
	return w, lo, [3]int{lo[0] + 24, lo[1] + 60, lo[2] + 24}
}

func TestASilhouetteIsTheOutsideInCoarseCells(t *testing.T) {
	w, lo, hi := tower(t)
	m := Silhouette(w, lo, hi, 4)
	if m.VertexCount() == 0 || m.VertexCount()%6 != 0 {
		t.Fatalf("%d vertices", m.VertexCount())
	}
	// Every corner is on the grid of cells, inside the box.
	for i := 0; i < m.VertexCount(); i++ {
		for a := range 3 {
			v := m.Positions[i*3+a]
			if int(v)%4 != 0 || v < 0 || int(v) > hi[a]-lo[a] {
				t.Fatalf("vertex %d is at %v, off the cells", i, m.Positions[i*3:i*3+3])
			}
		}
	}
	// The outside is joined: four walls, a top, a bottom, and the hollow's
	// walls and floor seen from above (the hollow is 18 across, more than
	// half of each cell it covers: 4 of its 6 cells are empty). Far fewer
	// faces than the blocks' own.
	if faces := m.VertexCount() / 6; faces > 40 {
		t.Errorf("the outline has %d faces: they are not joined", faces)
	}
	own := 0
	for cy := lo[1] / world.ChunkSize; cy <= (hi[1]-1)/world.ChunkSize; cy++ {
		own += BuildLit(w, lo[0]/world.ChunkSize, cy, lo[2]/world.ChunkSize).Opaque.VertexCount() / 6
	}
	if m.VertexCount()/6*3 > own {
		t.Errorf("the outline has %d faces and the blocks' own mesh %d", m.VertexCount()/6, own)
	}
	// The same blocks give the same outline.
	if again := Silhouette(w, lo, hi, 4); !reflect.DeepEqual(again, m) {
		t.Error("the same blocks gave another outline")
	}
	// A cell less than half full is not solid: a thin pole is not drawn.
	pole := new(world.World)
	for y := 0; y < 20; y++ {
		pole.Set(10, 210+y, 10, world.Log)
	}
	if got := Silhouette(pole, [3]int{8, 208, 8}, [3]int{12, 232, 12}, 4); got.VertexCount() != 0 {
		t.Errorf("a pole one block thick has an outline of %d vertices", got.VertexCount())
	}
	if got := Silhouette(w, lo, hi, 0); got.VertexCount() != 0 {
		t.Error("cells of no size made an outline")
	}
}

func TestASilhouetteTakesTheLookOfItsMostCommonBlock(t *testing.T) {
	w, lo, hi := tower(t)
	m := Silhouette(w, lo, hi, 4)
	// The top's faces show brick, the walls' faces stone.
	top, side := false, false
	for i := 0; i < m.VertexCount(); i += 6 {
		up := m.Normals[i*3+1] == 1
		y := m.Positions[i*3+1]
		if up && y == 60 {
			top = true
		}
		if !up && m.Normals[i*3+1] == 0 && y < 40 {
			side = true
		}
	}
	if !top || !side {
		t.Errorf("the outline has a top %v and sides %v", top, side)
	}
}

// A box cut out of solid ground has no faces where its sides and bottom
// meet the ground round it: only its top is an outline.
func TestASilhouetteHasNoFacesAgainstTheGroundRoundIt(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 64; x++ {
		for z := 0; z < 64; z++ {
			for y := 190; y < 216; y++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	m := Silhouette(w, [3]int{16, 200, 16}, [3]int{48, 216, 48}, 4)
	if m.VertexCount() != 6 {
		t.Fatalf("the outline has %d vertices, want one joined top", m.VertexCount())
	}
	for i := 0; i < m.VertexCount(); i++ {
		if m.Normals[i*3+1] != 1 || m.Positions[i*3+1] != 16 {
			t.Fatalf("vertex %d is not on the top: %v", i, m.Positions[i*3:i*3+3])
		}
	}
}

// A cell of custom blocks (#297), whose IDs are past 255, takes their look.
func TestASilhouetteOfCustomBlocks(t *testing.T) {
	b, ok := world.Custom(17, 99)
	if !ok {
		t.Fatal("no custom block")
	}
	w := new(world.World)
	for x := 0; x < 4; x++ {
		for z := 0; z < 4; z++ {
			for y := 200; y < 204; y++ {
				w.Set(x, y, z, b)
			}
		}
	}
	m := Silhouette(w, [3]int{0, 200, 0}, [3]int{4, 204, 4}, 4)
	if m.VertexCount() != 36 {
		t.Fatalf("a lone cell has %d vertices, want 6 faces", m.VertexCount())
	}
}
