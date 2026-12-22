package server

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// fightHeard gives what a player was told of creatures' moves and attacks.
func fightHeard(s *Server, who int) (out []proto.Event) {
	for _, e := range s.Events(who) {
		switch e.(type) {
		case proto.WindUp, proto.Landed, proto.Opened, proto.Closed, proto.Cancelled,
			proto.PlayerHurt, proto.Dodged, proto.Hurt, proto.Vanished, proto.Downed:
			out = append(out, e)
		}
	}
	return out
}

// lone starts a run for n players and leaves one creature of the first
// wave, at a place, in its spawn cue. The players stand where they are.
func lone(t *testing.T, n int, at [3]float64) (*Server, []int, *thing) {
	t.Helper()
	s, who := sparGrounds(t, n)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	r := s.spar
	keep := r.foes[0]
	for _, o := range r.foes[1:] {
		s.removeThing(o)
	}
	r.foes = []*thing{keep}
	keep.pos = at
	for _, w := range who {
		s.Events(w)
	}
	return s, who, keep
}

// untilWindUp lets time pass until a creature starts an attack, and gives
// its WindUp.
func untilWindUp(t *testing.T, s *Server, who int, id int) proto.WindUp {
	t.Helper()
	for i := 0; i < 400; i++ {
		s.Tick(0.05)
		for _, e := range s.Events(who) {
			if w, ok := e.(proto.WindUp); ok && w.ID == id {
				return w
			}
		}
	}
	t.Fatal("the creature never attacked")
	return proto.WindUp{}
}

func TestACreatureKeepsItsTarget(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := s.players[who[0]-1], s.players[who[1]-1]
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	foe := s.spar.foes[0]
	foe.pos = [3]float64{proto.SparX, groundsFloor, proto.SparZ}
	stand := func(p *player, d float64) {
		s.Handle(p.number, proto.Moved{Pos: [3]float64{proto.SparX + d, groundsFloor, proto.SparZ}})
	}
	stand(ann, 6)
	stand(bob, -7)
	s.look(foe)
	if foe.brain.target != ann {
		t.Fatal("the creature did not pick the nearest player")
	}
	// Bob 1.5 nearer than Ann, a second later: not enough.
	s.now++
	stand(bob, -4.5)
	s.look(foe)
	if foe.brain.target != ann {
		t.Error("the creature switched for a player less than 2 blocks nearer")
	}
	// Bob 2.1 nearer, but it looked less than a second ago.
	stand(bob, -3.9)
	s.now += recheck - 0.01
	s.look(foe)
	if foe.brain.target != ann {
		t.Error("the creature looked again within a second")
	}
	s.now += 0.01
	s.look(foe)
	if foe.brain.target != bob {
		t.Error("the creature kept a player 2 blocks farther than another")
	}
	// Bob down: at once back to Ann; nobody up: no target.
	s.harm(bob, foe, playerMost, s.now)
	s.look(foe)
	if foe.brain.target != ann {
		t.Error("the creature kept a downed target")
	}
	s.harm(ann, foe, playerMost, s.now)
	s.look(foe)
	if foe.brain.target != nil {
		t.Error("the creature has a target with everyone down")
	}
}

func TestCreaturesMoveWithinBounds(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 4)
	settled := func(f *thing) bool {
		b := f.brain
		return b.attack == nil && s.now >= b.ready-manners[f.kind].attack.Cooldown+0.5
	}
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner+sparCue)
	// The players run round the stone outside the sand, each its own way.
	for step := 0; step < 400; step++ {
		for i, w := range who {
			a := float64(step)*0.02 + float64(i)*math.Pi/2
			if i%2 == 1 {
				a = -a
			}
			s.Handle(w, proto.Moved{Pos: [3]float64{proto.SparX + 15*math.Cos(a), groundsFloor, proto.SparZ + 15*math.Sin(a)}})
		}
		before := map[*thing][3]float64{}
		for _, f := range s.spar.foes {
			if f.brain.attack == nil {
				before[f] = f.pos
			}
		}
		s.Tick(0.05)
		for i, f := range s.spar.foes {
			if d := math.Hypot(f.pos[0]-proto.SparX, f.pos[2]-proto.SparZ); d > sparKeep+1e-9 {
				t.Fatalf("a creature left the sand: %v from the middle", d)
			}
			if was, ok := before[f]; ok && f.brain.attack == nil {
				if d := flat(was, f.pos); d > manners[f.kind].speed*0.05+1e-9 && d < 1 {
					t.Fatalf("a creature moved %v in a tick", d)
				}
			}
			for _, g := range s.spar.foes[i+1:] {
				// An attack travels where it was aimed: two Sproutlings that
				// leap at one player land together. Between attacks, once they
				// have had a moment to step apart, creatures keep apart.
				if settled(f) && settled(g) && flat(f.pos, g.pos) < 1.0 {
					t.Fatalf("two creatures stand in each other at %v and %v", f.pos, g.pos)
				}
			}
		}
	}
}

