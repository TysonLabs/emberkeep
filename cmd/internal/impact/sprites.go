package impact

import (
	"image"
	"image/color"
	"math"
	"sync"
)

// The pictures of the ability effects (#354): a small pixel-art sheet,
// made here in code and drawn white, so each emitter's colours from
// abilities.json tint it. It is Emberkeep's own: soft dots, embers, star
// glints, rings, tongues of flame and runes, nothing taken from another
// game. A soft glow picture, made the same way, is drawn smooth for the
// halos, the ribbons' soft edges and the sparks.

// The sprites, by the name abilities.json gives them.
const (
	SpriteDot      = "dot"       // a soft round dot
	SpriteEmber    = "ember"     // a bright speck with a short cross, 2 frames
	SpriteStar     = "star"      // a four-pointed glint, 2 frames
	SpriteRing     = "ring"      // a thin ring
	SpriteRune     = "rune"      // a rune in a ring, 3 frames
	SpriteFlame    = "flame"     // a tongue of flame, taller than wide, 4 frames
	SpriteRuneRing = "rune_ring" // a circle of runes, for the ground under an area
	// Each weapon's own shape of light at a hit (#479, beats.json).
	SpritePlate  = "plate"  // a square plate: the Sword & Shield's
	SpriteStreak = "streak" // a thin falling line: the Bow's
	SpriteCurl   = "curl"   // a curl of smoke: the Ember Censer's
)

// SpriteNames are the sprites an emitter may name.
var SpriteNames = []string{SpriteDot, SpriteEmber, SpriteStar, SpriteRing, SpriteRune, SpriteFlame, SpriteRuneRing, SpritePlate, SpriteStreak, SpriteCurl}

// spriteSize is the size of the sheet, in pixels, each way.
const spriteSize = 128

// glowSize is the size of the glow picture, in pixels, each way.
const glowSize = 64

// spriteCell is where a frame of a sprite is on the sheet, in pixels.
type spriteCell struct{ x, y, w, h int }

// spriteCells are each sprite's frames on the sheet.
var spriteCells = map[string][]spriteCell{
	SpriteDot:      {{0, 0, 16, 16}},
	SpriteEmber:    {{16, 0, 16, 16}, {32, 0, 16, 16}},
	SpriteStar:     {{48, 0, 16, 16}, {64, 0, 16, 16}},
	SpriteRing:     {{80, 0, 16, 16}},
	SpriteRune:     {{0, 48, 16, 16}, {16, 48, 16, 16}, {32, 48, 16, 16}},
	SpriteFlame:    {{0, 16, 16, 32}, {16, 16, 16, 32}, {32, 16, 16, 32}, {48, 16, 16, 32}},
	SpriteRuneRing: {{64, 16, 64, 64}},
	SpritePlate:    {{0, 80, 16, 16}},
	SpriteStreak:   {{16, 80, 16, 16}},
	SpriteCurl:     {{32, 80, 16, 16}},
}

// defaultSprite is the sprite of each kind when its emitter names none.
// A spark and a ribbon are drawn as soft streaks, from the glow picture.
var defaultSprite = map[string]string{
	kindEmber:    SpriteEmber,
	kindMote:     SpriteDot,
	kindSparkle:  SpriteStar,
	kindFlame:    SpriteFlame,
	kindRingWave: SpriteRing,
	kindGlyph:    SpriteRune,
	kindDecal:    SpriteRuneRing,
	kindPool:     SpriteDot, // drawn with the soft glow picture instead
}

var (
	sheetOnce sync.Once
	sheet     *image.NRGBA
	glowPic   *image.NRGBA
)

// SpriteSheet gives the sheet of sprites, white with their shape in the
// opacity, made once.
func SpriteSheet() *image.NRGBA {
	sheetOnce.Do(makeSheets)
	return sheet
}

// GlowPicture gives the soft glow: white, opaque in its middle and
// fading smoothly to nothing at its edge.
func GlowPicture() *image.NRGBA {
	sheetOnce.Do(makeSheets)
	return glowPic
}

// spriteUV gives a frame of a sprite as shares of the sheet: its left,
// top, right and bottom. A frame past the last wraps round.
func spriteUV(name string, frame int) (u0, v0, u1, v1 float32) {
	cells := spriteCells[name]
	if len(cells) == 0 {
		cells = spriteCells[SpriteDot]
	}
	c := cells[((frame%len(cells))+len(cells))%len(cells)]
	s := float32(spriteSize)
	return float32(c.x) / s, float32(c.y) / s, float32(c.x+c.w) / s, float32(c.y+c.h) / s
}

