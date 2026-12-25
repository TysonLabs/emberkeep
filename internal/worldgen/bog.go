package worldgen

import (
	"fmt"
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The Bubbling Bog (#567, docs/bog.md) is the land of the zone
// "bubbling_bog". Package bog lays it out; here it becomes blocks. A world
// keeps the hexagons its bog was made on (WithBog, BogHexes), or none: in a
// land with no bog nothing in this file makes any land.

// bogHexes is the bog's hexagons, held so that a Land can still be compared.
type bogHexes struct {
	at [bog.MaxHexes]hexgrid.Hex
	n  int
}

// WithBog gives the land with its bog on the listed hexagons, at most
// bog.MaxHexes, in place of any it has. CheckBog says whether they are right
// for one.
func (l Land) WithBog(hexes ...hexgrid.Hex) Land {
	l.bog = bogHexes{}
	l.bog.n = copy(l.bog.at[:], hexes)
	return l
}

// BogHexes gives the hexagons the land's bog was made on, for WithBog: nil
// in a land with no bog.
func (l Land) BogHexes() []hexgrid.Hex {
	return append([]hexgrid.Hex(nil), l.bog.at[:l.bog.n]...)
}

// CheckBog says what is wrong with hexagons for the bog of a land, as checkZone does.
func CheckBog(l Land, hexes []hexgrid.Hex) error {
	return l.checkZone("bog", bog.MaxHexes, nil, hexes)
}

// checkZone says what is wrong with hexagons for a zone's land in a land for
// a number of players: there are too many, one is there twice, is the
// Heart's, a player's or another zone's (taken), or is where no land can be,
// or they are not one group along shared sides. No hexagons are right: a
// land without that zone.
func (l Land) checkZone(zone string, most int, taken, hexes []hexgrid.Hex) error {
	if len(hexes) > most {
		return fmt.Errorf("the %s has %d hexagons, more than %d", zone, len(hexes), most)
	}
	now, full := l, l.full()
	for i, h := range hexes {
		// With at most three hexagons, any group in parts leaves at least
		// one hexagon without a neighbour.
		beside := func(o hexgrid.Hex) bool { n := h.Neighbours(); return slices.Contains(n[:], o) }
		switch {
		case slices.Contains(hexes[:i], h):
			return fmt.Errorf("the %s has hexagon %v twice", zone, h)
		case now.placed(h):
			return fmt.Errorf("the %s's hexagon %v belongs to the Heart or a player", zone, h)
		case slices.Contains(taken, h):
			return fmt.Errorf("the %s's hexagon %v is another zone's", zone, h)
		case full.Kind(h) == Beyond:
			return fmt.Errorf("the %s's hexagon %v is where no land is", zone, h)
		case len(hexes) > 1 && !slices.ContainsFunc(hexes, beside):
			return fmt.Errorf("the %s's hexagons must share sides in one connected group", zone)
		}
	}
	return nil
}

// Zones gives the zones whose land this land has, and where, for WithZones:
// nil without any. A saved world and a server's Welcome have it.
func (l Land) Zones() (all []zonefile.Placing) {
	for _, z := range []struct {
		id    string
		hexes []hexgrid.Hex
	}{
		{bog.ZoneID, l.BogHexes()}, {meadow.ZoneID, l.MeadowHexes()},
		{crags.ZoneID, l.CragsHexes()}, {amberwood.ZoneID, l.AmberwoodHexes()},
		{mountain.ZoneID, l.MountainHexes()},
	} {
		if len(z.hexes) == 0 {
			continue
		}
		p := zonefile.Placing{ID: z.id}
		for _, h := range z.hexes {
			p.Hexes = append(p.Hexes, [2]int{h.Q, h.R})
		}
		all = append(all, p)
	}
	return all
}

// WithZones gives the land with those zones' land and no other. It says no to
// what it cannot make: a zone that has no land in this game, one that is
// there twice, or hexagons that are not right for it (CheckBog,
// CheckMeadow, CheckCrags, CheckAmberwood, CheckMountain).
func (l Land) WithZones(all []zonefile.Placing) (Land, error) {
	at := map[string][]hexgrid.Hex{}
	for _, p := range all {
		switch {
		case p.ID != bog.ZoneID && p.ID != meadow.ZoneID && p.ID != crags.ZoneID && p.ID != amberwood.ZoneID && p.ID != mountain.ZoneID:
			return l, fmt.Errorf("this game has no land for a zone %q", p.ID)
		case len(p.Hexes) == 0 || at[p.ID] != nil:
			return l, fmt.Errorf("the zone %q has no hexagons, or is there twice", p.ID)
		}
		for _, h := range p.Hexes {
			at[p.ID] = append(at[p.ID], hexgrid.Hex{Q: h[0], R: h[1]})
		}
	}
	bogs, meadows, crag, amber := at[bog.ZoneID], at[meadow.ZoneID], at[crags.ZoneID], at[amberwood.ZoneID]
	if err := CheckBog(l, bogs); err != nil {
		return l, err
	}
	if err := CheckMeadow(l, bogs, meadows); err != nil {
		return l, err
	}
	if err := CheckCrags(l, slices.Concat(bogs, meadows), crag); err != nil {
		return l, err
	}
	if err := CheckAmberwood(l, slices.Concat(bogs, meadows, crag), amber); err != nil {
		return l, err
	}
	top := at[mountain.ZoneID]
	if err := CheckMountain(l, slices.Concat(bogs, meadows, crag, amber), top); err != nil {
		return l, err
	}
	return l.WithBog(bogs...).WithMeadow(meadows...).WithCrags(crag...).WithAmberwood(amber...).WithMountain(top...), nil
}

var previewBog []hexgrid.Hex

// PreviewBog has every Land made after it by Fresh hold a bog on the listed
// hexagons. Only a picture or a measurement of the bog calls it (-bog),
// before any world is made: such a world is never saved.
func PreviewBog(hexes []hexgrid.Hex) { previewBog = hexes }

// zoneBog is where the zones built into the game have the bog.
func zoneBog() []hexgrid.Hex { return zoneAt(bog.ZoneID, previewBog) }

// zoneAt is where a preview has a zone, or else the zones built into the game.
func zoneAt(id string, preview []hexgrid.Hex) []hexgrid.Hex {
	if preview != nil {
		return preview
	}
	for _, z := range zones.Built().All() {
		if z.ID == id {
			return z.Hexes
		}
	}
	return nil
}

// inBog reports whether a hexagon is the bog's. The Heart and a player's
// hexagon are never.
func (l Land) inBog(h hexgrid.Hex) bool {
	return l.bog.n > 0 && slices.Contains(l.bog.at[:l.bog.n], h) && !l.placed(h)
}

// bogLand lists the bog's hexagons.
func (l Land) bogLand() (out []hexgrid.Hex) {
	for _, h := range l.bog.at[:l.bog.n] {
		if l.inBog(h) {
			out = append(out, h)
		}
	}
	return out
}

type bogKey struct {
	zoneKey
	at bogHexes
}

var bogPlans sync.Map // bogKey to *bog.Plan

// Bog gives the layout of the bog, with its encounter sites, or nil in a
// world without one. It is shared: do not change it. It does not depend on
// how many players there are.
func (l Land) Bog() *bog.Plan {
	if len(l.bogLand()) == 0 {
		return nil
	}
	k := bogKey{l.zoneKey(), l.bog}
	if p, ok := bogPlans.Load(k); ok {
		return p.(*bog.Plan)
	}
	hexes := slices.Clone(l.bog.at[:l.bog.n])
	// Design has locked the bog as it lies in the Old layout (#567): the ways in
	// that it has there give its sites and its height in every layout. The Home
	// layout has more open land beside it, whose ways in come after them.
	old := New(l.Seed, 1)
	var more func(hexgrid.Hex) bool
	if l.Layout == hexgrid.Home {
		more = func(h hexgrid.Hex) bool { return l.common(h) && !old.common(h) }
	}
	g := l.Grid()
	p, _ := bogPlans.LoadOrStore(k, bog.New(l.Seed, g, hexes, old.common, more, func(x, z float64) float64 {
		// The Heart's Rise fades out before its border, so the land beside
		// the bog is at its natural height wherever they meet.
		return natural(l.Seed, x, z)
	}, WaterLevel, WaterLevel+beachHeight))
	return p.(*bog.Plan)
}

// bogColumn is a column of the bog as the rest of the generator reads it.
func (l Land) bogColumn(fx, fz float64) column {
	c := l.Bog().At(fx, fz)
	switch {
	case c.Deck > 0:
		return column{height: c.Deck, top: world.BogPlanks, bridge: true}
	case c.Is == bog.Pool:
		return column{height: c.Ground, top: world.BogPool}
	}
	return column{height: c.Ground, top: l.bogTop(c, fx, fz)}
}

// bogTop is the surface block of a column of the bog. At the border the
// land's own surface gives way to the peat block by block.
func (l Land) bogTop(c bog.Column, fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	switch {
	case c.Blend < 0.6 && hash(x, z, l.Seed+71) > c.Blend/0.6:
		return surface(l.Seed, x, z, c.Ground)
	case c.Is == bog.Outcrop:
		return world.SwampSlate
	case l.arenaRing(fx, fz) && hash(x, z, l.Seed+75) < 0.82:
		return world.SwampSlate
	case c.Isle < 1.6 && c.Blend >= 1 && hash(x, z, l.Seed+72) < 0.94:
		return world.Peat // the mud between the pools is bare
	case valueNoise(fx/7, fz/7, l.Seed+73)+0.16*hash(x, z, l.Seed+74) > 0.60:
		return world.PeatMoss
	}
	return world.Peat
}

// arenaRing says whether a column is on one of the rings of old paving in
// the arena, which show its middle and its edge in the dark.
func (l Land) arenaRing(fx, fz float64) bool {
	for _, s := range l.Bog().Sites {
		if s.Role == bog.Arena {
			d := math.Hypot(fx-s.X, fz-s.Z)
			return d < 2 || d > 6.5 && d < 8.2 || d > s.Radius-3 && d < s.Radius-1.4
		}
	}
	return false
}

// replaceBog makes the bog's hexagons that want lists of the ordinary land
// that fill laid there. It comes after the trees, so that a neighbour keeps
// the leaves that hang over it.
func (l Land) replaceBog(w *world.World, want map[hexgrid.Hex]bool) {
	g := l.Grid()
	for _, h := range l.bogLand() {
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
				l.fillBog(w, x, z)
			}
		}
		const n = world.ChunkSize
		w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	}
	l.growBog(w, want)
}

