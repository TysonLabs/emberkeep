// Package buildfx is how a place and a break in Build Mode look (#280,
// decision 5): a small puff of bits of the broken block, and a quick pop
// of the placed blocks, growing from a little smaller to their whole size.
// The game and the playground share it, so what the playground previews is
// what the game plays. The numbers are data: the build_break move of
// data/effects/emitters.json and the build_pop block of vfx.json. See
// "Build Mode" in docs/ui.md.
//
// A placed block is in the world at once: the player stands on it and the
// server has it. Only its look is late. While it pops, the chunks round it
// keep the mesh they had before the place (Hold), and the pop draws the
// placed blocks on their own, scaled (Geometry). When the pop ends the
// chunks are meshed again (Release), and in that frame the pop stops
// drawing, so a block is never missing or drawn twice.
package buildfx

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// GrowSeconds is how long a pop lasts, in seconds: build_pop.grow_ms. 0
// shows no pop.
func GrowSeconds() float64 { return math.Max(0, impact.TunedVFX().BuildPop.GrowMS/1000) }

// Scale is how large the placed blocks are, as a share of their size, a
// time after the place, in seconds: build_pop.start_scale at the place,
// growing to 1 over grow_ms, quick at first and slowing at the end. Before
// the place it is the start; after the pop, 1.
func Scale(age float64) float64 {
	p := impact.TunedVFX().BuildPop
	grow := GrowSeconds()
	if !(grow > 0) || age >= grow {
		return 1
	}
	u := math.Max(0, age/grow)
	u = 1 - (1-u)*(1-u) // ease out
	return p.StartScale + (1-p.StartScale)*u
}

// Light gives the light on the top of a block, as the world's mesh lights
// it (carving.Light): the pop is lit as its block will be.
type Light func(block [3]int) [3]uint8

// Pops are the placed blocks popping in. The zero value has none.
type Pops struct {
	pops []*pop
	owed map[[3]int]bool // chunks held back from meshing while a pop covers them
}

// pop is one place popping in.
type pop struct {
	cells  [][3]int
	in     map[[3]int]bool
	blocks []world.BlockID
	lights [][3]uint8
	mid    [3]float32 // the middle of the cells' box, which the pop grows from
	chunks map[[3]int]bool
	start  float64
}

// Add starts a pop of the cells a place filled, at now (seconds on the
// caller's clock), and says whether it did: not with no cells, or when
// build_pop.grow_ms is 0. The cells must be in the world already: what
// each holds is the block drawn. light gives each cell's light; nil lights
// them all at full.
func (p *Pops) Add(w *world.World, cells [][3]int, now float64, light Light) bool {
	if len(cells) == 0 || !(GrowSeconds() > 0) {
		return false
	}
	q := &pop{in: map[[3]int]bool{}, chunks: map[[3]int]bool{}, start: now}
	lo := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}
	hi := [3]int{math.MinInt, math.MinInt, math.MinInt}
	for _, c := range cells {
		b := w.At(c[0], c[1], c[2])
		if q.in[c] || b == world.Air || !b.Known() {
			continue
		}
		q.in[c] = true
		q.cells = append(q.cells, c)
		q.blocks = append(q.blocks, b)
		l := [3]uint8{255, 255, 255}
		if light != nil {
			l = light(c)
		}
		q.lights = append(q.lights, l)
		for a := range 3 {
			lo[a], hi[a] = min(lo[a], c[a]), max(hi[a], c[a]+1)
		}
		for _, n := range ChunksOf(c) {
			q.chunks[n] = true
		}
	}
	if len(q.cells) == 0 {
		return false
	}
	for a := range 3 {
		q.mid[a] = float32(lo[a]+hi[a]) / 2
	}
	p.pops = append(p.pops, q)
	return true
}

