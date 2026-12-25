package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// runs lets an arrival pass for some seconds, and gives when the player came
// in, or -1.
func runs(a *arrival, seconds float64, land, near bool) float64 {
	const dt = 1.0 / 60
	for t := dt; t < seconds; t += dt {
		if a.pass(dt, land, near) {
			return t
		}
	}
	return -1
}

func TestAnArrivalWaitsForAllTheLand(t *testing.T) {
	for _, first := range []bool{true, false} {
		var a arrival
		if a.cover() != 0 || a.covered() || a.screen() {
			t.Fatal("covered before any arrival")
		}
		if a.begin(); first {
			a.start()
		}
		if runs(&a, 120, false, true) >= 0 || a.cover() != 1 || !a.covered() || !a.screen() {
			t.Fatalf("first %v: the player came into a land that is not drawn", first)
		}
		if at := runs(&a, 1, true, true); at < 0 || at > 0.2 {
			t.Fatalf("first %v: a ready world was entered after %v s, want at once", first, at)
		}
		if a.covered() || a.cover() != 1 {
			t.Fatalf("first %v: the fade does not start from a covered world: %v", first, a.cover())
		}
		if in := a.pass(arrivalFade/2, true, true); in || math.Abs(a.cover()-0.5) > 1e-9 {
			t.Errorf("first %v: half way through the fade the cover is %v (came in again: %v)", first, a.cover(), in)
		}
		if a.pass(arrivalFade/2, true, true); a.cover() != 0 {
			t.Errorf("first %v: the fade did not end: %v", first, a.cover())
		}
	}
}

func TestAnArrivalWaitsForWhatIsNearButNotForEver(t *testing.T) {
	for _, c := range []struct {
		first bool
		most  float64
	}{{true, nearWaitFirst}, {false, nearWait}} {
		var a arrival
		if a.begin(); c.first {
			a.start()
		}
		runs(&a, 20, false, false) // a slow land takes nothing from the wait for what is near
		if at := runs(&a, 60, true, false); math.Abs(at-c.most) > 0.1 {
			t.Errorf("first %v: came in %v s after the land, want %v", c.first, at, c.most)
		}
	}
}

// What is near is looked for as a frame is drawn: one frame that says it is
// all there may be from before that.
func TestOneFrameOfAllThereIsNotEnough(t *testing.T) {
	var a arrival
	a.start()
	for range 20 {
		if a.pass(1.0/60, true, true) || a.pass(1.0/60, true, false) {
			t.Fatal("came in while what is near was still coming")
		}
	}
}

func TestAQuickTravelShowsNoLoadingScreen(t *testing.T) {
	var a arrival
	a.begin()
	if runs(&a, screenAfter-0.05, false, false); a.screen() {
		t.Error("the loading screen shows for a quick travel")
	}
	if runs(&a, 0.2, false, false); !a.screen() {
		t.Error("no loading screen for a slow travel")
	}
	if a.start(); !a.screen() {
		t.Error("no loading screen in the first frame of the game")
	}
}

// The server keeps a player from harm until their game says where they
// stand: it says nothing before they see the world, and speaks at once then.
func TestTheGameSpeaksOnceThePlayerIsIn(t *testing.T) {
	g := fighter()
	said := 0
	g.link = heardLink{Link: g.link, said: &said}
	g.reported, g.reportedYaw, g.reportedAim, g.reportedRise = g.player.Pos, g.turned, g.aimYaw(), g.riseNow()
	g.coming.start()
	g.reported[0]++ // it has something to say
	if g.report(10); said != 0 {
		t.Fatal("the game said where the player stands from behind the loading screen")
	}
	g.reported[0]--
	g.coming = arrival{}
	if g.report(10); said != 0 {
		t.Fatal("a player who stands still was reported: the test shows nothing")
	}
	g.comesIn()
	if g.report(10); said != 1 {
		t.Errorf("the game spoke %d times as the player came in, want once", said)
	}
	if g.report(10); said != 1 {
		t.Error("it goes on saying it")
	}
}

// heardLink counts what is sent.
type heardLink struct {
	client.Link
	said *int
}

func (l heardLink) Send(proto.Request) { *l.said++ }

func TestEveryArrivalBeginsBlack(t *testing.T) {
	for _, to := range []int{proto.Grounds, proto.Land} {
		g := fighter()
		if !g.enters(proto.Entered{World: to, At: [3]float64{1, 2, 3}, Chunks: 3}) {
			t.Fatalf("world %d was not entered", to)
		}
		if g.coming.cover() != 1 {
			t.Errorf("arriving in world %d does not begin black", to)
		}
	}
}

func TestArrivalCanReceiveRemainingSceneChunksAfterClear(t *testing.T) {
	g := fighter()
	g.hear([]proto.Event{proto.Entered{World: proto.Scene, Chunks: 2}})
	if !g.at.cleared || !g.busy() {
		t.Fatal("expected a scene still arriving")
	}
	sc := &scene{farJob: make(chan keepFarMade, 1)}
	sc.farJob <- keepFarMade{}
	p := loadProgress{total: 1, far: true}
	p.clearWorld(sc)
	p.add(1)
	if !p.done() {
		t.Fatal("the discarded Keep job prevents reading the remaining chunks")
	}
}

func TestArrivalDefersQuestButtonsUntilVisible(t *testing.T) {
	g := fighter()
	g.coming.begin()
	g.hear([]proto.Event{proto.TalkOpened{Quest: "polite_weeds", Talk: "stairs", Who: "pip"}})
	if !g.talkOpen() {
		t.Fatal("expected a talk")
	}
	if drawsGameUI("", false, g) {
		t.Error("the talk takes clicks during the dark part of travel")
	}
	for range wholeFrames {
		g.coming.pass(0.01, true, true)
	}
	if drawsGameUI("", false, g) {
		t.Error("the talk takes a release from the last covered frame")
	}
	g.coming.pass(0.01, true, true)
	if !drawsGameUI("", false, g) || g.wantsMouse(true, false) {
		t.Error("the visible talk needs its buttons and a free mouse")
	}
}

func TestLoadingIgnoresLookKeyWhileDetailsSettle(t *testing.T) {
	p := loadProgress{loaded: 1, total: 1}
	var a arrival
	a.start()
	a.pass(0.1, p.done(), false)
	if p.changeLook(a, true) {
		t.Error("L restarted meshing behind the loading screen")
	}
	if !p.changeLook(arrival{}, true) {
		t.Error("L did not work in play")
	}
}

func TestBenchTravelDoesNotCoverMeasuredFrames(t *testing.T) {
	old := benchSeconds
	benchSeconds = 5
	defer func() { benchSeconds = old }()
	g := fighter()
	g.hear([]proto.Event{proto.Entered{World: proto.Scene}})
	if g.at.realm != proto.Scene || g.coming.cover() != 0 {
		t.Fatal("benchmark entered a covered scene")
	}
}
