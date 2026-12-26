package server

import (
	"cmp"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// Encounter pockets on the open land: The Bubbling Bog (#567), The Mossy
// Meadowlands (#570), the Goblin Crags (#575), The Whispering Amberwood
// (#576) and Dragon's Mountain Keep (#578); data/world/encounters.json,
// docs/architecture.md "Encounter pockets".
//
// A site is a circle of the land: a pocket with a pack, the round of an
// elite, or the mini-boss's arena. All of them together, of every zone, are
// one ward (wards.go), so a keeper there is in a run on the land, also where
// two zones meet: its creatures
// think, wind up, harm and are beaten as the Keep's do, and a keeper who
// falls waits in a Hearth-Bubble (bubble.go). What is a pocket's own is
// here: when its creatures are out, and how far they go.
//
// A site sleeps with no creatures until a keeper comes within its wake
// reach. They come out only while every keeper is past its clear reach, so
// never in front of anybody: a keeper who is inside it already (they
// joined there) finds it empty until they have been away. A site whose
// creatures are all beaten counts its respawn time, only while every
// keeper is past the clear reach; then it is filled anew. Each sunrise
// fills every site that was fought in, once nobody is within its clear
// reach. What fills a site comes from the land's seed, the site's id and
// how many times it was filled. Nothing of it is saved.

const (
	pocketTall  = 12.0 // a keeper this far above or below a site is not at it
	pocketRise  = 8    // a creature stands at most this far above or below its site's middle
	pocketTries = 40   // places looked at for a creature
	pocketAgain = 10.0 // seconds until a site with no ground for a creature looks again
	bodyGap     = 0.3  // between two bodies as they come out
	strollNear  = 0.5  // a creature this near where it walks is there
	strollStuck = 2.0  // seconds a creature is held up before it stops trying
	zoneMargin  = 8.0  // another zone's site must be this much nearer for a keeper to be told of that zone
)

// landPacks is the encounter sites of the land and what is out in them.
type landPacks struct {
	ward    *keepWard // its keepers, watchers and creatures; asleep with every site asleep
	pockets []*pocket // zone by zone
	ticked  float64
}

// packZone is a zone that has sites: what a keeper there is told, and its
// tuning.
type packZone struct {
	name   string
	levels [2]int
	tune   *encounter.Tuning
}

// pocket is one site.
type pocket struct {
	encounter.Site
	zone *packZone
	y    float64                   // the ground's height in its middle
	home func(pos [3]float64) bool // whether a place is a home or by a waystone, where no pack fights; nil in the Old layout
	kind []pocketKind
	own  []pocketKind // kind, but while a playtest scene has others there (scene.go)
	hash uint64

	// slots are its creatures since it was last filled, those beaten too;
	// nil until it next wakes. fills counts how many times it was filled.
	slots []*wardSlot
	fills uint64
	rng   *rand.Rand // where one that roams goes
	party int        // how many keepers came as it was filled, up to encounter.MaxParty
	night bool       // whether the fill included night_extra

	awake   bool
	left    float64 // when the last keeper went out of its wake reach, 0 with one in it
	again   float64 // when it may next look for ground
	roused  bool    // its creatures go for the keepers within their leash
	hush    float64 // until when they wait for the squeal of the one who saw the keeper
	grudge  bool    // one of them got away the last time, and comes back with a grudge; it is not saved
	fought  bool    // a keeper came to its creatures since they were last whole
	touched bool    // fought in since this fill, even after healing or sleeping
	lastIn  float64 // when a keeper was last at them
	cleared bool
	respawn float64 // how long it is empty once it is cleared
	wait    float64 // how much of that is left
	dawns   int     // the sunrises it has counted
	dawn    bool    // a sunrise waits for the keepers to be out of its clear reach

	scale partyScale // how strong they are in this fight (partyscale.go)

	arena *arena // a boss's, or nil (arena.go, #670)

	challenge challenge // its boss's Heroic challenge and clock (heroic.go, #635)
}

// pocketKind is a creature of a site, with the game's number for it.
type pocketKind struct {
	encounter.Creature
	kind int
}

// den is what a creature's slot has more in a pocket.
type den struct {
	grudge bool // it is the one that got away (pocket.bears)
	pocket *pocket
	kind   *pocketKind
	yaw    float64
	beaten bool
	goal   [3]float64 // where it walks with nobody to fight
	rest   float64    // until when it stands
	held   float64    // how long it has not come nearer
}

// makePockets places the encounter sites, once: zone by zone, those the
// build knows every creature of.
func (s *Server) makePockets() {
	if s.pocketsMade {
		return
	}
	s.pocketsMade = true
	all := s.encounters
	if all == nil {
		all = encounter.Built()
	}
	b := &landPacks{ticked: s.now}
	b.ward = &keepWard{packs: b}
	for _, tune := range all {
		zone := zoneByID(tune.Zone)
		if zone == nil {
			continue
		}
		z := &packZone{name: zone.Name, levels: [2]int{zone.MinLevel, zone.MaxLevel}, tune: tune}
		nth := 0 // of the zone's pockets
		for _, site := range s.encounterSites(tune.Zone) {
			if !site.Usable() {
				continue
			}
			of := tune.Of(site.Role)
			if site.Role == encounter.Pocket {
				of = tune.OfPocket(nth)
				nth++
			}
			kinds, ok := s.pocketKinds(of)
			if !ok {
				continue
			}
			pk := &pocket{Site: site, zone: z, kind: kinds, own: kinds, dawns: s.dawns}
			pk.arena = siteArena(pk)
			if s.land.Layout == hexgrid.Home {
				var quiet [][3]float64 // where one arrives at the waystones within its leash
				for _, w := range s.land.Waystones() {
					if pk.away(w.Arrive) <= pk.leash()+waystoneQuiet {
						quiet = append(quiet, w.Arrive)
					}
				}
				pk.home = func(pos [3]float64) bool {
					return !s.wild(int(math.Floor(pos[0])), int(math.Floor(pos[2]))) ||
						slices.ContainsFunc(quiet, func(at [3]float64) bool { return flat(at, pos) <= waystoneQuiet })
				}
			}
			h := fnv.New64a()
			h.Write([]byte(site.ID))
			pk.hash = h.Sum64()
			pk.y = float64(s.land.Ground(int(math.Floor(site.X)), int(math.Floor(site.Z))))
			b.pockets = append(b.pockets, pk)
		}
	}
	if len(b.pockets) > 0 {
		s.packs = b
	}
}

// pocketKinds gives a site's creatures with the game's numbers for them:
// false with none, or with one the game does not know, so that no site is
// filled by halves.
func (s *Server) pocketKinds(of []encounter.Creature) (out []pocketKind, ok bool) {
	for _, c := range of {
		kind, ok := s.creatureKind(c.ID)
		if !ok {
			return nil, false
		}
		out = append(out, pocketKind{c, kind})
	}
	return out, len(out) > 0
}

// zoneByID gives the game's zone of that id, or nil.
func zoneByID(id string) *zones.Zone {
	for _, z := range zones.Built().All() {
		if z.ID == id {
			return &z
		}
	}
	return nil
}

// encounterSites gives a zone's sites, a test's or those the land has, the
// nearest to a way in first. A zone with no hexagons has none.
func (s *Server) encounterSites(zone string) []encounter.Site {
	if s.testSites != nil {
		return s.testSites[zone]
	}
	switch zone {
	case bog.ZoneID:
		return bogSites(s.land)
	case meadow.ZoneID:
		return meadowSites(s.land)
	case crags.ZoneID:
		return cragsSites(s.land)
	case amberwood.ZoneID:
		return amberwoodSites(s.land)
	case mountain.ZoneID:
		return mountainSites(s.land)
	}
	return nil
}

// bogSites gives the encounter sites the land has laid out for the Bubbling
// Bog: none for a land with no bog.
func bogSites(l worldgen.Land) []encounter.Site {
	if plan := l.Bog(); plan != nil {
		return planSites(plan.Sites)
	}
	return nil
}

// meadowSites gives those of the Mossy Meadowlands (#570): none for a land
// with no meadow.
func meadowSites(l worldgen.Land) []encounter.Site {
	if plan := l.Meadow(); plan != nil {
		return planSites(plan.Sites)
	}
	return nil
}

// cragsSites gives those of the Goblin Crags (#575): none for a land with no
// crags.
func cragsSites(l worldgen.Land) []encounter.Site {
	if plan := l.Crags(); plan != nil {
		return planSites(plan.Sites)
	}
	return nil
}

// amberwoodSites gives those of the Whispering Amberwood (#576): none for a
// land with no wood.
func amberwoodSites(l worldgen.Land) []encounter.Site {
	if plan := l.Amberwood(); plan != nil {
		return planSites(plan.Sites)
	}
	return nil
}

// mountainSites gives those of Dragon's Mountain Keep (#578): none for a land
// with no mountain.
func mountainSites(l worldgen.Land) []encounter.Site {
	if plan := l.Mountain(); plan != nil {
		return planSites(plan.Sites)
	}
	return nil
}

// planSites gives the sites of a zone's plan as the packs have them.
func planSites(plan []zoneplan.Site) (out []encounter.Site) {
	for _, a := range plan {
		out = append(out, encounter.Site{ID: a.ID, Role: a.Role, X: a.X, Z: a.Z, Radius: a.Radius})
	}
	return out
}

// creatureKind gives the game's number of a creature id: false for one the
// game has no health or attack for.
func (s *Server) creatureKind(id string) (int, bool) {
	kind, ok := openLandKind(id)
	if s.testKinds != nil {
		kind, ok = s.testKinds[id]
	}
	return kind, ok && foes[kind].health > 0 && manners[kind].attack != nil
}

// away gives how far a place is from a site's edge, across the ground.
func (pk *pocket) away(pos [3]float64) float64 {
	return max(0, math.Hypot(pos[0]-pk.X, pos[2]-pk.Z)-pk.Radius)
}

// edges gives how much of a body as wide as girth is outside a site's edge, or
// less than 0 with all of it inside.
func (pk *pocket) edges(pos [3]float64, girth float64) float64 {
	return math.Hypot(pos[0]-pk.X, pos[2]-pk.Z) + girth - pk.Radius
}

// holds says whether a place is where a pocket's creatures go: they see
// only the keepers there, and only those keepers can hurt them.
func (pk *pocket) holds(pos [3]float64, leash float64) bool {
	return pk.away(pos) <= leash && math.Abs(pos[1]-pk.y) <= pocketTall
}

// den gives a pocket's creature its pocket's part, or nil.
func (t *thing) den() *den {
	if t.slot == nil {
		return nil
	}
	return t.slot.den
}

// minds says whether a creature has to do with a keeper: one of a pocket
// only with those where it can go, and one of a dungeon's packs only with those
// within its leash.
func (t *thing) minds(p *player) bool {
	if a := t.arena(); a != nil && (a.pocket != nil || !a.has(p)) {
		return a.has(p) // a boss's fight is with those in its arena (#670)
	}
	if p.arena.shut() && p.arena != t.arena() {
		return false // and nobody else's creature reaches them there
	}
	if d := t.den(); d != nil {
		return d.pocket.fights(p.pos)
	}
	if t.brain != nil && t.brain.wits != nil { // a dungeon's: its room holds it, so the leash is on the keeper (#670)
		return flat(p.pos, t.brain.wits.home) <= t.brain.wits.tune.Leash
	}
	return true
}

// waystoneQuiet is how far round the place where one arrives at a waystone no
// pack fights, in blocks: the waystone and everyone who arrives are in it.
const waystoneQuiet = 6.0

// fights says whether a site's creatures fight a keeper at a place: within
// their leash and, in the Home layout, not on a plot, the Home Hex or the
// quiet ground of a waystone. Neither harms the other there.
func (pk *pocket) fights(pos [3]float64) bool {
	return pk.holds(pos, pk.leash()) && (pk.home == nil || !pk.home(pos))
}

// waiting says whether a creature goes for nobody: one of a site that is not
// roused, or one that waits still in its place (#578). That is one with a
// notice of its own that nobody has hurt, and after nobody, while no keeper it
// could go for is that near.
func (t *thing) waiting(r *run, canSee func(*player) bool) bool {
	d := t.den()
	if d != nil && d.kind.Notice == 0 {
		return t.brain.target == nil && !d.pocket.roused
	}
	return d != nil && t.brain.target == nil && t.health == t.most &&
		!slices.ContainsFunc(r.players, func(p *player) bool { return flat(p.pos, t.pos) <= d.kind.Notice && canSee(p) })
}

// wardsOnLand gives every ward of the land: the Keep's and the packs'.
func (s *Server) wardsOnLand() []*keepWard {
	if s.packs == nil {
		return s.keepWards
	}
	return append(s.keepWards[:len(s.keepWards):len(s.keepWards)], s.packs.ward)
}

// pocketTick moves the encounter sites on to now: sunrise and the counts
// first, then which are awake, who is there, and their falls and rests.
func (s *Server) pocketTick() {
	s.makePockets()
	b := s.packs
	if b == nil {
		return
	}
	dt := s.now - b.ticked
	b.ticked = s.now
	kw := b.ward
	// Escape is a deadline even while asleep or airborne. Remove expired
	// runners before the site resets, blows land or creatures take turns.
	if kw.run != nil {
		s.slipAway(kw.run)
	}
	var waiting []waker
	for _, pk := range b.pockets {
		tune := pk.zone.tune
		near := math.Inf(1)
		for _, p := range s.players {
			if p.here && p.in == proto.Land {
				near = min(near, pk.away(p.pos))
			}
		}
		clear := near > tune.ClearReach
		s.pocketCount(pk, clear, dt)
		switch {
		case near <= tune.WakeReach:
			pk.left = 0
			if !pk.awake && !pk.cleared && clear && s.now >= pk.again {
				waiting = append(waiting, waker{pk, near})
			}
		case !pk.awake:
		case pk.left == 0:
			pk.left = s.now
		case s.now >= pk.left+tune.SleepAfter:
			s.pocketSleep(pk)
		}
	}
	s.pocketsWake(waiting)
	if kw.run == nil {
		return
	}
	var in, watch []*player
	for _, p := range s.players {
		if !p.here || p.in != proto.Land {
			continue
		}
		if b.zoneAt(p) != nil {
			in = append(in, p)
		}
		if b.watches(p.pos) {
			watch = append(watch, p)
		}
	}
	s.setWatch(kw, watch)
	s.setKeepers(kw, in)
	s.packZones(kw.run)
	if !slices.ContainsFunc(b.pockets, func(pk *pocket) bool { return pk.awake }) {
		for _, p := range slices.Clone(kw.run.players) {
			s.leaveWard(p) // one who was down as they were taken away
		}
		kw.run, kw.watch = nil, nil
		return
	}
	s.rise(kw.run)
	s.revives(kw.run)
	for _, pk := range b.pockets {
		if pk.awake && !pk.cleared {
			if pk.arena != nil {
				s.arenaTick(pk.arena, kw.run)
			} else {
				s.pocketFight(pk)
			}
			s.pocketScale(pk) // #609
			s.fightCounts(pk)
		}
	}
	s.openBubbles(kw, s.wardRules())
	s.bossBars()
}

// waker is a site that is to wake, and how far the nearest keeper is from it.
type waker struct {
	pocket *pocket
	near   float64
}

// pocketsWake wakes the sites that are to wake, the nearest to a keeper
// first. One that there is no room for keeps the room there is, so that
// those behind it do not take it again and again: those of its zone wait
// with it when its zone is full, and all of them when the land is.
func (s *Server) pocketsWake(waiting []waker) {
	slices.SortStableFunc(waiting, func(a, b waker) int { return cmp.Compare(a.near, b.near) })
	held := map[*packZone]bool{}
	for _, w := range waiting {
		if held[w.pocket.zone] {
			continue
		}
		switch s.pocketWake(w.pocket) {
		case zoneFull:
			held[w.pocket.zone] = true
		case landFull:
			return
		}
	}
}

// watches says whether a keeper at a place is told of the packs' creatures.
func (b *landPacks) watches(pos [3]float64) bool {
	return slices.ContainsFunc(b.pockets, func(pk *pocket) bool { return pk.awake && pk.away(pos) <= pk.zone.tune.WakeReach })
}

// joined says whether a keeper at a place is at a site: near enough to be
// told of it, and to be helped up there.
func (pk *pocket) joined(pos [3]float64) bool {
	return pk.awake && pk.holds(pos, pk.zone.tune.Leash+pk.zone.tune.JoinReach)
}

// together says whether two places are at one site, so that a keeper at the
// one can come and help a keeper who fell at the other.
func (b *landPacks) together(p, o [3]float64) bool {
	return slices.ContainsFunc(b.pockets, func(pk *pocket) bool { return pk.joined(p) && pk.joined(o) })
}

// zoneAt gives the zone a keeper is told they are in: that of the nearest
// site they are at, or nil at none. Where two zones meet they stay in the one
// they are in until a site of the other is nearer by zoneMargin, so that a
// step to and fro does not tell them again and again.
func (b *landPacks) zoneAt(p *player) *packZone {
	// Once inside, climbing above the site's notice height cannot release a keeper.
	if a := p.arena; a.shut() && a.pocket != nil && a.edge.Holds(p.pos[0], p.pos[2], 0) {
		return a.pocket.zone
	}
	var zone *packZone
	best := math.Inf(1)
	for _, pk := range b.pockets {
		if !pk.joined(p.pos) {
			continue
		}
		away := pk.away(p.pos)
		if p.inWard == b.ward && pk.zone == p.packZone {
			away -= zoneMargin
		}
		if away < best {
			zone, best = pk.zone, away
		}
	}
	return zone
}

// packZones tells each keeper of the packs' run which zone they are in, as
// they come and as they go from one zone to another. The second waits while
// anybody in the run is down: with each name the game starts what it shows of
// falls and help anew.
func (s *Server) packZones(r *run) {
	fallen := slices.ContainsFunc(r.players, func(p *player) bool { return p.down })
	for _, p := range r.players {
		z := s.packs.zoneAt(p)
		if z == nil || z == p.packZone || fallen && p.packZone != nil {
			continue
		}
		p.packZone = z
		p.out = append(p.out, proto.WardState{Name: z.name, Levels: z.levels})
		s.tellFallen(r, p)
	}
}

// pocketCount passes the sunrise and the respawn time of a site; clear says
// that every keeper is past its clear reach.
func (s *Server) pocketCount(pk *pocket, clear bool, dt float64) {
	if pk.dawns != s.dawns { // however many there were
		pk.dawns, pk.dawn = s.dawns, pk.touched
	}
	if pk.dawn && clear {
		pk.dawn = false
		s.pocketEmpty(pk)
		return
	}
	switch {
	case !pk.cleared:
	case clear:
		if pk.wait -= dt; pk.wait <= 0 {
			s.pocketEmpty(pk)
		}
	case pk.zone.tune.OnReturn == encounter.Reset:
		pk.wait = pk.respawn
	}
}

// pocketEmpty makes a site ready to be filled anew as it next wakes.
func (s *Server) pocketEmpty(pk *pocket) {
	s.pocketSleep(pk)
	pk.slots, pk.cleared = nil, false
	pk.touched = false
	pk.fills++
}

// pocketSleep takes a site's creatures in. Those not beaten are whole and
// in their places when it wakes.
func (s *Server) pocketSleep(pk *pocket) {
	s.arenaOpens(pk.arena)
	pk.awake, pk.left, pk.fought, pk.roused = false, 0, false, false
	s.fightEnds(pk)
	r := s.packs.ward.run
	for _, sl := range pk.slots {
		t := sl.thing
		if t == nil {
			continue
		}
		sl.thing = nil
		s.removeThing(t)
		r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
		s.tellOf(r, proto.Vanished{ID: t.id, At: s.now})
	}
}

// What there is no room for a site's creatures in.
type full int

const (
	notFull  full = iota
	zoneFull      // its zone has most_awake out
	landFull      // all the zones together have encounter.MaxAwake out
)

// pocketWake brings a site's creatures out, all of them or, with too many
// awake in its zone or in all of them, none. It says which had no room.
func (s *Server) pocketWake(pk *pocket) full {
	b := s.packs
	if pk.byParty() {
		// Recount an unbeaten guard if the party or the night bonus
		// changed while it slept or waited for room (#578).
		day := daytime.Built()
		n := s.pocketParty(pk)
		if (n != pk.party || pk.night != day.Night(day.Hour(s.day))) &&
			!slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.den.beaten }) {
			pk.slots = nil
			pk.party = n
		}
	}
	cached := pk.slots != nil
	if !cached && !s.pocketFill(pk) {
		pk.again = s.now + pocketAgain
		return notFull
	}
	r := b.ward.run
	left, all := pk.zone.tune.MostAwake, encounter.MaxAwake
	if r != nil {
		all -= len(r.foes)
		for _, t := range r.foes {
			if t.den().pocket.zone == pk.zone {
				left--
			}
		}
	}
	for _, sl := range pk.slots {
		if !sl.den.beaten {
			left--
			all--
		}
	}
	switch {
	case left < 0:
		return zoneFull
	case all < 0:
		return landFull
	}
	// A neighbour may have moved onto a place while this site slept
	// or waited for room under the cap. Keep the pack together.
	if cached {
		for i, sl := range pk.slots {
			girth := foes[sl.kind].girth
			if sl.den.beaten || s.pocketFree(sl.at, girth) {
				continue
			}
			rng := rand.New(rand.NewPCG(uint64(s.land.Seed)^pk.hash, pk.fills+uint64(i)))
			at, ok := s.pocketPlace(pk, rng, girth)
			if !ok {
				pk.again = s.now + pocketAgain
				return notFull
			}
			sl.at = at
		}
	}
	if r == nil {
		r = &run{in: proto.Land, kw: b.ward, ticked: s.now}
		b.ward.run = r
	}
	pk.awake = true
	pk.bears()
	for i, sl := range pk.slots {
		if sl.den.beaten {
			continue
		}
		s.lastID++
		most := sl.den.most(1)
		t := &thing{
			in: proto.Land, id: s.lastID, kind: sl.kind, pos: sl.at, yaw: sl.den.yaw,
			health: most, most: most, girth: foes[sl.kind].girth, since: s.now, run: r,
			power: sl.harm, loot: sl.loot, level: sl.level, slot: sl,
			brain: &brain{at: s.now + sparCue, turn: float64(1 - 2*(i%2))},
		}
		if pk.packs() {
			w := &wits{tune: pk.zone.tune.Aggro, notice: pk.zone.tune.Notice, home: sl.at, next: s.now + lookEach*float64(i%5)/5}
			if sl.den.kind.Notice > 0 {
				w.notice, w.own = sl.den.kind.Notice, true
			}
			t.brain.wits = w
		}
		sl.den.goal, sl.den.rest, sl.den.held = sl.at, 0, 0
		sl.thing = t
		s.things = append(s.things, t)
		r.foes = append(r.foes, t)
		s.tellOf(r, t.said())
		if t.grudge() {
			s.tellOf(r, proto.Status{Thing: t.id, What: proto.StatusGrudge, Amount: 1, At: s.now})
		}
	}
	return notFull
}

