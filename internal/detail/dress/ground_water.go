package dress

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// ground dresses grass, dirt and sand wherever they are (docs/ground-water.md).
//
//   - Grass is turf laid over soil: at each open side the turf hangs down
//     in tongues, one small cube proud of the soil under it. Its top is a
//     meadow: broad drifts of darker, lighter and drier grass that run
//     over many blocks. Where it meets a path its edge is worn to earth.
//   - Dirt is a cut in the earth: a level dark seam, hollows with roots
//     and stones in them, and now and then a find.
//   - Sand slumps: the edge of each step has lost some of its small
//     cubes, tops have patches of paler sand, and a step over water is damp.
//
// All of it is one small cube deep, and only at sides that can be seen.
// What grows on it and stands in the water is the client's ground cover
// (cmd/emberkeep/cover*.go): a block that touches water is never dressed.
type ground struct{}

func init() { detail.RegisterBlock(ground{}, world.Grass, world.Dirt, world.Sand) }

func (ground) Name() string { return "ground" }

// Claims: every block that can be seen, so that no dressed top lies
// beside one with a tile.
func (ground) Claims(*detail.Context) bool { return true }

// PlainWhenCoarse: at 12 cm a step of turf is a green half over a brown
// half, which the tile's own painted fringe shows as well. The land past
// Fine's reach is nearly all of the land there is, and costs nothing.
func (ground) PlainWhenCoarse() bool { return true }

func (ground) Dress(c *detail.Context, out *detail.Block) {
	switch c.Block {
	case world.Grass:
		groundGrass(c, out)
	case world.Dirt:
		groundDirt(c, out)
	default:
		groundSand(c, out)
	}
}

// groundTile gives the mean colour of a block's tile, so that the land
// does not change colour where detail ends.
func groundTile(t world.Tile) [3]uint8 {
	m := atlas.Average(t)
	return [3]uint8{m.R, m.G, m.B}
}

func groundDefine(name string, rgb [3]uint8, g detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "ground." + name, RGB: rgb, Grain: g})
}

var (
	groundTurf     = groundDefine("turf", groundTile(world.TileGrassTop), detail.Speckle(26))
	groundTurfLit  = groundDefine("turf_lit", [3]uint8{90, 146, 50}, detail.Speckle(26))
	groundTurfDeep = groundDefine("turf_deep", [3]uint8{54, 112, 40}, detail.Speckle(24))
	groundTurfDry  = groundDefine("turf_dry", [3]uint8{108, 136, 54}, detail.Speckle(28))
	groundSoil     = groundDefine("soil", groundTile(world.TileDirt), detail.Speckle(20))
	groundSoilDeep = groundDefine("soil_deep", [3]uint8{84, 58, 38}, detail.Speckle(16))
	groundPebble   = groundDefine("pebble", [3]uint8{140, 126, 106}, detail.Speckle(12))
	groundSandDry  = groundDefine("sand", groundTile(world.TileSand), detail.Speckle(14))
	groundSandPale = groundDefine("sand_pale", [3]uint8{216, 197, 138}, detail.Speckle(18))
	groundSandDamp = groundDefine("sand_damp", [3]uint8{164, 142, 92}, detail.Speckle(14))
)

// groundNoise is a smooth field over the land, 0 up to 1: a value at each
// point of a grid span small cubes apart, and an even curve between. It
// is counted in the world's small cubes, so it runs on from block to
// block.
func groundNoise(x, z, span int, salt uint32) float32 {
	ix, iz := fdiv(x, span), fdiv(z, span)
	fx, fz := float32(fmod(x, span))/float32(span), float32(fmod(z, span))/float32(span)
	fx, fz = fx*fx*(3-2*fx), fz*fz*(3-2*fz)
	at := func(x, z int) float32 { return float32(detail.Hash(x, 0, z, salt)&0xFFFF) / 0xFFFF }
	a, b := at(ix, iz), at(ix+1, iz)
	c, d := at(ix, iz+1), at(ix+1, iz+1)
	return (a*(1-fx)+b*fx)*(1-fz) + (c*(1-fx)+d*fx)*fz
}

