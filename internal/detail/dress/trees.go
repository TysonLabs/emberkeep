package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// trees dresses every log and every block of leaves: the woods, the trees
// of the Keep, and what players build of them. A trunk gets furrows, moss
// on its north side, boughs and a grip of roots; a crown is cut into
// leaves of a few tones with a ragged edge. One wild tree in nine is a
// mouse's home, with a door, a lamp in the window and a letterbox.
//
// The Keep's named trees have their own Place (trees_named.go), which
// draws the same bark and leaves and adds what belongs to one tree. The
// floor of a wood is ground cover: cmd/emberkeep/props_forest.go.
type trees struct{}

func init() { detail.RegisterBlock(trees{}, world.Log, world.Leaves) }

func (trees) Name() string { return "trees" }

func (trees) Claims(*detail.Context) bool { return true }

// PlainWhenCoarse gives leaves and logs past Fine's reach to the plain
// block. A wood has more sides than any street: at 12 cm that ring alone
// held up to 540,000 quads at High, to show three near greens where the
// tile has already as many.
func (trees) PlainWhenCoarse() bool { return true }

func (trees) Dress(c *detail.Context, out *detail.Block) {
	k := TreesKind(c.X, c.Z)
	if c.Block == world.Leaves {
		treesLeaves(c, out, k)
		treesSprays(c, out, k)
		return
	}
	treesLog(c, out, k, treesAxis(c), false)
	treesWild(c, out)
}

// The salts of the recipe's choices, one each.
const (
	treesSaltGrove = 0x7401 + iota
	treesSaltFurrow
	treesSaltFilled
	treesSaltStrip
	treesSaltStripAt
	treesSaltMoss
	treesSaltPlateRow
	treesSaltPlate
	treesSaltClump
	treesSaltBite
	treesSaltDoor
	treesSaltDoorWay
	treesSaltWindow
	treesSaltRoot
	treesSaltTrunk
	treesSaltBough
	treesSaltSpray
	treesSaltTuft
	treesSaltHang
	treesSaltNest
	treesSaltFruit
)

// The kinds of tree. A wood is of one kind for some forty blocks, so a
// keeper can say which wood is home.
const (
	treesOak = iota
	treesLime
	treesBeech
	treesKinds
)

// treesPieceKind ends the name of each kind's leaf pieces.
var treesPieceKind = [treesKinds]string{"oak", "lime", "beech"}

// treesColours are one kind's materials. The mean of what is seen of each
// stays close to the block's own tile, so a tree does not change colour
// where detail ends (TestATreeKeepsItsColourWhereDetailEnds). A season can
// swap the four leaf colours later.
type treesColours struct {
	bark, barkEast, barkSouth    detail.Material
	light, lightEast, lightSouth detail.Material
	deep                         detail.Material
	leaf, sun, shade, dark       detail.Material
}

