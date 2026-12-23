package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// houseFolk is the trade that lives in a timber house of the Keep, and how
// its house says so: at 96 blocks by the wash of the walls and the figure
// of the braces, at 48 by the sign, the badge on the gable and the dyed
// shutters, and at the door by the work itself.
type houseFolk struct {
	// trade names the pictures of houseArts and the sign.
	trade string
	// dye is the colour of the shutters and the door: a name of houseDyes.
	// The weaver, who dyed them all, has a colour for each window.
	dye string
	// wash is the plaster's colour, and its worn patches'.
	wash houseWash
	// round says the panes are round, and box is the flowers it grows.
	round bool
	box   string
	// leaf is where the open door stands: flat on the wall on the door's
	// low or high side, or in the room where a window is too near.
	leaf houseLeaf
	// lantern is the column of the front the lantern hangs on, and sign
	// the one the sign hangs over.
	lantern, sign int
	// foot is how the stone foot is laid, or nil for every house's way.
	foot *houseMasonry
	// things furnishes the house, inside and out, and tops lays the
	// trade's picture on the roof.
	things func(b *houseBuild)
	tops   func(b *houseBuild)
}

type houseLeaf uint8

const (
	houseLeafLow houseLeaf = iota
	houseLeafHigh
	houseLeafIn
)

// houseWash is a colour of plaster. Its name is in the name of the piece
// that draws the plaster out to the barge boards.
type houseWash struct {
	name        string
	plain, worn detail.Material
}

func houseWashOf(name string, r, g, b uint8) houseWash {
	return houseWash{
		name,
		detail.Define(detail.MaterialDef{Name: "house.wash_" + name, RGB: [3]uint8{r, g, b}, Grain: detail.Speckle(9)}),
		detail.Define(detail.MaterialDef{Name: "house.wash_" + name + "_worn", RGB: [3]uint8{r - 8, g - 9, b - 9}, Grain: detail.Speckle(11)}),
	}
}

// The five washes. None is far from the plaster's own cream, so a house
// keeps its colour where detail ends.
var (
	houseCream  = houseWash{"cream", detail.Plaster, detail.PlasterWorn}
	houseButter = houseWashOf("butter", 236, 206, 146)
	houseRose   = houseWashOf("rose", 230, 194, 162)
	houseMist   = houseWashOf("mist", 214, 211, 190)
	houseSage   = houseWashOf("sage", 211, 213, 160)
)

type houseDye struct{ dark, light detail.Material }

// houseDyeNames are the weaver's eight dye pots, in the order they stand.
var houseDyeNames = [...]string{"teal", "plum", "woad", "madder", "oak", "weld", "chalk", "moss"}

// houseDyes are the colours of the pots: the shutter's rim, and its slats.
var houseDyes = func() map[string]houseDye {
	out := map[string]houseDye{}
	for i, rgb := range [len(houseDyeNames)][2][3]uint8{
		{{42, 111, 102}, {60, 142, 130}},
		{{122, 69, 102}, {152, 92, 128}},
		{{63, 100, 145}, {88, 130, 178}},
		{{166, 58, 44}, {194, 84, 66}},
		{{138, 90, 50}, {166, 114, 68}},
		{{201, 143, 38}, {224, 170, 66}},
		{{226, 218, 198}, {243, 238, 224}},
		{{90, 122, 58}, {116, 150, 78}},
	} {
		n := houseDyeNames[i]
		out[n] = houseDye{
			detail.Define(detail.MaterialDef{Name: "house.dye_" + n, RGB: rgb[0], Grain: detail.Streaks(1, 14)}),
			detail.Define(detail.MaterialDef{Name: "house.dye_" + n + "_light", RGB: rgb[1], Grain: detail.Streaks(0, 14)}),
		}
	}
	return out
}()

// houseShutter gives the cube at (i, j) of a shutter, i from the window
// and j up it, or Empty beside it: five wide, as tall as the window, dyed
// slats in a rim of the darker dye, on two iron hinges.
func houseShutter(d houseDye, i, j int) detail.Material {
	const wide, tall = 5, 2 * detail.Cubes
	switch {
	case i < 0 || i >= wide:
		return detail.Empty
	case i == wide-1 && (j == 3 || j == 12):
		return detail.Iron
	case i == 0 || i == wide-1 || j == 0 || j == tall-1 || j%3 == 0:
		return d.dark
	}
	return d.light
}

// dyeOf gives the dye of the window at column a of a wall: the house's
// own, or at the weaver's the next of the eight.
func (p *house) dyeOf(side, a int, upper bool) houseDye {
	if p.folk.trade != "weaver" {
		return houseDyes[p.folk.dye]
	}
	n := side + a/4
	if upper {
		n = side + a/8 + 3
	}
	return houseDyes[houseDyeNames[n%len(houseDyeNames)]]
}

