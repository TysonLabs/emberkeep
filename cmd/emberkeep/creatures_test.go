package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestTheClockOffsetIsTheSmallestGap(t *testing.T) {
	var c serverClock
	c.hear(100, 10)
	if !c.known || c.offset != 90 {
		t.Fatalf("after one stamp the offset is %v (known %v)", c.offset, c.known)
	}
	c.hear(100.5, 10.6) // heard sooner after it was due: a better offset
	c.hear(101, 10)     // a late one changes nothing
	c.hear(math.NaN(), 1)
	c.hear(102, math.Inf(-1))
	if math.Abs(c.offset-89.9) > 1e-9 {
		t.Errorf("the offset is %v, want 89.9", c.offset)
	}
	if got := c.local(12); math.Abs(got-101.9) > 1e-9 || math.Abs(c.server(got)-12) > 1e-9 {
		t.Errorf("server 12 s is %v here", got)
	}
}

// Only times that were due when they were sent are stamps.
func TestWhichEventsAreStamped(t *testing.T) {
	for _, c := range []struct {
		e    proto.Event
		want float64
		ok   bool
	}{
		{proto.Thing{Since: 4}, 4, true},
		{proto.Thing{}, 0, false},
		{proto.SparState{Run: 1, From: 3, Until: 9}, 3, true},
		{proto.SparState{}, 0, false},
		{proto.Vanished{At: 5}, 5, true},
		{proto.WindUp{Start: 6, WindUp: 1}, 6, true},
		{proto.Landed{At: 7}, 7, true},
		{proto.Opened{At: 7, Until: 8.3}, 7, true},
		{proto.Closed{At: 8.3}, 8.3, true},
		{proto.Cancelled{At: 6.5}, 6.5, true},
		{proto.PlayerHurt{At: 7}, 7, true},
		{proto.Downed{At: 7, UpAt: 12}, 7, true},
		{proto.Dodged{At: 7}, 7, true},
		{proto.LootDropped{Drops: []proto.LootDrop{{At: 8.06}, {At: 8}}}, 8, true},
		{proto.Up{SafeUntil: 14}, 0, false},
		{proto.Hurt{}, 0, false},
	} {
		if got, ok := stampOf(c.e); got != c.want || ok != c.ok {
			t.Errorf("%T: stamp %v, %v; want %v, %v", c.e, got, ok, c.want, c.ok)
		}
	}
}

// script is what a server says to a game, and when the game hears it, on
// the game's own clock.
type script []struct {
	at     float64
	events []proto.Event
}

// play makes the game hear the script up to local, and moves its creatures
// on to then.
func (s *script) play(g *game, clock *float64, local float64) ([]*figure.Figure, []cue) {
	for len(*s) > 0 && (*s)[0].at <= local {
		*clock = (*s)[0].at
		g.hear((*s)[0].events)
		*s = (*s)[1:]
	}
	*clock = local
	return g.herd(local, 1.0/60)
}

// creatureModelsForTest stands in for the models on the graphics card.
func creatureModelsForTest(t *testing.T) {
	was := creatureModels
	creatureModels = nil
	for _, k := range creature.Kinds {
		creatureModels = append(creatureModels, figure.Model{Name: k.Name, Kind: k, Rig: k.Rig})
	}
	t.Cleanup(func() { creatureModels = was })
}

