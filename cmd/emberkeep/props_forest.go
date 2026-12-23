package main

import (
	"math"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/detail/dress"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The floor of a wood (#459, docs/trees.md): litter, ferns, twigs, a
// stump, a fallen log, bluebells in drifts. A recipe of fine detail reads
// one block round its own and so cannot know what is overhead; ground
// cover can look up. So the floor is ground cover, made of the pieces of
// data/pieces. It is only drawn: nothing collides with it.
//
// It is drawn near the eye, with Detail at Medium or finer. It reads the
// blocks and nothing else, so it is the same on every machine, and a
// felled wood loses it.

const (
	forestReach  = 1  // patches of floor drawn each way from the eye's own: 32 to 64 blocks
	forestCanopy = 20 // how high over the grass leaves may be, in blocks, to make a floor
	forestSalt   = 60 // the first of the floor's salts for chance
)

// forest holds the patches of forest floor near the camera, each one mesh
// as wide as a patch of props. nil is none.
type forest struct {
	w       *world.World
	lib     *detail.Library
	quality func() detail.Quality
	grows   func(x, z int) bool
	patches map[[2]int]*forestPatch
	// work is the frame's shared budget (framework.go), and waiting says
	// the last draw left patches for the next.
	work    *frameWork
	waiting bool
}

// forestPatch is one patch of floor. A stale one is over blocks that
// changed: it is drawn as it was until it is sculpted again.
type forestPatch struct {
	propPatch
	stale bool
}

func newForest(w *world.World, lib *detail.Library, quality func() detail.Quality, grows func(x, z int) bool) *forest {
	return &forest{w: w, lib: lib, quality: quality, grows: grows, patches: map[[2]int]*forestPatch{}}
}

// forestThing is one piece that lies on the floor: its anchor stands on
// the block (x, y, z), off the block's middle by dx and dz blocks.
type forestThing struct {
	piece   string
	x, y, z int
	dx, dz  float32
	turn    int
}

// forestFloor finds the grass of a column that has leaves over it and
// nothing on it: where a thing of the floor may lie.
func forestFloor(w *world.World, x, z int) (y int, ok bool) {
	y, b, ok := ground(w, x, z)
	if !ok || b != world.Grass || pick(b, x, z) != nil {
		return 0, false // a tuft, a flower or a stone stands here already
	}
	for up := y + 2; up <= y+forestCanopy; up++ {
		if w.At(x, up, z) == world.Leaves {
			return y, true
		}
	}
	return 0, false
}

// forestField is a smooth field over the land, 0 to 1, with a point every
// span blocks: ferns and bluebells stand in drifts by it.
func forestField(x, z, span int, salt uint32) float32 {
	x, z = x-world.LandShift, z-world.LandShift
	split := func(v int) (int, float32) {
		i := int(math.Floor(float64(v) / float64(span)))
		t := float32(v-i*span) / float32(span)
		return i, t * t * (3 - 2*t)
	}
	ix, tx := split(x)
	iz, tz := split(z)
	a, b := landChance(ix, iz, salt), landChance(ix+1, iz, salt)
	c, d := landChance(ix, iz+1, salt), landChance(ix+1, iz+1, salt)
	return (a*(1-tx)+b*tx)*(1-tz) + (c*(1-tx)+d*tx)*tz
}

// forestAt says what lies on a column of the floor, if anything.
func forestAt(w *world.World, x, z int) (forestThing, bool) {
	r := chance(x, z, forestSalt)
	if r > 0.3 {
		return forestThing{}, false // cheaper than looking up: no sum below is more
	}
	y, ok := forestFloor(w, x, z)
	if !ok {
		return forestThing{}, false
	}
	t := forestThing{
		x: x, y: y, z: z, turn: int(chance(x, z, forestSalt+1) * 4),
		dx: (chance(x, z, forestSalt+2) - 0.5) * 0.4, dz: (chance(x, z, forestSalt+3) - 0.5) * 0.4,
	}
	kind := dress.TreesKind(x, z)
	among := func(k int, p float32) float32 {
		if kind == k {
			return p
		}
		return 0
	}
	bells := float32(0)
	if forestField(x, z, 13, forestSalt+5) > 0.7 {
		bells = 0.12
	}
	ferns := 0.004 + 0.07*max(forestField(x, z, 11, forestSalt+4)-0.4, 0)
	for _, c := range []struct {
		piece string
		p     float32
	}{
		{"trees_fallen_log", 0.012},
		{"trees_stump", 0.005},
		{"fall_nest", 0.0004},
		{"trees_sapling", 0.001},
		{"mushrooms", 0.002},
		{"trees_toadstools", 0.005},
		{"trees_glowcaps", among(2, 0.006)}, // under beeches
		{"trees_acorns", among(0, 0.010)},   // under oaks
		{"trees_twigs", 0.012},
		{"trees_fern", ferns},
		{"trees_bluebells", bells},
		{"hearthyard_leaves", 0.07},
	} {
		if r -= c.p; r >= 0 {
			continue
		}
		t.piece = c.piece
		switch c.piece {
		case "trees_fallen_log":
			// Four blocks long: every block it lies on is floor, at one
			// height, in this patch and with room over it.
			t.dx, t.dz = -0.5, 0
			along := [2]int{1, 0}
			if t.turn&1 == 1 {
				t.dx, t.dz = 0, -0.5
				along = [2]int{0, 1}
			}
			for i := -2; i < 2; i++ {
				ox, oz := x+along[0]*i, z+along[1]*i
				if ox < 0 || oz < 0 || ox/propSpan != x/propSpan || oz/propSpan != z/propSpan {
					return forestThing{}, false
				}
				if oy, ok := forestFloor(w, ox, oz); !ok || oy != y {
					return forestThing{}, false
				}
			}
		case "trees_stump":
			// It is wider than its block: it wants level ground round it, in
			// this patch.
			t.dx, t.dz = 0, 0
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if fx, fz := x+d[0], z+d[1]; fx < 0 || fz < 0 || fx/propSpan != x/propSpan || fz/propSpan != z/propSpan {
					return forestThing{}, false
				}
				if w.At(x+d[0], y, z+d[1]) == world.Air || w.At(x+d[0], y+1, z+d[1]) != world.Air {
					return forestThing{}, false
				}
			}
		}
		return t, true
	}
	return forestThing{}, false
}

