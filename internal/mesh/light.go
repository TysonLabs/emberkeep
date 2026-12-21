package mesh

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// BuildLit draws the same cubes as Build, with light worked out for them: a
// sun, shadows, and less sky light in nooks. Under thick rock, as in a
// cavern, it is dark, and blocks that glow light themselves and what is
// near them (#368). All of it is worked out when a chunk is meshed, and
// stored in the vertex colours.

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
	// coverFrom is how many opaque blocks a place may have over it before
	// the light of the sky and the sun fades, and coverDark how many make
	// it dark: under a roof, a canopy or a thin ledge it stays light; deep
	// in a cavern it is dark.
	coverFrom, coverDark = 8, 24
	// caveLight is the share of the sky's light left in the dark.
	caveLight = 0.3
	// glowReach is how far, in blocks, a glowing block lights, and
	// glowMost the most light many of them give together, in red.
	glowReach, glowMost = float32(world.GlowReach), 0.75
)

// glowLight is the colour of the light of a glowing block (ember ore)
// next to it, and glowFace the colour its own faces are drawn in.
var (
	glowLight = vec{0.78, 0.44, 0.17}
	glowFace  = [3]uint8{255, 214, 170}
)

// The light BuildLit bakes into a vertex colour is in three parts, so the
// game can change it with the hour (internal/daytime, #400) and never
// mesh a chunk again for it:
//
//   - red is the sky's light (sky light, nook and darkness under rock,
//     with the land's patches), up to codeScale;
//   - green is the sun's (how squarely the face looks at it, whether it
//     is in shadow, the darkness and the patches), up to codeScale;
//   - blue is the light of glowing blocks near, as a share of glowLight
//     with its red at 1, up to 1 at 254. A blue of 255 marks a face that
//     glows itself: it is drawn as glowFace at every hour.
//
// The colour of a point is then skyLight × red + sunLight × green +
// glowLight × blue, each of the first two times the hour's share of it
// (Decode). The alpha is as before: 255, or waterAlpha on water.
const codeScale = 1.1

// selfLit is the code of a face that glows itself.
var selfLit = [3]uint8{0, 0, 255}

// code packs the three parts of a point's light.
func code(sky, sun, lamp float32) [3]uint8 {
	q := func(v, scale, top float32) uint8 { return uint8(min(max(v/scale, 0), 1)*top + 0.5) }
	return [3]uint8{q(sky, codeScale, 255), q(sun, codeScale, 255), q(lamp, 1, 254)}
}

// greySun is how much sun light goes with a share of sky light to make a
// grey: water's light is grey, as it always was (waterShade). greyLevel
// is how bright that grey is for each share of sky light.
var greySun, greyLevel = func() (float32, float32) {
	// Equal blue and red: the sky's blue over its red is made up by the
	// sun's red over its blue.
	k := (skyLight[2] - skyLight[0]) / (sunLight[0] - sunLight[2])
	var level float32
	for c := range 3 {
		level += (skyLight[c] + k*sunLight[c]) / 3
	}
	return k, level
}()

// codeGrey packs a grey light, 0 to 1, and the light of glowing blocks.
func codeGrey(v, lamp float32) [3]uint8 {
	s := v / greyLevel
	return code(s, s*greySun, lamp)
}

// LightCode gives what the game needs to read BuildLit's vertex colours
// (see code): the colours of the sky's and the sun's light at full day,
// each for a red or green of 255, and the colour of the light of glowing
// blocks for a blue of 255, and the colour of a face that glows itself.
// All are 0 to 1.
func LightCode() (sky, sun, lamp, face [3]float32) {
	for c := range 3 {
		sky[c] = skyLight[c] * codeScale
		sun[c] = sunLight[c] * codeScale
		lamp[c] = glowLight[c] / glowLight[0] * 255 / 254
		face[c] = float32(glowFace[c]) / 255
	}
	return sky, sun, lamp, face
}

// Decode gives the colour of a BuildLit vertex colour, with the sky's and
// the sun's light at the shares given, for each colour: {1, 1, 1} each
// for the full day. It does in Go what the game's block shader does.
func Decode(c [3]uint8, skyShare, sunShare [3]float32) [3]uint8 {
	if c[2] == 255 {
		return glowFace
	}
	sky, sun, lamp, _ := LightCode()
	var out [3]uint8
	for ch := range out {
		l := sky[ch]*skyShare[ch]*float32(c[0])/255 + sun[ch]*sunShare[ch]*float32(c[1])/255 + lamp[ch]*float32(c[2])/255
		out[ch] = uint8(min(max(l, 0), 1)*255 + 0.5)
	}
	return out
}

