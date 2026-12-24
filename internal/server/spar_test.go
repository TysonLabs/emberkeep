package server

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

var sparNames = []string{"Ann", "Bob", "Cat", "Dan"}

// ringSpot is where the i-th player of a test stands: in the ring.
func ringSpot(i int) [3]float64 {
	return [3]float64{proto.SparX - 1.5 + float64(i), groundsFloor, proto.SparZ - 1}
}

// toGrounds takes a player who is here to the training grounds and stands
// them at a place there.
func toGrounds(s *Server, who int, at [3]float64) {
	atHearth(s, who)
	s.Handle(who, proto.Travel{To: proto.Grounds})
	s.Handle(who, proto.Moved{Pos: at, Yaw: math.Pi / 2})
}

// sparGrounds gives a server with n players in the training grounds, each
// in the ring with the weapon out, and nothing left to hear.
func sparGrounds(t *testing.T, n int) (*Server, []int) {
	t.Helper()
	s := newServer(t, 4)
	var who []int
	for i := 0; i < n; i++ {
		// No copy of the world, as join makes: nothing here asks for it, and
		// it is most of the time of a short fight.
		w, err := s.Join(hello(sparNames[i]))
		if err != nil {
			t.Fatal(err)
		}
		toGrounds(s, w, ringSpot(i))
		s.Handle(w, proto.Stance{Fighting: true})
		who = append(who, w)
	}
	for _, w := range who {
		s.Events(w)
	}
	return s, who
}

// sparHeard gives what a player was told of a run and the things in it.
func sparHeard(s *Server, who int) (out []proto.Event) {
	for _, e := range s.Events(who) {
		switch e.(type) {
		case proto.SparState, proto.Thing, proto.Hurt, proto.Vanished, proto.ThingMoved,
			proto.PlayerHurt, proto.Downed, proto.Up, proto.Vitals:
			out = append(out, e)
		}
	}
	return out
}

