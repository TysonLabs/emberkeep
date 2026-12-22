package keep

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The caverns under the Crag (part K7, docs/keep.md "The caverns"): one
// great hall carved out of the rock under the Keep, its floor a deep lake,
// the Underlake, with three waterfalls pouring into it from its roof, the
// Ember Root standing in it under the Spire, a giants' causeway across it
// with the pillars of their first hall, and ways in from the Chasm and
// from the Hearthyard.
//
// The hall is a natural cavern. The layers give its rough shape: how far
// out it reaches at each height, wide at the floor and closing to a dome
// under the roof. Its wall is cut in bands a few blocks high whose outline
// bulges in and out with the way round and with the height, so the wall
// overhangs, steps out in ledges and crumbles; long seams and patches of
// ember ore glow in it. Stalactites hang from the roof and stalagmites
// stand on the shore, scree slopes up to the wall, natural arches of rock
// cross the hall, and the pillars bulge and taper. Everything is worked
// out from each block's place, the same either side of the mirror.

// Caverns is the hall under the Crag and what is in it. Every height is
// over the Crag's top, every place is from the Keep's middle, as in the
// rest of the plan; the hall's middle is the Keep's.
type Caverns struct {
	// Layers are the hall's layers from the lowest up, each on top of the
	// one before. The lowest may be water: the lake.
	Layers  []CaveLayer `json:"layers"`
	Islands []Circle    `json:"islands,omitempty"` // rock standing out of the lake to the hall's floor
	Falls   []CaveFall  `json:"falls,omitempty"`
	Root    *Circle     `json:"root,omitempty"`    // the Ember Root, from the lake's bed to the roof
	Pillars []Pillar    `json:"pillars,omitempty"` // the giants' pillars, from the lake's bed
	Bridges []Bridge    `json:"bridges,omitempty"` // causeways across the lake, level with the floor
	Wells   []Well      `json:"wells,omitempty"`
	Tunnels []Tunnel    `json:"tunnels,omitempty"`
	Arches  []RockArch  `json:"arches,omitempty"` // natural bridges of rock across the hall
}

// RockArch is a natural bridge of rock across the hall, from one point to the
// other (its ends in the wall), width blocks across. Its middle's
// underside is y over the Crag's top; it rises a little to its middle and
// is thick blocks thick there, thicker towards its ends.
type RockArch struct {
	From  [2]int `json:"from"`
	To    [2]int `json:"to"`
	Y     int    `json:"y"`
	Width int    `json:"width"`
	Thick int    `json:"thick"`
}

// CaveLayer is one layer of the hall: open from y[0] up to y[1] (not
// included) inside an outline round the middle, radius blocks out, give
// or take rough with the way round.
type CaveLayer struct {
	Y      [2]int `json:"y"`
	Radius int    `json:"radius"`
	Rough  int    `json:"rough"`
	Water  bool   `json:"water,omitempty"` // filled with still water: the lake (the lowest layer only)
}

// Circle is a round part: its middle, a point of the plan, and its radius.
type Circle struct {
	At     [2]int `json:"at"`
	Radius int    `json:"radius"`
}

// CaveFall is a waterfall size blocks square round the point at (size
// even): it pours from a pocket of still water over the hall's roof there
// down into the lake, as the plots' caverns' falls do (#388).
type CaveFall struct {
	At   [2]int `json:"at"`
	Size int    `json:"size"`
}

// Pillar is a round pillar of the giants' first hall, from the lake's bed
// up to top, or to the roof over it if that is lower: a pillar broken
// short of the roof stops at top.
type Pillar struct {
	At     [2]int `json:"at"`
	Radius int    `json:"radius"`
	Top    int    `json:"top"`
}

// Bridge is a causeway of the giants' stone across the lake, from one
// point to the other, its deck level with the hall's floor, with a low
// parapet and lanterns along both sides.
type Bridge struct {
	From  [2]int `json:"from"`
	To    [2]int `json:"to"`
	Width int    `json:"width"`
}

// Well is a square shaft size blocks wide round the point at (size even),
// open from the Crag's top down to the hall's floor, with a keeper's stair
// down its four walls round the open middle, and a parapet round its top.
type Well struct {
	At   [2]int `json:"at"`
	Size int    `json:"size"`
}

// in reports whether column x, z is in the well, and where in it from its
// corner to the north-west, or the north-east for a well west of the
// middle: its mirror.
func (w Well) in(x, z int) (u, v int, ok bool) {
	u, v = x-(w.At[0]-w.Size/2), z-(w.At[1]-w.Size/2)
	if w.At[0] < 0 {
		u = w.Size - 1 - u
	}
	return u, v, u >= 0 && u < w.Size && v >= 0 && v < w.Size
}

// Tunnel is a straight way in, from one point to the other, as wide as
// width and as high as the hall's lowest layer of air, on its floor.
type Tunnel struct {
	From  [2]int `json:"from"`
	To    [2]int `json:"to"`
	Width int    `json:"width"`
}

