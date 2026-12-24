package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How the great_hall recipe draws the plain blocks of its places: worn
// slabs on the floor, coursed walls, and the giants' chests, barrels,
// crates, books, iron and coals.

// Salts of the choices made by a block's place.
const (
	greatSaltSlab uint32 = 0x67726800 + iota
	greatSaltWall
	greatSaltMoss
	greatSaltBook
	greatSaltCoal
	greatSaltStar
	greatSaltLeaf
	greatSaltThing
)

// greatKinds is how each block type is drawn inside the boxes. A type
// that is not here falls to its own recipe.
func greatKinds() map[world.BlockID]greatDraw {
	return map[world.BlockID]greatDraw{
		world.Flagstone: greatSlabs,
		world.MossStone: greatCourses(&greatStoneCool, 1),
		world.Chest:     greatChest,
		world.Barrel:    greatBarrel,
		world.Crate:     greatCrate,
		world.Bookshelf: greatBooks,
		world.Embers:    greatEmbers,
		world.Iron:      greatIron,
	}
}

// greatEdge reports whether a cube at (x, z) of a block is on an upright
// edge of it that can be seen from both sides, and may so be cut.
func greatEdge(c *detail.Context, x, z int) bool {
	ex := x == 0 && c.Open(-1, 0, 0) || x == detail.Cubes-1 && c.Open(1, 0, 0)
	ez := z == 0 && c.Open(0, 0, -1) || z == detail.Cubes-1 && c.Open(0, 0, 1)
	return ex && ez
}

// greatRound cuts a block's upright edges, n small cubes along each side
// (1 or 2), so that a square post reads as round.
func greatRound(c *detail.Context, g *detail.Grid, n int) {
	for y := 0; y < detail.Cubes; y++ {
		for _, x := range []int{0, detail.Cubes - 1} {
			for _, z := range []int{0, detail.Cubes - 1} {
				if !greatEdge(c, x, z) {
					continue
				}
				for i := 0; i < n; i++ {
					g.Set(iabs(x-i), y, z, detail.Empty)
					g.Set(x, y, iabs(z-i), detail.Empty)
				}
			}
		}
	}
}

// greatSlabs lays a floor of slabs three blocks square with a joint one
// small cube wide, one in six of them worn pale; the underside, seen from
// the room below, is boarded between dark joists.
func greatSlabs(c *detail.Context, g *detail.Grid) {
	g.Fill(greatFlag)
	wx, wz := c.X*detail.Cubes, c.Z*detail.Cubes
	if c.Open(0, 1, 0) {
		const slab = 3 * detail.Cubes
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				row := fdiv(wz+z, slab)
				h := wx + x + row%2*detail.Cubes*3/2
				m := greatFlag
				switch {
				case fmod(wz+z, slab) == 0 || fmod(h, slab) == 0:
					m = greatFlagJoint
				case detail.Hash(fdiv(h, slab), c.Y, row, greatSaltSlab)%6 == 0:
					m = greatFlagWorn
				}
				g.Set(x, detail.Cubes-1, z, m)
			}
		}
	}
	if c.Open(0, -1, 0) {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				m := greatOak
				if fmod(c.Z, 3) == 0 {
					m = greatOakDark
				}
				g.Set(x, 0, z, m)
			}
		}
	}
}

// greatTread is a step of a tower's stair: slabs, and its edge worn pale
// where every keeper treads.
func greatTread(c *detail.Context, g *detail.Grid) {
	g.Fill(greatFlag)
	for _, side := range walls {
		if open(c, side) {
			for a := 0; a < detail.Cubes; a++ {
				x, y, z := face(side, a, detail.Cubes-1, 0)
				g.Set(x, y, z, greatFlagWorn)
			}
		}
	}
}

// greatStones is the colours of a coursed wall.
type greatStones struct{ body, dark, joint detail.Material }

var (
	greatStoneCool = greatStones{greatWall, greatWallDark, greatWallJoint}
	greatStoneWarm = greatStones{greatWarm, greatWarmDark, greatWarmJoint}
)

