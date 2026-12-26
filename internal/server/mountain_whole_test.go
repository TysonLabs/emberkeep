package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The packs of Dragon's Mountain Keep (#578) on the land the generator makes.

// mountainSeeds are the worlds the packs are tried in.
var mountainSeeds = []uint32{7, 1, 23}

// mountainHex is where cmd/emberkeep/testdata/mountain has the mountain.
var mountainHex = hexgrid.Hex{Q: 0, R: -5}

// wholeMountain is a server whose land has the mountain and the game's bog,
// with the game's own tuning and creatures, by day.
func wholeMountain(t *testing.T, seed uint32) *Server {
	t.Helper()
	s := serverOn(t, worldgen.FreshOld(seed, 1).WithMountain(mountainHex))
	s.day = daytime.Built().Phase(12)
	s.makePockets()
	if s.packs == nil || len(sitesOf(s, mountain.ZoneID)) != 9 || len(s.land.Mountain().Sites) != 9 {
		t.Fatal("not every site of the mountain was placed")
	}
	return s
}

// mountainSite gives the mountain's first site of a role.
func mountainSite(s *Server, role string) *pocket {
	all := sitesOf(s, mountain.ZoneID)
	return all[slices.IndexFunc(all, func(pk *pocket) bool { return pk.Role == role })]
}

// mountainGuest is a keeper nothing can harm, far from a site that is awake.
func mountainGuest(t *testing.T, s *Server, pk *pocket) (*client, *player) {
	t.Helper()
	c := join(t, s, "Ann")
	p := s.at(c.who)
	p.safeUntil = math.Inf(1)
	approach(t, s, c, pk)
	return c, p
}

// mountainToward is on the ground a way past a site's edge, on the side
// towards a place.
func mountainToward(s *Server, pk *pocket, x, z, past float64) [3]float64 {
	k := (pk.Radius + past) / math.Hypot(x-pk.X, z-pk.Z)
	return onGround(s, pk.X+(x-pk.X)*k, pk.Z+(z-pk.Z)*k)
}

// Every site has all the creatures of its role: on the bridge a guard of 2 to
// 4 warriors, 1 or 2 mages and a phantom; 3 or 4 warriors and 1 or 2 mages in
// a pack of the chasm; 4 to 7 hatchlings at a vent; the
// gargoyle under the wall and the knight in the courtyard, each in the middle.
// Each comes out on free, dry ground of its own site, and the sites are far
// enough apart for the zone's reaches.
func TestEverySiteOfTheMountainIsFilled(t *testing.T) {
	t.Parallel()
	for _, seed := range mountainSeeds {
		s := wholeMountain(t, seed)
		ann := join(t, s, "Ann")
		all := sitesOf(s, mountain.ZoneID)
		most := 0
		for _, pk := range all {
			tune := pk.zone.tune
			stepTo(s, ann, offEdge(s, pk, 500))
			pass(s, tune.SleepAfter+0.2)
			approach(t, s, ann, pk)
			has := map[string]int{}
			for i, sl := range pk.slots {
				if sl.thing == nil {
					t.Fatalf("seed %d, %s: creature %d is not out", seed, pk.ID, i)
				}
				has[sl.kindID]++
				x, y, z := int(math.Floor(sl.at[0])), int(sl.at[1]), int(math.Floor(sl.at[2]))
				if pk.away(sl.at) > 0 || !s.standable(x, y, z) || !s.land.Open(sl.at[0], sl.at[2]) || math.Abs(sl.at[1]-pk.y) > 1 {
					t.Errorf("seed %d, %s: a %s comes out at %v", seed, pk.ID, sl.kindID, sl.at)
				}
			}
			n, ok := len(pk.slots), false
			between := func(id string, lo, hi int) bool { return has[id] >= lo && has[id] <= hi }
			middle := flat(pk.slots[0].at, [3]float64{pk.X, 0, pk.Z}) < 1e-9
			switch pk.Role {
			case encounter.Bridge:
				ok = between("skeleton_warrior", 2, 4) && between("skeleton_mage", 1, 2) && has["keep_phantom"] == 1 && len(has) == 3
			case encounter.Pocket:
				ok = between("skeleton_warrior", 3, 4) && between("skeleton_mage", 1, 2) && len(has) == 2
			case encounter.Vent:
				ok = between("cinder_hatchling", 4, 7) && len(has) == 1
			case encounter.Wall:
				ok = n == 1 && has["obsidian_gargoyle"] == 1 && middle
			case encounter.Court:
				ok = n == 1 && has["ashen_dread_knight"] == 1 && middle
			}
			if !ok {
				t.Errorf("seed %d: %s has %v", seed, pk.ID, has)
			}
			for _, k := range pk.kind {
				most += k.Count[1]
			}
			for _, o := range s.packs.pockets {
				if gap := math.Hypot(o.X-pk.X, o.Z-pk.Z) - o.Radius - pk.Radius; o != pk && gap < tune.ClearReach+2 {
					t.Errorf("seed %d: %s and %s are %.1f blocks apart", seed, pk.ID, o.ID, gap)
				}
			}
		}
		if limit := all[0].zone.tune.MostAwake; most > limit || limit > 50 {
			t.Errorf("up to %d creatures, and at most %d may be out", most, limit)
		}
	}
}