// plan lists what lies on one patch of the floor.
func (f *forest) plan(px, pz int) []forestThing {
	var out []forestThing
	for z := pz * propSpan; z < (pz+1)*propSpan; z++ {
		for x := px * propSpan; x < (px+1)*propSpan; x++ {
			if f.grows != nil && !f.grows(x, z) {
				continue
			}
			if t, ok := forestAt(f.w, x, z); ok {
				out = append(out, t)
			}
		}
	}
	return out
}

// forestShade is how bright each side of a thing is, in the order of
// detail.Sides: the props' own shades (slabFaces).
var forestShade = [6]float32{0.84, 0.70, 1, 0.55, 0.78, 0.90}

// sculpt gives the vertices of what lies on a patch: three numbers of
// place and four of colour each, six vertices a face.
func (f *forest) sculpt(things []forestThing) (pos []float32, col []uint8) {
	lamps := map[[3]int]mesh.Lamps{}
	for _, t := range things {
		p := f.lib.Piece(t.piece)
		if p == nil {
			continue // TestTheForestFloorNamesPiecesThatAreThere
		}
		light := topLight(f.w, t.x, t.y, t.z)
		c := [3]int{t.x / world.ChunkSize, (t.y + 1) / world.ChunkSize, t.z / world.ChunkSize}
		l, ok := lamps[c]
		if !ok {
			l = mesh.LampsNear(f.w, c[0], c[1], c[2])
			lamps[c] = l
		}
		lamp := propAlpha(l.At(t.x, t.y+1, t.z))
		tone := 0.92 + 0.16*chance(t.x, t.z, forestSalt+6)
		pos, col = addPiece(pos, col, p, [3]float32{float32(t.x) + 0.5 + t.dx, float32(t.y + 1), float32(t.z) + 0.5 + t.dz}, t.turn, light, lamp, tone, false)
	}
	return pos, col
}