// A sproutling's run, as the server says it: it appears, moves, winds up,
// lands, is open, recovers and is defeated. The server's clock is 90 s
// behind the game's, and each event is heard 20 to 60 ms after it was due.
func TestASproutlingFromTheServersEvents(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	const lag = 90.0
	feet := [3]float64{96, 11, 90}
	aim := [3]float64{feet[0] + 4, 11, feet[2]}
	s := script{
		{10.02 + lag, []proto.Event{proto.Thing{ID: 5, Kind: proto.Sproutling, Pos: feet, Health: 30, Most: 30, Since: 10}}},
		{11.05 + lag, []proto.Event{proto.ThingMoved{ID: 5, Pos: feet, Yaw: 0}}},
		{12.05 + lag, []proto.Event{proto.WindUp{ID: 5, Attack: proto.SeedlingHop, Form: proto.Circle, At: aim, Radius: 1.5, Start: 12, WindUp: 1}}},
		{13.04 + lag, []proto.Event{proto.Landed{ID: 5, At: 13}, proto.Opened{ID: 5, At: 13, Until: 14.3}}},
		{14.33 + lag, []proto.Event{proto.Closed{ID: 5, At: 14.3}}},
		{16.06 + lag, []proto.Event{proto.Vanished{ID: 5, At: 16, Fade: true}}},
	}
	// In the spawn cue it is small and grows, over a pale ring.
	bodies, cues := s.play(g, &clock, 10.3+lag)
	if math.Abs(g.sclock.offset-(lag+0.02)) > 1e-9 {
		t.Fatalf("the clock's offset is %v", g.sclock.offset)
	}
	if len(bodies) != 1 || math.Abs(float64(bodies[0].Scale)-spawnSize(0.28)) > 1e-6 || !(bodies[0].Scale > 0.6 && bodies[0].Scale < 1) {
		t.Fatalf("in its spawn cue: %d bodies, scale %v", len(bodies), bodies)
	}
	if len(cues) != 1 || cues[0].ring != 1 || cues[0].stars != 0 {
		t.Errorf("in its spawn cue the cues are %+v", cues)
	}
	bodies, cues = s.play(g, &clock, 11+lag)
	if bodies[0].Scale != 1 || len(cues) != 0 {
		t.Errorf("after its spawn cue: scale %v, cues %+v", bodies[0].Scale, cues)
	}

	// Its wind-up shows the circle from the WindUp's start, on this game's
	// clock, filling until the hit.
	s.play(g, &clock, 12.5+lag)
	ts := g.telegraphs(clock)
	if len(ts) != 1 || ts[0].Form != telegraph.Circle || ts[0].Radius != 1.5 || ts[0].At[0] != float32(aim[0]) {
		t.Fatalf("in the wind-up the telegraphs are %+v", ts)
	}
	if want := 12 + g.sclock.offset; ts[0].Start != want || ts[0].WindUp != 1 {
		t.Errorf("the telegraph starts at %v, want %v", ts[0].Start, want)
	}
	hit := ts[0].HitAt()
	if l := ts[0].Look(hit); l.Fill != 1 || l.Flash != 1 {
		t.Errorf("at the hit the telegraph is %+v", l)
	}
	if l := ts[0].Look(hit - 0.5); math.Abs(l.Fill-0.5) > 1e-9 {
		t.Errorf("half way through the wind-up the fill is %v", l.Fill)
	}

	// At the hit it has leapt onto the middle of the circle, squashed.
	bodies, _ = s.play(g, &clock, hit)
	b := g.things[5].beast
	if math.Abs(b.shown[0]-aim[0]) > 1e-9 || math.Abs(b.shown[2]-aim[2]) > 1e-9 {
		t.Errorf("at the hit it is at %v, and the circle is at %v", b.shown, aim)
	}
	if act, _, since := b.anim.Attacking(); act != creature.Sproutling.Act || math.Abs(since-1) > 1e-9 || math.Abs(float64(bodies[0].Squash)-0.62) > 1e-6 {
		t.Errorf("at the hit: %v at %v s, squash %v", act, since, bodies[0].Squash)
	}

	// Open: the stars fade in over 150 ms from the start of the open time,
	// and out over 200 ms from its end.
	_, cues = s.play(g, &clock, g.sclock.local(13.075))
	if len(cues) != 1 || math.Abs(cues[0].stars-0.5) > 1e-6 || !(cues[0].over[1] > feet[1]+1) {
		t.Errorf("75 ms into the open time the cues are %+v", cues)
	}
	_, cues = s.play(g, &clock, g.sclock.local(14))
	if len(cues) != 1 || cues[0].stars != 1 || !(cues[0].turn > 1) {
		t.Errorf("in the open time the cues are %+v", cues)
	}
	_, cues = s.play(g, &clock, g.sclock.local(14.4))
	if len(cues) != 1 || math.Abs(cues[0].stars-0.5) > 1e-6 {
		t.Errorf("100 ms into the recovery the cues are %+v", cues)
	}
	_, cues = s.play(g, &clock, g.sclock.local(14.6))
	if len(cues) != 0 {
		t.Errorf("after the stars the cues are %+v", cues)
	}
	// Recovered, it stands where it landed, and the server says so too.
	g.hear([]proto.Event{proto.ThingMoved{ID: 5, Pos: aim}})
	s.play(g, &clock, g.sclock.local(15))
	if act, _, _ := b.anim.Attacking(); act != nil || b.wind != nil || math.Abs(b.shown[0]-aim[0]) > 1e-9 {
		t.Errorf("recovered: attacking %v, at %v", act, b.shown)
	}
	if len(g.telegraphs(clock)) != 0 {
		t.Error("the telegraph is still shown long after the hit")
	}

	// Defeated, it shrinks away over 200 ms, ease-in (#204), and is then
	// gone.
	bodies, _ = s.play(g, &clock, g.sclock.local(16.1))
	if len(bodies) != 1 || math.Abs(float64(bodies[0].Scale)-0.75) > 1e-6 || bodies[0].Fade != 0 {
		t.Errorf("100 ms into its shrink: %+v", bodies)
	}
	if bodies, _ = s.play(g, &clock, g.sclock.local(16.21)); len(bodies) != 0 || g.things[5] != nil {
		t.Error("after its shrink it is still there")
	}
}

