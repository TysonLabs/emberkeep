package worldgen

import (
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Goblin Crags (#575, docs/crags.md) are the land of the zone
// "goblin_crags". Package crags lays them out; here they become blocks.
// A world keeps the hexagons its crags were made on (WithCrags, CragsHexes),
// or none: in a land with no crags nothing in this file makes any land.

// cragsHexes is the crags' hexagons, held so that a Land can still be
// compared. Their order says which is which (package crags).
type cragsHexes struct {
	at [crags.MaxHexes]hexgrid.Hex
	n  int
}

// WithCrags gives the land with its crags on the listed hexagons, at most
// crags.MaxHexes, in place of any it has: the foothills, the camp and the
// quarry, in that order. CheckCrags says whether they are right for them.
func (l Land) WithCrags(hexes ...hexgrid.Hex) Land {
	l.crags = cragsHexes{}
	l.crags.n = copy(l.crags.at[:], hexes)
	return l
}

// CragsHexes gives the hexagons the land's crags were made on, in their
// order, for WithCrags: nil in a land with no crags.
func (l Land) CragsHexes() []hexgrid.Hex {
	return append([]hexgrid.Hex(nil), l.crags.at[:l.crags.n]...)
}

// CheckCrags says what is wrong with hexagons for the crags of a land for a
// number of players whose other zones are on the hexagons taken, as
// checkZone does.
func CheckCrags(players int, taken, hexes []hexgrid.Hex) error {
	return checkZone("crags", crags.MaxHexes, players, taken, hexes)
}

var previewCrags []hexgrid.Hex

// PreviewCrags has every Land made after it by Fresh hold the crags on the
// listed hexagons. Only a picture or a measurement of them calls it
// (-crags), before any world is made: such a world is never saved.
func PreviewCrags(hexes []hexgrid.Hex) { previewCrags = hexes }

// zoneCrags is where the zones built into the game have the crags.
func zoneCrags() []hexgrid.Hex { return zoneAt(crags.ZoneID, previewCrags) }

// inCrags reports whether a hexagon is the crags'. The Heart, a player's
// hexagon, the bog's and the meadow's are never.
func (l Land) inCrags(h hexgrid.Hex) bool {
	return l.crags.n > 0 && slices.Contains(l.crags.at[:l.crags.n], h) && !l.placed(h) && !l.inBog(h) && !l.inMeadow(h)
}

// cragsLand lists the crags' hexagons.
func (l Land) cragsLand() (out []hexgrid.Hex) {
	for _, h := range l.crags.at[:l.crags.n] {
		if l.inCrags(h) {
			out = append(out, h)
		}
	}
	return out
}

type cragsKey struct {
	seed   uint32
	at     cragsHexes
	meadow meadowHexes // a path comes in from it
	bog    bogHexes    // and none from it
}

var cragsPlans sync.Map // cragsKey to *crags.Plan

// Crags gives the layout of the crags, with their encounter sites, or nil in
// a world without them. It is shared: do not change it. It does not depend
// on how many players there are.
func (l Land) Crags() *crags.Plan {
	if len(l.cragsLand()) == 0 {
		return nil
	}
	k := cragsKey{l.Seed, l.crags, l.meadow, l.bog}
	if p, ok := cragsPlans.Load(k); ok {
		return p.(*crags.Plan)
	}
	hexes := slices.Clone(l.crags.at[:l.crags.n])
	// A path comes in from the meadow, the zone before this one, and none
	// from the bog, which is for higher levels.
	open := func(h hexgrid.Hex) bool {
		return !slices.Contains(l.bog.at[:l.bog.n], h) && (l.Layout.InHeart(h) || slices.Contains(l.meadow.at[:l.meadow.n], h) || h.Ring() <= plotRings && l.Layout.Index(h) <= MaxPlayers)
	}
	p, _ := cragsPlans.LoadOrStore(k, crags.New(l.Seed, l.Grid(), hexes, open, func(x, z float64) float64 {
		return natural(l.Seed, x, z) // as beside the bog
	}, WaterLevel+beachHeight+1))
	return p.(*crags.Plan)
}

// cragsColumn is a column of the crags as the rest of the generator reads it.
func (l Land) cragsColumn(fx, fz float64) column {
	c := l.Crags().At(fx, fz)
	return column{height: c.Ground, top: l.cragsTop(c, fx, fz)}
}

// cragsPart says which of the zone's hexagons a column takes its rock from:
// where two meet, the one gives way to the other in rough patches.
func (l Land) cragsPart(fx, fz float64) int {
	roll := 0.75*valueNoise(fx/5, fz/5, l.Seed+211) + 0.25*hash(int(fx), int(fz), l.Seed+212)
	roll = min(max((roll-0.2)/0.6, 0), 0.999)
	a := l.Crags().Area(fx, fz)
	for i, share := range a {
		if roll -= share; roll < 0 {
			return i
		}
	}
	return len(a) - 1
}

// cragsRock is the rock of a cliff: beds of terracotta with slate between
// them, which run through the whole of the crags, and dark slate with seams
// of crystal in the quarry.
func (l Land) cragsRock(part, x, y, z int) world.BlockID {
	fx, fz := float64(x), float64(z)
	bed := y + int(5*valueNoise(fx/24, fz/24, l.Seed+213))
	if part == crags.Quarry {
		if valueNoise((fx+0.6*fz)/4.5, float64(y)/2.2+fz/9, l.Seed+214) > 0.80 {
			return world.CrystalVein
		}
		if (bed/3)%3 == 1 {
			return world.QuarrySlateDark
		}
		return world.QuarrySlate
	}
	return [13]world.BlockID{
		world.Terracotta, world.Terracotta, world.TerracottaPale, world.Terracotta, world.TerracottaDark, world.TerracottaDark, world.Terracotta,
		world.QuarrySlate, world.QuarrySlate, world.TerracottaDark, world.Terracotta, world.TerracottaPale, world.TerracottaPale,
	}[(bed%13+13)%13]
}

// cragsTop is what shows on top of a column of the crags. At the border the
// land's own surface gives way to the crags' block by block.
func (l Land) cragsTop(c crags.Column, fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	if c.Blend < 0.6 && !c.Path && hash(x, z, l.Seed+215) > c.Blend/0.6 {
		return surface(l.Seed, x, z, c.Ground)
	}
	part := l.cragsPart(fx, fz)
	for _, s := range l.Crags().Sites {
		if s.Role != crags.Arena {
			continue
		}
		// The arena's floor is swept slate, with a seam of crystal round it.
		if d := math.Hypot(fx-s.X, fz-s.Z); d < s.Radius {
			if d > s.Radius-1.9 && d < s.Radius-0.6 {
				return world.CrystalVein
			}
			if d < 3.2 || d > 9 && d < 10.2 {
				return world.QuarrySlateDark
			}
			return world.QuarrySlate
		}
	}
	patch := valueNoise(fx/8, fz/8, l.Seed+216) + 0.25*(hash(x, z, l.Seed+217)-0.5)
	switch {
	case c.Path && part == crags.Quarry:
		return world.CragEarth
	case c.Path:
		return world.CragScree
	case part == crags.Quarry && patch > 0.62:
		return world.CragScree
	case part == crags.Quarry:
		return world.QuarrySlate
	case c.Cliff > 0 && patch > 0.5:
		return l.cragsRock(part, x, c.Ground-1, z)
	}
	return world.CragEarth
}

// replaceCrags makes the crags' hexagons that want lists of the ordinary
// land that fill laid there, as replaceBog does.
func (l Land) replaceCrags(w *world.World, want map[hexgrid.Hex]bool) {
	g := l.Grid()
	for _, h := range l.cragsLand() {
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
				l.fillCrags(w, x, z)
			}
		}
		const n = world.ChunkSize
		w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	}
	l.growCrags(w, want)
}

