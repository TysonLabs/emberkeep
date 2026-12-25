package worldgen

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// MaxPlayers is how many players' hexagons the world has room for: 18 of
// the 24 places of ring 4, the ring round the Heart (#368). The ring after
// the last plots is room for the fogged land.
const MaxPlayers = 18

// MaxPlaced is the most hexagons that are placed: the Heart's, every
// player's (or the Home layout's rings of open land), the bog's, the meadow's, the crags', the Amberwood's and the mountain's.
const MaxPlaced = max(hexgrid.MostHeart+MaxPlayers, homeOpen) + bog.MaxHexes + meadow.MaxHexes + crags.MaxHexes + amberwood.MaxHexes + mountain.MaxHexes

// plotRings is the farthest ring that holds players' hexagons, in the Old
// layout, or open land, in the Home layout (TestTheHomeLayout).
var plotRings = hexgrid.Old.Place(MaxPlayers).Ring()

// RimRoad is the radius of the Rim Road, in blocks from the middle of the
// Heart: a paved ring road inside the Heart that every road from a plot
// comes in to (docs/keep.md). The Keep's Chasm and Crag lie inside it; the
// Keep's Causeway leaves it due south of the middle.
const RimRoad = 322.0

// The Rise (docs/keep.md "The Rise and the reveal"): a ridge round the
// Heart outside the Rim Road, riseHeight over the land at its crest,
// riseCrest blocks from the middle. Each road in from a plot climbs it
// and comes out of the trees on its crest, where the Keep appears at once
// over the Crag's cliff. It rises from riseFoot, past the Rim Road's
// shoulders, falls again by riseEnd, and fades out over riseFade blocks
// to the Heart's edge, so the players' land round the Heart is its own.
// No tree grows inside riseCrest + treesBack; past that the Heartwood is
// heartwood times as thick as other woods.
const (
	riseHeight = 12.0
	riseFoot   = RimRoad + roadHalfWidth + maxShoulder
	riseCrest  = 372.0
	riseEnd    = 425.0
	riseFade   = 30.0
	treesBack  = 6.0
	heartwood  = 3.0
)

// Kind is what a hexagon of land is.
type Kind uint8

const (
	// Beyond is land that does not exist: nothing is generated there.
	Beyond Kind = iota
	// Heart is the server's own land in the middle: the middle hexagon
	// and the six round it. Nobody may change it.
	Heart
	// Plot is a player's hexagon.
	Plot
	// Fog is generated land that nobody controls, next to a placed hexagon.
	// It is seen through fog and cannot be entered or changed.
	Fog
	// Bog is a hexagon of the Bubbling Bog (#567, bog.go): anyone may walk
	// there, and nobody may change it.
	Bog
	// Meadow is a hexagon of the Mossy Meadowlands (#570, meadow.go), as
	// open and as closed as the bog's.
	Meadow
	// Crags is a hexagon of the Goblin Crags (#575, crags.go), as open and
	// as closed as the bog's.
	Crags
	// Amberwood is a hexagon of the Whispering Amberwood (#576,
	// amberwood.go), as open and as closed as the bog's.
	Amberwood
	// Mountain is the hexagon of Dragon's Mountain Keep (#578, mountain.go),
	// as open and as closed as the bog's.
	Mountain
	// Wild is common land of the Home layout (home.go): anyone may walk
	// there and nobody may change it, until a player gets it as a plot.
	Wild
)

// Roads and hearths, in blocks.
const (
	// roadHalfWidth makes a road 6 blocks, 3 m, wide.
	roadHalfWidth = 3.0
	// roadShoulder is how far the ground beside a road is eased towards
	// it, at least; where the ground is far above or below the road the
	// shoulder is half as wide again as that height, up to maxShoulder, so
	// that it does not step more than 2 blocks at once.
	roadShoulder, maxShoulder = 4.0, 20.0
	// roadSway is how far a road swings to each side of the straight line.
	roadSway = 9.0
	// roadSmooth is how far along a road its height is averaged, each way.
	roadSmooth = 12
	// hearthFlat is the radius of the level ground at the middle of a
	// placed hexagon, and hearthEase how far beyond it the ground is eased.
	hearthFlat, hearthEase = 9.0, 18.0
	// hearthFloor is the radius of the flagstone floor at the middle.
	hearthFloor = 4.6
	// dry is the lowest height a road or a hearth stands at: its surface
	// is one block above the water.
	dry = WaterLevel + 2
)