// ChunksOf gives the chunks whose look a change of one cell changes: its
// own, and the chunk next door for a cell on a chunk border, as an edit
// draws them again (build.Edit).
func ChunksOf(c [3]int) [][3]int {
	out := [][3]int{{c[0] / world.ChunkSize, c[1] / world.ChunkSize, c[2] / world.ChunkSize}}
	for a := range 3 {
		for _, d := range [2]int{-1, 1} {
			n := c
			n[a] += d
			if !world.InWorld(n[0], n[1], n[2]) {
				continue
			}
			k := [3]int{n[0] / world.ChunkSize, n[1] / world.ChunkSize, n[2] / world.ChunkSize}
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// Len gives how many pops are going.
func (p *Pops) Len() int { return len(p.pops) }

// holds says whether a pop going covers a chunk.
func (p *Pops) holds(c [3]int) bool {
	for _, q := range p.pops {
		if q.chunks[c] {
			return true
		}
	}
	return false
}

// Hold gives the chunks of a list to mesh now: those no pop covers. The
// others keep the mesh they have until their pops end, and Release gives
// them then.
func (p *Pops) Hold(chunks [][3]int) [][3]int {
	if len(p.pops) == 0 {
		return chunks
	}
	var now [][3]int
	for _, c := range chunks {
		if !p.holds(c) {
			now = append(now, c)
			continue
		}
		if p.owed == nil {
			p.owed = map[[3]int]bool{}
		}
		p.owed[c] = true
	}
	return now
}

// Release ends the pops that are over at now, and gives the chunks held
// back that no pop covers any more, in a fixed order. Pops sharing chunks
// finish as a group, so an older placed block keeps drawing until their old
// mesh can be released. The caller meshes released chunks in the same frame,
// before it draws, so the placed blocks show in the chunks as the pops stop.
func (p *Pops) Release(now float64) [][3]int {
	grow := GrowSeconds()
	// Pops which share a chunk must finish together. The chunk they share
	// still has the mesh from before either place: if an older pop stopped
	// drawing while a newer one kept that mesh held, the older place would
	// disappear until the newer pop ended. Keep every connected group while
	// any pop in it is still growing; the older ones draw at whole scale.
	keep := make([]bool, len(p.pops))
	seen := make([]bool, len(p.pops))
	for first := range p.pops {
		if seen[first] {
			continue
		}
		seen[first] = true
		group := []int{first}
		growing := false
		for at := 0; at < len(group); at++ {
			i := group[at]
			if now-p.pops[i].start < grow {
				growing = true
			}
			for j := range p.pops {
				if seen[j] || !shareChunk(p.pops[i], p.pops[j]) {
					continue
				}
				seen[j] = true
				group = append(group, j)
			}
		}
		if growing {
			for _, i := range group {
				keep[i] = true
			}
		}
	}
	live := p.pops[:0]
	for i, q := range p.pops {
		if keep[i] {
			live = append(live, q)
		}
	}
	p.pops = live
	var out [][3]int
	for c := range p.owed {
		if !p.holds(c) {
			out = append(out, c)
			delete(p.owed, c)
		}
	}
	slices.SortFunc(out, func(a, b [3]int) int {
		for i := range a {
			if a[i] != b[i] {
				return a[i] - b[i]
			}
		}
		return 0
	})
	return out
}

// shareChunk reports whether two pops keep any one chunk's old mesh.
func shareChunk(a, b *pop) bool {
	for c := range a.chunks {
		if b.chunks[c] {
			return true
		}
	}
	return false
}

// End ends every pop at once, keeping the chunks they held back for the
// next Release: a break would otherwise show late in a held chunk, or a
// broken cell go on being drawn by its pop.
func (p *Pops) End() { p.pops = nil }

// Clear forgets every pop and every chunk held back: the game left the
// world, which is drawn again whole.
func (p *Pops) Clear() { p.pops, p.owed = nil, nil }

// Geometry gives the pops to draw at now, in world blocks: the outer faces
// of each place's cells, textured from the block atlas and lit, scaled
// about the middle of what was placed. Triangles, counter-clockwise from
// outside.
func (p *Pops) Geometry(now float64) *mesh.Mesh {
	m := new(mesh.Mesh)
	for _, q := range p.pops {
		s := float32(Scale(now - q.start))
		for i, c := range q.cells {
			for f := range faces {
				fc := &faces[f]
				n := [3]int{c[0] + fc.off[0], c[1] + fc.off[1], c[2] + fc.off[2]}
				if q.in[n] {
					continue // inside what was placed
				}
				addFace(m, c, fc, q.blocks[i], q.lights[i], q.mid, s)
			}
		}
	}
	return m
}

// face is one of the six faces of a block: right × up = normal, so its
// corners in (right, up) order run counter-clockwise from outside, as
// internal/mesh lays them.
type face struct {
	normal, right, up [3]float32
	off               [3]int
	side              world.Face
}

var faces = [6]face{
	{normal: [3]float32{1, 0, 0}, right: [3]float32{0, 0, -1}, up: [3]float32{0, 1, 0}, off: [3]int{1, 0, 0}, side: world.FaceSide},
	{normal: [3]float32{-1, 0, 0}, right: [3]float32{0, 0, 1}, up: [3]float32{0, 1, 0}, off: [3]int{-1, 0, 0}, side: world.FaceSide},
	{normal: [3]float32{0, 1, 0}, right: [3]float32{1, 0, 0}, up: [3]float32{0, 0, -1}, off: [3]int{0, 1, 0}, side: world.FaceTop},
	{normal: [3]float32{0, -1, 0}, right: [3]float32{1, 0, 0}, up: [3]float32{0, 0, 1}, off: [3]int{0, -1, 0}, side: world.FaceBottom},
	{normal: [3]float32{0, 0, 1}, right: [3]float32{1, 0, 0}, up: [3]float32{0, 1, 0}, off: [3]int{0, 0, 1}, side: world.FaceSide},
	{normal: [3]float32{0, 0, -1}, right: [3]float32{-1, 0, 0}, up: [3]float32{0, 1, 0}, off: [3]int{0, 0, -1}, side: world.FaceSide},
}

// corners of a face in (right, up) units, as two counter-clockwise
// triangles.
var corners = [6][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 0}, {1, 1}, {0, 1}}

// addFace adds one face of a cell, scaled by s about mid.
func addFace(m *mesh.Mesh, c [3]int, f *face, b world.BlockID, light [3]uint8, mid [3]float32, s float32) {
	u0, v0, u1, v1 := atlas.UV(b.Tile(f.side))
	shade := float32(mesh.PlainShade(f.normal)) / 255
	centre := [3]float32{float32(c[0]) + 0.5, float32(c[1]) + 0.5, float32(c[2]) + 0.5}
	for _, k := range corners {
		for a := range 3 {
			at := centre[a] + f.normal[a]*0.5 + f.right[a]*(k[0]-0.5) + f.up[a]*(k[1]-0.5)
			m.Positions = append(m.Positions, mid[a]+(at-mid[a])*s)
		}
		u, v := u0, v1
		if k[0] == 1 {
			u = u1
		}
		if k[1] == 1 {
			v = v0
		}
		m.UVs = append(m.UVs, u, v)
		m.Normals = append(m.Normals, f.normal[0], f.normal[1], f.normal[2])
		m.Colors = append(m.Colors, uint8(float32(light[0])*shade), uint8(float32(light[1])*shade), uint8(float32(light[2])*shade), 255)
	}
}

// BreakHit gives what a break in Build Mode throws up: the build_break
// move's bits, from the ground of the broken cells (their lowest layer),
// in the colour of the broken block. seed scatters them.
func BreakHit(cells [][3]int, block world.BlockID, seed uint32) (impact.Hit, bool) {
	if len(cells) == 0 || block == world.Air || !block.Known() {
		return impact.Hit{}, false
	}
	low := cells[0][1]
	for _, c := range cells {
		low = min(low, c[1])
	}
	shape := &impact.Shape{Side: 1}
	var mid [3]float64
	seen := map[[2]int]bool{}
	for _, c := range cells {
		if seen[[2]int{c[0], c[2]}] {
			continue
		}
		seen[[2]int{c[0], c[2]}] = true
		shape.Squares = append(shape.Squares, [3]float32{float32(c[0]), float32(low), float32(c[2])})
		mid[0] += float64(c[0]) + 0.5
		mid[2] += float64(c[2]) + 0.5
	}
	n := float64(len(shape.Squares))
	at := [3]float64{mid[0] / n, float64(low), mid[2] / n}
	return impact.Hit{Move: impact.MoveBuildBreak, Seed: seed, At: at, From: at, Placed: true, Shape: shape,
		Ground: func(float64, float64) world.BlockID { return block }}, true
}
