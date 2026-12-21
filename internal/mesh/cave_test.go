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
	l := findLamps(w, 3, 1, 3)
	if l == nil {
		t.Fatal("found no light near the chunk")
	}
	top := topSide()
	// The floor's top 2 blocks away, and 12 away.
	near := l.atFace(mid+2, floor-1, mid, top, 0, 0)
	far := l.atFace(mid+12, floor-1, mid, top, 0, 0)
	if !(near > 0.1) || far != 0 {
		t.Errorf("light 2 blocks away %v and 12 away %v: want a warm light near and none past its reach", near, far)
	}

	m := BuildLit(w, 3, 1, 3)
	var lit, dark int
	for i := 0; i < m.Opaque.VertexCount(); i++ {
		c := dayAt(&m.Opaque, i)
		r := c[0]
		switch {
		case c == glowFace:
			lit++
		case r < 100:
			dark++
		}
	}
	if lit == 0 || dark == 0 {
		t.Errorf("%d corners drawn in the ore's own light and %d dark: want both", lit, dark)
	}
	// A glowing block lights the chunk beside it too, where light can go.
	w.Set(4*n-2, floor, mid, world.Air) // the cave's last row of rock, at the wall
	w2, floor2 := cave(t)
	w2.Set(4*n-2, floor2, mid, world.Air) // a hole in the cave's wall
	w2.Set(4*n-1, floor2, mid, world.Air)
	w2.Set(4*n, floor2, mid, world.Torch) // in the chunk beside it
	if l := findLamps(w2, 3, 1, 3); l == nil || l.atFace(4*n-3, floor2-1, mid, top, 1, 1) == 0 {
		t.Error("a torch in the chunk beside lights nothing through the hole")
	}
}

// The light of a torch goes round a wall and not through it (#400).
func TestLightGoesRoundWalls(t *testing.T) {
	w, floor := cave(t)
	const n = world.ChunkSize
	const mid = 3*n + 16
	top := topSide()
	w.Set(mid, floor, mid, world.Torch)
	open := findLamps(w, 3, 1, 3).atFace(mid+4, floor-1, mid, top, 0, 0)
	// A wall 2 blocks from the torch, across the whole cave.
	for z := 3*n + 2; z < 4*n-2; z++ {
		for y := floor; y < 2*n-4; y++ {
			w.Set(mid+2, y, z, world.Stone)
		}
	}
	walled := findLamps(w, 3, 1, 3)
	if got := walled.atFace(mid+4, floor-1, mid, top, 0, 0); got != 0 {
		t.Errorf("behind a wall the torch gives %v, want 0 (open: %v)", got, open)
	}
	if got := walled.atFace(mid-1, floor-1, mid, top, 0, 0); !(got > 0.3) {
		t.Errorf("on the torch's side of the wall the light is %v", got)
	}
	// A door in the wall lets some through, less than with no wall: the
	// way round is longer.
	w.Set(mid+2, floor, mid+2, world.Air)
	w.Set(mid+2, floor+1, mid+2, world.Air)
	door := findLamps(w, 3, 1, 3).atFace(mid+4, floor-1, mid, top, 0, 0)
	if !(door > 0 && door < open) {
		t.Errorf("through a door the light is %v; want some, less than %v with no wall", door, open)
	}
	// Ember ore set deep in rock lights nothing.
	w2, _ := cave(t)
	w2.Set(mid, n/2, mid, world.EmberOre)
	if l := findLamps(w2, 3, 0, 3); l != nil && l.atFace(mid+1, n/2, mid, top, 0, 0) != 0 {
		t.Error("ember ore inside the rock lights the rock")
	}
}

