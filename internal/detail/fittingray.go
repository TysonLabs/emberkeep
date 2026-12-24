package detail

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// FittingShape is the voxels of one fitting where it is in the world. Its
// box (Lo up to, not including, Hi) is mostly air for a chair or a bed: what
// a player points at, and where a toy sits, goes by the voxels. The zero
// value has none.
type FittingShape struct {
	Lo, Hi [3]int // in the world's voxels
	piece  *Piece
	place  Placement
}

// ShapeOf gives the voxels of a fitting. s is its kind.
func ShapeOf(lib *Library, s *fitting.Spec, home [3]int, f world.Fitting) FittingShape {
	lo, hi := s.Box(home, f)
	return FittingShape{Lo: lo, Hi: hi, piece: lib.Piece(s.Piece), place: FittingPlacement(s, home, f)}
}

// Solid reports whether the fitting fills a voxel of the world.
func (s *FittingShape) Solid(v [3]int) bool {
	if s.piece == nil {
		return false
	}
	p := s.place.Local(s.piece.Anchor, v)
	return s.piece.At(p[0], p[1], p[2]) != Empty
}

// Meet finds the first voxel of the fitting on a line from a point along
// dir, which has length 1: the voxel, the way the side met looks, and how
// far along it is. All are in blocks but the voxel. ok is false when the
// line meets none within reach, or starts in one.
func (s *FittingShape) Meet(from, dir [3]float64, reach float64) (voxel, face [3]int, far float64, ok bool) {
	if s.piece == nil {
		return voxel, face, 0, false
	}
	in, out, axis := 0.0, reach*Voxels, -1
	for a := range from {
		from[a] *= Voxels
		lo, hi := float64(s.Lo[a]), float64(s.Hi[a])
		if dir[a] == 0 {
			if from[a] < lo || from[a] >= hi {
				return voxel, face, 0, false
			}
			continue
		}
		p, q := (lo-from[a])/dir[a], (hi-from[a])/dir[a]
		if p = min(p, q); p > in {
			in, axis = p, a
		}
		out = min(out, max((lo-from[a])/dir[a], q))
	}
	if in > out {
		return voxel, face, 0, false
	}
	// next is how far along the line leaves the voxel on each axis.
	var next [3]float64
	for a := range from {
		voxel[a] = min(max(int(math.Floor(from[a]+dir[a]*in)), s.Lo[a]), s.Hi[a]-1)
		next[a] = math.Inf(1)
		if dir[a] > 0 {
			next[a] = (float64(voxel[a]+1) - from[a]) / dir[a]
		} else if dir[a] < 0 {
			next[a] = (float64(voxel[a]) - from[a]) / dir[a]
		}
	}
	for far = in; far <= out; {
		if s.Solid(voxel) {
			if axis < 0 {
				return voxel, face, 0, false
			}
			face[axis] = 1
			if dir[axis] > 0 {
				face[axis] = -1
			}
			return voxel, face, far / Voxels, true
		}
		axis = 0
		for a := range next {
			if next[a] < next[axis] {
				axis = a
			}
		}
		far = next[axis]
		if dir[axis] > 0 {
			voxel[axis]++
		} else {
			voxel[axis]--
		}
		next[axis] += 1 / math.Abs(dir[axis])
	}
	return voxel, face, 0, false
}

// edge is how far below the top of a part of a fitting its side still
// counts as the edge of that top, in voxels: the front of a chair's seat.
const edge = Voxels / 4

// Seat gives the voxel a thing sits in when a line along dir meets the side
// of the fitting's voxel that looks along face: over the voxel for a side
// that looks up, and over the first voxel straight below for one that looks
// sideways. A ledge no deeper than edge is no seat, such as a rail of a
// chair's back: what is below in front of it is, the chair's own seat. When
// there is nothing below, it is on the ledge, or over the voxel met if that
// is by an edge. ok is false for a side with nothing to sit on.
func (s *FittingShape) Seat(voxel, face [3]int, dir [3]float64) (at [3]int, ok bool) {
	if face[1] < 0 {
		return at, false
	}
	var ledge [3]int
	if face[1] > 0 {
		at = [3]int{voxel[0], voxel[1] + 1, voxel[2]}
		ok = true
	} else {
		at, ok = s.below([3]int{voxel[0] + face[0], voxel[1], voxel[2] + face[2]})
	}
	for found := false; ok; found = true {
		front, thin := s.ledge(at, dir)
		if !thin {
			return at, true
		}
		if !found {
			ledge = at
		}
		if at, ok = s.below(front); !ok {
			return ledge, true
		}
	}
	at = voxel
	for range edge {
		if at[1]++; !s.Solid(at) {
			return at, true
		}
	}
	return at, false
}