// states gives the SparStates among events.
func states(events []proto.Event) (out []proto.SparState) {
	for _, e := range events {
		if st, ok := e.(proto.SparState); ok {
			out = append(out, st)
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func sameState(a, b proto.SparState) bool {
	return a.Run == b.Run && a.Phase == b.Phase && a.Wave == b.Wave && a.Waves == b.Waves && near(a.From, b.From) && near(a.Until, b.Until)
}

// pass lets time go by in small ticks, as a host does.
func pass(s *Server, secs float64) {
	for secs > 1e-12 {
		dt := min(0.05, secs)
		s.Tick(dt)
		secs -= dt
	}
}

// passTo lets time go by until just after a moment.
func passTo(s *Server, at float64) { pass(s, at-s.now+1e-6) }

// freeze takes the minds out of the creatures of the wave, so that they
// stand still and never attack: for a test of what players do.
func freeze(s *Server) {
	for _, t := range s.spar.foes {
		t.brain = nil
	}
}

// thingOf gives the thing with an ID, or nil.
func thingOf(s *Server, id int) *thing {
	for _, t := range s.things {
		if t.id == id {
			return t
		}
	}
	return nil
}

// beat has a player swing at a creature until it is defeated, from 2
// blocks on its -X side. It gives the moment of the last blow.
func beat(t *testing.T, s *Server, who, id int) float64 {
	t.Helper()
	var last float64
	for i := 0; i < 20; i++ {
		it := thingOf(s, id)
		if it == nil {
			return last
		}
		p := s.players[who-1]
		s.Handle(who, proto.Moved{Pos: [3]float64{it.pos[0] - 2, it.pos[1], it.pos[2]}, Yaw: 0})
		s.Handle(who, proto.Strike{Skill: 0, Yaw: 0})
		if len(p.blows) > 0 {
			last = p.blows[len(p.blows)-1].lands
		}
		pass(s, pose.Slash.Length())
	}
	t.Fatalf("creature %d was not beaten", id)
	return 0
}

// beatWave defeats every creature of the wave, and gives the moment of the
// last blow.
func beatWave(t *testing.T, s *Server, who int) float64 {
	t.Helper()
	var at float64
	for len(s.spar.foes) > 0 {
		at = beat(t, s, who, s.spar.foes[0].id)
	}
	return at
}

func TestASparStartsOnlyInTheRing(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	// Out of the ring, nothing starts.
	s.Handle(ann, proto.Moved{Pos: [3]float64{proto.SparX + proto.SparReach + 0.1, groundsFloor, proto.SparZ}})
	for _, act := range []int{proto.SparStart, proto.SparAgain, proto.SparLeave, 0, 9} {
		s.Handle(ann, proto.Spar{Act: act})
	}
	if s.spar != nil || len(states(s.Events(ann))) != 0 {
		t.Fatal("a run started from outside the ring")
	}
	// Nor on the land, wherever the player stands.
	bob := join(t, s, "Bob")
	s.Handle(bob.who, proto.Moved{Pos: [3]float64{proto.SparX, groundsFloor, proto.SparZ}})
	s.Handle(bob.who, proto.Spar{Act: proto.SparStart})
	if s.spar != nil {
		t.Fatal("a run started from the land")
	}
	// In the ring it starts, and only once.
	s.Handle(ann, proto.Moved{Pos: [3]float64{proto.SparX, groundsFloor, proto.SparZ + proto.SparReach - 0.1}})
	s.Tick(0.5)
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	s.Handle(ann, proto.Spar{Act: proto.SparAgain}) // not on the end screen
	got := states(s.Events(ann))
	if len(got) != 1 || !sameState(got[0], proto.SparState{Run: 1, Phase: proto.SparBanner, Wave: 1, Waves: 3, From: 0.5, Until: 0.5 + sparBanner}) {
		t.Fatalf("the start: %v", got)
	}
	// Bob, on the land, is not in it and hears nothing of it.
	if s.sparring(s.players[bob.who-1]) || len(sparHeard(s, bob.who)) != 0 {
		t.Error("a player on the land is in the run or heard of it")
	}
}

func TestTheTimelineOfARun(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	s.Tick(1)
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	got := sparHeard(s, ann)
	// The target goes at once, she is whole, and the "Wave 1" banner shows.
	want := []proto.Event{
		proto.Vanished{ID: s.dummy.id, At: 1},
		proto.Vitals{Who: ann, Health: playerMost, Most: playerMost},
	}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("the start: %v", got)
	}
	expect := func(what string, got []proto.Event, want ...proto.SparState) {
		t.Helper()
		st := states(got)
		if len(st) != len(want) {
			t.Fatalf("%s: %v, want %v", what, st, want)
		}
		for i := range want {
			if !sameState(st[i], want[i]) {
				t.Fatalf("%s: %+v, want %+v", what, st[i], want[i])
			}
		}
	}
	st := func(phase, wave int, from, until float64) proto.SparState {
		return proto.SparState{Run: 1, Phase: phase, Wave: wave, Waves: 3, From: from, Until: until}
	}
	// The banner, then the spawn cue: two Sproutlings at NE and NW,
	// facing the middle, with the cue's start.
	passTo(s, 1+sparBanner)
	got = sparHeard(s, ann)
	expect("after the banner", got, st(proto.SparSpawn, 1, 1+sparBanner, 1+sparBanner+sparCue))
	var sprouts []proto.Thing
	for _, e := range got {
		if th, ok := e.(proto.Thing); ok {
			sprouts = append(sprouts, th)
		}
	}
	if len(sprouts) != 2 {
		t.Fatalf("wave 1 brought %v", sprouts)
	}
	for i, off := range [][2]float64{{7, 7}, {-7, 7}} {
		th := sprouts[i]
		at := [3]float64{proto.SparX + off[0], groundsFloor, proto.SparZ + off[1]}
		face := math.Atan2(-off[1], -off[0])
		if th.Kind != proto.Sproutling || th.Pos != at || !near(th.Yaw, face) || th.Health != 20 || th.Most != 20 || !near(th.Since, 1+sparBanner) {
			t.Errorf("Sproutling %d: %+v", i+1, th)
		}
	}
	passTo(s, 1+sparBanner+sparCue)
	expect("after the cue", sparHeard(s, ann), st(proto.SparFight, 1, 1+sparBanner+sparCue, 0))

	// The last defeat clears the wave; the times run from its blow.
	last := beatWave(t, s, ann)
	got = sparHeard(s, ann)
	expect("the clear", got, st(proto.SparClear, 1, last, last+sparClear))
	if !near(sparClear, 4.14) || !near(sparBanner, 2.44) || !near(sparWon, 2.84) || !near(sparRest, 1.3) {
		t.Errorf("the clear is %v s and a banner %v s", sparClear, sparBanner)
	}
	s.Handle(ann, proto.Moved{Pos: ringSpot(0)}) // back in the ring, far from every point
	passTo(s, last+sparClear)
	expect("wave 2", sparHeard(s, ann), st(proto.SparBanner, 2, last+sparClear, last+sparClear+sparBanner))
	passTo(s, last+sparClear+sparBanner)
	got = sparHeard(s, ann)
	expect("wave 2 spawn", got, st(proto.SparSpawn, 2, last+sparClear+sparBanner, last+sparClear+sparBanner+sparCue))
	if len(s.spar.foes) != 1 || s.spar.foes[0].kind != proto.Cinderhound || s.spar.foes[0].pos != [3]float64{proto.SparX, groundsFloor, proto.SparZ + 10} {
		t.Fatalf("wave 2 is %+v", s.spar.foes)
	}
	if !near(last+sparClear+sparBanner+sparCue-last, 7.18) {
		t.Errorf("from the last defeat to the next wave being active is not 7.18 s")
	}
	passTo(s, s.spar.until)
	expect("wave 2 fight", sparHeard(s, ann), st(proto.SparFight, 2, s.spar.from, 0))

	last = beatWave(t, s, ann)
	sparHeard(s, ann)
	passTo(s, last+sparClear+sparBanner+sparCue)
	got = sparHeard(s, ann)
	if st := states(got); len(st) != 3 || st[2].Wave != 3 || st[2].Phase != proto.SparFight {
		t.Fatalf("wave 3: %v", st)
	}
	if n := len(s.spar.foes); n != 3 {
		t.Fatalf("wave 3 has %d creatures", n)
	}

	// The last wave won: "You did it!", then the end screen, which stays.
	last = beatWave(t, s, ann)
	expect("won", sparHeard(s, ann), st(proto.SparWon, 3, last, last+sparWon))
	passTo(s, last+sparWon)
	expect("done", sparHeard(s, ann), st(proto.SparDone, 3, last+sparWon, 0))
	pass(s, 10)
	if got := sparHeard(s, ann); len(got) != 0 || s.spar.phase != proto.SparDone {
		t.Errorf("the end screen moved on: %v", got)
	}
}

func TestADefeatedCreatureFades(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann := who[0]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	foe := s.spar.foes[0]
	sparHeard(s, ann)
	// During the cue a blow takes nothing.
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Handle(ann, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, pose.Slash.HitTime()+0.01)
	if foe.health != foe.most {
		t.Fatalf("a creature in its cue was hurt to %d", foe.health)
	}
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	sparHeard(s, ann)
	// A player who is not in the run cannot hurt it.
	cat := join(t, s, "Cat")
	toGrounds(s, cat.who, [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]})
	s.Handle(cat.who, proto.Stance{Fighting: true})
	s.Handle(cat.who, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, pose.Slash.Length())
	if foe.health != foe.most {
		t.Fatalf("a player out of the run hurt a creature to %d", foe.health)
	}
	sparHeard(s, ann)
	// Two swings: hurt, then hurt to nothing and gone with a fade.
	last := beat(t, s, ann, foe.id)
	got := sparHeard(s, ann)
	want := []proto.Event{
		proto.Hurt{ID: foe.id, By: ann, Harm: 10, Health: 10},
		proto.Hurt{ID: foe.id, By: ann, Harm: 10, Health: 0},
		proto.Vanished{ID: foe.id, At: last, Fade: true},
	}
	if len(got) != len(want) {
		t.Fatalf("beating a Sproutling: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d: %v, want %v", i, got[i], want[i])
		}
	}
	if thingOf(s, foe.id) != nil || s.spar.phase != proto.SparFight {
		t.Error("a defeated creature is still there, or the wave is over with one left")
	}
}