// groundDrift gives the grass of a place of the top, in the world's small
// cubes. The drifts are drawn in squares of four small cubes, a quarter
// of a metre, with a ragged edge: fine enough beside a block of half a
// metre, and few enough faces for a whole meadow.
func groundDrift(x, z int) detail.Material {
	x, z = fdiv(x, 4), fdiv(z, 4)
	rag := (float32(detail.Hash(x, 1, z, 0x7261)&0xFF)/255 - 0.5) * 0.04
	switch n := groundNoise(x, z, 11, 0x6472) + rag; {
	case n > 0.73:
		return groundTurfDeep
	case n < 0.24:
		return groundTurfLit
	}
	if groundNoise(x, z, 17, 0x6479)+rag > 0.78 {
		return groundTurfDry
	}
	return groundTurf
}

// groundLips is how far the turf hangs down a block's side, in small
// cubes: mostly five, here a thin one, there a long tongue. With the grass
// at the foot that leaves a band of earth two small cubes high, whose
// rows are equally dark, so a step of land is few faces.
var groundLips = [8]int{5, 5, 5, 5, 5, 4, 4, 6}

func groundGrass(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(groundSoil)
	g.Box([3]int{0, 6, 0}, [3]int{8, 8, 8}, groundTurf)
	sky := c.Open(0, 1, 0)
	if sky {
		groundTop(c, g)
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax, foot := along(side), 0
		h := c.Hash(uint32(55 + side))
		base := groundLips[h&7]
		w0 := [3]int{c.X, 0, c.Z}[ax] * detail.Cubes
		for a := 0; a < detail.Cubes; a++ {
			x, _, z := face(side, a, 0, 0)
			lip := g.At(x, detail.Cubes-1, z) // the colour of the turf over it
			depth := base
			// One side in five is ragged; roots need all of the recess.
			if h>>26%5 == 0 && !groundRooted(c, side, base, h>>3) {
				depth += int(detail.Hash(fdiv(w0+a, 4), c.Y, [3]int{c.X, 0, c.Z}[2-ax], uint32(side)+0x6c69) & 1)
			}
			for b := 0; b < detail.Cubes; b++ {
				m := lip
				if b < detail.Cubes-depth {
					m = detail.Empty
				}
				// At a corner of the land two sides meet in one column of
				// small cubes: the turf's longer tongue has it.
				if m == detail.Empty && groundCorner(c, side, a) && b >= detail.Cubes-4 {
					m = lip
				}
				g.Set(x, b, z, m)
			}
		}
		// Grass grows up to the foot of a step: without it the lit top of
		// the block below draws a bright line along every step.
		if n := detail.Sides[side].Normal; c.At(n[0], -1, n[2]) == world.Grass || c.At(n[0], -1, n[2]) == world.Sand {
			grown := groundTurfDeep // it is in the step's shade
			if c.At(n[0], -1, n[2]) == world.Sand {
				grown = groundSandDry // sand has drifted against it
			}
			for a := 0; a < detail.Cubes; a++ {
				x, y, z := face(side, a, 0, 0)
				if g.At(x, y, z) == detail.Empty {
					g.Set(x, y, z, grown)
				}
			}
			foot = 2
		}
		groundLipPieces(c, out, side, base, h>>3, foot, sky)
	}
}

// groundCorner reports whether the small cube a along a side is at a
// corner of the block whose other side is open too.
func groundCorner(c *detail.Context, side, a int) bool {
	var d [3]int
	switch a {
	case 0:
		d[along(side)] = -1
	case detail.Cubes - 1:
		d[along(side)] = 1
	default:
		return false
	}
	return c.Open(d[0], 0, d[2])
}

