package dress

import (
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// The pictures of the great_hall recipe: the windows, the ceiling's map,
// the tapestries, the rugs. A picture is letters, one a stitch; a stitch
// is 2 x 2 small cubes (12 cm), so that a picture is whole at Coarse too.
// Each letter is a material by a greatKey; "." leaves the block as it is,
// and "_" cuts the stitch one small cube deep.

// greatKey is what each letter of a picture is made of.
type greatKey [128]detail.Material

// greatArt is a picture.
type greatArt struct {
	wide, high int
	unit       int // small cubes a stitch: 2, or 1 for a small fine one
	px         []byte
}

func greatNewArt(wide, high int, fill byte) *greatArt {
	a := &greatArt{wide: wide, high: high, unit: 2, px: make([]byte, wide*high)}
	for i := range a.px {
		a.px[i] = fill
	}
	return a
}

// greatRows makes a picture of rows of letters, the top one first.
func greatRows(rows ...string) *greatArt {
	a := greatNewArt(len(rows[0]), len(rows), '.')
	for y, r := range rows {
		copy(a.px[y*a.wide:(y+1)*a.wide], r)
	}
	return a
}

func (a *greatArt) at(x, y int) byte {
	if x < 0 || y < 0 || x >= a.wide || y >= a.high {
		return '.'
	}
	return a.px[y*a.wide+x]
}

func (a *greatArt) set(x, y int, k byte) {
	if x >= 0 && y >= 0 && x < a.wide && y < a.high {
		a.px[y*a.wide+x] = k
	}
}

// rect fills w by h stitches from the top left corner (x, y).
func (a *greatArt) rect(x, y, w, h int, k byte) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			a.set(i, j, k)
		}
	}
}

// disc fills a stepped round: every stitch whose middle is within r2
// (the doubled radius) of the doubled middle (cx2, cy2).
func (a *greatArt) disc(cx2, cy2, r2 int, k byte) {
	for y := (cy2 - r2) / 2; y <= (cy2+r2)/2; y++ {
		for x := (cx2 - r2) / 2; x <= (cx2+r2)/2; x++ {
			if dx, dy := 2*x+1-cx2, 2*y+1-cy2; dx*dx+dy*dy <= r2*r2 {
				a.set(x, y, k)
			}
		}
	}
}

// line draws a line one stitch wide from (x0, y0) to (x1, y1).
func (a *greatArt) line(x0, y0, x1, y1 int, k byte) {
	n := max(iabs(x1-x0), iabs(y1-y0), 1)
	for i := 0; i <= n; i++ {
		a.set(x0+fdiv(2*(x1-x0)*i+n, 2*n), y0+fdiv(2*(y1-y0)*i+n, 2*n), k)
	}
}

// draw lays a picture on this one with its top left corner at (x, y),
// scale stitches for each of its own: "." is not drawn.
func (a *greatArt) draw(b *greatArt, x, y, scale int) {
	for j := 0; j < b.high; j++ {
		for i := 0; i < b.wide; i++ {
			if k := b.at(i, j); k != '.' {
				a.rect(x+i*scale, y+j*scale, scale, scale, k)
			}
		}
	}
}

// flip gives the picture seen in a mirror.
func (a *greatArt) flip() *greatArt {
	out := greatNewArt(a.wide, a.high, '.')
	out.unit = a.unit
	for y := 0; y < a.high; y++ {
		for x := 0; x < a.wide; x++ {
			out.set(a.wide-1-x, y, a.at(x, y))
		}
	}
	return out
}

// dye gives the picture with letters changed: "ra" makes every r an a.
func (a *greatArt) dye(pairs ...string) *greatArt {
	var to [128]byte
	for i := range to {
		to[i] = byte(i)
	}
	for _, p := range pairs {
		to[p[0]] = p[1]
	}
	out := *a
	out.px = make([]byte, len(a.px))
	for i, k := range a.px {
		out.px[i] = to[k]
	}
	return &out
}

