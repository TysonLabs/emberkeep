package worldgen

import (
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Mossy Meadowlands (#570, docs/meadow.md) is the land of the zone
// "mossy_meadowlands". Package meadow lays it out; here it becomes blocks.
// A world keeps the hexagons its meadow was made on (WithMeadow,
// MeadowHexes), or none: in a land with no meadow nothing in this file makes
// any land.

// meadowHexes is the meadow's hexagons, held so that a Land can still be
// compared.
type meadowHexes struct {
	at [meadow.MaxHexes]hexgrid.Hex
	n  int
}

// WithMeadow gives the land with its meadow on the listed hexagons, at most
// meadow.MaxHexes, in place of any it has. CheckMeadow says whether they are
// right for one.
func (l Land) WithMeadow(hexes ...hexgrid.Hex) Land {
	l.meadow = meadowHexes{}
	l.meadow.n = copy(l.meadow.at[:], hexes)
	return l
}

// MeadowHexes gives the hexagons the land's meadow was made on, for
// WithMeadow: nil in a land with no meadow.
func (l Land) MeadowHexes() []hexgrid.Hex {
	return append([]hexgrid.Hex(nil), l.meadow.at[:l.meadow.n]...)
}

// CheckMeadow says what is wrong with hexagons for the meadow of a land for
// a number of players that has its bog on the hexagons bogs, as checkZone
// does.
func CheckMeadow(players int, bogs, hexes []hexgrid.Hex) error {
	return checkZone("meadow", meadow.MaxHexes, players, bogs, hexes)
}

var previewMeadow []hexgrid.Hex

// PreviewMeadow has every Land made after it by Fresh hold a meadow on the
// listed hexagons. Only a picture or a measurement of the meadow calls it
// (-meadow), before any world is made: such a world is never saved.
func PreviewMeadow(hexes []hexgrid.Hex) { previewMeadow = hexes }

// zoneMeadow is where the zones built into the game have the meadow.
func zoneMeadow() []hexgrid.Hex { return zoneAt(meadow.ZoneID, previewMeadow) }

// inMeadow reports whether a hexagon is the meadow's. The Heart, a player's
// hexagon and the bog's are never.
func (l Land) inMeadow(h hexgrid.Hex) bool {
	return l.meadow.n > 0 && slices.Contains(l.meadow.at[:l.meadow.n], h) && !l.placed(h) && !l.inBog(h)
}

// inZone reports whether a hexagon is a leveling zone's.
func (l Land) inZone(h hexgrid.Hex) bool {
	return l.inBog(h) || l.inMeadow(h) || l.inCrags(h) || l.inAmberwood(h) || l.inMountain(h)
}

// meadowLand lists the meadow's hexagons.
func (l Land) meadowLand() (out []hexgrid.Hex) {
	for _, h := range l.meadow.at[:l.meadow.n] {
		if l.inMeadow(h) {
			out = append(out, h)
		}
	}
	return out
}

// zoneLand lists the hexagons of the leveling zones: the bog's, the
// meadow's, the crags', the Amberwood's, then the mountain's.
func (l Land) zoneLand() []hexgrid.Hex {
	return slices.Concat(l.bogLand(), l.meadowLand(), l.cragsLand(), l.amberLand(), l.mountainLand())
}

type meadowKey struct {
	seed uint32
	at   meadowHexes
	bog  bogHexes
}

var meadowPlans sync.Map // meadowKey to *meadow.Plan

// Meadow gives the layout of the meadow, with its encounter sites and its
// streams, or nil in a world without one. It is shared: do not change it. It
// does not depend on how many players there are.
func (l Land) Meadow() *meadow.Plan {
	if len(l.meadowLand()) == 0 {
		return nil
	}
	k := meadowKey{l.Seed, l.meadow, l.bog}
	if p, ok := meadowPlans.Load(k); ok {
		return p.(*meadow.Plan)
	}
	hexes := slices.Clone(l.meadow.at[:l.meadow.n])
	// No trail leads to the bog beside it, which is for higher levels.
	open := func(h hexgrid.Hex) bool {
		return l.Layout.InHeart(h) || h.Ring() <= plotRings && l.Layout.Index(h) <= MaxPlayers && !slices.Contains(l.bog.at[:l.bog.n], h)
	}
	p, _ := meadowPlans.LoadOrStore(k, meadow.New(l.Seed, l.Grid(), hexes, open, func(x, z float64) float64 {
		return natural(l.Seed, x, z) // as beside the bog
	}, WaterLevel+beachHeight+1))
	return p.(*meadow.Plan)
}

// meadowColumn is a column of the meadow as the rest of the generator reads
// it. A stream's height is its bed's.
func (l Land) meadowColumn(fx, fz float64) column {
	c := l.Meadow().At(fx, fz)
	return column{height: c.Ground, top: l.meadowTop(c, fx, fz)}
}

// meadowTop is what shows on top of a column of the meadow. At the border
// the land's own surface gives way to the clover block by block.
func (l Land) meadowTop(c meadow.Column, fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	switch c.Is {
	case meadow.Water:
		return world.Water
	case meadow.Step:
		return world.MossStone
	case meadow.Trail:
		return world.Dirt
	}
	if c.Blend < 0.6 && hash(x, z, l.Seed+171) > c.Blend/0.6 {
		return surface(l.Seed, x, z, c.Ground)
	}
	if b := l.meadowFloor(fx, fz); b != world.Air {
		return b
	}
	return world.Clover
}

// meadowFloor is the old paving of the meadow's places, worn and grown over,
// or air where there is none.
func (l Land) meadowFloor(fx, fz float64) world.BlockID {
	p := l.Meadow()
	worn := hash(int(fx), int(fz), l.Seed+172)
	old := world.BlockID(world.Flagstone)
	if worn > 0.55 {
		old = world.MossStone
	}
	for _, s := range p.Sites {
		d := math.Hypot(fx-s.X, fz-s.Z)
		switch s.Role {
		case meadow.Arena:
			// Its middle and its edge show in the dark.
			if (d < 2.5 || d > 7 && d < 8.6 || d > s.Radius-2.2 && d < s.Radius-0.4) && worn < 0.86 {
				return old
			}
		case meadow.Conservatory:
			if d < s.Radius && worn < 0.93 {
				return old
			}
		}
	}
	for _, r := range p.Pools {
		if math.Hypot(fx-r.X, fz-r.Z) < r.Radius+1.3 {
			return world.KeepStonePale // the pool's rim
		}
	}
	for _, m := range p.Marks {
		if d := math.Hypot(fx-m.X, fz-m.Z); m.Role != meadow.Cellar && d < m.Radius-1.5 && worn < 0.72 {
			return old
		}
	}
	return world.Air
}

// replaceMeadow makes the meadow's hexagons that want lists of the ordinary
// land that fill laid there, as replaceBog does.
func (l Land) replaceMeadow(w *world.World, want map[hexgrid.Hex]bool) {
	g := l.Grid()
	for _, h := range l.meadowLand() {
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
				l.fillMeadow(w, x, z)
			}
		}
		const n = world.ChunkSize
		w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	}
	l.growMeadow(w, want)
}

