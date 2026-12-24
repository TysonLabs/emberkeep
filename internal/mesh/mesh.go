// Package mesh turns chunks into triangles. It draws only the faces that can
// be seen, and it does not depend on a graphics library.
package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/world"
)

// waterAlpha is how see-through water is: 0 is invisible, 255 is solid.
const waterAlpha = 190

// BannerAlpha is the alpha of a banner's faces (world.Banner and
// world.BannerBlue, the Keep's cloth, #369 K11): one short of whole, which
// the block shader reads as cloth that moves in the wind, and draws whole.
// A banner's faces are never joined, so each block's corners move on
// their own.
const BannerAlpha = 254

// cloth is a banner's cloth, red or blue.
func cloth(b world.BlockID) bool { return b == world.Banner || b == world.BannerBlue }

// opaqueAlpha is the alpha of the faces of the opaque block b at x, y, z:
// BannerAlpha for cloth that hangs free, whose column of cloth ends over
// something that is not opaque, and whole otherwise. Cloth laid on stone,
// as the Great Hall's aisle, does not blow in the wind.
func opaqueAlpha(w *world.World, b world.BlockID, x, y, z int) uint8 {
	if !cloth(b) {
		return 255
	}
	for y--; y >= 0; y-- {
		under := w.At(x, y, z)
		if cloth(under) {
			continue
		}
		if under.Opaque() {
			return 255
		}
		break
	}
	return BannerAlpha
}

// Mesh is a list of triangles, three vertices each, wound counter-clockwise
// when seen from outside the block. Positions are in blocks, relative to the
// chunk's origin.
type Mesh struct {
	Positions []float32 // 3 per vertex
	UVs       []float32 // 2 per vertex
	// Repeats is 2 per vertex: on a face joined from the faces of several
	// blocks, how many blocks along it the vertex is, across (right) and
	// up. Its texture coordinates run on past the tile, and the shader
	// takes the tile's width off once per whole block counted here, so
	// the tile is laid again on each block. It is 0 on any other face.
	Repeats []float32
	Normals []float32 // 3 per vertex
	Colors  []uint8   // 4 per vertex (RGBA); carries the per-face shading
}

// VertexCount returns the number of vertices in the mesh.
func (m *Mesh) VertexCount() int { return len(m.Positions) / 3 }

// ChunkMesh is the meshes of one chunk. Draw every chunk's Opaque mesh
// first, then every Water mesh with alpha blending.
//
// Dressed holds the faces of the whole blocks that fine detail is drawn
// for (BuildLitWith's Dresser, docs/detail.md): the same faces Opaque
// would hold. It is in eight parts, one for each cell of the chunk
// (DressedCells a side; the order of detail.CellsOf), because detail is
// drawn or not cell by cell: for each cell draw either its part of
// Dressed (too far, not made yet, just edited, or detail switched off)
// or the cell's detail, never both. So detail takes the place of a
// block's own faces with no chunk meshed again, and an edit drops only
// the cells next to it to plain. Faces are joined within a cell only. A
// part with no vertices is a cell with no dressed block that can be
// seen: no detail is ever made for it.
//
// Split says a Dresser was given. The cells of a chunk whose mesh was
// made without one (Split false) must not be drawn: every face is in
// Opaque, and detail over them would fight with them.
//
// Near holds, in the same eight parts, the faces of the dressed blocks
// that are drawn in detail only at 6 cm and finer (DressedNear): draw a
// cell's part of Near while the cell is drawn plain, as its part of
// Dressed, AND while its detail is the coarse one, which leaves these
// blocks out. Faces of Dressed and of Near are never joined together.
//
// Parted and Coarse hold the blocks that have lost pieces or are of
// several types, in the same eight parts, when Options.Apart asks for
// them so; Opaque then has none of them. Parted has every small cube, and
// Coarse the same blocks at half fineness, 12 cm. Draw ONE of the two for
// each cell, by how far it is (docs/fine-building.md, "Distance"). Either
// closes itself against the other in the next cell. They have nothing to
// do with Split: a cell's part of them is drawn whether its detail is or not.
type ChunkMesh struct {
	Opaque  Mesh
	Water   Mesh
	Dressed [DressedParts]Mesh
	Near    [DressedParts]Mesh
	Parted  [DressedParts]Mesh
	Coarse  [DressedParts]Mesh
	Split   bool
}

