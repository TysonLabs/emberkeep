package server

import (
	"bytes"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The encounter pockets of the open land (#567).

// tuneOf is the game's tuning of a zone, for a test to change on its server.
func tuneOf(zone string) *encounter.Tuning {
	for _, t := range encounter.Built() {
		if t.Zone == zone {
			own := *t
			return &own
		}
	}
	panic("no tuning for " + zone)
}

// bogTune is the bog's.
func bogTune() *encounter.Tuning {
	return tuneOf("bubbling_bog")
}

// wildSite finds level, dry, open land for a site, no nearer than between
// to the others' middles, and far enough from the keepers' homes that nobody
// is in its wake reach.
func wildSite(t *testing.T, s *Server, between float64, level int, id, role string, others ...encounter.Site) encounter.Site {
	t.Helper()
	const radius, far = 12.0, 200.0
	for x := -900.0; x <= 900; x += 20 {
	next:
		for z := -900.0; z <= 900; z += 20 {
			site := encounter.Site{ID: id, Role: role, X: x + 0.5, Z: z + 0.5, Radius: radius}
			if !s.wild(int(x), int(z)) {
				continue
			}
			for _, o := range others {
				if math.Hypot(o.X-site.X, o.Z-site.Z) < between {
					continue next
				}
			}
			for _, p := range s.players {
				if math.Hypot(p.pos[0]-site.X, p.pos[2]-site.Z) < far {
					continue next
				}
			}
			pk := &pocket{Site: site, y: float64(s.land.Ground(int(x), int(z)))}
			good, all := 0, 0
			for dx := -24.0; dx <= 24; dx += 4 {
				for dz := -24.0; dz <= 24; dz += 4 {
					all++
					if at, ok := s.pocketGround(pk, site.X+dx, site.Z+dz); ok && math.Abs(at[1]-pk.y) <= 3 {
						good++
					}
				}
			}
			if good*100 >= all*level {
				return site
			}
		}
	}
	t.Fatal("no level land for a site")
	return encounter.Site{}
}

// bogServer is a server with sites of those roles, "p1", "p2" and on,
// their creatures stood in for, by day.
func bogServer(t *testing.T, capacity int, roles ...string) *Server {
	t.Helper()
	return bogServerWith(t, capacity, 200, 97, roles...)
}

// bogServerWith is bogServer with so far between the sites' middles, and
// so many hundredths of the ground there open and level.
func bogServerWith(t *testing.T, capacity int, between float64, level int, roles ...string) *Server {
	t.Helper()
	s := newServer(t, capacity)
	s.day = daytime.Built().Phase(12)
	s.encounters = []*encounter.Tuning{bogTune()}
	var sites []encounter.Site
	for i, role := range roles {
		sites = append(sites, wildSite(t, s, between, level, "p"+string(rune('1'+i)), role, sites...))
	}
	s.testSites = map[string][]encounter.Site{"bubbling_bog": sites}
	s.makePockets()
	if s.packs == nil || len(s.packs.pockets) != len(roles) {
		t.Fatal("the sites were not placed")
	}
	return s
}

// offEdge gives a place on the ground so far from a site's edge: less than
// nothing is inside it.
func offEdge(s *Server, pk *pocket, away float64) [3]float64 {
	x := pk.X + pk.Radius + away
	return [3]float64{x, float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(pk.Z)))), pk.Z}
}

// approach has a keeper walk up from out of sight into a site's wake reach,
// and lets the site wake.
func approach(t *testing.T, s *Server, c *client, pk *pocket) {
	t.Helper()
	stepTo(s, c, offEdge(s, pk, s.packs.pockets[0].zone.tune.WakeReach-2))
	pass(s, 0.1)
	if !pk.awake || out(pk) == 0 {
		t.Fatalf("a keeper %v from the site's edge did not wake it", s.packs.pockets[0].zone.tune.WakeReach-2)
	}
}

// out counts a site's creatures that are out.
func out(pk *pocket) int {
	n := 0
	for _, sl := range pk.slots {
		if sl.thing != nil {
			n++
		}
	}
	return n
}