// fillMeadow lays the ground and the water of one column.
func (l Land) fillMeadow(w *world.World, x, z int) {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	c := l.Meadow().At(fx, fz)
	top := l.meadowTop(c, fx, fz)
	if c.Is == meadow.Water {
		top = world.Sand // the bed
		if c.Pool {
			top = world.KeepStonePale
		}
	}
	for y := Lift; y < max(c.Ground, WaterLevel); y++ {
		b := world.BlockID(world.Water) // a pond of the land beside it, at the border
		switch {
		case y == c.Ground-1:
			b = top
		case y < c.Ground:
			b = blockAt(world.Grass, c.Ground, y)
		}
		w.Set(x, y, z, b)
	}
	if c.Is == meadow.Water {
		w.Set(x, c.Ground, z, world.Water)
	}
}

// gardener stands the meadow's things in a world. It writes only in the
// meadow's own hexagons and only into air, and it keeps the trails, the
// encounters' ground and the water clear.
type gardener struct {
	l    Land
	g    hexgrid.Grid
	p    *meadow.Plan
	w    *world.World
	want map[hexgrid.Hex]bool
	base int
}

func (b *gardener) mine(x, z int) bool {
	h := b.g.At(float64(x)+0.5, float64(z)+0.5)
	return b.want[h] && b.l.inMeadow(h)
}

