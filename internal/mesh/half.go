package mesh

import "github.com/TysonLabs/emberkeep/internal/world"

// Blocks that have lost pieces or are of several types, at half fineness:
// what is drawn of them from afar (docs/fine-building.md, "Distance").

// halfSide is how many cubes a side a block has at half fineness: 12 cm.
const halfSide = world.Parts / 2

// halfPart is a block at half fineness: the type of each cube, x first,
// then z, then y, and Air for one that is not there.
type halfPart [halfSide * halfSide * halfSide]world.BlockID

func (h *halfPart) at(x, y, z int) world.BlockID { return h[(y*halfSide+z)*halfSide+x] }

// halfOf gives the block of main type b at half fineness. Each group of 2 x
// 2 x 2 small cubes becomes one of the type most of them are, the lowest ID
// in a tie. It is left out when fewer than two are there, as in a piece at
// half fineness (internal/detail): so a post or a rail one small cube thick
// does not go away, and a knob does.
func halfOf(b world.BlockID, p *world.Part) *halfPart {
	out := new(halfPart)
	mixed := p.Mixed()
	for i := range out {
		x, z, y := i%halfSide*2, i/halfSide%halfSide*2, i/(halfSide*halfSide)*2
		var kinds [8]world.BlockID
		filled := 0
		for k := range 8 {
			sx, sy, sz := x+k&1, y+k>>1&1, z+k>>2
			if !p.Has(sx, sy, sz) {
				continue
			}
			kinds[filled] = b
			if mixed {
				kinds[filled] = p.Kind(b, sx, sy, sz)
			}
			filled++
		}
		if filled >= 2 {
			out[i] = commonest(kinds[:filled])
		}
	}
	return out
}

// commonest gives the type there is most of, the lowest ID in a tie.
func commonest(kinds []world.BlockID) world.BlockID {
	best, most := kinds[0], 0
	for _, k := range kinds {
		n := 0
		for _, o := range kinds {
			if o == k {
				n++
			}
		}
		if n > most || n == most && k < best {
			best, most = k, n
		}
	}
	return best
}

// halves keeps the half-fine blocks of one chunk while it is meshed: a
// block is asked for by itself and by the six beside it.
type halves map[[3]int]*halfPart

func (h halves) of(at [3]int, b world.BlockID, p *world.Part) *halfPart {
	q := h[at]
	if q == nil {
		q = halfOf(b, p)
		h[at] = q
	}
	return q
}

// addHalfPart is addPart at half fineness. Against a block of the same
// cell, which is drawn at half fineness too, a face shows where that one
// has no cube. The next cell may be drawn with every small cube: there a
// face shows if any of the four small cubes it meets is gone. A cube that
// is gone at half fineness has one of those gone too, so nothing is open
// whichever way the next cell is drawn.
func (m *Mesh) addHalfPart(w *world.World, b world.BlockID, p *world.Part, cell, origin [3]int, shade shader, known halves) {
	const n = halfSide
	at := [3]int{origin[0] + cell[0], origin[1] + cell[1], origin[2] + cell[2]}
	h, mixed := known.of(at, b, p), p.Mixed()
	for i := range sides {
		s := &sides[i]
		o := outsideOf(w, at, s)
		other := otherCell(cell, s)
		var beside *halfPart
		if o.part != nil && !other {
			beside = known.of([3]int{at[0] + s.offset[0], at[1] + s.offset[1], at[2] + s.offset[2]}, o.block, o.part)
		}
		m.addCubeFaces(n, cell, s, func(c [3]int) partFace {
			kind := h.at(c[0], c[1], c[2])
			if kind == world.Air {
				return partFace{}
			}
			x, y, z := c[0]+s.offset[0], c[1]+s.offset[1], c[2]+s.offset[2]
			outer := x < 0 || x >= n || y < 0 || y >= n || z < 0 || z >= n
			switch {
			case !outer:
				if h.at(x, y, z) != world.Air {
					return partFace{}
				}
			case o.hidden:
				return partFace{}
			case beside != nil:
				if beside.at((x+n)%n, (y+n)%n, (z+n)%n) != world.Air {
					return partFace{}
				}
			case o.part != nil:
				if meets(o.part, c, s) {
					return partFace{}
				}
			}
			tile := partTile(kind, mixed, s, !outer || o.block.Opaque())
			return partFace{shown: true, tile: tile, colour: shade(kind, tile, s, faceMiddle(at, c, s, n))}
		})
	}
}

// meets reports whether all four small cubes of the next block p that the
// half-fine cube c touches on side s are there.
func meets(p *world.Part, c [3]int, s *side) bool {
	na, ra, ua := axisOf(s.normal), axisOf(s.right), axisOf(s.up)
	var q [3]int
	if s.offset[na] < 0 {
		q[na] = world.Parts - 1
	}
	for k := range 4 {
		q[ra], q[ua] = c[ra]*2+k&1, c[ua]*2+k>>1
		if !p.Has(q[0], q[1], q[2]) {
			return false
		}
	}
	return true
}