// A cleared site comes back in its time though a keeper fights at
// the nearest other site the whole time, just within its edge on the side
// towards the cleared one.
func TestEverySiteOfTheMountainComesBack(t *testing.T) {
	t.Parallel()
	for _, seed := range mountainSeeds {
		s := wholeMountain(t, seed)
		for _, pk := range sitesOf(s, mountain.ZoneID) {
			var next *pocket
			gap := math.Inf(1)
			for _, o := range s.packs.pockets {
				if d := math.Hypot(o.X-pk.X, o.Z-pk.Z) - o.Radius - pk.Radius; o != pk && d < gap {
					next, gap = o, d
				}
			}
			ann, p := mountainGuest(t, s, pk)
			fills := pk.fills
			clearOut(s, pk)
			pass(s, 0.05)
			if back := pk.zone.tune.RespawnOf(pk.Role); !pk.cleared || pk.respawn < back[0] || pk.respawn > back[1] {
				t.Fatalf("seed %d: %s: cleared %v, back after %v s", seed, pk.ID, pk.cleared, pk.respawn)
			}
			stepTo(s, ann, offEdge(s, pk, 500))
			pass(s, 11)
			next.cleared, next.dawn, next.slots = false, false, nil // as it was before the round
			approach(t, s, ann, next)
			stepTo(s, ann, mountainToward(s, next, pk.X, pk.Z, -0.5))
			pass(s, 0.1)
			for n := 0.0; pk.cleared && n < pk.respawn+1; n++ {
				s.alarm(p, first(next)) // she goes on hitting one
				if next.arena != nil {
					next.arena.last = s.now // which a boss's fight goes on by (#670)
				}
				pass(s, 1)
				if !next.awake || !next.fought {
					t.Fatalf("seed %d: the fight at %s ended", seed, next.ID)
				}
			}
			if pk.cleared || pk.fills != fills+1 {
				t.Errorf("seed %d: %s did not come back with a keeper at %s, %.1f blocks from it", seed, pk.ID, next.ID, gap)
			}
			stepTo(s, ann, offEdge(s, pk, 500))
			pass(s, 11)
			approach(t, s, ann, pk)
			if out(pk) != len(pk.slots) {
				t.Errorf("seed %d: %s: %d of %d are out again", seed, pk.ID, out(pk), len(pk.slots))
			}
			p.safeUntil = 0
			s.Leave(ann.who)
			pass(s, 11)
		}
	}
}

// A sunrise fills a guard that was fought in, once every keeper is past the
// clear reach, and never one a keeper fights.
func TestSunriseFillsTheBridge(t *testing.T) {
	t.Parallel()
	s := wholeMountain(t, 7)
	pk := mountainSite(s, encounter.Bridge)
	ann, _ := mountainGuest(t, s, pk)
	stepTo(s, ann, onGround(s, pk.X, pk.Z+pk.Radius))
	pass(s, 0.1)
	s.defeat(first(pk), s.now)
	s.dawns++
	pass(s, 1)
	if pk.fills != 0 {
		t.Fatal("sunrise changed the guard Ann fights")
	}
	stepTo(s, ann, offEdge(s, pk, pk.zone.tune.ClearReach+1))
	pass(s, 0.1)
	if pk.fills != 1 || out(pk) != len(pk.slots) {
		t.Errorf("after sunrise: filled %d times, %d of %d out", pk.fills, out(pk), len(pk.slots))
	}
}

