package server

import (
	"hash/fnv"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// Encounter pockets on the open land: The Bubbling Bog (#567,
// data/world/encounters.json, docs/architecture.md "Encounter pockets").
//
// A site is a circle of the land: a pocket with a pack, the round of an
// elite, or the mini-boss's arena. All of them together are one ward
// (wards.go), so a keeper there is in a run on the land: its creatures
// think, wind up, harm and are beaten as the Keep's do, and a keeper who
// falls is helped up or wakes in the Hearthyard. What is a pocket's own is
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
)

// bog is the encounter sites of the land and what is out in them.
type bog struct {
	tune    *encounter.Tuning
	ward    *keepWard // its keepers, watchers and creatures; asleep with every site asleep
	pockets []*pocket
	ticked  float64
}

// pocket is one site.
type pocket struct {
	encounter.Site
	n    int     // its place in the bog's list
	y    float64 // the ground's height in its middle
	kind []pocketKind
	hash uint64

	// slots are its creatures since it was last filled, those beaten too;
	// nil until it next wakes. fills counts how many times it was filled.
	slots []*wardSlot
	fills uint64
	rng   *rand.Rand // where one that roams goes

	awake   bool
	left    float64 // when the last keeper went out of its wake reach, 0 with one in it
	again   float64 // when it may next look for ground
	fought  bool    // a keeper came to its creatures since they were last whole
	touched bool    // fought in since this fill, even after healing or sleeping
	lastIn  float64 // when a keeper was last at them
	cleared bool
	respawn float64 // how long it is empty once it is cleared
	wait    float64 // how much of that is left
	dawns   int     // the sunrises it has counted
	dawn    bool    // a sunrise waits for the keepers to be out of its clear reach
}

// pocketKind is a creature of a site, with the game's number for it.
type pocketKind struct {
	encounter.Creature
	kind int
}

// den is what a creature's slot has more in a pocket.
type den struct {
	pocket *pocket
	kind   *pocketKind
	yaw    float64
	beaten bool
	goal   [3]float64 // where it walks with nobody to fight
	rest   float64    // until when it stands
	held   float64    // how long it has not come nearer
}

// makePockets places the encounter sites, once.
func (s *Server) makePockets() {
	if s.pocketsMade {
		return
	}
	s.pocketsMade = true
	tune := s.encounters
	if tune == nil {
		tune = encounter.Built()
	}
	zone, sites := s.encounterSites(tune)
	b := &bog{tune: tune, ticked: s.now}
	b.ward = &keepWard{name: zone.Name, levels: [2]int{zone.MinLevel, zone.MaxLevel}, bog: b}
	for _, site := range sites {
		if !site.Usable() {
			continue
		}
		pk := &pocket{Site: site, n: len(b.pockets), dawns: s.dawns}
		for _, c := range tune.Of(site.Role) {
			if kind, ok := s.creatureKind(c.ID); ok {
				pk.kind = append(pk.kind, pocketKind{c, kind})
			}
		}
		if len(pk.kind) == 0 {
			continue // no creature of the game's yet
		}
		h := fnv.New64a()
		h.Write([]byte(site.ID))
		pk.hash = h.Sum64()
		pk.y = float64(s.land.Ground(int(math.Floor(site.X)), int(math.Floor(site.Z))))
		b.pockets = append(b.pockets, pk)
	}
	if len(b.pockets) > 0 {
		s.bog = b
	}
}

// encounterSites gives the sites of the tuning's zone, and the zone: a
// test's, or those the land has for the zone's hexagons. A zone with no
// hexagons has none.
func (s *Server) encounterSites(tune *encounter.Tuning) (zones.Zone, []encounter.Site) {
	for _, z := range zones.Built().All() {
		switch {
		case z.ID != tune.Zone:
		case s.testSites != nil:
			return z, s.testSites
		default:
			return z, bogSites(s.land)
		}
	}
	return zones.Zone{}, nil
}

// bogSites gives the encounter sites the land has laid out for the Bubbling
// Bog: none for a land with no bog.
func bogSites(l worldgen.Land) (out []encounter.Site) {
	plan := l.Bog()
	if plan == nil {
		return nil
	}
	for _, a := range plan.Sites {
		out = append(out, encounter.Site{ID: a.ID, Role: a.Role, X: a.X, Z: a.Z, Radius: a.Radius})
	}
	return out
}

