// Package atlas builds the block texture atlas: one image holding every
// 32×32 block texture, and the texture coordinates of each tile in it.
//
// The textures are generated in code, so the game ships with no image files.
package atlas

import (
	"image"
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// TileSize is the width and height of one block texture, in pixels.
	TileSize = 32
	// tilesPerRow is the number of tiles along each side of the atlas:
	// enough for world.TileTotal, the custom blocks' tiles included (#297).
	tilesPerRow = 75
	// Size is the width and height of the atlas image, in pixels.
	Size = TileSize * tilesPerRow
	// inset pulls texture coordinates in from the tile edge, in pixels, so a
	// face never samples its neighbour in the atlas.
	inset = 0.02
	// MaxMipLevel is the smallest mipmap that still keeps tiles apart: at this
	// level each tile is one pixel. Smaller levels blend neighbouring tiles
	// together, so a renderer must not sample past it.
	MaxMipLevel = 5
)

// origin returns the top-left pixel of a tile. A tile outside the defined
// set maps to TileMissing.
func origin(t world.Tile) (x, y int) {
	if t >= world.TileTotal {
		t = world.TileMissing
	}
	return int(t) % tilesPerRow * TileSize, int(t) / tilesPerRow * TileSize
}

// UV returns the texture coordinates of a tile: (u0, v0) is its top-left
// corner and (u1, v1) its bottom-right, with v growing downwards.
func UV(t world.Tile) (u0, v0, u1, v1 float32) {
	x, y := origin(t)
	return (float32(x) + inset) / Size, (float32(y) + inset) / Size,
		(float32(x+TileSize) - inset) / Size, (float32(y+TileSize) - inset) / Size
}

type rgb struct{ r, g, b float64 }

func (c rgb) scale(s float64) rgb { return rgb{c.r * s, c.g * s, c.b * s} }

func hash(x, y, seed int) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n&0xffffff) / 16777216
}

func noise(x, y float64, seed int) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := x-xi, y-yi
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	ix, iy := int(xi), int(yi)
	a, b := hash(ix, iy, seed), hash(ix+1, iy, seed)
	c, d := hash(ix, iy+1, seed), hash(ix+1, iy+1, seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy
}

func dirt(px, py int) rgb {
	if hash(px/2, py/2, 3) > 0.92 { // pebbles
		return rgb{0.52, 0.45, 0.38}.scale(0.8 + 0.3*hash(px, py, 1))
	}
	return rgb{0.42, 0.29, 0.18}.scale(0.78 + 0.3*noise(float64(px)/4, float64(py)/4, 2) + 0.14*hash(px, py, 1))
}

func grassTop(px, py int) rgb {
	c := rgb{0.27, 0.50, 0.16}.scale(0.75 + 0.35*noise(float64(px)/5, float64(py)/5, 4) + 0.15*hash(px, py, 1))
	if hash(px, py, 5) > 0.93 { // lighter blades
		c = c.scale(1.3)
	}
	return c
}

// grassSide is dirt with a ragged strip of grass hanging over the top edge.
func grassSide(px, py int) rgb {
	depth := (9 + int(hash(px/2, 0, 6)*4)) * world.BlocksPerMetre
	if py < depth {
		return grassTop(px, py).scale(0.95 - 0.012*float64(py))
	}
	return dirt(px, py)
}

func stone(px, py int) rgb {
	c := rgb{0.5, 0.5, 0.52}.scale(0.72 + 0.35*noise(float64(px)/5, float64(py)/5, 8) + 0.1*hash(px, py, 1))
	if math.Abs(noise(float64(px)/6, float64(py)/6, 9)-0.5) < 0.03 { // cracks
		c = c.scale(0.6)
	}
	return c
}

func sand(px, py int) rgb {
	c := rgb{0.85, 0.77, 0.52}.scale(0.9 + 0.12*hash(px, py, 1))
	if hash(px, py, 10) > 0.95 {
		c = c.scale(0.8)
	}
	return c
}

func water(px, py int) rgb {
	return rgb{0.16, 0.42, 0.62}.scale(0.9 + 0.2*noise(float64(px)/7, float64(py)/3, 11) + 0.04*hash(px, py, 1))
}

// flowDown is flowing water (#388): the water with streaks that run down
// the tile. The block shader moves them along (cmd/emberkeep's flowShader),
// so they repeat every half tile down it, and the tile wraps round
// without a seam.
func flowDown(px, py int) rgb {
	streak := noise(float64(px)/2, 0.5, 13)
	wave := 0.5 + 0.5*math.Sin(2*math.Pi*(float64(py)/(TileSize/2)+hash(px/2, 0, 14)))
	return rgb{0.16, 0.42, 0.62}.scale(0.9 + 0.08*noise(float64(px)/3, 0.5, 11) + 0.3*streak*wave*wave)
}

