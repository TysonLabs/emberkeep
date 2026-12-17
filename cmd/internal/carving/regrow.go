// Package carving shows the carved ground of the training grounds as a game
// sees it (issue #203, spec vfx_destruction_v1.md section 3.5): the
// carved blocks growing back. The game and the playground share it.
//
// The server says when a block is whole again (proto.Healed). A game does
// not make it whole at once: the missing parts rise over grow_ms, the lower
// layer in the first half and the top layer in the second, with the mend
// shimmer on top (data/effects/carve.json). Only then does the game make
// the block whole in its copy of the world and draw its chunk again. The
// rising parts are drawn on their own until that chunk is drawn.
package carving

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const parts = world.Parts

// Regrow is the carved blocks a game shows growing back. The zero value
// has none.
type Regrow struct {
	growing map[[3]int]*growing
}

// growing is one block growing back.
type growing struct {
	block       [3]int
	top, second uint64 // the columns gone from its top layer and the one under it
	material    world.BlockID
	start       float64  // when it started, in seconds on the caller's clock
	light       [3]uint8 // the light on its top
	healed      bool     // made whole in the world; drawn until its chunk is drawn again
}

// growSeconds is how long a block takes to grow back.
func growSeconds() float64 { return carve.Tuned().Regrow.GrowMs / 1000 }

// Start starts the blocks growing back at now: those the world has
// carved. A block already growing keeps its start. light gives the light
// on a block's top, worked out once for the time it takes to grow.
func (r *Regrow) Start(w *world.World, blocks [][3]int, now float64, light Light) {
	for _, b := range blocks {
		top, second := w.TopLayers(b[0], b[1], b[2])
		if top == 0 {
			continue // whole, or nothing shows: nothing to grow
		}
		if g := r.growing[b]; g != nil && !g.healed {
			continue
		}
		if r.growing == nil {
			r.growing = map[[3]int]*growing{}
		}
		r.growing[b] = &growing{block: b, top: top, second: second & top, material: w.At(b[0], b[1], b[2]), start: now, light: light(b)}
	}
}

// Cancel stops the blocks growing back: the server carved them again, and
// the world now holds what it said.
func (r *Regrow) Cancel(blocks [][3]int) {
	for _, b := range blocks {
		delete(r.growing, b)
	}
}

// Due gives the blocks that have finished growing at now, in order, and
// marks them healed: the caller makes them whole in the world and draws
// their chunks again. Each is given once.
func (r *Regrow) Due(now float64) [][3]int {
	var out [][3]int
	for b, g := range r.growing {
		if !g.healed && now >= g.start+growSeconds() {
			g.healed = true
			out = append(out, b)
		}
	}
	sortBlocks(out)
	return out
}

// Drawn tells it the chunk was drawn again: the healed blocks in it show
// whole in the chunk, and are no longer drawn on their own.
func (r *Regrow) Drawn(chunk [3]int) {
	for b, g := range r.growing {
		if g.healed && chunkOf(b) == chunk {
			delete(r.growing, b)
		}
	}
}

// Clear forgets every block: the game left the world.
func (r *Regrow) Clear() { r.growing = nil }

// Len gives how many blocks are growing back or waiting to be drawn whole.
func (r *Regrow) Len() int { return len(r.growing) }

// Growing reports whether a block is growing back or waiting to be drawn
// whole.
func (r *Regrow) Growing(b [3]int) bool { return r.growing[b] != nil }

func chunkOf(b [3]int) [3]int {
	return [3]int{b[0] / world.ChunkSize, b[1] / world.ChunkSize, b[2] / world.ChunkSize}
}

func sortBlocks(b [][3]int) {
	slices.SortFunc(b, func(p, q [3]int) int {
		for i := range p {
			if p[i] != q[i] {
				return p[i] - q[i]
			}
		}
		return 0
	})
}

// Light gives the light on the top of a block, as the world's mesh lights
// it. The sides are darker, as in the plain look.
type Light func(block [3]int) [3]uint8