// day is the full day's shares of the sky's and the sun's light.
var day = [3]float32{1, 1, 1}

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
// blocks: 1 in the open and 0 in the shadow of the land or deep under rock.
func SunAt(w *world.World, x, y, z float64) float32 {
	bx, by, bz := int(math.Floor(x)), int(math.Ceil(y)), int(math.Floor(z))
	open := 1 - darkness(overhead(w, bx, by, bz))
	if open <= 0 {
		return 0
	}
	return open * sunlitFrom(w, vec{float32(x), float32(y), float32(z)}, 0)
}

// Darkness is how dark it is at a point in the world, in blocks, from the
// rock over it: 0 in the open, 1 deep in a cavern. It is for the view's
// fog and for things that move, so they are lit as the land is.
func Darkness(w *world.World, x, y, z float64) float32 {
	return darkness(overhead(w, int(math.Floor(x)), int(math.Ceil(y)), int(math.Floor(z))))
}

// overhead counts the opaque blocks in the column at (x, z) from height y
// up, as far as coverDark. A chunk stored as one block is counted whole.
func overhead(w *world.World, x, y, z int) int {
	x = min(max(x, 0), world.WorldSizeX-1)
	z = min(max(z, 0), world.WorldSizeZ-1)
	const n = world.ChunkSize
	count, top := 0, w.Ceiling(x, z)
	for y = max(y, 0); y < top && count < coverDark; {
		cy := y / n
		c := w.Chunk(x/n, cy, z/n)
		if c == nil {
			y = (cy + 1) * n
			continue
		}
		if b, one := c.Uniform(); one {
			if b.Opaque() {
				count += (cy+1)*n - y
			}
			y = (cy + 1) * n
			continue
		}
		if c.At(x%n, y%n, z%n).Opaque() {
			count++
		}
		y++
	}
	return min(count, coverDark)
}

// darkness is how dark a place with cover opaque blocks over it is: 0 in
// the open, 1 deep under rock.
func darkness(cover int) float32 {
	t := min(1, max(0, float32(cover-coverFrom)/(coverDark-coverFrom)))
	return t * t * (3 - 2*t)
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
	dark float32 // 0 in the open, 1 deep under rock
}

// cornerCover is how many opaque blocks are over the grid corner
// (x, y, z): the least over the four columns that meet at it, so light
// comes in where any of them is open.
func cornerCover(w *world.World, x, y, z int) int {
	least := coverDark
	for _, d := range [4][2]int{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}} {
		least = min(least, overhead(w, x+d[0], y, z+d[1]))
	}
	return least
}

// cornerOf works out the light at the grid corner (x, y, z).
func cornerOf(w *world.World, x, y, z int) corner {
	return cornerUnder(w, x, y, z, cornerCover(w, x, y, z))
}

// cornerUnder works out the light at the grid corner (x, y, z), which has
// cover opaque blocks over it.
func cornerUnder(w *world.World, x, y, z, cover int) corner {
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
	c := corner{done: true, sky: 1, dark: darkness(cover)}
	if filled > 4 {
		c.sky = 1 - cornerDark*float32(filled-4)/3
	}
	if c.dark < 1 {
		c.sun = sunlit(w, vec{float32(x), float32(y), float32(z)})
	}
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

// lightOf gives the light of a surface, packed (code): how much sky and
// sun reach it, how squarely it faces the sun (0 to 1), how dark it is
// under rock, the light of glowing blocks near it, and where it is, in
// world blocks.
func lightOf(sky, sunShare, facing, dark float32, glow vec, x, z float32) [3]uint8 {
	tone := patch(x, z)
	open, sunny := 1-dark*(1-caveLight), 1-dark
	return code(sky*open*tone, facing*sunShare*sunny*tone, glow[0]/glowLight[0])
}

func facing(n vec) float32 { return max(n[0]*sun[0]+n[1]*sun[1]+n[2]*sun[2], 0) }

// TopLight returns the colour of the light that falls on the top of the
// block at (x, y, z) at full day, where 255 is full brightness. It is for
// things that stand on the block; the game takes the hour's share of it.
func TopLight(w *world.World, x, y, z int) [3]uint8 {
	var sky, sunShare, dark float32
	for _, d := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		cx, cy, cz := x+d[0], y+1, z+d[1]
		c := cornerOf(w, cx, cy, cz)
		sky += c.sky / 4
		sunShare += c.sun / 4
		dark += c.dark / 4
	}
	return Decode(lightOf(sky, sunShare, facing(vec{0, 1, 0}), dark, vec{}, float32(x)+0.5, float32(z)+0.5), day, day)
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
	// covers holds, for each column from one before the chunk to its far
	// side, the opaque blocks over each grid height of the chunk, from oy
	// to oy+ChunkSize; worked out when first wanted.
	covers [coverColumns * coverColumns]*[cornersPerSide]uint8
	glows  []vec // the middles of the glowing blocks near enough to light the chunk
}