// below gives the voxel over the first one of the fitting straight below
// at, which is empty.
func (s *FittingShape) below(at [3]int) ([3]int, bool) {
	for ; at[1] > s.Lo[1]; at[1]-- {
		if s.Solid([3]int{at[0], at[1] - 1, at[2]}) {
			return at, true
		}
	}
	return at, false
}

// ledge reports whether what is under the voxel at is a ledge: no deeper
// than edge along x or z, whichever dir goes along most. front is the first
// voxel in front of it, where the line came from, and lower than at.
func (s *FittingShape) ledge(at [3]int, dir [3]float64) (front [3]int, thin bool) {
	a, step := 0, 1
	if math.Abs(dir[2]) > math.Abs(dir[0]) {
		a = 2
	}
	if dir[a] > 0 {
		step = -1
	}
	at[1]--
	deep, back := 1, at
	for back[a] -= step; deep <= edge && s.Solid(back); back[a] -= step {
		deep++
	}
	front = at
	for front[a] += step; deep <= edge && s.Solid(front); front[a] += step {
		deep++
	}
	return front, deep <= edge
}

// maxRim is how high a rim round a seat a thing may stand on, in voxels:
// that of a barrel's lid.
const maxRim = 2

// Rest gives how far to move a box that sits in the voxel at (Seat) so that
// the fitting's voxels are not in it. It goes up on a low rim if that is
// enough. Otherwise it goes along x and z, the least way to where as few of
// them as can be are in it, and stays over at.
func (s *FittingShape) Rest(lo, hi, at [3]int) (by [3]int) {
	for up := range maxRim + 1 {
		l, h := lo, hi
		l[1] += up
		h[1] += up
		if s.clear(l, h) {
			return [3]int{0, up, 0}
		}
	}
	dx, dz := s.slide(lo, hi, at)
	return [3]int{dx, 0, dz}
}

// clear reports whether none of the fitting's voxels are in a box.
func (s *FittingShape) clear(lo, hi [3]int) bool {
	for x := max(s.Lo[0], lo[0]); x < min(s.Hi[0], hi[0]); x++ {
		for y := max(s.Lo[1], lo[1]); y < min(s.Hi[1], hi[1]); y++ {
			for z := max(s.Lo[2], lo[2]); z < min(s.Hi[2], hi[2]); z++ {
				if s.Solid([3]int{x, y, z}) {
					return false
				}
			}
		}
	}
	return true
}

// slide is the way along x and z that Rest gives.
func (s *FittingShape) slide(lo, hi, at [3]int) (dx, dz int) {
	// How many voxels are at each place, between the box's bottom and top,
	// for the places the box can go to.
	type column struct{ x, z, n int }
	var in []column
	w, d := hi[0]-lo[0], hi[2]-lo[2]
	for x := max(s.Lo[0], lo[0]-w); x < min(s.Hi[0], hi[0]+w); x++ {
		for z := max(s.Lo[2], lo[2]-d); z < min(s.Hi[2], hi[2]+d); z++ {
			c := column{x: x, z: z}
			for y := max(s.Lo[1], lo[1]); y < min(s.Hi[1], hi[1]); y++ {
				if s.Solid([3]int{x, y, z}) {
					c.n++
				}
			}
			if c.n > 0 {
				in = append(in, c)
			}
		}
	}
	best := math.MaxInt
	for mx := at[0] + 1 - hi[0]; mx <= at[0]-lo[0]; mx++ {
		for mz := at[2] + 1 - hi[2]; mz <= at[2]-lo[2]; mz++ {
			n := 0
			for _, c := range in {
				if c.x >= lo[0]+mx && c.x < hi[0]+mx && c.z >= lo[2]+mz && c.z < hi[2]+mz {
					n += c.n
				}
			}
			if n < best || n == best && mx*mx+mz*mz < dx*dx+dz*dz {
				best, dx, dz = n, mx, mz
			}
		}
	}
	return dx, dz
}