// greatCourses lays a wall of giants' stones three blocks long and two high,
// broken joint, one in four dark, with moss at its foot: only in a block
// that stands on a floor, and reach blocks up.
func greatCourses(s *greatStones, moss int) greatDraw {
	return func(c *detail.Context, g *detail.Grid) {
		g.Fill(s.body)
		wy := c.Y * detail.Cubes
		for side := range detail.Sides {
			if !open(c, side) || side == 2 {
				continue
			}
			ax := 0
			if side < 2 {
				ax = 2
			}
			base := [3]int{c.X, 0, c.Z}[ax] * detail.Cubes
			row, foot := fdiv(c.Y, 2), fmod(c.Y, 2) == 0
			if side == 3 {
				row, foot = fdiv(c.Z, 2), fmod(c.Z, 2) == 0 // a vault's stones run on across it
			}
			for a := 0; a < detail.Cubes; a++ {
				h := base + a + row%2*detail.Cubes*3/2
				stone := fdiv(h, 3*detail.Cubes)
				tone := s.body
				if detail.Hash(stone, row, ax, greatSaltWall)%4 == 0 {
					tone = s.dark
				}
				for b := 0; b < detail.Cubes; b++ {
					m := tone
					if b == 0 && foot || fmod(h, 3*detail.Cubes) == 0 {
						m = s.joint
					}
					x, y, z := face(side, a, b, 0)
					g.Set(x, y, z, m)
				}
			}
			if moss > 0 && side != 3 && !c.Open(0, -1, 0) && greatFloorBefore(c, side) {
				for a := 0; a < detail.Cubes; a++ {
					// A tuft: six across, low at its ends and high in its
					// middle.
					patch := detail.Hash(fdiv(base+a, 6), wy, ax, greatSaltMoss)
					if patch%4 != 0 {
						continue
					}
					high := [6]int{1, 1, 3, 3, 2, 2}[fmod(base+a, 6)]
					if patch>>8%2 == 0 {
						high = [6]int{1, 1, 1, 2, 2, 0}[fmod(base+a, 6)]
					}
					m := greatMoss
					if patch>>4%2 == 0 {
						m = greatMossDark
					}
					for b := 0; b < high; b++ {
						x, y, z := face(side, a, b, 0)
						g.Set(x, y, z, m)
					}
				}
			}
		}
	}
}

// greatFloorBefore reports whether the block before a side stands on a
// floor: the wall's foot is there.
func greatFloorBefore(c *detail.Context, side int) bool {
	n := &detail.Sides[side].Normal
	return !c.Open(n[0], -1, n[2])
}

// greatFront gives the side a chest, a crate or a shelf shows to the
// room: the open wall side whose opposite is against something, or else
// the first open one.
func greatFront(c *detail.Context) int {
	first := -1
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		if first < 0 {
			first = side
		}
		if !open(c, side^1) {
			return side
		}
	}
	return first
}

// greatChest is a chest of the giants: oak boards, iron at its corners, a
// lid with a dark gap under it and a gold lock. It is duller than the
// loot chests, which glow.
func greatChest(c *detail.Context, g *detail.Grid) {
	g.Fill(greatOak)
	const n = detail.Cubes
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for a := 0; a < n; a++ {
			for b := 0; b < n; b++ {
				m := detail.Empty
				switch {
				case a == 0 || a == n-1:
					m = detail.Iron
				case b == 4:
					m = greatInk
				case b == 2:
					m = greatOakDark
				}
				if m != detail.Empty {
					x, y, z := face(side, a, b, 0)
					g.Set(x, y, z, m)
				}
			}
		}
	}
	if c.Open(0, 1, 0) {
		g.Box([3]int{0, n - 1, 0}, [3]int{1, n, n}, detail.Iron)
		g.Box([3]int{n - 1, n - 1, 0}, [3]int{n, n, n}, detail.Iron)
	}
	if f := greatFront(c); f >= 0 {
		for a := 3; a < 5; a++ {
			for b := 3; b < 6; b++ {
				x, y, z := face(f, a, b, 0)
				g.Set(x, y, z, greatGold)
			}
		}
	}
}

// greatBarrel is staves of oak, their joints dark, with two iron hoops;
// its upright edges are cut, and its head is set in.
func greatBarrel(c *detail.Context, g *detail.Grid) {
	g.Fill(greatOakUp)
	const n = detail.Cubes
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for a := 0; a < n; a++ {
			for b := 0; b < n; b++ {
				m := greatOakUp
				if a%3 == 1 {
					m = greatOakDarkUp
				}
				if b == 1 || b == n-2 {
					m = detail.Iron
				}
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, m)
			}
		}
	}
	if c.Open(0, 1, 0) {
		g.Box([3]int{1, n - 1, 1}, [3]int{n - 1, n, n - 1}, detail.Empty)
		g.Box([3]int{1, n - 2, 1}, [3]int{n - 1, n - 1, n - 1}, greatHoney)
	}
	greatRound(c, g, 1)
}