// PlainLight lights blocks as the plain look does.
func PlainLight([3]int) [3]uint8 { return [3]uint8{255, 255, 255} }

// LitLight lights blocks as the lit look lights the top of a whole block.
func LitLight(w *world.World) Light {
	return func(b [3]int) [3]uint8 { return mesh.TopLight(w, b[0], b[1], b[2]) }
}

// shade gives the colour of a face of the block that points along normal.
func (g *growing) shade(normal [3]float32) [3]uint8 {
	s := float32(mesh.PlainShade(normal)) / 255
	c := g.light
	return [3]uint8{uint8(float32(c[0]) * s), uint8(float32(c[1]) * s), uint8(float32(c[2]) * s)}
}

// Geometry gives what to draw at now, in world blocks: solid is the rising
// parts, textured from the block atlas and lit; shimmer is the
// mend shimmer over the tops of the growing blocks, untextured and see
// through. Both are triangles, counter-clockwise from outside.
func (r *Regrow) Geometry(now float64) (solid, shimmer *mesh.Mesh) {
	solid, shimmer = new(mesh.Mesh), new(mesh.Mesh)
	blocks := make([][3]int, 0, len(r.growing))
	for b := range r.growing {
		blocks = append(blocks, b)
	}
	sortBlocks(blocks)
	rules := carve.Tuned().Regrow
	sc := rules.Shimmer()
	for _, b := range blocks {
		g := r.growing[b]
		t := 1.0
		if !g.healed {
			t = min(max((now-g.start)/growSeconds(), 0), 1)
		}
		g.add(solid, t)
		if a := shimmerShare(now-g.start, rules); a > 0 && !g.healed {
			g.addShimmer(shimmer, t, [4]uint8{sc[0], sc[1], sc[2], uint8(math.Round(a * 255))})
		}
	}
	return solid, shimmer
}

// shimmerShare gives how opaque the mend shimmer is, since seconds after a
// block started growing: shimmer_share, fading in and out at the ends.
func shimmerShare(since float64, r carve.Regrow) float64 {
	grow, fade := r.GrowMs/1000, r.ShimmerFadeMs/1000
	if since < 0 || since > grow {
		return 0
	}
	a := r.ShimmerShare
	if fade > 0 {
		a *= min(1, since/fade, (grow-since)/fade)
	}
	return a
}

// heights gives each column's height in parts at t, from 0 to 1 of the
// growing, and the floor the carve left it at. A column that was not
// carved stands at the whole height.
func (g *growing) heights(t float64) (h, floor [parts * parts]float64) {
	lower := min(max(t*2, 0), 1)   // the layer under the top, in the first half
	upper := min(max(t*2-1, 0), 1) // the top layer, in the second
	for c := range h {
		bit := uint64(1) << c
		switch {
		case g.second&bit != 0:
			floor[c] = parts - 2
			h[c] = floor[c] + lower + upper
		case g.top&bit != 0:
			floor[c] = parts - 1
			h[c] = floor[c] + upper
		default:
			floor[c], h[c] = parts, parts
		}
	}
	return h, floor
}

// add adds the rising parts of the block at t: the top of each column that
// has risen, as few squares as its heights allow, and its sides where they
// stand above their neighbours.
func (g *growing) add(m *mesh.Mesh, t float64) {
	h, floor := g.heights(t)
	up := [3]float32{0, 1, 0}
	top := g.shade(up)
	rising := func(c int) bool { return h[c] > floor[c]+1e-9 }
	rects(func(c int) (float64, bool) { return h[c], rising(c) }, func(x0, z0, x1, z1 int, y float64) {
		// Below the old top a rising column shows the inside of the block,
		// tinted as the carved floor round it is (world.BlockID.Exposed).
		tile := g.material.Exposed()
		if y > parts-1+1e-9 {
			tile = g.material.Tile(world.FaceTop)
		}
		g.quad(m, float64(x0), float64(z0), float64(x1), float64(z1), y, tile, top)
	})
	earth := g.material.Exposed()
	for c := range h {
		if !rising(c) {
			continue
		}
		x, z := c%parts, c/parts
		for _, s := range walls {
			nx, nz := x+s.dx, z+s.dz
			low := floor[c]
			if nx >= 0 && nx < parts && nz >= 0 && nz < parts {
				low = max(low, h[nz*parts+nx])
			}
			if low >= h[c]-1e-9 {
				continue
			}
			g.wall(m, s, x, z, low, h[c], earth, g.shade(s.normal))
		}
	}
}

