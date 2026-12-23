package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Ember: ribs in a wall, crystal on the ground, and the Ember Root.

func cavernsGlow(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "caverns." + name, RGB: [3]uint8{r, g, b}, Glow: true})
}

// cavernsFire is the three tones of a crystal: its lit side, its middle
// and its shaded side.
type cavernsFire struct{ hot, mid, deep detail.Material }

// Ember is a banked fire, never lava: no white, and no red darker than
// its deep tone. Dawn crystal is the same shapes in rose, one cluster in
// twelve: a find.
var (
	cavernsAmber = cavernsFire{cavernsGlow("ember_hot", 255, 206, 104), cavernsGlow("ember", 246, 140, 48), cavernsGlow("ember_deep", 196, 84, 34)}
	cavernsDawn  = cavernsFire{cavernsGlow("dawn_hot", 255, 214, 196), cavernsGlow("dawn", 236, 134, 134), cavernsGlow("dawn_deep", 176, 78, 96)}
)

// cavernsEmber dresses ember ore wherever it is: in the Keep's hall, in
// the Chasm's seams, in the caverns under the land, and in what players
// build.
type cavernsEmber struct{}

func (cavernsEmber) Name() string                { return "ember_ore" }
func (cavernsEmber) Claims(*detail.Context) bool { return true }

func (cavernsEmber) Dress(c *detail.Context, out *detail.Block) {
	rock := false
	for _, s := range walls {
		n := detail.Sides[s].Normal
		rock = rock || !c.Open(n[0], 0, n[2]) && c.At(n[0], 0, n[2]) != world.EmberOre
	}
	switch sides := cavernsSides(c); {
	case sides == 0:
		cavernsPatch(c, &out.Grid)
	case (!rock || sides >= 3) && !c.Open(0, -1, 0):
		cavernsCrystal(c, out)
	default:
		cavernsRibs(c, out)
	}
}

// cavernsHost gives the tones of the rock an ember block is in.
func cavernsHost(c *detail.Context) *cavernsTones {
	for i := range detail.Sides {
		n := detail.Sides[i].Normal
		if c.At(n[0], n[1], n[2]) == world.Stone {
			return &cavernsCool
		}
	}
	return &cavernsWarm
}

// cavernsPatch is ember seen only from over or under it: a nest of
// crystal in the rock.
func cavernsPatch(c *detail.Context, g *detail.Grid) {
	t := cavernsHost(c)
	g.Fill(t.dark)
	h := c.Hash(cavernsSaltPatch)
	ax, az := int(h%3), int(h>>4%3)
	for _, y := range [2]int{0, cavernsFull - 1} {
		g.Box([3]int{ax, y, az}, [3]int{ax + 6, y + 1, az + 6}, cavernsAmber.deep)
		g.Box([3]int{ax + 1, y, az + 1}, [3]int{ax + 5, y + 1, az + 5}, cavernsAmber.mid)
		g.Box([3]int{ax + 2, y, az + 2}, [3]int{ax + 4, y + 1, az + 4}, cavernsAmber.hot)
	}
}

// cavernsRibs is ember in a wall: crystal that grew upright in a crack,
// in ribs that stand proud of the rock between them. The ribs move along
// every three blocks of height, like the pipes of an organ.
func cavernsRibs(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	t := cavernsHost(c)
	g.Fill(t.dark)
	shift := 2 * int(detail.Hash(c.X>>2, fdiv(c.Y, 3), c.Z>>2, cavernsSaltRib)%4)
	base := [3]int{c.X * detail.Cubes, 0, c.Z * detail.Cubes}
	top, foot := c.At(0, 1, 0) != world.EmberOre, c.At(0, -1, 0) != world.EmberOre
	for _, s := range walls {
		if !open(c, s) {
			continue
		}
		for a := 0; a < cavernsFull; a++ {
			// Two ribs side by side in every eight small cubes, a lit one
			// and a shaded one. Where the vein ends each has an end of its
			// own, and where one starts so has its foot: they are crystals,
			// not a lit window. Everything is on the 12 cm grid.
			u := base[along(s)] + a + shift
			rib := fmod(u, 8) / 2
			low, high := 0, 0
			if rib < 2 {
				h := detail.Hash(fdiv(u, 2), s, c.Y, cavernsSaltRib)
				high = cavernsFull
				if top {
					high -= 2 * int(h%3)
				}
				if foot {
					low = 2 * int(h>>4%2)
				}
			}
			m := cavernsAmber.hot
			if rib == 1 {
				m = cavernsAmber.deep
			}
			for b := 0; b < cavernsFull; b++ {
				x, y, z := face(s, a, b, 0)
				if b < low || b >= high {
					g.Set(x, y, z, detail.Empty)
					continue
				}
				g.Set(x, y, z, m)
			}
		}
	}
	cavernsWearSides(c, g)
	if c.Open(0, -1, 0) && cavernsAir(c, 0, -1, 0) && !c.Open(0, 1, 0) && cavernsSides(c) >= 3 {
		// The end of a stalactite: a drip of ember.
		out.Place("caverns_drip_ember", 8, -2, 8, int(c.Hash(cavernsSaltTip))&3, false)
	}
}

