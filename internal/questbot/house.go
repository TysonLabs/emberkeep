package questbot

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The robot's house: one room of planks with a flat roof and a door, with
// the lights, seats and fittings a quest asks for inside, and the blocks it
// asks for on the roof.

const (
	houseHigh = 4 // the room's height, in blocks
	doorHigh  = 3
)

// house builds what a build step asks for on the keeper's own land.
func (k *keeper) house(checks []quest.BuildCheck) error {
	if slices.ContainsFunc(checks, func(c quest.BuildCheck) bool { return c.What == quest.CheckSeat || c.What == quest.CheckBack }) {
		return k.chair()
	}
	cat, err := fitting.Shipped()
	if err != nil {
		return err
	}
	var things []*fitting.Spec // to stand or hang inside
	var blocks []world.BlockID // to lay on the roof
	floor, doors, torches, beds, boxes := 9, 1, 0, 0, 0
	for _, c := range checks {
		switch c.What {
		case "room":
			floor = max(floor, c.Count)
		case "door":
			doors = max(doors, c.Count)
		case "light":
			torches = max(torches, c.Count)
		case quest.CheckBed:
			beds, floor = 1, max(floor, 64)
		case quest.CheckFlowers: // under a window each, which has three
			boxes = (c.Count + 2) / 3
			floor = max(floor, (5*boxes+1)*(5*boxes+1))
		case "seat":
			for range c.Count {
				things = append(things, specOf(cat, "home_chair"))
			}
		case "blocks":
			b, ok := blockNamed(c.Of[0])
			if !ok {
				return fmt.Errorf("there is no block %q", c.Of[0])
			}
			blocks = append(blocks, slices.Repeat([]world.BlockID{b}, c.Count)...)
		case "fittings":
			for range c.Count {
				things = append(things, specOf(cat, c.Of[0]))
			}
		}
	}
	if i := slices.Index(things, nil); i >= 0 {
		return fmt.Errorf("a fitting the step asks for is not in the catalogue")
	}
	// A thing has two blocks of floor or wall each way, and each door five
	// of wall.
	side := max(int(math.Ceil(math.Sqrt(float64(floor)))), int(math.Ceil(2*math.Sqrt(float64(len(things)+torches))))+1, 5*doors, int(math.Ceil(math.Sqrt(float64(len(blocks)))))-2)
	yard := 0 // free ground before the windows, for the boxes: a hill may stand there
	if boxes > 0 {
		yard = 2
	}
	x0, y0, z0, ok := k.plot(side + 2 + yard)
	if !ok {
		return errNoRoom
	}
	z0 += yard
	// Out of the way of the walls.
	for !k.walk([3]float64{float64(x0) - 6, float64(y0) + 12, float64(z0) - 6}, 1) {
		k.p.turn()
	}
	in := new(world.World) // the house alone, to see where a fitting goes
	put := func(x, y, z int, b world.BlockID) {
		k.handle(proto.Place{Cell: [3]int{x, y, z}, Size: 1, Block: b})
		in.Set(x, y, z, b)
	}
	last := side + 1
	for y := y0; y <= y0+houseHigh+3; y++ {
		for x := x0; x <= x0+last; x++ {
			for z := z0 - yard; z <= z0+last; z++ {
				k.handle(proto.Break{Cell: [3]int{x, y, z}, Size: 1})
			}
		}
	}
	leaf := cat.All()[slices.IndexFunc(cat.All(), func(s fitting.Spec) bool { return s.Mount == fitting.Doorway })]
	wide := (leaf.Size[0] + world.Voxels - 1) / world.Voxels
	door := func(x, y, z int) bool { // an opening in the wall to the south
		at := (x-x0)%5 - 2
		return z == z0+last && y > y0 && y <= y0+doorHigh && at >= 0 && at < wide && (x-x0)/5 < doors
	}
	window := func(x, y, z int) bool { // in the wall to the north
		at := (x - x0) % 5
		return z == z0 && y > y0+1 && y <= y0+3 && at >= 2 && at < 5 && (x-x0)/5 < boxes
	}
	for y := y0; y <= y0+houseHigh+1; y++ {
		for x := x0; x <= x0+last; x++ {
			for z := z0; z <= z0+last; z++ {
				wall := x == x0 || z == z0 || x == x0+last || z == z0+last
				if (y == y0 || y == y0+houseHigh+1 || wall) && !door(x, y, z) && !window(x, y, z) {
					put(x, y, z, world.Planks)
				}
			}
		}
	}
	for i, b := range blocks {
		put(x0+i%(last+1), y0+houseHigh+2, z0+i/(last+1), b)
	}
	// fit puts a fitting on a side of a block, in the middle of it: at the
	// first voxel outside it.
	fit := func(s *fitting.Spec, cell, face [3]int) error {
		var voxel [3]int
		for a := range voxel {
			voxel[a] = cell[a]*world.Voxels + world.Voxels/2
			if face[a] < 0 {
				voxel[a] = cell[a]*world.Voxels - 1
			} else if face[a] > 0 {
				voxel[a] = (cell[a] + 1) * world.Voxels
			}
		}
		home, f, ok := s.Seat(in, voxel, face, 0, false)
		if !ok {
			return fmt.Errorf("the %s does not go on %v", s.Name, face)
		}
		k.handle(proto.PlaceFitting{Cell: home, Fitting: f})
		return nil
	}
	up, down, east := [3]int{0, 1, 0}, [3]int{0, -1, 0}, [3]int{1, 0, 0}
	for i := range doors {
		if err := fit(&leaf, [3]int{x0 + 5*i + 2 + wide/2, y0, z0 + last}, up); err != nil {
			return err
		}
	}
	for i := range boxes {
		if err := fit(specOf(cat, "flower_box_geranium"), [3]int{x0 + 5*i + 3, y0 + 1, z0}, [3]int{0, 0, -1}); err != nil {
			return err
		}
	}
	for range beds {
		if err := fit(specOf(cat, "home_bed_red"), [3]int{x0 + last - 2, y0, z0 + 3}, up); err != nil {
			return err
		}
	}
	each := max(1, side/2)
	for i, s := range things {
		x, z := x0+1+2*(i%each), z0+1+2*(i/each)
		cell, face := [3]int{x, y0, z}, up
		switch s.Mount {
		case fitting.Ceiling:
			cell, face = [3]int{x, y0 + houseHigh + 1, z}, down
		case fitting.Wall:
			cell, face = [3]int{x0, y0 + 2 + i/side, z0 + 1 + i%side}, east
		}
		if err := fit(s, cell, face); err != nil {
			return err
		}
	}
	for i := range torches {
		n := len(things) + i
		put(x0+1+2*(n%each), y0+1, z0+1+2*(n/each), world.Torch)
	}
	return nil
}