// spriteFrames gives how many frames a sprite has.
func spriteFrames(name string) int { return max(1, len(spriteCells[name])) }

func makeSheets() {
	sheet = image.NewNRGBA(image.Rect(0, 0, spriteSize, spriteSize))
	put := func(c spriteCell, x, y int, a float64) {
		if x < 0 || y < 0 || x >= c.w || y >= c.h {
			return
		}
		// Pixel art: four steps of opacity, no smooth ramps.
		a = math.Round(math.Max(0, math.Min(1, a))*4) / 4
		if old := sheet.NRGBAAt(c.x+x, c.y+y).A; float64(old)/255 >= a {
			return
		}
		sheet.SetNRGBA(c.x+x, c.y+y, color.NRGBA{255, 255, 255, uint8(math.Round(255 * a))})
	}
	// dot: a round dot, solid in the middle, two softer rings out.
	dot := spriteCells[SpriteDot][0]
	for y := range 16 {
		for x := range 16 {
			d := math.Hypot(float64(x)-7.5, float64(y)-7.5)
			put(dot, x, y, 1.15-d/6.5)
		}
	}
	// ember: a 2×2 core, a short cross, a faint ring of corners; the
	// second frame's cross is shorter, so a flipbook twinkles.
	for f, arm := range []int{3, 2} {
		c := spriteCells[SpriteEmber][f]
		for y := range 16 {
			for x := range 16 {
				dx, dy := math.Abs(float64(x)-7.5), math.Abs(float64(y)-7.5)
				switch {
				case dx < 1 && dy < 1:
					put(c, x, y, 1)
				case (dx < 1 && dy < 1+float64(arm)) || (dy < 1 && dx < 1+float64(arm)):
					put(c, x, y, 0.75-0.15*math.Max(dx, dy)/float64(arm))
				case dx < 2 && dy < 2:
					put(c, x, y, 0.5)
				case math.Hypot(dx, dy) < 3.6:
					put(c, x, y, 0.25)
				}
			}
		}
	}
	// star: four long thin points and a small heart; the second frame
	// turned an eighth, so a flipbook glints.
	for f := range 2 {
		c := spriteCells[SpriteStar][f]
		turn := float64(f) * math.Pi / 4
		for y := range 16 {
			for x := range 16 {
				px, py := float64(x)-7.5, float64(y)-7.5
				rx := px*math.Cos(turn) + py*math.Sin(turn)
				ry := -px*math.Sin(turn) + py*math.Cos(turn)
				ax, ay := math.Abs(rx), math.Abs(ry)
				// A point narrows as it goes out.
				if ay < 1.2*(1-ax/8) || ax < 1.2*(1-ay/8) {
					put(c, x, y, 1-0.5*math.Max(ax, ay)/8)
				}
				if math.Hypot(px, py) < 2.2 {
					put(c, x, y, 1)
				}
			}
		}
	}
	// ring: a thin ring, a pixel and a half wide.
	ring := spriteCells[SpriteRing][0]
	for y := range 16 {
		for x := range 16 {
			d := math.Hypot(float64(x)-7.5, float64(y)-7.5)
			put(ring, x, y, 1-math.Abs(d-6)/1.4)
		}
	}
	// flame: a tongue, wide and full at its foot, thinning to a tip that
	// leans, with a brighter heart; each frame leans and lifts a little
	// differently, so a flipbook licks.
	for f := range 4 {
		c := spriteCells[SpriteFlame][f]
		lean := []float64{0, 1.2, 0.3, -1}[f]
		tall := []float64{29, 27, 30, 26}[f]
		for y := range 32 {
			up := 31 - float64(y) // 0 at the foot
			if up > tall {
				continue
			}
			h := up / tall
			half := 6.5 * math.Pow(1-h, 0.75) * (0.75 + 0.25*math.Sin(h*math.Pi*1.4+float64(f)))
			if h < 0.15 {
				half *= 0.7 + 2*h // a rounded foot
			}
			mid := 7.5 + lean*h*h*4
			for x := range 16 {
				d := math.Abs(float64(x) - mid)
				if d > half {
					continue
				}
				a := 0.5 + 0.5*(1-d/math.Max(half, 0.5))
				if h > 0.7 {
					a *= 1 - (h-0.7)/0.45
				}
				put(c, x, y, a)
			}
		}
	}
	// rune: a ring with a mark of strokes in it, a different mark each
	// frame: a fork, a hook and a cross with a bar.
	marks := [3][][4]float64{
		{{7.5, 3, 7.5, 12}, {7.5, 7, 4.5, 4}, {7.5, 7, 10.5, 4}},
		{{5, 3.5, 5, 12}, {5, 3.5, 10, 6}, {10, 6, 6, 9}},
		{{4, 7.5, 11, 7.5}, {7.5, 4, 7.5, 11}, {5, 11, 10, 11}},
	}
	for f, strokes := range marks {
		c := spriteCells[SpriteRune][f]
		for y := range 16 {
			for x := range 16 {
				px, py := float64(x), float64(y)
				d := math.Hypot(px-7.5, py-7.5)
				if math.Abs(d-7) < 0.8 {
					put(c, x, y, 1)
				}
				for _, s := range strokes {
					if segDist(px, py, s) < 0.75 {
						put(c, x, y, 1)
					}
				}
			}
		}
	}
	// rune_ring: an outer and an inner ring, and between them twelve
	// small marks, short bars and dots in turn.
	rr := spriteCells[SpriteRuneRing][0]
	for y := range 64 {
		for x := range 64 {
			px, py := float64(x)-31.5, float64(y)-31.5
			d := math.Hypot(px, py)
			if math.Abs(d-30.5) < 1 {
				put(rr, x, y, 1)
			}
			if math.Abs(d-24) < 0.6 {
				put(rr, x, y, 0.75)
			}
			a := math.Atan2(py, px)
			k := math.Round(a / (2 * math.Pi / 12))
			off := a - k*2*math.Pi/12 // radians from the nearest mark
			along := d * off          // pixels across it
			if int(k+12)%2 == 0 {
				if math.Abs(along) < 0.8 && d > 25.5 && d < 29.5 {
					put(rr, x, y, 1)
				}
			} else if math.Hypot(along, d-27.5) < 1.3 {
				put(rr, x, y, 1)
			}
		}
	}
	// plate: a square with a bright rim, a softer face and a boss in its
	// middle, its corners cut a pixel.
	plate := spriteCells[SpritePlate][0]
	for y := range 16 {
		for x := range 16 {
			dx, dy := math.Abs(float64(x)-7.5), math.Abs(float64(y)-7.5)
			switch d := math.Max(dx, dy); {
			case d > 7 || dx+dy > 13.5:
			case d > 5:
				put(plate, x, y, 1)
			case math.Hypot(dx, dy) < 2.2:
				put(plate, x, y, 1)
			default:
				put(plate, x, y, 0.5)
			}
		}
	}
	// streak: a thin line, bright at its foot and fading up, with a short
	// barb each side of its point.
	streak := spriteCells[SpriteStreak][0]
	for y := range 16 {
		for x := range 16 {
			dx := math.Abs(float64(x) - 7.5)
			switch {
			case dx < 1:
				put(streak, x, y, 0.25+0.75*float64(y)/15)
			case y >= 10 && math.Abs(dx-float64(15-y)) < 1:
				put(streak, x, y, 1)
			}
		}
	}
	// curl: a line that winds in on itself.
	curl := spriteCells[SpriteCurl][0]
	for i := range 200 {
		u := float64(i) / 199
		a := u * 3.2 * math.Pi
		r := 6.8 * (1 - 0.8*u)
		x, y := 7.5+r*math.Cos(a), 7.5+r*math.Sin(a)
		put(curl, int(math.Round(x)), int(math.Round(y)), 1)
		put(curl, int(math.Round(x+0.6)), int(math.Round(y)), 0.75)
	}
	glowPic = image.NewNRGBA(image.Rect(0, 0, glowSize, glowSize))
	for y := range glowSize {
		for x := range glowSize {
			d := math.Hypot(float64(x)-31.5, float64(y)-31.5) / 32
			a := math.Max(0, 1-d)
			a = a * a * (3 - 2*a) // smooth
			glowPic.SetNRGBA(x, y, color.NRGBA{255, 255, 255, uint8(math.Round(255 * a))})
		}
	}
}

// segDist gives how far a point is from a stroke from (s[0], s[1]) to
// (s[2], s[3]).
func segDist(px, py float64, s [4]float64) float64 {
	dx, dy := s[2]-s[0], s[3]-s[1]
	l := dx*dx + dy*dy
	t := 0.0
	if l > 0 {
		t = math.Max(0, math.Min(1, ((px-s[0])*dx+(py-s[1])*dy)/l))
	}
	return math.Hypot(px-s[0]-t*dx, py-s[1]-t*dy)
}
