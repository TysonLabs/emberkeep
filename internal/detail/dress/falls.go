package dress

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// falls dresses the Crag's three waterfalls (docs/ground-water.md): the
// cleft each stream runs through, in long wet ledges with moss, and the
// rim of the pool it lands in, laid by the giants in blocks. Each stream
// has two rocks in it, and each fall one thing of its own: the north one
// has the giants' fish on its back wall and a tin cup for whoever is
// thirsty, the east one a nest, the west one two stranded toy boats.
//
// The stream's own bed and banks touch the water and stay as they are.
type falls struct {
	lo, hi [3]int
	fall   int // 0 north, 1 east, 2 west
	// The fall's column (the middle of its two), and the level of the
	// stream's water, in world blocks.
	x, y, z int
	pool    bool
}

func init() { detail.RegisterPlace("falls", fallsPlaces) }

const (
	fallsLong  = 21 // from the column the water falls down back to the cleft's end wall
	fallsHigh  = 8  // from the stream up to the Crag's top
	fallsRound = 12 // the pool with its rim, from its middle
)

func fallsPlaces(site detail.Site) []detail.Place {
	var out []detail.Place
	for i, f := range site.Plan.Falls() {
		x, z := site.X+fdiv(int(2*f.X), 2), site.Z+fdiv(int(2*f.Z), 2)
		if f.X < 0 {
			x = site.X - int(-f.X+0.5)
		}
		if f.Z < 0 {
			z = site.Z - int(-f.Z+0.5)
		}
		y := site.Y + f.Top - 1
		c := falls{fall: i, x: x, y: y, z: z}
		switch i {
		case 0:
			c.lo, c.hi = [3]int{x - 3, y, z - 1}, [3]int{x + 3, y + fallsHigh + 1, z + fallsLong + 1}
		case 1:
			c.lo, c.hi = [3]int{x - fallsLong, y, z - 3}, [3]int{x + 2, y + fallsHigh + 1, z + 3}
		default:
			c.lo, c.hi = [3]int{x - 1, y, z - 3}, [3]int{x + fallsLong + 1, y + fallsHigh + 1, z + 3}
		}
		foot := site.Y + f.Foot
		p := falls{fall: i, x: x, y: foot, z: z, pool: true,
			lo: [3]int{x - fallsRound, foot - 3, z - fallsRound}, hi: [3]int{x + fallsRound + 1, foot, z + fallsRound + 1}}
		out = append(out, c, p)
	}
	return out
}

func (falls) Name() string              { return "falls" }
func (f falls) Bounds() (lo, hi [3]int) { return f.lo, f.hi }

func (f falls) Claims(c *detail.Context) bool {
	if c.Block != world.CragRock {
		return false
	}
	if !f.pool {
		// The row at the top is the cleft's roof, and only that.
		return c.Y < f.y+fallsHigh || c.Open(0, -1, 0)
	}
	// The rim is a ring; the rock beyond it is the Chasm's.
	dx, dz := 2*(c.X-f.x)+1, 2*(c.Z-f.z)+1
	if f.fall == 0 {
		dz--
	} else {
		dx--
	}
	return dx*dx+dz*dz <= 23*23
}

func fallsDefine(name string, rgb [3]uint8, grain int) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "falls." + name, RGB: rgb, Grain: detail.Speckle(grain)})
}

func fallsTile() [3]uint8 {
	m := atlas.Average(world.CragRock.Tile(world.FaceSide))
	return [3]uint8{m.R, m.G, m.B}
}

var (
	fallsRock = fallsDefine("rock", fallsTile(), 18)
	fallsWet  = fallsDefine("rock_wet", [3]uint8{70, 71, 76}, 14)
	fallsMoss = fallsDefine("moss", [3]uint8{84, 124, 52}, 22)
)

// fallsFish is the giants' fish as it is cut in the rock: # is cut away.
var fallsFish = [12]string{
	"........................",
	".........####...........",
	".....##########......##.",
	"...##############...###.",
	"..#################.###.",
	".###.##################.",
	".######################.",
	"..#################.###.",
	"...##############...###.",
	".....##########......##.",
	".........####...........",
	"........................",
}

// fallsFishUp is how far over the stream the fish's lowest row is, in
// small cubes.
const fallsFishUp = 20

// place gives where a block is in its cleft: across it (-3 and 2 are its
// walls) and back from the column the water falls down.
func (f falls) place(c *detail.Context) (across, back int) {
	switch f.fall {
	case 0:
		return c.X - f.x, c.Z - f.z
	case 1:
		return c.Z - f.z, f.x - c.X
	}
	return c.Z - f.z, c.X - f.x
}

func (f falls) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(fallsRock)
	if f.pool {
		f.rim(c, out)
		return
	}
	across, back := f.place(c)
	up := c.Y - f.y - 1 // blocks over the stream's top
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		fish := f.fall == 0 && side == 5 && back == fallsLong
		f.ledges(c, g, side, up, fish)
		if fish {
			f.carve(g, across, up)
			continue
		}
		h := c.Hash(uint32(0x6d6f + side))
		inside := up >= 0 && back >= 0 && (across == -3 || across == 2)
		switch {
		case f.fall == 0 && inside && across == -3 && side == 0 && back == fallsLong-3 && up == 1:
			stand(out, side, "fall_cup", 8, 12, 0, 0)
		case up >= 1 && h%8 == 0 && back < fallsLong-4:
			put(out, side, "fall_moss_a", 0, 13, 0, 16, h>>5&1 == 0)
		case inside && up == fallsHigh-2 && h%8 < 3:
			stand(out, side, "trees_root_drop", 4+int(h>>8&7), 9, 0, 0)
		}
	}
	if up == -1 && back == -1 {
		f.brink(c, out, across)
	}
}

