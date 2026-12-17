package mesh

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// BuildLit draws the same cubes as Build, with light worked out for them: a
// sun, shadows, and less sky light in nooks. All of it is worked out when a
// chunk is meshed, and stored in the vertex colours.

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
)

// Light is in two parts: the sky lights everything a little, with a cool
// tint, and the sun adds a warm light to what faces it and is not in shadow.
// A flat, sunlit top comes out at about full brightness.
var (
	skyLight = vec{0.46, 0.52, 0.62}
	sunLight = vec{0.69, 0.62, 0.48}
)

// Sun returns the direction that points at the sun, and the colours of the
// light from the sky and from the sun. It is for lighting things that move,
// so that they are lit as the land is.
func Sun() (dir, sky, direct [3]float32) { return sun, skyLight, sunLight }

// SunAt reports how much of the sun reaches a point in the world, in
// blocks: 1 in the open and 0 in the shadow of the land.
func SunAt(w *world.World, x, y, z float64) float32 {
	return sunlitFrom(w, vec{float32(x), float32(y), float32(z)}, 0)
}

func unit(v vec) vec {
	l := float32(math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])))
	if l == 0 {
		return vec{0, 1, 0}
	}
	return vec{v[0] / l, v[1] / l, v[2] / l}
}

// cell reads the world for lighting. Outside the world it carries the
// nearest inside block outwards, so the world's edge is not lit as a cliff,
// and it is solid below the world.
func cell(w *world.World, x, y, z int) world.BlockID {
	if y < 0 {
		return world.Stone
	}
	x = min(max(x, 0), world.WorldSizeX-1)
	z = min(max(z, 0), world.WorldSizeZ-1)
	return w.At(x, y, z)
}

// corner is the light at one corner of the block grid.
type corner struct {
	done bool
	sun  float32 // 0 in full shadow, 1 in the open sun
	sky  float32 // less than 1 in a nook, 1 in the open
}

// cornerOf works out the light at the grid corner (x, y, z).
func cornerOf(w *world.World, x, y, z int) corner {
	// Count the full cells among the eight that meet at the corner. Four is
	// flat ground or a wall. More than that is a nook, which gets less light
	// from the sky.
	filled := 0
	for dy := 0; dy < 2; dy++ {
		for dz := 0; dz < 2; dz++ {
			for dx := 0; dx < 2; dx++ {
				if cell(w, x-1+dx, y-1+dy, z-1+dz).Opaque() {
					filled++
				}
			}
		}
	}
	c := corner{done: true, sky: 1}
	if filled > 4 {
		c.sky = 1 - cornerDark*float32(filled-4)/3
	}
	c.sun = sunlit(w, vec{float32(x), float32(y), float32(z)})
	return c
}

// sunlit reports whether the sun reaches a point: 1 if nothing is in the
// way, 0 if a block is.
func sunlit(w *world.World, p vec) float32 {
	// Start some way towards the sun. That clears the blocks the point
	// itself belongs to, and it lets a single step go unnoticed, so the
	// land's many small steps do not each lay a dark line at their foot.
	return sunlitFrom(w, p, shadowStart)
}

// sunlitFrom traces towards the sun beginning at start blocks from p.
// Terrain corners deliberately use shadowStart, while points in open air
// must begin at the point so a nearby roof is not skipped.
func sunlitFrom(w *world.World, p vec, start float32) float32 {
	for d := start; d < shadowReach; d += shadowStep {
		x, y, z := p[0]+sun[0]*d, p[1]+sun[1]*d, p[2]+sun[2]*d
		if y >= world.WorldSizeY {
			return 1
		}
		cx, cy, cz := int(math.Floor(float64(x))), int(math.Floor(float64(y))), int(math.Floor(float64(z)))
		if cx < 0 || cx >= world.WorldSizeX || cz < 0 || cz >= world.WorldSizeZ {
			return 1
		}
		// A block that has lost pieces lets the light by. Working out which
		// pieces are in the way is left for later.
		if w.Covers(cx, cy, cz) {
			return 0
		}
	}
	return 1
}

// lightOf gives the colour of a surface: how much sky and sun reach it, how
// squarely it faces the sun (0 to 1), and where it is, in world blocks.
func lightOf(sky, sunShare, facing, x, z float32) [3]uint8 {
	tone := patch(x, z)
	var c [3]uint8
	for ch := range c {
		l := (skyLight[ch]*sky + sunLight[ch]*facing*sunShare) * tone
		c[ch] = uint8(min(max(l, 0), 1) * 255)
	}
	return c
}

func facing(n vec) float32 { return max(n[0]*sun[0]+n[1]*sun[1]+n[2]*sun[2], 0) }

