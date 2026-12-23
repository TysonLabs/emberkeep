package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// builds dresses the two stones players build with: Brick, which is cut
// stone, and Stone, which is fieldstone when it is laid and a cliff when
// it is not. (Planks and the lit window have recipes of their own.)
//
// A keeper of six stacks grey blocks and leaves a hole in them. What they
// then see is a finished wall: corner stones up its edges, a pale coping
// on top, a sill under the hole and a row of upright stones over it.
// Nothing of that is stored, and nobody has to know the words. The rules
// that keep it their own wall are in docs/detail.md, "What players build
// with": the colour is the block's, the outline stays square, a block
// beside another may finish an edge and never moves a pattern, and
// nothing is put on a build that its keeper did not place, but the iron
// arm that holds a torch hung in the air.
//
// Both are plain at Coarse: their joints are one small cube wide.
type builds struct{}

func init() { detail.RegisterBlock(builds{}, world.Brick, world.Stone) }

func (builds) Name() string                { return "builds" }
func (builds) Claims(*detail.Context) bool { return true }

// PlainWhenCoarse: the tiles have the courses and cracks that 12 cm cubes
// cannot show.
func (builds) PlainWhenCoarse() bool { return true }

func (builds) Dress(c *detail.Context, out *detail.Block) {
	if c.Block == world.Brick {
		buildsBrick(c, &out.Grid)
	} else {
		buildsStone(c, &out.Grid)
	}
	buildsArms(c, out)
}

func buildsDefine(name string, r, g, b uint8, grain int) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "builds." + name, RGB: [3]uint8{r, g, b}, Grain: detail.Speckle(grain)})
}

// The colours. A wall's mean stays the mean of its block's tile (brick
// 124, 121, 124; stone 118, 118, 123), so it does not change colour where
// detail ends, or when a keeper chips a block.
var (
	buildsCut       = buildsDefine("brick", 118, 115, 119, 14)
	buildsCutLight  = buildsDefine("brick_light", 131, 128, 131, 14)
	buildsCutDark   = buildsDefine("brick_dark", 105, 102, 108, 14)
	buildsCutCorner = buildsDefine("brick_corner", 138, 132, 123, 14)
	buildsCutCap    = buildsDefine("brick_cap", 160, 153, 144, 12)
	buildsCutJoint  = buildsDefine("brick_joint", 141, 138, 135, 8)

	buildsRock      = buildsDefine("stone", 124, 124, 129, 18)
	buildsRockLight = buildsDefine("stone_light", 137, 137, 140, 16)
	buildsRockDark  = buildsDefine("stone_dark", 111, 111, 118, 18)
	buildsRockCrack = buildsDefine("stone_crack", 94, 94, 100, 10)
)

// The salts of the choices, one each.
const (
	buildsSaltCut = 0x62750001 + iota
	buildsSaltSlab
	buildsSaltRock
	buildsSaltEmber
	buildsSaltAsh
	buildsSaltPave
	buildsSaltMoss
	buildsSaltMossy
	buildsSaltHome
)

// buildsFree reports whether nothing stands at (dx, dy, dz). It is not
// Open: a block that was chipped or carved can be seen past, but the wall
// goes on there. So chipping one block does not grow corner stones and a
// coping on the blocks round it.
func buildsFree(c *detail.Context, dx, dy, dz int) bool {
	return c.Open(dx, dy, dz) && !c.At(dx, dy, dz).Opaque()
}

// buildsEnds gives the blocks before and after this one along a wall that
// faces side.
func buildsEnds(side int) (low, high [3]int) {
	low[along(side)], high[along(side)] = -1, 1
	return low, high
}

