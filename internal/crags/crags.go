// Package crags lays out the Goblin Crags (#575, docs/crags.md): where its
// encounters, its paths, its camps and its crystals are, and how high its
// ground and its cliffs are. It is worked out from a seed and the hexagons
// the zone has, and from nothing else, so the server, the client and a test
// get the same crags. Package worldgen turns it into blocks.
//
// It does not use the graphics library.
package crags

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// ZoneID is the id of the crags' zone in data/world/zones.json.
const ZoneID = "goblin_crags"

// MaxHexes is the most hexagons the crags have: as many as a zone may.
const MaxHexes = 3

// The places of the crags, in the order of the zone's list of hexagons: the
// first hexagon is the foothills, the second the camp, the third the quarry.
const (
	Foothills = iota // Scrap-Crag Foothills
	Timbercamp
	Quarry
)

// The parts a Site can play.
const (
	Pocket = "pocket" // a goblin pack
	Roam   = "roam"   // where the Crag Troll walks about
	Arena  = "arena"  // the boss's, in the quarry
)

// The landmarks a Mark can be, one in the middle of each hexagon.
const (
	Heap  = "heap"  // the great scrap heap
	Camp  = "camp"  // the palisaded camp round its fire
	Spire = "spire" // the great crystal
)

// The things a Prop can be.
const (
	Tent      = "tent"
	Tower     = "tower"
	Fire      = "fire"
	Scrap     = "scrap"
	Crystal   = "crystal"
	Barricade = "barricade"
)

// Site is one place for an encounter: flat ground, clear and open to the sky.
type Site = zoneplan.Site

// Walk is one path: a line from A to B that sways to each side.
type Walk = zoneplan.Walk

// Mark is a landmark with no encounter.
type Mark struct {
	Role         string
	X, Z, Radius float64
}

// Prop is one thing that stands beside the paths. It looks towards (DX, DZ),
// one of the four ways along the axes.
type Prop struct {
	Role         string
	X, Z, Radius float64
	DX, DZ       int
}

// The sizes of the crags, in blocks. They are tuning values (docs/crags.md).
const (
	pocketRadius = 9.0
	roamRadius   = 12.0
	arenaRadius  = 18.0 // the boss is 4.3 blocks wide
	// ringRadius is how far the sites of a hexagon are from its middle; the
	// arena, the widest, stands a little nearer.
	ringRadius = 53.0
	arenaRing  = 48.0
	heapRadius = 9.0
	// CampRadius is the flat ground of the camp, and PalisadeRadius where
	// its palisade stands.
	CampRadius     = 30.0
	PalisadeRadius = 26.0
	spireRadius    = 9.0
	// WalkHalf is half the width of a path: it is 5 blocks, 2.5 m, wide.
	WalkHalf = 2.5
	walkSway = 5.0
	// edge is how far inside the border the ground has left the neighbours'
	// land behind.
	edge = 34.0
	// walkEase is how far beside a path the ground is eased to it.
	walkEase = 8.0
	// storey is the height of one ledge of a cliff.
	storey = 5.0
	// cliffFoot is how far a cliff keeps from a site or a path, and cliffRun
	// how much farther it takes to reach its whole height.
	cliffFoot = 3.0
	cliffRun  = 15.0
)

// cliffs is how high the cliffs of each hexagon climb, and how much of the
// land between its places they take: the noise where they begin, and where
// they are whole.
var cliffs = [MaxHexes]struct{ tall, from, whole float64 }{
	Foothills:  {21, 0.24, 0.52},
	Timbercamp: {13, 0.42, 0.72},
	Quarry:     {27, 0.14, 0.40},
}

// place is a disc of flat ground at its own height over the crags' base.
type place struct{ x, z, r, high float64 }

// Plan is the crags laid out. It is never changed after New.
type Plan struct {
	Hexes []hexgrid.Hex
	Sites []Site
	Walks []Walk
	Marks []Mark
	Props []Prop
	// Base is the height of the lowest flat ground: the number of solid
	// blocks under it. Each place lies at Base or a few blocks over it.
	Base int

	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex // the hexagons round the crags
	low     float64       // the least height of its ground
	natural func(x, z float64) float64
	places  []place // the sites and the landmarks
	flat    []place // the props that stand on level ground
}

