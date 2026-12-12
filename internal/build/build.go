// Package build changes the blocks of the world the way a player does: it
// breaks and places groups of blocks, and reports which chunks must be drawn
// again. It does not depend on a graphics library.
package build

import (
	"sort"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// MaxSize is the largest brush: a cube this many blocks on each side.
const MaxSize = 4

// Edit is the result of a change to the world.
type Edit struct {
	Changed int      // how many blocks changed
	Chunks  [][3]int // the chunks whose look changed, as chunk coordinates, in a fixed order
}

// Box is a region of space in blocks, from Min up to Max on each axis.
type Box struct{ Min, Max [3]float64 }

// floorTo returns the largest multiple of size that is not above v.
func floorTo(v, size int) int {
	r := v % size
	if r < 0 {
		r += size
	}
	return v - r
}

// Group returns the lowest corner of the group of blocks a cell belongs to.
// Groups are cubes of size blocks on each side, lined up on a grid from the
// world's origin, so two edits side by side never overlap or leave a gap.
// A size outside 1 to MaxSize counts as 1.
func Group(cell [3]int, size int) [3]int {
	size = usable(size)
	return [3]int{floorTo(cell[0], size), floorTo(cell[1], size), floorTo(cell[2], size)}
}

func usable(size int) int {
	if size < 1 || size > MaxSize {
		return 1
	}
	return size
}

// each calls do for every cell of the group that holds a cell.
func each(cell [3]int, size int, do func(x, y, z int)) {
	size = usable(size)
	lo := Group(cell, size)
	for y := lo[1]; y < lo[1]+size; y++ {
		for z := lo[2]; z < lo[2]+size; z++ {
			for x := lo[0]; x < lo[0]+size; x++ {
				do(x, y, z)
			}
		}
	}
}

// Break turns every block in a cell's group to air. Water is left alone.
func Break(w *world.World, cell [3]int, size int) Edit {
	var changed [][3]int
	each(cell, size, func(x, y, z int) {
		if b := w.At(x, y, z); b != world.Air && b != world.Water && w.Set(x, y, z, world.Air) {
			changed = append(changed, [3]int{x, y, z})
		}
	})
	return result(changed)
}

// Placeable reports whether a block type can be placed by a player.
func Placeable(b world.BlockID) bool {
	return b.Known() && b != world.Air && b != world.Water
}

// Place fills the empty cells of a cell's group with a block. Empty means air
// or water; blocks already there are kept. It changes nothing when the block
// type cannot be placed, or when a cell it would fill overlaps one of the
// keepOut boxes, such as a player's body.
func Place(w *world.World, cell [3]int, size int, b world.BlockID, keepOut ...Box) Edit {
	if !Placeable(b) {
		return Edit{}
	}
	var fill [][3]int
	blocked := false
	each(cell, size, func(x, y, z int) {
		if !world.InWorld(x, y, z) {
			return
		}
		if at := w.At(x, y, z); at != world.Air && at != world.Water {
			return
		}
		for _, k := range keepOut {
			if overlaps(k, x, y, z) {
				blocked = true
			}
		}
		fill = append(fill, [3]int{x, y, z})
	})
	if blocked {
		return Edit{}
	}
	for _, c := range fill {
		w.Set(c[0], c[1], c[2], b)
	}
	return result(fill)
}

// overlaps reports whether a box shares any space with a cell. Touching
// faces do not count.
func overlaps(k Box, x, y, z int) bool {
	c := [3]float64{float64(x), float64(y), float64(z)}
	for a := range c {
		if !(k.Min[a] < c[a]+1 && k.Max[a] > c[a]) {
			return false
		}
	}
	return true
}

// result lists the chunks to draw again for a set of changed cells: each
// cell's own chunk, and the chunk next door for a cell on a chunk border,
// because that neighbour's faces against the cell may now show or hide.
func result(changed [][3]int) Edit {
	if len(changed) == 0 {
		return Edit{}
	}
	seen := map[[3]int]bool{}
	for _, c := range changed {
		home := [3]int{c[0] / world.ChunkSize, c[1] / world.ChunkSize, c[2] / world.ChunkSize}
		seen[home] = true
		for a := range c {
			for _, d := range [2]int{-1, 1} {
				n := c
				n[a] += d
				if world.InWorld(n[0], n[1], n[2]) {
					seen[[3]int{n[0] / world.ChunkSize, n[1] / world.ChunkSize, n[2] / world.ChunkSize}] = true
				}
			}
		}
	}
	chunks := make([][3]int, 0, len(seen))
	for c := range seen {
		chunks = append(chunks, c)
	}
	sort.Slice(chunks, func(i, j int) bool {
		a, b := chunks[i], chunks[j]
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		if a[2] != b[2] {
			return a[2] < b[2]
		}
		return a[0] < b[0]
	})
	return Edit{Changed: len(changed), Chunks: chunks}
}

// Palette is the blocks a player can place, in hotbar order.
var Palette = []world.BlockID{
	world.Planks, world.Brick, world.Stone, world.Dirt, world.Grass, world.Sand, world.Log, world.Leaves,
}

// DefaultSize is the brush a player starts with: 2 blocks, which is 1 m.
const DefaultSize = 2

// NextSize steps through the brush sizes: 2, then 4, then 1, then 2 again.
// Any other size gives DefaultSize.
func NextSize(size int) int {
	switch size {
	case 2:
		return 4
	case 4:
		return 1
	default:
		return DefaultSize
	}
}

// Turn moves a hotbar slot by a number of places and wraps round at the ends.
func Turn(slot, by int) int {
	n := len(Palette)
	return ((slot+by)%n + n) % n
}
