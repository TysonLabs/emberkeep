package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Caverns (#368 part 7). The deep rock under the players' plots and the
// fogged land holds caverns: chambers with flat floors and domed roofs,
// joined by tunnels, a great cavern under every hexagon, lakes, waterfalls,
// glowing ember ore in the roofs, and in each player's plot ways in from
// the surface.
//
// Where the caverns are is one function of the seed and the hexagon grid,
// not of which hexagons are placed, so the caverns of two hexagons meet
// wherever they are generated. Only two things depend on the layout:
//
//   - the caverns are carved only under plots and fogged land, and narrow
//     to nothing before the Heart and before the ring that never holds land
//     (their rock stays whole: the Keep's caverns come with its own plan);
//   - a player's plot has its ways in from the surface; fogged land has
//     none.
//
// Every cavern lies under caveTop, in the rock under Lift that is the same
// whatever the land above it does. Only a way in reaches higher. So the
// ground, the roads and the hearths are always on solid rock.

// All lengths are in blocks.
const (
	// caveTop is the height every cavern stays under, but a way in.
	caveTop = Lift - 4
	// caveBottom is the lowest floor: the world's bottom stays whole.
	caveBottom = 6
	// caveCell is the size of the squares that each may hold a chamber.
	caveCell = 96
	// cellChance is the chance a square holds a chamber.
	cellChance = 0.25
	// greatSize is the least half width of a great cavern: 22 to 32
	// blocks, and 8 more for a giant hall, in a hexagon 153 across.
	greatSize = 22.0
	// greatOff is how far a great cavern stands from the middle of its
	// hexagon, in sides.
	greatOff = 0.25
	// giantChance is the chance a hexagon's great cavern is a giant hall,
	// two layers of chunks high.
	giantChance = 0.3
	// caveEdge is the rock kept whole against the Heart and the ring that
	// never holds land, and caveFade how far before that the caverns
	// narrow to nothing.
	caveEdge, caveFade = 6.0, 30.0
	// maxSlope is the steepest a tunnel's floor climbs: walkable, one block
	// up at a time.
	maxSlope = 0.6
	// tunnelHigh is the height of a tunnel's arch at its middle.
	tunnelHigh = 7.0
	// wayFloor is the floor of the chamber a way in leads to.
	wayFloor = Lift - 16
	// wayTurns is how many places round the plot, each side of straight
	// out from the Heart, a way in may start: π/wayTurns apart.
	wayTurns = 9
	// waySlope is the steepest a way in falls: three blocks down in four,
	// still a walk up, one block at a time.
	waySlope = 0.75
	// bendTurn is how far the tunnel from a way in's chamber turns aside
	// from the way's own line, and bendFar how far apart the bends on the
	// way down to the great cavern are.
	bendTurn, bendFar = 1.2, 40.0
	// wayCover is how much ground over a way in's roof makes it deep
	// enough to pass under a road, the hearth or a pond.
	wayCover = 14.0
	// wayClear is how far a way in keeps from the middle of every road
	// that could ever run through its plot: half its width, its shoulder
	// and room to spare.
	wayClear = roadHalfWidth + roadShoulder + 3
)

// wayOut is how far from the middle of the plot a way in may start and
// end, tried in turn.
var wayOut = [...]float64{56, 50, 62}

// chamber is a cave with a flat floor and a domed roof: an ellipse on the
// ground, floor at its middle, rising gently to meet the roof at the wall.
type chamber struct {
	x, z, floor float64 // the middle of the floor
	rx, rz      float64 // half its width along x and along z
	high        float64 // the roof's height over the middle of the floor
	ceiling     float64 // the roof is never higher; 0 for caveTop
	key         uint32  // varies the walls of each chamber
	basins      []basin // lakes and pools, dug into the floor
	falls       []fall
}

// fall is a waterfall: a column of falling water size blocks square, from
// (x, z), that pours from a pocket of still water in the rock over a
// chamber's roof (its source) down into a pool of still water dug in the
// floor. The source feeds the fall and the pool takes it, so it stays as
// it is while the water flows (#388, internal/flow).
type fall struct {
	x, z, size int
	pool       basin
	top, deep  int // the source's lowest block, and how deep it is
}

// sourceDeep is how deep the pocket of water over a waterfall is, at
// most: less where it would reach out of its chamber's layer of chunks.
// It reaches one block beyond the fall on every side.
const sourceDeep = 2

// source reports whether the column at (x, z) is under the fall's source.
func (f fall) source(x, z int) bool {
	return x >= f.x-1 && x < f.x+f.size+1 && z >= f.z-1 && z < f.z+f.size+1
}

// in reports whether the column at (x, z) is in the fall.
func (f fall) in(x, z int) bool {
	return x >= f.x && x < f.x+f.size && z >= f.z && z < f.z+f.size
}

// from is how far the column at (x, z) is from the middle of the fall.
func (f fall) from(x, z int) float64 {
	half := float64(f.size) / 2
	return math.Hypot(float64(x)+0.5-float64(f.x)-half, float64(z)+0.5-float64(f.z)-half)
}

// basin is water dug into a chamber's floor where the floor is at level:
// a bowl whose surface is one block under the floor, so it is level with
// the floor.
type basin struct {
	x, z, rx, rz, deep float64
	level              int
}

// tunnel joins two points of floor. Its floor runs straight from one to
// the other; its roof is an arch.
type tunnel struct {
	ax, az, af float64 // one end, with its floor
	bx, bz, bf float64 // the other end
	wide       float64 // half its width
	key        uint32
	mouth      float64 // for a way in: how far from its start it narrows to wide
}

// way is a way in from the surface: a tunnel that starts at the ground and
// leads down to a chamber. It is only carved in its own hexagon.
type way struct {
	tunnel
	hex hexgrid.Hex
}

// caves is every cavern of a world, and where each one reaches.
type caves struct {
	chambers []*chamber
	tunnels  []tunnel
	ways     []way // in plots only
	// near lists, for each column of chunks, what may carve in it.
	nearChambers map[[2]int][]*chamber
	nearTunnels  map[[2]int][]*tunnel
	nearWays     map[[2]int][]*way
}

// The salts of the caverns' random numbers.
const (
	saltCaveCell uint32 = 104729 + iota*7919
	saltCaveDepth
	saltCaveGreat
	saltCaveWay
	saltCaveWall
	saltCaveOre
	saltCaveLink
)

// pick is a random number in [0, 1) for the k-th choice about the thing at
// (i, j).
func pick(i, j int, seed, salt uint32, k uint32) float64 {
	return hash(i, j, seed+salt+k*2654435761)
}

// caverns works out every cavern of the world.
func (l Land) caverns() *caves {
	g := l.Grid()
	c := &caves{}
	great := map[hexgrid.Hex]*chamber{}
	// The hexagons whose middles are near enough the world to matter.
	var hexes []hexgrid.Hex
	span := int(math.Ceil(float64(world.WorldSizeX)/g.Across())) + 2
	for q := -span; q <= span; q++ {
		for r := -span; r <= span; r++ {
			h := hexgrid.Hex{Q: q, R: r}
			x, z := g.Centre(h)
			if x < -g.Side || z < -g.Side || x > world.WorldSizeX+g.Side || z > world.WorldSizeZ+g.Side {
				continue
			}
			hexes = append(hexes, h)
		}
	}
	ways := map[hexgrid.Hex][]way{}
	for _, h := range hexes {
		ways[h] = l.waysIn(g, h)
		if gc := l.greatCavern(g, h); gc != nil {
			great[h] = gc
			c.chambers = append(c.chambers, gc)
		}
	}
	// A chamber in some of the squares, joined to its neighbours and to
	// the great cavern of its hexagon.
	cells := world.WorldSizeX/caveCell + 1
	grid := make([]*chamber, cells*cells)
	for i := range cells {
		for j := range cells {
			if ch := l.cellChamber(i, j); ch != nil {
				grid[i*cells+j] = ch
				c.chambers = append(c.chambers, ch)
			}
		}
	}
	for i := range cells {
		for j := range cells {
			a := grid[i*cells+j]
			if a == nil {
				continue
			}
			if i+1 < cells {
				c.join(a, grid[(i+1)*cells+j], l.Seed, false)
			}
			if j+1 < cells {
				c.join(a, grid[i*cells+j+1], l.Seed, false)
			}
			if pick(i, j, l.Seed, saltCaveLink, 0) < 0.6 {
				c.join(a, great[g.At(a.x, a.z)], l.Seed, false)
			}
		}
	}
	// The ways in, and the chambers they lead to, joined to the great
	// cavern. Every hexagon has the chambers, so the caverns are the same
	// whatever is placed; only a plot has the ways up to the ground.
	for _, h := range hexes {
		for _, w := range ways[h] {
			// The way ends inside the chamber's wall, where the floor is
			// still level with it, so it is walked into, not dropped into.
			end := wayEnd(w, h)
			c.chambers = append(c.chambers, end)
			if gc := great[h]; gc != nil {
				c.descend(end, gc, math.Atan2(w.bz-w.az, w.bx-w.ax), l.Seed)
			}
			if l.Kind(h) == Plot {
				c.ways = append(c.ways, w)
			}
		}
	}
	// A waterfall stands only where the cavern is whole round it, not
	// where it narrows before the Heart or the land's edge: its source
	// and pool are worked out for the whole cavern.
	full, kinds := l.full(), map[hexgrid.Hex]Kind{}
	for _, ch := range c.chambers {
		falls := ch.falls[:0]
		for _, f := range ch.falls {
			whole := true
			for x := f.x - 3; x < f.x+f.size+3 && whole; x++ {
				for z := f.z - 3; z < f.z+f.size+3 && whole; z++ {
					fx, fz := float64(x)+0.5, float64(z)+0.5
					whole = full.room(g, g.At(fx, fz), kinds, fx, fz) == 1
				}
			}
			if whole {
				falls = append(falls, f)
			}
		}
		ch.falls = falls
	}
	c.settleWater()
	return c
}

// greatCavern is the great cavern under a hexagon, or nil under the
// Heart.
func (l Land) greatCavern(g hexgrid.Grid, h hexgrid.Hex) *chamber {
	if l.Kind(h) == Heart {
		return nil
	}
	r := func(k uint32) float64 { return pick(h.Q, h.R, l.Seed, saltCaveGreat, k) }
	cx, cz := g.Centre(h)
	// Away from where the caverns narrow: out from the Heart in the ring
	// next to it, in towards it in the ring after, where the land ends.
	hx, hz := g.Centre(hexgrid.Hex{})
	turn := math.Atan2(cz-hz, cx-hx) + (r(1)-0.5)*math.Pi/3
	if h.Ring() > l.Layout.HeartRings()+1 {
		turn += math.Pi
	}
	off := greatOff * g.Side
	// Most stand in one layer of chunks, from just over its foot to just
	// under its top, lake and ore and all, so they touch as few chunks as
	// may be; some, the giant halls, stand in two.
	layers := 1.0
	if r(14) < giantChance {
		layers = 2
	}
	// Mostly in the highest layers, nearer the ways in.
	layer := 4 - layers
	if r(2) < 0.25 {
		layer--
	}
	gc := &chamber{
		x: cx + off*math.Cos(turn), z: cz + off*math.Sin(turn),
		floor: layer*world.ChunkSize + 5,
		rx:    greatSize + 10*r(3) + 8*(layers-1), rz: greatSize + 10*r(4) + 8*(layers-1),
		high: (layers-1)*world.ChunkSize + 23 + 4*r(5),
		key:  uint32(h.Q*7919 + h.R*104729),
	}
	gc.ceiling = (layer+layers)*world.ChunkSize - 2
	if r(6) < 0.7 {
		a, d := 2*math.Pi*r(7), 0.35*r(8)
		gc.basins = append(gc.basins, basin{
			x: gc.x + d*gc.rx*math.Cos(a), z: gc.z + d*gc.rz*math.Sin(a),
			rx: gc.rx * (0.3 + 0.15*r(9)), rz: gc.rz * (0.3 + 0.15*r(10)),
			deep: 4, level: int(gc.floor),
		})
	}
	for k := uint32(0); k < 2; k++ {
		gc.addFall(2*math.Pi*(r(12+k)+float64(k)/2), 2+int(layers))
	}
	return gc
}

// cellChamber is the chamber in the square (i, j), or nil.
func (l Land) cellChamber(i, j int) *chamber {
	r := func(k uint32) float64 { return pick(i, j, l.Seed, saltCaveCell, k) }
	if r(0) >= cellChance {
		return nil
	}
	x := (float64(i) + 0.15 + 0.7*r(1)) * caveCell
	z := (float64(j) + 0.15 + 0.7*r(2)) * caveCell
	// Chambers near each other are at about the same depth, so the
	// tunnels between them are walkable. Each stands in one layer of
	// chunks.
	depth := 20 + 100*valueNoise(x/300, z/300, l.Seed+saltCaveDepth)
	layer := math.Min(3, math.Floor(depth/world.ChunkSize))
	ch := &chamber{
		x: x, z: z,
		rx: 12 + 10*r(3), rz: 12 + 10*r(4),
		high: 8 + 6*r(5),
		key:  uint32(i*7919 + j*104729 + 17),
	}
	room := world.ChunkSize - 9 - ch.high*1.12 // between floor and ceiling
	ch.floor = layer*world.ChunkSize + math.Max(caveBottom, 5) + math.Floor(room*r(6))
	ch.ceiling = (layer+1)*world.ChunkSize - 2
	if r(7) < 0.25 {
		ch.basins = append(ch.basins, basin{
			x: ch.x, z: ch.z, rx: ch.rx * (0.5 + 0.15*r(8)), rz: ch.rz * (0.5 + 0.15*r(9)),
			deep: 2 + 2*r(10), level: int(ch.floor),
		})
	}
	if r(11) < 0.2 {
		ch.addFall(2*math.Pi*r(12), 2)
	}
	return ch
}

// addFall puts a waterfall size blocks square out from the chamber's
// middle, in the direction turn, with a pool under it where the floor is level
// enough. Ember ore glows round the crack it pours from and round its
// pool, so it is seen.
func (ch *chamber) addFall(turn float64, size int) {
	// Out where the floor is still flat, so the fall lands in its pool:
	// short of where the floor's rise reaches a block, with room for the
	// wall's wander.
	q := math.Min(0.78, 0.85*math.Pow(4/ch.high, 0.25))
	x := int(math.Floor(ch.x + q*ch.rx*math.Cos(turn)))
	z := int(math.Floor(ch.z + q*ch.rz*math.Sin(turn)))
	mid := float64(size) / 2
	ch.falls = append(ch.falls, fall{x: x, z: z, size: size, pool: basin{
		x: float64(x) + mid, z: float64(z) + mid, rx: mid + 2.5, rz: mid + 2.5, deep: 2,
		level: int(math.Floor(ch.floor + ch.rise(q))),
	}})
}

// waysIn lists the ways in from the surface a hexagon has: up to two. A
// way in is a straight tunnel that starts on the ground wayOut blocks
// from the middle, on the side away from the Heart, and runs across the
// plot, keeping about as far out, so it never comes near the hearth. It
// keeps clear of every road the plot can ever have (those of a full
// world: a road only comes when a hexagon is placed, and is never taken
// away), and of the hexagon's border, and is dug only through dry
// ground. The ways depend on the seed and the hexagon alone: a plot has
// them, whatever else is placed.
func (l Land) waysIn(g hexgrid.Grid, h hexgrid.Hex) []way {
	if l.Kind(h) == Heart {
		return nil
	}
	full := l.full()
	gc := full.greatCavern(g, h)
	cx, cz := g.Centre(h)
	hx, hz := g.Centre(hexgrid.Hex{})
	out0 := math.Atan2(cz-hz, cx-hx) // away from the Heart
	var out []way
	jitter := pick(h.Q, h.R, l.Seed, saltCaveWay, 0) - 0.5
	for i := 0; i < 4*wayTurns*len(wayOut) && len(out) < 2; i++ {
		r, k := wayOut[i/(4*wayTurns)], i%(4*wayTurns)
		// Round from straight out, to one side and the other, and each
		// way round.
		step := float64((k/2+1)/2) * math.Pi / wayTurns
		if (k/2)%2 == 1 {
			step = -step
		}
		at := out0 + step + jitter*math.Pi/9
		spin := 1.0
		if k%2 == 1 {
			spin = -1
		}
		ax, az := cx+r*math.Cos(at), cz+r*math.Sin(at)
		top := math.Floor(natural(l.Seed, ax, az))
		length := math.Ceil((top - wayFloor) / waySlope)
		if length >= 2*r {
			continue
		}
		turn := 2 * math.Asin(length/(2*r))
		bt := at + spin*turn
		bx, bz := cx+r*math.Cos(bt), cz+r*math.Sin(bt)
		w := way{tunnel: tunnel{ax: ax, az: az, af: top, bx: bx, bz: bz, bf: wayFloor, wide: 3.5, key: uint32(i + 1), mouth: 20}, hex: h}
		if !full.wayFits(g, h, &w) || len(out) == 1 && wayNear(out[0], w) {
			continue
		}
		end := wayEnd(w, h)
		bends := descentBends(end, gc, math.Atan2(w.bz-w.az, w.bx-w.ax))
		if !l.descentFits(g, end, gc, bends) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// full is the land with every plot placed and no zone: what the ways in go
// by, so that they do not turn on who has joined.
func (l Land) full() Land { return Land{Seed: l.Seed, Players: MaxPlayers, Layout: l.Layout} }

// wayEnd is the chamber at the foot of a way in. The way ends just
// inside its wall, late enough that the chamber cannot open a two-block
// drop beside the last steps of the way.
func wayEnd(w way, h hexgrid.Hex) *chamber {
	d := math.Hypot(w.bx-w.ax, w.bz-w.az)
	return &chamber{x: w.bx + (w.bx-w.ax)/d*10, z: w.bz + (w.bz-w.az)/d*10, floor: wayFloor, rx: 11, rz: 11, high: 9, key: uint32(h.Q*31 + h.R)}
}

// wayNear reports whether two ways in come within 30 blocks of each
// other, ends or middles.
func wayNear(a, b way) bool {
	for _, p := range [][2]float64{{a.ax, a.az}, {a.bx, a.bz}, {(a.ax + a.bx) / 2, (a.az + a.bz) / 2}} {
		for _, q := range [][2]float64{{b.ax, b.az}, {b.bx, b.bz}, {(b.ax + b.bx) / 2, (b.az + b.bz) / 2}} {
			if math.Hypot(p[0]-q[0], p[1]-q[1]) < 30 {
				return true
			}
		}
	}
	return false
}

// WaysIn lists the ways in from the surface down to the caverns of a
// player's plot: for each, the middle of its floor where it starts on the
// ground and where it ends, deep in the rock, in blocks. Other land has
// none.
func (l Land) WaysIn(h hexgrid.Hex) [][2][3]float64 {
	if l.Kind(h) != Plot {
		return nil
	}
	var out [][2][3]float64
	for _, w := range l.waysIn(l.Grid(), h) {
		out = append(out, [2][3]float64{{w.ax, w.af, w.az}, {w.bx, w.bf, w.bz}})
	}
	return out
}

// wayFits reports whether a way in keeps clear of every road of l, the
// hearth, the Heart and the hexagon's border, and is dug only through dry
// ground.
func (l Land) wayFits(g hexgrid.Grid, h hexgrid.Hex, w *way) bool {
	cx, cz := g.Centre(h)
	length := math.Hypot(w.bx-w.ax, w.bz-w.az)
	// Each point of its middle line, with the width round it: that covers
	// its rounded ends too.
	for s := 0.0; s <= length; s++ {
		// Its width here, with the mouth and the wall's wander.
		wide := w.wide * 1.15 * (1 + 0.9*math.Max(0, 1-s/w.mouth))
		if s == 0 {
			wide = math.Max(wide, w.boulders()+2) // the boulders round the mouth
		}
		t := s / length
		px, pz := w.ax+(w.bx-w.ax)*t, w.az+(w.bz-w.az)*t
		for _, n := range h.Neighbours() {
			if l.Kind(n) == Heart && g.Outside(n, px, pz) < caveEdge+caveFade+wide {
				return false
			}
		}
		if g.Outside(h, px, pz) > -(wide + 4) {
			return false
		}
		// Where it is open to the sky, or close under the ground, no
		// road, hearth or water may be near it. Deeper, it is under
		// whole rock.
		roof := w.af + (w.bf-w.af)*t + tunnelHigh
		for d := -wide - 2; d <= wide+2; d += 2 {
			qx, qz := px+(w.bz-w.az)/length*d, pz-(w.bx-w.ax)/length*d
			ground := natural(l.Seed, qx, qz)
			if ground-roof >= wayCover {
				continue
			}
			if ground < WaterLevel+2 || math.Hypot(qx-cx, qz-cz) < hearthFlat+hearthEase+4 {
				return false
			}
			if r, _ := l.road(g, h, qx, qz); r < wayClear {
				return false
			}
		}
	}
	return true
}

// descend joins the chamber at the end of a way in down to the great
// cavern of its hexagon by walkable tunnels. The first goes on ahead of
// the way, turning one way or the other (back, it would pass under the
// way in, and the two would meet in a drop). Then, while the great
// cavern is too far down to reach at maxSlope, it winds on round the
// cavern, well out from its wall, a bend at a time, always the same way
// round, so it never meets itself.
func (c *caves) descend(end, gc *chamber, ahead float64, seed uint32) {
	bends := descentBends(end, gc, ahead)
	cur := end
	for _, next := range bends {
		c.chambers = append(c.chambers, next)
		c.join(cur, next, seed, true)
		cur = next
	}
	c.join(cur, gc, seed, true)
}

// descentBends works out the bends from an end chamber to its great
// cavern. Callers also use the plan to reject a way whose descent would
// be cut off where caverns narrow against the Heart or the world's edge.
func descentBends(end, gc *chamber, ahead float64) []*chamber {
	const bendR = 7.0
	drop := maxSlope * (bendFar - 0.7*(end.rx+bendR))
	var cur *chamber
	for _, side := range []float64{-1, 1} {
		a := ahead + side*bendTurn
		b := &chamber{x: end.x + bendFar*math.Cos(a), z: end.z + bendFar*math.Sin(a), floor: math.Ceil(end.floor - drop), rx: bendR, rz: bendR, high: 7, key: end.key*3 + 1}
		if cur == nil || math.Hypot(b.x-gc.x, b.z-gc.z) < math.Hypot(cur.x-gc.x, cur.z-gc.z) {
			cur = b
		}
	}
	bends := []*chamber{cur}
	// Round the cavern, the way the first bend went.
	turn := math.Atan2(cur.z-gc.z, cur.x-gc.x)
	spin := 1.0
	if (cur.x-end.x)*(gc.z-end.z)-(cur.z-end.z)*(gc.x-end.x) > 0 {
		spin = -1
	}
	around := math.Max(math.Hypot(cur.x-gc.x, cur.z-gc.z), math.Max(gc.rx, gc.rz)*1.2+12)
	step := 2 * math.Asin(math.Min(1, bendFar/(2*around)))
	target := gc.floor + gc.rise(0.7)
	for k := uint32(2); k < 12; k++ {
		run := math.Hypot(cur.x-gc.x, cur.z-gc.z) - 0.7*(bendR+math.Min(gc.rx, gc.rz))
		if cur.floor-target <= maxSlope*run {
			break
		}
		turn += spin * step
		next := &chamber{x: gc.x + around*math.Cos(turn), z: gc.z + around*math.Sin(turn), rx: bendR, rz: bendR, high: 7, key: end.key*3 + k}
		run = math.Hypot(next.x-cur.x, next.z-cur.z) - 0.7*2*bendR
		next.floor = math.Ceil(math.Max(target, cur.floor-maxSlope*run))
		bends = append(bends, next)
		cur = next
	}
	return bends
}

// descentFits reports whether every step of a planned descent lies where
// caverns are whole. The boundary is structural, so the answer depends on
// the ring and seed geometry, not on which plots have been placed.
func (l Land) descentFits(g hexgrid.Grid, end, gc *chamber, bends []*chamber) bool {
	from := end
	for _, to := range append(bends, gc) {
		dx, dz := to.x-from.x, to.z-from.z
		length := math.Hypot(dx, dz)
		for s := 0.0; s <= length; s++ {
			x, z := from.x+dx*s/length, from.z+dz*s/length
			if l.caveRoom(g, g.At(x, z), x, z) < 1 {
				return false
			}
		}
		from = to
	}
	return true
}

// join adds a tunnel between two chambers, from a point of each one's
// floor towards the other. A tunnel that would be steeper than maxSlope
// is left out, unless down is set: then it falls at maxSlope from a, and
// may come out high in b's wall.
func (c *caves) join(a, b *chamber, seed uint32, down bool) {
	if a == nil || b == nil || a == b {
		return
	}
	dx, dz := b.x-a.x, b.z-a.z
	d := math.Hypot(dx, dz)
	if d < 1 || d > 2.4*caveCell {
		return
	}
	ux, uz := dx/d, dz/d
	ax, az, af := a.edge(ux, uz)
	bx, bz, bf := b.edge(-ux, -uz)
	run := math.Hypot(bx-ax, bz-az)
	if run < 1 {
		return
	}
	if slope := math.Abs(bf-af) / run; slope > maxSlope {
		if !down || bf > af {
			return
		}
		bf = math.Ceil(af - maxSlope*run)
	}
	key := a.key*31 + b.key
	c.tunnels = append(c.tunnels, tunnel{ax: ax, az: az, af: af, bx: bx, bz: bz, bf: bf, wide: 3 + 1.2*hash(int(key), 0, seed+saltCaveLink), key: key})
}

// edge is a point on the chamber's floor towards (ux, uz), well inside its
// wall, and the floor's height there.
func (ch *chamber) edge(ux, uz float64) (x, z, floor float64) {
	const q = 0.7
	x, z = ch.x+ux*q*ch.rx, ch.z+uz*q*ch.rz
	return x, z, math.Floor(ch.floor + ch.rise(q))
}

// rise is how far the floor has risen at q, the share of the way from the
// middle to the wall.
func (ch *chamber) rise(q float64) float64 { return 0.25 * ch.high * q * q * q * q }

// carve gives the air the chamber makes in the column at (x, z), as the
// floor and the roof: blocks from lo up to, not including, hi. room shrinks
// the chamber, from 1 (whole) to 0 (none).
func (ch *chamber) carve(x, z int, room float64) (lo, hi int) {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	dx, dz := (fx-ch.x)/ch.rx, (fz-ch.z)/ch.rz
	if dx*dx+dz*dz >= 1.44 || room <= 0 {
		return 0, 0
	}
	// The wall wanders in and out, so the chamber is not a clean ellipse.
	wall := 1 + 0.2*(valueNoise(fx/9, fz/9, ch.key+saltCaveWall)-0.5)
	q := math.Sqrt(dx*dx+dz*dz) / (wall * room)
	if q >= 1 {
		return 0, 0
	}
	floor := ch.floor + ch.rise(q)
	roof := ch.floor + ch.high*math.Sqrt(1-q*q)*(1+0.24*(valueNoise(fx/6, fz/6, ch.key+saltCaveWall+1)-0.5))
	// Here and there a spike hangs from the roof.
	if hash(x, z, ch.key+saltCaveWall+2) < 0.03 {
		roof -= 1 + 3*hash(z, x, ch.key)
	}
	if ch.ceiling > 0 {
		roof = math.Min(roof, ch.ceiling)
	}
	lo, hi = int(math.Floor(floor)), int(math.Floor(roof))
	if hi <= lo {
		return 0, 0
	}
	return lo, hi
}

// water gives the water a basin of the chamber ch puts in the column at
// (x, z): from lo up to, not including, hi. It holds water only where the
// chamber is carved with its floor at the basin's level, and its surface
// is one block under that floor.
func (b *basin) water(ch *chamber, x, z int, room float64) (lo, hi int) {
	dx, dz := (float64(x)+0.5-b.x)/b.rx, (float64(z)+0.5-b.z)/b.rz
	q := dx*dx + dz*dz
	if q >= 1 {
		return 0, 0
	}
	if f, r := ch.carve(x, z, room); r <= f || f != b.level {
		return 0, 0
	}
	deep := math.Max(1, math.Round(b.deep*(1-q)))
	return b.level - int(deep), b.level
}

// carve gives the air the tunnel makes in the column at (x, z).
func (t *tunnel) carve(x, z int, room float64) (lo, hi int) {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	dx, dz := t.bx-t.ax, t.bz-t.az
	length2 := dx*dx + dz*dz
	s := math.Min(1, math.Max(0, ((fx-t.ax)*dx+(fz-t.az)*dz)/length2))
	px, pz := t.ax+dx*s, t.az+dz*s
	wide := t.wide * room * (1 + 0.25*(valueNoise(fx/5, fz/5, t.key+saltCaveWall)-0.5))
	if t.mouth > 0 {
		// A way in opens wide at the ground, so it is seen from afar.
		wide *= 1 + 0.9*math.Max(0, 1-s*math.Sqrt(length2)/t.mouth)
	}
	d := math.Hypot(fx-px, fz-pz) / wide
	if d >= 1 || wide <= 0 {
		return 0, 0
	}
	floor := math.Floor(t.af + (t.bf-t.af)*s)
	roof := floor + 2 + (tunnelHigh-2)*math.Sqrt(1-d*d)
	return int(floor), int(roof)
}

// boulder is how tall a boulder stands on the column at (x, z), by the
// mouth of a way in, so it is seen from afar; 0 for none. Five stand in a
// half ring round the mouth, on the side away from the way down.
func (w *way) boulder(x, z int) int {
	turn := math.Atan2(w.bz-w.az, w.bx-w.ax)
	for k := range 5 {
		a := turn + math.Pi*(0.55+0.9*float64(k)/4)
		r := w.boulders()
		bx, bz := int(math.Floor(w.ax+r*math.Cos(a))), int(math.Floor(w.az+r*math.Sin(a)))
		if x-bx >= 0 && x-bx <= 1 && z-bz >= 0 && z-bz <= 1 {
			return 2 + k%2
		}
	}
	return 0
}

// boulders is how far from the start of a way in its boulders stand.
func (w *way) boulders() float64 { return w.wide*1.9 + 3 }

// reach is the box of columns a tunnel may carve.
func (t *tunnel) reach() (x0, z0, x1, z1 float64) {
	m := t.wide*1.2*1.9 + 6 // a way in's mouth, and the boulders by it
	return math.Min(t.ax, t.bx) - m, math.Min(t.az, t.bz) - m, math.Max(t.ax, t.bx) + m, math.Max(t.az, t.bz) + m
}

// reach is the box of columns a chamber may carve.
func (ch *chamber) reach() (x0, z0, x1, z1 float64) {
	return ch.x - 1.2*ch.rx, ch.z - 1.2*ch.rz, ch.x + 1.2*ch.rx, ch.z + 1.2*ch.rz
}

// index notes, for each column of chunks, the caverns that may carve in it.
func (c *caves) index() {
	c.nearChambers = map[[2]int][]*chamber{}
	c.nearTunnels = map[[2]int][]*tunnel{}
	c.nearWays = map[[2]int][]*way{}
	each := func(x0, z0, x1, z1 float64, add func(k [2]int)) {
		const n = world.ChunkSize
		for cx := max(0, int(x0)/n); cx <= min(world.WorldChunksX-1, int(x1)/n); cx++ {
			for cz := max(0, int(z0)/n); cz <= min(world.WorldChunksZ-1, int(z1)/n); cz++ {
				add([2]int{cx, cz})
			}
		}
	}
	for _, ch := range c.chambers {
		x0, z0, x1, z1 := ch.reach()
		each(x0, z0, x1, z1, func(k [2]int) { c.nearChambers[k] = append(c.nearChambers[k], ch) })
	}
	for i := range c.tunnels {
		t := &c.tunnels[i]
		x0, z0, x1, z1 := t.reach()
		each(x0, z0, x1, z1, func(k [2]int) { c.nearTunnels[k] = append(c.nearTunnels[k], t) })
	}
	for i := range c.ways {
		w := &c.ways[i]
		x0, z0, x1, z1 := w.reach()
		each(x0, z0, x1, z1, func(k [2]int) { c.nearWays[k] = append(c.nearWays[k], w) })
	}
}

// settleWater keeps only the basins that hold their water: none of the
// rock round a basin, beside it or under it, is carved by another cavern.
// It looks at the caverns whole, wherever they are carved, so whether a
// basin holds water does not depend on which land is placed. Ways in are
// left out: they never reach as deep as a basin.
func (c *caves) settleWater() {
	c.index()
	var poured []fall
	apart := func(f fall) bool {
		for _, o := range poured {
			if f.x-3 < o.x+o.size+3 && o.x-3 < f.x+f.size+3 && f.z-3 < o.z+o.size+3 && o.z-3 < f.z+f.size+3 {
				return false
			}
		}
		return true
	}
	for _, ch := range c.chambers {
		kept := ch.basins[:0]
		for _, b := range ch.basins {
			if c.holds(ch, &b) {
				kept = append(kept, b)
			}
		}
		ch.basins = kept
		// A waterfall is kept only with its source and its pool: every
		// column of it lands in the pool, the pool holds, and the source
		// fits in whole rock over the roof.
		falls := ch.falls[:0]
		for _, f := range ch.falls {
			// Two falls side by side would share their sources.
			if apart(f) && c.fed(ch, &f) && c.holds(ch, &f.pool) {
				ch.basins = append(ch.basins, f.pool)
				falls = append(falls, f)
				poured = append(poured, f)
			}
		}
		ch.falls = falls
	}
}

// fed finds the source of a waterfall, setting f.top, and reports whether
// it and the pool under the fall are as they must be.
func (c *caves) fed(ch *chamber, f *fall) bool {
	// The source is over the chamber's roof where it is highest under the
	// source and the rock round it, so the chamber has rock beside it too.
	top := 0
	for x := f.x - 2; x < f.x+f.size+2; x++ {
		for z := f.z - 2; z < f.z+f.size+2; z++ {
			lo, hi := ch.carve(x, z, 1)
			if f.in(x, z) {
				if hi <= lo {
					return false // no roof to pour from
				}
				if a, e := f.pool.water(ch, x, z, 1); e <= a {
					return false // it would land beside the pool
				}
			}
			top = max(top, hi+1) // a block of rock under the rim
		}
	}
	// The source stays in its chamber's layer of chunks, under caveTop,
	// and has rock round it, over it and under its rim.
	limit := caveTop
	if ch.ceiling > 0 {
		limit = min(limit, int(ch.ceiling)+2)
	}
	deep := min(sourceDeep, limit-top)
	if deep < 1 {
		return false
	}
	for x := f.x - 2; x < f.x+f.size+2; x++ {
		for z := f.z - 2; z < f.z+f.size+2; z++ {
			k := [2]int{x / world.ChunkSize, z / world.ChunkSize}
			for _, o := range c.nearChambers[k] {
				if a, e := o.carve(x, z, 1); a < top+deep+1 && e > top-1 {
					return false
				}
				// Nor a lake dug into the rock round it.
				for i := range o.basins {
					if a, e := o.basins[i].water(o, x, z, 1); a < top+deep+1 && e > top-1 {
						return false
					}
				}
			}
			for _, t := range c.nearTunnels[k] {
				if a, e := t.carve(x, z, 1); a < top+deep+1 && e > top-1 {
					return false
				}
			}
		}
	}
	f.top, f.deep = top, deep
	return true
}

// holds reports whether the basin b of chamber ch holds its water.
func (c *caves) holds(ch *chamber, b *basin) bool {
	// Only deep chambers hold water: no way in ever reaches as deep.
	if b.level > wayFloor-12 || b.level-int(b.deep)-2 < caveBottom {
		return false
	}
	type span struct{ lo, hi int }
	wet := func(x, z int) span {
		lo, hi := b.water(ch, x, z, 1)
		return span{lo, hi}
	}
	// carvedBy reports whether any cavern carves the column at (x, z)
	// between lo and hi.
	carvedBy := func(x, z, lo, hi int) bool {
		if lo >= hi {
			return false
		}
		k := [2]int{x / world.ChunkSize, z / world.ChunkSize}
		for _, o := range c.nearChambers[k] {
			// The chamber itself too: where its floor is lower than the
			// basin's level, the basin would spill into it.
			if a, e := o.carve(x, z, 1); a < hi && e > lo {
				return true
			}
		}
		for _, t := range c.nearTunnels[k] {
			if a, e := t.carve(x, z, 1); a < hi && e > lo {
				return true
			}
		}
		return false
	}
	x0, x1 := int(b.x-b.rx)-1, int(b.x+b.rx)+1
	z0, z1 := int(b.z-b.rz)-1, int(b.z+b.rz)+1
	any := false
	for x := x0; x <= x1; x++ {
		for z := z0; z <= z1; z++ {
			w := wet(x, z)
			if w.hi <= w.lo {
				continue
			}
			any = true
			// The water itself, and the rock under it.
			if carvedBy(x, z, w.lo-1, w.hi) {
				return false
			}
			// The rock beside it, as deep as it is not water there too.
			for _, n := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				o := wet(x+n[0], z+n[1])
				lo, hi := w.lo, w.hi
				if o.hi > o.lo {
					hi = min(hi, o.lo)
				}
				if carvedBy(x+n[0], z+n[1], lo, hi) {
					return false
				}
			}
		}
	}
	return any
}

// room is how much of a cavern the column at (x, z) of hexagon h may hold:
// 0 for none (the Heart, land that is not plots or fog), 1 for all, and
// between those as the caverns narrow before the Heart and the ring that
// never holds land.
func (l Land) room(g hexgrid.Grid, h hexgrid.Hex, kinds map[hexgrid.Hex]Kind, fx, fz float64) float64 {
	kind := func(h hexgrid.Hex) Kind {
		k, ok := kinds[h]
		if !ok {
			k = l.Kind(h)
			kinds[h] = k
		}
		return k
	}
	if k := kind(h); k != Plot && k != Fog && k != Bog && k != Meadow && k != Crags && k != Amberwood && k != Mountain {
		return 0
	}
	return l.caveRoom(g, h, fx, fz)
}

// caveRoom is the structural room for a cavern, independent of which
// plots are placed: rings 4 and 5 hold caverns, narrowed against the
// Heart and ring 6. Land.room separately checks that land exists there.
func (l Land) caveRoom(g hexgrid.Grid, h hexgrid.Hex, fx, fz float64) float64 {
	if l.Layout.InHeart(h) || h.Ring() > plotRings+1 {
		return 0
	}
	edge := math.Inf(1)
	for _, n := range h.Neighbours() {
		if l.Layout.InHeart(n) || n.Ring() > plotRings+1 {
			edge = math.Min(edge, g.Outside(n, fx, fz))
		}
	}
	return smoothstep(caveEdge, caveEdge+caveFade, edge)
}

// emberAt reports whether the rock at (x, y, z), on a cavern's roof or
// floor, is ember ore. It comes in clusters.
func emberAt(seed uint32, x, y, z int, roof bool) bool {
	n := valueNoise(float64(x)/4+float64(y)*0.31, float64(z)/4-float64(y)*0.17, seed+saltCaveOre)
	limit := 0.72
	if !roof {
		limit = 0.85
	}
	return n > limit && hash(x+y*31, z, seed+saltCaveOre+1) < 0.3
}

// carveColumn carves the caverns in the column at (x, z) of hexagon h of
// the world w, whose rock is laid. buf is scratch room, WorldSizeY long.
// ways says whether the ways in are carved too.
func (l Land) carveColumn(w *world.World, c *caves, g hexgrid.Grid, h hexgrid.Hex, kinds map[hexgrid.Hex]Kind, x, z int, buf []uint8, ways bool) {
	const (
		rock = iota
		air
		water
		falling // a waterfall's falling water, which a source feeds (#388)
	)
	room := l.room(g, h, kinds, float64(x)+0.5, float64(z)+0.5)
	if room <= 0 {
		return
	}
	k := [2]int{x / world.ChunkSize, z / world.ChunkSize}
	lowest, highest := world.WorldSizeY, 0
	mark := func(lo, hi int, as uint8) {
		lo, hi = max(lo, caveBottom), min(hi, world.WorldSizeY)
		for y := lo; y < hi; y++ {
			if as == water || buf[y] == rock || as == falling && buf[y] == air {
				buf[y] = as
			}
		}
		if lo < hi {
			lowest, highest = min(lowest, lo), max(highest, hi)
		}
	}
	for _, ch := range c.nearChambers[k] {
		lo, hi := ch.carve(x, z, room)
		mark(lo, min(hi, caveTop), air)
	}
	for _, t := range c.nearTunnels[k] {
		lo, hi := t.carve(x, z, room)
		mark(lo, min(hi, caveTop), air)
	}
	if ways {
		for _, t := range c.nearWays[k] {
			if t.hex != h {
				continue
			}
			lo, hi := t.carve(x, z, 1)
			mark(lo, hi, air)
			if high := t.boulder(x, z); high > 0 {
				// On the ground, which is laid already.
				top := w.Ceiling(x, z)
				for top > 0 && w.At(x, top-1, z) == world.Air {
					top--
				}
				for y := top; y < top+high; y++ {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	if lowest >= highest {
		return
	}
	// Water: the basins, and the falls from roof to floor. Round a fall,
	// lamps of ember ore in the roof and by its pool.
	lampRoof, lampFloor := false, false
	for _, ch := range c.nearChambers[k] {
		for i := range ch.basins {
			lo, hi := ch.basins[i].water(ch, x, z, room)
			mark(lo, hi, water)
		}
		for _, f := range ch.falls {
			d := f.from(x, z)
			lampRoof = lampRoof || d < float64(f.size)/2+1.5
			lampFloor = lampFloor || d > float64(f.size)/2+2.5 && d < float64(f.size)/2+4 && hash(x, z, l.Seed+saltCaveOre+2) < 0.5
			if f.source(x, z) {
				mark(f.top, f.top+f.deep, water)
			}
			if !f.in(x, z) {
				continue
			}
			if lo, hi := ch.carve(x, z, room); hi > lo {
				mark(lo, f.top, falling)
			}
		}
	}
	// A waterfall stops where something else is carved under its foot: no
	// water hangs over air.
	for y := lowest; y < highest; y++ {
		if (buf[y] == water || buf[y] == falling) && buf[y-1] == air {
			buf[y] = air
		}
	}
	ore := func(y int, roof, lamp bool) {
		if y >= 0 && y < len(buf) && buf[y] == rock && w.At(x, y, z) == world.Stone && (lamp || emberAt(l.Seed, x, y, z, roof)) {
			w.Set(x, y, z, world.EmberOre)
		}
	}
	for y := lowest; y < highest; y++ {
		switch buf[y] {
		case air:
			w.Set(x, y, z, world.Air)
			// Ember ore glows in the roof, and now and then in the floor.
			ore(y+1, true, lampRoof)
			ore(y-1, false, lampFloor)
		case water:
			w.Set(x, y, z, world.Water)
			ore(y+1, true, lampRoof)
		case falling:
			w.Set(x, y, z, world.Falling)
			ore(y+1, true, lampRoof)
		}
	}
	clear(buf[max(0, lowest-1):min(len(buf), highest+1)])
}
