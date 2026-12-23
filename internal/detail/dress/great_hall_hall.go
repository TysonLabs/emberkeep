package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Great Hall itself: supper is on the table.

// greatVox is a block's place in voxels.
const greatVox = detail.Voxels

// greatHall makes the hall's table. Its numbers are the plan's: the box
// inside its walls, its floor (y0) and its ceiling (top).
func greatHall(s detail.Site, h *keep.Hall) *greatBuild {
	b := greatNew(s, "the "+h.Name,
		[3]int{h.Min[0] + 1, h.Base - 1, h.Min[1] + 1},
		[3]int{h.Max[0] - 1, h.Base + h.Inside + 1, h.Max[1] - 1})
	b.kinds[world.StainedGlass] = nil // only the windows
	x0, z0, x1, z1 := h.Min[0]+h.Wall, h.Min[1]+h.Wall, h.Max[0]-h.Wall, h.Max[1]-h.Wall
	y0, top := h.Base, h.Base+h.Inside

	greatCeiling(b, s.Plan, x0, z0, x1, z1, top)
	greatWindows(b, h, y0)
	greatHallWalls(b, h, x0, z0, x1, z1, y0)
	greatPillars(b, h, x0, z0, x1, z1, y0, top)
	greatDais(b, x0, z0, x1, z1, y0)

	table, hearth, chandelier := 0, 0, 0
	for _, pc := range s.Plan.Pieces {
		in := pc.At[0] >= x0 && pc.At[0] < x1 && pc.At[2] >= z0 && pc.At[2] < z1 && pc.At[1] >= y0 && pc.At[1] < top
		if !in {
			continue
		}
		switch pc.File {
		case "banquet_table":
			greatTable(b, pc.At, table)
			table++
		case "fireplace":
			greatHearth(b, pc.At, hearth, x0, x1)
			hearth++
		case "chandelier":
			greatChandelier(b, pc.At, chandelier)
			chandelier++
		case "giant_throne":
			greatThrone(b, pc.At, pc.At[0] < 0)
		}
	}
	return b
}

func greatCeiling(b *greatBuild, p *keep.Plan, x0, z0, x1, z1, top int) {
	b.onFlat(false, greatStarMap(p, x1-x0, z1-z0), &greatCloth, x0, top, z0, 0, 0, 2,
		func(x, z int) world.BlockID { return world.Flagstone })
}

// greatWindows puts a story in each window: the plan's own rule for where
// a window is (keep.Hall.openings), and one block behind the outer face.
func greatWindows(b *greatBuild, h *keep.Hall, y0 int) {
	stories := map[string][]func() *greatArt{
		// from the middle of the wall out: the middle, then one either side
		"north": {greatHeartfire, greatGateOpened, greatCarrying, greatLongWalk, greatSpark},
		"south": {greatAutumn, greatSummer, greatWinter, greatSpring},
		"west":  {greatBellRinger, greatGardener, greatLibrarian},
		"east":  {greatBaker, greatCaptain, greatSmith},
	}
	for _, w := range []struct {
		way  string
		side int // the side of the glass the room sees
	}{{"north", 4}, {"south", 5}, {"west", 0}, {"east", 1}} {
		lo, hi := h.Min[0], h.Max[0]
		if w.side < 2 {
			lo, hi = h.Min[1], h.Max[1]
		}
		plane := map[string]int{"north": h.Min[1] + 1, "south": h.Max[1] - 2, "west": h.Min[0] + 1, "east": h.Max[0] - 2}[w.way]
		door := 0
		for _, d := range h.Doors {
			if d.Side == w.way {
				door = d.Width
			}
		}
		n := 0
		mid := lo + hi
		for off := 0; mid+off+h.Windows.Width <= 2*(hi-2*h.Wall); off += 2 * h.Windows.Spacing {
			for _, c := range []int{mid + off, mid - off} {
				if door > 0 && iabs(c-mid) < door+h.Windows.Width+2*h.Wall {
					continue
				}
				if n < len(stories[w.way]) {
					a := stories[w.way][n]()
					n++
					b.onWall(world.StainedGlass, w.side, a, &greatGlass, plane, (c-h.Windows.Width)/2, y0+h.Windows.Sill, 0, 0, detail.Cubes)
				}
				if off == 0 {
					break
				}
			}
		}
	}
}

