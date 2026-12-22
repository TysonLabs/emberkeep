package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
	"math"
)

// The far view (#368 part 6, docs/keep.md "The far view"): a thing that
// must be seen from far away, such as the Keep, is drawn past a distance as
// a coarse outline of its outside, not as its chunks. Silhouette makes that
// outline from the blocks themselves, so it is always the shape that is
// there.

// Silhouette builds a coarse mesh of the outside of the blocks in the box
// from lo to hi (in blocks; hi is not in it). The box is cut into cells of
// cell blocks each way, counted from lo; the last cells may reach past hi.
// A cell is solid when at least half its blocks are opaque, and it takes
// the look of the opaque block it has most of (the lowest ID of those
// tied). A face is made only between a solid cell in the box and a cell
// that is not solid, in the box or just outside it, so the inside, and a
// side against solid ground round the box, cost nothing; faces of one
// look side by side are joined. The same blocks always give the same
// mesh. Positions are in blocks from lo.
func Silhouette(w *world.World, lo, hi [3]int, cell int) Mesh {
	return SilhouetteOf(w, lo, hi, cell, Outline{})
}

// Outline narrows what SilhouetteOf makes of a box.
type Outline struct {
	// Columns, when set, says which columns of cells are the outline's:
	// it is asked with the lowest x and z of a cell's blocks. A cell in
	// another column makes no faces, but still hides the faces of its
	// neighbours that it covers, as a cell just outside the box does.
	Columns func(x, z int) bool
	// Look, when set, gives the look a block is counted and drawn as, so
	// that shades of one stone, which cannot be told apart far away, are
	// joined into larger faces.
	Look func(world.BlockID) world.BlockID
	// Solid, when over 0, is the share of a cell's blocks that must be
	// opaque for it to be solid (0: half). Under half, roofs that narrow
	// to a point keep more of their height.
	Solid float64
	// Surface, when set, gives a cell the look of the opaque blocks open to
	// the air that it has most of, where it has any, not of all its
	// blocks: the slate or tile of a roof over a stone tower, not the
	// stone under it.
	Surface bool
	// Lit, when set, gives the faces the light codes BuildLit gives a face
	// open to the sky (see code): the sky's light, and the sun's as
	// squarely as the face looks at it, with the land's patches. The game
	// then lights them with the hour as it lights its chunks.
	Lit bool
	// Skip, when set, says which blocks, at x, y, z in the world, the
	// outline leaves out, as if they were air: those another mesh draws
	// (Rounds).
	Skip func(x, y, z int, b world.BlockID) bool
	// Fill, when set, fills the air no open air reaches: rooms and halls
	// closed at the size of a cell make no faces, as nobody outside sees
	// them.
	Fill bool
	// Buried, when set, says which cells, by their middle x, y, z in the
	// world, nobody outside sees into, and the block they count as: solid
	// whatever is in them, as the rock round a cavern is (#433).
	Buried func(x, y, z int) (world.BlockID, bool)
}

// farSky is the share of the sky's light on an outline's face, as on a
// wall or roof open to the sky.
const farSky = 0.8

