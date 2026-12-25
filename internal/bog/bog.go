// Package bog lays out the Bubbling Bog (#567): where its islands, its
// boardwalks and its encounters are, and how high its ground is. It is
// worked out from a seed and the hexagons the zone "bubbling_bog" has, and
// from nothing else, so the server, the client and a test get the same bog.
// Package worldgen turns it into blocks.
//
// It does not use the graphics library.
package bog

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
)

// ZoneID is the id of the bog's zone in data/world/zones.json.
const ZoneID = "bubbling_bog"

// MaxHexes is the most hexagons a bog has: as many as a zone may.
const MaxHexes = 3

// The parts a Site can play.
const (
	Pocket = "pocket" // a pack of small creatures
	Roam   = "roam"   // where one big creature walks about
	Arena  = "arena"  // the mini-boss's clearing
)

// Site is one place for an encounter, as plain data: its middle and its
// radius in blocks. All of it is walkable ground, open to the sky.
type Site struct {
	ID, Role     string
	X, Z, Radius float64
}

// The sizes of the bog, in blocks. They are tuning values (docs/bog.md).
const (
	arenaRadius  = 16.0
	pocketRadius = 9.0
	roamRadius   = 12.0
	// ringRadius is how far the outer sites of a hexagon are from its
	// middle.
	ringRadius = 48.0
	// WalkHalf is half the width of a boardwalk: it is 4 blocks, 2 m, wide.
	WalkHalf = 2.0
	walkSway = 4.0
	// edge is how far inside the bog's border its ground has left the
	// neighbours' land behind.
	edge = 34.0
	// shore is how far an island's ground reaches past its site.
	shore = 4.0
	// trailEase is how far beside a boardwalk the slope at the border is
	// eased to it.
	trailEase = 9.0
)

// Walk is one boardwalk: a line from A to B that sways to each side.
type Walk struct {
	AX, AZ, BX, BZ float64
	Length, sway   float64
}

// At is the point s blocks along the walk.
func (w Walk) At(s float64) (x, z float64) {
	ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
	side := w.sway * math.Sin(2*math.Pi*s/w.Length)
	return w.AX + ux*s + uz*side, w.AZ + uz*s - ux*side
}

// near gives how far a point is from the walk's middle line, and how far
// along the walk that is.
func (w Walk) near(x, z float64) (dist, s, side float64) {
	ux, uz := (w.BX-w.AX)/w.Length, (w.BZ-w.AZ)/w.Length
	s = min(max((x-w.AX)*ux+(z-w.AZ)*uz, 0), w.Length)
	px, pz := w.At(s)
	dx, dz := x-px, z-pz
	return math.Hypot(dx, dz), s, dx*uz - dz*ux
}

// Plan is a bog laid out. It is never changed after New.
type Plan struct {
	Hexes []hexgrid.Hex
	Sites []Site
	Walks []Walk
	// Ruin lists the quiet places with a mossy ruin and no encounter.
	Ruin []Site
	// Base is the height of the pools' beds: the number of solid blocks
	// under a pool. The mud is one block higher, level with the pools'
	// surface, an island two, and a boardwalk three.
	Base int

	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex // the hexagons round the bog
	natural func(x, z float64) float64
}

// The heights of the bog's ground over Plan.Base.
const (
	Mud    = 1
	Island = 2
	Deck   = 3
)

// New lays out a bog on the hexagons. open says which hexagons beside it a
// player may stand in: a boardwalk comes in from each. natural is the height
// of the land with no bog, and lowest the least height of the pools' beds.
func New(seed uint32, g hexgrid.Grid, hexes []hexgrid.Hex, open func(hexgrid.Hex) bool, natural func(x, z float64) float64, lowest int) *Plan {
	p := &Plan{Hexes: hexes, seed: seed, grid: g, natural: natural}
	if len(hexes) == 0 {
		return p
	}
	var doors [][2]hexgrid.Hex
	for _, h := range hexes {
		for _, n := range h.Neighbours() {
			if slices.Contains(hexes, n) {
				continue
			}
			if !slices.Contains(p.outside, n) {
				p.outside = append(p.outside, n)
			}
			if open(n) {
				doors = append(doors, [2]hexgrid.Hex{h, n})
			}
		}
	}
	// The pools lie at the height the land has where the bog is entered, or
	// round the whole border when nothing opens to it yet.
	sum, n := 0.0, 0.0
	for _, h := range hexes {
		for _, o := range h.Neighbours() {
			if slices.Contains(hexes, o) || len(doors) > 0 && !open(o) {
				continue
			}
			mx, mz := middle(g, h, o)
			sum, n = sum+natural(mx, mz), n+1
		}
	}
	if n == 0 {
		n = 1
	}
	p.Base = max(lowest, int(sum/n)-Island)
	p.place(doors)
	p.join(doors)
	return p
}