// creatureKind gives the game's number of a creature id: false for one the
// game has no health or attack for.
func (s *Server) creatureKind(id string) (int, bool) {
	kind, ok := kindNumbers[id]
	if s.testKinds != nil {
		kind, ok = s.testKinds[id]
	}
	return kind, ok && foes[kind].health > 0 && manners[kind].attack != nil
}

// away gives how far a place is from a site's edge, across the ground.
func (pk *pocket) away(pos [3]float64) float64 {
	return max(0, math.Hypot(pos[0]-pk.X, pos[2]-pk.Z)-pk.Radius)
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
// only with those where it can go.
func (t *thing) minds(p *player) bool {
	d := t.den()
	return d == nil || d.pocket.holds(p.pos, t.run.kw.bog.tune.Leash)
}

// wardsOnLand gives every ward of the land: the Keep's and the bog.
func (s *Server) wardsOnLand() []*keepWard {
	if s.bog == nil {
		return s.keepWards
	}
	return append(s.keepWards[:len(s.keepWards):len(s.keepWards)], s.bog.ward)
}

// pocketTick moves the encounter sites on to now: sunrise and the counts
// first, then which are awake, who is there, and their falls and rests.
func (s *Server) pocketTick() {
	s.makePockets()
	b := s.bog
	if b == nil {
		return
	}
	dt := s.now - b.ticked
	b.ticked = s.now
	kw, tune := b.ward, b.tune
	for _, pk := range b.pockets {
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
				s.pocketWake(pk)
			}
		case !pk.awake:
		case pk.left == 0:
			pk.left = s.now
		case s.now >= pk.left+tune.SleepAfter:
			s.pocketSleep(pk)
		}
	}
	if kw.run == nil {
		return
	}
	var in, watch []*player
	for _, p := range s.players {
		if !p.here || p.in != proto.Land {
			continue
		}
		at := func(pk *pocket) bool { return pk.awake && pk.holds(p.pos, tune.Leash+tune.JoinReach) }
		if slices.ContainsFunc(b.pockets, at) {
			in = append(in, p)
		}
		if b.watches(p.pos) {
			watch = append(watch, p)
		}
	}
	s.setWatch(kw, watch)
	s.setKeepers(kw, in)
	if !slices.ContainsFunc(b.pockets, func(pk *pocket) bool { return pk.awake }) {
		for _, p := range slices.Clone(kw.run.players) {
			s.leaveWard(p) // one who was down as they were taken away
		}
		kw.run, kw.watch = nil, nil
		return
	}
	s.rise(kw.run)
	s.revives(kw.run)
	s.sendHome(kw, s.wardRules())
	for _, pk := range b.pockets {
		if pk.awake && !pk.cleared {
			s.pocketFight(pk)
		}
	}
}

// watches says whether a keeper at a place is told of the bog's creatures.
func (b *bog) watches(pos [3]float64) bool {
	return slices.ContainsFunc(b.pockets, func(pk *pocket) bool { return pk.awake && pk.away(pos) <= b.tune.WakeReach })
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
	case s.bog.tune.OnReturn == encounter.Reset:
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
	pk.awake, pk.left, pk.fought = false, 0, false
	r := s.bog.ward.run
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

// pocketWake brings a site's creatures out, all of them or, with too many
// awake in the bog, none.
func (s *Server) pocketWake(pk *pocket) {
	b := s.bog
	cached := pk.slots != nil
	if !cached && !s.pocketFill(pk) {
		pk.again = s.now + pocketAgain
		return
	}
	r := b.ward.run
	left := b.tune.MostAwake
	if r != nil {
		left -= len(r.foes)
	}
	for _, sl := range pk.slots {
		if !sl.den.beaten {
			left--
		}
	}
	if left < 0 {
		return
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
				return
			}
			sl.at = at
		}
	}
	if r == nil {
		r = &run{in: proto.Land, kw: b.ward, ticked: s.now}
		b.ward.run = r
	}
	pk.awake = true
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
		sl.den.goal, sl.den.rest, sl.den.held = sl.at, 0, 0
		sl.thing = t
		s.things = append(s.things, t)
		r.foes = append(r.foes, t)
		s.tellOf(r, t.said())
	}
}

// most gives a creature's whole health, so many times its own.
func (d *den) most(party float64) int {
	return max(1, int(math.Round(float64(foes[d.kind.kind].health)*d.kind.Health*party)))
}

