package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// echoGame is a game on flat ground with a friend, Bo, and a clock of its
// own that starts at 100 s.
func echoGame(t *testing.T) (g *game, bo int, asked *[]proto.Request, now *float64) {
	t.Helper()
	g, bo, asked = charmGame(t, "")
	now = new(float64)
	*now = 100
	g.wall = func() float64 { return *now }
	g.sclock = serverClock{known: true, offset: 40} // the server is at 60
	*asked = nil
	return g, bo, asked, now
}

func emotes(asked []proto.Request) (out []proto.Emote) {
	for _, r := range asked {
		if e, ok := r.(proto.Emote); ok {
			out = append(out, e)
		}
	}
	return out
}

var standingPose = pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight()}

// A solo Echo can be the first timed event a remote game hears. Its start
// teaches the game the server's clock; a joined Echo may start on a future
// beat, so it cannot.
func TestASoloEchoTeachesTheServerClock(t *testing.T) {
	g, bo, _, now := echoGame(t)
	g.sclock = serverClock{}
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: "sprout_hop", At: 10}})
	b := g.echoes.bodies[bo]
	if !g.sclock.known || g.sclock.offset != 90 || b == nil || b.at != *now || !g.echoing(bo) {
		t.Fatalf("clock %+v, body %+v", g.sclock, b)
	}
	g.sclock = serverClock{}
	g.echoes.asked = *now
	g.hear([]proto.Event{proto.Emoted{Who: me, Echo: "sprout_hop", With: me + 1, At: 11}})
	if g.sclock.known {
		t.Error("a future joined beat taught the clock")
	}
}

// A friend's Echo moves their body from its start on the server's clock to
// its end, puts their weapon away for as long, and touches nobody else's.
func TestAFriendsEchoIsSeen(t *testing.T) {
	g, bo, _, now := echoGame(t)
	e := echo.Built().Of("sprout_hop")
	g.others[bo].fighting = true
	g.otherPose(bo, standingPose)
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: e.ID, At: 60.5}})
	if p := g.otherPose(bo, standingPose); p != standingPose || !g.echoing(bo) {
		t.Error("it moves before its beat")
	}
	*now = 100.5
	g.otherPose(bo, standingPose)
	*now += 0.45
	if p := g.otherPose(bo, standingPose); p.Hips > 0.8 || p.Knee[0] < 1 {
		t.Errorf("no squash: hips %.2f knee %.2f", p.Hips, p.Knee[0])
	}
	if p := g.ownPose(standingPose); p != standingPose {
		t.Error("the player hops too")
	}
	*now = 100.5 + e.Seconds + 0.01
	g.otherPose(bo, standingPose)
	*now += echoOut + 0.01
	if p := g.otherPose(bo, standingPose); p != standingPose || g.echoing(bo) {
		t.Error("it does not end")
	}
}

// It stops at once when the server says so, and blends out of the pose it
// was in.
func TestAStoppedEchoBlendsOut(t *testing.T) {
	g, bo, _, now := echoGame(t)
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: "roly_poly", At: 60}})
	*now += 0.1
	g.otherPose(bo, standingPose)
	*now += 1.5
	on := g.otherPose(bo, standingPose)
	g.hear([]proto.Event{proto.Emoted{Who: bo, At: 62}})
	if p := g.otherPose(bo, standingPose); math.Abs(math.Remainder(p.Tumble-on.Tumble, 2*math.Pi)) > 1e-6 {
		t.Errorf("it jumps: %.2f after %.2f", p.Tumble, on.Tumble)
	}
	last := g.otherPose(bo, standingPose)
	for range 30 {
		*now += 0.01
		p := g.otherPose(bo, standingPose)
		if d := math.Abs(math.Remainder(p.Tumble-last.Tumble, 2*math.Pi)); d > 0.2 {
			t.Fatalf("it turns %.2f in 10 ms", d)
		}
		last = p
	}
}

