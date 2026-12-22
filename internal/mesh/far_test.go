package mesh

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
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

// Only the columns an outline takes make faces, and a cell in another
// column still hides the face of its neighbour that it covers (#369 K4:
// the Keep's outline is the columns round its Crag).
func TestAnOutlineMakesFacesOnlyInItsColumns(t *testing.T) {
	w := new(world.World)
	// A slab 8 cells long and one cell high, across two halves of the box.
	for x := 0; x < 32; x++ {
		for z := 0; z < 4; z++ {
			for y := 200; y < 204; y++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	lo, hi := [3]int{0, 200, 0}, [3]int{32, 204, 4}
	west := func(x, z int) bool { return x < 16 }
	m := SilhouetteOf(w, lo, hi, 4, Outline{Columns: west})
	if m.VertexCount() == 0 {
		t.Fatal("the west half has no faces")
	}
	for i := 0; i < m.VertexCount(); i++ {
		if x := m.Positions[i*3]; x > 16 {
			t.Fatalf("vertex %d is at x %v, in the columns left out", i, x)
		}
		// No face stands at x 16, between the halves: the east half
		// hides it.
		if m.Positions[i*3] == 16 && m.Normals[i*3] == 1 {
			t.Fatalf("vertex %d is on a face the east half covers", i)
		}
	}
	all := Silhouette(w, lo, hi, 4)
	if m.VertexCount() >= all.VertexCount() {
		t.Errorf("half the slab has %d vertices, all of it %d", m.VertexCount(), all.VertexCount())
	}
}

// Blocks an outline counts as one look join into larger faces.
func TestAnOutlineCountsBlocksAsItsLook(t *testing.T) {
	w := new(world.World)
	// A wall of cells that are, in turn, mostly stone and mostly brick.
	for x := 0; x < 32; x++ {
		b := world.Stone
		if x/4%2 == 1 {
			b = world.Brick
		}
		for y := 200; y < 204; y++ {
			for z := 0; z < 4; z++ {
				w.Set(x, y, z, b)
			}
		}
	}
	lo, hi := [3]int{0, 200, 0}, [3]int{32, 204, 4}
	own := Silhouette(w, lo, hi, 4)
	one := SilhouetteOf(w, lo, hi, 4, Outline{Look: func(world.BlockID) world.BlockID { return world.Stone }})
	if one.VertexCount() != 36 {
		t.Errorf("counted as one look, the wall has %d vertices, want 6 joined faces", one.VertexCount())
	}
	if own.VertexCount() <= one.VertexCount() {
		t.Errorf("in their own looks the wall has %d vertices, as one look %d", own.VertexCount(), one.VertexCount())
	}
}

// A lit window facing out lights its cell's face, brighter the more of the
// face is lit; one behind a wall, or out of the outline's columns, does not.
func TestFarLightsAreTheLitFacesOfCells(t *testing.T) {
	w := new(world.World)
	// A wall 3 blocks thick facing +z, 16 wide and 8 high, with lit
	// windows in its face: two in the first cell, one in the second.
	for x := 0; x < 16; x++ {
		for y := 200; y < 208; y++ {
			for z := 0; z < 3; z++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	w.Set(1, 201, 2, world.LitWindow)
	w.Set(1, 202, 2, world.LitWindow)
	w.Set(5, 201, 2, world.LitWindow)
	w.Set(13, 201, 1, world.LitWindow) // inside the wall: nothing sees it
	lo, hi := [3]int{0, 200, 0}, [3]int{16, 208, 4}
	lit := func(b world.BlockID) bool { return b == world.LitWindow }
	m := FarLights(w, lo, hi, 4, Outline{}, lit, [3]uint8{200, 100, 40}, 0.25)
	if m.VertexCount() != 12 {
		t.Fatalf("the lights have %d vertices, want two squares", m.VertexCount())
	}
	// The first square is the brighter, out from the face at z 3.
	for i := 0; i < m.VertexCount(); i++ {
		if m.Normals[i*3+2] != 1 || m.Positions[i*3+2] <= 3 {
			t.Fatalf("vertex %d is at %v, facing %v", i, m.Positions[i*3:i*3+3], m.Normals[i*3:i*3+3])
		}
	}
	first, second := m.Colors[0], m.Colors[6*4]
	if first != 100 || second != 50 {
		t.Errorf("the squares' red is %d and %d, want 100 (2 of 16 blocks lit, full at 4) and 50", first, second)
	}
	// Out of the outline's columns, nothing.
	none := FarLights(w, lo, hi, 4, Outline{Columns: func(x, z int) bool { return x >= 8 }}, lit, [3]uint8{200, 100, 40}, 0.25)
	if none.VertexCount() != 0 {
		t.Errorf("the lights out of the columns have %d vertices", none.VertexCount())
	}
	// The same blocks give the same lights.
	if again := FarLights(w, lo, hi, 4, Outline{}, lit, [3]uint8{200, 100, 40}, 0.25); !reflect.DeepEqual(again, m) {
		t.Error("the same blocks gave other lights")
	}
}

// A cell takes, with Surface, the look of the blocks open to the air it
// has most of: a stone block under a slate roof one block thick is the
// slate's. Skip leaves blocks out as air, and Lit gives faces the light
// codes of the open sky and the sun.
func TestAnOutlineTakesTheLookOfItsSurfaceAndSkipsAndLights(t *testing.T) {
	// A cell of stone roofed in slate, in a block of stone round and under
	// it, so only the slate is open to the air.
	w := new(world.World)
	for x := 0; x < 12; x++ {
		for z := 0; z < 12; z++ {
			for y := 196; y < 203; y++ {
				w.Set(x, y, z, world.Stone)
			}
			w.Set(x, 203, z, world.Slate)
		}
	}
	lo, hi := [3]int{4, 200, 4}, [3]int{8, 204, 8}
	// The blocks whose tiles a mesh's faces start at.
	looks := func(m Mesh) map[world.BlockID]bool {
		u := map[world.BlockID]bool{}
		for i := 0; i < m.VertexCount(); i += vertsPerFace {
			for _, b := range []world.BlockID{world.Stone, world.Slate} {
				for _, f := range []world.Face{world.FaceTop, world.FaceSide, world.FaceBottom} {
					u0, _, _, v1 := atlas.UV(b.Tile(f))
					if m.UVs[i*2] == u0 && m.UVs[i*2+1] == v1 {
						u[b] = true
					}
				}
			}
		}
		return u
	}
	if got := looks(Silhouette(w, lo, hi, 4)); !got[world.Stone] || got[world.Slate] {
		t.Errorf("by all its blocks the cell looks %v, want stone", got)
	}
	surface := SilhouetteOf(w, lo, hi, 4, Outline{Surface: true})
	if got := looks(surface); !got[world.Slate] || got[world.Stone] {
		t.Errorf("by its surface the cell looks %v, want slate", got)
	}
	skipped := SilhouetteOf(w, lo, hi, 4, Outline{Skip: func(x, y, z int, b world.BlockID) bool { return y >= 201 }})
	if skipped.VertexCount() != 0 {
		t.Errorf("with three quarters of it skipped the cell has %d vertices, want none", skipped.VertexCount())
	}
	lit := SilhouetteOf(w, lo, hi, 4, Outline{Lit: true})
	for i := 0; i < lit.VertexCount(); i++ {
		up := lit.Normals[i*3+1]
		c := lit.Colors[i*4 : i*4+3]
		if want := code(farSky*patch(6, 6), facing(vec{lit.Normals[i*3], up, lit.Normals[i*3+2]})*patch(6, 6), 0); c[2] != 0 || c[0] == 0 || up > 0.5 && c[1] <= want[1]/2 {
			t.Fatalf("a lit face with normal y %v has colour %v, want sky and sun light codes like %v", up, c, want)
		}
	}
}

// Rounds are smooth: a cone comes to its point, every side faces out from
// its axis (and up, on a cone), counter-clockwise seen from outside.
func TestRoundsFaceOutAndConesComeToAPoint(t *testing.T) {
	m := Rounds([]Round{
		{X: 10, Z: 10, Radius: 20, Top: 20, Low: 0, High: 50, Block: world.Stone},
		{X: 10, Z: 10, Radius: 22, Top: 0, Low: 50, High: 90, Block: world.Slate},
	}, [3]float64{})
	if m.VertexCount() == 0 {
		t.Fatal("no faces")
	}
	top := float32(0)
	for i := 0; i < m.VertexCount(); i += 3 {
		p := [3]vec{vertex(&m, i), vertex(&m, i+1), vertex(&m, i+2)}
		for _, q := range p {
			top = max(top, q[1])
		}
		n := vec{m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2]}
		// The winding's normal agrees with the face's.
		c := cross(sub(p[1], p[0]), sub(p[2], p[0]))
		if c[0]*n[0]+c[1]*n[1]+c[2]*n[2] <= 0 {
			t.Fatalf("triangle %d winds against its normal %v", i/3, n)
		}
		if n[1] > -0.5 {
			// A side: out from the axis.
			mid := vec{(p[0][0]+p[1][0]+p[2][0])/3 - 10, 0, (p[0][2]+p[1][2]+p[2][2])/3 - 10}
			if mid[0]*n[0]+mid[2]*n[2] <= 0 {
				t.Fatalf("a side at %v faces in (%v)", mid, n)
			}
		}
	}
	if top != 90 {
		t.Errorf("the cone's point is at %v, want 90", top)
	}
}

// A panel faces out along its way, counter-clockwise seen from outside,
// as wide and tall as it says; a lit window glows at every hour.
func TestPanelsFaceOut(t *testing.T) {
	m := Panels([]Panel{
		{X: 5, Z: 0, Out: [2]float64{1, 0}, Wide: 4, Low: 10, High: 30, Block: world.Banner},
		{X: 0, Z: -5, Out: [2]float64{0, -1}, Wide: 2, Low: 10, High: 15, Block: world.LitWindow},
	}, [3]float64{})
	if m.VertexCount() != 12 {
		t.Fatalf("%d vertices, want two faces", m.VertexCount())
	}
	for i := 0; i < 12; i += 3 {
		p := [3]vec{vertex(&m, i), vertex(&m, i+1), vertex(&m, i+2)}
		n := vec{m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2]}
		if c := cross(sub(p[1], p[0]), sub(p[2], p[0])); c[0]*n[0]+c[1]*n[1]+c[2]*n[2] <= 0 {
			t.Fatalf("triangle %d winds against its normal %v", i/3, n)
		}
	}
	if c := [3]uint8(m.Colors[6*4 : 6*4+3]); c != selfLit {
		t.Errorf("the lit window's colour is %v, want it to glow (%v)", c, selfLit)
	}
	if lo, hi := m.Positions[1], m.Positions[2*3+1]; lo != 10 || hi != 30 {
		t.Errorf("the banner runs from %v to %v, want 10 to 30", lo, hi)
	}
}

// A round cut to a far piece's box keeps only its part in the box, its
// radius taken at the cut; one wholly outside is gone.
func TestARoundIsClippedToItsBox(t *testing.T) {
	cone := Round{Radius: 10, Top: 0, Low: 200, High: 240}
	c, ok := cone.Clip(220, 512)
	if !ok || c.Low != 220 || c.Radius != 5 || c.High != 240 || c.Top != 0 {
		t.Errorf("the cone cut at 220 is %+v (%v), want from 220 at radius 5", c, ok)
	}
	if _, ok := cone.Clip(240, 512); ok {
		t.Error("a cone under the box is kept")
	}
	if c, ok := cone.Clip(0, 230); !ok || c.High != 230 || c.Top != 2.5 {
		t.Errorf("the cone cut at 230 is %+v, want up to 230 at radius 2.5", c)
	}
}

// With Fill, a room closed at the size of a cell makes no faces inside
// it, and one open to the air still does (K4, after K6 hollowed the
// Keep's towers and halls).
func TestAnOutlineFillsClosedRooms(t *testing.T) {
	// A hollow box of stone, 16 blocks a side, its room 8 a side in the
	// middle, and a doorway of a whole cell when open is true.
	box := func(open bool) *world.World {
		w := new(world.World)
		for x := 0; x < 16; x++ {
			for y := 200; y < 216; y++ {
				for z := 0; z < 16; z++ {
					room := x >= 4 && x < 12 && y >= 204 && y < 212 && z >= 4 && z < 12
					door := open && x >= 4 && x < 8 && y >= 204 && y < 208 && z < 4
					if !room && !door {
						w.Set(x, y, z, world.Stone)
					}
				}
			}
		}
		return w
	}
	lo, hi := [3]int{0, 200, 0}, [3]int{16, 216, 16}
	faces := func(w *world.World, fill bool) int {
		m := SilhouetteOf(w, lo, hi, 4, Outline{Fill: fill})
		return m.VertexCount() / vertsPerFace
	}
	outside := faces(box(false), true)
	if inside := faces(box(false), false); inside <= outside {
		t.Fatalf("the closed room makes %d faces unfilled and %d filled, want fewer filled", inside, outside)
	}
	if outside != 6 {
		t.Errorf("the filled box has %d faces, want its 6 sides", outside)
	}
	if open := faces(box(true), true); open <= outside+1 {
		t.Errorf("the room with a doorway has %d faces filled, want its inside too", open)
	}
}

// A hall open through a doorway, that nobody far away sees into, makes no
// faces when Buried says so (the Keep's caverns, #433), and its cells take
// the look Buried gives.
func TestAnOutlineLeavesBuriedHallsSolid(t *testing.T) {
	// The box of TestAnOutlineFillsClosedRooms with its doorway, its room
	// hollow or not.
	box := func(hollow bool) *world.World {
		w := new(world.World)
		for x := 0; x < 16; x++ {
			for y := 200; y < 216; y++ {
				for z := 0; z < 16; z++ {
					room := hollow && x >= 4 && x < 12 && y >= 204 && y < 212 && z >= 4 && z < 12
					door := x >= 4 && x < 8 && y >= 204 && y < 208 && z < 4
					if !room && !door {
						w.Set(x, y, z, world.Stone)
					}
				}
			}
		}
		return w
	}
	lo, hi := [3]int{0, 200, 0}, [3]int{16, 216, 16}
	buried := func(x, y, z int) (world.BlockID, bool) {
		return world.Stone, x >= 4 && x < 12 && y >= 204 && y < 212 && z >= 4 && z < 12
	}
	faces := func(w *world.World, b func(x, y, z int) (world.BlockID, bool)) int {
		m := SilhouetteOf(w, lo, hi, 4, Outline{Fill: true, Buried: b})
		return m.VertexCount() / vertsPerFace
	}
	solid, hollow := faces(box(false), nil), faces(box(true), nil)
	if got := faces(box(true), buried); got != solid || got >= hollow {
		t.Errorf("the buried hall makes %d faces, want %d as if solid (%d hollow)", got, solid, hollow)
	}
}