// A torch and a lantern are drawn as their shapes, and glow (#400).
func TestTorchesAndLanternsHaveShapes(t *testing.T) {
	for _, b := range []world.BlockID{world.Torch, world.Lantern} {
		w := ground(t, world.Grass, 10)
		w.Set(100, 11, 100, b) // on the ground; 100 is 4 into chunk 3
		m := BuildLit(w, 100/world.ChunkSize, 0, 100/world.ChunkSize).Opaque
		var self, low, high int
		for i := 0; i < m.VertexCount(); i++ {
			x, y, z := m.Positions[3*i]-4, m.Positions[3*i+1]-11, m.Positions[3*i+2]-4
			if x < -0.01 || x > 1.01 || y < 0.01 || y > 1.01 || z < -0.01 || z > 1.01 {
				continue
			}
			if dayAt(&m, i) == glowFace {
				self++
			}
			if x > 0.2 && x < 0.8 && z > 0.2 && z < 0.8 {
				low++
			} else {
				high++
			}
		}
		if self == 0 || low == 0 || high != 0 {
			t.Errorf("%v: %d corners glow, %d in the middle of its cell and %d out at its edges; want a lit shape in the middle", b, self, low, high)
		}
		// The ground under it is still drawn, and lit by it.
		lit := false
		for i := 0; i < m.VertexCount(); i++ {
			if m.Positions[3*i+1] == 11 && m.Positions[3*i] == 6 && m.Positions[3*i+2] == 4 {
				lit = lit || m.Colors[4*i+2] > 0
			}
		}
		if !lit {
			t.Errorf("%v does not light the ground beside it", b)
		}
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
		if got := dayAt(&m, i); got == glowFace {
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
		if r := dayAt(&m, i)[0]; r > 120 {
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
		if r := dayAt(&m, i)[0]; r > 120 {
			t.Fatalf("water seen through the chipped cave wall is drawn at %d, as bright as in the open", r)
		}
	}
}

// topSide is the side that faces up.
func topSide() *side {
	for i := range sides {
		if sides[i].normal == (vec{0, 1, 0}) {
			return &sides[i]
		}
	}
	panic("no side faces up")
}

// A torch makes a warm pool of light on the ground round it that is
// clearly seen at night (#400), fades out within its reach, and barely
// shows by day.
func TestATorchMakesAPoolOfLightAtNight(t *testing.T) {
	w := ground(t, world.Grass, 10)
	w.Set(100, 11, 100, world.Torch) // 100 is 4 into chunk 3
	m := BuildLit(w, 3, 0, 3).Opaque
	// The top of the ground at local (x, 11, 4): the corner nearest x.
	at := func(x float32, hour [3]float32) [3]uint8 {
		for i := 0; i < m.VertexCount(); i++ {
			if m.Positions[3*i] == x && m.Positions[3*i+1] == 11 && m.Positions[3*i+2] == 4 {
				return Decode([3]uint8(m.Colors[i*4:i*4+3]), hour, hour)
			}
		}
		t.Fatalf("no corner of the ground at x %v", x)
		return [3]uint8{}
	}
	lum := func(c [3]uint8) float32 { return 0.3*float32(c[0]) + 0.59*float32(c[1]) + 0.11*float32(c[2]) }
	night := [3]float32{0.30, 0.36, 0.55} // about the night's sky light (daytime.json)
	near, mid, far := at(6, night), at(8, night), at(13, night)
	if lum(near) < 2*lum(far) || int(near[0]) < int(near[2])+40 || near[1] == 255 {
		t.Errorf("at night beside a torch the ground is %v, 9 blocks off %v: want a bright warm pool", near, far)
	}
	// It is a pool, with an edge: 2 blocks further out it is clearly
	// less, and it fades on to the night's own light.
	if !(lum(mid) < 0.8*lum(near) && lum(mid) > lum(far)) {
		t.Errorf("the pool has no edge: %v, then %v, then %v", near, mid, far)
	}
	if dn, df := lum(at(6, day)), lum(at(13, day)); dn > 1.35*df {
		t.Errorf("by day the ground beside a torch is %v bright, %v away: want the pool barely seen", dn, df)
	}
}

// Ground cover reads the same light as the ground under it (#400).
func TestLampsNearGiveTheLightOfACell(t *testing.T) {
	w := ground(t, world.Grass, 10)
	if got := LampsNear(w, 3, 0, 3).At(101, 11, 100); got != 0 {
		t.Fatalf("with no torch a cell has light %v", got)
	}
	w.Set(100, 11, 100, world.Torch)
	l := LampsNear(w, 3, 0, 3)
	near, far := l.At(101, 11, 100), l.At(106, 11, 100)
	if !(near > 0.5 && far < near && far > 0) || l.At(101, 10, 100) != 0 {
		t.Errorf("beside a torch %v, 6 off %v, in the ground %v", near, far, l.At(101, 10, 100))
	}
}

// Water beside a torch still shows its face there (#400): the torch hides
// almost none of it.
func TestWaterShowsItsFaceBesideATorch(t *testing.T) {
	w := ground(t, world.Stone, 10)
	w.Set(100, 11, 100, world.Water) // 100 is 4 into chunk 3
	w.Set(101, 11, 100, world.Torch)
	m := BuildLit(w, 3, 0, 3).Water
	found := false
	for i := 0; i < m.VertexCount(); i++ {
		if m.Positions[3*i] == 5 && m.Normals[3*i] == 1 {
			found = true
		}
	}
	if !found {
		t.Error("the water's face towards the torch is not drawn")
	}
}