// The gargoyle waits still, though a keeper stands within its leash, until one
// comes within its notice, or hurts it. Then it opens with its rake and keeps
// after them as the others do. Once it is whole again it waits again.
func TestTheGargoyleWaitsForAKeeperToComeNear(t *testing.T) {
	t.Parallel()
	s := wholeMountain(t, 7)
	pk := mountainSite(s, encounter.Wall)
	notice := pk.kind[0].Notice
	if notice <= manners[proto.ObsidianGargoyle].attack.Range || notice >= pk.Radius {
		t.Fatalf("its notice is %v", notice)
	}
	ann, p := mountainGuest(t, s, pk)
	foe := first(pk)
	near, off := onGround(s, foe.pos[0]+notice-0.5, foe.pos[2]), onGround(s, foe.pos[0]+notice+0.5, foe.pos[2])
	waits := func(when string) {
		t.Helper()
		at, yaw := foe.pos, foe.yaw
		stepTo(s, ann, off)
		s.Events(ann.who)
		pass(s, 6)
		if foe.brain.target != nil || foe.pos != at || foe.yaw != yaw || len(events[proto.WindUp](s, ann.who)) > 0 {
			t.Fatalf("%s: with a keeper %v from it, it did not wait: %v, target %v", when, flat(off, foe.pos), foe.pos, foe.brain.target != nil)
		}
	}
	waits("at first")
	stepTo(s, ann, near)
	s.Events(ann.who)
	pass(s, lookEach+0.05)
	if foe.brain.target != p {
		t.Fatal("it did not wake")
	}
	pass(s, pk.zone.tune.Aggro.Alert)
	stepTo(s, ann, off) // too late
	pass(s, 6)
	hits := events[proto.WindUp](s, ann.who)
	if foe.brain.target != p || len(hits) == 0 || hits[0].Attack != creature.ObsidianRake.ID {
		t.Fatalf("awake, it made %v", hits)
	}
	rest := func() {
		stepTo(s, ann, offEdge(s, pk, pk.leash()+2))
		pass(s, 4) // an attack under way ends first
		if foe.brain.target != nil {
			t.Fatal("it goes after a keeper past its leash")
		}
		pass(s, pk.zone.tune.HealAfter+20)
		if flat(foe.pos, pk.slots[0].at) > strollNear || foe.health != foe.most {
			t.Fatalf("it is at %v with %d of %d", foe.pos, foe.health, foe.most)
		}
	}
	rest()
	waits("whole again")
	foe.health--
	s.alarm(p, foe)
	pass(s, 0.1)
	if foe.brain.target != p {
		t.Error("hurt from afar, it did not wake")
	}
	rest()
	waits("healed")
}

// Every kind of the mountain fights with its attack and its special on its
// own site, on the deck and the terrace as in the yard, with a keeper who goes
// round to the end of the leash. None is ever in a block, in the air or past
// its leash, none opens with its special, and each slam of the gargoyle comes
// down on its circle or stops at the wall.
func TestTheMountainsPacksFightWhereTheyLive(t *testing.T) {
	t.Parallel()
	attacks, specials, leaps := map[int]int{}, map[int]int{}, 0 // by kind
	for _, seed := range mountainSeeds {
		s := wholeMountain(t, seed)
		for _, pk := range sitesOf(s, mountain.ZoneID) {
			ann, p := mountainGuest(t, s, pk)
			kind := map[uint32]int{}
			for _, sl := range pk.slots {
				kind[uint32(sl.thing.id)] = sl.kind
			}
			s.Events(ann.who)
			last := map[uint32]proto.WindUp{}
			burst := map[uint32]float64{}
			step, stays := 0, 60 // every 3 s she stands somewhere else
			if pk.Role == encounter.Wall {
				stays = 160 // the gargoyle's slam ends its second move (#635): it has the time to come to it
			}
			for n := range 90 * 20 {
				if n%stays == 0 {
					a, d := float64(step)*2.4, []float64{0, pk.Radius, pk.Radius - 3, pk.Radius + pk.leash() - 1}[step%4]
					for ; ; d -= 0.5 {
						at := onGround(s, pk.X+math.Cos(a)*d, pk.Z+math.Sin(a)*d)
						if d <= 0 || math.Abs(at[1]-pk.y) <= 6 && s.standable(int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))) {
							stepTo(s, ann, at)
							break
						}
					}
					step++
				}
				pass(s, 0.05)
				for _, sl := range pk.slots {
					c := sl.thing
					x, y, z := int(math.Floor(c.pos[0])), int(math.Round(c.pos[1])), int(math.Floor(c.pos[2]))
					if !s.standable(x, y, z) || math.Abs(c.pos[1]-float64(y)) > 1e-6 || pk.away(c.pos) > pk.leash()+leashSlip+1e-6 {
						t.Fatalf("seed %d, %s: a %s is at %v", seed, pk.ID, sl.kindID, c.pos)
					}
					if pk.Role == encounter.Bridge && c.pos[1] < pk.y-8 {
						t.Fatalf("seed %d: a %s left the bridge, to %v", seed, sl.kindID, c.pos)
					}
				}
				for _, w := range events[proto.WindUp](s, ann.who) {
					id := uint32(w.ID)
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
					if at, ok := burst[id]; ok && w.Start-at < m.special.Cooldown {
						t.Errorf("%s: kind %d makes its special again after %v s", pk.ID, k, w.Start-at)
					}
					burst[id] = w.Start
					if k == proto.ObsidianGargoyle {
						foe, to := first(pk), p.pos
						if !s.canLeap(foe, to) {
							t.Errorf("seed %d: it leaps from %v to %v with a wall between", seed, foe.pos, to)
						}
						leaps++
					}
				}
			}
			s.Leave(ann.who)
			pass(s, 11)
		}
	}
	for _, k := range mountainKinds {
		if attacks[k] == 0 || specials[k] == 0 {
			t.Errorf("kind %d made %d attacks and %d specials", k, attacks[k], specials[k])
		}
	}
	t.Logf("attacks %v, specials %v, %d leaps", attacks, specials, leaps)
}