// greatHallWalls hangs the tapestries, the shelf of crockery and the
// keepers' coats, and opens the great door.
func greatHallWalls(b *greatBuild, h *keep.Hall, x0, z0, x1, z1, y0 int) {
	for i, t := range []struct{ side, w, low int }{
		{0, x0 - 1, z0 + 2}, {0, x0 - 1, z1 - 13}, {1, x1, z0 + 2}, {1, x1, z1 - 13},
	} {
		if i >= len(greatTapestries) {
			break
		}
		const y = 3
		b.onWall(world.KeepStone, t.side, greatTapestries[i](), &greatCloth, t.w, t.low, y0+y, 0, 0, 2)
		for k := 0; k < 2; k++ {
			mid := (t.low+2+4*k)*greatVox + greatDown(t.side)
			b.lean(world.KeepStone, t.side, "great_hall_rod_long", t.w, mid, (y0+y+10)*greatVox, 0)
			b.lean(world.KeepStone, t.side, "great_hall_fringe", t.w, mid, (y0+y)*greatVox-1, 0)
		}
	}
	// The south wall: the giants' crockery high up, and under it, at a
	// keeper's own height, a keeper's coats.
	for i := 0; i < 5; i++ {
		for _, x := range []int{x0 + 4 + 4*i, x1 - 5 - 4*i} {
			b.lean(world.KeepStone, 5, "great_hall_plate_shelf", z1, x*greatVox+8, (y0+4)*greatVox, 0)
		}
	}
	for _, x := range []int{-14, 14} {
		b.lean(world.KeepStone, 5, "fourhalls_pegs_cloaks", z1, x*greatVox, y0*greatVox+42, 0)
	}
	b.lean(world.KeepStone, 5, "great_hall_ear_muffs", z1, 18*greatVox, y0*greatVox+36, 0)
	for _, d := range h.Doors {
		if d.Side != "south" {
			continue
		}
		mid := (h.Min[0] + h.Max[0]) / 2
		leaf := greatDoorLeaf(d.Height)
		b.onWall(world.KeepStone, 0, leaf, &greatDoorKey, mid-d.Width/2-1, z1, y0, 0, 0, 2)
		b.onWall(world.KeepStone, 1, leaf.flip(), &greatDoorKey, mid+d.Width/2, z1, y0, 0, 0, 2)
	}
}

// greatDown is what to add to a voxel in the middle of a wall's span so
// that a piece of even width, whose anchor is right of its middle, sits
// on the span: a piece turned to face east or north grows the other way.
func greatDown(side int) int {
	if side == 0 || side == 5 {
		return -1
	}
	return 0
}