// fillBog lays the ground, the pool and the boardwalk of one column.
func (l Land) fillBog(w *world.World, x, z int) {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	c := l.Bog().At(fx, fz)
	top := l.bogTop(c, fx, fz)
	for y := Lift; y < max(c.Ground, WaterLevel); y++ {
		b := world.Stone
		switch {
		case y >= c.Ground:
			b = world.Water // a pond of the land beside it, at the border
		case y == c.Ground-1:
			b = top
		case top == world.SwampSlate && y >= c.Ground-8:
			b = world.SwampSlate
		case y >= c.Ground-1-soilDepth:
			b = world.Peat
			if top != world.Peat && top != world.PeatMoss {
				b = blockAt(top, c.Ground, y)
			}
		}
		w.Set(x, y, z, b)
	}
	if c.Is == bog.Pool {
		w.Set(x, c.Ground, z, world.BogPool)
	}
	if c.Deck > 0 {
		w.Set(x, c.Deck-1, z, world.BogPlanks)
		// Piles hold it up, two at a time.
		if side := math.Abs(c.Side); side > bog.WalkHalf-1 && math.Mod(c.Along, 7) < 1 {
			for y := c.Ground; y < c.Deck-1; y++ {
				w.Set(x, y, z, world.CypressLog)
			}
		}
	}
}