// Sizes of the caverns, in blocks.
const (
	caveShell   = 16 // the least rock between the hall and the Crag's cliff
	caveVein    = 2  // the ember veins are in the hall's wall this far out from its outline
	wellLane    = 3  // a well's stair is this wide
	wellParapet = 3  // the parapet round a well's top is this high
	wellLip     = 2  // and goes this far down into the shaft
	caveLantern = 16 // lanterns along a causeway or a tunnel, this far apart
	caveJag     = 3  // the wall's outline is jagged by this much more

	crystalCell = 11 // clusters of ember crystal: at most one in each square this wide
	crystalWide = 3  // and this far across from their middle
	pocketDeep  = 2  // the still water over a waterfall

	caveBand      = 4  // the hall's wall is cut in bands this high
	caveBulge     = 14 // its outline bulges in and out by up to this much
	caveCrumb     = 2  // and crumbles by up to this much more, band by band
	caveLedge     = 6  // a ledge stands out of the wall this far
	caveDome      = 45 // the top band's radius, in hundredths of the top layer's
	caveScree     = 22 // scree slopes up to the wall over the shore's last this many blocks
	caveScreeHigh = 12 // to this high at the wall
	spikeCell     = 9  // stalactites: at most one in each square this wide
	spikeLong     = 30 // and this long
	miteCell      = 13 // stalagmites, on the shore
	miteLong      = 14
	poolCell      = 36 // glowing pools in the shore: at most one in each square this wide
	plunge        = 10 // a fall's plunge pool reaches this far out from it
	plungeBed     = 6  // its bed is this far under the lake's face, lined with ember ore
	fallCore      = 2  // a fall pours round a glowing core this far out from its middle
	archRise      = 8  // an arch rises this much to its middle
	archEnds      = 12 // and is this much thicker at its ends
)

// cave is the hall laid out, worked out once for a plan.
type cave struct {
	c      *Caverns
	floor  int     // the lowest layer of air's bottom: the hall's floor
	top    int     // the top layer's top: over it is rock
	water  int     // the lake's layer, or -1
	radius [][]int // each layer's outline for each turn, 0 to halfTurn
	bands  [][]int // each band's outline, from the floor up
	reach  int     // nothing reaches farther from the middle
	tops   []int   // each fall's pocket's lowest block
}

func (c *Caverns) layout() *cave {
	v := &cave{c: c, water: -1}
	if len(c.Layers) == 0 {
		return v
	}
	v.floor = c.Layers[0].Y[0]
	if c.Layers[0].Water {
		v.water = 0
		v.floor = c.Layers[0].Y[1]
	}
	v.top = c.Layers[len(c.Layers)-1].Y[1]
	most := 0
	for i, l := range c.Layers {
		r := make([]int, halfTurn+1)
		for a := range r {
			wave := smooth(a, 0, 96, 1, 40+i) - 512
			fine := smooth(a, 0, 23, 1, 50+i) - 512
			jag := smooth(a, 0, 7, 1, 70+i) - 512
			r[a] = l.Radius + l.Rough*(2*wave+fine)/1536 + caveJag*jag/512
			v.reach = max(v.reach, r[a]+caveVein)
		}
		most = max(most, l.Radius+l.Rough+caveJag)
		v.radius = append(v.radius, r)
	}
	v.reach = max(v.reach, most+caveVein)
	first := v.water + 1
	if first >= len(c.Layers) {
		return v
	}
	// The hall's profile: the floor layer's radius at the floor, each
	// layer's at its middle, and the dome's at the top.
	type knot struct{ y, r int }
	knots := []knot{{v.floor, c.Layers[first].Radius}}
	for _, l := range c.Layers[first:] {
		knots = append(knots, knot{(l.Y[0] + l.Y[1]) / 2, l.Radius})
	}
	knots = append(knots, knot{v.top, c.Layers[len(c.Layers)-1].Radius * caveDome / 100})
	for b := 0; v.floor+b*caveBand < v.top; b++ {
		y := v.floor + b*caveBand + caveBand/2
		k := 1
		for k < len(knots)-1 && knots[k].y < y {
			k++
		}
		lo, hi := knots[k-1], knots[k]
		base := lo.r + (hi.r-lo.r)*(y-lo.y)/max(hi.y-lo.y, 1)
		r := make([]int, halfTurn+1)
		for a := range r {
			if b < 2 {
				// The floor's, where the shore, the wells and the ways in are.
				r[a] = v.radius[first][a]
				continue
			}
			big := smooth(a, b, 80, 4, 80) - 512
			mid := smooth(a, 2*b, 21, 3, 81) - 512
			crumb := int(hash(a/6, b, 0, 82)%(2*caveCrumb+1)) - caveCrumb
			rr := base + caveBulge*(3*big+mid)/2048 + crumb
			if b%5 == 2 && smooth(a, b, 50, 1, 83) > 700 {
				rr -= caveLedge // a ledge along the wall
			}
			r[a] = min(max(rr, 0), most)
		}
		v.bands = append(v.bands, r)
	}
	for _, f := range c.Falls {
		top := v.floor
		f.columns(2, func(x, z int) { top = max(top, v.roof(x, z)+1) })
		v.tops = append(v.tops, top)
	}
	return v
}

