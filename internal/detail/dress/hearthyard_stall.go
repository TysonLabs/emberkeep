package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The woods of the yard's stalls, crates and barrels, and the dyes of the
// stalls' cloths.
var (
	hearthyardPlankPale  = hearthyardDefine("plank_pale", 190, 148, 96, detail.Streaks(0, 18))
	hearthyardBoardA     = hearthyardDefine("board_a", 164, 121, 72, detail.Streaks(1, 22))
	hearthyardBoardB     = hearthyardDefine("board_b", 146, 104, 60, detail.Streaks(1, 22))
	hearthyardBoardShade = hearthyardDefine("board_shade", 92, 62, 36, detail.Streaks(1, 16))
	hearthyardCrateFrame = hearthyardDefine("crate_frame", 118, 80, 44, detail.Speckle(16))
	hearthyardStaveA     = hearthyardDefine("stave_a", 134, 88, 48, detail.Streaks(1, 26))
	hearthyardStaveB     = hearthyardDefine("stave_b", 112, 72, 40, detail.Streaks(1, 26))
	hearthyardLid        = hearthyardDefine("lid", 158, 114, 68, detail.Streaks(0, 22))
	hearthyardWeld       = hearthyardDefine("weld", 221, 166, 62, detail.Speckle(10))
	hearthyardChalk      = hearthyardDefine("chalk", 226, 218, 198, detail.Speckle(8))
	hearthyardGreen      = hearthyardDefine("green", 96, 136, 66, detail.Speckle(10))
	hearthyardPlum       = hearthyardDefine("plum", 134, 78, 114, detail.Speckle(10))
	hearthyardWoad       = hearthyardDefine("woad", 74, 114, 160, detail.Speckle(10))
	hearthyardMadder     = hearthyardDefine("madder", 184, 72, 54, detail.Speckle(10))
	hearthyardTeal       = hearthyardDefine("teal", 48, 122, 112, detail.Speckle(10))
)

// hearthyardGoods is one piece of a stall: its corner that is lowest
// along the counter, up and out, in voxels of the stall's frame, and
// quarter turns from the front. On the counter up is 32, and the counter
// is 16 to 31 out.
type hearthyardGoods struct {
	piece    string
	a, up, d int
	quarter  int
}

// hearthyardTrade is what one stall sells: its two dyes, the pennants at
// its back, the litter before it, and its goods.
type hearthyardTrade struct {
	name         string
	dyeA, dyeB   detail.Material
	pennants     string
	litter, sign string
	goods        []hearthyardGoods
}