// greatCrate is a crate: boards set back in a dark frame, and one brace
// across.
func greatCrate(c *detail.Context, g *detail.Grid) {
	g.Fill(greatHoney)
	const n = detail.Cubes
	for side := range detail.Sides {
		if !open(c, side) || side == 3 {
			continue
		}
		for a := 0; a < n; a++ {
			for b := 0; b < n; b++ {
				x, y, z := face(side, a, b, 0)
				switch {
				case a == 0 || a == n-1 || b == 0 || b == n-1, side != 2 && a == b:
					g.Set(x, y, z, greatOakDark)
				case b%3 == 0:
					g.Set(x, y, z, greatOak)
				}
			}
		}
	}
}

// greatSpines is the colours of the books.
var greatSpines = []detail.Material{greatRed, greatTeal, greatMustard, greatPlum, greatLeaf, greatSky, greatLinenDim}

// greatBooks is a shelf of the giants' books: two boards a block, books
// one or two small cubes wide, a gap here and there, and one lying flat.
func greatBooks(c *detail.Context, g *detail.Grid) { greatBooksOf(c, g, false) }

// greatBooksOf is greatBooks; clasped books, of the Locked Stacks, have a
// clasp of gold on every third.
func greatBooksOf(c *detail.Context, g *detail.Grid, clasped bool) {
	g.Fill(greatOakDark)
	const n = detail.Cubes
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		base := [3]int{c.X, 0, c.Z}[along(side)] * n
		for shelf := 0; shelf < 2; shelf++ {
			for a := 0; a < n; {
				h := detail.Hash(base+a, c.Y*2+shelf, side, greatSaltBook)
				w := 2 + int(h%2)
				m := greatSpines[(int(h>>4)%3+a)%len(greatSpines)]
				tall := 3
				if h>>8%5 == 0 {
					tall = 2
				}
				if h>>12%16 == 0 {
					tall = 0 // a gap: somebody is reading it
				}
				for i := 0; i < w && a+i < n; i++ {
					for b := 1; b <= 3; b++ {
						x, y, z := face(side, a+i, shelf*4+b, 0)
						switch {
						case b > tall:
							g.Set(x, y, z, detail.Empty)
							x, y, z = face(side, a+i, shelf*4+b, 1)
							g.Set(x, y, z, greatInk)
						case clasped && b == 2 && h>>16%3 == 0:
							g.Set(x, y, z, greatGold)
						default:
							g.Set(x, y, z, m)
						}
					}
				}
				a += w
			}
		}
	}
}

// greatEmbers is a bed of coals: some bright, some under ash.
func greatEmbers(c *detail.Context, g *detail.Grid) { greatCoals(c, g, 4) }

// greatCoals is a bed of coals of which bright in ten glow.
func greatCoals(c *detail.Context, g *detail.Grid, bright uint32) {
	g.Fill(greatCoal)
	for y := 0; y < detail.Cubes; y += 2 {
		for z := 0; z < detail.Cubes; z += 2 {
			for x := 0; x < detail.Cubes; x += 2 {
				h := detail.Hash(c.X*4+x/2, c.Y*4+y/2, c.Z*4+z/2, greatSaltCoal)
				m := greatAsh
				switch {
				case h%10 < bright/4:
					m = greatFlame
				case h%10 < bright:
					m = greatCoal
				}
				g.Box([3]int{x, y, z}, [3]int{x + 2, y + 2, z + 2}, m)
			}
		}
	}
}

// greatIron is wrought iron: a rivet in every third block's sides, and a
// rod of it (iron over and under, nothing beside) is a chain, its links
// turned in turn.
func greatIron(c *detail.Context, g *detail.Grid) {
	g.Fill(detail.Iron)
	rod := !c.Open(0, 1, 0) || !c.Open(0, -1, 0)
	for _, side := range walls {
		rod = rod && open(c, side)
	}
	if rod {
		// Two links a block: one seen broad from the east, one from the
		// south, each with a hole in it.
		const n = detail.Cubes
		for y := 0; y < n; y++ {
			for a := 0; a < n; a++ {
				if y < n/2 {
					g.Set(0, y, a, detail.Empty)
					g.Set(n-1, y, a, detail.Empty)
				} else {
					g.Set(a, y, 0, detail.Empty)
					g.Set(a, y, n-1, detail.Empty)
				}
			}
		}
		return
	}
	for side := range detail.Sides {
		if !open(c, side) || side == 2 || fmod(c.X+c.Y+c.Z, 3) != 0 {
			continue
		}
		for a := 3; a < 5; a++ {
			for b := 3; b < 5; b++ {
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, greatPewter)
			}
		}
	}
}