// wash fills a panel of plaster: the house's wash, set back outside so the
// timbers stand proud, with worn patches; beside a window its shutters,
// flush with the frame, and under one a sill.
func (p *house) wash(c *detail.Context, g *detail.Grid, s houseSpot) {
	g.Fill(p.folk.wash.plain)
	if !open(c, s.side) {
		return
	}
	lit := func(d, dy int) bool {
		x, y, z := step(s.side, d, dy, 0)
		return c.At(x, y, z) == world.LitWindow
	}
	upper := c.Y-p.oy >= p.h.Storey
	var dye houseDye
	from := 0 // the way to the window beside: -1 low, 1 high
	if s.k == 2 || s.k == 3 {
		for _, d := range [2]int{-1, 1} {
			if lit(d, 0) && !(s.side == p.doorSide && !upper && p.bare[s.a]) {
				from, dye = d, p.dyeOf(s.side, s.a+d, upper)
			}
		}
	}
	sill := s.k == 1 && lit(0, 1)
	ax := along(s.side)
	at := [3]int{c.X * detail.Cubes, c.Y * detail.Cubes, c.Z * detail.Cubes}
	for b := 0; b < detail.Cubes; b++ {
		for a := 0; a < detail.Cubes; a++ {
			m := detail.Empty
			switch {
			case from < 0:
				m = houseShutter(dye, a, (s.k-2)*detail.Cubes+b)
			case from > 0:
				m = houseShutter(dye, detail.Cubes-1-a, (s.k-2)*detail.Cubes+b)
			case sill && b == detail.Cubes-1:
				m = detail.Timber
			}
			x, y, z := face(s.side, a, b, 0)
			g.Set(x, y, z, m)
			if m == detail.Empty && plasterWorn(at[ax]+a, at[1]+b, ax) {
				x, y, z = face(s.side, a, b, 1)
				g.Set(x, y, z, p.folk.wash.worn)
			}
		}
	}
}

// brace fills a block of a braced panel of the upper storey: the wash, set
// back, with timbers two cubes deep across the whole panel, cut to the
// trade's figure. A panel too narrow for the figure has one plain brace.
func (p *house) brace(c *detail.Context, g *detail.Grid, s houseSpot) {
	g.Fill(p.folk.wash.plain)
	if !open(c, s.side) {
		return
	}
	a0 := s.a/4*4 + 1
	wide := (min(a0+2, s.n-2) - a0 + 1) * detail.Cubes
	tall := (p.h.Walls - 1 - p.h.Storey) * detail.Cubes
	art := houseArts[p.folk.trade]
	foot := (tall - 2*len(art.brace)) / 2
	for j := 0; j < detail.Cubes; j++ {
		v := s.k*detail.Cubes + j
		for i := 0; i < detail.Cubes; i++ {
			u := (s.a-a0)*detail.Cubes + i
			is := false
			if wide == 3*detail.Cubes {
				if row := (v - foot) / 2; v >= foot && row < len(art.brace) {
					is = art.brace[len(art.brace)-1-row][p.seen(s.side, u, wide)/2] == '#'
				}
			} else {
				mid := 1 + (2*v+1)*(wide-2)/(2*tall)
				is = u >= mid-1 && u <= mid+1
			}
			x, y, z := face(s.side, i, j, 0)
			if !is {
				g.Set(x, y, z, detail.Empty)
				continue
			}
			g.Set(x, y, z, detail.Timber)
			x, y, z = face(s.side, i, j, 1)
			g.Set(x, y, z, detail.Timber)
		}
	}
}

// seen gives the cube u along a stretch of wall as somebody before the
// wall counts it, from their left: a wall that faces north or east runs
// the other way.
func (p *house) seen(side, u, wide int) int {
	if turns[side].with {
		return u
	}
	return wide - 1 - u
}

// The gable's picture: its foot is houseBadgeFoot small cubes over the
// eaves, it is houseBadgeWide cubes each way, and a beam runs under and
// over it.
const (
	houseBadgeFoot = 16
	houseBadgeWide = 24
	houseBadgeBeam = 3
)

// gable fills a block of a gable's face: the wash, set back, a beam under
// and over the badge, a post from the tie beam and one up to the ridge,
// and the badge itself painted between, flush with the timbers. The gable
// the chimney climbs has the beams alone.
func (p *house) gable(c *detail.Context, g *detail.Grid, s houseSpot) {
	g.Fill(p.folk.wash.plain)
	if !open(c, s.side) {
		return
	}
	badge := &houseArts[p.folk.trade].badge
	painted := !p.h.Chimney || s.side != p.stackSide()
	half := s.n * detail.Cubes / 2
	for j := 0; j < detail.Cubes; j++ {
		v := s.k*detail.Cubes + j
		for i := 0; i < detail.Cubes; i++ {
			u := s.a*detail.Cubes + i - half
			m := detail.Empty
			switch top := houseBadgeFoot + houseBadgeWide; {
			case v >= houseBadgeFoot-houseBadgeBeam && v < houseBadgeFoot, v >= top && v < top+houseBadgeBeam,
				u >= -2 && u < 2 && (v < houseBadgeFoot || v >= top):
				m = detail.Timber
			case painted && v >= houseBadgeFoot && v < top && u >= -houseBadgeWide/2-2 && u < houseBadgeWide/2+2:
				w := p.seen(s.side, u+houseBadgeWide/2, houseBadgeWide)
				m = detail.Timber
				if w >= 0 && w < houseBadgeWide {
					m = houseInk[badge[len(badge)-1-(v-houseBadgeFoot)/2][w/2]]
					if m == detail.Empty {
						m = p.folk.wash.plain
					}
				}
			}
			x, y, z := face(s.side, i, j, 0)
			g.Set(x, y, z, m)
		}
	}
}

// stackSide gives the wall the chimney stands against.
func (p *house) stackSide() int {
	switch {
	case p.alongX && p.cx < p.h.Min[0]:
		return 1
	case p.alongX:
		return 0
	case p.cz < p.h.Min[1]:
		return 5
	}
	return 4
}
