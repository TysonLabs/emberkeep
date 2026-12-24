package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hearthyardProp is one small thing of the yard (keep.Prop): a pile of
// crates or barrels, a bench, a lamp, a cart, a garden bed, a brazier.
// The stalls are hearthyardStall's. A bush is all leaves, and is left to
// the leaves' own recipe.
type hearthyardProp struct {
	hearthyardBox
	hearthyardFrame
	kind string
	// h is the prop's own number, from its place in the plan.
	h uint32
	// round says a lamp stands in the yard's middle, and has flowers.
	round bool
	// walled says a tower stands over a lamp.
	walled bool
	sat    []hearthyardGoods // what was left on a bench
}

// hearthyardSat is what somebody left on each bench, by its place in the
// plan.
var hearthyardSat = map[[2]int]hearthyardGoods{
	{-23, 140}: {"hearthyard_bench_book", 8, 32, 2, 0},
	{-23, 154}: {"hearthyard_bench_cushion", -24, 32, 1, 0},
	{23, 140}:  {"hearthyard_bench_sword", 2, 32, 1, 0},
	{23, 154}:  {"hearthyard_bench_bun", -20, 32, 2, 0},
}

func hearthyardPropNew(pr keep.Prop, s detail.Site) *hearthyardProp {
	p := &hearthyardProp{hearthyardFrame: hearthyardFrameAt(s, pr.At, pr.Base, pr.Facing), kind: pr.Kind, h: detail.Hash(pr.At[0], 0, pr.At[1], 0x68790050)}
	switch pr.Kind {
	case "crates", "barrels":
		p.hearthyardBox = p.box(-1, 2, 0, 2, -1, 2)
	case "bench":
		p.hearthyardBox = p.box(-2, 3, 0, 2, 0, 1)
		if k, ok := hearthyardSat[pr.At]; ok {
			p.sat = []hearthyardGoods{k}
		}
	case "lamp":
		p.hearthyardBox = p.box(0, 1, 0, 4, 0, 1)
		p.walled = hearthyardInTower(s.Plan, pr.At[0], pr.At[1])
		for _, f := range s.Plan.Yard.Fountains {
			dx, dz, r := pr.At[0]-f.At[0], pr.At[1]-f.At[1], f.Radius+9
			p.round = p.round || dx*dx+dz*dz <= r*r
		}
		// A basket would hide what is pinned on the board behind it.
		if b := s.Plan.Board; b != nil && iabs(pr.At[0]-b.At[0])+iabs(pr.At[1]-b.At[1]) < 8 {
			p.round = false
		}
	case "cart":
		p.hearthyardBox = p.box(-2, 3, 0, 3, -2, 3)
	case "bed":
		p.hearthyardBox = p.box(-4, 5, -1, 1, -2, 3)
	case "brazier":
		p.hearthyardBox = p.box(-1, 2, 0, 5, -1, 2)
	default:
		return nil
	}
	return p
}

// want gives the block the plan laid at a place of the prop, or Air for
// one the recipe leaves alone (keep.Prop.spans).
func (p *hearthyardProp) want(a, y, d int) world.BlockID {
	switch p.kind {
	case "crates":
		switch {
		case a == 0 && d == 0 && (y == 0 || y == 1), y == 0 && (a == 1 && d == 0 || a == 0 && d == 1 || a == 1 && d == 1 || a == -1 && d == 1):
			return world.Crate
		}
	case "barrels":
		switch {
		case a == 0 && d == 0 && (y == 0 || y == 1), y == 0 && (a == 1 && d == 0 || a == 0 && d == -1 || a == -1 && d == 1):
			return world.Barrel
		}
	case "bench":
		switch {
		case d != 0 || iabs(a) > 2:
		case y == 1:
			return world.Planks
		case y == 0 && iabs(a) == 2:
			return world.Timber
		}
	case "lamp":
		if a == 0 && d == 0 && y >= 0 && y < 4 {
			return world.Timber
		}
	case "cart":
		switch {
		case iabs(a) == 2:
			if d == -1 && (y == 0 || y == 1) {
				return world.Log
			}
		case iabs(a) > 2:
		case d == 2 && y == 1:
			return world.Timber
		case a == 0 && d == 0 && y == 2:
			return world.Crate
		case d >= -2 && d <= 1 && (y == 1 || y == 2 && (a != 0 || d == -2)):
			return world.Planks
		}
	case "bed":
		switch {
		case y == -1 && iabs(a) <= 4 && iabs(d) <= 2 && (iabs(a) == 4 || iabs(d) == 2):
			return world.KeepStone
		case y == 0 && iabs(a) < 4 && iabs(d) == 1:
			return world.Leaves
		}
	case "brazier":
		switch {
		case iabs(a) > 1 || iabs(d) > 1:
		case a == 0 && d == 0:
			if y >= 0 && y < 3 {
				return world.KeepStone
			}
			if y == 3 || y == 4 {
				return world.Embers
			}
		case y == 3:
			return world.Iron
		}
	}
	return world.Air
}

