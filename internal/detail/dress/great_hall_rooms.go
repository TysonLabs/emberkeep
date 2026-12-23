package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The twelve hidden rooms. In each, somebody's own things, a sign that is
// also on the Great Hall's ceiling, and a mouse with a trade.

// greatCell is a hidden room being dressed. Its own frame is what a
// keeper sees who stands in the door and looks at the back wall: u from
// the left, d out from the back wall, both blocks from 0.
type greatCell struct {
	b                *greatBuild
	r                *keep.Room
	side             int // the side of the back wall that is seen
	wide, deep, high int
	x0, z0, x1, z1   int
	base             int
}

// block gives the plan's column of the room's (u, d): outside 0 to
// wide-1 and 0 to deep-1 it is in a wall.
func (r *greatCell) block(u, d int) (x, z int) {
	switch r.side {
	case 4: // the door is south, the back wall north
		return r.x0 + u, r.z0 + d
	case 5:
		return r.x1 - 1 - u, r.z1 - 1 - d
	case 0: // the door is east
		return r.x0 + d, r.z1 - 1 - u
	}
	return r.x1 - 1 - d, r.z0 + u
}

// voxel is block in voxels.
func (r *greatCell) voxel(u, d int) (vx, vz int) {
	const v = greatVox
	switch r.side {
	case 4:
		return r.x0*v + u, r.z0*v + d
	case 5:
		return r.x1*v - 1 - u, r.z1*v - 1 - d
	case 0:
		return r.x0*v + d, r.z1*v - 1 - u
	}
	return r.x1*v - 1 - d, r.z0*v + u
}

// turned turns a piece that faces the door by turn more quarters.
func (r *greatCell) turned(turn int) int { return turns[r.side].turn + turn }

// sideWall gives the seen side of the left or the right side wall, as
// somebody at the door sees them.
func (r *greatCell) sideWall(right bool) (side int) {
	switch r.side {
	case 4:
		side = 0
	case 5:
		side = 1
	case 0: // looking west: the left is south, whose wall faces north
		side = 5
	default:
		side = 4
	}
	if right {
		side ^= 1
	}
	return side
}

// on stands a piece on a block of type t whose top is y over the floor.
func (r *greatCell) on(t world.BlockID, piece string, u, d, y, up, turn int) {
	vx, vz := r.voxel(u, d)
	r.b.pile(t, piece, vx, r.base+y, vz, up, r.turned(turn))
}

func (r *greatCell) floor(piece string, u, d, turn int) {
	r.on(world.Flagstone, piece, u, d, 0, 0, turn)
}

// hang hangs a piece from the ceiling.
func (r *greatCell) hang(piece string, u, d, drop, turn int) {
	vx, vz := r.voxel(u, d)
	r.b.hang(world.MossStone, piece, vx, r.base+r.high, vz, drop, r.turned(turn))
}

// plane is the block of a side wall, or of the back one, on the axis its
// side looks along.
func (r *greatCell) plane(side int) int {
	return [6]int{0: r.x0 - 1, 1: r.x1, 4: r.z0 - 1, 5: r.z1}[side]
}

// back leans a piece on the back wall: t is the wall's type.
func (r *greatCell) back(t world.BlockID, piece string, u, y int) {
	vx, vz := r.voxel(u, 0)
	r.b.lean(t, r.side, piece, r.plane(r.side), greatPick(along(r.side) == 0, vx, vz), r.base*greatVox+y, 0)
}

// wall leans a piece on a side wall, d voxels out from the back wall.
func (r *greatCell) wall(right bool, piece string, d, y int) {
	side := r.sideWall(right)
	vx, vz := r.voxel(0, d)
	r.b.lean(world.MossStone, side, piece, r.plane(side), greatPick(along(side) == 0, vx, vz), r.base*greatVox+y, 0)
}