// open reports whether column x, z is inside layer i's outline.
func (v *cave) open(i, x, z int) bool {
	dx, dz := 2*x+1, 2*z+1
	return within(dx, dz, 2*v.radius[i][turn(dx, dz)])
}

// inBand reports whether column x, z is inside band b's outline.
func (v *cave) inBand(b, x, z int) bool {
	dx, dz := 2*x+1, 2*z+1
	return within(dx, dz, 2*v.bands[b][turn(dx, dz)])
}

// openAt reports whether block y of column x, z is the hall's: its air
// from the floor up, the lake under it.
func (v *cave) openAt(y, x, z int) bool {
	switch {
	case y < v.floor:
		return v.water == 0 && y >= v.c.Layers[0].Y[0] && v.open(0, x, z)
	case y >= v.top:
		return false
	}
	return v.inBand((y-v.floor)/caveBand, x, z)
}

// roof is the height of the hall's roof over column x, z: the top of its
// air from the floor up (the floor itself where there is none).
func (v *cave) roof(x, z int) int {
	b := 0
	for b < len(v.bands) && v.inBand(b, x, z) {
		b++
	}
	return min(v.floor+b*caveBand, v.top)
}

// wallFace reports whether column x, z, outside band b, is next to it: a
// block of the wall's face, which a keeper in the hall can see.
func (v *cave) wallFace(b, x, z int) bool {
	return v.inBand(b, x+1, z) || v.inBand(b, x-1, z) || v.inBand(b, x, z+1) || v.inBand(b, x, z-1)
}

// columns calls do for every column of the fall, grown by more on every
// side.
func (f CaveFall) columns(more int, do func(x, z int)) {
	h := f.Size / 2
	for x := f.At[0] - h - more; x < f.At[0]+h+more; x++ {
		for z := f.At[1] - h - more; z < f.At[1]+h+more; z++ {
			do(x, z)
		}
	}
}

func (f CaveFall) in(x, z, more int) bool {
	h := f.Size/2 + more
	return x >= f.At[0]-h && x < f.At[0]+h && z >= f.At[1]-h && z < f.At[1]+h
}

func (c Circle) in(x, z, grow int) bool {
	return within(2*x+1-2*c.At[0], 2*z+1-2*c.At[1], 2*(c.Radius+grow))
}

// rootAt is the Ember Root's middle and radius in layer i: it sways a
// little from layer to layer and flares where it meets the lake's bed and
// the roof.
func (v *cave) rootAt(i int) Circle {
	r := *v.c.Root
	r.At[1] += 2 * (int(hash(i, 0, 0, 60)%5) - 2)
	switch i {
	case 0:
		r.Radius += 4
	case len(v.c.Layers) - 1:
		r.Radius += 3
	default:
		r.Radius += int(hash(i, 1, 0, 60)%3) - 1
	}
	return r
}

// band reports whether the column x, z is within half of width of the
// line from a to b, and how far along it, in blocks.
func band(a, b [2]int, width, x, z int) (in, edge bool, along int) {
	s := seg(a, b)
	d2, t, l2 := s.near(2*x+1, 2*z+1)
	if t <= 0 || t >= l2 || d2 > int64(width*width) {
		return false, false, 0
	}
	return true, d2 > int64((width-2)*(width-2)), int(t / max(isqrt(l2), 1) / 2)
}

// cavernSpans lays the caverns, column by column, after everything else:
// they cut through the Crag and the rock under the land.
func (p *Plan) cavernSpans(out emit) {
	if p.Caverns == nil || len(p.Caverns.Layers) == 0 {
		return
	}
	v := p.Caverns.layout()
	r := v.reach + 1
	for _, w := range p.Caverns.Wells {
		r = max(r, abs(w.At[0])+w.Size/2+1, abs(w.At[1])+w.Size/2+1)
	}
	for _, t := range p.Caverns.Tunnels {
		for _, e := range [][2]int{t.From, t.To} {
			r = max(r, abs(e[0])+t.Width, abs(e[1])+t.Width)
		}
	}
	for x := -r; x < r; x++ {
		for z := -r; z < r; z++ {
			v.column(x, z, out)
		}
	}
}