// addShimmer adds the mend shimmer over the columns of the block that are
// growing back, at their height at t, a little above them.
func (g *growing) addShimmer(m *mesh.Mesh, t float64, colour [4]uint8) {
	h, _ := g.heights(t)
	rects(func(c int) (float64, bool) { return h[c], g.top&(1<<c) != 0 }, func(x0, z0, x1, z1 int, y float64) {
		g.flat(m, float64(x0), float64(z0), float64(x1), float64(z1), y+shimmerLift*parts, colour)
	})
}

// shimmerLift is how far above the ground the shimmer lies, in blocks.
const shimmerLift = 0.004

// rects joins the columns of a block top that are wanted and stand at the
// same height into rectangles, each as large as it goes, and gives each:
// its corners in parts, [x0, x1) × [z0, z1), and its height in parts.
func rects(at func(c int) (float64, bool), each func(x0, z0, x1, z1 int, y float64)) {
	var used [parts * parts]bool
	same := func(c int, y float64) bool {
		v, ok := at(c)
		return ok && !used[c] && v == y
	}
	for z := 0; z < parts; z++ {
		for x := 0; x < parts; x++ {
			y, ok := at(z*parts + x)
			if !ok || used[z*parts+x] {
				continue
			}
			x1 := x + 1
			for x1 < parts && same(z*parts+x1, y) {
				x1++
			}
			z1 := z + 1
		grow:
			for z1 < parts {
				for k := x; k < x1; k++ {
					if !same(z1*parts+k, y) {
						break grow
					}
				}
				z1++
			}
			for zz := z; zz < z1; zz++ {
				for xx := x; xx < x1; xx++ {
					used[zz*parts+xx] = true
				}
			}
			each(x, z, x1, z1, y)
		}
	}
}

// wallSide is one of the four sides of a column.
type wallSide struct {
	dx, dz int
	normal [3]float32
}

var walls = [4]wallSide{
	{1, 0, [3]float32{1, 0, 0}}, {-1, 0, [3]float32{-1, 0, 0}},
	{0, 1, [3]float32{0, 0, 1}}, {0, -1, [3]float32{0, 0, -1}},
}

// quad adds the top of a rectangle of columns, [x0, x1) × [z0, z1) in
// parts, at height y in parts, with the piece of the tile it covers.
func (g *growing) quad(m *mesh.Mesh, x0, z0, x1, z1, y float64, tile world.Tile, c [3]uint8) {
	u0, v0, u1, v1 := atlas.UV(tile)
	bx, by, bz := float64(g.block[0]), float64(g.block[1]), float64(g.block[2])
	corner := func(x, z float64) {
		// As the world's mesh lays a top: across the tile with x, down it
		// with z.
		m.Positions = append(m.Positions, float32(bx+x/parts), float32(by+y/parts), float32(bz+z/parts))
		m.UVs = append(m.UVs, u0+(u1-u0)*float32(x/parts), v0+(v1-v0)*float32(z/parts))
		m.Normals = append(m.Normals, 0, 1, 0)
		m.Colors = append(m.Colors, c[0], c[1], c[2], 255)
	}
	// Seen from above, (x0,z1) (x1,z1) (x1,z0) runs counter-clockwise.
	corner(x0, z1)
	corner(x1, z1)
	corner(x1, z0)
	corner(x0, z1)
	corner(x1, z0)
	corner(x0, z0)
}