// middle is the middle of the side two neighbours share.
func middle(g hexgrid.Grid, a, b hexgrid.Hex) (x, z float64) {
	ax, az := g.Centre(a)
	bx, bz := g.Centre(b)
	return (ax + bx) / 2, (az + bz) / 2
}

// place chooses the sites: the arena in the hexagon farthest from the ways
// in, and pockets, a roaming ground and a ruin spread round each hexagon's
// middle with room to breathe between them.
func (p *Plan) place(doors [][2]hexgrid.Hex) {
	den, far := 0, -1.0
	for i, h := range p.Hexes {
		x, z := p.grid.Centre(h)
		d := math.Inf(1)
		for _, e := range doors {
			mx, mz := middle(p.grid, e[0], e[1])
			d = min(d, math.Hypot(mx-x, mz-z))
		}
		if math.IsInf(d, 1) {
			d = float64(i)
		}
		if d > far+1e-6 {
			den, far = i, d
		}
	}
	add := func(role string, i int, x, z, r float64) {
		n := 1
		for _, s := range p.Sites {
			if s.Role == role {
				n++
			}
		}
		p.Sites = append(p.Sites, Site{ID: fmt.Sprintf("bog_%s_%d", role, n), Role: role, X: x, Z: z, Radius: r})
	}
	for i, h := range p.Hexes {
		cx, cz := p.grid.Centre(h)
		roles := []string{Pocket, Roam, Pocket, "", Pocket}
		if i == den {
			add(Arena, i, cx, cz, arenaRadius)
			roles = []string{Pocket, Roam, Pocket, ""}
		} else {
			add(Pocket, i, cx, cz, pocketRadius)
		}
		turn := 2 * math.Pi * hash(h.Q, h.R, p.seed+1)
		for k, role := range roles {
			a := turn + 2*math.Pi*(float64(k)+0.16*(hash(h.Q*8+k, h.R, p.seed+2)-0.5))/float64(len(roles))
			x, z := cx+ringRadius*math.Cos(a), cz+ringRadius*math.Sin(a)
			switch role {
			case Pocket:
				add(Pocket, i, x, z, pocketRadius)
			case Roam:
				add(Roam, i, x, z, roamRadius)
			default:
				p.Ruin = append(p.Ruin, Site{ID: fmt.Sprintf("bog_ruin_%d", len(p.Ruin)+1), Role: "ruin", X: x, Z: z, Radius: 7})
			}
		}
	}
}