// column lays the caverns in column x, z.
func (v *cave) column(x, z int, out emit) {
	c := v.c
	dx, dz := 2*x+1, 2*z+1
	a := turn(dx, dz)
	if v.water >= 0 && v.open(0, x, z) {
		l := c.Layers[0]
		out(x, z, l.Y[0], l.Y[1], world.Water)
	}
	// The hall's air, band by band, and ember in the wall's face.
	run, open := 0, false // where the run of open bands starts, and whether in one
	for b := range v.bands {
		y0 := v.floor + b*caveBand
		y1 := min(y0+caveBand, v.top)
		if v.inBand(b, x, z) {
			if !open {
				run, open = y0, true
			}
			continue
		}
		if open {
			out(x, z, run, y0, world.Air)
			open = false
		}
		if v.wallFace(b, x, z) {
			for y := y0; y < y1; y++ {
				if seam(a, y) {
					out(x, z, y, y+1, world.EmberOre)
				}
			}
		}
	}
	if open {
		out(x, z, run, v.top, world.Air)
	}
	roof := v.roof(x, z)
	if roof > v.floor {
		if emberRoof(x, z) {
			out(x, z, roof, roof+1, world.EmberOre)
		}
		// Stalactites, longest where the roof is highest.
		if n, tip := caveSpike(x, z, spikeCell, 2, min(spikeLong, (roof-v.floor)/4), 92); n > 0 && roof-n > v.floor+12 {
			out(x, z, roof-n, roof, world.CragRock)
			if tip {
				out(x, z, roof-n, roof-n+2, world.EmberOre)
			}
		}
	}
	ground, bare := v.floor, true // the shore's top here, and whether it is rock
	if v.water >= 0 {
		lake := c.Layers[0]
		for _, s := range c.Islands {
			if s.in(x, z, 0) {
				out(x, z, lake.Y[0], lake.Y[1], world.CragRock)
			}
		}
		for _, b := range c.Bridges {
			in, edge, along := band(b.From, b.To, b.Width, x, z)
			if !in {
				continue
			}
			out(x, z, lake.Y[0], lake.Y[1], world.KeepStone)
			if edge {
				out(x, z, v.floor, v.floor+1, world.KeepStoneDark)
				if along%caveLantern == caveLantern/2 {
					out(x, z, v.floor+1, v.floor+2, world.Lantern)
				}
			}
		}
		if v.dry(x, z) {
			rl := v.radius[v.water][a]
			rw := v.bands[0][a]
			d := int(isqrt(int64(dx*dx+dz*dz))) / 2
			switch {
			case d > rw-caveScree:
				// Scree up to the wall.
				ground += (d-(rw-caveScree))*caveScreeHigh/caveScree + int(hash(mx(x), z, 0, 97)%2)
				out(x, z, v.floor, ground, world.CragRock)
			case d > rl+6 && pool(x, z):
				// A glowing pool in the shore.
				out(x, z, v.floor-4, v.floor-3, world.EmberOre)
				out(x, z, v.floor-3, v.floor, world.Water)
				bare = false
			}
			if bare {
				if h := crystal(x, z); h > 0 {
					out(x, z, ground, ground+h, world.EmberOre)
				} else if n, tip := caveSpike(x, z, miteCell, 3, miteLong, 93); n > 0 {
					out(x, z, ground, ground+n, world.CragRock)
					if tip {
						out(x, z, ground+n-1, ground+n, world.EmberOre)
					}
				}
			}
		}
		// Lanterns round the lake's shore, on the rock just outside it.
		rd := v.radius[v.water][a]
		if !within(dx, dz, 2*rd) && within(dx, dz, 2*rd+3) && v.open(v.water+1, x, z) && hash(fdiv(a, 9), 0, 0, 62)%4 == 0 && hash(mx(x), z, 0, 63)%3 == 0 {
			out(x, z, v.floor, v.floor+1, world.Lantern)
		}
		// Each fall's plunge pool: a shallow bed lined with glowing ember,
		// in a broken ring of boulders.
		for _, f := range c.Falls {
			pool := Circle{At: f.At, Radius: f.Size/2 + plunge}
			switch {
			case !v.open(0, x, z):
			case pool.in(x, z, 0):
				out(x, z, lake.Y[0], v.floor-plungeBed-1, world.CragRock)
				if !f.in(x, z, fallCore-f.Size/2) && !v.island(x, z) { // the core and the islands stand on rock
					out(x, z, v.floor-plungeBed-1, v.floor-plungeBed, world.EmberOre)
				}
			case pool.in(x, z, 1+smooth(turn(dx-2*f.At[0], dz-2*f.At[1]), 0, 60, 1, 94)/170) && hash(mx(x), z, 0, 94)%5 < 2:
				// Boulders round it, here and there.
				out(x, z, lake.Y[0], v.floor+int(hash(mx(x), z, 1, 94)%3), world.CragRock)
			}
		}
	}
	for _, p := range c.Pillars {
		v.pillar(p, x, z, out)
	}
	if c.Root != nil {
		for i, l := range c.Layers {
			r := v.rootAt(i)
			if !r.in(x, z, 0) {
				continue
			}
			y1 := l.Y[1]
			if i == len(c.Layers)-1 {
				y1 = max(y1, roof)
			}
			out(x, z, l.Y[0], y1, world.CragRockDark)
			if !l.Water && (turn(dx-2*r.At[0], dz-2*r.At[1])/96)%2 == 0 && !(r.in(x+1, z, 0) && r.in(x-1, z, 0) && r.in(x, z+1, 0) && r.in(x, z-1, 0)) {
				// The seams that glow up the Root, on its face.
				out(x, z, l.Y[0], y1, world.EmberOre)
			}
		}
	}
	for _, ar := range c.Arches {
		v.arch(ar, x, z, out)
	}
	for k, f := range c.Falls {
		t := v.tops[k]
		if f.in(x, z, 3) && !f.in(x, z, 0) {
			// Ember ore round the hole the fall pours from, so it shows.
			r := v.roof(x, z)
			out(x, z, r, r+1, world.EmberOre)
		}
		if f.in(x, z, 1) {
			out(x, z, t, t+pocketDeep, world.Water)
		}
		switch {
		case f.in(x, z, fallCore-f.Size/2):
			// The glowing core the water pours round, so the fall catches
			// its light from the bed of its pool to the pocket.
			b := world.EmberOre
			if f.in(x, z, fallCore-1-f.Size/2) {
				b = world.CragRock // its heart, where nobody sees
			}
			out(x, z, v.floor-plungeBed, t, b)
		case f.in(x, z, 0):
			out(x, z, v.floor, t, world.Falling)
		}
	}
	for _, t := range c.Tunnels {
		in, edge, along := band(t.From, t.To, t.Width, x, z)
		if !in {
			continue
		}
		l := c.Layers[0]
		if v.water == 0 && len(c.Layers) > 1 {
			l = c.Layers[1]
		}
		out(x, z, l.Y[0], l.Y[1], world.Air)
		if edge && along%caveLantern == 0 {
			out(x, z, l.Y[0], l.Y[0]+1, world.Lantern)
		}
	}
	for _, w := range c.Wells {
		w.column(x, z, v.floor, out)
	}
}