// New lays out the crags on the hexagons. open says which hexagons beside
// them a player may stand in: a path comes in from each. natural is the
// height of the land with no crags, and lowest the least height of their
// ground.
func New(seed uint32, g hexgrid.Grid, hexes []hexgrid.Hex, open func(hexgrid.Hex) bool, natural func(x, z float64) float64, lowest int) *Plan {
	p := &Plan{Hexes: hexes, seed: seed, grid: g, low: float64(lowest), natural: natural}
	if len(hexes) == 0 {
		return p
	}
	doors, outside := zoneplan.Doors(hexes, open)
	p.outside = outside
	p.Base = max(lowest, int(zoneplan.Level(g, hexes, doors, natural)))
	p.place(doors)
	var stops [][2]float64
	for _, a := range p.places {
		stops = append(stops, [2]float64{a.x, a.z})
	}
	p.Walks = zoneplan.Join(g, seed, stops, doors, len(hexes), walkSway, natural, float64(p.Base))
	p.camp()
	p.scatter()
	return p
}

// ring lists the encounters round the middle of a hexagon. A zone with fewer
// than three hexagons, which only a test has, still has its arena in the
// last.
func ring(i, of int) []string {
	if i == of-1 {
		return []string{Arena, Pocket, Roam, Pocket}
	}
	return []string{Roam, Pocket, Pocket, Pocket, Pocket}
}

func radius(role string) float64 {
	switch role {
	case Arena:
		return arenaRadius
	case Roam:
		return roamRadius
	}
	return pocketRadius
}

// Snap planned positions to a binary fraction of a block. Fused multiply-add
// can otherwise change the order of equal-length spokes in zoneplan.Join,
// which assigns bends and chooses loops by that order.
func snap(x float64) float64 { return math.Round(x*65536) / 65536 }

// place chooses the sites and the landmarks. Each hexagon is turned so that
// its sites lie as far as they can from its neighbours', and the arena far
// from the ways in.
func (p *Plan) place(doors [][2]hexgrid.Hex) {
	var in [][2]float64
	for _, e := range doors {
		x, z := zoneplan.Middle(p.grid, e[0], e[1])
		in = append(in, [2]float64{x, z})
	}
	fromDoor := func(x, z float64) float64 {
		d := math.Inf(1)
		for _, e := range in {
			d = min(d, math.Hypot(e[0]-x, e[1]-z))
		}
		return d
	}
	// The arena's hexagon is turned first: it has the fewest free turns.
	for i := len(p.Hexes) - 1; i >= 0; i-- {
		h := p.Hexes[i]
		cx, cz := p.grid.Centre(h)
		roles := ring(i, len(p.Hexes))
		lay := func(turn float64, way int) (sites []Site) {
			for k, role := range roles {
				r := ringRadius
				if role == Arena {
					r = arenaRing
				}
				a := turn + 2*math.Pi*float64(way*k)/float64(len(roles))
				sites = append(sites, Site{Role: role, X: snap(cx + r*math.Cos(a)), Z: snap(cz + r*math.Sin(a)), Radius: radius(role)})
			}
			return sites
		}
		best, turn, way := math.Inf(-1), 0.0, 1
		for k := range 144 {
			t, w := 2*math.Pi*(float64(k/2)+zoneplan.Hash(h.Q, h.R, p.seed+31))/72, 1-2*(k%2)
			score := 60.0
			for _, s := range lay(t, w) {
				for _, o := range p.Sites {
					score = min(score, math.Hypot(s.X-o.X, s.Z-o.Z)-s.Radius-o.Radius)
				}
				if s.Role == Arena {
					score += 0.1 * min(fromDoor(s.X, s.Z), 100)
				}
			}
			if score > best+1e-6 {
				best, turn, way = score, t, w
			}
		}
		p.Sites = append(p.Sites, lay(turn, way)...)
		m := Mark{Role: [MaxHexes]string{Heap, Camp, Spire}[i], X: snap(cx), Z: snap(cz)}
		m.Radius = map[string]float64{Heap: heapRadius, Camp: CampRadius, Spire: spireRadius}[m.Role]
		p.Marks = append(p.Marks, m)
	}
	// The first of each kind is the nearest to a way in: the gentlest.
	slices.SortStableFunc(p.Sites, func(a, b Site) int { return cmp.Compare(fromDoor(a.X, a.Z), fromDoor(b.X, b.Z)) })
	count := map[string]int{}
	for i := range p.Sites {
		s := &p.Sites[i]
		count[s.Role]++
		s.ID = fmt.Sprintf("crags_%s_%d", s.Role, count[s.Role])
		// Some places lie on a shelf, 3 blocks up. The arena never does.
		high := 0.0
		if s.Role != Arena && zoneplan.Hash(int(s.X), int(s.Z), p.seed+32) < 0.5 {
			high = 3
		}
		p.places = append(p.places, place{s.X, s.Z, s.Radius + 1, high})
	}
	for _, m := range p.Marks {
		high := 0.0
		if m.Role == Heap {
			high = 4
		}
		p.places = append(p.places, place{m.X, m.Z, m.Radius, high})
	}
}

