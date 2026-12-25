package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// The packs of the Whispering Amberwood (#576) on the land the generator
// makes.

// amberHexes are made-up hexagons for a wood, beside the game's bog.
var amberHexes = []hexgrid.Hex{{Q: 4, R: -2}, {Q: 4, R: -3}, {Q: 5, R: -3}}

// wholeWood is a server whose land has the wood on so many hexagons and no
// other zone, with the game's own tuning and creatures, by day.
func wholeWood(t *testing.T, hexes int) *Server {
	t.Helper()
	s := serverOn(t, worldgen.New(7, 1).WithAmberwood(amberHexes[:hexes]...))
	s.day = daytime.Built().Phase(12)
	s.makePockets()
	if s.packs == nil || len(s.packs.pockets) != len(s.land.Amberwood().Sites) {
		t.Fatal("not every site of the wood was placed")
	}
	return s
}

// siteOf gives the first site of a role, and the site nearest to it.
func siteOf(s *Server, role string) (pk, next *pocket) {
	for _, one := range s.packs.pockets {
		if one.Role == role {
			pk = one
			break
		}
	}
	for _, one := range s.packs.pockets {
		if one != pk && (next == nil || one.away([3]float64{pk.X, 0, pk.Z}) < next.away([3]float64{pk.X, 0, pk.Z})) {
			next = one
		}
	}
	return pk, next
}

// On a wood of one, two and three hexagons every site has all the creatures
// of its role out, on open ground of its own: 5 to 8 myconids with 1 or 2 of
// scarecrows and wisps together, 10 at most in all, a treant, or the owlbear. The sites are far enough apart for the
// game's reaches.
func TestEverySiteOfTheWoodIsFilled(t *testing.T) {
	t.Parallel()
	for hexes := 1; hexes <= 3; hexes++ {
		s := wholeWood(t, hexes)
		ann := join(t, s, "Ann")
		roles := map[string]int{}
		for _, pk := range s.packs.pockets {
			roles[pk.Role]++
			tune := pk.zone.tune
			stepTo(s, ann, offEdge(s, pk, 500))
			pass(s, tune.SleepAfter+0.2)
			approach(t, s, ann, pk)
			n := map[string]int{}
			for _, sl := range pk.slots {
				if sl.thing == nil {
					t.Errorf("%s: a %s is not out", pk.ID, sl.kindID)
				}
				n[sl.kindID]++
				if pk.away(sl.at) > 0 || !s.land.Open(sl.at[0], sl.at[2]) {
					t.Errorf("%s: a %s comes out at %v", pk.ID, sl.kindID, sl.at)
				}
			}
			ok := false
			switch pk.Role {
			case encounter.Pocket:
				my, lead := n["lantern_myconid"], n["hollow_scarecrow"]+n["shrine_wisp"]
				ok = my >= 5 && my <= 8 && lead >= 1 && lead <= 2 && my+lead == len(pk.slots)
			case encounter.Roam:
				ok = n["amber_treant"] == 1 && len(pk.slots) == 1
			case encounter.Arena:
				ok = n["elder_owlbear"] == 1 && len(pk.slots) == 1 && pk.slots[0].level == 9
			}
			if !ok {
				t.Errorf("%d hexagons: %s has %v", hexes, pk.ID, n)
			}
			for _, o := range s.packs.pockets {
				gap := math.Hypot(o.X-pk.X, o.Z-pk.Z) - o.Radius - pk.Radius
				if o != pk && (gap <= tune.ClearReach || gap <= 2*tune.Leash) {
					t.Errorf("%s and %s are %.1f blocks apart", pk.ID, o.ID, gap)
				}
			}
		}
		if roles[encounter.Pocket] < 2 || roles[encounter.Roam] != hexes || roles[encounter.Arena] != 1 {
			t.Errorf("%d hexagons have sites %v", hexes, roles)
		}
	}
}

