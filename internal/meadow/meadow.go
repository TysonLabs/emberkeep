// Package meadow lays out the Mossy Meadowlands (#570, docs/meadow.md): where
// its encounters, its streams, its trails and its landmarks are, and how
// high its ground is. It is worked out from a seed and the hexagons the zone
// has, and from nothing else, so the server, the client and a test get the
// same meadow. Package worldgen turns it into blocks.
//
// It does not use the graphics library.
package meadow

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// ZoneID is the id of the meadow's zone in data/world/zones.json.
const ZoneID = "mossy_meadowlands"

// MaxHexes is the most hexagons a meadow has: as many as a zone may.
const MaxHexes = 3

// The parts a Site can play.
const (
	Pocket       = "pocket"       // a pack of small creatures
	Roam         = "roam"         // where one big creature walks about
	Arena        = "arena"        // the stone circle, the mini-boss's
	Conservatory = "conservatory" // the floor under the glass dome
	StreamBank   = "stream"       // dry ground beside a stream
)

// The landmarks a Mark can be.
const (
	Well   = "well"
	Cellar = "cellar" // the hillside entrance of the Flooded Root Cellar
	Ruin   = "ruin"
)

// Site is one place for an encounter: flat ground that is clear to walk on.
// All but the conservatory's lie open to the sky.
type Site = zoneplan.Site

// Walk is one trail: a line from A to B that sways to each side.
type Walk = zoneplan.Walk

// Stream is a shallow stream, one block deep. Points lie along the middle of
// its water, about two blocks apart, from one end to the other. Width is how
// wide it mostly is, in blocks; each end is a round pond.
type Stream struct {
	Points         [][2]float64
	Width          float64
	x0, z0, x1, z1 float64 // the box round it
}

// Mark is a landmark with no encounter. It looks towards (DX, DZ), one of
// the four ways along the axes.
type Mark struct {
	Role         string
	X, Z, Radius float64
	DX, DZ       int
}

// Round is a side dome or a reflecting pool of the conservatory.
type Round struct{ X, Z, Radius float64 }

// The sizes of the meadow, in blocks. They are tuning values
// (docs/meadow.md).
const (
	pocketRadius = 9.0
	roamRadius   = 12.0
	arenaRadius  = 16.0
	glassRadius  = 12.0
	bankRadius   = 7.0
	// DomeRadius is the outer radius of the conservatory's great dome.
	DomeRadius = 16.0
	domeSmall  = 6.0
	poolRadius = 3.4
	// ringRadius is how far the sites of a hexagon are from its middle; the
	// stone circle, the widest, stands a little nearer.
	ringRadius  = 53.0
	arenaRing   = 50.0
	ruinRing    = 55.0
	cellarRing  = 56.0
	cellarFront = 13.0 // from the middle of its hill to the trail's end
	hillHeight  = 9.0
	// WalkHalf is half the width of a trail: it is 4 blocks, 2 m, wide.
	WalkHalf = 2.0
	walkSway = 4.0
	// StreamWidth is how wide a stream mostly is; pondRadius is of the pond
	// at each end.
	StreamWidth = 4.4
	pondRadius  = 5.0
	// edge is how far inside the meadow's border its ground has left the
	// neighbours' land behind.
	edge = 34.0
	// trailEase is how far beside a trail the ground is eased to it.
	trailEase = 9.0
	// hills is how high the meadow rolls between its places.
	hills = 3.4
)

// Plan is a meadow laid out. It is never changed after New.
type Plan struct {
	Hexes   []hexgrid.Hex
	Sites   []Site
	Streams []Stream
	Walks   []Walk
	Marks   []Mark
	// Domes are the conservatory's side domes and Pools its reflecting
	// pools.
	Domes, Pools []Round
	// Base is the height of the flat ground: the number of solid blocks
	// under a site, a trail or a bank. A stream's bed is one lower, and its
	// water is level with the ground.
	Base int

	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex // the hexagons round the meadow
	low     float64       // the least height of its ground
	natural func(x, z float64) float64
}