func (p *hearthyardProp) Claims(c *detail.Context) bool {
	return hearthyardIs(c, p.want(p.local(c.X, c.Y, c.Z)))
}

func (p *hearthyardProp) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	a, y, d := p.local(c.X, c.Y, c.Z)
	switch p.kind {
	case "crates":
		hearthyardCrate(c, g)
		p.pile(c, out, a, y, d, hearthyardOnCrates[:])
	case "barrels":
		hearthyardBarrel(c, g)
		p.pile(c, out, a, y, d, hearthyardOnBarrels[:])
	case "bench":
		p.bench(c, out, a, y)
	case "lamp":
		p.lamp(c, out, y)
	case "cart":
		p.cart(c, out, a, y, d)
	case "bed":
		p.bed(c, out, a, y, d)
	case "brazier":
		p.brazier(c, g, y)
	}
}

// What may stand on a pile of crates or barrels, and lean by it. Each is
// no more than a block wide.
var (
	hearthyardOnCrates  = [...]string{"hearthyard_flour_sack", "hearthyard_pumpkin", "hearthyard_pack", "hearthyard_bread_basket", "hearthfolk_gift_loaf", "cat_sleeping"}
	hearthyardOnBarrels = [...]string{"great_hall_apple", "hearthfolk_gift_jug", "bucket", "hearthyard_bird_red", "hearthyard_bird_blue", "hearthfolk_gift_honey"}
)

// pile puts one or two things on a pile: on its top, and on one of the
// lower ones.
func (p *hearthyardProp) pile(c *detail.Context, out *detail.Block, a, y, d int, things []string) {
	if c.At(0, 1, 0) != world.Air {
		return
	}
	pick := -1
	switch {
	case y == 1:
		pick = int(p.h>>4) % (len(things) + 2)
	case a == 1 && d == 0:
		pick = int(p.h>>12)%(len(things)+1) + 1
	}
	if pick < 0 || pick >= len(things) {
		return
	}
	size := hearthyardPieceSizes[things[pick]]
	p.stand(c, out, things[pick], a*detail.Voxels+(detail.Voxels-size.w)/2, (y+1)*detail.Voxels, d*detail.Voxels+(detail.Voxels-size.d)/2, 0)
}

// hearthyardFan is the carving in the middle of a bench: a fan.
var hearthyardFan = [8]int{1, 3, 4, 5, 5, 4, 3, 1}

// bench dresses a bench: three boards for a seat that looks half as
// thick as its block, on two turned legs.
func (p *hearthyardProp) bench(c *detail.Context, out *detail.Block, a, y int) {
	g := &out.Grid
	if y == 0 {
		hearthyardPost(c, g, func(b int) bool { return b < 2 || b == 7 })
		return
	}
	g.Fill(detail.Plank)
	for _, side := range [2]int{p.side, p.back()} {
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			switch {
			case b >= 5:
				return detail.Plank, false
			case a == 0 && b < hearthyardFan[i]:
				return hearthyardPlankPale, false
			}
			return detail.PlankDark, true
		})
	}
	hearthyardOver(c, g, 2, func(i, j int) (detail.Material, bool) {
		k := j
		if along(p.side) == 2 {
			k = i
		}
		if k == 3 || k == 4 {
			return hearthyardPlankPale, false
		}
		return detail.Plank, false
	})
	if a == 0 {
		for _, k := range p.sat {
			p.stand(c, out, k.piece, k.a, k.up, k.d, k.quarter)
		}
	}
}