// ledges lays a side in courses of four small cubes: one long run in
// three is set back, so level ledges run along the cleft, dark where the
// water reaches and mossy under each ledge's lip.
func (f falls) ledges(c *detail.Context, g *detail.Grid, side, up int, flush bool) {
	ax := along(side)
	w0, y0 := [3]int{c.X, 0, c.Z}[ax]*detail.Cubes, c.Y*detail.Cubes
	back := func(course, a int) bool {
		shift := int(detail.Hash(course, ax, 1, 0x666c) & 15)
		return !flush && detail.Hash(course, fdiv(w0+a+shift, 12), ax, 0x6661)%3 == 0
	}
	for b := 0; b < detail.Cubes; b++ {
		y := up*detail.Cubes + b
		course := fdiv(y0+b, 4)
		for a := 0; a < detail.Cubes; a++ {
			// The water's reach goes up and down along the wall.
			reach := detail.Hash(fdiv(w0+a, 4), side, 0, 0x7765)
			wet := 9 + int(reach%4)*2
			if reach>>8%5 == 0 {
				wet += 8
			}
			m := fallsRock
			if y < wet {
				m = fallsWet
			}
			x, yy, z := face(side, a, b, 1)
			if g.At(x, yy, z) == fallsRock {
				g.Set(x, yy, z, m)
			}
			x, yy, z = face(side, a, b, 0)
			switch {
			case back(course, a):
				m = detail.Empty
			case fmod(y0+b, 4) == 3 && back(course+1, a):
				m = fallsMoss
			}
			g.Set(x, yy, z, m)
		}
	}
}

// carve cuts the part of the giants' fish that is on one block of the
// cleft's end wall, which faces north.
func (f falls) carve(g *detail.Grid, across, up int) {
	for b := 0; b < detail.Cubes; b++ {
		row := len(fallsFish) - 1 - (up*detail.Cubes + b - fallsFishUp)
		if row < 0 || row >= len(fallsFish) {
			continue
		}
		for a := 0; a < detail.Cubes; a++ {
			// It is seen from the north, so east is on the left.
			col := 27 - ((across+2)*detail.Cubes + a)
			if col < 0 || col >= len(fallsFish[row]) || fallsFish[row][col] != '#' {
				continue
			}
			x, y, z := face(5, a, b, 0)
			g.Set(x, y, z, detail.Empty)
			x, y, z = face(5, a, b, 1)
			g.Set(x, y, z, fallsWet)
		}
	}
}

// brink has the two outer corners of the brim hold what is by the edge:
// a rock each that parts the stream, and the fall's own thing.
func (f falls) brink(c *detail.Context, out *detail.Block, across int) {
	const n = detail.Voxels
	// at gives a voxel from this block's corner, for a place across the
	// stream and back from the column the water falls down, in voxels.
	at := func(u, v int) (x, z int) {
		switch f.fall {
		case 0:
			return (f.x-c.X)*n + u, (f.z-c.Z)*n + v
		case 1:
			return (f.x-c.X)*n + n - 1 - v, (f.z-c.Z)*n + u
		}
		return (f.x-c.X)*n + v, (f.z-c.Z)*n + u
	}
	switch across {
	case -3:
		x, z := at(-12, 3*n)
		out.Place("fall_splitter", x, n, z, f.fall, false)
		if f.fall == 2 {
			out.Place("shore_boat", 4, n, 8, 0, false)
			out.Place("shore_boat", 12, n, 8, 2, false)
		}
	case 2:
		x, z := at(10, 6*n)
		out.Place("fall_splitter", x, n, z, f.fall+1, false)
		if f.fall == 1 {
			out.Place("fall_nest", 8, n, 8, 0, false)
		}
	}
}

// rim lays the pool's rim in the giants' blocks: a course to a block of
// height, a joint every twelve small cubes, dark and dripping at the top
// and mossy at the foot.
func (f falls) rim(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	top := c.Y == f.y-1
	if c.Open(0, 1, 0) {
		g.Box([3]int{0, 4, 0}, [3]int{8, 8, 8}, fallsWet)
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		w0 := [3]int{c.X, 0, c.Z}[ax] * detail.Cubes
		h := c.Hash(uint32(0x7269 + side))
		drip, wide := int(h&7), 2+int(h>>4&1)
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				m := fallsRock
				switch {
				case b == 0 || fmod(w0+a+6*(c.Y&1), 12) == 0:
					m = detail.Empty
				case top && b >= 4, h>>8&3 == 0 && a >= drip && a < drip+wide:
					m = fallsWet
				case c.Y == f.lo[1] && b < 3 && detail.Hash(fdiv(w0+a, 4), side, 0, 0x6d73)&1 == 0:
					m = fallsMoss
				}
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, m)
			}
		}
		if top && h>>12%5 == 0 {
			put(out, side, "fall_moss_a", 0, 15, 0, 16, false)
		}
	}
}