// most gives a creature's whole health, so many times its own.
func (d *den) most(party float64) int {
	if h := heroic.Built(); d.pocket.challenge.heroic && h.Boss(d.kind.ID) != nil {
		party *= h.Health // #635
	}
	return max(1, int(math.Round(float64(foes[d.kind.kind].health)*d.kind.Health*party)))
}

// pocketParty gives how many keepers come to a site that wakes, 1 to
// encounter.MaxParty: those within its wake reach, and the friends as far
// behind them as the join reach (#578).
func (s *Server) pocketParty(pk *pocket) int {
	n := 0
	for _, p := range s.players {
		if p.here && p.in == proto.Land && pk.away(p.pos) <= pk.zone.tune.WakeReach+pk.zone.tune.JoinReach {
			n++
		}
	}
	return max(1, min(n, encounter.MaxParty))
}

// byParty says whether how many creatures a site has goes by the keepers.
func (pk *pocket) byParty() bool {
	return slices.ContainsFunc(pk.kind, func(k pocketKind) bool { return k.ByParty })
}

// pocketFill decides what a site holds until it is filled again: which
// creatures, their levels and places, and how long it is empty after them.
// It says whether there is ground for any.
func (s *Server) pocketFill(pk *pocket) bool {
	tune := pk.zone.tune
	rng := rand.New(rand.NewPCG(uint64(s.land.Seed)^pk.hash, pk.fills))
	between := func(v [2]int) int { return v[0] + rng.IntN(v[1]-v[0]+1) }
	respawn := tune.RespawnOf(pk.Role)
	pk.respawn = respawn[0] + rng.Float64()*(respawn[1]-respawn[0])
	pk.wait = pk.respawn
	day := daytime.Built()
	pk.night = day.Night(day.Hour(s.day))
	for i := range pk.kind {
		of := pk.sharing(i)
		if of == nil {
			continue // counted with the first of its share
		}
		n := 0
		if of[0].ByParty {
			n = of[0].CountFor(pk.party) // no roll
		} else {
			n = between(of[0].Count)
		}
		if pk.night {
			n = min(n+of[0].NightExtra, of[0].Count[1])
		}
		for range n {
			k := of[0]
			if len(of) > 1 { // no roll without a share
				k = of[rng.IntN(len(of))]
			}
			at, ok := s.pocketPlace(pk, rng, foes[k.kind].girth)
			level, yaw := between(k.Levels), rng.Float64()*2*math.Pi-math.Pi
			if !ok {
				continue // no ground for it: that creature stays away
			}
			sl := &wardSlot{kind: k.kind, kindID: k.ID, level: level, harm: k.Harm, at: at, loot: gear.FromEnemy,
				den: &den{pocket: pk, kind: k, yaw: yaw}}
			if k.Loot == encounter.LootStrong {
				sl.loot = gear.FromStrongEnemy
			}
			pk.slots = append(pk.slots, sl)
		}
	}
	pk.rng = rng
	return len(pk.slots) > 0
}