// Land is the layout of a world: which hexagons exist, and whose they are.
// The zero value is a world with the heart alone and seed 0.
type Land struct {
	Seed     uint32
	Players  int // hexagons placed after the heart, at most MaxPlayers
	bog      bogHexes
	meadow   meadowHexes
	crags    cragsHexes
	amber    amberHexes
	mountain mountainHexes
	// Layout says which hexagons are the Heart's and the players'.
	Layout hexgrid.Layout
	// KeepStage is how far the Home Keep is rebuilt, 0 to MaxKeepStage. The
	// Old layout's stays 0.
	KeepStage uint8
	homes     bool // the players' hexagons are dressed, for a picture (homes.go)
}

// New returns the land for a seed and a number of players. The number is
// brought into the range from 0 to MaxPlayers. The land has no
// leveling zone: a world that is there already says where its zones are
// (WithZones), in its save and in the server's Welcome, and one made now is
// Fresh.
func New(seed uint32, players int) Land {
	return Land{Seed: seed, Players: min(max(players, 0), MaxPlayers), homes: previewHomes}
}

// Fresh returns the land of a world that is made now: as FreshHome: the
// Home layout with its leveling zones. Only what makes a new world calls it. For a world that is there already it would name land a
// zone that is not.
func Fresh(seed uint32, players int) Land {
	if previewOld || previewBog != nil || previewMeadow != nil || previewCrags != nil || previewAmberwood != nil || previewMountain != nil {
		return FreshOld(seed, players) // the previews of one zone put it on the Old layout's land
	}
	l := FreshHome(seed, players)
	l.KeepStage = previewKeepStage
	return l
}

// FreshOld is the land that a new world had before the Home layout (#549):
// the Old layout, with the zones where data/world/zones.json has them. For
// pictures of it (PreviewOld) and for tests: no world to keep is made with it.
func FreshOld(seed uint32, players int) Land {
	return New(seed, players).WithBog(zoneBog()...).WithMeadow(zoneMeadow()...).WithCrags(zoneCrags()...).WithAmberwood(zoneAmberwood()...).WithMountain(zoneMountain()...)
}

// Grid returns the layout of the hexagons. The heart is in the middle of the
// world.
func (l Land) Grid() hexgrid.Grid {
	g, _ := hexgrid.ForAcres(hexgrid.PlotAcres, world.WorldSizeX/2, world.WorldSizeZ/2)
	return g
}

// placed reports whether a hexagon is the Heart's or a player's.
func (l Land) placed(h hexgrid.Hex) bool {
	if l.Layout.InHeart(h) || h.Ring() > plotRings {
		return l.Layout.InHeart(h)
	}
	n := l.Layout.Index(h)
	return n > 0 && n <= l.Players
}

// hearth reports whether a hearth stands at the middle of a hexagon: the
// heart's, in the middle of the Heart, and each player's.
func (l Land) hearth(h hexgrid.Hex) bool {
	return h == hexgrid.Hex{} || !l.Layout.InHeart(h) && l.placed(h)
}

// placedHexes lists the placed hexagons: the Heart's, the middle first,
// then each player's in order.
func (l Land) placedHexes() []hexgrid.Hex {
	out := make([]hexgrid.Hex, 0, l.Layout.HeartHexes()+l.Players)
	out = append(out, l.Layout.Heart()...)
	for n := 1; n <= l.Players; n++ {
		out = append(out, l.Layout.Place(n))
	}
	return out
}

// Kind returns what a hexagon is.
func (l Land) Kind(h hexgrid.Hex) Kind {
	switch {
	case l.Layout.InHeart(h):
		return Heart
	case l.placed(h):
		return Plot
	case l.inBog(h):
		return Bog
	case l.inMeadow(h):
		return Meadow
	case l.inCrags(h):
		return Crags
	case l.inAmberwood(h):
		return Amberwood
	case l.inMountain(h):
		return Mountain
	case l.wild(h):
		return Wild
	}
	for _, n := range h.Neighbours() {
		if l.placed(n) || l.inZone(n) || l.wild(n) {
			return Fog
		}
	}
	return Beyond
}