// pillar lays pillar p in column x, z: rock from the lake's bed to its
// top, bulging in its middle and tapering up, flared at its foot, its
// outline wandering block by block, with seams of ember winding up its
// face.
func (v *cave) pillar(p Pillar, x, z int, out emit) {
	if abs(x-p.At[0]) > 2*p.Radius+4 || abs(z-p.At[1]) > 2*p.Radius+4 {
		return
	}
	bot := v.c.Layers[0].Y[0]
	top := min(p.Top, v.roof(p.At[0], p.At[1]))
	salt := 102 + abs(p.At[0]) + 7*p.At[1]
	in := func(x, z, y int) bool {
		ddx, ddz := 2*(x-p.At[0])+1, 2*(z-p.At[1])+1
		t := (y - bot) * 1000 / max(top-bot, 1) // 0 at its foot to 1000 at its top
		r := p.Radius*1000 + p.Radius*4*t*(1000-t)/1500 - p.Radius*t/3
		r += (smooth(turn(ddx, ddz), y, 120, 14, salt) - 512) * 3 // bulges, block by block
		if t < 60 {
			r += 2500 * (60 - t) / 60 // its foot flares
		}
		return within(ddx, ddz, 2*max(r, 2000)/1000)
	}
	a := turn(2*(x-p.At[0])+1, 2*(z-p.At[1])+1)
	from, cur := bot, world.BlockID(0)
	for y := bot; y <= top; y++ {
		b := world.BlockID(0)
		if y < top && in(x, z, y) {
			b = world.CragRock
			face := !in(x+1, z, y) || !in(x-1, z, y) || !in(x, z+1, y) || !in(x, z-1, y)
			if n := smooth(a, y, 60, 18, salt+1); face && n >= 500 && n < 560 {
				b = world.EmberOre
			}
		}
		if b != cur || y == top {
			if cur != 0 && y > from {
				out(x, z, from, y, cur)
			}
			from, cur = y, b
		}
	}
}

// arch lays arch ar in column x, z.
func (v *cave) arch(ar RockArch, x, z int, out emit) {
	in, edge, _ := band(ar.From, ar.To, ar.Width, x, z)
	if !in || edge && hash(mx(x), z, 0, 95)%2 == 0 {
		return
	}
	// How far from its middle, in thousandths of half its length, the
	// same either side of the mirror.
	s := seg(ar.From, ar.To)
	vx, vz := int64(s.bx-s.ax), int64(s.bz-s.az)
	l2 := vx*vx + vz*vz
	q := (int64(2*x+1)-int64(ar.From[0]+ar.To[0]))*vx + (int64(2*z+1)-int64(ar.From[1]+ar.To[1]))*vz
	if q < 0 {
		q = -q
	}
	m := 1000 - int(min(2000*q/max(l2, 1), 1000)) // 1000 at the middle, 0 at the ends
	bottom := ar.Y + archRise*m/1000
	thick := ar.Thick + archEnds*(1000-m)/1000
	out(x, z, bottom, bottom+thick, world.CragRock)
	if hash(int(2000*q/max(l2, 1))/40, 0, 0, 96)%3 == 0 {
		out(x, z, bottom, bottom+1, world.EmberOre)
	}
}

// seam reports whether the wall's face at turn a and height y is ember
// ore: thin seams that wander across it, more on the north side under the
// Spire, and patches where it is thick with crystal.
func seam(a, y int) bool {
	w := 24
	if a > quarterTurn {
		w = 44
	}
	if n := smooth(a, y, 34, 20, 90); n >= 500 && n < 500+w {
		return true
	}
	return smooth(a, y, 26, 14, 91) > 935
}

