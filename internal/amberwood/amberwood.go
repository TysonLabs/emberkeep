// Package amberwood lays out the Whispering Amberwood (#576,
// docs/amberwood.md): where its encounters, its paths, its hollows, its
// bridges, its shrines and its great trees are. It is worked out from a seed
// and the hexagons the zone has, and from nothing else, so the server, the
// client and a test get the same wood. Package worldgen turns it into blocks.
//
// It does not use the graphics library.
package amberwood

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// ZoneID is the id of the wood's zone in data/world/zones.json.
const ZoneID = "whispering_amberwood"

// MaxHexes is the most hexagons the wood has: as many as a zone may.
const MaxHexes = 3

// The parts a Site can play.
const (
	Pocket = "pocket" // myconids, scarecrows or wisps
	Roam   = "roam"   // where the treant walks about
	Arena  = "arena"  // the owlbear's, in the hexagon farthest from the ways in
)

// Site is one place for an encounter: a glade of flat ground, clear and open
// to the sky.
type Site = zoneplan.Site

// Walk is one path: a line from A to B that sways to each side.
type Walk = zoneplan.Walk

// Shrine is a moss-grown lantern shrine, a wisp's home. The great one of a
// hexagon stands in its middle, where the paths meet; a small one stands
// beside a pocket, and Site is that pocket's ID. It looks towards (DX, DZ),
// one of the four ways along the axes.
type Shrine struct {
	Site         string
	X, Z, Radius float64
	DX, DZ       int
}

// Hollow is a shallow valley that curls round the middle of a hexagon with a
// brook in it and mist over that. The paths cross it on arched bridges.
type Hollow struct {
	X, Z       float64 // what it curls round
	From, Span float64 // where it begins, and how far round it goes, in radians
	Way        float64 // 1 or -1, the way round
	own        float64
}

// Tree is one tree. Its crown is a flat dome that begins Clear blocks over
// its foot, so a keeper sees and fights under it.
type Tree struct {
	X, Z   float64
	Trunk  float64 // the radius of its trunk
	Clear  int
	Crown  float64 // the radius of its crown
	Colour int     // 0 golden, 1 honey, 2 russet
}

// Lamp is a lantern mushroom that hangs from a crown: Y is the height of its
// lit gills, and Drop the length of the vine it hangs on.
type Lamp struct {
	X, Z    float64
	Y, Drop int
}

// The sizes of the wood, in blocks. They are tuning values
// (docs/amberwood.md).
const (
	pocketRadius = 9.0
	roamRadius   = 12.0 // the treant is 3 blocks wide
	arenaRadius  = 18.0 // the owlbear is 2.5 blocks wide, and it charges
	// ringRadius is how far the sites of a hexagon are from its middle; the
	// arena, the widest, stands a little nearer.
	ringRadius = 53.0
	arenaRing  = 48.0
	// ShrineRadius is the ground of a great shrine, and smallShrine of one
	// beside a pocket.
	ShrineRadius = 8.0
	smallShrine  = 2.0
	// WalkHalf is half the width of a path: it is 5 blocks, 2.5 m, wide.
	WalkHalf = 2.5
	walkSway = 5.0
	// edge is how far inside the border the ground has left the neighbours'
	// land behind.
	edge = 34.0
	// walkEase is how far beside a path the ground is eased to it.
	walkEase = 8.0
	// hills is how high the ground rolls between its places.
	hills = 3.0

	// hollowRing is how far a hollow is from the middle of its hexagon,
	// hollowBed half the width of its flat bed, hollowBank the width of each
	// bank and HollowDeep its depth.
	hollowRing = 23.0
	hollowBed  = 2.2
	hollowBank = 5.0
	hollowFade = 14.0 // how far from its end it takes to reach its depth
	HollowDeep = 4
	// brook is half the width of the water in it.
	brook = 1.5

	// bridgeRise is how high the middle of a bridge is over its ends,
	// bridgeRun how far from the middle it comes down to the path, and
	// BridgeHalf half its width with the parapets.
	bridgeRise = 3.0
	bridgeRun  = 12.0
	BridgeHalf = 3.6

	// CrownClear is the least height of a crown, and LampClear of a hanging
	// mushroom, over the ground at the tree.
	CrownClear = 15
	LampClear  = 9
	treeCell   = 10.0
	treeGap    = 8.5 // between two trunks
)

