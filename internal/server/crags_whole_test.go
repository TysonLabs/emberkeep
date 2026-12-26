package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// The packs of the Goblin Crags (#575) on the land the generator makes.

// cragsLand is the game's land for one player with the crags beside its bog,
// where cmd/emberkeep/testdata/crags has them.
func cragsLand() worldgen.Land {
	return worldgen.FreshOld(7, 1).WithCrags(hexgrid.Hex{Q: 4, R: -2}, hexgrid.Hex{Q: 4, R: -3}, hexgrid.Hex{Q: 5, R: -3})
}

// wholeCrags is a server whose land has the crags and the bog, with the
// game's own tuning and creatures, by day.
func wholeCrags(t *testing.T) *Server {
	t.Helper()
	s := serverOn(t, cragsLand())
	s.day = daytime.Built().Phase(12)
	s.makePockets()
	if s.packs == nil || len(sitesOf(s, crags.ZoneID)) != len(s.land.Crags().Sites) || len(sitesOf(s, bog.ZoneID)) != len(s.land.Bog().Sites) {
		t.Fatal("not every site was placed")
	}
	return s
}

// Every site of the generated crags has all the creatures of its role: 5 to
// 10 goblins, mostly Scavengers, with one Shaman; a Crag Troll; or the boss.
// Each comes out on free, dry ground of its own site.
func TestEverySiteOfTheCragsIsFilled(t *testing.T) {
	t.Parallel()
	s := wholeCrags(t)
	ann := join(t, s, "Ann")
	n := map[string]int{}
	for _, pk := range sitesOf(s, crags.ZoneID) {
		n[pk.Role]++
		tune := pk.zone.tune
		stepTo(s, ann, offEdge(s, pk, 500))
		pass(s, tune.SleepAfter+0.2)
		stepTo(s, ann, offEdge(s, pk, tune.WakeReach-2))
		pass(s, 0.05)
		has := map[string]int{}
		for i, sl := range pk.slots {
			if sl.thing == nil {
				t.Fatalf("%s: creature %d is not out", pk.ID, i)
			}
			has[sl.kindID]++
			x, y, z := int(math.Floor(sl.at[0])), int(sl.at[1]), int(math.Floor(sl.at[2]))
			if pk.away(sl.at) > 0 || !s.standable(x, y, z) || s.world.At(x, y, z).Liquid() || !s.land.Open(sl.at[0], sl.at[2]) {
				t.Errorf("%s: a %s comes out at %v", pk.ID, sl.kindID, sl.at)
			}
			for _, o := range pk.slots[:i] {
				if d := flat(o.at, sl.at); d < foes[o.kind].girth+foes[sl.kind].girth {
					t.Errorf("%s: a %s and a %s come out %v apart", pk.ID, o.kindID, sl.kindID, d)
				}
			}
		}
		ok := false
		switch all := len(pk.slots); pk.Role {
		case encounter.Pocket:
			scrap, bombs := has["goblin_scavenger"], has["goblin_sapper"]
			ok = all >= 5 && all <= 10 && 2*scrap >= all && bombs >= 1 && scrap > bombs && has["goblin_shaman"] == 1 && len(has) == 3
		case encounter.Roam:
			ok = all == 1 && has["crag_troll"] == 1
		case encounter.Arena:
			ok = all == 1 && has["crystal_troll_boss"] == 1
			if hex := s.land.Grid().At(pk.X, pk.Z); hex != s.land.Crags().Hexes[crags.Quarry] {
				t.Errorf("the boss is in the hexagon %v, not the quarry", hex)
			}
		}
		if !ok {
			t.Errorf("%s has %v", pk.ID, has)
		}
	}
	if n[encounter.Pocket] != 10 || n[encounter.Roam] != 3 || n[encounter.Arena] != 1 {
		t.Errorf("the crags have %v", n)
	}
}

// The boss has room for his whole body, 4.3 blocks wide and 4.1 tall,
// wherever in his arena his middle can be with that body inside it.
func TestTheBossFitsHisArena(t *testing.T) {
	t.Parallel()
	const half, tall = 4.3 / 2, 5
	s := wholeCrags(t)
	all := sitesOf(s, crags.ZoneID)
	pk := all[slices.IndexFunc(all, func(pk *pocket) bool { return pk.Role == encounter.Arena })]
	approach(t, s, join(t, s, "Ann"), pk)
	boss := first(pk)
	if boss.kind != proto.CrystalTrollBoss || flat(boss.pos, [3]float64{pk.X, 0, pk.Z}) > 1e-9 {
		t.Errorf("a creature of kind %d is at %v, want the boss in the middle", boss.kind, boss.pos)
	}
	floor := int(boss.pos[1])
	for x := int(pk.X - pk.Radius); x <= int(pk.X+pk.Radius); x++ {
		for z := int(pk.Z - pk.Radius); z <= int(pk.Z+pk.Radius); z++ {
			if math.Hypot(float64(x)+0.5-pk.X, float64(z)+0.5-pk.Z) > pk.Radius {
				continue
			}
			clear := s.world.At(x, floor-1, z).Solid()
			for y := floor; y < floor+tall; y++ {
				clear = clear && s.world.At(x, y, z) == world.Air
			}
			if !clear {
				t.Fatalf("the arena is not flat and clear at %d,%d", x, z)
			}
		}
	}
	if room := pk.Radius - half; room < 3*half {
		t.Errorf("the boss's middle can go only %v blocks from the arena's", room)
	}
}

