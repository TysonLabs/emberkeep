package mesh

import (
	"context"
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

// hills adds some steps, a pillar and a roof to the ground, inside chunk
// (3, 0, 3) and across its east border.
func hills(w *world.World) {
	for x := 112; x < 140; x++ {
		for z := 100; z < 120; z++ {
			w.Set(x, 11, z, world.Dirt)
		}
	}
	for y := 11; y < 18; y++ {
		w.Set(104, y, 104, world.Log)
	}
	for x := 98; x < 110; x++ {
		for z := 98; z < 110; z++ {
			w.Set(x, 18, z, world.Leaves)
		}
	}
	w.Set(120, 12, 110, world.Water)
}

func TestLitDrawsTheSameCubesAsBuild(t *testing.T) {
	// The looks join different faces, as their light differs, so the cubes
	// are compared face by face (TestJoinedFacesLookTheSame covers joining).
	unjoined(t)
	w := ground(t, world.Grass, 10)
	hills(w)
	for _, c := range [][3]int{{3, 0, 3}, {4, 0, 3}} {
		lit, plain := BuildLit(w, c[0], c[1], c[2]), Build(w, c[0], c[1], c[2])
		for name, pair := range map[string][2]*Mesh{"opaque": {&lit.Opaque, &plain.Opaque}, "water": {&lit.Water, &plain.Water}} {
			a, b := pair[0], pair[1]
			checkShape(t, a)
			if (a.VertexCount() == 0 && c[0] == 3) || len(a.Positions) != len(b.Positions) {
				t.Fatalf("chunk %v %s: lit has %d vertices, plain %d", c, name, a.VertexCount(), b.VertexCount())
			}
			for i := range a.Positions {
				if a.Positions[i] != b.Positions[i] {
					t.Fatalf("chunk %v %s: position %d differs", c, name, i)
				}
			}
			for i := range a.UVs {
				if a.UVs[i] != b.UVs[i] {
					t.Fatalf("chunk %v %s: texture coordinate %d differs", c, name, i)
				}
			}
			for i := range a.Normals {
				if a.Normals[i] != b.Normals[i] {
					t.Fatalf("chunk %v %s: normal %d differs", c, name, i)
				}
			}
		}
		// Water is not lit: by day it is as Build makes it, within a
		// step of rounding, and as see-through.
		for i := 0; i < lit.Water.VertexCount(); i++ {
			got, want := dayAt(&lit.Water, i), [3]uint8(plain.Water.Colors[i*4:i*4+3])
			for ch := range got {
				if d := int(got[ch]) - int(want[ch]); d < -3 || d > 3 {
					t.Fatalf("chunk %v: water colour %d is %v by day, want %v", c, i, got, want)
				}
			}
			if lit.Water.Colors[i*4+3] != plain.Water.Colors[i*4+3] {
				t.Fatalf("chunk %v: water alpha %d differs", c, i)
			}
		}
	}
}

func TestLitCastsShadows(t *testing.T) {
	w := ground(t, world.Grass, 10)
	for x := 100; x < 125; x++ {
		for z := 100; z < 125; z++ {
			w.Set(x, 20, z, world.Stone) // a roof, high over the ground
		}
	}
	under, open := cornerOf(w, 112, 11, 112), cornerOf(w, 150, 11, 150)
	if under.sun != 0 || open.sun != 1 {
		t.Errorf("sun under the roof %v and in the open %v, want 0 and 1", under.sun, open.sun)
	}
	shade, sunny := TopLight(w, 112, 10, 112), TopLight(w, 150, 10, 150)
	for ch := range sunny {
		if !(float32(shade[ch]) < float32(sunny[ch])*0.75) {
			t.Errorf("channel %d: shade %d is not clearly darker than sun %d", ch, shade[ch], sunny[ch])
		}
		if sunny[ch] < 205 {
			t.Errorf("channel %d: sunlit ground is %d, want about full brightness", ch, sunny[ch])
		}
	}

	// A single step up towards the sun does not shade its own foot.
	w = ground(t, world.Grass, 10)
	for z := 100; z < 125; z++ {
		w.Set(112, 11, z, world.Brick)
	}
	if c := cornerOf(w, 112, 11, 112); c.sun != 1 {
		t.Error("the foot of one row of bricks is in shadow")
	}
	// Two blocks high does.
	for z := 100; z < 125; z++ {
		w.Set(112, 12, z, world.Brick)
	}
	if c := cornerOf(w, 112, 11, 112); c.sun != 0 {
		t.Error("the foot of a wall two blocks high is in the sun, on the side away from it")
	}
}

func TestLitDarkensNooks(t *testing.T) {
	w := ground(t, world.Grass, 10)
	for y := 11; y < 16; y++ {
		for z := 100; z < 125; z++ {
			w.Set(112, y, z, world.Brick) // a wall
		}
	}
	foot, open := cornerOf(w, 112, 11, 112), cornerOf(w, 105, 11, 112)
	if !(foot.sky < open.sky) || open.sky != 1 {
		t.Errorf("at the foot of a wall the sky light is %v and in the open %v: want the foot darker and the open 1", foot.sky, open.sky)
	}
}

func TestLitFacesShowLightAndShade(t *testing.T) {
	w := ground(t, world.Grass, 10)
	hills(w)
	m := BuildLit(w, 3, 0, 3).Opaque
	bright, dim := uint8(0), uint8(255)
	for i := 0; i < m.VertexCount(); i++ {
		r := dayAt(&m, i)[0]
		bright, dim = max(bright, r), min(dim, r)
		if m.Colors[i*4+3] != 255 {
			t.Fatalf("vertex %d of a solid face is see-through", i)
		}
	}
	if !(bright > 215 && dim < 110 && dim > 20) {
		t.Errorf("the brightest red is %d and the darkest %d: want clear light and shade, and nothing black", bright, dim)
	}
}

func TestLitChunksAgreeAtTheirBorders(t *testing.T) {
	// Two chunks light the corners they share from the same rule, so the
	// ground does not change shade along a chunk border.
	w := ground(t, world.Grass, 10)
	hills(w)
	top := func(cx int) map[vec][3]uint8 {
		m := BuildLit(w, cx, 0, 3).Opaque
		at := make(map[vec][3]uint8)
		for i := 0; i < m.VertexCount(); i++ {
			if m.Normals[i*3+1] != 1 {
				continue
			}
			v := vertex(&m, i)
			v[0] += float32(cx * cs)
			at[v] = [3]uint8{m.Colors[i*4], m.Colors[i*4+1], m.Colors[i*4+2]}
		}
		return at
	}
	west, east := top(3), top(4)
	shared := 0
	for v, c := range west {
		if v[0] != 128 {
			continue
		}
		// Faces that look alike are joined, and where they are joined
		// depends on the ground cover's pattern, so a corner on one side
		// need not be a corner on the other.
		other, ok := east[v]
		if !ok {
			continue
		}
		shared++
		if other != c {
			t.Fatalf("at %v the west chunk has colour %v and the east %v", v, c, other)
		}
	}
	if shared == 0 {
		t.Fatal("found no vertices on the border to compare")
	}
}

func TestLitDoesNotTreatTheWorldsEdgeAsACliff(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 40; x++ {
		for z := 0; z < 40; z++ {
			w.Set(x, 10, z, world.Grass)
			w.Set(x, 9, z, world.Dirt)
		}
	}
	inland := cornerOf(w, 20, 11, 20)
	for _, p := range [][3]int{{0, 11, 20}, {20, 11, 0}, {0, 11, 0}} {
		if c := cornerOf(w, p[0], p[1], p[2]); c != inland {
			t.Errorf("the corner at %v on the world's edge is lit as %+v, inland as %+v", p, c, inland)
		}
	}
	// A step that runs out to the edge is as dark at its foot there as it
	// is inland.
	for x := 0; x < 40; x++ {
		for z := 0; z < 20; z++ {
			w.Set(x, 11, z, world.Grass)
		}
	}
	if edge, in := cornerOf(w, 0, 11, 20), cornerOf(w, 20, 11, 20); edge != in || in.sky == 1 {
		t.Errorf("the foot of a step is lit as %+v on the edge and %+v inland: want the same, and a nook", edge, in)
	}

	// Below the world is solid: one block on the world's floor makes a
	// nook with it.
	w.Set(19, 0, 20, world.Stone)
	if c := cornerOf(w, 20, 0, 20); c.sky == 1 {
		t.Error("a corner on the world's floor is lit as if open below")
	}
}

func TestBuildAsyncWithUsesTheBuilder(t *testing.T) {
	w := ground(t, world.Grass, 10)
	hills(w)
	want := BuildLit(w, 3, 0, 3)
	for r := range BuildAsyncWith(context.Background(), w, [][3]int{{3, 0, 3}}, 2, BuildLit) {
		if len(r.Mesh.Opaque.Colors) != len(want.Opaque.Colors) {
			t.Fatalf("got %d colours, want %d", len(r.Mesh.Opaque.Colors), len(want.Opaque.Colors))
		}
		for i, c := range want.Opaque.Colors {
			if r.Mesh.Opaque.Colors[i] != c {
				t.Fatalf("colour %d differs from BuildLit", i)
			}
		}
		return
	}
	t.Fatal("no result")
}
