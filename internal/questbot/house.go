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
	cat, err := fitting.Shipped()
	if err != nil {
		return err
	}
	var things []*fitting.Spec // to stand or hang inside
	var blocks []world.BlockID // to lay on the roof
	floor, doors, torches := 9, 1, 0
	for _, c := range checks {
		switch c.What {
		case "room":
			floor = max(floor, c.Count)
		case "door":
			doors = max(doors, c.Count)
		case "light":
			torches = max(torches, c.Count)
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
	x0, y0, z0, ok := k.plot(side + 2)
	if !ok {
		return errNoRoom
	}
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
			for z := z0; z <= z0+last; z++ {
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
	for y := y0; y <= y0+houseHigh+1; y++ {
		for x := x0; x <= x0+last; x++ {
			for z := z0; z <= z0+last; z++ {
				wall := x == x0 || z == z0 || x == x0+last || z == z0+last
				if (y == y0 || y == y0+houseHigh+1 || wall) && !door(x, y, z) {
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
