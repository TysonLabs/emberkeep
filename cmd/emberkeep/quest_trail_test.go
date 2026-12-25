package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The red thread lies on ground that is walked: across the yard to the well,
// and down its steps before the ball.
func TestTheThreadLiesOnTheFloor(t *testing.T) {
	g := inWritten(quest.Entry{ID: "who_took_blankets", Step: "wind_up"})
	x, y, z := g.land.KeepOrigin()
	in := func(p [3]float64) [3]float64 {
		return [3]float64{p[0] + float64(x), p[1] + float64(y), p[2] + float64(z)}
	}
	q := g.quests.book.Quest("who_took_blankets")
	var yard, well [][3]float64
	for _, p := range questprop.Built()["red_thread"].Thread {
		yard = append(yard, in(p))
	}
	for _, p := range q.Steps[q.Step("wind_up")].Follow.Path {
		well = append(well, in(*p.At))
	}
	for name, way := range map[string][][3]float64{"the yard": yard, "the well": well} {
		points := layThread(g.valley, way)
		if len(points) < 100 {
			t.Fatalf("%s: %d points", name, len(points))
		}
		for i := 1; i < len(points); i++ {
			if up := math.Abs(points[i][1] - points[i-1][1]); up > 2.01 {
				t.Errorf("%s: it goes %.0f up or down at %.0f, from the Keep's middle", name, up,
					[3]float64{points[i][0] - float64(x), points[i][1] - float64(y), points[i][2] - float64(z)})
				break
			}
		}
	}
	// Before the ball only: what is behind it is wound up.
	ball := questThing{q.ID, "wool_ball", 1}
	g.at.realm = proto.Land
	g.quests.moved.things = map[questThing]*questMotion{ball: {at: well[0]}}
	all := len(g.threadNow())
	g.quests.moved.things[ball].at = well[1]
	if n := len(g.threadNow()); all == 0 || n == 0 || g.quests.thread.from == 0 {
		t.Errorf("%d points lie before it, and then %d from %d", all, n, g.quests.thread.from)
	}
}