// clear says whether a cell must stay air: over a trail, over an
// encounter's ground, and under the glass dome up to a keeper's jump.
func (b *gardener) clear(x, y, z int) bool {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	for _, s := range b.p.Sites {
		if math.Hypot(fx-s.X, fz-s.Z) <= s.Radius && (s.Role != meadow.Conservatory || y < b.base+walkRoom) {
			return true
		}
	}
	d, _, _, _ := b.p.WalkDist(fx, fz)
	return d < meadow.WalkHalf+0.8 && y < b.l.Ground(x, z)+walkRoom
}

func (b *gardener) put(x, y, z int, id world.BlockID) {
	if b.mine(x, z) && b.w.At(x, y, z) == world.Air && !b.clear(x, y, z) {
		b.w.Set(x, y, z, id)
	}
}

// mossy is the ruins' stone: old pale stone, half of it under moss.
func (b *gardener) mossy(x, y, z int) world.BlockID {
	if hash(x+y*17, z, b.l.Seed+173) < 0.5 {
		return world.MossStone
	}
	return world.KeepStonePale
}

// growMeadow stands the landmarks, the trees and the plants.
func (l Land) growMeadow(w *world.World, want map[hexgrid.Hex]bool) {
	p := l.Meadow()
	if p == nil || !slices.ContainsFunc(l.meadowLand(), func(h hexgrid.Hex) bool { return want[h] }) {
		return
	}
	b := &gardener{l: l, g: l.Grid(), p: p, w: w, want: want, base: p.Base}
	for _, s := range p.Sites {
		switch s.Role {
		case meadow.Arena:
			b.stones(s)
		case meadow.Conservatory:
			b.dome(s.X, s.Z, meadow.DomeRadius, 12)
		}
	}
	for _, r := range p.Domes {
		b.dome(r.X, r.Z, r.Radius, 8)
	}
	for i, m := range p.Marks {
		switch {
		case m.Role == meadow.Well:
			b.well(m)
		case m.Role == meadow.Cellar:
			b.cellar(m)
		case i%2 == 0:
			b.tower(m)
		default:
			b.house(m)
		}
	}
	x0, z0, x1, z1 := bounds(b.g, p.Hexes)
	b.trees(x0, z0, x1, z1)
	b.plants(x0, z0, x1, z1)
}

// stones stands the ancient stone circle: tall mossy stones, some still in
// pairs with a stone laid over them, each with a rune of glass that glows
// softly on the side that looks in.
func (b *gardener) stones(s meadow.Site) {
	const n = 12
	for k := range n {
		a := 2 * math.Pi * (float64(k) + 0.5*float64(k%2) + 0.2) / n
		r := s.Radius + 2.4
		x, z := int(math.Floor(s.X+r*math.Cos(a))), int(math.Floor(s.Z+r*math.Sin(a)))
		if d, _, _, _ := b.p.WalkDist(float64(x)+1, float64(z)+1); d < meadow.WalkHalf+3 {
			continue
		}
		tall := 6 + int(3*hash(k, int(s.X), b.l.Seed+174))
		if k%4 == 3 {
			tall = 3 // a broken one
		}
		for y := range tall {
			for dx := range 2 {
				for dz := range 2 {
					id := b.mossy(x+dx, b.base+y, z+dz)
					in := math.Hypot(float64(x+dx)+0.5-s.X, float64(z+dz)+0.5-s.Z) < r
					if y == 3 && tall > 3 && in && dx == dz {
						id = world.GlassAqua
					}
					b.put(x+dx, b.base+y, z+dz, id)
				}
			}
		}
		b.put(x, b.base+tall, z, b.mossy(x, tall, z))
	}
}