// pocketFill decides what a site holds until it is filled again: which
// creatures, their levels and places, and how long it is empty after them.
// It says whether there is ground for any.
func (s *Server) pocketFill(pk *pocket) bool {
	tune := s.bog.tune
	rng := rand.New(rand.NewPCG(uint64(s.land.Seed)^pk.hash, pk.fills))
	between := func(v [2]int) int { return v[0] + rng.IntN(v[1]-v[0]+1) }
	pk.respawn = tune.Respawn[0] + rng.Float64()*(tune.Respawn[1]-tune.Respawn[0])
	pk.wait = pk.respawn
	day := daytime.Built()
	night := day.Night(day.Hour(s.day))
	for i := range pk.kind {
		k := &pk.kind[i]
		n := between(k.Count)
		if night {
			n = min(n+k.NightExtra, k.Count[1])
		}
		for range n {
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

// pocketPlace finds a place in a site for a creature: dry ground, clear of
// every body on the land and of the site's others.
func (s *Server) pocketPlace(pk *pocket, rng *rand.Rand, girth float64) ([3]float64, bool) {
	for try := range pocketTries {
		a, d := rng.Float64()*2*math.Pi, math.Sqrt(rng.Float64())*pk.Radius
		if try == 0 && pk.Role != encounter.Pocket {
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
	r, tune := s.bog.ward.run, s.bog.tune
	at, there := false, 0
	for _, p := range r.players {
		at = at || pk.holds(p.pos, tune.Leash)
		if pk.holds(p.pos, tune.Leash+tune.JoinReach) {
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
			s.pocketWhole(pk, tune.Party(there))
		}
	case pk.fought && s.now >= pk.lastIn+tune.HealAfter:
		pk.fought = false
		s.pocketWhole(pk, 1)
	}
}

// pocketWhole makes a site's creatures whole, so many times as healthy as
// their own, with nobody in mind, and tells those near.
func (s *Server) pocketWhole(pk *pocket, party float64) {
	for _, sl := range pk.slots {
		t := sl.thing
		if t == nil {
			continue
		}
		t.brain.target, t.brain.taunt, t.brain.tauntUntil = nil, nil, 0
		t.brain.attacked = false // its next fight opens with its attack, not its special
		if most := sl.den.most(party); t.most != most || t.health != most {
			t.health, t.most = most, most
			s.tellOf(s.bog.ward.run, t.said())
		}
	}
}

// pocketDefeat is a pocket's creature beaten: each keeper at the pocket has
// their XP and drop, and with the last of them the site is cleared.
func (s *Server) pocketDefeat(r *run, t *thing) {
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	sl := t.slot
	d := sl.den
	sl.thing, d.beaten = nil, true
	d.pocket.touched = true
	there := &run{}
	for _, p := range r.players {
		if t.minds(p) {
			there.players = append(there.players, p)
		}
	}
	for _, p := range there.players {
		if xp := int(math.Round(float64(s.tuning().Awards.Enemy) * d.kind.XPShare)); xp > 0 {
			s.gained(p, p.char.Gain(s.tuning(), xp), xpFrom{proto.XPEnemy, t.pos})
		}
		if d.kind.Loot != encounter.LootNone {
			s.wardDrop(p, t)
		}
	}
	s.echoWon(there, echoCreature(t)) // #486
	if pk := d.pocket; !slices.ContainsFunc(pk.slots, func(o *wardSlot) bool { return !o.den.beaten }) {
		pk.cleared, pk.wait = true, pk.respawn
	}
}

// pocketKeep gives where a pocket's creature that wants to go to a place
// may stand: within its leash, off the plots and the Heart, a step up or
// down from where it is, and never with its head under water. With
// something in its way it goes along it; else it stays.
func (s *Server) pocketKeep(t *thing, to [3]float64) [3]float64 {
	pk, leash := t.den().pocket, t.run.kw.bog.tune.Leash
	feet := int(math.Round(t.pos[1]))
	for _, at := range [...][3]float64{to, {to[0], to[1], t.pos[2]}, {t.pos[0], to[1], to[2]}} {
		x, z := int(math.Floor(at[0])), int(math.Floor(at[2]))
		if pk.away(at) > leash || !s.wild(x, z) {
			continue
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
	d, b, tune := t.den(), t.brain, t.run.kw.bog.tune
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
	speed := s.pace(t) * tune.Stroll.Speed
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
	if t.den() != nil {
		if day := daytime.Built(); day.Night(day.Hour(s.day)) {
			return t.run.kw.bog.tune.NightSpeed
		}
	}
	return 1
}