// first gives a creature of a site that is out.
func first(pk *pocket) *thing {
	for _, sl := range pk.slots {
		if sl.thing != nil {
			return sl.thing
		}
	}
	return nil
}

// clearOut beats every creature of a site.
func clearOut(s *Server, pk *pocket) {
	for t := first(pk); t != nil; t = first(pk) {
		s.defeat(t, s.now)
	}
}

// roster is what a site was filled with.
func roster(pk *pocket) (out []any) {
	for _, sl := range pk.slots {
		out = append(out, [4]any{sl.kindID, sl.level, sl.at, sl.den.yaw})
	}
	return append(out, pk.respawn)
}

// A world with no bog has none of its creatures, whoever stands anywhere; and
// a site with no creature the game has is not placed.
func TestAWorldWithNoBogHasNoneOfItsCreatures(t *testing.T) {
	t.Parallel()
	s := oldWorld(t, 21, 0)
	ann := join(t, s, "Ann")
	things := len(s.things)
	x, z := s.land.Grid().Centre(hexgrid.Hex{Q: 4, R: 0})
	for _, at := range [][2]float64{{-600, 0}, {-300, 0}, {0, 0}, {300, 0}, {600, 0}, {x, z}} {
		stepTo(s, ann, [3]float64{at[0], float64(s.land.Ground(int(at[0]), int(at[1]))), at[1]})
		pass(s, 0.2)
	}
	if s.packs != nil || len(s.things) != things || !reflect.DeepEqual(s.wardsOnLand(), s.keepWards) {
		t.Errorf("a bog %v, %d things of %d", s.packs != nil, len(s.things), things)
	}

	other := newServer(t, 1)
	other.testKinds = map[string]int{}
	other.testSites = map[string][]encounter.Site{"bubbling_bog": {{ID: "a", Role: encounter.Pocket, X: 300, Z: 300, Radius: 10}}}
	pass(other, 0.1)
	if other.packs != nil {
		t.Error("a site with no creature the game has was placed")
	}
}

// In the game as it is a new world has every site of its bog, and each of the
// three kinds of site fills with creatures when a keeper comes by.
func TestANewWorldHasTheBogsCreatures(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	pass(s, 0.1)
	sites := s.land.Bog().Sites
	if len(sites) == 0 || s.bog == nil || len(s.bog.pockets) != len(sites) {
		t.Fatalf("the land has %d sites and the bog %+v", len(sites), s.bog)
	}
	roles := map[string]bool{}
	for _, pk := range s.bog.pockets {
		if roles[pk.Role] {
			continue
		}
		roles[pk.Role] = true
		s.day = daytime.Built().Phase(12)
		approach(t, s, ann, pk)
		for _, sl := range pk.slots {
			if sl.thing == nil {
				t.Errorf("site %s, %s: a creature is not out", pk.ID, pk.Role)
			}
		}
	}
	if len(roles) != 3 {
		t.Errorf("the bog has sites of %v", roles)
	}
}

// A keeper alone, wherever they stand in the game's own bog, never has so
// many creatures within the wake reach that a site must stay asleep.
func TestAKeeperAloneNeverMeetsTheMostAwake(t *testing.T) {
	t.Parallel()
	tune := encounter.Built()
	full := map[string]int{}
	for _, role := range []string{encounter.Pocket, encounter.Roam, encounter.Arena} {
		for _, c := range tune.Of(role) {
			full[role] += c.Count[1]
		}
	}
	for seed := range uint32(12) {
		sites := worldgen.Fresh(seed, 1).Bog().Sites
		arenas := 0
		for _, from := range sites {
			if from.Role == encounter.Arena {
				arenas++
			}
			for x := from.X - 60; x <= from.X+60; x += 4 {
				for z := from.Z - 60; z <= from.Z+60; z += 4 {
					near := 0
					for _, s := range sites {
						if math.Hypot(x-s.X, z-s.Z) <= s.Radius+tune.WakeReach {
							near += full[s.Role]
						}
					}
					if near > tune.MostAwake {
						t.Fatalf("seed %d: %d creatures wake for a keeper at %v, %v, over %d", seed, near, x, z, tune.MostAwake)
					}
				}
			}
		}
		if arenas != 1 {
			t.Errorf("seed %d: the bog has %d arenas", seed, arenas)
		}
	}
}

