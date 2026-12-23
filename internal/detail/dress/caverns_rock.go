package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The caverns' rock: beds, worn corners, floors, drips.

// The salts of every choice the caverns make: no two share one.
const (
	cavernsSaltFault uint32 = 0x63610000 + iota
	cavernsSaltBed
	cavernsSaltWorn
	cavernsSaltFloor
	cavernsSaltFloorEdge
	cavernsSaltRib
	cavernsSaltPatch
	cavernsSaltDawn
	cavernsSaltTip
	cavernsSaltPup
	cavernsSaltDrip
	cavernsSaltDripKind
	cavernsSaltStraws
	cavernsSaltCaps
	cavernsSaltPebble
	cavernsSaltCup
	cavernsSaltSnail
	cavernsSaltHands
	cavernsSaltBoat
	cavernsSaltFamily
	cavernsSaltRibbon
	cavernsSaltStrand
	cavernsSaltCrack
)

func cavernsDefine(name string, r, g, b uint8, grain int) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "caverns." + name, RGB: [3]uint8{r, g, b}, Grain: detail.Speckle(grain)})
}

// cavernsTones is one rock's colours: its own, a lighter and a darker
// bed, the shadow under a bed, and the cracks between great stones.
type cavernsTones struct {
	plain, light, dark, deep, crack detail.Material
}

// The hall's rock is warm, the rock under the land cool: each the mean
// of its block's tile (CragRock 105, 98, 92; Stone 118, 118, 123), so
// nothing changes colour where detail ends.
var (
	cavernsWarm = cavernsTones{
		plain: cavernsDefine("rock", 110, 102, 95, 20),
		light: cavernsDefine("rock_light", 125, 115, 104, 18),
		dark:  cavernsDefine("rock_dark", 92, 86, 81, 20),
		deep:  cavernsDefine("rock_deep", 58, 54, 54, 12),
		crack: cavernsDefine("rock_crack", 80, 74, 70, 12),
	}
	cavernsCool = cavernsTones{
		plain: cavernsDefine("cool", 122, 122, 127, 18),
		light: cavernsDefine("cool_light", 137, 136, 138, 16),
		dark:  cavernsDefine("cool_dark", 104, 104, 111, 18),
		deep:  cavernsDefine("cool_deep", 64, 64, 71, 12),
		crack: cavernsDefine("cool_crack", 90, 90, 97, 12),
	}
	cavernsMilk    = cavernsDefine("milk", 214, 200, 172, 8)
	cavernsMilkDim = cavernsDefine("milk_dim", 164, 150, 130, 12)
	cavernsCope    = cavernsDefine("cope", 96, 95, 97, 16)
	cavernsFlag    = cavernsDefine("flag", 84, 83, 86, 16)
	cavernsFlagLit = cavernsDefine("flag_light", 98, 96, 97, 16)
)

// cavernsFull is every cube of a block.
const cavernsFull = detail.Cubes

// The beds of the rock, in small cubes of height: five blocks high, then
// again. A bed that begins with a shadow line has its lowest row set
// back into the shade.
const cavernsBedsHigh = 5 * detail.Cubes

var cavernsBeds = [...]struct {
	from   int
	shadow bool
}{{0, true}, {14, false}, {20, true}, {32, false}}

// cavernsBedRow gives the tone of row y of the block's cubes, and
// whether it is a bed's shadow line. The beds have slipped a little,
// here and there, every eight blocks: no line is ruled right round the
// hall. (An even number of cubes, so a bed's edge is on the 12 cm grid.)
func cavernsBedRow(c *detail.Context, t *cavernsTones, y int) (m detail.Material, shadow bool) {
	fault := 2 * int(detail.Hash(c.X>>3, 0, c.Z>>3, cavernsSaltFault)%3)
	h := c.Y*detail.Cubes + y + fault
	at := fmod(h, cavernsBedsHigh)
	bed := 0
	for i := range cavernsBeds {
		if at >= cavernsBeds[i].from {
			bed = i
		}
	}
	if cavernsBeds[bed].shadow && at == cavernsBeds[bed].from {
		return t.deep, true
	}
	switch detail.Hash(fdiv(h, cavernsBedsHigh), bed, 0, cavernsSaltBed) % 4 {
	case 0:
		return t.light, false
	case 1:
		return t.dark, false
	}
	return t.plain, false
}