// A hound defeated in its wind-up: its ground fades with no flash, and its
// body stops attacking.
func TestACancelledLunge(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	s := script{
		{1.01, []proto.Event{proto.Thing{ID: 8, Kind: proto.Cinderhound, Pos: feet, Yaw: 1, Health: 50, Most: 50}}},
		{2.01, []proto.Event{proto.WindUp{ID: 8, Attack: proto.EmberLunge, Form: proto.Strip, At: feet, Facing: math.Pi / 2, Length: 6, Width: 1.5, Start: 2, WindUp: 0.8}}},
		{2.41, []proto.Event{proto.Cancelled{ID: 8, At: 2.4}}},
	}
	s.play(g, &clock, 2.3)
	b := g.things[8].beast
	if b.wind == nil || b.wind.attack != creature.EmberLunge {
		t.Fatal("the lunge did not start")
	}
	if act, _, _ := b.anim.Attacking(); act != creature.Cinderhound.Act {
		t.Error("the hound is not in its lunge")
	}
	s.play(g, &clock, 2.45)
	ts := g.telegraphs(clock)
	if len(ts) != 1 || !ts[0].Cancelled || math.Abs(ts[0].CancelAt-(2.4+g.sclock.offset)) > 1e-9 || ts[0].Form != telegraph.Rect {
		t.Fatalf("after the cancel the telegraphs are %+v", ts)
	}
	if l := ts[0].Look(clock); l.Flash != 0 || !(l.Fade < 1) {
		t.Errorf("a cancelled telegraph looks %+v", l)
	}
	if act, _, _ := b.anim.Attacking(); act != nil || b.wind != nil {
		t.Error("cancelled, the hound still lunges")
	}
	s.play(g, &clock, 2.6)
	if len(g.telegraphs(clock)) != 0 {
		t.Error("the cancelled telegraph did not fade away")
	}
	// Cut short before its travel, it burns no scorch (#204).
	g.thrown.Pass(1)
	if _, _, n, _ := g.thrown.Marks(); n != 0 {
		t.Errorf("a lunge cancelled in its wind-up left %d scorches", n)
	}
}

// The nearest clock estimate can improve between reads. Cancellation uses
// its server stamp, not the shorter age accumulated under the older lag, so
// the permanent scorch ends where the hound actually stopped (#204).
func TestACancellationUsesItsServerTimeAfterTheClockImproves(t *testing.T) {
	g := fighter()
	clock := 100.1
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 8, Kind: proto.Cinderhound, Pos: feet, Yaw: 1, Health: 50, Most: 50})
	a := creature.EmberLunge
	g.hear([]proto.Event{proto.WindUp{ID: 8, Attack: proto.EmberLunge, Form: proto.Strip, At: feet, Facing: math.Pi / 2, Length: a.Length, Width: a.Width, Start: 10, WindUp: a.WindUp}})
	clock = 100.7
	g.thrown.Pass(0.6)
	cancelAt := 10.7
	clock = 100.72 // 20 ms lag improves the wind-up's 100 ms estimate
	g.hear([]proto.Event{proto.Cancelled{ID: 8, At: cancelAt}})
	laid, _ := g.thrown.ScorchLaid()
	want := a.Forward(a.WindUp, 0) * (cancelAt - 10 - a.Travel) / (a.WindUp - a.Travel)
	if math.Abs(laid-want) > 1e-9 {
		t.Errorf("after the clock improved cancellation kept %v blocks of scorch, want %v", laid, want)
	}
}