// What fills a site comes from the land's seed, its id and how many times
// it was filled, not from who came when, and is inside the file's numbers.
func TestAPocketIsFilledFromTheSeedAndItsSite(t *testing.T) {
	t.Parallel()
	fill := func(wait float64) (*Server, *pocket) {
		s := bogServer(t, 1, encounter.Pocket)
		ann := join(t, s, "Ann")
		pass(s, wait)
		approach(t, s, ann, s.packs.pockets[0])
		return s, s.packs.pockets[0]
	}
	s, a := fill(0.1)
	_, b := fill(7.3)
	if !reflect.DeepEqual(roster(a), roster(b)) {
		t.Errorf("the same site was filled with\n%v\nand\n%v", roster(a), roster(b))
	}
	n := map[string]int{}
	for i, sl := range a.slots {
		n[sl.kindID]++
		if a.away(sl.at) > 0 || sl.level < 5 || sl.level > 6 || sl.thing == nil || sl.thing.pos != sl.at {
			t.Errorf("creature %d of level %d is at %v, %v from the site", i, sl.level, sl.at, a.away(sl.at))
		}
		for _, o := range a.slots[:i] {
			if flat(o.at, sl.at) < apart {
				t.Errorf("two creatures come out %v apart", flat(o.at, sl.at))
			}
		}
	}
	if n["barf_blob"] < 5 || n["barf_blob"] > 10 || n["bog_goblin_mage"] < 1 || n["bog_goblin_mage"] > 2 {
		t.Errorf("a pocket of %v", n)
	}
	if a.respawn < 180 || a.respawn > 300 {
		t.Errorf("empty for %v s", a.respawn)
	}
	was := roster(a)
	s.pocketEmpty(a)
	s.pocketFill(a)
	if reflect.DeepEqual(was, roster(a)) {
		t.Error("a site filled again is as it was")
	}
}

// A new creature comes out clear of every body on the land, not only of
// its own site's.
func TestAPocketsCreaturesComeOutClearOfEveryBody(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Arena)
	pk := s.packs.pockets[0]
	mid, _ := s.pocketGround(pk, pk.X, pk.Z)
	s.things = append(s.things, &thing{in: proto.Land, id: 1 << 20, kind: proto.Dummy, pos: mid, girth: 2})
	approach(t, s, join(t, s, "Ann"), pk)
	if d := flat(first(pk).pos, mid); d < 2+foes[proto.BarfBlob].girth {
		t.Errorf("it came out %v from a wide thing's middle", d)
	}
	// And walks round one: a big thing in its way is never walked into.
	c := first(pk)
	c.pos = [3]float64{mid[0] - 2.6, mid[1], mid[2]}
	if to := s.room(c, [3]float64{mid[0] - 1.5, mid[1], mid[2]}); flat(to, mid) < 2 {
		t.Errorf("it walks to %v from a wide thing's middle", flat(to, mid))
	}
}

// Creatures come out only while every keeper is past the clear reach: one
// who is there already sees nothing appear until they have been away.
func TestNoCreatureComesOutNearAKeeper(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Pocket)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	pk := s.packs.pockets[0]
	stepTo(s, ann, offEdge(s, pk, 10)) // as by a server's start: no walk up
	stepTo(s, bob, offEdge(s, pk, s.packs.pockets[0].zone.tune.WakeReach-2))
	pass(s, 5)
	if pk.awake {
		t.Fatal("creatures came out 10 blocks from Ann")
	}
	stepTo(s, ann, offEdge(s, pk, s.packs.pockets[0].zone.tune.ClearReach+1))
	pass(s, 0.1)
	if !pk.awake || len(events[proto.Thing](s, bob.who)) != len(pk.slots) {
		t.Error("with both past the clear reach the site did not wake for them")
	}
}

