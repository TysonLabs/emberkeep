package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// joinFaces says whether the faces of whole blocks that lie side by side
// are joined into larger rectangles (see addBlockFaces). Tests turn it off
// to compare.
var joinFaces = true

// joinShaded says whether faces are joined across a shaded edge as well
// (blockFace.straight, runsOn): the shaded-edge join of #459. With it
// off only faces of one colour at all four corners are joined.
//
// It is OFF. The join is proved to draw the same block faces with the
// same colour at every block's corner (TestJoinedFacesLookTheSame), and
// it cuts the lit starting land from 6,567,455 faces to 5,042,149. But
// screenshots of the game with it on and off are not the same pixel for
// pixel: of the Keep by day, 4.1% of the pixels differ (1.3% by more
// than 2 steps of 255) where two runs of one build differ in 0.07%. The
// join of one-colour faces does the same against no join at all (2.2%):
// it is how the graphics card draws a large face and a row of small ones,
// not a fault of the rule. Nobody has judged whether it can be seen, so
// the game's picture is left as it was. Turn it on here when someone has.
var joinShaded = false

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
	// of ChunkMesh.Dressed, and DressedParts more again for one of
	// ChunkMesh.Near: faces of two cells, or of the two kinds, are
	// never equal, so they are never joined.
	part uint8
}

// even reports whether the face has one colour at all four corners.
func (f *blockFace) even() bool {
	c := f.colour[0][0]
	return f.colour[0][1] == c && f.colour[1][0] == c && f.colour[1][1] == c
}

// slope is how much a face's colour changes from one block to the next,
// along the side's right or up: each part of the colour, in steps of 255.
type slope [3]int

// straight reports whether the face's colour runs in a straight line
// across it: it changes by the same amount (right) along its lower and
// its upper edge, and by the same amount (up) along its left and its
// right edge. Such a face looks the same however it is cut into
// triangles, and the same as a piece of a larger face whose colour runs
// on in the same line. A face of one colour is straight, with no slope.
//
// A face that is not straight (one dark corner in a nook) is never
// joined: a larger face would spread its shading over its neighbours.
func (f *blockFace) straight() (right, up slope, ok bool) {
	c := &f.colour
	for k := 0; k < 3; k++ {
		right[k], up[k] = int(c[1][0][k])-int(c[0][0][k]), int(c[0][1][k])-int(c[0][0][k])
		if int(c[1][1][k])-int(c[0][1][k]) != right[k] || int(c[1][1][k])-int(c[1][0][k]) != up[k] {
			return right, up, false
		}
	}
	return right, up, true
}

// runsOn reports whether the face g, which lies i blocks to the right of
// the face f and j blocks up from it (along the side's right and up: i
// and j are less than 0 for a face the other way), looks as f does and
// has exactly
// the colours f's would have there if they ran on in a straight line,
// right and up for each block: so the two, and all between them that do
// the same, are one face with the colours of its own four corners. For
// faces of one colour that is: g is equal to f.
func (g *blockFace) runsOn(f *blockFace, i, j int, right, up slope) bool {
	if !g.shown || g.tile != f.tile || g.alpha != f.alpha || g.part != f.part {
		return false
	}
	for r := 0; r < 2; r++ {
		for u := 0; u < 2; u++ {
			for k := 0; k < 3; k++ {
				if int(g.colour[r][u][k]) != int(f.colour[r][u][k])+i*right[k]+j*up[k] {
					return false
				}
			}
		}
	}
	return true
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
// Faces in a slice that look the same and have one colour (or, with
// joinShaded, whose colours run on from one to the next in a straight
// line: join) are joined into rectangles, as
// large as they go (a greedy mesh): a flat field is a few large faces,
// not one per block. The shader lays the tile once per block across a
// joined face (Mesh.Repeats), so the picture is the same. It reports false
// when it was stopped.
func addBlockFaces(w *world.World, c *world.Chunk, origin [3]int, out *ChunkMesh, light, waterLight cornerLight, o *Options) bool {
	dressed := o.Dressed
	const n = world.ChunkSize
	var opaque, water, dress [n][n]blockFace // [up][right], one slice
	for i := range sides {
		s := &sides[i]
		na, ra, ua := axisOf(s.normal), axisOf(s.right), axisOf(s.up)
		for depth := 0; depth < n; depth++ {
			if o.stopped() {
				return false
			}
			anyOpaque, anyWater, anyDress, anyNear := false, false, false, false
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
						if dressed != nil {
							if d := dressed(w, x, y, z); d != NotDressed {
								f.part = uint8(DressedPart(cell[0], cell[1], cell[2])) + 1
								if d == DressedNear {
									f.part += DressedParts
									anyNear = true
								} else {
									anyDress = true
								}
								dress[v][u] = f
								continue
							}
						}
						opaque[v][u] = f
						anyOpaque = true
						continue
					}
					if p := w.PartAt(nx, ny, nz); p != nil && !p.Full() {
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
				joinParts(&out.Dressed, 1, &dress, s, depth, na, ra, ua)
			}
			if anyNear {
				joinParts(&out.Near, 1+DressedParts, &dress, s, depth, na, ra, ua)
			}
		}
	}
	return true
}