// cavernsCrystal is ember that stands free: an eight-sided crystal with a
// lit side and a shaded side, stepped in under its point.
func cavernsCrystal(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	fire := &cavernsAmber
	dawn := detail.Hash(c.X>>3, 0, c.Z>>3, cavernsSaltDawn)%12 == 0
	if dawn {
		fire = &cavernsDawn
	}
	turn := int(detail.Hash(c.X, 0, c.Z, cavernsSaltTip) & 3)
	for z := 0; z < cavernsFull; z++ {
		for x := 0; x < cavernsFull; x++ {
			// The tips' own facets: shaded in the west, lit in the east,
			// and turned with the tip.
			u := [4]int{x, z, cavernsFull - 1 - x, cavernsFull - 1 - z}[turn]
			m := fire.hot
			switch {
			case u < 3:
				m = fire.deep
			case u < 5:
				m = fire.mid
			}
			g.Box([3]int{x, 0, z}, [3]int{x + 1, cavernsFull, z + 1}, m)
		}
	}
	top := c.Open(0, 1, 0)
	for _, s := range walls {
		if !open(c, s) {
			continue
		}
		// Light from inside: a line up each side, a tone brighter than it.
		core := fire.hot
		if x, y, z := face(s, 4, 4, 0); g.At(x, y, z) == fire.deep {
			core = fire.mid
		}
		line := 2 + int(detail.Hash(c.X, s, c.Z, cavernsSaltTip)>>8%3)
		for b := 0; b < cavernsFull; b++ {
			x, y, z := face(s, line, b, 0)
			g.Set(x, y, z, core)
			x, y, z = face(s, line, b, 1)
			g.Set(x, y, z, core)
		}
		for a := 0; a < cavernsFull; a++ {
			if top {
				for b := 4; b < cavernsFull; b++ {
					x, y, z := face(s, a, b, 0)
					g.Set(x, y, z, detail.Empty)
				}
			}
			if c.At(0, -1, 0) != world.EmberOre {
				for b := 0; b < 2; b++ {
					x, y, z := face(s, a, b, 0)
					g.Set(x, y, z, fire.deep)
				}
			}
		}
	}
	cavernsWear(c, g, false)
	if top && cavernsAir(c, 0, 1, 0) {
		name := [4]string{"caverns_tip_a", "caverns_tip_a", "caverns_tip_b", "caverns_tip_c"}[c.Hash(cavernsSaltTip)>>4&3]
		if dawn {
			name = "caverns_tip_dawn"
		}
		out.Place(name, 8, 16, 8, turn, false)
	}
	if c.At(0, -1, 0) == world.EmberOre || dawn {
		return
	}
	// A crystal's foot: a small one beside it, or crumbs of it.
	h := c.Hash(cavernsSaltPup)
	s := walls[h>>8&3]
	n := detail.Sides[s].Normal
	if h%2 != 0 || !cavernsAir(c, n[0], 0, n[2]) || c.Open(n[0], -1, n[2]) || c.At(n[0], -1, n[2]) == world.EmberOre {
		return
	}
	name := "caverns_pup"
	if h>>4&1 == 0 {
		name = "caverns_crumbs"
	}
	out.Place(name, 8+16*n[0], 0, 8+16*n[2], int(h>>12)&3, false)
}

// The Root's bark, and the rope of the wishes round it.
var (
	cavernsBark      = cavernsDefine("bark", 82, 60, 49, 22)
	cavernsBarkRidge = cavernsDefine("bark_ridge", 108, 79, 61, 22)
	cavernsBarkDark  = cavernsDefine("bark_dark", 50, 38, 36, 14)
	cavernsRope      = cavernsDefine("rope", 196, 164, 110, 14)
	cavernsRopeDark  = cavernsDefine("rope_dark", 146, 116, 74, 14)
)

const (
	cavernsStrand = 16 // a strand of the Root is this many small cubes across
	// The rope of the wishes goes round the Root this far over the floor.
	cavernsRopeHigh = 4
)