// flat adds an untextured square over [x0, x1) × [z0, z1) at height y,
// all in parts.
func (g *growing) flat(m *mesh.Mesh, x0, z0, x1, z1, y float64, c [4]uint8) {
	bx, by, bz := float64(g.block[0]), float64(g.block[1]), float64(g.block[2])
	for _, p := range [6][2]float64{{x0, z1}, {x1, z1}, {x1, z0}, {x0, z1}, {x1, z0}, {x0, z0}} {
		m.Positions = append(m.Positions, float32(bx+p[0]/parts), float32(by+y/parts), float32(bz+p[1]/parts))
		m.UVs = append(m.UVs, 0, 0)
		m.Normals = append(m.Normals, 0, 1, 0)
		m.Colors = append(m.Colors, c[0], c[1], c[2], c[3])
	}
}

// wall adds the side s of the column (x, z) from height low to high, in
// parts, with the piece of the tile it covers.
func (g *growing) wall(m *mesh.Mesh, s wallSide, x, z int, low, high float64, tile world.Tile, c [3]uint8) {
	u0, v0, u1, v1 := atlas.UV(tile)
	bx, by, bz := float64(g.block[0]), float64(g.block[1]), float64(g.block[2])
	// The wall's two ends along the side, in parts, ordered so that
	// (a, low) (b, low) (b, high) runs counter-clockwise from outside.
	var a, b [2]float64
	switch {
	case s.dx > 0:
		a, b = [2]float64{float64(x + 1), float64(z + 1)}, [2]float64{float64(x + 1), float64(z)}
	case s.dx < 0:
		a, b = [2]float64{float64(x), float64(z)}, [2]float64{float64(x), float64(z + 1)}
	case s.dz > 0:
		a, b = [2]float64{float64(x), float64(z + 1)}, [2]float64{float64(x + 1), float64(z + 1)}
	default:
		a, b = [2]float64{float64(x + 1), float64(z)}, [2]float64{float64(x), float64(z)}
	}
	// How far across the block's face each end is, as the world's mesh
	// lays a side's texture.
	across := func(p [2]float64) float64 {
		switch {
		case s.dx > 0:
			return 1 - p[1]/parts
		case s.dx < 0:
			return p[1] / parts
		case s.dz > 0:
			return p[0] / parts
		}
		return 1 - p[0]/parts
	}
	corner := func(p [2]float64, y float64) {
		m.Positions = append(m.Positions, float32(bx+p[0]/parts), float32(by+y/parts), float32(bz+p[1]/parts))
		m.UVs = append(m.UVs, u0+(u1-u0)*float32(across(p)), v1+(v0-v1)*float32(y/parts))
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		m.Colors = append(m.Colors, c[0], c[1], c[2], 255)
	}
	corner(a, low)
	corner(b, low)
	corner(b, high)
	corner(a, low)
	corner(b, high)
	corner(a, high)
}

// Floor gives the top of the ground at (x, z) under a flat block top at
// y, as the carving left it: one eighth lower for each layer gone from
// the column there. It also gives the block and whether it is carved.
func Floor(w *world.World, x, y, z float64) (top float64, block [3]int, carved bool) {
	block = [3]int{int(math.Floor(x)), int(math.Floor(y+0.5)) - 1, int(math.Floor(z))}
	upper, lower := w.TopLayers(block[0], block[1], block[2])
	if upper == 0 {
		return y, block, false
	}
	const n = world.Parts
	sx := min(int((x-math.Floor(x))*n), n-1)
	sz := min(int((z-math.Floor(z))*n), n-1)
	bit := uint64(1) << (sz*n + sx)
	depth := 0.0
	switch {
	case lower&bit != 0:
		depth = 2
	case upper&bit != 0:
		depth = 1
	}
	return float64(block[1]+1) - depth/n, block, true
}