// fillCrags lays the ground of one column.
func (l Land) fillCrags(w *world.World, x, z int) {
	const deep = 8 // the cliffs' rock goes on so far under the lowest ground
	fx, fz := float64(x)+0.5, float64(z)+0.5
	p := l.Crags()
	c := p.At(fx, fz)
	top, part := l.cragsTop(c, fx, fz), l.cragsPart(fx, fz)
	for y := Lift; y < max(c.Ground, WaterLevel); y++ {
		b := world.BlockID(world.Water) // a pond of the land beside it, at the border
		switch {
		case y == c.Ground-1:
			b = top
		case y < c.Ground && (top == world.Grass || top == world.Sand):
			b = blockAt(top, c.Ground, y)
		case y < c.Ground && y >= p.Base-deep:
			b = l.cragsRock(part, x, y, z)
		case y < c.Ground:
			b = world.Stone
		}
		w.Set(x, y, z, b)
	}
}

// goblin stands the crags' things in a world. It writes only in the crags'
// own hexagons and only into air, and it keeps the paths and the encounters'
// ground clear.
type goblin struct {
	l    Land
	g    hexgrid.Grid
	p    *crags.Plan
	w    *world.World
	want map[hexgrid.Hex]bool
}

func (b *goblin) mine(x, z int) bool {
	h := b.g.At(float64(x)+0.5, float64(z)+0.5)
	return b.want[h] && b.l.inCrags(h)
}

