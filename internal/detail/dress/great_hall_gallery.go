package dress

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The gallery: a long dark passage of barred cells, which are the giants'
// larders. The bars keep the food safe from mice. (They do not.) Each of
// the thirty whole cells is a small shop window, a thing of its own.

// The sizes of a cell are the plan's rule (keep.Corridor.spans): five
// blocks wide with its walls, bars in the middle three, five deep.
const greatCellWide, greatCellDeep, greatCellTall, greatTorchEvery = 5, 5, 6, 8

// greatPassage starts a corridor along x or z: its walls with ribs at
// each torch, and its floor worn down the middle.
func greatPassage(s detail.Site, c *keep.Corridor, lo, hi [3]int) *greatBuild {
	b := greatNew(s, c.Name, lo, hi)
	alongX := c.From[1] == c.To[1]
	first := min(c.From[1], c.To[1])
	line := c.From[0]
	if alongX {
		first, line = min(c.From[0], c.To[0]), c.From[1]
	}
	courses := greatCourses(&greatStoneCool, 1)
	half, wide := c.Width/2, c.Width
	oy := s.Y
	pos := func(x, z int) (a, k int) {
		x, z = x-s.X, z-s.Z
		if alongX {
			return x - first, z - line
		}
		return z - first, x - line
	}
	b.kinds[world.MossStone] = func(ctx *detail.Context, g *detail.Grid) {
		courses(ctx, g)
		a, k := pos(ctx.X, ctx.Z)
		// A rib of sandstone from niche to niche over the vault, and
		// down to the torch in the wall.
		if fmod(a, greatTorchEvery) != greatTorchEvery/2 || k < -half-1 || k > wide-half {
			return
		}
		up := ctx.Y - oy - c.Base
		for side := range detail.Sides {
			if side == 2 || !open(ctx, side) || alongX && side < 2 || !alongX && side > 3 {
				continue
			}
			for u := 0; u < detail.Cubes; u++ {
				for v := 0; v < detail.Cubes; v++ {
					across := u
					if side == 3 && !alongX {
						across = v
					}
					if across == 0 || across == detail.Cubes-1 {
						continue
					}
					m := greatSand
					if up == 5 && side != 3 && across > 1 && across < 6 {
						m = greatAsh // the torch's soot
					} else if v == 0 && side != 3 {
						m = greatWallJoint
					}
					x, y, z := face(side, u, v, 0)
					g.Set(x, y, z, m)
				}
			}
		}
	}
	b.kinds[world.Flagstone] = func(ctx *detail.Context, g *detail.Grid) {
		greatSlabs(ctx, g)
		if _, k := pos(ctx.X, ctx.Z); (k == -1 || k == 0) && ctx.Open(0, 1, 0) {
			for z := 0; z < detail.Cubes; z++ {
				for x := 0; x < detail.Cubes; x++ {
					if g.At(x, detail.Cubes-1, z) == greatFlag {
						g.Set(x, detail.Cubes-1, z, greatFlagWorn)
					}
				}
			}
		}
	}
	return b
}

// greatWayIn is one of the two ways into the gallery.
func greatWayIn(s detail.Site, c *keep.Corridor) *greatBuild {
	half := c.Width/2 + 1
	z0, z1 := min(c.From[1], c.To[1]), max(c.From[1], c.To[1])
	x := c.From[0]
	// Where it runs on into the gallery the gallery has it.
	for i := range s.Plan.Corridors {
		if g := &s.Plan.Corridors[i]; g.Cells > 0 {
			z0 = max(z0, g.From[1]+g.Width/2+greatCellDeep+2)
		}
	}
	b := greatPassage(s, c, [3]int{x - half, c.Base - 1, z0}, [3]int{x + half, c.Base + c.Height + 2, z1})
	// By the outer door: a mat, a coat that somebody forgot, and a lamp.
	b.stand(world.Flagstone, "door_mat", x*greatVox, c.Base, (z1-3)*greatVox, 0)
	b.lean(world.MossStone, 0, "fourhalls_pegs_cloaks", x-half, (z1-7)*greatVox-1, c.Base*greatVox+40, 0)
	b.lean(world.MossStone, 1, "house_lantern", x+half-1, (z1-7)*greatVox, c.Base*greatVox+36, 0)
	return b
}