// buildsBrick fills g with cut stone. The stones are 8 small cubes long
// and 3 high with a flush joint of one, each course half a stone from the
// last, on the world's grid. East and west sides start half a stone after
// north and south sides, so at a corner the long side of a stone is on
// one face and its short side on the other, and the next course swaps
// them. The block stays full.
func buildsBrick(c *detail.Context, g *detail.Grid) {
	g.Fill(buildsCut)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	roof := buildsFree(c, 0, 1, 0)
	// The top and the underside first: where a wall's side meets them,
	// the side has the last word.
	for _, dy := range [2]int{1, -1} {
		if !c.Open(0, dy, 0) {
			continue
		}
		y := 0
		if dy > 0 {
			y = detail.Cubes - 1
		}
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				g.Set(x, y, z, buildsSlab(at[0]+x, c.Y*2+dy, at[2]+z))
			}
		}
	}
	for _, side := range walls {
		n := &detail.Sides[side].Normal
		if !open(c, side) {
			continue
		}
		edge := buildsFree(c, n[0], 0, n[2])
		if roof && edge {
			// The coping: the top two rows of the wall, and two small
			// cubes in from its edge.
			for a := 0; a < detail.Cubes; a++ {
				for in := 0; in < 2; in++ {
					x, _, z := face(side, a, 0, in)
					g.Set(x, detail.Cubes-1, z, buildsCutCap)
				}
			}
		}
		ax := along(side)
		lowAt, highAt := buildsEnds(side)
		low := edge && buildsFree(c, lowAt[0], 0, lowAt[2])
		high := edge && buildsFree(c, highAt[0], 0, highAt[2])
		lintel := buildsFree(c, 0, -1, 0) && c.Same(lowAt[0], 0, lowAt[2]) && c.Same(highAt[0], 0, highAt[2])
		half := 0
		if ax == 2 {
			half = detail.Cubes / 2
		}
		for b := 0; b < detail.Cubes; b++ {
			course, row := fdiv(at[1]+b, 4), fmod(at[1]+b, 4)
			off := (half + fmod(course, 2)*4) % detail.Cubes
			joint := detail.Cubes - 1 - off // 7 or 3
			for a := 0; a < detail.Cubes; a++ {
				// A pale corner stone ends at a grey joint, and the grey stones
				// at a pale one, so each stands out.
				corner := low && a <= joint || high && (a >= joint || joint == detail.Cubes-1)
				var m detail.Material
				switch {
				case roof && edge && b >= detail.Cubes-2:
					m = buildsCutCap
				case lintel && b < 4:
					// Stones on end over an opening, 3 wide.
					m = buildsCutCorner
					if a%4 == 3 {
						m = buildsCutDark
					}
				case row == 3:
					m = buildsCutJoint
				case corner && a == joint && !(high && joint == detail.Cubes-1):
					m = buildsCut
				case corner:
					m = buildsCutCorner
				case a == joint:
					m = buildsCutJoint
				default:
					stone := fdiv(at[ax]+a+off, detail.Cubes)
					m = buildsTone(detail.Hash(fdiv(stone, 2), fdiv(course, 2), at[2-ax]+side, buildsSaltCut), buildsCut, buildsCutLight, buildsCutDark)
				}
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, m)
			}
		}
	}
}

// buildsTone picks a stone's shade: five in eight plain, two light, one
// dark.
func buildsTone(h uint32, plain, light, dark detail.Material) detail.Material {
	switch h % 8 {
	case 0, 1:
		return light
	case 2:
		return dark
	}
	return plain
}

// buildsSlab gives the small cube at (wx, wz) of a floor or a ceiling of
// brick: slabs one block square with a joint of one, each row half a slab
// from the last. A slab is a block, so a floor helps a child count.
func buildsSlab(wx, plane, wz int) detail.Material {
	row := fdiv(wz, detail.Cubes)
	h := wx + fmod(row, 2)*detail.Cubes/2
	if fmod(wz, detail.Cubes) == detail.Cubes-1 || fmod(h, detail.Cubes) == detail.Cubes-1 {
		return buildsCutJoint
	}
	return buildsTone(detail.Hash(fdiv(h, 2*detail.Cubes), plane, fdiv(row, 2), buildsSaltSlab), buildsCut, buildsCutLight, buildsCutDark)
}

// buildsLayouts cut a patch of fieldstone, 16 small cubes long and 8
// high, in three stones each: from (a0, b0) to (a1, b1), not included.
var buildsLayouts = [4][3][4]int{
	{{0, 0, 10, 8}, {10, 0, 16, 5}, {10, 5, 16, 8}},
	{{0, 0, 6, 4}, {0, 4, 6, 8}, {6, 0, 16, 8}},
	{{0, 0, 16, 3}, {0, 3, 7, 8}, {7, 3, 16, 8}},
	{{0, 0, 9, 5}, {9, 0, 16, 5}, {0, 5, 16, 8}},
}