// cavernsRock fills the block with rock in beds, sets the shadow lines
// back on every side that can be seen, and wears its corners off. whole
// is a side that is left whole, for something painted on it (-1: none).
func cavernsRock(c *detail.Context, g *detail.Grid, t *cavernsTones, whole int) {
	top := c.Open(0, 1, 0)
	for y := 0; y < cavernsFull; y++ {
		m, shadow := cavernsBedRow(c, t, y)
		g.Box([3]int{0, y, 0}, [3]int{cavernsFull, y + 1, cavernsFull}, m)
		if !shadow || top && y == cavernsFull-1 {
			continue
		}
		for _, s := range walls {
			if s == whole || !open(c, s) {
				continue
			}
			for a := 0; a < cavernsFull; a++ {
				x, _, z := face(s, a, y, 0)
				g.Set(x, y, z, detail.Empty)
			}
		}
	}
	for _, s := range walls {
		if s != whole && open(c, s) {
			cavernsCrack(c, g, t, s)
		}
	}
	if top {
		cavernsTop(c, g, t)
	}
	if whole >= 0 {
		for b := 0; b < cavernsFull; b++ {
			for a := 0; a < cavernsFull; a++ {
				x, y, z := face(whole, a, b, 0)
				g.Set(x, y, z, t.light)
			}
		}
		return
	}
	cavernsWear(c, g, c.Hash(cavernsSaltWorn)&3 == 0)
}

// cavernsCrack draws the cracks that part a bed into great stones: one in
// every three blocks of a wall's length or so, in two beds of the four,
// each leaning a little.
func cavernsCrack(c *detail.Context, g *detail.Grid, t *cavernsTones, s int) {
	const long = 3 * detail.Cubes
	base := [3]int{c.X * detail.Cubes, 0, c.Z * detail.Cubes}[along(s)]
	for y := 0; y < cavernsFull; y++ {
		h := c.Y*detail.Cubes + y
		tall := fdiv(h, cavernsBedsHigh/2)
		for a := 0; a < cavernsFull; a++ {
			n := fdiv(base+a, long)
			r := detail.Hash(n, tall, s>>1, cavernsSaltCrack)
			if r%4 == 0 {
				continue
			}
			at := int(r>>4%(long-4)) + fmod(h, cavernsBedsHigh/2)/7
			if fmod(base+a, long) != at {
				continue
			}
			if x, _, z := face(s, a, y, 0); g.At(x, y, z) != detail.Empty {
				g.Set(x, y, z, t.crack)
			}
		}
	}
}

// cavernsWear takes the small cubes off every edge where two sides of
// the block can be seen: stairs of square blocks become boulders. light
// leaves the edges round the top, which a keeper walks on.
func cavernsWear(c *detail.Context, g *detail.Grid, light bool) {
	var on [6]bool
	for i := range detail.Sides {
		on[i] = open(c, i)
	}
	cut := func(s, r int) {
		for a := 0; a < cavernsFull; a++ {
			var p [3]int
			for _, i := range [2]int{s, r} {
				d := &detail.Sides[i]
				if d.Normal[d.Axis] > 0 {
					p[d.Axis] = cavernsFull - 1
				}
			}
			p[3-detail.Sides[s].Axis-detail.Sides[r].Axis] = a
			g.Set(p[0], p[1], p[2], detail.Empty)
		}
	}
	for s := 0; s < 6; s++ {
		for r := s + 1; r < 6; r++ {
			if !on[s] || !on[r] || detail.Sides[s].Axis == detail.Sides[r].Axis {
				continue
			}
			if light && (s == 2 || r == 2) {
				continue
			}
			cut(s, r)
		}
	}
}

// cavernsWearSides is cavernsWear for the upright edges alone.
func cavernsWearSides(c *detail.Context, g *detail.Grid) {
	for _, ew := range [2]int{0, 1} {
		for _, sn := range [2]int{4, 5} {
			if !open(c, ew) || !open(c, sn) {
				continue
			}
			x, z := cavernsFull-1, cavernsFull-1
			if ew == 1 {
				x = 0
			}
			if sn == 5 {
				z = 0
			}
			g.Box([3]int{x, 0, z}, [3]int{x + 1, cavernsFull, z + 1}, detail.Empty)
		}
	}
}

