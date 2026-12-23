package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// fourhalls is the recipe of the four stone halls of the middle ward: the
// barracks, the armoury, the library and the chapel, outside and inside
// (docs/detail-ward-buildings.md). Giants built them and keepers moved in,
// so the furniture is a giant's, and beside it stand the small things a
// keeper added.
//
// The four have one shell: walls of long ashlar between dark posts, pale
// quoins at the corners and round the door, a jetty on joists and corbels,
// dentils under the eaves, and over the door the hall's emblem, small on
// the door's boards and large in a roundel on the gable. The table
// fourhallsKinds gives each hall its colours, and fourhallsTables what
// stands in it. What each hall is like inside is in fourhalls_inside.go.
//
// A hall is worked out once, when the recipe is made: what the plan lays
// at each block of its box, and what the block is for (fourhallsSpot).
// Claims is then one look in a table. A block that is no longer what the
// plan laid there is not claimed, and takes its pieces with it.
//
// The sealed room over the ceiling, which nobody can enter, is one flat
// material (fourhallsFlat): it costs next to nothing.
type fourhalls struct {
	// g is the hall's geometry: the walls, the roof and the door as the
	// plan's own rule has them. The house's recipe leaves the stone halls
	// to this one.
	g    *house
	kind fourhallsKind
	// lo is the lowest corner of the box in the plan's columns, over the
	// hall's floor, and size the box's size.
	lo, size [3]int
	spots    []fourhallsSpot
	placed   map[[3]int][]fourhallsPiece
	// flue is the side of the hall its chimney stands on.
	flue int
}

func init() { detail.RegisterPlace("fourhalls", fourhallsOf) }

// fourhallsKind is which of the four a hall is.
type fourhallsKind uint8

const (
	fourhallsBarracks fourhallsKind = iota
	fourhallsArmoury
	fourhallsLibrary
	fourhallsChapel
)

// fourhallsNames are the halls' names in the Keep's plan.
var fourhallsNames = map[string]fourhallsKind{
	"the barracks": fourhallsBarracks,
	"the armoury":  fourhallsArmoury,
	"the library":  fourhallsLibrary,
	"the chapel":   fourhallsChapel,
}

// fourhallsRole is what a block of a hall is for.
type fourhallsRole uint8

const (
	fourhallsNone    fourhallsRole = iota
	fourhallsWall                  // the ground wall: plinth, posts, stones and windows
	fourhallsDoor                  // the timber over the doorway
	fourhallsJetty                 // the joists under the upper storey
	fourhallsUpper                 // the upper storey's wall
	fourhallsTie                   // the gables' tie beam
	fourhallsGable                 // the gables' stone
	fourhallsAttic                 // what only the sealed room sees
	fourhallsCeiling               // the boards over the room
	fourhallsFloor                 // a block of floor with something on it
	fourhallsStack                 // the chimney
	fourhallsVerge                 // the coping over a gable
	fourhallsRidge                 // a block of the roof with a piece on it
	// From here on, furniture (fourhalls_inside.go).
	fourhallsLeg
	fourhallsBoard
	fourhallsBunk
	fourhallsPillow
	fourhallsRack
	fourhallsArmour
	fourhallsAnvil
	fourhallsForge
	fourhallsHood
	fourhallsShelf
	fourhallsShelfPost
	fourhallsVolumes
	fourhallsChart
	fourhallsPlinth
	fourhallsBust
	fourhallsStem
	fourhallsBowl
)

// fourhallsSpot is one block of a hall: what the plan laid there, what it
// is for, the side of the hall it is on (an index into detail.Sides), how
// far along its wall it is, and whether it is a corner.
type fourhallsSpot struct {
	block  world.BlockID
	role   fourhallsRole
	side   uint8
	a      int8
	corner bool
}

// The heights of a hall over its floor, in blocks.
const (
	fourhallsStorey = 12 // the ground storey, its ceiling included
	fourhallsWalls  = 22 // the upper storey ends here
)

