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
	for cy := -1; cy <= n[1]; cy++ {
		for cz := -1; cz <= n[2]; cz++ {
			for cx := -1; cx <= n[0]; cx++ {
				looks[((cy+1)*m2+cz+1)*m0+cx+1] = cellLook(w, lo, [3]int{cx, cy, cz}, cell)
			}
		}
	}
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
					if b == world.Air {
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
func cellLook(w *world.World, lo, c [3]int, cell int) world.BlockID {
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
