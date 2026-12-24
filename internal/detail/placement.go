package detail

// Placement is one piece standing in the world.
//
// A piece is modelled facing south: its front is its +z side. Placing it
// does, in this order:
//
//  1. Mirror, if set: flip it west to east about its anchor voxel. A
//     house's left shutter, mirrored, is its right shutter; the Keep's
//     plan is the same either side of its mirror line.
//  2. Turn: quarter turns clockwise seen from above, about the anchor
//     voxel. 0 faces south, 1 west, 2 north, 3 east.
//  3. Move the anchor voxel to At.
//
// Both pivot on the middle of the anchor voxel, so voxels stay on the
// world's 3 cm grid.
type Placement struct {
	// Piece is the piece's name in the Library.
	Piece string
	// At is the world's voxel the anchor voxel goes to: a block's place
	// times Voxels, plus 0 to Voxels-1.
	At     [3]int32
	Turn   uint8
	Mirror bool
}

// vector turns a direction of the piece into the world's.
func (p *Placement) vector(v [3]int) [3]int {
	if p.Mirror {
		v[0] = -v[0]
	}
	for t := uint8(0); t < p.Turn&3; t++ {
		v[0], v[2] = -v[2], v[0]
	}
	return v
}

// Voxel gives the world's voxel that the piece's voxel (x, y, z) goes to,
// for a piece whose anchor voxel is anchor.
func (p *Placement) Voxel(anchor [3]int, x, y, z int) [3]int {
	d := p.vector([3]int{x - anchor[0], y - anchor[1], z - anchor[2]})
	return [3]int{int(p.At[0]) + d[0], int(p.At[1]) + d[1], int(p.At[2]) + d[2]}
}

// Local is Voxel the other way: the piece's voxel that goes to the world's
// voxel v.
func (p *Placement) Local(anchor, v [3]int) [3]int {
	d := [3]int{v[0] - int(p.At[0]), v[1] - int(p.At[1]), v[2] - int(p.At[2])}
	for t := uint8(0); t < p.Turn&3; t++ {
		d[0], d[2] = d[2], -d[0]
	}
	if p.Mirror {
		d[0] = -d[0]
	}
	return [3]int{d[0] + anchor[0], d[1] + anchor[1], d[2] + anchor[2]}
}

// point gives the world's grid point (a voxel's corner) that the piece's
// grid point pt goes to. Points are turned about the middle of the anchor
// voxel, so the sum is worked in half voxels.
func (p *Placement) point(anchor [3]int, pt [3]int) [3]int {
	d := p.vector([3]int{2*(pt[0]-anchor[0]) - 1, 2*(pt[1]-anchor[1]) - 1, 2*(pt[2]-anchor[2]) - 1})
	return [3]int{int(p.At[0]) + (d[0]+1)/2, int(p.At[1]) + (d[1]+1)/2, int(p.At[2]) + (d[2]+1)/2}
}
