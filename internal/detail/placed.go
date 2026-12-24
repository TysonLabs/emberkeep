package detail

// PlacedQuad is one face of a piece that stands in the world: its lowest
// corner in the world's voxels, the side it looks to, and its size in
// voxels along that side's right and up axes.
type PlacedQuad struct {
	At         [3]int
	Side, W, H int
	Mat        Material
}

// Quad gives a face of a piece (Piece.Quads), whose anchor voxel is
// anchor, where the placement puts it. It is for what the client draws of
// a piece outside a cell: the ground cover (cmd/emberkeep/cover.go).
func (p *Placement) Quad(anchor [3]int, pq PieceQuad) PlacedQuad {
	var origin [3]int // in blocks: a Quad's own numbers are too small for the world's voxels
	for a := range origin {
		origin[a] = floorDiv(int(p.At[a]), Voxels)
	}
	q := p.quad(anchor, pq, origin)
	out := PlacedQuad{Side: int(q.Side), W: int(q.W), H: int(q.H), Mat: q.Mat}
	for a := range out.At {
		out.At[a] = origin[a]*Voxels + int(q.At[a])
	}
	return out
}