// Owner returns the number of the player who owns a hexagon, from 1. It
// returns 0 for a hexagon that is no player's.
func (l Land) Owner(h hexgrid.Hex) int {
	if !l.Layout.InHeart(h) && l.placed(h) {
		return l.Layout.Index(h)
	}
	return 0
}

// HexAt returns the hexagon that holds the column at block coordinates
// (x, z).
func (l Land) HexAt(x, z int) hexgrid.Hex {
	return l.Grid().At(float64(x)+0.5, float64(z)+0.5)
}

// KindAt returns what the land is at the column (x, z).
func (l Land) KindAt(x, z int) Kind { return l.Kind(l.HexAt(x, z)) }

// column is what the generator decided for one column of land.
type column struct {
	height int           // solid blocks; the surface block is at height-1
	top    world.BlockID // the surface block
	bridge bool          // the surface is a deck over water, with water under it
}

// eased is the natural height with the Heart's Rise and the ground
// levelled round each hearth.
func (l Land) eased(g hexgrid.Grid, fx, fz float64) float64 {
	h := natural(l.Seed, fx, fz)
	hex := g.At(fx, fz)
	if l.Layout.InHeart(hex) {
		if l.Layout == hexgrid.Home {
			return float64(l.homeColumn(int(math.Floor(fx)), int(math.Floor(fz))).height)
		}
		h += l.rise(g, fx, fz)
	}
	if !l.hearth(hex) {
		return h
	}
	cx, cz := g.Centre(hex)
	level := math.Max(dry, natural(l.Seed, cx, cz))
	return level + (h-level)*smoothstep(hearthFlat, hearthFlat+hearthEase, math.Hypot(fx-cx, fz-cz))
}

// rise is how high the Rise lifts the land of the Heart at a point.
func (l Land) rise(g hexgrid.Grid, fx, fz float64) float64 {
	hx, hz := g.Centre(hexgrid.Hex{})
	d := math.Hypot(fx-hx, fz-hz)
	if d <= riseFoot || d >= riseEnd {
		return 0
	}
	h := riseHeight * (1 - smoothstep(riseCrest, riseEnd, d))
	if d < riseCrest {
		h = riseHeight * smoothstep(riseFoot, riseCrest, d)
	}
	// Faded out towards the Heart's edge: the distance to the nearest
	// hexagon round the Heart.
	edge := math.Inf(1)
	for _, n := range g.At(fx, fz).Neighbours() {
		if !l.Layout.InHeart(n) {
			edge = math.Min(edge, g.Outside(n, fx, fz))
		}
	}
	return h * smoothstep(0, riseFade, edge)
}

// treeChanceAt is the chance that a grass column at x, z grows a tree:
// none in the Heart inside the Rise's crest (the trees stop treesBack
// blocks before it, so nothing hides the Keep), the Heartwood's thicker
// woods past it, and treeChance elsewhere.
func (l Land) treeChanceAt(g hexgrid.Grid, x, z int) float64 {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	if !l.Layout.InHeart(g.At(fx, fz)) {
		return treeChance
	}
	if l.Layout == hexgrid.Home {
		return 0 // the Home Hex has its own trees (package homehex)
	}
	hx, hz := g.Centre(hexgrid.Hex{})
	if math.Hypot(fx-hx, fz-hz) < riseCrest+treesBack {
		return 0
	}
	return treeChance * heartwood
}

// stretch is a straight stretch of road from a to b, which may sway to
// each side of the straight line. A road to the Rim Road meets it at b:
// there its height eases to the Rim Road's, so the two meet without a
// step.
type stretch struct {
	ax, az, bx, bz float64
	sways          bool
	rimB           bool
	// profile is the height of a road of the Home layout, block by block
	// from a (homeLane.climb).
	profile []float64
}

