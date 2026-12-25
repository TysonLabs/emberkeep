package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A plain house and a plain chair, for a keeper who is put on a step after a
// build (SkipToStep: playtests and pictures, #472). Nobody who plays ever gets
// a block they did not put there.

// sampleHomes builds what the build steps of a quest before step n asked for,
// and gives where it is.
func (s *Server) sampleHomes(who int, q *quest.Quest, n int) (at [3]int) {
	for i := range min(n, len(q.Steps)) {
		b := q.Steps[i].Build
		switch {
		case b == nil:
		case b.Main("seat"):
			at = s.sampleChair(who)
		case b.Main("window"):
			at = s.sampleHouse(who, true)
		case b.Main("room") && b.Whole():
			at = s.sampleHouse(who, false)
		}
	}
	if at != ([3]int{}) && n == len(q.Steps)-1 {
		s.sampleGifts(q, at)
	}
	return at
}

// sampleGifts stands what a quest gives to build with in a row on the grass
// before what was built, for its last step.
func (s *Server) sampleGifts(q *quest.Quest, at [3]int) {
	c, err := fitting.Shipped()
	if err != nil {
		return
	}
	n := 0
	for _, k := range c.All() {
		if k.Earned == "" || k.Mount != fitting.Floor || !slices.Contains(q.Rewards.Opens, k.Earned) {
			continue
		}
		x, z := at[0]-9+n*3, at[2]+11
		s.sampleThing(k.Piece, [3]int{x, s.land.Ground(x, z) - 1, z}, [3]int{0, 1, 0})
		n++
	}
}

func sampleKey(who int, turn float64, wide int) [3]int { return [3]int{who, int(turn * 10), wide} }

// sampleStands reports whether a playtest scene that started before built it:
// it stays as the tester left it.
func (s *Server) sampleStands(who int, turn float64, wide int) bool {
	_, was := s.samples[sampleKey(who, turn, wide)]
	return s.playtest && was
}

// sampleSet marks a cell that a sample changed, for a playtest scene to tell.
func (s *Server) sampleSet(x, y, z int) {
	if s.playtest {
		s.sampled = append(s.sampled, [3]int{x, y, z})
	}
}

// sampleSite finds a place of so many blocks each way on a keeper's land, far
// apart for each kind, and the height of a floor on it.
func (s *Server) sampleSite(who int, turn float64, wide, deep int) (x, y, z int, ok bool) {
	key := sampleKey(who, turn, wide)
	if at, was := s.samples[key]; was {
		return at[0], at[1], at[2], true
	}
	h := s.hearthOf(&player{number: who})
	best := math.MaxInt
	for far := 26.0; far <= 50; far += 4 {
		for k := range 41 {
			a := turn + float64((k+1)/2)*0.15*float64(1-2*(k%2))
			bx, bz := int(h[0]+far*math.Cos(a))-wide/2, int(h[2]+far*math.Sin(a))-deep/2
			low, high, fine := math.MaxInt, 0, true
			for dx := range wide {
				for dz := range deep {
					g := s.land.Ground(bx+dx, bz+dz)
					low, high = min(low, g), max(high, g)
					b := s.world.At(bx+dx, g+1, bz+dz)
					fine = fine && !b.Liquid() && !b.Solid()
				}
			}
			for _, c := range [...][2]int{{0, 0}, {wide - 1, 0}, {0, deep - 1}, {wide - 1, deep - 1}, {wide / 2, deep / 2}, {wide / 2, 0}, {wide / 2, deep - 1}} {
				fine = fine && s.land.MayEdit(who, bx+c[0], high, bz+c[1])
			}
			// Flat ground, and the way it was asked for.
			if cost := (high-low)*4 + k; fine && cost < best {
				best, x, y, z, ok = cost, bx, high, bz, true
			}
		}
	}
	if ok {
		if s.samples == nil {
			s.samples = map[[3]int][3]int{}
		}
		s.samples[key] = [3]int{x, y, z}
	}
	return x, y, z, ok
}

// box fills a box of the land, its corners in it.
func (s *Server) sampleBox(b world.BlockID, x0, y0, z0, x1, y1, z1 int) {
	for x := x0; x <= x1; x++ {
		for z := z0; z <= z1; z++ {
			for y := y0; y <= y1; y++ {
				if s.world.At(x, y, z) != b {
					s.sampleSet(x, y, z)
				}
				s.world.Set(x, y, z, b)
			}
		}
	}
}