// New lays out a meadow on the hexagons. open says which hexagons beside it
// a player may stand in: a trail comes in from each. natural is the height
// of the land with no meadow, and lowest the least height of its ground.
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
	for _, m := range p.Marks {
		at := [2]float64{m.X, m.Z}
		if m.Role == Cellar {
			at = [2]float64{m.X + cellarFront*float64(m.DX), m.Z + cellarFront*float64(m.DZ)}
		}
		stops = append(stops, at)
	}
	p.Walks = zoneplan.Join(g, seed, stops, doors, len(hexes), walkSway, natural, float64(p.Base))
	p.glass()
	return p
}

// ring lists what stands round the middle of a hexagon, one site every
// fifth of the way round, the stream's first. The stream runs from beside
// that one round the middle to the gap opposite, between the third and the
// fourth.
func ring(i, den, of int) []string {
	switch {
	case of == 1:
		return []string{StreamBank, Pocket, Arena, Conservatory, Roam}
	case i == den:
		return []string{StreamBank, Pocket, Arena, Roam, Pocket}
	case i == (den+1)%of:
		return []string{StreamBank, Pocket, Conservatory, Pocket, Roam}
	}
	return []string{StreamBank, Pocket, Roam, Pocket, Pocket}
}

func radius(role string) float64 {
	return map[string]float64{Pocket: pocketRadius, Roam: roamRadius, Arena: arenaRadius, Conservatory: glassRadius, StreamBank: bankRadius}[role]
}

// place chooses the sites, the streams and the landmarks. The stone circle
// is in the hexagon farthest from the ways in, and the conservatory and the
// cellar in another. Each hexagon is turned so that its sites lie as far as
// they can from its neighbour's.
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
	den, far := 0, -1.0
	for i, h := range p.Hexes {
		d := fromDoor(p.grid.Centre(h))
		if math.IsInf(d, 1) {
			d = float64(i)
		}
		if d > far+1e-6 {
			den, far = i, d
		}
	}
	for i, h := range p.Hexes {
		cx, cz := p.grid.Centre(h)
		roles := ring(i, den, len(p.Hexes))
		// A trail comes in at a door and from the next hexagon: the cellar's
		// hill keeps away from both.
		ways := slices.Clone(in)
		for _, o := range p.Hexes {
			if slices.Contains(p.neighbours(h), o) {
				x, z := zoneplan.Middle(p.grid, h, o)
				ways = append(ways, [2]float64{x, z})
			}
		}
		lay := func(turn, way float64) (sites []Site, at func(place, r float64) (x, z float64)) {
			at = func(place, r float64) (x, z float64) {
				a := turn + way*2*math.Pi*place/5
				return cx + r*math.Cos(a), cz + r*math.Sin(a)
			}
			for k, role := range roles {
				r := ringRadius
				if role == Arena {
					r = arenaRing
				}
				x, z := at(float64(k), r)
				sites = append(sites, Site{Role: role, X: x, Z: z, Radius: radius(role)})
			}
			return sites, at
		}
		best, turn, way := math.Inf(-1), 0.0, 1.0
		for k := range 144 {
			t, w := 2*math.Pi*(float64(k/2)+zoneplan.Hash(h.Q, h.R, p.seed+21))/72, float64(1-2*(k%2))
			sites, at := lay(t, w)
			score := 60.0
			for _, s := range sites {
				for _, o := range p.Sites {
					score = min(score, math.Hypot(s.X-o.X, s.Z-o.Z)-s.Radius-o.Radius)
				}
			}
			if i != den || len(p.Hexes) == 1 {
				x, z := at(4.5, cellarRing)
				for _, e := range ways {
					score -= 2 * max(42-math.Hypot(e[0]-x, e[1]-z), 0)
				}
			}
			if score > best+1e-6 {
				best, turn, way = score, t, w
			}
		}
		sites, at := lay(turn, way)
		p.Sites = append(p.Sites, sites...)
		p.Streams = append(p.Streams, p.stream(i, at))
		mark := func(role string, place, r, size float64) {
			x, z := at(place, r)
			m := Mark{Role: role, X: x, Z: z, Radius: size, DX: 1}
			if dx, dz := cx-x, cz-z; math.Abs(dx) >= math.Abs(dz) {
				m.DX = int(math.Copysign(1, dx))
			} else {
				m.DX, m.DZ = 0, int(math.Copysign(1, dz))
			}
			p.Marks = append(p.Marks, m)
		}
		if i == den && len(p.Hexes) > 1 {
			mark(Ruin, 0, 0, 7)
			mark(Ruin, 4.5, ruinRing, 6)
		} else {
			mark(Well, 0, 0, 7)
			mark(Cellar, 4.5, cellarRing, 12)
		}
		mark(Ruin, 1.5, ruinRing, 6)
	}
	// The first of each kind is the nearest to a way in: the gentlest.
	slices.SortStableFunc(p.Sites, func(a, b Site) int { return cmp.Compare(fromDoor(a.X, a.Z), fromDoor(b.X, b.Z)) })
	count := map[string]int{}
	for i := range p.Sites {
		s := &p.Sites[i]
		count[s.Role]++
		s.ID = fmt.Sprintf("meadow_%s_%d", s.Role, count[s.Role])
	}
}