// sharing gives the creatures that have one count with the ith: itself alone,
// or all of its share for the first of them and none for the others.
func (pk *pocket) sharing(i int) (of []*pocketKind) {
	name := pk.kind[i].Share
	if name == "" {
		return []*pocketKind{&pk.kind[i]}
	}
	for j := range pk.kind {
		if pk.kind[j].Share != name {
			continue
		}
		if j < i {
			return nil
		}
		of = append(of, &pk.kind[j])
	}
	return of
}

// middles are the roles of a site with one elite.
var middles = []string{encounter.Roam, encounter.Arena, encounter.Wall, encounter.Court}

// pocketPlace finds a place in a site for a creature: dry ground, clear of
// every body on the land and of the site's others.
func (s *Server) pocketPlace(pk *pocket, rng *rand.Rand, girth float64) ([3]float64, bool) {
	for try := range pocketTries {
		a, d := rng.Float64()*2*math.Pi, math.Sqrt(rng.Float64())*pk.Radius
		if try == 0 && slices.Contains(middles, pk.Role) {
			d = 0 // the middle is an elite's own place
		}
		at, ok := s.pocketGround(pk, pk.X+math.Cos(a)*d, pk.Z+math.Sin(a)*d)
		if !ok {
			continue
		}
		ok = !slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool {
			return pocketOverlap(at, girth, sl.at, foes[sl.kind].girth)
		}) && s.pocketFree(at, girth)
		if ok {
			return at, true
		}
	}
	return [3]float64{}, false
}

