package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// shader gives the colour of one face of a small cube: the block and tile
// it belongs to, the side it is on, and the middle of the face in world
// blocks.
type shader func(b world.BlockID, tile world.Tile, s *side, at vec) [3]uint8

// plainShade is the blocky look's light: each direction has one brightness.
func plainShade(_ world.BlockID, _ world.Tile, s *side, _ vec) [3]uint8 {
	return [3]uint8{s.shade, s.shade, s.shade}
}

// mergeParts says whether addPart joins the faces of small cubes that lie
// side by side into one square each (see addPart). Tests turn it off to
// compare.
var mergeParts = true

// partFace is a face of a small cube as addPart sees it: shown or not, its
// texture and its colour. Faces that are the same may be joined.
type partFace struct {
	shown  bool
	tile   world.Tile
	colour [3]uint8
}

// addPart adds a block that has lost pieces, or is of several types: every face of a small cube
// that can be seen. cell is the block's place in its chunk and origin is
// the chunk's place in the world, both in blocks.
//
// A face on the outside of the block that meets air or water keeps the
// block's own texture there. Any other face shows only because a carve or
// a chip laid it bare: a face that was inside the block, or one that meets
// a gap in the block beside it. It shows what the block is made of
// (world.BlockID.Exposed): the inside of a grass block is earth, and that
// of sand, dirt and stone their own tile a little darker or lighter
// (data/effects/carve.json). In a block of several types (world.Part.Mixed)
// each cube shows its own type's tiles on every side: a player chose them.
//
// Faces that lie side by side in one plane, with the same texture and the
// same colour, are joined into one rectangle, as large as it goes (a greedy
// mesh). A carved block top is then a few squares, not 64 small ones. Each
// small face's colour is worked out as before, so the picture is the same.
//
// apart says the block may be drawn beside blocks at half fineness (the
// next cell's, ChunkMesh.Coarse): a face towards a cube of the next cell
// that is not there at half fineness is drawn too.
func (m *Mesh) addPart(w *world.World, b world.BlockID, p *world.Part, cell, origin [3]int, shade shader, apart bool) {
	at := [3]int{origin[0] + cell[0], origin[1] + cell[1], origin[2] + cell[2]}
	for i := range sides {
		s := &sides[i]
		o := outsideOf(w, at, s)
		var half *halfPart
		if apart && o.part != nil && otherCell(cell, s) {
			half = halfOf(o.block, o.part)
		}
		m.addCubeFaces(world.Parts, cell, s, func(small [3]int) partFace {
			return partFaceOf(b, p, s, small, at, &o, half, shade)
		})
	}
}

// addCubeFaces adds the faces of a block's cubes on one side, joined. There
// are n cubes a side, 8 or 4, and face gives each one's.
func (m *Mesh) addCubeFaces(n int, cell [3]int, s *side, face func(small [3]int) partFace) {
	step := world.Parts / n
	na, ra, ua := axisOf(s.normal), axisOf(s.right), axisOf(s.up)
	var plane [world.Parts][world.Parts]partFace // [up][right], one slice of small cubes
	for depth := 0; depth < n; depth++ {
		any := false
		for v := 0; v < n; v++ {
			for u := 0; u < n; u++ {
				var small [3]int
				small[na], small[ra], small[ua] = depth, u, v
				plane[v][u] = face(small)
				any = any || plane[v][u].shown
			}
		}
		if !any {
			continue
		}
		for v := 0; v < n; v++ {
			for u := 0; u < n; u++ {
				f := plane[v][u]
				if !f.shown {
					continue
				}
				wide, high := 1, 1
				if mergeParts {
					for u+wide < n && plane[v][u+wide] == f {
						wide++
					}
				grow:
					for v+high < n {
						for k := u; k < u+wide; k++ {
							if plane[v+high][k] != f {
								break grow
							}
						}
						high++
					}
				}
				for dv := 0; dv < high; dv++ {
					for du := 0; du < wide; du++ {
						plane[v+dv][u+du].shown = false
					}
				}
				var lo, size [3]int
				lo[na], lo[ra], lo[ua] = depth*step, u*step, v*step
				size[na], size[ra], size[ua] = step, wide*step, high*step
				m.addPartRect(cell, lo, size, s, f.tile, f.colour, 255)
			}
		}
	}
}

// axisOf gives the axis a unit vector of a side points along.
func axisOf(v vec) int {
	for a := 0; a < 3; a++ {
		if v[a] != 0 {
			return a
		}
	}
	return 0
}

// outside is what a block's side looks at: the block beside it, asked for
// once and not for each small cube.
type outside struct {
	block world.BlockID
	part  *world.Part // of an opaque block that has one
	// hidden says no face towards it is ever seen: it is whole, or the
	// world ends there (faceVisible's rules).
	hidden bool
}

func outsideOf(w *world.World, at [3]int, s *side) outside {
	x, y, z := at[0]+s.offset[0], at[1]+s.offset[1], at[2]+s.offset[2]
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return outside{hidden: true}
	}
	o := outside{block: w.At(x, y, z)}
	if o.block.Opaque() {
		o.part = w.PartAt(x, y, z)
		o.hidden = o.part == nil
	}
	return o
}

// otherCell reports whether the block beside the one at cell, a place in
// its chunk, is in another cell (DressedPart).
func otherCell(cell [3]int, s *side) bool {
	const n = world.ChunkSize / DressedCells
	a := axisOf(s.normal)
	return s.offset[a] > 0 && cell[a]%n == n-1 || s.offset[a] < 0 && cell[a]%n == 0
}