// besidePack gives a goblin pack of the crags and the site nearest to it, of
// any zone.
func besidePack(s *Server) (pk, next *pocket, gap float64) {
	gap = math.Inf(1)
	for _, a := range sitesOf(s, crags.ZoneID) {
		for _, b := range s.packs.pockets {
			if d := a.away([3]float64{b.X, 0, b.Z}) - b.Radius; a != b && a.Role == encounter.Pocket && d < gap {
				pk, next, gap = a, b, d
			}
		}
	}
	return pk, next, gap
}

// A cleared pack comes back in its time though a keeper fights at
// the nearest other site, on the side towards it, the whole time.
func TestACragsPackComesBackWithAKeeperInAFightBesideIt(t *testing.T) {
	t.Parallel()
	s := wholeCrags(t)
	pk, next, gap := besidePack(s)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1)
	approach(t, s, ann, pk)
	clearOut(s, pk)
	stepTo(s, ann, offEdge(s, next, next.zone.tune.WakeReach+300))
	pass(s, 0.1)
	if !pk.cleared || pk.respawn < pk.zone.tune.Respawn[0] || pk.respawn > pk.zone.tune.Respawn[1] {
		t.Fatalf("cleared %v, back after %v s", pk.cleared, pk.respawn)
	}
	approach(t, s, ann, next)
	k := next.Radius / math.Hypot(pk.X-next.X, pk.Z-next.Z)
	stepTo(s, ann, onGround(s, next.X+(pk.X-next.X)*k, next.Z+(pk.Z-next.Z)*k))
	pass(s, 0.1)
	for n := 0.0; pk.cleared && n < pk.respawn+1; n++ {
		s.alarm(p, first(next)) // she goes on hitting one
		pass(s, 1)
		if !next.awake || !next.fought {
			t.Fatalf("the fight at %s ended", next.ID)
		}
	}
	if pk.cleared || pk.fills != 1 {
		t.Errorf("%s did not come back with a keeper at %s, %.1f blocks from it", pk.ID, next.ID, gap)
	}
	approach(t, s, ann, pk)
	if out(pk) != len(pk.slots) || out(pk) < 5 {
		t.Errorf("%d goblins of %d are out again", out(pk), len(pk.slots))
	}
}

// A sunrise fills a pack somebody fought, once the keepers are away.
func TestSunriseFillsACragsPack(t *testing.T) {
	t.Parallel()
	s := wholeCrags(t)
	pk, _, _ := besidePack(s)
	ann := join(t, s, "Ann")
	s.at(ann.who).safeUntil = math.Inf(1)
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	pass(s, 0.1)
	s.defeat(first(pk), s.now)
	s.dawns++
	pass(s, 1)
	if pk.fills != 0 {
		t.Fatal("sunrise changed the pack Ann fights")
	}
	stepTo(s, ann, offEdge(s, pk, pk.zone.tune.ClearReach+1))
	pass(s, 0.1)
	if pk.fills != 1 || out(pk) != len(pk.slots) {
		t.Errorf("after sunrise: filled %d times, %d of %d out", pk.fills, out(pk), len(pk.slots))
	}
}

// Every creature of a pack, a troll and the boss keep the rule for specials
// where they live: never first, never two in a row, never before the
// special's own cooldown, and only with the target in its reach. A troll's
// special is the end of its combo (#635), and may start stepSlack out of it.
func TestTheCragsPacksKeepTheRuleForSpecials(t *testing.T) {
	t.Parallel()
	s := wholeCrags(t)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1)
	specials := map[int]int{} // by kind
	seen := map[string]bool{}
	for _, pk := range sitesOf(s, crags.ZoneID) {
		if seen[pk.Role] {
			continue
		}
		seen[pk.Role] = true
		stepTo(s, ann, offEdge(s, pk, 500))
		pass(s, 0.1)
		approach(t, s, ann, pk)
		s.Events(ann.who)
		kind := map[uint32]int{}
		for _, sl := range pk.slots {
			kind[uint32(sl.thing.id)] = sl.kind
		}
		last := map[uint32]proto.WindUp{}
		ended := map[uint32]float64{} // when the last special started
		for n := range 40 * 20 {
			if n%80 == 0 { // now and then she is all at once out of reach
				stepTo(s, ann, onGround(s, pk.X+3-9*float64(n/80%2), pk.Z))
			}
			pass(s, 0.05)
			for _, w := range events[proto.WindUp](s, ann.who) {
				id := uint32(w.ID)
				k, ok := kind[id]
				if !ok {
					continue
				}
				m := manners[k]
				before, any := last[id]
				last[id] = w
				if w.Attack != m.special.ID {
					continue
				}
				specials[k]++
				if !any || before.Attack == m.special.ID {
					t.Errorf("%s: kind %d makes its special first or twice in a row", pk.ID, k)
				}
				if at, ok := ended[id]; ok && w.Start-at < m.special.Cooldown {
					t.Errorf("%s: kind %d makes its special again after %v s", pk.ID, k, w.Start-at)
				}
				ended[id] = w.Start
				reach := m.special.Range + 0.01
				if movesOf[k] != nil {
					reach += stepSlack
				}
				for _, sl := range pk.slots {
					if c := sl.thing; c != nil && uint32(c.id) == id && flat(c.brain.from, p.pos) > reach {
						t.Errorf("%s: kind %d makes its special from %v away", pk.ID, k, flat(c.brain.from, p.pos))
					}
				}
			}
		}
	}
	for _, k := range cragKinds {
		if specials[k] == 0 {
			t.Errorf("kind %d never made its special", k)
		}
	}
}