func pocketOverlap(at [3]float64, girth float64, other [3]float64, radius float64) bool {
	return flat(at, other) < max(apart, girth+radius)+bodyGap && math.Abs(at[1]-other[1]) < 3
}

func (s *Server) pocketFree(at [3]float64, girth float64) bool {
	return !slices.ContainsFunc(s.things, func(t *thing) bool {
		return t.in == proto.Land && pocketOverlap(at, girth, t.pos, t.girth)
	})
}

// pocketGround gives where feet are on the ground at a place of a site, or
// false where a creature does not come out: in water, in a tree, or on
// land that is a keeper's or the Heart's.
func (s *Server) pocketGround(pk *pocket, x, z float64) ([3]float64, bool) {
	cx, cz := int(math.Floor(x)), int(math.Floor(z))
	if !s.wild(cx, cz) {
		return [3]float64{}, false
	}
	ground := s.land.Ground(cx, cz)
	for _, dy := range [...]int{0, 1, -1, 2, -2} {
		y := ground + dy
		if math.Abs(float64(y)-pk.y) <= pocketRise && s.standable(cx, y, cz) && !s.world.At(cx, y, cz).Liquid() {
			return [3]float64{x, float64(y), z}, true
		}
	}
	return [3]float64{}, false
}

// wild says whether a column is no keeper's plot and not the Heart's.
func (s *Server) wild(x, z int) bool {
	k := s.land.KindAt(x, z)
	return k != worldgen.Plot && k != worldgen.Heart
}