// paint paints a picture on a side wall: its middle d stitches out from
// the back wall, its foot y stitches up.
func (r *greatCell) paint(right bool, a *greatArt, d, y int) {
	side := r.sideWall(right)
	low := greatPick(along(side) == 0, r.x0, r.z0)
	n := greatPick(along(side) == 0, r.x1-r.x0, r.z1-r.z0) * 4
	du := d - a.wide/2
	if r.side == 5 || r.side == 1 { // the back wall is at the axis's high end
		du = n - d - (a.wide - a.wide/2)
	}
	r.b.onWall(world.MossStone, side, a, &greatCloth, r.plane(side), low, r.base, du, y, 1)
}

// greatRooms is what is in each room, by its id. A room of the plan that
// is not here has its walls, its sign and nothing else.
var greatRooms = map[string]struct {
	mouse string
	rug   string
	dress func(r *greatCell)
}{
	"herb_nook": {"9", "", func(r *greatCell) {
		for i := 0; i < 9; i++ {
			r.hang("great_hall_herb_bunch", 24+48*(i%3), 40+28*(i/3), 0, i)
		}
		r.hang("great_hall_hang_basket", 16, 24, 0, 0)
		r.hang("great_hall_hang_basket", 126, 24, 0, 0)
		r.shelves(false, "great_hall_alcove_jars", "great_hall_alcove_tools")
		r.wall(true, "halls_jar_shelf", 30, 26)
		r.wall(true, "fourhalls_pegs_cloaks", 74, 40)
		r.wall(true, "great_hall_alcove_jars", 30, 60)
	}},
	"root_store": {"10", "vVo", func(r *greatCell) {
		r.on(world.Chest, "great_hall_carrot_giant", 80, 8, 1, 0, 0)
		r.on(world.Barrel, "great_hall_turnip", 11, 11, 2, 0, 0)
		r.floor("great_hall_turnip", 40, 30, 1)
		r.on(world.Barrel, "great_hall_turnip", 165, 11, 2, 0, 2)
		r.floor("great_hall_pumpkin", 134, 32, 0)
		for _, u := range []int{30, 58, 118, 146} {
			r.hang("great_hall_onion_string", u, 16, 0, 0)
		}
		r.shelves(false, "great_hall_alcove_jars", "great_hall_alcove_tools")
		r.shelves(true, "great_hall_alcove_jars", "great_hall_alcove_jars")
		r.wall(false, "great_hall_larder_sign_8", 142, 62)
	}},
	"quartermaster_store": {"11", "tlt", func(r *greatCell) {
		// Spare things in threes, and every label right.
		for i, u := range []int{36, 72, 108} {
			r.back(world.MossStone, "great_hall_button_giant", u, 36-i%2*12)
		}
		r.on(world.Crate, "great_hall_boots_small", 8, 22, 1, 0, 0)
		r.floor("fourhalls_boots", 98, 30, 0)
		r.on(world.Crate, "great_hall_boots_small", 136, 22, 1, 0, 0)
		r.on(world.Barrel, "fourhalls_helmet", 11, 11, 2, 0, 0)
		r.on(world.Barrel, "hearthyard_rope_coils", 131, 8, 2, 0, 0)
		r.on(world.Chest, "great_hall_boots_small", 56, 8, 1, 0, 0)
		r.on(world.Chest, "great_hall_boots_small", 70, 8, 1, 0, 0)
		r.shelves(false, "great_hall_alcove_tools", "great_hall_alcove_tools")
		r.shelves(true, "great_hall_alcove_jars", "great_hall_alcove_tools")
		r.wall(true, "great_hall_larder_sign_7", 28, 56)
		r.wall(true, "great_hall_larder_sign_14", 70, 56)
	}},
	"captains_strongroom": {"12", "rmr", func(r *greatCell) {
		r.on(world.Crate, "great_hall_helmet_giant", 11, 28, 1, 0, 0)
		r.on(world.Crate, "fourhalls_footlocker", 164, 31, 1, 0, 1)
		// Face to the wall, where nobody should look: the captain's bear.
		r.on(world.Barrel, "great_hall_rag_bear", 167, 8, 2, 0, 2)
		r.on(world.Barrel, "great_hall_candle_stub_b", 8, 8, 2, 0, 0)
		r.back(world.MossStone, "fourhalls_shield_oak", 48, 34)
		r.back(world.MossStone, "fourhalls_shield_wave", 128, 34)
		r.paint(false, greatMedals, 10, 9)
		r.paint(false, greatMedals, 26, 9)
		r.shelves(true, "great_hall_alcove_tools", "great_hall_alcove_books")
	}},
	"reading_nook": {"13", "pmp", func(r *greatCell) {
		r.floor("great_hall_book_open", 72, 32, 0)
		r.floor("great_hall_cushion_heap", 118, 40, 1)
		r.floor("cat_sleeping", 26, 40, 1)
		r.floor("great_hall_book_small", 98, 60, 1)
		r.paint(false, greatABC, 17, 8)
		r.paint(true, greatFrogs, 17, 8)
	}},
	"locked_stacks": {"14", "nGn", func(r *greatCell) {
		r.floor("fourhalls_open_book", 88, 30, 0)
		// One book stands a hand out from the shelf, and glows.
		r.b.lean(world.Bookshelf, r.side, "great_hall_book_glow", r.plane(r.side)+greatPick(r.side == 4 || r.side == 0, 1, -1), r.uAlong(40), (r.base+2)*greatVox+1, 0)
		r.floor("great_hall_candle_stub_c", 118, 30, 0)
		r.floor("fourhalls_book_stack", 140, 34, 0)
		r.shelves(false, "great_hall_alcove_books", "great_hall_alcove_books")
		r.shelves(true, "great_hall_alcove_books", "great_hall_alcove_books")
	}},
	"cold_furnace": {"15", "bwb", func(r *greatCell) {
		r.paint(false, greatFrost, 16, 0)
		r.paint(true, greatFrost.flip(), 16, 0)
		r.wall(false, "great_hall_bellows", 60, 90)
		r.wall(true, "fourhalls_tool_board", 60, 34)
		r.floor("bucket", 26, 30, 0)
		r.floor("fourhalls_coal_heap", 118, 30, 0)
	}},
	"smiths_vault": {"16", "oao", func(r *greatCell) {
		r.on(world.Chest, "great_hall_ingot_castle", 80, 8, 1, 0, 0)
		r.back(world.MossStone, "great_hall_key_board", 40, 36)
		r.back(world.MossStone, "great_hall_horseshoe_giant", 124, 66)
		r.on(world.Crate, "fourhalls_ingots", 8, 28, 1, 0, 1)
		r.on(world.Crate, "fourhalls_ingots", 167, 28, 1, 0, 1)
		r.shelves(false, "great_hall_alcove_tools", "great_hall_alcove_tools")
		r.shelves(true, "great_hall_alcove_tools", "great_hall_alcove_jars")
	}},
	"bell_ringers_hideaway": {"17", "mtm", func(r *greatCell) {
		r.hang("great_hall_handbell_row", 72, 22, 14, 0)
		r.hang("great_hall_hammock", 72, 80, 0, 0)
		r.wall(false, "great_hall_ear_muffs", 40, 44)
		r.wall(false, "fourhalls_pegs_cloaks", 84, 60)
		r.wall(true, "great_hall_lute", 40, 14)
		r.shelves(true, "", "great_hall_alcove_books")
		r.floor("great_hall_bedroll", 24, 40, 0)
	}},
	"scribes_cell": {"18", "klk", func(r *greatCell) {
		r.floor("great_hall_quill_giant", 56, 26, 0)
		r.on(world.Chest, "great_hall_candle_stub_a", 71, 9, 1, 0, 0)
		r.paint(true, greatBlot, 17, 6)
		r.shelves(false, "great_hall_alcove_books", "great_hall_alcove_books")
		r.floor("great_hall_letter", 114, 38, 1)
		r.floor("great_hall_letter", 28, 44, 0)
	}},
	"ember_shrine": {"19", "R*R", func(r *greatCell) {
		// The quietest room: candles, and paper stars over head.
		for i, p := range [][2]int{{54, 14}, {48, 24}, {50, 36}, {58, 42}, {68, 46}, {78, 46}, {88, 42}, {94, 34}, {96, 24}, {90, 14}, {40, 32}, {104, 30}, {62, 52}, {84, 52}} {
			r.floor("great_hall_candle_stub_"+string("abc"[(i*2+i/3)%3]), p[0], p[1], i)
		}
		for i, p := range [][2]int{{24, 20}, {120, 24}, {40, 56}, {104, 60}, {72, 84}, {20, 92}, {124, 96}} {
			r.hang("great_hall_paper_star", p[0], p[1], i%3*8, 0)
		}
	}},
	"giants_toy_room": {"20", "rmb", func(r *greatCell) {
		r.on(world.Chest, "great_hall_toy_keep", 64, 8, 1, 0, 0)
		r.on(world.Crate, "great_hall_letter_blocks", 9, 31, 1, 0, 1)
		r.floor("great_hall_spinning_top", 118, 44, 0)
		r.on(world.Barrel, "great_hall_rag_bear", 9, 8, 2, 0, 0)
		r.on(world.Barrel, "great_hall_drum", 130, 14, 2, 0, 0)
		r.paint(true, greatHeights, 22, 0)
		r.shelves(false, "great_hall_alcove_books", "great_hall_alcove_jars")
		r.floor("great_hall_toy_horse", 26, 56, 1)
		r.hang("great_hall_kite", 110, 56, 0, 1)
	}},
}