// The other flow tiles are flowDown turned and flipped, each the way its
// streaks run.
func flowUp(px, py int) rgb    { return flowDown(px, TileSize-1-py) }
func flowRight(px, py int) rgb { return flowDown(py, px) }
func flowLeft(px, py int) rgb  { return flowDown(py, TileSize-1-px) }

func logSide(px, py int) rgb {
	return rgb{0.35, 0.24, 0.13}.scale(0.7 + 0.5*noise(float64(px)/2, float64(py)/12, 12))
}

// logTop is the cut end of a trunk: growth rings inside a ring of bark.
func logTop(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	if d > 13.5 {
		return logSide(px, py)
	}
	return rgb{0.62, 0.48, 0.28}.scale(0.8 + 0.2*math.Sin(d*1.4))
}

func leaves(px, py int) rgb {
	c := rgb{0.15, 0.42, 0.12}.scale(0.6 + 0.7*noise(float64(px)/3, float64(py)/3, 13) + 0.1*hash(px, py, 1))
	if hash(px/2, py/2, 14) > 0.8 { // dark gaps between the leaves
		c = c.scale(0.45)
	}
	return c
}

// missing is a magenta and black checker, so an undefined block is obvious.
// planks are four boards across the tile, each with its own shade and grain,
// and a dark seam between them. Every other board has a joint part way along.
func planks(px, py int) rgb {
	board := py / 8
	c := rgb{0.66, 0.48, 0.27}.scale(0.82 + 0.2*hash(board, 0, 20) + 0.14*noise(float64(px)/9, float64(py)/1.5, 21))
	joint := 5 + int(hash(board, 1, 20)*22)
	if py%8 == 7 || (board%2 == 1 && px == joint) {
		c = c.scale(0.55)
	}
	return c
}

// brick is cut stone in courses eight pixels high, each course shifted half a
// brick from the one below, with pale mortar between.
func brick(px, py int) rgb {
	course := py / 8
	x := (px + course%2*8) % 16
	if py%8 == 7 || x == 15 {
		return rgb{0.62, 0.61, 0.58}.scale(0.9 + 0.1*hash(px, py, 22))
	}
	stone := (px + course%2*8) / 16 % 2
	return rgb{0.46, 0.45, 0.47}.scale(0.8 + 0.22*hash(stone, course, 23) + 0.12*noise(float64(px)/3, float64(py)/3, 24))
}

// emberOre is dark stone with glowing veins and flecks of ember.
func emberOre(px, py int) rgb {
	c := stone(px, py).scale(0.7)
	vein := math.Abs(noise(float64(px)/5, float64(py)/5, 21) - 0.5)
	switch {
	case vein < 0.05 || hash(px/3, py/3, 22) > 0.9:
		heat := 0.85 + 0.15*hash(px, py, 23)
		c = rgb{1.0, 0.62, 0.22}.scale(heat)
	case vein < 0.09:
		c = rgb{0.75, 0.36, 0.14}
	}
	return c
}

// flame is a warm fire colour: white-gold at heat 1, deep orange at 0.
func flame(heat float64) rgb {
	heat = math.Min(1, math.Max(0, heat))
	return rgb{1.0, 0.45 + 0.5*heat, 0.12 + 0.6*heat*heat}
}

// torch is a torch's side (#400): a wooden stick up the middle of the
// tile, where world.Torch's shape is, with its flame at the top. Only the
// middle shows on the block; the rest is the stick's wood so the smallest
// mipmaps stay brown.
func torch(px, py int) rgb {
	if py < 12 {
		mid := 1 - math.Abs(float64(px)-15.5)/4
		return flame(0.35 + 0.5*mid + 0.25*float64(12-py)/12 - 0.2*hash(px, py, 40))
	}
	return rgb{0.45, 0.30, 0.16}.scale(0.8 + 0.25*noise(float64(px)/2, float64(py)/5, 41))
}

// torchTop is the top of a torch's flame: brightest in the middle.
func torchTop(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	return flame(1 - d/14 - 0.15*hash(px, py, 42))
}

// lantern is a lantern's side: a dark iron frame round warm glass, with a
// handle above it, laid where world.Lantern's shape is.
func lantern(px, py int) rgb {
	iron := rgb{0.20, 0.19, 0.21}.scale(0.85 + 0.3*hash(px, py, 43))
	if py < 10 || py > 29 || px < 10 || px > 21 || px == 15 || px == 16 {
		return iron
	}
	mid := 1 - math.Hypot(float64(px)-15.5, float64(py)-19.5)/10
	return flame(0.45 + 0.5*mid)
}

// lanternTop is a lantern's lid and base: iron.
func lanternTop(px, py int) rgb {
	return rgb{0.22, 0.21, 0.23}.scale(0.8 + 0.3*hash(px, py, 44))
}