// dome is a glass dome of the old conservatory: white ribs, a ring or two
// round it, and pastel panes, many of them long gone, so that the sun comes
// in. Four wide arches lead in.
func (b *gardener) dome(cx, cz, r float64, ribs int) {
	n := int(r) + 1
	turn := 2 * math.Pi / float64(ribs)
	panes := []world.BlockID{world.GlassAqua, world.GlassLavender, world.GlassGold}
	for dx := -n; dx <= n; dx++ {
		for dz := -n; dz <= n; dz++ {
			x, z := int(math.Floor(cx))+dx, int(math.Floor(cz))+dz
			fx, fz := float64(x)+0.5-cx, float64(z)+0.5-cz
			flat := math.Hypot(fx, fz)
			if flat > r {
				continue
			}
			a := math.Mod(math.Atan2(fz, fx)+2*math.Pi, 2*math.Pi)
			for y := 0; y <= n; y++ {
				d := math.Hypot(flat, float64(y))
				if d > r || d <= r-1.15 {
					continue
				}
				// The arches look the four ways between the axes.
				arch := math.Abs(math.Mod(a, math.Pi/2)-math.Pi/4) * r
				wide := 3.6 * r / meadow.DomeRadius
				if y <= int(r*0.45) && arch < wide {
					if y == int(r*0.45) || arch > wide-1 {
						b.put(x, b.base+y, z, world.Plaster)
					}
					continue
				}
				rib := math.Abs(math.Mod(a+turn/2, turn)-turn/2) * flat
				level := int(float64(y) / r * 5)
				id := world.BlockID(world.Plaster)
				if y > 0 && rib > 0.72 && y != int(r*0.45) && flat > 1.8 {
					pane := int(a / turn)
					roll := hash(pane*7+level, int(cx), b.l.Seed+175)
					if roll > 0.52 || hash(x, z+y*31, b.l.Seed+176) > 0.86 {
						continue // the pane is gone
					}
					id = panes[(pane+level)%3]
				} else if y == 0 && hash(x, z, b.l.Seed+177) < 0.5 {
					id = world.MossStone
				}
				b.put(x, b.base+y, z, id)
			}
			// Ivy climbs on the ribs from outside.
			if rib := math.Abs(math.Mod(a+turn/2, turn)-turn/2) * flat; flat > r-1.1 && rib < 1.4 && hash(x, z, b.l.Seed+178) < 0.5 {
				for y := range 2 + int(4*hash(z, x, b.l.Seed+178)) {
					b.put(x, b.base+y, z, world.Leaves)
				}
			}
		}
	}
}

// well is the mossy well: a round wall, water in it, two posts and a small
// mossy roof with a lantern. It stands where the trails meet, and they go
// round it.
func (b *gardener) well(m meadow.Mark) {
	cx, cz := int(math.Floor(m.X)), int(math.Floor(m.Z))
	set := func(dx, y, dz int, id world.BlockID) {
		if b.mine(cx+dx, cz+dz) {
			b.w.Set(cx+dx, b.base+y, cz+dz, id)
		}
	}
	for dx := -3; dx <= 3; dx++ {
		for dz := -3; dz <= 3; dz++ {
			d := math.Hypot(float64(dx), float64(dz))
			if d < 3.2 && d >= 1.6 {
				set(dx, 0, dz, b.mossy(cx+dx, 0, cz+dz))
				if d > 2.1 {
					set(dx, 1, dz, b.mossy(cx+dx, 1, cz+dz))
				}
			}
			if d < 1.6 {
				set(dx, 0, dz, world.Water)
			}
			// The roof steps in as it climbs.
			for k := range 3 {
				if max(dx, -dx) <= 3-k && max(dz, -dz) == 3-k {
					id := world.BlockID(world.Planks)
					if hash(cx+dx, cz+dz+k, b.l.Seed+179) < 0.55 {
						id = world.Leaves
					}
					set(dx, 6+k, dz, id)
				}
			}
		}
	}
	for _, dx := range []int{-2, 2} {
		for y := 1; y <= 6; y++ {
			set(dx, y, 0, world.Timber)
		}
	}
	for dx := -1; dx <= 1; dx++ {
		set(dx, 6, 0, world.Timber)
	}
	set(0, 8, 0, world.Leaves)
	set(0, 5, 0, world.Lantern)
}