// Empty reports whether the chunk has nothing to draw.
func (m *ChunkMesh) Empty() bool {
	n := m.Opaque.VertexCount() + m.Water.VertexCount() + m.DressedVertices()
	for i := range m.Parted {
		n += m.Parted[i].VertexCount() + m.Coarse[i].VertexCount()
	}
	return n == 0
}

// DressedCells is how many cells a chunk has along each axis, and
// DressedParts how many in all (detail.CellSize, detail.CellsOf: a test
// in internal/detail holds them equal).
const (
	DressedCells = 2
	DressedParts = DressedCells * DressedCells * DressedCells
)

// DressedPart gives which part of Dressed the faces of the block at
// (x, y, z) from the chunk's lowest block are in: x, then y, then z, as
// detail.CellsOf lists the cells.
func DressedPart(x, y, z int) int {
	const half = world.ChunkSize / DressedCells
	return x/half | y/half<<1 | z/half<<2
}

// DressedVertices is how many vertices the eight parts of Dressed and of
// Near hold.
func (m *ChunkMesh) DressedVertices() int {
	n := 0
	for i := range m.Dressed {
		n += m.Dressed[i].VertexCount() + m.Near[i].VertexCount()
	}
	return n
}

// Dressing is at which levels fine detail is drawn for a block
// (detail.Dressing has the same values).
type Dressing uint8

// The dressings.
const (
	// NotDressed is a block drawn as today: its faces go to Opaque.
	NotDressed Dressing = iota
	// DressedAll is a block drawn in detail at every level: its faces go
	// to Dressed.
	DressedAll
	// DressedNear is a block drawn in detail at 6 cm and finer, and as
	// the plain block at 12 cm: its faces go to Near.
	DressedNear
)

// Dresser reports whether fine detail is drawn for the whole opaque block
// at (x, y, z) of w, in world blocks, and at which levels (detail.Set.Dressing
// is one). w is the
// world being meshed, which is not always the game's: the workshop's
// chunk is meshed from a copy without its hidden layers, and the answer
// must be about that copy. It is asked from the meshing workers, so it
// must only read. A parted block is never asked about: it is drawn as
// today.
//
// Its answer for a block may depend only on that block and the six
// blocks that touch its sides. An edit meshes again the chunks of those
// (build.ChunksOf), and no others.
type Dresser func(w *world.World, x, y, z int) Dressing

type vec [3]float32

// side describes one of the six faces of a block. right × up = normal, so the
// corners (0,0) (1,0) (1,1) (0,1) in (right, up) order run counter-clockwise
// when seen from outside.
type side struct {
	normal, right, up vec
	offset            [3]int // neighbour cell in the direction of the normal
	face              world.Face
	shade             uint8 // brightness in the plain look; BuildLit works out its own
}

var sides = [6]side{
	{normal: vec{1, 0, 0}, right: vec{0, 0, -1}, up: vec{0, 1, 0}, offset: [3]int{1, 0, 0}, face: world.FaceSide, shade: 205},
	{normal: vec{-1, 0, 0}, right: vec{0, 0, 1}, up: vec{0, 1, 0}, offset: [3]int{-1, 0, 0}, face: world.FaceSide, shade: 165},
	{normal: vec{0, 1, 0}, right: vec{1, 0, 0}, up: vec{0, 0, -1}, offset: [3]int{0, 1, 0}, face: world.FaceTop, shade: 255},
	{normal: vec{0, -1, 0}, right: vec{1, 0, 0}, up: vec{0, 0, 1}, offset: [3]int{0, -1, 0}, face: world.FaceBottom, shade: 120},
	{normal: vec{0, 0, 1}, right: vec{1, 0, 0}, up: vec{0, 1, 0}, offset: [3]int{0, 0, 1}, face: world.FaceSide, shade: 185},
	{normal: vec{0, 0, -1}, right: vec{-1, 0, 0}, up: vec{0, 1, 0}, offset: [3]int{0, 0, -1}, face: world.FaceSide, shade: 225},
}

