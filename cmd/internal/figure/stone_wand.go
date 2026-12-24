package figure

import rl "github.com/gen2brain/raylib-go/raylib"

// StoneWandName is the Stone Wand's name (docs/storyboards/stone-wand.md).
// The game does not refer to it yet.
const StoneWandName = "Stone wand"

// StoneWandItem makes the Stone Wand, held in the main hand, and puts it on
// the graphics card when upload is set (the window must be open then).
func StoneWandItem(upload bool) *Item { return aloneFromGrip(StoneWandName, stoneWandGrid(), upload) }

// stoneWandGrid is the Mason's wand: a little brick wall on a stick, five
// rows high, one corner brick short. Golden light sits in the gap.
func stoneWandGrid() *grid {
	var (
		brick     = rgb(176, 89, 61)
		brickLit  = rgb(198, 111, 78)
		brickDark = rgb(147, 69, 47)
		pale      = rgb(214, 203, 182)
		mortar    = smooth(rgb(236, 228, 208))
		handle    = rgb(122, 82, 48)
		wrap      = rgb(75, 50, 34)
		iron      = rgb(119, 128, 138)
		light     = glow(255, 206, 92)
	)
	const (
		rows, high = 5, 5 // a brick is four voxels and one of mortar
		w, d       = 16, 12
		foot       = 17 // the board's top, where the wall stands
		top        = foot + rows*high
	)
	g := newFromGrip([3]int{-10, -13, -8}, [3]int{11, top + 1, 9})
	g.box(-2, -9, -2, 2, 14, 2, handle)
	for y := -5; y < 6; y += 3 {
		g.box(-3, y, -3, 3, y+2, 3, wrap)
	}
	g.box(-3, -12, -3, 3, -8, 3, iron)
	g.box(-3, 11, -3, 3, 14, 3, iron)
	g.box(-w/2-1, 14, -d/2-1, w/2+1, foot, d/2+1, pale) // the mason's board
	// The mortar stands one voxel back from the bricks all round, so every
	// brick can be counted.
	g.box(-w/2+1, foot, -d/2+1, w/2-1, top, d/2-1, mortar)
	hues := [4]rl.Color{brick, brickLit, brick, brickDark}
	for r := range rows {
		y := foot + r*high
		off := 0
		if r%2 == 1 {
			off = w / 4
		}
		for x := range w {
			along := x + off
			side := 0
			for z := range d {
				if z >= d/2 {
					side = 1
				}
				face := z == 0 || z == d-1
				end := x == 0 || x == w-1
				if !face && !end {
					continue
				}
				if !end && along%(w/2) == 0 {
					continue // the upright joint between two bricks
				}
				c := hues[(r*2+along/(w/2)*3+side)%4]
				if r == 1 && along/(w/2) == 1 || r == 3 && along/(w/2) == 0 {
					c = pale // a stone where the bricks ran out
				}
				g.box(x-w/2, y, z-d/2, x-w/2+1, y+high-1, z-d/2+1, c)
			}
		}
	}
	// The last brick is in the Mason's pocket: a corner of the top row is
	// gone, and gold shows where its mortar waits.
	g.box(0, top-high, -d/2, w/2, top, d/2, rl.Color{})
	g.box(0, top-high-1, -d/2, w/2, top-high, d/2, light)
	g.box(-1, top-high, -d/2+1, 0, top-1, d/2-1, light)
	return g.grid
}
