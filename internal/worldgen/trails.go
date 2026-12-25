package worldgen

import (
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The trails of the Home layout (#549): from each of the six ways out of the
// Home Hex a road with lanterns leads to a leveling zone. They are there from
// the first day, whoever plays, and the plots' own roads join them.

const (
	// trailLamps is how far apart the lanterns of a trail stand, in blocks,
	// one on each side in turn, and trailPost how high the post is.
	trailLamps = 24.0
	trailPost  = 4
	// trailClear is how far from the middle of a hexagon a lantern stands at
	// least: clear of a hearth, and of the other roads that meet there.
	trailClear = 14.0
	// trailClimb is how steep a road is, in blocks a block, and trailSteep
	// how steep at the very most: under 1, no step is higher than a block.
	trailClimb, trailSteep = 0.7, 0.95
	// trailRamp is half the width of a ramp, as of the zones' paths, at least.
	trailRamp = 2.5
)

// homeTrail is the way to a zone, hexagon by hexagon from the Home Hex to
// one of the zone's own.
type homeTrail struct {
	zone string
	by   []hexgrid.Hex
}

// homeTrails are in the order of the zones' levels, and no shorter than the
// one before: the beginners' meadow lies beside the Home Hex, with two ways
// in.
var homeTrails = []homeTrail{
	{meadow.ZoneID, []hexgrid.Hex{{}, {Q: 0, R: 1}}},
	{meadow.ZoneID, []hexgrid.Hex{{}, {Q: -1, R: 1}}},
	{crags.ZoneID, []hexgrid.Hex{{}, {Q: -1, R: 0}, {Q: -2, R: 0}}},
	{amberwood.ZoneID, []hexgrid.Hex{{}, {Q: 1, R: -1}, {Q: 1, R: -2}, {Q: 1, R: -3}}},
	{bog.ZoneID, []hexgrid.Hex{{}, {Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 3, R: 0}, {Q: 4, R: 0}}},
	{mountain.ZoneID, []hexgrid.Hex{{}, {Q: 0, R: -1}, {Q: 0, R: -2}, {Q: 0, R: -3}, {Q: 0, R: -4}, {Q: 0, R: -5}}},
}

// homeLane is a road of a seed's Home layout, laid on its land.
type homeLane struct {
	homeRoad
	stretch
}

// homeWays are the roads of one seed's Home layout, whoever plays.
type homeWays struct {
	by    map[hexgrid.Hex][]homeLane // by each hexagon they touch
	lamps []homeLamp
	ramps map[hexgrid.Hex][]homeRamp // by the hexagon of the zone
}

// homeLamp is a lantern beside a trail, on the outermost column of the road:
// nobody can build there, whose plot it may be.
type homeLamp struct{ x, z int }

// homeRamp is the beginning of a zone's path where a road comes to it and the
// path by itself is under water or has a step higher than a block, and always
// where a way out of the Home Hex ends: that is wider than the path. There the
// path is laid anew, evenly, from the border at (ax, az). The bog has none.
type homeRamp struct {
	ax, az, ux, uz float64
	half           float64   // half its width
	profile        []float64 // its height, block by block
}

var homeWaysOf sync.Map // a seed to its *homeWays

// homeWays works out the roads. They end where the paths of the zones and the
// ways out of the Home Hex begin, as high as those are there.
func (l Land) homeWays() *homeWays {
	if w, ok := homeWaysOf.Load(l.Seed); ok {
		return w.(*homeWays)
	}
	g := l.Grid()
	full := FreshHome(l.Seed, MaxPlayers)
	w := &homeWays{by: map[hexgrid.Hex][]homeLane{}, ramps: map[hexgrid.Hex][]homeRamp{}}
	end := func(h, other hexgrid.Hex, first bool) (x, z, high float64) {
		if h == (hexgrid.Hex{}) {
			// In the middle of its side one of its own ways out goes on.
			x, z = zoneplan.Middle(g, h, other)
			return x, z, l.homeSide(x, z)
		}
		walks := full.zoneWalks(h)
		if walks == nil {
			x, z = g.Centre(h)
			return x, z, 0
		}
		x, z, walk := zoneDoor(g, walks, h, other)
		if walk == nil {
			return x, z, 0
		}
		ramp, high := full.ramp(h, other, x, z, walk)
		if first && ramp != nil {
			w.ramps[h] = append(w.ramps[h], *ramp)
		}
		return x, z, high
	}
	for h, roads := range homeRoads() {
		for _, r := range roads {
			n := homeLane{homeRoad: r}
			var from, to float64
			n.ax, n.az, from = end(r.from, r.to, h == r.from)
			n.bx, n.bz, to = end(r.to, r.from, h == r.to)
			if math.Hypot(n.bx-n.ax, n.bz-n.az) < 1 {
				continue // a zone beside the Home Hex begins where its way out ends
			}
			// The last stretch home is straight: whoever stands at the hearth
			// or in a way out sees where it goes.
			n.sways = r.to != hexgrid.Hex{}
			n.profile = full.climb(g, n.stretch, from, to)
			w.by[h] = append(w.by[h], n)
		}
	}
	for _, t := range homeTrails {
		for i, h := range t.by[1:] {
			for _, n := range w.by[h] {
				if n.from == h && n.to == t.by[i] && h != (hexgrid.Hex{}) {
					w.lamps = append(w.lamps, n.lights(g)...)
				}
			}
		}
		if len(t.by) == 2 { // its road is all in the Home Hex
			w.lamps = append(w.lamps, gateLights(g, full.zoneWalks(t.by[1]), t.by[1], t.by[0])...)
		}
	}
	got, _ := homeWaysOf.LoadOrStore(l.Seed, w)
	return got.(*homeWays)
}

// homeSide is the height of the Home Hex's ground at the end of a way out, at
// (x, z) on its side.
func (l Land) homeSide(x, z float64) float64 {
	return float64(l.homeColumn(int(math.Floor(x)), int(math.Floor(z))).height)
}

// climb works out the height of a road of the Home layout: the ground along
// its middle line, averaged, and nowhere too steep. It is level where it meets
// others, round the middle of a hexagon. An end at a border is as high as from
// or to; one in the middle, where that is 0, as the ground.
func (l Land) climb(g hexgrid.Grid, st stretch, from, to float64) []float64 {
	length := math.Hypot(st.bx-st.ax, st.bz-st.az)
	own := make([]float64, int(length)+2)
	for i := range own {
		own[i] = l.stretchHeight(g, st, min(float64(i), length), length)
	}
	level := func(end, x, z float64) (float64, float64) {
		if end > 0 {
			return end, 1
		}
		return max(dry, l.eased(g, x, z)), hearthFlat + 1
	}
	a, flatA := level(from, st.ax, st.az)
	b, flatB := level(to, st.bx, st.bz)
	return even(own, a, flatA, b, flatB)
}

// even smooths the heights of a way, block by block, so that it climbs no
// steeper than trailClimb: no step is then higher than a block. It begins at
// a and ends at b, and is level for the first flatA and the last flatB
// blocks. Only where that leaves too little room is it steeper.
func even(own []float64, a, flatA, b, flatB float64) []float64 {
	last := float64(len(own) - 1)
	steep := min(max(trailClimb, math.Abs(a-b)/max(last-flatA-flatB, 1)), trailSteep)
	out := make([]float64, len(own))
	for i := range out {
		low, high := math.Inf(1), math.Inf(-1)
		for k, h := range own {
			run := steep * math.Abs(float64(i-k))
			low, high = min(low, h+run), max(high, h-run)
		}
		runA, runB := steep*max(float64(i)-flatA, 0), steep*max(last-float64(i)-flatB, 0)
		h := min(max((low+high)/2, a-runA), a+runA)
		out[i] = min(max(h, b-runB), b+runB)
	}
	return out
}

// pathHeights are the heights of a zone's path, block by block from (x, z) on
// the border to where it is level at the site.
func (l Land) pathHeights(h hexgrid.Hex, x, z float64, walk *zoneplan.Walk) []float64 {
	length := math.Hypot(walk.BX-x, walk.BZ-z)
	own := make([]float64, int(length)+1)
	for i := range own {
		s := max(float64(i), 0.5)
		c, _ := l.zoneColumn(h, x+(walk.BX-x)/length*s, z+(walk.BZ-z)/length*s)
		own[i] = float64(c.height)
	}
	last := len(own) - 1
	for last > 0 && own[last-1] == own[len(own)-1] {
		last--
	}
	return own[:last+1]
}

// ramp works out how high a road meets a zone's path at the border, at
// (x, z), and lays the beginning of the path anew if it must (homeRamp).
func (l Land) ramp(h, out hexgrid.Hex, x, z float64, walk *zoneplan.Walk) (*homeRamp, float64) {
	length := math.Hypot(walk.BX-x, walk.BZ-z)
	r := homeRamp{ax: x, az: z, ux: (walk.BX - x) / length, uz: (walk.BZ - z) / length, half: trailRamp}
	own := l.pathHeights(h, x, z, walk)
	last := len(own) - 1
	high, good := max(dry, own[0]), own[0] >= dry
	if out == (hexgrid.Hex{}) { // the Home Hex's way out is there already
		high, good = l.homeSide(x, z), false
		// The path may begin beside the middle of the side, where the way ends.
		r.half = gateHalf(l.Grid(), h, out, x, z)
	}
	for i := 1; i < len(own); i++ {
		good = good && own[i] >= dry && math.Abs(own[i]-own[i-1]) <= 1
	}
	if l.inBog(h) { // its layout is settled (#567): the road comes to its boardwalks as they are
		return nil, max(WaterLevel, own[0])
	}
	if good {
		return nil, high
	}
	for i := range own {
		own[i] = max(dry, own[i])
	}
	end := own[last]
	room := trailSteep * max(float64(last-1), 0)
	high = min(max(high, end-room), end+room)
	r.profile = even(own, high, 1, end, 0)
	return &r, high
}

// lights places the lanterns of a trail's stretch, but for the Home Hex,
// which has its own.
func (n homeLane) lights(g hexgrid.Grid) (out []homeLamp) {
	length := math.Hypot(n.bx-n.ax, n.bz-n.az)
	ux, uz := (n.bx-n.ax)/length, (n.bz-n.az)/length
	side := roadHalfWidth - 0.5
	for s := trailLamps / 2; s < length; s += trailLamps {
		side = -side
		x, z := n.point(ux, uz, s, length)
		tx, tz := n.point(ux, uz, s+0.5, length)
		d := math.Hypot(tx-x, tz-z)
		x, z = x+(tz-z)/d*side, z-(tx-x)/d*side
		h := g.At(x, z)
		if cx, cz := g.Centre(h); h == (hexgrid.Hex{}) || h != n.from && h != n.to || math.Hypot(x-cx, z-cz) < trailClear {
			continue
		}
		out = append(out, homeLamp{int(x), int(z)})
	}
	return out
}

// gateHalf includes the offset from the end of the Home Hex's way.
func gateHalf(g hexgrid.Grid, in, out hexgrid.Hex, x, z float64) float64 {
	mx, mz := zoneplan.Middle(g, out, in)
	return trailRamp + math.Hypot(x-mx, z-mz)
}

// gateLights places a lantern on each side of a zone's path, a little inside
// its way in from out: whoever stands in the Home Hex sees where to go first.
func gateLights(g hexgrid.Grid, walks []zoneplan.Walk, in, out hexgrid.Hex) (lamps []homeLamp) {
	x, z, walk := zoneDoor(g, walks, in, out)
	if walk == nil {
		return nil
	}
	d := math.Hypot(walk.BX-x, walk.BZ-z)
	ux, uz := (walk.BX-x)/d, (walk.BZ-z)/d
	// Leave room for rounding to a column and keep both posts inside the zone.
	offset := gateHalf(g, in, out, x, z) + 1
	for _, side := range [2]float64{-offset, offset} {
		if lx, lz := x+ux*offset+uz*side, z+uz*offset-ux*side; g.At(lx, lz) == in {
			lamps = append(lamps, homeLamp{int(lx), int(lz)})
		}
	}
	return lamps
}

// zoneWalks are the paths of the zone that a hexagon is of, or nil.
func (l Land) zoneWalks(h hexgrid.Hex) []zoneplan.Walk {
	switch {
	case l.inBog(h):
		return l.Bog().Walks
	case l.inMeadow(h):
		return l.Meadow().Walks
	case l.inCrags(h):
		return l.Crags().Walks
	case l.inAmberwood(h):
		return l.Amberwood().Walks
	case l.inMountain(h):
		var out []zoneplan.Walk
		for _, w := range l.Mountain().Walks {
			out = append(out, w.Walk)
		}
		return out
	}
	return nil
}

// zoneDoor is where a zone's path crosses the side its hexagon in shares
// with out, the way in there, and that path. It begins a little outside.
func zoneDoor(g hexgrid.Grid, walks []zoneplan.Walk, in, out hexgrid.Hex) (x, z float64, walk *zoneplan.Walk) {
	mx, mz := zoneplan.Middle(g, in, out)
	cx, cz := g.Centre(out)
	n := math.Hypot(cx-mx, cz-mz)
	from := func(x, z float64) float64 { return ((x-mx)*(cx-mx) + (z-mz)*(cz-mz)) / n }
	x, z = mx, mz
	near := g.Side / 2
	for i, w := range walks {
		a, b := from(w.AX, w.AZ), from(w.BX, w.BZ)
		if a <= 0 || b >= 0 || g.At(w.AX, w.AZ) != out {
			continue
		}
		if d := math.Hypot(w.AX-mx, w.AZ-mz); d < near {
			t := a / (a - b)
			walk = &walks[i]
			near, x, z = d, w.AX+(w.BX-w.AX)*t, w.AZ+(w.BZ-w.AZ)*t
		}
	}
	// To a binary fraction of a block, as the zones' plans are: every
	// processor makes the same land.
	return math.Round(x*65536) / 65536, math.Round(z*65536) / 65536, walk
}

// homeStretches is stretches in the Home layout.
func (l Land) homeStretches(hex hexgrid.Hex) []stretch {
	var out []stretch
	for _, n := range l.homeWays().by[hex] {
		if n.first > l.Players {
			continue
		}
		out = append(out, n.stretch)
	}
	return out
}

// onRamp is a column of a zone's ground, c, with the ramp of a trail over it.
func (l Land) onRamp(hex hexgrid.Hex, fx, fz float64, c column) column {
	for _, r := range l.homeWays().ramps[hex] {
		s, side := (fx-r.ax)*r.ux+(fz-r.az)*r.uz, (fx-r.ax)*r.uz-(fz-r.az)*r.ux
		if last := len(r.profile) - 1; s < -roadHalfWidth || s > float64(last) || math.Abs(side) > r.half {
			continue
		}
		i := max(int(s), 0)
		next := r.profile[min(i+1, len(r.profile)-1)]
		high := int(r.profile[i] + (next-r.profile[i])*(max(s, 0)-float64(i)) + 0.01)
		if high == c.height {
			return c
		}
		if c.height < WaterLevel {
			c.top, c.bridge = world.Planks, true
		}
		c.height = high
		return c
	}
	return c
}

// layRamps lays the ramps over the zones' ground: a deck over water, and
// earth on dry land.
func (l Land) layRamps(w *world.World, want map[hexgrid.Hex]bool) {
	if l.Layout != hexgrid.Home {
		return
	}
	g := l.Grid()
	for h, ramps := range l.homeWays().ramps {
		if !want[h] || !l.inZone(h) {
			continue
		}
		for _, r := range ramps {
			long := float64(len(r.profile))
			reach := r.half + 1
			for x := int(math.Min(r.ax, r.ax+r.ux*long) - reach); x <= int(math.Max(r.ax, r.ax+r.ux*long)+reach); x++ {
				for z := int(math.Min(r.az, r.az+r.uz*long) - reach); z <= int(math.Max(r.az, r.az+r.uz*long)+reach); z++ {
					fx, fz := float64(x)+0.5, float64(z)+0.5
					if g.At(fx, fz) != h {
						continue
					}
					own, _ := l.zoneColumn(h, fx, fz)
					c := l.onRamp(h, fx, fz, own)
					if c.height == own.height {
						continue
					}
					for y := max(min(own.height-1, c.height), WaterLevel); y < max(own.height, c.height+roadClearance); y++ { // open to the sky in a deep cutting
						w.Set(x, y, z, world.Air)
					}
					for y := own.height - 1; y < c.height-1 && !c.bridge; y++ {
						w.Set(x, y, z, world.Dirt)
					}
					w.Set(x, c.height-1, z, c.top)
				}
			}
		}
	}
}

// lightTrails stands the lanterns of the trails in the listed hexagons.
func (l Land) lightTrails(w *world.World, want map[hexgrid.Hex]bool) {
	if l.Layout != hexgrid.Home {
		return
	}
	g := l.Grid()
	for _, p := range l.homeWays().lamps {
		if !want[g.At(float64(p.x)+0.5, float64(p.z)+0.5)] {
			continue
		}
		y := l.columnAt(g, p.x, p.z).height
		for i := range trailPost {
			w.Set(p.x, y+i, p.z, world.Log)
		}
		w.Set(p.x, y+trailPost, p.z, world.Lantern)
	}
}