// corners of a face in (right, up) units, as two counter-clockwise triangles.
var corners = [6][2]float32{{0, 0}, {1, 0}, {1, 1}, {0, 0}, {1, 1}, {0, 1}}

// faceVisible reports whether block b shows the face that points at the
// neighbour cell (x, y, z), given in world coordinates.
//
// The world's bottom and its four outer walls are never drawn: nobody is meant
// to see the world from below or from outside. The top is open sky.
func faceVisible(w *world.World, b world.BlockID, x, y, z int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	neighbour := w.At(x, y, z)
	if b.Opaque() {
		// A block that has lost pieces no longer hides its neighbours.
		return !w.Covers(x, y, z)
	}
	// Water shows a face only against air, or a torch or lantern in it, so
	// the inside of a lake has none.
	return neighbour == world.Air || neighbour.Shape() != nil
}

// faceTile gives the tile of a whole block's face that shows towards the
// neighbour cell (x, y, z): its own tile, or, where the neighbour is an
// opaque block that lost pieces, the tile of what the block is made of
// (world.BlockID.Exposed). Such a face shows only through what a carve or a
// chip took, so it is a face laid bare.
func faceTile(w *world.World, b world.BlockID, s *side, x, y, z int) world.Tile {
	if b.Opaque() && w.At(x, y, z).Opaque() {
		return b.Exposed()
	}
	return b.Tile(s.face)
}

// Build meshes the chunk at chunk coordinates (cx, cy, cz). It reads the
// neighbouring chunks, so faces hidden by a block across a chunk border are
// left out. A chunk outside the world gives an empty mesh.
//
// Build only reads the world. Several Builds may run at once, as long as
// nothing writes to the world while they do.
func Build(w *world.World, cx, cy, cz int) *ChunkMesh {
	return BuildWith(w, cx, cy, cz, Options{Plain: true})
}

// Options say how BuildWith meshes a chunk. The zero value is BuildLit.
type Options struct {
	// Plain gives the plain look's light (Build), and not BuildLit's.
	Plain bool
	// Dressed splits the faces of dressed blocks off (BuildLitWith).
	Dressed Dresser
	// Apart puts the blocks with a Part in ChunkMesh.Parted and Coarse,
	// not in Opaque.
	Apart bool
	// Stop, if not nil, is asked again and again while the chunk is
	// meshed: a true answer ends the work soon after, and BuildWith gives
	// nil. The player's own edit does not wait for a chunk it is about to
	// change (docs/fine-building.md, "One click").
	Stop func() bool
}

func (o *Options) stopped() bool { return o.Stop != nil && o.Stop() }

// BuildWith meshes a chunk as the options say, or gives nil when they
// stopped it. The rules of Build and BuildLit apply.
func BuildWith(w *world.World, cx, cy, cz int, o Options) *ChunkMesh {
	if o.stopped() {
		return nil
	}
	out := &ChunkMesh{Split: o.Dressed != nil}
	c := w.Chunk(cx, cy, cz)
	if c == nil || buried(w, cx, cy, cz) {
		return out
	}
	origin := [3]int{cx * world.ChunkSize, cy * world.ChunkSize, cz * world.ChunkSize}
	shade, waterShade, light, waterLight := shader(plainShade), shader(plainShade), cornerLight(plainLight), cornerLight(plainLight)
	if !o.Plain {
		l := NewLighter(w, cx, cy, cz).l
		shade, waterShade, light, waterLight = l.shade, l.waterShade, l.faceLight, l.waterLight
	}
	if !addParted(w, c, origin, out, shade, waterShade, &o) || !addBlockFaces(w, c, origin, out, light, waterLight, &o) {
		return nil
	}
	return out
}