// stretches lists the stretches of road that may pass through a placed
// hexagon. A road joins the middles of two neighbouring plots, swaying
// from side to side; and each plot next to the Heart has a road straight
// in to the Rim Road, towards the middle of the Heart. The Rim Road
// itself is a ring (see road); the Keep's Causeway (package keep) leaves
// it south of the middle. A road between two plots is the same stretch whichever
// of the two it is worked out from: from the other end, its sway is the
// same line.
func (l Land) stretches(g hexgrid.Grid, hex hexgrid.Hex) []stretch {
	if l.Layout == hexgrid.Home {
		return l.homeStretches(hex)
	}
	var out []stretch
	hx, hz := g.Centre(hexgrid.Hex{})
	in := func(h hexgrid.Hex) stretch {
		x, z := g.Centre(h)
		d := math.Hypot(x-hx, z-hz)
		return stretch{ax: x, az: z, bx: hx + (x-hx)/d*RimRoad, bz: hz + (z-hz)/d*RimRoad, rimB: true}
	}
	if !l.Layout.InHeart(hex) {
		ax, az := g.Centre(hex)
		for _, n := range hex.Neighbours() {
			if !l.Layout.InHeart(n) && l.placed(n) {
				bx, bz := g.Centre(n)
				out = append(out, stretch{ax: ax, az: az, bx: bx, bz: bz, sways: true})
			}
		}
		if hex.Ring() == l.Layout.HeartRings()+1 {
			out = append(out, in(hex))
		}
		return out
	}
	for n := 1; n <= l.Players; n++ {
		if h := l.Layout.Place(n); h.Ring() == l.Layout.HeartRings()+1 {
			out = append(out, in(h))
		}
	}
	return out
}

// road finds the road nearest to a point in a placed hexagon. It returns how
// far the point is from the road's middle line, and the height of the road
// there. With no road, the distance is infinite. The height is worked out
// only where it is needed, for a point nearer than roadHalfWidth +
// maxShoulder; farther away it is 0.
func (l Land) road(g hexgrid.Grid, hex hexgrid.Hex, fx, fz float64) (dist, height float64) {
	dist = math.Inf(1)
	var best stretch
	var bestS, bestLength float64
	for _, st := range l.stretches(g, hex) {
		length := math.Hypot(st.bx-st.ax, st.bz-st.az)
		ux, uz := (st.bx-st.ax)/length, (st.bz-st.az)/length
		along := (fx-st.ax)*ux + (fz-st.az)*uz
		if along < -roadHalfWidth-maxShoulder || along > length+roadHalfWidth+maxShoulder {
			continue
		}
		s := math.Min(length, math.Max(0, along))
		side := (fx-st.ax)*uz - (fz-st.az)*ux
		if st.sways {
			side -= sway(s, length)
		}
		if d := math.Hypot(side, along-s); d < dist {
			dist, best, bestS, bestLength = d, st, s, length
		}
	}
	rim := false
	if l.hasRim(hex) {
		hx, hz := g.Centre(hexgrid.Hex{})
		if d := math.Abs(math.Hypot(fx-hx, fz-hz) - RimRoad); d < dist {
			dist, rim = d, true
		}
	}
	if dist >= roadHalfWidth+maxShoulder {
		return dist, 0
	}
	if rim {
		hx, hz := g.Centre(hexgrid.Hex{})
		return dist, l.rimHeight(g, math.Atan2(fz-hz, fx-hx))
	}
	return dist, l.stretchHeight(g, best, bestS, bestLength)
}

// stretchHeight is the height of a stretch of road s blocks along it: the
// ground along its middle line, averaged so that it rises and falls gently,
// and never under water. Where it meets the Rim Road it eases to the Rim
// Road's height.
func (l Land) stretchHeight(g hexgrid.Grid, st stretch, s, length float64) float64 {
	if n := len(st.profile); n > 0 {
		i := min(int(s), n-2)
		return st.profile[i] + (st.profile[i+1]-st.profile[i])*min(s-float64(i), 1)
	}
	ux, uz := (st.bx-st.ax)/length, (st.bz-st.az)/length
	sum, count := 0.0, 0.0
	for k := -roadSmooth; k <= roadSmooth; k += 2 {
		t := math.Min(length, math.Max(0, s+float64(k)))
		px, pz := st.point(ux, uz, t, length)
		sum += math.Max(dry, l.eased(g, px, pz))
		count++
	}
	h := sum / count
	hx, hz := g.Centre(hexgrid.Hex{})
	const meet = 2 * roadSmooth
	if st.rimB {
		w := smoothstep(length-meet, length, s)
		h += (l.rimHeight(g, math.Atan2(st.bz-hz, st.bx-hx)) - h) * w
	}
	return h
}