// spike is how long a spike of rock is at column x, z, and whether it ends
// in ember: they stand in clusters on a grid of cells cell wide, one cell
// in odds holding one, up to long, the same either side of the mirror.
func caveSpike(x, z, cell, odds, long, salt int) (n int, tip bool) {
	if long < 2 {
		return 0, false
	}
	u := mx(x)
	cu, cz := fdiv(u, cell), fdiv(z, cell)
	for i := cu - 1; i <= cu+1; i++ {
		for j := cz - 1; j <= cz+1; j++ {
			h := hash(i, j, 0, salt)
			if h%uint32(odds) != 0 {
				continue
			}
			px, pz := i*cell+int(h>>4%uint32(cell)), j*cell+int(h>>10%uint32(cell))
			wide := 2 + int(h>>16%3)
			du, dv := u-px, z-pz
			d2 := du*du + dv*dv
			if d2 >= wide*wide {
				continue
			}
			l := (long/3 + int(h>>20%uint32(long*2/3+1))) * (wide*wide - d2) / (wide * wide)
			if l > n {
				n, tip = l, h>>28%3 == 0
			}
		}
	}
	return n, tip
}

// pool reports whether a glowing pool lies in the shore at column x, z.
func pool(x, z int) bool {
	u := mx(x)
	cu, cz := fdiv(u, poolCell), fdiv(z, poolCell)
	for i := cu - 1; i <= cu+1; i++ {
		for j := cz - 1; j <= cz+1; j++ {
			h := hash(i, j, 0, 100)
			if h%3 != 0 {
				continue
			}
			px, pz := i*poolCell+6+int(h>>4%uint32(poolCell-12)), j*poolCell+6+int(h>>10%uint32(poolCell-12))
			r := 3 + int(h>>16%3)
			if (u-px)*(u-px)+(z-pz)*(z-pz) < r*r {
				return true
			}
		}
	}
	return false
}

// crystal is how high a spike of ember crystal stands on the floor at
// column x, z: 0 for none. They grow in clusters on a grid of cells,
// about one in three holding one, the same either side of the mirror.
func crystal(x, z int) int {
	u := mx(x)
	cu, cz := fdiv(u, crystalCell), fdiv(z, crystalCell)
	most := 0
	for i := cu - 1; i <= cu+1; i++ {
		for j := cz - 1; j <= cz+1; j++ {
			h := hash(i, j, 0, 66)
			if h%2 != 0 {
				continue
			}
			px, pz := i*crystalCell+int(h>>4%crystalCell), j*crystalCell+int(h>>10%crystalCell)
			du, dv := 2*(u-px), 2*(z-pz)
			d := int(isqrt(int64(du*du + dv*dv)))
			if g := hash(u, z, 0, 67); d < 2*crystalWide && g%5 < 2 {
				// A shard: one block across, its height its own.
				most = max(most, 1+int(g>>4%uint32(3+int(h>>16%6)))*(2*crystalWide-d/2)/(2*crystalWide))
			}
		}
	}
	return most
}

// dry reports whether column x, z is dry floor of the hall away from its
// ways: on the shore or an island, not on a causeway or by a well or a
// tunnel, where crystals may grow.
func (v *cave) dry(x, z int) bool {
	c := v.c
	if !v.open(v.water+1, x, z) {
		return false
	}
	if v.open(v.water, x, z) {
		on := false
		for _, s := range c.Islands {
			on = on || s.in(x, z, -2) && !(c.Root != nil && c.Root.in(x, z, 8))
		}
		if !on {
			return false
		}
	}
	for _, b := range c.Bridges {
		if in, _, _ := band(b.From, b.To, b.Width+12, x, z); in {
			return false
		}
	}
	for _, w := range c.Wells {
		if _, _, in := (Well{At: w.At, Size: w.Size + 24}).in(x, z); in {
			return false
		}
	}
	for _, t := range c.Tunnels {
		if in, _, _ := band(t.From, t.To, t.Width+12, x, z); in {
			return false
		}
	}
	return true
}

// island reports whether column x, z is on an island.
func (v *cave) island(x, z int) bool {
	for _, s := range v.c.Islands {
		if s.in(x, z, 0) {
			return true
		}
	}
	return false
}

// in reports whether column x, z is in the pillar.
func (p Pillar) in(x, z int) bool { return Circle{At: p.At, Radius: p.Radius}.in(x, z, 0) }

// emberRoof reports whether a seam of ember ore runs through the roof
// over column x, z: thin lines that wander across it.
func emberRoof(x, z int) bool {
	n := smooth(mx(x), z, 28, 28, 64)
	return n >= 500 && n < 524
}