func (p *Plan) neighbours(h hexgrid.Hex) []hexgrid.Hex {
	n := h.Neighbours()
	return n[:]
}

// stream winds from beside the first site of a hexagon round its middle to
// the gap opposite.
func (p *Plan) stream(i int, at func(place, r float64) (x, z float64)) Stream {
	// Each knot is a place round the ring and a distance from the middle.
	knots := [][2]float64{{0.36, 60}, {0.21, 50}, {0.23, 37}, {0.65, 25}, {1.25, 22}, {1.85, 23}, {2.35, 33}, {2.62, 45}, {2.44, 58}}
	var pts [][2]float64
	for _, k := range knots {
		x, z := at(k[0], k[1])
		pts = append(pts, [2]float64{x, z})
	}
	get := func(i int) [2]float64 { return pts[min(max(i, 0), len(pts)-1)] }
	s := Stream{Width: StreamWidth}
	for k := range len(pts) - 1 {
		a, b, c, d := get(k-1), get(k), get(k+1), get(k+2)
		n := int(math.Ceil(math.Hypot(c[0]-b[0], c[1]-b[1]) / 2))
		for j := range n {
			t := float64(j) / float64(n)
			var q [2]float64
			for x := range 2 { // a smooth line through the knots
				q[x] = 0.5 * (2*b[x] + (c[x]-a[x])*t + (2*a[x]-5*b[x]+4*c[x]-d[x])*t*t + (3*b[x]-a[x]-3*c[x]+d[x])*t*t*t)
			}
			s.Points = append(s.Points, q)
		}
	}
	s.Points = append(s.Points, pts[len(pts)-1])
	s.x0, s.z0, s.x1, s.z1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, q := range s.Points {
		s.x0, s.z0, s.x1, s.z1 = min(s.x0, q[0]), min(s.z0, q[1]), max(s.x1, q[0]), max(s.z1, q[1])
	}
	return s
}

// glass finds room beside the great dome for its side domes and pools:
// clear of the trails, the water and the border.
func (p *Plan) glass() {
	for _, s := range p.Sites {
		if s.Role != Conservatory {
			continue
		}
		var taken []Round
		find := func(r, away float64) (Round, bool) {
			best, at := 2.0, Round{}
			for k := range 48 {
				a := 2 * math.Pi * float64(k) / 48
				c := Round{s.X + away*math.Cos(a), s.Z + away*math.Sin(a), r}
				walk, _, _, _ := p.WalkDist(c.X, c.Z)
				room := min(walk-WalkHalf-r, p.StreamDist(c.X, c.Z)-r-2, p.Inside(c.X, c.Z)-r-8, 9)
				for _, o := range taken {
					room = min(room, math.Hypot(c.X-o.X, c.Z-o.Z)-r-o.Radius)
				}
				for _, o := range p.Sites {
					if o != s {
						room = min(room, math.Hypot(c.X-o.X, c.Z-o.Z)-r-o.Radius-3)
					}
				}
				for _, o := range p.Marks {
					room = min(room, math.Hypot(c.X-o.X, c.Z-o.Z)-r-o.Radius)
				}
				if room > best {
					best, at = room, c
				}
			}
			return at, best > 2
		}
		for range 2 {
			if c, ok := find(domeSmall, DomeRadius+domeSmall-1); ok {
				p.Domes, taken = append(p.Domes, c), append(taken, c)
			}
		}
		for range 2 {
			if c, ok := find(poolRadius, DomeRadius+poolRadius+2.5); ok {
				p.Pools, taken = append(p.Pools, c), append(taken, c)
			}
		}
	}
}