// By night a pocket has as many more myconids as the file says, and never
// more than 10 creatures in all: 1 or 2 of them scarecrows or wisps, as by day.
func TestTheWoodHasMoreMyconidsByNight(t *testing.T) {
	t.Parallel()
	s := wholeWood(t, 3)
	more := 0
	for _, pk := range s.packs.pockets {
		var had [2]map[string]int
		for i, hour := range []float64{12, 23} {
			s.day = daytime.Built().Phase(hour)
			pk.slots = nil
			if !s.pocketFill(pk) {
				t.Fatalf("%s has no creature", pk.ID)
			}
			had[i] = map[string]int{}
			for _, sl := range pk.slots {
				had[i][sl.kindID]++
			}
			if lead := had[i]["hollow_scarecrow"] + had[i]["shrine_wisp"]; pk.Role == encounter.Pocket && (lead < 1 || lead > 2) {
				t.Errorf("%s has %d leaders at %v o'clock", pk.ID, lead, hour)
			}
			if len(pk.slots) > 10 {
				t.Errorf("%s has %d creatures at %v o'clock", pk.ID, len(pk.slots), hour)
			}
		}
		pk.slots = nil
		for _, k := range pk.kind {
			day, night := had[0][k.ID], had[1][k.ID]
			if k.ID != "lantern_myconid" {
				continue
			}
			if want := min(day+2, 8); night != want {
				t.Errorf("%s has %d %s by day and %d by night, want %d", pk.ID, day, k.ID, night, want)
			}
			more += night - day
		}
	}
	if more == 0 {
		t.Error("no pocket has more by night")
	}
}

// A cleared pocket comes back while a keeper stands in the nearest other
// site, and so does the owlbear of the arena.
func TestASiteOfTheWoodComesBack(t *testing.T) {
	t.Parallel()
	for _, role := range []string{encounter.Pocket, encounter.Arena} {
		s := wholeWood(t, 2)
		pk, next := siteOf(s, role)
		ann := join(t, s, "Ann")
		s.at(ann.who).safeUntil = math.Inf(1)
		approach(t, s, ann, pk)
		clearOut(s, pk)
		pass(s, 0.1)
		if back := pk.zone.tune.RespawnOf(role); !pk.cleared || pk.respawn < back[0] || pk.respawn > back[1] {
			t.Fatalf("%s: cleared %v, back after %v s", pk.ID, pk.cleared, pk.respawn)
		}
		stepTo(s, ann, [3]float64{next.X, next.y, next.Z})
		pass(s, pk.respawn-2)
		if !pk.cleared {
			t.Errorf("%s came back too soon", pk.ID)
		}
		pass(s, 3)
		if pk.cleared {
			t.Errorf("%s did not come back with a keeper at %s", pk.ID, next.ID)
		}
		approach(t, s, ann, pk)
		if out(pk) != len(pk.slots) || role == encounter.Arena && first(pk).kind != proto.ElderOwlbear {
			t.Errorf("%s: %d of %d are out again", pk.ID, out(pk), len(pk.slots))
		}
	}
}

func holds(pk *pocket, id string) bool {
	return slices.ContainsFunc(pk.slots, func(sl *wardSlot) bool { return sl.kindID == id })
}