// join lays the boardwalks: the shortest set that reaches every site, ruin
// and way in, and a few more that close loops, so nobody has to turn back.
func (p *Plan) join(doors [][2]hexgrid.Hex) {
	type stop struct{ x, z float64 }
	var stops []stop
	for _, s := range slices.Concat(p.Sites, p.Ruin) {
		stops = append(stops, stop{s.X, s.Z})
	}
	inner := len(stops)
	type link struct {
		a, b int
		d    float64
	}
	var links []link
	for a := range stops {
		for b := a + 1; b < len(stops); b++ {
			links = append(links, link{a, b, math.Hypot(stops[a].x-stops[b].x, stops[a].z-stops[b].z)})
		}
	}
	slices.SortStableFunc(links, func(a, b link) int { return cmp.Compare(a.d, b.d) })
	group := make([]int, len(stops))
	for i := range group {
		group[i] = i
	}
	clear := func(l link) bool { // passes no other site on its way
		for i, s := range stops[:inner] {
			if i == l.a || i == l.b {
				continue
			}
			w := Walk{AX: stops[l.a].x, AZ: stops[l.a].z, BX: stops[l.b].x, BZ: stops[l.b].z, Length: l.d}
			if d, _, _ := w.near(s.x, s.z); d < 18 {
				return false
			}
		}
		return true
	}
	walk := func(a, b stop, sway float64) {
		p.Walks = append(p.Walks, Walk{AX: a.x, AZ: a.z, BX: b.x, BZ: b.z, Length: math.Hypot(a.x-b.x, a.z-b.z), sway: sway})
	}
	sway := func(i int) float64 { return math.Copysign(walkSway, hash(i, len(stops), p.seed+3)-0.5) }
	loops := len(p.Hexes)
	var left []link
	for i, l := range links {
		if group[l.a] == group[l.b] {
			left = append(left, l)
			continue
		}
		old := group[l.a]
		for k := range group {
			if group[k] == old {
				group[k] = group[l.b]
			}
		}
		walk(stops[l.a], stops[l.b], sway(i))
	}
	for i, l := range left {
		if loops > 0 && l.d < 75 && clear(l) {
			walk(stops[l.a], stops[l.b], sway(i+len(links)))
			loops--
		}
	}
	for _, e := range doors {
		// It comes in where the land beside the bog is nearest to the bog's
		// own height, straight, to the nearest site.
		a, b := p.side(e[0], e[1])
		best, at := math.Inf(1), stop{}
		for k := 3; k <= 7; k++ {
			t := float64(k) / 10
			x, z := a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t
			if off := math.Abs(p.natural(x, z)-float64(p.Base+Deck)) + math.Abs(t-0.5); off < best {
				best, at = off, stop{x, z}
			}
		}
		to, d := stops[0], math.Inf(1)
		for _, s := range stops[:inner] {
			if n := math.Hypot(s.x-at.x, s.z-at.z); n < d {
				to, d = s, n
			}
		}
		// It starts a little outside, so it is whole at the border.
		cx, cz := p.grid.Centre(e[0])
		ox, oz := p.grid.Centre(e[1])
		n := math.Hypot(ox-cx, oz-cz)
		walk(stop{at.x + (ox-cx)/n*3, at.z + (oz-cz)/n*3}, to, 0)
	}
}

// side gives the two ends of the side between two neighbours.
func (p *Plan) side(in, out hexgrid.Hex) (a, b [2]float64) {
	mx, mz := middle(p.grid, in, out)
	c := p.grid.Corners(in)
	slices.SortFunc(c[:], func(a, b [2]float64) int {
		return cmp.Compare(math.Hypot(a[0]-mx, a[1]-mz), math.Hypot(b[0]-mx, b[1]-mz))
	})
	return c[0], c[1]
}

// In says whether a point is in the bog.
func (p *Plan) In(x, z float64) bool {
	return len(p.Hexes) > 0 && slices.Contains(p.Hexes, p.grid.At(x, z))
}

// Inside is how far a point of the bog is from its border.
func (p *Plan) Inside(x, z float64) float64 {
	d := math.Inf(1)
	for _, h := range p.outside {
		d = min(d, p.grid.Outside(h, x, z))
	}
	return d
}

// blend is how much of the ground is the bog's, 0 at its border and 1 from
// edge blocks inside it.
func (p *Plan) blend(x, z float64) float64 { return smooth(0, edge, p.Inside(x, z)) }

// Wet is what a column of the bog has on its bed.
type Wet uint8

// What a column is.
const (
	Dry     Wet = iota // ground
	Pool               // a glowing pool, one block deep, over the ground
	Outcrop            // ground of bare swamp-slate
)

// Column is the bog's ground at one column.
type Column struct {
	Ground int // solid blocks, the deck not counted
	Is     Wet
	// Deck is the height of the top of a boardwalk over the ground, or 0:
	// its planks are at Deck-1. Along is how far along its walk the column
	// is, and Side how far it is to the side of the middle line.
	Deck        int
	Along, Side float64
	Blend       float64 // how much of the ground is the bog's
	Isle        float64 // how far inside an island it is, below 0 outside
}

// SiteDist is how far a point is outside the nearest site or ruin's edge,
// below 0 inside one.
func (p *Plan) SiteDist(x, z float64) float64 {
	d := math.Inf(1)
	for _, s := range p.Sites {
		d = min(d, math.Hypot(x-s.X, z-s.Z)-s.Radius)
	}
	for _, s := range p.Ruin {
		d = min(d, math.Hypot(x-s.X, z-s.Z)-s.Radius)
	}
	return d
}