// facing is the way along the axes that is nearest to (dx, dz).
func facing(dx, dz float64) (int, int) {
	if math.Abs(dx) >= math.Abs(dz) {
		return int(math.Copysign(1, dx)), 0
	}
	return 0, int(math.Copysign(1, dz))
}

// beside is how far a point is outside the nearest path, below 0 on one.
func (p *Plan) beside(x, z float64) float64 {
	d, _, _ := p.WalkDist(x, z)
	return d - WalkHalf
}

// fits says whether a thing has room: clear of the paths, of the sites, of
// the border and of the things already there.
func (p *Plan) fits(x, z, r float64) bool {
	if !p.In(x, z) || p.Inside(x, z) < r+9 || p.beside(x, z) < r+1.2 {
		return false
	}
	for _, s := range p.Sites {
		if math.Hypot(x-s.X, z-s.Z) < s.Radius+r+1.5 {
			return false
		}
	}
	for _, o := range p.Props {
		if math.Hypot(x-o.X, z-o.Z) < o.Radius+r+1 {
			return false
		}
	}
	return true
}

func (p *Plan) stand(role string, x, z, r, dx, dz float64) {
	q := Prop{Role: role, X: snap(x), Z: snap(z), Radius: r}
	q.DX, q.DZ = facing(dx, dz)
	p.Props = append(p.Props, q)
	if role == Tent || role == Tower || role == Fire {
		p.flat = append(p.flat, place{x: q.X, z: q.Z, r: r + 0.5})
	}
}

// camp stands the towers, the tents and the fire inside the palisade, and a
// tent or two with a small fire beside every encounter of the camp's
// hexagon.
func (p *Plan) camp() {
	for _, m := range p.Marks {
		if m.Role != Camp {
			continue
		}
		p.stand(Fire, m.X, m.Z, 3, 1, 0)
		start := 2 * math.Pi * zoneplan.Hash(int(m.X), int(m.Z), p.seed+33)
		round := func(role string, n, most int, out, r float64) {
			for k := range n {
				a := start + 2*math.Pi*float64(k*7%n)/float64(n)
				dx, dz := math.Cos(a), math.Sin(a)
				if x, z := m.X+out*dx, m.Z+out*dz; most > 0 && p.fits(x, z, r) {
					p.stand(role, x, z, r, -dx, -dz)
					most--
				}
			}
		}
		round(Tower, 36, 3, PalisadeRadius-4.5, 3)
		round(Tent, 40, 7, 15, 4)
	}
	if len(p.Hexes) <= Timbercamp {
		return
	}
	for _, s := range p.Sites {
		if p.grid.At(s.X, s.Z) != p.Hexes[Timbercamp] {
			continue
		}
		start, tents, fires := 2*math.Pi*zoneplan.Hash(int(s.X), int(s.Z), p.seed+34), 2, 1
		for k := range 40 {
			a := start + 2*math.Pi*float64(k)/40
			dx, dz := math.Cos(a), math.Sin(a)
			if x, z := s.X+(s.Radius+6)*dx, s.Z+(s.Radius+6)*dz; tents > 0 && p.fits(x, z, 4) {
				p.stand(Tent, x, z, 4, -dx, -dz)
				tents--
			} else if x, z := s.X+(s.Radius+3.5)*dx, s.Z+(s.Radius+3.5)*dz; fires > 0 && p.fits(x, z, 1.6) {
				p.stand(Fire, x, z, 1.6, -dx, -dz)
				fires--
			}
		}
	}
}