// middle is how much of a landmark's own ground, round its middle, its thing
// takes: the paths that meet there go round it.
func middle(m crags.Mark) float64 {
	if m.Role == crags.Camp {
		return 3.4
	}
	return m.Radius - 3.2
}

// clear says whether a cell must stay air: over an encounter's ground, and
// over a path but for the middle of a landmark.
func (b *goblin) clear(x, y, z int) bool {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	for _, s := range b.p.Sites {
		if math.Hypot(fx-s.X, fz-s.Z) <= s.Radius+0.5 {
			return true
		}
	}
	for _, m := range b.p.Marks {
		if math.Hypot(fx-m.X, fz-m.Z) <= middle(m) {
			return false
		}
	}
	d, _, _ := b.p.WalkDist(fx, fz)
	return d < crags.WalkHalf+0.8 && y < b.l.Ground(x, z)+walkRoom
}

func (b *goblin) put(x, y, z int, id world.BlockID) {
	if b.mine(x, z) && b.w.At(x, y, z) == world.Air && !b.clear(x, y, z) {
		b.w.Set(x, y, z, id)
	}
}

func (b *goblin) roll(x, z int, salt uint32) float64 { return hash(x, z, b.l.Seed+salt) }

// ground is the height of the ground under a thing.
func (b *goblin) ground(x, z float64) int {
	return b.l.Ground(int(math.Floor(x)), int(math.Floor(z)))
}

// growCrags stands the landmarks, the props and the scrub.
func (l Land) growCrags(w *world.World, want map[hexgrid.Hex]bool) {
	p := l.Crags()
	if p == nil || !slices.ContainsFunc(l.cragsLand(), func(h hexgrid.Hex) bool { return want[h] }) {
		return
	}
	b := &goblin{l: l, g: l.Grid(), p: p, w: w, want: want}
	for _, m := range p.Marks {
		switch m.Role {
		case crags.Heap:
			b.heap(m.X, m.Z, middle(m), 1.25)
			b.hoist(m)
		case crags.Spire:
			b.crystal(m.X, m.Z, middle(m), 17)
		case crags.Camp:
			b.palisade(m)
		}
	}
	for _, q := range p.Props {
		switch q.Role {
		case crags.Tent:
			b.tent(q)
		case crags.Tower:
			b.tower(q)
		case crags.Fire:
			b.fire(q)
		case crags.Scrap:
			b.heap(q.X, q.Z, q.Radius, 0.85)
		case crags.Crystal:
			b.crystal(q.X, q.Z, q.Radius, 2.6*q.Radius)
		case crags.Barricade:
			b.barricade(q)
		}
	}
	x0, z0, x1, z1 := bounds(b.g, p.Hexes)
	b.scrub(x0, z0, x1, z1)
}

// around calls do for every column within r of a point.
func around(cx, cz, r float64, do func(x, z int, d float64)) {
	n := int(r) + 2
	for x := int(math.Floor(cx)) - n; x <= int(math.Floor(cx))+n; x++ {
		for z := int(math.Floor(cz)) - n; z <= int(math.Floor(cz))+n; z++ {
			if d := math.Hypot(float64(x)+0.5-cx, float64(z)+0.5-cz); d <= r {
				do(x, z, d)
			}
		}
	}
}

// heap is a heap of scrap: old iron, plates, crates and barrels.
func (b *goblin) heap(cx, cz, r, steep float64) {
	base := b.ground(cx, cz)
	around(cx, cz, r, func(x, z int, d float64) {
		lump := 0.6 + 0.8*valueNoise(float64(x)/2.2, float64(z)/2.2, b.l.Seed+221)
		tall := int(math.Ceil((r - d) * steep * lump))
		for y := b.l.Ground(x, z); y < base+tall; y++ {
			id := world.BlockID(world.ScrapMetal)
			switch roll := hash(x/2+y*31, z/2, b.l.Seed+222); {
			case roll > 0.90:
				id = world.Crate
			case roll > 0.84:
				id = world.Barrel
			case roll > 0.52:
				id = world.ScrapPlate
			}
			b.put(x, y, z, id)
		}
		if tall > 1 && b.roll(x, z, 223) > 0.90 { // something sticks out
			for y := range 1 + int(3*b.roll(z, x, 224)) {
				b.put(x, base+tall+y, z, world.Iron)
			}
		}
	})
}