// hearthyardTrades are the four trades, in the order of the plan's
// stalls. Each counter is clear where a keeper would be served, and each
// stall has one thing half done: its keeper is back soon.
var hearthyardTrades = [4]hearthyardTrade{
	{name: "bread", dyeA: hearthyardWeld, dyeB: hearthyardChalk, pennants: "hearthyard_pennants_gold", litter: "great_hall_crumbs", sign: "hearthyard_shop_loaf", goods: []hearthyardGoods{
		{"hearthyard_loaves", -31, 32, 17, 0},
		{"hearthyard_buns", -7, 32, 17, 0},
		{"hearthyard_pie", 32, 32, 17, 0},
		{"hearthyard_ring_loaves", -7, 48, 20, 0},
		{"hearthyard_flour_sack", -15, 16, -14, 0},
		{"hearthyard_flour_sack", 17, 16, -14, 0},
		{"hearthyard_bread_basket", 33, 32, -14, 0},
		{"hearthyard_bread_basket", -31, 32, -14, 0},
		{"hearthfolk_stool", 3, 0, -10, 0},
		{"hearthyard_pie_slice", 4, 10, -9, 0},
	}},
	{name: "herbs", dyeA: hearthyardGreen, dyeB: hearthyardPlum, pennants: "hearthyard_pennants_green", litter: "hearthyard_petals", sign: "hearthyard_shop_carrot", goods: []hearthyardGoods{
		{"hearthyard_carrots", -31, 32, 17, 0},
		{"hearthyard_cabbages", -9, 32, 17, 0},
		{"hearthyard_herb_pots", 23, 32, 19, 0},
		{"hearthyard_herb_bunches", -12, 45, 20, 0},
		{"hearthyard_pumpkin", -16, 16, -16, 0},
		{"hearthyard_pumpkin", -32, 32, -16, 1},
		{"hearthyard_watering_can", 14, 16, -12, 0},
		{"hearthyard_turnip_crate", 28, 32, -16, 0},
		{"hearthyard_rabbit_carrot", 18, 0, 34, 0},
	}},
	{name: "rope and lanterns", dyeA: hearthyardWoad, dyeB: hearthyardMadder, pennants: "hearthyard_pennants_blue", litter: "hearthyard_straw", sign: "hearthyard_shop_lantern", goods: []hearthyardGoods{
		{"hearthyard_rope_coils", -31, 32, 17, 0},
		{"hearthyard_map", -7, 32, 17, 0},
		{"hearthyard_lantern_pair", 27, 32, 19, 0},
		{"hearthyard_hung_lanterns", -9, 46, 20, 0},
		{"hearthyard_tent_rolls", 8, 16, -14, 0},
		{"hearthyard_pack", -15, 16, -14, 0},
		{"hearthyard_rope_coils", -36, 32, -15, 0},
		{"hearthyard_pack", 33, 32, -14, 0},
		{"hearthyard_straw", -22, 0, 38, 0},
		{"hearthyard_straw", 20, 0, 44, 1},
	}},
	{name: "honey", dyeA: hearthyardWeld, dyeB: hearthyardTeal, pennants: "hearthyard_pennants_amber", litter: "hearthyard_petals", sign: "hearthyard_shop_hive", goods: []hearthyardGoods{
		{"hearthfolk_gift_honey", -31, 32, 22, 0},
		{"hearthfolk_gift_honey", -22, 32, 20, 0},
		{"hearthfolk_gift_honey", -13, 32, 23, 0},
		{"hearthfolk_gift_honey", -26, 32, 11, 0},
		{"hearthyard_comb_dish", -3, 32, 18, 0},
		{"hearthyard_candle_row", 23, 32, 20, 0},
		{"hearthyard_candle_bundles", -14, 46, 20, 0},
		{"hearthyard_candle_bundles", 12, 46, 20, 0},
		{"hearthyard_skep", -16, 16, -16, 0},
		{"hearthyard_honey_crate", 32, 32, -15, 0},
		{"hearthfolk_bees", -26, 34, -14, 0},
		{"hearthyard_skep", 16, 16, -16, 0},
	}},
}

// hearthyardStall is one market stall of the plan (keep.Prop "stall").
// Banner cloth is never dressed, and it blows about, so nothing hangs
// from it: everything hangs from the posts.
type hearthyardStall struct {
	hearthyardBox
	hearthyardFrame
	trade *hearthyardTrade
}

// hearthyardStalls gives the stalls a keeper can use, with their trades.
// A stall that stands in a gate tower's stone (the fifth of the plan) is
// left as it is; it joins by itself when the plan moves it.
func hearthyardStalls(s detail.Site) []*hearthyardStall {
	var out []*hearthyardStall
	for _, pr := range s.Plan.Yard.Props {
		if pr.Kind != "stall" {
			continue
		}
		p := &hearthyardStall{hearthyardFrame: hearthyardFrameAt(s, pr.At, pr.Base, pr.Facing)}
		buried := false
		for _, a := range [2]int{-3, 3} {
			for _, d := range [2]int{1, -2} {
				x, _, z := p.block(a, 0, d)
				buried = buried || hearthyardInTower(s.Plan, x-s.X, z-s.Z)
			}
		}
		if buried {
			continue
		}
		p.hearthyardBox = p.box(-3, 4, 0, 6, -2, 2)
		p.trade = &hearthyardTrades[len(out)%len(hearthyardTrades)]
		out = append(out, p)
	}
	return out
}

