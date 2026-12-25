package worldgen

import (
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Whispering Amberwood (#576, docs/amberwood.md) is the land of the zone
// "whispering_amberwood". Package amberwood lays it out; here it becomes
// blocks. A world keeps the hexagons its wood was made on (WithAmberwood,
// AmberwoodHexes), or none: in a land without it nothing in this file makes
// any land.

// amberHexes is the wood's hexagons, held so that a Land can still be
// compared.
type amberHexes struct {
	at [amberwood.MaxHexes]hexgrid.Hex
	n  int
}

// WithAmberwood gives the land with its Amberwood on the listed hexagons, at
// most amberwood.MaxHexes, in place of any it has.
func (l Land) WithAmberwood(hexes ...hexgrid.Hex) Land {
	l.amber = amberHexes{}
	l.amber.n = copy(l.amber.at[:], hexes)
	return l
}

// AmberwoodHexes gives the hexagons the wood was made on, for
// WithAmberwood: nil in a land without it.
func (l Land) AmberwoodHexes() []hexgrid.Hex {
	return append([]hexgrid.Hex(nil), l.amber.at[:l.amber.n]...)
}

// CheckAmberwood says what is wrong with hexagons for the wood of a land for a
// number of players that has the bog, the meadow or the crags on the hexagons taken,
// as checkZone does.
func CheckAmberwood(players int, taken, hexes []hexgrid.Hex) error {
	return checkZone("Amberwood", amberwood.MaxHexes, players, taken, hexes)
}

var previewAmberwood []hexgrid.Hex

// PreviewAmberwood has every Land made after it by Fresh hold the wood on the
// listed hexagons. Only a picture or a measurement of it calls it
// (-amberwood), before any world is made: such a world is never saved.
func PreviewAmberwood(hexes []hexgrid.Hex) { previewAmberwood = hexes }

// zoneAmberwood is where the zones built into the game have the wood.
func zoneAmberwood() []hexgrid.Hex { return zoneAt(amberwood.ZoneID, previewAmberwood) }

// inAmberwood reports whether a hexagon is the wood's. The Heart, a player's
// hexagon and those of the other zones are never.
func (l Land) inAmberwood(h hexgrid.Hex) bool {
	return l.amber.n > 0 && slices.Contains(l.amber.at[:l.amber.n], h) && !l.placed(h) && !l.inBog(h) && !l.inMeadow(h) && !l.inCrags(h)
}

// amberLand lists the wood's hexagons.
func (l Land) amberLand() (out []hexgrid.Hex) {
	for _, h := range l.amber.at[:l.amber.n] {
		if l.inAmberwood(h) {
			out = append(out, h)
		}
	}
	return out
}

// amberKey is all that the wood's plan depends on: a path comes in from the
// bog and from the crags, and which hexagons are theirs turns on the
// meadow's too.
type amberKey struct {
	seed   uint32
	at     amberHexes
	bog    bogHexes
	meadow meadowHexes
	crags  cragsHexes
}

var amberPlans sync.Map // amberKey to *amberwood.Plan

// Amberwood gives the layout of the wood, with its encounter sites, or nil
// in a world without one. It is shared: do not change it. It does not depend
// on how many players there are.
func (l Land) Amberwood() *amberwood.Plan {
	if len(l.amberLand()) == 0 {
		return nil
	}
	k := amberKey{l.Seed, l.amber, l.bog, l.meadow, l.crags}
	if p, ok := amberPlans.Load(k); ok {
		return p.(*amberwood.Plan)
	}
	hexes := slices.Clone(l.amber.at[:l.amber.n])
	// A path comes in from the zones just before this one, the bog and the
	// crags, and none from the meadow, which is for beginners.
	open := func(h hexgrid.Hex) bool {
		return !l.inMeadow(h) && (l.Layout.InHeart(h) || l.inBog(h) || l.inCrags(h) || h.Ring() <= plotRings && l.Layout.Index(h) <= MaxPlayers)
	}
	p, _ := amberPlans.LoadOrStore(k, amberwood.New(l.Seed, l.Grid(), hexes, open, func(x, z float64) float64 {
		return natural(l.Seed, x, z) // as beside the bog
	}, WaterLevel+beachHeight+amberwood.HollowDeep+2))
	return p.(*amberwood.Plan)
}

// amberColumn is a column of the wood as the rest of the generator reads it.
func (l Land) amberColumn(fx, fz float64) column {
	c := l.Amberwood().At(fx, fz)
	return column{height: c.Ground, top: l.amberTop(c, fx, fz), bridge: c.Bridge}
}

// amberTop is what shows on top of a column of the wood. At the border the
// land's own surface gives way to the wood's block by block.
func (l Land) amberTop(c amberwood.Column, fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	switch {
	case c.Bridge:
		return world.BridgeStone
	case c.Blend < 0.6 && !c.Path && hash(x, z, l.Seed+241) > c.Blend/0.6:
		return surface(l.Seed, x, z, c.Ground)
	case c.Path:
		return world.AmberEarth
	}
	return l.amberFloor(fx, fz)
}

// amberFloor is the wood's ground away from its paths: fallen leaves, with
// moss in patches, in the hollows and round the shrines.
func (l Land) amberFloor(fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	p := l.Amberwood()
	for _, s := range p.Sites {
		if d := math.Hypot(fx-s.X, fz-s.Z); s.Role == amberwood.Arena && d < s.Radius {
			// The arena is ringed with old stones laid level in the leaves.
			switch {
			case d > s.Radius-1.6 && hash(x, z, l.Seed+242) < 0.8, d < 2.6:
				return world.ShrineStone
			case d > 9 && d < 10.2:
				return world.AmberMoss
			}
			return world.AmberLitter
		}
	}
	for i, s := range p.Shrines {
		if d := math.Hypot(fx-s.X, fz-s.Z); d < s.Radius+1 {
			if i < len(p.Hexes) && d < 5.2 && hash(x, z, l.Seed+243) < 0.75 {
				return world.ShrineStone
			}
			return world.AmberMoss
		}
	}
	patch := valueNoise(fx/7, fz/7, l.Seed+244) + 0.3*(hash(x, z, l.Seed+245)-0.5)
	if h := p.HollowDist(fx, fz); h < 2 {
		patch += 0.16
	}
	if patch > 0.66 {
		return world.AmberMoss
	}
	return world.AmberLitter
}

// replaceAmberwood makes the wood's hexagons that want lists of the ordinary
// land that fill laid there, as replaceBog does.
func (l Land) replaceAmberwood(w *world.World, want map[hexgrid.Hex]bool) {
	g := l.Grid()
	for _, h := range l.amberLand() {
		if !want[h] {
			continue
		}
		x0, z0, x1, z1 := bounds(g, []hexgrid.Hex{h})
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if g.At(float64(x)+0.5, float64(z)+0.5) != h {
					continue
				}
				for y := w.Ceiling(x, z) - 1; y >= Lift; y-- {
					w.Set(x, y, z, world.Air)
				}
				l.fillAmberwood(w, x, z)
			}
		}
		const n = world.ChunkSize
		w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	}
	l.growAmberwood(w, want)
}

