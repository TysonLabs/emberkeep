package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// partGame gives a fighter's game at server time 100, and its clock.
func partGame() (*game, *float64) {
	g := fighter()
	clock := 100.0
	g.wall = func() float64 { return clock }
	g.mode = fighting
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: 100}})
	g.others = map[int]*other{me + 1: {pos: [3]float64{ownX + 3, 11, ownZ}, shown: [3]float64{ownX + 3, 11, ownZ}, turned: 1}}
	return g, &clock
}

// atSame says whether two places are the same.
func atSame(a, b [3]float64) bool { return dist(a, b) < 1e-6 }

// The player's own walk is as fast as the server has it, and only until
// the moment the server has.
func TestHasteWalksAsTheServerSays(t *testing.T) {
	g, clock := partGame()
	if g.haste() != 1 || len(g.stateWords()) != 0 {
		t.Fatalf("with no haste: %v, %q", g.haste(), g.stateWords())
	}
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, Amount: 1.3, Until: 103, At: 100}})
	if g.haste() != 1.3 || len(g.shownVitals().states) != 1 || g.stateWords()[0] != "Fast 3" {
		t.Errorf("hastened: %v, %q", g.haste(), g.stateWords())
	}
	*clock = 102.99
	if g.haste() != 1.3 {
		t.Errorf("just before its end: %v", g.haste())
	}
	*clock = 103
	if g.haste() != 1 || len(g.volleyAt(103).parts.keepers) != 0 {
		t.Errorf("at its end: %v", g.haste())
	}
}

// The player's own walk is as slow as the server has it (#578), and only until
// the moment the server has; the player can read why. A raised shield's or an
// attack's own slower walk does not add to it, and a haste still counts.
func TestAChillWalksAsTheServerSays(t *testing.T) {
	g, clock := partGame()
	walked := func() float64 {
		p := g.player
		at := p.Pos
		for range 60 {
			p.Step(g.valley, physics.Input{Forward: 1, AttackShare: g.walkShare(), Haste: g.haste()})
		}
		return dist(p.Pos, at)
	}
	whole := walked()
	chill := func(until float64) {
		g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusSlow, Amount: creature.ChillPulse.Slow, Until: until, At: *clock}})
	}
	chill(101.5)
	if got := walked() / whole; math.Abs(got-0.75) > 0.02 || g.walkShare() != 0.75 {
		t.Errorf("chilled, the body walks %v of its way", got)
	}
	if w := g.stateWords(); len(w) != 1 || w[0] != "Slow 2" {
		t.Errorf("the words are %q", w)
	}
	if k := g.partsAt(100).keepers; len(k) != 1 || !k[0].slow {
		t.Errorf("round the body: %+v", k)
	}
	*clock = 101
	chill(102.5) // a new hit: the time starts again, no slower
	*clock = 102.49
	if g.walkShare() != 0.75 {
		t.Errorf("hit again: %v", g.walkShare())
	}
	*clock = 102.5
	if g.walkShare() != 0 || walked() != whole || len(g.stateWords()) != 0 {
		t.Errorf("at its end: %v, %q", g.walkShare(), g.stateWords())
	}
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusSlow, Amount: 0.75, Until: 110, At: 102.5}, proto.Status{Who: me, What: proto.StatusHaste, Amount: 1.2, Until: 110, At: 102.5}})
	if got := walked() / whole; math.Abs(got-0.9) > 0.02 {
		t.Errorf("chilled and hastened: %v", got)
	}
}