// lamp dresses a lamp's post: a stone-dark foot, a slim shaft with an
// iron band and a head that spreads under the lantern, with a cap over
// it. A lamp round the fountain has a basket of flowers on each side.
func (p *hearthyardProp) lamp(c *detail.Context, out *detail.Block, y int) {
	g := &out.Grid
	hearthyardPost(c, g, func(b int) bool {
		v := y*detail.Cubes + b
		return v < 4 || v >= 31 || v == 20
	})
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		for i := 0; i < detail.Cubes; i++ {
			switch y {
			case 0:
				for b := 0; b < 4; b++ {
					hearthyardSet(g, side, i, b, 0, hearthyardKerbLit)
				}
			case 2:
				hearthyardSet(g, side, i, 4, 0, detail.Iron)
			}
		}
	}
	if y != 3 || p.walled {
		return
	}
	p.stand(c, out, "hearthyard_lamp_cap", 0, 78, 0, 0)
	if p.round {
		piece := "hearthyard_lamp_basket_" + [2]string{"a", "b"}[p.h>>8&1]
		p.stand(c, out, piece, 14, 38, 1, 3)
		p.stand(c, out, piece, -14, 38, 1, 1)
	}
}

// cart dresses a handcart: boards, and a round wheel on each side over
// the two blocks of log that stand for it.
func (p *hearthyardProp) cart(c *detail.Context, out *detail.Block, a, y, d int) {
	g := &out.Grid
	switch c.Block {
	case world.Log:
		// The axle's box, a cube slimmer all round than its blocks.
		g.Fill(detail.TimberDark)
		for _, side := range walls {
			hearthyardOver(c, g, side, func(int, int) (detail.Material, bool) { return detail.TimberDark, true })
		}
		if y != 0 {
			return
		}
		if a < 0 {
			p.stand(c, out, "hearthyard_wheel", -38, 0, -26, 1)
		} else {
			p.stand(c, out, "hearthyard_wheel", 46, 0, -26, 3)
		}
	case world.Crate:
		hearthyardCrate(c, g)
		p.stand(c, out, "hearthyard_carrots", -2, 48, 1, 0)
	case world.Timber:
		// The shafts: the bar's under side and front are cut back.
		g.Fill(detail.Timber)
		hearthyardOver(c, g, 3, func(int, int) (detail.Material, bool) { return detail.TimberDark, true })
		hearthyardOver(c, g, p.side, func(i, b int) (detail.Material, bool) {
			return detail.TimberDark, b < 4 || b == 7
		})
	default:
		g.Fill(detail.Plank)
		for _, side := range walls {
			hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
				switch {
				case b == 7 && y == 2 || b == 0 && y == 1:
					return hearthyardCrateFrame, false
				case b == 3 || b == 7:
					return hearthyardBoardShade, true
				case b > 3:
					return hearthyardBoardA, false
				}
				return hearthyardBoardB, false
			})
		}
		if y == 1 && a == 0 && d == -1 {
			p.stand(c, out, "hearthyard_flour_sack", 1, 32, -15, 0)
		}
	}
}

// The greens of the garden's herbs, and what blooms and grows in a bed.
var (
	hearthyardHerbs = [3]detail.Material{
		hearthyardDefine("herb_a", 86, 128, 58, detail.Speckle(26)),
		hearthyardDefine("herb_b", 66, 106, 50, detail.Speckle(26)),
		hearthyardDefine("herb_c", 118, 150, 84, detail.Speckle(26)),
	}
	hearthyardHerbShade = hearthyardDefine("herb_shade", 44, 74, 36, detail.Speckle(20))
	hearthyardBlooms    = [...]string{"hearthyard_blooms_red", "hearthyard_blooms_violet", "hearthyard_blooms_white", "hearthyard_blooms_gold"}
	hearthyardGrown     = [...]string{"hearthyard_cabbages", "hearthyard_pumpkin", "hearthyard_carrots", "hearthyard_cabbages"}
)