// uAlong gives the voxel along the back wall that is u from its left.
func (r *greatCell) uAlong(u int) int {
	vx, vz := r.voxel(u, 0)
	return greatPick(along(r.side) == 0, vx, vz)
}

// shelves makes two niches in a side wall, painted deep, with a shallow
// front of things in each ("" leaves one out).
func (r *greatCell) shelves(right bool, first, second string) {
	for i, p := range []string{first, second} {
		if p == "" {
			continue
		}
		d := 10 + 21*i
		if r.deep < 9 {
			d = 9 + 17*i
		}
		r.paint(right, greatAlcove, d, 6)
		piece := d*4 - 1
		r.wall(right, p, piece, 6*4+4)
	}
}

// greatRoom makes the table of one hidden room.
func greatRoom(s detail.Site, room *keep.Room) *greatBuild {
	x0, y0, z0, x1, y1, z1 := room.Inside()
	lo, hi := [3]int{x0 - 1, y0 - 1, z0 - 1}, [3]int{x1 + 1, y1 + 1, z1 + 1}
	r := &greatCell{r: room, high: y1 - y0, x0: x0, z0: z0, x1: x1, z1: z1, base: y0}
	r.wide, r.deep = x1-x0, z1-z0
	switch room.Facing {
	case "south":
		r.side = 4
		hi[2] += room.Pass
	case "north":
		r.side = 5
		lo[2] -= room.Pass
	case "east":
		r.side, r.wide, r.deep = 0, z1-z0, x1-x0
		hi[0] += room.Pass
	default:
		r.side, r.wide, r.deep = 1, z1-z0, x1-x0
		lo[0] -= room.Pass
	}
	b := greatNew(s, room.Name, lo, hi)
	r.b = b
	b.kinds[world.MossStone] = greatCourses(&greatStoneWarm, 1)
	b.kinds[world.Ivy] = greatIvy
	b.room = func(x, y, z int) bool {
		return x >= x0-1 && x <= x1 && y >= y0-1 && y <= y1 && z >= z0-1 && z <= z1
	}
	is := greatRooms[room.ID]
	if room.ID == "locked_stacks" {
		b.kinds[world.Bookshelf] = func(c *detail.Context, g *detail.Grid) { greatBooksOf(c, g, true) }
	}
	if room.ID == "cold_furnace" {
		// Not out: asleep, banked under its ash.
		b.kinds[world.Embers] = func(c *detail.Context, g *detail.Grid) { greatCoals(c, g, 1) }
	}
	b.kinds[world.KeepStonePale] = greatPedestal

	// The sign, on the back wall over what stands there: small where the
	// wall is all books.
	behind := world.MossStone
	if room.Dress == keep.DressGarden {
		behind = world.Ivy
	}
	sign := greatSignOf(room.ID)
	framed := greatNewArt(sign.wide+4, sign.high+2, '.')
	framed.rect(0, 0, 1, 1, '*')
	framed.rect(framed.wide-1, 0, 1, 1, '*')
	framed.rect(0, framed.high-1, 1, 1, '*')
	framed.rect(framed.wide-1, framed.high-1, 1, 1, '*')
	framed.draw(sign, 2, 1, 1)
	low := greatPick(along(r.side) == 0, x0, z0)
	du, dv := (4*r.wide-framed.wide)/2, 4*r.high-framed.high-5
	if room.Dress == keep.DressBooks {
		framed.unit = 1
		du, dv = 8*(r.wide/2)+4-framed.wide/2, 8*r.high-framed.high
		if framed.wide > 8 {
			du = 8*(r.wide/2) - 2
		}
	}
	b.onWall(behind, r.side, framed, &greatCloth, r.plane(r.side), low, y0, du, dv, 1)

	if is.rug != "" {
		// Under the place where the loot chest stands.
		n := 5 + (r.wide+1)%2 // in the middle, whether the room is odd or even
		rx, rz := x0+(x1-x0-n)/2, z0+(z1-z0-n)/2
		b.onFlat(true, greatRug(4*n, is.rug, nil), &greatCloth, rx, y0-1, rz, 0, 0, 1, func(int, int) world.BlockID { return world.Flagstone })
	}
	if is.dress != nil {
		is.dress(r)
	}
	if is.mouse != "" {
		r.wall(false, "great_hall_mouse_door_"+is.mouse, (r.deep-2)*greatVox+8, 0)
	}
	return b
}