// A raised wall is a body's to meet and to stand on, from the game's own
// ticks, and gone when the server says so.
func TestARaisedThingStopsAndCarriesTheBody(t *testing.T) {
	g, _ := partGame()
	at := g.player.Pos
	for range 30 {
		g.tick(physics.Input{})
	}
	g.hear([]proto.Event{proto.Laid{ID: 5, Who: me, What: proto.LaidWall, Pos: [3]float64{at[0] + 2, at[1], at[2]}, Size: [3]float64{4, 2, 1}, From: 100, Until: 110}})
	for range 240 {
		g.tick(physics.Input{Forward: 1})
	}
	if x := g.player.Pos[0] - at[0]; x > 1.5 || x < 0.8 {
		t.Errorf("the body walked %.2f blocks toward a wall whose near side is 1.5 away", x)
	}
	if l := g.volleyAt(101).parts.laid; len(l) != 1 || l[0].up != 2 || l[0].pillar {
		t.Errorf("drawn: %+v", l)
	}
	g.hear([]proto.Event{proto.LaidGone{ID: 5}})
	for range 120 {
		g.tick(physics.Input{Forward: 1})
	}
	if x := g.player.Pos[0] - at[0]; x < 2 {
		t.Errorf("with the wall gone the body is at %.2f", x)
	}
	// One that comes up under the body carries it.
	at = g.player.Pos
	g.hear([]proto.Event{proto.Laid{ID: 6, Who: me, What: proto.LaidPillar, Pos: at, Size: [3]float64{3, 2.5, 3}, From: 100, Until: 110}})
	for range 120 {
		g.tick(physics.Input{})
	}
	if up := g.player.Pos[1] - at[1]; math.Abs(up-2.5) > 0.01 {
		t.Errorf("the pillar carried the body %.2f blocks up, want 2.5", up)
	}
}

// A move that goes up throws the body up.
func TestAMoveGoesUp(t *testing.T) {
	g, _ := partGame()
	for range 30 {
		g.tick(physics.Input{})
	}
	from, top := g.player.Pos[1], 0.0
	g.stepping = combat.MoveStep(&combat.Move{Blocks: 3, Seconds: 0.5, Up: 2}, 0)
	for range 120 {
		g.tick(physics.Input{})
		top = max(top, g.player.Pos[1]-from)
	}
	if math.Abs(top-2) > 0.1 {
		t.Errorf("a move 2 blocks up rose %.2f", top)
	}
}

// Every form of spot is taken and has its look; one that lacks what its
// form needs is not.
func TestEveryFormOfSpotShows(t *testing.T) {
	g, _ := partGame()
	at := [3]float64{ownX, 11, ownZ}
	s := func(id int, e proto.Spot) proto.Event {
		e.ID, e.At, e.From, e.Until = id, at, 100, 102
		return e
	}
	g.hear([]proto.Event{
		s(1, proto.Spot{Form: proto.Ring, Inner: 1, Radius: 5, Thick: 1}),
		s(2, proto.Spot{Form: proto.Strip, Length: 10, Width: 4, Thick: 2}),
		s(3, proto.Spot{Form: proto.Triangle, Points: [2][3]float64{{ownX + 5, 11, ownZ}, {ownX, 11, ownZ + 5}}}),
		s(4, proto.Spot{Form: proto.Sector, Radius: 4, Arc: 2, Patch: true, Follow: me + 1}),
		s(5, proto.Spot{Form: proto.Ring, Inner: 5, Radius: 5}),
		s(6, proto.Spot{Form: proto.Sector, Radius: 5}),
		s(7, proto.Spot{Form: proto.Triangle, Points: [2][3]float64{{math.NaN()}}}),
	})
	got := g.volleyAt(101).spots
	if len(got) != 4 {
		t.Fatalf("%d spots: %+v", len(got), got)
	}
	if back, front := waveFront(got[0]); back != 2 || front != 3 {
		t.Errorf("the ring's front runs from %v to %v half-way, want 2 to 3", back, front)
	}
	if back, front := waveFront(got[1]); back != 3 || front != 5 {
		t.Errorf("the strip's front runs from %v to %v half-way, want 3 to 5", back, front)
	}
	if got[2].form != proto.Triangle || got[2].points[0] != ([3]float64{ownX + 5, 11, ownZ}) {
		t.Errorf("the triangle: %+v", got[2])
	}
	if p := got[3]; !p.parry || p.arc != 1 || p.at != g.others[me+1].shown || p.yaw != 1 {
		t.Errorf("the parry: %+v", p)
	}
}