// SilhouetteOf is Silhouette, with only the columns of cells o.Columns
// takes, and blocks counted as o.Look gives.
func SilhouetteOf(w *world.World, lo, hi [3]int, cell int, o Outline) Mesh {
	var m Mesh
	if cell < 1 {
		return m
	}
	var n [3]int
	for a := range 3 {
		n[a] = max(0, (hi[a]-lo[a]+cell-1)/cell)
	}
	// The looks of the cells, with one more cell all round the box.
	m0, m2 := n[0]+2, n[2]+2
	looks := make([]world.BlockID, m0*(n[1]+2)*m2) // Air: not solid
	at := func(c [3]int) world.BlockID {
		return looks[((c[1]+1)*m2+c[2]+1)*m0+c[0]+1]
	}
	// Which columns of cells make faces, and which are looked at: those
	// and their neighbours.
	cols := make([]bool, n[0]*n[2])
	need := make([]bool, m0*m2)
	for cz := range n[2] {
		for cx := range n[0] {
			if o.Columns != nil && !o.Columns(lo[0]+cx*cell, lo[2]+cz*cell) {
				continue
			}
			cols[cz*n[0]+cx] = true
			for dz := 0; dz <= 2; dz++ {
				for dx := 0; dx <= 2; dx++ {
					need[(cz+dz)*m0+cx+dx] = true
				}
			}
		}
	}
	for cy := -1; cy <= n[1]; cy++ {
		for cz := -1; cz <= n[2]; cz++ {
			for cx := -1; cx <= n[0]; cx++ {
				if need[(cz+1)*m0+cx+1] {
					looks[((cy+1)*m2+cz+1)*m0+cx+1] = cellLook(w, lo, [3]int{cx, cy, cz}, cell, o)
				}
			}
		}
	}
	if o.Fill {
		fillClosed(looks, need, m0, n[1]+2, m2)
	}
	ours := func(c [3]int) bool { return cols[c[2]*n[0]+c[0]] }
	// One plane of faces at a time, for each side, joined as the chunk
	// mesher joins them: in rows, then rows of the same width.
	for i := range sides {
		s := &sides[i]
		na, ra, ua := axisOf(s.normal), axisOf(s.right), axisOf(s.up)
		for depth := range n[na] {
			plane := make([]world.BlockID, n[ra]*n[ua])
			any := false
			for u := range n[ua] {
				for r := range n[ra] {
					var c [3]int
					c[na], c[ra], c[ua] = depth, r, u
					b := at(c)
					if b == world.Air || !ours(c) {
						continue
					}
					next := c
					for a := range 3 {
						next[a] += s.offset[a]
					}
					if at(next) == world.Air {
						plane[u*n[ra]+r] = b
						any = true
					}
				}
			}
			if any {
				m.joinCells(plane, n[ra], n[ua], s, depth, na, ra, ua, cell, n, lo, o.Lit)
			}
		}
	}
	return m
}

// fillClosed fills the air cells of looks, a grid m0 wide, ny high and
// m2 deep, that no open air reaches through the sides of cells. Open air is
// the grid's outer layer and every column not looked at (need false): what
// is outside the outline. A filled cell takes a look that is never drawn,
// as it has no open air beside it.
func fillClosed(looks []world.BlockID, need []bool, m0, ny, m2 int) {
	open := make([]bool, len(looks))
	var todo []int
	add := func(i int) {
		if !open[i] && looks[i] == world.Air {
			open[i] = true
			todo = append(todo, i)
		}
	}
	for y := range ny {
		for z := range m2 {
			for x := range m0 {
				if y == 0 || y == ny-1 || z == 0 || z == m2-1 || x == 0 || x == m0-1 || !need[z*m0+x] {
					add((y*m2+z)*m0 + x)
				}
			}
		}
	}
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		x, z, y := i%m0, (i/m0)%m2, i/(m0*m2)
		if x > 0 {
			add(i - 1)
		}
		if x < m0-1 {
			add(i + 1)
		}
		if z > 0 {
			add(i - m0)
		}
		if z < m2-1 {
			add(i + m0)
		}
		if y > 0 {
			add(i - m0*m2)
		}
		if y < ny-1 {
			add(i + m0*m2)
		}
	}
	for i, b := range looks {
		if b == world.Air && !open[i] {
			looks[i] = world.Stone
		}
	}
}

// cellLook is the look of one cell: Air when fewer than o.Solid of its
// blocks (half when not set) are opaque, else the opaque block it has most
// of, or with o.Surface of those open to the air, when it has any.
func cellLook(w *world.World, lo, c [3]int, cell int, o Outline) world.BlockID {
	// The opaque blocks in the cell and how many of each; a cell has few
	// kinds, and custom blocks (#297) have IDs past 255.
	type kind struct {
		b       world.BlockID
		n, open int
	}
	if o.Buried != nil {
		h := cell / 2
		if b, ok := o.Buried(lo[0]+c[0]*cell+h, lo[1]+c[1]*cell+h, lo[2]+c[2]*cell+h); ok {
			return b
		}
	}
	var kinds [8]kind
	found := kinds[:0]
	opaque, open := 0, 0
	for y := lo[1] + c[1]*cell; y < lo[1]+(c[1]+1)*cell; y++ {
		for z := lo[2] + c[2]*cell; z < lo[2]+(c[2]+1)*cell; z++ {
			for x := lo[0] + c[0]*cell; x < lo[0]+(c[0]+1)*cell; x++ {
				b := w.At(x, y, z)
				if !b.Opaque() || o.Skip != nil && o.Skip(x, y, z, b) {
					continue
				}
				if o.Look != nil {
					b = o.Look(b)
				}
				opaque++
				i := 0
				for i < len(found) && found[i].b != b {
					i++
				}
				if i == len(found) {
					found = append(found, kind{b: b})
				}
				found[i].n++
				if o.Surface && openToAir(w, x, y, z) {
					found[i].open++
					open++
				}
			}
		}
	}
	need := 0.5
	if o.Solid > 0 {
		need = o.Solid
	}
	if float64(opaque) < need*float64(cell*cell*cell) || opaque == 0 {
		return world.Air
	}
	count := func(k kind) int {
		if open > 0 {
			return k.open
		}
		return k.n
	}
	best := found[0]
	for _, k := range found[1:] {
		if count(k) > count(best) || count(k) == count(best) && k.b < best.b {
			best = k
		}
	}
	return best.b
}

