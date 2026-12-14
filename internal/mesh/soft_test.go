package mesh

import (
	"context"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// ground returns a world with a flat layer of block b at height y, wide
// enough that its edges are far from the chunk the tests look at.
func ground(t *testing.T, b world.BlockID, y int) *world.World {
	t.Helper()
	w := new(world.World)
	for x := 64; x < 192; x++ {
		for z := 64; z < 192; z++ {
			if !w.Set(x, y, z, b) {
				t.Fatal("the test ground is outside the world")
			}
		}
	}
	return w
}

func near(a, b vec) bool {
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > 1e-5 {
			return false
		}
	}
	return true
}

func TestSoftLeavesFlatGroundFlat(t *testing.T) {
	w := ground(t, world.Grass, 10)
	m := BuildSoft(w, 3, 0, 3).Opaque
	if m.VertexCount() != BuildFaces(t, w)*vertsPerFace {
		t.Fatalf("soft gave %d vertices, blocky gave %d faces", m.VertexCount(), BuildFaces(t, w))
	}
	for i := 0; i < m.VertexCount(); i++ {
		v := vertex(&m, i)
		if v[1] != 10 && v[1] != 11 {
			t.Fatalf("vertex %d is at height %v, want the layer's top or bottom", i, v[1])
		}
		if v[0] != float32(math.Round(float64(v[0]))) || v[2] != float32(math.Round(float64(v[2]))) {
			t.Fatalf("vertex %d has left the grid: %v", i, v)
		}
	}
}

// BuildFaces counts the faces the blocky mesher gives for the test chunk.
func BuildFaces(t *testing.T, w *world.World) int {
	t.Helper()
	m := Build(w, 3, 0, 3).Opaque
	return faces(&m)
}

func TestSoftTurnsAStepIntoASlope(t *testing.T) {
	w := ground(t, world.Dirt, 10)
	for x := 112; x < 192; x++ {
		for z := 64; z < 192; z++ {
			w.Set(x, 11, z, world.Dirt)
		}
	}
	// The top edge of the step moves down and in; its foot moves up and out.
	top := cornerOf(w, 112, 12, 120, true)
	foot := cornerOf(w, 112, 11, 120, true)
	if !top.moved || !near(top.pos, vec{112.25, 11.75, 120}) {
		t.Errorf("the top edge is at %v, want (112.25, 11.75, 120)", top.pos)
	}
	if !foot.moved || !near(foot.pos, vec{111.75, 11.25, 120}) {
		t.Errorf("the foot is at %v, want (111.75, 11.25, 120)", foot.pos)
	}
	// Away from the step nothing moves.
	if c := cornerOf(w, 100, 11, 120, true); c.moved {
		t.Errorf("a corner on flat ground moved to %v", c.pos)
	}

	// The sloping face is grass-topped ground, not the side of a block, so
	// its triangles point mostly upwards.
	m := BuildSoft(w, 3, 0, 3).Opaque
	sloped := 0
	for i := 0; i < m.VertexCount(); i += 3 {
		n := vec{m.Normals[i*3], m.Normals[i*3+1], m.Normals[i*3+2]}
		if n[1] > 0.3 && n[1] < 0.99 {
			sloped++
		}
		for a := 0; a < 3; a++ {
			if math.IsNaN(float64(n[a])) {
				t.Fatalf("triangle %d has a normal that is not a number", i/3)
			}
		}
	}
	if sloped == 0 {
		t.Error("the step gave no sloping triangles")
	}
}

func TestSoftKeepsBuiltBlocksSharp(t *testing.T) {
	for _, tc := range []struct {
		b     world.BlockID
		moves bool
	}{
		{world.Dirt, true}, {world.Stone, true}, {world.Sand, true}, {world.Grass, true}, {world.Leaves, true},
		{world.Brick, false}, {world.Planks, false}, {world.Log, false}, {world.BlockID(250), false},
	} {
		w := ground(t, world.Grass, 10)
		w.Set(112, 11, 112, tc.b)
		// A top corner of the lone block, and the ground corner under it.
		for _, y := range []int{12, 11} {
			if c := cornerOf(w, 112, y, 112, true); c.moved != tc.moves {
				t.Errorf("block %d: the corner at height %d moved = %v, want %v", tc.b, y, c.moved, tc.moves)
			}
		}
	}
}

