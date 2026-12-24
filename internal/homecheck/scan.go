package homecheck

import (
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the small things are, by the words of their file (data/fittings).
const (
	bedWord    = "bedroom"
	flowerWord = "flower"
	plantWord  = "plant"
	doorsGroup = "Doors"
)

// flowersIn gives how many flowers a small thing counts as: a box on a wall or
// a basket is three, and a pot one.
func flowersIn(s *fitting.Spec) int {
	has := func(word string) bool {
		return strings.Contains(strings.ToLower(s.Name), word) || slices.ContainsFunc(s.Words, func(w string) bool { return strings.HasPrefix(w, word) })
	}
	switch {
	case !has(flowerWord) || !has(plantWord):
		return 0
	case s.Mount == fitting.Wall || s.Mount == fitting.Ceiling:
		return boxOf
	}
	return 1
}

const (
	tileWindows = 192
	tileFlowers = 96
	tileThings  = 64
	freshCost   = 80 // what a column costs that nobody asked the land of yet
)

// scan looks at the columns of a tile. What was known of it stays until all of
// it is looked at.
func (k *Look) scan(i int) func(*int) bool {
	x0, z0 := k.corner(i)
	t := tile{mine: true}
	col := 0
	return func(budget *int) bool {
		for ; col < tileSide*tileSide; col++ {
			if *budget <= 0 {
				return false
			}
			x, z := x0+col%tileSide, z0+col/tileSide
			t.top[col] = -1
			mine, _, fresh := k.land.at(x, z)
			if fresh {
				*budget -= freshCost
			}
			if mine {
				*budget -= k.column(&t, x, z, col)
			}
		}
		k.things(&t, x0, z0)
		*budget -= 200
		t.rooms, t.seat = k.tiles[i].rooms, k.tiles[i].seat
		k.tiles[i] = t
		return true
	}
}

// column looks at one column from the top down, and gives how many blocks it
// asked for.
func (k *Look) column(t *tile, x, z, col int) (cost int) {
	w := k.land.W
	ground := k.land.ground(x, z)
	from, to := min(w.Ceiling(x, z), ground+high), max(ground-deep, 1)
	open := 0 // cells with nothing in them over this one
	top := false
	roof := false
	for y := from; y >= to; y-- {
		cost++
		b := w.At(x, y, z)
		if b == world.Air {
			open++
			if roof && y > ground {
				cost += k.window(t, x, y, z)
			}
			continue
		}
		if len(t.lights) < tileThings && k.shines(Cell{x, y, z}, b) {
			t.lights = append(t.lights, Cell{x, y, z})
		}
		if k.petals(x, y, z) && len(t.flowers) < tileFlowers {
			t.flowers = append(t.flowers, flower{Cell{x, y, z}, Cell{x, y, z}, 1})
		}
		if !k.wall(x, y, z) {
			open++
			continue
		}
		if !top && b != world.Leaves {
			top, t.top[col] = true, int16(y)
		}
		if roof && open >= roomBody && y >= ground-1 && col%4 == 0 && col/tileSide%4 == 0 && len(t.seeds) < tileSeeds {
			t.seeds = append(t.seeds, Cell{x, y + 1, z}) // a place under a roof they made
		}
		if pane(b) && (y%flowersNear == 0 || !pane(w.At(x, y-1, z))) {
			cost += k.window(t, x, y, z) // of a wall of glass every third is enough
		} else if roof && pierced(w.PartAt(x, y, z)) {
			cost += k.window(t, x, y, z)
		}
		roof = roof || k.made(x, y, z)
		open = 0
	}
	return cost
}

// things looks at the small things of a tile.
func (k *Look) things(t *tile, x0, z0 int) {
	if k.cat == nil {
		return
	}
	k.land.W.EachFitting(Cell{x0, 0, z0}, Cell{x0 + tileSide, world.WorldSizeY, z0 + tileSide}, func(x, y, z int, f world.Fitting) {
		s := k.cat.Spec(f.ID)
		if s == nil || !k.land.mine(x, z) {
			return
		}
		lo, hi := s.Box(Cell{x, y, z}, f)
		for a := range lo {
			lo[a], hi[a] = lo[a]/world.Voxels, (hi[a]-1)/world.Voxels
		}
		mid := Cell{(lo[0] + hi[0]) / 2, y, (lo[2] + hi[2]) / 2}
		if f.ID.Light() > 0 && len(t.lights) < tileThings {
			t.lights = append(t.lights, mid)
		}
		if slices.Contains(s.Words, bedWord) && len(t.beds) < tileThings {
			t.beds = append(t.beds, mid)
		}
		if s.Group == doorsGroup && s.Mount == fitting.Doorway && len(t.doors) < tileThings {
			t.doors = append(t.doors, mid)
		}
		if n := flowersIn(s); n > 0 && len(t.flowers) < tileFlowers {
			t.flowers = append(t.flowers, flower{lo, hi, n})
		}
	})
}

// petals says whether a block holds a flower somebody made of small cubes: a
// few cubes of a bright colour on something green.
func (k *Look) petals(x, y, z int) bool {
	w := k.land.W
	p := w.PartAt(x, y, z)
	if p == nil || p.Left() > world.AllPieces/2 {
		return false
	}
	bright, green := false, leafy(w.At(x, y-1, z))
	kinds := p.Kinds()
	if len(kinds) == 0 {
		kinds = []world.BlockID{w.At(x, y, z)}
	}
	for _, b := range kinds {
		bright = bright || petal(b)
		green = green || leafy(b)
	}
	return bright && green
}

func leafy(b world.BlockID) bool {
	switch b {
	case world.Grass, world.Leaves, world.Ivy, world.MossStone:
		return true
	}
	_, _, own := b.CustomOf()
	return own // a keeper's own block may be any colour: be generous
}

func petal(b world.BlockID) bool {
	switch b {
	case world.RoofTile, world.Banner, world.BannerBlue, world.Plaster, world.StainedGlass, world.LitWindow, world.Brick, world.Sand, world.EmberOre, world.Slate, world.KeepStonePale:
		return true
	}
	_, _, own := b.CustomOf()
	return own
}

// pierced says whether somebody cut a hole right through a block.
func pierced(p *world.Part) bool {
	if p == nil || p.Full() {
		return false
	}
	for a := range 2 {
		n := 0
		for u := range world.Parts {
			for v := range world.Parts {
				free := true
				for d := 0; d < world.Parts && free; d++ {
					if a == 0 {
						free = !p.Has(d, v, u)
					} else {
						free = !p.Has(u, v, d)
					}
				}
				if free {
					n++
				}
			}
		}
		if n >= 4 {
			return true
		}
	}
	return false
}

func pane(b world.BlockID) bool { return b == world.LitWindow || b == world.StainedGlass }

// window keeps a hole in a wall, or a lit pane of one: it has a sill, and
// wall on both sides and over it. A doorway has no sill. The hole may be as
// large as the biggest brush makes it, and wider. cost is how many blocks it
// asked for, about.
func (k *Look) window(t *tile, x, y, z int) (cost int) {
	const wide, tall = 12, 8
	if len(t.windows) >= tileWindows || !k.wall(x, y-1, z) {
		return 1 // each hole is kept once for each block of its sill
	}
	free := func(a, d, up int) bool { // is there a way through, along that axis
		c := Cell{x, y + up, z}
		c[a] += d
		return !k.wall(c[0], c[1], c[2])
	}
	open := func(a int) bool {
		return free(a, 1, 0) && free(a, -1, 0) && (free(a, 1, -1) || free(a, -1, -1))
	}
	ways := [2]bool{open(2), open(0)}
	if cost = 9; !ways[0] && !ways[1] {
		return cost // a niche, or a doorway, or a floor: nobody's sill
	}
	up := 0
	for up < tall && !k.wall(x, y+1+up, z) {
		up++
	}
	if cost += up; up == tall {
		return cost
	}
	solid := func(a, d int) bool { // is there wall within reach that way
		for n := 1; n <= wide; n++ {
			cost++
			c := Cell{x, y, z}
			c[a] += d * n
			if k.wall(c[0], c[1], c[2]) {
				b := k.land.W.At(c[0], c[1], c[2])
				return b != world.Leaves
			}
		}
		return false
	}
	for a := 0; a <= 2; a += 2 {
		across := 2 - a // the way through it
		if !ways[a/2] || !solid(a, 1) || !solid(a, -1) {
			continue
		}
		if !k.made(x, y-1, z) {
			continue
		}
		// It looks out to where the sky is.
		out, best := 1, -1
		for _, d := range [2]int{1, -1} {
			sky := 0
			for n := 1; n <= 6; n++ {
				c := Cell{x, y, z}
				c[across] += d * n
				if !k.wall(c[0], c[1], c[2]) && !k.covered(c, 12) {
					sky++
				}
			}
			if sky > best {
				out, best = d, sky
			}
		}
		s := Spot{At: Cell{x, y, z}}
		s.Out[across/2] = out
		t.windows = append(t.windows, s)
		return cost + 60
	}
	return cost
}

// covered says whether there is wall over a cell, at most so many blocks up.
func (k *Look) covered(c Cell, most int) bool {
	for up := 1; up <= most; up++ {
		if k.wall(c[0], c[1]+up, c[2]) {
			return true
		}
	}
	return false
}
