// Package bog lays out the Bubbling Bog (#567): where its islands, its
// boardwalks and its encounters are, and how high its ground is. It is
// worked out from a seed and the hexagons the zone "bubbling_bog" has, and
// from nothing else, so the server, the client and a test get the same bog.
// Package worldgen turns it into blocks.
//
// It does not use the graphics library.
package bog

import (
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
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

// Site is one place for an encounter: walkable ground, open to the sky.
type Site = zoneplan.Site

// Walk is one boardwalk: a line from A to B that sways to each side.
type Walk = zoneplan.Walk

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
	// rampStart is how far along a walk from outside the bog its border is.
	rampStart = 3.0
)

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

	// ramps gives how far along each way in its even slope ends. The ways in
	// are the last of Walks.
	ramps []float64

	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex // the hexagons round the bog
	natural func(x, z float64) float64
	water   float64 // the height of the ponds beside it
}

// The heights of the bog's ground over Plan.Base.
const (
	Mud    = 1
	Island = 2
	Deck   = 3
)

// New lays out a bog on the hexagons. open says which hexagons beside it a
// player may stand in: a boardwalk comes in from each. more says which others
// are open too, or is nil: theirs come after, and change neither the sites, nor
// the bog's height, nor where the first come in. natural is the height
// of the land with no bog, water that of its ponds, and lowest the least height of the pools' beds.
func New(seed uint32, g hexgrid.Grid, hexes []hexgrid.Hex, open, more func(hexgrid.Hex) bool, natural func(x, z float64) float64, water, lowest int) *Plan {
	p := &Plan{Hexes: hexes, seed: seed, grid: g, natural: natural, water: float64(water)}
	if len(hexes) == 0 {
		return p
	}
	doors, outside := zoneplan.Doors(hexes, open)
	p.outside = outside
	// The pools lie at the height the land has where the bog is entered, or
	// round the whole border when nothing opens to it yet.
	p.Base = max(lowest, int(zoneplan.Level(g, hexes, doors, natural))-Island)
	p.place(doors)
	var stops [][2]float64
	for _, s := range slices.Concat(p.Sites, p.Ruin) {
		stops = append(stops, [2]float64{s.X, s.Z})
	}
	if more != nil {
		later, _ := zoneplan.Doors(hexes, more)
		doors = slices.Concat(doors, later)
	}
	p.Walks = zoneplan.Join(g, seed, stops, doors, len(hexes), walkSway, natural, float64(p.Base+Deck))
	for _, w := range p.Walks[len(p.Walks)-len(doors):] {
		// It is level from the first site on, or from the bog's own height.
		s := rampStart + 1
		for x, z := w.At(s); s < w.Length && p.SiteDist(x, z) > 1 && p.blend(x, z) < 1; x, z = w.At(s) {
			s++
		}
		p.ramps = append(p.ramps, s)
	}
	return p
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
			mx, mz := zoneplan.Middle(p.grid, e[0], e[1])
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
		turn := 2 * math.Pi * zoneplan.Hash(h.Q, h.R, p.seed+1)
		for k, role := range roles {
			a := turn + 2*math.Pi*(float64(k)+0.16*(zoneplan.Hash(h.Q*8+k, h.R, p.seed+2)-0.5))/float64(len(roles))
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
func (p *Plan) blend(x, z float64) float64 { return zoneplan.Smooth(0, edge, p.Inside(x, z)) }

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
		if d, s, o := p.Walks[i].Near(x, z); d < dist {
			dist, w, along, side = d, i, s, o
		}
	}
	return dist, w, along, side
}

// trail is the height of a boardwalk's top at a point of its middle line:
// level through the bog, and at the border the land's own height. A way in goes
// from the one to the other in an even slope, which ends at a site that lies
// near the border. Over a pond it begins level with the water. slopes says that
// it is a way in and not level yet.
func (p *Plan) trail(i int, s float64) (height float64, slopes bool) {
	w := p.Walks[i]
	if k := i - (len(p.Walks) - len(p.ramps)); k >= 0 {
		end, own := p.ramps[k], max(p.natural(w.At(rampStart)), p.water)
		return own + (float64(p.Base+Deck)-own)*min(max((s-rampStart)/(end-rampStart), 0), 1), s < end
	}
	sum, n := 0.0, 0.0
	for k := -6.0; k <= 6; k += 2 {
		x, z := w.At(min(max(s+k, 0), w.Length))
		sum, n = sum+p.natural(x, z), n+1
	}
	x, z := w.At(s)
	t := p.blend(x, z)
	// Right at the border it is the land's own ground, not the average.
	own := p.natural(x, z)
	level := own + (sum/n-own)*zoneplan.Smooth(0, 8, p.Inside(x, z))
	return level + (float64(p.Base+Deck)-level)*t, false
}

// At works out the column that holds the point (x, z), which must be in the
// bog.
func (p *Plan) At(x, z float64) Column {
	site := p.SiteDist(x, z)
	if site <= 0 {
		return Column{Ground: p.Base + Island, Blend: 1, Isle: shore - site}
	}
	// An island is whole bog, however near the border it lies.
	t := max(p.blend(x, z), 1-zoneplan.Smooth(shore+2, shore+16, site))
	wobble := 3 * (zoneplan.Noise(x/9, z/9, p.seed+5) - 0.5)
	isle := shore + wobble - site
	// Small islets between the islands.
	islet := 9 * (zoneplan.Noise(x/19, z/19, p.seed+6) - 0.66)
	isle = max(isle, islet)
	c := Column{Blend: t, Isle: isle}
	pools := zoneplan.Noise(x/15, z/15, p.seed+7)*0.7 + zoneplan.Noise(x/6, z/6, p.seed+8)*0.3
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
		rock = 16 * (zoneplan.Noise(x/7, z/7, p.seed+9) - 0.7) * zoneplan.Smooth(3, 7, min(d, dist))
		if rock > 0.8 {
			height, c.Is = float64(p.Base+Mud)+rock+1.5*zoneplan.Hash(int(x)/2, int(z)/2, p.seed+10), Outcrop
		}
	}
	ground := height
	if t < 1 {
		own := p.natural(x, z)
		ground = own + (height-own)*t
	}
	if w >= 0 && dist < WalkHalf+trailEase {
		level, slopes := p.trail(w, along)
		if t < 1 || slopes && c.Is != Pool {
			// The slope at the border is eased to the walk, a block under it.
			ground = level - t + (ground-level+t)*zoneplan.Smooth(WalkHalf, WalkHalf+trailEase, dist)
		}
		if dist <= WalkHalf {
			c.Along, c.Side = along, side
			if isle < 2.6 || t < 1 || slopes {
				c.Deck = int(level + 0.01)
				ground = min(ground, level-1)
				if slopes && c.Is == Pool && c.Deck-1 <= int(ground+0.01) {
					c.Is = Dry // the boards of a low slope lie in the pool, not over it
				}
			}
		}
	}
	c.Ground = int(ground + 0.01)
	if c.Deck > 0 && c.Deck <= c.Ground {
		c.Ground = c.Deck - 1
	}
	return c
}

// Hash gives a repeatable number from 0 to 1 for a place.
func Hash(x, y int, seed uint32) float64 { return zoneplan.Hash(x, y, seed) }