// greatIvy is ivy over the stone, in three greens with white flowers.
func greatIvy(c *detail.Context, g *detail.Grid) {
	g.Fill(greatMossDark)
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		base := [3]int{c.X, 0, c.Z}[along(side)] * 4
		for a := 0; a < 4; a++ {
			for v := 0; v < 4; v++ {
				h := detail.Hash(base+a, c.Y*4+v, side, greatSaltLeaf)
				m := greatLeaf
				switch {
				case h%4 == 0:
					m = greatMossDark
				case h%5 == 0:
					m = greatLeafPale
				}
				for i := 0; i < 4; i++ {
					x, y, z := face(side, a*2+i%2, v*2+i/2, 0)
					g.Set(x, y, z, m)
				}
				if h>>8%14 == 0 {
					x, y, z := face(side, a*2, v*2+1, 0)
					g.Set(x, y, z, greatLinen)
				}
			}
		}
	}
}

// greatPedestal is a shrine's pedestal: pale stone with a band of gold.
func greatPedestal(c *detail.Context, g *detail.Grid) {
	stoneDress(c, g)
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for a := 0; a < detail.Cubes; a++ {
			x, y, z := face(side, a, 5, 0)
			g.Set(x, y, z, greatGold)
			if a%4 < 2 {
				x, y, z = face(side, a, 3, 0)
				g.Set(x, y, z, greatGoldDim)
			}
		}
	}
	greatRound(c, g, 1)
}