// groundTop lays the meadow's drifts on the top of a block of grass, and
// wears its edge where it meets a path or a wall.
func groundTop(c *detail.Context, g *detail.Grid) {
	const top = detail.Cubes - 1
	x0, z0 := c.X*detail.Cubes, c.Z*detail.Cubes
	for z := 0; z < detail.Cubes; z += 4 {
		for x := 0; x < detail.Cubes; x += 4 {
			if m := groundDrift(x0+x, z0+z); m != groundTurf {
				g.Box([3]int{x, top - 1, z}, [3]int{x + 4, top + 1, z + 4}, m)
			}
		}
	}
	for _, side := range walls {
		n := detail.Sides[side].Normal
		if !groundPaved(c.At(n[0], 0, n[2])) || !c.Open(n[0], 1, n[2]) {
			continue
		}
		// Feet leave a path here and there: bites of bare earth, a stone.
		for a := 0; a < detail.Cubes; a += 4 {
			h := detail.Hash(x0+a*iabs(n[2]), c.Y, z0+a*iabs(n[0]), uint32(side)+0x7761)
			if h&3 == 0 {
				continue
			}
			m, wide := groundSoil, 1+int(h>>2&1)
			if h>>4&7 == 0 {
				m, wide = groundPebble, 1
			}
			for b := a; b < a+2+int(h>>8&1)*2; b++ {
				for d := 0; d < wide; d++ {
					x, _, z := face(side, b, 0, d)
					g.Set(x, top, z, m)
				}
			}
		}
	}
}

// groundPaved reports whether a block is one that people laid to walk on.
func groundPaved(b world.BlockID) bool {
	return b.Opaque() && b != world.Grass && b != world.Dirt && b != world.Sand && b != world.Stone && b != world.Log && b != world.CragRock
}

// groundBlades are the pieces that hang from the turf.
var groundBlades = [2]string{"ground_blades_a", "ground_blades_b"}

// groundLipPieces hangs grass over the turf's edge and puts roots and
// stones in the shade under it.
// h is the side's own number less the three bits that gave its lip.
func groundLipPieces(c *detail.Context, out *detail.Block, side, base int, h uint32, foot int, sky bool) {
	if n := detail.Sides[side].Normal; groundPaved(c.At(n[0], -1, n[2])) {
		return // a floor or a path is kept clear, and a doorway with it
	}
	switch r := h & 63; {
	case r < 5:
		put(out, side, groundBlades[r&1], 0, 6, 0, 16, false)
	case r < 6 && sky:
		groundStand(out, side, "ground_blades_c", 0, 10, 0)
	}
	if groundRooted(c, side, base, h) {
		if foot > 0 {
			return // no room for a root over the grass
		}
		if h>>12&1 == 0 {
			groundHang(out, side, "ground_roots_a", int(h>>13&1)*2, 6, 12)
		} else {
			groundHang(out, side, "ground_roots_b", 0, 6, 14)
		}
	} else if base == 5 && h>>23%5 != 0 && h>>6&63 < 4 && !groundCorner(c, side, 0) && !groundCorner(c, side, detail.Cubes-1) {
		put(out, side, "ground_stones", int(h>>12&1)*2, foot, -2, 12, false)
	}
	if sky && h>>14%400 == 0 {
		var v [3]int
		v[along(side)] = 5 + int(h>>22&3)
		v[1] = detail.Voxels
		v[detail.Sides[side].Axis] = 3
		if detail.Sides[side].Normal[detail.Sides[side].Axis] > 0 {
			v[detail.Sides[side].Axis] = detail.Voxels - 4
		}
		out.Place("ground_snail", v[0], v[1], v[2], turns[side].turn, false)
	}
}

// groundRooted reports whether roots hang under the turf of a side: not
// at a corner, where the other side's tongue may be in their way.
func groundRooted(c *detail.Context, side, base int, h uint32) bool {
	return base == 4 && h>>6&63 < 14 && !groundCorner(c, side, 0) && !groundCorner(c, side, detail.Cubes-1)
}

// groundHang puts a piece whose anchor is its top row in the recess of a
// side: t along it, its top at row y.
func groundHang(out *detail.Block, side int, piece string, t, y, wide int) {
	put(out, side, piece, t, y, -2, wide, false)
}

// groundStand puts a face piece against a side, its anchor at row y.
func groundStand(out *detail.Block, side int, piece string, t, y, o int) {
	put(out, side, piece, t, y, o, 16, false)
}

// groundSeam says whether a level of the earth, in the world's small
// cubes, is the dark seam: one in twenty, all the way round a cut.
func groundSeam(y int) bool { return fmod(y, 20) == 6 }