// bridgeDeck is how thick the deck of a bridge is.
const bridgeDeck = 2

// fillAmberwood lays the ground of one column, the brook, and the deck of a
// bridge over them.
func (l Land) fillAmberwood(w *world.World, x, z int) {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	c := l.Amberwood().At(fx, fz)
	ground, top := c.Ground, l.amberTop(c, fx, fz)
	if c.Bridge {
		ground, top = min(c.Bed, c.Ground), l.amberFloor(fx, fz)
	}
	if c.Brook {
		top = world.Sand
	}
	for y := Lift; y < max(ground, WaterLevel); y++ {
		b := world.BlockID(world.Water) // a pond of the land beside it, at the border
		switch {
		case y == ground-1:
			b = top
		case y < ground && (top == world.Grass || top == world.Sand):
			b = blockAt(top, ground, y)
		case y < ground && y >= ground-4:
			b = world.AmberEarth
		case y < ground:
			b = world.Stone
		}
		w.Set(x, y, z, b)
	}
	if c.Brook {
		w.Set(x, ground, z, world.Water)
	}
	if c.Bridge {
		for y := max(c.Ground-bridgeDeck, ground); y < c.Ground; y++ {
			w.Set(x, y, z, world.BridgeStone)
		}
		if c.Ground-bridgeDeck <= ground { // the foot of the arch is whole
			w.Set(x, c.Ground-1, z, world.BridgeStone)
		}
	}
}

