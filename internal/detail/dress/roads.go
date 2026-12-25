package dress

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// roads dresses the ways of the world (docs/roads.md): the Rim
// Road, the lanes in from the plots and between them, the Causeway, the
// climb up the Crag and the sky bridges.
//
// Where a road runs is worked out from the same geometry the land is
// (hexgrid and worldgen.RimRoad); whether a block IS road is read from the
// block, so a road that was dug up or built over is not drawn.
// TestTheRoadsAreWhereTheLandLaysThem holds the two together.
//
// Files: roads.go has the materials, the places and what stands where;
// roads_rim.go the Rim Road, its decks and the Ember Rose; roads_lane.go
// the lanes; roads_giants.go the Causeway, the climb and the sky bridges;
// roads_flag.go the recipe of every other flagstone.

func roadsDefine(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "road." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

func roadsGlow(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "road." + name, RGB: [3]uint8{r, g, b}, Glow: true})
}

// The colours. Each group keeps near the mean of its block's own tile
// (stone 118, dirt 109 77 49, flagstone 83), so a road does not change
// colour where its detail ends.
var (
	roadsSett      = roadsDefine("sett", 124, 123, 122, detail.Speckle(16))
	roadsSettLight = roadsDefine("sett_light", 146, 142, 134, detail.Speckle(14))
	roadsSettDark  = roadsDefine("sett_dark", 100, 101, 108, detail.Speckle(16))
	roadsSettWarm  = roadsDefine("sett_warm", 143, 122, 98, detail.Speckle(16))
	roadsMoss      = roadsDefine("sett_moss", 92, 112, 66, detail.Speckle(22))
	roadsBed       = roadsDefine("bed", 80, 74, 66, detail.Speckle(16))
	roadsKerb      = roadsDefine("kerb", 168, 162, 149, detail.Speckle(12))

	roadsGiant     = roadsDefine("giant", 101, 98, 92, detail.Speckle(16))
	roadsGiantPale = roadsDefine("giant_pale", 118, 113, 104, detail.Speckle(14))
	roadsGiantDark = roadsDefine("giant_dark", 86, 84, 83, detail.Speckle(16))
	roadsGiantSeam = roadsDefine("giant_seam", 62, 60, 58, detail.Speckle(10))
	roadsWall      = roadsDefine("wall", 86, 85, 88, detail.Speckle(16))
	roadsWallLight = roadsDefine("wall_light", 116, 112, 106, detail.Speckle(14))
	roadsPlate     = roadsDefine("plate", 188, 180, 160, detail.Speckle(10))

	roadsEarth     = roadsDefine("earth", 122, 86, 54, detail.Speckle(20))
	roadsEarthPale = roadsDefine("earth_pale", 143, 106, 68, detail.Speckle(20))
	roadsEarthDark = roadsDefine("earth_dark", 94, 64, 40, detail.Speckle(18))
	roadsStraw     = roadsDefine("straw", 160, 124, 72, detail.Speckle(26))
	roadsPebble    = roadsDefine("pebble", 142, 124, 102, detail.Speckle(14))

	roadsBoardGrey  = roadsDefine("board_grey", 142, 122, 96, detail.Streaks(0, 22))
	roadsBoardNew   = roadsDefine("board_new", 190, 150, 96, detail.Streaks(0, 16))
	roadsBoardSouth = [4]detail.Material{
		roadsDefine("board_south", 168, 124, 74, detail.Streaks(2, 20)),
		roadsDefine("board_grey_south", 142, 122, 96, detail.Streaks(2, 22)),
		roadsDefine("board_dark_south", 138, 98, 56, detail.Streaks(2, 20)),
		roadsDefine("board_new_south", 190, 150, 96, detail.Streaks(2, 16)),
	}
	roadsBoardEast = [4]detail.Material{detail.Plank, roadsBoardGrey, detail.PlankDark, roadsBoardNew}

	roadsEmber     = roadsGlow("ember", 255, 172, 64)
	roadsEmberCore = roadsGlow("ember_core", 255, 226, 140)
	roadsFlameRed  = roadsDefine("flame_red", 190, 74, 40, detail.Speckle(12))
	roadsFlameGold = roadsDefine("flame_gold", 226, 164, 66, detail.Speckle(12))
	roadsChalk     = roadsDefine("chalk", 236, 234, 226, detail.Speckle(12))
)

