// Package mountain lays out Dragon's Mountain Keep (#578, docs/mountain.md):
// where its encounters, its ways and its landmarks are, and how high every
// column of its ground is. It is worked out from a seed and the hexagon the
// zone has, and from nothing else, so the server, the client and a test get
// the same mountain. Package worldgen turns it into blocks.
//
// It is not the Heart's Keep: that is package keep.
//
// It does not use the graphics library.
package mountain

import (
	"container/heap"
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// ZoneID is the id of the mountain's zone in data/world/zones.json.
const ZoneID = "dragons_mountain_keep"

// MaxHexes is the most hexagons the mountain has. It is laid out for one,
// with the way in on its south side.
const MaxHexes = 1

// The parts a Site can play.
const (
	Bridge = "bridge" // on the bridge, over the chasm
	Vent   = "vent"   // the ground among ember vents
	Wall   = "wall"   // the terrace under the peaks
	Court  = "court"  // the keep's courtyard
	Pocket = "pocket" // the chasm's floor, on both sides of the bridge
)

// The things a Prop can be.
const (
	Cone    = "cone"    // a small ember vent
	Crater  = "crater"  // the great vent, on the highest peak
	Brazier = "brazier" // a fire bowl on a post
	Perch   = "perch"   // a stone gargoyle on its block
)

// Site is one place for an encounter: flat ground, clear and open to the sky.
type Site = zoneplan.Site

// Walk is one straight stretch of a way, with its height at each end.
type Walk struct {
	zoneplan.Walk
	AY, BY float64
	Half   float64 // half its width
}

// Prop is one thing that stands beside the ways. High is how far it stands
// over the ground there.
type Prop struct {
	Role               string
	X, Z, Radius, High float64
	DX, DZ             int // where a perch's gargoyle looks
}

// The sizes of the mountain, in blocks. They are tuning values
// (docs/mountain.md). A place is given as (u, v): u to the east and v to the
// south of the hexagon's middle.
const (
	siteRadius  = 9.0
	courtRadius = 14.0
	// The later sites (#549) are smaller, so that they are as far from the
	// others as those are from each other: the chasm's, and the two high
	// vents'.
	chasmRadius = 6.5
	highRadius  = 5.0

	// The bridge runs from BridgeSouth to BridgeNorth, and is widest round
	// the encounter at BridgeMiddle.
	BridgeSouth  = 58.0
	BridgeMiddle = 36.0
	BridgeNorth  = 15.0
	bridgeHalf   = 4.5
	bridgeWide   = 11.0

	// CourtHalf is half the width of the courtyard, and CourtNorth its far
	// side. Its front, with the gate, is at FrontNorth to FrontSouth.
	CourtHalf  = 20.0
	CourtNorth = -35.0
	FrontNorth = 3.0
	FrontSouth = 9.0
	// SideGate is where the courtyard's side gates are.
	SideGate = -10.0

	// Throat is how far up a small vent its embers lie, of its height.
	Throat = 0.8

	// SummitGate is where the shut doors of the summit stand.
	SummitGate = -62.0

	// The heights: the chasm's floor, the ground before the bridge, the
	// bridge's top, the courtyard, the vents' ground and the summit.
	landingRise = 6.0  // over the land at the way in
	landingLow  = 9.0  // at least so far over the lowest ground
	chasmDeep   = 16.0 // under the landing
	bridgeRise  = 6.0
	courtRise   = 12.0
	ventDrop    = 4.0 // under the courtyard
	summitRise  = 12.0
	highRise    = 8.0 // the west vent's ground, over the other vents'

	// verge is the level ground kept beside a way before the rock begins.
	verge = 1.6
	// sheer is the least height of the rock over the ground at its foot: a
	// keeper's jump clears 2 blocks.
	sheer = 3.0
	// edge is how far inside the border the rock reaches its height.
	edge = 12.0
)

// peak is one summit of the rock: its foot is r blocks wide and its top
// stands high over the summit gate's ground.
type peak struct{ u, v, high, r float64 }

var peaks = []peak{
	{-37, -46, 58, 32}, // the highest, between the two high vents, with the crater
	{-17, -66, 44, 20},
	{17, -67, 38, 18},
	{45, -62, 30, 17},
	{66, -26, 16, 18},
	{-63, -8, 20, 20},
	{-58, 33, 2, 20},
	{66, 20, 0, 14},
}

// crater is the highest peak's: how wide its mouth is.
const craterRadius = 4.5

// place is flat ground: a disc, or with w and h a rectangle of that half
// width and half depth.
type place struct {
	x, z, r, w, h, y float64
	is               uint8
}

func (a place) dist(x, z float64) float64 {
	if a.w > 0 {
		dx, dz := math.Abs(x-a.x)-a.w, math.Abs(z-a.z)-a.h
		return math.Hypot(max(dx, 0), max(dz, 0)) + min(max(dx, dz), 0)
	}
	return math.Hypot(x-a.x, z-a.z) - a.r
}

// Plan is the mountain laid out. It is never changed after New.
type Plan struct {
	Hexes []hexgrid.Hex
	Sites []Site
	Walks []Walk
	Props []Prop
	// X and Z are the hexagon's middle.
	X, Z float64
	// Chasm, Landing, Yard, Terrace and Summit are the heights of the flat
	// grounds, as the number of solid blocks under them: the chasm's floor,
	// the ground before the bridge, the courtyard, the vents' and the
	// summit's.
	Chasm, Landing, Yard, Terrace, Summit int

	seed    uint32
	grid    hexgrid.Grid
	outside []hexgrid.Hex
	low     float64
	natural func(x, z float64) float64
	flat    []place
	x0, z0  int
	wide    int
	cols    []Column
}

// New lays out the mountain on its hexagon. natural is the height of the
// land with no mountain, and lowest the least height of its ground. The way
// in is on the south side, whoever's land lies there.
func New(seed uint32, g hexgrid.Grid, hexes []hexgrid.Hex, natural func(x, z float64) float64, lowest int) *Plan {
	p := &Plan{Hexes: hexes, seed: seed, grid: g, low: float64(lowest), natural: natural}
	if len(hexes) == 0 {
		return p
	}
	h := hexes[0]
	x, z := g.Centre(h)
	p.X, p.Z = snap(x), snap(z)
	south := hexgrid.Hex{Q: h.Q, R: h.R + 1}
	doors, outside := zoneplan.Doors(hexes, func(o hexgrid.Hex) bool { return o == south })
	p.outside = outside
	door := max(zoneplan.Level(g, hexes, doors, natural), p.low)
	p.Landing = int(max(door+landingRise, p.low+landingLow))
	p.Chasm = max(p.Landing-chasmDeep, lowest)
	p.Yard = p.Landing + courtRise
	p.Terrace = p.Yard - ventDrop
	p.Summit = p.Yard + summitRise
	p.ways(door)
	p.columns()
	p.wayOut()
	p.stand()
	return p
}

// snap rounds a place or a height to a binary fraction of a block, as zoneplan
// does for what it compares. The last bit of a sum depends on the CPU, and the
// plan must be the same on each.
func snap(x float64) float64 { return math.Round(x*65536) / 65536 }

// ways lays the sites, the flat grounds and the walks between them.
func (p *Plan) ways(door float64) {
	site := func(id, role string, u, v, r float64) {
		p.Sites = append(p.Sites, Site{ID: id, Role: role, X: p.X + u, Z: p.Z + v, Radius: r})
	}
	site("mountain_bridge_1", Bridge, 0, BridgeMiddle, siteRadius)
	site("mountain_vent_1", Vent, 56, 4, siteRadius)
	site("mountain_vent_2", Vent, -56, 4, siteRadius)
	site("mountain_court_1", Court, 0, -17, courtRadius)
	site("mountain_wall_1", Wall, 43, -45, siteRadius)

	site("mountain_pocket_1", Pocket, 43.5, 48.5, chasmRadius)
	site("mountain_pocket_2", Pocket, -43.5, 48.5, chasmRadius)
	site("mountain_vent_3", Vent, -53.625, -36, highRadius)
	site("mountain_vent_4", Vent, -30.5, -64.375, highRadius)

	chasm, landing, yard, terrace, summit := float64(p.Chasm), float64(p.Landing), float64(p.Yard), float64(p.Terrace), float64(p.Summit)
	disc := func(u, v, r, y float64) { p.flat = append(p.flat, place{x: p.X + u, z: p.Z + v, r: r, y: y, is: Ash}) }
	box := func(u0, u1, v0, v1, y float64, is uint8) {
		p.flat = append(p.flat, place{x: p.X + (u0+u1)/2, z: p.Z + (v0+v1)/2, w: (u1 - u0) / 2, h: (v1 - v0) / 2, y: y, is: is})
	}
	disc(56, 4, 15, terrace)
	disc(-56, 4, 15, terrace)
	disc(43, -45, siteRadius+1.5, summit)
	disc(43.5, 48.5, chasmRadius+1, chasm)
	disc(-43.5, 48.5, chasmRadius+1, chasm)
	disc(-53.625, -36, highRadius+2.5, terrace+highRise)
	disc(-30.5, -64.375, highRadius+2.5, summit)
	box(-CourtHalf, CourtHalf, CourtNorth, BridgeNorth, yard, Paved)
	box(-12, 12, SummitGate+1, -53, summit, Paved)
	box(-8, 8, SummitGate-5, SummitGate+1, summit, Paved) // under the doors
	box(-44, 44, 18, 56, chasm, Ash)                      // the last: near counts on it

	walk := func(half, au, av, ay, bu, bv, by float64) {
		w := zoneplan.Walk{AX: p.X + au, AZ: p.Z + av, BX: p.X + bu, BZ: p.Z + bv}
		w.Length = math.Hypot(w.BX-w.AX, w.BZ-w.AZ)
		p.Walks = append(p.Walks, Walk{Walk: w, AY: snap(ay), BY: snap(by), Half: half})
	}
	side := p.grid.Across() / 2
	walk(3.5, 0, side+3, door, 0, BridgeSouth, landing) // it starts a little outside
	walk(bridgeHalf, 0, BridgeSouth, landing, 0, BridgeNorth, yard)
	walk(4, 0, BridgeNorth, yard, 0, -17, yard)
	walk(5, 0, -34, yard, 0, -53.5, summit)
	for _, s := range []float64{1, -1} {
		walk(2.5, s*4, -17, yard, s*19.5, SideGate, yard)
		walk(2.5, s*19.5, SideGate, yard, s*43, 0, terrace)
		turn := chasm + (terrace-chasm)*0.47 // the way out of the chasm
		walk(2.5, s*34, 42, chasm, s*51, 34, turn)
		walk(2.5, s*51, 34, turn, s*56, 15, terrace)
	}
	walk(3, 9, -56, summit, 36, -47, summit)
	walk(2.5, 46.5, -34.5, summit, 54, -9, terrace)
	// near counts on the order: a new way comes last.
	walk(2.5, -54.5, -9, terrace, -53.75, -30, terrace+highRise)
	walk(2.5, -10, -55.5, summit, -28.5, -58.5, summit)
}

// In says whether a point is on the mountain.
func (p *Plan) In(x, z float64) bool { return len(p.Hexes) > 0 && p.grid.At(x, z) == p.Hexes[0] }

// Inside is how far a point of the mountain is from its border.
func (p *Plan) Inside(x, z float64) float64 {
	d := math.Inf(1)
	for _, h := range p.outside {
		d = min(d, p.grid.Outside(h, x, z))
	}
	return d
}

// SiteDist is how far a point is outside the edge of the nearest site.
func (p *Plan) SiteDist(x, z float64) float64 {
	d := math.Inf(1)
	for _, s := range p.Sites {
		d = min(d, math.Hypot(x-s.X, z-s.Z)-s.Radius)
	}
	return d
}

// WalkDist is how far a point is outside the nearest way, below 0 on one,
// with the way and the height of it there.
func (p *Plan) WalkDist(x, z float64) (beside float64, w int, y float64) {
	beside, w = math.Inf(1), -1
	for i := range p.Walks {
		k := &p.Walks[i]
		if d, s, _ := k.Near(x, z); d-k.Half < beside {
			beside, w, y = d-k.Half, i, k.AY+(k.BY-k.AY)*s/k.Length
		}
	}
	return beside, w, y
}

// Deck gives the bridge's height at a point, and whether the point is on it.
func (p *Plan) Deck(x, z float64) (y int, on bool) {
	u, v := math.Abs(x-p.X), z-p.Z
	if v < BridgeNorth || v >= BridgeSouth || u > BridgeHalf(v) {
		return 0, false
	}
	return p.DeckAt(v), true
}

// BridgeHalf is half the width of the bridge's deck, v south of the middle.
func BridgeHalf(v float64) float64 {
	d := v - BridgeMiddle
	return max(bridgeHalf, math.Sqrt(max(bridgeWide*bridgeWide-d*d, 0)))
}

// DeckAt is the height of the bridge's deck: it climbs, is level round the
// encounter, and climbs again to the gate.
func (p *Plan) DeckAt(v float64) int {
	y := bridgeRise * (min(max((BridgeSouth-v)/10, 0), 1) + min(max((BridgeMiddle-12-v)/(BridgeMiddle-12-BridgeNorth), 0), 1))
	return p.Landing + int(y+0.01)
}

// The surfaces a Column can have.
const (
	Land  = iota // the land's own, at the border
	Ash          // open ground
	Path         // a trodden way
	Paved        // the bridge, the courtyard and the summit's stairs
	Rock         // the basalt of the cliffs
	Mouth        // the great vent's embers
)

// Column is the mountain's ground at one column.
type Column struct {
	Ground int // solid blocks; on the bridge, its deck's top
	// Floor is the ground under the bridge, and Ground elsewhere.
	Floor int
	Is    uint8
	Tone  float32 // each column of basalt has its own, 0 to 1
	Blend float32 // how much of the ground is the mountain's
}

// Height is the height of the ground at a point.
func (p *Plan) Height(x, z float64) float64 { return float64(p.At(x, z).Ground) }

// At gives the column that holds the point (x, z), which must be on the
// mountain.
func (p *Plan) At(x, z float64) Column {
	cx, cz := int(math.Floor(x))-p.x0, int(math.Floor(z))-p.z0
	if cx < 0 || cz < 0 || cx >= p.wide || cz >= len(p.cols)/max(p.wide, 1) {
		return Column{}
	}
	return p.cols[cz*p.wide+cx]
}

func (p *Plan) columns() {
	side, across := p.grid.Side, p.grid.Across()
	p.x0, p.z0 = int(math.Floor(p.X-side))-1, int(math.Floor(p.Z-across/2))-1
	p.wide = int(2*side) + 4
	deep := int(across) + 4
	p.cols = make([]Column, p.wide*deep)
	for cz := range deep {
		for cx := range p.wide {
			if x, z := float64(p.x0+cx)+0.5, float64(p.z0+cz)+0.5; p.In(x, z) {
				p.cols[cz*p.wide+cx] = p.column(x, z)
			}
		}
	}
}

// climb is the step a keeper can jump up.
const climb = 2

// wayOut raises the hollows of the rock, so that a keeper who gets into any
// of them can jump back to a way. It goes out from the ways, the lowest
// column first, and lifts each column to within a jump of the one before.
func (p *Plan) wayOut() {
	done := make([]bool, len(p.cols))
	var q queue
	for i := range p.cols {
		x, z := float64(p.x0+i%p.wide)+0.5, float64(p.z0+i/p.wide)+0.5
		if c := &p.cols[i]; c.Ground > 0 {
			if d, _, _ := p.WalkDist(x, z); d <= 0 && c.Floor == c.Ground {
				done[i] = true
				q = append(q, spot{c.Floor, i})
			}
		}
	}
	heap.Init(&q)
	for len(q) > 0 {
		at := heap.Pop(&q).(spot)
		for _, n := range [4]int{at.i - 1, at.i + 1, at.i - p.wide, at.i + p.wide} {
			if n < 0 || n >= len(p.cols) || done[n] || p.cols[n].Ground == 0 {
				continue
			}
			done[n] = true
			c := &p.cols[n]
			if y := at.y - climb; y > c.Floor {
				if c.Ground == c.Floor {
					c.Ground = y
				}
				c.Floor = min(y, c.Ground)
			}
			heap.Push(&q, spot{c.Floor, n})
		}
	}
}

// spot is a column for wayOut, and queue gives the lowest first.
type spot struct{ y, i int }
type queue []spot

func (q queue) Len() int { return len(q) }
func (q queue) Less(a, b int) bool {
	return q[a].y < q[b].y || q[a].y == q[b].y && q[a].i < q[b].i
}
func (q queue) Swap(a, b int) { q[a], q[b] = q[b], q[a] }
func (q *queue) Push(v any)   { *q = append(*q, v.(spot)) }
func (q *queue) Pop() any {
	v := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return v
}

// near is the nearest flat ground or way: how far outside it a point is, how
// high it is there, and what it is made of. A way counts before the ground
// it crosses.
func (p *Plan) near(x, z float64) (free, y float64, is uint8) {
	free = math.Inf(1)
	chasm := len(p.flat) - 1
	for _, a := range p.flat[:chasm] {
		d := a.dist(x, z)
		if d < free && free > 0 {
			free, y, is = d, a.y, a.is
		}
	}
	on := false
	for i := range p.Walks {
		if i == 1 { // the bridge is over the ground, not on it
			continue
		}
		w := &p.Walks[i]
		d, s, _ := w.Near(x, z)
		// Leave a level turn where the two halves of each chasm ramp overlap.
		switch i {
		case 6, 10:
			s = min(w.Length, s*w.Length/(w.Length-1.6))
		case 7, 11:
			s = max(0, (s-1.6)*w.Length/(w.Length-1.6))
		}
		if d -= w.Half; d < free && free > 0 || d <= 0 && !on {
			on = d <= 0
			if i == 3 || free <= 0 && is == Paved {
				is = Paved
			} else {
				is = Path
			}
			free, y = d, w.AY+(w.BY-w.AY)*s/w.Length
		}
	}
	if a := p.flat[chasm]; free > 0 { // the chasm's floor gives way to all else
		if d := a.dist(x, z); d < free {
			free, y, is = d, a.y, Ash
		}
	}
	return free, y, is
}

// column works out one column.
func (p *Plan) column(x, z float64) Column {
	own, in := p.natural(x, z), p.Inside(x, z)
	u, v := x-p.X, z-p.Z
	c := Column{Blend: float32(zoneplan.Smooth(1, 9, in))}
	set := func(y float64, is uint8) Column {
		c.Ground, c.Is = int(math.Floor(y+0.01)), is
		c.Floor = c.Ground
		if d, on := p.Deck(x, z); on {
			c.Ground, c.Is, c.Floor = d, Paved, min(c.Floor, d-1)
		}
		return c
	}
	hash := func(salt uint32) float64 { return zoneplan.Hash(int(math.Floor(x)), int(math.Floor(z)), p.seed+salt) }
	free, y, is := p.near(x, z)

	// The ground before the bridge is open from side to side, and passes
	// into the neighbour's at the border.
	if v > BridgeSouth-2 {
		walk := &p.Walks[0]
		d, _, _ := walk.Near(x, z)
		open := own + (float64(p.Landing)-own)*zoneplan.Smooth(0, 16, in)
		border := p.Z + p.grid.Across()/2
		// Keep the ramp shallow even where it starts in a deep pond.
		start := max(p.natural(x, border), p.low-8)
		path := start + (walk.BY-start)*min(in/(border-walk.BZ), 1)
		if d < walk.Half+7 {
			open = path + (open-path)*zoneplan.Smooth(walk.Half, walk.Half+7, d)
		}
		wide := 33 + 5*zoneplan.Noise(z/6, x/40, p.seed+71) + zoneplan.Smooth(8, 0, in)*60
		if d <= walk.Half {
			return set(path, Path)
		}
		if math.Abs(u) < wide {
			return set(open, Ash)
		}
		free, y, is = math.Abs(u)-wide+verge, open, Ash
	}
	rough := 1.5 * zoneplan.Noise(x/3, z/3, p.seed+72)
	if free <= verge+rough*0.8 {
		if free > 0 {
			is = Ash
		} else if is == Path && free > -0.8*hash(73) {
			is = Ash
		}
		return set(y, is)
	}

	// The rock: columns of basalt, each with its own top.
	cu, cv, tone := p.basalt(x, z)
	c.Tone = float32(tone)
	tall := p.rock(cu-p.X, cv-p.Z) + 5*(tone-0.5)
	top := y + (tall-y)*zoneplan.Smooth(0, 8, free-verge)
	top = max(top, y+sheer+2*tone)
	if cap := own + 7*max(in-1.5, 0); in < edge && top > cap { // a cliff at the border too
		top = cap
	} else if low := own - 2*in; in < edge && top < low {
		top = low
	}
	if d := math.Hypot(u-peaks[0].u, v-peaks[0].v); d < craterRadius {
		return set(float64(p.Summit)+peaks[0].high-9, Mouth)
	}
	return set(top, Rock)
}

// rock is how high the cliffs stand at (u, v), before they come down to a
// way or the border: they climb to the north, and to each peak.
func (p *Plan) rock(u, v float64) float64 {
	north := zoneplan.Smooth(56, -60, v)
	base := float64(p.Landing) + 7 + north*float64(p.Summit-p.Landing+9)
	x, z := p.X+u, p.Z+v
	base += 9 * (zoneplan.Noise(x/13, z/13, p.seed+74) - 0.4)
	high := base
	for _, k := range peaks {
		d := math.Hypot(u-k.u, v-k.v) / k.r
		d *= 0.82 + 0.36*zoneplan.Noise(x/9+k.u, z/9, p.seed+75) // ridges
		if d < 1 {
			t := 1 - d
			high = max(high, base+(float64(p.Summit)+k.high-base)*(0.45*t+0.55*t*t*(3-2*t)))
		}
	}
	return high
}

// basalt finds the column of basalt a point is in: its middle, and a number
// of its own.
func (p *Plan) basalt(x, z float64) (cx, cz, tone float64) {
	const cell = 3.6
	gx, gz := int(math.Floor(x/cell)), int(math.Floor(z/cell))
	best := math.Inf(1)
	for i := gx - 1; i <= gx+1; i++ {
		for k := gz - 1; k <= gz+1; k++ {
			ax := cell * (float64(i) + 0.15 + 0.7*zoneplan.Hash(i, k, p.seed+76))
			az := cell * (float64(k) + 0.15 + 0.7*zoneplan.Hash(i, k, p.seed+77))
			if d := math.Hypot(x-ax, z-az); d < best {
				best, cx, cz, tone = d, ax, az, zoneplan.Hash(i, k, p.seed+78)
			}
		}
	}
	return cx, cz, tone
}

// stand sets the vents, the fire bowls and the gargoyles beside the ways.
func (p *Plan) stand() {
	add := func(role string, u, v, r, high float64, dx, dz int) {
		p.Props = append(p.Props, Prop{Role: role, X: snap(p.X + u), Z: snap(p.Z + v), Radius: snap(r), High: snap(high), DX: dx, DZ: dz})
	}
	add(Crater, peaks[0].u, peaks[0].v, craterRadius, 1, 0, 0)
	fits := func(u, v, r float64) bool {
		x, z := p.X+u, p.Z+v
		if d, _, _ := p.WalkDist(x, z); d < r+1 || p.SiteDist(x, z) < r+0.6 {
			return false
		}
		if _, on := p.Deck(x, z); on || math.Abs(u) < 14 && v > 14 { // the bridge's own ground
			return false
		}
		for _, o := range p.Props {
			if math.Hypot(x-o.X, z-o.Z) < r+o.Radius+1.5 {
				return false
			}
		}
		return true
	}
	for _, s := range p.Sites {
		if s.Role != Vent {
			continue
		}
		n := 0
		start := 2 * math.Pi * zoneplan.Hash(int(s.X), int(s.Z), p.seed+81)
		for k := range 24 {
			a := start + 2*math.Pi*float64(k*7%24)/24
			r := 2.1 + 0.9*zoneplan.Hash(k, int(s.X), p.seed+82)
			u, v := s.X-p.X+(s.Radius+3.4)*math.Cos(a), s.Z-p.Z+(s.Radius+3.4)*math.Sin(a)
			if n < int(s.Radius)*2/3 && fits(u, v, r) {
				add(Cone, u, v, r, 1.6*r, 0, 0)
				n++
			}
		}
	}
	for k := range 60 { // on the chasm's floor
		u := 84*zoneplan.Hash(k, 1, p.seed+83) - 42
		v := 20 + 34*zoneplan.Hash(k, 2, p.seed+84)
		r := 1.8 + 1.8*zoneplan.Hash(k, 3, p.seed+85)
		if fits(u, v, r) && len(p.Props) < 30 {
			add(Cone, u, v, r, 1.3*r, 0, 0)
		}
	}
	for _, s := range []float64{1, -1} {
		add(Brazier, s*16.5, 66, 0.7, 3, 0, 0) // where the bridge begins
		add(Brazier, s*6.5, 12.5, 0.7, 3, 0, 0)
		add(Brazier, s*15.5, -1.5, 0.7, 3, 0, 0)
		add(Brazier, s*15.5, -31.5, 0.7, 3, 0, 0)
		add(Brazier, s*11.5, -60, 0.7, 3, 0, 0) // by the summit gate
	}
	// The gargoyles look over the terrace at whoever comes.
	for _, a := range []float64{-100, -30, 25} {
		c, d := math.Cos(a*math.Pi/180), math.Sin(a*math.Pi/180)
		dx, dz := -int(math.Round(c)), 0
		if dx == 0 {
			dz = -int(math.Copysign(1, d))
		}
		add(Perch, 43+11.6*c, -45+11.6*d, 2, 5, dx, dz)
	}
}