// grower stands the bog's things in a world. It writes only in the bog's
// own hexagons, only into air, and never in the way of the boardwalks or an
// encounter.
type grower struct {
	l    Land
	g    hexgrid.Grid
	p    *bog.Plan
	w    *world.World
	want map[hexgrid.Hex]bool
}

// walkRoom is how much air is kept free over a boardwalk and an encounter's
// ground: more than a keeper's height and a jump.
const walkRoom = 7

func (b *grower) mine(x, z int) bool {
	h := b.g.At(float64(x)+0.5, float64(z)+0.5)
	return b.want[h] && b.l.inBog(h)
}

func onSite(p *bog.Plan, x, z int) bool {
	for _, s := range p.Sites {
		if math.Hypot(float64(x)+0.5-s.X, float64(z)+0.5-s.Z) <= s.Radius {
			return true
		}
	}
	return false
}

func (b *grower) put(x, y, z int, id world.BlockID) {
	if !b.mine(x, z) || w0(b.w.At(x, y, z)) {
		return
	}
	fx, fz := float64(x)+0.5, float64(z)+0.5
	if onSite(b.p, x, z) {
		return
	}
	if d, _, _, _ := b.p.WalkDist(fx, fz); d < bog.WalkHalf+0.8 && y < b.l.Ground(x, z)+walkRoom {
		return
	}
	b.w.Set(x, y, z, id)
}