// scatter stands the scrap heaps, the crystals and the barricades between
// the places: crystals round the arena, then whatever each hexagon has.
func (p *Plan) scatter() {
	for _, s := range p.Sites {
		if s.Role != Arena {
			continue
		}
		for k := range 18 {
			a := 2 * math.Pi * (float64(k) + 0.6*zoneplan.Hash(k, int(s.X), p.seed+35)) / 18
			r := 2 + 1.8*zoneplan.Hash(k, int(s.Z), p.seed+36)
			dx, dz := math.Cos(a), math.Sin(a)
			if x, z := s.X+(s.Radius+r+2)*dx, s.Z+(s.Radius+r+2)*dz; p.fits(x, z, r) {
				p.stand(Crystal, x, z, r, -dx, -dz)
			}
		}
	}
	const cell = 11
	for i, h := range p.Hexes {
		cx, cz := p.grid.Centre(h)
		n := int(p.grid.Side/cell) + 1
		for gx := -n; gx <= n; gx++ {
			for gz := -n; gz <= n; gz++ {
				at := func(salt uint32) float64 { return zoneplan.Hash(gx+97*h.Q, gz+89*h.R, p.seed+salt) }
				x, z := cx+cell*(float64(gx)+0.9*at(37)-0.45), cz+cell*(float64(gz)+0.9*at(38)-0.45)
				if p.grid.At(x, z) != h {
					continue
				}
				roll, size, near := at(39), at(40), p.beside(x, z)
				role, r, most := Crystal, 1.6+2.4*size, 1.0
				switch {
				case i == len(p.Hexes)-1: // the quarry
					most = 0.62
				case i == Timbercamp:
					role, r, most = Scrap, 2+1.5*size, 0.28
					if near < 9 {
						role, r, most = Barricade, 2.5, 0.8
					}
				default:
					role, r, most = Scrap, 2+3.2*size, 0.34
					if roll > 0.9 {
						role, r, most = Barricade, 2.5, 1
					}
				}
				inCamp := slices.ContainsFunc(p.Marks, func(m Mark) bool { return math.Hypot(x-m.X, z-m.Z) < m.Radius+r })
				if roll < most && !inCamp && near < 26 && p.fits(x, z, r) {
					d, w, s := p.WalkDist(x, z)
					ax, az := p.Walks[w].At(s)
					p.stand(role, x, z, r, (ax-x)/d, (az-z)/d)
				}
			}
		}
	}
}

// In says whether a point is in the crags.
func (p *Plan) In(x, z float64) bool {
	return len(p.Hexes) > 0 && slices.Contains(p.Hexes, p.grid.At(x, z))
}

// Inside is how far a point of the crags is from their border.
func (p *Plan) Inside(x, z float64) float64 {
	d := math.Inf(1)
	for _, h := range p.outside {
		d = min(d, p.grid.Outside(h, x, z))
	}
	return d
}

// Area is how much a point belongs to each hexagon of the zone, in the order
// of its list. The shares add up to 1: they pass into each other at the
// sides the hexagons share.
func (p *Plan) Area(x, z float64) (a [MaxHexes]float64) {
	sum := 0.0
	for i, h := range p.Hexes {
		a[i] = zoneplan.Smooth(-9, 9, -p.grid.Outside(h, x, z)) + 1e-9
		sum += a[i]
	}
	for i := range a {
		a[i] /= max(sum, 1e-9)
	}
	if n := len(p.Hexes); n > 0 && n < MaxHexes { // the last is always the quarry
		a[Quarry], a[n-1] = a[n-1], 0
	}
	return a
}

// SiteDist is how far a point is outside the edge of the nearest site or
// landmark, below 0 inside one.
func (p *Plan) SiteDist(x, z float64) float64 {
	d := math.Inf(1)
	for _, a := range p.places {
		d = min(d, math.Hypot(x-a.x, z-a.z)-a.r)
	}
	return d
}

// WalkDist is how far a point is from the middle line of the nearest path,
// with the path and where on it that is.
func (p *Plan) WalkDist(x, z float64) (dist float64, w int, along float64) {
	dist, w = math.Inf(1), -1
	for i := range p.Walks {
		if d, s, _ := p.Walks[i].Near(x, z); d < dist {
			dist, w, along = d, i, s
		}
	}
	return dist, w, along
}

// floor is the height of the crags' ground without its cliffs: each place is
// level at its own height, and between them it slopes, never a block for a
// block, so every path can be walked.
func (p *Plan) floor(x, z float64) float64 {
	sum, all := 0.0, 0.0
	for _, a := range p.places {
		d := math.Hypot(x-a.x, z-a.z) - a.r
		if d <= 0 {
			return float64(p.Base) + a.high
		}
		sum, all = sum+a.high/(d*d), all+1/(d*d)
	}
	return float64(p.Base) + sum/all
}

// Column is the crags' ground at one column.
type Column struct {
	Ground int  // solid blocks
	Path   bool // a path's trodden earth
	// Cliff is how much of the ground is a cliff's, over the floor between
	// the places.
	Cliff int
	Blend float64 // how much of the ground is the crags'
}

// blend is how much of the ground is the crags': 0 at the border, 1 from
// edge blocks inside it, and 1 at every site, however near the border.
func (p *Plan) blend(x, z float64) float64 {
	in := p.Inside(x, z)
	return max(zoneplan.Smooth(0, edge, in), (1-zoneplan.Smooth(3, 15, p.SiteDist(x, z)))*zoneplan.Smooth(0, 6, in))
}

