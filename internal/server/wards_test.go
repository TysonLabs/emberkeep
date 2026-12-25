package server

import (
	"math"
	"testing"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Keep's wards and their monsters (#443, part K9).

// wardServer is a server with its wards placed.
func wardServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s := oldServer(t, capacity)
	s.makeWards()
	return s
}

// wardNamed gives a ward of a server by its name.
func wardNamed(t *testing.T, s *Server, name string) *keepWard {
	t.Helper()
	for _, kw := range s.keepWards {
		if kw.name == name {
			return kw
		}
	}
	t.Fatalf("no ward %q", name)
	return nil
}

// edge gives how far a point is from an outline's nearest side, inside
// or out.
func edge(outline [][2]float64, x, z float64) float64 {
	best := math.Inf(1)
	for i, j := 0, len(outline)-1; i < len(outline); j, i = i, i+1 {
		a, b := outline[j], outline[i]
		dx, dz := b[0]-a[0], b[1]-a[1]
		k := max(0, min(1, ((x-a[0])*dx+(z-a[1])*dz)/(dx*dx+dz*dz)))
		best = min(best, math.Hypot(x-a[0]-k*dx, z-a[1]-k*dz))
	}
	return best
}

// wardSpot finds where a keeper may stand at a ward's floors: inside it
// or outside, with its nearest side between near and far blocks away,
// and at least clear blocks from each of its spawn points.
func wardSpot(t *testing.T, s *Server, kw *keepWard, inside bool, near, far, clear float64) [3]float64 {
	t.Helper()
	x0, z0, x1, z1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range kw.outline {
		x0, x1, z0, z1 = min(x0, p[0]), max(x1, p[0]), min(z0, p[1]), max(z1, p[1])
	}
	for x := math.Floor(x0 - far); x <= x1+far; x++ {
		for z := math.Floor(z0 - far); z <= z1+far; z++ {
			px, pz := x+0.5, z+0.5
			if keepplan.Inside(kw.outline, px, pz) != inside {
				continue
			}
			if d := edge(kw.outline, px, pz); d < near || d > far {
				continue
			}
			ok := true
			for _, sl := range kw.slots {
				if math.Hypot(sl.at[0]-px, sl.at[2]-pz) < clear {
					ok = false
				}
			}
			if !ok {
				continue
			}
			if y, ok := s.floorIn(kw, px, pz); ok {
				return [3]float64{px, y, pz}
			}
		}
	}
	t.Fatalf("no spot by %s (inside %v, %v to %v from its side, %v from its spawns)", kw.name, inside, near, far, clear)
	return [3]float64{}
}

// stepTo puts a keeper somewhere, as their game's Moved does.
func stepTo(s *Server, c *client, pos [3]float64) {
	p := s.at(c.who)
	p.settling = false
	s.Handle(c.who, proto.Moved{Pos: pos})
	p.prev = pos // as if they had stood there for two reports
}

// wardThings counts a ward's creatures among the server's things.
func wardThings(s *Server) int {
	n := 0
	for _, t := range s.things {
		if t.run != nil && t.run.kw != nil {
			n++
		}
	}
	return n
}

// Every creature of every ward has a floor to come out on in the game's
// Keep, inside its ward and well away from the Hearthyard.
func TestEveryWardCreatureHasAFloor(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	rules := s.wardRules()
	if len(s.keepWards) != len(rules.Wards) || len(s.keepWards) == 0 {
		t.Fatalf("%d wards placed, the file has %d", len(s.keepWards), len(rules.Wards))
	}
	ox, _, oz := s.land.KeepOrigin()
	for i, kw := range s.keepWards {
		if want := len(rules.Wards[i].Slots()); len(kw.slots) != want {
			t.Errorf("%s: %d creatures have a floor, the file has %d", kw.name, len(kw.slots), want)
		}
		for _, sl := range kw.slots {
			x, y, z := int(math.Floor(sl.at[0])), int(sl.at[1]), int(math.Floor(sl.at[2]))
			if !s.standable(x, y, z) || !kw.holds(sl.at) {
				t.Errorf("%s: a creature's spawn point %v is no floor in the ward", kw.name, sl.at)
			}
			if d := keepplan.Reach(rules.Hearthyard.Points, sl.at[0]-float64(ox), sl.at[2]-float64(oz)); d < rules.SpawnClear+rules.WakeReach {
				t.Errorf("%s: a spawn point is %.1f blocks from the Hearthyard", kw.name, d)
			}
		}
	}
}