// sampleThing puts a small thing on a side of a block.
func (s *Server) sampleThing(piece string, cell, face [3]int) {
	c, err := fitting.Shipped()
	if err != nil {
		return
	}
	i := slices.IndexFunc(c.All(), func(k fitting.Spec) bool { return k.Piece == piece })
	if i < 0 {
		return
	}
	var voxel [3]int
	for a := range voxel {
		voxel[a] = cell[a]*world.Voxels + world.Voxels/2
		if face[a] < 0 {
			voxel[a] = cell[a]*world.Voxels - 1
		} else if face[a] > 0 {
			voxel[a] = (cell[a] + 1) * world.Voxels
		}
	}
	if home, f, ok := c.All()[i].Seat(s.world, voxel, face, 0, false); ok {
		s.world.AddFitting(home[0], home[1], home[2], f)
		s.sampleSet(home[0], home[1], home[2])
	}
}

// sampleHouse is one room with a door, two windows, a lamp and a bed, and with
// flowers under its windows. It gives a cell of its floor, or its window.
func (s *Server) sampleHouse(who int, flowers bool) [3]int {
	const wide, deep, high = 13, 10, 6
	stands := s.sampleStands(who, 2.6, wide)
	x, y, z, ok := s.sampleSite(who, 2.6, wide, deep+3)
	if !ok {
		return [3]int{}
	}
	last, back := x+wide-1, z+deep-1
	if !stands && s.world.At(x, y+2, z) != world.Timber {
		s.sampleBox(world.Air, x-1, y+1, z-1, last+1, y+high+10, back+3)
		s.sampleBox(world.Brick, x, y-6, z, last, y-1, back)
		s.sampleBox(world.Planks, x, y, z, last, y, back)
		s.sampleBox(world.Plaster, x, y+1, z, last, y+high-1, back)
		s.sampleBox(world.Air, x+1, y+1, z+1, last-1, y+high-1, back-1)
		for _, cx := range [2]int{x, last} {
			for _, cz := range [2]int{z, back} {
				s.sampleBox(world.Timber, cx, y+1, cz, cx, y+high-1, cz)
			}
		}
		for i := 0; z-1+i <= back+1-i; i++ { // the roof
			s.sampleBox(world.RoofTile, x-1, y+high+i, z-1+i, last+1, y+high+i, back+1-i)
		}
		s.sampleBox(world.Air, x+5, y+1, back, x+6, y+4, back)
		for _, wx := range [2]int{x + 2, x + 8} {
			s.sampleBox(world.Air, wx, y+2, back, wx+2, y+3, back)
		}
		for i := 1; i <= 8; i++ { // steps down to the grass
			for dx := range 4 {
				if g := s.land.Ground(x+4+dx, back+i); g < y-i {
					s.sampleBox(world.Brick, x+4+dx, g+1, back+i, x+4+dx, y-i, back+i)
				}
			}
		}
		up := [3]int{0, 1, 0}
		s.sampleThing("home_bed_red", [3]int{x + 10, y, z + 3}, up)
		s.sampleThing("great_hall_lamp_small", [3]int{x + 2, y, z + 2}, up)
		s.sampleThing("great_hall_rug_hearth", [3]int{x + 6, y, z + 5}, up)
	}
	if !flowers {
		return [3]int{x + wide/2, y + 1, z + deep/2}
	}
	for _, wx := range [2]int{x + 3, x + 9} {
		s.sampleThing("flower_box_geranium", [3]int{wx, y + 1, back}, [3]int{0, 0, 1})
	}
	return [3]int{x + 9, y + 2, back}
}

// sampleChair is a seat for a giant. It gives the middle of the seat, on it.
func (s *Server) sampleChair(who int) [3]int {
	const wide, deep, high = 12, 11, 8
	stands := s.sampleStands(who, 4.2, wide)
	x, y, z, ok := s.sampleSite(who, 4.2, wide, deep+8)
	if !ok {
		return [3]int{}
	}
	seat := [3]int{x + wide/2, y + high + 1, z + deep - 4}
	if stands {
		return seat
	}
	last, back := x+wide-1, z+2
	s.sampleBox(world.Air, x, y+1, z, last, y+40, z+deep+6)
	s.sampleBox(world.Timber, x, y-6, z, last, y+high-1, z+deep-1)
	s.sampleBox(world.Banner, x, y+high, z, last, y+high, z+deep-1)
	s.sampleBox(world.Timber, x, y+high+1, z, last, y+high+14, back-1)
	for _, ax := range [2]int{x, last} {
		s.sampleBox(world.Timber, ax, y+high+1, back, ax, y+high+3, z+deep-1)
	}
	return seat
}
