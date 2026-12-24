package build

import "github.com/TysonLabs/emberkeep/internal/world"

// The player's brush is anchored to the face they aim at (#280), not to the
// world's grid: a place grows outward from that face and a break digs in
// from the aimed block. A Plan is worked out once and used twice, for the
// preview that is drawn and for the edit, so the two never disagree.

// Face is what a line of sight meets: the block it hits, the face it
// enters that block by and the point where it crosses that face.
type Face struct {
	Hit [3]int // the block that was hit
	// Normal points out of the hit face, towards where the line came from:
	// one axis is 1 or -1 and the others are 0. Hit plus Normal is the empty
	// cell in front of the face, where a single block is placed.
	Normal [3]int
	At     [3]float64 // the point on the face the line crosses, in blocks
}

// axis gives the axis of the face's normal and its sign, or -1 when the
// normal is not one step along one axis.
func (f Face) axis() (int, int) {
	found, sign := -1, 0
	for a, n := range f.Normal {
		switch n {
		case 0:
		case 1, -1:
			if found >= 0 {
				return -1, 0
			}
			found, sign = a, n
		default:
			return -1, 0
		}
	}
	return found, sign
}

// Valid reports whether the face has a normal one step along one axis.
func (f Face) Valid() bool {
	a, _ := f.axis()
	return a >= 0
}

// across gives the lowest cell, along an axis that lies in the face's
// plane, of a brush of size blocks centred on the hit block. With an odd
// size the hit block is the middle one. With an even size there is no
// middle: the brush leans to the side of the hit block the line crossed,
// so it goes towards the point aimed at. Exactly half way leans to the
// higher side. A point that is not a number leans to the lower side.
func (f Face) across(a, size int) int {
	if size%2 == 1 {
		return f.Hit[a] - (size-1)/2
	}
	lo := f.Hit[a] - size/2
	if f.At[a]-float64(f.Hit[a]) >= 0.5 {
		lo++
	}
	return lo
}

// PlaceCorner gives the lowest corner of the cube of size blocks a place
// fills: its first layer lies on the aimed face, outside the hit block, and
// it grows outward from there. Across the face it is centred on the hit
// block (see across). Size 1 is the cell in front of the face. A size
// outside 1 to MaxSize counts as 1. ok is false for a face that is not
// valid.
func PlaceCorner(f Face, size int) (lo [3]int, ok bool) {
	size = usable(size)
	n, sign := f.axis()
	if n < 0 {
		return lo, false
	}
	for a := range lo {
		switch {
		case a != n:
			lo[a] = f.across(a, size)
		case sign > 0:
			lo[a] = f.Hit[a] + 1
		default:
			lo[a] = f.Hit[a] - size
		}
	}
	return lo, true
}

// BreakCorner gives the lowest corner of the cube of size blocks a break
// takes: its first layer is the hit block's, and it goes into what was
// hit, away from the face, so it takes only what lies behind the face the
// player sees. Across the face it is centred on the hit block (see
// across). Size 1 is the hit block. A size outside 1 to MaxSize counts as
// 1. ok is false for a face that is not valid.
func BreakCorner(f Face, size int) (lo [3]int, ok bool) {
	size = usable(size)
	n, sign := f.axis()
	if n < 0 {
		return lo, false
	}
	for a := range lo {
		switch {
		case a != n:
			lo[a] = f.across(a, size)
		case sign > 0:
			lo[a] = f.Hit[a] - size + 1
		default:
			lo[a] = f.Hit[a]
		}
	}
	return lo, true
}

// Plan is what an edit of a cube of blocks will do, worked out before it is
// done.
type Plan struct {
	// Cells are the cells the edit changes, in a fixed order: by height,
	// then z, then x.
	Cells [][3]int
	// Barred are the cells of the cube the edit would change but may not:
	// they are not on the player's own land, or are on a road.
	Barred [][3]int
	// Held are the empty cells a place leaves empty because a fitting has
	// its home there: a wall put beside a lamp goes round the lamp.
	Held [][3]int
	// Blocked: a place would fill some of someone's body, so it changes
	// nothing at all.
	Blocked bool
}

// Refused reports whether the edit changes nothing although there was
// something for it to do: it is blocked, or every cell it would change is
// barred or held.
func (p Plan) Refused() bool {
	return p.Blocked || (len(p.Cells) == 0 && len(p.Barred)+len(p.Held) > 0)
}

// Changes reports whether doing the plan changes any block.
func (p Plan) Changes() bool { return !p.Blocked && len(p.Cells) > 0 }

// cube calls do for every cell of the cube of size blocks from lo.
func cube(lo [3]int, size int, do func(x, y, z int)) {
	for y := lo[1]; y < lo[1]+size; y++ {
		for z := lo[2]; z < lo[2]+size; z++ {
			for x := lo[0]; x < lo[0]+size; x++ {
				do(x, y, z)
			}
		}
	}
}

