package build

import (
	"bytes"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Edits of a whole box at once, for the workshop's toolbar (#296): clear
// it, or mirror what is in it. lo is the box's lowest corner, inside it,
// and hi the corner just past it. Small cubes go with their block.

// ClearBox empties the box: every block in it becomes air, and the
// fittings go. It reports the
// chunks to draw again.
func ClearBox(w *world.World, lo, hi [3]int) Edit {
	var changed [][3]int
	glowChanged := false
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				lit, had := w.LightAt(x, y, z) > 0, w.ClearFittings(x, y, z)
				if w.At(x, y, z) != world.Air {
					had = w.Set(x, y, z, world.Air)
				}
				if had {
					changed = append(changed, [3]int{x, y, z})
					glowChanged = glowChanged || lit
				}
			}
		}
	}
	return result(w, changed, glowChanged)
}

// MirrorBox mirrors what is in the box across its middle, on axis 0 (x)
// or 2 (z): a block at the low side goes to the same place from the high
// side, and its small cubes and fittings are mirrored too. Other axes do
// nothing. It reports the chunks to draw again.
func MirrorBox(w *world.World, lo, hi [3]int, axis int) Edit {
	if axis != 0 && axis != 2 {
		return Edit{}
	}
	// The mirrored box is made apart, and then the blocks that differ are
	// put in.
	after := new(world.World)
	var held, changed [][3]int
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if w.At(x, y, z) == world.Air && len(w.Fittings(x, y, z)) == 0 {
					continue
				}
				at := [3]int{x, y, z}
				to := at
				to[axis] = lo[axis] + hi[axis] - 1 - at[axis]
				after.CopyCell(to, w, at, 0, axis)
				held = append(held, at)
				if to != at && w.At(to[0], to[1], to[2]) == world.Air && len(w.Fittings(to[0], to[1], to[2])) == 0 {
					held = append(held, to)
				}
			}
		}
	}
	var a, b []byte
	for _, c := range held {
		a, b = w.AppendCell(a[:0], c[0], c[1], c[2]), after.AppendCell(b[:0], c[0], c[1], c[2])
		if !bytes.Equal(a, b) {
			changed = append(changed, c)
		}
	}
	glowChanged := false
	for _, c := range changed { // all of them first: they count against the new ones
		glowChanged = glowChanged || w.LightAt(c[0], c[1], c[2]) != after.LightAt(c[0], c[1], c[2])
		w.ClearFittings(c[0], c[1], c[2])
	}
	for _, c := range changed {
		w.CopyCell(c, after, c, 0, world.NoMirror)
	}
	return result(w, changed, glowChanged)
}

// FillBox fills the empty cells of the box (air or water) with whole
// blocks of type b, a block a player may place. Blocks already there are
// kept. It reports the chunks to draw again.
func FillBox(w *world.World, lo, hi [3]int, b world.BlockID) Edit {
	if !Placeable(b) {
		return Edit{}
	}
	var changed [][3]int
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if was := w.At(x, y, z); (was == world.Air || was.Liquid()) && w.Set(x, y, z, b) {
					changed = append(changed, [3]int{x, y, z})
				}
			}
		}
	}
	return result(w, changed, len(changed) > 0 && b.Glows())
}

// ReplaceBox makes every block of type from in the box a block of type
// to, a block a player may place, keeping its small cubes. In a block of
// several types it replaces the cubes of from, when to can be a small cube.
// Air is not replaced: that is FillBox. It reports the chunks to draw again.
func ReplaceBox(w *world.World, lo, hi [3]int, from, to world.BlockID) Edit {
	if from == world.Air || from == to || !from.Known() || !Placeable(to) {
		return Edit{}
	}
	var changed [][3]int
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if p := w.PartAt(x, y, z); p != nil && to.Opaque() {
					c, any := w.CubesAt(x, y, z), false
					for i := range c {
						if c[i] == from {
							c[i], any = to, true
						}
					}
					if any && w.PutCubes(x, y, z, c) {
						changed = append(changed, [3]int{x, y, z})
					}
					continue
				}
				if w.At(x, y, z) != from || w.PartAt(x, y, z).Mixed() {
					continue
				}
				has := func(sx, sy, sz int) bool { return true }
				if part := w.PartAt(x, y, z); part != nil {
					has = part.Has
				}
				if w.PutPieces(x, y, z, to, has) {
					changed = append(changed, [3]int{x, y, z})
				}
			}
		}
	}
	return result(w, changed, len(changed) > 0 && from.Glows() != to.Glows())
}

// Clipboard is the blueprint slot that means a player's copy of a box
// (#296), for Stamp: the copy is pasted like a blueprint.
const Clipboard = -1

// TakeBox gives the blocks of a box inside one chunk of a world as a
// blueprint: the chunk's bytes with everything outside the box taken away,
// or nil when the box holds nothing.
func TakeBox(w *world.World, chunk, lo, hi [3]int) []byte {
	data := TakeBlueprint(w, chunk)
	if data == nil {
		return nil
	}
	t := new(world.World)
	if t.LoadChunk(chunk[0], chunk[1], chunk[2], data) != nil {
		return nil
	}
	base := [3]int{chunk[0] * world.ChunkSize, chunk[1] * world.ChunkSize, chunk[2] * world.ChunkSize}
	for y := base[1]; y < base[1]+world.ChunkSize; y++ {
		for z := base[2]; z < base[2]+world.ChunkSize; z++ {
			for x := base[0]; x < base[0]+world.ChunkSize; x++ {
				in := x >= lo[0] && x < hi[0] && y >= lo[1] && y < hi[1] && z >= lo[2] && z < hi[2]
				if !in {
					t.ClearFittings(x, y, z)
					if t.At(x, y, z) != world.Air {
						t.Set(x, y, z, world.Air)
					}
				}
			}
		}
	}
	return TakeBlueprint(t, chunk)
}

// Within gives the part of the box lo..hi that is inside the box in..out,
// and whether any of it is.
func Within(lo, hi, in, out [3]int) (l, h [3]int, ok bool) {
	for a := range l {
		l[a], h[a] = max(lo[a], in[a]), min(hi[a], out[a])
		if l[a] >= h[a] {
			return l, h, false
		}
	}
	return l, h, true
}