// pocketFight notes the keepers at a site's creatures: as the first come,
// the creatures are as strong as those there make them, and with nobody
// there for a while they are whole again.
func (s *Server) pocketFight(pk *pocket) {
	if pk.packs() {
		s.packFights(pk)
		return
	}
	r, tune := s.packs.ward.run, pk.zone.tune
	at, there, seen := false, 0, false
	for _, p := range r.players {
		if pk.fights(p.pos) {
			if !pk.roused && s.noticed(pk, p) {
				pk.roused, seen = true, true
			}
			at = at || pk.roused
		}
		// One who is safe at home makes the pack no harder for the others.
		if pk.holds(p.pos, tune.Leash+tune.JoinReach) && (pk.home == nil || !pk.home(p.pos)) {
			there++
		}
	}
	switch {
	case at:
		pk.lastIn = s.now
		if !pk.fought {
			pk.fought, pk.touched = true, true
			if !slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.den.beaten }) {
				pk.dawn = false // a whole pack's fight starts after that sunrise
			}
			s.fightBegins(pk)
			s.pocketWhole(pk, tune.Party(max(there, s.scene.Party)), false)
		}
		if seen {
			for i, t := range pk.things() {
				s.alerts(t, i == 0) // #670
			}
			s.spotted(pk.things())
		}
	case pk.roused && s.now >= pk.lastIn+tune.GiveUp:
		pk.roused = false // they go home, and must notice a keeper anew
		for _, sl := range pk.slots {
			if t := sl.thing; t != nil && t.brain != nil && sl.den.kind.Notice == 0 {
				t.brain.target, t.brain.taunt, t.brain.tauntUntil = nil, nil, 0 // also of one with an attack under way
			}
		}
	case (pk.fought || pk.challenge.begun) && s.now >= pk.lastIn+tune.HealAfter:
		// A ranged opener can leave before the first tick of pursuit.
		// Keep the mode and clock until the damage is healed.
		pk.fought = false
		s.fightEnds(pk)
		s.pocketWhole(pk, 1, true)
	}
}

