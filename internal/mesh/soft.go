package mesh

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The soft look is a mock-up of a world half-way between plain cubes and a
// smooth, realistic one. It changes only how the world is drawn:
//
//   - Natural ground and leaves lose their stair-steps: each corner of the
//     block grid moves to where a smooth skin over the blocks would pass.
//     The result is chunky slopes with flat facets.
//   - Blocks that people build with, and tree trunks, stay sharp cubes.
//   - Light comes from a sun. Corners where blocks crowd together are darker,
//     and things cast shadows, both worked out here and stored in the colours.
//
// The world itself is still cubes: the player collides with cubes, and
// breaking or placing works on cubes.

// The sun, as a direction pointing at it. It is not yet tied to a time of day.
var sun = unit(vec{0.42, 0.78, 0.46})

const (
	// shadowReach is how far, in blocks, a shadow can fall.
	shadowReach = 72.0
	// shadowStart is how far from a point the search for what shades it
	// begins.
	shadowStart = 1.9
	// shadowStep is the distance between samples along the way to the sun.
	shadowStep = 0.7
	// cornerDark is how much the deepest corner is darkened.
	cornerDark = 0.5
	// hollowDark is the least sky light inside a block that has lost pieces.
	hollowDark = 0.7
	// slopeDark is the share of that darkening a softened corner keeps.
	slopeDark = 0.4
)

// Light is in two parts: the sky lights everything a little, with a cool
// tint, and the sun adds a warm light to what faces it and is not in shadow.
// A flat, sunlit top comes out at about full brightness.
var (
	skyLight = vec{0.46, 0.52, 0.62}
	sunLight = vec{0.69, 0.62, 0.48}
)

func unit(v vec) vec {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l == 0 {
		return vec{0, 1, 0}
	}
	return vec{v[0] / l, v[1] / l, v[2] / l}
}

// crisp reports whether a block keeps its sharp cube shape in the soft look.
// Air and water are not shapes at all, so they are not crisp either.
func crisp(b world.BlockID) bool {
	switch b {
	case world.Air, world.Water, world.Grass, world.Dirt, world.Stone, world.Sand, world.Leaves:
		return false
	}
	return true
}

// cell reads the world for shaping and lighting. Outside the world it
// carries the nearest inside block outwards, so the ground does not curl
// over at the world's edge, and it is solid below the world.
func cell(w *world.World, x, y, z int) world.BlockID {
	if y < 0 {
		return world.Stone
	}
	x = min(max(x, 0), world.WorldSizeX-1)
	z = min(max(z, 0), world.WorldSizeZ-1)
	return w.At(x, y, z)
}

// corner is what is known about one corner of the block grid.
type corner struct {
	done  bool
	moved bool    // false where the corner stays on the grid
	pos   vec     // in world blocks
	light float32 // 0 in full shadow, 1 in the open sun
	dark  float32 // 0 in a deep corner, 1 in the open
}

// softer holds the corners worked out so far for one chunk.
type softer struct {
	w          *world.World
	shaped     bool // false keeps every corner on the grid: light only
	ox, oy, oz int
	corners    []corner
}

const cornersPerSide = world.ChunkSize + 1

func (s *softer) at(x, y, z int) *corner {
	lx, ly, lz := x-s.ox, y-s.oy, z-s.oz
	c := &s.corners[(ly*cornersPerSide+lz)*cornersPerSide+lx]
	if !c.done {
		*c = cornerOf(s.w, x, y, z, s.shaped)
	}
	return c
}

// cornerOf works out one corner of the block grid: where it sits in the soft
// look, and how much light reaches it.
func cornerOf(w *world.World, x, y, z int, shaped bool) corner {
	c := corner{done: true, pos: vec{float32(x), float32(y), float32(z)}}

	// The eight cells that meet at this corner.
	var solid [2][2][2]bool
	filled, sharp := 0, false
	for dy := 0; dy < 2; dy++ {
		for dz := 0; dz < 2; dz++ {
			for dx := 0; dx < 2; dx++ {
				b := cell(w, x-1+dx, y-1+dy, z-1+dz)
				if b.Opaque() {
					solid[dx][dy][dz] = true
					filled++
				}
				sharp = sharp || crisp(b) || w.PartAt(x-1+dx, y-1+dy, z-1+dz) != nil
			}
		}
	}

	// A corner with four cells full is flat ground or a wall. More than that
	// is a nook, which gets less light from the sky.
	c.dark = 1
	if filled > 4 {
		c.dark = 1 - cornerDark*float32(filled-4)/3
	}

	if shaped && !sharp {
		// Put the corner at the middle of the places where the surface
		// crosses between neighbouring cells. On flat ground that is the
		// corner itself. On a step it is half-way down the step.
		var sum vec
		crossings := 0
		for a := 0; a < 3; a++ {
			b, d := (a+1)%3, (a+2)%3
			for i := 0; i < 2; i++ {
				for j := 0; j < 2; j++ {
					var lo, hi [3]int
					lo[a], hi[a] = 0, 1
					lo[b], hi[b] = i, i
					lo[d], hi[d] = j, j
					if solid[lo[0]][lo[1]][lo[2]] == solid[hi[0]][hi[1]][hi[2]] {
						continue
					}
					var mid vec
					mid[b], mid[d] = float32(i)-0.5, float32(j)-0.5
					for k := range sum {
						sum[k] += mid[k]
					}
					crossings++
				}
			}
		}
		if crossings > 0 {
			for k := range sum {
				move := sum[k] / float32(crossings)
				c.pos[k] += move
				c.moved = c.moved || move != 0
			}
		}
	}

	if c.moved {
		// A corner that has become part of a slope is less of a nook than
		// the blocks alone say.
		c.dark = 1 - (1-c.dark)*slopeDark
	}
	c.light = sunlit(w, c.pos)
	return c
}

