package server

import (
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// homeZonesServer is a full server in the Home layout with its packs out by
// day, whatever the number of a zone's sites.
func homeZonesServer(t *testing.T, seed uint32, capacity int) *Server {
	t.Helper()
	s, err := New(Config{Seed: seed, Capacity: capacity, Armed: true})
	if err != nil {
		t.Fatal(err)
	}
	s.land = worldgen.FreshHome(seed, capacity)
	s.world = s.land.Generate()
	s.makePockets()
	return s
}

// homeZones gives the sites by their zone.
func homeZones(s *Server) map[string][]*pocket {
	by := map[string][]*pocket{}
	for _, pk := range s.packs.pockets {
		by[pk.zone.tune.Zone] = append(by[pk.zone.tune.Zone], pk)
	}
	return by
}

// All five zones have their packs in the Home layout, and no creature of one
// is put, or walks to, a plot or the Home Hex, with a keeper on the side of
// it that is nearest to a home.
func TestNoPackOfAHomeWorldIsAtHome(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{7} {
		s := homeZonesServer(t, seed, worldgen.MaxPlayers)
		if n := len(homeZones(s)); n != 5 {
			t.Fatalf("seed %d: %d zones have sites", seed, n)
		}
		ann := join(t, s, "Ann")
		s.at(ann.who).safeUntil = math.Inf(1)
		for _, pk := range s.packs.pockets {
			seen := 0
			to, _ := nearestHome(s, pk)
			comeTo(t, s, ann, pk)
			stepTo(s, ann, pocketSpot(s, to, pk))
			for range 30 {
				pass(s, 0.1)
				for _, sl := range pk.slots {
					if sl.thing == nil {
						continue
					}
					seen++
					if x, z := int(math.Floor(sl.thing.pos[0])), int(math.Floor(sl.thing.pos[2])); !s.wild(x, z) {
						t.Fatalf("seed %d: a creature of %s is at home, at %d, %d", seed, pk.ID, x, z)
					}
				}
			}
			if seen == 0 {
				t.Errorf("seed %d: no creature of %s came out", seed, pk.ID)
			}
		}
	}
}

// comeTo has a keeper walk up to a site and wake it, with every other asleep.
func comeTo(t *testing.T, s *Server, c *client, pk *pocket) {
	t.Helper()
	stepTo(s, c, homeStand(s))
	pass(s, pk.zone.tune.SleepAfter+0.2)
	s.Events(c.who) // read, as a game does, or the server lets them go
	approach(t, s, c, pk)
}

// homeStand is a place in the Home Hex.
func homeStand(s *Server) [3]float64 {
	x, z := s.land.Grid().Centre(hexgrid.Hex{})
	x, z = math.Floor(x)+20.5, math.Floor(z)+20.5
	return [3]float64{x, float64(s.land.Ground(int(x), int(z))), z}
}

// nearestHome gives the middle of the column of a plot or the Home Hex that is
// nearest to a site, and how far that is from its edge.
func nearestHome(s *Server, pk *pocket) (at [3]float64, away float64) {
	away = math.Inf(1)
	for x := int(pk.X) - 120; x <= int(pk.X)+120; x++ {
		for z := int(pk.Z) - 120; z <= int(pk.Z)+120; z++ {
			if s.wild(x, z) {
				continue
			}
			p := [3]float64{float64(x) + 0.5, float64(s.land.Ground(x, z)), float64(z) + 0.5}
			if d := pk.away(p); d < away {
				at, away = p, d
			}
		}
	}
	return at, away
}

// pocketSpot is a place just inside a site's edge on the way to another.
func pocketSpot(s *Server, to [3]float64, pk *pocket) [3]float64 {
	d := max(math.Hypot(to[0]-pk.X, to[2]-pk.Z), 1)
	r := min(pk.Radius-1, d)
	x, z := pk.X+(to[0]-pk.X)/d*r, pk.Z+(to[2]-pk.Z)/d*r
	return [3]float64{x, float64(s.land.Ground(int(math.Floor(x)), int(math.Floor(z)))), z}
}

// A home is safe: a pack has nothing to do with a keeper on a plot or the
// Home Hex, however near its site is, and has with one a step outside.
func TestAPackLeavesAKeeperAtHomeAlone(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, worldgen.MaxPlayers)
	ann := join(t, s, "Ann")
	s.at(ann.who).safeUntil = math.Inf(1)
	near := 0
	for _, pk := range s.packs.pockets {
		at, away := nearestHome(s, pk)
		if away > pk.zone.tune.Leash || math.Abs(at[1]-pk.y) > pocketTall {
			continue
		}
		near++
		comeTo(t, s, ann, pk)
		stepTo(s, ann, pocketSpot(s, at, pk))
		i := slices.IndexFunc(pk.slots, func(sl *wardSlot) bool { return sl.thing != nil })
		if i < 0 {
			t.Fatalf("%s did not wake", pk.ID)
		}
		c, p := pk.slots[i].thing, s.at(ann.who)
		if !c.minds(p) {
			t.Errorf("%s has nothing to do with a keeper in it", pk.ID)
		}
		stepTo(s, ann, at)
		if c.minds(p) || s.mayHurt(p, c, s.now+100) {
			t.Errorf("%s fights a keeper who is at home, %.0f blocks from it", pk.ID, away)
		}
	}
	t.Logf("%d of %d sites are within their leash of a home", near, len(s.packs.pockets))
	if near == 0 {
		t.Error("no site is near a home: the test shows nothing")
	}
}