// hoist is the goblins' crane on the great heap: a mast, an arm and a wheel
// of plates that hangs from it.
func (b *goblin) hoist(m crags.Mark) {
	x, z, base := int(math.Floor(m.X)), int(math.Floor(m.Z)), b.ground(m.X, m.Z)
	const mast, arm = 17, 5
	for y := range mast {
		b.put(x, base+y, z, world.Log)
	}
	for f := -2; f <= arm; f++ {
		b.put(x+f, base+mast, z, world.Timber)
	}
	b.put(x+1, base+mast-1, z, world.Timber)
	b.put(x+arm, base+mast-1, z, world.Iron)
	for dy := -2; dy <= 2; dy++ {
		for dz := -2; dz <= 2; dz++ {
			if d := dy*dy + dz*dz; d <= 6 && d != 0 {
				b.put(x+arm, base+mast-4+dy, z+dz, world.ScrapPlate)
			}
		}
	}
	b.put(x-2, base+mast-1, z, world.Lantern)
}

// crystal is a cluster of crystals that leans out from its middle, on a foot
// of dark slate, with shards round it.
func (b *goblin) crystal(cx, cz, r, tall float64) {
	base := b.ground(cx, cz)
	around(cx, cz, r, func(x, z int, d float64) {
		if y := b.l.Ground(x, z); d < r*0.55 {
			b.put(x, y, z, world.QuarrySlateDark)
		} else if b.roll(x, z, 225) < 0.35 {
			b.put(x, y, z, world.CrystalShards)
		}
	})
	n := 4 + int(r/1.3)
	for k := range n {
		own := hash(int(cx)+k, int(cz), b.l.Seed+226)
		a := 2*math.Pi*(float64(k)+0.5*own)/float64(n) + own
		high, lean, wide := tall*(0.42+0.35*own), 0.34, 0.75+r*0.12
		if k == 0 {
			high, lean, wide = tall, 0.08, 0.9+r*0.17
		}
		for y := -2.0; y < high; y++ {
			out := lean * max(y, 0)
			if k > 0 {
				out += r * 0.30
			}
			// A point at the top: it narrows over its last third.
			w := wide * min(1, (high-y)/(high*0.34)+0.15)
			ax, az := cx+out*math.Cos(a), cz+out*math.Sin(a)
			if math.Hypot(ax-cx, az-cz)+w > r+0.6 {
				break // it keeps to its own ground
			}
			around(ax, az, max(w, 0.72), func(x, z int, _ float64) { b.put(x, base+int(y), z, world.CyanCrystal) })
		}
	}
}

// palisade rings the camp with sharpened logs, open where a path comes in,
// with a lantern on each side of every gate.
func (b *goblin) palisade(m crags.Mark) {
	around(m.X, m.Z, crags.PalisadeRadius+1, func(x, z int, d float64) {
		if d < crags.PalisadeRadius {
			return
		}
		walk, _, _ := b.p.WalkDist(float64(x)+0.5, float64(z)+0.5)
		if walk < crags.WalkHalf+2 {
			return
		}
		y, tall := b.l.Ground(x, z), 5+(x+z)&1
		post := walk < crags.WalkHalf+3
		if post {
			tall = 8
		}
		for k := range tall {
			b.put(x, y+k, z, world.Log)
		}
		if post {
			b.put(x, y+tall, z, world.Lantern)
		} else {
			b.put(x, y+tall, z, world.StakeTip)
		}
	})
	// A walk inside the logs, for the lookouts.
	around(m.X, m.Z, crags.PalisadeRadius, func(x, z int, d float64) {
		walk, _, _ := b.p.WalkDist(float64(x)+0.5, float64(z)+0.5)
		if d < crags.PalisadeRadius-1.4 || walk < crags.WalkHalf+3 {
			return
		}
		b.put(x, b.l.Ground(x, z)+3, z, world.Planks)
	})
}

// at turns a place of a prop, f in front of its middle and side beside it,
// into a column.
func at(q crags.Prop, f, side int) (x, z int) {
	cx, cz := int(math.Floor(q.X)), int(math.Floor(q.Z))
	return cx + f*q.DX - side*q.DZ, cz + f*q.DZ + side*q.DX
}