// SoftTop describes the top of the block at (x, y, z) in the soft look, for
// things that stand on it: how high its middle is, in blocks, and the colour
// of the light that falls on it, where 1 is full brightness.
//
// shaped says whether the ground is softened, as in BuildSoft, or only lit,
// as in BuildLit.
func SoftTop(w *world.World, x, y, z int, shaped bool) (height float32, light [3]float32) {
	for _, d := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		c := cornerOf(w, x+d[0], y+1, z+d[1], shaped)
		height += c.pos[1] / 4
		tone := patch(c.pos[0], c.pos[2]) / 4
		for ch := range light {
			light[ch] += (skyLight[ch]*c.dark + sunLight[ch]*sun[1]*c.light) * tone
		}
	}
	return height, light
}

// sunlit reports whether the sun reaches a point: 1 if nothing is in the
// way, 0 if a block is.
func sunlit(w *world.World, p vec) float32 {
	// Start some way towards the sun. That clears the blocks the point
	// itself belongs to, and it lets a single step go unnoticed: a step is
	// drawn as a slope, and a slope does not shade its own foot.
	for d := float32(shadowStart); d < shadowReach; d += shadowStep {
		x, y, z := p[0]+sun[0]*d, p[1]+sun[1]*d, p[2]+sun[2]*d
		if y >= world.WorldSizeY {
			return 1
		}
		cx, cy, cz := int(math.Floor(float64(x))), int(math.Floor(float64(y))), int(math.Floor(float64(z)))
		if cx < 0 || cx >= world.WorldSizeX || cz < 0 || cz >= world.WorldSizeZ {
			return 1
		}
		// A block that has lost pieces lets the light by: working out which
		// pieces are in the way is not worth it for a mock-up.
		if w.Covers(cx, cy, cz) {
			return 0
		}
	}
	return 1
}

// patch gives broad, gentle patches of light and dark across the land, so
// large areas of one block do not look like wallpaper. It is between 0.9 and
// 1.06, and it is the same wherever it is asked for.
func patch(x, z float32) float32 {
	n := noise(x/23, z/23)*0.65 + noise(x/7+40, z/7-13)*0.35
	return 0.9 + 0.16*n
}

// Patchiness is the same broad pattern as a number from 0 to 1, for other
// things that should vary across the land in step with it.
func Patchiness(x, z float32) float32 { return (patch(x, z) - 0.9) / 0.16 }

func noise(x, z float32) float32 {
	x0, z0 := float32(math.Floor(float64(x))), float32(math.Floor(float64(z)))
	fx, fz := x-x0, z-z0
	fx, fz = fx*fx*(3-2*fx), fz*fz*(3-2*fz)
	ix, iz := int32(x0), int32(z0)
	a, b := lattice(ix, iz), lattice(ix+1, iz)
	c, d := lattice(ix, iz+1), lattice(ix+1, iz+1)
	return (a*(1-fx)+b*fx)*(1-fz) + (c*(1-fx)+d*fx)*fz
}

func lattice(x, z int32) float32 {
	h := uint32(x)*0x9E3779B1 ^ uint32(z)*0x85EBCA77
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	return float32(h&0xFFFF) / 0xFFFF
}

// BuildSoft meshes a chunk in the soft look. It reads the world as Build
// does, and further: shadows look up to shadowReach blocks towards the sun.
// The same rules about reading and writing the world apply.
func BuildSoft(w *world.World, cx, cy, cz int) *ChunkMesh { return buildLit(w, cx, cy, cz, true) }

// BuildLit meshes a chunk as plain cubes with the soft look's light: sun,
// shadows and darker nooks, and nothing moved.
func BuildLit(w *world.World, cx, cy, cz int) *ChunkMesh { return buildLit(w, cx, cy, cz, false) }