// greatPillars rounds the eight pillars, each of drums four blocks high, bands them with gold, puts a
// beast on each at a keeper's eye, and springs a brace from each head.
// Where they stand is keep.Hall.furnish's rule.
func greatPillars(b *greatBuild, h *keep.Hall, x0, z0, x1, z1, y0, top int) {
	mid := h.Min[0] + h.Max[0]
	dais := (z1 - z0) / 5
	beast := 0
	for _, pz := range []int{z1 - 9, z0 + dais + 6} {
		for _, side := range []int{-1, 1} {
			for off := 21; mid/2+off+2 < x1; off += 14 {
				c := mid + side*(2*off+1)
				px := (c-1)/2 - 1
				for x := px; x < px+3; x++ {
					for z := pz; z < pz+3; z++ {
						if x == px+1 && z == pz+1 {
							continue
						}
						for y := y0 + 2; y < top-3; y++ {
							band, joint := (y-y0-8)%16 == 0, y%4 == 0
							b.at(world.KeepStonePale, x, y, z).draw = func(c *detail.Context, g *detail.Grid) {
								g.Fill(stonePale.body)
								if joint {
									for _, s := range walls {
										for a := 0; a < detail.Cubes; a++ {
											if open(c, s) {
												cx, cy, cz := face(s, a, 0, 0)
												g.Set(cx, cy, cz, stonePale.mortar)
											}
										}
									}
								}
								if band {
									for _, s := range walls {
										if !open(c, s) {
											continue
										}
										for a := 0; a < detail.Cubes; a++ {
											for v := 3; v < 5; v++ {
												cx, cy, cz := face(s, a, v, 0)
												g.Set(cx, cy, cz, greatGold)
											}
										}
									}
								}
								greatRound(c, g, 2)
							}
						}
					}
				}
				// The beast looks to the aisle.
				see, wall := 0, px+2
				if side > 0 {
					see, wall = 1, px
				}
				b.onWall(world.KeepStonePale, see, greatBeasts[beast%len(greatBeasts)], &greatCloth, wall, pz, y0+2, 0, 0, 1)
				// Braces from the head, to the aisle and away from it.
				for _, s := range []int{0, 1} {
					w := px + 2
					if s == 1 {
						w = px
					}
					b.lean(world.KeepStoneDark, s, "great_hall_truss_brace", w, (pz+1)*greatVox+8, top*greatVox-1, 0)
				}
				if beast == 1 {
					// Mouse door 1, the cheesemonger, faces who comes in.
					b.lean(world.KeepStoneDark, 4, "great_hall_mouse_door_1", pz+2, (px+1)*greatVox+8, y0*greatVox, 0)
				}
				beast++
			}
		}
	}
	// Tassels along the aisle, where the cloth ends.
	for z := z0 + dais; z < z1; z++ {
		for _, x := range []int{mid/2 - 5, mid/2 + 4} {
			turn := 0
			if x < mid/2 {
				turn = 2
			}
			b.stand(world.Flagstone, "great_hall_carpet_fringe", x*greatVox+greatPick(turn == 2, 13, 2), y0, z*greatVox+8, turn)
		}
	}
}

func greatPick(is bool, a, b int) int {
	if is {
		return a
	}
	return b
}

// greatDais bands the dais's edge with diamonds, and has the chandler's
// mouse door in its foot.
func greatDais(b *greatBuild, x0, z0, x1, z1, y0 int) {
	front := z0 + (z1-z0)/5 - 1 // the step
	reach := (x1 - x0) * 2 / 5
	mid := (x0 + x1) / 2
	b.onWall(world.KeepStonePale, 4, greatDiamonds(2*reach-2), &greatCloth, front-1, mid-reach+1, y0+1, 0, 0, 1)
	b.lean(world.KeepStonePale, 4, "great_hall_mouse_door_2", front, (mid-30)*greatVox+8, y0*greatVox, 0)
	// A ball of wool by the east throne: one of them knits.
	b.stand(world.KeepStonePale, "great_hall_wool_ball", (mid+15)*greatVox+8, y0+2, (front-3)*greatVox, 1)
	b.stand(world.KeepStonePale, "cat_sleeping", (mid-1)*greatVox, y0+2, (front-3)*greatVox, 0)
	b.stand(world.KeepStonePale, "great_hall_cushion_heap", (mid-27)*greatVox, y0+2, (front-6)*greatVox, 3)
	b.stand(world.KeepStonePale, "great_hall_lute", (mid+28)*greatVox, y0+2, (front-7)*greatVox-1, 0)
	b.stand(world.KeepStonePale, "great_hall_drum", (mid+31)*greatVox, y0+2, (front-5)*greatVox, 0)
}