// A ward sleeps with no creatures until a keeper comes within its wake
// reach; then its creatures come out, and 30 s after the last keeper
// went away it sleeps again and they go.
func TestAWardWakesWhenAKeeperComesNearAndSleepsWhenEmpty(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	pass(s, 1)
	if n := wardThings(s); n != 0 || s.awake() != 0 {
		t.Fatalf("with nobody near, %d creatures are out", n)
	}
	kw := wardNamed(t, s, "Garden Ward")
	rules := s.wardRules()
	stepTo(s, ann, wardSpot(t, s, kw, false, 4, rules.WakeReach-2, 0))
	pass(s, 0.1)
	if kw.run == nil || len(kw.run.foes) != len(kw.slots) {
		t.Fatalf("a keeper near the Garden Ward: awake %v, want its %d creatures out", kw.run != nil, len(kw.slots))
	}
	if len(kw.run.players) != 0 {
		t.Error("a keeper near the ward, not in it, is one of its keepers")
	}
	for _, other := range s.keepWards {
		if other != kw && other.run != nil {
			t.Errorf("%s woke too", other.name)
		}
	}
	// Ann goes home: the ward stays awake 30 s, then sleeps.
	x, z := s.home(ann.who)
	stepTo(s, ann, [3]float64{x, s.at(ann.who).pos[1], z})
	pass(s, rules.SleepAfter-1)
	if kw.run == nil {
		t.Fatal("the ward slept before its time")
	}
	pass(s, 1.5)
	if kw.run != nil || wardThings(s) != 0 || s.awake() != 0 {
		t.Errorf("30 s after the last keeper left, the ward is awake (%v) with %d creatures", kw.run != nil, wardThings(s))
	}
}

// Only the keepers near a ward are told of its creatures: one at home
// hears nothing of them; one who comes near is told of each, and one who
// goes away sees them go.
func TestOnlyKeepersNearAWardHearOfItsCreatures(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	ann.hear()
	bob.hear()
	pass(s, 3)
	count := func(c *client) (things, moved, vanished int) {
		for _, e := range s.Events(c.who) {
			switch e.(type) {
			case proto.Thing:
				things++
			case proto.ThingMoved:
				moved++
			case proto.Vanished:
				vanished++
			}
		}
		return
	}
	if th, mv, _ := count(ann); th != len(kw.slots) || mv == 0 {
		t.Errorf("Ann in the ward was told of %d creatures and %d moves, want %d and some", th, mv, len(kw.slots))
	}
	if th, mv, _ := count(bob); th != 0 || mv != 0 {
		t.Errorf("Bob at home was told of %d creatures and %d moves, want none", th, mv)
	}
	// Bob comes near (within its watch reach): he is told of each.
	stepTo(s, bob, wardSpot(t, s, kw, false, 30, s.wardRules().WatchReach-2, 0))
	pass(s, 0.1)
	if th, _, _ := count(bob); th != len(kw.run.foes) {
		t.Errorf("Bob near the ward was told of %d creatures, want %d", th, len(kw.run.foes))
	}
	// And goes home again: they go for him.
	x, z := s.home(bob.who)
	stepTo(s, bob, [3]float64{x, s.at(bob.who).pos[1], z})
	pass(s, 0.1)
	if _, _, v := count(bob); v != len(kw.run.foes) {
		t.Errorf("Bob going away saw %d creatures go, want %d", v, len(kw.run.foes))
	}
	pass(s, 1)
	if th, mv, _ := count(bob); th != 0 || mv != 0 {
		t.Errorf("Bob gone away was told of %d creatures and %d moves", th, mv)
	}
}

// A Keep creature targets, moves, telegraphs and harms a keeper in its
// ward, as in a dungeon (docs/keep.md).
func TestAWardCreatureTargetsMovesTelegraphsAndHarmsAKeeper(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	ann.hear()
	start := map[int][3]float64{}
	for _, t := range kw.run.foes {
		start[t.id] = t.pos
	}
	p := s.at(ann.who)
	var windUps, hurts int
	for range 20 * 20 {
		s.Tick(0.05)
		p.prev = p.pos
		for _, e := range s.Events(ann.who) {
			switch e.(type) {
			case proto.WindUp:
				windUps++
			case proto.PlayerHurt:
				hurts++
			}
		}
		if p.down {
			break
		}
	}
	moved := false
	for _, t := range kw.run.foes {
		if t.brain.target == p {
			moved = moved || t.pos != start[t.id]
		}
	}
	if windUps == 0 || hurts == 0 || p.health >= p.most() && !p.down {
		t.Errorf("Ann standing in the ward: %d telegraphs, %d hurts, health %d of %d", windUps, hurts, p.health, p.most())
	}
	if !moved && !p.down {
		t.Error("no creature after Ann moved")
	}
}