// w0 says whether a cell is taken: all but air, and a pool, which a root
// may stand in.
func w0(b world.BlockID) bool {
	return b != world.Air && b != world.BogPool && b != world.HangingVine && b != world.LilyPad
}

// growBog stands the trees, ruins, lanterns, mushrooms and lily pads.
func (l Land) growBog(w *world.World, want map[hexgrid.Hex]bool) {
	p := l.Bog()
	var hexes []hexgrid.Hex
	for _, h := range l.bogLand() {
		if want[h] {
			hexes = append(hexes, h)
		}
	}
	if p == nil || len(hexes) == 0 {
		return
	}
	b := &grower{l: l, g: l.Grid(), p: p, w: w, want: want}
	b.lanterns()
	for _, s := range p.Sites {
		if s.Role == bog.Arena {
			b.ruin(s, 11)
		}
	}
	for _, s := range p.Ruin {
		b.ruin(s, 7)
	}
	const cell = 9
	x0, z0, x1, z1 := bounds(b.g, p.Hexes)
	each := func(f func(x, z int, c bog.Column, roll float64)) {
		for gx := x0 / cell; gx <= x1/cell; gx++ {
			for gz := z0 / cell; gz <= z1/cell; gz++ {
				x := gx*cell + int(hash(gx, gz, l.Seed+81)*cell)
				z := gz*cell + int(hash(gx, gz, l.Seed+82)*cell)
				if b.mine(x, z) {
					f(x, z, p.At(float64(x)+0.5, float64(z)+0.5), hash(gx, gz, l.Seed+83))
				}
			}
		}
	}
	each(func(x, z int, c bog.Column, roll float64) {
		fx, fz := float64(x)+0.5, float64(z)+0.5
		walk, _, _, _ := p.WalkDist(fx, fz)
		site := p.SiteDist(fx, fz)
		switch {
		case c.Deck > 0 || p.Inside(fx, fz) < 10 || c.Is == bog.Outcrop:
		case roll < 0.42 && walk > 5 && site > 3:
			b.cypress(x, c.Ground, z)
		case roll > 0.80 && walk > 4 && site > 2 && c.Blend >= 1:
			b.glowcap(x, c.Ground, z, roll > 0.9)
		}
	})
	b.small(x0, z0, x1, z1)
}

// lamp is a lantern of the boardwalks: its post's column and foot, the
// column the lantern hangs in, and the height of the arm it hangs from.
type lamp struct{ x, z, foot, lx, lz, arm int }