// noticed says whether a site's creatures notice a keeper within their leash:
// one of them can see them, and is near enough or they are in the site itself.
// Those that wait for a keeper by
// themselves are no part of it, and a site of only those counts as roused.
func (s *Server) noticed(pk *pocket, p *player) bool {
	alone, inside := true, pk.away(p.pos) <= 0
	for _, sl := range pk.slots {
		if sl.den.kind.Notice > 0 {
			continue
		}
		alone = false
		if t := sl.thing; t != nil && (inside || flat(p.pos, t.pos) <= pk.zone.tune.Notice) && s.sees(t.run, p) && sameFloor(t, p) {
			return true
		}
	}
	return alone
}

// alarm rouses the pack of a creature that a keeper hurt, or a boss's site.
func (s *Server) alarm(p *player, t *thing) {
	d := t.den()
	if d != nil {
		d.pocket.hush = 0
	}
	if t.brain != nil && t.brain.wits != nil {
		s.rouse(t, p, true)
		return
	}
	if a := t.arena(); a != nil && a.pocket != nil {
		if !a.on && t.health > 0 {
			s.arenaBegins(a, t.run)
		}
		return
	}
	if d != nil {
		if !d.pocket.roused {
			for _, o := range d.pocket.things() {
				s.alerts(o, o == t)
			}
		}
		d.pocket.roused, d.pocket.lastIn = true, s.now
	}
}