// greatThrone carves one throne, and lays the keepers' gifts at its foot.
// at is the plan's piece, 11 wide and 9 deep, its seat 9 wide.
func greatThrone(b *greatBuild, at [3]int, west bool) {
	x, y, z := at[0], at[1], at[2]
	carving := greatNewArt(36, 20, 'W')
	if west { // an oak with an owl in it
		carving.rect(16, 9, 4, 9, 'g')
		carving.rect(10, 17, 16, 2, 'g')
		carving.rect(6, 18, 24, 1, 'g')
		carving.disc(36, 14, 15, 'v')
		carving.disc(22, 16, 9, 'v')
		carving.disc(50, 16, 9, 'v')
		carving.draw(greatRows("G..G", "GGGG", "GkGk", "GGGG", ".GG."), 16, 4, 1)
	} else { // a sun over hills, and a hare
		carving.disc(36, 26, 17, 'm')
		carving.disc(36, 26, 11, 'G')
		for i := 0; i < 5; i++ {
			carving.rect(3+7*i, 2+i%2, 2, 3, 'm')
		}
		carving.rect(0, 14, 36, 6, 'v')
		carving.rect(4, 12, 10, 2, 'v')
		carving.rect(22, 11, 11, 3, 'v')
		carving.draw(greatRows("l.l...", "l.l...", "lll...", "lklll.", "lllll.", ".l.ll."), 6, 9, 1)
	}
	carving.rect(0, 0, 36, 1, 'G')
	carving.rect(0, 0, 1, 20, 'G')
	carving.rect(35, 0, 1, 20, 'G')
	b.onWall(world.KeepStonePale, 4, carving, &greatCloth, z+7, x+1, y+1, 0, 0, 1)
	// The arms' ends are inlaid with gold.
	for _, ax := range []int{x + 1, x + 2, x + 8, x + 9} {
		b.onWall(world.KeepStonePale, 4, greatRows("GGGG", "G..G", "G..G", "GGGG"), &greatCloth, z+7, ax, y+9, 0, 0, 1)
	}
	for _, s := range []struct{ side, w int }{{1, x + 1}, {0, x + 9}} {
		b.lean(world.KeepStonePale, s.side, "great_hall_throne_tassel", s.w, z*greatVox+8, (y+20)*greatVox-1, 0)
	}
	gifts := []struct {
		piece string
		turn  int
	}{{"great_hall_gift_1", 0}, {"shore_boat", 1}, {"great_hall_gift_3", 0}, {"great_hall_jar_firefly", 0}}
	if west {
		b.drape(world.KeepStonePale, 1, "great_hall_blanket_knit", x+1, (z+5)*greatVox, y+10)
	} else {
		gifts = gifts[:0]
		for _, g := range []string{"hearthfolk_gift_loaf", "great_hall_gift_6", "great_hall_gift_7", "great_hall_gift_8"} {
			gifts = append(gifts, struct {
				piece string
				turn  int
			}{g, 0})
		}
	}
	for i, g := range gifts {
		b.stand(world.KeepStoneDark, g.piece, (x+1)*greatVox+8+i*42, y+1, (z+8)*greatVox+6, g.turn)
	}
}

