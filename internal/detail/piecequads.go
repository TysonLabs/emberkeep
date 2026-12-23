package detail

// OWNER: PIECES. This file turns pieces into faces: a piece's own list,
// worked out once (the instancing data), and that list put into a cell
// for each Placement. What is here is a first, plain one: one quad for
// every voxel face that can be seen. The real one joins faces. Keep the
// signatures and what they promise.

// PieceQuad is one face of a piece, in the piece's own voxels: At is the
// rectangle's corner with the lowest x, y and z, measured in voxels from
// the piece's lowest corner, and W and H are its size along the Right and
// Up axes of Sides[Side], as a Quad's.
type PieceQuad struct {
	At   [3]int16
	Side uint8
	W, H uint16
	Mat  Material
}

// Quads gives the piece's faces: every voxel's at full fineness, or at
// half fineness (the stand-in drawn at Level Fine), where 2 x 2 x 2
// voxels counted from the anchor are one cube of the material most of
// them have, or none when fewer than two are filled. The list is shared:
// never change it.
func (p *Piece) Quads(half bool) []PieceQuad {
	if half {
		return p.half
	}
	return p.full
}

// pieceQuads works out Quads.
func pieceQuads(p *Piece, half bool) []PieceQuad {
	step := 1
	at := p.At
	var lo [3]int
	if half {
		step = 2
		// Groups are counted from the anchor, so a stand-in whose anchor
		// is put on an even voxel of a block stays on that block's 6 cm
		// grid.
		for a := range lo {
			lo[a] = -(p.Anchor[a] & 1)
		}
		at = func(x, y, z int) Material {
			gx, gy, gz := lo[0]+floorDiv(x-lo[0], 2)*2, lo[1]+floorDiv(y-lo[1], 2)*2, lo[2]+floorDiv(z-lo[2], 2)*2
			var seen [8]Material
			var count [8]int
			kinds, filled := 0, 0
			for i := 0; i < 8; i++ {
				m := p.At(gx+i&1, gy+i>>1&1, gz+i>>2&1)
				if m == Empty {
					continue
				}
				filled++
				k := 0
				for k < kinds && seen[k] != m {
					k++
				}
				if k == kinds {
					seen[k] = m
					kinds++
				}
				count[k]++
			}
			if filled < 2 {
				return Empty
			}
			best := 0
			for k := 1; k < kinds; k++ {
				if count[k] > count[best] || count[k] == count[best] && seen[k] < seen[best] {
					best = k
				}
			}
			return seen[best]
		}
	}
	var out []PieceQuad
	for y := lo[1]; y < p.Size[1]; y += step {
		for z := lo[2]; z < p.Size[2]; z += step {
			for x := lo[0]; x < p.Size[0]; x += step {
				m := at(x, y, z)
				if m == Empty {
					continue
				}
				for side := range Sides {
					s := &Sides[side]
					if at(x+s.Normal[0]*step, y+s.Normal[1]*step, z+s.Normal[2]*step) != Empty {
						continue
					}
					q := PieceQuad{At: [3]int16{int16(x), int16(y), int16(z)}, Side: uint8(side), W: uint16(step), H: uint16(step), Mat: m}
					if s.Normal[s.Axis] > 0 {
						q.At[s.Axis] += int16(step)
					}
					out = append(out, q)
				}
			}
		}
	}
	return out
}

// meshPieces gives the faces of every piece placed in a dressed cell, in
// voxels from the cell's lowest corner, and how many placements named a
// piece lib does not have. half takes each piece at half fineness. The
// quads come in the order of d.Places, and of Quads within a piece.
func meshPieces(d *Dressed, lib *Library, light Light, half bool) (out []Quad, missing int) {
	origin := d.Cell.Origin()
	for i := range d.Places {
		pl := &d.Places[i]
		p := lib.Piece(pl.Piece)
		if p == nil {
			missing++
			continue
		}
		for _, pq := range p.Quads(half) {
			q := pl.quad(p.Anchor, pq, origin)
			lit(light, origin, &q)
			out = append(out, q)
		}
	}
	return out, missing
}

// quad puts one face of a piece whose anchor voxel is anchor into the
// world, in voxels from origin (a cell's lowest block).
func (p *Placement) quad(anchor [3]int, pq PieceQuad, origin [3]int) Quad {
	s := &Sides[pq.Side]
	a := [3]int{int(pq.At[0]), int(pq.At[1]), int(pq.At[2])}
	b := a
	b[s.RightAxis] += int(pq.W)
	b[s.UpAxis] += int(pq.H)
	a, b = p.point(anchor, a), p.point(anchor, b)
	side := sideOf(p.vector(s.Normal))
	t := &Sides[side]
	q := Quad{Side: uint8(side), Mat: pq.Mat}
	for k := 0; k < 3; k++ {
		q.At[k] = int16(min(a[k], b[k]) - origin[k]*Voxels)
	}
	q.W, q.H = uint16(abs(a[t.RightAxis]-b[t.RightAxis])), uint16(abs(a[t.UpAxis]-b[t.UpAxis]))
	return q
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