// greatLarder is one cell: things are placed in it by voxels from its own
// north or south back wall, as somebody at the bars sees it.
type greatLarder struct {
	b     *greatBuild
	x     int // the lowest column inside
	back  int // the back wall's block
	side  int // the side of the back wall that is seen
	chest bool
	base  int
}

// spot turns (u from the left, d out from the back wall) to the plan's
// voxels.
func (l *greatLarder) spot(u, d int) (vx, vz int) {
	if l.side == 4 {
		return l.x*greatVox + u, (l.back+1)*greatVox + d
	}
	return (l.x+3)*greatVox - 1 - u, l.back*greatVox - 1 - d
}

func (l *greatLarder) turned(turn int) int {
	if l.side == 5 {
		return turn + 2
	}
	return turn
}

// floor stands a piece on the cell's floor.
func (l *greatLarder) floor(piece string, u, d, turn int) { l.up(piece, u, d, 0, turn) }

// up stands a piece up voxels over the floor: on another. The chest at
// the back of some cells is stood on.
func (l *greatLarder) up(piece string, u, d, up, turn int) {
	vx, vz := l.spot(u, d)
	if l.chest && u >= 16 && u < 32 && d < 16 {
		l.b.pile(world.Chest, piece, vx, l.base+1, vz, up, l.turned(turn))
		return
	}
	l.b.pile(world.Flagstone, piece, vx, l.base, vz, up, l.turned(turn))
}

// shelf puts the three boards up; the tops of its boards are at
// greatShelves voxels over the floor.
func (l *greatLarder) shelf() {
	l.wall("great_hall_larder_shelf", 24, greatShelfFoot)
}

const greatShelfFoot = 24

// greatShelfOut is how far out from the wall the deepest things stand on
// a shelf, in voxels.
var greatShelfOut = map[string]int{"great_hall_bun_heap": 9, "great_hall_nut_heap": 9, "great_hall_turnip": 11, "great_hall_spectacles": 9}

var greatShelves = [3]int{greatShelfFoot + 8, greatShelfFoot + 22, greatShelfFoot + 36}

// on stands a piece on a board of the shelf, 0 the lowest.
func (l *greatLarder) on(piece string, board, u int) {
	vx, vz := l.spot(u, 0)
	at := [3]int{vx, l.base*greatVox + greatShelves[board], vz + greatPick(l.side == 4, 1, -1)*max(6, greatShelfOut[piece])}
	l.b.put(world.MossStone, piece, [3]int{fdiv(vx, greatVox), fdiv(at[1], greatVox), l.back}, at, l.turned(0), false)
}

// flank leans a piece on the west (or east) side wall, its middle d
// voxels out from the back wall: what is wider than a cell.
func (l *greatLarder) flank(east bool, piece string, d, up int) {
	side, w := 0, l.x-1
	if east {
		side, w = 1, l.x+3
	}
	_, vz := l.spot(0, d)
	l.b.lean(world.MossStone, side, piece, w, vz, l.base*greatVox+up, 0)
}

// wall leans a piece on the back wall, its foot up voxels from the floor.
func (l *greatLarder) wall(piece string, u, up int) {
	vx, _ := l.spot(u, 0)
	l.b.lean(world.MossStone, l.side, piece, l.back, vx, l.base*greatVox+up, 0)
}

// hang hangs a piece from the cell's ceiling.
func (l *greatLarder) hang(piece string, u, d, drop int) {
	vx, vz := l.spot(u, d)
	l.b.hang(world.MossStone, piece, vx, l.base+greatCellTall, vz, drop, l.turned(0))
}

// glow is a small light of the keepers', in the cells that a torch does
// not reach well.
func (l *greatLarder) glow(piece string, u, d int) { l.floor(piece, u, d, 0) }

// greatShop is what one larder holds, and the number of its sign (0:
// none). They are listed from west to east, the north side's, then the
// south side's.
type greatShop struct {
	sign int
	fill func(l *greatLarder)
}