// lampGap is how many blocks of boardwalk lie between two lanterns.
const lampGap = 13

// arenaLamps is how many lanterns stand round the arena.
const arenaLamps = 6

// BogLanterns gives the middle of each lantern of the bog's boardwalks.
func (l Land) BogLanterns() (at [][3]float64) {
	for _, n := range l.bogLamps() {
		at = append(at, [3]float64{float64(n.lx) + 0.5, float64(n.arm) - 0.5, float64(n.lz) + 0.5})
	}
	return at
}

// bogLamps has a post beside the boardwalks every lampGap blocks, on one
// side and then the other, with a lantern hung from an arm over the edge.
func (l Land) bogLamps() (out []lamp) {
	p := l.Bog()
	if p == nil {
		return nil
	}
	g := l.Grid()
	bogs := func(x, z int) bool { return l.inBog(g.At(float64(x)+0.5, float64(z)+0.5)) }
	for i, k := range p.Walks {
		n := 0
		for s := 6.0; s < k.Length-3; s += lampGap {
			n++
			x, z := k.At(s)
			ax, az := k.At(min(s+1, k.Length))
			dx, dz := ax-x, az-z
			d := math.Hypot(dx, dz)
			if d == 0 || p.SiteDist(x, z) < 1 {
				continue
			}
			side := float64(1 - 2*((n+i)%2))
			ox, oz := -dz/d*side, dx/d*side
			px, pz := int(math.Floor(x+ox*3)), int(math.Floor(z+oz*3))
			lx, lz := px, pz // the arm goes the way the walk mostly lies
			if math.Abs(ox) > math.Abs(oz) {
				lx -= int(math.Copysign(1, ox))
			} else {
				lz -= int(math.Copysign(1, oz))
			}
			post, walk := p.At(float64(px)+0.5, float64(pz)+0.5), p.At(x, z)
			if onSite(p, px, pz) || onSite(p, lx, lz) || post.Deck > 0 || walk.Deck == 0 || !bogs(px, pz) || !bogs(lx, lz) {
				continue // another walk passes here, or this one is over an island
			}
			out = append(out, lamp{px, pz, post.Ground, lx, lz, max(walk.Deck, l.Ground(lx, lz)) + walkRoom + 1})
		}
	}
	// The arena is lit all round.
	for _, a := range p.Sites {
		if a.Role != bog.Arena {
			continue
		}
		for k := range arenaLamps {
			t := 2 * math.Pi * (float64(k) + 0.5) / arenaLamps
			dx, dz := math.Cos(t), math.Sin(t)
			px, pz := int(math.Floor(a.X+(a.Radius+3)*dx)), int(math.Floor(a.Z+(a.Radius+3)*dz))
			lx, lz := px, pz
			if math.Abs(dx) > math.Abs(dz) {
				lx -= int(math.Copysign(1, dx))
			} else {
				lz -= int(math.Copysign(1, dz))
			}
			if d, _, _, _ := p.WalkDist(float64(px)+0.5, float64(pz)+0.5); d < bog.WalkHalf+1.5 || !bogs(px, pz) || !bogs(lx, lz) {
				continue
			}
			foot := p.At(float64(px)+0.5, float64(pz)+0.5).Ground
			out = append(out, lamp{px, pz, foot, lx, lz, p.Base + bog.Island + 7})
		}
	}
	return out
}

func (b *grower) lanterns() {
	for _, n := range b.l.bogLamps() {
		if !b.mine(n.x, n.z) || !b.mine(n.lx, n.lz) {
			continue
		}
		for y := n.foot; y <= n.arm; y++ {
			b.w.Set(n.x, y, n.z, world.CypressLog)
		}
		b.w.Set(n.lx, n.arm, n.lz, world.CypressLog)
		b.w.Set(n.lx, n.arm-1, n.lz, world.BogLantern)
	}
}

