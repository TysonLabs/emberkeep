package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// keep_exterior is the outside of the Keep: walls, towers, roofs, gates,
// the guardians, the Spire and the arches under its bridges
// (docs/detail-keep-exterior.md).
//
// It dresses the trim, not the field. Plain stone, slate and tile keep
// their types' recipes; this place claims the pale bands round the
// towers, the frames of the slits, the battlements, the gates and the
// figures, and paints them over the stone's own dressing, so joints run on
// with no seam.
//
// How it knows what a block is for: it works the plan's shapes out once
// (keepExtLayout, keep_exterior_plan.go), as keep.Plan lays them, and
// keeps for every column of the outside a short list of what stands in
// it. A block is claimed only where that list and the block's own type
// agree, so a block that was changed falls to its type's recipe, or to
// today's drawing. TestTheKeepsOutsideKnowsItsBlocks holds the shapes to
// the stamped world.
//
// All heights and places here are the plan's: blocks from the Keep's
// middle at the Crag's top, and cubes and voxels counted from there. The
// Keep is even either side of x = 0 (x and -1-x), and so is this.
type keepExtTile struct {
	k *keepExt
	// tx, tz is the plan's column of the tile's lowest corner; a tile is
	// one column of the world's chunks.
	tx, tz int
	lo, hi [3]int
	// first[i] to first[i+1] are the entries of column i, the last laid
	// first.
	first   [keepExtSide*keepExtSide + 1]int32
	entries []keepExtEntry
	// things are the pieces that stand on a block, by its place; hung
	// has a bit for each column that has any.
	things map[[3]int16][]keepExtThing
	hung   [keepExtSide * keepExtSide / 64]uint64
}

// keepExt is the outside of one Keep.
type keepExt struct {
	plan       *keep.Plan
	ox, oy, oz int
	towers     []keep.Tower
	walls      []keepExtWall
	statues    []keep.Statue
	hall       keep.Hall
	panels     []keepExtPanel
}

const keepExtSide = world.ChunkSize

func init() { detail.RegisterPlace("keep_exterior", keepExtMake) }

func (t *keepExtTile) Name() string { return "keep_exterior" }

func (t *keepExtTile) Bounds() (lo, hi [3]int) { return t.lo, t.hi }

// keepExtKind is what a stretch of a column is a part of.
type keepExtKind uint8

const (
	keepExtMask      keepExtKind = iota // somebody else's, or never seen
	keepExtTower                        // a round tower's outermost ring
	keepExtTurret                       // a turret on a tower
	keepExtCone                         // a cone roof and its finial
	keepExtMerlons                      // the battlements of a flat tower
	keepExtCrown                        // the iron round the Heartfire
	keepExtWallKind                     // a wall's columns
	keepExtButtress                     //
	keepExtHallFace                     // the Great Hall's walls
	keepExtHallRoof                     //
	keepExtFigure                       // a statue
	keepExtPedestal                     //
	keepExtRing                         // the edge of an arch under a bridge
	keepExtParapet                      // a stair's parapet
	keepExtPanelKind                    // a relief on a wall: a hand, the height chart
)

// Flags of an entry.
const (
	keepExtFace   uint16 = 1 << iota // the wall's outermost column
	keepExtMerlon                    // a merlon stands on it
	keepExtWalk                      // the middle of the wall-walk
	keepExtSlit                      // a slit is cut through it
	keepExtGate                      // a gate is cut through it
	keepExtOuter                     // on the side away from the Keep's middle
	keepExtFinial                    // the finial stands on it
	keepExtWay                       // a slit's way, whether it is cut or not
	keepExtWindow                    // a window of the Hall
	keepExtDoor                      // a tower's door
)

// keepExtEntry is what stands in a column from y0 up to y1.
type keepExtEntry struct {
	y0, y1 int16
	kind   keepExtKind
	// hole and gate have a bit for each of walls' sides whose next column
	// is a slit's (or a window's), and a gate's or a door's.
	hole, gate uint8
	flags      uint16
	// i is which tower, wall, statue or panel; a and b are the part's own
	// numbers.
	i    int16
	a, b int16
}

// keepExtThing is a piece and the block it stands on. at is the voxel its
// anchor goes to, counted from the plan's middle.
type keepExtThing struct {
	piece  string
	at     [3]int32
	turn   uint8
	mirror bool
	block  world.BlockID
}

