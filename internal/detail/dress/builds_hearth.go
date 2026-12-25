package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The hearth of a plot: home. Somebody was here a minute ago: the pot is
// on, two cushions are out, and there are two mugs and a bun. One cushion
// is yours and the other is for a friend, and their colours are the
// plot's own.
//
// It is one Place for each plot, laid out from the hexagons alone, on the
// blocks worldgen's buildHearth lays there: a ring of 12 stones, four logs
// and the embers, on a floor of brick. Nobody can change them (MayEdit).
// The fire itself is the life's (life_fire.go): here are only the embers
// it burns on.

func init() { detail.RegisterPlace("builds_hearth", buildsHearths) }

var (
	buildsRing      = buildsDefine("hearth_stone", 128, 118, 112, 16)
	buildsRingDark  = buildsDefine("hearth_stone_dark", 110, 101, 97, 16)
	buildsSeat      = buildsDefine("hearth_seat", 158, 146, 134, 12)
	buildsSoot      = buildsDefine("hearth_soot", 62, 54, 50, 12)
	buildsGold      = buildsDefine("hearth_gold", 224, 164, 62, 8)
	buildsBark      = buildsDefine("hearth_bark", 92, 62, 36, 18)
	buildsBarkLight = buildsDefine("hearth_bark_light", 116, 80, 47, 18)
	buildsBarkDark  = buildsDefine("hearth_bark_dark", 60, 40, 25, 12)
	buildsChar      = buildsDefine("hearth_char", 44, 34, 30, 12)
	buildsCoal      = buildsDefine("hearth_coal", 58, 38, 32, 12)
	buildsAsh       = buildsDefine("hearth_ash", 122, 114, 108, 22)
	buildsPave      = buildsDefine("hearth_pave", 126, 122, 124, 14)
	buildsPaveLight = buildsDefine("hearth_pave_light", 146, 139, 133, 12)
	buildsPaveWorn  = buildsDefine("hearth_pave_worn", 117, 113, 116, 14)
	buildsPaveDark  = buildsDefine("hearth_pave_dark", 104, 100, 104, 10)
	buildsMoss      = buildsDefine("hearth_moss", 92, 122, 58, 22)

	buildsEmberLow = detail.Define(detail.MaterialDef{Name: "builds.hearth_ember_low", RGB: [3]uint8{176, 66, 26}, Glow: true})
	buildsEmber    = detail.Define(detail.MaterialDef{Name: "builds.hearth_ember", RGB: [3]uint8{255, 146, 44}, Glow: true})
)

// buildsFloor is how far from a plot's middle the brick floor goes, and
// nobody may build: worldgen's hearthFloor, which it does not export.
// TestTheHearthsAreWhereTheLandLaysThem holds the two together.
const buildsFloor = 4.6

// buildsHearth is the hearth of plot n.
type buildsHearth struct {
	n      int
	x, z   int     // the embers' column
	cx, cz float64 // the plot's exact middle, which the floor is round
}

func buildsHearths(s detail.Site) []detail.Place {
	g, _ := hexgrid.ForAcres(hexgrid.PlotAcres, world.WorldSizeX/2, world.WorldSizeZ/2)
	out := make([]detail.Place, 0, worldgen.MaxPlayers)
	for n := 1; n <= worldgen.MaxPlayers; n++ {
		x, z := g.Centre(hexgrid.Layout(s.Layout).Place(n))
		out = append(out, buildsHearth{n: n, x: int(x), z: int(z), cx: x, cz: z})
	}
	return out
}

func (buildsHearth) Name() string { return "builds_hearth" }

// PlainWhenCoarse: from 96 blocks a hearth is a light, not a seat.
func (buildsHearth) PlainWhenCoarse() bool { return true }

func (h buildsHearth) Bounds() (lo, hi [3]int) {
	return [3]int{h.x - 5, worldgen.WaterLevel - 1, h.z - 5}, [3]int{h.x + 6, world.WorldSizeY, h.z + 6}
}

// buildsPart is what a block of the hearth is.
type buildsPart uint8

const (
	buildsNone buildsPart = iota
	buildsIsFire
	buildsIsLog
	buildsIsRing
	buildsIsFloor
)

