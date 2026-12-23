package detail

// OWNER: PIECES. This file turns pieces into faces: a piece's own list,
// worked out once when it is read (the instancing data), and that list
// put into a cell for each Placement, with the light of its place.

// PieceQuad is one face of a piece, in the piece's own voxels: At is the
// rectangle's corner with the lowest x, y and z, measured in voxels from
// the piece's lowest corner, and W and H are its size along the Right and
// Up axes of Sides[Side], as a Quad's. Faces of one material that lie in
// one plane are joined into rectangles as large as they go.
type PieceQuad struct {
	At   [3]int16
	Side uint8
	W, H uint16
	Mat  Material
	// Sway says the face is of voxels that move in the wind (the
	// palette's "sway"). A swaying face never joins one that stands.
	Sway bool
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

// pieceVoxel is what fills one place of a piece's grid.
type pieceVoxel struct {
	mat  Material
	sway bool
}

// pieceGrid is a piece's voxels at full or at half fineness: n places a
// side, each step voxels wide, the first at lo.
type pieceGrid struct {
	lo, n [3]int
	step  int
	vox   []pieceVoxel
}

func (g *pieceGrid) at(c [3]int) pieceVoxel {
	for a := 0; a < 3; a++ {
		if c[a] < 0 || c[a] >= g.n[a] {
			return pieceVoxel{}
		}
	}
	return g.vox[(c[1]*g.n[2]+c[2])*g.n[0]+c[0]]
}

// gridOf gives a piece's grid. At half fineness the groups are counted
// from the anchor, so a stand-in whose anchor is put on an even voxel of
// a block stays on that block's 6 cm grid.
func gridOf(p *Piece, half bool) *pieceGrid {
	g := &pieceGrid{n: p.Size, step: 1}
	if half {
		g.step = 2
		for a := range g.lo {
			g.lo[a] = -(p.Anchor[a] & 1)
			g.n[a] = (p.Size[a] - g.lo[a] + 1) / 2
		}
	}
	g.vox = make([]pieceVoxel, g.n[0]*g.n[1]*g.n[2])
	i := 0
	for y := 0; y < g.n[1]; y++ {
		for z := 0; z < g.n[2]; z++ {
			for x := 0; x < g.n[0]; x++ {
				vx, vy, vz := g.lo[0]+x*g.step, g.lo[1]+y*g.step, g.lo[2]+z*g.step
				if half {
					g.vox[i] = halfVoxel(p, vx, vy, vz)
				} else {
					g.vox[i] = pieceVoxel{p.At(vx, vy, vz), p.Sway(vx, vy, vz)}
				}
				i++
			}
		}
	}
	return g
}

// halfVoxel gives the one cube that stands for the 2 x 2 x 2 voxels from
// (x, y, z): the material most of them have (of two as many, the one
// that comes first in the palette of the piece's own file), and nothing when fewer than two are filled. It sways
// when most of its voxels of that material do.
func halfVoxel(p *Piece, x, y, z int) pieceVoxel {
	var seen [8]Material
	var count, sways [8]int
	kinds, filled := 0, 0
	for i := 0; i < 8; i++ {
		vx, vy, vz := x+i&1, y+i>>1&1, z+i>>2&1
		m := p.At(vx, vy, vz)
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
		if p.Sway(vx, vy, vz) {
			sways[k]++
		}
	}
	if filled < 2 {
		return pieceVoxel{}
	}
	best := 0
	for k := 1; k < kinds; k++ {
		if count[k] > count[best] || count[k] == count[best] && p.before(seen[k], seen[best]) {
			best = k
		}
	}
	return pieceVoxel{seen[best], sways[best]*2 > count[best]}
}

// before reports whether material a comes before b in the palette of the
// piece's file. The materials' own numbers must not decide anything that
// is drawn: they go by what was loaded first.
func (p *Piece) before(a, b Material) bool {
	for _, m := range p.order {
		if m == a || m == b {
			return m == a && a != b
		}
	}
	return false
}

// pieceQuads works out Quads: for each side, and each plane of the grid
// across it, the faces that can be seen, joined into rectangles by
// internal/mesh/join.go's greedy rule (as wide as it goes along Right,
// then as tall as it goes along Up). The order is the same every time:
// by side, by plane, then by row and column.
func pieceQuads(p *Piece, half bool) []PieceQuad {
	g := gridOf(p, half)
	var out []PieceQuad
	var mask []pieceVoxel
	for side := range Sides {
		s := &Sides[side]
		// The plane's own axes run the positive way along RightAxis and
		// UpAxis, whichever way Right and Up point: a rectangle is the
		// same either way, and At is its lowest corner.
		nu, nv := g.n[s.RightAxis], g.n[s.UpAxis]
		if cap(mask) < nu*nv {
			mask = make([]pieceVoxel, nu*nv)
		}
		mask = mask[:nu*nv]
		for d := 0; d < g.n[s.Axis]; d++ {
			any := false
			for v := 0; v < nv; v++ {
				for u := 0; u < nu; u++ {
					var c [3]int
					c[s.Axis], c[s.RightAxis], c[s.UpAxis] = d, u, v
					vox := g.at(c)
					if vox.mat != Empty {
						c[s.Axis] += s.Normal[s.Axis]
						if g.at(c).mat != Empty {
							vox = pieceVoxel{}
						}
					}
					mask[v*nu+u] = vox
					any = any || vox.mat != Empty
				}
			}
			if !any {
				continue
			}
			for v := 0; v < nv; v++ {
				for u := 0; u < nu; u++ {
					vox := mask[v*nu+u]
					if vox.mat == Empty {
						continue
					}
					w := 1
					for u+w < nu && mask[v*nu+u+w] == vox {
						w++
					}
					h := 1
				grow:
					for v+h < nv {
						for k := 0; k < w; k++ {
							if mask[(v+h)*nu+u+k] != vox {
								break grow
							}
						}
						h++
					}
					for j := 0; j < h; j++ {
						for k := 0; k < w; k++ {
							mask[(v+j)*nu+u+k] = pieceVoxel{}
						}
					}
					var c [3]int
					c[s.Axis], c[s.RightAxis], c[s.UpAxis] = d, u, v
					if s.Normal[s.Axis] > 0 {
						c[s.Axis]++
					}
					q := PieceQuad{Side: uint8(side), W: uint16(w * g.step), H: uint16(h * g.step), Mat: vox.mat, Sway: vox.sway}
					for a := 0; a < 3; a++ {
						q.At[a] = int16(g.lo[a] + c[a]*g.step)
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
//
// It needs only d.Cell and d.Places, so it may be handed a Dressed
// without its rim (a job for the pieces alone). It asks d.Stopped()
// before each placement and returns at once, with nothing, when the
// build was called off.
//
// Wave 1 has no way to draw a face that sways: a Quad does not say so,
// and a swaying face is baked as one that stands (PieceQuad.Sway).
func meshPieces(d *Dressed, lib *Library, light Light, half bool) (out []Quad, missing int) {
	origin := d.Cell.Origin()
	n := 0
	for i := range d.Places {
		if p := lib.Piece(d.Places[i].Piece); p != nil {
			n += len(p.Quads(half))
		}
	}
	if n > 0 {
		out = make([]Quad, 0, n)
	}
	for i := range d.Places {
		if d.Stopped() {
			return nil, 0
		}
		pl := &d.Places[i]
		p := lib.Piece(pl.Piece)
		if p == nil {
			missing++
			continue
		}
		for _, pq := range p.Quads(half) {
			q := pl.quad(p.Anchor, pq, origin)
			pieceLit(light, origin, &q)
			out = append(out, q)
		}
	}
	return out, missing
}

// pieceLitWhole is the longest side, in voxels, of a face of a piece that
// is lit by one sample at its middle: a quarter block, the spacing of the
// shell's light grid (docs/detail.md, "Meshing"). A larger face (a door
// leaf, a bench's seat) is lit at its four corners, so a torch's pool or
// a shadow's edge runs across it.
const pieceLitWhole = Voxels / 4

// pieceLit gives a placed face its light. A sample is one walk to the
// sun, so a small face takes one and a large one four; none is taken for
// a face that glows itself. Each corner is sampled half a voxel in from
// the corner, so that a face standing against a wall is not lit from
// inside the wall.
func pieceLit(light Light, origin [3]int, q *Quad) {
	if q.Mat.Def().Glow {
		q.Light = [4]Code{SelfLit, SelfLit, SelfLit, SelfLit}
		return
	}
	c := q.Corners()
	var mid [3]float32
	for a := 0; a < 3; a++ {
		mid[a] = float32(origin[a]) + (c[0][a]+c[2][a])/2
	}
	if q.W <= pieceLitWhole && q.H <= pieceLitWhole {
		l := Code(light.At(mid, int(q.Side)))
		q.Light = [4]Code{l, l, l, l}
		return
	}
	const in = 0.5 / Voxels
	for k := range c {
		var p [3]float32
		for a := 0; a < 3; a++ {
			p[a] = float32(origin[a]) + c[k][a]
			switch {
			case p[a] < mid[a]:
				p[a] += in
			case p[a] > mid[a]:
				p[a] -= in
			}
		}
		q.Light[k] = Code(light.At(p, int(q.Side)))
	}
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