// lead draws a figure (every letter of b but ".") and round it a line of
// k, as the lead of a glass window holds it.
func (a *greatArt) lead(b *greatArt, k byte) {
	for y := -1; y <= b.high; y++ {
		for x := -1; x <= b.wide; x++ {
			if b.at(x, y) == '.' && (b.at(x-1, y) != '.' || b.at(x+1, y) != '.' || b.at(x, y-1) != '.' || b.at(x, y+1) != '.') {
				a.set(x, y, k)
			}
		}
	}
	a.draw(b, 0, 0, 1)
}

func (a *greatArt) String() string {
	var s strings.Builder
	for y := 0; y < a.high; y++ {
		s.Write(a.px[y*a.wide : (y+1)*a.wide])
		s.WriteByte('\n')
	}
	return s.String()
}

// greatPic is the part of a picture that one side of one block shows.
type greatPic struct {
	art  *greatArt
	key  *greatKey
	side int
	// u and v are the stitch of the picture at the block's low corner,
	// counted along the wall's axis and up (or south) from the picture's
	// low corner.
	u, v int
	deep int
}

func (p *greatPic) paint(_ *detail.Context, g *detail.Grid) {
	a := p.art
	// Seen from before it, the axis of a wall that faces east or north
	// grows to the left.
	mirror := p.side == 0 || p.side == 5
	for v := 0; v < detail.Cubes; v++ {
		for u := 0; u < detail.Cubes; u++ {
			col, row := p.u+u/a.unit, p.v+v/a.unit
			if mirror {
				col = a.wide - 1 - col
			}
			if p.side != 2 && p.side != 3 {
				row = a.high - 1 - row
			}
			k := a.at(col, row)
			if k == '.' {
				continue
			}
			if k == '_' {
				x, y, z := face(p.side, u, v, 0)
				g.Set(x, y, z, detail.Empty)
				continue
			}
			for d := 0; d < p.deep; d++ {
				x, y, z := face(p.side, u, v, d)
				g.Set(x, y, z, p.key[k])
			}
		}
	}
}

// The recipe's own materials.

func greatDefine(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "great_hall." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

func greatGlow(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "great_hall." + name, RGB: [3]uint8{r, g, b}, Glow: true})
}

var (
	greatNight     = greatDefine("night", 30, 40, 82, detail.Speckle(12))
	greatNightDeep = greatDefine("night_deep", 22, 30, 64, detail.Speckle(12))
	greatStar      = greatGlow("star", 255, 226, 140)
	greatGold      = greatDefine("gold", 214, 168, 64, detail.Speckle(12))
	greatGoldDim   = greatDefine("gold_dim", 160, 118, 42, detail.Speckle(12))
	greatOak       = greatDefine("oak", 128, 84, 46, detail.Streaks(0, 26))
	greatOakUp     = greatDefine("oak_up", 128, 84, 46, detail.Streaks(1, 26))
	greatOakDark   = greatDefine("oak_dark", 96, 60, 33, detail.Streaks(0, 26))
	greatOakDarkUp = greatDefine("oak_dark_up", 96, 60, 33, detail.Streaks(1, 26))
	greatHoney     = greatDefine("honey", 176, 124, 68, detail.Streaks(0, 22))
	greatLinen     = greatDefine("linen", 236, 226, 202, detail.Speckle(12))
	greatLinenDim  = greatDefine("linen_shade", 210, 197, 168, detail.Speckle(14))
	greatRed       = greatDefine("red", 164, 44, 38, detail.Speckle(16))
	greatRedDeep   = greatDefine("red_deep", 118, 30, 32, detail.Speckle(16))
	greatTeal      = greatDefine("teal", 46, 120, 112, detail.Speckle(16))
	greatTealPale  = greatDefine("teal_pale", 120, 178, 160, detail.Speckle(16))
	greatMustard   = greatDefine("mustard", 206, 152, 52, detail.Speckle(16))
	greatPlum      = greatDefine("plum", 106, 58, 96, detail.Speckle(16))
	greatLeaf      = greatDefine("leaf", 78, 128, 62, detail.Speckle(16))
	greatLeafPale  = greatDefine("leaf_pale", 132, 170, 84, detail.Speckle(16))
	greatCrust     = greatDefine("crust", 186, 122, 58, detail.Speckle(14))
	greatSkin      = greatDefine("skin", 226, 178, 134, detail.Speckle(10))
	greatSky       = greatDefine("sky", 110, 150, 196, detail.Speckle(12))
	greatPewter    = greatDefine("pewter", 132, 138, 146, detail.Speckle(12))
	greatCoal      = greatGlow("coal", 226, 84, 30)
	greatFlame     = greatGlow("flame", 255, 164, 56)
	greatFlameCore = greatGlow("flame_core", 255, 232, 150)
	greatAsh       = greatDefine("ash", 74, 70, 70, detail.Speckle(20))
	greatChalk     = greatDefine("chalk", 226, 226, 220, detail.Speckle(24))
	greatMoss      = greatDefine("moss", 86, 104, 58, detail.Speckle(22))
	greatMossDark  = greatDefine("moss_dark", 62, 78, 48, detail.Speckle(22))
	greatFlag      = greatDefine("flag", 104, 103, 106, detail.Speckle(18))
	greatFlagWorn  = greatDefine("flag_worn", 122, 120, 118, detail.Speckle(16))
	greatFlagJoint = greatDefine("flag_joint", 74, 73, 78, detail.Speckle(12))
	greatWall      = greatDefine("gallery_stone", 96, 98, 90, detail.Speckle(18))
	greatWallDark  = greatDefine("gallery_dark", 78, 81, 74, detail.Speckle(18))
	greatWallJoint = greatDefine("gallery_joint", 58, 60, 54, detail.Speckle(12))
	greatWarm      = greatDefine("warm_stone", 116, 108, 96, detail.Speckle(18))
	greatWarmDark  = greatDefine("warm_dark", 98, 92, 84, detail.Speckle(18))
	greatWarmJoint = greatDefine("warm_joint", 72, 67, 62, detail.Speckle(12))
	greatSand      = greatDefine("sand_stone", 168, 152, 122, detail.Speckle(16))
	greatInk       = greatDefine("ink", 38, 34, 44, detail.Speckle(12))
)