// The hit's newer stamp likewise catches the still-growing visual up to the
// end of travel when the WindUp was heard with more lag.
func TestALandingCatchesTheScorchUpAfterTheClockImproves(t *testing.T) {
	g := fighter()
	clock := 100.1
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 8, Kind: proto.Cinderhound, Pos: feet, Yaw: 1, Health: 50, Most: 50})
	a := creature.EmberLunge
	g.hear([]proto.Event{proto.WindUp{ID: 8, Attack: proto.EmberLunge, Form: proto.Strip, At: feet, Facing: math.Pi / 2, Length: a.Length, Width: a.Width, Start: 10, WindUp: a.WindUp}})
	clock = 100.7
	g.thrown.Pass(0.6)
	clock = 100.82 // the hit's 20 ms lag improves the wind-up's 100 ms estimate
	g.hear([]proto.Event{proto.Landed{ID: 8, At: 10 + a.WindUp}})
	laid, _ := g.thrown.ScorchLaid()
	if want := a.Forward(a.WindUp, 0); math.Abs(laid-want) > 1e-9 {
		t.Errorf("after the clock improved the landed scorch is %v blocks, want its full %v", laid, want)
	}
}

// A lunge, as the server says it: the scorch burns along its strip from
// the start of its travel, embers rise from the hound after it lands and
// stop when it is defeated, and the defeat throws 8 puffs and 6 sparkles
// (#204).
func TestALungeScorchesAndItsDefeatPuffs(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	a := creature.EmberLunge
	s := script{
		{1.01, []proto.Event{proto.Thing{ID: 8, Kind: proto.Cinderhound, Pos: feet, Yaw: 1, Health: 50, Most: 50}}},
		{2.01, []proto.Event{proto.WindUp{ID: 8, Attack: proto.EmberLunge, Form: proto.Strip, At: feet, Facing: math.Pi / 2, Length: a.Length, Width: a.Width, Start: 2, WindUp: a.WindUp}}},
		{2.01 + a.WindUp, []proto.Event{proto.Landed{ID: 8, At: 2 + a.WindUp}}},
		{3.51, []proto.Event{proto.Vanished{ID: 8, At: 3.5, Fade: true}}},
	}
	run := func(to float64) {
		for clock < to-1e-9 {
			s.play(g, &clock, math.Min(to, clock+1.0/60))
			g.thrown.Pass(1.0 / 60)
		}
	}
	run(2.05)
	if _, _, n, _ := g.thrown.Marks(); n != 1 {
		t.Fatalf("%d scorches in the wind-up, want 1", n)
	}
	if laid, _ := g.thrown.ScorchLaid(); laid != 0 {
		t.Errorf("the scorch is laid %v before the travel", laid)
	}
	run(2.01 + (a.Travel+a.WindUp)/2)
	half, _ := g.thrown.ScorchLaid()
	run(2.05 + a.WindUp)
	full, _ := g.thrown.ScorchLaid()
	if !(half > 0 && half < full) || math.Abs(full-a.Forward(a.WindUp, 0)) > 1e-6 {
		t.Errorf("the scorch is laid %v in the travel and %v after; want it growing to %v", half, full, a.Forward(a.WindUp, 0))
	}
	run(2.25 + a.WindUp)
	if n, _ := g.thrown.Embers(); n < 4 {
		t.Errorf("%d embers 200 ms after the hit, want them rising", n)
	}
	run(3.52)
	if n := kinds(g); n["sparkle"] != 6 {
		t.Errorf("the defeat threw %v, want 6 sparkles", n)
	}
	run(3.65) // the next embers were due by now
	if _, _, _, src := g.thrown.Marks(); src != 0 {
		t.Error("embers still rise from a defeated hound")
	}
}

// A defeat shrink stays on the server's timeline when a later stamp improves the
// clock estimate. Events due at different times can arrive in one read: the
// later stamp then has the smaller local-minus-server gap.
func TestDefeatShrinkFollowsAnImprovedClock(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock = 100.1
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: feet, Health: 10, Most: 10})
	g.sees(proto.Thing{ID: 2, Kind: proto.Cinderhound, Pos: feet, Health: 10, Most: 10})
	g.hear([]proto.Event{
		proto.Vanished{ID: 1, At: 10, Fade: true},
		proto.Landed{ID: 2, At: 10.08},
	})
	clock = 100.2
	bodies, _ := g.herd(clock, 0)
	if len(bodies) != 2 {
		t.Fatalf("after the defeat there are %d bodies", len(bodies))
	}
	var sprout, hound float32
	for _, body := range bodies {
		if body.Model.Kind == creature.Sproutling {
			sprout = body.Scale
		} else {
			hound = body.Scale
		}
	}
	// The improved offset is 90.02, so local 100.2 is server 10.18:
	// 180 ms into the 200 ms shrink, 1 - 0.9² of its size.
	if math.Abs(float64(sprout/hound)-0.19) > 1e-5 {
		t.Errorf("with the improved clock the defeated one is %v of its size, want 0.19", sprout/hound)
	}
}