// On the hexagons the zone is to have, whose land no world can have yet, the
// sites are far enough apart for the game's own reaches: a keeper anywhere in
// one never holds up another, and no creature of one can come to another.
func TestTheCragsSitesOnTheirOwnHexagonsAreFarEnoughApart(t *testing.T) {
	t.Parallel()
	own := []hexgrid.Hex{{Q: -2, R: 1}, {Q: -2, R: 0}, {Q: -3, R: 1}}
	doors := map[string][]hexgrid.Hex{
		"the meadow and outside": {{Q: -1, R: 1}, {Q: -1, R: 0}, {Q: -2, R: 2}},
		"the meadow":             {{Q: -1, R: 1}},
	}
	tune := tuneOf(crags.ZoneID)
	least, under, pairs := math.Inf(1), 0, 0
	for name, open := range doors {
		for seed := uint32(1); seed <= 60; seed++ {
			l := worldgen.New(seed, 1)
			p := crags.New(seed, l.Grid(), own, func(h hexgrid.Hex) bool { return slices.Contains(open, h) },
				func(x, z float64) float64 { return 190 }, 189)
			if len(p.Sites) != 14 {
				t.Fatalf("%s, seed %d: %d sites", name, seed, len(p.Sites))
			}
			for i, a := range p.Sites {
				for _, b := range p.Sites[i+1:] {
					gap := math.Hypot(a.X-b.X, a.Z-b.Z) - a.Radius - b.Radius
					least, pairs = min(least, gap), pairs+1
					if gap <= tune.WakeReach {
						under++
					}
					if gap <= tune.ClearReach || gap <= 2*tune.Leash {
						t.Errorf("%s, seed %d: %s and %s are %.1f blocks apart", name, seed, a.ID, b.ID, gap)
					}
				}
			}
		}
	}
	t.Logf("the nearest two are %.1f blocks apart, edge to edge; clear_reach %g; %d of %d pairs are inside wake_reach %g",
		least, tune.ClearReach, under, pairs, tune.WakeReach)
}

// In the game as it is no world has the crags: not one made now, nor one saved
// before the bog was there, nor what a game that joins is told. No goblin
// comes out, wherever a keeper stands.
func TestAWorldWithNoCragsHasNoGoblins(t *testing.T) {
	t.Parallel()
	for _, z := range zones.Built().All() {
		if z.ID == crags.ZoneID && z.Placed() {
			t.Fatal("the crags have hexagons: that is a change of its own (docs/crags.md)")
		}
	}
	for what, s := range map[string]*Server{"new": oldServer(t, 1), "old": oldWorld(t, 21, 0)} {
		ann := join(t, s, "Ann")
		for _, z := range ann.welcome.Zones {
			if z.ID == crags.ZoneID {
				t.Errorf("%s: the Welcome has the crags on %v", what, z.Hexes)
			}
		}
		for _, h := range []hexgrid.Hex{{Q: -2, R: 1}, {Q: -2, R: 0}, {Q: -3, R: 1}, {Q: 4, R: -2}, {Q: 4, R: -3}, {Q: 5, R: -3}} {
			x, z := s.land.Grid().Centre(h)
			stepTo(s, ann, onGround(s, x, z))
			pass(s, 0.2)
			for _, c := range s.things {
				if slices.Contains(cragKinds, c.kind) {
					t.Errorf("%s: a creature of kind %d is out with a keeper on %v", what, c.kind, h)
				}
			}
		}
		if s.land.Crags() != nil || len(s.encounterSites(crags.ZoneID)) != 0 || s.packs != nil && len(sitesOf(s, crags.ZoneID)) != 0 {
			t.Errorf("%s: the crags' sites are %v", what, s.encounterSites(crags.ZoneID))
		}
	}
}

// A world that has the crags says so to a game that joins, and has the same
// ones after it is saved and loaded, though the zones file has none.
func TestAWorldKeepsItsCrags(t *testing.T) {
	t.Parallel()
	// A world is kept only with its zones off every later player's place, which
	// the preview's [4, -3] is.
	s := serverOn(t, worldgen.FreshOld(7, 1).WithCrags(hexgrid.Hex{Q: 5, R: -3}, hexgrid.Hex{Q: 4, R: -2}))
	want := s.land.Zones()
	if len(want) != 2 || want[1].ID != crags.ZoneID {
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