func treesDefine(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "trees." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

// treesPalette defines one kind's materials from its seven colours.
func treesPalette(kind string, bark, light, deep, leaf, sun, shade, dark [3]uint8) treesColours {
	along := func(name string, c [3]uint8, axis int) detail.Material {
		return treesDefine(kind+"_"+name, c[0], c[1], c[2], detail.Streaks(axis, 34))
	}
	leafy := func(name string, c [3]uint8, strength int) detail.Material {
		return treesDefine(kind+"_"+name, c[0], c[1], c[2], detail.Speckle(strength))
	}
	return treesColours{
		bark: along("bark", bark, 1), barkEast: along("bark_e", bark, 0), barkSouth: along("bark_s", bark, 2),
		light: along("bark_light", light, 1), lightEast: along("bark_light_e", light, 0), lightSouth: along("bark_light_s", light, 2),
		deep: along("bark_deep", deep, 1),
		leaf: leafy("leaf", leaf, 52), sun: leafy("leaf_sun", sun, 44), shade: leafy("leaf_shade", shade, 48), dark: leafy("leaf_dark", dark, 40),
	}
}

var treesOf = [treesKinds]treesColours{
	treesOak: treesPalette("oak", [3]uint8{92, 63, 34}, [3]uint8{112, 79, 44}, [3]uint8{56, 37, 20},
		[3]uint8{34, 98, 30}, [3]uint8{54, 126, 40}, [3]uint8{24, 76, 26}, [3]uint8{15, 50, 18}),
	treesLime: treesPalette("lime", [3]uint8{100, 73, 43}, [3]uint8{120, 90, 54}, [3]uint8{60, 43, 25},
		[3]uint8{48, 106, 26}, [3]uint8{80, 136, 38}, [3]uint8{33, 82, 24}, [3]uint8{20, 54, 18}),
	treesBeech: treesPalette("beech", [3]uint8{84, 62, 40}, [3]uint8{102, 78, 52}, [3]uint8{52, 38, 25},
		[3]uint8{46, 88, 26}, [3]uint8{74, 112, 36}, [3]uint8{33, 68, 24}, [3]uint8{21, 46, 17}),
}

var (
	treesMoss     = treesDefine("moss", 74, 112, 44, detail.Speckle(44))
	treesWood     = treesDefine("wood", 168, 128, 76, detail.Speckle(16))
	treesWoodRing = treesDefine("wood_ring", 136, 98, 56, detail.Speckle(16))
)

// treesGrove is how far apart the points of the field are that picks a
// wood's kind, in blocks.
const treesGrove = 44

// TreesKind gives the kind of tree that grows in a column (0 oak, 1 lime,
// 2 beech), from a smooth field over the land. It is the same for every
// block of a column, so a trunk is always of one kind. The forest floor
// asks it too: acorns lie under oaks.
func TreesKind(x, z int) int {
	x, z = x-world.LandShift, z-world.LandShift
	ix, iz := fdiv(x, treesGrove), fdiv(z, treesGrove)
	at := func(i, j int) float64 {
		return float64(detail.Hash(ix+i+world.LandShift, 0, iz+j+world.LandShift, treesSaltGrove)&0xffff) / 0x10000
	}
	ease := func(v int) float64 {
		t := float64(fmod(v, treesGrove)) / treesGrove
		return t * t * (3 - 2*t)
	}
	tx, tz := ease(x), ease(z)
	v := (at(0, 0)*(1-tx)+at(1, 0)*tx)*(1-tz) + (at(0, 1)*(1-tx)+at(1, 1)*tx)*tz
	switch {
	case v < 0.36:
		return treesBeech
	case v > 0.64:
		return treesLime
	}
	return treesOak
}

// treesAxis gives the axis a log lies along: up for a trunk, a post or a
// log alone, and east or south for one laid between others, as a beam is.
func treesAxis(c *detail.Context) int {
	switch {
	case c.At(0, 1, 0) == world.Log || c.At(0, -1, 0) == world.Log:
		return 1
	case c.At(1, 0, 0) == world.Log || c.At(-1, 0, 0) == world.Log:
		return 0
	case c.At(0, 0, 1) == world.Log || c.At(0, 0, -1) == world.Log:
		return 2
	}
	return 1
}

// How long a furrow of the bark runs before it may stop, and how long a
// strip between furrows keeps its brown, in small cubes.
const (
	treesFurrow = 29
	treesStrip  = 21
)

// treesSoil reports whether a block is ground a tree stands on.
func treesSoil(b world.BlockID) bool { return b == world.Grass || b == world.Dirt }

// treesLog draws a log that lies along an axis: its long edges taken off,
// so that it reads as round; two furrows a side, that start and stop;
// strips of two browns between them; moss on the north side of a standing
// one; and rings on an end that can be seen. mossy draws moss and bark on
// top in place of rings: the back of a root.
func treesLog(c *detail.Context, out *detail.Block, kind, axis int, mossy bool) {
	k := &treesOf[kind]
	bark, light := k.bark, k.light
	switch axis {
	case 0:
		bark, light = k.barkEast, k.lightEast
	case 2:
		bark, light = k.barkSouth, k.lightSouth
	}
	out.Grid.Fill(k.deep)
	var seen [6]bool
	for i := range seen {
		seen[i] = open(c, i)
	}
	soil := treesSoil(c.At(0, -1, 0))
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				p := [3]int{x, y, z}
				round, end, side := 0, false, 0
				for i := range detail.Sides {
					s := &detail.Sides[i]
					layer := 0
					if s.Normal[s.Axis] > 0 {
						layer = detail.Cubes - 1
					}
					if !seen[i] || p[s.Axis] != layer {
						continue
					}
					if s.Axis == axis {
						end = true
					} else {
						round++
						side = i
					}
				}
				if round > 1 {
					out.Grid.Set(x, y, z, detail.Empty)
					continue
				}
				if end {
					out.Grid.Set(x, y, z, treesRing(p, axis, bark, at, mossy))
					continue
				}
				if round == 0 {
					continue
				}
				// across counts round the log, and up along it, both in the
				// world's cubes, so a furrow runs on from log to log.
				a := 3 - axis - detail.Sides[side].Axis
				across, up := at[a]+p[a], at[axis]+p[axis]
				in := fmod(across, detail.Cubes)
				if in == 2 || in == 5 {
					run := fdiv(up+int(detail.Hash(across, side, at[detail.Sides[side].Axis], treesSaltFurrow)%treesFurrow), treesFurrow)
					if detail.Hash(across, run, side, treesSaltFilled)%4 != 0 {
						out.Grid.Set(x, y, z, detail.Empty)
						continue
					}
				}
				strip := 0
				if in > 5 {
					strip = 2
				} else if in > 2 {
					strip = 1
				}
				run := fdiv(up+int(detail.Hash(fdiv(across, detail.Cubes), strip, side, treesSaltStripAt)%treesStrip), treesStrip)
				h := detail.Hash(fdiv(across, detail.Cubes)*3+strip, run, side, treesSaltStrip)
				m := bark
				if h%3 == 0 {
					m = light
				}
				if axis == 1 && side == 5 && (h>>4%5 == 0 || soil && y < 3+int(detail.Hash(fdiv(across, 2), 0, c.Z, treesSaltMoss)%4)) {
					m = treesMoss
				}
				out.Grid.Set(x, y, z, m)
			}
		}
	}
}