// warden stands the wood's things in a world. It writes only in the wood's
// own hexagons and only into air, and it keeps the paths and the encounters'
// ground clear.
type warden struct {
	l    Land
	g    hexgrid.Grid
	p    *amberwood.Plan
	w    *world.World
	want map[hexgrid.Hex]bool
}

func (b *warden) mine(x, z int) bool {
	h := b.g.At(float64(x)+0.5, float64(z)+0.5)
	return b.want[h] && b.l.inAmberwood(h)
}

// shrineBody is the part of a great shrine's ground its stones take: the
// paths that meet there go round it.
const shrineBody = 3.6

// clear says whether a cell must stay air: over an encounter's ground, and
// over a path but for the middle of a great shrine.
func (b *warden) clear(x, y, z int) bool {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	for _, s := range b.p.Sites {
		if math.Hypot(fx-s.X, fz-s.Z) <= s.Radius+0.5 {
			return true
		}
	}
	for _, s := range b.p.Shrines[:len(b.p.Hexes)] {
		if math.Hypot(fx-s.X, fz-s.Z) <= shrineBody {
			return false
		}
	}
	d, _, _ := b.p.WalkDist(fx, fz)
	return d < amberwood.WalkHalf && y < b.l.Ground(x, z)+walkRoom
}

func (b *warden) put(x, y, z int, id world.BlockID) {
	if b.mine(x, z) && b.w.At(x, y, z) == world.Air && !b.clear(x, y, z) {
		b.w.Set(x, y, z, id)
	}
}

func (b *warden) roll(x, z int, salt uint32) float64 { return hash(x, z, b.l.Seed+salt) }

// ground is the height of the ground under a thing.
func (b *warden) ground(x, z float64) int {
	return b.l.Ground(int(math.Floor(x)), int(math.Floor(z)))
}

// growAmberwood stands the shrines, the trees, the hanging mushrooms, the
// parapets and the undergrowth.
func (l Land) growAmberwood(w *world.World, want map[hexgrid.Hex]bool) {
	p := l.Amberwood()
	if p == nil || !slices.ContainsFunc(l.amberLand(), func(h hexgrid.Hex) bool { return want[h] }) {
		return
	}
	b := &warden{l: l, g: l.Grid(), p: p, w: w, want: want}
	for i, s := range p.Shrines {
		if i < len(p.Hexes) {
			b.shrine(s)
		} else {
			b.home(s)
		}
	}
	for i, t := range p.Trees {
		b.tree(i, t)
	}
	for _, a := range p.Lamps {
		b.lamp(a)
	}
	x0, z0, x1, z1 := bounds(b.g, p.Hexes)
	b.floor(x0, z0, x1, z1)
}

// leaves is a crown's own leaves, with a few of the other colours in them.
func (b *warden) leaves(x, y, z, colour int) world.BlockID {
	if roll := hash(x+y*17, z, b.l.Seed+246); roll > 0.90 {
		colour = int(roll*1000) % 2 // golden or honey
	}
	return [3]world.BlockID{world.AmberLeavesGold, world.AmberLeavesHoney, world.AmberLeavesRusset}[colour]
}

