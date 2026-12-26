package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// scaleFight is keepers whom nothing hurts at a boss's site, the first of
// them in a fight with it and the others out of its reach.
func scaleFight(t *testing.T, names ...string) (*Server, *pocket, *thing, []*client) {
	t.Helper()
	s := bogServer(t, 4, encounter.Arena)
	pk := s.packs.pockets[0]
	var cs []*client
	for _, name := range names {
		c := join(t, s, name)
		s.at(c.who).safeUntil = math.Inf(1)
		cs = append(cs, c)
	}
	approach(t, s, cs[0], pk)
	comes(s, pk, cs[0], true)
	pass(s, 0.05)
	if !pk.fought {
		t.Fatal("no fight has begun")
	}
	return s, pk, first(pk), cs
}

// comes puts a keeper into a site's fight, or out of all its reach.
func comes(s *Server, pk *pocket, c *client, in bool) {
	away := -1.0
	if !in {
		away = pk.zone.tune.Leash + pk.zone.tune.JoinReach + 3
	}
	stepTo(s, c, offEdge(s, pk, away))
}

func healthLeft(t *thing) float64 { return (float64(t.health) - t.owed) / float64(t.most) }

// A friend who joins a fight makes the creature stronger bit by bit, and one
// who leaves weaker, some time after. It keeps the share of its health, and
// hits as hard as before.
func TestACreaturesHealthFollowsThePartyInAFight(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob", "Cat", "Dan")
	own, power, harm := boss.most, boss.power, boss.brain.harm
	boss.health -= boss.most * 2 / 5
	share := healthLeft(boss)
	// eases lets some time pass and checks each step on the way.
	eases := func(secs float64, want float64) {
		t.Helper()
		for range int(math.Round(secs / 0.05)) {
			before := boss.most
			s.Events(cs[0].who)
			s.Tick(0.05)
			if d := math.Abs(float64(boss.most - before)); d > scaleRate*scaleStep*float64(own)+1 {
				t.Fatalf("the health jumped from %d to %d", before, boss.most)
			}
			if math.Abs(healthLeft(boss)-share) > 1e-6 {
				t.Fatalf("the share left went from %v to %v at %d of %d", share, healthLeft(boss), boss.health, boss.most)
			}
			told := false
			for _, e := range s.Events(cs[0].who) {
				if e, ok := e.(proto.Thing); ok && e.ID == boss.id {
					told = e.Health == boss.health && e.Most == boss.most
				}
			}
			if told != (boss.most != before) {
				t.Fatalf("told %v of a health that went from %d to %d", told, before, boss.most)
			}
		}
		if got := int(math.Round(want * float64(own))); boss.most != got {
			t.Errorf("after %v s it has %d health, want %d", secs, boss.most, got)
		}
	}
	comes(s, pk, cs[1], true)
	eases(0.1, 1)
	eases(1.2, 1.5)
	comes(s, pk, cs[2], true)
	comes(s, pk, cs[3], true)
	eases(2.2, 2.5)
	for _, c := range cs[1:] {
		comes(s, pk, c, false)
	}
	eases(scaleHold-0.5, 2.5) // those who left count a little longer
	eases(3.5, 1)
	if m := boss.brain.course.move; m != nil && boss.brain.attack != nil {
		harm = m.HarmOf(boss.brain.attack) // each move of a boss has its own (#635)
	}
	if boss.power != power || boss.brain.harm != harm {
		t.Error("its harm changed")
	}
}

// Whoever goes in and out of a fight never gives a creature health back, and
// what is only rounding does not add up.
func TestComingAndGoingHealsNoCreature(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob")
	boss.health -= boss.most / 3
	share, own := healthLeft(boss), boss.most
	shown := float64(boss.health) / float64(boss.most)
	for i := range 12 {
		pk.arena.last = s.now // as a blow between them does
		comes(s, pk, cs[1], true)
		pass(s, 1.5)
		if boss.most <= own {
			t.Fatalf("visit %d: no stronger", i)
		}
		comes(s, pk, cs[1], false)
		pass(s, scaleHold+1.5)
		if boss.most != own {
			t.Fatalf("visit %d: %d health with one keeper, not %d", i, boss.most, own)
		}
	}
	if got := healthLeft(boss); math.Abs(got-share) > 1e-6 {
		t.Errorf("the share left went from %v to %v", share, got)
	}
	if got := float64(boss.health) / float64(boss.most); math.Abs(got-shown) > 1/float64(own) {
		t.Errorf("the bar went from %v to %v", shown, got)
	}
}