// The player sees their own Echo from outside, and has their view back
// after it. Walking away ends it at once.
func TestTheViewShowsThePlayersOwnEcho(t *testing.T) {
	g, _, asked, now := echoGame(t)
	g.third = false
	g.hear([]proto.Event{proto.Codex{Known: codex.Known{Found: []string{"ptoo"}}}})
	if g.doEcho("sprout_hop") || !g.doEcho("ptoo") {
		t.Fatal("it asks for what is not learned, or not for what is")
	}
	if got := emotes(*asked); len(got) != 1 || got[0] != (proto.Emote{Echo: "ptoo"}) {
		t.Fatalf("asked %+v", got)
	}
	start := func() { g.hear([]proto.Event{proto.Emoted{Who: me, Echo: "ptoo", At: *now - 40}}) }
	var charms charmsShown
	start()
	g.passEchoes(&charms)
	if !g.third {
		t.Error("the player cannot see it")
	}
	*now += 5
	g.passEchoes(&charms)
	if g.third || g.said != "" {
		t.Errorf("the view stays, or it says %q", g.said)
	}
	start()
	g.passEchoes(&charms)
	g.player.Vel[0] = 4
	g.passEchoes(&charms)
	if got := emotes(*asked); g.echoing(me) || g.third || got[len(got)-1] != (proto.Emote{}) {
		t.Error("it goes on as the player walks")
	}
}

// With no yes from the server, the player hears why nothing happens.
func TestARefusedEchoSaysSo(t *testing.T) {
	g, _, _, now := echoGame(t)
	g.echoes.known, _ = g.echoes.known.Find("ptoo")
	g.doEcho("ptoo")
	*now += echoAnswer + 0.1
	g.passEchoes(&charmsShown{})
	if g.said == "" {
		t.Error("nothing is said")
	}
}

// Y joins in with a friend near who has just started, learned or not; else
// it opens the wheel, and closes it.
func TestYJoinsInOrOpensTheWheel(t *testing.T) {
	g, bo, asked, now := echoGame(t)
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: "mud_pie", At: 60}})
	g.pressEcho()
	if got := emotes(*asked); len(got) != 1 || got[0] != (proto.Emote{Echo: "mud_pie", With: bo}) || g.echoes.wheel {
		t.Fatalf("asked %+v", got)
	}
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: "mud_pie", With: bo, At: 60.5}, proto.Emoted{Who: me, Echo: "mud_pie", With: bo, At: 60.5}})
	if _, do := g.echoOffer(); do != nil {
		t.Error("they are in it, and may join in again")
	}
	g.echoes.bodies = nil
	g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: "mud_pie", At: 60}})
	g.others[bo].pos[0] += 9
	if _, do := g.echoOffer(); do != nil {
		t.Error("from nine blocks away")
	}
	g.others[bo].pos[0] -= 9
	*now += 3.05
	g.pressEcho()
	if !g.echoes.wheel || !g.inMenu() {
		t.Error("no wheel")
	}
	g.escape()
	if g.echoes.wheel || g.menu.open {
		t.Error("Esc does not close the wheel alone")
	}
}

// The wheel owns the keys until Y or Esc closes it. In particular, Tab and
// the RPG hotkeys must not open a second menu over it in the main input loop.
func TestTheEchoWheelKeepsTheOtherKeys(t *testing.T) {
	g := &game{}
	if !g.playKeysFree(true) {
		t.Fatal("play keys are held with no wheel")
	}
	g.echoes.wheel = true
	if g.playKeysFree(true) {
		t.Error("play keys act through the Echo wheel")
	}
}

// The leaves are the player's own, go out when the server says so, and what
// was learned is said.
func TestTheLeavesLightAndGoOut(t *testing.T) {
	g, _, _, _ := echoGame(t)
	note := func(what, leaves int) {
		g.hear([]proto.Event{proto.CodexNote{What: what, Entry: "mud_pie", Leaves: leaves, At: 60}})
	}
	note(proto.CodexLeaf, 1)
	note(proto.CodexLeaf, 2)
	note(proto.CodexTry, 2)
	if g.echoes.leaves["mud_pie"] != 2 || g.echoes.leaf != "mud_pie" || triedLeaves(g.echoes.known, "mud_pie") != 2 {
		t.Errorf("leaves %v, known %+v", g.echoes.leaves, g.echoes.known)
	}
	note(proto.CodexLeaf, 0)
	if len(g.echoes.leaves) != 0 {
		t.Error("they stay lit")
	}
	note(proto.CodexFound, 0)
	if !g.echoes.known.Has("mud_pie") || g.gear.big != "New Echo! Mud Pie" || g.said != "" {
		t.Errorf("the banner %q, and it says %q", g.gear.big, g.said)
	}
}