// tent is a ridge tent of sewn hides on two poles, open in front.
func (b *goblin) tent(q crags.Prop) {
	base := b.ground(q.X, q.Z)
	hide := func(f int) world.BlockID {
		if (f+9)/2%2 == 0 {
			return world.TentHideDark
		}
		return world.TentHide
	}
	for f := -3; f <= 3; f++ {
		for side := -3; side <= 3; side++ {
			x, z := at(q, f, side)
			roof := 2 * (3 - max(side, -side))
			for y := b.l.Ground(x, z); y <= base+roof+1; y++ {
				if y >= base+roof || f == -2 || y < base {
					b.put(x, y, z, hide(f))
				}
			}
		}
	}
	for _, f := range []int{-3, 3} { // the ridge pole sticks out
		x, z := at(q, f, 0)
		b.put(x, base+8, z, world.Timber)
		b.put(x, base+9, z, world.StakeTip)
	}
}

// tower is a lookout's: four legs, a floor with a rail and a roof of hide.
func (b *goblin) tower(q crags.Prop) {
	base := b.ground(q.X, q.Z)
	const floor, eaves = 9, 13
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			x, z := int(math.Floor(q.X))+dx, int(math.Floor(q.Z))+dz
			ax, az := max(dx, -dx), max(dz, -dz)
			corner, rim := ax == 2 && az == 2, max(ax, az) == 2
			for y := b.l.Ground(x, z); y < base+eaves; y++ {
				k := y - base
				switch {
				case corner:
					b.put(x, y, z, world.Log)
				case k == floor:
					b.put(x, y, z, world.Planks)
				case rim && (k == floor+1 || k == 4):
					b.put(x, y, z, world.Timber)
				}
			}
			for k := range 3 { // the roof steps in
				if max(ax, az) == 2-k {
					b.put(x, base+eaves+k, z, world.TentHide)
				}
			}
		}
	}
	x, z := int(math.Floor(q.X)), int(math.Floor(q.Z))
	b.put(x, base+eaves+3, z, world.StakeTip)
	b.put(x, base+floor-1, z, world.Lantern)
	// A board of scrap on the side that looks at the camp.
	for side := -1; side <= 1; side++ {
		fx, fz := at(q, 3, side)
		b.put(fx, base+floor+1, fz, world.ScrapPlate)
		b.put(fx, base+floor, fz, world.ScrapPlate)
	}
}

// fire is a campfire: a ring of stones round embers.
func (b *goblin) fire(q crags.Prop) {
	base := b.ground(q.X, q.Z)
	around(q.X, q.Z, q.Radius, func(x, z int, d float64) {
		if d > q.Radius-1 {
			b.put(x, base, z, world.QuarrySlate)
			return
		}
		b.put(x, base, z, world.GoblinEmbers)
		if q.Radius > 2 && d < 1.2 {
			b.put(x, base+1, z, world.GoblinEmbers)
		}
	})
}

// barricade is a rough wall of stakes and scrap across the ground beside a
// path.
func (b *goblin) barricade(q crags.Prop) {
	for side := -2; side <= 2; side++ {
		x, z := at(q, 0, side)
		y := b.l.Ground(x, z)
		if (side+2)%2 == 0 {
			for k := range 4 {
				b.put(x, y+k, z, world.Log)
			}
			b.put(x, y+4, z, world.StakeTip)
			if fx, fz := at(q, 1, side); b.l.Ground(fx, fz) <= y+1 {
				b.put(fx, b.l.Ground(fx, fz), fz, world.StakeTip)
			}
			continue
		}
		for k := range 3 {
			id := world.BlockID(world.ScrapPlate)
			if b.roll(x+k, z, 227) < 0.4 {
				id = world.Planks
			}
			b.put(x, y+k, z, id)
		}
	}
}

// scrub sets dry scrub on the earth, on the ground and the ledges alike, and
// a loose shard here and there in the quarry.
func (b *goblin) scrub(x0, z0, x1, z1 int) {
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !b.mine(x, z) {
				continue
			}
			roll := b.roll(x, z, 228)
			if roll > 0.09 {
				continue
			}
			fx, fz := float64(x)+0.5, float64(z)+0.5
			c := b.p.At(fx, fz)
			if c.Path || c.Blend < 0.5 {
				continue
			}
			switch top := b.w.At(x, c.Ground-1, z); {
			case top == world.CragEarth && valueNoise(fx/9, fz/9, b.l.Seed+229) > 0.42:
				b.put(x, c.Ground, z, world.CragScrub)
			case top == world.QuarrySlate && roll < 0.012:
				b.put(x, c.Ground, z, world.CrystalShards)
			}
		}
	}
}