// The materials of the outside.
var (
	keepExtTrim      = keepExtDefine("trim", 176, 168, 152, 14)
	keepExtTrimWorn  = keepExtDefine("trim_worn", 156, 149, 136, 16)
	keepExtJoint     = keepExtDefine("joint", 92, 88, 82, 8) // after the stones: at 12 cm a stone wins a tie with it
	keepExtShade     = keepExtDefine("shade", 62, 62, 68, 10)
	keepExtSlot      = keepExtDefine("slot", 32, 31, 36, 4)
	keepExtWalkway   = keepExtDefine("walk", 118, 114, 107, 14)
	keepExtMoss      = keepExtDefine("moss", 78, 107, 52, 24)
	keepExtMossLight = keepExtDefine("moss_light", 110, 138, 70, 24)
	keepExtIvyA      = keepExtDefine("ivy_a", 47, 107, 44, 26)
	keepExtIvyB      = keepExtDefine("ivy_b", 61, 132, 54, 26)
	keepExtIvyC      = keepExtDefine("ivy_c", 88, 160, 67, 26)
	keepExtLichen    = keepExtDefine("lichen", 184, 152, 80, 20)
	keepExtPale      = keepExtDefine("pale", 176, 173, 164, 12)
	keepExtPaleLit   = keepExtDefine("pale_lit", 214, 209, 198, 10)
	keepExtPaleShade = keepExtDefine("pale_shade", 148, 144, 137, 12)
	keepExtPaleDeep  = keepExtDefine("pale_deep", 96, 93, 90, 10)
	keepExtBlush     = keepExtDefine("blush", 206, 170, 150, 10)
	keepExtGold      = keepExtDefine("gold", 214, 164, 65, 16)
	keepExtCopper    = keepExtDefine("verdigris", 86, 142, 126, 20)
	keepExtCopperDim = keepExtDefine("verdigris_dark", 60, 106, 96, 14)
	keepExtEmber     = detail.Define(detail.MaterialDef{Name: "keepext.ember", RGB: [3]uint8{255, 146, 48}, Glow: true})
	keepExtBar       = keepExtDefine("bar", 98, 101, 112, 12)
	keepExtChalk     = keepExtDefine("chalk", 236, 232, 220, 6)
	keepExtRed       = keepExtDefine("red", 178, 52, 44, 18)
	keepExtEye       = keepExtDefine("eye", 240, 238, 230, 4) // the first giant's (friend)
	keepExtIris      = keepExtDefine("iris", 92, 116, 140, 8)
	keepExtLips      = keepExtDefine("lips", 170, 112, 96, 8)
)

func keepExtDefine(name string, r, g, b uint8, grain int) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "keepext." + name, RGB: [3]uint8{r, g, b}, Grain: detail.Speckle(grain)})
}

// The salts of the hashes, one for each kind of choice.
const (
	keepExtSaltWorn uint32 = 0x6b650001 + iota
	keepExtSaltIvy
	keepExtSaltSpray
	keepExtSaltFold
	keepExtSaltMoss
	keepExtSaltLichen
	keepExtSaltBox
)

// keepExtMx numbers x so that it and its mirror -1-x get the same number:
// a column, or a cube.
func keepExtMx(x int) int {
	if x < 0 {
		return -1 - x
	}
	return x
}

// entry gives what stands at height y in column i, or nil.
func (t *keepExtTile) entry(i, y int) *keepExtEntry {
	for n := t.first[i]; n < t.first[i+1]; n++ {
		if e := &t.entries[n]; y >= int(e.y0) && y < int(e.y1) {
			return e
		}
	}
	return nil
}

// at gives a block's place in the plan, and its column in the tile.
func (t *keepExtTile) at(c *detail.Context) (x, y, z, i int) {
	x, y, z = c.X-t.k.ox, c.Y-t.k.oy, c.Z-t.k.oz
	return x, y, z, (z-t.tz)*keepExtSide + x - t.tx
}

// hangs gives the pieces that stand on a block, if it is still the block
// they were hung on. A face of the Keep's stone may be dark at its foot,
// or have ivy on it: any of the three holds what was hung on stone.
func (t *keepExtTile) hangs(x, y, z, i int, b world.BlockID) []keepExtThing {
	if t.hung[i>>6]>>(i&63)&1 == 0 {
		return nil
	}
	h := t.things[[3]int16{int16(x), int16(y), int16(z)}]
	if len(h) == 0 {
		return nil
	}
	if on := h[0].block; b == on || on == world.KeepStone && (b == world.KeepStoneDark || b == world.Ivy) {
		return h
	}
	return nil
}

// keepExtNear is the half of a tile that is the plain block at 12 cm: what
// is one cube wide, or many small things side by side, which its tile
// shows better from afar and for nothing. The bands, the copings, the
// figures and the Spire's lights are the other half, keepExtTile, which is
// drawn as far as detail goes.
type keepExtNear struct{ *keepExtTile }

func (t keepExtNear) PlainWhenCoarse() bool { return true }

func (t keepExtNear) Claims(c *detail.Context) bool { return t.what(c) == keepExtIsNear }

func (t *keepExtTile) Claims(c *detail.Context) bool { return t.what(c) == keepExtIsFar }

// What a tile says of a block.
const (
	keepExtIsNot = iota
	keepExtIsNear
	keepExtIsFar
)

