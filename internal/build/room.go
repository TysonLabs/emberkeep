package build

import "github.com/TysonLabs/emberkeep/internal/world"

// Edits of a whole box at once, for the workshop's toolbar (#296): clear
// it, or mirror what is in it. lo is the box's lowest corner, inside it,
// and hi the corner just past it. Small cubes go with their block.

// ClearBox empties the box: every block in it becomes air. It reports the
// chunks to draw again.
func ClearBox(w *world.World, lo, hi [3]int) Edit {
	var changed [][3]int
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if w.At(x, y, z) != world.Air && w.Set(x, y, z, world.Air) {
					changed = append(changed, [3]int{x, y, z})
				}
			}
		}
	}
	return result(changed)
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
	return result(cells)
}