const (
	cornersPerSide = world.ChunkSize + 1
	coverColumns   = world.ChunkSize + 2
)

// at returns the light at a grid corner of the chunk, given in world blocks.
func (l *lighter) at(x, y, z int) *corner {
	c := &l.corners[((y-l.oy)*cornersPerSide+z-l.oz)*cornersPerSide+x-l.ox]
	if !c.done {
		least := coverDark
		for _, d := range [4][2]int{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}} {
			least = min(least, int(l.cover(x+d[0], z+d[1])[y-l.oy]))
		}
		*c = cornerUnder(l.w, x, y, z, least)
	}
	return c
}

// cover returns the opaque blocks over each grid height of the chunk in
// the column at (x, z), one before the chunk to its far side.
func (l *lighter) cover(x, z int) *[cornersPerSide]uint8 {
	i := (z-l.oz+1)*coverColumns + x - l.ox + 1
	if c := l.covers[i]; c != nil {
		return c
	}
	c := new([cornersPerSide]uint8)
	top := l.oy + world.ChunkSize
	n := overhead(l.w, x, top, z)
	c[world.ChunkSize] = uint8(n)
	for y := top - 1; y >= l.oy; y-- {
		if n < coverDark && cell(l.w, x, y, z).Opaque() {
			n++
		}
		c[y-l.oy] = uint8(n)
	}
	l.covers[i] = c
	return c
}

// findGlows notes the glowing blocks near enough to light the chunk. Only
// chunks that hold some are looked through.
func (l *lighter) findGlows(cx, cy, cz int) {
	const n = world.ChunkSize
	reach := int(math.Ceil(float64(glowReach)))
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				c := l.w.Chunk(cx+dx, cy+dy, cz+dz)
				if c == nil || c.Glowing() == 0 {
					continue
				}
				bx, by, bz := (cx+dx)*n, (cy+dy)*n, (cz+dz)*n
				for y := max(by, l.oy-reach); y < min(by+n, l.oy+n+reach); y++ {
					for z := max(bz, l.oz-reach); z < min(bz+n, l.oz+n+reach); z++ {
						for x := max(bx, l.ox-reach); x < min(bx+n, l.ox+n+reach); x++ {
							if c.At(x-bx, y-by, z-bz).Glows() {
								l.glows = append(l.glows, vec{float32(x) + 0.5, float32(y) + 0.5, float32(z) + 0.5})
							}
						}
					}
				}
			}
		}
	}
}

// glowAt is the light of the glowing blocks near a point of a face that
// looks along normal. Light falls off with distance, more on what faces
// away; the rock between does not stop it.
func (l *lighter) glowAt(p, normal vec) vec {
	var sum vec
	for _, g := range l.glows {
		d := vec{g[0] - p[0], g[1] - p[1], g[2] - p[2]}
		dist := float32(math.Sqrt(float64(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])))
		if dist >= glowReach || dist == 0 {
			continue
		}
		fall := 1 - dist/glowReach
		toward := (d[0]*normal[0] + d[1]*normal[1] + d[2]*normal[2]) / dist
		share := 0.6 * fall * fall * (0.35 + 0.65*max(toward, 0))
		for ch := range sum {
			sum[ch] += glowLight[ch] * share
		}
	}
	// Many glowing blocks together light no brighter than glowMost, and
	// keep their colour.
	if sum[0] > glowMost {
		k := glowMost / sum[0]
		sum = vec{sum[0] * k, sum[1] * k, sum[2] * k}
	}
	return sum
}

// BuildLit meshes a chunk as Build does, with light in the colours. It reads
// the world as Build does, and further: shadows look up to shadowReach
// blocks towards the sun. The same rules about reading and writing the world
// apply.
func BuildLit(w *world.World, cx, cy, cz int) *ChunkMesh {
	out := new(ChunkMesh)
	c := w.Chunk(cx, cy, cz)
	if c == nil || buried(w, cx, cy, cz) {
		return out
	}
	l := &lighter{
		w:  w,
		ox: cx * world.ChunkSize, oy: cy * world.ChunkSize, oz: cz * world.ChunkSize,
		corners: make([]corner, cornersPerSide*cornersPerSide*cornersPerSide),
	}
	l.findGlows(cx, cy, cz)
	origin := [3]int{l.ox, l.oy, l.oz}
	addParted(w, c, origin, out, l.shade, l.waterShade)
	addBlockFaces(w, c, origin, out, l.faceLight, l.waterLight)
	return out
}