// litWindow is stone round four warm panes of glass, as a window with a
// fire behind it looks at night (#400).
func litWindow(px, py int) rgb {
	inPane := func(p int) bool { return p >= 5 && p <= 26 && p != 15 && p != 16 }
	if !inPane(px) || !inPane(py) {
		return stone(px, py).scale(0.85)
	}
	glow := 0.55 + 0.3*(1-math.Abs(float64(py)-16)/12) + 0.1*hash(px/3, py/3, 45)
	return flame(glow)
}

// embers is the burning heart of a hearth: dark coals with glowing cracks.
func embers(px, py int) rgb {
	crack := math.Abs(noise(float64(px)/4, float64(py)/4, 46) - 0.5)
	if crack < 0.08 {
		return flame(0.5 - crack*4 + 0.2*hash(px, py, 47))
	}
	return rgb{0.16, 0.10, 0.08}.scale(0.7 + 0.6*hash(px/2, py/2, 48))
}

// ashlar is one face of the giants' cut stone in a colour: dark grey
// stones in courses, two to a course and four courses to a block, each
// course set half a stone over, each stone its own shade, with dark mortar
// between them, chisel-dressed faces and edges a little worn. The shades
// of the stones give the walls their variety with no change of block.
func ashlar(base rgb, seed int) func(px, py int) rgb {
	const w, h = TileSize / 2, TileSize / 4 // a stone's size in pixels
	return func(px, py int) rgb {
		row := py / h
		sx := (px + row%2*w/2) % TileSize
		col := sx / w
		if py%h == 0 || sx%w == 0 {
			return rgb{0.16, 0.16, 0.17}.scale(0.85 + 0.2*hash(px, py, seed))
		}
		tone := 0.72 + 0.5*hash(col+row*7, row, seed+4) // each stone its shade
		c := base.scale(tone * (0.9 + 0.14*noise(float64(px)/5, float64(py)/5, seed+1) + 0.06*hash(px, py, seed+2)))
		if py%h == 1 || sx%w == 1 {
			c = c.scale(1.12) // the stone's worn top and left edges catch the light
		} else if py%h == h-1 || sx%w == w-1 {
			c = c.scale(0.78) // and its lower and right edges are in shadow
		}
		if (px+py*3)%11 == 0 && hash(px/3, py, seed+3) > 0.6 {
			c = c.scale(0.88) // chisel marks
		}
		return c
	}
}

var (
	keepStone     = ashlar(rgb{0.38, 0.38, 0.40}, 60)
	keepStonePale = ashlar(rgb{0.53, 0.52, 0.51}, 64)
	keepStoneDark = ashlar(rgb{0.25, 0.25, 0.27}, 68)
)

// slate is a roof of dark grey-blue slates, overlapping in rows four
// pixels high, each row shifted half a slate.
func slate(px, py int) rgb {
	row := py / 4
	x := (px + row%2*4) % 8
	c := rgb{0.24, 0.26, 0.31}.scale(0.8 + 0.3*hash((px+row%2*4)/8, row, 70) + 0.08*hash(px, py, 71))
	if py%4 == 3 || x == 7 {
		c = c.scale(0.55)
	}
	return c
}

// roofTile is a roof of curved red clay tiles in rows, the colour of
// embers, each tile lighter along its crown.
func roofTile(px, py int) rgb {
	row := py / 6
	x := (px + row%2*4) % 8
	crown := 1 - math.Abs(float64(x)-3.5)/4
	c := rgb{0.62, 0.20, 0.12}.scale(0.75 + 0.35*crown + 0.12*hash((px+row%2*4)/8, row, 72))
	if py%6 == 5 {
		c = c.scale(0.5)
	}
	return c
}

// ivy is keep stone grown over with ivy: leaves of two greens with
// gaps where the stone shows.
func ivy(px, py int) rgb {
	leaf := noise(float64(px)/3, float64(py)/3, 74)
	if leaf < 0.38 {
		return keepStone(px, py)
	}
	c := rgb{0.14, 0.27, 0.10}.scale(0.6 + 0.6*leaf + 0.1*hash(px, py, 75))
	if hash(px/2, py/2, 76) > 0.85 {
		c = rgb{0.24, 0.38, 0.14}.scale(0.9 + 0.2*hash(px, py, 77))
	}
	return c
}

// iron is the dark iron of the gates' bars and the braziers: bars across
// a black gap, with rivets where they cross.
func iron(px, py int) rgb {
	barX, barY := px%8 < 3, py%8 < 3
	c := rgb{0.17, 0.17, 0.19}.scale(0.8 + 0.3*noise(float64(px)/4, float64(py)/4, 78))
	switch {
	case barX && barY:
		return c.scale(1.5)
	case barX || barY:
		return c.scale(1.2)
	}
	return rgb{0.05, 0.05, 0.06}
}