// buildsRubble gives the small cube at (a, b) of a side of fieldstone, in
// the world's small cubes: its material, and whether it is an open joint.
func buildsRubble(a, b, plane, side int) (m detail.Material, gap bool) {
	const long, high = 16, 8
	row := fdiv(b, high)
	a += fmod(row, 2) * long / 2
	h := detail.Hash(fdiv(a, long), row, plane*8+side, buildsSaltRock)
	i, j := fmod(a, long), fmod(b, high)
	for k, r := range buildsLayouts[h%4] {
		if i < r[0] || i >= r[2] || j < r[1] || j >= r[3] {
			continue
		}
		if j == r[3]-1 {
			return buildsRockCrack, h>>(20+3*k)%6 == 0
		}
		if i == r[2]-1 {
			return buildsRockCrack, false
		}
		return buildsTone(h>>(4+4*k), buildsRock, buildsRockLight, buildsRockDark), false
	}
	return buildsRock, false // not reached: a layout fills its patch
}

// buildsStone fills g with fieldstone: three stones a metre, dark joints,
// and one level joint in six open by a small cube, so a stone throws a
// shadow under it here and there; but never on a top or an underside, so floors stay flat under foot. One rule serves a cottage
// wall and a cliff, which a recipe cannot tell apart; so it has no coping,
// corner stones or lintel, which would make a hill look like stairs.
func buildsStone(c *detail.Context, g *detail.Grid) {
	g.Fill(buildsRock)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	const last = detail.Cubes - 1
	for side := range detail.Sides {
		if !open(c, side) {
			continue
		}
		s := &detail.Sides[side]
		flat := s.Axis == 1
		// The edges two sides share are the stone's own colour, so both
		// agree on them.
		var shared [2][2]bool // along a and b, at the low and the high end
		up, right := 1, along(side)
		if flat {
			up, right = 2, 0
		}
		for k, axis := range [2]int{right, up} {
			var d [3]int
			d[axis] = 1
			shared[k] = [2]bool{c.Open(-d[0], -d[1], -d[2]), c.Open(d[0], d[1], d[2])}
		}
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				ea := a == 0 && shared[0][0] || a == last && shared[0][1]
				eb := b == 0 && shared[1][0] || b == last && shared[1][1]
				x, y, z := face(side, a, b, 0)
				if ea && eb {
					g.Set(x, y, z, detail.Empty) // a worn corner: three open sides meet
					continue
				}
				if ea || eb {
					continue
				}
				m, gap := buildsRubble(at[right]+a, at[up]+b, at[s.Axis]/detail.Cubes, side)
				if gap && !flat {
					g.Set(x, y, z, detail.Empty)
					x, y, z = face(side, a, b, 1)
				}
				g.Set(x, y, z, m)
			}
		}
	}
}

// buildsHolds reports whether a wall of this type holds an arm. A recipe
// that calls buildsArms adds its types here.
func buildsHolds(b world.BlockID) bool { return b == world.Brick || b == world.Stone }

// buildsArmAt is where an arm's anchor goes for each side a wall can face,
// in voxels of the block, and its quarter turns. A piece with an even side
// turns about a voxel and not about its middle, so each way has its own
// place: with these the ring closes round the torch's stick in all four,
// and the half-fine arm stays on the 6 cm grid.
var buildsArmAt = [4]struct{ dx, dz, vx, vz int }{{0, 1, 8, 16}, {-1, 0, -1, 8}, {0, -1, 7, -1}, {1, 0, 16, 7}}

// buildsArms puts an iron arm on a wall for each torch hung in the air
// beside it, and for each lantern with nothing over or under it, so what a
// child hangs is held by something. One that stands on a floor or a shelf
// needs none. Where two walls could hold it, the one that faces east or
// west does; between two such walls, both do.
func buildsArms(c *detail.Context, out *detail.Block) {
	for turn, a := range buildsArmAt {
		b := c.At(a.dx, 0, a.dz)
		if b != world.Torch && b != world.Lantern || !buildsFree(c, a.dx, -1, a.dz) {
			continue
		}
		if b == world.Lantern && !buildsFree(c, a.dx, 1, a.dz) {
			continue
		}
		if a.dx == 0 && (buildsHolder(c, -1, a.dz) || buildsHolder(c, 1, a.dz)) {
			continue
		}
		piece := "builds_torch_arm"
		if b == world.Lantern {
			piece = "builds_lantern_arm"
		}
		out.Place(piece, a.vx, 4, a.vz, turn, false)
	}
}

// buildsHolder reports whether the block there is a whole one that holds
// an arm: a chipped one is not dressed, so it has none to give.
func buildsHolder(c *detail.Context, dx, dz int) bool {
	return buildsHolds(c.At(dx, 0, dz)) && !c.Open(dx, 0, dz)
}