// A spot goes with its keeper, along its way, or to where the server says,
// and ends when it says.
func TestASpotGoesWhereTheServerSays(t *testing.T) {
	g, _ := partGame()
	at := [3]float64{ownX, 11, ownZ}
	g.hear([]proto.Event{
		proto.Spot{ID: 1, At: at, Radius: 2, From: 100, Until: 110, Follow: me},
		proto.Spot{ID: 2, At: at, Radius: 2, From: 100, Until: 110, Vel: [3]float64{2, 0, 0}},
		proto.Spot{ID: 3, At: at, Radius: 2, From: 100, Until: 110, Chase: 7},
	})
	got := g.volleyAt(101).spots
	if got[0].at != g.player.Pos || !atSame(got[1].at, [3]float64{ownX + 2, 11, ownZ}) || got[2].at != at {
		t.Errorf("after a second: %v, %v, %v", got[0].at, got[1].at, got[2].at)
	}
	to := [3]float64{ownX + 1, 11, ownZ + 1}
	g.hear([]proto.Event{proto.SpotMoved{ID: 3, Pos: to, Time: 101}, proto.SpotMoved{ID: 2, Pos: to, Time: 101}})
	half := g.volleyAt(101 + driftTime/2).spots
	if !atSame(half[2].at, [3]float64{ownX + 0.5, 11, ownZ + 0.5}) {
		t.Errorf("on its way it is at %v", half[2].at)
	}
	if got := g.volleyAt(103).spots; !atSame(got[2].at, to) || !atSame(got[1].at, to) {
		t.Errorf("they rest at %v and %v, want %v", got[2].at, got[1].at, to)
	}
	g.hear([]proto.Event{proto.SpotEnded{ID: 3, At: 104}})
	if n := len(g.volleyAt(103.9).spots); n != 3 {
		t.Errorf("%d spots before its end", n)
	}
	if n := len(g.volleyAt(104.1).spots); n != 2 || len(g.parts.drifts) != 1 {
		t.Errorf("%d spots after its end, %d drifts", n, len(g.parts.drifts))
	}
}

// A shot hops on, sticks in a creature and goes with it, flies home, and
// is gone in the hand.
func TestAShotTurnsSticksAndFliesHome(t *testing.T) {
	g, _ := partGame()
	from := [3]float64{ownX, 12, ownZ}
	g.things = map[int]*seen{9: {pos: [3]float64{ownX + 6, 11, ownZ}, kind: proto.Dummy}}
	g.hear([]proto.Event{proto.Shot{ID: 4, Who: me + 1, Family: progress.SwordShield, From: from, Dir: [3]float64{1, 0, 0}, Speed: 10, Range: 20, At: 100}})
	turn := [3]float64{ownX + 5, 12, ownZ}
	g.hear([]proto.Event{proto.ShotTurned{ID: 4, How: proto.ShotHops, Pos: turn, Dir: [3]float64{0, 0, 1}, Speed: 10, Range: 5, At: 100.5}})
	if s := g.volleyAt(100.7).shots; len(s) != 1 || !atSame(s[0].at, [3]float64{ownX + 5, 12, ownZ + 2}) || s[0].stuck {
		t.Fatalf("after the hop: %+v", s)
	}
	g.hear([]proto.Event{proto.ShotTurned{ID: 4, How: proto.ShotSticks, Thing: 9, Pos: turn, At: 100.8}})
	g.things[9].pos[2] += 2
	stuck := [3]float64{ownX + 6, 11 + physics.Height/2, ownZ + 2}
	if s := g.volleyAt(105).shots; len(s) != 1 || !s[0].stuck || !atSame(s[0].at, stuck) {
		t.Fatalf("stuck: %+v", s)
	}
	g.hear([]proto.Event{proto.ShotTurned{ID: 4, How: proto.ShotReturns, Pos: stuck, Dir: [3]float64{-1, 0, 0}, Speed: 10, Range: 20, At: 105}})
	home := g.others[me+1].shown
	home[1] += physics.Height / 2
	all := dist(stuck, home)
	if s := g.volleyAt(105.2).shots; len(s) != 1 || math.Abs(dist(s[0].at, home)-(all-2)) > 1e-6 {
		t.Fatalf("on its way home: %+v, %v from the hand", s, all)
	}
	if s := g.volleyAt(107).shots; len(s) != 0 || g.flights[4] == nil {
		t.Errorf("in the hand it still shows: %+v", s)
	}
	g.hear([]proto.Event{proto.ShotTurned{ID: 4, How: proto.ShotCaught, Pos: home, At: 106}})
	if len(g.flights) != 0 {
		t.Error("a caught shot is still kept")
	}
	// One whose time in the enemy is up is gone too.
	g.hear([]proto.Event{
		proto.Shot{ID: 5, Who: me, From: from, Dir: [3]float64{1, 0, 0}, Speed: 10, Range: 20, At: 107},
		proto.ShotTurned{ID: 5, How: proto.ShotSticks, Thing: 9, Pos: turn, At: 107.5}, proto.ShotEnded{ID: 5, Pos: turn}})
	if s := g.volleyAt(107.6).shots; len(s) != 0 {
		t.Errorf("its time up: %+v", s)
	}
}

