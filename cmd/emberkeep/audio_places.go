package main

import (
	"math"
	"slices"
	"strconv"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Where the keeper is, for the beds, the birds, the echo and the music, and
// what is heard from the things there: fires, water, the Keep's own things,
// and its animals and the land's.

// grounds are what a block is to a foot or a hammer: the endings of the
// movement and building sounds.
var grounds = map[world.BlockID]string{
	world.Grass: "grass", world.Dirt: "earth", world.Sand: "sand",
	world.Stone: "stone", world.Brick: "tile", world.EmberOre: "ember", world.Embers: "ember",
	world.Log: "wood", world.Planks: "wood", world.Timber: "wood", world.Crate: "wood", world.Barrel: "wood",
	world.Chest: "wood", world.Bookshelf: "wood", world.Torch: "wood",
	world.Leaves: "leaves", world.Ivy: "leaves",
	world.Lantern: "metal", world.Iron: "metal", world.IronBars: "metal", world.IronBarsZ: "metal",
	world.Lever: "metal", world.LeverPulled: "metal", world.GoldKey: "metal", world.GoldLock: "metal",
	world.LitWindow: "glass", world.StainedGlass: "glass",
	world.Banner: "cloth", world.BannerBlue: "cloth",
	world.RoofTile: "tile", world.Slate: "tile", world.Plaster: "stone",
	world.KeepStone: "stone", world.KeepStonePale: "stone", world.KeepStoneDark: "stone",
	world.CragRock: "stone", world.CragRockDark: "stone", world.Flagstone: "stone",
	world.MossStone: "stone", world.CrackedStone: "stone",
	world.Peat: "earth", world.PeatMoss: "earth", world.SwampSlate: "stone", world.BogPool: "earth",
	world.CypressLog: "wood", world.BogPlanks: "wood", world.CypressLeaves: "leaves", world.HangingVine: "leaves",
	world.LilyPad: "leaves", world.GlowStem: "leaves", world.GlowCapTeal: "leaves", world.GlowCapLime: "leaves",
	world.GlowShrooms: "leaves", world.BogLantern: "metal",
	world.Clover: "grass", world.MeadowGrass: "leaves", world.Reeds: "leaves",
	world.FlowerGold: "leaves", world.FlowerPink: "leaves", world.FlowerBlue: "leaves",
	world.GlassAqua: "glass", world.GlassLavender: "glass", world.GlassGold: "glass",
	world.CragEarth: "earth", world.CragScree: "stone", world.Terracotta: "stone", world.TerracottaPale: "stone",
	world.TerracottaDark: "stone", world.QuarrySlate: "stone", world.QuarrySlateDark: "stone", world.CrystalVein: "stone",
	world.CyanCrystal: "glass", world.CrystalShards: "glass", world.ScrapMetal: "metal", world.ScrapPlate: "metal",
	world.TentHide: "cloth", world.TentHideDark: "cloth", world.GoblinEmbers: "earth", world.CragScrub: "leaves", world.StakeTip: "wood",
	world.AmberLitter: "leaves", world.AmberMoss: "grass", world.AmberEarth: "earth", world.AmberBark: "wood",
	world.AmberLeavesGold: "leaves", world.AmberLeavesHoney: "leaves", world.AmberLeavesRusset: "leaves",
	world.ShrineStone: "stone", world.ShrineRune: "stone", world.BridgeStone: "stone",
	world.LanternCap: "cloth", world.LanternGill: "cloth", world.LanternShrooms: "leaves", world.LeafPile: "leaves", world.AmberFern: "leaves",
	world.Basalt: "stone", world.BasaltPale: "stone", world.AshEarth: "earth", world.MountainBrick: "stone", world.MountainBrickWorn: "stone",
	world.CourtPaving: "stone", world.DragonScale: "stone", world.DragonHorn: "stone", world.DragonEye: "glass", world.EmberVent: "earth",
	world.EmberCrack: "stone", world.FireBowl: "metal", world.SummitDoor: "metal", world.AshTuft: "leaves",
}

// groundOf gives what a block sounds like. A keeper's own painted block is
// wood, as a toy brick.
func groundOf(b world.BlockID) string {
	switch {
	case b.Liquid():
		return "water"
	case b >= world.CustomBase:
		return "wood"
	}
	if g := grounds[b]; g != "" {
		return g
	}
	return "stone"
}

// hitGround gives the hits.* sound of a ground: there is one for each that
// a fight tears up.
func hitGround(ground string) string {
	switch ground {
	case "stone", "wood", "earth", "sand", "snow", "leaves", "metal", "water":
		return ground
	case "grass":
		return "earth"
	case "cloth":
		return "soft"
	case "glass", "ember":
		return "crystal"
	}
	return "stone"
}

// keepThings are the Keep's own things that are heard, in blocks from the
// Keep's origin (Land.KeepOrigin): the pieces that data/audio/places/keep.json
// names, where the recipes of internal/detail/dress lay them, for the
// recipes keep no list. TestTheKeepsThingsAreWhereTheyAreHeard looks for
// each.
var keepThings = []struct {
	piece string
	at    [3]float64
}{
	{"hearthyard_spout_fall", [3]float64{0, 2.2, 142.5}},
	{"hearthyard_spout_fall", [3]float64{-4.5, 2.2, 147}},
	{"hearthyard_spout_fall", [3]float64{4.5, 2.2, 147}},
	{"hearthyard_spout_fall", [3]float64{0, 2.2, 151.4}},
	{"great_hall_log_burning", [3]float64{-44.5, 66, -33.8}},
	{"great_hall_log_burning", [3]float64{44.5, 66, -33.8}},
	{"great_hall_clock_giant", [3]float64{-42.4, 71, -33.5}},
	{"fourhalls_hearth", [3]float64{-61, 32, 28.5}},
	{"fourhalls_hearth", [3]float64{-124, 32, -29.5}},
	{"hearthfolk_oven", [3]float64{56, 0, 189}},
	{"hearthfolk_forge", [3]float64{139, 0, 134.1}},
	{"hearthfolk_kiln", [3]float64{100, 0, 98}},
	{"hearthfolk_kettle", [3]float64{-87, 0, 90.8}},
	{"caverns_kettle", [3]float64{175.5, -148, -167.5}},
	{"hearthfolk_bees", [3]float64{-22.9, 2.1, 175.6}},
	{"hearthfolk_bees", [3]float64{98.1, 1.6, 69.6}},
	{"hearthfolk_bees", [3]float64{-101.9, 1.6, 71.6}},
	{"hearthfolk_bees", [3]float64{-113.9, 1.6, 29.6}},
	{"hearthfolk_bees", [3]float64{-150.4, 1.6, 127.3}},
	{"hearthfolk_bees", [3]float64{-139.3, 2.5, 32.5}},
	{"hearthfolk_bees", [3]float64{-136, 2.5, 37.5}},
	{"hearthfolk_bees", [3]float64{-131, 2.8, 37.5}},
}

// homeKettle hangs by every keeper's own hearth.
const homeKettle = "builds_hearth_kettle"

// heardThing is a loop that stays where it is.
type heardThing struct {
	key, event string
	pos        [3]float64
	far2       float64 // how far it is heard, squared
}

const (
	// The box round the ears that is looked through for fires and water, in
	// blocks each way, and how many blocks of it in a frame.
	scanWide  = 26
	scanHigh  = 12
	scanBlock = 1800
	// scanCell is how near two fires are one: the nearest speaks for all in
	// a cube of so many blocks.
	scanCell = 8
	// zonesEvery is how often the zones are worked out, in seconds.
	zonesEvery = 0.3
	// shoreCells is how much open water near by makes a shore.
	shoreCells = 60
	// homeNear is how near a hearth it sounds of home, in blocks.
	homeNear = 15.0
)

type cellKey struct {
	event string
	at    [3]int
}

type placesHeard struct {
	set      bool                     // the tables below are made
	events   [world.CustomBase]string // by block
	kettle   string
	names    map[string]bool // the zones there are
	fixed    []heardThing
	falls    []keep.Fall            // the Keep's, in the world's blocks
	leveling map[hexgrid.Hex]string // the leveling zone of a hexagon (#607)
	hearths  [][2]float64
	heartsAt [2]float64 // the Keep's own hearth
	inKeep   bool       // the land has a Keep
	origin   [3]float64
	crag     float64 // the Crag's radius
	// hall is the great cavern: its middle, its reach, its bottom and its
	// top. The plan works it out anew each time it is asked.
	hall [5]float64

	// The scan of the blocks round the ears.
	base  [3]int
	next  int
	best  map[cellKey][3]float64
	water int
	found []heardThing
	wet   int

	zones   []string
	pending string
	nextZ   float64
	hour    float64
	hourSet bool
	tolls   int
	tollAt  float64

	board   bool
	cats    float64
	hen     float64
	animals map[*wildlife.Animal]*animalSound
}

type animalSound struct {
	pos    [3]float64
	call   float64
	flees  bool
	curled bool
	seen   bool
	speeds float64
}

// leave forgets what was near: the ears are in another world.
func (p *placesHeard) leave() {
	p.best, p.found, p.next, p.water, p.wet = nil, nil, 0, 0, 0
	p.zones, p.pending, p.nextZ = nil, "", 0
	p.hourSet, p.tolls = false, 0
	p.animals = map[*wildlife.Animal]*animalSound{}
}

// make reads the tables once: which blocks and pieces are heard, and where
// the Keep's are.
func (p *placesHeard) make(g *game) {
	p.set = true
	p.names = map[string]bool{}
	for _, z := range audio.Zones {
		p.names[z] = true
	}
	t := audio.Built()
	pieces := map[string]string{}
	for _, pl := range t.Places {
		for _, s := range pl.Sources {
			for _, n := range s.Blocks {
				for _, b := range audio.BlocksNamed(n) {
					p.events[b] = s.Event
				}
			}
			for _, n := range s.Pieces {
				pieces[n] = s.Event
			}
		}
	}
	p.kettle = pieces[homeKettle]
	p.hearths = g.land.Hearths()
	p.leveling = map[hexgrid.Hex]string{}
	for _, z := range mapZones(g.land).All() {
		for _, h := range z.Hexes {
			p.leveling[h] = z.ID
		}
	}
	far := func(event string) float64 {
		if e := t.Events[event]; e != nil && e.Distance != nil {
			return e.Distance.Far * e.Distance.Far
		}
		return 0
	}
	add := func(event string, at [3]float64) {
		if event != "" {
			p.fixed = append(p.fixed, heardThing{"fixed " + strconv.Itoa(len(p.fixed)), event, at, far(event)})
		}
	}
	x, _, z, ok := g.land.KeepHearth()
	if !ok {
		return
	}
	p.heartsAt = [2]float64{float64(x) + 0.5, float64(z) + 0.5}
	ox, oy, oz := g.land.KeepOrigin()
	if p.inKeep = g.land.HasKeep(); p.inKeep { // else it is the Home Hex (#549)
		p.origin = [3]float64{float64(ox), float64(oy), float64(oz)}
		if _, _, inner, _, _, _, ok := g.land.KeepMist(); ok {
			p.crag = float64(inner)
		}
		if x, z, reach, bottom, top, ok := g.land.KeepHall(); ok {
			p.hall = [5]float64{x, z, reach, bottom, top}
		}
		for _, k := range keepThings {
			add(pieces[k.piece], [3]float64{float64(ox) + k.at[0], float64(oy) + k.at[1] + 0.5, float64(oz) + k.at[2]})
		}
		if x, y, z, ok := g.land.KeepHeartfire(); ok {
			add("keep.heartfire", [3]float64{x, y, z})
		}
	}
	for _, a := range g.land.KeepArches() {
		if !a.Sealed {
			add("keep.arch_hum", [3]float64{float64(a.X0+a.X1) / 2, float64(a.Y0) + 3, float64(a.Z0+a.Z1) / 2})
		}
	}
	if !p.inKeep {
		return
	}
	for _, f := range keep.MustShipped().Falls() {
		p.falls = append(p.falls, keep.Fall{X: f.X + float64(ox), Z: f.Z + float64(oz), Top: f.Top + oy, Foot: f.Foot + oy})
	}
}

// placeSounds hears the place, and gives its zones.
func (d *director) placeSounds(g *game, sc *scene, dt float64) []string {
	p := &d.places
	if !p.set {
		p.make(g)
	}
	p.look(g, d.ears)
	for _, f := range p.found {
		d.out.Loop(f.key, f.event, f.pos, 1)
	}
	if g.at.realm == proto.Land {
		for _, f := range p.fixed {
			dx, dy, dz := f.pos[0]-d.ears[0], f.pos[1]-d.ears[1], f.pos[2]-d.ears[2]
			if dx*dx+dy*dy+dz*dz < f.far2 {
				d.out.Loop(f.key, f.event, f.pos, 1)
			}
		}
		for i, f := range p.falls {
			at := [3]float64{f.X, min(max(d.ears[1], float64(f.Foot)), float64(f.Top)), f.Z}
			if dist(at, d.ears) < 95 {
				d.out.Loop(fallKeys[i%len(fallKeys)], "places.falls", at, 1)
			}
		}
		d.bell(g)
	}
	d.hearLasting(g)
	d.hearCues(g) // quest_cues.go
	if g.guide.board && !p.board && !d.first {
		d.here("keep.board_open")
	}
	p.board = g.guide.board
	d.animals(sc, dt)
	if p.nextZ -= dt; p.nextZ <= 0 || p.zones == nil {
		p.nextZ = zonesEvery
		p.zonesAt(g, d.ears)
	}
	return p.zones
}

var fallKeys = [...]string{"keep fall 0", "keep fall 1", "keep fall 2", "keep fall 3"}

// look goes on looking through the blocks round the ears for fires and
// water, and when it has seen the whole box it begins again round the ears.
func (p *placesHeard) look(g *game, ears [3]float64) {
	const wide, high = 2*scanWide + 1, 2*scanHigh + 1
	const all = wide * high * wide
	if p.best == nil {
		p.best = map[cellKey][3]float64{}
		p.base = [3]int{int(math.Floor(ears[0])), int(math.Floor(ears[1])), int(math.Floor(ears[2]))}
	}
	until := min(p.next+scanBlock, all)
	for ; p.next < until; p.next++ {
		n := p.next
		x, y, z := p.base[0]+n%wide-scanWide, p.base[1]+n/(wide*wide)-scanHigh, p.base[2]+n/wide%wide-scanWide
		b := g.valley.At(x, y, z)
		if b == world.Air || b >= world.CustomBase {
			continue
		}
		if b == world.Water && g.valley.At(x, y+1, z) == world.Air {
			p.water++
		}
		event := p.events[b]
		if event == "" || b == world.Falling && g.at.realm == proto.Land && p.byKeepFall(x, z) {
			continue
		}
		at := blockMiddle([3]int{x, y, z})
		k := cellKey{event, [3]int{x / scanCell, y / scanCell, z / scanCell}}
		if was, ok := p.best[k]; !ok || dist(at, ears) < dist(was, ears) {
			p.best[k] = at
		}
	}
	if p.next < all {
		return
	}
	p.found = p.found[:0]
	for k, at := range p.best {
		key := k.event + " " + strconv.Itoa(k.at[0]) + " " + strconv.Itoa(k.at[1]) + " " + strconv.Itoa(k.at[2])
		p.found = append(p.found, heardThing{key: key, event: k.event, pos: at})
		if g.at.realm != proto.Land || g.valley.At(int(at[0]), int(at[1]), int(at[2])) != world.Embers {
			continue
		}
		for _, h := range p.hearths { // a keeper's hearth has a kettle by it
			if h != p.heartsAt && math.Hypot(at[0]-h[0], at[2]-h[1]) < 2 {
				p.found = append(p.found, heardThing{key: key + " kettle", event: p.kettle, pos: [3]float64{at[0], at[1] + 1, at[2] + 2}})
				break
			}
		}
	}
	p.wet = p.water
	p.best, p.next, p.water = nil, 0, 0
}

// byKeepFall says whether a block is of a waterfall that is heard whole.
func (p *placesHeard) byKeepFall(x, z int) bool {
	for _, f := range p.falls {
		if math.Hypot(float64(x)-f.X, float64(z)-f.Z) < 12 {
			return true
		}
	}
	return false
}

// zonesAt works out where the ears are. A new answer must hold twice, so
// that a step to and fro over a line does not turn the beds about.
func (p *placesHeard) zonesAt(g *game, ears [3]float64) {
	now := p.zonesNow(g, ears)
	if p.zones == nil || slices.Equal(now, p.zones) {
		p.zones, p.pending = now, ""
		return
	}
	if first := now[0]; p.pending == first {
		p.zones, p.pending = now, ""
	} else {
		p.pending = first
	}
}

// zoneNames are the wards' names as zones.
func zoneName(ward string) string {
	b := []byte(ward)
	for i, c := range b {
		switch {
		case c == ' ':
			b[i] = '_'
		case c >= 'A' && c <= 'Z':
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

func (p *placesHeard) zonesNow(g *game, ears [3]float64) []string {
	switch g.at.realm {
	case proto.Grounds:
		return []string{"grounds"}
	case proto.Workshop:
		return []string{"workshop"}
	case proto.Dungeon:
		if g.dungeon != nil && p.names[g.dungeon.id] {
			return []string{g.dungeon.id}
		}
		return []string{"cavern"}
	}
	var out []string
	x, y, z := ears[0], ears[1], ears[2]
	inKeep := false
	if p.inKeep {
		px, py, pz := x-p.origin[0], y-p.origin[1], z-p.origin[2]
		inKeep = math.Hypot(px, pz) < p.crag
		plan := keep.MustShipped()
		if h, ok := plan.HallNamed("great hall"); ok && inBox(px, pz, h.Min, h.Max) && py > float64(h.Base)-1 && py < float64(h.Base+h.Height) {
			out = append(out, "great_hall")
		}
		for i := range plan.Yard.Houses {
			if h := &plan.Yard.Houses[i]; h.Name == "the chapel" && inBox(px, pz, h.Min, h.Max) && py > float64(h.Base)-1 && py < float64(h.Base+h.Walls) {
				out = append(out, "chapel")
			}
		}
		if h := p.hall; y > h[3] && y < h[4] && math.Hypot(x-h[0], z-h[1]) < h[2] {
			out = append(out, "great_cavern")
		} else if w, err := keep.ShippedWards(); err == nil && inKeep {
			for i := range w.Wards {
				a := &w.Wards[i]
				if n := zoneName(a.Name); p.names[n] && keep.Inside(a.Points, px, pz) && py > float64(a.Y[0])-3 && py < float64(a.Y[1])+14 {
					out = append(out, n)
				}
			}
		}
	}
	if deep(g, ears, inKeep, p.origin[1]) {
		out = append(out, "cavern")
	}
	for _, h := range p.hearths {
		if math.Hypot(x-h[0], z-h[1]) < homeNear {
			out = append(out, "hearth")
			break
		}
	}
	if inKeep {
		return append(out, "keep")
	}
	h := g.land.Grid().At(x, z)
	// Before the shore: the pools of the bog are the bog's.
	if n := p.leveling[h]; p.names[n] {
		out = append(out, n)
	}
	if p.wet > shoreCells {
		out = append(out, "shore")
	}
	if h != (hexgrid.Hex{}) && g.land.Kind(h) == worldgen.Plot {
		if who := g.land.Owner(h); who != 0 && who != me {
			out = append(out, "friend")
		}
	}
	return append(out, "land")
}

func inBox(x, z float64, lo, hi [2]int) bool {
	return x >= float64(lo[0]) && x < float64(hi[0]) && z >= float64(lo[1]) && z < float64(hi[1])
}

// deep says whether the ears are in a cave: well under the ground the land
// was made with, or under the top of the Keep's Crag, and with rock overhead.
func deep(g *game, ears [3]float64, inKeep bool, crag float64) bool {
	x, y, z := int(math.Floor(ears[0])), int(math.Floor(ears[1])), int(math.Floor(ears[2]))
	if y > g.land.Ground(x, z)-6 && !(inKeep && ears[1] < crag-6) {
		return false
	}
	for up := 1; up < 48; up++ {
		if g.valley.At(x, y+up, z).Opaque() {
			return true
		}
	}
	return false
}

// muffle gives how much stands between two points, for the stage: each
// block that hides what is behind it takes a third.
func (p *placesHeard) muffle(w *world.World) func(from, to [3]float64) float64 {
	return func(from, to [3]float64) float64 { return wallsBetween(w, from, to) }
}

func wallsBetween(w *world.World, from, to [3]float64) float64 {
	const (
		most  = 40.0 // blocks looked through
		skips = 1.3  // from each end: a fire is in a block itself
		each  = 1.0 / 3
	)
	l := dist(from, to)
	if l <= 2*skips {
		return 0
	}
	if l > most {
		// Too far to look at it all: only what is by the ears counts.
		k := most / l
		to = [3]float64{from[0] + (to[0]-from[0])*k, from[1] + (to[1]-from[1])*k, from[2] + (to[2]-from[2])*k}
		l = most
	}
	n := 0.0
	var was [3]int
	for s := skips; s < l-skips; s += 0.7 {
		k := s / l
		c := [3]int{int(math.Floor(from[0] + (to[0]-from[0])*k)), int(math.Floor(from[1] + (to[1]-from[1])*k)), int(math.Floor(from[2] + (to[2]-from[2])*k))}
		if c == was {
			continue
		}
		was = c
		if w.Covers(c[0], c[1], c[2]) {
			if n += each; n >= 1 {
				return 1
			}
		}
	}
	return n
}

// bell tolls at its hours, as the birds rise. An hour that jumps, as when a
// world is joined, does not toll.
func (d *director) bell(g *game) {
	p := &d.places
	alive, err := keep.ShippedAlive()
	if err != nil {
		return
	}
	b := &alive.Bell
	hour := g.hour()
	step := math.Mod(hour-p.hour+24, 24)
	if p.hourSet && step > 0 && step < 0.25 {
		for _, h := range b.Hours {
			if since := math.Mod(hour-h+24, 24); since < step {
				p.tolls, p.tollAt = b.Tolls, g.now()
			}
		}
	}
	p.hour, p.hourSet = hour, true
	if p.tolls == 0 || g.now() < p.tollAt {
		return
	}
	p.tolls--
	p.tollAt += b.Every
	if x, y, z, ok := g.land.KeepHeartfire(); ok {
		event := "keep.bell"
		if g.stillMute(event) {
			event = "quests.bell_silent" // a sock is on it (#470)
		}
		d.cue(event, [3]float64{x, y - 20, z})
	}
}

// animals hears the land's animals and the Hearthyard's hens and cats.
func (d *director) animals(sc *scene, dt float64) {
	if sc == nil {
		return
	}
	p := &d.places
	if sc.wild != nil && dt > 0 {
		for _, a := range sc.wild.seen {
			if a.Kind == nil || a.Gone {
				continue
			}
			s := p.animals[a]
			if s == nil {
				s = &animalSound{pos: a.Pos, call: 2 + 14*d.rnd.Float64()}
				p.animals[a] = s
			}
			s.seen = true
			d.animal(s, a, dt)
		}
		for a, s := range p.animals {
			if !s.seen {
				delete(p.animals, a)
			}
			s.seen = false
		}
	}
	if sc.life == nil || !sc.life.on || !sc.life.land {
		return
	}
	p.hen -= dt
	p.cats -= dt
	for i := range sc.life.animals {
		a := &sc.life.animals[i]
		if dist(a.Pos, d.ears) > 28 {
			continue
		}
		switch {
		case a.Kind == "cat" && i < len(sc.life.pets) && sc.life.pets[i].still > 3 && p.cats <= 0:
			p.cats = 5
			d.cue("keep.cat_purr", a.Pos)
		case a.Kind == "hen" && p.hen <= 0 && d.rnd.IntN(4) == 0:
			p.hen = 2 + 5*d.rnd.Float64()
			d.cue("keep.hen_cluck", a.Pos)
		}
	}
}

// animal hears one: it calls while it is calm, and is heard to run. The
// herd does not say that an animal flees; its speed does.
func (d *director) animal(s *animalSound, a *wildlife.Animal, dt float64) {
	went := dist(a.Pos, s.pos) / dt
	s.pos = a.Pos
	s.speeds += (min(went, 60) - s.speeds) * (1 - math.Exp(-dt/0.1))
	slow, fast := a.Kind.SpeedBlocksS, a.Kind.FleeSpeedBlocksS
	switch flees := fast > slow*1.2 && s.speeds > slow+(fast-slow)*0.6; {
	case flees && !s.flees:
		s.flees = true
		d.may("wildlife."+a.Kind.ID+"_flee", a.Pos)
	case s.speeds < slow*1.1:
		s.flees = false
	}
	if c := a.Curled(); c != s.curled { // one that does not run is heard to roll up
		if s.curled = c; c {
			d.may("wildlife."+a.Kind.ID+"_flee", a.Pos)
		}
	}
	if s.call -= dt; s.call <= 0 {
		s.call = 9 + 20*d.rnd.Float64()
		if !s.flees && !s.curled {
			d.may("wildlife."+a.Kind.ID+"_call", a.Pos)
		}
	}
}