// A cleared pocket fills again after its time, which passes only while
// every keeper is past the clear reach. One who comes back pauses it, or
// with on_return "reset" starts it over.
func TestAClearedPocketComesBackOnlyWithNobodyNear(t *testing.T) {
	t.Parallel()
	for _, how := range []string{encounter.Pause, encounter.Reset} {
		s := bogServer(t, 1, encounter.Pocket)
		s.encounters[0].Respawn = [2]float64{20, 20}
		s.encounters[0].OnReturn = how
		ann := join(t, s, "Ann")
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		near, away := offEdge(s, pk, 0), offEdge(s, pk, s.encounters[0].ClearReach+3)
		stepTo(s, ann, near)
		pass(s, 0.1)
		s.defeat(first(pk), s.now)
		if pk.cleared {
			t.Fatal("cleared with creatures left")
		}
		clearOut(s, pk)
		pass(s, 60)
		if !pk.cleared || out(pk) > 0 || pk.wait != 20 {
			t.Fatalf("%s: with Ann there the count went on to %v", how, pk.wait)
		}
		stepTo(s, ann, away)
		pass(s, 15)
		stepTo(s, ann, near)
		pass(s, 30)
		if !pk.cleared || out(pk) > 0 {
			t.Fatalf("%s: creatures came out by Ann", how)
		}
		stepTo(s, ann, away)
		pass(s, 4)
		if !pk.cleared {
			t.Fatalf("%s: back before its time", how)
		}
		pass(s, 2)
		if back := out(pk) > 0; back != (how == encounter.Pause) {
			t.Fatalf("%s: after 15 s and 6 s of 20, back is %v", how, back)
		}
		pass(s, 15)
		if out(pk) == 0 || pk.cleared || pk.fills != 1 {
			t.Errorf("%s: it never came back", how)
		}
	}
}

// The count goes on with nobody on the land at all.
func TestAClearedPocketCountsWithNobodyOnline(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	ann := join(t, s, "Ann")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	clearOut(s, pk)
	s.Leave(ann.who)
	pass(s, pk.respawn+1)
	if pk.cleared || pk.awake || s.packs.ward.run != nil {
		t.Errorf("cleared %v, awake %v", pk.cleared, pk.awake)
	}
}

// Sunrise fills a partly cleared pocket anew, however many went by, once
// nobody is near; until then it waits.
func TestSunriseFillsAPocketOnceNobodyIsNear(t *testing.T) {
	t.Parallel()
	for _, days := range []float64{1, 3} {
		s := bogServer(t, 1, encounter.Pocket)
		ann := join(t, s, "Ann")
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.1)
		n := len(pk.slots)
		s.at(ann.who).safeUntil = math.Inf(1)
		s.defeat(first(pk), s.now)
		s.dayLength = 1 / days // a tick of a second is that many days
		s.Tick(1)
		if s.dawns != int(days) {
			t.Fatalf("%v days passed as %d sunrises", days, s.dawns)
		}
		s.dayLength = 1e9
		pass(s, 5)
		if pk.fills != 0 || out(pk) != n-1 {
			t.Fatal("sunrise changed the pocket Ann fights in")
		}
		s.Events(ann.who)
		stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach+1))
		pass(s, 0.1)
		if gone := len(events[proto.Vanished](s, ann.who)); gone != n-1 {
			t.Errorf("Ann, still in its wake reach, was told of %d of the %d old creatures gone", gone, n-1)
		}
		if pk.fills != 1 || out(pk) != len(pk.slots) || slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.den.beaten }) {
			t.Errorf("after sunrise and Ann's leaving: filled %d times, %d of %d out", pk.fills, out(pk), len(pk.slots))
		}
		pass(s, 5)
		if pk.fills != 1 {
			t.Errorf("%v sunrises filled it %d times", days, pk.fills)
		}
	}

	// With nobody online it is ready too, and one nobody touched stays.
	s := bogServer(t, 1, encounter.Pocket, encounter.Pocket)
	ann := join(t, s, "Ann")
	one, two := s.packs.pockets[0], s.packs.pockets[1]
	approach(t, s, ann, two)
	pass(s, 0.1)
	approach(t, s, ann, one)
	s.defeat(first(one), s.now)
	s.Leave(ann.who)
	s.dawns += 2
	pass(s, 0.1)
	if one.fills != 1 || two.fills != 0 || one.slots != nil {
		t.Errorf("sunrise with nobody on: filled %d and %d times", one.fills, two.fills)
	}
}