// Plan is the wood laid out. It is never changed after New.
type Plan struct {
	Hexes   []hexgrid.Hex
	Sites   []Site
	Walks   []Walk
	Shrines []Shrine // the great ones first, one for each hexagon in order
	Hollows []Hollow
	Trees   []Tree
	Lamps   []Lamp
	// Base is the height of the flat ground: the number of solid blocks
	// under a site, a path or a shrine.
	Base int

	steps   map[[2]int]int // the height of each column of the paths
	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex // the hexagons round the wood
	low     float64       // the least height of its ground
	natural func(x, z float64) float64
}

// New lays out the wood on the hexagons. open says which hexagons beside it
// a player may stand in: a path comes in from each. natural is the height of
// the land with no wood, and lowest the least height of its ground.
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
	for _, s := range p.Sites {
		stops = append(stops, [2]float64{s.X, s.Z})
	}
	for _, s := range p.Shrines {
		stops = append(stops, [2]float64{s.X, s.Z})
	}
	p.Walks = zoneplan.Join(g, seed, stops, doors, len(hexes), walkSway, natural, float64(p.Base))
	p.easeWays()
	p.homes()
	p.easeSteps()
	p.plant()
	return p
}

// ring lists the encounters round the middle of a hexagon.
func ring(den bool) []string {
	if den {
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

// den chooses the hexagon of the arena: the farthest from the ways in, then
// the one with the fewest ways in, then the farthest from the Keep.
func (p *Plan) den(doors [][2]hexgrid.Hex) int {
	best, at := [3]float64{math.Inf(-1)}, 0
	for i, h := range p.Hexes {
		x, z := p.grid.Centre(h)
		own := [3]float64{1e6, 0, math.Hypot(x-p.grid.CentreX, z-p.grid.CentreZ)}
		for _, e := range doors {
			dx, dz := zoneplan.Middle(p.grid, e[0], e[1])
			own[0] = min(own[0], math.Hypot(dx-x, dz-z))
			if e[0] == h {
				own[1]--
			}
		}
		for k := range own { // to a block: every side is as far from its middle
			own[k] = math.Round(own[k])
		}
		if slices.Compare(own[:], best[:]) > 0 {
			best, at = own, i
		}
	}
	return at
}

// snap rounds a planned position to a binary fraction of a block. arm64 and
// amd64 round a multiply-add differently: without it two paths of one length
// change places in zoneplan.Join, which bends the paths and picks the loops
// by their order, and players on two machines get two lands.
func snap(x float64) float64 { return math.Round(x*65536) / 65536 }

// centre is the middle of a hexagon.
func (p *Plan) centre(h hexgrid.Hex) (x, z float64) {
	x, z = p.grid.Centre(h)
	return snap(x), snap(z)
}

// place chooses the sites, the great shrines and the hollows. Each hexagon
// is turned so that its sites lie as far as they can from its neighbours',
// and the arena far from the ways in.
func (p *Plan) place(doors [][2]hexgrid.Hex) {
	fromDoor := func(x, z float64) float64 {
		d := math.Inf(1)
		for _, e := range doors {
			dx, dz := zoneplan.Middle(p.grid, e[0], e[1])
			d = min(d, math.Hypot(dx-x, dz-z))
		}
		return d
	}
	den := p.den(doors)
	// The arena's hexagon is turned first: it has the fewest free turns.
	order := []int{den}
	for i, h := range p.Hexes {
		if i != den {
			order = append(order, i)
		}
		x, z := p.centre(h)
		p.Shrines = append(p.Shrines, Shrine{X: x, Z: z, Radius: ShrineRadius, DX: 1})
	}
	for _, i := range order {
		h := p.Hexes[i]
		cx, cz := p.centre(h)
		roles := ring(i == den)
		lay := func(turn, way float64) (sites []Site) {
			for k, role := range roles {
				r := ringRadius
				if role == Arena {
					r = arenaRing
				}
				a := turn + 2*math.Pi*way*float64(k)/float64(len(roles))
				sites = append(sites, Site{Role: role, X: snap(cx + r*math.Cos(a)), Z: snap(cz + r*math.Sin(a)), Radius: radius(role)})
			}
			return sites
		}
		best, turn, way := math.Inf(-1), 0.0, 1.0
		for k := range 144 {
			t, w := 2*math.Pi*(float64(k/2)+zoneplan.Hash(h.Q, h.R, p.seed+51))/72, float64(1-2*(k%2))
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
		// The hollow passes between the shrine and every site but the first
		// and the last: it stays away from the arena.
		step := 2 * math.Pi / float64(len(roles))
		p.Hollows = append(p.Hollows, Hollow{
			X: cx, Z: cz, From: turn + way*0.35*step, Span: (float64(len(roles)) - 1.7) * step, Way: way,
			own: 2 * math.Pi * zoneplan.Hash(h.Q, h.R, p.seed+52),
		})
	}
	// The first of each kind is the nearest to a way in: the gentlest.
	slices.SortStableFunc(p.Sites, func(a, b Site) int { return cmp.Compare(fromDoor(a.X, a.Z), fromDoor(b.X, b.Z)) })
	count := map[string]int{}
	for i := range p.Sites {
		s := &p.Sites[i]
		count[s.Role]++
		s.ID = fmt.Sprintf("amberwood_%s_%d", s.Role, count[s.Role])
	}
}

// homes stands a small shrine beside one pocket of each hexagon: the wisps'.
func (p *Plan) homes() {
	for _, h := range p.Hexes {
	pockets:
		for _, s := range p.Sites {
			if s.Role != Pocket || p.grid.At(s.X, s.Z) != h {
				continue
			}
			start := 2 * math.Pi * zoneplan.Hash(int(s.X), int(s.Z), p.seed+53)
			for k := range 40 {
				a := start + 2*math.Pi*float64(k)/40
				dx, dz := math.Cos(a), math.Sin(a)
				away := s.Radius + smallShrine + 2.5
				x, z := snap(s.X+away*dx), snap(s.Z+away*dz)
				if !p.free(x, z, smallShrine) {
					continue
				}
				q := Shrine{Site: s.ID, X: x, Z: z, Radius: smallShrine}
				if math.Abs(dx) >= math.Abs(dz) {
					q.DX = int(math.Copysign(1, -dx))
				} else {
					q.DZ = int(math.Copysign(1, -dz))
				}
				p.Shrines = append(p.Shrines, q)
				break pockets
			}
		}
	}
}

// free says whether a thing of radius r has room: clear of the paths, the
// sites, the hollows, the shrines, the border and the trees already there.
func (p *Plan) free(x, z, r float64) bool {
	walk, _, _ := p.WalkDist(x, z)
	if !p.In(x, z) || p.Inside(x, z) < r+6 || walk < WalkHalf+r+1.4 || p.SiteDist(x, z) < r+1 || p.HollowDist(x, z) < r {
		return false
	}
	for _, t := range p.Trees {
		if math.Hypot(x-t.X, z-t.Z) < treeGap {
			return false
		}
	}
	return true
}

// plant sets the trees: a ring of great ones round the arena, then one in
// every cell of the wood that has room. A lantern mushroom or two hang from
// a crown.
func (p *Plan) plant() {
	add := func(x, z, own, hue float64) {
		x, z = snap(x), snap(z)
		size := 0.35 + 0.65*own
		// A crown keeps inside the wood, so a tree at the border is small.
		crown := min(6+5.5*size, p.Inside(x, z)-1)
		trunk := 0.9 + 1.2*size
		if crown < 4 || !p.free(x, z, trunk+0.6) {
			return
		}
		t := Tree{X: x, Z: z, Trunk: trunk, Clear: CrownClear + int(5*size), Crown: crown, Colour: 1}
		switch {
		case hue < 0.46:
			t.Colour = 0
		case hue > 0.80:
			t.Colour = 2
		}
		p.Trees = append(p.Trees, t)
	}
	for _, s := range p.Sites {
		if s.Role != Arena {
			continue
		}
		for k := range 14 {
			a := 2 * math.Pi * (float64(k) + 0.4*zoneplan.Hash(k, int(s.X), p.seed+54)) / 14
			r := s.Radius + 4 + 1.5*zoneplan.Hash(k, int(s.Z), p.seed+55)
			add(s.X+r*math.Cos(a), s.Z+r*math.Sin(a), 1, zoneplan.Hash(k, 3, p.seed+56))
		}
	}
	for _, h := range p.Hexes {
		cx, cz := p.grid.Centre(h)
		n := int(p.grid.Side/treeCell) + 1
		for gx := -n; gx <= n; gx++ {
			for gz := -n; gz <= n; gz++ {
				at := func(salt uint32) float64 { return zoneplan.Hash(gx+97*h.Q, gz+89*h.R, p.seed+salt) }
				x, z := cx+treeCell*(float64(gx)+0.8*at(57)-0.4), cz+treeCell*(float64(gz)+0.8*at(58)-0.4)
				if p.grid.At(x, z) == h {
					// Trees of a colour stand together, with a stray among them.
					hue := 0.6*zoneplan.Noise(x/34, z/34, p.seed+59) + 0.5*at(60)
					add(x, z, at(61), hue)
				}
			}
		}
	}
	for i, t := range p.Trees {
		foot := p.At(t.X, t.Z).Ground
		n := 0
		if zoneplan.Hash(i, 1, p.seed+62) < 0.55 && t.Crown > 6 {
			n = 1 + int(2*zoneplan.Hash(i, 2, p.seed+62))
		}
		for k := range n {
			a := 2 * math.Pi * (zoneplan.Hash(i, 3, p.seed+62) + float64(k)*0.41)
			r := t.Trunk + 2.5 + (t.Crown-t.Trunk-4.5)*zoneplan.Hash(i, 4+k, p.seed+62)
			l := Lamp{X: math.Floor(t.X+r*math.Cos(a)) + 0.5, Z: math.Floor(t.Z+r*math.Sin(a)) + 0.5}
			// It hangs outside every site, whose sky is open, and clear of
			// the ground under it, which may be a bridge.
			if !p.In(l.X, l.Z) || p.SiteDist(l.X, l.Z) < 2 {
				continue
			}
			under := max(foot, p.At(l.X, l.Z).Ground)
			l.Y = max(foot+t.Clear-3-int(4*zoneplan.Hash(i, 6+k, p.seed+62)), under+LampClear)
			if l.Drop = foot + t.Clear - l.Y - 2; l.Drop >= 0 {
				p.Lamps = append(p.Lamps, l)
			}
		}
	}
}

// In says whether a point is in the wood.
func (p *Plan) In(x, z float64) bool {
	return len(p.Hexes) > 0 && slices.Contains(p.Hexes, p.grid.At(x, z))
}

// Inside is how far a point of the wood is from its border.
func (p *Plan) Inside(x, z float64) float64 {
	d := math.Inf(1)
	for _, h := range p.outside {
		d = min(d, p.grid.Outside(h, x, z))
	}
	return d
}

// SiteDist is how far a point is outside the edge of the nearest site or
// shrine, below 0 inside one.
func (p *Plan) SiteDist(x, z float64) float64 {
	d := math.Inf(1)
	for _, s := range p.Sites {
		d = min(d, math.Hypot(x-s.X, z-s.Z)-s.Radius-1)
	}
	for _, s := range p.Shrines {
		d = min(d, math.Hypot(x-s.X, z-s.Z)-s.Radius)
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

// hollow is how far a point is from the middle line of its hexagon's hollow,
// and how far along it the point is from the nearer end, 0 or less past one.
func (p *Plan) hollow(x, z float64) (mid, end float64) {
	mid = math.Inf(1)
	for _, h := range p.Hollows {
		dx, dz := x-h.X, z-h.Z
		r := math.Hypot(dx, dz)
		if r > 40 || r < 4 {
			continue
		}
		a := math.Atan2(dz, dx)
		round := math.Mod(h.Way*(a-h.From)+4*math.Pi, 2*math.Pi)
		return math.Abs(r - hollowRing - 1.7*math.Sin(2*a+h.own)), min(round, h.Span-round) * hollowRing
	}
	return mid, 0
}

// HollowDist is how far a point is outside the banks of the nearest hollow,
// below 0 in one.
func (p *Plan) HollowDist(x, z float64) float64 {
	mid, end := p.hollow(x, z)
	return max(mid-hollowBed-hollowBank, -end)
}

// Column is the wood's ground at one column.
type Column struct {
	Ground int  // solid blocks, or the top of a bridge
	Path   bool // a path's trodden earth, or the way over a bridge
	// Bridge is a bridge's deck, and Parapet the wall at its side. Under
	// both the hollow's ground is Bed blocks high.
	Bridge, Parapet bool
	Bed             int
	Brook           bool    // a block of water lies on the ground, or on a bridge's bed
	Blend           float64 // how much of the ground is the wood's
}

// blend is how much of the ground is the wood's: 0 at the border, 1 from
// edge blocks inside it, and 1 at every site, however near the border.
func (p *Plan) blend(x, z float64) float64 {
	in := p.Inside(x, z)
	return max(zoneplan.Smooth(0, edge, in), (1-zoneplan.Smooth(3, 15, p.SiteDist(x, z)))*zoneplan.Smooth(0, 6, in))
}

// path is the height of a path at a point of its middle line: the wood's,
// and at the border the land's own.
func (p *Plan) path(w Walk, s float64) float64 {
	x, z := w.At(s)
	// It climbs evenly from the border to a site near it, so that no step is
	// higher than a block.
	in, site := p.Inside(x, z), max(p.SiteDist(x, z), 0)
	if in >= edge || site == 0 {
		return float64(p.Base)
	}
	t := max(zoneplan.Smooth(0, edge, in), max(in, 0)/(max(in, 0)+site))
	sum, n := 0.0, 0.0
	for k := -6.0; k <= 6; k += 2 {
		ax, az := w.At(min(max(s+k, 0), w.Length))
		sum, n = sum+p.natural(ax, az), n+1
	}
	// Right at the border it is the land's own ground, not the average.
	own := p.natural(x, z)
	level := own + (sum/n-own)*zoneplan.Smooth(0, 8, in)
	// Out of a neighbour's pond it climbs, a step in two blocks.
	level = max(level, min(p.low, own+in/2))
	return level + (float64(p.Base)-level)*t
}

// easeWays moves a way in that has no room to climb at one block a step: on
// a mountainside, with a site close behind the border. It takes the nearest
// other place on the same side of the hexagon, or the nearest other stop,
// that has the room, and else the one that lacks the least.
func (p *Plan) easeWays() {
	const spare = 3                  // for the width of the path
	enters := func(w Walk) float64 { // where on it the border is
		s := 0.5
		for ; s < w.Length; s += 0.5 {
			if x, z := w.At(s); p.In(x, z) {
				break
			}
		}
		return s
	}
	lacks := func(w Walk) float64 {
		border := enters(w)
		x, z := w.At(border)
		climb := math.Abs(p.natural(x, z) - float64(p.Base))
		s := border
		for ; s < w.Length && p.SiteDist(x, z) > 0; s += 0.5 {
			x, z = w.At(s)
		}
		return max(climb+spare-(s-border), 0)
	}
	for i, w := range p.Walks {
		if p.In(w.AX, w.AZ) || lacks(w) == 0 {
			continue
		}
		x, z := w.At(enters(w))
		in, out := p.grid.At(x, z), p.grid.At(w.AX, w.AZ)
		a, b := zoneplan.Side(p.grid, in, out)
		mx, mz := zoneplan.Middle(p.grid, in, out)
		cx, cz := p.grid.Centre(out)
		n := math.Hypot(cx-mx, cz-mz)
		least, moved := lacks(w), math.Inf(1)
		for k := 3; k <= 17; k++ {
			t := float64(k) / 20
			x, z := snap(a[0]+(b[0]-a[0])*t+(cx-mx)/n*3), snap(a[1]+(b[1]-a[1])*t+(cz-mz)/n*3)
			for _, s := range p.Sites {
				o := Walk{AX: x, AZ: z, BX: s.X, BZ: s.Z, Length: math.Hypot(s.X-x, s.Z-z)}
				if p.grid.At(s.X, s.Z) != in {
					continue
				}
				far := math.Round(o.Length + math.Hypot(x-w.AX, z-w.AZ))
				if l := lacks(o); l < least || l == least && far < moved {
					least, moved, p.Walks[i] = l, far, o
				}
			}
		}
	}
}

// easeSteps makes every step of a path one block at most. On a steep
// hillside the land's own slope and the climb to Base add up to more, and so
// they do across the border, where the land beside the wood stays as it is.
func (p *Plan) easeSteps() {
	type cell = [2]int
	sides := [...]cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	heights, path := map[cell]int{}, []cell{}
	for _, w := range p.Walks {
		for s := 0.; s <= w.Length; s++ {
			x, z := w.At(s)
			// Include the path width and the gap between successive samples.
			r := int(math.Ceil(WalkHalf + 1))
			for i := int(x) - r; i <= int(x)+r; i++ {
				for j := int(z) - r; j <= int(z)+r; j++ {
					k := cell{i, j}
					fx, fz := float64(i)+.5, float64(j)+.5
					if _, ok := heights[k]; ok || !p.In(fx, fz) {
						continue
					}
					if d, _, _ := w.Near(fx, fz); d > WalkHalf {
						continue
					}
					if c := p.column(fx, fz); c.Path || p.SiteDist(fx, fz) <= 0 {
						heights[k] = c.Ground
						path = append(path, k)
					}
				}
			}
		}
	}
	// spread takes a rule from cell to cell until nothing changes. The rule
	// gives the new value of a cell from its own and a neighbour's.
	spread := func(at map[cell]int, queue []cell, rule func(own, next int) int) {
		for ; len(queue) > 0; queue = queue[1:] {
			for _, d := range sides {
				n := cell{queue[0][0] + d[0], queue[0][1] + d[1]}
				if own, ok := at[n]; ok {
					if v := rule(own, at[queue[0]]); v != own {
						at[n] = v
						queue = append(queue, n)
					}
				}
			}
		}
	}
	// First the higher or lower of two cells moves towards Base.
	spread(heights, slices.Clone(path), func(own, next int) int {
		return min(max(own, min(p.Base, next-1)), max(p.Base, next+1))
	})
	// Then each keeps within as many blocks of the land beside the wood as it
	// is steps from it. Both leave every step at one block.
	low, high := map[cell]int{}, map[cell]int{}
	for _, k := range path {
		low[k], high[k] = math.MinInt32, math.MaxInt32
		for _, d := range sides {
			if x, z := float64(k[0]+d[0])+.5, float64(k[1]+d[1])+.5; !p.In(x, z) {
				y := int(p.natural(x, z))
				low[k], high[k] = max(low[k], y-1), min(high[k], y+1)
			}
		}
	}
	spread(low, slices.Clone(path), func(own, next int) int { return max(own, next-1) })
	spread(high, slices.Clone(path), func(own, next int) int { return min(own, next+1) })
	p.steps = map[[2]int]int{}
	for _, k := range path {
		p.steps[k] = min(max(heights[k], low[k]), high[k])
	}
}

// At works out the column that holds the point (x, z), which must be in the
// wood.
func (p *Plan) At(x, z float64) Column {
	c := p.column(x, z)
	if c.Path {
		if y, ok := p.steps[[2]int{int(x), int(z)}]; ok {
			c.Ground = y
		}
	}
	return c
}

func (p *Plan) column(x, z float64) Column {
	site, t := p.SiteDist(x, z), p.blend(x, z)
	dist, w, along := p.WalkDist(x, z)
	mid, end := p.hollow(x, z)
	c := Column{Blend: t}
	// The ground rolls, and is level at every place and along the hollows.
	floor := float64(p.Base)
	if roll := min(site, max(mid-hollowBed-hollowBank, -end)); roll > 0 {
		floor += hills * zoneplan.Smooth(0, 14, roll) * zoneplan.Smooth(0.35, 0.8, zoneplan.Noise(x/17, z/17, p.seed+63))
	}
	if t < 1 {
		own := p.natural(x, z)
		floor = own + (floor-own)*t
	}
	near := w >= 0 && dist < WalkHalf+walkEase
	if near {
		if site > 0 {
			level := p.path(p.Walks[w], along)
			floor = level + (floor-level)*zoneplan.Smooth(WalkHalf, WalkHalf+walkEase, dist)
		}
		c.Path = site > 0 && dist <= WalkHalf-0.9*zoneplan.Hash(int(math.Floor(x)), int(math.Floor(z)), p.seed+64)
	}
	c.Ground = int(floor + 0.01)
	if end <= 0 || mid >= bridgeRun || site <= 0 {
		return c
	}
	whole := zoneplan.Smooth(0, hollowFade, end)
	c.Bed = int(floor - HollowDeep*whole*min(max((hollowBed+hollowBank-mid)/hollowBank, 0), 1) + 0.01)
	if c.Bed == p.Base-HollowDeep && mid < brook {
		c.Brook = true
		c.Bed-- // the water lies level with the bed beside it
	}
	if near && dist <= BridgeHalf && whole > 0.05 {
		if up := int(bridgeRise*whole*(1-zoneplan.Smooth(0, bridgeRun, mid)) + 0.01); up > 0 || c.Bed < c.Ground {
			c.Ground += up
			c.Bridge, c.Path = true, dist <= WalkHalf
			c.Parapet = !c.Path
			return c
		}
	}
	c.Ground = c.Bed
	return c
}