// In says whether a point is in the meadow.
func (p *Plan) In(x, z float64) bool {
	return len(p.Hexes) > 0 && slices.Contains(p.Hexes, p.grid.At(x, z))
}

// Inside is how far a point of the meadow is from its border.
func (p *Plan) Inside(x, z float64) float64 {
	d := math.Inf(1)
	for _, h := range p.outside {
		d = min(d, p.grid.Outside(h, x, z))
	}
	return d
}

// SiteDist is how far a point is outside the edge of the nearest site,
// landmark, side dome or pool, below 0 inside one.
func (p *Plan) SiteDist(x, z float64) float64 {
	d := math.Inf(1)
	for _, s := range p.Sites {
		r := s.Radius
		switch s.Role {
		case Conservatory:
			r = DomeRadius + 1
		case Arena:
			r += 4 // the standing stones
		}
		d = min(d, math.Hypot(x-s.X, z-s.Z)-r)
	}
	for _, m := range p.Marks {
		d = min(d, math.Hypot(x-m.X, z-m.Z)-m.Radius)
	}
	for _, r := range slices.Concat(p.Domes, p.Pools) {
		d = min(d, math.Hypot(x-r.X, z-r.Z)-r.Radius-1)
	}
	return d
}

// WalkDist is how far a point is from the middle line of the nearest trail,
// with the trail and where on it that is.
func (p *Plan) WalkDist(x, z float64) (dist float64, w int, along, side float64) {
	dist, w = math.Inf(1), -1
	for i := range p.Walks {
		if d, s, o := p.Walks[i].Near(x, z); d < dist {
			dist, w, along, side = d, i, s, o
		}
	}
	return dist, w, along, side
}

// mid is how far a point is from the middle line of the nearest stream, and
// how far from the nearer of that stream's ends. A point far from every
// stream gets only a distance that is far.
func (p *Plan) mid(x, z float64) (dist, end float64) {
	const far = 24.0
	dist, end = far, far
	for i := range p.Streams {
		s := &p.Streams[i]
		if x < s.x0-far || x > s.x1+far || z < s.z0-far || z > s.z1+far {
			continue
		}
		for k := 1; k < len(s.Points); k++ {
			a, b := s.Points[k-1], s.Points[k]
			ux, uz := b[0]-a[0], b[1]-a[1]
			t := min(max(((x-a[0])*ux+(z-a[1])*uz)/(ux*ux+uz*uz), 0), 1)
			dist = min(dist, math.Hypot(x-a[0]-ux*t, z-a[1]-uz*t))
		}
		a, b := s.Points[0], s.Points[len(s.Points)-1]
		end = min(end, math.Hypot(x-a[0], z-a[1]), math.Hypot(x-b[0], z-b[1]))
	}
	return dist, end
}

// StreamDist is how far a point is outside a stream's water, below 0 in it.
// Far from every stream it is only a distance that is far.
func (p *Plan) StreamDist(x, z float64) float64 {
	dist, end := p.mid(x, z)
	half := StreamWidth/2 + 0.9*(zoneplan.Noise(x/5, z/5, p.seed+25)-0.5)
	return min(dist-half, end-pondRadius)
}

// Wet is what a column of the meadow is.
type Wet uint8

// What a column is.
const (
	Dry   Wet = iota // clover
	Water            // a stream or a reflecting pool, one block deep over its bed
	Trail            // a trail's bare earth
	Step             // a stepping stone where a trail crosses a stream
)