func TestACreatureMakesRoomForAWatcher(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 2, [3]float64{proto.SparX + 10, groundsFloor, proto.SparZ})
	ann, bob := who[0], who[1]
	// Bob leaves the run but stays in the grounds to watch. Ann remains the
	// creature's target, with Bob standing between them.
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	s.Handle(ann, proto.Moved{Pos: [3]float64{proto.SparX, groundsFloor, proto.SparZ}})
	s.Handle(bob, proto.Moved{Pos: [3]float64{proto.SparX + 7, groundsFloor, proto.SparZ}})
	gap := foe.girth + physics.HalfWidth
	for i := 0; i < 30; i++ {
		s.Tick(0.05)
		if d := flat(foe.pos, s.players[bob-1].pos); d < gap-1e-9 {
			t.Fatalf("the creature walked into a watcher: their middles are %v apart, want at least %v", d, gap)
		}
	}
}

func TestACinderhoundCircles(t *testing.T) {
	t.Parallel()
	ring := [3]float64{proto.SparX, groundsFloor, proto.SparZ}
	s, who, hound := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ + 10})
	hound.kind = proto.Cinderhound
	s.Handle(who[0], proto.Moved{Pos: ring})
	w := untilWindUp(t, s, who[0], hound.id)
	if w.Attack != proto.EmberLunge || w.Form != proto.Strip || w.Length != 6 || w.Width != 1.5 {
		t.Fatalf("the hound's attack: %+v", w)
	}
	// After the attack, while its cooldown runs, it keeps 5 to 7 blocks
	// away once it has got there.
	a := creature.EmberLunge
	passTo(s, w.Start+a.RecoverEnd+1.5)
	for s.now < w.Start+a.RecoverEnd+a.Cooldown-0.05 {
		s.Tick(0.05)
		if d := flat(hound.pos, ring); d < houndNear-1e-6 || d > houndFar+1e-6 {
			t.Fatalf("the hound waits %v from its target", d)
		}
	}
}

func TestAnAttackTimeline(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX + 2, groundsFloor, proto.SparZ - 1})
	ann := who[0]
	at := ringSpot(0)
	start := sparBanner + sparCue
	passTo(s, start)
	got := fightHeard(s, ann)
	if len(got) != 1 {
		t.Fatalf("at the start of the fight: %v", got)
	}
	w := got[0].(proto.WindUp)
	a := creature.SeedlingHop
	face := math.Atan2(at[2]-foe.brain.from[2], at[0]-foe.brain.from[0])
	want := proto.WindUp{ID: foe.id, Attack: proto.SeedlingHop, Form: proto.Circle, At: at, Facing: face, Radius: 1.5, Start: w.Start, WindUp: a.WindUp}
	if w != want || w.Start > start+0.05 || w.Start < start {
		t.Fatalf("the wind-up: %+v, want %+v", w, want)
	}
	passTo(s, w.Start+a.WindUp)
	got = fightHeard(s, ann)
	hit := w.Start + a.WindUp
	wantHit := []proto.Event{
		proto.Landed{ID: foe.id, At: hit},
		proto.PlayerHurt{Who: ann, By: foe.id, Harm: 8, Health: playerMost - 8, At: hit},
		proto.Opened{ID: foe.id, At: hit, Until: w.Start + a.OpenEnd},
	}
	if !reflect.DeepEqual(got, wantHit) {
		t.Fatalf("the hit: %v, want %v", got, wantHit)
	}
	// It landed on the middle of its circle.
	if flat(foe.pos, at) > 1e-9 {
		t.Errorf("the hop landed at %v, not %v", foe.pos, at)
	}
	passTo(s, w.Start+a.OpenEnd)
	if got := fightHeard(s, ann); len(got) != 1 || got[0] != (proto.Closed{ID: foe.id, At: w.Start + a.OpenEnd}) {
		t.Fatalf("the end of the open time: %v", got)
	}
	// The next wind-up waits for the recovery and the cooldown.
	next := untilWindUp(t, s, ann, foe.id)
	if ready := w.Start + a.RecoverEnd + a.Cooldown; next.Start < ready || next.Start > ready+0.05+1e-9 {
		t.Errorf("the next wind-up starts at %v; the cooldown is over at %v", next.Start, ready)
	}
}