// banner is the Keep's cloth: deep ember red, with a gold stripe down
// each side and a fold shading across it.
func banner(px, py int) rgb {
	if px < 3 || px > TileSize-4 {
		return rgb{0.86, 0.66, 0.24}.scale(0.85 + 0.2*hash(px, py, 79))
	}
	fold := 0.85 + 0.15*math.Sin(float64(px)/TileSize*2*math.Pi*1.5)
	return rgb{0.58, 0.12, 0.10}.scale(fold + 0.06*hash(px, py, 80))
}

// cragRock is the Crag's cliff: rough grey-brown rock with layers across
// it and dark cracks.
func cragRock(px, py int) rgb {
	layer := noise(float64(px)/14, float64(py)/3, 81)
	c := rgb{0.48, 0.45, 0.42}.scale(0.7 + 0.35*layer + 0.12*hash(px, py, 82))
	if math.Abs(noise(float64(px)/5, float64(py)/7, 83)-0.5) < 0.035 {
		c = c.scale(0.5)
	}
	return c
}

// cragRockDark is the Crag's deeper rock, in its darker bands.
func cragRockDark(px, py int) rgb { return cragRock(px+11, py+7).scale(0.68) }

// flagstone is a floor of big worn flags of keep stone, with dark joints
// between them in a broken pattern.
func flagstone(px, py int) rgb {
	cx, cy := px/16, py/16
	if (cx+cy)%2 == 1 {
		cy = (py + 8) / 16
	}
	joint := px%16 == 0 || (cx+py/16)%2 == 0 && py%16 == 0 || (cx+py/16)%2 == 1 && (py+8)%16 == 0
	c := rgb{0.60, 0.57, 0.52}.scale(0.82 + 0.16*hash(cx, cy, 84) + 0.1*noise(float64(px)/4, float64(py)/4, 85))
	if joint {
		c = c.scale(0.58)
	}
	return c
}

// plaster is the cream daub between a timber-frame house's beams, a
// little uneven and stained at the foot.
func plaster(px, py int) rgb {
	c := rgb{0.86, 0.80, 0.66}.scale(0.88 + 0.1*noise(float64(px)/6, float64(py)/6, 86) + 0.05*hash(px, py, 87))
	if py > TileSize-5 {
		c = c.scale(0.9)
	}
	return c
}

// timber is a dark oak beam along its length, with grain down it and a
// dark edge each side.
func timber(px, py int) rgb {
	c := rgb{0.30, 0.19, 0.11}.scale(0.75 + 0.35*noise(float64(px)/1.5, float64(py)/10, 88))
	if px < 2 || px > TileSize-3 {
		c = c.scale(0.6)
	}
	return c
}

// timberEnd is a beam's cut end: tight rings in dark oak.
func timberEnd(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	return rgb{0.42, 0.28, 0.16}.scale(0.75 + 0.2*math.Sin(d*1.8) + 0.05*hash(px, py, 89))
}

// crate is a wooden crate's side: boards in a frame of darker battens,
// with a brace across from corner to corner.
func crate(px, py int) rgb {
	c := planks(px, py)
	frame := px < 4 || px > TileSize-5 || py < 4 || py > TileSize-5
	brace := abs(px-py) < 3
	switch {
	case frame:
		c = rgb{0.45, 0.31, 0.17}.scale(0.85 + 0.2*hash(px/4, py, 90))
		if px == 0 || py == 0 || px == TileSize-1 || py == TileSize-1 {
			c = c.scale(0.6)
		}
	case brace:
		c = rgb{0.50, 0.35, 0.19}.scale(0.85 + 0.2*hash(px, py/4, 91))
	}
	return c
}

// barrel is a barrel's side: upright staves with two iron hoops round
// them.
func barrel(px, py int) rgb {
	stave := px / 6
	c := rgb{0.52, 0.34, 0.18}.scale(0.8 + 0.25*hash(stave, 0, 92) + 0.1*noise(float64(px)/2, float64(py)/8, 93))
	if px%6 == 5 {
		c = c.scale(0.6)
	}
	if py >= 5 && py <= 7 || py >= 24 && py <= 26 {
		c = rgb{0.22, 0.22, 0.24}.scale(0.85 + 0.3*hash(px, py, 94))
	}
	return c
}

// barrelTop is a barrel's lid: boards in a ring of iron.
func barrelTop(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	if d > 13.5 {
		return rgb{0.22, 0.22, 0.24}.scale(0.85 + 0.3*hash(px, py, 95))
	}
	return planks(py, px).scale(0.95)
}