// chair builds a seat for a giant, with a back: a block of planks as high as a
// giant's knee, and a wall behind it.
func (k *keeper) chair() error {
	const wide, high, back = 9, 8, 5
	x0, y0, z0, ok := k.plot(wide + 1)
	if !ok {
		return errNoRoom
	}
	for !k.walk([3]float64{float64(x0) - 6, float64(y0) + 12, float64(z0) - 6}, 1) {
		k.p.turn()
	}
	for y := y0; y < y0+high+back; y++ {
		for x := x0; x < x0+wide; x++ {
			for z := z0; z <= z0+wide; z++ {
				k.handle(proto.Break{Cell: [3]int{x, y, z}, Size: 1}) // a tree
				if y < y0+high || z == z0 {
					k.handle(proto.Place{Cell: [3]int{x, y, z}, Size: 1, Block: world.Planks})
				}
			}
		}
	}
	return nil
}

// plot finds a square of the keeper's own land that they may build on, and
// the height a floor there goes at.
func (k *keeper) plot(side int) (x, y, z int, ok bool) {
	cx, cz := k.land.Grid().Centre(hexgrid.Place(k.who))
	for far := 8; far < 70; far += 4 {
		for turn := range 16 {
			a := float64(turn) * math.Pi / 8
			x, z = int(cx+float64(far)*math.Cos(a)), int(cz+float64(far)*math.Sin(a))
			y, ok = 0, true
			for dx := range side {
				for dz := range side {
					y = max(y, k.land.Ground(x+dx, z+dz))
				}
			}
			for dx := range side {
				for dz := range side {
					ok = ok && k.land.MayEdit(k.who, x+dx, y, z+dz)
				}
			}
			if ok {
				return x, y, z, true
			}
		}
	}
	return 0, 0, 0, false
}

func specOf(c *fitting.Catalogue, piece string) *fitting.Spec {
	i := slices.IndexFunc(c.All(), func(s fitting.Spec) bool { return s.Piece == piece })
	if i < 0 {
		return nil
	}
	return &c.All()[i]
}

// blockNamed gives a block by its name in a quest file.
func blockNamed(name string) (world.BlockID, bool) {
	for b := world.BlockID(1); b.Known(); b++ {
		if strings.ReplaceAll(b.String(), " ", "_") == name {
			return b, true
		}
		if _, _, own := b.CustomOf(); own {
			break
		}
	}
	return 0, false
}