func TestABlowAfterTheSpawnCueLandsInTheFight(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	foe := s.spar.foes[0]
	p := s.players[ann-1]
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	// Start a lethal slam late in the cue. Its planned landing is after
	// the cue, but the same Tick first notices both the landing and the
	// phase boundary.
	start := s.spar.until - pose.Slam.HitTime() + 0.01
	passTo(s, start)
	s.Handle(ann, proto.Strike{Skill: 1, Yaw: 0})
	if len(p.blows) != 1 || p.blows[0].lands <= s.spar.until {
		t.Fatalf("the slam lands at %v, cue ends at %v", p.blows[0].lands, s.spar.until)
	}
	sparHeard(s, ann)
	s.Tick(p.blows[0].lands - s.now + 0.01)
	got := sparHeard(s, ann)
	if len(got) < 2 {
		t.Fatalf("after the cue and slam: %v", got)
	}
	st, ok := got[0].(proto.SparState)
	if !ok || st.Phase != proto.SparFight {
		t.Fatalf("the blow was resolved before the fight began: %v", got)
	}
	if hurt, ok := got[1].(proto.Hurt); !ok || hurt.ID != foe.id || hurt.Health != 0 {
		t.Fatalf("the slam after the cue did not defeat the creature: %v", got)
	}
}