// Vanished is the terminal event for a creature. If it is defeated while
// open, its stars must not keep telling the player it can be hit.
func TestDefeatedCreatureDropsItsOpenCue(t *testing.T) {
	g := fighter()
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: feet, Health: 10, Most: 10})
	g.creatureEvent(proto.Opened{ID: 1, At: 10, Until: 12})
	if _, cues := g.herd(10.2, 0); len(cues) != 1 || cues[0].stars != 1 {
		t.Fatalf("before the defeat the open cue is %+v", cues)
	}
	g.creatureEvent(proto.Vanished{ID: 1, At: 10.2, Fade: true})
	if _, cues := g.herd(10.3, 0); len(cues) != 0 {
		t.Errorf("after the defeat the open cue is still %+v", cues)
	}
}

// Health follows the top of the body as it is actually drawn: scaled down
// during the spawn cue, and lifted and stretched at the top of a leap.
func TestCreatureHealthFollowsTheDrawnBody(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	feet := [3]float64{90, 11, 90}
	g.sees(proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: feet, Health: 10, Most: 10, Since: 10})
	g.herd(10, 0)
	if got, want := g.things[1].top(1.5), float32(creature.Sproutling.Tall*spawnFrom); math.Abs(float64(got-want)) > 1e-6 {
		t.Errorf("at the start of the spawn cue health is %v blocks up, want %v", got, want)
	}
	g.windUp(proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Circle, At: [3]float64{93, 11, 90}, Radius: 1.5, Start: 11, WindUp: 1})
	g.herd(11.85, 0)
	lift := creature.Sproutling.Stand + 1.65 // root.up at the top of the arc, in hop.json
	want := (creature.Sproutling.Tall - creature.Sproutling.Stand + lift) * 1.05
	if got := float64(g.things[1].top(1.5)); math.Abs(got-want) > 1e-6 {
		t.Errorf("at the top of the leap health is %v blocks up, want %v", got, want)
	}
}

// What a game cannot use is left out, and entering another world forgets
// the creatures, their telegraphs and the clock.
func TestWrongCreatureEventsAreLeftOut(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock float64 = 50
	g.wall = func() float64 { return clock }
	at := [3]float64{90, 11, 90}
	nan := math.NaN()
	g.hear([]proto.Event{
		proto.Thing{ID: 1, Kind: proto.Sproutling, Pos: at, Health: 10, Most: 10},
		proto.Thing{ID: 2, Kind: proto.Brambleback, Pos: at, Health: 10, Most: 10},
		proto.Thing{ID: 3, Kind: proto.Cinderhound, Pos: at, Health: 10, Most: 10, Since: nan},
		proto.WindUp{ID: 9, Attack: proto.SeedlingHop, Form: proto.Circle, Radius: 1, Start: 1, WindUp: 1},   // no such creature
		proto.WindUp{ID: 1, Attack: 99, Form: proto.Circle, Radius: 1, Start: 1, WindUp: 1},                  // no such attack
		proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Strip, Length: 1, Start: 1, WindUp: 1},    // the wrong form
		proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Circle, Radius: nan, Start: 1, WindUp: 1}, // no size
		proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Circle, Radius: 1, Start: 1, WindUp: 0},   // no time
		proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Circle, Radius: 1, Start: nan, WindUp: 1}, // no start
		proto.ThingMoved{ID: 1, Pos: [3]float64{nan, 0, 0}},
		proto.Opened{ID: 1, At: nan, Until: 3},
		proto.Vanished{ID: 1, At: nan},
	})
	if g.things[3] != nil || g.things[1] == nil || g.things[1].pos != at || len(g.warnings) != 0 || g.things[1].beast.open {
		t.Errorf("wrong events were taken: things %v, warnings %v", g.things, g.warnings)
	}
	// The Brambleback has its model now (#325): it is kept, with its
	// health, and its body is drawn.
	if b := g.things[2].beast; b == nil || b.kind != creature.Named("brambleback") {
		t.Error("the Brambleback is not kept as a creature")
	}
	if bodies, _ := g.herd(clock, 0.01); len(bodies) != 2 {
		t.Errorf("%d bodies drawn, want the sproutling's and the Brambleback's", len(bodies))
	}
	if g.things[1].top(1.5) == 1.5 || g.things[2].top(1.5) == 1.5 {
		t.Error("the health shows at the dummy's height")
	}
	// A creature that goes at once takes its telegraph with it.
	g.hear([]proto.Event{proto.WindUp{ID: 1, Attack: proto.SeedlingHop, Form: proto.Circle, At: at, Radius: 1.5, Start: 49, WindUp: 1}})
	if len(g.warnings) != 1 {
		t.Fatal("a good wind-up was left out")
	}
	g.hear([]proto.Event{proto.Vanished{ID: 1, At: 49.5}})
	if g.things[1] != nil || len(g.warnings) != 0 {
		t.Error("a thing that went at once is still there, or its telegraph is")
	}
	g.hear([]proto.Event{
		proto.WindUp{ID: 2, Attack: proto.BrambleRoll, Form: proto.Strip, At: at, Length: 8, Width: 2, Start: 49.6, WindUp: 1},
		proto.Entered{World: proto.Grounds, At: at},
	})
	if g.things != nil || g.warnings != nil || g.sclock.known {
		t.Error("entering a world kept the old one's creatures, telegraphs or clock")
	}
}