// cavernsTop lays the top of a block of rock: its own tone, and patches
// of lighter rock two blocks across with ragged edges.
func cavernsTop(c *detail.Context, g *detail.Grid, t *cavernsTones) {
	const wide = 2 * detail.Cubes
	for z := 0; z < cavernsFull; z++ {
		for x := 0; x < cavernsFull; x++ {
			wx, wz := c.X*detail.Cubes+x, c.Z*detail.Cubes+z
			jx := 2 * int(detail.Hash(fdiv(wz, 4), 0, 0, cavernsSaltFloorEdge)%3)
			jz := 2 * int(detail.Hash(fdiv(wx, 4), 1, 0, cavernsSaltFloorEdge)%3)
			m := t.plain
			switch detail.Hash(fdiv(wx+jx, wide), 0, fdiv(wz+jz, wide), cavernsSaltFloor) % 8 {
			case 0, 1:
				m = t.light
			case 2:
				m = t.dark
			}
			g.Set(x, cavernsFull-1, z, m)
		}
	}
}

// cavernsAir reports whether a piece may stand in the block (dx, dy, dz)
// from c.
func cavernsAir(c *detail.Context, dx, dy, dz int) bool { return c.At(dx, dy, dz) == world.Air }

// cavernsHang dresses the end of a post of rock that hangs from a roof:
// a cream tip, and a drip under it. free says there is room for a long
// one: more than one block of air, which a recipe cannot see for itself.
func cavernsHang(c *detail.Context, out *detail.Block, free bool) {
	sides := cavernsSides(c)
	if sides < 2 || sides == 2 && c.Hash(cavernsSaltDrip)%7 != 0 || !cavernsAir(c, 0, -1, 0) || c.Open(0, 1, 0) {
		return
	}
	for y := 0; y < 6; y++ {
		m := cavernsMilk
		if y >= 4 {
			m = cavernsMilkDim
		}
		for _, s := range walls {
			if !open(c, s) {
				continue
			}
			for a := 0; a < cavernsFull; a++ {
				if x, _, z := face(s, a, y, 0); out.Grid.At(x, y, z) != detail.Empty {
					out.Grid.Set(x, y, z, m)
				}
			}
		}
	}
	// The tip is a small cube thinner on every side: the milk behind it.
	for y := 0; y < 4; y++ {
		for _, s := range walls {
			if !open(c, s) {
				continue
			}
			for a := 0; a < cavernsFull; a++ {
				x, _, z := face(s, a, y, 0)
				if y < 2 {
					out.Grid.Set(x, y, z, detail.Empty)
				}
				if x, _, z := face(s, a, y, 1); out.Grid.At(x, y, z) != detail.Empty {
					out.Grid.Set(x, y, z, cavernsMilk)
				}
			}
		}
	}
	cavernsDrip(c, out, free)
}

// cavernsDrip hangs one of the drips under the block: the longest only
// where there is room for it.
func cavernsDrip(c *detail.Context, out *detail.Block, free bool) {
	name := "caverns_drip_a"
	if !free {
		name = "caverns_drip_b"
	}
	switch c.Hash(cavernsSaltDripKind) % 5 {
	case 0, 1:
		name = "caverns_drip_b"
	case 2:
		name = "caverns_drip_twin"
	}
	out.Place(name, 8, -2, 8, int(c.Hash(cavernsSaltDripKind)>>8)&3, false)
}

// cavernsCupOn tips the top of a stalagmite with cream, and puts a cup
// that the drips wore on every second one.
func cavernsCupOn(c *detail.Context, out *detail.Block) {
	for y := cavernsFull - 2; y < cavernsFull; y++ {
		for z := 0; z < cavernsFull; z++ {
			for x := 0; x < cavernsFull; x++ {
				if out.Grid.At(x, y, z) != detail.Empty {
					out.Grid.Set(x, y, z, cavernsMilkDim)
				}
			}
		}
	}
	if cavernsAir(c, 0, 1, 0) && c.Hash(cavernsSaltCup)&1 == 0 {
		out.Place("caverns_cup", 8, 16, 8, int(c.Hash(cavernsSaltCup)>>4)&3, false)
	}
}

// cavernsUnder hangs straws from a flat roof, one block in odds.
func cavernsUnder(c *detail.Context, out *detail.Block, odds uint32) {
	if cavernsSides(c) == 0 && cavernsAir(c, 0, -1, 0) && c.Hash(cavernsSaltStraws)%odds == 0 {
		if c.Hash(cavernsSaltStraws)>>8&1 == 0 {
			cavernsWhole(out, "caverns_straws", -2, int(c.Hash(cavernsSaltStraws)>>12)&3)
			return
		}
		cavernsDrip(c, out, false)
	}
}

// cavernsWhole places a piece that is a whole block wide, with its anchor
// at voxel 8, inside its block whichever way it is turned.
func cavernsWhole(out *detail.Block, piece string, y, turn int) {
	at := [4][2]int{{8, 8}, {7, 8}, {7, 7}, {8, 7}}[turn]
	out.Place(piece, at[0], y, at[1], turn, false)
}