func TestWavesGrowWithPlayers(t *testing.T) {
	t.Parallel()
	count := func(w []arrival, kind int) (n int) {
		for _, a := range w {
			if a.kind == kind {
				n++
			}
		}
		return n
	}
	for players, want := range map[int][3]int{1: {2, 0, 2}, 2: {3, 0, 3}, 3: {4, 0, 4}, 4: {4, 0, 4}} {
		for n := 1; n <= 3; n++ {
			w := wave(n, players)
			hounds := map[int]int{1: 0, 2: 1, 3: 1}[n]
			if count(w, proto.Sproutling) != want[n-1] || count(w, proto.Cinderhound) != hounds || len(w) != want[n-1]+hounds {
				t.Errorf("%d players, wave %d: %v", players, n, w)
			}
		}
		if w := wave(4, players); len(w) != 1 || w[0] != (arrival{proto.Brambleback, pointN}) {
			t.Errorf("%d players, the bonus wave: %v", players, w)
		}
	}
	// In a run, four players meet four Sproutlings, each in its own place.
	s, who := sparGrounds(t, 4)
	s.Handle(who[2], proto.Spar{Act: proto.SparStart})
	if len(s.spar.players) != 4 {
		t.Fatalf("%d players are in the run", len(s.spar.players))
	}
	passTo(s, sparBanner)
	foes := s.spar.foes
	if len(foes) != 4 {
		t.Fatalf("wave 1 for four has %d creatures", len(foes))
	}
	for i, a := range foes {
		if a.health != 20 {
			t.Errorf("a Sproutling has %d health: health does not grow", a.health)
		}
		for _, b := range foes[i+1:] {
			if math.Hypot(a.pos[0]-b.pos[0], a.pos[2]-b.pos[2]) < 1.2 {
				t.Errorf("two Sproutlings stand together at %v and %v", a.pos, b.pos)
			}
		}
	}
}

func TestTheBonusWaveIsBehindAFlag(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1, SparBonus: true, Armed: true})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	toGrounds(s, ann.who, ringSpot(0))
	s.Handle(ann.who, proto.Spar{Act: proto.SparStart})
	if st := states(s.Events(ann.who)); len(st) != 1 || st[0].Waves != 4 {
		t.Errorf("with the bonus: %v", st)
	}
}

func TestWhereCreaturesAppear(t *testing.T) {
	t.Parallel()
	pt := func(i int) [3]float64 {
		return [3]float64{proto.SparX + spawnPoints[i][0], groundsFloor, proto.SparZ + spawnPoints[i][1]}
	}
	in := [][3]float64{{proto.SparX, groundsFloor, proto.SparZ}}
	// Players in the ring: each creature at its own point.
	if got := place(wave(3, 1), in); got[0] != pt(pointN) || got[1] != pt(pointNE) || got[2] != pt(pointNW) {
		t.Errorf("wave 3 for a player in the ring: %v", got)
	}
	// A player who walked near NE: that Sproutling goes to the free point
	// farthest from the players, E being nearer than N here.
	nearNE := [3]float64{proto.SparX + 7, groundsFloor, proto.SparZ + 3}
	if got := place(wave(1, 1), [][3]float64{nearNE}); got[0] != pt(pointN) || got[1] != pt(pointNW) {
		t.Errorf("a player near NE: %v", got)
	}
	// A point another creature of the wave took is not free: the second
	// player's extra Sproutling, meant for NE, goes elsewhere.
	if got := place(wave(1, 2), in); got[2] == pt(pointNE) || got[2] == got[0] || got[2] == got[1] {
		t.Errorf("the second player's Sproutling: %v", got)
	}
	// Players near every point: the farthest one anyway.
	all := [][3]float64{pt(pointN), pt(pointNE), pt(pointNW), {pt(pointE)[0] - 4, groundsFloor, pt(pointE)[2]}}
	if got := place(wave(2, 1), all); got[0] != pt(pointE) {
		t.Errorf("with every point near a player, the hound is at %v, not E", got)
	}
	// More creatures than points: the fifth shares a point, nearer the
	// middle, not on top of the other.
	five := append(wave(3, 3), arrival{proto.Sproutling, pointN})
	got := place(five, in)
	for i, a := range got {
		if math.Hypot(a[0]-proto.SparX, a[2]-proto.SparZ) > sparKeep {
			t.Errorf("creature %d appears off the sand at %v", i, a)
		}
		for _, b := range got[i+1:] {
			if math.Hypot(a[0]-b[0], a[2]-b[2]) < 1.2 {
				t.Errorf("two creatures appear together at %v", a)
			}
		}
	}
}