// fourhallsOf gives the Place of each stone hall of the Keep's plan.
func fourhallsOf(s detail.Site) []detail.Place {
	if s.Plan == nil || s.Plan.Yard == nil {
		return nil
	}
	var out []detail.Place
	for _, h := range s.Plan.Yard.Houses {
		kind, known := fourhallsNames[h.Name]
		if !known || !h.Stone || h.Storey != fourhallsStorey || h.Walls != fourhallsWalls {
			continue
		}
		p := &fourhalls{g: houseNew(h, s), kind: kind, placed: map[[3]int][]fourhallsPiece{}}
		p.plan(s)
		out = append(out, p)
	}
	return out
}

func (p *fourhalls) Name() string { return "fourhalls" }

// PlainWhenCoarse: a hall is stone and roof, and past 6 cm's reach those
// are drawn as their blocks (dress/stone.go says why).
func (p *fourhalls) PlainWhenCoarse() bool { return true }

func (p *fourhalls) Bounds() (lo, hi [3]int) {
	lo = [3]int{p.g.ox + p.lo[0], p.g.oy + p.lo[1], p.g.oz + p.lo[2]}
	for a := range lo {
		hi[a] = lo[a] + p.size[a]
	}
	return lo, hi
}

// at gives the entry of a block of the plan, or nil outside the box.
func (p *fourhalls) at(x, y, z int) *fourhallsSpot {
	x, y, z = x-p.lo[0], y-p.lo[1], z-p.lo[2]
	if x < 0 || y < 0 || z < 0 || x >= p.size[0] || y >= p.size[1] || z >= p.size[2] {
		return nil
	}
	return &p.spots[(y*p.size[2]+z)*p.size[0]+x]
}

func (p *fourhalls) Claims(c *detail.Context) bool {
	s := p.at(c.X-p.g.ox, c.Y-p.g.oy, c.Z-p.g.oz)
	return s != nil && s.role != fourhallsNone && s.block == c.Block
}

