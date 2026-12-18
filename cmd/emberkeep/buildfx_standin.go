package main

import (
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A stand-in for the call site of #280's input work (part A), which calls
// buildFeedback at the edit with the cells it changed. Until that lands,
// work finds the cells by comparing the brush's cube before and after the
// edit. When the input work's call site is merged, delete this file and
// the two lines of work marked "#280 feedback".

// editCube notes, before a break or a place, the brush's cube and what
// each of its cells holds, so the cells the edit changes can be found
// after it (#280 feedback, a stand-in until the input work gives them).
// Its size is 0 for neither.
func (g *game) editCube(dig, place bool) (c editedCube) {
	switch {
	case dig:
		c.min, c.place = build.Group(g.target.hit, g.brush), false
	case place:
		c.min, c.place = build.Group(g.target.before, g.brush), true
	default:
		return c
	}
	c.size = g.brush
	for x := range c.size {
		for y := range c.size {
			for z := range c.size {
				c.was = append(c.was, g.valley.At(c.min[0]+x, c.min[1]+y, c.min[2]+z))
			}
		}
	}
	return c
}

// editedCube is a brush's cube before an edit.
type editedCube struct {
	min   [3]int
	size  int
	place bool
	was   []world.BlockID
}

// changed gives the edit's kind, the cells of the cube it changed, and
// the block placed or the first block broken.
func (c editedCube) changed(w *world.World) (kind buildEdit, cells [][3]int, block world.BlockID) {
	kind = buildBreak
	if c.place {
		kind = buildPlace
	}
	i := 0
	for x := range c.size {
		for y := range c.size {
			for z := range c.size {
				at := [3]int{c.min[0] + x, c.min[1] + y, c.min[2] + z}
				now := w.At(at[0], at[1], at[2])
				if now != c.was[i] {
					cells = append(cells, at)
					if block == world.Air {
						block = now
						if !c.place {
							block = c.was[i]
						}
					}
				}
				i++
			}
		}
	}
	return kind, cells, block
}