// greatHearth lights a fireplace. at is the plan's piece, turned so that
// it is 4 deep and 9 long; x0 and x1 are the hall's own walls.
func greatHearth(b *greatBuild, at [3]int, n, x0, x1 int) {
	y, z := at[1], at[2]
	mid := (z+4)*greatVox + 8 // the middle of its nine blocks
	west := at[0] == x0
	side, back, coals, front, turn := 0, x0-1, x0+1, x0+3, 3
	if !west {
		side, back, coals, front, turn = 1, x1, x1-2, x1-4, 1
	}
	in := greatPick(west, 1, -1)
	// Seven stones over and beside the opening, sandstone in turn, and
	// soot up the back.
	arch := greatNewArt(36, 24, '.')
	for i := 0; i < 5; i++ {
		if i%2 == 0 {
			arch.rect(4, 4+4*i, 4, 4, 's')
			arch.rect(28, 4+4*i, 4, 4, 's')
		}
	}
	b.onWall(world.KeepStone, side, arch, &greatCloth, coals+in, z, y, 0, 0, 1)
	soot := greatNewArt(20, 20, '.')
	for i := 0; i < 5; i++ {
		soot.rect(i, 16-4*i, 20-2*i, 4, 'a')
	}
	b.onWall(world.KeepStone, side, soot, &greatCloth, back+in, z+2, y+1, 0, 4, 1)

	cx := coals*greatVox + 8
	gap := mid - 2*greatVox // the way in between the two tables
	b.pile(world.Embers, "great_hall_log_burning", cx, y+2, mid-4, 0, turn)
	b.pile(world.Embers, "great_hall_log_burning", cx-3*in, y+2, mid+6, 9, turn)
	for i, dz := range []int{-14, 2, 15} {
		b.pile(world.Embers, "great_hall_flame_low", cx-3*in, y+2, mid+dz, greatPick(i == 1, 20, 10), turn)
	}
	b.stand(world.KeepStoneDark, "great_hall_fire_dogs", (coals+in)*greatVox+8+4*in, y+1, mid, turn)
	b.hang(world.KeepStone, "great_hall_crane_pot", cx+2*in, y+6, mid-12, 0, turn)

	// The mantel, five blocks between its lanterns.
	mantel := func(piece string, dz, t int) {
		b.stand(world.KeepStoneDark, piece, front*greatVox+8+2*in, y+7, mid+dz, t)
	}
	if west {
		mantel("great_hall_clock_giant", 0, turn)
		mantel("great_hall_mug_giant", -28, turn)
		mantel("great_hall_candle_stub_b", 26, turn)
		b.onWall(world.KeepStone, side, greatPortrait(), &greatCloth, coals+in, z+2, y+10, 0, -2, 2)
	} else {
		mantel("great_hall_toy_horse", 0, turn)
		mantel("great_hall_jar_herbs", -28, turn)
		mantel("great_hall_candle_stub_c", 20, turn)
		mantel("great_hall_candle_stub_a", 30, turn)
		b.lean(world.KeepStone, side, "great_hall_ladle_and_sword", coals+in, mid, (y+9)*greatVox+6, 0)
	}
	// The rug before it, with somebody's book left open.
	b.stand(world.Flagstone, "great_hall_rug_hearth", (front+4*in)*greatVox, y, gap, 0)
	b.stand(world.Flagstone, "great_hall_cushion_heap", (front+9*in)*greatVox, y, gap, turn)
}

// greatChandelier hangs wax from a chandelier's ring. at is the plan's
// piece, 11 blocks square, its ring at its foot.
func greatChandelier(b *greatBuild, at [3]int, n int) {
	for i, d := range [][2]int{{5, 0}, {0, 5}, {10, 4}, {4, 10}, {2, 1}, {8, 9}} {
		if detail.Hash(i, n, 0, greatSaltThing)%3 == 0 {
			continue
		}
		b.hang(world.Iron, "great_hall_wax_drip", (at[0]+d[0])*greatVox+8, at[1], (at[2]+d[1])*greatVox+8, 0, 0)
	}
}

// greatDish is a thing on a table: at (vx, vz) voxels from the board's
// north-west corner, turned.
type greatDish struct {
	piece    string
	vx, vz   int
	turn, up int
}

// greatTableOf is one table's supper and its colour.
type greatTableOf struct {
	colour string
	cloth  byte
	dishes []greatDish
}

// The middles of a table's five bays, between its lanterns, in voxels
// from its west end.
const greatBayA, greatBayB, greatBayC, greatBayD, greatBayE = 22, 104, 200, 296, 366