// addPiece adds a piece's faces to pos and col: its anchor stands on at,
// turned turn quarters, in the light and the share of the lamps' light
// lamp. Put out, what glows in it does not.
func addPiece(pos []float32, col []uint8, p *detail.Piece, at [3]float32, turn int, light [3]uint8, lamp uint8, tone float32, out bool) ([]float32, []uint8) {
	// The anchor voxel's middle, in blocks from the piece's corner.
	ax, az := (float32(p.Anchor[0])+0.5)*propVoxel, (float32(p.Anchor[2])+0.5)*propVoxel
	for _, q := range p.Quads(false) {
		face := detail.Quad{At: q.At, Side: q.Side, W: q.W, H: q.H}
		side := int(q.Side)
		for range turn {
			side = [6]int{4, 5, 2, 3, 1, 0}[side] // east turns to south, south to west
		}
		def := q.Mat.Def()
		shade := forestShade[side] * tone
		if def.Glow && out {
			shade *= 0.35
		}
		rgba := [4]uint8{3: lamp}
		for i, v := range def.RGB {
			rgba[i] = shadeByte(v, shade*float32(light[i])/255)
		}
		if def.Glow && !out {
			rgba = [4]uint8{def.RGB[0], def.RGB[1], def.RGB[2], propAlpha(1)}
		}
		corners := face.Corners()
		for _, i := range [6]int{0, 1, 2, 0, 2, 3} {
			vx, vz := corners[i][0]-ax, corners[i][2]-az
			for range turn {
				vx, vz = -vz, vx
			}
			pos = append(pos, at[0]+vx, at[1]+corners[i][1], at[2]+vz)
			col = append(col, rgba[:]...)
		}
	}
	return pos, col
}

// patch sculpts one patch and sends it to the graphics card.
func (f *forest) patch(px, pz int) *forestPatch {
	pos, col := f.sculpt(f.plan(px, pz))
	if len(pos) == 0 {
		return &forestPatch{}
	}
	out := &forestPatch{propPatch: propPatch{lo: pos[1], hi: pos[1]}}
	for i := 1; i < len(pos); i += 3 {
		out.lo, out.hi = min(out.lo, pos[i]), max(out.hi, pos[i])
	}
	out.Mesh = rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
	gpumesh.Upload(&out.Mesh)
	return out
}

// shown reports whether the Detail setting draws the floor. Off is the
// game of before #459, and Low keeps its quads for what stands up.
func (f *forest) shown() bool { return f.quality() >= detail.Medium }

// draw renders the patches near a point, and gives how many faces it
// drew. It sculpts one missing or stale patch a frame, so that a keeper who walks
// never waits for the floor; with none at all, as on arriving, it
// sculpts all of them at once.
func (f *forest) draw(x, z float32, seen func(middle [3]float64, radius float64) bool) (faces int) {
	if f == nil || !f.shown() {
		return 0
	}
	most, arriving := 1, len(f.patches) == 0
	if arriving {
		most = (2*forestReach + 1) * (2*forestReach + 1)
	}
	f.waiting = false
	mx, mz := int(x)/propSpan, int(z)/propSpan
	for pz := mz - forestReach; pz <= mz+forestReach; pz++ {
		for px := mx - forestReach; px <= mx+forestReach; px++ {
			if px < 0 || pz < 0 || px >= world.WorldSizeX/propSpan || pz >= world.WorldSizeZ/propSpan {
				continue
			}
			k := [2]int{px, pz}
			m, made := f.patches[k]
			if want := !made || m.stale; want && (most == 0 || !arriving && !f.work.may(workFloor)) {
				f.waiting = true
			} else if want {
				most--
				began := time.Now()
				f.drop(k)
				m, made = f.patch(px, pz), true
				f.patches[k] = m
				f.work.did1(workFloor, began)
			}
			if !made || m.VertexCount == 0 || !seen(m.sphere(px, pz)) {
				continue
			}
			rl.DrawMesh(m.Mesh, propMaterial, identity)
			faces += int(m.TriangleCount) / 2
		}
	}
	return faces
}

// trim drops the patches that are far from a point, and all of them when
// the setting no longer draws the floor.
func (f *forest) trim(x, z float32) {
	if f == nil {
		return
	}
	mx, mz := int(x)/propSpan, int(z)/propSpan
	for k := range f.patches {
		if !f.shown() || abs(k[0]-mx) > forestReach+1 || abs(k[1]-mz) > forestReach+1 {
			f.drop(k)
		}
	}
}

// forget has the patches over the given chunks sculpted again.
func (f *forest) forget(chunks [][3]int) {
	if f == nil {
		return
	}
	for _, c := range chunks {
		if m := f.patches[[2]int{c[0], c[2]}]; m != nil {
			m.stale = true
		}
	}
}

func (f *forest) drop(k [2]int) {
	if m, made := f.patches[k]; made {
		gpumesh.Free(&m.Mesh)
		delete(f.patches, k)
	}
}

// unload frees every patch.
func (f *forest) unload() {
	if f == nil {
		return
	}
	for k := range f.patches {
		f.drop(k)
	}
}