// One of three thrown shots is stopped: its seed and its ground go, and the
// others stay.
func TestOneStoppedShotLeavesTheOthers(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := partGame()
	g.sees(proto.Thing{ID: 9, Kind: proto.DrownedGardener, Pos: [3]float64{ownX + 8, 11, ownZ}, Health: 10, Most: 10})
	ground := func(z float64) [3]float64 { return [3]float64{ownX, 11, ownZ + z} }
	for _, z := range []float64{-4, 0, 4} {
		g.hear([]proto.Event{proto.WindUp{ID: 9, Attack: proto.Splash, Form: proto.Circle, At: ground(z), Radius: 2, Start: 100, WindUp: 2, Lob: 14}})
	}
	if len(g.warnings) != 3 {
		t.Fatalf("%d warnings", len(g.warnings))
	}
	g.hear([]proto.Event{proto.LobStopped{Thing: 9, By: me, Back: true, Pos: [3]float64{ownX + 4, 13, ownZ}, Ground: ground(0), At: 101}})
	for i, w := range g.warnings {
		if w.t.Cancelled != (i == 1) {
			t.Errorf("warning %d: cancelled %v", i, w.t.Cancelled)
		}
	}
	if p := g.volleyAt(101.1).parts.puffs; len(p) != 1 || !p[0].back {
		t.Errorf("puffs: %+v", p)
	}
	if p := g.volleyAt(102).parts.puffs; len(p) != 0 || len(g.parts.puffs) != 0 {
		t.Errorf("puffs a second later: %+v", p)
	}
}

// The states of friends and creatures show while they hold, and go with
// whoever has them.
func TestTheStatesShow(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := partGame()
	g.sees(proto.Thing{ID: 9, Kind: proto.Sproutling, Pos: [3]float64{ownX + 8, 11, ownZ}, Health: 10, Most: 10})
	g.hear([]proto.Event{
		proto.Status{Who: me + 1, What: proto.StatusHidden, Until: 102, At: 100},
		proto.Status{Who: me, What: proto.StatusKeeps, Amount: 2, At: 100},
		proto.Status{Thing: 9, What: proto.StatusAsleep, Until: 103, At: 100},
		proto.Status{Thing: 77, What: proto.StatusAsleep, Until: 103, At: 100},
		proto.Status{Who: me, What: 99, Until: 103, At: 100},
	})
	p := g.volleyAt(101).parts
	if len(p.keepers) != 2 || len(p.minds) != 1 || !p.minds[0].asleep || g.keeps(me) != 2 || g.stateWords()[0] != "Caught 2" {
		t.Fatalf("shown: %+v", p)
	}
	g.hear([]proto.Event{proto.Status{Thing: 9, What: proto.StatusAsleep, At: 101}, proto.Status{Who: me, What: proto.StatusKeeps, At: 101}, proto.Gone{Who: me + 1}})
	if p := g.volleyAt(101).parts; len(p.keepers) != 0 || len(p.minds) != 0 || g.parts.keepers[me+1] != nil {
		t.Errorf("after: %+v", p)
	}
	g.hear([]proto.Event{proto.Laid{ID: 5, What: proto.LaidPillar, Pos: g.player.Pos, Size: [3]float64{3, 2, 3}, From: 101, Until: 109}, proto.Entered{World: proto.Land, At: g.player.Pos}})
	if len(g.parts.laid)+len(g.parts.keepers)+len(g.parts.things) != 0 {
		t.Errorf("another world keeps %+v", g.parts)
	}
}