func TestSoftCastsShadows(t *testing.T) {
	w := ground(t, world.Grass, 10)
	for x := 100; x < 125; x++ {
		for z := 100; z < 125; z++ {
			w.Set(x, 20, z, world.Stone) // a roof, high over the ground
		}
	}
	under, open := cornerOf(w, 112, 11, 112, true), cornerOf(w, 150, 11, 150, true)
	if under.light != 0 {
		t.Errorf("under the roof the light is %v, want 0", under.light)
	}
	if open.light != 1 {
		t.Errorf("in the open the light is %v, want 1", open.light)
	}
	_, shade := SoftTop(w, 112, 10, 112, true)
	height, sunny := SoftTop(w, 150, 10, 150, true)
	if height != 11 {
		t.Errorf("the top of flat ground is at %v, want 11", height)
	}
	for ch := range sunny {
		if !(shade[ch] < sunny[ch]*0.75) {
			t.Errorf("channel %d: shade %v is not clearly darker than sun %v", ch, shade[ch], sunny[ch])
		}
		if !(sunny[ch] > 0.8 && sunny[ch] <= 1.1) {
			t.Errorf("channel %d: sunlit ground is %v, want about full brightness", ch, sunny[ch])
		}
	}
	// A single step up towards the sun is a slope, and does not shade its
	// own foot.
	w = ground(t, world.Grass, 10)
	for x := 112; x < 192; x++ {
		for z := 112; z < 192; z++ {
			w.Set(x, 11, z, world.Grass)
		}
	}
	if c := cornerOf(w, 112, 11, 150, true); c.light != 1 {
		t.Errorf("the foot of a single step is in shadow")
	}
	// The same holds for one row of built blocks, which stays a sharp step.
	w = ground(t, world.Grass, 10)
	for z := 100; z < 125; z++ {
		w.Set(112, 11, z, world.Brick)
	}
	if c := cornerOf(w, 112, 11, 112, true); c.light != 1 {
		t.Errorf("the foot of one row of bricks is in shadow")
	}
}

func TestSoftDoesNotCurlTheGroundAtTheWorldsEdge(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 40; x++ {
		for z := 0; z < 40; z++ {
			w.Set(x, 10, z, world.Grass)
		}
	}
	for _, p := range [][3]int{{0, 11, 20}, {20, 11, 0}, {0, 11, 0}} {
		if c := cornerOf(w, p[0], p[1], p[2], true); c.moved {
			t.Errorf("the corner at %v on the world's edge moved to %v", p, c.pos)
		}
	}
}

func TestSoftDarkensNooks(t *testing.T) {
	w := ground(t, world.Grass, 10)
	for y := 11; y < 16; y++ {
		for z := 100; z < 125; z++ {
			w.Set(112, y, z, world.Brick) // a wall
		}
	}
	foot, open := cornerOf(w, 112, 11, 112, true), cornerOf(w, 105, 11, 112, true)
	if !(foot.dark < open.dark) || open.dark != 1 {
		t.Errorf("at the foot of a wall dark is %v and in the open %v: want the foot darker and the open 1", foot.dark, open.dark)
	}
}