// column lays the well in column x, z. floor is the hall's floor.
func (w Well) column(x, z, floor int, out emit) {
	u, v, in := w.in(x, z)
	if !in {
		return
	}
	n := w.Size
	edge := u == 0 || v == 0 || u == n-1 || v == n-1
	step, lane := w.step(u, v)
	parapet := edge && !(lane && step < wellLane)
	if parapet {
		// The parapet, with a gap where the stair comes up.
		out(x, z, -wellLip, wellParapet, world.KeepStone)
		if (u == 0 || u == n-1) && (v == 0 || v == n-1) {
			out(x, z, wellParapet, wellParapet+1, world.Lantern)
		}
		out(x, z, floor, -wellLip, world.Air)
	} else {
		out(x, z, floor, 0, world.Air)
	}
	if !lane {
		return
	}
	turn := 4 * (n - 5)
	for k := 0; ; k++ {
		surface := -(k*turn + step)
		if surface <= floor {
			break
		}
		if surface >= -wellLip && parapet {
			continue // the parapet is there
		}
		out(x, z, surface-1, surface, world.Flagstone)
		if step%caveLantern == caveLantern/2 && edge {
			out(x, z, surface, surface+1, world.Lantern)
		}
	}
}

// step is how far down the stair is at u, v of a well (see in): the stair
// goes down from the corner to the north-west, along the north wall, the
// east, the south and the west, a block at a time, and round again. lane
// is false off the stair.
func (w Well) step(u, v int) (step int, lane bool) {
	n, l := w.Size, wellLane
	switch {
	case u < l && v < l:
		return 0, true
	case v < l && u < n-l:
		return u - l + 1, true
	case v < l:
		return n - 2*l + 1, true
	case u >= n-l && v < n-l:
		return n - 2*l + 1 + v - l + 1, true
	case u >= n-l:
		return 2 * (n - 2*l + 1), true
	case v >= n-l && u >= l:
		return 2*(n-2*l+1) + n - l - u, true
	case v >= n-l:
		return 3 * (n - 2*l + 1), true
	case u < l:
		return 3*(n-2*l+1) + n - l - v, true
	}
	return 0, false
}

