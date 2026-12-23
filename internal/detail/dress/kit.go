package dress

import "github.com/TysonLabs/emberkeep/internal/detail"

// OWNER: ARCHITECT. The kit: the helpers every recipe of this package
// may use. They are the ONLY package-level names without a recipe's own
// prefix. Every other name declared at package level in NAME.go (and in
// NAME_more.go) begins with NAME: stoneTones, houseOwns, rooftileSlope.
// Two builders' files then never declare one name, and merge without a
// word to each other; TestEveryNameHasItsRecipesPrefix holds it. A helper
// that two recipes need is asked of the architect, who adds it here.

// walls are the four sides a wall can face, as indexes into detail.Sides:
// east, west, south, north.
var walls = [4]int{0, 1, 4, 5}

// open reports whether the block on a side of c's hides nothing.
func open(c *detail.Context, side int) bool {
	n := &detail.Sides[side].Normal
	return c.Open(n[0], n[1], n[2])
}

// face gives the cube at (a, b) of the layer depth cubes in from a side
// of a block: a runs along the side's level axis (east for a side that
// faces north or south, south for one that faces east or west; east and
// south for the top and the bottom) and b along the other (up, or south).
func face(side, a, b, depth int) (x, y, z int) {
	s := &detail.Sides[side]
	var p [3]int
	p[s.Axis] = depth
	if s.Normal[s.Axis] > 0 {
		p[s.Axis] = detail.Cubes - 1 - depth
	}
	switch s.Axis {
	case 0:
		p[2], p[1] = a, b
	case 1:
		p[0], p[2] = a, b
	default:
		p[0], p[1] = a, b
	}
	return p[0], p[1], p[2]
}

// along gives the level axis a wall's side runs along: 2 (south) for a
// side that faces east or west, 0 (east) for one that faces north or
// south.
func along(side int) int { return 2 - detail.Sides[side].Axis }

// fdiv and fmod divide rounding down, so a pattern counted on the world's
// grid has no seam at 0.
func fdiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func fmod(a, b int) int { return a - fdiv(a, b)*b }

// turns gives, for each side a wall can face, the quarter turns that
// make a piece face that way, and whether the piece's east then runs the
// way the wall's own axis grows (east, or south).
var turns = [6]struct {
	turn int
	with bool
}{0: {3, false}, 1: {1, true}, 4: {0, true}, 5: {2, false}}

// put places a piece against the side of a block that faces side. The
// piece is wide voxels wide. t is the voxel of the block, along the wall
// (east, or south), where the piece's low end goes; y is its foot, in
// voxels from the block's; and o how far out from the block's face its
// back is, in voxels: 0 is against the face, -2 inside a recess one small
// cube deep. Every piece of the house has its anchor at its lowest
// corner. Keep t, y, o and wide even, so that the piece at half fineness
// stays on the 6 cm grid.
func put(out *detail.Block, side int, piece string, t, y, o, wide int, mirror bool) {
	s := &detail.Sides[side]
	f := turns[side]
	var v [3]int
	v[along(side)] = t
	if f.with == mirror {
		v[along(side)] = t + wide - 1
	}
	v[1] = y
	v[s.Axis] = -1 - o
	if s.Normal[s.Axis] > 0 {
		v[s.Axis] = detail.Voxels + o
	}
	out.Place(piece, v[0], v[1], v[2], f.turn, mirror)
}

// step gives the block (d along the wall, dy up, o out from it) from a
// block of a wall that faces side.
func step(side, d, dy, o int) (dx, dyOut, dz int) {
	n := &detail.Sides[side].Normal
	var v [3]int
	v[along(side)] = d
	v[0] += o * n[0]
	v[2] += o * n[2]
	return v[0], dy, v[2]
}

// stand places a piece whose anchor is not at its corner (the pieces of
// data/pieces that are not the house's own) before a wall that faces
// side, facing out from it: its anchor at t along the wall, y up, and o
// voxels out from the block's face (below 0 is back under a jetty), all
// in voxels of the block; quarter turns it a quarter more.
func stand(out *detail.Block, side int, piece string, t, y, o, quarter int) {
	s := &detail.Sides[side]
	var v [3]int
	v[along(side)] = t
	v[1] = y
	v[s.Axis] = -1 - o
	if s.Normal[s.Axis] > 0 {
		v[s.Axis] = detail.Voxels + o
	}
	out.Place(piece, v[0], v[1], v[2], (turns[side].turn+quarter)%4, false)
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