// The salts of the choices, one each.
const (
	roadsSaltCourse = 0x726f0001 + iota
	roadsSaltTone
	roadsSaltKerb
	roadsSaltRagged
	roadsSaltPatch
	roadsSaltBoard
	roadsSaltSlab
	roadsSaltCrack
	roadsSaltKind
	roadsSaltMender
)

// What the land says of its roads, in blocks. roadHalfWidth and roadSway
// are worldgen's own, which it does not export.
const (
	roadsHalf    = 3.0
	roadsSway    = 9.0
	roadsReveal  = 372.0 // the Rise's crest, where the Keep appears
	roadsLanes   = worldgen.MaxPlayers
	roadsPiece   = 32  // how long a piece of a lane or of the ring is
	roadsPostAt  = 328 // the signposts' distance from the middle
	roadsHearth  = 11  // no rut nearer than this to a hearth
	roadsRimFade = 331 // nor nearer than this to the middle
)

// roadsKind is which of the ways a place is of.
type roadsKind uint8

const (
	roadsRim roadsKind = iota
	roadsLane
	roadsCauseway
	roadsClimb
	roadsSky
)

// roads is one piece of the ways: an arc of the Rim Road, 32 blocks of a
// lane, the Causeway, a ledge of the climb or a sky bridge.
type roads struct {
	way    *roadsWay
	kind   roadsKind
	lo, hi [3]int
	lines  []*roadsLine // lane: the lines that pass near
	ledge  keep.Ledge
	ramp   keep.Ramp
	marks  map[[2]int]roadsMark // climb and sky: their own, for ledges overlap in the plan
}

// roadsWay is the whole layout, made once for a world and read only.
type roadsWay struct {
	x, y, z int // the Keep's plan's (0, 0, 0) in the world
	layout  hexgrid.Layout
	lines   []roadsLine
	// marks is what stands on a column of the Rim Road or a lane, by its
	// place in the plan.
	marks map[[2]int]roadsMark
	// mender is the column of the road mender's corner, on the ring.
	mender [2]int
}

// roadsLine is the middle line of one stretch of lane, in the plan's
// blocks: from (ax, az), length long, along (ux, uz).
type roadsLine struct {
	n              int // the plot whose lane to the Heart it is; 0 between two plots
	ax, az, ux, uz float64
	length         float64
	sways          bool
	patch          int // how large a patch of one material is, in small cubes
	border         float64
}

// roadsMark is a thing that stands on one column of a road.
type roadsMark struct {
	on   world.BlockID // the block it needs there; Air for any
	turn int           // the way its front faces
	draw func(s *roadsSpot)
}

func init() { detail.RegisterPlace("roads", roadsMake) }

func (r *roads) Name() string { return "roads" }

// PlainWhenCoarse: at 12 cm the joints and grooves are gone and a road
// would show less than its tile, for more quads than there are to spend
// (docs/detail.md, "Distance"). The ways are plain from Fine's reach on.
func (r *roads) PlainWhenCoarse() bool { return true }

func (r *roads) Bounds() (lo, hi [3]int) { return r.lo, r.hi }