// joinParts is join for the faces of dressed blocks: each goes to the
// part of Dressed its cell has. A slice holds the faces of at most four
// cells.
func joinParts(parts *[DressedParts]Mesh, first uint8, plane *[world.ChunkSize][world.ChunkSize]blockFace, s *side, depth, na, ra, ua int) {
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
				if plane[v][u].part == uint8(i)+first {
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

// join adds the faces of one slice of a chunk, joining those that look
// the same into rectangles. It clears the slice as it goes.
//
// Faces are joined where the joined face draws the same picture. That is
// so for faces of one tile and alpha (and, for dressed blocks, one cell)
// whose colour is one at all corners and equal; and, with joinShaded on
// (it is off: see there), also across a shaded edge: where the colour of each face runs
// in a straight line across it (straight), by the same amount a block
// along the row and up the column, and each face begins with the colour
// the one before it ends with (runsOn). The joined face then has, at the
// corner of every block it covers, exactly the colour that block's own
// face had, and between corners both run in the same straight line. A
// slope of light along a wall, or the dark foot of a wall, is one face.
func (m *Mesh) join(plane *[world.ChunkSize][world.ChunkSize]blockFace, s *side, depth, na, ra, ua int) {
	const n = world.ChunkSize
	// The slice is [up][right] by the blocks' places in the chunk. A
	// side's right or up may run against the chunk's axis: the next face
	// in the slice is then one block back along it.
	along, upward := 1, 1
	if s.right[ra] < 0 {
		along = -1
	}
	if s.up[ua] < 0 {
		upward = -1
	}
	for v := 0; v < n; v++ {
		for u := 0; u < n; u++ {
			f := plane[v][u]
			if !f.shown {
				continue
			}
			wide, high := 1, 1
			right, up, straight := f.straight()
			if joinFaces && straight && (joinShaded || f.even()) && f.alpha != BannerAlpha {
				for u+wide < n && plane[v][u+wide].runsOn(&f, wide*along, 0, right, up) {
					wide++
				}
			grow:
				for v+high < n {
					for k := 0; k < wide; k++ {
						if !plane[v+high][u+k].runsOn(&f, k*along, high*upward, right, up) {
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
			// The joined face's corners are those of the faces at its
			// corners: f's colours, run on to the side the others lie on.
			for r := 0; r < 2; r++ {
				for c := 0; c < 2; c++ {
					// How many blocks from f's corner (r, c) the joined
					// face's is, along the side's right and up.
					i, j := r*(wide-1), c*(high-1)
					if along < 0 {
						i = (r - 1) * (wide - 1)
					}
					if upward < 0 {
						j = (c - 1) * (high - 1)
					}
					for k := 0; k < 3; k++ {
						f.colour[r][c][k] = uint8(int(f.colour[r][c][k]) + i*right[k] + j*up[k])
					}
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