func TestDownedAndUp(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	p := s.players[ann-1]
	fell := [3]float64{proto.SparX + 6, groundsFloor, proto.SparZ}
	s.Handle(ann, proto.Moved{Pos: fell, Yaw: 0})
	sparHeard(s, ann)
	sparHeard(s, bob)

	// Not a player out of the run, and not no harm.
	if s.harm(p, foe, 0, s.now) {
		t.Error("no harm hurt")
	}
	at := s.now
	if !s.harm(p, foe, 90, at) || p.health != 10 {
		t.Fatalf("after 90 harm she has %d", p.health)
	}
	s.harm(p, foe, 30, at)
	want := []proto.Event{
		proto.PlayerHurt{Who: ann, By: foe.id, Harm: 90, Health: 10, At: at},
		proto.PlayerHurt{Who: ann, By: foe.id, Harm: 10, Health: 0, At: at},
		proto.Downed{Who: ann, At: at, UpAt: at + downTime},
	}
	for name, w := range map[string]int{"Ann": ann, "Bob": bob} {
		got := sparHeard(s, w)
		if len(got) != len(want) {
			t.Fatalf("%s heard %v", name, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s, event %d: %v, want %v", name, i, got[i], want[i])
			}
		}
	}
	// Down, she cannot move, strike or be hurt.
	s.Handle(ann, proto.Moved{Pos: ringSpot(0)})
	s.Handle(ann, proto.Strike{Skill: 0})
	if s.harm(p, foe, 5, s.now) || p.pos != fell || len(p.blows) != 0 {
		t.Errorf("down: hurt again, or at %v with %d blows", p.pos, len(p.blows))
	}
	if got := s.Events(bob); len(got) != 0 {
		t.Errorf("Bob heard a downed player: %v", got)
	}
	// Bob is up, so the creatures are not held back.
	if s.spar.calm != 0 {
		t.Errorf("with Bob up the creatures wait until %v", s.spar.calm)
	}

	// She gets up at the edge of the ring nearest where she fell, facing out.
	pass(s, downTime-0.1)
	if !p.down {
		t.Fatal("she got up early")
	}
	passTo(s, at+downTime)
	edge := [3]float64{proto.SparX + sparRing, groundsFloor, proto.SparZ}
	// Facing the middle, where the creatures are (design, #177).
	up := proto.Up{Who: ann, Pos: edge, Yaw: -math.Pi, Health: upHealth, SafeUntil: at + downTime + safeTime}
	for name, w := range map[string]int{"Ann": ann, "Bob": bob} {
		if got := sparHeard(s, w); len(got) != 1 || got[0] != up {
			t.Errorf("%s heard %v, want %v", name, got, up)
		}
	}
	if p.down || p.pos != edge || p.health != upHealth {
		t.Errorf("up: down %v at %v with %d", p.down, p.pos, p.health)
	}
	// A Moved her game sent before it heard Up does not put her back.
	s.Handle(ann, proto.Moved{Pos: fell})
	if p.pos != edge {
		t.Errorf("an old Moved put her at %v", p.pos)
	}
	// Safe for a while.
	if s.harm(p, foe, 5, s.now) {
		t.Error("she was hurt in her safe time")
	}
	// Her game puts her where the server did, and she moves on from there.
	s.Handle(ann, proto.Moved{Pos: edge})
	step := [3]float64{edge[0] + 3, edge[1], edge[2]}
	s.Handle(ann, proto.Moved{Pos: step})
	if p.pos != step {
		t.Errorf("after she got up she cannot walk: at %v", p.pos)
	}
	// After the safe time she can be hurt again.
	passTo(s, at+downTime+safeTime)
	if !s.harm(p, foe, 5, s.now) || p.health != upHealth-5 {
		t.Errorf("after the safe time: %d", p.health)
	}
}

func TestAMoveAfterTheSafeTimeIsTaken(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	p := s.players[ann-1]
	s.harm(p, s.spar.foes[0], playerMost, s.now)
	passTo(s, p.upAt+safeTime)
	far := [3]float64{proto.SparX - 8, groundsFloor, proto.SparZ}
	s.Handle(ann, proto.Moved{Pos: far})
	if p.pos != far {
		t.Errorf("a game that never said it got up is stuck at %v", p.pos)
	}
	// Fallen in the very middle, up on the side players arrive from.
	s.Handle(ann, proto.Moved{Pos: [3]float64{proto.SparX, groundsFloor, proto.SparZ}})
	s.harm(p, s.spar.foes[0], playerMost, s.now)
	passTo(s, p.upAt)
	if want := [3]float64{proto.SparX, groundsFloor, proto.SparZ - sparRing}; p.pos != want || !near(p.yaw, math.Pi/2) {
		t.Errorf("up from the middle at %v, not %v", p.pos, want)
	}
}