var greatTables = []greatTableOf{
	{"red", 'r', []greatDish{ // bread and cheese
		{"great_hall_bread_board", greatBayA, 24, 1, 0},
		{"great_hall_bread_slice", greatBayA, 14, 0, 3}, {"great_hall_bread_slice", greatBayA, 22, 0, 3}, {"great_hall_bread_slice", greatBayA + 2, 31, 0, 3},
		{"great_hall_loaf_giant", greatBayB, 24, 0, 0},
		{"great_hall_cheese_wheel", greatBayC, 24, 0, 0}, {"great_hall_cheese_wedge", greatBayC, 25, 0, 14},
		{"great_hall_loaf_plait", greatBayD - 4, 16, 0, 0}, {"great_hall_jug", greatBayD + 6, 36, 0, 0},
		{"great_hall_apple", greatBayE, 12, 0, 0}, {"great_hall_apple", greatBayE + 9, 20, 1, 0}, {"great_hall_apple", greatBayE - 3, 38, 2, 0},
	}},
	{"teal", 't', []greatDish{ // pies and fruit
		{"great_hall_pie_small", greatBayA - 8, 14, 0, 0}, {"great_hall_pie_small", greatBayA + 10, 32, 1, 0},
		{"great_hall_pie_tower", greatBayB, 24, 0, 0},
		{"great_hall_fruit_bowl", greatBayC, 34, 0, 6},
		{"great_hall_pie_cut", greatBayD - 2, 18, 0, 0}, {"great_hall_jug", greatBayD + 6, 38, 3, 0},
		{"great_hall_pear", greatBayE, 14, 0, 0}, {"great_hall_nut_heap", greatBayE - 1, 34, 1, 0},
	}},
	{"mustard", 'm', []greatDish{ // soup and stories
		{"great_hall_bowl_stack", greatBayA, 24, 0, 0},
		{"great_hall_soup_pot", greatBayB, 24, 0, 0}, {"great_hall_ladle_giant", greatBayB - 24, 33, 0, 0},
		{"great_hall_book_open", greatBayC, 28, 0, 0}, {"great_hall_candle_stub_c", greatBayC - 24, 12, 0, 0}, {"great_hall_candle_stub_a", greatBayC - 14, 8, 0, 0}, {"great_hall_candle_stub_b", greatBayC + 24, 12, 0, 0},
		{"great_hall_mug_giant", greatBayD - 12, 14, 0, 0}, {"great_hall_mug_giant", greatBayD + 10, 34, 2, 0},
		{"great_hall_letter", greatBayE - 1, 12, 1, 0}, {"great_hall_spectacles", greatBayE, 36, 0, 0},
	}},
	{"plum", 'p', []greatDish{ // cake and games
		{"great_hall_napkin", greatBayA, 14, 0, 0}, {"great_hall_bun_heap", greatBayA, 34, 0, 0},
		{"great_hall_cake_tier", greatBayB, 24, 0, 0},
		{"great_hall_board_game", greatBayC, 24, 0, 0},
		{"great_hall_honey_pot", greatBayD - 11, 16, 0, 0}, {"great_hall_bun_heap", greatBayD + 8, 32, 0, 0},
		{"great_hall_dice_giant", greatBayE - 6, 14, 0, 0}, {"great_hall_dice_giant", greatBayE + 5, 32, 1, 0},
	}},
}