// buried reports whether a chunk has no face to draw because it is solid
// (world.World.Solid) and so is every chunk round it, or the world ends
// there below or at the side, where faces are not drawn (faceVisible), or
// at the side is a column of chunks that holds nothing at all: no land is
// there, so the side is the foot of the land, which only someone outside
// it could see, as the world's outer walls. (Players stay on open land; a
// column with nothing in it is past the ring of fogged land, where the
// mist is complete, and the foot faces away from the land.) Most of the deep rock is such
// chunks, and this is much quicker than looking at each of their blocks.
func buried(w *world.World, cx, cy, cz int) bool {
	if !w.Solid(cx, cy, cz) {
		return false
	}
	for _, s := range sides {
		nx, ny, nz := cx+s.offset[0], cy+s.offset[1], cz+s.offset[2]
		outside := ny < 0 || nx < 0 || nx >= world.WorldChunksX || nz < 0 || nz >= world.WorldChunksZ
		if !outside && !w.Solid(nx, ny, nz) && (s.offset[1] != 0 || !emptyColumn(w, nx, nz)) {
			return false
		}
	}
	return true
}

// emptyColumn reports whether no chunk of the column of chunks at (cx, cz)
// holds a block.
func emptyColumn(w *world.World, cx, cz int) bool {
	for cy := range world.WorldChunksY {
		if w.Chunk(cx, cy, cz) != nil {
			return false
		}
	}
	return true
}

// addParted adds the blocks of the chunk that have lost pieces, lit by
// shade, and the faces of its water that meet such a block, lit by
// waterShade. It reports false when it was stopped.
func addParted(w *world.World, c *world.Chunk, origin [3]int, out *ChunkMesh, shade, waterShade shader, o *Options) bool {
	ox, oy, oz := origin[0], origin[1], origin[2]
	halves := halves{}
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			if o.stopped() {
				return false
			}
			for x := 0; x < world.ChunkSize; x++ {
				b := c.At(x, y, z)
				if b == world.Air {
					continue
				}
				if p := b.Shape(); p != nil {
					// A torch or a lantern: its own small cubes (#400).
					out.Opaque.addPart(w, b, p, [3]int{x, y, z}, origin, shade, false)
					continue
				}
				if b.Opaque() {
					p := w.PartAt(ox+x, oy+y, oz+z)
					if p == nil {
						continue
					}
					if !o.Apart {
						out.Opaque.addPart(w, b, p, [3]int{x, y, z}, origin, shade, false)
						continue
					}
					part := DressedPart(x, y, z)
					out.Parted[part].addPart(w, b, p, [3]int{x, y, z}, origin, shade, true)
					out.Coarse[part].addHalfPart(w, b, p, [3]int{x, y, z}, origin, shade, halves)
					continue
				}
				for i := range sides {
					s := &sides[i]
					if p := w.PartAt(ox+x+s.offset[0], oy+y+s.offset[1], oz+z+s.offset[2]); p != nil && !p.Full() {
						h := float32(w.WaterHeight(ox+x, oy+y, oz+z))
						tile := b.Tile(s.face)
						if s.offset[1] > 0 && h < 1 {
							tile = runTile(w, ox+x, oy+y, oz+z, h)
						}
						out.Water.addPartGapFace(b, tile, p, [3]int{x, y, z}, [3]int{ox + x, oy + y, oz + z}, s, h, waterAlpha, waterShade)
					}
				}
			}
		}
	}
	return true
}

// PlainShade gives the brightness the plain look (Build) gives a face that
// points along normal, one of the six directions; 0 for any other.
func PlainShade(normal [3]float32) uint8 {
	for i := range sides {
		if vec(normal) == sides[i].normal {
			return sides[i].shade
		}
	}
	return 0
}
