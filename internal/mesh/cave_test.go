package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// cave makes a block of rock, the chunks from (2, 1, 2) to (4, 2, 4) with
// chunk (3, 1, 3) carved hollow but for a floor, a cave under 40 blocks of
// rock (#368). It returns the world and the floor's height.
func cave(t *testing.T) (*world.World, int) {
	t.Helper()
	w := new(world.World)
	for cx := 2; cx <= 4; cx++ {
		for cy := 0; cy <= 2; cy++ {
			for cz := 2; cz <= 4; cz++ {
				w.FillChunk(cx, cy, cz, world.Stone)
			}
		}
	}
	const n = world.ChunkSize
	floor := n + 4
	for x := 3*n + 2; x < 4*n-2; x++ {
		for z := 3*n + 2; z < 4*n-2; z++ {
			for y := floor; y < 2*n-4; y++ {
				w.Set(x, y, z, world.Air)
			}
		}
	}
	return w, floor
}

func TestDeepUnderRockItIsDark(t *testing.T) {
	w, floor := cave(t)
	const mid = 3*world.ChunkSize + 16
	if c := cornerOf(w, mid, floor, mid); c.dark != 1 || c.sun != 0 {
		t.Errorf("on a cave's floor under 40 blocks of rock: dark %v, sun %v; want 1 and 0", c.dark, c.sun)
	}
	if d := Darkness(w, mid, float64(floor)+1, mid); d != 1 {
		t.Errorf("Darkness in the cave is %v, want 1", d)
	}
	if s := SunAt(w, mid, float64(floor)+1, mid); s != 0 {
		t.Errorf("SunAt in the cave is %v, want 0", s)
	}
	// A cave is dark, but not black.
	cave := TopLight(w, mid, floor-1, mid)
	open := TopLight(ground(t, world.Stone, 10), 150, 10, 150)
	for ch := range cave {
		if !(cave[ch] > 10 && float32(cave[ch]) < float32(open[ch])*0.4) {
			t.Errorf("channel %d: a cave's floor is %d and open ground %d: want the cave dark, not black", ch, cave[ch], open[ch])
		}
	}

	// Under a roof, or a canopy, as thick as coverFrom, it is not dark.
	w = ground(t, world.Grass, 10)
	for x := 100; x < 125; x++ {
		for z := 100; z < 125; z++ {
			for y := 20; y < 20+coverFrom; y++ {
				w.Set(x, y, z, world.Leaves)
			}
		}
	}
	if c := cornerOf(w, 112, 11, 112); c.dark != 0 {
		t.Errorf("under %d blocks of canopy it is %v dark, want 0", coverFrom, c.dark)
	}
	if d := Darkness(w, 112, 11, 112); d != 0 {
		t.Errorf("Darkness under the canopy is %v, want 0", d)
	}
}

func TestEmberOreGlows(t *testing.T) {
	w, floor := cave(t)
	const n = world.ChunkSize
	const mid = 3*n + 16
	w.Set(mid, floor, mid, world.EmberOre) // on the floor
	if got := w.Chunk(3, 1, 3).Glowing(); got != 1 {
		t.Fatalf("the chunk has %d glowing blocks, want 1", got)
	}
	l := &lighter{w: w, ox: 3 * n, oy: n, oz: 3 * n}
	l.findGlows(3, 1, 3)
	if len(l.glows) != 1 {
		t.Fatalf("found %d glowing blocks near the chunk, want 1", len(l.glows))
	}
	up := vec{0, 1, 0}
	near := l.glowAt(vec{mid + 2, float32(floor), mid}, up)
	far := l.glowAt(vec{mid + 12, float32(floor), mid}, up)
	if !(near[0] > 0.1 && near[0] > near[2]) || far != (vec{}) {
		t.Errorf("glow 2 blocks away %v and 12 away %v: want a warm light near and none past its reach", near, far)
	}

	m := BuildLit(w, 3, 1, 3)
	var lit, dark int
	for i := 0; i < m.Opaque.VertexCount(); i++ {
		r := m.Opaque.Colors[i*4]
		switch {
		case r == glowFace[0]:
			lit++
		case r < 100:
			dark++
		}
	}
	if lit == 0 || dark == 0 {
		t.Errorf("%d corners drawn in the ore's own light and %d dark: want both", lit, dark)
	}
	// A glowing block lights the chunk beside it too.
	w.Set(4*n, floor, mid, world.EmberOre)
	l = &lighter{w: w, ox: 3 * n, oy: n, oz: 3 * n}
	l.findGlows(3, 1, 3)
	if len(l.glows) != 2 {
		t.Errorf("found %d glowing blocks near the chunk, want 2 (one in the chunk beside it)", len(l.glows))
	}
}

func TestChippedEmberOreStillGlows(t *testing.T) {
	w, floor := cave(t)
	const mid = 3*world.ChunkSize + 16
	w.Set(mid, floor, mid, world.EmberOre)
	w.Carve(mid, floor, mid, func(sx, sy, _ int) bool {
		return sx == 0 && sy == world.Parts-1
	})
	m := BuildLit(w, 3, 1, 3).Opaque
	lit := 0
	for i := 0; i < m.VertexCount(); i++ {
		if got := [3]uint8{m.Colors[i*4], m.Colors[i*4+1], m.Colors[i*4+2]}; got == glowFace {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("the chipped ember ore has no faces drawn in its own light")
	}
}

func TestWaterInACaveIsDark(t *testing.T) {
	w, floor := cave(t)
	const mid = 3*world.ChunkSize + 16
	for x := mid - 3; x < mid+3; x++ {
		for z := mid - 3; z < mid+3; z++ {
			w.Set(x, floor-1, z, world.Water)
		}
	}
	m := BuildLit(w, 3, 1, 3).Water
	if m.VertexCount() == 0 {
		t.Fatal("no water drawn")
	}
	for i := 0; i < m.VertexCount(); i++ {
		if r := m.Colors[i*4]; r > 120 {
			t.Fatalf("water in the cave is drawn at %d, as bright as in the open", r)
		}
	}
}

func TestWaterSeenThroughAChippedCaveWallIsDark(t *testing.T) {
	w, floor := cave(t)
	const mid = 3*world.ChunkSize + 16
	w.Set(mid, floor, mid, world.Water)
	w.Set(mid+1, floor, mid, world.Stone)
	// Chip the face of the wall beside the water. Its holes are drawn by
	// the parted-block path, rather than as whole water faces.
	w.Carve(mid+1, floor, mid, func(sx, _, _ int) bool { return sx == 0 })
	m := BuildLit(w, 3, 1, 3).Water
	if m.VertexCount() == 0 {
		t.Fatal("no water drawn")
	}
	for i := 0; i < m.VertexCount(); i++ {
		if r := m.Colors[i*4]; r > 120 {
			t.Fatalf("water seen through the chipped cave wall is drawn at %d, as bright as in the open", r)
		}
	}
}
