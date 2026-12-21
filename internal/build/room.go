package build

import "github.com/TysonLabs/emberkeep/internal/world"

// Edits of a whole box at once, for the workshop's toolbar (#296): clear
// it, or mirror what is in it. lo is the box's lowest corner, inside it,
// and hi the corner just past it. Small cubes go with their block.

// ClearBox empties the box: every block in it becomes air. It reports the
// chunks to draw again.
func ClearBox(w *world.World, lo, hi [3]int) Edit {
	var changed [][3]int
	glowChanged := false
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if was := w.At(x, y, z); was != world.Air && w.Set(x, y, z, world.Air) {
					changed = append(changed, [3]int{x, y, z})
					glowChanged = glowChanged || was.Glows()
				}
			}
		}
	}
	return result(w, changed, glowChanged)
}

// held is one block of a box as it was: its type, and its small cubes
// (nil for a whole block).
type held struct {
	block world.BlockID
	part  *world.Part
}

// sameMirrored says whether have is want after want's small cubes are
// mirrored on axis.
func sameMirrored(have, want held, axis int) bool {
	if have.block != want.block || (have.part == nil) != (want.part == nil) {
		return false
	}
	if want.part == nil {
		return true
	}
	for sy := 0; sy < world.Parts; sy++ {
		for sz := 0; sz < world.Parts; sz++ {
			for sx := 0; sx < world.Parts; sx++ {
				s := [3]int{sx, sy, sz}
				s[axis] = world.Parts - 1 - s[axis]
				if have.part.Has(sx, sy, sz) != want.part.Has(s[0], s[1], s[2]) {
					return false
				}
			}
		}
	}
	return true
}

// MirrorBox mirrors what is in the box across its middle, on axis 0 (x)
// or 2 (z): a block at the low side goes to the same place from the high
// side, and its small cubes are mirrored too. Other axes do nothing. It
// reports the chunks to draw again.
func MirrorBox(w *world.World, lo, hi [3]int, axis int) Edit {
	if axis != 0 && axis != 2 {
		return Edit{}
	}
	// Read the whole box before writing any of it.
	was := make(map[[3]int]held)
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if b := w.At(x, y, z); b != world.Air {
					was[[3]int{x, y, z}] = held{b, w.PartAt(x, y, z)}
				}
			}
		}
	}
	if len(was) == 0 {
		return Edit{}
	}
	after := make(map[[3]int]held, len(was))
	for at, h := range was {
		to := at
		to[axis] = lo[axis] + hi[axis] - 1 - at[axis]
		after[to] = h
	}
	changed := make(map[[3]int]bool)
	for at, h := range was {
		if want, ok := after[at]; !ok || !sameMirrored(h, want, axis) {
			changed[at] = true
		}
	}
	for at, want := range after {
		if have, ok := was[at]; !ok || !sameMirrored(have, want, axis) {
			changed[at] = true
		}
	}
	if len(changed) == 0 {
		return Edit{}
	}
	for at := range changed {
		w.Set(at[0], at[1], at[2], world.Air)
	}
	for to := range changed {
		h, ok := after[to]
		if !ok {
			continue
		}
		part := h.part
		has := func(sx, sy, sz int) bool { return true }
		if part != nil {
			has = func(sx, sy, sz int) bool {
				s := [3]int{sx, sy, sz}
				s[axis] = world.Parts - 1 - s[axis]
				return part.Has(s[0], s[1], s[2])
			}
		}
		w.PutPieces(to[0], to[1], to[2], h.block, has)
	}
	cells := make([][3]int, 0, len(changed))
	for c := range changed {
		cells = append(cells, c)
	}
	glowChanged := false
	for c := range changed {
		before, next := was[c].block, after[c].block
		glowChanged = glowChanged || before.Glows() != next.Glows()
	}
	return result(w, cells, glowChanged)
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
// to, a block a player may place, keeping its small cubes. Air is not
// replaced: that is FillBox. It reports the chunks to draw again.
func ReplaceBox(w *world.World, lo, hi [3]int, from, to world.BlockID) Edit {
	if from == world.Air || from == to || !from.Known() || !Placeable(to) {
		return Edit{}
	}
	var changed [][3]int
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if w.At(x, y, z) != from {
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
				if !in && t.At(x, y, z) != world.Air {
					t.Set(x, y, z, world.Air)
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