// Until their features are built, this game shows nothing of the messages and
// the states of protocol 37, on the land and with its boss bar.
func TestTheEventsOfProtocolThirtySevenShowNothingYet(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := partGame()
	g.sees(proto.Thing{ID: 9, Kind: proto.AcornSlinger, Pos: [3]float64{ownX + 8, 11, ownZ}, Health: 10, Most: 10})
	g.hear([]proto.Event{proto.Status{Thing: 9, What: proto.StatusSpots, Until: 102, At: 100}})
	pos, vitals, mood := g.player.Pos, g.vitals.health, g.things[9].beast.mood
	g.hear([]proto.Event{
		proto.Status{Thing: 9, What: proto.StatusAlert, Amount: 1, Until: 102, At: 100},
		proto.Status{Thing: 9, What: proto.StatusEvading, Until: 109, At: 100},
		proto.Status{Who: me, What: proto.StatusDrinks, Until: 103, At: 100},
		proto.Status{Who: me + 1, What: proto.StatusDrinks, Until: 103, At: 100},
		proto.Potions{Charges: 3, Most: 4, Next: 101, From: 100, Until: 103},
		proto.Potions{Refused: proto.DrinkWhys},
		proto.Orb{ID: 1, Source: proto.OrbNotch, Thing: 9, Pos: [3]float64{ownX, 11, ownZ}, From: 100, Until: 130},
		proto.OrbGone{ID: 1, Why: proto.OrbCharge, At: 101},
		proto.OrbGone{ID: 77, Why: -1},
		proto.Arena{Boss: 9, At: g.player.Pos, Radius: 1, From: 100, Inside: []int{me}},
		proto.Arena{Boss: 9, At: g.player.Pos, Radius: -1, Until: 101},
		proto.Boss{ID: 9, Kind: proto.AcornSlinger, Phase: proto.PhaseThorns, Health: 5},
	})
	p := g.volleyAt(101).parts
	if len(p.keepers)+len(p.minds)+len(g.stateWords()) != 0 || g.player.Pos != pos || g.vitals.health != vitals {
		t.Errorf("shown: %+v, at %v with %d health", p, g.player.Pos, g.vitals.health)
	}
	if b, _ := g.bossNow(); b != nil || g.things[9].health != 10 || g.things[9].beast.mood != mood {
		t.Errorf("a boss bar %+v, %d health, the mood %+v", b, g.things[9].health, g.things[9].beast.mood)
	}
}

// A raised thing and the stars show where they will come while they are
// aimed, the third star with its triangle; and the blow names the place.
func TestTheAimedPartsShow(t *testing.T) {
	g, _ := partGame()
	wall := &combat.Skill{Raise: &combat.Raise{Ahead: 2, Width: 4, Depth: 1, Height: 2, Seconds: 3}}
	if got := g.aimedParts(wall, 2); len(got) != 1 || got[0].width != 4 || got[0].length != 1 || !atSame(got[0].at, [3]float64{g.player.Pos[0] + 1.5, 11, g.player.Pos[2]}) {
		t.Errorf("the wall ahead: %+v", got)
	}
	stars := &combat.Skill{Stars: &combat.Stars{Range: 10, Apart: 8, Seconds: 8}}
	if got := g.aimedParts(stars, 3); len(got) != 1 {
		t.Errorf("the first star: %+v", got)
	}
	for i := range 2 {
		g.hear([]proto.Event{proto.Spot{ID: 20 + i, Who: me, Family: g.inHand(), Skill: 3, At: [3]float64{ownX + 4*float64(i), 11, ownZ + 3}, Radius: starSize, From: 100, Until: 108}})
	}
	if got := g.aimedParts(stars, 3); len(got) != 2 || got[1].form != proto.Triangle || got[1].at != ([3]float64{ownX, 11, ownZ + 3}) || got[1].points[1] != got[0].at {
		t.Errorf("the third star: %+v", got)
	}
}