// bed dresses a garden bed: its two rows of herbs are loose clumps with
// flowers over them, each row of its own kinds; between them grow the
// things a kitchen wants; and somebody left their tools.
func (p *hearthyardProp) bed(c *detail.Context, out *detail.Block, a, y, d int) {
	g := &out.Grid
	if y < 0 {
		g.Fill(hearthyardSlabA)
		hearthyardOver(c, g, 2, func(i, j int) (detail.Material, bool) {
			u := a*detail.Cubes + i
			if along(p.side) == 2 {
				u = a*detail.Cubes + j
			}
			if iabs(a) == 4 {
				u += d * detail.Cubes
			}
			if fmod(u, 12) == 0 {
				return hearthyardJoint, true
			}
			return hearthyardTone(detail.Hash(fdiv(u, 12), d, 0, p.h), hearthyardPath), false
		})
		if a == 4 && d == 2 {
			p.stand(c, out, "hearthyard_watering_can", 66, 0, 34, 0)
		}
		if a == -4 && d == -2 {
			p.stand(c, out, "hearthfolk_bees", -30, 26, -6, 0)
		}
		return
	}
	green := hearthyardHerbs[(p.h>>3+uint32(d+1)/2+uint32(fdiv(a+4, 2)))%3]
	g.Fill(green)
	for side := range detail.Sides {
		if side == 3 {
			continue
		}
		hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
			// Clumps two cubes wide, some of them set back.
			h := detail.Hash(c.X*4+i/2, c.Y*4+b/2, c.Z*4+side, 0x68790051)
			if h%4 == 0 {
				return hearthyardHerbShade, true
			}
			return green, false
		})
	}
	if c.At(0, 1, 0) == world.Air && (fmod(a, 2) == 0 || a == -3) {
		kind := (int(p.h>>8) + (d+1)/2*2 + fdiv(a+4, 4)) & 3
		p.stand(c, out, hearthyardBlooms[kind], a*detail.Voxels, detail.Voxels, d*detail.Voxels, 0)
	}
	if d == 1 && (a == -2 || a == 0 || a == 2) {
		piece := hearthyardGrown[(int(p.h>>12)+a/2+1)&3]
		for i := -1; i <= 1; i++ {
			// The Keep's walls stand over a corner of two of the beds.
			if x, y, z := p.block(a+i, 0, 0); c.At(x-c.X, y-c.Y, z-c.Z) != world.Air {
				return
			}
		}
		size := hearthyardPieceSizes[piece]
		p.stand(c, out, piece, a*detail.Voxels+8-size.w/2, 0, (detail.Voxels-size.d)/2, 0)
	}
}

// brazier dresses a brazier: a pillar with a foot and a neck, a bowl of
// iron with a bright rim, and the embers in it.
func (p *hearthyardProp) brazier(c *detail.Context, g *detail.Grid, y int) {
	switch c.Block {
	case world.Embers:
		hearthyardEmbers(c, g)
	case world.Iron:
		g.Fill(hearthyardIronPlate)
		for _, side := range walls {
			hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
				if b >= 6 {
					return hearthyardIronLit, false
				}
				return hearthyardIronPlate, b < 2 || i == 0 && b < 6 && fmod(b, 2) == 1
			})
		}
		hearthyardOver(c, g, 3, func(int, int) (detail.Material, bool) { return hearthyardIronPlate, true })
	default:
		g.Fill(hearthyardSlabA)
		for _, side := range walls {
			hearthyardOver(c, g, side, func(i, b int) (detail.Material, bool) {
				v := y*detail.Cubes + b
				if v < 4 || v >= 21 || v == 12 {
					return hearthyardSlabC, false
				}
				return hearthyardSlabA, true
			})
		}
	}
}