// A keeper may leave the game inside a ward and come back there. Nothing
// hurts them before their game has loaded the land and says where they
// stand (#545), and it cannot stay that way for ever.
func TestAKeeperWhoIsStillLoadingIsNotHurtInAWard(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 1)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	p := s.at(ann.who)
	spot := p.pos
	s.Leave(ann.who)
	if _, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: p.key}); err != nil {
		t.Fatal(err)
	}
	if p.pos != spot {
		t.Fatalf("Ann came back at %v, not where they left, %v", p.pos, spot)
	}
	pass(s, 0.1)
	if len(kw.run.foes) == 0 {
		t.Fatal("no creature woke")
	}
	foe := kw.run.foes[0]
	if s.harm(p, foe, 1, s.now) {
		t.Error("hurt while the land was loading")
	}
	until := p.loadsUntil
	s.Handle(ann.who, proto.Moved{Pos: p.pos})
	if !s.harm(p, foe, 1, s.now) {
		t.Error("not hurt after their game said where they stand")
	}
	p.loadsUntil = until
	if !s.harm(p, foe, 1, until) {
		t.Error("a game that never says a word is kept from harm for ever")
	}

	// It is the same for one who comes back from the training grounds.
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	s.Handle(ann.who, proto.Moved{Pos: p.pos})
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	pass(s, 0.1)
	if p.pos != spot || len(kw.run.foes) == 0 {
		t.Fatalf("Ann came back at %v, not where they left, %v", p.pos, spot)
	}
	foe = kw.run.foes[0]
	if s.harm(p, foe, 1, s.now) {
		t.Error("hurt while the land was loading after a travel")
	}
	s.Handle(ann.who, proto.Moved{Pos: p.pos})
	if !s.harm(p, foe, 1, s.now) {
		t.Error("not hurt after coming back in")
	}
}

// A ward's creatures have its levels, and are as strong as the dungeon
// band of their level: a deeper ward's are stronger, and a fresh keeper
// does less harm to them.
func TestWardCreaturesHaveTheirWardsLevels(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	tier := s.tier()
	for _, kw := range s.keepWards {
		for _, sl := range kw.slots {
			if sl.level < kw.levels[0] || sl.level > kw.levels[1] {
				t.Errorf("%s: a creature of level %d, the ward's are %v", kw.name, sl.level, kw.levels)
			}
			h, m := tier.Band(sl.level)
			if sl.health != h || sl.harm != m {
				t.Errorf("%s: level %d has health %v and harm %v, its band %v and %v", kw.name, sl.level, sl.health, sl.harm, h, m)
			}
		}
	}
	garden, court := wardNamed(t, s, "Garden Ward"), wardNamed(t, s, "Spire Court")
	if garden.levels[1] > 3 || court.levels[0] < 8 {
		t.Errorf("the Garden Ward's levels are %v and the Spire Court's %v", garden.levels, court.levels)
	}
	// One creature of each and a fresh keeper.
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	weak := s.against(p, &thing{kind: proto.Cinderhound, level: court.slots[0].level}, 100)
	strong := s.against(p, &thing{kind: proto.Sproutling, level: garden.slots[0].level}, 100)
	if weak >= strong/2 {
		t.Errorf("a fresh keeper does %d harm to a Spire Court creature and %d to a Garden Ward one", weak, strong)
	}
}

// As a ward wakes its creatures' health grows with the keepers near it,
// as party_health has it.
func TestWardHealthGrowsWithTheKeepersNear(t *testing.T) {
	t.Parallel()
	most := func(keepers int) int {
		s := wardServer(t, 4)
		kw := wardNamed(t, s, "Garden Ward")
		for i := range keepers {
			c := join(t, s, string(rune('A'+i))+"nn")
			stepTo(s, c, wardSpot(t, s, kw, true, 3, 40, 15))
		}
		pass(s, 0.1)
		return kw.run.foes[0].most
	}
	rules := (&Server{}).wardRules()
	one, three := most(1), most(3)
	if want := int(math.Round(float64(one) * rules.PartyHealth[2])); math.Abs(float64(three-want)) > 1 {
		t.Errorf("a creature has %d health for one keeper and %d for three, want %d", one, three, want)
	}
}

