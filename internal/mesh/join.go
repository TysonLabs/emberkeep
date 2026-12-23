package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// joinFaces says whether the faces of whole blocks that lie side by side
// are joined into larger rectangles (see addBlockFaces). Tests turn it off
// to compare.
var joinFaces = true

// repeatShrink scales the repeat count (Mesh.Repeats) a little below the
// face's size, so that a point on the far edge of a joined face counts as
// inside its last block, not as the start of a block past it. The texture
// coordinate it then runs past its tile by at most a hundredth of a pixel,
// well inside the gap atlas.UV leaves round each tile.
const repeatShrink = 1 - 1.0/(1<<17)

// blockFace is one face of a whole block as addBlockFaces sees it: shown
// or not, its tile, its colour at each corner, [right][up] in the side's
// units, and its alpha. Two faces that are equal look the same.
type blockFace struct {
	shown  bool
	tile   world.Tile
	alpha  uint8
	colour [2][2][3]uint8
	// part is 0, or for a face of a dressed block 1 more than its part
	// of ChunkMesh.Dressed: faces of two cells are never equal, so they
	// are never joined.
	part uint8
}

// even reports whether the face has one colour at all four corners. Only
// such faces are joined: a face whose corners differ is shaded across, and
// a larger face would spread that shading over its neighbours.
func (f *blockFace) even() bool {
	c := f.colour[0][0]
	return f.colour[0][1] == c && f.colour[1][0] == c && f.colour[1][1] == c
}

// cornerLight gives the colours of a whole block's face at its corners,
// [right][up]: cell is the block's place in its chunk.
type cornerLight func(cell [3]int, s *side) [2][2][3]uint8

// plainLight is the blocky look's light: each direction has one brightness.
func plainLight(_ [3]int, s *side) [2][2][3]uint8 {
	c := [3]uint8{s.shade, s.shade, s.shade}
	return [2][2][3]uint8{{c, c}, {c, c}}
}

// addBlockFaces adds every face of the chunk's whole blocks that can be
// seen: opaque faces to out.Opaque, with light from light, and water faces
// to out.Water. Parted blocks, and water faces that meet a parted block,
// are left to addPart and addPartGapFace. The faces of a block dressed
// says detail is drawn for go to out.Dressed, not out.Opaque, to the part
// of their cell (DressedPart); they hide and show exactly as before, and
// join only with each other, within their cell.
//
// It goes through the chunk one slice at a time for each of the six sides.
// Faces in a slice that are equal and have one colour at all corners are
// joined into rectangles, as large as they go (a greedy mesh): a flat
// field is a few large faces, not one per block. The shader lays the tile
// once per block across a joined face (Mesh.Repeats), so the picture is
// the same.
func addBlockFaces(w *world.World, c *world.Chunk, origin [3]int, out *ChunkMesh, light, waterLight cornerLight, dressed Dresser) {
	const n = world.ChunkSize
	var opaque, water, dress [n][n]blockFace // [up][right], one slice
	for i := range sides {
		s := &sides[i]
		na, ra, ua := axisOf(s.normal), axisOf(s.right), axisOf(s.up)
		for depth := 0; depth < n; depth++ {
			anyOpaque, anyWater, anyDress := false, false, false
			for v := 0; v < n; v++ {
				for u := 0; u < n; u++ {
					opaque[v][u], water[v][u], dress[v][u] = blockFace{}, blockFace{}, blockFace{}
					var cell [3]int
					cell[na], cell[ra], cell[ua] = depth, u, v
					b := c.At(cell[0], cell[1], cell[2])
					if b == world.Air || b.Shape() != nil {
						continue // a torch or a lantern is addParted's
					}
					x, y, z := origin[0]+cell[0], origin[1]+cell[1], origin[2]+cell[2]
					nx, ny, nz := x+s.offset[0], y+s.offset[1], z+s.offset[2]
					if b.Opaque() {
						if w.PartAt(x, y, z) != nil || !faceVisible(w, b, nx, ny, nz) {
							continue
						}
						f := blockFace{shown: true, tile: faceTile(w, b, s, nx, ny, nz), alpha: opaqueAlpha(w, b, x, y, z), colour: light(cell, s)}
						if dressed != nil && dressed(w, x, y, z) {
							f.part = uint8(DressedPart(cell[0], cell[1], cell[2])) + 1
							dress[v][u] = f
							anyDress = true
							continue
						}
						opaque[v][u] = f
						anyOpaque = true
						continue
					}
					if w.PartAt(nx, ny, nz) != nil {
						continue
					}
					lo, hi, tile, show := waterFace(w, b, x, y, z, s)
					if !show {
						continue
					}
					f := blockFace{shown: true, tile: tile, alpha: waterAlpha, colour: waterLight(cell, s)}
					if lo != 0 || hi != 1 || tile != b.Tile(s.face) {
						out.Water.addWaterFace(cell, s, lo, hi, &f) // flowing water (water.go)
						continue
					}
					water[v][u] = f
					anyWater = true
				}
			}
			if anyOpaque {
				out.Opaque.join(&opaque, s, depth, na, ra, ua)
			}
			if anyWater {
				out.Water.join(&water, s, depth, na, ra, ua)
			}
			if anyDress {
				joinParts(&out.Dressed, &dress, s, depth, na, ra, ua)
			}
		}
	}
}