// chest is a chest's side: dark boards, iron bands at the corners and
// across, and a gold lock in the middle near the top.
func chest(px, py int) rgb {
	c := planks(px, py).scale(0.7)
	switch {
	case px >= 13 && px <= 18 && py >= 9 && py <= 16:
		c = rgb{0.86, 0.66, 0.24}.scale(0.8 + 0.3*hash(px, py, 96))
		if px == 15 && py >= 11 && py <= 13 {
			c = rgb{0.1, 0.08, 0.05}
		}
	case px < 3 || px > TileSize-4 || py >= 10 && py <= 12 || py < 2 || py > TileSize-3:
		c = rgb{0.20, 0.20, 0.22}.scale(0.85 + 0.3*hash(px, py, 97))
	}
	return c
}

// chestTop is a chest's lid: dark boards banded with iron.
func chestTop(px, py int) rgb {
	c := planks(py, px).scale(0.7)
	if py < 3 || py > TileSize-4 || px < 3 || px > TileSize-4 || px >= 14 && px <= 17 {
		c = rgb{0.20, 0.20, 0.22}.scale(0.85 + 0.3*hash(px, py, 98))
	}
	return c
}

// ironBars is the bars' metal: dark iron, a little rusty.
func ironBars(px, py int) rgb {
	c := rgb{0.20, 0.20, 0.22}.scale(0.8 + 0.4*noise(float64(px)/3, float64(py)/3, 99))
	if hash(px/2, py/2, 100) > 0.85 {
		c = rgb{0.36, 0.22, 0.14}.scale(0.9 + 0.2*hash(px, py, 101)) // rust
	}
	return c
}

// mossStone is the darker keep stone of the Keep's insides, grown over
// with moss in its joints and in patches over its faces.
func mossStone(px, py int) rgb {
	c := keepStoneDark(px, py)
	moss := noise(float64(px)/5, float64(py)/5, 102)
	joint := py%(TileSize/4) <= 1 || (px+py/(TileSize/4)%2*TileSize/4)%(TileSize/2) <= 1
	if moss > 0.62 || joint && moss > 0.42 {
		c = rgb{0.20, 0.30, 0.12}.scale(0.6 + 0.6*moss + 0.12*hash(px, py, 103))
	}
	return c
}

// bannerBlue is the Hearthyard's cloth: deep blue, with a gold stripe
// down each side, a gold ember in its middle and a fold shading across it.
func bannerBlue(px, py int) rgb {
	if px < 3 || px > TileSize-4 {
		return rgb{0.86, 0.66, 0.24}.scale(0.85 + 0.2*hash(px, py, 104))
	}
	dx, dy := float64(px)-15.5, float64(py)-15.5
	if math.Abs(dx)+math.Abs(dy)*0.6 < 5 {
		return rgb{0.92, 0.72, 0.28}.scale(0.9 + 0.15*hash(px, py, 105))
	}
	fold := 0.85 + 0.15*math.Sin(float64(px)/TileSize*2*math.Pi*1.5)
	return rgb{0.14, 0.24, 0.52}.scale(fold + 0.06*hash(px, py, 106))
}

// bookshelf is a giant's bookshelf: two shelves of books of many colours
// and heights between dark boards.
func bookshelf(px, py int) rgb {
	if py%16 >= 14 || px < 2 || px > TileSize-3 {
		return rgb{0.36, 0.24, 0.13}.scale(0.8 + 0.2*hash(px, py, 107))
	}
	book := px / 3
	shelf := py / 16
	top := 2 + int(hash(book, shelf, 108)*5)
	if py%16 < top {
		return rgb{0.10, 0.07, 0.05}
	}
	colours := []rgb{{0.50, 0.14, 0.12}, {0.16, 0.30, 0.48}, {0.22, 0.40, 0.20}, {0.55, 0.42, 0.20}, {0.38, 0.22, 0.36}}
	c := colours[int(hash(book, shelf, 109)*float64(len(colours)))%len(colours)]
	c = c.scale(0.75 + 0.3*hash(book, shelf, 110))
	if px%3 == 2 {
		c = c.scale(0.6)
	}
	return c
}

// stainedGlass is the Great Hall's glass: panes of ember red, gold and
// deep blue in dark lead, lit from behind.
func stainedGlass(px, py int) rgb {
	if px%8 == 0 || py%8 == 0 {
		return rgb{0.10, 0.09, 0.08}
	}
	colours := []rgb{{0.95, 0.42, 0.18}, {0.98, 0.78, 0.32}, {0.30, 0.45, 0.90}, {0.86, 0.26, 0.20}}
	c := colours[int(hash(px/8, py/8, 111)*float64(len(colours)))%len(colours)]
	return c.scale(0.85 + 0.2*noise(float64(px)/3, float64(py)/3, 112))
}