// want gives the block the plan laid at a place of the stall, but for its
// cloth.
func (p *hearthyardStall) want(a, y, d int) world.BlockID {
	switch {
	case iabs(a) == 3:
		if d == 1 && y < 5 || d == -2 && y < 6 {
			return world.Timber
		}
	case d == 1 && y < 2:
		if iabs(a) == 2 {
			return world.Crate
		}
		return world.Planks
	case d == -1 && (a == -2 && y < 2 || a == -1 && y < 1):
		return world.Barrel
	case d == -1 && (a == 2 && y < 2 || a == 1 && y < 1):
		return world.Crate
	}
	return world.Air
}

func (p *hearthyardStall) Claims(c *detail.Context) bool {
	return hearthyardIs(c, p.want(p.local(c.X, c.Y, c.Z)))
}

// How high the rail between the front posts is, and the one between the
// back posts, in voxels: under the cloth at the front, over the heads of
// the goods at the back.
const hearthyardRailFront, hearthyardRailBack = 60, 72

func (p *hearthyardStall) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	a, y, d := p.local(c.X, c.Y, c.Z)
	switch c.Block {
	case world.Timber:
		// A foot, a head under the cloth, and a collar where the rail
		// meets the post.
		top, rail := 4, hearthyardRailFront/2
		if d < 0 {
			top, rail = 5, hearthyardRailBack/2
		}
		hearthyardPost(c, g, func(b int) bool {
			v := y*detail.Cubes + b
			return v < 3 || v == top*detail.Cubes+7 || v >= rail && v < rail+3
		})
		p.hang(c, out, a, y, d)
	case world.Planks:
		p.counter(c, out, a, y)
	case world.Crate:
		hearthyardCrate(c, g)
		if d == 1 && y == 1 {
			p.cloth(c, g, a)
		}
	case world.Barrel:
		hearthyardBarrel(c, g)
	}
	// One block of the counter lays out all the goods.
	if a == 0 && y == 1 && d == 1 {
		for _, k := range p.trade.goods {
			p.stand(c, out, k.piece, k.a, k.up, k.d, k.quarter)
		}
	}
}

// hang hangs the rails, their brackets, the pennants, the lantern and the
// trade's board, each from one post.
func (p *hearthyardStall) hang(c *detail.Context, out *detail.Block, a, y, d int) {
	const low = -2 * detail.Voxels // the inside of the post at a = -3
	if !open(c, p.front(a)) {
		return
	}
	switch {
	case a == -3 && d == 1 && y == hearthyardRailFront/detail.Voxels:
		for i := range 2 {
			p.stand(c, out, "hearthyard_rail", low+40*i, hearthyardRailFront, 22, 0)
		}
		p.stand(c, out, "house_bracket", low-2, hearthyardRailFront-14, 22, 3)
	case a == 3 && d == 1 && y == hearthyardRailFront/detail.Voxels:
		p.stand(c, out, "house_bracket", low+80-12, hearthyardRailFront-14, 22, 1)
	case a == -3 && d == -2 && y == hearthyardRailBack/detail.Voxels:
		for i := range 2 {
			p.stand(c, out, "hearthyard_rail", low+40*i, hearthyardRailBack, -24, 0)
			p.stand(c, out, p.trade.pennants, low+40*i, hearthyardRailBack-8, -21, 0)
		}
	case a == -3 && d == 1 && y == 2:
		p.stand(c, out, "lantern_bracket", 16*a+4, 38, 30, 0)
	case a == 3 && d == 1 && y == 2:
		p.stand(c, out, p.trade.sign, 16*a+1, 38, 30, 0)
	}
}

// front gives the side of a post that looks into the stall.
func (p *hearthyardStall) front(a int) int {
	if a < 0 {
		return p.right()
	}
	return p.left()
}