// Each Echo shows its own small things and leaves its flowers for five
// seconds; every one has a picture.
func TestWhatEachEchoShows(t *testing.T) {
	for _, e := range echo.Built().Echoes {
		if _, err := echoPictures.ReadFile("art/echoes/" + e.ID + ".jpg"); err != nil {
			t.Error(err)
		}
		if pose.Moves[e.Clip] == nil {
			t.Errorf("%s: no movement %q in the game", e.ID, e.Clip)
		}
		g, bo, _, now := echoGame(t)
		g.hear([]proto.Event{proto.Emoted{Who: bo, Echo: e.ID, At: 60}})
		*now += e.Pop() + 0.05
		g.otherPose(bo, standingPose)
		var charms charmsShown
		looks := g.passEchoes(&charms)
		if len(looks) != 1 || looks[0].id != e.ID || looks[0].who != bo || len(looks[0].bones) != len(echoBones) {
			t.Fatalf("%s: %+v", e.ID, looks)
		}
		want := map[string]int{"ptoo": 1, "grumpy_stomp": 1, "watering_time": 7}[e.ID]
		if len(charms.flowers) != want {
			t.Errorf("%s: %d flowers, want %d", e.ID, len(charms.flowers), want)
		}
		*now += 7
		charms = charmsShown{}
		if g.passEchoes(&charms); len(charms.flowers) != 0 || len(g.echoes.bodies) != 0 {
			t.Errorf("%s: something is left", e.ID)
		}
	}
}

// Four Petal Twirls are one flower, drawn once, in their middle.
func TestFriendsMakeItGrow(t *testing.T) {
	g, bo, _, now := echoGame(t)
	other := bo + 1
	at := g.others[bo].pos
	at[0] += 4
	g.hear([]proto.Event{proto.Player{Who: other, Name: "Cat", Pos: at},
		proto.Emoted{Who: bo, Echo: "petal_twirl", With: bo, At: 60}, proto.Emoted{Who: other, Echo: "petal_twirl", With: bo, At: 60}})
	*now += 1
	for _, who := range []int{bo, other} {
		g.otherPose(who, standingPose)
	}
	big := 0
	for _, l := range g.passEchoes(&charmsShown{}) {
		if l.many > 0 {
			big++
			if l.many != 2 || math.Abs(l.mid[0]-(at[0]-2)) > 1e-6 {
				t.Errorf("%d round %v", l.many, l.mid)
			}
		}
	}
	if big != 1 {
		t.Errorf("%d big flowers", big)
	}
}

// The wheel's tiles are on the screen, clear of each other and of the
// middle, at the smallest screen the UI is drawn for.
func TestTheWheelFits(t *testing.T) {
	const w, h = 1280, 720
	n := len(echo.Built().Echoes)
	mid := ui.Rect{X: w/2 - 200, Y: h/2 - 78, W: 400, H: 156}
	apart := func(a, b ui.Rect) bool {
		return a.X+a.W <= b.X || b.X+b.W <= a.X || a.Y+a.H <= b.Y || b.Y+b.H <= a.Y
	}
	for i := range n {
		a := wheelTile(i, n, w, h)
		if a.X < 0 || a.Y < 0 || a.X+a.W > w || a.Y+a.H > h || !apart(a, mid) {
			t.Errorf("tile %d: %+v", i, a)
		}
		for j := range i {
			if !apart(a, wheelTile(j, n, w, h)) {
				t.Errorf("tiles %d and %d overlap", i, j)
			}
		}
	}
}