func TestHitsAndCleanDodges(t *testing.T) {
	t.Parallel()
	// Each case: where Ann goes after the wind-up starts, as Moved
	// reports. Bob is the target and stays; Ann starts in or out.
	out := [3]float64{3, 0, 0} // from the middle of the circle: out of it
	in := [3]float64{0.5, 0, 0}
	for _, c := range []struct {
		name       string
		start      [3]float64
		moves      [][3]float64
		hurt, dodg bool
	}{
		{"stays in", in, nil, true, false},
		{"rolls out, one report", in, [][3]float64{out}, false, true},
		{"rolls out, two reports", in, [][3]float64{out, out}, false, true},
		{"out and back in", in, [][3]float64{out, in}, false, true},
		{"was out, walks in", out, [][3]float64{in, in}, true, false},
		{"was out, one report in", out, [][3]float64{in}, false, false},
		{"stays out", out, nil, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, who, foe := lone(t, 2, [3]float64{proto.SparX + 4, groundsFloor, proto.SparZ - 1})
			ann, bob := who[0], who[1]
			mid := ringSpot(1) // Bob's place
			off := func(o [3]float64) [3]float64 { return [3]float64{mid[0] + o[0], mid[1], mid[2] + o[2]} }
			s.Handle(ann, proto.Moved{Pos: off(c.start)})
			s.Handle(ann, proto.Moved{Pos: off(c.start)})
			// Bob is nearer the creature than Ann wherever she starts.
			s.Handle(bob, proto.Moved{Pos: mid})
			foe.pos = [3]float64{mid[0], mid[1], mid[2] + 4}
			w := untilWindUp(t, s, ann, foe.id)
			if w.At != mid {
				t.Fatalf("the circle is at %v, not on Bob at %v", w.At, mid)
			}
			for _, m := range c.moves {
				s.Handle(ann, proto.Moved{Pos: off(m)})
			}
			passTo(s, w.Start+w.WindUp)
			hurt, dodged := false, 0
			for _, e := range fightHeard(s, ann) {
				switch e := e.(type) {
				case proto.PlayerHurt:
					hurt = hurt || e.Who == ann
				case proto.Dodged:
					if e.Who == ann {
						dodged = e.Count
						if e.ID != foe.id || e.At != w.Start+w.WindUp {
							t.Errorf("the dodge: %+v", e)
						}
					}
				}
			}
			if hurt != c.hurt || (dodged == 1) != c.dodg {
				t.Errorf("hurt %v, dodges %d", hurt, dodged)
			}
			if s.players[ann-1].dodges != dodged {
				t.Errorf("she has %d dodges, told %d", s.players[ann-1].dodges, dodged)
			}
		})
	}
}

func TestAHitInAWindUpDoesNotCancelIt(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX + 0.5, groundsFloor, proto.SparZ - 1})
	ann := who[0]
	w := untilWindUp(t, s, ann, foe.id)
	// A swing that lands in the wind-up hurts, and the attack goes on.
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Handle(ann, proto.Strike{Skill: 0, Yaw: 0})
	if pose.Slash.HitTime() >= w.WindUp {
		t.Fatal("a swing is too slow for this test")
	}
	passTo(s, w.Start+w.WindUp)
	var landed, hurt, cancelled bool
	for _, e := range fightHeard(s, ann) {
		switch e.(type) {
		case proto.Landed:
			landed = true
		case proto.Hurt:
			hurt = true
		case proto.Cancelled:
			cancelled = true
		}
	}
	if !hurt || !landed || cancelled {
		t.Fatalf("a hit in the wind-up: hurt %v, landed %v, cancelled %v", hurt, landed, cancelled)
	}
	// Defeated in its next wind-up, it stops: Cancelled, then gone.
	w = untilWindUp(t, s, ann, foe.id)
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Handle(ann, proto.Strike{Skill: 1, Yaw: 0})
	lands := s.players[ann-1].blows[0].lands
	passTo(s, w.Start+w.WindUp+0.5)
	got := fightHeard(s, ann)
	want := []proto.Event{
		proto.Hurt{ID: foe.id, By: ann, Harm: 10, Health: 0},
		proto.Cancelled{ID: foe.id, At: lands},
		proto.Vanished{ID: foe.id, At: lands, Fade: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("defeated in the wind-up: %v, want %v", got, want)
	}
}