// packFights is pocketFight for a pack (aggro.go, #670): each of its
// creatures notices and gives up by itself, and is whole as it is home.
func (s *Server) packFights(pk *pocket) {
	pack := pk.things()
	up := func(t *thing) bool { return t.brain != nil && t.brain.wits != nil && (t.brain.wits.up || t.lastOne()) }
	if slices.ContainsFunc(pack, up) {
		s.packFight(pk) // a hit began it
	}
	s.packTick(pack)
	pk.roused = slices.ContainsFunc(pack, up)
	switch {
	case pk.roused:
		pk.lastIn = s.now
	case (pk.fought || pk.challenge.begun) && s.now >= pk.lastIn+pk.zone.tune.HealAfter:
		pk.fought = false
		s.fightEnds(pk)
		s.pocketWhole(pk, 1, true)
	}
}

// pocketWhole makes a site's creatures whole, so many times as healthy as
// their own, with nobody in mind, and tells those near. With healed false they
// keep what they have lost: the blow that began the fight.
func (s *Server) pocketWhole(pk *pocket, party float64, healed bool) {
	for _, sl := range pk.slots {
		t := sl.thing
		if t == nil {
			continue
		}
		t.brain.target, t.brain.taunt, t.brain.tauntUntil = nil, nil, 0
		s.calmed(t)
		// Blows can beat the rest of the pack before his first turn.
		if m := manners[t.kind].antics; m != nil && slices.ContainsFunc(pk.slots, func(other *wardSlot) bool {
			return other != sl && other.thing != nil
		}) {
			t.brain.moodOf(m).pack = true
		}
		t.brain.attacked = false // its next fight opens with its attack, not its special
		s.newCourse(t)
		most := sl.den.most(party)
		health := most
		if healed {
			t.notches = 0 // #670
		} else {
			health = max(1, most-(t.most-t.health))
		}
		if t.most != most || t.health != health {
			t.health, t.most = health, most
			s.tellOf(s.packs.ward.run, t.said())
		}
	}
}

// pocketDefeat is a pocket's creature beaten: each keeper at the pocket has
// their drop, and its XP on their account. With the last of them the site is
// cleared, and everyone who earned some of it is paid. One creature is worth less than
// one XP to some, so a pack's is paid together.
func (s *Server) pocketDefeat(r *run, t *thing) { s.pocketGone(r, t, true) }

// pocketGone is pocketDefeat, and with beaten false what is left of it for
// one that got away: nobody has anything of that creature.
func (s *Server) pocketGone(r *run, t *thing, beaten bool) {
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	sl := t.slot
	d := sl.den
	sl.thing, d.beaten = nil, true
	d.pocket.touched = true
	there := &run{}
	for _, p := range r.players {
		in := d.pocket.holds(p.pos, d.pocket.leash()) // also one who has just stepped home
		if a := d.pocket.arena; a != nil {
			in = a.has(p) || slices.Contains(a.came, p) // also one who waits at the gate
		}
		if in {
			there.players = append(there.players, p)
		}
	}
	caught := beaten && t.brain != nil && t.brain.mood != nil && t.brain.mood.last
	grudge := t.grudge()
	switch {
	case !beaten:
		d.pocket.grudge = true
	case grudge:
		d.grudge, d.pocket.grudge = false, false
		t.loot = gear.FromStrongEnemy // what he has gathered since: a boss's drop, for sure
	}
	for _, p := range there.players {
		if !beaten {
			break
		}
		zone := d.pocket.zone
		if p.packXP == nil {
			p.packXP = make(map[*pocket]float64)
		}
		p.packXP[d.pocket] += float64(s.tuning().Awards.Enemy) * d.kind.XPShare * zone.tune.XPFor(p.char.Level, zone.levels[1])
		if d.kind.Loot != encounter.LootNone && (grudge || d.kind.LootChance == nil || s.rand().Float64() < *d.kind.LootChance) {
			s.wardDrop(p, t)
		}
		if caught && d.kind.Loot != encounter.LootNone {
			s.wardDrop(p, t) // the last one was caught as he ran for it
		}
	}
	if beaten {
		s.orbFrom(t, there.players)       // #670
		s.echoWon(there, echoCreature(t)) // #486
		s.countZoneDefeat(there.players, d.pocket.zone.tune.Zone, sl.kindID)
		s.bossBeaten(d.pocket, sl.kindID) // #635
	}
	if pk := d.pocket; !slices.ContainsFunc(pk.slots, func(o *wardSlot) bool { return !o.den.beaten }) {
		pk.cleared, pk.wait = true, pk.respawn
		s.arenaOpens(pk.arena)
		for _, p := range r.players {
			if p.packXP[pk] > 0 {
				s.payPacks(p, pk, t.pos)
			}
		}
	}
}

