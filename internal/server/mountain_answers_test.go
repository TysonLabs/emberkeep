package server

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The answers on Dragon's Mountain Keep (#578): the phantom's chill slows a
// keeper, and the bridge's guard goes by how many keepers come.

// chillStart is a phantom whose Chill Pulse has begun on a keeper beside it.
func chillStart(t *testing.T) (*Server, *player, *thing, proto.WindUp) {
	t.Helper()
	s, who, foe, w := bogStart(t, proto.KeepPhantom, creature.ChillPulse, 3)
	return s, s.at(who), foe, w
}

// chillTold ticks past a hit and gives what the keeper was told of slows.
func chillTold(s *Server, p *player, w proto.WindUp) []proto.Status {
	for end := w.Start + w.WindUp + 0.1; s.now < end; {
		s.Tick(0.05)
	}
	return statesOf(s.Events(p.number), proto.StatusSlow)
}

// The chill leaves a keeper three quarters of their speed for a second and a
// half from its hit. Their game is told the same share and the same end.
func TestTheChillPulseSlowsForAMoment(t *testing.T) {
	t.Parallel()
	a := creature.ChillPulse
	if a.Slow != 0.75 || a.SlowFor != 1.5 {
		t.Errorf("a chill of %v for %v s", a.Slow, a.SlowFor)
	}
	s, p, _, w := chillStart(t)
	if p.hasteOf(s.now) != 1 {
		t.Fatal("slow before the hit")
	}
	hit := w.Start + w.WindUp
	told := chillTold(s, p, w)
	if len(told) != 1 || told[0].Who != p.number || told[0].Amount != a.Slow || math.Abs(told[0].Until-(hit+a.SlowFor)) > 1e-9 {
		t.Fatalf("told %+v, for a hit at %v", told, hit)
	}
	end := told[0].Until
	if got := p.hasteOf(end - 0.01); got != a.Slow {
		t.Errorf("just before its end the server has %v", got)
	}
	if got := p.hasteOf(end); got != 1 {
		t.Errorf("at its end the server has %v", got)
	}
	// A friend's haste counts beside it.
	p.parts.haste, p.parts.hasteUntil = 1.2, end+1
	if got := p.hasteOf(end - 0.01); math.Abs(got-1.2*a.Slow) > 1e-9 {
		t.Errorf("hastened and slow: %v", got)
	}
}

// A second chill does not add to the first: it only starts the time again.
func TestAChillDoesNotStack(t *testing.T) {
	t.Parallel()
	s, p, foe, w := chillStart(t)
	first := chillTold(s, p, w)
	s.windUp(foe, creature.ChillPulse, p)
	again := foe.brain.start + creature.ChillPulse.WindUp
	p.health = foes[proto.KeepPhantom].health // it lives through the second
	second := chillTold(s, p, proto.WindUp{Start: foe.brain.start, WindUp: creature.ChillPulse.WindUp})
	if len(first) != 1 || len(second) != 1 {
		t.Fatalf("told %+v, then %+v", first, second)
	}
	if second[0].Amount != first[0].Amount || math.Abs(second[0].Until-(again+creature.ChillPulse.SlowFor)) > 1e-9 {
		t.Errorf("told %+v, then %+v for a hit at %v", first, second, again)
	}
}

// Nobody is slowed by a pulse that takes no health from them, nor by a
// creature's other attacks; and one who goes down is slow no more.
func TestOnlyAChillThatHurtsSlows(t *testing.T) {
	t.Parallel()
	s, p, _, w := chillStart(t)
	p.safeUntil = math.Inf(1)
	if told := chillTold(s, p, w); len(told) != 0 || p.hasteOf(s.now) != 1 {
		t.Errorf("safe, and told %+v", told)
	}
	s, who, _, w := bogStart(t, proto.KeepPhantom, creature.PhantomReach, 1.5)
	if p = s.at(who); len(chillTold(s, p, w)) != 0 || p.health == p.most() {
		t.Errorf("the Phantom Reach slows, or missed: %d health", p.health)
	}
	s, p, _, w = chillStart(t)
	chillTold(s, p, w)
	if got := statesOf(s.partStates(p), proto.StatusSlow); len(got) != 1 || got[0].Amount != creature.ChillPulse.Slow || got[0].Until != p.parts.slowUntil {
		t.Errorf("one who arrives is told %+v", got)
	}
	p.down = true
	s.dropBlows(p)
	if got := statesOf(s.Events(p.number), proto.StatusSlow); len(got) != 1 || got[0].Until != 0 || p.parts.slowUntil != 0 {
		t.Errorf("down, and told %+v", got)
	}
}

// guardParty is the mountain by day with so many keepers, all far from the bridge.
func guardParty(t *testing.T, keepers int) (*Server, *pocket, []*client) {
	t.Helper()
	s := newServer(t, keepers)
	s.land = s.land.WithMountain(mountainHex)
	s.world = madeLand(s.land)
	s.day = daytime.Built().Phase(12)
	s.makePockets()
	pk := mountainSite(s, encounter.Bridge)
	var all []*client
	for i := range keepers {
		c := join(t, s, fmt.Sprintf("K%d", i))
		s.at(c.who).safeUntil = math.Inf(1)
		stepTo(s, c, offEdge(s, pk, 500))
		all = append(all, c)
	}
	return s, pk, all
}