// The caps hold: never more creatures awake in the Keep than most_awake,
// nor in one ward than most_in_ward, however many wards are awake.
func TestTheWardCapsHold(t *testing.T) {
	t.Parallel()
	s := oldServer(t, 6)
	rules := *s.wardRules()
	rules.MostAwake, rules.MostInWard = 9, 4
	s.wardsRules = &rules
	s.makeWards()
	var all []*client
	for i, kw := range s.keepWards {
		c := join(t, s, string(rune('A'+i))+"nn")
		stepTo(s, c, wardSpot(t, s, kw, true, 3, 40, 15))
		all = append(all, c)
	}
	for range 40 {
		s.Tick(0.05)
		if n := s.awake(); n > rules.MostAwake || wardThings(s) != n {
			t.Fatalf("%d creatures awake (%d things), the cap is %d", n, wardThings(s), rules.MostAwake)
		}
		for _, kw := range s.keepWards {
			if kw.run != nil && len(kw.run.foes) > rules.MostInWard {
				t.Fatalf("%s has %d creatures, the cap is %d", kw.name, len(kw.run.foes), rules.MostInWard)
			}
		}
	}
	if s.awake() != rules.MostAwake {
		t.Errorf("%d creatures awake with six wards awake, want the cap %d", s.awake(), rules.MostAwake)
	}
	// A creature beaten makes room for one more, in a ward that waits.
	var beaten *thing
	for _, kw := range s.keepWards {
		if kw.run != nil && len(kw.run.foes) > 0 {
			beaten = kw.run.foes[0]
			break
		}
	}
	s.defeat(beaten, s.now)
	pass(s, 0.1)
	if s.awake() != rules.MostAwake {
		t.Errorf("after a defeat, %d awake, want %d again", s.awake(), rules.MostAwake)
	}
	_ = all
}

// A defeated creature comes back at its spawn point after back_after
// seconds, but not while a keeper stands on it.
func TestADefeatedWardCreatureComesBackButNotOnAKeeper(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	n := len(kw.run.foes)
	sl := kw.slots[0]
	s.defeat(sl.thing, s.now)
	if len(kw.run.foes) != n-1 || sl.thing != nil {
		t.Fatal("the defeated creature is still out")
	}
	stepTo(s, bob, sl.at) // Bob stands on its spawn point
	pass(s, s.wardRules().BackAfter+1)
	if sl.thing != nil {
		t.Error("a creature came out on top of Bob")
	}
	stepTo(s, bob, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	if sl.thing == nil || sl.thing.pos != sl.at || len(kw.run.foes) != n {
		t.Error("the creature did not come back at its spawn point once Bob stepped off it")
	}
}

// A ward's creatures are whole again heal_after seconds after the last
// keeper left it, and every keeper in the ward gets XP for a defeat.
func TestAWardWithNobodyInItHealsItsCreatures(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	c := kw.run.foes[0]
	c.health = 1
	xp := s.at(ann.who).char.XP
	s.defeat(kw.run.foes[1], s.now)
	if s.at(ann.who).char.XP == xp && s.at(ann.who).char.Level == 1 {
		t.Error("Ann in the ward got no XP for a defeat")
	}
	// Ann steps out, near enough to keep it awake.
	stepTo(s, ann, wardSpot(t, s, kw, false, 3, s.wardRules().WakeReach-2, 0))
	pass(s, s.wardRules().HealAfter-1)
	if c.health != 1 {
		t.Fatal("the creature healed before its time")
	}
	pass(s, 1.5)
	if c.health != c.most {
		t.Errorf("with nobody in the ward the creature's health is %d of %d", c.health, c.most)
	}
}

// The Hearthyard stays safe: a creature after a keeper who steps out of
// its ward stops at its edge, and never leaves its ward.
func TestWardCreaturesNeverLeaveTheirWard(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 2, 4, 12))
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1) // she is never hurt while they come after her
	for range 30 * 20 {
		s.Tick(0.05)
		p.prev = p.pos
		for _, t2 := range kw.run.foes {
			if !kw.holds(t2.pos) {
				t.Fatalf("a creature at %v is out of its ward", t2.pos)
			}
		}
	}
	// Out of the ward, by its side, Ann is no keeper of it and is not hurt.
	stepTo(s, ann, wardSpot(t, s, kw, false, 1, 3, 0))
	pass(s, 1)
	p.safeUntil = 0
	for range 10 * 20 {
		s.Tick(0.05)
		for _, t2 := range kw.run.foes {
			if !kw.holds(t2.pos) {
				t.Fatalf("a creature at %v is out of its ward", t2.pos)
			}
		}
	}
	if p.health != p.most() || s.inRun(p) {
		t.Errorf("Ann out of the ward has %d of %d health, in a run %v", p.health, p.most(), s.inRun(p))
	}
}