func TestAllDownGetUpTogether(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	pa, pb := s.players[ann-1], s.players[bob-1]
	first := s.now
	s.harm(pa, foe, playerMost, first)
	pass(s, 1)
	second := s.now
	sparHeard(s, ann)
	s.harm(pb, foe, playerMost, second)
	// Ann's time to get up moves to Bob's, and she is told so.
	got := sparHeard(s, ann)
	want := []proto.Event{
		proto.PlayerHurt{Who: bob, By: foe.id, Harm: playerMost, Health: 0, At: second},
		proto.Downed{Who: bob, At: second, UpAt: second + downTime},
		proto.Downed{Who: ann, At: first, UpAt: second + downTime},
	}
	if len(got) != len(want) {
		t.Fatalf("all down: %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d: %v, want %v", i, got[i], want[i])
		}
	}
	if !near(s.spar.calm, second+downTime+calmTime) {
		t.Errorf("the creatures wait until %v", s.spar.calm)
	}
	passTo(s, first+downTime)
	if !pa.down {
		t.Error("Ann got up on her own")
	}
	health := foe.health
	passTo(s, second+downTime)
	if pa.down || pb.down || pa.health != upHealth || pb.health != upHealth {
		t.Errorf("together: Ann down %v (%d), Bob down %v (%d)", pa.down, pa.health, pb.down, pb.health)
	}
	// The wave did not start again: the same creatures, with their health.
	if s.spar.wave != 1 || s.spar.phase != proto.SparFight || thingOf(s, foe.id) == nil || foe.health != health {
		t.Errorf("after all were down: wave %d, phase %d", s.spar.wave, s.spar.phase)
	}

	// Alone, the one player is all the players.
	s2, who2 := sparGrounds(t, 1)
	s2.Handle(who2[0], proto.Spar{Act: proto.SparStart})
	passTo(s2, sparBanner)
	freeze(s2)
	passTo(s2, sparBanner+sparCue)
	at := s2.now
	s2.harm(s2.players[who2[0]-1], s2.spar.foes[0], playerMost, at)
	if !near(s2.spar.calm, at+downTime+calmTime) {
		t.Errorf("alone, the creatures wait until %v", s2.spar.calm)
	}
}

func TestLeavingMakesTheRemainingPlayersAllDown(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 3)
	ann, bob, cat := who[0], who[1], who[2]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	pa, pb := s.players[ann-1], s.players[bob-1]
	first := s.now
	s.harm(pa, foe, playerMost, first)
	pass(s, 1)
	last := s.now
	s.harm(pb, foe, playerMost, last)
	sparHeard(s, ann)

	// Cat was the only player still up. Her leaving makes Ann and Bob all
	// the players in the run, so they must now share the later recovery.
	s.Handle(cat, proto.Spar{Act: proto.SparLeave})
	upAt := last + downTime
	if pa.upAt != upAt || pb.upAt != upAt {
		t.Fatalf("after Cat left, recovery is Ann %v, Bob %v; want %v", pa.upAt, pb.upAt, upAt)
	}
	if !near(s.spar.calm, upAt+calmTime) {
		t.Fatalf("after Cat left, creatures wait until %v; want %v", s.spar.calm, upAt+calmTime)
	}
	got := sparHeard(s, ann)
	want := proto.Downed{Who: ann, At: first, UpAt: upAt}
	if len(got) != 2 || got[0] != (proto.Vitals{Who: cat, Health: playerMost, Most: playerMost}) || got[1] != want {
		t.Fatalf("the revised recovery after Cat left: %v", got)
	}
	passTo(s, first+downTime)
	if !pa.down {
		t.Fatal("Ann got up before the last fallen player")
	}
	passTo(s, upAt)
	if pa.down || pb.down {
		t.Fatalf("the remaining players did not get up together: Ann %v, Bob %v", pa.down, pb.down)
	}
}

// The design's rules for a player who leaves a co-op run (#177).
func TestALeaverLeavesAlone(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 3)
	ann, bob, cat := who[0], who[1], who[2]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	if len(s.spar.foes) != 4 {
		t.Fatalf("wave 1 for three has %d creatures", len(s.spar.foes))
	}
	passTo(s, sparBanner+sparCue)
	// Cat leaves: the creatures of the wave stay as they are.
	before := append([]*thing(nil), s.spar.foes...)
	s.Handle(cat, proto.Spar{Act: proto.SparLeave})
	if !reflect.DeepEqual(before, s.spar.foes) || len(s.spar.players) != 2 {
		t.Fatal("the wave changed when a player left")
	}
	// She cannot start or join again while this run goes on.
	s.Handle(cat, proto.Moved{Pos: ringSpot(2)})
	s.Handle(cat, proto.Spar{Act: proto.SparStart})
	s.Handle(cat, proto.Spar{Act: proto.SparAgain})
	if s.sparring(s.players[cat-1]) || s.spar.number != 1 {
		t.Fatal("a player who left came back into the run")
	}
	s.Events(cat)
	// The next waves are sized for the two left: wave 3 has one
	// Sproutling more, not two.
	for s.spar.wave < 3 || s.spar.phase != proto.SparFight {
		if s.spar.phase == proto.SparFight {
			beatWave(t, s, ann)
			continue
		}
		passTo(s, s.spar.until)
	}
	sprouts := 0
	for _, f := range s.spar.foes {
		if f.kind == proto.Sproutling {
			sprouts++
		}
	}
	if sprouts != 3 {
		t.Errorf("wave 3 for two players has %d Sproutlings", sprouts)
	}
	// The run ends for those who finish it: Cat hears no end screen.
	for s.spar.phase != proto.SparDone {
		if s.spar.phase == proto.SparFight {
			beatWave(t, s, ann)
			continue
		}
		passTo(s, s.spar.until)
	}
	for _, e := range s.Events(cat) {
		switch e.(type) {
		case proto.SparState, proto.Embers:
			t.Errorf("a player who left heard %v", e)
		}
	}
	// When the others leave, the run is over and she may start one.
	s.Handle(ann, proto.Spar{Act: proto.SparLeave})
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	s.Handle(cat, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || s.spar.number != 2 || !s.sparring(s.players[cat-1]) {
		t.Error("a player who left could not start once the run was over")
	}
}