func (r *roads) Claims(c *detail.Context) bool {
	px, pz := c.X-r.way.x, c.Z-r.way.z
	switch r.kind {
	case roadsRim:
		switch c.Block {
		case world.Stone, world.Planks:
			return roadsOnRim(px, pz) && c.Open(0, 1, 0)
		case world.Grass, world.Sand:
			return roadsThreshold(px, pz) && c.Open(0, 1, 0)
		}
	case roadsLane:
		if c.Block != world.Dirt && c.Block != world.Planks || !c.Open(0, 1, 0) || roadsRim2(px, pz) <= 650*650 {
			return false
		}
		_, d, _ := roadsNearest(r.lines, float64(px)+0.5, float64(pz)+0.5)
		return d <= roadsHalf
	case roadsCauseway:
		switch c.Block {
		case world.Flagstone:
			return px >= -5 && px < 5 && c.Open(0, 1, 0)
		case world.KeepStone:
			return px == -6 && c.Open(1, 0, 0) || px == 5 && c.Open(-1, 0, 0)
		}
	case roadsClimb:
		if c.Block != world.Flagstone && c.Block != world.KeepStone {
			return false
		}
		f, in := roadsFloorAt(&r.ledge, 2*px+1, 2*pz+1)
		if !in {
			return false
		}
		edge := r.ledge.Parapet > 0 && !roadsWithin(2*px+1, 2*pz+1, 2*(r.ledge.Outer-2))
		if c.Block == world.Flagstone {
			return !edge && c.Y-r.way.y == f-1 && c.Open(0, 1, 0)
		}
		return edge && c.Y-r.way.y == f+r.ledge.Parapet-1 && c.Open(0, 1, 0)
	case roadsSky:
		if c.Block != world.Flagstone && c.Block != world.KeepStone {
			return false
		}
		in, edge := roadsBridgeAt(&r.ramp, px, pz)
		if !in {
			return false
		}
		f := r.ramp.From[1]
		if c.Block == world.Flagstone {
			return !edge && c.Y-r.way.y == f-1 && c.Open(0, 1, 0)
		}
		return edge && r.ramp.Parapet > 0 && c.Y-r.way.y == f+r.ramp.Parapet-1 && c.Open(0, 1, 0)
	}
	return false
}

func (r *roads) Dress(c *detail.Context, out *detail.Block) {
	px, pz := c.X-r.way.x, c.Z-r.way.z
	marks := r.marks
	switch r.kind {
	case roadsRim:
		r.way.dressRim(c, &out.Grid, px, pz, out)
		marks = r.way.marks
	case roadsLane:
		r.dressLane(c, &out.Grid, px, pz, out)
		marks = r.way.marks
	case roadsCauseway:
		roadsDressCauseway(c, out, px, pz)
		return
	case roadsClimb:
		roadsDressClimb(c, &out.Grid, px, pz, r.ledge.Y[0] == r.ledge.Y[1])
	case roadsSky:
		roadsDressSky(c, &out.Grid, px, pz)
	}
	if m, ok := marks[[2]int{px, pz}]; ok && (m.on == world.Air || m.on == c.Block) {
		m.draw(&roadsSpot{c: c, out: out, turn: m.turn})
	}
}