// crackedStone is keep stone split by dark cracks that zig-zag from
// corner to corner, a little paler where the stone has worked loose: the
// tell of a wall that can be pushed open.
func crackedStone(px, py int) rgb {
	c := keepStone(px, py)
	for _, k := range [][4]int{{2, 3, 29, 27}, {30, 4, 6, 30}, {16, 0, 13, 15}} {
		// The crack's line from (k0, k1) to (k2, k3), bent by noise.
		t := float64(py-k[1]) / float64(k[3]-k[1])
		if t < 0 || t > 1 {
			continue
		}
		x := float64(k[0]) + t*float64(k[2]-k[0]) + 3*(noise(t*4, float64(k[0]), 113)-0.5)
		if d := math.Abs(float64(px) - x); d < 1 {
			return rgb{0.07, 0.07, 0.08}
		} else if d < 2.2 {
			c = c.scale(1.18)
		}
	}
	return c
}

// lever is a lever's iron, with a red knob at the top of the tile.
func lever(px, py int) rgb {
	if py < 8 {
		return rgb{0.70, 0.16, 0.12}.scale(0.85 + 0.3*hash(px, py, 114))
	}
	return rgb{0.22, 0.21, 0.23}.scale(0.8 + 0.3*hash(px, py, 115))
}

// leverPulled is a pulled lever: its iron warm and its knob glowing gold.
func leverPulled(px, py int) rgb {
	if py < 8 || px > 23 {
		return rgb{0.98, 0.80, 0.34}.scale(0.9 + 0.15*hash(px, py, 116))
	}
	return rgb{0.30, 0.26, 0.22}.scale(0.8 + 0.3*hash(px, py, 117))
}

// goldKey is a key's bright gold, with a shine.
func goldKey(px, py int) rgb {
	shine := 0.85 + 0.3*noise(float64(px)/3, float64(py)/3, 118)
	if (px+py)%11 == 0 {
		shine = 1.25
	}
	return rgb{0.95, 0.74, 0.26}.scale(shine)
}