// TestMeasureHomeZones measures the five zones of the Home layout at once
// (#549, #595): four keepers in one zone, then in four, then eighteen over
// all five, each with every site they are at full. It runs only with
// EMBERKEEP_POCKET_MEASURE=1 (docs/architecture.md, "Encounter pockets").
func TestMeasureHomeZones(t *testing.T) {
	t.Parallel() // as every test here; run it by itself to measure
	if os.Getenv("EMBERKEEP_POCKET_MEASURE") == "" {
		t.Skip("set EMBERKEEP_POCKET_MEASURE=1 to measure")
	}
	for _, n := range []struct {
		keepers, zones int
	}{{4, 1}, {4, 4}, {18, 5}} {
		for _, full := range []bool{false, true} {
			s := homeZonesServer(t, 7, n.keepers)
			by := homeZones(s)
			ids := []string{bogID, meadowID, "goblin_crags", "whispering_amberwood", "dragons_mountain_keep"}[:n.zones]
			var at []*pocket
			for i := 0; len(at) < n.keepers; i++ {
				of := by[ids[i%n.zones]]
				at = append(at, of[i/n.zones%len(of)])
			}
			// Those with a keeper come first; the others stay, and wake by
			// themselves when one is near.
			rest := slices.DeleteFunc(slices.Clone(s.packs.pockets), func(pk *pocket) bool { return slices.Contains(at, pk) })
			t.Log(fmt.Sprintf("%d keepers over %d zones:", n.keepers, n.zones), measurePocketsAt(t, s, at, rest, full))
		}
	}
}

// A keeper can step home while a creature winds up, still in its attack.
func TestPocketAttackStopsAtHome(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, worldgen.MaxPlayers)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1)
	for _, pk := range s.packs.pockets {
		if pk.ID != "crags_roam_1" {
			continue
		}
		comeTo(t, s, ann, pk)
		at, _ := nearestHome(s, pk)
		outside := at
		outside[2]--
		outside[1] = float64(s.land.Ground(int(outside[0]), int(outside[2])))
		if !pk.fights(outside) || !pk.home(at) {
			t.Fatal("expected a step across the plot boundary")
		}
		stepTo(s, ann, outside)
		s.alarm(p, first(pk)) // it noticed her
		for range 160 {
			pass(s, 0.1)
			for _, sl := range pk.slots {
				c := sl.thing
				if c == nil || !c.brain.winding() || !c.brain.inside(at, 0) || c.brain.hitAt()-s.now < 0.3 {
					continue
				}
				stepTo(s, ann, at)
				p.safeUntil = 0
				before := p.health
				pass(s, c.brain.hitAt()-s.now+0.01)
				if p.health != before {
					t.Fatalf("hit at home: health %d to %d", before, p.health)
				}
				return
			}
		}
	}
	t.Fatal("no attack reached home")
}

// A friend who is safe at home beside a site makes its pack no harder for the
// keeper who fights there; the same friend a step into the wild does.
func TestAFriendAtHomeMakesNoPackHarder(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, worldgen.MaxPlayers)
	ann, ben := join(t, s, "Ann"), join(t, s, "Ben")
	s.at(ann.who).safeUntil, s.at(ben.who).safeUntil = math.Inf(1), math.Inf(1)
	most := func(pk *pocket) int {
		i := slices.IndexFunc(pk.slots, func(sl *wardSlot) bool { return sl.thing != nil })
		if i < 0 {
			t.Fatalf("%s did not wake", pk.ID)
		}
		return pk.slots[i].thing.most
	}
	near := 0
	for _, pk := range s.packs.pockets {
		tune := pk.zone.tune
		at, _ := nearestHome(s, pk)
		if !pk.holds(at, tune.Leash+tune.JoinReach) {
			continue
		}
		near++
		stepTo(s, ben, homeStand(s))
		comeTo(t, s, ann, pk)
		stepTo(s, ben, at)
		own := most(pk)
		stepTo(s, ann, pocketSpot(s, at, pk))
		s.alarm(s.at(ann.who), first(pk))
		pass(s, 0.1)
		if !pk.fought {
			t.Fatalf("%s: no fight has begun", pk.ID)
		}
		if got := most(pk); got != own {
			t.Errorf("%s: a friend at home makes a creature's health %d, not %d", pk.ID, got, own)
		}
	}
	t.Logf("%d of %d sites are within the join reach of a home", near, len(s.packs.pockets))
	if near == 0 {
		t.Error("no site is near a home: the test shows nothing")
	}
	// With the friend in the wild too, the pack is stronger.
	pk := s.packs.pockets[0]
	stepTo(s, ben, homeStand(s))
	comeTo(t, s, ann, pk)
	own := most(pk)
	stepTo(s, ben, pocketSpot(s, homeStand(s), pk))
	stepTo(s, ann, pocketSpot(s, homeStand(s), pk))
	pass(s, 0.1)
	if got := most(pk); got <= own {
		t.Errorf("%s: a friend in the wild leaves a creature's health at %d", pk.ID, got)
	}
}