// roadsMake lays out the ways of one world.
func roadsMake(site detail.Site) []detail.Place {
	w := &roadsWay{x: site.X, y: site.Y, z: site.Z, layout: hexgrid.Layout(site.Layout), marks: map[[2]int]roadsMark{}}
	w.layLines()
	w.markRim()
	w.markLanes()
	var out []detail.Place
	const low, high = worldgen.WaterLevel, 260
	add := func(r roads) {
		r.way = w
		out = append(out, &r)
	}
	box := func(x0, z0, x1, z1 float64, pad int) (lo, hi [3]int) {
		return [3]int{w.x + int(math.Floor(math.Min(x0, x1))) - pad, low, w.z + int(math.Floor(math.Min(z0, z1))) - pad},
			[3]int{w.x + int(math.Ceil(math.Max(x0, x1))) + pad, high, w.z + int(math.Ceil(math.Max(z0, z1))) + pad}
	}
	// The ring, in 64 arcs. An arc's bulge over its chord is half a block.
	const arcs = 64
	at := func(i int) (x, z float64) {
		b := 2 * math.Pi * float64(i) / arcs
		return worldgen.RimRoad * math.Sin(b), worldgen.RimRoad * math.Cos(b)
	}
	for i := 0; i < arcs; i++ {
		x0, z0 := at(i)
		x1, z1 := at(i + 1)
		lo, hi := box(x0, z0, x1, z1, 5)
		add(roads{kind: roadsRim, lo: lo, hi: hi})
	}
	for i := range w.lines {
		l := &w.lines[i]
		for s := 0.0; s < l.length; s += roadsPiece {
			x0, z0 := l.at(s)
			x1, z1 := l.at(math.Min(s+roadsPiece, l.length))
			lo, hi := box(x0, z0, x1, z1, 5)
			r := roads{kind: roadsLane, lo: lo, hi: hi}
			for k := range w.lines {
				if w.lines[k].passes(float64(lo[0]-w.x), float64(lo[2]-w.z), float64(hi[0]-w.x), float64(hi[2]-w.z)) {
					r.lines = append(r.lines, &w.lines[k])
				}
			}
			add(r)
		}
	}
	if site.Plan == nil {
		return out
	}
	for _, m := range site.Plan.Ramps {
		switch {
		case m.Name == "causeway":
			// Its foot is as high as the land is.
			add(roads{kind: roadsCauseway, ramp: m, lo: [3]int{w.x - 6, worldgen.Lift, w.z + 263}, hi: [3]int{w.x + 6, w.y + m.To[1] + 4, w.z + 318}})
		case m.From[1] == m.To[1] && m.Steps == 0:
			r := roads{kind: roadsSky, ramp: m, marks: map[[2]int]roadsMark{}}
			lo, hi := box(float64(m.From[0]), float64(m.From[2]), float64(m.To[0]), float64(m.To[2]), m.Width/2+1)
			lo[1], hi[1] = w.y+m.From[1]-1, w.y+m.From[1]+max(m.Parapet, 1)
			r.lo, r.hi = lo, hi
			roadsMarkSky(&r, site.Plan)
			add(r)
		}
	}
	for _, l := range site.Plan.Ledges {
		r := roads{kind: roadsClimb, ledge: l, marks: map[[2]int]roadsMark{}}
		x0, z0, x1, z1 := l.Outer, l.Outer, -l.Outer, -l.Outer
		for x := -l.Outer; x < l.Outer; x++ {
			for z := -l.Outer; z < l.Outer; z++ {
				if _, in := roadsFloorAt(&l, 2*x+1, 2*z+1); in {
					x0, z0, x1, z1 = min(x0, x), min(z0, z), max(x1, x+1), max(z1, z+1)
				}
			}
		}
		r.lo = [3]int{w.x + x0, w.y + min(l.Y[0], l.Y[1]) - 1, w.z + z0}
		r.hi = [3]int{w.x + x1, w.y + max(l.Y[0], l.Y[1]) + l.Parapet, w.z + z1}
		roadsMarkClimb(&r)
		add(r)
	}
	return out
}

// layLines lists every lane there can be, as worldgen's stretches do: one
// from each plot to the Rim Road, and one between each two plots side by
// side. A lane to a plot nobody has yet has no block of road, so it is
// never drawn.
func (w *roadsWay) layLines() {
	g, _ := hexgrid.ForAcres(hexgrid.PlotAcres, 0, 0)
	for n := 1; n <= roadsLanes; n++ {
		h := w.layout.Place(n)
		x, z := g.Centre(h)
		d := math.Hypot(x, z)
		l := roadsLineOf(x, z, x/d*worldgen.RimRoad, z/d*worldgen.RimRoad)
		l.n = n
		// Where it comes into the Heart.
		for s := l.length; s > 0; s-- {
			if px, pz := l.at(s); !w.layout.InHeart(g.At(px, pz)) {
				l.border = s + 1
				break
			}
		}
		w.lines = append(w.lines, l)
		for _, m := range h.Neighbours() {
			if k := w.layout.Index(m); k > n && k <= roadsLanes {
				bx, bz := g.Centre(m)
				b := roadsLineOf(x, z, bx, bz)
				b.sways, b.patch = true, 4
				w.lines = append(w.lines, b)
			}
		}
	}
}

func roadsLineOf(ax, az, bx, bz float64) roadsLine {
	l := roadsLine{ax: ax, az: az, length: math.Hypot(bx-ax, bz-az), patch: 4}
	l.ux, l.uz = (bx-ax)/l.length, (bz-az)/l.length
	// Within 17 degrees of the grid a rut's edge has few steps, and small
	// ones are cheap.
	if math.Min(math.Abs(l.ux), math.Abs(l.uz)) < 0.3 {
		l.patch = 2
	}
	return l
}

// at is the point s blocks along the middle line.
func (l *roadsLine) at(s float64) (x, z float64) {
	side := 0.0
	if l.sways {
		side = roadsSway * math.Sin(2*math.Pi*s/l.length)
	}
	return l.ax + l.ux*s + l.uz*side, l.az + l.uz*s - l.ux*side
}