// point is the point on the middle line of a stretch s blocks along it; it
// runs along the unit vector (ux, uz).
func (st stretch) point(ux, uz, s, length float64) (x, z float64) {
	if st.sways {
		return roadLine(st.ax, st.az, ux, uz, s, length)
	}
	return st.ax + ux*s, st.az + uz*s
}

// rimHeight is the height of the Rim Road at the angle a round the middle
// of the Heart, averaged along it as other roads are.
func (l Land) rimHeight(g hexgrid.Grid, a float64) float64 {
	hx, hz := g.Centre(hexgrid.Hex{})
	sum, count := 0.0, 0.0
	for k := -roadSmooth; k <= roadSmooth; k += 2 {
		t := a + float64(k)/RimRoad
		sum += math.Max(dry, l.eased(g, hx+RimRoad*math.Cos(t), hz+RimRoad*math.Sin(t)))
		count++
	}
	return sum / count
}

// hasRim reports whether a hexagon may hold a part of the Rim Road.
func (l Land) hasRim(hex hexgrid.Hex) bool { return l.HasKeep() && l.Layout.InHeart(hex) }

// onRim reports whether a point of the Heart is on the Rim Road.
func (l Land) onRim(g hexgrid.Grid, hex hexgrid.Hex, fx, fz float64) bool {
	if !l.hasRim(hex) {
		return false
	}
	hx, hz := g.Centre(hexgrid.Hex{})
	return math.Abs(math.Hypot(fx-hx, fz-hz)-RimRoad) <= roadHalfWidth
}

// shoulder is how wide the eased ground beside a road is, where the
// ground's own height is h and the road's road.
func shoulder(h, road float64) float64 {
	return math.Min(maxShoulder, math.Max(roadShoulder, 1.5*math.Abs(h-road)))
}

// sway is how far a road is to the side of the straight line, s blocks along
// a line of the given length. The road sways once to each side, and is on
// the straight line at both ends and at the border in the middle. Seen from
// the other end the sway is the same line.
func sway(s, length float64) float64 { return roadSway * math.Sin(2*math.Pi*s/length) }

// roadLine is the point on a road's middle line s blocks along it, for a
// road that starts at (ax, az) and runs along the unit vector (ux, uz).
func roadLine(ax, az, ux, uz, s, length float64) (x, z float64) {
	return ax + ux*s + uz*sway(s, length), az + uz*s - ux*sway(s, length)
}

// zoneColumn works out a column of a leveling zone's own ground.
func (l Land) zoneColumn(hex hexgrid.Hex, fx, fz float64) (c column, ok bool) {
	switch {
	case l.inBog(hex):
		return l.bogColumn(fx, fz), true
	case l.inMeadow(hex):
		return l.meadowColumn(fx, fz), true
	case l.inCrags(hex):
		return l.cragsColumn(fx, fz), true
	case l.inAmberwood(hex):
		return l.amberColumn(fx, fz), true
	case l.inMountain(hex):
		return l.mountainColumn(fx, fz), true
	}
	return column{}, false
}

// columnAt works out the column at (x, z). The land must exist there.
func (l Land) columnAt(g hexgrid.Grid, x, z int) column {
	fx, fz := float64(x)+0.5, float64(z)+0.5
	hex := g.At(fx, fz)
	if c, ok := l.zoneColumn(hex, fx, fz); ok {
		if l.Layout == hexgrid.Home {
			return l.onRamp(hex, fx, fz, c)
		}
		return c
	}
	if l.Layout == hexgrid.Home && l.Layout.InHeart(hex) {
		return l.homeColumn(x, z)
	}
	h := l.eased(g, fx, fz)
	c := column{height: int(h)}
	c.top = surface(l.Seed, x, z, c.height)
	if !l.placed(hex) && !l.wild(hex) {
		return c
	}
	fromHearth := math.Inf(1)
	if l.hearth(hex) {
		cx, cz := g.Centre(hex)
		fromHearth = math.Hypot(fx-cx, fz-cz)
	}
	// The level ground round a hearth stays level: there a road is only a
	// change of surface.
	level := fromHearth <= hearthFlat
	if d, road := l.road(g, hex, fx, fz); d <= roadHalfWidth {
		c.top = world.Dirt
		if l.onRim(g, hex, fx, fz) {
			c.top = world.Stone // the Rim Road is paved
		}
		if !level {
			c.height = int(road)
		}
		if h < WaterLevel {
			// Over water the road is a deck, with the water left under it.
			c.top, c.bridge = world.Planks, true
		}
	} else if w := shoulder(h, road); d < roadHalfWidth+w && h >= WaterLevel && !level {
		// Beside a road the ground is eased up or down to meet it.
		c.height = int(road + (h-road)*smoothstep(roadHalfWidth, roadHalfWidth+w, d))
		c.top = surface(l.Seed, x, z, c.height)
	}
	if fromHearth <= hearthFloor {
		c.top, c.bridge = world.Flagstone, false
	}
	return c
}