// goldLock is a gold lock plate on iron, a dark keyhole in its middle.
func goldLock(px, py int) rgb {
	if px < 4 || px > TileSize-5 || py < 4 || py > TileSize-5 {
		return ironBars(px, py)
	}
	if math.Hypot(float64(px)-15.5, float64(py)-12.5) < 3 || px >= 14 && px <= 17 && py >= 12 && py <= 21 {
		return rgb{0.06, 0.05, 0.04}
	}
	return goldKey(px, py).scale(0.9)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func missing(px, py int) rgb {
	if (px/8+py/8)%2 == 0 {
		return rgb{1, 0, 1}
	}
	return rgb{0, 0, 0}
}

var painters = [world.TileCount]func(px, py int) rgb{
	world.TileMissing:    missing,
	world.TileGrassTop:   grassTop,
	world.TileGrassSide:  grassSide,
	world.TileDirt:       dirt,
	world.TileStone:      stone,
	world.TileSand:       sand,
	world.TileWater:      water,
	world.TileLogSide:    logSide,
	world.TileLogTop:     logTop,
	world.TileLeaves:     leaves,
	world.TilePlanks:     planks,
	world.TileBrick:      brick,
	world.TileEmberOre:   emberOre,
	world.TileFlowDown:   flowDown,
	world.TileFlowUp:     flowUp,
	world.TileFlowRight:  flowRight,
	world.TileFlowLeft:   flowLeft,
	world.TileTorch:      torch,
	world.TileTorchTop:   torchTop,
	world.TileLantern:    lantern,
	world.TileLanternTop: lanternTop,
	world.TileLitWindow:  litWindow,
	world.TileEmbers:     embers,
	// The Keep's blocks (#420).
	world.TileKeepStone:     keepStone,
	world.TileKeepStonePale: keepStonePale,
	world.TileKeepStoneDark: keepStoneDark,
	world.TileSlate:         slate,
	world.TileRoofTile:      roofTile,
	world.TileIvy:           ivy,
	world.TileIron:          iron,
	world.TileBanner:        banner,
	world.TileCragRock:      cragRock,
	world.TileCragRockDark:  cragRockDark,
	world.TileFlagstone:     flagstone,
	// The Hearthyard's and the insides' blocks (#429).
	world.TilePlaster:      plaster,
	world.TileTimber:       timber,
	world.TileTimberEnd:    timberEnd,
	world.TileCrate:        crate,
	world.TileBarrel:       barrel,
	world.TileBarrelTop:    barrelTop,
	world.TileChest:        chest,
	world.TileChestTop:     chestTop,
	world.TileIronBars:     ironBars,
	world.TileMossStone:    mossStone,
	world.TileBannerBlue:   bannerBlue,
	world.TileBookshelf:    bookshelf,
	world.TileStainedGlass: stainedGlass,
	// The Keep's secrets (K8).
	world.TileCrackedStone: crackedStone,
	world.TileLever:        lever,
	world.TileLeverPulled:  leverPulled,
	world.TileGoldKey:      goldKey,
	world.TileGoldLock:     goldLock,

	world.TilePeat:          peat,
	world.TilePeatMoss:      peatMoss,
	world.TilePeatMossSide:  peatMossSide,
	world.TileSwampSlate:    swampSlate,
	world.TileBogPool:       bogPool,
	world.TileCypressLog:    cypressLog,
	world.TileCypressTop:    cypressTop,
	world.TileCypressLeaves: cypressLeaves,
	world.TileHangingVine:   hangingVine,
	world.TileBogPlanks:     bogPlanks,
	world.TileBogLantern:    bogLantern,
	world.TileGlowCapTeal:   glowCap(rgb{0.16, 0.78, 0.70}, 107),
	world.TileGlowCapLime:   glowCap(rgb{0.68, 0.93, 0.36}, 109),
	world.TileGlowStem:      glowStem,
	world.TileGlowShrooms:   glowShrooms,
	world.TileLilyPad:       lilyPad,

	world.TileClover:        clover,
	world.TileCloverSide:    cloverSide,
	world.TileMeadowGrass:   meadowGrass,
	world.TileFlowerGold:    wildflower(rgb{0.98, 0.86, 0.36}, 8),
	world.TileFlowerGoldTop: wildflower(rgb{0.98, 0.86, 0.36}, TileSize),
	world.TileFlowerPink:    wildflower(rgb{0.96, 0.55, 0.76}, 4),
	world.TileFlowerPinkTop: wildflower(rgb{0.96, 0.55, 0.76}, TileSize),
	world.TileFlowerBlue:    wildflower(rgb{0.50, 0.62, 0.98}, 12),
	world.TileFlowerBlueTop: wildflower(rgb{0.50, 0.62, 0.98}, TileSize),
	world.TileReeds:         reeds,
	world.TileGlassAqua:     paleGlass(rgb{0.50, 0.88, 0.90}),
	world.TileGlassLavender: paleGlass(rgb{0.76, 0.66, 0.96}),
	world.TileGlassGold:     paleGlass(rgb{0.98, 0.92, 0.62}),

	world.TileCragEarth:       cragEarth,
	world.TileTerracotta:      strata(terracottaMid, 170),
	world.TileTerracottaPale:  strata(rgb{0.665, 0.470, 0.375}, 175),
	world.TileTerracottaDark:  strata(terracottaMid.scale(0.72), 180),
	world.TileCragScree:       cragScree,
	world.TileQuarrySlate:     quarrySlate,
	world.TileQuarrySlateDark: quarrySlateDark,
	world.TileCrystalVein:     crystalVein,
	world.TileCyanCrystal:     crystal,
	world.TileCrystalShards:   crystalShards,
	world.TileScrapMetal:      scrapMetal,
	world.TileScrapPlate:      scrapPlate,
	world.TileTentHide:        tentHide(rgb{0.54, 0.47, 0.36}, 161),
	world.TileTentHideDark:    tentHide(rgb{0.36, 0.35, 0.31}, 163),
	world.TileGoblinEmbers:    goblinEmbers,
	world.TileCragScrub:       cragScrub,
	world.TileStakeTip:        stakeTip,

	world.TileAmberLitter:       amberLitter,
	world.TileAmberMoss:         amberMoss,
	world.TileAmberEarth:        amberEarth,
	world.TileAmberBark:         amberBark,
	world.TileAmberBarkTop:      amberBarkTop,
	world.TileAmberLeavesGold:   amberLeaves(amberGold, 200),
	world.TileAmberLeavesHoney:  amberLeaves(amberHoney, 203),
	world.TileAmberLeavesRusset: amberLeaves(amberRusset, 206),
	world.TileShrineStone:       shrineStone,
	world.TileShrineRune:        shrineRune,
	world.TileBridgeStone:       bridgeStone,
	world.TileLanternCap:        lanternCap,
	world.TileLanternGill:       lanternGill,
	world.TileLanternShrooms:    lanternShrooms,
	world.TileLeafPile:          leafPile,
	world.TileAmberFern:         amberFern,

	world.TileBasalt:            basaltTile(basaltMid, 190),
	world.TileBasaltPale:        basaltTile(basaltMid.scale(1.38), 193),
	world.TileAshEarth:          ashEarth,
	world.TileMountainBrick:     mountainBrick,
	world.TileMountainBrickWorn: mountainBrickWorn,
	world.TileCourtPaving:       courtPaving,
	world.TileDragonScale:       dragonScale,
	world.TileDragonHorn:        dragonHorn,
	world.TileDragonEye:         dragonEye,
	world.TileEmberVent:         emberVent,
	world.TileEmberCrack:        emberCrack,
	world.TileFireBowl:          fireBowl,
	world.TileSummitDoor:        summitDoor,
	world.TileAshTuft:           ashTuft,
}

func channel(v float64) uint8 {
	return uint8(math.Min(1, math.Max(0, v))*255 + 0.5)
}

// filler is the colour of atlas cells that hold no tile. No face ever shows
// it, but the smallest mipmaps average the whole atlas, so it is a muted
// ground colour and not something loud.
func filler(px, py int) rgb { return rgb{0.36, 0.38, 0.30} }

// painter gives the painter of a tile. An exposed tile (world.Tile.MadeFrom)
// is the tile it is made from, each channel times 1 + its share in shares:
// less than 0 darker, more than 0 lighter.
func painter(t world.Tile, shares map[world.Tile]float64) func(px, py int) rgb {
	if from, ok := t.MadeFrom(); ok {
		base, s := painter(from, nil), 1+shares[t]
		return func(px, py int) rgb { return base(px, py).scale(s) }
	}
	if int(t) < len(painters) && painters[t] != nil {
		return painters[t]
	}
	return missing
}

// Image paints the atlas. shares says how much darker (less than 0) or
// lighter (more than 0) each exposed tile is than the tile it is made
// from, as a share: -0.12 is 12% darker. A tile it does not name is the
// same as the tile it is made from. A tile with no painter gets the
// missing pattern; cells past the last tile get the filler colour.
func Image(shares map[world.Tile]float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Size, Size))
	for cell := 0; cell < tilesPerRow*tilesPerRow; cell++ {
		paint := filler
		switch {
		case cell < int(world.TileCount):
			paint = painter(world.Tile(cell), shares)
		case cell < int(world.TileTotal):
			paint = unpainted // a custom block not painted yet
		}
		ox, oy := cell%tilesPerRow*TileSize, cell/tilesPerRow*TileSize
		for py := 0; py < TileSize; py++ {
			for px := 0; px < TileSize; px++ {
				c := paint(px, py)
				img.SetRGBA(ox+px, oy+py, color.RGBA{channel(c.r), channel(c.g), channel(c.b), 255})
			}
		}
	}
	return img
}