// TopLight returns the colour of the light that falls on the top of the
// block at (x, y, z), where 255 is full brightness. It is for things that
// stand on the block.
func TopLight(w *world.World, x, y, z int) [3]uint8 {
	var sky, sunShare float32
	for _, d := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		c := cornerOf(w, x+d[0], y+1, z+d[1])
		sky += c.sky / 4
		sunShare += c.sun / 4
	}
	return lightOf(sky, sunShare, facing(vec{0, 1, 0}), float32(x)+0.5, float32(z)+0.5)
}

// patch gives broad, gentle patches of light and dark across the land, so
// large areas of one block do not look like wallpaper. It is between 0.9 and
// 1.06, and it is the same wherever it is asked for.
func patch(x, z float32) float32 {
	x, z = x-world.LandShift, z-world.LandShift // see world.LandShift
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

// lighter holds the corners worked out so far for one chunk.
type lighter struct {
	w          *world.World
	ox, oy, oz int
	corners    []corner
}

const cornersPerSide = world.ChunkSize + 1

// at returns the light at a grid corner of the chunk, given in world blocks.
func (l *lighter) at(x, y, z int) *corner {
	c := &l.corners[((y-l.oy)*cornersPerSide+z-l.oz)*cornersPerSide+x-l.ox]
	if !c.done {
		*c = cornerOf(l.w, x, y, z)
	}
	return c
}

// BuildLit meshes a chunk as Build does, with light in the colours. It reads
// the world as Build does, and further: shadows look up to shadowReach
// blocks towards the sun. The same rules about reading and writing the world
// apply.
func BuildLit(w *world.World, cx, cy, cz int) *ChunkMesh {
	out := new(ChunkMesh)
	c := w.Chunk(cx, cy, cz)
	if c == nil {
		return out
	}
	l := &lighter{
		w:  w,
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
				if p := w.PartAt(l.ox+x, l.oy+y, l.oz+z); p != nil && b.Opaque() {
					out.Opaque.addPart(w, b, p, [3]int{x, y, z}, [3]int{l.ox, l.oy, l.oz}, l.shade)
					continue
				}
				for i := range sides {
					s := &sides[i]
					if !b.Opaque() {
						nx, ny, nz := l.ox+x+s.offset[0], l.oy+y+s.offset[1], l.oz+z+s.offset[2]
						if p := w.PartAt(nx, ny, nz); p != nil {
							out.Water.addPartGapFace(b, p, [3]int{x, y, z}, s, waterAlpha)
							continue
						}
					}
					nx, ny, nz := l.ox+x+s.offset[0], l.oy+y+s.offset[1], l.oz+z+s.offset[2]
					if !faceVisible(w, b, nx, ny, nz) {
						continue
					}
					if b.Opaque() {
						l.face(&out.Opaque, x, y, z, s, faceTile(w, b, s, nx, ny, nz))
					} else {
						out.Water.addFace(x, y, z, s, b.Tile(s.face), waterAlpha)
					}
				}
			}
		}
	}
	return out
}

// face adds one face of an opaque block, lit at each of its corners.
func (l *lighter) face(m *Mesh, x, y, z int, s *side, tile world.Tile) {
	u0, v0, u1, v1 := atlas.UV(tile)
	towards := facing(s.normal)
	for _, c := range corners {
		// The corner's place in the block: 0 or 1 on each axis.
		var p [3]int
		for a := 0; a < 3; a++ {
			p[a] = int(0.5 + s.normal[a]*0.5 + s.right[a]*(c[0]-0.5) + s.up[a]*(c[1]-0.5) + 0.5)
		}
		k := l.at(l.ox+x+p[0], l.oy+y+p[1], l.oz+z+p[2])
		m.Positions = append(m.Positions, float32(x+p[0]), float32(y+p[1]), float32(z+p[2]))
		u, v := u0, v1
		if c[0] == 1 {
			u = u1
		}
		if c[1] == 1 {
			v = v0
		}
		m.UVs = append(m.UVs, u, v)
		m.Normals = append(m.Normals, s.normal[0], s.normal[1], s.normal[2])
		rgb := lightOf(k.sky, k.sun, towards, float32(l.ox+x+p[0]), float32(l.oz+z+p[2]))
		m.Colors = append(m.Colors, rgb[0], rgb[1], rgb[2], 255)
	}
}

// shade lights one face of a small cube of a parted block. Its sky light is
// that of the nearest corner of the block grid, so the block sits in the
// same light as its neighbours. That corner may be deep inside the block as
// it was, so the sky light has a floor: a hollow is a nook, not a buried
// place. The sun is looked for from the face itself.
func (l *lighter) shade(s *side, at vec) [3]uint8 {
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := l.at(near(at[0], l.ox), near(at[1], l.oy), near(at[2], l.oz))
	return lightOf(max(k.sky, hollowDark), sunlit(l.w, at), facing(s.normal), at[0], at[2])
}