// treesRing gives the cube of a log's seen end: bark round rings of wood,
// or, for the back of a root, bark with moss on it.
func treesRing(p [3]int, axis int, bark detail.Material, at [3]int, mossy bool) detail.Material {
	if mossy {
		if detail.Hash(fdiv(at[0]+p[0], 4), 0, fdiv(at[2]+p[2], 4), treesSaltMoss)%3 != 0 {
			return treesMoss
		}
		return bark
	}
	d := 0
	for a, v := range p {
		if a != axis {
			d = max(d, 3-v, v-4)
		}
	}
	switch d {
	case 3:
		return bark
	case 1:
		return treesWoodRing
	}
	return treesWood
}

// treesLeaves draws a block of leaves. Each side is cut into leaf plates
// eight cubes wide and four high, and one in twenty is dark, as a gap
// into the crown would be. (A real gap cost four quads a side, more than
// all the rest: the mesher shades its nooks.) Of the crown's edges every
// second one is bitten off, and every corner; and the tone goes by clumps
// larger than a block, light on top and dark below.
func treesLeaves(c *detail.Context, out *detail.Block, kind int) {
	k := &treesOf[kind]
	out.Grid.Fill(k.dark)
	var seen [6]bool
	for i := range seen {
		seen[i] = open(c, i)
	}
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				p := [3]int{x, y, z}
				n, side := 0, 0
				// The top wins an edge, and a wall wins it from the underside.
				for _, i := range [6]int{3, 5, 4, 1, 0, 2} {
					s := &detail.Sides[i]
					layer := 0
					if s.Normal[s.Axis] > 0 {
						layer = detail.Cubes - 1
					}
					if seen[i] && p[s.Axis] == layer {
						n++
						side = i
					}
				}
				switch n {
				case 0:
					continue
				case 3:
					out.Grid.Set(x, y, z, detail.Empty)
					continue
				}
				s := &detail.Sides[side]
				a, b := at[s.RightAxis]+p[s.RightAxis], at[s.UpAxis]+p[s.UpAxis]
				plane := side*4096 + fdiv(at[s.Axis], detail.Cubes) // the layer of blocks this side is of
				row := fdiv(b, 4)
				col := fdiv(a+int(detail.Hash(row, side, 0, treesSaltPlateRow)%4)*2, 8)
				plate := detail.Hash(col, row, plane, treesSaltPlate)
				if n == 2 && treesBitten(p, at, &seen) {
					out.Grid.Set(x, y, z, detail.Empty)
					continue
				}
				if n == 1 && plate%20 == 0 {
					out.Grid.Set(x, y, z, k.dark)
					continue
				}
				out.Grid.Set(x, y, z, treesTone(k, side, a, b, plane, seen[2]))
			}
		}
	}
}

// treesBitten reports whether the cubes along an edge of the crown are
// gone: the whole edge of a block at a time, so the outline has steps and
// each step is few quads. p is a cube on the edge of two seen sides.
func treesBitten(p, at [3]int, seen *[6]bool) bool {
	edge := 0
	for a, v := range p {
		side := -1
		if v == 0 && seen[2*a+1] {
			side = 2*a + 1
		} else if v == detail.Cubes-1 && seen[2*a] {
			side = 2 * a
		}
		edge = edge*7 + side + 1
	}
	return detail.Hash(at[0], at[1], at[2], treesSaltBite+uint32(edge)<<16)%2 == 0
}

// treesTone gives the colour of a clump of leaves, sixteen cubes by eight.
func treesTone(k *treesColours, side, a, b, plane int, top bool) detail.Material {
	row := fdiv(b, 8)
	h := detail.Hash(fdiv(a+fmod(row, 2)*8, 16), row, plane, treesSaltClump) >> 4
	switch {
	case side == 3:
		return k.shade // no light spots over a keeper's head
	case side == 2 && h%3 != 0:
		return k.sun
	case side == 2:
		return k.leaf
	case h%4 == 0:
		return k.shade
	case h%4 == 1 && top:
		return k.sun
	}
	return k.leaf
}