var greatNorthShops = []greatShop{
	{1, func(l *greatLarder) { // cheeses
		l.shelf()
		l.on("great_hall_cheese_wedge", 2, 12)
		l.on("great_hall_cheese_wedge", 2, 34)
		l.on("great_hall_jar_row_b", 0, 22)
		l.floor("great_hall_cheese_wheel", 20, 34, 0)
		l.up("great_hall_cheese_wheel", 20, 34, 14, 1)
		l.up("great_hall_cheese_wheel", 21, 34, 28, 2)
		l.floor("great_hall_cheese_wedge", 38, 62, 1)
		l.on("great_hall_jar_row_a", 1, 22)
	}},
	{3, func(l *greatLarder) { // onions and garlic
		for i, u := range []int{9, 24, 38} {
			l.hang("great_hall_onion_string", u, 18+i%2*22, 0)
		}
		l.floor("hearthyard_flour_sack", 10, 24, 0)
		l.floor("great_hall_tray_fruit", 24, 58, 0)
		l.glow("great_hall_lamp_small", 40, 30)
	}},
	{4, func(l *greatLarder) { // flour: the baker's giant sacks
		l.shelf()
		for i := 0; i < 3; i++ {
			l.floor("hearthyard_flour_sack", 8+15*i, 28, 0)
			l.floor("hearthyard_flour_sack", 8+15*i, 48, 0)
		}
		l.up("hearthyard_flour_sack", 16, 34, 18, 1)
		l.up("hearthyard_flour_sack", 32, 34, 18, 0)
		l.on("great_hall_bun_heap", 0, 12)
		l.on("great_hall_jar_row_a", 2, 22)
	}},
	{0, func(l *greatLarder) { // hams, and a pie for the watchman
		for i, u := range []int{8, 24, 40} {
			l.hang("great_hall_ham", u, 14+i%2*18, 0)
			l.hang("great_hall_ham", u, 50+i%2*12, 6)
		}
		l.floor("great_hall_pie_tower", 24, 40, 0)
		l.glow("great_hall_lamp_small", 42, 60)
	}},
	{7, func(l *greatLarder) { // apples
		l.shelf()
		for i := 0; i < 3; i++ {
			l.on("great_hall_apple", i, 6+i*2)
			l.on("great_hall_apple", i, 22)
			l.on("great_hall_apple", i, 38-i*3)
		}
		l.floor("great_hall_tray_fruit", 24, 28, 0)
		l.up("great_hall_tray_fruit", 24, 32, 10, 0)
		l.floor("great_hall_tray_fruit", 24, 56, 0)
	}},
	{9, func(l *greatLarder) { // bread
		l.shelf()
		l.on("great_hall_loaf_plait", 0, 24)
		l.on("great_hall_bun_heap", 1, 12)
		l.on("great_hall_bun_heap", 2, 34)
		l.floor("great_hall_loaf_giant", 24, 30, 0)
		l.up("great_hall_loaf_plait", 24, 30, 16, 0)
		l.floor("great_hall_bread_board", 24, 58, 0)
		l.up("great_hall_bun_heap", 24, 58, 3, 0)
		l.on("great_hall_jar_firefly", 2, 10)
	}},
	{0, func(l *greatLarder) { // tea, and the giants' best pot
		l.shelf()
		l.on("great_hall_jar_row_b", 0, 22)
		l.on("great_hall_jar_row_a", 1, 22)
		l.on("great_hall_jar_row_b", 2, 22)
		l.floor("great_hall_mug_giant", 14, 38, 0)
		l.floor("great_hall_jug", 36, 34, 0)
		l.floor("great_hall_bowl_stack", 34, 60, 0)
	}},
	{0, func(l *greatLarder) { // lost property
		l.shelf()
		l.wall("great_hall_ear_muffs", 12, 86)
		l.on("great_hall_boots_small", 0, 36)
		l.on("great_hall_spectacles", 2, 22)
		l.floor("great_hall_lost_things", 24, 40, 0)
		l.floor("fourhalls_boots", 24, 62, 0)
		l.glow("great_hall_lamp_small", 6, 18)
	}},
	{0, func(l *greatLarder) { // the puppet theatre
		l.floor("great_hall_puppet_theatre", 24, 40, 0)
		l.floor("great_hall_rag_mouse", 12, 62, 2)
		l.floor("great_hall_rag_bear", 32, 64, 2)
		l.glow("great_hall_lamp_small", 4, 64)
	}},
	{0, func(l *greatLarder) { // pots and pans
		l.b.hang(world.MossStone, "great_hall_pan_rack", l.x*greatVox+24, l.base+greatCellTall, l.back*greatVox+52, 0, 1)
		l.floor("great_hall_soup_pot", 22, 36, 0)
		l.floor("great_hall_bowl_stack", 38, 62, 0)
		l.floor("bucket", 8, 60, 0)
	}},
	{0, func(l *greatLarder) { // spices
		l.flank(true, "great_hall_drawer_wall", 42, 2)
		l.floor("great_hall_jar_herbs", 10, 40, 0)
		l.floor("great_hall_jar_herbs", 12, 60, 1)
		l.up("great_hall_lamp_small", 24, 8, 0, 0)
	}},
	{16, func(l *greatLarder) { // pumpkins
		l.shelf()
		l.floor("great_hall_pumpkin", 26, 40, 0)
		l.floor("hearthyard_pumpkin", 8, 60, 0)
		l.on("great_hall_jar_row_a", 0, 22)
		l.on("great_hall_turnip", 2, 34)
		l.on("great_hall_jar_firefly", 1, 10)
	}},
	{0, func(l *greatLarder) { // herbs, upside down
		for i := 0; i < 3; i++ {
			l.hang("great_hall_herb_bunch", 8+16*i, 14, 0)
			l.hang("great_hall_herb_bunch", 8+16*i, 36, 4)
			l.hang("great_hall_herb_bunch", 8+16*i, 58, 0)
		}
		l.floor("great_hall_jar_herbs", 12, 32, 0)
		l.floor("great_hall_jar_herbs", 34, 36, 2)
		l.floor("basket", 24, 60, 0)
	}},
	{0, func(l *greatLarder) { // apple juice
		l.shelf()
		l.floor("barrel", 12, 34, 0)
		l.floor("barrel", 34, 34, 1)
		l.up("barrel", 23, 34, 18, 0)
		l.floor("great_hall_mug_giant", 26, 60, 0)
		l.on("great_hall_apple", 2, 12)
		l.on("great_hall_apple", 2, 24)
		l.on("great_hall_jar_firefly", 0, 38)
	}},
	{0, func(l *greatLarder) { // seeds
		l.shelf()
		l.on("great_hall_jar_row_b", 0, 22)
		l.on("great_hall_jar_row_b", 2, 22)
		l.on("great_hall_nut_heap", 1, 24)
		l.floor("great_hall_nut_heap", 14, 40, 0)
		l.floor("great_hall_nut_heap", 36, 40, 1)
		l.floor("hearthyard_watering_can", 24, 60, 0)
	}},
	{15, func(l *greatLarder) { // a birthday
		l.floor("great_hall_drum", 24, 38, 0)
		l.up("great_hall_cake_bell", 24, 38, 25, 0)
		l.floor("great_hall_candle_stub_b", 6, 58, 0)
		l.floor("great_hall_candle_stub_c", 40, 58, 0)
		l.floor("great_hall_candle_stub_a", 34, 66, 0)
		l.wall("hearthyard_pennants_gold", 4, 76)
	}},
}