// checkCaverns checks the caverns: the layers one on another, inside the
// Crag with rock to spare under the Crag's top; every waterfall over the
// lake, under a roof, with rock round its pocket; every well's foot on dry
// floor in the hall; every tunnel's end in the hall.
func (p *Plan) checkCaverns(bad badFunc, size sizeFunc, position positionFunc, height heightFunc) {
	c := p.Caverns
	if c == nil {
		return
	}
	deepest := -(LowestGround + p.Crag.Height)
	if len(c.Layers) == 0 {
		bad("caverns", "no layers")
		return
	}
	most := p.Crag.Radius - cragIn - caveShell
	ok := true
	for i, l := range c.Layers {
		at := fmt.Sprintf("caverns.layers[%d]", i)
		height(at, "y[0]", l.Y[0])
		height(at, "y[1]", l.Y[1])
		size(at, "radius", l.Radius, 4)
		size(at, "rough", l.Rough, 0)
		switch {
		case l.Y[0] >= l.Y[1]:
			bad(at, "y %v is not from a bottom up to a higher top", l.Y)
			ok = false
		case i > 0 && l.Y[0] != c.Layers[i-1].Y[1]:
			bad(at, "it starts at %d, not on the layer under it, which ends at %d", l.Y[0], c.Layers[i-1].Y[1])
			ok = false
		case l.Y[0] < deepest+1 || l.Y[1] > -caveShell:
			bad(at, "y %v is not over the bottom of the world (%d) and %d or more under the Crag's top", l.Y, deepest, caveShell)
			ok = false
		}
		if l.Rough*4 > l.Radius || l.Radius+l.Rough+caveJag+caveVein > most {
			bad(at, "radius %d and rough %d: rough is more than a quarter of the radius, or the hall comes within %d of the Crag's cliff", l.Radius, l.Rough, caveShell)
			ok = false
		}
		if l.Water && i > 0 {
			bad(at, "only the lowest layer may be water")
			ok = false
		}
	}
	if len(c.Layers) < 2 || c.Layers[0].Water && len(c.Layers) < 2 {
		bad("caverns", "no layer of air over the floor")
		ok = false
	}
	lake := c.Layers[0].Water
	if !lake && len(c.Islands)+len(c.Falls)+len(c.Bridges) > 0 {
		bad("caverns", "islands, falls and bridges need a lake: the lowest layer of water")
		ok = false
	}
	circle := func(at string, s Circle) {
		position(at+".at", s.At)
		size(at, "radius", s.Radius, 1)
		if abs(s.At[0])+s.Radius > most || abs(s.At[1])+s.Radius > most {
			bad(at, "it reaches past the hall")
			ok = false
		}
	}
	for i, s := range c.Islands {
		circle(fmt.Sprintf("caverns.islands[%d]", i), s)
	}
	if c.Root != nil {
		circle("caverns.root", *c.Root)
	}
	for i, pl := range c.Pillars {
		at := fmt.Sprintf("caverns.pillars[%d]", i)
		circle(at, Circle{At: pl.At, Radius: pl.Radius})
		height(at, "top", pl.Top)
	}
	for i, b := range c.Bridges {
		at := fmt.Sprintf("caverns.bridges[%d]", i)
		position(at+".from", b.From)
		position(at+".to", b.To)
		size(at, "width", b.Width, 3)
		if b.From == b.To {
			bad(at, "from and to are the same point")
		}
	}
	for i, ar := range c.Arches {
		at := fmt.Sprintf("caverns.arches[%d]", i)
		position(at+".from", ar.From)
		position(at+".to", ar.To)
		size(at, "width", ar.Width, 3)
		size(at, "thick", ar.Thick, 2)
		height(at, "y", ar.Y)
		if ar.From == ar.To {
			bad(at, "from and to are the same point")
		}
		if lo, hi := c.Layers[0].Y[1], c.Layers[len(c.Layers)-1].Y[1]; ar.Y < lo+8 || ar.Y+archRise+ar.Thick+archEnds > hi {
			bad(at, "y %d is not 8 or more over the floor (%d) with its rock under the top (%d)", ar.Y, lo, hi)
			ok = false
		}
	}
	for i, t := range c.Tunnels {
		at := fmt.Sprintf("caverns.tunnels[%d]", i)
		position(at+".from", t.From)
		position(at+".to", t.To)
		size(at, "width", t.Width, 3)
		if t.From == t.To {
			bad(at, "from and to are the same point")
		}
	}
	for i, w := range c.Wells {
		at := fmt.Sprintf("caverns.wells[%d]", i)
		position(at+".at", w.At)
		size(at, "size", w.Size, 4*wellLane)
		if w.Size%2 != 0 {
			bad(at, "size %d is not even", w.Size)
			ok = false
		}
		if w.Size >= 4*wellLane && w.Size <= limit {
			h := w.Size / 2
			inside := true
			for _, x := range []int{w.At[0] - h, w.At[0] + h - 1} {
				for _, z := range []int{w.At[1] - h, w.At[1] + h - 1} {
					inside = inside && within(2*x+1, 2*z+1, 2*most)
				}
			}
			if !inside {
				bad(at, "it comes within %d of the Crag's cliff", caveShell)
				ok = false
			}
		}
	}
	for i, f := range c.Falls {
		at := fmt.Sprintf("caverns.falls[%d]", i)
		position(at+".at", f.At)
		size(at, "size", f.Size, 2)
		if f.Size%2 != 0 || f.Size > 32 {
			bad(at, "size %d is not even and up to 32", f.Size)
			ok = false
		}
	}
	if !ok {
		return
	}
	// The numbers are good: lay the hall out and check where things are.
	v := c.layout()
	floorIn := 0 // the lowest layer of air
	if lake {
		floorIn = 1
	}
	// solid reports whether something stands in the lake at column x, z.
	solid := func(x, z int) bool {
		for _, s := range c.Islands {
			if s.in(x, z, 0) {
				return true
			}
		}
		for _, pl := range c.Pillars {
			if pl.in(x, z) {
				return true
			}
		}
		for _, b := range c.Bridges {
			if in, _, _ := band(b.From, b.To, b.Width, x, z); in {
				return true
			}
		}
		if c.Root != nil && v.rootAt(0).in(x, z, 0) {
			return true
		}
		return false
	}
	for i, f := range c.Falls {
		at := fmt.Sprintf("caverns.falls[%d]", i)
		top := v.tops[i]
		f.columns(0, func(x, z int) {
			if !v.open(0, x, z) || solid(x, z) {
				bad(at, "column %d, %d of the fall does not land in the lake", x, z)
				ok = false
			}
			if v.roof(x, z) == v.floor {
				bad(at, "column %d, %d of the fall has no hall over it", x, z)
				ok = false
			}
		})
		// Rock round the pocket and over it: the hall is not open there.
		f.columns(2, func(x, z int) {
			for y := top - 1; y < top+pocketDeep+1; y++ {
				if v.openAt(y, x, z) {
					bad(at, "the pocket of water over the fall at column %d, %d has no rock round it (the hall is open at %d)", x, z, y)
					ok = false
					return
				}
			}
		})
		if top+pocketDeep >= -caveShell {
			bad(at, "the pocket of water over the fall is within %d of the Crag's top", caveShell)
		}
	}
	for i, w := range c.Wells {
		at := fmt.Sprintf("caverns.wells[%d]", i)
		dry := true
		for x := w.At[0] - w.Size/2; x < w.At[0]+w.Size/2; x++ {
			for z := w.At[1] - w.Size/2; z < w.At[1]+w.Size/2; z++ {
				if lake && v.open(0, x, z) && !solid(x, z) {
					dry = false
				}
			}
		}
		if !dry {
			bad(at, "its foot is in the lake")
		}
		if !v.open(floorIn, w.At[0], w.At[1]) {
			bad(at, "its middle is not in the hall")
		}
	}
	for i, t := range c.Tunnels {
		if !v.open(floorIn, t.To[0], t.To[1]) {
			bad(fmt.Sprintf("caverns.tunnels[%d]", i), "its end %v is not in the hall", t.To)
		}
	}
}