// ruin stands a ring of broken pillars of mossy stone round a place, some
// joined by the arch they once held. The ring is open where a boardwalk
// comes in, between two tall pillars.
func (b *grower) ruin(s bog.Site, pillars int) {
	seed := b.l.Seed + uint32(int(s.X)*31+int(s.Z))
	r := s.Radius + 1.5
	step := 2 * math.Pi / float64(pillars)
	turn := step * hash(int(s.X), int(s.Z), seed)
	high := func(k int) int { return 3 + int(6*hash(k%pillars, 1, seed)) }
	stone := func(x, y, z int) world.BlockID {
		if hash(x+y*17, z, seed+3) < 0.6 {
			return world.MossStone
		}
		return world.SwampSlate
	}
	for k := range pillars {
		a := turn + step*float64(k)
		x, z := int(math.Floor(s.X+r*math.Cos(a))), int(math.Floor(s.Z+r*math.Sin(a)))
		if d, _, _, _ := b.p.WalkDist(float64(x)+1, float64(z)+1); d < bog.WalkHalf+2.5 {
			continue
		}
		base := b.p.Base + bog.Mud - 1
		h := high(k)
		joined := h >= 5 && high(k+1) >= 5
		if joined || high(k+pillars-1) >= 5 && h >= 5 {
			h = 7
		}
		for y := base; y < base+3+h; y++ {
			for dx := range 2 {
				for dz := range 2 {
					if y > base+h && hash(x+dx, z+dz+y, seed+4) < 0.35 {
						continue // its broken top
					}
					b.put(x+dx, y, z+dz, stone(x+dx, y, z+dz))
				}
			}
		}
		if joined {
			for t := 0.0; t <= 1; t += 0.04 {
				ta := a + step*t
				ax, az := int(math.Floor(s.X+r*math.Cos(ta))), int(math.Floor(s.Z+r*math.Sin(ta)))
				y := base + 8 + int(3*math.Sin(math.Pi*t))
				for dy := range 2 {
					b.put(ax, y+dy, az, stone(ax, y+dy, az))
				}
				if hash(ax, az, seed+5) < 0.45 {
					b.vine(ax, y-1, az, 2+int(3*hash(az, ax, seed+5)))
				}
			}
		}
	}
}

// vine hangs a vine down from y, as long as there is air.
func (b *grower) vine(x, y, z, long int) {
	for i := range long {
		if !b.mine(x, z) || b.w.At(x, y-i, z) != world.Air {
			return
		}
		b.put(x, y-i, z, world.HangingVine)
	}
}

// cypress grows a gnarled bog-cypress: a flared foot on roots that reach
// into the mud, a trunk that wanders as it climbs, a few crooked boughs, and
// flat pads of leaves with vines under them.
func (b *grower) cypress(x, y, z int) {
	seed := b.l.Seed + 90
	r := func(k int) float64 { return hash(x*5+k, z, seed) }
	tall := 13 + int(9*r(1))
	lean, bend := 2*math.Pi*r(2), 1.5+2.5*r(3)
	at := func(h int) (float64, float64) {
		t := float64(h) / float64(tall)
		off := bend * (t*t + 0.35*math.Sin(t*6))
		return float64(x) + 0.5 + off*math.Cos(lean), float64(z) + 0.5 + off*math.Sin(lean)
	}
	for h := -1; h < tall; h++ {
		cx, cz := at(max(h, 0))
		wide := 0.9 + 1.7*math.Exp(-float64(h)/2.2) - 0.3*float64(h)/float64(tall)
		for dx := -3; dx <= 3; dx++ {
			for dz := -3; dz <= 3; dz++ {
				px, pz := math.Floor(cx)+float64(dx)+0.5, math.Floor(cz)+float64(dz)+0.5
				if math.Hypot(px-cx, pz-cz) <= wide {
					b.put(int(px), y+h, int(pz), world.CypressLog)
				}
			}
		}
	}
	for k := range 5 { // roots
		a := 2 * math.Pi * (float64(k) + r(10+k)*0.6) / 5
		for d := 2.0; d < 4.5+1.5*r(20+k); d += 0.5 {
			px, pz := int(math.Floor(float64(x)+0.5+d*math.Cos(a))), int(math.Floor(float64(z)+0.5+d*math.Sin(a)))
			for h := -1; h < int(3.4-d*0.7); h++ {
				b.put(px, y+h, pz, world.CypressLog)
			}
		}
	}
	tx, tz := at(tall)
	b.pad(int(tx), y+tall, int(tz), 4.2+1.3*r(4), 9)
	for k := range 3 + int(2*r(5)) { // boughs
		h := tall*(5+k)/10 + int(2*r(30+k))
		cx, cz := at(h)
		a := lean + 2*math.Pi*(float64(k)*0.38+0.12*r(40+k))
		long := 4 + 3*r(50+k)
		for d := 1.0; d <= long; d += 0.5 {
			b.put(int(math.Floor(cx+d*math.Cos(a))), y+h+int(d*0.45), int(math.Floor(cz+d*math.Sin(a))), world.CypressLog)
		}
		b.pad(int(cx+long*math.Cos(a)), y+h+int(long*0.45)+1, int(cz+long*math.Sin(a)), 2.6+1.2*r(60+k), 7)
	}
}

