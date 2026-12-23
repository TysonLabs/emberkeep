package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// stage is a floor of stone, 32 by 32, with a wall of brick on it.
func stage() (w *world.World, cx, cy, cz int) {
	w = new(world.World)
	cx, cy, cz = 28, 2, 28
	ox, oy, oz := cx*world.ChunkSize, cy*world.ChunkSize, cz*world.ChunkSize
	for z := 0; z < world.ChunkSize; z++ {
		for x := 0; x < world.ChunkSize; x++ {
			w.Set(ox+x, oy, oz+z, world.Stone)
		}
	}
	for x := 8; x < 16; x++ {
		for y := 1; y < 5; y++ {
			w.Set(ox+x, oy+y, oz+10, world.Brick)
		}
	}
	return w, cx, cy, cz
}

// The faces of the blocks the Dresser names move to the Dressed mesh, and
// nothing else changes: drawn together, the chunk is as before.
func TestDressedBlocksFacesGoToTheirOwnMesh(t *testing.T) {
	w, cx, cy, cz := stage()
	plain := BuildLit(w, cx, cy, cz)
	if plain.Dressed.VertexCount() != 0 {
		t.Fatal("without a Dresser the Dressed mesh is not empty")
	}
	asked := 0
	m := BuildLitWith(w, cx, cy, cz, func(x, y, z int) bool {
		asked++
		if w.PartAt(x, y, z) != nil {
			t.Errorf("asked about a parted block at %d, %d, %d", x, y, z)
		}
		return w.At(x, y, z) == world.Brick
	})
	if asked == 0 {
		t.Fatal("the Dresser was not asked")
	}
	if m.Dressed.VertexCount() == 0 {
		t.Fatal("the wall's faces are not in the Dressed mesh")
	}
	// Brick and stone never join, so the faces are the same ones.
	if got, want := m.Opaque.VertexCount()+m.Dressed.VertexCount(), plain.Opaque.VertexCount(); got != want {
		t.Errorf("%d vertices in all, want %d as without a Dresser", got, want)
	}
	// The wall: 8 long, 4 high, 1 thick. Its faces hold no stone.
	if got, want := area(&m.Dressed), float64(2*8*4+2*4+8); got != want {
		t.Errorf("the Dressed mesh covers %v block faces, want %v", got, want)
	}
}

// area sums the area of a mesh's faces, in block faces.
func area(m *Mesh) float64 {
	total := 0.0
	for i := 0; i < m.VertexCount(); i += 3 {
		a, b, c := vertex(m, i), vertex(m, i+1), vertex(m, i+2)
		total += length(cross(sub(b, a), sub(c, a))) / 2
	}
	return total
}

// The Lighter gives detail the light the lit look gives a block's own
// small faces: sun in the open, none in a shadow, and the code of a face
// that glows is the one detail writes.
func TestTheLighterLightsAPointAsTheLitLookDoes(t *testing.T) {
	w, cx, cy, cz := stage()
	ox, oy, oz := float32(cx*world.ChunkSize), float32(cy*world.ChunkSize), float32(cz*world.ChunkSize)
	var light detail.Light = NewLighter(w, cx, cy, cz)
	const top = 2 // detail.Sides: +Y
	if s := sides[top].normal; s != (vec{0, 1, 0}) {
		t.Fatalf("side %d is %v, not up", top, s)
	}
	for i := range sides {
		for a := 0; a < 3; a++ {
			if float32(detail.Sides[i].Normal[a]) != sides[i].normal[a] || float32(detail.Sides[i].Right[a]) != sides[i].right[a] || float32(detail.Sides[i].Up[a]) != sides[i].up[a] {
				t.Fatalf("detail.Sides[%d] is not the mesher's side %d", i, i)
			}
		}
	}
	open := light.At([3]float32{ox + 25.5, oy + 1, oz + 25.5}, top)
	if open[1] == 0 || open[0] == 0 {
		t.Errorf("the floor in the open: light %v, want sky and sun", open)
	}
	// A roof over part of the floor, high enough that the walk to the
	// sun meets it.
	for z := 0; z < 12; z++ {
		for x := 0; x < 12; x++ {
			w.Set(int(ox)+16+x, int(oy)+4, int(oz)+16+z, world.Stone)
		}
	}
	light = NewLighter(w, cx, cy, cz)
	if under := light.At([3]float32{ox + 19.5, oy + 1, oz + 19.5}, top); under[1] != 0 {
		t.Errorf("the floor under a roof: light %v, want no sun", under)
	}
	if SelfLit() != [3]uint8(detail.SelfLit) {
		t.Errorf("the mesher's code of a face that glows is %v, and detail's %v", SelfLit(), detail.SelfLit)
	}
}