func TestAShellTakesNoHarm(t *testing.T) {
	t.Parallel()
	b := &brain{attack: creature.BrambleRoll, start: 10}
	for at, want := range map[float64]bool{9.9: false, 10: true, 10.5: true, 11: true, 11.1: false} {
		if b.shelled(at) != want {
			t.Errorf("a blow at %v: shelled %v", at, !want)
		}
	}
	if (&brain{attack: creature.SeedlingHop, start: 10}).shelled(10.5) || (*brain)(nil).shelled(0) {
		t.Error("a creature with no shell bounced a blow")
	}
}

func TestEmbers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ dodges, waves, want int }{
		{0, 3, 1}, {3, 3, 1}, {4, 3, 2}, {7, 3, 2}, {8, 3, 3}, {20, 3, 3},
		{4, 4, 1}, {5, 4, 2}, {9, 4, 2}, {10, 4, 3},
	} {
		if got := emberCount(c.dodges, c.waves); got != c.want {
			t.Errorf("%d dodges in %d waves: %d embers, want %d", c.dodges, c.waves, got, c.want)
		}
	}
	// At the end screen each player in the run hears what each earned.
	s, who := sparGrounds(t, 2)
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	for s.spar.phase != proto.SparWon {
		if s.spar.phase == proto.SparFight {
			freeze(s)
			beatWave(t, s, who[0])
			continue
		}
		passTo(s, s.spar.until)
	}
	s.players[who[0]-1].dodges, s.players[who[1]-1].dodges = 4, 9
	s.Events(who[1])
	passTo(s, s.spar.until)
	var got []proto.Embers
	for _, e := range s.Events(who[1]) {
		if e, ok := e.(proto.Embers); ok {
			got = append(got, e)
		}
	}
	want := []proto.Embers{{Who: who[0], Dodges: 4, Embers: 2}, {Who: who[1], Dodges: 9, Embers: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("embers: %v, want %v", got, want)
	}
	// Again starts the count from nothing.
	s.Handle(who[0], proto.Spar{Act: proto.SparAgain})
	if s.players[who[1]-1].dodges != 0 {
		t.Error("dodges were kept into a new run")
	}
}

func TestCreaturesWaitAfterAllAreDown(t *testing.T) {
	t.Parallel()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX + 4, groundsFloor, proto.SparZ - 1})
	ann := who[0]
	at := s.now
	s.harm(s.players[ann-1], foe, playerMost, at)
	calm := at + downTime + calmTime
	if !near(s.spar.calm, calm) {
		t.Fatalf("the creatures wait until %v", s.spar.calm)
	}
	still := foe.pos
	for s.now < calm-0.05 {
		s.Tick(0.05)
		for _, e := range s.Events(ann) {
			switch e.(type) {
			case proto.WindUp, proto.ThingMoved:
				t.Fatalf("at %v, before the creatures may go on: %v", s.now, e)
			}
		}
	}
	if foe.pos != still {
		t.Error("the creature moved while it waited")
	}
	w := untilWindUp(t, s, ann, foe.id)
	if w.Start < calm {
		t.Errorf("it attacked at %v, before %v", w.Start, calm)
	}
}

// A run is the same each time for the same moves of the players.
func TestARunIsTheSameEachTime(t *testing.T) {
	t.Parallel()
	play := func() []proto.Event {
		s, who := sparGrounds(t, 2)
		s.Handle(who[0], proto.Spar{Act: proto.SparStart})
		var all []proto.Event
		for step := 0; step < 300; step++ {
			a := float64(step) * 0.05
			s.Handle(who[0], proto.Moved{Pos: [3]float64{proto.SparX + 4*math.Cos(a), groundsFloor, proto.SparZ + 4*math.Sin(a)}})
			if step%20 == 0 {
				s.Handle(who[1], proto.Strike{Skill: 0, Yaw: a})
			}
			s.Tick(0.05)
			all = append(all, s.Events(who[1])...)
		}
		return all
	}
	a, b := play(), play()
	if len(a) < 50 || !reflect.DeepEqual(a, b) {
		t.Errorf("two runs differ, or nothing happened (%d events)", len(a))
	}
}

// The ground of a lunge is a strip that runs from the hound to its target.
func TestALungeStripRunsToTheTarget(t *testing.T) {
	t.Parallel()
	s, who, hound := lone(t, 1, [3]float64{proto.SparX + 5, groundsFloor, proto.SparZ - 1})
	hound.kind = proto.Cinderhound
	w := untilWindUp(t, s, who[0], hound.id)
	area := combat.Area{Form: w.Form, At: w.At, Length: w.Length, Width: w.Width, Facing: w.Facing}
	if !area.Inside(s.players[who[0]-1].pos, 0) {
		t.Errorf("the strip %+v does not reach the target at %v", area, s.players[who[0]-1].pos)
	}
}