func (t *keepExtTile) what(c *detail.Context) int {
	switch c.Block {
	case world.KeepStone, world.KeepStoneDark, world.KeepStonePale, world.Ivy, world.Iron, world.Slate, world.RoofTile:
	default:
		return keepExtIsNot
	}
	x, y, z, i := t.at(c)
	if e := t.entry(i, y); e != nil {
		if r := t.k.role(e, x, y, z, c); keepExtFar[r] {
			return keepExtIsFar
		} else if r != keepExtPlain {
			return keepExtIsNear
		}
	}
	if t.hangs(x, y, z, i, c.Block) != nil {
		return keepExtIsNear
	}
	return keepExtIsNot
}

func (t *keepExtTile) Dress(c *detail.Context, out *detail.Block) {
	x, y, z, i := t.at(c)
	g := &out.Grid
	// First the block as its own type's recipe lays it.
	switch c.Block {
	case world.KeepStone, world.KeepStoneDark, world.KeepStonePale:
		stoneDress(c, g)
	case world.Slate, world.RoofTile:
		rooftileDress(c, g)
	default:
		g.Fill(detail.BaseOf(c.Block))
	}
	if e := t.entry(i, y); e != nil {
		if r := t.k.role(e, x, y, z, c); r != keepExtPlain {
			b := keepExtBlock{k: t.k, c: c, out: out, e: e, x: x, y: y, z: z}
			b.dress(r)
		}
	}
	for _, h := range t.hangs(x, y, z, i, c.Block) {
		out.Place(h.piece, int(h.at[0])-x*detail.Voxels, int(h.at[1])-y*detail.Voxels, int(h.at[2])-z*detail.Voxels, int(h.turn), h.mirror)
	}
}

// keepExtBlock is one block while it is dressed.
type keepExtBlock struct {
	k       *keepExt
	c       *detail.Context
	out     *detail.Block
	e       *keepExtEntry
	x, y, z int
}

// keepExtCube is one small cube of an open side of a block, for a painter.
type keepExtCube struct {
	side int
	// p is the cube's place in the plan, in cubes; in is its place in the
	// block.
	p, in [3]int
	// a is the cube's place along its side, mirrored about the Keep's
	// middle on a side that faces north or south.
	a int
}

// keepExtCut, added to a material, cuts the cube out: what shows behind it
// is the material.
const keepExtCut = 1 << 15

// paint asks f for the material of every cube on the open sides of a
// block. Empty leaves the cube as the stone has it. A painted cube is
// painted two deep, so that a line two cubes wide is still there at 12 cm;
// with keepExtCut the outer of the two is taken away.
func (b *keepExtBlock) paint(f func(q *keepExtCube) detail.Material) {
	type stroke struct {
		x, y, z int8
		m       detail.Material
	}
	var outer, cut [6 * detail.Cubes * detail.Cubes]stroke
	n, gone := 0, 0
	g := &b.out.Grid
	for side := range detail.Sides {
		if !open(b.c, side) {
			continue
		}
		q := keepExtCube{side: side}
		ax := detail.Sides[side].Axis
		for v := 0; v < detail.Cubes; v++ {
			for u := 0; u < detail.Cubes; u++ {
				x, y, z := face(side, u, v, 0)
				q.in = [3]int{x, y, z}
				q.p = [3]int{b.x*detail.Cubes + x, b.y*detail.Cubes + y, b.z*detail.Cubes + z}
				if ax == 0 {
					q.a = q.p[2]
				} else {
					q.a = keepExtMx(q.p[0])
				}
				m := f(&q)
				if m == detail.Empty {
					continue
				}
				s := stroke{int8(x), int8(y), int8(z), m &^ keepExtCut}
				if m&keepExtCut != 0 {
					cut[gone] = s
					gone++
				} else {
					outer[n] = s
					n++
				}
				x, y, z = face(side, u, v, 1)
				g.Set(x, y, z, s.m)
			}
		}
	}
	for _, s := range outer[:n] {
		g.Set(int(s.x), int(s.y), int(s.z), s.m)
	}
	for _, s := range cut[:gone] {
		g.Set(int(s.x), int(s.y), int(s.z), detail.Empty)
	}
}

// keepExtStone gives one of the pale stones of a course: long cubes long,
// one in six worn, a joint between two. a is along the course and y the
// course's number.
func keepExtStone(a, y, long int) detail.Material {
	if fmod(a, long) == 0 {
		return keepExtJoint
	}
	if detail.Hash(fdiv(a, long), y, 0, keepExtSaltWorn)%6 == 0 {
		return keepExtTrimWorn
	}
	return keepExtTrim
}

// upright reports whether a side is one of a wall's.
func (q *keepExtCube) upright() bool { return detail.Sides[q.side].Axis != 1 }

// fromHole gives how many cubes a cube is from the nearest of the sides
// in holes (a bit for each of walls), 0 at the edge; 8 for none.
func (q *keepExtCube) fromHole(holes uint8) int {
	d := detail.Cubes
	for i, s := range walls {
		if holes>>i&1 == 0 {
			continue
		}
		ax := detail.Sides[s].Axis
		n := q.in[ax]
		if detail.Sides[s].Normal[ax] > 0 {
			n = detail.Cubes - 1 - n
		}
		d = min(d, n)
	}
	return d
}