// partTile gives the tile of a cube of the type b on side s of a block of
// one type or several. bare says the face shows only because something was
// taken away.
func partTile(b world.BlockID, mixed bool, s *side, bare bool) world.Tile {
	if mixed || b.Shape() != nil || !bare {
		return b.Tile(s.face) // a torch or a lantern shows its own tiles all round, and so does a cube of a mixed block
	}
	return b.Exposed()
}

// partFaceOf works out the face of the small cube at small, on side s:
// whether it shows, and if so its texture and colour. at is the block's
// place in the world, o what is on that side, and half, if not nil, the
// same at half fineness.
func partFaceOf(b world.BlockID, p *world.Part, s *side, small, at [3]int, o *outside, half *halfPart, shade shader) partFace {
	const n = world.Parts
	sx, sy, sz := small[0], small[1], small[2]
	if !p.Has(sx, sy, sz) {
		return partFace{}
	}
	nx, ny, nz := sx+s.offset[0], sy+s.offset[1], sz+s.offset[2]
	outer := nx < 0 || nx >= n || ny < 0 || ny >= n || nz < 0 || nz >= n
	if !outer {
		if p.Has(nx, ny, nz) {
			return partFace{}
		}
	} else if o.hidden {
		return partFace{}
	} else if o.part != nil {
		nx, ny, nz = (nx+n)%n, (ny+n)%n, (nz+n)%n
		if o.part.Has(nx, ny, nz) && (half == nil || half.at(nx/2, ny/2, nz/2) != world.Air) {
			return partFace{}
		}
	}
	mixed := p.Mixed()
	if mixed {
		b = p.Kind(b, sx, sy, sz)
	}
	tile := partTile(b, mixed, s, !outer || o.block.Opaque())
	return partFace{shown: true, tile: tile, colour: shade(b, tile, s, faceMiddle(at, small, s, n))}
}

// faceMiddle is the middle, in world blocks, of the face on side s of the
// cube at small in the block at at, which has n cubes a side.
func faceMiddle(at, small [3]int, s *side, n float32) vec {
	var out vec
	for a := range out {
		out[a] = float32(at[a]) + (float32(small[a])+0.5+s.normal[a]*0.5)/n
	}
	return out
}

// addPartGapFace adds the pieces of a whole block face that meet holes in a
// parted neighbour. It is used for water: water normally hides its face
// against an opaque block, but must remain visible through pieces chipped out
// of that block.
func (m *Mesh) addPartGapFace(b world.BlockID, tile world.Tile, p *world.Part, cell, worldCell [3]int, s *side, height float32, alpha uint8, shade shader) {
	const n = world.Parts
	for sy := 0; sy < n; sy++ {
		// Shallow water has no side above its surface. Water depths and
		// small cubes are both eighths, so the surface always meets an edge.
		if s.normal[1] == 0 && float32(sy) >= height*n {
			continue
		}
		for sz := 0; sz < n; sz++ {
			for sx := 0; sx < n; sx++ {
				small := [3]int{sx, sy, sz}
				neighbour := small
				onFace := false
				for axis, d := range s.offset {
					switch d {
					case -1:
						onFace = small[axis] == 0
						neighbour[axis] = n - 1
					case 1:
						onFace = small[axis] == n-1
						neighbour[axis] = 0
					}
				}
				if onFace && !p.Has(neighbour[0], neighbour[1], neighbour[2]) {
					var at vec
					for a := range at {
						at[a] = float32(worldCell[a]) + (float32(small[a])+0.5+s.normal[a]*0.5)/n
					}
					if s.normal[1] > 0 && height < 1 {
						at[1] = float32(worldCell[1]) + height
					}
					colour := shade(b, tile, s, at)
					if s.normal[1] > 0 && height < 1 {
						m.addWaterTopGapFace(cell, small, s, height, tile, colour, alpha)
					} else {
						m.addSmallFace(cell, small, s, tile, colour, alpha)
					}
				}
			}
		}
	}
}

// addSmallFace adds one face of a small cube. The texture is the piece of
// the block's tile that the face covers, so a parted block's pattern lines
// up with its neighbours'.
func (m *Mesh) addSmallFace(cell, small [3]int, s *side, tile world.Tile, colour [3]uint8, alpha uint8) {
	m.addPartRect(cell, small, [3]int{1, 1, 1}, s, tile, colour, alpha)
}

// addPartRect adds a rectangle of small faces on side s: from the small
// cube lo, size small cubes along each axis (1 along the side's normal).
// The texture is the piece of the block's tile the rectangle covers.
func (m *Mesh) addPartRect(cell, lo, size [3]int, s *side, tile world.Tile, colour [3]uint8, alpha uint8) {
	const n = world.Parts
	u0, v0, u1, v1 := atlas.UV(tile)
	// The middle of the rectangle's small cubes, measured in blocks from
	// the middle of its block, and their size, in blocks.
	var mid, span vec
	for a := 0; a < 3; a++ {
		span[a] = float32(size[a]) / n
		mid[a] = float32(lo[a])/n + span[a]/2 - 0.5
	}
	for _, c := range corners {
		var across, along float32 // 0 to 1 over the whole block's face
		for a := 0; a < 3; a++ {
			off := mid[a] + (s.normal[a]*0.5+s.right[a]*(c[0]-0.5)+s.up[a]*(c[1]-0.5))*span[a]
			m.Positions = append(m.Positions, float32(cell[a])+0.5+off)
			across += off * s.right[a]
			along += off * s.up[a]
		}
		across, along = across+0.5, along+0.5
		m.UVs = append(m.UVs, u0+(u1-u0)*across, v1+(v0-v1)*along)
		m.Repeats = append(m.Repeats, 0, 0)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		m.Colors = append(m.Colors, colour[0], colour[1], colour[2], alpha)
	}
}