// payPacks gives a keeper the XP of the packs' creatures beaten with them
// there: a site's as it is cleared, and with no site all of it, as they fall
// there, as they leave the packs' run, however they do, and as the server stops
// (Settle). What is less than one XP stays for the next time; it is not saved.
func (s *Server) payPacks(p *player, pk *pocket, at [3]float64) {
	if pk == nil { // every unfinished site
		for _, earned := range p.packXP {
			p.packRemainder += earned
		}
		clear(p.packXP)
	} else {
		p.packRemainder += p.packXP[pk]
		delete(p.packXP, pk)
	}
	xp := int(p.packRemainder + 1e-9)
	if xp <= 0 {
		return
	}
	p.packRemainder -= float64(xp)
	s.gained(p, p.char.Gain(s.tuning(), xp), xpFrom{proto.XPEnemy, at})
}

// Settle gives every keeper what they have earned and not been given yet: the
// XP of packs they have not cleared. A host that stops calls it before its last
// Snapshot, as nobody then leaves the game by themselves.
func (s *Server) Settle() {
	for _, p := range s.players {
		s.payPacks(p, nil, p.pos)
	}
}

// pocketKeep gives where a pocket's creature that wants to go to a place
// may stand: within its leash, off the plots and the Heart, a step up or
// down from where it is, and never with its head under water. With
// something in its way it goes along it; else it stays.
func (s *Server) pocketKeep(t *thing, to [3]float64) [3]float64 {
	pk := t.den().pocket
	leash := pk.leash()
	if pk.packs() {
		leash += leashSlip
	}
	feet := int(math.Round(t.pos[1]))
	for _, at := range [...][3]float64{to, {to[0], to[1], t.pos[2]}, {t.pos[0], to[1], to[2]}} {
		x, z := int(math.Floor(at[0])), int(math.Floor(at[2]))
		if pk.away(at) > leash || !s.wild(x, z) || pk.arena != nil && pk.arena.sealed && pk.edges(at, t.girth) > max(0, pk.edges(t.pos, t.girth)) {
			continue
		}
		if pk.packs() && pk.home != nil && pk.home(at) && !pk.home(t.pos) {
			continue // nor the quiet ground of a waystone
		}
		for _, dy := range [...]int{0, 1, -1, -2} {
			y := feet + dy
			if math.Abs(float64(y)-pk.y) <= pocketTall && s.standable(x, y, z) && !s.world.At(x, y+1, z).Liquid() {
				at[1] = float64(y)
				return at
			}
		}
	}
	return t.pos
}

// stroll moves a pocket's creature with nobody to fight: back to its place,
// or one that roams from place to place in its round.
func (s *Server) stroll(t *thing) {
	d, b := t.den(), t.brain
	tune := d.pocket.zone.tune
	dt := s.now - b.at
	if s.now < d.rest || !(dt > 0) {
		return
	}
	far := flat(d.goal, t.pos)
	if far <= strollNear || d.held >= strollStuck {
		d.held = 0
		if d.pocket.Role != encounter.Roam {
			if far > strollNear {
				d.rest = s.now + strollStuck // it tries again
			}
			return
		}
		rng, rest := d.pocket.rng, tune.Stroll.Rest
		d.rest = s.now + rest[0] + rng.Float64()*(rest[1]-rest[0])
		if at, ok := s.pocketPlace(d.pocket, rng, t.girth); ok {
			d.goal = at
		}
		return
	}
	speed := s.pace(t)
	if d.pocket.away(t.pos) <= 0 { // from outside its site it hurries home
		speed *= tune.Stroll.Speed
	}
	s.stride(t, (d.goal[0]-t.pos[0])/far, (d.goal[2]-t.pos[2])/far, min(far, speed*dt), speed*dt)
	if far-flat(d.goal, t.pos) < speed*dt/4 {
		d.held += dt
	} else {
		d.held = 0
	}
}

// nightPace is the share of its speed a creature walks at now: a pocket's
// is a little slower by night.
func (s *Server) nightPace(t *thing) float64 {
	if d := t.den(); d != nil {
		if day := daytime.Built(); day.Night(day.Hour(s.day)) {
			return d.pocket.zone.tune.NightSpeed
		}
	}
	return 1
}