// Washing throws up who jumps on it, and nobody who only walks; a steep roof
// carries down who stands on it, and not who is beside it.
func TestTheWashingBouncesAndTheRoofSlides(t *testing.T) {
	stage := &quest.Stage{ID: "roofs", Size: [3]int{60, 40, 60},
		Bounces: []quest.StageBounce{{From: [3]int{5, 5, 5}, To: [3]int{14, 6, 14}, Up: 6}},
		Slides:  []quest.StageSlide{{From: [3]int{30, 5, 5}, To: [3]int{39, 20, 30}, Way: [2]float64{0, 14}}}}
	w := new(world.World)
	for x := range 60 {
		for z := range 60 {
			for y := range 5 {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	for i := range 10 { // the roof falls by a block each block to the south
		for x := 30; x < 40; x++ {
			for y := 5; y < 15-i; y++ {
				w.Set(x, y, 10+i, world.Stone)
			}
		}
	}
	run := func(at [3]float64, in physics.Input, ticks int) (high float64, end [3]float64) {
		g := &game{valley: w, player: physics.Player{Pos: at}}
		g.quests.book = &quest.Book{Stages: []*quest.Stage{stage}}
		g.at.realm, g.at.scene = proto.Scene, stage.ID
		for i := range ticks {
			now := in
			now.Jump = in.Jump && i == 2
			g.player.Step(w, g.overWay(now))
			high = max(high, g.player.Pos[1]-at[1])
		}
		return high, g.player.Pos
	}
	cloth, floor := [3]float64{10, 5, 10}, [3]float64{20, 5, 10}
	if high, _ := run(cloth, physics.Input{Jump: true}, 240); high < 5 || high > 7 {
		t.Errorf("a jump on the washing goes %.1f up", high)
	}
	if high, _ := run(floor, physics.Input{Jump: true}, 240); high > 3 {
		t.Errorf("a jump beside it goes %.1f up", high)
	}
	if high, end := run([3]float64{6, 5, 10}, physics.Input{Forward: 1}, 30); high > 0.01 || end[0] < 8 {
		t.Errorf("who walks on it is %.1f up, at %.1f", high, end)
	}
	if _, end := run([3]float64{35, 15, 10.5}, physics.Input{}, 90); end[2] < 19 || end[1] > 6 {
		t.Errorf("who stands on the roof is at %.1f after a second and a half", end)
	}
	if _, end := run([3]float64{45, 5, 10.5}, physics.Input{}, 90); end[2] != 10.5 {
		t.Errorf("who stands beside it is at %.1f", end)
	}
}

// A tangled newt spins while the key is held on it, and what it has on goes
// round with it.
func TestATangledNewtSpins(t *testing.T) {
	g := inWritten(quest.Entry{ID: "who_took_blankets", Step: "tangles"})
	key := questThing{"who_took_blankets", "tangle", 1}
	at := [3]float64{float64(g.cam.X) + 3, float64(g.cam.Y), float64(g.cam.Z)}
	p := proto.QuestProp{Quest: key.quest, Prop: key.prop, Spot: 1, Pos: at}
	g.quests.props = map[questThing]proto.QuestProp{key: p}
	g.wearers(0.1)
	w := g.quests.newts.them[key]
	if w == nil {
		t.Fatal("there is no newt")
	}
	for range 60 {
		g.wearers(1.0 / 60)
	}
	if w.spin != 0 {
		t.Error("it spins by itself")
	}
	now := g.sclock.server(g.now())
	p.From, p.Until = now-1, now+2
	g.quests.props[key] = p
	turned, was := 0.0, w.yaw
	for range 120 {
		g.wearers(1.0 / 60)
		turned += math.Abs(math.Remainder(w.yaw-was, 2*math.Pi))
		was = w.yaw
	}
	if turned < 2*math.Pi {
		t.Errorf("it turned %.1f in two seconds", turned)
	}
	if turn, ok := g.quests.newts.turn(key); !ok || turn != -w.yaw {
		t.Error("what it has on does not go round with it")
	}
	p.From, p.Until, p.State = 0, 0, proto.PropDone
	g.quests.props[key] = p
	for range 600 {
		g.wearers(1.0 / 60)
	}
	if w.spin != 0 || math.Abs(math.Remainder(w.yaw-toKeeper(g, p), 2*math.Pi)) > 0.1 {
		t.Errorf("after it, it spins by %.1f and looks to %.1f", w.spin, w.yaw)
	}
}

// The cape is on who has it: the player's is in the journal, and a friend's
// in what they are seen in.
func TestWhoWearsTheCape(t *testing.T) {
	g := inWritten(quest.Entry{ID: "small_fire", Done: true})
	friend := me + 1
	if g.wearsCape(me) || g.wearsCape(friend) {
		t.Fatal("somebody has it on already")
	}
	g.quests.journal.Opens = []string{quest.BlanketCape}
	g.hear([]proto.Event{proto.Player{Who: friend, Name: "Bo"}, proto.Outfit{Who: friend, Keepsakes: []string{quest.BlanketCape}}})
	if !g.wearsCape(me) || !g.wearsCape(friend) {
		t.Errorf("the player has it on: %t, and the friend: %t", g.wearsCape(me), g.wearsCape(friend))
	}
	if a, b := figure.CapeLift(0, 1, true), figure.CapeLift(14, 1, true); a >= b || b > 1 {
		t.Errorf("it hangs at %.2f, and flies at %.2f", a, b)
	}
}

// The lantern asks for the way at both its ends, and only for who has it.
func TestTheHighLanternAsks(t *testing.T) {
	g := inWritten(quest.Entry{ID: "small_fire", Done: true})
	x, y, z := g.land.KeepOrigin()
	for i, l := range quest.HighLanterns {
		g.player.Pos = [3]float64{l.At[0] + float64(x) + 1, l.At[1] + float64(y), l.At[2] + float64(z)}
		g.at.realm = proto.Land
		g.quests.journal.Opens = nil
		if _, ok := g.lanternHere(); ok {
			t.Errorf("lantern %d is there for one who has not lit it", i+1)
		}
		g.quests.journal.Opens = []string{quest.HighLantern}
		h, ok := g.lanternHere()
		if !ok || len(h.ask) != 1 || h.ask[0] != (proto.UseLasting{ID: quest.HighLantern}) || h.word == "" {
			t.Errorf("lantern %d offers %+v", i+1, h)
		}
		if want := [2]string{"Up to the wall", "Down to the stair"}[i]; h.word != want {
			t.Errorf("lantern %d says %q", i+1, h.word)
		}
	}
}

// Each of the two rewards has its own picture on the card, and not a parcel.
func TestTheTrailsRewardsHaveTheirPictures(t *testing.T) {
	for id, want := range map[string]string{quest.BlanketCape: "cape_blanket", quest.HighLantern: "stair_lantern"} {
		if got := questPicture(opensArt(id), "gift"); got != want {
			t.Errorf("%s is shown as %q", id, got)
		}
	}
}