// A site sleeps a while after the last keeper left its wake reach, with no
// creature of it left, and wakes with those not beaten, whole, in place.
func TestAPocketSleepsAndKeepsWhoWasBeaten(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	ann := join(t, s, "Ann")
	things := len(s.things)
	pk := s.packs.pockets[0]
	pass(s, 1)
	if len(s.things) != things || pk.slots != nil {
		t.Fatal("a site nobody is near is filled")
	}
	approach(t, s, ann, pk)
	n := len(pk.slots)
	s.defeat(first(pk), s.now)
	hurt := first(pk)
	hurt.health = 1
	s.Events(ann.who)
	stepTo(s, ann, offEdge(s, pk, s.encounters[0].WakeReach+5))
	pass(s, s.encounters[0].SleepAfter-1)
	if !pk.awake {
		t.Fatal("asleep before its time")
	}
	pass(s, 1.5)
	if pk.awake || len(s.things) != things || s.packs.ward.run != nil {
		t.Fatalf("awake %v, %d things of %d", pk.awake, len(s.things), things)
	}
	if got := len(events[proto.Vanished](s, ann.who)); got != n-1 {
		t.Errorf("Ann was told of %d creatures gone, want %d", got, n-1)
	}
	approach(t, s, ann, pk)
	if out(pk) != n-1 || pk.fills != 0 {
		t.Errorf("%d of %d out again", out(pk), n-1)
	}
	for _, sl := range pk.slots {
		if c := sl.thing; c != nil && (c.health != c.most || c.pos != sl.at) {
			t.Errorf("a creature woke with %d of %d health at %v, its place %v", c.health, c.most, c.pos, sl.at)
		}
	}
}

// No more than most_awake creatures are out: a site that would pass it
// waits, whole, for room.
func TestTheBogsCapHolds(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Pocket, encounter.Pocket)
	s.encounters[0].MostAwake = 12
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	one, two := s.packs.pockets[0], s.packs.pockets[1]
	approach(t, s, ann, one)
	stepTo(s, bob, offEdge(s, two, s.encounters[0].WakeReach-2))
	pass(s, 1)
	if len(one.slots)+len(two.slots) <= 12 {
		t.Fatalf("pockets of %d and %d do not test the cap", len(one.slots), len(two.slots))
	}
	if two.awake || len(s.packs.ward.run.foes) > 12 {
		t.Fatalf("%d creatures out", len(s.packs.ward.run.foes))
	}
	clearOut(s, one)
	pass(s, 0.1)
	if out(two) != len(two.slots) {
		t.Error("with room again the second site did not wake whole")
	}
}