// tower is the stump of a round tower, broken off on a slope, with ivy.
func (b *gardener) tower(m meadow.Mark) {
	r := m.Radius - 1
	lean := 2 * math.Pi * hash(int(m.X), int(m.Z), b.l.Seed+180)
	for dx := -7; dx <= 7; dx++ {
		for dz := -7; dz <= 7; dz++ {
			x, z := int(math.Floor(m.X))+dx, int(math.Floor(m.Z))+dz
			fx, fz := float64(x)+0.5-m.X, float64(z)+0.5-m.Z
			d := math.Hypot(fx, fz)
			if d > r || d < r-1.5 {
				continue
			}
			a := math.Atan2(fz, fx)
			tall := int(5.5 + 4*math.Cos(a-lean) + 2*hash(x/2, z/2, b.l.Seed+181))
			window := math.Abs(math.Mod(a+2*math.Pi, math.Pi/2)-math.Pi/4) < 0.16
			for y := range tall {
				if window && y >= 3 && y <= 5 {
					continue
				}
				b.put(x, b.base+y, z, b.mossy(x, y, z))
			}
			if hash(x, z, b.l.Seed+182) < 0.3 {
				b.put(x, b.base+tall, z, world.Leaves)
			}
		}
	}
}

// house is what is left of a stone house: its corners stand, the walls
// between them have crumbled, and one keeps the arch of its window.
func (b *gardener) house(m meadow.Mark) {
	cx, cz := int(math.Floor(m.X)), int(math.Floor(m.Z))
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			ax, az := max(dx, -dx), max(dz, -dz)
			if max(ax, az) != 4 {
				continue
			}
			tall := 1 + min(ax, az) + int(2.5*hash(cx+dx, cz+dz, b.l.Seed+183))
			kept := dz == -4 && m.DZ != -1 || dz == 4 && m.DZ == -1
			if kept {
				tall = 7
			}
			for y := range tall {
				if kept && ax <= 1 && y >= 2 && y <= 4 {
					continue
				}
				b.put(cx+dx, b.base+y, cz+dz, b.mossy(cx+dx, y, cz+dz))
			}
			if hash(cx+dx, cz+dz, b.l.Seed+184) < 0.28 {
				b.put(cx+dx, b.base+tall, cz+dz, world.Leaves)
			}
		}
	}
}

// cellar is the hillside entrance of the Flooded Root Cellar: a mossy stone
// front set in the hill, water standing in its doorway, and a door that is
// shut. The dungeon behind it is a later epic's.
func (b *gardener) cellar(m meadow.Mark) {
	cx, cz := int(math.Floor(m.X)), int(math.Floor(m.Z))
	at := func(f, side int) (x, z int) { return cx + f*m.DX - side*m.DZ, cz + f*m.DZ + side*m.DX }
	set := func(f, y, side int, id world.BlockID) {
		if x, z := at(f, side); b.mine(x, z) {
			b.w.Set(x, b.base+y, z, id)
		}
	}
	const wide, high = 5, 8
	for side := -wide; side <= wide; side++ {
		s := max(side, -side)
		for f := -3; f <= 2; f++ {
			x, z := at(f, side)
			for y := range high - s/3 {
				switch {
				case s <= 1 && y <= 4 && f > -2: // the doorway
					set(f, y, side, world.Air)
				case s <= 1 && y <= 4 && f == -2:
					id := world.BlockID(world.Planks)
					if y == 1 || y == 3 {
						id = world.Timber
					}
					set(f, y, side, id)
				case s == 2 && y <= 5 && f == 2 || s <= 2 && y == 5 && f == 2:
					set(f, y, side, world.KeepStonePale) // its frame
				case f < 2 && b.w.At(x, b.base+y, z) == world.Clover:
				default:
					set(f, y, side, b.mossy(x, y, z))
				}
			}
			if s <= 1 && f > -2 && f < 2 {
				set(f, -2, side, world.MossStone)
				set(f, -1, side, world.Water)
			}
			if hash(x, z, b.l.Seed+185) < 0.4 {
				b.put(x, b.base+high-s/3, z, world.Leaves)
			}
		}
		if s == 3 {
			set(3, 4, side, world.Timber)
			set(3, 3, side, world.Lantern)
		}
	}
	// Low walls hold the hill back on both sides of the way in.
	for f := 3; f <= 9; f++ {
		for _, side := range []int{-wide, wide} {
			x, z := at(f, side)
			for y := range max(int(b.p.At(float64(x)+0.5, float64(z)+0.5).Hill)+1, 1) {
				set(f, y, side, b.mossy(x, y, z))
			}
		}
	}
}