// A creature that goes up a step in its attack is drawn on the step, where
// the server has it, and not in it (#578).
func TestALeapUpAStepIsDrawnOnTheStep(t *testing.T) {
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	up := [3]float64{94, 12, 90}
	s := script{
		{1.01, []proto.Event{proto.Thing{ID: 8, Kind: proto.ObsidianGargoyle, Pos: feet, Health: 50, Most: 50}}},
		{2.01, []proto.Event{proto.WindUp{ID: 8, Attack: proto.StoneSlam, Form: proto.Circle, At: up, Radius: creature.StoneSlam.Radius, Start: 2, WindUp: creature.StoneSlam.WindUp}}},
		{3.4, []proto.Event{proto.ThingMoved{ID: 8, Pos: up}}},
	}
	s.play(g, &clock, 3)
	if y := g.things[8].beast.shown[1]; y != feet[1] {
		t.Errorf("before the step it is drawn at %v", y)
	}
	for at := 3.4; at < 2+creature.StoneSlam.WindUp-0.001; at += 1.0 / 60 {
		s.play(g, &clock, at)
	}
	hit := 2 + creature.StoneSlam.WindUp
	b := g.things[8].beast
	marks := b.marksNow(8, hit, 1.0/60)
	bodies, _ := s.play(g, &clock, g.sclock.local(hit))
	flares := 0
	for _, m := range marks {
		if m.mark.Cue == "flare" {
			flares++
			bone, ok := bodies[0].Bone(m.mark.Bone)
			if !ok || math.Abs(m.at[1]-bone.Origin()[1]) > 0.02 {
				t.Errorf("%s flare at %v, drawn bone at %v", m.mark.Bone, m.at, bone.Origin())
			}
		}
	}
	if flares != 2 {
		t.Errorf("got %d arm flares, want 2", flares)
	}
	if b.wind == nil || math.Abs(b.shown[1]-up[1]) > 0.02 || math.Abs(b.shown[0]-up[0]) > 0.02 {
		t.Errorf("landed, it is drawn at %v, want %v", b.shown, up)
	}
}

// A wall raised after the wind-up can leave the gargoyle short of its
// circle. The hit stays there, but its recovery plays where it landed.
func TestStoneSlamRecoversWhereTheWallStoppedIt(t *testing.T) {
	a := creature.StoneSlam
	at := [3]float64{95, 11, 90}
	g, play := bogGame(t, proto.ObsidianGargoyle, proto.WindUp{
		Attack: a.ID, Form: a.Form, At: at, Radius: a.Radius, WindUp: a.WindUp,
	})
	play(3.8)
	stop := [3]float64{92, 11, 90}
	g.creatureEvent(proto.ThingMoved{ID: 8, Pos: stop})
	g.creatureEvent(proto.Landed{ID: 8, At: 2 + a.WindUp})
	play(4)
	b := g.things[8].beast
	if b.shown != stop || b.wind == nil || b.wind.ground != at {
		t.Errorf("recovering at %v, want %v with the hit at %v", b.shown, stop, at)
	}
}