// Its creatures come after a keeper in their pocket, never leave it, and
// walk home once the keeper has gone; nobody outside can hurt them.
func TestAPocketsCreaturesKeepToIt(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	ann := join(t, s, "Ann")
	p, pk, leash := s.at(ann.who), s.packs.pockets[0], s.encounters[0].Leash
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, leash-1))
	p.safeUntil = math.Inf(1)
	walk := func(secs float64) {
		t.Helper()
		for range int(secs * 20) {
			s.Tick(0.05)
			p.prev = p.pos
			for _, c := range s.packs.ward.run.foes {
				if pk.away(c.pos) > leash+1e-9 {
					t.Fatalf("a creature is %v out of its pocket", pk.away(c.pos))
				}
			}
		}
	}
	walk(15)
	near := first(pk)
	for _, c := range s.packs.ward.run.foes {
		if flat(c.pos, p.pos) < flat(near.pos, p.pos) {
			near = c
		}
	}
	if d := flat(near.pos, p.pos); d > 6 {
		t.Fatalf("after 15 s the nearest creature is %v from Ann", d)
	}
	if !s.mayHurt(p, near, s.now) {
		t.Error("Ann in the pocket cannot hurt its creature")
	}
	near.health = 1
	stepTo(s, ann, offEdge(s, pk, leash+2))
	pass(s, 0.05)
	if !s.inRun(p) || s.mayHurt(p, near, s.now) {
		t.Errorf("Ann just outside: in the run %v, can hurt them %v", s.inRun(p), s.mayHurt(p, near, s.now))
	}
	walk(40)
	for _, sl := range pk.slots {
		if c := sl.thing; flat(c.pos, sl.at) > 2 || c.health != c.most || c.brain.target != nil {
			t.Errorf("a creature is %v from its place with %d of %d health", flat(c.pos, sl.at), c.health, c.most)
		}
	}
}

// A site on the very edge of a keeper's plot: no creature goes onto it.
func TestAPocketsCreaturesStayOffThePlots(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	pk := s.packs.pockets[0]
	approach(t, s, join(t, s, "Ann"), pk)
	c := first(pk)
	x, z := s.home(1)
	pk.X, pk.Z, pk.y = x, z, float64(s.land.Ground(int(x), int(z)))
	c.pos = [3]float64{x, pk.y, z}
	to := [3]float64{x + 1, pk.y, z}
	if got := s.pocketKeep(c, to); got != c.pos {
		t.Errorf("on Ann's plot it goes to %v", got)
	}
	if _, ok := s.pocketGround(pk, x, z); ok {
		t.Error("a creature comes out on a plot")
	}
	lx, lz, _ := s.land.KeepLanding()
	if s.wild(int(lx), int(lz)) {
		t.Error("the Keep's hexagon is open land")
	}
}

// A keeper downed on the land alone wakes in the Hearthyard, whole and out
// of the fight; a friend by them helps them up where they knelt.
func TestTheFallRuleInAPocket(t *testing.T) {
	t.Parallel()
	setup := func(n int) (*Server, []*client) {
		s := bogServer(t, 2, encounter.Pocket)
		pk := s.packs.pockets[0]
		cs := []*client{join(t, s, "Ann"), join(t, s, "Bob")}[:n]
		approach(t, s, cs[0], pk)
		clearOut(s, pk) // so nobody is hurt again
		for i, c := range cs {
			at := offEdge(s, pk, -float64(i))
			stepTo(s, c, at)
		}
		pass(s, 0.1)
		s.knockDown(s.at(cs[0].who), s.now)
		return s, cs
	}
	s, cs := setup(1)
	p := s.at(cs[0].who)
	pass(s, s.wardRules().HomeAlone+0.3)
	x, z, _ := s.land.KeepLanding()
	if p.down || p.health != p.most() || p.pos[0] != x || p.pos[2] != z || s.inRun(p) {
		t.Errorf("alone: down %v, at %v, in the run %v", p.down, p.pos, s.inRun(p))
	}

	s, cs = setup(2)
	p = s.at(cs[0].who)
	knelt := p.pos
	pass(s, s.wardRules().HomeWait-0.5)
	if p.down || flat(p.pos, knelt) > 0.01 {
		t.Errorf("with a friend by them: down %v, %v from where they knelt", p.down, flat(p.pos, knelt))
	}

	// One who is taken off the land while down is whole.
	s, cs = setup(1)
	p = s.at(cs[0].who)
	s.Leave(cs[0].who)
	pass(s, 0.1)
	if p.down || p.inWard != nil {
		t.Error("a keeper who left while down is still down in the bog")
	}
}