// guardOf counts a guard's warriors, mages and phantoms.
func guardOf(pk *pocket) (n [3]int) {
	for _, sl := range pk.slots {
		n[slices.Index([]string{"skeleton_warrior", "skeleton_mage", "keep_phantom"}, sl.kindID)]++
	}
	return n
}

// One keeper always meets the least guard, and four or more the most; the
// night adds one warrior, never past the most.
func TestTheBridgesGuardGoesByTheParty(t *testing.T) {
	t.Parallel()
	s, pk, all := guardParty(t, 5)
	for _, c := range []struct {
		keepers    int
		day, night [3]int
	}{
		{1, [3]int{2, 1, 1}, [3]int{3, 1, 1}}, {2, [3]int{3, 1, 1}, [3]int{4, 1, 1}},
		{3, [3]int{3, 2, 1}, [3]int{4, 2, 1}}, {4, [3]int{4, 2, 1}, [3]int{4, 2, 1}}, {5, [3]int{4, 2, 1}, [3]int{4, 2, 1}},
	} {
		for hour, want := range map[float64][3]int{12: c.day, 23: c.night} {
			for fill := range 3 {
				for i, k := range all { // the friends who come are a little behind
					away := 500.0
					if i > 0 && i < c.keepers {
						away = pk.zone.tune.WakeReach + pk.zone.tune.JoinReach - 1
					}
					stepTo(s, k, offEdge(s, pk, away))
				}
				s.pocketEmpty(pk)
				s.day = daytime.Built().Phase(hour)
				approach(t, s, all[0], pk)
				if got := guardOf(pk); got != want {
					t.Errorf("%d keepers at %v, fill %d: a guard of %v, want %v", c.keepers, hour, fill, got, want)
				}
			}
		}
	}
}

// A guard that is out keeps its number, whoever comes or goes. Only one that
// has slept, with none of it beaten, is counted anew for those who come next.
func TestAGuardThatIsOutKeepsItsNumber(t *testing.T) {
	t.Parallel()
	s, pk, all := guardParty(t, 4)
	tune := pk.zone.tune
	least, most := [3]int{2, 1, 1}, [3]int{4, 2, 1}
	approach(t, s, all[0], pk)
	was := roster(pk)
	for _, c := range all {
		stepTo(s, c, offEdge(s, pk, 2))
	}
	pass(s, 1)
	if got := guardOf(pk); got != least || out(pk) != 4 || fmt.Sprint(was) != fmt.Sprint(roster(pk)) {
		t.Errorf("three friends came to the fight: a guard of %v, %d out", got, out(pk))
	}
	leave := func() {
		for _, c := range all {
			stepTo(s, c, offEdge(s, pk, 500))
		}
		pass(s, tune.SleepAfter+0.5)
		if pk.awake {
			t.Fatal("the guard did not sleep")
		}
	}
	come := func(n int) {
		for _, c := range all[1:n] {
			stepTo(s, c, offEdge(s, pk, tune.WakeReach+tune.JoinReach-1))
		}
		approach(t, s, all[0], pk)
	}
	leave()
	come(4)
	if got := guardOf(pk); got != most {
		t.Errorf("four come to it after it slept: a guard of %v", got)
	}
	s.defeat(first(pk), s.now)
	leave()
	come(1)
	if got := guardOf(pk); got != most || out(pk) != 6 {
		t.Errorf("one comes back to a guard with one beaten: %v, %d out", got, out(pk))
	}
}

// How many keepers come changes no site but the bridge.
func TestOnlyTheBridgeGoesByTheParty(t *testing.T) {
	t.Parallel()
	for _, tune := range encounter.Built() {
		for _, role := range []string{encounter.Pocket, encounter.Roam, encounter.Arena, encounter.Conservatory, encounter.Stream, encounter.Bridge, encounter.Vent, encounter.Wall, encounter.Court} {
			for _, k := range tune.Of(role) {
				if want := tune.Zone == mountain.ZoneID && role == encounter.Bridge && k.Count[0] != k.Count[1]; k.ByParty != want {
					t.Errorf("%s, %s: %s by the party: %v", tune.Zone, role, k.ID, k.ByParty)
				}
			}
		}
	}
	s := wholeMountain(t, mountainSeeds[0])
	for _, pk := range s.packs.pockets {
		pk.party = 1
		one := packsOf(s, pk, 12, 4)
		pk.party = 4
		if four := packsOf(s, pk, 12, 4); slices.Equal(one, four) == pk.byParty() {
			t.Errorf("%s: %v for one keeper, %v for four", pk.ID, one, four)
		}
	}
}

// A guard met by day and left whole has its night's warrior for the same keeper
// after dark.
func TestGuardRecountsAtNightForTheSameParty(t *testing.T) {
	t.Parallel()
	s, pk, all := guardParty(t, 1)
	approach(t, s, all[0], pk)
	stepTo(s, all[0], offEdge(s, pk, 500))
	pass(s, pk.zone.tune.SleepAfter+0.5)
	if pk.awake {
		t.Fatal("the guard did not sleep")
	}
	s.day = daytime.Built().Phase(23)
	approach(t, s, all[0], pk)
	if got := guardOf(pk); got != [3]int{3, 1, 1} {
		t.Errorf("one keeper returning at night met %v", got)
	}
}