// openToAir says whether a block has a block that is not opaque beside,
// over or under it.
func openToAir(w *world.World, x, y, z int) bool {
	return !w.At(x+1, y, z).Opaque() || !w.At(x-1, y, z).Opaque() ||
		!w.At(x, y+1, z).Opaque() || !w.At(x, y-1, z).Opaque() ||
		!w.At(x, y, z+1).Opaque() || !w.At(x, y, z-1).Opaque()
}

// joinCells adds the faces of one plane of cells, joining cells of one
// look into rectangles: each row into runs, then runs of the same start
// and width in the rows above. plane holds the look of each cell's face,
// or Air for none, wide cells across and high up.
func (m *Mesh) joinCells(plane []world.BlockID, wide, high int, s *side, depth, na, ra, ua, cell int, n, box [3]int, lit bool) {
	done := make([]bool, len(plane))
	for u := range high {
		for r := 0; r < wide; r++ {
			b := plane[u*wide+r]
			if b == world.Air || done[u*wide+r] {
				continue
			}
			w := 1
			for r+w < wide && plane[u*wide+r+w] == b && !done[u*wide+r+w] {
				w++
			}
			h := 1
		grow:
			for u+h < high {
				for k := range w {
					if i := (u+h)*wide + r + k; plane[i] != b || done[i] {
						break grow
					}
				}
				h++
			}
			for dv := range h {
				for k := range w {
					done[(u+dv)*wide+r+k] = true
				}
			}
			var lo, size [3]int
			lo[na], lo[ra], lo[ua] = depth*cell, r*cell, u*cell
			size[na], size[ra], size[ua] = cell, w*cell, h*cell
			f := blockFace{shown: true, tile: b.Tile(s.face), alpha: 255}
			shade := [3]uint8{s.shade, s.shade, s.shade}
			if lit {
				// The land's patch at the face's middle.
				x := float32(box[0]+lo[0]) + float32(size[0])/2
				z := float32(box[2]+lo[2]) + float32(size[2])/2
				tone := patch(x, z)
				shade = code(farSky*tone, facing(s.normal)*tone, 0)
			}
			f.colour = [2][2][3]uint8{{shade, shade}, {shade, shade}}
			m.addRect(lo, size, s, &f)
		}
	}
}

// FarLights builds the lights of an outline (SilhouetteOf, with the same
// box, cell and columns): for each face of a cell that has blocks that
// glow (lit) in it facing out into a block that is not opaque, a flat
// square on that face, a little out from it, in colour c made brighter
// the more of the face's blocks glow (share of a face that makes it
// full: full). Drawn with additive blending at night, the lit windows of
// a far castle show as points of warm light. Positions are in blocks
// from lo; the mesh has no texture.
func FarLights(w *world.World, lo, hi [3]int, cell int, o Outline, lit func(world.BlockID) bool, c [3]uint8, full float64) Mesh {
	var m Mesh
	if cell < 1 || lit == nil {
		return m
	}
	type key struct {
		cell [3]int
		side int
	}
	count := map[key]int{}
	var order []key
	cols := map[[2]int]bool{}
	ours := func(x, z int) bool {
		cx, cz := lo[0]+(x-lo[0])/cell*cell, lo[2]+(z-lo[2])/cell*cell
		k := [2]int{cx, cz}
		v, known := cols[k]
		if !known {
			v = o.Columns == nil || o.Columns(cx, cz)
			cols[k] = v
		}
		return v
	}
	for x := lo[0]; x < hi[0]; x++ {
		for z := lo[2]; z < hi[2]; z++ {
			if !ours(x, z) {
				continue
			}
			for y := lo[1]; y < min(hi[1], w.Ceiling(x, z)); y++ {
				if !lit(w.At(x, y, z)) {
					continue
				}
				for i := range sides {
					d := sides[i].offset
					if w.At(x+d[0], y+d[1], z+d[2]).Opaque() {
						continue
					}
					k := key{[3]int{(x - lo[0]) / cell, (y - lo[1]) / cell, (z - lo[2]) / cell}, i}
					if count[k] == 0 {
						order = append(order, k)
					}
					count[k]++
				}
			}
		}
	}
	const out = 0.25 // how far out from the cell's face, in blocks
	for _, k := range order {
		s := &sides[k.side]
		share := min(1, float64(count[k])/(float64(cell*cell)*full))
		col := [3]uint8{uint8(float64(c[0])*share + 0.5), uint8(float64(c[1])*share + 0.5), uint8(float64(c[2])*share + 0.5)}
		for _, cr := range corners {
			for a := range 3 {
				kk := 0.5 + s.normal[a]*0.5 + s.right[a]*(cr[0]-0.5) + s.up[a]*(cr[1]-0.5)
				m.Positions = append(m.Positions, float32(k.cell[a]*cell)+float32(cell)*kk+s.normal[a]*out)
			}
			m.UVs = append(m.UVs, 0, 0)
			m.Repeats = append(m.Repeats, 0, 0)
			m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
			m.Colors = append(m.Colors, col[0], col[1], col[2], 255)
		}
	}
	return m
}