func buildLit(w *world.World, cx, cy, cz int, shaped bool) *ChunkMesh {
	out := new(ChunkMesh)
	c := w.Chunk(cx, cy, cz)
	if c == nil {
		return out
	}
	s := &softer{
		w: w, shaped: shaped,
		ox: cx * world.ChunkSize, oy: cy * world.ChunkSize, oz: cz * world.ChunkSize,
		corners: make([]corner, cornersPerSide*cornersPerSide*cornersPerSide),
	}
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			for x := 0; x < world.ChunkSize; x++ {
				b := c.At(x, y, z)
				if b == world.Air {
					continue
				}
				if p := w.PartAt(s.ox+x, s.oy+y, s.oz+z); p != nil && b.Opaque() {
					out.Opaque.addPart(w, b, p, [3]int{x, y, z}, [3]int{s.ox, s.oy, s.oz}, s.shade)
					continue
				}
				for i := range sides {
					side := &sides[i]
					if !faceVisible(w, b, s.ox+x+side.offset[0], s.oy+y+side.offset[1], s.oz+z+side.offset[2]) {
						continue
					}
					if b.Opaque() {
						s.face(&out.Opaque, b, x, y, z, side)
					} else {
						out.Water.addFace(x, y, z, side, b.Tile(side.face), waterAlpha)
					}
				}
			}
		}
	}
	return out
}

// shade lights one face of a small cube of a parted block. It borrows the
// light of the nearest corner of the block grid, so a parted block sits in
// the same light and shadow as its neighbours.
func (s *softer) shade(side *side, at vec) [3]uint8 {
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := s.at(near(at[0], s.ox), near(at[1], s.oy), near(at[2], s.oz))
	// That corner may be deep inside the block as it was. The face is in a
	// hollow, which is a nook but not a buried one, and the sun is looked
	// for from the face itself.
	dark := max(k.dark, hollowDark)
	light := sunlit(s.w, at)
	facing := max(side.normal[0]*sun[0]+side.normal[1]*sun[1]+side.normal[2]*sun[2], 0)
	tone := patch(at[0], at[2])
	var c [3]uint8
	for ch := range c {
		l := (skyLight[ch]*dark + sunLight[ch]*facing*light) * tone
		c[ch] = uint8(min(max(l, 0), 1) * 255)
	}
	return c
}

// face adds one face of an opaque block, with its corners moved and lit.
func (s *softer) face(m *Mesh, b world.BlockID, x, y, z int, side *side) {
	// The four corners of the face, counter-clockwise from outside.
	var at [4]*corner
	quad := [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	moved := false
	for i, q := range quad {
		var p [3]int
		for a := 0; a < 3; a++ {
			// The face's middle is half a block out from the cell's middle.
			// Twice that is a whole number, so work in half blocks.
			twice := 1 + int(side.normal[a]) + int(side.right[a])*(2*q[0]-1) + int(side.up[a])*(2*q[1]-1)
			p[a] = twice / 2
		}
		at[i] = s.at(s.ox+x+p[0], s.oy+y+p[1], s.oz+z+p[2])
		moved = moved || at[i].moved
	}

	// Two triangles: corners 0 1 2 and 0 2 3.
	for _, tri := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
		a, bb, c := at[tri[0]].pos, at[tri[1]].pos, at[tri[2]].pos
		across := crossed(minus(bb, a), minus(c, a))
		if across == (vec{}) {
			continue // the corners met: nothing to draw
		}
		n := unit(across)

		// A face that has been tilted is textured by which way it now
		// points, so a grass slope is grass and not the side of a grass
		// block. A face that has not moved keeps its own texture.
		f := side.face
		if moved {
			switch {
			case n[1] > 0.3:
				f = world.FaceTop
			case n[1] < -0.5:
				f = world.FaceBottom
			default:
				f = world.FaceSide
			}
		}
		u0, v0, u1, v1 := atlas.UV(b.Tile(f))
		facing := max(n[0]*sun[0]+n[1]*sun[1]+n[2]*sun[2], 0)

		for _, i := range tri {
			k := at[i]
			m.Positions = append(m.Positions, k.pos[0]-float32(s.ox), k.pos[1]-float32(s.oy), k.pos[2]-float32(s.oz))
			u, v := u0, v1
			if quad[i][0] == 1 {
				u = u1
			}
			if quad[i][1] == 1 {
				v = v0
			}
			m.UVs = append(m.UVs, u, v)
			m.Normals = append(m.Normals, n[0], n[1], n[2])
			tone := patch(k.pos[0], k.pos[2])
			for ch := 0; ch < 3; ch++ {
				l := (skyLight[ch]*k.dark + sunLight[ch]*facing*k.light) * tone
				m.Colors = append(m.Colors, uint8(min(max(l, 0), 1)*255))
			}
			m.Colors = append(m.Colors, 255)
		}
	}
}

func minus(a, b vec) vec { return vec{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func crossed(a, b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