// pad is a flat, ragged pad of leaves with vines hanging from its edge.
func (b *grower) pad(x, y, z int, r float64, hang int) {
	seed := b.l.Seed + 91
	n := int(r) + 1
	for dx := -n; dx <= n; dx++ {
		for dz := -n; dz <= n; dz++ {
			d := math.Hypot(float64(dx), float64(dz)) / r
			for dy := 0; dy <= 2; dy++ {
				if d+0.28*float64(dy)+0.35*(hash(x+dx+dy*57, z+dz, seed)-0.5) < 0.95 {
					b.put(x+dx, y+dy, z+dz, world.CypressLeaves)
				}
			}
			if d > 0.45 && b.w.At(x+dx, y, z+dz) == world.CypressLeaves && hash(x+dx, z+dz, seed+1) < 0.24 {
				b.vine(x+dx, y-1, z+dz, 2+int(float64(hang)*hash(z+dz, x+dx, seed+2)))
			}
		}
	}
}

// glowcap is a great glowing mushroom, teal or pale lime.
func (b *grower) glowcap(x, y, z int, lime bool) {
	seed := b.l.Seed + 92
	id := world.GlowCapTeal
	if lime {
		id = world.GlowCapLime
	}
	tall := 3 + int(4*hash(x, z, seed))
	for h := range tall {
		b.put(x, y+h, z, world.GlowStem)
	}
	n := 1 + tall/3
	for dx := -n; dx <= n; dx++ {
		for dz := -n; dz <= n; dz++ {
			d := dx*dx + dz*dz
			if d <= n*n+1 {
				b.put(x+dx, y+tall, z+dz, id)
			}
			if d <= (n-1)*(n-1)+1 {
				b.put(x+dx, y+tall+1, z+dz, id)
			}
		}
	}
}

// small sets the clusters of small mushrooms and the lily pads.
func (b *grower) small(x0, z0, x1, z1 int) {
	seed := b.l.Seed + 93
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			roll := hash(x, z, seed)
			if roll > 0.09 || !b.mine(x, z) {
				continue
			}
			fx, fz := float64(x)+0.5, float64(z)+0.5
			c := b.p.At(fx, fz)
			if c.Deck > 0 || c.Blend < 0.8 {
				continue
			}
			patch := valueNoise(fx/8, fz/8, seed+1)
			switch {
			case c.Is == bog.Pool && patch > 0.5 && b.w.At(x, c.Ground, z) == world.BogPool && b.w.At(x, c.Ground+1, z) == world.Air:
				b.w.Set(x, c.Ground+1, z, world.LilyPad)
			case c.Is == bog.Dry && roll < 0.045 && patch < 0.42 && b.p.SiteDist(fx, fz) > 0 && b.w.At(x, c.Ground, z) == world.Air:
				b.w.Set(x, c.Ground, z, world.GlowShrooms)
			}
		}
	}
}