// A pack is as healthy as the keepers there make it as the fight starts.
func TestPocketHealthGrowsWithTheKeepersThere(t *testing.T) {
	t.Parallel()
	for n, times := range map[int]float64{1: 1, 2: 1.5, 4: 2.5} {
		s := bogServer(t, 4, encounter.Pocket)
		pk := s.packs.pockets[0]
		var cs []*client
		for _, name := range []string{"Ann", "Bob", "Cat", "Dan"}[:n] {
			cs = append(cs, join(t, s, name))
		}
		approach(t, s, cs[0], pk)
		for i, c := range cs {
			stepTo(s, c, offEdge(s, pk, -2*float64(i)))
		}
		pass(s, 0.05)
		want := int(math.Round(float64(foes[proto.BarfBlob].health) * times))
		if c := first(pk); c.most != want || c.health != want {
			t.Errorf("%d keepers: %d of %d health, want %d", n, c.health, c.most, want)
		}
	}
}

// By night a pack has one more, never past its most, and walks slower.
func TestNightIsGentle(t *testing.T) {
	t.Parallel()
	fill := func(hour float64) (*Server, *pocket) {
		s := bogServer(t, 1, encounter.Pocket)
		s.day = daytime.Built().Phase(hour)
		pk := s.packs.pockets[0]
		approach(t, s, join(t, s, "Ann"), pk)
		return s, pk
	}
	day, dp := fill(12)
	night, np := fill(0)
	blobs := func(pk *pocket) (n int) {
		for _, sl := range pk.slots {
			if sl.kindID == "barf_blob" {
				n++
			}
		}
		return n
	}
	if want := min(blobs(dp)+1, 10); blobs(np) != want {
		t.Errorf("%d blobs by night and %d by day", blobs(np), blobs(dp))
	}
	if a, b := day.pace(first(dp)), night.pace(first(np)); math.Abs(b-0.9*a) > 1e-9 {
		t.Errorf("a creature walks %v by night and %v by day", b, a)
	}
}

// Each keeper in the pocket has the kind's share of an enemy's XP; one
// outside it has none.
func TestAPocketsXPIsItsShare(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Pocket)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	stepTo(s, bob, offEdge(s, pk, s.encounters[0].Leash+5))
	pass(s, 0.05)
	want := map[string]int{"barf_blob": 2, "bog_goblin_mage": 5}
	for _, sl := range pk.slots {
		was, bobs := s.at(ann.who).char.XP, s.at(bob.who).char.XP
		s.defeat(sl.thing, s.now)
		if got := s.at(ann.who).char.XP - was; got != want[sl.kindID] {
			t.Errorf("a %s gave Ann %d XP, want %d", sl.kindID, got, want[sl.kindID])
		}
		if s.at(bob.who).char.XP != bobs {
			t.Error("Bob outside the pocket had XP")
		}
	}
	if !pk.cleared {
		t.Error("a pocket with all beaten is not cleared")
	}
}

// An elite walks its round; the mini-boss stays in its arena's middle.
func TestAnEliteWalksItsRound(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Roam, encounter.Arena)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	bear, hound := s.packs.pockets[0], s.packs.pockets[1]
	approach(t, s, ann, bear)
	approach(t, s, bob, hound)
	if len(bear.slots) != 1 || len(hound.slots) != 1 {
		t.Fatalf("%d and %d creatures", len(bear.slots), len(hound.slots))
	}
	b, h := first(bear), first(hound)
	home, far := b.pos, 0.0
	for range 60 * 20 {
		s.Tick(0.05)
		far = max(far, flat(b.pos, home))
		if bear.away(b.pos) > 0.5 {
			t.Fatalf("it is %v out of its round", bear.away(b.pos))
		}
	}
	if far < 4 {
		t.Errorf("in a minute it went %v from where it came out", far)
	}
	if h.pos != hound.slots[0].at {
		t.Error("the mini-boss walked off")
	}
}