// greatTable lays one table. at is the plan's piece: 24 long, its board
// three deep from the second block south, its top 4 up; a bench each side.
func greatTable(b *greatBuild, at [3]int, n int) {
	x, y, z := at[0], at[1], at[2]
	t := &greatTables[n%len(greatTables)]
	board := func(vx, vz int) (int, int) { return x*greatVox + vx, (z+2)*greatVox + vz }
	for _, d := range t.dishes {
		vx, vz := board(d.vx, d.vz)
		b.pile(world.Planks, d.piece, vx, y+4, vz, d.up, d.turn)
	}
	// Places laid between, a plate to each giant: three each side.
	for i, bay := range []int{greatBayB, greatBayC, greatBayD} {
		for k, turn := range []int{2, 0} {
			px, pz := bay-31, 9
			if k == 1 {
				px, pz = bay+31, 39
			}
			vx, vz := board(px, pz)
			b.stand(world.Planks, "great_hall_plate_giant", vx, y+4, vz, turn)
			if detail.Hash(n, i, k, greatSaltThing)%4 == 0 {
				b.pile(world.Planks, "great_hall_crumbs", vx, y+4, vz, 2, turn)
			}
			dz := greatPick(k == 0, 11, 36)
			vx, vz = board(px+greatPick(k == 0, -12, 12), dz)
			b.stand(world.Planks, "great_hall_knife_giant", vx, y+4, vz, turn)
			vx, _ = board(px+greatPick(k == 0, -17, 16), dz)
			b.stand(world.Planks, "great_hall_fork_giant", vx, y+4, vz, turn)
		}
	}
	// A runner lies over the board at two bays and hangs at a keeper's
	// eye on both sides.
	for _, bay := range []int{greatBayB, greatBayD} {
		low := bay - 32 // four blocks wide
		vx, _ := board(bay, 0)
		b.lean(world.Planks, 4, "great_hall_runner_drop_"+t.colour, z+4, vx, (y+4)*greatVox-1, 0)
		b.lean(world.Planks, 5, "great_hall_runner_drop_"+t.colour, z+2, vx-1, (y+4)*greatVox-1, 0)
		cloth := greatNewArt(16, 12, t.cloth)
		cloth.rect(0, 0, 1, 12, 'G')
		cloth.rect(15, 0, 1, 12, 'G')
		b.onFlat(true, cloth, &greatCloth, x, y+3, z+2, low/4, 0, 1, func(int, int) world.BlockID { return world.Planks })
	}
	// The benches: cushions in turn, no two the same side by side.
	colours := []string{"red", "teal", "mustard", "plum"}
	for i := 0; i < 5; i++ {
		for k, bz := range []int{z, z + 6} {
			if (i+k)%2 == 1 {
				continue
			}
			c := colours[(n+i/2+k+int(detail.Hash(n, 0, k, greatSaltThing)))%4]
			b.stand(world.Planks, "great_hall_cushion_giant_"+c, (x+2+5*i)*greatVox, y+2, bz*greatVox+7, 0)
		}
	}
	if n == 1 {
		b.drape(world.Planks, 5, "great_hall_cloak_giant", z, (x+9)*greatVox, y+2)
	}
	greatUnder(b, x, y, z, n)
	// Crumbs, where the giants eat, but not where a leg stands.
	for i := 0; i < 24; i++ {
		if i%6 != 0 && i != 23 && detail.Hash(x+i, y, z, greatSaltThing)%4 == 0 {
			b.stand(world.Flagstone, "great_hall_crumbs", (x+i)*greatVox+8, y, (z+1+i%5)*greatVox+8, i)
		}
	}
}

// greatUnder is what the keepers keep under a table: a keeper stands
// there with room over their head, and nobody looks.
func greatUnder(b *greatBuild, x, y, z, n int) {
	floor := func(piece string, bx, bz, turn int) {
		b.stand(world.Flagstone, piece, x*greatVox+bx, y, (z+2)*greatVox+bz, turn)
	}
	switch n % 4 {
	case 0:
		floor("great_hall_bedroll", 56, 24, 0)
		floor("great_hall_boots_small", 74, 34, 1)
		floor("great_hall_book_small", 74, 14, 1)
		// The one bite taken in the whole hall is out of the loaf over
		// this. Follow its crumbs.
		floor("great_hall_crumb_trail", 160, 60, 0)
		floor("great_hall_crumb_trail", 246, 74, 0)
	case 1:
		floor("great_hall_cushion_heap", 140, 24, 0)
		floor("cat_sleeping", 230, 24, 1)
		floor("great_hall_book_small", 164, 40, 0)
	case 2:
		floor("great_hall_bedroll", 144, 24, 0)
		floor("great_hall_bedroll", 164, 24, 0)
		floor("great_hall_rag_mouse", 154, 10, 0)
		floor("great_hall_boots_small", 180, 38, 3)
	case 3:
		b.hang(world.Planks, "great_hall_blanket_fort", x*greatVox+144, y+3, (z+2)*greatVox+24, 0, 0)
		floor("great_hall_rag_bear", 218, 30, 1)
	}
}