// tree is a tall trunk on a flared foot, with a wide flat crown high over
// the ground. The crown has gaps, so light falls through it.
func (b *warden) tree(i int, t amberwood.Tree) {
	base := b.ground(t.X, t.Z)
	around(t.X, t.Z, t.Trunk+1.3, func(x, z int, d float64) {
		top := base + t.Clear + 3
		if d > t.Trunk {
			top = base + int(3.4*b.roll(x, z, 247)*(t.Trunk+1.3-d)) // roots
		}
		for y := b.l.Ground(x, z); y < top; y++ {
			b.put(x, y, z, world.AmberBark)
		}
	})
	for k := range 4 { // boughs that carry the crown
		a := 2 * math.Pi * (float64(k) + b.roll(i, k, 248)) / 4
		for s := t.Trunk; s < t.Crown*0.7; s += 0.6 {
			b.put(int(math.Floor(t.X+s*math.Cos(a))), base+t.Clear-2+int(s*0.45), int(math.Floor(t.Z+s*math.Sin(a))), world.AmberBark)
		}
	}
	around(t.X, t.Z, t.Crown, func(x, z int, d float64) {
		fx, fz := float64(x), float64(z)
		edge := d / t.Crown
		if edge > 0.86 && b.roll(x, z, 249) < 0.45 || d > t.Trunk+2 && valueNoise(fx/2.6, fz/2.6, b.l.Seed+250+uint32(t.Colour)) > 0.74 {
			return
		}
		lump := 1.6 * valueNoise(fx/3, fz/3, b.l.Seed+253)
		low := base + t.Clear + int(lump)
		high := low + 1 + int((1.2+0.36*t.Crown)*math.Sqrt(1-edge*edge)+lump)
		for y := low; y < high; y++ {
			b.put(x, y, z, b.leaves(x, y, z, t.Colour))
		}
	})
}

// lamp is a lantern mushroom hanging on a vine: a cap over lit gills.
func (b *warden) lamp(a amberwood.Lamp) {
	x, z := int(math.Floor(a.X)), int(math.Floor(a.Z))
	b.put(x, a.Y, z, world.LanternGill)
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			b.put(x+dx, a.Y+1, z+dz, world.LanternCap)
		}
	}
	b.put(x, a.Y+2, z, world.LanternCap)
	top := a.Y + 3 + a.Drop
	for y := a.Y + 3; y < top; y++ {
		b.put(x, y, z, world.HangingVine)
	}
	around(a.X, a.Z, 1.5, func(x, z int, _ float64) { // it never hangs from a gap
		for y := top; y < top+3; y++ {
			b.put(x, y, z, b.leaves(x, y, z, 1))
		}
	})
}