// Once the bridge's guard has met a keeper, its warriors stand nearer to them
// than its mages do.
func TestTheWarriorsStandInFrontOfTheMages(t *testing.T) {
	t.Parallel()
	for _, seed := range mountainSeeds {
		s := wholeMountain(t, seed)
		pk := mountainSite(s, encounter.Bridge)
		ann, p := mountainGuest(t, s, pk)
		stepTo(s, ann, onGround(s, pk.X, pk.Z+pk.Radius)) // from the way in
		for _, t := range pk.things() {
			s.alarm(p, t)
		}
		pass(s, 8)
		sum, n := map[int]float64{}, map[int]float64{}
		for range 200 {
			pass(s, 0.05)
			for _, sl := range pk.slots {
				sum[sl.kind] += flat(sl.thing.pos, p.pos)
				n[sl.kind]++
			}
		}
		w, m := sum[proto.SkeletonWarrior]/n[proto.SkeletonWarrior], sum[proto.SkeletonMage]/n[proto.SkeletonMage]
		if w > m-1 {
			t.Errorf("seed %d: the warriors are %.1f and the mages %.1f from her", seed, w, m)
		}
	}
}

// No world with the Old layout has the mountain: not one made with it now, nor
// one saved before. None of its creatures comes out where it is to be.
func TestAWorldWithNoMountainHasNoneOfItsCreatures(t *testing.T) {
	t.Parallel()
	for _, z := range zones.Built().All() {
		if z.ID == mountain.ZoneID && z.Placed() {
			t.Fatal("the mountain has hexagons: that is a change of its own (docs/mountain.md)")
		}
	}
	for what, s := range map[string]*Server{"new": oldServer(t, 1), "old": oldWorld(t, 21, 0)} {
		ann := join(t, s, "Ann")
		for _, z := range ann.welcome.Zones {
			if z.ID == mountain.ZoneID {
				t.Errorf("%s: the Welcome has the mountain on %v", what, z.Hexes)
			}
		}
		x, z := s.land.Grid().Centre(mountainHex)
		stepTo(s, ann, onGround(s, x, z))
		pass(s, 0.2)
		for _, c := range s.things {
			if slices.Contains(mountainKinds, c.kind) {
				t.Errorf("%s: a creature of kind %d is out", what, c.kind)
			}
		}
		if s.land.Mountain() != nil || len(s.encounterSites(mountain.ZoneID)) != 0 || s.packs != nil && len(sitesOf(s, mountain.ZoneID)) != 0 {
			t.Errorf("%s: the mountain's sites are %v", what, s.encounterSites(mountain.ZoneID))
		}
	}
}

// A world that has the mountain says so to a game that joins, and has the same
// one after it is saved and loaded, though the zones file has none.
func TestAWorldKeepsItsMountain(t *testing.T) {
	t.Parallel()
	s := serverOn(t, worldgen.FreshOld(7, 1).WithMountain(mountainHex))
	want := s.land.Zones()
	if len(want) != 2 || want[1].ID != mountain.ZoneID {
		t.Fatalf("the land's zones are %v", want)
	}
	got, err := worldgen.New(7, 1).WithZones(join(t, s, "Ann").welcome.Zones)
	if err != nil || got != s.land {
		t.Errorf("a game that joins makes %+v, %v", got, err)
	}
	if again := savedAndGrown(t, s, 0); again.land != s.land || !again.world.Same(s.world) {
		t.Error("saved and loaded, the world is not the same")
	}
}

// Smoke hides a nearby keeper. A visible friend outside notice cannot
// start the ambush through them.
func TestGargoyleNoticeRequiresAVisibleKeeper(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	s.land = s.land.WithMountain(mountainHex)
	s.world = madeLand(s.land)
	s.makePockets()
	pk := mountainSite(s, encounter.Wall)
	ann, p := mountainGuest(t, s, pk)
	bob := join(t, s, "Bob")
	foe := first(pk)
	p.parts.hiddenUntil = s.now + 4
	stepTo(s, ann, onGround(s, pk.X+5, pk.Z))
	stepTo(s, bob, onGround(s, pk.X-9, pk.Z))
	pass(s, 2)
	if foe.brain.target != nil || foe.pos != pk.slots[0].at {
		t.Fatal("a hidden keeper woke the gargoyle for a distant friend")
	}
	pass(s, 2.1+lookEach)
	if foe.brain.target != p {
		t.Fatal("the gargoyle did not notice Ann when the smoke cleared")
	}
}