// greatCloth is the key of everything woven, painted or inlaid.
var greatCloth = greatKey{
	'n': greatNight, 'N': greatNightDeep, '*': greatStar, 'G': greatGold, 'g': greatGoldDim,
	'o': greatOak, 'O': greatOakDark, 'l': greatLinen, 'L': greatLinenDim, 'r': greatRed, 'R': greatRedDeep,
	't': greatTeal, 'T': greatTealPale, 'm': greatMustard, 'p': greatPlum, 'v': greatLeaf, 'V': greatLeafPale,
	'c': greatCrust, 'S': greatSkin, 'b': greatSky, 'K': greatPewter, 'f': greatFlame, 'F': greatFlameCore,
	'a': greatAsh, 'w': greatChalk, 's': greatSand, 'k': greatInk, 'W': greatFlagWorn,
}

// greatGlass is the key of the windows. Everything glows but the lead.
var greatGlass = greatKey{
	'l': greatDefine("lead", 38, 34, 40, 0),
	'a': greatGlow("glass_amber", 255, 176, 64),
	'A': greatGlow("glass_pale", 255, 206, 110),
	'y': greatGlow("glass_light", 255, 232, 150),
	'o': greatGlow("glass_orange", 255, 120, 36),
	'r': greatGlow("glass_ruby", 206, 48, 38),
	'b': greatGlow("glass_blue", 64, 112, 204),
	'B': greatGlow("glass_deep", 34, 58, 132),
	'g': greatGlow("glass_green", 60, 150, 84),
	'G': greatGlow("glass_moss", 36, 104, 66),
	'p': greatGlow("glass_skin", 238, 196, 156),
	'i': greatGlow("glass_grey", 96, 84, 96),
	'w': greatGlow("glass_white", 250, 244, 226),
	'n': greatGlow("glass_brown", 128, 78, 44),
	'v': greatGlow("glass_violet", 128, 74, 140),
}

// bare reports whether the n stitches square from (x, y) are all left as
// they are.
func (a *greatArt) bare(x, y, n int) bool {
	for i := x; i < x+n; i++ {
		for j := y; j < y+n; j++ {
			if i >= 0 && i < a.wide && j >= 0 && j < a.high && a.at(i, j) != '.' {
				return false
			}
		}
	}
	return true
}