// faceLight lights a whole block's face at each of its corners: cell is the
// block's place in the chunk.
func (l *lighter) faceLight(cell [3]int, s *side) [2][2][3]uint8 {
	var out [2][2][3]uint8
	if l.w.At(l.ox+cell[0], l.oy+cell[1], l.oz+cell[2]).Glows() {
		return [2][2][3]uint8{{selfLit, selfLit}, {selfLit, selfLit}}
	}
	towards := facing(s.normal)
	for r := 0; r < 2; r++ {
		for u := 0; u < 2; u++ {
			x, y, z := l.cornerAt(cell, s, r, u)
			k := l.at(x, y, z)
			var glow vec
			if len(l.glows) > 0 {
				glow = l.glowAt(vec{float32(x), float32(y), float32(z)}, s.normal)
			}
			out[r][u] = lightOf(k.sky, k.sun, towards, k.dark, glow, float32(x), float32(z))
		}
	}
	return out
}

// cornerAt is the grid corner, in world blocks, of corner (r, u) of the
// face s of the block at cell.
func (l *lighter) cornerAt(cell [3]int, s *side, r, u int) (x, y, z int) {
	// The corner's place in the block: 0 or 1 on each axis.
	var p [3]int
	for a := 0; a < 3; a++ {
		p[a] = int(0.5 + s.normal[a]*0.5 + s.right[a]*(float32(r)-0.5) + s.up[a]*(float32(u)-0.5) + 0.5)
	}
	return l.ox + cell[0] + p[0], l.oy + cell[1] + p[1], l.oz + cell[2] + p[2]
}

// waterLight lights a water face: the plain look's shade, as dark as the
// place is under rock, with the light of glowing blocks near. The shade
// is grey, packed as sky and sun light that make a grey (codeGrey).
func (l *lighter) waterLight(cell [3]int, s *side) [2][2][3]uint8 {
	var out [2][2][3]uint8
	for r := 0; r < 2; r++ {
		for u := 0; u < 2; u++ {
			x, y, z := l.cornerAt(cell, s, r, u)
			out[r][u] = l.waterShade(world.Water, world.Water.Tile(s.face), s, vec{float32(x), float32(y), float32(z)})
		}
	}
	return out
}

// waterShade lights a point on a water face, including the small faces
// revealed through a block beside the water that has lost pieces.
func (l *lighter) waterShade(_ world.BlockID, _ world.Tile, s *side, at vec) [3]uint8 {
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := l.at(near(at[0], l.ox), near(at[1], l.oy), near(at[2], l.oz))
	open := 1 - k.dark*(1-caveLight)
	var glow vec
	if len(l.glows) > 0 {
		glow = l.glowAt(at, s.normal)
	}
	return codeGrey(float32(s.shade)/255*open, glow[0]/glowLight[0])
}

// shade lights one face of a small cube of a parted block. Its sky light is
// that of the nearest corner of the block grid, so the block sits in the
// same light as its neighbours. That corner may be deep inside the block as
// it was, so the sky light has a floor: a hollow is a nook, not a buried
// place. The sun is looked for from the face itself.
func (l *lighter) shade(b world.BlockID, tile world.Tile, s *side, at vec) [3]uint8 {
	if b.Glows() && tile == b.Tile(s.face) {
		return selfLit
	}
	near := func(v float32, origin int) int {
		return min(max(int(v+0.5), origin), origin+world.ChunkSize)
	}
	k := l.at(near(at[0], l.ox), near(at[1], l.oy), near(at[2], l.oz))
	var sunShare float32
	if k.dark < 1 {
		sunShare = sunlit(l.w, at)
	}
	var glow vec
	if len(l.glows) > 0 {
		glow = l.glowAt(at, s.normal)
	}
	return lightOf(max(k.sky, hollowDark), sunShare, facing(s.normal), k.dark, glow, at[0], at[2])
}

// ToDay turns a lit mesh's codes of light (see code) into the colours of
// the full day, in place, for a tool that draws it with a shader of its
// own.
func ToDay(m *Mesh) {
	for i := 0; i+3 < len(m.Colors); i += 4 {
		c := Decode([3]uint8(m.Colors[i:i+3]), day, day)
		copy(m.Colors[i:i+3], c[:])
	}
}