// plan works out every block of the hall. It follows keep.House.spans,
// part for part, and then the plan's furniture;
// TestTheHallsKnowTheirBlocks holds it to the stamped Keep.
func (p *fourhalls) plan(s detail.Site) {
	g := p.g
	h := &g.h
	p.lo = [3]int{g.rx0, -1, g.rz0}
	p.size = [3]int{g.rx1 - g.rx0, g.ridge + 4, g.rz1 - g.rz0}
	p.spots = make([]fourhallsSpot, p.size[0]*p.size[1]*p.size[2])
	p.flue = 1
	if g.cx > h.Min[0] {
		p.flue = 0
	}
	set := func(x, y, z int, v fourhallsSpot) {
		if q := p.at(x, y, z); q != nil {
			*q = v
		}
	}
	for x := g.rx0; x < g.rx1; x++ {
		for z := g.rz0; z < g.rz1; z++ {
			side, a, _, corner, edge := g.wall(x, z, 0)
			v := fourhallsSpot{side: uint8(side), a: int8(a), corner: corner}
			wall := func(y0, y1 int, role fourhallsRole) {
				for y := y0; y < y1; y++ {
					v.role = role
					v.block = world.KeepStone
					k := y - y0
					lit := v.a%4 == 2 && k >= 2 && k < 4 && (y0 == 0 || (v.a/4)%2 == 0)
					switch {
					case corner || v.a%4 == 0 || y == y1-1 || y == 0:
						v.block = world.KeepStoneDark
					case lit:
						v.block = world.LitWindow
					}
					set(x, y, z, v)
				}
			}
			switch {
			case g.door(x, z):
				v.block, v.role = world.Timber, fourhallsDoor
				for y := 4; y < fourhallsStorey; y++ {
					set(x, y, z, v)
				}
			case edge:
				wall(0, fourhallsStorey, fourhallsWall)
			case g.in(x, z, 0):
				set(x, fourhallsStorey-1, z, fourhallsSpot{block: world.Planks, role: fourhallsCeiling})
			}
			side, a, _, corner, edge = g.wall(x, z, houseJetty)
			v = fourhallsSpot{side: uint8(side), a: int8(a), corner: corner}
			if edge {
				v.block, v.role = world.Timber, fourhallsJetty
				set(x, fourhallsStorey-1, z, v)
				wall(fourhallsStorey, fourhallsWalls, fourhallsUpper)
			}
			rise := g.rise(x, z)
			if rise <= 0 {
				continue
			}
			top := fourhallsWalls + rise
			if g.in(x, z, houseJetty) {
				for y := fourhallsWalls; y < top-2; y++ {
					v.block, v.role = world.KeepStone, fourhallsGable
					if y == fourhallsWalls && rise > 2 {
						v.block, v.role = world.KeepStoneDark, fourhallsTie
						if !edge {
							v.role = fourhallsAttic
						}
					} else if !edge {
						continue
					}
					set(x, y, z, v)
				}
			}
			if x == g.rx0 || x == g.rx1-1 {
				v = fourhallsSpot{block: g.roof, role: fourhallsVerge, side: 1}
				if x > g.rx0 {
					v.side = 0
				}
				for y := max(top-2, fourhallsWalls); y < top; y++ {
					set(x, y, z, v)
				}
			}
		}
	}
	if h.Chimney {
		for x := g.cx; x < g.cx+2; x++ {
			for z := g.cz; z < g.cz+2; z++ {
				for y := 0; y < g.ridge+3; y++ {
					set(x, y, z, fourhallsSpot{block: world.KeepStone, role: fourhallsStack, side: uint8(p.flue)})
				}
			}
		}
	}
	p.furnish(s, set)
	// The pieces: each stands on one block, which must be the hall's.
	for _, q := range fourhallsTables[p.kind] {
		p.placed[q.on] = append(p.placed[q.on], q)
		v := p.at(q.on[0], q.on[1], q.on[2])
		switch {
		case v == nil || v.role != fourhallsNone:
		case q.on[1] == -1:
			*v = fourhallsSpot{block: world.Planks, role: fourhallsFloor}
		case q.on[1] == fourhallsWalls+g.rise(q.on[0], q.on[2])-1:
			*v = fourhallsSpot{block: g.roof, role: fourhallsRidge}
		}
	}
	for _, r := range fourhallsRugs[p.kind] {
		p.lay(r.x0, r.z0, r.x1, r.z1)
	}
	if p.kind == fourhallsChapel {
		x, z := fourhallsStarAt[0], fourhallsStarAt[1]
		p.lay(x-fourhallsStarWide, z-fourhallsStarWide, x+fourhallsStarWide, z+fourhallsStarWide)
	}
	if h.Chimney {
		on := [3]int{g.cx + 1, g.ridge + 2, g.cz + 1}
		p.placed[on] = append(p.placed[on], fourhallsPiece{"fourhalls_chimney_cap", on, [3]int{0, 16, 0}, 0, false})
	}
}

// lay claims the floor's blocks under small cubes x0, z0 to x1, z1 of the
// plan.
func (p *fourhalls) lay(x0, z0, x1, z1 int) {
	for x := fdiv(x0, detail.Cubes); x <= fdiv(x1-1, detail.Cubes); x++ {
		for z := fdiv(z0, detail.Cubes); z <= fdiv(z1-1, detail.Cubes); z++ {
			if v := p.at(x, -1, z); v != nil {
				*v = fourhallsSpot{block: world.Planks, role: fourhallsFloor}
			}
		}
	}
}

// sealed reports whether a place of the plan is in the room over the
// ceiling, which nobody can enter.
func (p *fourhalls) sealed(x, y, z int) bool {
	return y >= fourhallsStorey && y < fourhallsWalls && p.g.in(x, z, 0)
}

// room reports whether a place of the plan is in the hall's room.
func (p *fourhalls) room(x, y, z int) bool {
	if y < 0 || y >= fourhallsStorey-1 || !p.g.in(x, z, 0) {
		return false
	}
	_, _, _, _, edge := p.g.wall(x, z, 0)
	return !edge
}

func fourhallsDefine(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "fourhalls." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

func fourhallsGlow(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "fourhalls." + name, RGB: [3]uint8{r, g, b}, Glow: true})
}