// cavernsGround puts what grows and lies on the ground on the top of a
// block of rock: lampcaps in a corner by a wall, and pebbles, more of
// them at the foot of a step.
func cavernsGround(c *detail.Context, out *detail.Block, caps, pebbles uint32) {
	if !cavernsAir(c, 0, 1, 0) {
		return
	}
	wall := -1
	for _, s := range walls {
		n := detail.Sides[s].Normal
		b := c.At(n[0], 1, n[2])
		if b == world.EmberOre || b == world.Lantern {
			return
		}
		if !c.Open(n[0], 1, n[2]) {
			wall = s
		}
	}
	if wall >= 0 {
		pebbles = max(pebbles/4, 1)
		if h := c.Hash(cavernsSaltCaps); h%caps == 0 {
			n := detail.Sides[wall].Normal
			out.Place("trees_glowcaps", 8+3*n[0], 16, 8+3*n[2], int(h>>8)&3, h>>10&1 == 0)
			return
		}
	}
	if h := c.Hash(cavernsSaltPebble); h%pebbles == 0 {
		name := "caverns_pebbles_a"
		if h>>8&1 == 0 {
			name = "caverns_pebbles_b"
		}
		out.Place(name, 8, 16, 8, int(h>>9)&3, h>>11&1 == 0)
	}
}

// dressHall: rock, spikes, paint, and the causeway's parapet.
func (v *cavernsSite) dressHall(c *detail.Context, out *detail.Block) {
	if c.Block == world.KeepStoneDark {
		v.dressParapet(c, out)
		return
	}
	if c.Y >= v.floor+cavernsHigh {
		// The end of a stalactite far overhead: rock, with a cream tip.
		out.Grid.Fill(cavernsWarm.plain)
		out.Grid.Box([3]int{0, 0, 0}, [3]int{cavernsFull, 3, cavernsFull}, cavernsMilkDim)
		return
	}
	paint := v.paintAt(c)
	cavernsRock(c, &out.Grid, &cavernsWarm, paint.side)
	if paint.side >= 0 {
		put(out, paint.side, paint.piece, 0, 0, 0, 16, paint.mirror)
		return
	}
	up, down := c.Open(0, 1, 0), c.Open(0, -1, 0)
	switch {
	case down && !up && c.Y > v.floor+8 && cavernsSides(c) >= 2:
		cavernsHang(c, out, c.Y > v.floor+16)
	case up && cavernsSides(c) == 4 && !down:
		cavernsCupOn(c, out)
	case down && c.Y > v.floor+8 && c.Y < v.floor+40:
		cavernsUnder(c, out, 14)
	case up && c.Y < v.floor+16:
		if c.Y == v.floor-1 && v.rootFoot(c, out) {
			return
		}
		cavernsGround(c, out, 18, 22)
	}
}

// dressFloor: the hall's floor and the tunnels'.
func (v *cavernsSite) dressFloor(c *detail.Context, out *detail.Block) {
	cavernsRock(c, &out.Grid, &cavernsWarm, -1)
	if t := v.tunnelAt(c.X, c.Y+1, c.Z); t != nil {
		// A way worn by feet, down the middle.
		off, _ := cavernsTunnelWay(t, c.X-v.x, c.Z-v.z)
		if off < 2.6 {
			out.Grid.Box([3]int{0, cavernsFull - 1, 0}, [3]int{cavernsFull, cavernsFull, cavernsFull}, cavernsWarm.light)
			return
		}
		if v.nookAt(c, out) {
			return
		}
	}
	if c.At(0, 1, 0) == world.Lantern {
		cavernsWhole(out, "caverns_collar", 16, int(c.Hash(cavernsSaltPebble))&3)
		return
	}
	cavernsGround(c, out, 9, 22)
}

// cavernsDressDeep: the caverns in the rock under the players' land.
// There a painted snail would have to know the way out, and does not, so
// there are none: a snail never lies.
func cavernsDressDeep(c *detail.Context, out *detail.Block) {
	cavernsRock(c, &out.Grid, &cavernsCool, -1)
	up, down := c.Open(0, 1, 0), c.Open(0, -1, 0)
	switch {
	case down && !up && cavernsSides(c) >= 3:
		cavernsHang(c, out, false)
	case down && !up:
		cavernsUnder(c, out, 12)
	case up && !down && cavernsSides(c) == 4:
		cavernsCupOn(c, out)
	case up && !down:
		cavernsGround(c, out, 8, 26)
	}
}