// path is the height of a path at a point of its middle line: the floor's,
// and at the border the land's own.
func (p *Plan) path(w Walk, s float64) float64 {
	// An entrance is straight. Spread the climb over the full distance
	// from the border to the site's edge. Blending with the hillside
	// near the site can concentrate the climb into two-block steps.
	if !p.In(w.AX, w.AZ) {
		for _, a := range p.places {
			if a.x != w.BX || a.z != w.BZ {
				continue
			}
			// Project the path onto the normal of the shared side.
			ax, az := p.grid.Centre(p.grid.At(w.AX, w.AZ))
			bx, bz := p.grid.Centre(p.grid.At(w.BX, w.BZ))
			outside := p.grid.Outside(p.grid.At(w.BX, w.BZ), w.AX, w.AZ)
			start := outside * w.Length * p.grid.Across() / ((bx-ax)*(w.BX-w.AX) + (bz-az)*(w.BZ-w.AZ))
			x, z := w.At(start)
			low, high := p.natural(x, z), float64(p.Base)+a.high
			run := max(1, w.Length-a.r-start)
			return low + (high-low)*min(max((s-start)/run, 0), 1)
		}
	}
	x, z := w.At(s)
	t := p.blend(x, z)
	if t >= 1 {
		return p.floor(x, z)
	}
	sum, n := 0.0, 0.0
	for k := -6.0; k <= 6; k += 2 {
		ax, az := w.At(min(max(s+k, 0), w.Length))
		sum, n = sum+p.natural(ax, az), n+1
	}
	// Right at the border it is the land's own ground, not the average.
	own, in := p.natural(x, z), p.Inside(x, z)
	level := own + (sum/n-own)*zoneplan.Smooth(0, 8, in)
	// Out of a neighbour's pond it climbs, a step in two blocks.
	level = max(level, min(p.low, own+in/2))
	return level + (p.floor(x, z)-level)*t
}

// cliff is how high the rock climbs over the floor: in ledges, away from
// the places, the paths and the border.
func (p *Plan) cliff(x, z, free float64) float64 {
	for _, a := range p.flat {
		free = min(free, math.Hypot(x-a.x, z-a.z)-a.r+2)
	}
	if free < 1 {
		return 0
	}
	area := p.Area(x, z)
	tall, from, whole := 0.0, 0.0, 0.0
	for i, c := range cliffs {
		tall, from, whole = tall+c.tall*area[i], from+c.from*area[i], whole+c.whole*area[i]
	}
	rough := 7*(zoneplan.Noise(x/7, z/7, p.seed+41)-0.5) + 2.4*(zoneplan.Noise(x/2.6, z/2.6, p.seed+42)-0.5)
	mass := zoneplan.Smooth(from, whole, 0.75*zoneplan.Noise(x/27, z/27, p.seed+43)+0.25*zoneplan.Noise(x/11, z/11, p.seed+44))
	high := (tall + 1.6*rough) * mass * zoneplan.Smooth(cliffFoot, cliffFoot+cliffRun, free+rough) * zoneplan.Smooth(5, 24, p.Inside(x, z)+0.6*rough)
	if high <= 0 {
		return 0
	}
	// Whole ledges, with a little slope of scree on each.
	k := math.Floor(high / storey)
	return k*storey + min(high-k*storey, 1.4)
}

// Height is the height of the ground at a point: At(x, z).Ground.
func (p *Plan) Height(x, z float64) float64 { return float64(p.At(x, z).Ground) }

// At works out the column that holds the point (x, z), which must be in the
// crags.
func (p *Plan) At(x, z float64) Column {
	site, t := p.SiteDist(x, z), p.blend(x, z)
	dist, w, along := p.WalkDist(x, z)
	c := Column{Blend: t}
	floor := p.floor(x, z)
	if t < 1 {
		own := p.natural(x, z)
		floor = own + (floor-own)*t
	}
	if w >= 0 && dist < WalkHalf+walkEase {
		level := p.path(p.Walks[w], along)
		if site > 0 {
			floor = level + (floor-level)*zoneplan.Smooth(WalkHalf, WalkHalf+walkEase, dist)
		}
		c.Path = site > 0 && dist <= WalkHalf-0.9*zoneplan.Hash(int(math.Floor(x)), int(math.Floor(z)), p.seed+45)
	}
	c.Ground = int(floor + 0.01)
	c.Cliff = int(floor+p.cliff(x, z, min(site, dist-WalkHalf))+0.01) - c.Ground
	c.Ground += c.Cliff
	return c
}