// Ground returns the number of solid blocks in the column at (x, z), with
// roads and hearths counted: the surface block is at Ground-1. Trees, water
// and the hearth's stones are not counted. Where no land exists it gives
// the natural height, as Height does.
func (l Land) Ground(x, z int) int {
	g := l.Grid()
	if l.Kind(g.At(float64(x)+0.5, float64(z)+0.5)) == Beyond {
		return Height(l.Seed, x, z)
	}
	return l.columnAt(g, x, z).height
}

// bounds returns the box of columns that holds every hexagon in the list,
// cut to the world.
func bounds(g hexgrid.Grid, hexes []hexgrid.Hex) (x0, z0, x1, z1 int) {
	x0, z0, x1, z1 = world.WorldSizeX, world.WorldSizeZ, 0, 0
	for _, h := range hexes {
		cx, cz := g.Centre(h)
		x0, x1 = min(x0, int(cx-g.Side)-1), max(x1, int(cx+g.Side)+2)
		z0, z1 = min(z0, int(cz-g.Across()/2)-1), max(z1, int(cz+g.Across()/2)+2)
	}
	return max(x0, 0), max(z0, 0), min(x1, world.WorldSizeX), min(z1, world.WorldSizeZ)
}

// Hexes lists every hexagon that exists: the Heart's, the players'
// hexagons in the order they were placed, the bog's, the meadow's, the crags', the Amberwood's, the mountain's,
// the wild ones, then the fogged ones.
func (l Land) Hexes() []hexgrid.Hex {
	out := l.openHexes()
	var fog []hexgrid.Hex
	seen := map[hexgrid.Hex]bool{}
	for _, h := range out {
		seen[h] = true
	}
	for _, h := range out {
		for _, n := range h.Neighbours() {
			if !seen[n] {
				seen[n] = true
				fog = append(fog, n)
			}
		}
	}
	return append(out, fog...)
}

// Generate builds the whole world.
func (l Land) Generate() *world.World {
	w := new(world.World)
	l.fill(w, l.Hexes())
	return w
}

// RockChunks is how many layers of chunks the rock under the land fills
// to the brim: every block below Lift is Stone.
const RockChunks = Lift / world.ChunkSize