func TestSoftChunksMeetAtTheirBorders(t *testing.T) {
	// A step that runs along a chunk border: both chunks must put the
	// corners they share in the same place, or there is a crack.
	w := ground(t, world.Grass, 10)
	for x := 128; x < 192; x++ {
		for z := 64; z < 192; z++ {
			w.Set(x, 11, z, world.Grass)
		}
	}
	at := func(cx int) map[vec]bool {
		m := BuildSoft(w, cx, 0, 3).Opaque
		set := make(map[vec]bool)
		for i := 0; i < m.VertexCount(); i++ {
			v := vertex(&m, i)
			v[0] += float32(cx * cs)
			v[2] += float32(3 * cs)
			set[v] = true
		}
		return set
	}
	west, east := at(3), at(4)
	shared := 0
	for v := range west {
		if v[0] > 127.5 && v[2] > 100 && v[2] < 120 {
			shared++
			if !east[v] {
				t.Fatalf("the west chunk has a vertex at %v that the east chunk does not", v)
			}
		}
	}
	if shared == 0 {
		t.Fatal("found no vertices on the border to compare")
	}
}

func TestSoftLeavesWaterAlone(t *testing.T) {
	w := ground(t, world.Sand, 10)
	for x := 100; x < 110; x++ {
		for z := 100; z < 110; z++ {
			w.Set(x, 11, z, world.Water)
		}
	}
	soft, blocky := BuildSoft(w, 3, 0, 3).Water, Build(w, 3, 0, 3).Water
	if soft.VertexCount() == 0 || len(soft.Positions) != len(blocky.Positions) {
		t.Fatalf("soft water has %d vertices, blocky %d", soft.VertexCount(), blocky.VertexCount())
	}
	for i := range soft.Positions {
		if soft.Positions[i] != blocky.Positions[i] {
			t.Fatalf("water position %d differs", i)
		}
	}
	for i := range soft.Colors {
		if soft.Colors[i] != blocky.Colors[i] {
			t.Fatalf("water colour %d differs", i)
		}
	}
}

func TestBuildAsyncWithUsesTheBuilder(t *testing.T) {
	w := ground(t, world.Grass, 10)
	w.Set(112, 11, 112, world.Dirt)
	want := BuildSoft(w, 3, 0, 3)
	for r := range BuildAsyncWith(context.Background(), w, [][3]int{{3, 0, 3}}, 2, BuildSoft) {
		if len(r.Mesh.Opaque.Positions) != len(want.Opaque.Positions) {
			t.Fatalf("got %d positions, want %d", len(r.Mesh.Opaque.Positions), len(want.Opaque.Positions))
		}
		for i, p := range want.Opaque.Positions {
			if r.Mesh.Opaque.Positions[i] != p {
				t.Fatalf("position %d differs from BuildSoft", i)
			}
		}
		return
	}
	t.Fatal("no result")
}

func TestLitKeepsEveryBlockACube(t *testing.T) {
	w := ground(t, world.Dirt, 10)
	for x := 112; x < 192; x++ {
		for z := 64; z < 192; z++ {
			w.Set(x, 11, z, world.Dirt)
		}
	}
	lit, blocky := BuildLit(w, 3, 0, 3).Opaque, Build(w, 3, 0, 3).Opaque
	if len(lit.Positions) != len(blocky.Positions) {
		t.Fatalf("lit has %d positions, blocky %d", len(lit.Positions), len(blocky.Positions))
	}
	seen := make(map[vec]bool)
	for i := 0; i < blocky.VertexCount(); i++ {
		seen[vertex(&blocky, i)] = true
	}
	for i := 0; i < lit.VertexCount(); i++ {
		if v := vertex(&lit, i); !seen[v] {
			t.Fatalf("lit has a vertex at %v that the blocky mesh does not", v)
		}
	}
	// It is lit, all the same: the wall of the step that faces away from
	// the sun is darker than the open top.
	if c := cornerOf(w, 112, 12, 120, false); c.moved {
		t.Error("a corner moved")
	}
	bright, dim := uint8(0), uint8(255)
	for i := 0; i < lit.VertexCount(); i++ {
		bright, dim = max(bright, lit.Colors[i*4]), min(dim, lit.Colors[i*4])
	}
	if !(int(bright)-int(dim) > 60) {
		t.Errorf("the brightest red is %d and the darkest %d: want clear light and shade", bright, dim)
	}
}