// dressRoot: strands of bark that wind up into the dark, with sap that
// glows behind them, and a rope tied round it with ribbons on it. People
// came here to hope.
func (v *cavernsSite) dressRoot(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	dx, dz := c.X-v.root[0], c.Z-v.root[1]
	sap := c.Block == world.EmberOre
	var on [6]bool
	for i := range on {
		on[i] = open(c, i)
	}
	outer := func(x, y, z int) bool {
		return on[0] && x == cavernsFull-1 || on[1] && x == 0 || on[4] && z == cavernsFull-1 || on[5] && z == 0
	}
	for y := 0; y < cavernsFull; y++ {
		for z := 0; z < cavernsFull; z++ {
			for x := 0; x < cavernsFull; x++ {
				// Round the Root, and up: a strand's width every four
				// blocks, in steps the 12 cm grid can show.
				s := c.X*detail.Cubes + x
				if dz >= 0 {
					s = -s
				}
				if dx >= 0 {
					s += c.Z*detail.Cubes + z
				} else {
					s -= c.Z*detail.Cubes + z
				}
				s += 2 * fdiv(c.Y*detail.Cubes+y, 4)
				p := fmod(s, cavernsStrand)
				m, cut := cavernsBark, false
				if detail.Hash(fdiv(s, cavernsStrand), 0, 0, cavernsSaltStrand)%3 == 0 {
					m = cavernsBarkRidge
				}
				switch {
				case p < 2:
					m, cut = cavernsBarkDark, true
				case sap && p >= 6 && p < 10:
					m, cut = cavernsAmber.hot, true
				case sap && p >= 4 && p < 12:
					m, cut = cavernsAmber.mid, true
				}
				if cut && outer(x, y, z) {
					m = detail.Empty
				}
				g.Set(x, y, z, m)
			}
		}
	}
	if c.Y != v.floor+cavernsRopeHigh {
		if c.Y == v.floor {
			v.rootToes(c, out)
		}
		return
	}
	for b := 2; b < 5; b++ {
		m := cavernsRope
		if b == 3 {
			m = cavernsRopeDark
		}
		for _, s := range walls {
			if !on[s] {
				continue
			}
			for a := 0; a < cavernsFull; a++ {
				x, y, z := face(s, a, b, 0)
				g.Set(x, y, z, m)
			}
		}
	}
	for _, s := range walls {
		n := detail.Sides[s].Normal
		h := c.Hash(cavernsSaltRibbon + uint32(s)<<8)
		if on[s] && cavernsAir(c, n[0], 0, n[2]) && cavernsAir(c, n[0], -1, n[2]) && h%5 < 2 {
			stand(out, s, [3]string{"road_ribbons_a", "road_ribbons_b", "road_ribbons_c"}[h>>8%3], 8, 8, 0, 0)
			return
		}
	}
}

// rootToes lays the Root's toes on its island: six, low enough to step
// over. They run three blocks out, over the bare island the plan keeps
// clear round the Root.
func (v *cavernsSite) rootToes(c *detail.Context, out *detail.Block) {
	dx, dz := c.X-v.root[0], c.Z-v.root[1]
	for _, s := range walls {
		if !open(c, s) {
			continue
		}
		at := dx
		if along(s) == 2 {
			at = dz
		}
		if along(s) == 2 && (at == 0 || at == 7) || along(s) == 0 && at == 1 {
			// The toe runs along its +x: a quarter turn from its front.
			n := detail.Sides[s].Normal
			turn := map[[2]int]int{{1, 0}: 0, {0, 1}: 1, {-1, 0}: 2, {0, -1}: 3}[[2]int{n[0], n[2]}]
			x, z := 8, 8
			if n[0] > 0 {
				x = 16
			} else if n[0] < 0 {
				x = -1
			}
			if n[2] > 0 {
				z = 16
			} else if n[2] < 0 {
				z = -1
			}
			out.Place("caverns_toe", x, 0, z, turn, false)
			return
		}
	}
}

// rootFoot stands the wish cups on the island, on the side the causeway
// comes from, and reports whether the block has one.
func (v *cavernsSite) rootFoot(c *detail.Context, out *detail.Block) bool {
	if !v.hasRoot || !cavernsAir(c, 0, 1, 0) {
		return false
	}
	name := ""
	switch [2]int{c.X - v.root[0], c.Z - v.root[1]} {
	case [2]int{-4, 14}, [2]int{5, 13}:
		name = "caverns_wish_cup"
	case [2]int{-3, 15}:
		name = "caverns_wish_cup_tipped"
	default:
		return false
	}
	out.Place(name, 8, 16, 8, int(c.Hash(cavernsSaltCup))&3, false)
	return true
}
