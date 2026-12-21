package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/world"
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
}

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
					looks[((cy+1)*m2+cz+1)*m0+cx+1] = cellLook(w, lo, [3]int{cx, cy, cz}, cell, o.Look)
				}
			}
		}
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
				m.joinCells(plane, n[ra], n[ua], s, depth, na, ra, ua, cell, n)
			}
		}
	}
	return m
}

// cellLook is the look of one cell: Air when fewer than half its blocks
// are opaque, else the opaque block it has most of.
func cellLook(w *world.World, lo, c [3]int, cell int, look func(world.BlockID) world.BlockID) world.BlockID {
	// The opaque blocks in the cell and how many of each; a cell has few
	// kinds, and custom blocks (#297) have IDs past 255.
	type kind struct {
		b world.BlockID
		n int
	}
	var kinds [8]kind
	found := kinds[:0]
	opaque := 0
	for y := lo[1] + c[1]*cell; y < lo[1]+(c[1]+1)*cell; y++ {
		for z := lo[2] + c[2]*cell; z < lo[2]+(c[2]+1)*cell; z++ {
			for x := lo[0] + c[0]*cell; x < lo[0]+(c[0]+1)*cell; x++ {
				b := w.At(x, y, z)
				if !b.Opaque() {
					continue
				}
				if look != nil {
					b = look(b)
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
			}
		}
	}
	if 2*opaque < cell*cell*cell {
		return world.Air
	}
	best := found[0]
	for _, k := range found[1:] {
		if k.n > best.n || k.n == best.n && k.b < best.b {
			best = k
		}
	}
	return best.b
}

// joinCells adds the faces of one plane of cells, joining cells of one
// look into rectangles: each row into runs, then runs of the same start
// and width in the rows above. plane holds the look of each cell's face,
// or Air for none, wide cells across and high up.
func (m *Mesh) joinCells(plane []world.BlockID, wide, high int, s *side, depth, na, ra, ua, cell int, n [3]int) {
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