func TestADownedLeaverChangesNothingForTheOthers(t *testing.T) {
	t.Parallel()
	// All down: Bob fell last. He leaves; Ann keeps her time to get up.
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	pa := s.players[ann-1]
	s.harm(pa, foe, playerMost, s.now)
	pass(s, 1)
	s.harm(s.players[bob-1], foe, playerMost, s.now)
	upAt, calm := pa.upAt, s.spar.calm
	sparHeard(s, ann)
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	for _, e := range sparHeard(s, ann) {
		if _, ok := e.(proto.Downed); ok {
			t.Errorf("Ann was told %v", e)
		}
	}
	if pa.upAt != upAt || s.spar.calm != calm {
		t.Errorf("Ann gets up at %v (was %v); creatures wait until %v (was %v)", pa.upAt, upAt, s.spar.calm, calm)
	}
	// Ann down, Bob up: Ann leaves, and Bob fights on as he was.
	s2, who2 := sparGrounds(t, 2)
	s2.Handle(who2[0], proto.Spar{Act: proto.SparStart})
	passTo(s2, sparBanner+sparCue)
	s2.harm(s2.players[who2[0]-1], s2.spar.foes[0], playerMost, s2.now)
	s2.Handle(who2[0], proto.Spar{Act: proto.SparLeave})
	if pb := s2.players[who2[1]-1]; pb.down || pb.health != playerMost || s2.spar.calm != 0 {
		t.Errorf("Bob after a downed Ann left: down %v, health %d, calm %v", pb.down, pb.health, s2.spar.calm)
	}
}

// finish plays a run of one wave set to its end screen.
func finish(t *testing.T, s *Server, who int) {
	t.Helper()
	for s.spar.phase != proto.SparDone {
		if s.spar.phase == proto.SparFight {
			beatWave(t, s, who)
			continue
		}
		passTo(s, s.spar.until)
	}
}

func TestAgain(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	s.harm(s.players[bob-1], s.spar.foes[0], 30, s.now)
	// Cat comes into the grounds during the run: she watches, told the
	// health of those in it, and not of the target, which is out of the way.
	cat := join(t, s, "Cat")
	atHearth(s, cat.who)
	s.Events(cat.who)
	s.Handle(cat.who, proto.Travel{To: proto.Grounds})
	_, rest := entered(t, s, cat.who, s.Grounds())
	var vitals []proto.Vitals
	for _, e := range rest {
		switch e := e.(type) {
		case proto.Vitals:
			vitals = append(vitals, e)
		case proto.Thing:
			if e.Kind == proto.Dummy {
				t.Error("a player who came in sees the hidden target")
			}
		case proto.SparState:
			t.Errorf("a player not in the run was told %v", e)
		}
	}
	if len(vitals) != 2 || vitals[1] != (proto.Vitals{Who: bob, Health: playerMost - 30, Most: playerMost}) {
		t.Errorf("Cat was told %v", vitals)
	}
	if s.sparring(s.players[cat.who-1]) {
		t.Error("Cat is in the run")
	}
	finish(t, s, ann)
	sparHeard(s, ann)
	sparHeard(s, bob)
	sparHeard(s, cat.who)
	// Only a player in the run can ask for Again.
	s.Handle(cat.who, proto.Spar{Act: proto.SparAgain})
	if s.spar.number != 1 {
		t.Fatal("a watcher started a run again")
	}
	s.Handle(bob, proto.Spar{Act: proto.SparAgain})
	r := s.spar
	// Only the players still on the end screen go again (design, #177):
	// Cat, who watched, joins by the ring.
	if r.number != 2 || r.wave != 1 || r.phase != proto.SparBanner || len(r.players) != 2 || s.sparring(s.players[cat.who-1]) {
		t.Fatalf("again: run %d, wave %d, phase %d, %d players", r.number, r.wave, r.phase, len(r.players))
	}
	// Both are whole, and the target stays away.
	got := sparHeard(s, ann)
	want := []proto.Event{
		proto.Vitals{Who: ann, Health: playerMost, Most: playerMost},
		proto.Vitals{Who: bob, Health: playerMost, Most: playerMost},
	}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("Ann heard %v", got)
	}
	if st, ok := got[2].(proto.SparState); !ok || !sameState(st, proto.SparState{Run: 2, Phase: proto.SparBanner, Wave: 1, Waves: 3, From: s.now, Until: s.now + sparBanner}) {
		t.Errorf("again: %v", got[2])
	}
	if got := states(s.Events(cat.who)); len(got) != 0 {
		t.Errorf("Cat was told %v", got)
	}
	if !s.dummy.hidden {
		t.Error("the target is back during the run")
	}

	// A player who left the end screen does not go again with the others.
	finish(t, s, ann)
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	s.Handle(ann, proto.Spar{Act: proto.SparAgain})
	if len(s.spar.players) != 1 || s.spar.players[0] != s.players[ann-1] {
		t.Errorf("again after Bob left: %d players", len(s.spar.players))
	}
}