// The halls' own colours. Their stone is the Keep's own (stoneKeep and
// its like), so a hall does not change colour where detail ends.
var (
	fourhallsFlat     = fourhallsDefine("flat", 61, 61, 66, 0)
	fourhallsLime     = fourhallsDefine("limewash", 214, 203, 180, detail.Speckle(8))
	fourhallsLimeWorn = fourhallsDefine("limewash_worn", 200, 188, 164, detail.Speckle(10))
	fourhallsOak      = fourhallsDefine("oak", 128, 84, 48, detail.Streaks(1, 26))
	fourhallsOakDark  = fourhallsDefine("oak_dark", 94, 58, 33, detail.Streaks(1, 26))
	fourhallsOakEast  = fourhallsDefine("oak_east", 94, 58, 33, detail.Streaks(0, 26))
	fourhallsSoot     = fourhallsDefine("soot", 70, 66, 66, detail.Speckle(10))
	fourhallsSmoke    = fourhallsDefine("smoke", 140, 131, 118, detail.Speckle(10))
	fourhallsNight    = fourhallsDefine("night", 38, 52, 92, detail.Speckle(5))
	fourhallsNightDim = fourhallsDefine("night_deep", 30, 41, 76, detail.Speckle(5))
	fourhallsStar     = fourhallsDefine("star", 240, 200, 96, 0)
	fourhallsGold     = fourhallsDefine("gold", 214, 164, 60, detail.Speckle(8))
	fourhallsEmber    = fourhallsDefine("ember_flat", 255, 138, 46, 0)
	fourhallsSpark    = fourhallsGlow("ember", 255, 138, 46)
	fourhallsRed      = fourhallsDefine("red", 150, 46, 40, detail.Speckle(8))
	fourhallsBlue     = fourhallsDefine("blue", 48, 78, 132, detail.Speckle(8))
	fourhallsGreen    = fourhallsDefine("green", 52, 106, 70, detail.Speckle(8))
	fourhallsPlum     = fourhallsDefine("plum", 104, 58, 110, detail.Speckle(8))
	fourhallsCream    = fourhallsDefine("cream", 214, 198, 160, detail.Speckle(8))
	fourhallsLeather  = fourhallsDefine("leather", 120, 72, 44, detail.Speckle(12))
	fourhallsSteel    = fourhallsDefine("steel", 150, 158, 170, detail.Speckle(8))
	fourhallsSteelDim = fourhallsDefine("steel_dark", 104, 112, 126, detail.Speckle(8))
	fourhallsBrass    = fourhallsDefine("brass", 196, 150, 62, detail.Speckle(8))
	fourhallsPaper    = fourhallsDefine("map_paper", 226, 208, 164, detail.Speckle(6))
	fourhallsLand     = fourhallsDefine("map_land", 122, 158, 84, detail.Speckle(6))
	fourhallsForest   = fourhallsDefine("map_forest", 88, 122, 62, detail.Speckle(6))
	fourhallsWater    = fourhallsDefine("map_water", 84, 142, 176, detail.Speckle(6))
)

// fourhallsLook is what tells one hall from another outside.
type fourhallsLook struct {
	// field is the colour of the roundel behind the emblem.
	field detail.Material
	// emblem is the hall's picture as seen from outside, its top row
	// first: over the door, and twice as large in the gable's roundel.
	emblem [16]string
}

// fourhallsInks are the colours of an emblem's letters.
var fourhallsInks = map[byte]detail.Material{
	'g': fourhallsGold, 's': fourhallsSteel, 'w': fourhallsCream, 'r': fourhallsRed,
	'b': fourhallsLeather, 'i': detail.Iron, 'a': fourhallsEmber,
}