// fill generates the land of the listed hexagons into w, with the Keep
// in the heart when the heart's middle is listed. Columns outside
// them are left alone, except under Lift: there the rock fills every chunk
// the land reaches into, whole, so it is stored as Stone alone
// (world.Chunk) and the land's edge has a straight foot. A chunk of the
// rock that holds blocks already is left as it is. Then the caverns are
// carved in the rock of the listed hexagons (caverns.go).
func (l Land) fill(w *world.World, hexes []hexgrid.Hex) {
	g := l.Grid()
	plain := l.WithBog().WithMeadow().WithCrags().WithAmberwood().WithMountain() // the zones replace the ordinary land at the end
	caves, kinds, buf := l.caverns(), map[hexgrid.Hex]Kind{}, make([]uint8, world.WorldSizeY)
	want := map[hexgrid.Hex]bool{}
	for _, h := range hexes {
		want[h] = true
	}
	x0, z0, x1, z1 := bounds(g, hexes)
	var reached [world.WorldChunksZ]bool // in this row of chunks
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if !want[g.At(float64(x)+0.5, float64(z)+0.5)] {
				continue
			}
			reached[z/world.ChunkSize] = true
			c := plain.columnAt(g, x, z)
			for y := Lift; y < max(c.height, WaterLevel); y++ {
				b := blockAt(c.top, c.height, y)
				if c.bridge && y < c.height-1 {
					b = world.Air
					if y < WaterLevel {
						b = world.Water
					}
					if bed := Height(l.Seed, x, z); y < bed {
						// The bed of the pond, sand over the rock.
						b = blockAt(world.Sand, bed, y)
					}
				}
				w.Set(x, y, z, b)
			}
		}
		if (x+1)%world.ChunkSize == 0 || x+1 == x1 {
			// This row of chunks is done: lay the rock under it, and store
			// the chunks that are all one block as that block alone.
			cx := x / world.ChunkSize
			for cz, in := range reached {
				for cy := range RockChunks {
					if in && w.Chunk(cx, cy, cz) == nil {
						w.FillChunk(cx, cy, cz, world.Stone)
					}
				}
			}
			reached = [world.WorldChunksZ]bool{}
			for cut := max(x0, cx*world.ChunkSize); cut <= x; cut++ {
				for z := z0; z < z1; z++ {
					if h := g.At(float64(cut)+0.5, float64(z)+0.5); want[h] {
						l.carveColumn(w, caves, g, h, kinds, cut, z, buf, true)
					}
				}
			}
			w.Settle(cx, z0/world.ChunkSize, cx+1, (z1-1)/world.ChunkSize+1)
		}
	}
	keep := want[hexgrid.Hex{}] && l.HasKeep() // the Keep stands in the heart
	if keep {
		l.stampKeep(w)
	} else if want[hexgrid.Hex{}] {
		l.buildHomeHex(w)
	}
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if h := g.At(float64(x)+0.5, float64(z)+0.5); want[h] && hash(x-landShift, z-landShift, l.Seed+saltTree) < plain.treeChanceAt(g, x, z) {
				plain.plantTree(w, x, z)
			}
		}
	}
	l.replaceBog(w, want)
	l.replaceMeadow(w, want)
	l.replaceCrags(w, want)
	l.replaceAmberwood(w, want)
	l.replaceMountain(w, want)
	l.layRamps(w, want)
	l.lightTrails(w, want)
	for _, h := range hexes {
		// The heart's own hearth stands in the Keep's Hearthyard
		// (docs/keep.md), on the Crag.
		if l.hearth(h) && !(keep && h == hexgrid.Hex{}) {
			cx, cz := g.Centre(h)
			x, z := int(cx), int(cz)
			buildHearth(w, x, l.Ground(x, z), z)
			if l.homes && !l.Layout.InHeart(h) {
				l.dressHome(w, g, h)
			}
		}
	}
	if keep {
		if x, y, z, ok := l.KeepHearth(); ok {
			buildHearth(w, x, y, z)
		}
	}
}

// buildHearth stands a hearth with its embers at x, y, z: a ring of
// stones, with logs laid in it round burning embers that light the land
// round it at night (#400). At the middle of a placed hexagon it stands
// on a floor of flagstones.
func buildHearth(w *world.World, x, y, z int) {
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			switch d := dx*dx + dz*dz; {
			case d == 0:
				w.Set(x+dx, y, z+dz, world.Embers)
			case d == 1:
				w.Set(x+dx, y, z+dz, world.Log)
			case d >= 4 && d <= 5:
				w.Set(x+dx, y, z+dz, world.Stone)
			}
		}
	}
}

// Top returns what the column at (x, z) shows from above, as the land is
// generated: the number of solid blocks, with roads and hearths counted,
// the surface block, and whether a tree grows from it. Water lies over a
// column lower than WaterLevel, except where a road is a deck over it.
// Changes players made are not counted. A picture of the land is drawn
// from it; nothing that runs the world uses it.
func (l Land) Top(g hexgrid.Grid, x, z int) (height int, top world.BlockID, tree bool) {
	c := l.columnAt(g, x, z)
	tree = c.top == world.Grass && !l.inZone(g.At(float64(x)+0.5, float64(z)+0.5)) && hash(x-landShift, z-landShift, l.Seed+saltTree) < l.treeChanceAt(g, x, z)
	return c.height, c.top, tree
}