// Nobody makes a boss weak by hopping out and in again: it stays as strong as
// for all who fight it, and a blow takes no more than that.
func TestHoppingInAndOutWeakensNoBoss(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob", "Cat")
	own := boss.most
	comes(s, pk, cs[1], true)
	comes(s, pk, cs[2], true)
	pass(s, 3)
	strong := boss.most
	if strong <= own {
		t.Fatal("three keepers make it no stronger")
	}
	const harm = 7
	for i := range 20 {
		comes(s, pk, cs[1], i%2 == 1)
		comes(s, pk, cs[2], i%2 == 1)
		before := healthLeft(boss)
		boss.health -= harm
		pk.arena.last = s.now // as that blow does
		pass(s, 4)
		if boss.most != strong {
			t.Fatalf("hop %d: %d health, not %d", i, boss.most, strong)
		}
		if took := before - healthLeft(boss); math.Abs(took-harm/float64(strong)) > 1e-6 {
			t.Fatalf("hop %d: a blow of %d took %v of it", i, harm, took)
		}
	}
	// Nor is one who hops alone ever in a fight with a fresh, weak one: with
	// nobody there it is whole again.
	for _, c := range cs {
		comes(s, pk, c, false)
	}
	pass(s, pk.zone.tune.HealAfter+0.1)
	if pk.fought || boss.health != boss.most {
		t.Errorf("left alone it has %d of %d", boss.health, boss.most)
	}
}

// Losing strength beats no creature, however little it has left, and the blows
// that land on the way count in full.
func TestEasingBeatsNoCreature(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob", "Cat", "Dan")
	for _, c := range cs[1:] {
		comes(s, pk, c, true)
	}
	pass(s, 1)
	half := boss.most
	before := healthLeft(boss)
	boss.health -= 20
	pass(s, 2)
	if boss.most <= half {
		t.Fatal("the blow did not land on the way")
	}
	if took := before - healthLeft(boss); math.Abs(took-20/float64(half)) > 1e-6 {
		t.Errorf("a blow of 20 of %d took %v", half, took)
	}
	boss.health, boss.owed = 1, 0
	for _, c := range cs[1:] {
		comes(s, pk, c, false)
	}
	pass(s, scaleHold+3)
	if first(pk) != boss || boss.health != 1 {
		t.Errorf("it has %d health left, not its last one", boss.health)
	}
}

// A friend who steps home in the middle of a fight counts no more, and nor
// does one who stands there.
func TestAFriendAtHomeCountsInNoFight(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob")
	own := boss.most
	bob := offEdge(s, pk, -1)
	bob[2] += 1
	pk.home = func(pos [3]float64) bool { return pos[2] == bob[2] }
	stepTo(s, cs[1], bob)
	pass(s, 3)
	if boss.most != own {
		t.Errorf("a friend at home makes its health %d, not %d", boss.most, own)
	}
	comes(s, pk, cs[1], true)
	pass(s, 3)
	if boss.most <= own {
		t.Error("the same friend in the fight changes nothing")
	}
}

// The Keep's wards of an old world do the same.
func TestAWardsHealthFollowsTheParty(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 3)
	kw := wardNamed(t, s, "Garden Ward")
	in, out := wardSpot(t, s, kw, true, 3, 40, 15), wardSpot(t, s, kw, false, 5, 20, 15)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.at(ann.who).safeUntil, s.at(bob.who).safeUntil = math.Inf(1), math.Inf(1)
	stepTo(s, ann, in)
	pass(s, 0.1)
	foe := kw.run.foes[0]
	own := foe.most
	foe.health -= own / 4
	share := healthLeft(foe)
	want := func(when string, times float64) {
		t.Helper()
		if got := int(math.Round(float64(own) * times)); math.Abs(float64(foe.most-got)) > 1 {
			t.Errorf("%s: %d health, want %d", when, foe.most, got)
		}
		if math.Abs(healthLeft(foe)-share) > 1e-6 {
			t.Errorf("%s: the share left went from %v to %v", when, share, healthLeft(foe))
		}
	}
	two := s.wardRules().PartyHealth[1]
	stepTo(s, bob, in)
	pass(s, 0.1)
	want("as Bob comes", 1)
	pass(s, 2)
	want("with Bob there", two)
	stepTo(s, bob, out)
	pass(s, scaleHold-3)
	want("soon after Bob left", two)
	pass(s, 5)
	want("later", 1)
}

// Two who go one after the other each count their own ten seconds.
func TestHoppingInAndOutStaggered(t *testing.T) {
	t.Parallel()
	s, pk, boss, cs := scaleFight(t, "Ann", "Bob", "Cat")
	own := boss.most
	comes(s, pk, cs[1], true)
	comes(s, pk, cs[2], true)
	pass(s, 3)
	comes(s, pk, cs[2], false)
	pass(s, 8)
	comes(s, pk, cs[1], false)
	pass(s, 5)
	if want := int(math.Round(1.5 * float64(own))); boss.most != want {
		t.Errorf("five seconds after Bob left got %d, want %d", boss.most, want)
	}
	pass(s, 7)
	if boss.most != own {
		t.Errorf("after both holds expired got %d, want %d", boss.most, own)
	}
}