var fourhallsLooks = [4]fourhallsLook{
	// A moon over a bed, and the snoring that comes from it.
	fourhallsBarracks: {fourhallsBlue, [16]string{
		"................",
		"...gggg...sssss.",
		"..ggg........s..",
		".ggg........s...",
		".ggg.......s....",
		".ggg......sssss.",
		"..ggg...sss.....",
		"...gggg..s......",
		"........sss.....",
		".wwwwwwwwwwwww..",
		".wwwwwwwwwwwwww.",
		".rrrrrrrrrrrrrr.",
		".brrrrrrrrrrrrb.",
		".bbbbbbbbbbbbbb.",
		".bb..........bb.",
		"................",
	}},
	// A hammer and an anvil, and the sparks between them.
	fourhallsArmoury: {fourhallsRed, [16]string{
		"................",
		".........sssss..",
		".........sssss..",
		".......bbbssss..",
		".....bbb.sssss..",
		"...bbb..........",
		"..bb....g.......",
		".........g..g...",
		".iiiiiiiiiiiiii.",
		"..iiiiiiiiiiii..",
		"....iiiiiiii....",
		".....iiiiii.....",
		"......iiii......",
		".....iiiiii.....",
		"...iiiiiiiiii...",
		"................",
	}},
	// A book with a small sun over it.
	fourhallsLibrary: {fourhallsGreen, [16]string{
		".......g........",
		".......gg.......",
		"......ggag......",
		"......gaag......",
		".......aa.......",
		"..www......www..",
		".wwwwww..wwwwww.",
		".wbbbwwggwwbbbw.",
		".wwwwwwggwwwwww.",
		".wbbbwwggwwbbbw.",
		".wwwwwwggwwwwww.",
		".rwwwwwggwwwwwr.",
		".rrrrrwggwrrrrr.",
		"......rrrr......",
		"................",
		"................",
	}},
	// A bell with a flame in it.
	fourhallsChapel: {fourhallsPlum, [16]string{
		".......gg.......",
		"......gggg......",
		".....gg..gg.....",
		".....gggggg.....",
		"....gggggggg....",
		"....gggggggg....",
		"....ggaagggg....",
		"...gggaaggggg...",
		"...ggaaaagggg...",
		"...ggaaaagggg...",
		"..gggggggggggg..",
		"..gggggggggggg..",
		".......aa.......",
		".......aa.......",
		"................",
		"................",
	}},
}

// fourhallsPaint paints the outermost layer of one side of a block: f
// gives the material at small cube (u, y) of the hall, u along the wall in
// the plan's cubes and y over the floor. Where f gives Empty the cube is
// taken, and the one behind it is of the second material.
func (p *fourhalls) paint(c *detail.Context, g *detail.Grid, side int, f func(u, y int) (m, behind detail.Material)) {
	u0 := fourhallsAlong(p, c, along(side))
	y0 := (c.Y - p.g.oy) * detail.Cubes
	for j := 0; j < detail.Cubes; j++ {
		for i := 0; i < detail.Cubes; i++ {
			m, behind := f(u0+i, y0+j)
			x, y, z := face(side, i, j, 0)
			g.Set(x, y, z, m)
			if m == detail.Empty {
				x, y, z = face(side, i, j, 1)
				if g.At(x, y, z) != detail.Empty {
					g.Set(x, y, z, behind)
				}
			}
		}
	}
}

func (p *fourhalls) Dress(c *detail.Context, out *detail.Block) {
	x, y, z := c.X-p.g.ox, c.Y-p.g.oy, c.Z-p.g.oz
	s := p.at(x, y, z)
	g := &out.Grid
	switch s.role {
	case fourhallsWall, fourhallsUpper, fourhallsTie, fourhallsGable, fourhallsDoor, fourhallsStack:
		p.shell(c, out, s, x, y, z)
	case fourhallsJetty:
		p.jetty(c, out, s)
	case fourhallsAttic:
		g.Fill(fourhallsFlat)
	case fourhallsCeiling:
		p.ceiling(c, g, x, z)
	case fourhallsFloor:
		planks{}.Dress(c, out)
		p.floor(c, g, x, z)
	case fourhallsVerge:
		// A coping of stone over the gable, where a house of timber has a
		// board.
		g.Fill(stonePale.cool)
	case fourhallsRidge:
		rooftileDress(c, g)
	default:
		p.furniture(c, out, s, x, y, z)
	}
	for _, q := range p.placed[[3]int{x, y, z}] {
		p.place(c, out, &q)
	}
}

// place puts a piece of the hall's table on its block. A door's leaves
// stand only by a doorway that is open.
func (p *fourhalls) place(c *detail.Context, out *detail.Block, q *fourhallsPiece) {
	if q.piece == "fourhalls_door_leaf" {
		d := 1
		if q.on[2] > (p.g.h.Min[1]+p.g.h.Max[1])/2 {
			d = -1
		}
		if !c.Open(0, 0, d) {
			return
		}
	}
	out.Place(q.piece, q.at[0], q.at[1], q.at[2], q.turn, q.mirror)
}