// A Round is a smooth round solid for a far view (keep.Round): it narrows
// evenly from Radius at Low to Top at High, round X, Z, made of Block. A
// Top of 0 is a point.
type Round struct {
	X, Z, Radius, Top, Low, High float64
	Block                        world.BlockID
}

// Clip gives the part of r between heights lo and hi, its radius taken
// at the cut, and whether any of it is left: a far piece's round must not
// reach below its box, where the chunks are drawn.
func (r Round) Clip(lo, hi float64) (Round, bool) {
	if r.High <= lo || r.Low >= hi || r.High <= r.Low {
		return r, false
	}
	at := func(y float64) float64 { return r.Radius + (r.Top-r.Radius)*(y-r.Low)/(r.High-r.Low) }
	c := r
	if r.Low < lo {
		c.Low, c.Radius = lo, at(lo)
	}
	if r.High > hi {
		c.High, c.Top = hi, at(hi)
	}
	return c, true
}

// undersideFrom is the narrowest cone with an underside: a narrower one
// (a turret's) has eaves of a block, too thin to see from far below.
const undersideFrom = 8

// roundSides is how many sides a Round of a radius has: enough that a
// big tower is round far away, few for a spike.
func roundSides(r float64) int {
	switch {
	case r >= 16:
		return 16
	case r >= 8:
		return 12
	case r >= 3:
		return 10
	}
	return 4
}

// Rounds builds the sides of rounds, and the underside where a Round
// overhangs the one under it (a cone's eaves), lit as an outline with Lit
// is (code), textured with each block's side tile. Positions are in
// blocks from lo.
func Rounds(rounds []Round, lo [3]float64) Mesh {
	var m Mesh
	for _, r := range rounds {
		n := roundSides(max(r.Radius, r.Top))
		at := func(k int, rad, y float64) vec {
			a := 2 * math.Pi * float64(k) / float64(n)
			return vec{float32(r.X + rad*math.Cos(a) - lo[0]), float32(y - lo[1]), float32(r.Z + rad*math.Sin(a) - lo[2])}
		}
		tile := r.Block.Tile(world.FaceSide)
		high := float32(r.High - r.Low)
		for k := range n {
			// Counter-clockwise from outside: round the way of -sin, so
			// k+1 is to the right of k seen from outside.
			b0, b1 := at(k+1, r.Radius, r.Low), at(k, r.Radius, r.Low)
			t0, t1 := at(k+1, r.Top, r.High), at(k, r.Top, r.High)
			// The side's normal: out from the axis, up as much as it narrows.
			a := 2 * math.Pi * (float64(k) + 0.5) / float64(n)
			rise := (r.Radius - r.Top) / max(r.High-r.Low, 1e-6)
			nv := vec{float32(math.Cos(a)), float32(rise), float32(math.Sin(a))}
			l := float32(math.Sqrt(float64(nv[0]*nv[0] + nv[1]*nv[1] + nv[2]*nv[2])))
			nv = vec{nv[0] / l, nv[1] / l, nv[2] / l}
			wide := float32(2 * math.Pi * r.Radius / float64(n))
			corners := []int{0, 1, 2, 0, 2, 3}
			if r.Top == 0 {
				corners = corners[:3] // a cone's side comes to its point
			}
			m.addFace([4]vec{b0, b1, t1, t0}, corners, nv, tile, wide, high, roundLight(nv, r.X, r.Z))
		}
		if r.Top == 0 && r.Radius >= undersideFrom {
			// The underside of a cone, for its eaves seen from below.
			down := vec{0, -1, 0}
			c := vec{float32(r.X - lo[0]), float32(r.Low - lo[1]), float32(r.Z - lo[2])}
			for k := range n {
				m.addFace([4]vec{c, at(k, r.Radius, r.Low), at(k+1, r.Radius, r.Low), c}, []int{0, 1, 2}, down, tile, 1, 1, roundLight(down, r.X, r.Z))
			}
		}
	}
	return m
}