// WalkDist is how far a point is from the middle line of the nearest
// boardwalk, with the walk and where on it that is.
func (p *Plan) WalkDist(x, z float64) (dist float64, w int, along, side float64) {
	dist, w = math.Inf(1), -1
	for i := range p.Walks {
		if d, s, o := p.Walks[i].near(x, z); d < dist {
			dist, w, along, side = d, i, s, o
		}
	}
	return dist, w, along, side
}

// trail is the height of a boardwalk's top at a point of its middle line:
// level through the bog, and at the border the land's own height.
func (p *Plan) trail(w Walk, s float64) float64 {
	sum, n := 0.0, 0.0
	for k := -6.0; k <= 6; k += 2 {
		x, z := w.At(min(max(s+k, 0), w.Length))
		sum, n = sum+p.natural(x, z), n+1
	}
	x, z := w.At(s)
	t := p.blend(x, z)
	// Right at the border it is the land's own ground, not the average.
	own := p.natural(x, z)
	level := own + (sum/n-own)*smooth(0, 8, p.Inside(x, z))
	return level + (float64(p.Base+Deck)-level)*t
}

// At works out the column that holds the point (x, z), which must be in the
// bog.
func (p *Plan) At(x, z float64) Column {
	site := p.SiteDist(x, z)
	if site <= 0 {
		return Column{Ground: p.Base + Island, Blend: 1, Isle: shore - site}
	}
	// An island is whole bog, however near the border it lies.
	t := max(p.blend(x, z), 1-smooth(shore+2, shore+16, site))
	wobble := 3 * (noise(x/9, z/9, p.seed+5) - 0.5)
	isle := shore + wobble - site
	// Small islets between the islands.
	islet := 9 * (noise(x/19, z/19, p.seed+6) - 0.66)
	isle = max(isle, islet)
	c := Column{Blend: t, Isle: isle}
	pools := noise(x/15, z/15, p.seed+7)*0.7 + noise(x/6, z/6, p.seed+8)*0.3
	height := float64(p.Base + Mud)
	dist, w, along, side := p.WalkDist(x, z)
	rock := 0.0
	switch {
	case isle > 1.6:
		height = float64(p.Base + Island)
	case isle < -0.4 && pools > 0.42 && t >= 1:
		height, c.Is = float64(p.Base), Pool
	}
	if d := site; d > 3 && dist > WalkHalf+3 && t > 0.7 {
		// Swamp-slate stands out of the mud in broken steps.
		rock = 16 * (noise(x/7, z/7, p.seed+9) - 0.7) * smooth(3, 7, min(d, dist))
		if rock > 0.8 {
			height, c.Is = float64(p.Base+Mud)+rock+1.5*hash(int(x)/2, int(z)/2, p.seed+10), Outcrop
		}
	}
	ground := height
	if t < 1 {
		own := p.natural(x, z)
		ground = own + (height-own)*t
	}
	if w >= 0 && dist < WalkHalf+trailEase {
		level := p.trail(p.Walks[w], along)
		if t < 1 {
			// The slope at the border is eased to the walk, a block under it.
			ground = level - t + (ground-level+t)*smooth(WalkHalf, WalkHalf+trailEase, dist)
		}
		if dist <= WalkHalf {
			c.Along, c.Side = along, side
			if isle < 2.6 || t < 1 {
				c.Deck = int(level + 0.01)
				ground = min(ground, level-1)
			}
		}
	}
	c.Ground = int(ground + 0.01)
	if c.Deck > 0 && c.Deck <= c.Ground {
		c.Ground = c.Deck - 1
	}
	return c
}

func smooth(e0, e1, x float64) float64 {
	t := min(max((x-e0)/(e1-e0), 0), 1)
	return t * t * (3 - 2*t)
}

// Hash gives a number in [0, 1) from two whole numbers and a seed.
func Hash(x, y int, seed uint32) float64 { return hash(x, y, seed) }

func hash(x, y int, seed uint32) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + (seed+0xB06)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float64(n&0xffffff) / 16777216
}

func noise(x, y float64, seed uint32) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	fx, fy := smooth(0, 1, x-xi), smooth(0, 1, y-yi)
	ix, iy := int(xi), int(yi)
	a, b := hash(ix, iy, seed), hash(ix+1, iy, seed)
	c, d := hash(ix, iy+1, seed), hash(ix+1, iy+1, seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy
}
