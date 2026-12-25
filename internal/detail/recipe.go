package detail

import (
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Reach is how far from its own block a recipe may read the world, in
// blocks. Dress may read the 26 blocks round its own. Claims may read
// only the six that touch its sides: the chunk mesher asks Claims to
// split a chunk's faces, and an edit meshes again only the chunks of the
// changed block and of those six (build.ChunksOf).
const Reach = 1

// EditReach is how far from a changed block a cell's detail may change,
// in blocks on each axis, diagonals too: a cell reads one block round
// itself (the rim), and the recipe of a rim block reads Reach further.
// CellsNear lists the cells to forget.
const EditReach = Reach + 1

// Context is the block a recipe is asked about. A recipe reads the world
// only through it, and only Reach blocks away, and keeps nothing between
// calls: the same Context always gives the same answer, on every machine
// and on any goroutine.
type Context struct {
	w *world.World
	// from is what X, Y and Z are more than the block's place in w: not 0
	// only in a copy of a part of a world (NewSetCopy).
	from [3]int
	// X, Y and Z are the block's place in the world, or in the world it was
	// copied from.
	X, Y, Z int
	// Block is the block there: opaque, whole, not water's neighbour, and
	// with at least one side that can be seen (Set.For).
	Block world.BlockID
	// claiming is set while Claims runs: it may read fewer blocks.
	claiming bool
}

// NewContext makes the Context of the block at (x, y, z), for a test of a
// recipe.
func NewContext(w *world.World, x, y, z int) *Context {
	return &Context{w: w, X: x, Y: y, Z: z, Block: w.At(x, y, z)}
}

// At gives the block (dx, dy, dz) from this one, each -Reach to Reach.
// In Claims only the block itself and the six that touch its sides may
// be read (Reach).
func (c *Context) At(dx, dy, dz int) world.BlockID {
	if dx < -Reach || dx > Reach || dy < -Reach || dy > Reach || dz < -Reach || dz > Reach {
		panic("detail: a recipe read the world further than Reach from its block")
	}
	if c.claiming && dx*dx+dy*dy+dz*dz > 1 {
		panic("detail: Claims read a block that does not touch a side of its own (only Dress may)")
	}
	return c.w.At(c.near(dx, dy, dz))
}

// near gives the place in w of the block (dx, dy, dz) from this one.
func (c *Context) near(dx, dy, dz int) (x, y, z int) {
	return c.X - c.from[0] + dx, c.Y - c.from[1] + dy, c.Z - c.from[2] + dz
}

// Open reports whether the block (dx, dy, dz) from this one hides nothing:
// air, water, a torch, or a block that has lost pieces. A side that is
// Open can be seen, and a piece may stand in an Open block of air.
func (c *Context) Open(dx, dy, dz int) bool {
	c.At(dx, dy, dz) // the Reach check
	x, y, z := c.near(dx, dy, dz)
	return !covers(c.w, x, y, z)
}

// Same reports whether the block (dx, dy, dz) from this one is of the
// same type, and whole.
func (c *Context) Same(dx, dy, dz int) bool {
	return c.At(dx, dy, dz) == c.Block && c.w.PartAt(c.near(dx, dy, dz)) == nil
}

// Hash mixes the block's place and a salt into 32 bits, the same every
// time. x and z are measured from the land's old origin (world.LandShift),
// so the look of a place does not move if the world's box changes.
func (c *Context) Hash(salt uint32) uint32 {
	return Hash(c.X, c.Y, c.Z, salt)
}

// Hash is Context.Hash for any place in the world.
func Hash(x, y, z int, salt uint32) uint32 {
	h := uint32(x-world.LandShift)*0x9E3779B1 ^ uint32(y)*0xC2B2AE3D ^ uint32(z-world.LandShift)*0x85EBCA77 ^ salt*0x27D4EB2F
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}

// Block is what a recipe makes of one block: its small cubes, and the
// pieces placed on it.
type Block struct {
	Grid   Grid
	at     [3]int
	places []Placement
}

// Place puts a piece on the block. (vx, vy, vz) is where the piece's
// anchor voxel goes, in voxels from the block's lowest corner: 0 to
// Voxels-1 is inside the block, and it may be outside. turn is quarter
// turns clockwise seen from above, and mirror flips the piece west to
// east before it is turned (Placement).
//
// A piece may stand only in blocks that are Open when the recipe runs,
// and a recipe that is not a Place may reach only Reach blocks out.
func (b *Block) Place(piece string, vx, vy, vz, turn int, mirror bool) {
	b.places = append(b.places, Placement{
		Piece:  piece,
		At:     [3]int32{int32(b.at[0]*Voxels + vx), int32(b.at[1]*Voxels + vy), int32(b.at[2]*Voxels + vz)},
		Turn:   uint8(turn & 3),
		Mirror: mirror,
	})
}

// Places gives the pieces placed on the block so far.
func (b *Block) Places() []Placement { return b.places }

// NewBlock makes an empty Block at a place in the world, for a test of a
// recipe.
func NewBlock(x, y, z int) *Block { return &Block{at: [3]int{x, y, z}} }

// Recipe dresses blocks: it says what small cubes and pieces a block is
// drawn as. One recipe is one file in internal/detail/dress, which
// registers it (RegisterBlock, RegisterPlace).
//
// Rules every recipe keeps (docs/detail.md, "Rules for a recipe"):
//
//   - It is a pure function of the Context. No state, no clock, no random
//     number but Context.Hash.
//   - The cubes stay within one cube (1/8 block) of the block's solid
//     shape: Dress may take cubes from the outermost layer of a side that
//     is Open, and from nowhere else, so what a keeper sees is what they
//     bump into.
//   - A piece that is not Passable stays within that one cube too.
type Recipe interface {
	// Name is the recipe's own name: a-z, 0-9 and _. It is the name of
	// its file.
	Name() string
	// Claims reports whether the recipe dresses this block. It is asked
	// for every face the chunk mesher draws, so it must be cheap: no
	// more than a few reads, and only of the block and the six blocks
	// that touch its sides (Context.At panics on any other). A place's recipe claims a block only if the
	// block is still the type its plan laid there, so an edited block
	// falls to its type's recipe, or to today's drawing.
	Claims(c *Context) bool
	// Dress fills out for a block it Claims: at least one cube.
	Dress(c *Context, out *Block)
}

// PlainWhenCoarse is a Recipe whose blocks are drawn as the plain block
// at Coarse (12 cm), and in detail only at Fine and Full. A recipe says so
// when its 12 cm look shows less than the block's own tile does: stone
// whose courses are one small cube wide is one flat grey at 12 cm, and
// the tile has its courses. Its blocks then cost no quads past Fine's
// reach, and a wall does not lose its pattern where 6 cm ends.
//
// The chunk mesher keeps the plain faces of such blocks apart
// (mesh.ChunkMesh.Near), and the client draws them while the cell is
// drawn Coarse or plain. The answer must be the same for every block the
// recipe claims, always.
type PlainWhenCoarse interface {
	PlainWhenCoarse() bool
}

func plainWhenCoarse(r Recipe) bool {
	p, ok := r.(PlainWhenCoarse)
	return ok && p.PlainWhenCoarse()
}

// Site is where the Keep stands in a world: its plan, and the world's
// block of the plan's position (0, 0, 0) (worldgen.Land.KeepOrigin). A
// plan position (x, y, z) is the world's (X+x, Y+y, Z+z).
type Site struct {
	Plan    *keep.Plan
	X, Y, Z int
	// Layout is the number of the hexgrid.Layout the plots lie in. It is a plain
	// number, since the tools use this package and may not know the land.
	Layout uint8
}

// Place is the recipe of one place of the world: a house, a road, a tree.
// It is asked only about blocks in its box, before any block type's
// recipe.
type Place interface {
	Recipe
	// Bounds is the box of the blocks it may dress, in world blocks; hi
	// is not included.
	Bounds() (lo, hi [3]int)
}

// Plainer is a Place that keeps some blocks of its box as they are drawn
// today: for those, Plain gives true, and neither the place nor any block
// type's recipe dresses them. A fight's floor is one: no tuft or pebble of
// a ground recipe may lie over an enemy's warning.
//
// Plain is asked before the place's own Claims, for every face the chunk
// mesher draws in the box, so it keeps Claims' rules: cheap, pure, and it
// reads only the block and the six that touch its sides.
type Plainer interface {
	Place
	Plain(c *Context) bool
}

// covers is world.World.Covers, with everything outside the world's box
// but the sky counted as covering: the world's bottom and outer walls
// are never seen (mesh.faceVisible).
func covers(w *world.World, x, y, z int) bool {
	if !world.InWorld(x, y, z) {
		return y < world.WorldSizeY
	}
	return w.Covers(x, y, z)
}