func empty(b world.BlockID) bool { return b == world.Air || b.Liquid() }

// free reports whether a block may be put at (x, y, z) without taking
// anything away: air or water, and no fitting has its home there.
func free(w *world.World, x, y, z int) bool {
	return empty(w.At(x, y, z)) && len(w.Fittings(x, y, z)) == 0
}

// PlanPlace works out a place of block b in the empty cells of the cube of
// size blocks from lo. Empty means air or water; blocks already there are
// kept, a cell that is the home of a fitting is held, and cells outside the world are left out. Cells that may not be
// changed are barred, so a cube placed across a border is cut at the
// border. When a cell it would fill overlaps one of the keepOut boxes,
// such as a player's body, the place is blocked. A block that cannot be
// placed plans nothing. A size outside 1 to MaxSize counts as 1.
func PlanPlace(w *world.World, lo [3]int, size int, b world.BlockID, may May, keepOut ...Box) Plan {
	var p Plan
	if !Placeable(b) {
		return p
	}
	cube(lo, usable(size), func(x, y, z int) {
		if !world.InWorld(x, y, z) || !empty(w.At(x, y, z)) {
			return
		}
		if !may.allows(x, y, z) {
			p.Barred = append(p.Barred, [3]int{x, y, z})
			return
		}
		if !free(w, x, y, z) {
			p.Held = append(p.Held, [3]int{x, y, z})
			return
		}
		for _, k := range keepOut {
			if overlaps(k, x, y, z) {
				p.Blocked = true
			}
		}
		p.Cells = append(p.Cells, [3]int{x, y, z})
	})
	return p
}

// PlanBreak works out a break of every block in the cube of size blocks
// from lo, with its fittings. Air and water are left alone, but the
// fittings in them go. Blocks that may not be changed
// are barred. A size outside 1 to MaxSize counts as 1.
func PlanBreak(w *world.World, lo [3]int, size int, may May) Plan {
	var p Plan
	cube(lo, usable(size), func(x, y, z int) {
		if !world.InWorld(x, y, z) || empty(w.At(x, y, z)) && len(w.Fittings(x, y, z)) == 0 {
			return
		}
		if !may.allows(x, y, z) {
			p.Barred = append(p.Barred, [3]int{x, y, z})
			return
		}
		p.Cells = append(p.Cells, [3]int{x, y, z})
	})
	return p
}

// Do carries out a plan: every one of its cells becomes block b, which is
// Air for a break. A blocked plan changes nothing.
func (p Plan) Do(w *world.World, b world.BlockID) Edit {
	if p.Blocked {
		return Edit{}
	}
	t := tally{w: w}
	for _, c := range p.Cells {
		was := stand(w, c)
		did := b == world.Air && w.ClearFittings(c[0], c[1], c[2])
		if b != world.Air || !empty(w.At(c[0], c[1], c[2])) {
			did = w.Set(c[0], c[1], c[2], b) || did
		}
		if did {
			t.add(c, was)
		}
	}
	return t.edit()
}

// Cube is a cube of blocks lined up on the grid of its size, as Group
// gives: the form a server is asked to edit (proto.Place and proto.Break).
type Cube struct {
	Cell [3]int // its lowest corner, a multiple of Size on each axis
	Size int
}

// Cubes splits the cube of size blocks from lo into cubes lined up on the
// grid of their own size, the largest first, so that a brush that is not on
// the grid can be asked of a server that edits only cubes on the grid.
// Together they hold exactly the cells of the cube, each once. A size
// outside 1 to MaxSize counts as 1.
func Cubes(lo [3]int, size int) []Cube {
	size = usable(size)
	hi := [3]int{lo[0] + size, lo[1] + size, lo[2] + size} // one past the end
	taken := map[[3]int]bool{}
	var out []Cube
	for k := size; k >= 1; k /= 2 {
		if k&(k-1) != 0 {
			continue // only the brush's own sizes, which are powers of two
		}
		var from [3]int
		for a := range from {
			from[a] = floorTo(lo[a], k)
		}
		for y := from[1]; y < hi[1]; y += k {
			for z := from[2]; z < hi[2]; z += k {
				for x := from[0]; x < hi[0]; x += k {
					c := [3]int{x, y, z}
					if !inside(c, k, lo, hi) || taken[c] {
						continue
					}
					free := true
					cube(c, k, func(x, y, z int) { free = free && !taken[[3]int{x, y, z}] })
					if !free {
						continue
					}
					cube(c, k, func(x, y, z int) { taken[[3]int{x, y, z}] = true })
					out = append(out, Cube{Cell: c, Size: k})
				}
			}
		}
	}
	return out
}

// inside reports whether the cube of k blocks from c lies wholly between lo
// and hi (one past the end).
func inside(c [3]int, k int, lo, hi [3]int) bool {
	for a := range c {
		if c[a] < lo[a] || c[a]+k > hi[a] {
			return false
		}
	}
	return true
}