// shell dresses a block of the walls, the gables, the door's boards or
// the chimney: each side that can be seen is painted for what looks at
// it, the ward outside, the room, or the doorway.
func (p *fourhalls) shell(c *detail.Context, out *detail.Block, s *fourhallsSpot, x, y, z int) {
	g := &out.Grid
	g.Fill(fourhallsFlat)
	if s.role == fourhallsWall {
		switch {
		case s.block == world.LitWindow:
			g.Fill(stonePale.body)
		case s.block == world.KeepStone:
			g.Fill(stoneKeep.body)
		}
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		n := &detail.Sides[side].Normal
		nx, nz := x+n[0], z+n[2]
		switch {
		case p.sealed(nx, y, nz):
		case p.room(nx, y, nz):
			switch {
			case s.block == world.LitWindow:
				p.window(c, g, side, y)
			default:
				p.paint(c, g, side, func(u, v int) (detail.Material, detail.Material) { return p.inside(side, u, v) })
			}
		case p.g.door(nx, nz) && y < 4:
			// The doorway's own sides: great pale stones.
			if s.block != world.LitWindow {
				p.paint(c, g, side, fourhallsQuoin)
			}
		case s.block == world.LitWindow:
			p.window(c, g, side, y)
			if y%2 == 0 {
				p.trim(c, out, side, true)
			}
		default:
			p.outside(c, g, s, side, x, y, z)
			if s.role == fourhallsWall && y == fourhallsStorey-2 && !s.corner && s.a%4 == 0 && s.block == world.KeepStoneDark {
				// A corbel at each post, under the jetty.
				t := 8
				if turns[side].turn >= 2 {
					t = 7
				}
				stand(out, side, "fourhalls_corbel", t, 15, 0, 0)
			}
		}
	}
}

// trim places a window's drip stone and sill, outside. Both hang on the
// window's lower block, and only where the blocks they reach into are
// open: a tower or the chimney may stand beside the wall.
func (p *fourhalls) trim(c *detail.Context, out *detail.Block, side int, sill bool) {
	for d := -1; d <= 1; d++ {
		dx, _, dz := step(side, d, 0, 1)
		if !c.Open(dx, 0, dz) || !c.Open(dx, 1, dz) || !c.Open(dx, -1, dz) {
			return
		}
	}
	t := 8
	if turns[side].turn >= 2 {
		t = 7
	}
	stand(out, side, "fourhalls_window_hood", t, 2*detail.Voxels, 0, 0)
	if sill {
		stand(out, side, "fourhalls_window_sill", t, -1, 0, 0)
	}
}

// outside paints a side that faces the ward.
func (p *fourhalls) outside(c *detail.Context, g *detail.Grid, s *fourhallsSpot, side, x, y, z int) {
	paint := func(f func(u, v int) (m, behind detail.Material)) { p.paint(c, g, side, f) }
	switch s.role {
	case fourhallsStack:
		paint(p.stackStone)
		return
	case fourhallsDoor:
		paint(p.boards)
		return
	case fourhallsGable:
		if side == p.g.doorSide {
			paint(p.roundel)
			return
		}
		paint(p.ashlar)
		return
	case fourhallsTie:
		paint(fourhallsDentil)
		return
	}
	switch {
	case y == 0:
		paint(fourhallsFoot)
	case y == fourhallsWalls-1:
		paint(fourhallsDentil)
	case s.corner:
		paint(fourhallsQuoin)
	case s.a%4 == 0:
		paint(fourhallsPost)
	default:
		paint(p.ashlar)
	}
}

// ashlar is the walls' stone: courses a block high, as the block's own
// tile has them, of stones 16 to 28 small cubes long, their joints flush,
// one stone in five of another shade.
func (p *fourhalls) ashlar(u, y int) (m, behind detail.Material) {
	k := fdiv(y, detail.Cubes)
	h := detail.Hash(k, int(p.kind), 0, 0x66680001)
	long, shift := 16+4*int(h%4), int(h>>8%28)
	if fmod(y, detail.Cubes) == 0 || fmod(u+shift, long) == 0 {
		return stoneKeep.mortar, 0
	}
	switch detail.Hash(k, fdiv(u+shift, long), int(p.kind), 0x66680002) % 10 {
	case 0:
		return stoneKeep.warm, 0
	case 1:
		return stoneKeep.cool, 0
	}
	return stoneKeep.body, 0
}