func groundDirt(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(groundSoil)
	for y := 0; y < detail.Cubes; y++ {
		if groundSeam(c.Y*detail.Cubes + y) {
			g.Box([3]int{0, y, 0}, [3]int{8, y + 1, 8}, groundSoilDeep)
		}
	}
	sky := c.Open(0, 1, 0)
	if sky {
		// Clods and a stone, pressed flush into the bare earth.
		g.Box([3]int{0, 7, 0}, [3]int{8, 8, 8}, groundSoil)
		h := c.Hash(0x636c)
		x, z := int(h>>4&3), int(h>>6&3)
		switch h & 7 {
		case 0, 1:
			g.Box([3]int{x, 7, z}, [3]int{x + 4, 8, z + 3}, groundSoilDeep)
		case 2:
			g.Box([3]int{x + 1, 7, z}, [3]int{x + 3, 8, z + 2}, groundPebble)
		}
	}
	covered := c.At(0, 1, 0) == world.Grass || c.At(0, 1, 0) == world.Dirt
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		h := c.Hash(uint32(0x6469 + side))
		if sky && h>>20%3 == 0 { // a nick out of a step's edge
			a := 1 + int(h>>24&3)
			for b := a; b < a+2; b++ {
				x, y, z := face(side, b, 7, 0)
				g.Set(x, y, z, detail.Empty)
			}
		}
		if h>>3%3 == 0 {
			a, b := int(h>>8&3), int(h>>10&1)
			for i := a; i < a+2; i++ {
				x, y, z := face(side, i, b, 0)
				g.Set(x, y, z, groundPebble)
			}
			continue
		}
		groundHollow(out, side, h>>6, covered)
	}
}

// groundHollow takes a hollow out of a cut in the earth, on some sides,
// and puts what the earth held in it: a stone, a root, a find.
func groundHollow(out *detail.Block, side int, h uint32, covered bool) {
	r := h % 140
	if r > 48 {
		return
	}
	long, low, high := 3, 3, 5
	switch {
	case r < 28:
		long, low, high = 7, 2, 6 // stones and roots want a wider one
	case r < 31:
		high = 6
	}
	a := int(h >> 8 % uint32(detail.Cubes-long))
	for i := a; i < a+long; i++ {
		for b := low; b < high; b++ {
			x, y, z := face(side, i, b, 0)
			out.Grid.Set(x, y, z, detail.Empty)
		}
	}
	switch {
	case r < 14:
		put(out, side, "ground_stones", 2*a, 2*low, -2, 12, false)
	case r < 28 && covered:
		groundHang(out, side, "ground_roots_b", 2*a, 2*high-1, 14)
	case r == 28 || r == 29: // a bit of the giants' blue plate
		put(out, side, "ground_shard", 2*a, 2*low, -2, 5, false)
	case r == 30: // an ember bead in its crust
		put(out, side, "ground_bead", 2*a+2, 2*low+1, -2, 3, false)
	}
}

func groundSand(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(groundSandDry)
	const top = detail.Cubes - 1
	sky := c.Open(0, 1, 0)
	x0, z0 := c.X*detail.Cubes, c.Z*detail.Cubes
	damp := false
	for _, side := range walls {
		n := detail.Sides[side].Normal
		damp = damp || c.At(n[0], -1, n[2]).Liquid()
	}
	if sky {
		// The wind leaves patches of paler sand on the open beach. (Lines
		// in them looked like boards.)
		for z := 0; z < detail.Cubes; z += 4 {
			for x := 0; x < detail.Cubes; x += 4 {
				qx, qz := fdiv(x0+x, 4), fdiv(z0+z, 4)
				if groundNoise(qx, qz, 7, 0x7269) > 0.58 {
					g.Box([3]int{x, top, z}, [3]int{x + 4, top + 1, z + 4}, groundSandPale)
				}
			}
		}
	}
	if damp {
		g.Box([3]int{0, 0, 0}, [3]int{8, 3, 8}, groundSandDamp)
	}
	if !sky {
		return
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		ax := along(side)
		for a := 0; a < detail.Cubes; a++ {
			at := [3]int{x0, 0, z0}
			at[ax] += a
			at[ax] = fdiv(at[ax], 4)
			h := detail.Hash(at[0], c.Y, at[2], uint32(side)+0x736c)
			gone := 1
			switch h % 12 {
			case 0, 1, 2:
				gone = 0
			case 3, 4, 5, 6:
				gone = 2
			}
			for b := 0; b < gone; b++ {
				x, y, z := face(side, a, top-b, 0)
				g.Set(x, y, z, detail.Empty)
			}
		}
	}
}