// Every kind of the wood uses its attack and its special where it lives. No
// creature makes its special first, twice in a row or before its cooldown.
func TestTheWoodsPacksUseBothTheirAttacks(t *testing.T) {
	t.Parallel()
	s := wholeWood(t, 1)
	ann := join(t, s, "Ann")
	s.at(ann.who).safeUntil = math.Inf(1)
	attacks, specials := map[int]int{}, map[int]int{} // by kind
	for _, role := range []string{encounter.Pocket, encounter.Roam, encounter.Arena} {
		pk, _ := siteOf(s, role)
		stepTo(s, ann, offEdge(s, pk, 500))
		pass(s, 0.1)
		for role == encounter.Pocket && !(holds(pk, "hollow_scarecrow") && holds(pk, "shrine_wisp")) {
			pk.slots = nil // a pack with one of each leader
			pk.fills++
			s.pocketFill(pk)
		}
		approach(t, s, ann, pk)
		stepTo(s, ann, onGround(s, pk.X+3, pk.Z))
		s.Events(ann.who)
		kind := map[int]int{}
		for _, sl := range pk.slots {
			kind[int(sl.thing.id)] = sl.kind
		}
		last, burst := map[int]proto.WindUp{}, map[int]proto.WindUp{}
		for range 60 * 20 {
			pass(s, 0.05)
			for _, w := range events[proto.WindUp](s, ann.who) {
				id := int(w.ID)
				k, ours := kind[id]
				if !ours {
					continue
				}
				m := manners[k]
				before, any := last[id]
				last[id] = w
				if w.Attack != m.special.ID {
					attacks[k]++
					continue
				}
				specials[k]++
				if !any || before.Attack == m.special.ID {
					t.Errorf("%s: kind %d makes its special first or twice in a row", pk.ID, k)
				}
				if b, ok := burst[id]; ok && w.Start-b.Start < m.special.Cooldown {
					t.Errorf("%s: kind %d makes its special again after %v s", pk.ID, k, w.Start-b.Start)
				}
				burst[id] = w
			}
		}
	}
	for _, k := range amberKinds {
		if attacks[k] == 0 || specials[k] == 0 {
			t.Errorf("kind %d made %d attacks and %d specials", k, attacks[k], specials[k])
		}
	}
}

// With the crags beside the wood, the bog and the meadow on the same land, and
// every site of all four wanting to come out, each zone keeps to its own most
// and all together to the game's. The wood's site nearest to a keeper is one
// of those out.
func TestTheWoodSharesTheMostAwake(t *testing.T) {
	t.Parallel()
	land, err := worldgen.New(7, 1).WithZones(append(meadowLand().WithCrags(amberHexes...).Zones(),
		zonefile.Placing{ID: amberwood.ZoneID, Hexes: [][2]int{{4, -4}, {5, -4}, {5, -5}}}))
	if err != nil {
		t.Fatal(err)
	}
	s := serverOn(t, land)
	s.day = daytime.Built().Phase(12)
	asked := 0
	for _, z := range s.land.Zones() {
		tune := tuneOf(z.ID)
		tune.WakeReach = 1e6
		asked += tune.MostAwake
		s.encounters = append(s.encounters, tune)
	}
	s.makePockets()
	if len(s.encounters) != 4 || asked <= encounter.MaxAwake {
		t.Fatalf("%d zones ask for %d", len(s.encounters), asked)
	}
	ann := join(t, s, "Ann")
	near := sitesOf(s, amberwood.ZoneID)[0]
	stepTo(s, ann, offEdge(s, near, near.zone.tune.ClearReach+2))
	pass(s, 1)
	wholeOrNot(t, s)
	most := 0
	for _, z := range s.land.Zones() {
		n := 0
		for _, pk := range sitesOf(s, z.ID) {
			n += out(pk)
		}
		if n > tuneOf(z.ID).MostAwake {
			t.Errorf("%s has %d out", z.ID, n)
		}
		most += n
	}
	if out(near) == 0 || most <= encounter.MaxAwake/2 || most > encounter.MaxAwake {
		t.Errorf("%d are out in all, %d of them at the nearest site", most, out(near))
	}
}

// In the Old layout nothing of the wood is there: the zone has no hexagons,
// so such a world has no site and no creature of it.
func TestAWorldWithNoWoodHasNoneOfItsCreatures(t *testing.T) {
	t.Parallel()
	for _, z := range zones.Built().All() {
		if z.ID == amberwood.ZoneID && z.Placed() {
			t.Fatal("the wood has hexagons: that is a change of its own (docs/amberwood.md)")
		}
	}
	s := serverOn(t, worldgen.FreshOld(7, 1))
	s.makePockets()
	if s.land.Amberwood() != nil || len(s.encounterSites(amberwood.ZoneID)) != 0 || len(sitesOf(s, amberwood.ZoneID)) != 0 {
		t.Errorf("sites %v", s.encounterSites(amberwood.ZoneID))
	}
}
