package server

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The packs of more than one zone (#570): the Mossy Meadowlands' and the
// Bubbling Bog's at once.

const (
	meadowID = "mossy_meadowlands"
	bogID    = "bubbling_bog"
)

// zonesServer is a server with those sites in those zones, by day, with both
// zones' own tuning.
func zonesServer(t *testing.T, s *Server, sites map[string][]encounter.Site) *Server {
	t.Helper()
	s.day = daytime.Built().Phase(12)
	s.encounters = []*encounter.Tuning{tuneOf(bogID), tuneOf(meadowID)}
	s.testSites = sites
	s.makePockets()
	if want := len(sites[bogID]) + len(sites[meadowID]); s.packs == nil || len(s.packs.pockets) != want {
		t.Fatalf("not all of the %d sites were placed", want)
	}
	return s
}

// apartZones is a server with a site of the meadow for each role, "m1" and
// on, and one pocket of the bog, "b1", far from each other.
func apartZones(t *testing.T, capacity int, meadow ...string) *Server {
	t.Helper()
	s := newServer(t, capacity)
	all := []encounter.Site{wildSite(t, s, 200, 97, "b1", encounter.Pocket)}
	for i, role := range meadow {
		all = append(all, wildSite(t, s, 80, 80, "m"+string(rune('1'+i)), role, all...))
	}
	return zonesServer(t, s, map[string][]encounter.Site{bogID: all[:1], meadowID: all[1:]})
}

// borderZones is a server with a small pocket of the meadow and one of the
// bog 18 blocks from edge to edge, as at a border the two share: the bog's,
// the meadow's, and the place half way.
func borderZones(t *testing.T, capacity int) (s *Server, wet, dry *pocket, mid [3]float64) {
	t.Helper()
	s = newServer(t, capacity)
	c := wildSite(t, s, 0, 97, "c", encounter.Pocket)
	at := func(id string, dx float64) []encounter.Site {
		return []encounter.Site{{ID: id, Role: encounter.Pocket, X: c.X + dx, Z: c.Z, Radius: 5}}
	}
	zonesServer(t, s, map[string][]encounter.Site{bogID: at("b1", 14), meadowID: at("m1", -14)})
	wet, dry = s.packs.pockets[0], s.packs.pockets[1]
	for _, pk := range s.packs.pockets {
		for i := range pk.kind {
			pk.kind[i].Count = [2]int{1, 1} // there is little room
		}
	}
	return s, wet, dry, onGround(s, c.X, c.Z)
}

// told gives the names a keeper was told they are in since last asked.
func told(s *Server, c *client) (names []string) {
	for _, e := range events[proto.WardState](s, c.who) {
		names = append(names, e.Name)
	}
	return names
}

// Each kind of site of the meadow has the creatures of its role, in the
// file's numbers, and its first two pockets the gentle ones.
func TestEachSiteOfTheMeadowHasItsCreatures(t *testing.T) {
	t.Parallel()
	type some struct{ least, most, low, high int }
	gentle := map[string]some{"sproutling": {5, 6, 1, 1}, "acorn_slinger": {1, 1, 1, 1}}
	pack := map[string]some{"sproutling": {5, 8, 1, 2}, "acorn_slinger": {1, 2, 1, 2}}
	want := []map[string]some{
		gentle, gentle, pack,
		{"brambleback": {1, 1, 2, 3}},
		{"mossy_ruin_golem": {1, 1, 3, 3}},
		{"glasswing_moth": {2, 3, 2, 3}, "vine_lash": {1, 2, 2, 3}},
		{"meadow_snake": {1, 2, 1, 2}},
	}
	s := apartZones(t, 1, encounter.Pocket, encounter.Pocket, encounter.Pocket, encounter.Roam, encounter.Arena,
		encounter.Conservatory, encounter.Stream)
	ann := join(t, s, "Ann")
	for i, pk := range s.packs.pockets[1:] {
		for range 6 { // some fills, for the least and the most
			approach(t, s, ann, pk)
			n := map[string]int{}
			for _, sl := range pk.slots {
				n[sl.kindID]++
				if w := want[i][sl.kindID]; sl.level < w.low || sl.level > w.high {
					t.Errorf("%s %s: %s of level %d", pk.ID, pk.Role, sl.kindID, sl.level)
				}
				if (i < 2) != (sl.harm < 1) && pk.Role == encounter.Pocket {
					t.Errorf("%s: %s does %v of its harm", pk.ID, sl.kindID, sl.harm)
				}
			}
			for id, w := range want[i] {
				if n[id] < w.least || n[id] > w.most {
					t.Errorf("%s %s has %d of %s, want %d to %d", pk.ID, pk.Role, n[id], id, w.least, w.most)
				}
			}
			if len(n) != len(want[i]) {
				t.Errorf("%s %s has %v", pk.ID, pk.Role, n)
			}
			s.pocketEmpty(pk)
		}
	}
}

// The two zones are awake at once, each with its own time and its own keeper:
// a cleared site of one comes back while a keeper fights in the other, and a
// sunrise fills both.
func TestTwoZonesKeepTheirOwnTime(t *testing.T) {
	t.Parallel()
	s := apartZones(t, 2, encounter.Pocket)
	wet, dry := s.packs.pockets[0], s.packs.pockets[1]
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	for _, c := range []*client{ann, bob} {
		s.at(c.who).safeUntil = 1e9
	}
	approach(t, s, ann, dry)
	approach(t, s, bob, wet)
	stepTo(s, ann, offEdge(s, dry, 0))
	stepTo(s, bob, offEdge(s, wet, 0))
	pass(s, 0.1)
	if a, b := told(s, ann), told(s, bob); len(a) != 1 || a[0] != "Mossy Meadowlands" || len(b) != 1 || b[0] != "The Bubbling Bog" {
		t.Errorf("Ann was told %q and Bob %q", a, b)
	}
	clearOut(s, dry)
	pass(s, 5)
	if !dry.cleared || dry.wait != dry.respawn {
		t.Fatal("the meadow's time passed with Ann there")
	}
	stepTo(s, ann, offEdge(s, dry, 60))
	pass(s, 5)
	if d := dry.respawn - dry.wait; d < 4.8 || d > 5.2 {
		t.Errorf("with Ann away and Bob in the bog %v s of 5 passed", d)
	}
	if !wet.awake || !wet.fought || out(wet) == 0 {
		t.Error("the bog's fight did not go on")
	}
	stepTo(s, bob, offEdge(s, wet, 60))
	s.dawns++
	pass(s, 0.1)
	if wet.fills != 1 || dry.fills != 1 || dry.cleared {
		t.Errorf("after sunrise the bog's was filled %d times again and the meadow's %d", wet.fills, dry.fills)
	}
}

// No creature of either zone comes out near a keeper, whichever zone the
// keeper is in.
func TestNoZonesCreaturesComeOutNearTheOthersKeeper(t *testing.T) {
	t.Parallel()
	s, wet, dry, _ := borderZones(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	stepTo(s, bob, [3]float64{wet.X, wet.y, wet.Z})         // 23 blocks from the meadow's
	stepTo(s, ann, onGround(s, dry.X-dry.Radius-38, dry.Z)) // in the meadow's wake reach
	pass(s, 5)
	if dry.awake || wet.awake {
		t.Fatal("creatures came out near Bob")
	}
	stepTo(s, bob, onGround(s, wet.X+wet.Radius+dry.zone.tune.ClearReach+60, wet.Z))
	pass(s, 0.1)
	if !dry.awake {
		t.Error("with Bob away the meadow's did not come out for Ann")
	}
}

// Where two zones meet a keeper is in one fight with the creatures of both,
// who all see them and can be hurt, and is told of one zone at a time: a step
// to and fro tells nothing, and a walk on tells the other's name.
func TestAKeeperWhereTwoZonesMeet(t *testing.T) {
	t.Parallel()
	s, wet, dry, mid := borderZones(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	p := s.at(ann.who)
	p.safeUntil = 1e9
	s.at(bob.who).safeUntil = 1e9
	s.pocketWake(wet)
	s.pocketWake(dry)
	stepTo(s, ann, onGround(s, dry.X, dry.Z))
	pass(s, 0.1)
	if got := told(s, ann); len(got) != 1 || got[0] != "Mossy Meadowlands" {
		t.Fatalf("in the meadow Ann was told %q", got)
	}
	for i := range 20 {
		stepTo(s, ann, onGround(s, mid[0]+float64(i%2*4-2), mid[2]))
		pass(s, 0.05)
	}
	if got := told(s, ann); len(got) != 0 {
		t.Errorf("at the border Ann was told %q", got)
	}
	stepTo(s, ann, mid)
	pass(s, 0.05)
	r := p.inWard.run
	for _, pk := range []*pocket{wet, dry} {
		if c := first(pk); !c.minds(p) || c.run != r || !pk.fought {
			t.Errorf("a creature of the %s does not fight Ann at the border", pk.zone.name)
		}
	}
	// While somebody is down no new name comes: the game would forget who.
	stepTo(s, bob, mid)
	pass(s, 0.05)
	s.at(bob.who).down = true
	stepTo(s, ann, onGround(s, wet.X, wet.Z))
	pass(s, 0.05)
	if got := told(s, ann); len(got) != 0 {
		t.Errorf("with Bob down Ann was told %q", got)
	}
	s.at(bob.who).down = false
	pass(s, 0.05)
	if got := told(s, ann); len(got) != 1 || got[0] != "The Bubbling Bog" {
		t.Errorf("in the bog Ann was told %q", got)
	}
	if p.inWard == nil || p.inWard.run != r {
		t.Error("Ann's fight did not go on over the border")
	}
}

// A keeper who comes to help is told where they are, also while a friend is
// down there.
func TestAKeeperWhoComesToAFallenFriendIsToldTheZone(t *testing.T) {
	t.Parallel()
	s, _, dry, _ := borderZones(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.at(ann.who).safeUntil, s.at(bob.who).safeUntil = 1e9, 1e9
	s.pocketWake(dry)
	stepTo(s, bob, onGround(s, dry.X, dry.Z))
	pass(s, 0.05)
	s.at(bob.who).down = true
	stepTo(s, ann, onGround(s, dry.X-dry.Radius-20, dry.Z))
	pass(s, 0.05)
	if got := told(s, ann); len(got) != 1 || got[0] != "Mossy Meadowlands" {
		t.Errorf("Ann was told %q", got)
	}
}

// The most awake is each zone's own: one that is full does not hold up the
// other, and neither passes its own.
func TestAFullZoneLeavesTheOtherItsRoom(t *testing.T) {
	t.Parallel()
	s := apartZones(t, 1, encounter.Pocket, encounter.Pocket)
	wet, one, two := s.packs.pockets[0], s.packs.pockets[1], s.packs.pockets[2]
	one.zone.tune.MostAwake, wet.zone.tune.MostAwake = 10, 12
	s.pocketWake(one)
	s.pocketWake(wet)
	if !one.awake || !wet.awake || out(wet) != len(wet.slots) {
		t.Fatal("the meadow's creatures took the bog's room")
	}
	s.pocketWake(two)
	if two.awake {
		t.Errorf("the meadow has %d creatures out, over 10", out(one)+out(two))
	}
	s.pocketSleep(one)
	if s.pocketWake(two); !two.awake {
		t.Error("with room again the meadow's second pocket did not wake")
	}
}

// crowdedLand is a server with four sites of up to 20 creatures in each of three
// zones that ask for 280 awake together, and a keeper in reach of them all.
func crowdedLand(t *testing.T) (*Server, *client) {
	t.Helper()
	s := oldServer(t, 1)
	s.day = daytime.Built().Phase(12)
	s.testSites = map[string][]encounter.Site{}
	var all []encounter.Site
	for i, id := range []string{bogID, meadowID, "sunlit_glassgardens"} {
		tune := tuneOf(meadowID)
		tune.Zone, tune.MostAwake, tune.WakeReach, tune.FirstPockets = id, []int{100, 100, 80}[i], 1e6, nil
		tune.Pocket = slices.Clone(tune.Pocket[:1])
		tune.Pocket[0].Count = [2]int{16, 20}
		s.encounters = append(s.encounters, tune)
		for j := range 4 {
			site := wildSite(t, s, 60, 45, id+string(rune('1'+j)), encounter.Pocket, all...)
			all, s.testSites[id] = append(all, site), append(s.testSites[id], site)
		}
	}
	return s, join(t, s, "Ann")
}

// wholeOrNot fails the test if more creatures are out than may be in all, or
// a site has some of its own out and not all.
func wholeOrNot(t *testing.T, s *Server) {
	t.Helper()
	if n := len(s.packs.ward.run.foes); n > encounter.MaxAwake {
		t.Fatalf("%d creatures are out", n)
	}
	for _, pk := range s.packs.pockets {
		if n := out(pk); n != 0 && n != len(pk.slots) {
			t.Fatalf("%s has %d of %d out", pk.ID, n, len(pk.slots))
		}
	}
}

// Zones that ask for 280 together never have more out than may be in all.
// The nearest sites are those that came out, whatever their order in the
// file, and as one is cleared the nearest that waits takes its room.
func TestAllTheZonesShareTheMostAwake(t *testing.T) {
	t.Parallel()
	s, ann := crowdedLand(t)
	pass(s, 0.1)
	for round := range 5 {
		wholeOrNot(t, s)
		far, next := 0.0, (*pocket)(nil) // the farthest that is out, and the nearest that waits
		at := s.at(ann.who).pos
		var last *pocket
		for _, pk := range s.packs.pockets {
			switch d := pk.away(at); {
			case pk.awake && !pk.cleared && d > far:
				far, last = d, pk
			case !pk.awake && !pk.cleared && (next == nil || d < next.away(at)):
				next = pk
			}
		}
		if next == nil && round >= 2 {
			break // enough are cleared that all the others are out
		}
		if last == nil || next == nil || next.away(at) < far {
			t.Fatalf("%v is out and the nearer %v waits", last, next)
		}
		clearOut(s, last)
		pass(s, 0.1)
		wholeOrNot(t, s)
		room := encounter.MaxAwake - len(s.packs.ward.run.foes)
		if !next.awake && room >= len(next.slots) {
			t.Fatalf("%s waits with room for %d", next.ID, room)
		}
	}
}

// A near site that waits for room keeps it from a smaller one farther off,
// and comes out as soon as there is enough.
func TestANearSiteIsNotStarvedOfRoom(t *testing.T) {
	t.Parallel()
	s := apartZones(t, 1, encounter.Pocket, encounter.Pocket, encounter.Roam)
	one, near, small := s.packs.pockets[1], s.packs.pockets[2], s.packs.pockets[3]
	s.pocketWake(one)
	near.zone.tune.MostAwake = out(one) + 2
	wait := []waker{{small, 90}, {near, 10}}
	s.pocketsWake(wait)
	if near.awake || small.awake {
		t.Fatalf("near %v, small %v", near.awake, small.awake)
	}
	s.pocketSleep(one)
	near.zone.tune.MostAwake = len(near.slots)
	s.pocketsWake(wait)
	if out(near) != len(near.slots) || small.awake {
		t.Errorf("with room %d of the near site's %d are out, small %v", out(near), len(near.slots), small.awake)
	}
}

// A site with a creature the game does not have is left out whole, and the
// others are there.
func TestASiteIsNeverFilledByHalves(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	at := func(id, role string, x float64) encounter.Site {
		return encounter.Site{ID: id, Role: role, X: x, Z: 300, Radius: 9}
	}
	s.testKinds = maps.Clone(kindNumbers)
	delete(s.testKinds, "acorn_slinger")
	s.testSites = map[string][]encounter.Site{
		meadowID: {at("m1", encounter.Pocket, 300), at("m2", encounter.Roam, 400), at("m3", encounter.Pocket, 500)},
		bogID:    {at("b1", encounter.Conservatory, 600)}, // the bog has no creatures for one
	}
	pass(s, 0.1)
	if s.packs == nil || len(s.packs.pockets) != 1 || s.packs.pockets[0].ID != "m2" {
		t.Errorf("placed %+v, want only the brambleback's", s.packs)
	}
}

// The game has every creature of every zone that has land.
func TestTheGameHasEveryCreatureOfAZoneWithLand(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	for _, z := range zones.Built().All() {
		if !z.Placed() {
			continue
		}
		for _, tune := range encounter.Built() {
			if tune.Zone != z.ID {
				continue
			}
			for _, of := range [][]encounter.Creature{tune.OfPocket(0), tune.Pocket, tune.Roam, tune.Arena, tune.Conservatory, tune.Stream} {
				if _, ok := s.pocketKinds(of); !ok && len(of) > 0 {
					t.Errorf("%s: the game does not have every one of %+v", z.ID, of)
				}
			}
		}
	}
}

// The meadow's sites are 30 blocks or more from edge to edge (internal/meadow
// and its tests), and a keeper anywhere in one of them does not hold up the
// next one's time.
func TestAMeadowSiteComesBackWithAKeeperInTheNextOne(t *testing.T) {
	t.Parallel()
	const between = 30.0
	s := newServer(t, 1)
	a := wildSite(t, s, 0, 97, "m1", encounter.Pocket)
	b := a
	b.ID, b.X = "m2", a.X+2*a.Radius+between
	zonesServer(t, s, map[string][]encounter.Site{meadowID: {a, b}})
	ann := join(t, s, "Ann")
	next := s.packs.pockets[1]
	next.cleared, next.respawn, next.wait = true, 20, 20
	stepTo(s, ann, offEdge(s, s.packs.pockets[0], -0.5)) // the edge nearest the next one
	pass(s, 21)
	if next.cleared {
		t.Errorf("a keeper %v blocks from it holds it up: %v s left", next.away(s.at(ann.who).pos), next.wait)
	}
}

// onGround gives where feet are on the land at x, z.
func onGround(s *Server, x, z float64) [3]float64 {
	return [3]float64{x, float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(z)))), z}
}