func TestTheEndScreenCloses(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	cat := join(t, s, "Cat")
	toGrounds(s, cat.who, ringSpot(2))
	finish(t, s, ann)
	done := s.spar.from
	if s.spar.until != 0 {
		t.Errorf("the end screen has an end time %v in SparState", s.spar.until)
	}
	// Cat, who watches, cannot start while the end screen shows.
	s.Handle(cat.who, proto.Spar{Act: proto.SparStart})
	if s.spar.number != 1 {
		t.Fatal("a watcher started a run over the end screen")
	}
	sparHeard(s, ann)
	sparHeard(s, bob)
	pass(s, sparShown-0.1)
	if s.spar == nil {
		t.Fatal("the end screen closed early")
	}
	passTo(s, done+sparShown)
	if s.spar != nil {
		t.Fatal("the end screen stayed past 30 s")
	}
	// Each still on it is told the run is over for them and is whole; the
	// target is back.
	for name, w := range map[string]int{"Ann": ann, "Bob": bob} {
		off := false
		for _, e := range sparHeard(s, w) {
			off = off || e == proto.Event(proto.SparState{})
		}
		if !off {
			t.Errorf("%s was not told the run is over", name)
		}
	}
	if s.dummy.hidden {
		t.Error("the target did not come back")
	}
	// Now Cat may start her own.
	s.Handle(cat.who, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || s.spar.number != 2 || len(s.spar.players) != 3 {
		t.Error("no new run after the end screen closed")
	}
}

func TestLeavingARun(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 3)
	ann, bob, cat := who[0], who[1], who[2]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	s.harm(s.players[bob-1], s.spar.foes[0], 40, s.now)
	sparHeard(s, ann)
	sparHeard(s, bob)
	sparHeard(s, cat)
	// Bob leaves: the run is over for him, he is whole, and it goes on for
	// the others.
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	got := sparHeard(s, bob)
	if len(got) != 2 || got[0] != (proto.SparState{}) || got[1] != (proto.Vitals{Who: bob, Health: playerMost, Most: playerMost}) {
		t.Errorf("Bob heard %v", got)
	}
	if got := sparHeard(s, ann); len(got) != 1 || got[0] != (proto.Vitals{Who: bob, Health: playerMost, Most: playerMost}) {
		t.Errorf("Ann heard %v", got)
	}
	if s.spar == nil || len(s.spar.players) != 2 || s.sparring(s.players[bob-1]) {
		t.Fatal("the run did not go on without Bob")
	}
	// He is not told of the run any more, and creatures cannot hurt him.
	s.Handle(bob, proto.Spar{Act: proto.SparLeave})
	if s.harm(s.players[bob-1], s.spar.foes[0], 10, s.now) {
		t.Error("a player out of the run was hurt")
	}
	// Cat leaves the server; Ann goes home. Nobody is left: the creatures go
	// at once, and the target is back, whole.
	s.Leave(cat)
	if s.spar == nil || len(s.spar.players) != 1 {
		t.Fatal("a player who left the server is still in the run")
	}
	foes := append([]*thing(nil), s.spar.foes...)
	sparHeard(s, bob)
	s.Handle(ann, proto.Travel{To: proto.Land})
	if s.spar != nil {
		t.Fatal("the run goes on with nobody in it")
	}
	// Bob hears that Ann is whole as she leaves the run.
	got = sparHeard(s, bob)
	if len(got) != len(foes)+2 || got[0] != (proto.Vitals{Who: ann, Health: playerMost, Most: playerMost}) {
		t.Fatalf("at the end Bob heard %v", got)
	}
	got = got[1:]
	for i, f := range foes {
		if got[i] != (proto.Vanished{ID: f.id, At: s.now}) || thingOf(s, f.id) != nil {
			t.Errorf("creature %d: %v", f.id, got[i])
		}
	}
	d := s.dummy
	if got[len(foes)] != (proto.Thing{ID: d.id, Kind: proto.Dummy, Pos: groundsDummy, Yaw: -math.Pi / 2, Health: dummyHealth, Most: dummyHealth}) || d.hidden {
		t.Errorf("the target: %v", got[len(foes)])
	}
	// And a new run can start.
	s.Handle(bob, proto.Moved{Pos: ringSpot(1)})
	s.Handle(bob, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || s.spar.number != 2 || len(s.spar.players) != 1 {
		t.Error("no new run after the last one ended")
	}
}