// from gives how far along the line a point is, and how far to its side:
// worldgen.Land.road's own sum.
func (l *roadsLine) from(x, z float64) (s, dist, side float64) {
	along := (x-l.ax)*l.ux + (z-l.az)*l.uz
	s = math.Min(l.length, math.Max(0, along))
	side = (x-l.ax)*l.uz - (z-l.az)*l.ux
	if l.sways {
		side -= roadsSway * math.Sin(2*math.Pi*s/l.length)
	}
	return s, math.Hypot(side, along-s), side
}

// passes reports whether the lane comes into a box of columns.
func (l *roadsLine) passes(x0, z0, x1, z1 float64) bool {
	for s := 0.0; s <= l.length; s += 2 {
		if x, z := l.at(s); x > x0-roadsHalf-2 && x < x1+roadsHalf+2 && z > z0-roadsHalf-2 && z < z1+roadsHalf+2 {
			return true
		}
	}
	return false
}

// roadsNearest gives the lane nearest to a point, how far it is, and how
// far along it.
func roadsNearest(lines []*roadsLine, x, z float64) (best *roadsLine, dist, s float64) {
	dist = math.Inf(1)
	for _, l := range lines {
		if at, d, _ := l.from(x, z); d < dist {
			best, dist, s = l, d, at
		}
	}
	return best, dist, s
}

// roadsRim2 is the square of twice a column's middle's distance from the
// middle of the Heart: whole numbers, so the ring has one edge everywhere.
func roadsRim2(px, pz int) int { return (2*px+1)*(2*px+1) + (2*pz+1)*(2*pz+1) }

// roadsOnRim reports whether a column is of the Rim Road: 319 to 325 from
// the middle.
func roadsOnRim(px, pz int) bool {
	d := roadsRim2(px, pz)
	return d >= 638*638 && d <= 650*650
}

// roadsThreshold is the row of columns between the Rim Road and the
// Causeway, which the land leaves as grass.
func roadsThreshold(px, pz int) bool { return pz == 318 && px >= -6 && px < 6 }

// roadsWithin, roadsFloorAt and roadsBridgeAt are keep's own within,
// Ledge.floorAt and Ramp.spans' test of a column, which it does not
// export. TestTheRoadsAreWhereTheLandLaysThem holds them to the stamped
// Keep.
func roadsWithin(x2, z2, r2 int) bool { return x2*x2+z2*z2 <= r2*r2 }

func roadsFloorAt(l *keep.Ledge, x2, z2 int) (int, bool) {
	if !roadsWithin(x2, z2, 2*l.Outer) || roadsWithin(x2, z2, 2*l.Inner) {
		return 0, false
	}
	turn := l.From[0]*l.To[1] - l.From[1]*l.To[0]
	a, b := l.From[0]*z2-l.From[1]*x2, x2*l.To[1]-z2*l.To[0]
	if turn < 0 {
		a, b = -a, -b
	}
	if a < 0 || b < 0 || a+b == 0 {
		return 0, false
	}
	return l.Y[0] + fdiv((l.Y[1]-l.Y[0])*a, a+b), true
}

func roadsBridgeAt(m *keep.Ramp, px, pz int) (in, edge bool) {
	vx, vz := 2*(m.To[0]-m.From[0]), 2*(m.To[2]-m.From[2])
	l2 := vx*vx + vz*vz
	wx, wz := 2*px+1-2*m.From[0], 2*pz+1-2*m.From[2]
	t := wx*vx + wz*vz
	if t < 0 || t > l2 {
		return false, false
	}
	c := wx*vz - wz*vx
	d2 := (c*c + l2 - 1) / l2
	return d2 <= m.Width*m.Width, d2 > (m.Width-2)*(m.Width-2)
}

// roadsFacing gives the quarter turns that make a piece's front face the
// nearest of the four ways to (x, z).
func roadsFacing(x, z float64) int {
	switch {
	case math.Abs(z) >= math.Abs(x) && z > 0:
		return 0
	case math.Abs(z) >= math.Abs(x):
		return 2
	case x < 0:
		return 1
	}
	return 3
}

// roadsPointing gives the quarter turns that make a piece that runs east
// run the nearest of the four ways to (x, z).
func roadsPointing(x, z float64) int { return (roadsFacing(x, z) + 1) % 4 }