// unpainted is the look of a custom block before its owner paints it (or
// before its tiles arrive): a pale canvas with a darker edge.
func unpainted(px, py int) rgb {
	if px == 0 || py == 0 || px == TileSize-1 || py == TileSize-1 {
		return rgb{0.55, 0.52, 0.48}
	}
	return rgb{0.86, 0.84, 0.80}
}

// averages holds each tile's mean colour, worked out once.
var averages = func() (out [world.TileCount]color.RGBA) {
	for t := range out {
		paint := painter(world.Tile(t), nil)
		var sum rgb
		for py := 0; py < TileSize; py++ {
			for px := 0; px < TileSize; px++ {
				c := paint(px, py)
				sum = rgb{sum.r + c.r, sum.g + c.g, sum.b + c.b}
			}
		}
		n := float64(TileSize * TileSize)
		out[t] = color.RGBA{channel(sum.r / n), channel(sum.g / n), channel(sum.b / n), 255}
	}
	return out
}()

// Average gives the mean colour of a tile: the colour a small piece of
// that block shows from afar, such as debris thrown from a hit.
func Average(t world.Tile) color.RGBA {
	if int(t) >= len(averages) {
		return averages[world.TileMissing]
	}
	return averages[t]
}

// PaintTile writes one tile into an atlas image that Image painted: a
// custom block's face (#297), TileSize by TileSize pixels as rows of RGBA
// bytes, or nil for the unpainted look. A tile that is not custom, or
// pixels of the wrong length, change nothing.
func PaintTile(img *image.RGBA, t world.Tile, pixels []byte) {
	if t < world.TileCount || t >= world.TileTotal || (pixels != nil && len(pixels) != TileSize*TileSize*4) {
		return
	}
	ox, oy := origin(t)
	for py := 0; py < TileSize; py++ {
		row := img.Pix[img.PixOffset(ox, oy+py):]
		if pixels != nil {
			copy(row[:TileSize*4], pixels[py*TileSize*4:(py+1)*TileSize*4])
			continue
		}
		for px := 0; px < TileSize; px++ {
			c := unpainted(px, py)
			copy(row[px*4:], []byte{channel(c.r), channel(c.g), channel(c.b), 255})
		}
	}
}

// TilePixels gives one tile of an atlas image as TileSize by TileSize
// pixels, rows of RGBA bytes: what PaintTile takes, and what the block
// painter starts from.
func TilePixels(img *image.RGBA, t world.Tile) []byte {
	ox, oy := origin(t)
	out := make([]byte, 0, TileSize*TileSize*4)
	for py := 0; py < TileSize; py++ {
		i := img.PixOffset(ox, oy+py)
		out = append(out, img.Pix[i:i+TileSize*4]...)
	}
	return out
}