// The fall rule: a keeper downed alone in a ward wakes in the Hearthyard
// soon, whole; a friend who stands by helps them up where they knelt;
// with a friend there who does not come, they wake in the Hearthyard
// later.
func TestTheFallRuleInAWard(t *testing.T) {
	t.Parallel()
	setup := func() (*Server, *keepWard, *client, *client) {
		s := wardServer(t, 2)
		ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
		kw := wardNamed(t, s, "Garden Ward")
		stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
		pass(s, 0.1)
		told := false
		for _, e := range s.Events(ann.who) {
			if w, ok := e.(proto.WardState); ok && w == (proto.WardState{Name: kw.name, Levels: kw.levels}) {
				told = true
			}
		}
		if !told {
			t.Fatal("Ann walking into the Garden Ward was not told its name and levels")
		}
		return s, kw, ann, bob
	}
	rules := (&Server{}).wardRules()

	t.Run("alone", func(t *testing.T) {
		s, kw, ann, _ := setup()
		p := s.at(ann.who)
		s.knockDown(p, s.now)
		knelt := p.pos
		pass(s, rules.HomeAlone-0.2)
		if !p.down || p.pos != knelt {
			t.Fatal("Ann was sent home before her time")
		}
		s.Events(ann.who)
		pass(s, 0.4)
		x, z, _ := s.land.KeepLanding()
		if p.down || p.health != p.most() || p.pos[0] != x || p.pos[2] != z || p.inWard != nil || s.inRun(p) {
			t.Fatalf("Ann alone: down %v, health %d of %d, at %v (the Hearthyard %v, %v), in the ward %v", p.down, p.health, p.most(), p.pos, x, z, p.inWard != nil)
		}
		up, home := false, false
		for _, e := range s.Events(ann.who) {
			if u, ok := e.(proto.Up); ok && u.Who == ann.who && u.Pos == p.pos {
				up = true
			}
			if w, ok := e.(proto.WardState); ok && w == (proto.WardState{Home: true}) {
				home = up // after Up, so the game shows "You woke by the hearth"
			}
		}
		if !up || !home {
			t.Errorf("Ann was told she is up in the Hearthyard %v, out of the ward by a fall %v", up, home)
		}
		// A Moved from where she knelt, sent before her game heard Up,
		// does not put her back.
		s.Handle(ann.who, proto.Moved{Pos: knelt})
		if p.pos == knelt {
			t.Error("a late Moved put Ann back where she knelt")
		}
		_ = kw
	})
	t.Run("helped", func(t *testing.T) {
		s, kw, ann, bob := setup()
		p, q := s.at(ann.who), s.at(bob.who)
		stepTo(s, bob, wardSpot(t, s, kw, true, 3, 40, 15))
		pass(s, 0.05)
		knelt := p.pos
		s.knockDown(p, s.now)
		q.safeUntil = math.Inf(1) // Bob is never hurt here
		stepTo(s, bob, [3]float64{knelt[0] + 1, knelt[1], knelt[2]})
		pass(s, s.revive().Seconds+0.3)
		if p.down || p.pos != knelt || p.inWard != kw {
			t.Errorf("Ann helped by Bob: down %v, at %v (knelt at %v), in the ward %v", p.down, p.pos, knelt, p.inWard == kw)
		}
	})
	t.Run("not helped", func(t *testing.T) {
		s, kw, ann, bob := setup()
		p, q := s.at(ann.who), s.at(bob.who)
		stepTo(s, bob, wardSpot(t, s, kw, true, 3, 40, 15))
		pass(s, 0.05)
		q.safeUntil = math.Inf(1)
		if flat(q.pos, p.pos) <= s.revive().Reach {
			t.Skip("Bob's spot is by Ann's")
		}
		s.knockDown(p, s.now)
		pass(s, rules.HomeAlone+0.5)
		if !p.down {
			t.Fatal("with Bob in the ward Ann went home at the time for one alone")
		}
		pass(s, rules.HomeWait-rules.HomeAlone)
		x, z, _ := s.land.KeepLanding()
		if p.down || p.pos[0] != x || p.pos[2] != z {
			t.Errorf("Bob never came: Ann is down %v at %v", p.down, p.pos)
		}
	})
}