// roadsSpot is where a mark is being drawn: a block of road, seen from the
// middle of its top, with x to the right of the mark's own east, y up from
// the road and z to its front, in voxels.
type roadsSpot struct {
	c          *detail.Context
	out        *detail.Block
	turn       int
	dx, dy, dz int // where the group's own middle is moved to
}

func (s *roadsSpot) voxel(x, y, z int) (vx, vy, vz int) {
	x, z = x+s.dx, z+s.dz
	for t := 0; t < s.turn&3; t++ {
		x, z = -z, x
	}
	return 8 + x, detail.Voxels + y + s.dy, 8 + z
}

// put places a piece with its anchor at (x, y, z) of the spot, turned
// quarter quarter turns more than the spot.
func (s *roadsSpot) put(piece string, x, y, z, quarter int, mirror bool) {
	vx, vy, vz := s.voxel(x, y, z)
	s.out.Place(piece, vx, vy, vz, s.turn+quarter, mirror)
}

// clear reports whether a thing that covers x0 to x1 and z0 to z1 of the
// spot has road, or other solid ground, under all of it and nothing in it.
func (s *roadsSpot) clear(x0, x1, z0, z1 int) bool {
	ax, _, az := s.voxel(x0, 0, z0)
	bx, _, bz := s.voxel(x1, 0, z1)
	ax, bx, az, bz = fdiv(min(ax, bx), 16), fdiv(max(ax, bx), 16), fdiv(min(az, bz), 16), fdiv(max(az, bz), 16)
	if ax < -1 || bx > 1 || az < -1 || bz > 1 {
		return false
	}
	for x := ax; x <= bx; x++ {
		for z := az; z <= bz; z++ {
			if s.c.Open(x, 0, z) || !s.c.Open(x, 1, z) {
				return false
			}
		}
	}
	return true
}

// roadsProp is one of the shared pieces that stands alone: its name, how
// high it stands, and what of the ground it covers from its anchor.
type roadsProp struct {
	piece          string
	x0, x1, z0, z1 int
}

// stand places a prop, moved a little if there is no room, or nothing.
func (s *roadsSpot) stand(p roadsProp) bool {
	at := *s
	for _, d := range [][2]int{{0, 0}, {-4, 0}, {4, 0}, {0, 4}, {0, -4}, {-8, 0}, {8, 0}} {
		s.dx, s.dz = at.dx+d[0], at.dz+d[1]
		if s.clear(p.x0, p.x1, p.z0, p.z1) {
			s.put(p.piece, 0, 0, 0, 0, false)
			s.dx, s.dz = at.dx, at.dz
			return true
		}
	}
	s.dx, s.dz = at.dx, at.dz
	return false
}

var (
	roadsBench     = roadsProp{"bench", -22, 21, 0, 10}
	roadsTrough    = roadsProp{"road_trough", -13, 12, -6, 5}
	roadsPlanter   = roadsProp{"road_planter", -8, 7, -8, 7}
	roadsBarrel    = roadsProp{"barrel", -8, 7, -8, 8}
	roadsBarrow    = roadsProp{"road_barrow", -13, 14, -7, 6}
	roadsSettpile  = roadsProp{"road_settpile", -9, 8, -7, 6}
	roadsMallet    = roadsProp{"road_mallet", -2, 1, -4, 3}
	roadsBucket    = roadsProp{"bucket", -5, 4, -5, 4}
	roadsBasket    = roadsProp{"basket", -6, 5, -5, 4}
	roadsPinwheel  = roadsProp{"road_pinwheel", -6, 7, 0, 5}
	roadsSpyglass  = roadsProp{"keepext_spyglass", -6, 5, -12, 13}
	roadsMushrooms = roadsProp{"mushrooms", -8, 8, -6, 7}
	roadsFern      = roadsProp{"fern", -8, 9, -7, 9}
	roadsBoots     = roadsProp{"road_bootjack", -10, 11, -6, 7}
)

// roadsSign is the name of a lane's sign: painted, or cut in stone.
func roadsSign(n int, carved bool) string {
	if carved {
		return fmt.Sprintf("road_carved_%02d", n)
	}
	return fmt.Sprintf("road_sign_%02d", n)
}