var greatSouthShops = []greatShop{
	{2, func(l *greatLarder) { // jam
		l.shelf()
		for i := 0; i < 3; i++ {
			l.on([]string{"great_hall_jar_row_a", "great_hall_jar_row_b"}[i%2], i, 22)
		}
		l.floor("great_hall_jar_row_a", 22, 34, 0)
		l.floor("great_hall_jar_row_b", 22, 48, 0)
		l.up("great_hall_jar_row_a", 22, 41, 12, 0)
		l.glow("great_hall_lamp_small", 42, 62)
	}},
	{0, func(l *greatLarder) { // pickles, in jars as big as a keeper
		l.shelf()
		l.on("great_hall_jar_row_b", 2, 22)
		l.on("great_hall_jar_row_b", 0, 22)
		l.floor("great_hall_jar_herbs", 10, 36, 0)
		l.up("great_hall_jar_herbs", 10, 36, 16, 1)
		l.floor("great_hall_honey_pot", 28, 40, 0)
		l.floor("great_hall_jar_herbs", 40, 58, 0)
	}},
	{5, func(l *greatLarder) { // eggs, each as high as a keeper's knee
		for i := 0; i < 5; i++ {
			l.floor("great_hall_egg", 9+15*(i%3), 26+22*(i/3), i)
		}
		l.floor("hearthyard_straw", 24, 62, 0)
		l.up("great_hall_egg", 16, 34, 18, 0)
		l.glow("great_hall_jar_firefly", 42, 66)
	}},
	{6, func(l *greatLarder) { // honey
		l.shelf()
		l.on("great_hall_jar_row_a", 0, 22)
		l.on("hearthfolk_gift_honey", 2, 20)
		l.floor("hearthyard_skep", 12, 34, 0)
		l.floor("great_hall_honey_pot", 34, 36, 0)
		l.floor("hearthyard_comb_dish", 24, 60, 0)
		l.glow("great_hall_jar_firefly", 6, 60)
	}},
	{8, func(l *greatLarder) { // turnips, and one carrot
		l.shelf()
		l.floor("great_hall_turnip", 12, 28, 0)
		l.floor("great_hall_turnip", 12, 52, 1)
		l.up("great_hall_turnip", 12, 40, 24, 0)
		l.floor("great_hall_carrot_giant", 34, 46, 1)
		l.on("great_hall_jar_firefly", 0, 40)
	}},
	{10, func(l *greatLarder) { // mushrooms
		l.floor("great_hall_mushroom", 14, 30, 0)
		l.floor("great_hall_mushroom", 34, 44, 1)
		l.floor("mushrooms", 14, 58, 0)
		l.floor("trees_glowcaps", 34, 20, 0)
		l.floor("trees_glowcaps", 12, 70, 0)
	}},
	{}, // cut by the west way in
	{0, func(l *greatLarder) { // festival lanterns
		l.hang("great_hall_lantern_paper", 10, 24, 0)
		l.hang("great_hall_lantern_paper", 34, 34, 8)
		l.hang("great_hall_lantern_paper", 20, 58, 2)
		l.shelf()
		l.floor("hearthyard_rope_coils", 24, 44, 0)
		l.hang("great_hall_paper_star", 38, 60, 4)
	}},
	{0, func(l *greatLarder) { // winter things
		l.floor("great_hall_sled", 16, 42, 0)
		l.floor("great_hall_boots_small", 38, 62, 0)
		l.wall("great_hall_ear_muffs", 36, 62)
		l.wall("great_hall_horseshoe_giant", 12, 66)
		l.glow("great_hall_lamp_small", 40, 30)
	}},
	{}, // cut by the east way in
	{11, func(l *greatLarder) { // fishing
		l.wall("great_hall_larder_sign_11", 12, 48)
		l.floor("shore_boat", 14, 40, 0)
		l.floor("shore_creel", 34, 36, 0)
		l.floor("bucket", 30, 62, 0)
		l.wall("fourhalls_spear", 34, 66)
	}},
	{12, func(l *greatLarder) { // yarn
		l.floor("great_hall_yarn_heap", 24, 38, 0)
		for i, c := range []string{"red", "orange", "yellow"} {
			l.hang("great_hall_yarn_skein_"+c, 8+16*i, 8, 0)
		}
		l.floor("great_hall_wool_ball", 34, 64, 0)
		l.floor("cat_sleeping", 12, 64, 0)
		l.glow("great_hall_lamp_small", 44, 30)
	}},
	{13, func(l *greatLarder) { // kites
		l.wall("great_hall_kite", 14, 84)
		l.wall("hearthyard_pennants_blue", 4, 30)
		l.hang("great_hall_kite", 28, 38, 0)
		l.floor("hearthyard_rope_coils", 14, 50, 1)
	}},
	{0, func(l *greatLarder) { // toys that wait to be mended
		l.shelf()
		l.on("great_hall_rag_mouse", 0, 10)
		l.on("great_hall_boots_small", 1, 34)
		l.on("great_hall_rag_mouse", 2, 30)
		l.floor("great_hall_toy_horse", 13, 38, 0)
		l.floor("great_hall_spinning_top", 36, 46, 0)
		l.floor("great_hall_letter_blocks", 20, 68, 0)
		l.glow("great_hall_lamp_small", 42, 30)
	}},
	{14, func(l *greatLarder) { // instruments
		l.wall("great_hall_lute", 12, 26)
		l.wall("great_hall_lute", 36, 26)
		l.floor("great_hall_drum", 26, 42, 0)
		l.b.hang(world.MossStone, "great_hall_handbell_row", l.x*greatVox+24, l.base+greatCellTall, l.back*greatVox-46, 0, 1)
	}},
	{0, func(l *greatLarder) { // hush: a hedgehog, asleep in the leaves
		l.floor("hearthyard_leaves", 12, 40, 0)
		l.floor("hearthyard_leaves", 34, 34, 1)
		l.floor("hearthyard_leaves", 30, 58, 2)
		l.floor("great_hall_hedgehog_asleep", 24, 44, 0)
		l.glow("great_hall_jar_firefly", 42, 20)
	}},
}