// Nothing of a pocket is saved: a server started again fills it afresh.
func TestPocketsAreNotSaved(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	pk := s.packs.pockets[0]
	ann := join(t, s, "Ann")
	pass(s, 0.1)
	save := func() []byte {
		var b bytes.Buffer
		if _, err := s.Snapshot().WriteTo(&b); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	approach(t, s, ann, pk)
	clearOut(s, pk)
	pass(s, 0.1)
	with := save()
	things := s.things
	s.things = slices.DeleteFunc(slices.Clone(things), func(o *thing) bool { return o.den() != nil })
	s.packs, s.dawns, s.dirty = nil, 0, true
	if !bytes.Equal(with, save()) {
		t.Error("the save of a world with a cleared pocket has something of it")
	}
}

// A pack that healed and slept after a fight is still filled anew at sunrise.
func TestSunriseRemembersAPocketAfterHealingAndSleep(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	pk := s.packs.pockets[0]
	ann := join(t, s, "Ann")
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	pass(s, 0.1)
	first(pk).health = 1
	stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach-2))
	pass(s, s.encounters[0].HealAfter+1)
	s.Leave(ann.who)
	pass(s, s.encounters[0].SleepAfter+1)
	s.dawns++
	s.Tick(0.05)
	if pk.fills != 1 || pk.slots != nil {
		t.Fatal("sunrise forgot the fight after the pack healed and slept")
	}
}

// A sunrise before a fight does not take the place of its respawn time.
func TestSunriseDoesNotRefillAFightStartedAfterDawn(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket)
	pk := s.packs.pockets[0]
	ann := join(t, s, "Ann")
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach-2))
	s.dawns++
	s.Tick(0.05)
	stepTo(s, ann, offEdge(s, pk, 0))
	pass(s, 0.1)
	clearOut(s, pk)
	stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach+1))
	s.Tick(0.05)
	if !pk.cleared || pk.fills != 0 {
		t.Fatal("an earlier sunrise skipped the new fight's respawn timer")
	}
}

// The same for a pack that was fought before that sunrise and healed whole:
// the new fight is after it. One with a creature beaten before is still due.
func TestANewFightWithAHealedPackIsAfterTheSunrise(t *testing.T) {
	t.Parallel()
	for _, beaten := range []bool{false, true} {
		s := bogServer(t, 1, encounter.Pocket)
		pk := s.packs.pockets[0]
		ann := join(t, s, "Ann")
		s.at(ann.who).safeUntil = math.Inf(1)
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.1)
		if beaten {
			s.defeat(first(pk), s.now)
		}
		stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach-2)) // near, and not in the fight
		pass(s, s.encounters[0].HealAfter+1)
		s.dawns++
		s.Tick(0.05)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.1)
		clearOut(s, pk)
		stepTo(s, ann, offEdge(s, pk, s.encounters[0].ClearReach+1))
		s.Tick(0.05)
		if filled := pk.fills == 1; filled != beaten {
			t.Errorf("with one beaten before sunrise %v, filled at once %v", beaten, filled)
		}
	}
}

// A creature does not wake on one of another site's that came out first.
func TestPocketWakeChecksSleepingPlacesAgain(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Arena, encounter.Arena)
	one, two := s.packs.pockets[0], s.packs.pockets[1]
	two.X, two.Z, two.y = one.X-0.25, one.Z, one.y
	ann := join(t, s, "Ann")
	// Approach from the east, just outside the second site's wake reach.
	stepTo(s, ann, offEdge(s, one, s.encounters[0].WakeReach))
	s.Tick(0.05)
	if !one.awake || two.awake {
		t.Fatal("only the eastern site should be awake")
	}
	stepTo(s, ann, offEdge(s, one, s.encounters[0].WakeReach+5))
	pass(s, s.encounters[0].SleepAfter+1)
	// From the west the second wakes first, beside the first's old place.
	stepTo(s, ann, [3]float64{two.X - two.Radius - s.encounters[0].WakeReach, two.y, two.Z})
	s.Tick(0.05)
	if one.awake || !two.awake {
		t.Fatal("only the western site should be awake")
	}
	approach(t, s, ann, one)
	if flat(first(one).pos, first(two).pos) < apart {
		t.Fatal("the sleeping creature woke on top of another body")
	}
}