// Column is the meadow's ground at one column.
type Column struct {
	Ground int // solid blocks
	Is     Wet
	Blend  float64 // how much of the ground is the meadow's
	Pool   bool    // the water is a reflecting pool's
	// Hill is how high over the flat ground the cellar's hill is here.
	Hill float64
}

// blend is how much of the ground is the meadow's: 0 at its border, 1 from
// edge blocks inside it, and 1 at every site and stream, however near the
// border it lies.
func (p *Plan) blend(x, z float64) float64 {
	near := min(p.SiteDist(x, z), p.StreamDist(x, z))
	return max(zoneplan.Smooth(0, edge, p.Inside(x, z)), (1-zoneplan.Smooth(3, 15, near))*zoneplan.Smooth(0, 6, p.Inside(x, z)))
}

// trail is the height of a trail at a point of its middle line: level
// through the meadow, and at the border the land's own height.
func (p *Plan) trail(w Walk, s float64) float64 {
	sum, n := 0.0, 0.0
	for k := -6.0; k <= 6; k += 2 {
		x, z := w.At(min(max(s+k, 0), w.Length))
		sum, n = sum+p.natural(x, z), n+1
	}
	x, z := w.At(s)
	// Right at the border it is the land's own ground, not the average.
	own := p.natural(x, z)
	in := p.Inside(x, z)
	level := own + (sum/n-own)*zoneplan.Smooth(0, 8, in)
	// Out of a neighbour's pond it climbs, a step in two blocks.
	level = max(level, min(p.low, own+in/2))
	return level + (float64(p.Base)-level)*p.blend(x, z)
}

// At works out the column that holds the point (x, z), which must be in the
// meadow.
func (p *Plan) At(x, z float64) Column {
	base := float64(p.Base)
	stream, inside := p.StreamDist(x, z), p.Inside(x, z)
	for _, o := range p.Pools {
		if d := math.Hypot(x-o.X, z-o.Z) - o.Radius; d < 0 {
			return Column{Ground: p.Base - 1, Is: Water, Pool: true, Blend: 1}
		}
	}
	site := p.SiteDist(x, z)
	t := p.blend(x, z)
	dist, w, along, _ := p.WalkDist(x, z)
	c := Column{Blend: t}
	free := min(site, stream, dist-WalkHalf)
	height := base + hills*zoneplan.Smooth(0.45, 0.85, zoneplan.Noise(x/17, z/17, p.seed+26))*zoneplan.Smooth(2, 13, free)
	for _, m := range p.Marks {
		if m.Role != Cellar {
			continue
		}
		dx, dz := x-m.X, z-m.Z
		f, side := dx*float64(m.DX)+dz*float64(m.DZ), math.Abs(dx*float64(m.DZ)-dz*float64(m.DX))
		if d := math.Hypot(dx, dz) / (m.Radius + 1); d < 1 && !(f > 2 && side < 4.5) {
			c.Hill = hillHeight * (1 - zoneplan.Smooth(0.25, 1, d))
		}
	}
	ground := height
	if t < 1 {
		own := p.natural(x, z)
		ground = own + (height-own)*t
	}
	if w >= 0 && dist < WalkHalf+trailEase {
		level := p.trail(p.Walks[w], along)
		ground = level + (ground-level)*zoneplan.Smooth(WalkHalf, WalkHalf+trailEase, dist)
		if dist <= WalkHalf-0.7*zoneplan.Hash(int(math.Floor(x)), int(math.Floor(z)), p.seed+27) && site > 0 {
			c.Is = Trail
		}
	}
	switch {
	case stream < 0 && inside > 4:
		c.Ground = p.Base - 1
		middle, _ := p.mid(x, z)
		if dist <= WalkHalf && middle > 1.1 {
			// Stepping stones, with a gap in the middle for the ducks.
			c.Ground, c.Is = p.Base, Step
		} else {
			c.Is = Water
		}
		return c
	case stream < 1.8 && inside > 2:
		c.Ground = p.Base // the bank holds the water in
		return c
	}
	c.Ground = int(ground + c.Hill + 0.01)
	return c
}