// fourhallsQuoin is the pale stone at the corners and inside the doorway:
// great stones a block high, one lighter and one darker in turn.
func fourhallsQuoin(u, y int) (m, behind detail.Material) {
	k := fdiv(y, detail.Cubes)
	switch {
	case fmod(y, detail.Cubes) == 0:
		return stonePale.mortar, 0
	case k&1 == 0:
		return stonePale.warm, 0
	}
	return stonePale.cool, 0
}

// fourhallsPost is a post of dark stone between two darker lines.
func fourhallsPost(u, y int) (m, behind detail.Material) {
	switch i := fmod(u, detail.Cubes); {
	case i == 0 || i == detail.Cubes-1:
		return stoneDark.mortar, 0
	}
	return stoneDark.body, 0
}

// fourhallsFoot is the plinth: dark stone, a pale lip, and a groove.
func fourhallsFoot(u, y int) (m, behind detail.Material) {
	switch fmod(y, detail.Cubes) {
	case 7:
		return detail.Empty, stoneDark.mortar
	case 6:
		return stonePale.body, 0
	case 0:
		return stoneDark.mortar, 0
	}
	if fmod(u, 20) == 0 {
		return stoneDark.mortar, 0
	}
	return stoneDark.body, 0
}

// fourhallsDentil is the band under the eaves: pale teeth with dark gaps
// between them, under a pale ledge.
func fourhallsDentil(u, y int) (m, behind detail.Material) {
	j := fmod(y, detail.Cubes)
	switch {
	case fdiv(y, detail.Cubes) == fourhallsWalls: // the tie beam, over the band
		if j == 0 {
			return stoneDark.mortar, 0
		}
		return stoneDark.body, 0
	case j >= 6:
		return stonePale.body, 0
	case j < 2:
		return stoneDark.body, 0
	case fmod(u, detail.Cubes) < 4:
		return stonePale.cool, 0
	}
	return stoneDark.mortar, 0
}

// stackStone is the chimney's: large stones, in courses a block high.
func (p *fourhalls) stackStone(u, y int) (m, behind detail.Material) {
	k := fdiv(y, 6)
	switch {
	case fmod(y, 6) == 0 || fmod(u+8*(k&1), 16) == 4:
		return stoneKeep.mortar, 0
	case detail.Hash(k, fdiv(u+8*(k&1)-4, 16), 0, 0x66680003)%3 == 0:
		return stoneKeep.warm, 0
	}
	return stoneKeep.body, 0
}

// ink gives the emblem's letter at (i, j), i to the right as seen from
// outside and j up.
func (p *fourhalls) ink(i, j int) byte {
	if i < 0 || i > 15 || j < 0 || j > 15 {
		return '.'
	}
	return fourhallsLooks[p.kind].emblem[15-j][i]
}

// right gives how far to the right of the doorway's middle, as seen from
// outside, the small cube u of the door's wall is: 0 is the first on the
// right, -1 the first on the left.
func (p *fourhalls) right(u int) int {
	h := &p.g.h
	d := u - (h.Min[1]+h.Max[1])/2*detail.Cubes
	if !turns[p.g.doorSide].with {
		d = -1 - d
	}
	return d
}

// boards are the timber over the doorway: a lintel with iron studs, the
// hall's emblem on a dark panel, and boards up to the jetty.
func (p *fourhalls) boards(u, y int) (m, behind detail.Material) {
	r := p.right(u)
	switch v := y - 4*detail.Cubes; {
	case v < 8: // the lintel
		if v >= 3 && v < 5 && fmod(r, 4) >= 1 && fmod(r, 4) < 3 {
			return detail.Iron, 0
		}
		return detail.Timber, 0
	case v < 24:
		if m, ok := fourhallsInks[p.ink(r+8, v-8)]; ok {
			return m, 0
		}
		return detail.TimberDark, 0
	case v < 26:
		return fourhallsGold, 0
	}
	if fdiv(r, 4)&1 == 0 {
		return detail.TimberDark, 0
	}
	return detail.Timber, 0
}