// greatGallery makes the gallery's table.
func greatGallery(s detail.Site, c *keep.Corridor) *greatBuild {
	lo, hi, z := min(c.From[0], c.To[0]), max(c.From[0], c.To[0]), c.From[1]
	half := c.Width / 2
	north, south := z-half-1, z+c.Width-half // the walls
	b := greatPassage(s, c,
		[3]int{lo, c.Base - 1, north - greatCellDeep - 1},
		[3]int{hi, c.Base + c.Height + 2, south + greatCellDeep + 2})
	// The ways in that cut a cell leave it bare.
	cut := func(x, z0 int) bool {
		for i := range s.Plan.Corridors {
			o := &s.Plan.Corridors[i]
			if o.From[0] != o.To[0] || o == c {
				continue
			}
			reach := max(o.From[1], o.To[1])
			if iabs(o.From[0]-x-2) < greatCellWide/2+o.Width/2+2 && reach > z0 && min(o.From[1], o.To[1]) <= z0 {
				return true
			}
		}
		return false
	}
	n := 0
	for k := 0; lo+k*c.Cells+c.Cells/2+greatCellWide <= hi; k++ {
		x := lo + k*c.Cells + c.Cells/2
		for i, side := range []int{4, 5} {
			n++
			shops, wall, back := greatNorthShops, north, north-greatCellDeep-1
			if i == 1 {
				shops, wall, back = greatSouthShops, south, south+greatCellDeep+1
			}
			if k >= len(shops) || shops[k].fill == nil || i == 1 && cut(x, south) {
				continue
			}
			l := &greatLarder{b: b, x: x + 1, back: back, side: side, chest: c.Chests > 0 && n%c.Chests == 0, base: c.Base}
			shops[k].fill(l)
			if shops[k].sign > 0 {
				b.lean(world.MossStone, side, fmt.Sprintf("great_hall_larder_sign_%d", shops[k].sign), wall, (x-1)*greatVox+greatPick(k == 0, 12, 8), c.Base*greatVox+38, 0)
			}
		}
	}
	// Mouse doors 3, the grocer, and 4, the ferryman.
	mid := (lo + hi) / 2
	b.lean(world.MossStone, 4, "great_hall_mouse_door_3", north, (mid-58)*greatVox+8, c.Base*greatVox, 0)
	b.lean(world.MossStone, 5, "great_hall_mouse_door_4", south, (mid+43)*greatVox+8, c.Base*greatVox, 0)
	return b
}