// joinParts is join for the faces of dressed blocks: each goes to the
// part of Dressed its cell has. A slice holds the faces of at most four
// cells.
func joinParts(parts *[DressedParts]Mesh, plane *[world.ChunkSize][world.ChunkSize]blockFace, s *side, depth, na, ra, ua int) {
	const n = world.ChunkSize
	var seen [DressedParts]bool
	for v := 0; v < n; v += n / DressedCells {
		for u := 0; u < n; u += n / DressedCells {
			var cell [3]int
			cell[na], cell[ra], cell[ua] = depth, u, v
			seen[DressedPart(cell[0], cell[1], cell[2])] = true
		}
	}
	var one [n][n]blockFace
	for i := range seen {
		if !seen[i] {
			continue
		}
		any := false
		for v := 0; v < n; v++ {
			for u := 0; u < n; u++ {
				one[v][u] = blockFace{}
				if plane[v][u].part == uint8(i)+1 {
					one[v][u] = plane[v][u]
					any = true
				}
			}
		}
		if any {
			parts[i].join(&one, s, depth, na, ra, ua)
		}
	}
}

// join adds the faces of one slice of a chunk, joining those that are
// equal and even into rectangles. It clears the slice as it goes.
func (m *Mesh) join(plane *[world.ChunkSize][world.ChunkSize]blockFace, s *side, depth, na, ra, ua int) {
	const n = world.ChunkSize
	for v := 0; v < n; v++ {
		for u := 0; u < n; u++ {
			f := plane[v][u]
			if !f.shown {
				continue
			}
			wide, high := 1, 1
			if joinFaces && f.even() && f.alpha != BannerAlpha {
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
			lo[na], lo[ra], lo[ua] = depth, u, v
			size[na], size[ra], size[ua] = 1, wide, high
			m.addRect(lo, size, s, &f)
		}
	}
}

// addRect adds a face of whole blocks on side s: from the block lo, size
// blocks along each axis (1 along the side's normal), all looking as f.
// Its texture coordinates run on past the tile, one tile's width per
// block, and Repeats says how many blocks in each point is, so the shader
// can lay the tile again for each block. A face of one block gets the
// tile's own corners and no repeat, exactly as before faces were joined.
func (m *Mesh) addRect(lo, size [3]int, s *side, f *blockFace) {
	u0, v0, u1, v1 := atlas.UV(f.tile)
	ra, ua := axisOf(s.right), axisOf(s.up)
	wide, high := size[ra], size[ua]
	for _, c := range corners {
		for a := 0; a < 3; a++ {
			// 0 or 1 along each axis: the corner of the box of blocks.
			k := 0.5 + s.normal[a]*0.5 + s.right[a]*(c[0]-0.5) + s.up[a]*(c[1]-0.5)
			m.Positions = append(m.Positions, float32(lo[a])+float32(size[a])*k)
		}
		ri, ui := int(c[0]), int(c[1])
		// The top of the tile image (v0) goes to the top of the face.
		u, v := u0, v1
		var ru, rv float32
		if ri == 1 {
			u = u1
			if wide > 1 {
				u = u0 + (u1-u0)*float32(wide)
				ru = float32(float64(wide) * repeatShrink)
			}
		}
		if ui == 1 {
			v = v0
			if high > 1 {
				v = v1 + (v0-v1)*float32(high)
				rv = float32(float64(high) * repeatShrink)
			}
		}
		m.UVs = append(m.UVs, u, v)
		m.Repeats = append(m.Repeats, ru, rv)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		col := f.colour[ri][ui]
		m.Colors = append(m.Colors, col[0], col[1], col[2], f.alpha)
	}
}