// roundLight is the light code of a Round's face with normal n, as an
// outline's with Lit.
func roundLight(n vec, x, z float64) [3]uint8 {
	tone := patch(float32(x), float32(z))
	return code(farSky*tone, facing(n)*tone, 0)
}

// addFace adds the triangles of a face of four corners, counter-clockwise
// from outside from its lower left, that corners name (0, 1, 2, 0, 2, 3
// for all of it), with the tile repeated as on a joined face of wide by
// high blocks.
func (m *Mesh) addFace(p [4]vec, corners []int, n vec, tile world.Tile, wide, high float32, col [3]uint8) {
	u0, v0, u1, v1 := atlas.UV(tile)
	uv := [4][2]float32{{u0, v1}, {u0 + (u1-u0)*max(wide, 1), v1}, {u0 + (u1-u0)*max(wide, 1), v1 + (v0-v1)*max(high, 1)}, {u0, v1 + (v0-v1)*max(high, 1)}}
	rep := [4][2]float32{{0, 0}, {float32(float64(max(wide, 1)) * repeatShrink), 0}, {float32(float64(max(wide, 1)) * repeatShrink), float32(float64(max(high, 1)) * repeatShrink)}, {0, float32(float64(max(high, 1)) * repeatShrink)}}
	for _, i := range corners {
		m.Positions = append(m.Positions, p[i][0], p[i][1], p[i][2])
		m.UVs = append(m.UVs, uv[i][0], uv[i][1])
		m.Repeats = append(m.Repeats, rep[i][0], rep[i][1])
		m.Normals = append(m.Normals, n[0], n[1], n[2])
		m.Colors = append(m.Colors, col[0], col[1], col[2], 255)
	}
}

// Append adds the faces of o to m.
func (m *Mesh) Append(o Mesh) {
	m.Positions = append(m.Positions, o.Positions...)
	m.Normals = append(m.Normals, o.Normals...)
	m.UVs = append(m.UVs, o.UVs...)
	m.Repeats = append(m.Repeats, o.Repeats...)
	m.Colors = append(m.Colors, o.Colors...)
}

// A Panel is a flat thing on a far view's Round (keep.Panel): it faces
// out along Out across the level from its middle X, Z, Wide across, from
// Low to High, made of Block.
type Panel struct {
	X, Z      float64
	Out       [2]float64
	Wide      float64
	Low, High float64
	Block     world.BlockID
}

// Panels builds panels, each a face a little out from where it stands,
// lit as Rounds are; a block that glows (a lit window) is drawn as its
// own light, at every hour, as the chunks draw it. Positions are in
// blocks from lo.
func Panels(panels []Panel, lo [3]float64) Mesh {
	var m Mesh
	for _, p := range panels {
		n := vec{float32(p.Out[0]), 0, float32(p.Out[1])}
		// Across, to the right seen from outside (looking along -Out).
		right := [2]float64{p.Out[1], -p.Out[0]}
		at := func(a, y float64) vec {
			x := p.X + p.Out[0]*0.1 + right[0]*a - lo[0]
			z := p.Z + p.Out[1]*0.1 + right[1]*a - lo[2]
			return vec{float32(x), float32(y - lo[1]), float32(z)}
		}
		h := p.Wide / 2
		col := roundLight(n, p.X, p.Z)
		if p.Block.Glows() {
			col = selfLit
		}
		m.addFace([4]vec{at(-h, p.Low), at(h, p.Low), at(h, p.High), at(-h, p.High)}, []int{0, 1, 2, 0, 2, 3}, n, p.Block.Tile(world.FaceSide), float32(p.Wide), float32(p.High-p.Low), col)
	}
	return m
}