// A downed keeper becomes alone when their last upright friend walks out
// of the ward, so the shorter alone wait applies from the fall.
func TestTheFallRuleUsesTheAloneWaitAfterTheLastFriendLeaves(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	stepTo(s, bob, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)

	p := s.at(ann.who)
	s.knockDown(p, s.now)
	if p.homeAt != s.now+s.wardRules().HomeWait {
		t.Fatal("Ann did not start with the wait for a friend in the ward")
	}
	stepTo(s, bob, wardSpot(t, s, kw, false, 3, s.wardRules().WakeReach-2, 0))
	pass(s, s.wardRules().HomeAlone+0.1)

	x, z, _ := s.land.KeepLanding()
	if p.down || p.pos[0] != x || p.pos[2] != z || p.inWard != nil {
		t.Errorf("after Bob left, Ann is down %v at %v, in the ward %v; want her up at the Hearthyard", p.down, p.pos, p.inWard != nil)
	}
}

// Sending a keeper home changes their watch reach during a ward tick;
// creature events later in that same tick must not use the old watch.
func TestAKeeperSentHomeStopsWatchingTheWardAtOnce(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 1)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)

	p := s.at(ann.who)
	s.knockDown(p, s.now)
	s.now = p.homeAt
	s.sendHome(kw, s.wardRules())
	ann.hear() // Up and the creatures vanishing from Ann's view.
	s.tellOf(kw.run, proto.ThingMoved{ID: kw.run.foes[0].id, Pos: kw.run.foes[0].pos})
	for _, e := range s.Events(ann.who) {
		if _, ok := e.(proto.ThingMoved); ok {
			t.Error("Ann was sent a creature move after waking outside the ward's watch reach")
		}
	}
}

// A keeper out of every ward is whole again rest_after seconds later.
func TestAKeeperOutOfTheWardsIsWholeAgain(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	pass(s, 0.1)
	p := s.at(ann.who)
	p.health = 10
	x, z := s.home(ann.who)
	stepTo(s, ann, [3]float64{x, p.pos[1], z})
	pass(s, s.wardRules().RestAfter-0.5)
	if p.health != 10 {
		t.Fatal("Ann was whole before her time")
	}
	pass(s, 1)
	if p.health != p.most() {
		t.Errorf("out of the wards Ann's health is %d of %d", p.health, p.most())
	}
	// Hurt again away from every ward, she heals as anywhere else on the
	// land: the wards' rest is for leaving a ward only.
	p.health = 10
	pass(s, s.wardRules().RestAfter+1)
	if p.health == p.most() {
		t.Error("a keeper hurt away from the wards was made whole by their rest")
	}
}

// A world with no Keep has no wards, and its packs' keepers rest all the same.
func TestAKeeperOutOfAPackOfAHomeWorldIsWholeAgain(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 2)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	p.safeUntil = math.Inf(1)
	pk := homeZones(s)[meadowID][0]
	comeTo(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, -1))
	pass(s, 0.1)
	if p.inWard != s.packs.ward {
		t.Fatal("Ann is not at the pack")
	}
	p.health = 10
	stepTo(s, ann, homeStand(s))
	pass(s, s.wardRules().RestAfter-0.5)
	if p.health != 10 {
		t.Fatal("Ann was whole before her time")
	}
	pass(s, 1)
	if p.health != p.most() {
		t.Errorf("away from the pack Ann's health is %d of %d", p.health, p.most())
	}
}

// Wards are not saved: a loaded world has them asleep, and a keeper in a
// ward wakes it again on the first tick.
func TestWardsSleepThroughASaveAndLoad(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	at := wardSpot(t, s, kw, true, 3, 40, 15)
	stepTo(s, ann, at)
	pass(s, 0.1)
	if wardThings(s) == 0 {
		t.Fatal("the ward did not wake")
	}
	s.Leave(ann.who)
	loaded := saved(t, s, saveForm, "")
	if wardThings(loaded) != 0 || len(loaded.keepWards) != 0 {
		t.Fatal("the loaded world has creatures out before a tick")
	}
	ann2 := join(t, loaded, "Ann")
	if got := loaded.at(ann2.who).pos; got != at {
		t.Fatalf("Ann is back at %v, she left at %v", got, at)
	}
	pass(loaded, 0.1)
	lw := wardNamed(t, loaded, "Garden Ward")
	if lw.run == nil || len(lw.run.foes) != len(lw.slots) || !lw.run.has(loaded.at(ann2.who)) {
		t.Error("Ann back in the ward did not wake it, or is not in it")
	}
}