// fourhallsRoundY is the height of the roundel's middle, in small cubes
// over the floor.
const fourhallsRoundY = 29*detail.Cubes + 4

// roundel is the gable over the door: a pale ring, and in it the hall's
// emblem on a field of its colour, large enough to know the hall by from
// across the ward.
func (p *fourhalls) roundel(u, y int) (m, behind detail.Material) {
	r, v := p.right(u), y-fourhallsRoundY
	dd := (2*r+1)*(2*r+1) + (2*v+1)*(2*v+1)
	switch {
	case dd > 40*40:
		return p.ashlar(u, y)
	case dd > 35*35:
		return stonePale.warm, 0
	}
	if m, ok := fourhallsInks[p.ink(fdiv(r+16, 2), fdiv(v+16, 2))]; ok {
		return m, 0
	}
	return fourhallsLooks[p.kind].field, 0
}

// jetty dresses the ring of joists under the upper storey: a board over
// the joists' ends, with dark gaps between them, and the same joists
// underneath.
func (p *fourhalls) jetty(c *detail.Context, out *detail.Block, s *fourhallsSpot) {
	g := &out.Grid
	g.Fill(detail.TimberDark)
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		p.paint(c, g, side, func(u, y int) (detail.Material, detail.Material) {
			if fmod(y, detail.Cubes) < 6 && fourhallsGap(u) && !s.corner {
				return detail.Empty, detail.TimberDark
			}
			return detail.Timber, 0
		})
	}
	if !c.Open(0, -1, 0) || s.corner {
		return
	}
	ax := along(int(s.side))
	for i := 0; i < detail.Cubes; i++ {
		for d := 0; d < detail.Cubes; d++ {
			var q [3]int
			q[ax], q[2-ax] = i, d
			if !fourhallsGap(fourhallsAlong(p, c, ax)+i) && g.At(q[0], 0, q[2]) != detail.Empty {
				g.Set(q[0], 0, q[2], detail.Timber)
			}
		}
	}
}

// fourhallsGap reports whether the small cube u along a wall is between
// two of the jetty's joists: they are giants' timbers, half a metre
// thick, with as much between them.
func fourhallsGap(u int) bool { return fmod(u+4, 2*detail.Cubes) >= detail.Cubes }

// fourhallsAlong gives the plan's small cube a block starts at along a
// level axis.
func fourhallsAlong(p *fourhalls, c *detail.Context, axis int) int {
	if axis == 0 {
		return (c.X - p.g.ox) * detail.Cubes
	}
	return (c.Z - p.g.oz) * detail.Cubes
}

// window dresses one side of a block of lit window. A window is two
// blocks high: a pale frame round it, leads across it, and its glass set
// back; the chapel's has a picture in coloured glass.
func (p *fourhalls) window(c *detail.Context, g *detail.Grid, side, y int) {
	low := y / 2 * 2 * detail.Cubes // windows stand at even heights
	p.paint(c, g, side, func(u, v int) (detail.Material, detail.Material) {
		i, j := fmod(u, detail.Cubes), v-low
		if i == 0 || i == detail.Cubes-1 || j == 0 || j == 2*detail.Cubes-1 {
			if p.kind == fourhallsLibrary || p.kind == fourhallsBarracks {
				if side == int(p.at(c.X-p.g.ox, c.Y-p.g.oy, c.Z-p.g.oz).side)^1 {
					return fourhallsOakDark, 0
				}
			}
			return stonePale.warm, 0
		}
		if p.kind == fourhallsChapel {
			if !turns[side].with {
				i = detail.Cubes - 1 - i
			}
			return detail.Empty, fourhallsGlass[fourhallsPicture(fdiv(u, detail.Cubes), fdiv(low, detail.Cubes), along(side))][14-j][i-1]
		}
		if i == 3 && p.kind != fourhallsArmoury || j == 5 || j == 10 {
			return detail.Empty, detail.Iron
		}
		return detail.Empty, detail.GlassLit
	})
}