// trees stands a few round trees, well away from the encounters.
func (b *gardener) trees(x0, z0, x1, z1 int) {
	const cell = 15
	seed := b.l.Seed
	for gx := x0 / cell; gx <= x1/cell; gx++ {
		for gz := z0 / cell; gz <= z1/cell; gz++ {
			x, z := gx*cell+int(hash(gx, gz, seed+186)*cell), gz*cell+int(hash(gx, gz, seed+187)*cell)
			if !b.mine(x, z) || hash(gx, gz, seed+188) > 0.5 {
				continue
			}
			fx, fz := float64(x)+0.5, float64(z)+0.5
			c := b.p.At(fx, fz)
			walk, _, _, _ := b.p.WalkDist(fx, fz)
			if c.Is != meadow.Dry || c.Hill > 0 || walk < 5 || b.p.SiteDist(fx, fz) < 6 || b.p.StreamDist(fx, fz) < 3 || b.p.Inside(fx, fz) < 8 {
				continue
			}
			tall := 6 + int(3*hash(x, z, seed+189))
			r := 3.0 + 1.3*hash(z, x, seed+189)
			for y := range tall {
				b.put(x, c.Ground+y, z, world.Log)
			}
			n := int(r) + 1
			for dx := -n; dx <= n; dx++ {
				for dy := -2; dy <= n; dy++ {
					for dz := -n; dz <= n; dz++ {
						d := math.Hypot(math.Hypot(float64(dx), float64(dz)), float64(dy)*1.25)
						if d < r+0.9*(hash(x+dx+dy*57, z+dz, seed+190)-0.5) {
							b.put(x+dx, c.Ground+tall+1+dy, z+dz, world.Leaves)
						}
					}
				}
			}
		}
	}
}

// plants sets the wildflower patches, the flowerbeds round the glass domes,
// the reeds along the streams and the lily pads on their ponds.
func (b *gardener) plants(x0, z0, x1, z1 int) {
	seed := b.l.Seed + 191
	flower := []world.BlockID{world.FlowerGold, world.FlowerPink, world.FlowerBlue}
	var glass []meadow.Round
	for _, s := range b.p.Sites {
		if s.Role == meadow.Conservatory {
			glass = append(glass, meadow.Round{X: s.X, Z: s.Z, Radius: meadow.DomeRadius})
		}
	}
	glass = append(glass, b.p.Domes...)
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !b.mine(x, z) {
				continue
			}
			fx, fz := float64(x)+0.5, float64(z)+0.5
			c, roll := b.p.At(fx, fz), hash(x, z, seed)
			if c.Blend < 0.7 {
				continue
			}
			if c.Is == meadow.Water {
				if !c.Pool && b.p.StreamDist(fx, fz) < -1.6 && roll < 0.05 && b.w.At(x, c.Ground+1, z) == world.Air {
					b.w.Set(x, c.Ground+1, z, world.LilyPad)
				}
				continue
			}
			if c.Is != meadow.Dry || b.w.At(x, c.Ground-1, z) != world.Clover {
				continue
			}
			stream := b.p.StreamDist(fx, fz)
			bed := math.Inf(1)
			for _, r := range glass {
				bed = min(bed, math.Hypot(fx-r.X, fz-r.Z)-r.Radius)
			}
			patch := valueNoise(fx/11, fz/11, seed+1)
			kind := flower[int(3*valueNoise(fx/14, fz/14, seed+2)+0.6*hash(x, z, seed+3))%3]
			switch {
			case stream < 1.7:
				if roll < 0.42 && valueNoise(fx/6, fz/6, seed+4) > 0.45 {
					b.put(x, c.Ground, z, world.Reeds)
				}
			case bed > -4 && bed < 3.5:
				if roll < 0.62 {
					b.put(x, c.Ground, z, kind)
				}
			case patch > 0.56:
				if roll < 0.40 {
					b.put(x, c.Ground, z, kind)
				} else if roll < 0.56 {
					b.put(x, c.Ground, z, world.MeadowGrass)
				}
			case roll < 0.03:
				b.put(x, c.Ground, z, world.MeadowGrass)
			}
		}
	}
}