// counter dresses a block of planks of the counter: upright boards set
// back between two flush rails, boards along its top, and the stall's
// cloth over its edge.
func (p *hearthyardStall) counter(c *detail.Context, out *detail.Block, a, y int) {
	g := &out.Grid
	g.Fill(detail.Plank)
	for _, side := range [2]int{p.side, p.back()} {
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			if y == 0 && b < 2 {
				return hearthyardCrateFrame, false
			}
			switch fmod(a*detail.Cubes+i, 6) {
			case 0:
				return hearthyardBoardShade, true
			case 1, 2:
				return hearthyardBoardB, true
			}
			return hearthyardBoardA, true
		})
	}
	hearthyardOver(c, g, 2, func(i, j int) (detail.Material, bool) {
		k := j
		if along(p.side) == 2 {
			k = i
		}
		return [4]detail.Material{detail.Plank, hearthyardPlankPale, detail.PlankDark, hearthyardPlankPale}[k/2], false
	})
	if y == 1 {
		p.cloth(c, g, a)
	}
}

// cloth lays the stall's cloth over the counter's front edge: its two
// dyes by turns, in tongues that are cut in steps.
func (p *hearthyardStall) cloth(c *detail.Context, g *detail.Grid, a int) {
	if !open(c, p.side) {
		return
	}
	for i := 0; i < detail.Cubes; i++ {
		u := fmod(a*detail.Cubes+i, detail.Cubes)
		long := 5
		if u == 0 || u == 7 {
			long = 2
		} else if u == 1 || u == 6 {
			long = 4
		}
		m := p.trade.dyeA
		if fmod(a, 2) != 0 {
			m = p.trade.dyeB
		}
		for b := detail.Cubes - long; b < detail.Cubes; b++ {
			hearthyardSet(g, p.side, i, b, 0, m)
		}
		// Its hem over the top of the counter.
		if c.Open(0, 1, 0) {
			for in := 0; in < 2; in++ {
				hearthyardSet(g, p.side, i, detail.Cubes-1, in, m)
			}
		}
	}
}

// hearthyardCrate dresses a crate: on each side that can be seen a flush
// frame, boards set back in it, and a brace from corner to corner.
func hearthyardCrate(c *detail.Context, g *detail.Grid) {
	g.Fill(hearthyardBoardB)
	for side := range detail.Sides {
		if side == 3 {
			continue
		}
		lean := c.Hash(0x68790020+uint32(side))&1 == 1
		hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
			k := a
			if lean {
				k = 7 - a
			}
			switch {
			case a == 0 || a == 7 || b == 0 || b == 7:
				return hearthyardCrateFrame, false
			case side != 2 && (k == b || k == b+1):
				return hearthyardCrateFrame, true
			case side == 2 && (b == 3 || b == 5):
				return hearthyardBoardShade, true
			}
			return hearthyardBoardA, true
		})
	}
}

// hearthyardBarrel dresses a barrel: round by its cut corners and narrow
// at head and foot, of staves in two browns with two iron hoops, its lid
// set down inside the rim.
func hearthyardBarrel(c *detail.Context, g *detail.Grid) {
	g.Fill(hearthyardStaveB)
	corner := func(side, a int) bool {
		// The upright edge is cut where both its sides can be seen.
		var n [3]int
		switch a {
		case 0:
			n[along(side)] = -1
		case 7:
			n[along(side)] = 1
		default:
			return false
		}
		return c.Open(n[0], n[1], n[2])
	}
	for _, side := range walls {
		hearthyardOver(c, g, side, func(a, b int) (detail.Material, bool) {
			m := hearthyardStaveA
			if a/2%2 == 1 {
				m = hearthyardStaveB
			}
			switch b {
			case 0, 7:
				m = hearthyardStaveB
			case 1, 6:
				m = detail.Iron
			}
			return m, b == 0 || b == 7 || corner(side, a)
		})
	}
	hearthyardOver(c, g, 2, func(a, b int) (detail.Material, bool) {
		if a <= 1 || a >= 6 || b <= 1 || b >= 6 {
			return hearthyardStaveB, false
		}
		return hearthyardLid, true
	})
}