// part says what a block is. It is a part only while it is the type
// buildHearth lays at that offset, and inside the floor's circle: a
// player's own flagstone beside the floor is theirs.
func (h buildsHearth) part(c *detail.Context) buildsPart {
	if math.Hypot(float64(c.X)+0.5-h.cx, float64(c.Z)+0.5-h.cz) > buildsFloor {
		return buildsNone
	}
	if c.Block == world.Flagstone {
		return buildsIsFloor
	}
	dx, dz := c.X-h.x, c.Z-h.z
	p := buildsNone
	switch d := dx*dx + dz*dz; {
	case d == 0 && c.Block == world.Embers:
		p = buildsIsFire
	case d == 1 && c.Block == world.Log:
		p = buildsIsLog
	case (d == 4 || d == 5) && c.Block == world.Stone:
		p = buildsIsRing
	}
	if p != buildsNone && c.At(0, -1, 0) != world.Flagstone {
		return buildsNone
	}
	return p
}

func (h buildsHearth) Claims(c *detail.Context) bool { return h.part(c) != buildsNone }

func (h buildsHearth) Dress(c *detail.Context, out *detail.Block) {
	dx, dz := c.X-h.x, c.Z-h.z
	switch h.part(c) {
	case buildsIsFire:
		h.embers(&out.Grid)
	case buildsIsLog:
		h.log(&out.Grid, dx, dz)
	case buildsIsRing:
		h.ring(c, &out.Grid, dx, dz)
	case buildsIsFloor:
		h.floor(c, &out.Grid, dx, dz)
	}
	h.things(out, dx, dz, c.Block)
}

// buildsHomeColours are the cushions'.
var buildsHomeColours = [4]string{"teal", "red", "gold", "plum"}

// things puts out what stands on the hearth. None comes within half a
// block of the signpost and the anvil that the game draws there
// (cmd/emberkeep/hearthsign.go).
func (h buildsHearth) things(out *detail.Block, dx, dz int, b world.BlockID) {
	const top = detail.Voxels
	home := detail.Hash(h.n, 0, 0, buildsSaltHome)
	mine := int(home % 4)
	theirs := (mine + 1 + int(home>>4%3)) % 4
	switch at := [2]int{dx, dz}; {
	case b == world.Stone && at == [2]int{0, 2}:
		out.Place("builds_hearth_kettle", 8, top, 8, 0, false)
	case b == world.Stone && at == [2]int{-1, -2}:
		out.Place("builds_hearth_cushion_"+buildsHomeColours[mine], 8, top, 8, 0, false)
	case b == world.Stone && at == [2]int{1, -2}:
		out.Place("builds_hearth_cushion_"+buildsHomeColours[theirs], 8, top, 8, 0, false)
	case b == world.Stone && at == [2]int{-2, -1}:
		out.Place("builds_hearth_mugs", 8, top, 8, int(home>>8%4), false)
	case b == world.Flagstone && at == [2]int{1, 3}:
		out.Place("builds_hearth_woodpile", 16, top, 8, 0, false)
	}
}

// embers is the bed of the fire: lumps two small cubes square, coal, a
// dull glow and a bright one, and here and there one burnt through.
func (h buildsHearth) embers(g *detail.Grid) {
	g.Fill(buildsCoal)
	const top = detail.Cubes - 1
	for z := 0; z < detail.Cubes; z++ {
		for x := 0; x < detail.Cubes; x++ {
			switch detail.Hash(x/2, h.n, z/2, buildsSaltEmber) % 8 {
			case 0:
				g.Set(x, top, z, detail.Empty)
				g.Set(x, top-1, z, buildsEmber)
			case 1, 2, 3:
				g.Set(x, top, z, buildsEmberLow)
			case 4:
				g.Set(x, top, z, buildsEmber)
			}
		}
	}
}

// log is one of the four fire logs. It lies pointing at the fire: one log
// on top of two, charred at the end that burns.
func (h buildsHearth) log(g *detail.Grid, dx, dz int) {
	for y := 0; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				// t runs across the log and r along it, away from the fire.
				t, r := z, x
				if dz != 0 {
					t, r = x, z
				}
				if dx+dz < 0 {
					r = detail.Cubes - 1 - r
				}
				m := buildsBark
				switch {
				case y == 7 && (t < 2 || t > 5):
					m = detail.Empty
				case r == 0 && t%3 == 1:
					m = buildsEmberLow
				case r < 3:
					m = buildsChar
				case y == 7:
					m = buildsBarkLight
				case y == 3 || y == 6 && (t == 2 || t == 5) || y < 6 && t == 4:
					m = buildsBarkDark
				}
				g.Set(x, y, z, m)
			}
		}
	}
}