// shrine is the great lantern shrine of a hexagon: a carved pillar with a
// great light in it, under a small roof on four posts, and four carved
// stones round it.
func (b *warden) shrine(s amberwood.Shrine) {
	cx, cz, base := int(math.Floor(s.X)), int(math.Floor(s.Z)), b.ground(s.X, s.Z)
	mossy := func(x, y, z int) world.BlockID {
		if hash(x+y*13, z, b.l.Seed+254) < 0.35 {
			return world.AmberMoss
		}
		return world.ShrineStone
	}
	const eaves = 8
	for dx := -3; dx <= 3; dx++ {
		for dz := -3; dz <= 3; dz++ {
			x, z, ax, az := cx+dx, cz+dz, max(dx, -dx), max(dz, -dz)
			far := max(ax, az)
			if ax+az < 6 { // a step round it
				b.put(x, base, z, world.ShrineStone)
			}
			if ax == 2 && az == 2 {
				for y := 1; y < eaves; y++ {
					b.put(x, base+y, z, world.ShrineStone)
				}
			}
			for k := range 4 { // the roof steps in, and moss grows on it
				if far == 3-k || k == 0 && far == 2 {
					b.put(x, base+eaves+k, z, mossy(x, k, z))
				}
			}
		}
	}
	for y := 1; y < 3; y++ {
		b.put(cx, base+y, cz, world.ShrineRune)
	}
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			if dx*dz == 0 {
				b.put(cx+dx, base+4, cz+dz, world.LanternGill)
			}
			b.put(cx+dx, base+3, cz+dz, world.ShrineStone)
			b.put(cx+dx, base+5, cz+dz, world.LanternCap)
		}
	}
	b.put(cx, base+eaves+4, cz, world.ShrineRune)
	n := 0
	for k := range 24 {
		a := 2 * math.Pi * (float64(k*7%24) + 0.5) / 24
		x, z := s.X+6.6*math.Cos(a), s.Z+6.6*math.Sin(a)
		if walk, _, _ := b.p.WalkDist(x, z); walk < amberwood.WalkHalf+1.6 || n == 4 {
			continue
		}
		n++
		ix, iz := int(math.Floor(x)), int(math.Floor(z))
		tall := 3 + int(2*b.roll(ix, iz, 255))
		for y := range tall {
			id := world.BlockID(world.ShrineStone)
			if y == tall-2 {
				id = world.ShrineRune
			}
			b.put(ix, base+y, iz, id)
		}
		b.put(ix, base+tall, iz, world.AmberMoss)
	}
}

// home is a small shrine: a light between two posts under a mossy roof.
func (b *warden) home(s amberwood.Shrine) {
	cx, cz, base := int(math.Floor(s.X)), int(math.Floor(s.Z)), b.ground(s.X, s.Z)
	for f := -1; f <= 1; f++ {
		for side := -1; side <= 1; side++ {
			x, z := cx+f*s.DX-side*s.DZ, cz+f*s.DZ+side*s.DX
			for y := b.l.Ground(x, z); y <= base; y++ {
				b.put(x, y, z, world.ShrineStone)
			}
			if f == 0 && side != 0 || f < 0 && side == 0 {
				b.put(x, base+1, z, world.ShrineStone)
				b.put(x, base+2, z, world.ShrineStone)
			}
			b.put(x, base+3, z, world.AmberMoss)
		}
	}
	b.put(cx, base+1, cz, world.ShrineRune)
	b.put(cx, base+2, cz, world.LanternGill)
	b.put(cx, base+4, cz, world.ShrineStone)
}

// floor sets the parapets of the bridges, with a light at each end, and the
// piles of leaves, the ferns and the small mushrooms on the ground.
func (b *warden) floor(x0, z0, x1, z1 int) {
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !b.mine(x, z) {
				continue
			}
			fx, fz := float64(x)+0.5, float64(z)+0.5
			roll := b.roll(x, z, 256)
			c := b.p.At(fx, fz)
			if c.Parapet {
				if c.Ground-c.Bed < 1 && b.p.HollowDist(fx, fz) > 2 {
					continue
				}
				b.put(x, c.Ground, z, world.BridgeStone)
				if d := b.p.HollowDist(fx, fz); d > 0 && d < 1.2 {
					b.put(x, c.Ground+1, z, world.ShrineStone)
					b.put(x, c.Ground+2, z, world.LanternGill)
					b.put(x, c.Ground+3, z, world.LanternCap)
				}
				continue
			}
			if roll > 0.13 || c.Path || c.Bridge || c.Brook || c.Blend < 0.5 {
				continue
			}
			patch := valueNoise(fx/9, fz/9, b.l.Seed+257)
			switch top := b.w.At(x, c.Ground-1, z); {
			case roll < 0.012 && patch > 0.45 && (top == world.AmberLitter || top == world.AmberMoss):
				b.put(x, c.Ground, z, world.LanternShrooms)
			case top == world.AmberMoss:
				b.put(x, c.Ground, z, world.AmberFern)
			case top == world.AmberLitter && patch > 0.35:
				b.put(x, c.Ground, z, world.LeafPile)
			}
		}
	}
}
