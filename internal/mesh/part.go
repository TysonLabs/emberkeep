package mesh

import (
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// shader gives the colour of one face of a small cube: the side it is on,
// and the middle of the face in world blocks.
type shader func(s *side, at vec) [3]uint8

// plainShade is the blocky look's light: each direction has one brightness.
func plainShade(s *side, _ vec) [3]uint8 { return [3]uint8{s.shade, s.shade, s.shade} }

// addPart adds a block that has lost pieces: one square for every face of a
// small cube that can be seen. cell is the block's place in its chunk and
// origin is the chunk's place in the world, both in blocks.
//
// A face on the outside of the block keeps the block's own texture there. A
// face that was inside the block shows what the block is made of: the
// texture of its underside, so the inside of a grass block is earth.
func (m *Mesh) addPart(w *world.World, b world.BlockID, p *world.Part, cell, origin [3]int, shade shader) {
	const n = world.Parts
	wx, wy, wz := origin[0]+cell[0], origin[1]+cell[1], origin[2]+cell[2]
	for sy := 0; sy < n; sy++ {
		for sz := 0; sz < n; sz++ {
			for sx := 0; sx < n; sx++ {
				if !p.Has(sx, sy, sz) {
					continue
				}
				for i := range sides {
					s := &sides[i]
					nx, ny, nz := sx+s.offset[0], sy+s.offset[1], sz+s.offset[2]
					outer := nx < 0 || nx >= n || ny < 0 || ny >= n || nz < 0 || nz >= n
					if !outer {
						if p.Has(nx, ny, nz) {
							continue
						}
					} else if !partFaceVisible(w, wx+s.offset[0], wy+s.offset[1], wz+s.offset[2], (nx+n)%n, (ny+n)%n, (nz+n)%n) {
						continue
					}
					tile := b.Tile(world.FaceBottom)
					if outer {
						tile = b.Tile(s.face)
					}
					m.addSmallFace(cell, [3]int{sx, sy, sz}, s, tile, shade(s, vec{
						float32(wx) + (float32(sx)+0.5+s.normal[0]*0.5)/n,
						float32(wy) + (float32(sy)+0.5+s.normal[1]*0.5)/n,
						float32(wz) + (float32(sz)+0.5+s.normal[2]*0.5)/n,
					}), 255)
				}
			}
		}
	}
}

// addPartGapFace adds the pieces of a whole block face that meet holes in a
// parted neighbour. It is used for water: water normally hides its face
// against an opaque block, but must remain visible through pieces chipped out
// of that block.
func (m *Mesh) addPartGapFace(b world.BlockID, p *world.Part, cell [3]int, s *side, alpha uint8) {
	const n = world.Parts
	for sy := 0; sy < n; sy++ {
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
					colour := [3]uint8{s.shade, s.shade, s.shade}
					m.addSmallFace(cell, small, s, b.Tile(s.face), colour, alpha)
				}
			}
		}
	}
}

// partFaceVisible reports whether a small cube on the edge of its block
// shows the face that points into the next block, at (x, y, z). (sx, sy, sz)
// is the small cube it would touch there. The rules at the world's edges
// are those of faceVisible.
func partFaceVisible(w *world.World, x, y, z, sx, sy, sz int) bool {
	if y < 0 || x < 0 || x >= world.WorldSizeX || z < 0 || z >= world.WorldSizeZ {
		return false
	}
	if !w.At(x, y, z).Opaque() {
		return true
	}
	next := w.PartAt(x, y, z)
	return next != nil && !next.Has(sx, sy, sz)
}

// addSmallFace adds one face of a small cube. The texture is the piece of
// the block's tile that the face covers, so a parted block's pattern lines
// up with its neighbours'.
func (m *Mesh) addSmallFace(cell, small [3]int, s *side, tile world.Tile, colour [3]uint8, alpha uint8) {
	const n = world.Parts
	u0, v0, u1, v1 := atlas.UV(tile)
	// The middle of the small cube, measured in blocks from the middle of
	// its block.
	var mid vec
	for a := 0; a < 3; a++ {
		mid[a] = (float32(small[a])+0.5)/n - 0.5
	}
	for _, c := range corners {
		var across, along float32 // 0 to 1 over the whole block's face
		for a := 0; a < 3; a++ {
			off := mid[a] + (s.normal[a]*0.5+s.right[a]*(c[0]-0.5)+s.up[a]*(c[1]-0.5))/n
			m.Positions = append(m.Positions, float32(cell[a])+0.5+off)
			across += off * s.right[a]
			along += off * s.up[a]
		}
		across, along = across+0.5, along+0.5
		m.UVs = append(m.UVs, u0+(u1-u0)*across, v1+(v0-v1)*along)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		m.Colors = append(m.Colors, colour[0], colour[1], colour[2], alpha)
	}
}