// buildsFlame is the sign on the ring's north, east, south and west
// stones, its lowest row first: the signpost's.
var buildsFlame = [5]string{".##.", "####", ".###", ".##.", "..#."}

// ring is one stone of the seat: a worn boulder, a groove, and a pale slab
// that runs on from stone to stone, so the ring reads as a bench round a
// fire. The side to the fire is black with soot.
func (h buildsHearth) ring(c *detail.Context, g *detail.Grid, dx, dz int) {
	tone := buildsRing
	if (dx+dz)&1 != 0 {
		tone = buildsRingDark
	}
	g.Fill(tone)
	for y := 6; y < detail.Cubes; y++ {
		for z := 0; z < detail.Cubes; z++ {
			for x := 0; x < detail.Cubes; x++ {
				g.Set(x, y, z, buildsSeat)
			}
		}
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		n := &detail.Sides[side].Normal
		inner := n[0]*dx+n[2]*dz < 0
		lowAt, highAt := buildsEnds(side)
		low, high := c.Open(lowAt[0], 0, lowAt[2]), c.Open(highAt[0], 0, highAt[2])
		for b := 0; b < detail.Cubes; b++ {
			for a := 0; a < detail.Cubes; a++ {
				x, y, z := face(side, a, b, 0)
				switch {
				case a == 0 && low, a == detail.Cubes-1 && high:
					g.Set(x, y, z, detail.Empty) // the upright edges are worn off
				case b == 5:
					g.Set(x, y, z, detail.Empty)
					if x, y, z = face(side, a, b, 1); g.At(x, y, z) != detail.Empty {
						g.Set(x, y, z, buildsSoot)
					}
				case inner && b < 4:
					g.Set(x, y, z, buildsSoot)
				}
			}
		}
		if inner || dx*dx+dz*dz != 4 {
			continue
		}
		if n[0]*dx+n[2]*dz == 0 {
			continue // the side towards the next stone
		}
		for b, row := range buildsFlame {
			for i := range row {
				if row[i] != '#' {
					continue
				}
				// The tongue leans to the right as one looks at it.
				a := 2 + i
				if !turns[side].with {
					a = 5 - i
				}
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, buildsGold)
			}
		}
	}
}

// floor is the brick round the ring: a pale ring near its edge and four
// pale paths, one block wide, to the seat; ash inside the ring; and moss
// that creeps in where the floor meets grass.
func (h buildsHearth) floor(c *detail.Context, g *detail.Grid, dx, dz int) {
	g.Fill(buildsPaveDark)
	if !c.Open(0, 1, 0) {
		return
	}
	const last = detail.Cubes - 1
	for z := 0; z < detail.Cubes; z++ {
		for x := 0; x < detail.Cubes; x++ {
			// Twice the way from the embers' middle, so that it is a whole
			// number and the same on both sides.
			u, v := iabs(2*(dx*detail.Cubes+x)-last), iabs(2*(dz*detail.Cubes+z)-last)
			r2 := u*u + v*v
			m := buildsPave
			switch {
			case dx*dx == 1 && dz*dz == 1:
				m = buildsAsh
				if detail.Hash(x/2+8*dx, h.n, z/2+8*dz, buildsSaltAsh)%9 == 0 {
					m = buildsCoal
				}
			case r2 >= 62*62 && r2 < 68*68:
				m = buildsPaveLight
			case u < detail.Cubes || v < detail.Cubes:
				m = buildsPaveLight
				if max(u, v)/2%detail.Cubes == 4 {
					m = buildsPaveDark
				}
			case x == last || z == last:
				m = buildsPaveDark
			case detail.Hash(c.X, 0, c.Z, buildsSaltPave)%4 == 0:
				m = buildsPaveWorn
			}
			wx, wz := c.X*detail.Cubes+x, c.Z*detail.Cubes+z
			for _, side := range walls {
				n := &detail.Sides[side].Normal
				if c.At(n[0], 0, n[2]) != world.Grass {
					continue
				}
				in := [3]int{x, 0, z}[detail.Sides[side].Axis]
				if n[0]+n[2] > 0 {
					in = last - in
				}
				if in < 1+int(detail.Hash(wx/2, 0, wz/2, buildsSaltMoss)%3) && detail.Hash(wx/4, 0, wz/4, buildsSaltMossy)%2 == 0 {
					m = buildsMoss
				}
			}
			g.Set(x, last, z, m)
		}
	}
}
