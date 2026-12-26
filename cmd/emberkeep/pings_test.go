package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party on the HUD, and its signs, on the game's side (#609).

// trio is a keeper on the land with Bo and Cat in the party, both in sight.
func trio(t *testing.T) (*game, *said) {
	t.Helper()
	g, link := fighter(), &said{}
	g.link = link
	g.cam.X, g.cam.Y, g.cam.Z = float32(g.eye[0]), float32(g.eye[1]), float32(g.eye[2])
	setNow(g, 100)
	g.sclock.hear(100, 100)
	g.hear([]proto.Event{
		proto.Player{Who: me + 1, Name: "Bo", Pos: g.player.Pos}, proto.Player{Who: me + 2, Name: "Cat", Pos: g.player.Pos},
		threeOf(me, me+1, me+2),
	})
	return g, link
}

func threeOf(who ...int) proto.Party {
	var p proto.Party
	for _, w := range who {
		p.Members = append(p.Members, proto.PartyKeeper{Who: w, Name: "Keeper"})
	}
	return p
}

func pinged(l *said) (out []proto.Ping) {
	for _, r := range l.asked {
		if p, ok := r.(proto.Ping); ok {
			out = append(out, p)
		}
	}
	return out
}

func keysOf(keys ...int32) func(int32) bool {
	return func(k int32) bool {
		for _, want := range keys {
			if k == want {
				return true
			}
		}
		return false
	}
}

func TestCommaAndANumberCallTheParty(t *testing.T) {
	g, link := trio(t)
	g.pingKeys(keysOf(pingKey))
	if !g.pings.wheel || !g.inMenu() || g.playKeysFree(true) {
		t.Fatalf("the wheel is open %v, a menu %v, the other keys free %v", g.pings.wheel, g.inMenu(), g.playKeysFree(true))
	}
	g.pingKeys(keysOf(rl.KeyThree))
	if p := pinged(link); len(p) != 1 || p[0] != (proto.Ping{What: proto.PingHeal}) || g.pings.wheel {
		t.Fatalf("asked %+v; the wheel is open %v", p, g.pings.wheel)
	}
	g.pressPing()
	if g.pings.wheel {
		t.Error("the wheel opens before the wait is over")
	}
	setNow(g, g.now()+proto.PingAgain+0.5)
	g.pressPing()
	g.pingKeys(keysOf(rl.KeyUp))
	g.pingKeys(keysOf(rl.KeyEnter))
	p := pinged(link)
	if len(p) != 2 || p[1].What != proto.PingLook || !finite3(p[1].At) || dist3(p[1].At, g.player.Pos) > proto.PingReach {
		t.Fatalf("asked %+v", p)
	}
	setNow(g, g.now()+10)
	g.pressPing()
	g.escape()
	if g.pings.wheel || g.menu.open || len(pinged(link)) != 2 {
		t.Errorf("Esc: the wheel is open %v, the menu %v, asked %d", g.pings.wheel, g.menu.open, len(pinged(link)))
	}
}

func TestTheWheelNeedsAPartyAndNoOtherMenu(t *testing.T) {
	g, _ := trio(t)
	g.hear([]proto.Event{threeOf(me)})
	if g.pressPing(); g.pings.wheel {
		t.Error("the wheel opens for a keeper alone")
	}
	g, _ = trio(t)
	g.echoes.wheel = true
	if g.pressPing(); g.pings.wheel {
		t.Error("the wheel opens over the Echoes'")
	}
	g.echoes.wheel = false
	g.pressPing()
	g.pressEcho()
	if g.echoes.wheel || !g.pings.wheel {
		t.Error("Y opens the Echoes over the signs")
	}
	if g.hear([]proto.Event{threeOf(me)}); g.pings.wheel {
		t.Error("the wheel stays without a party")
	}
}

// A sign ends on time, and with the party, the friend and the world it is
// of. A bad one never shows, and rings no bell.
func TestASignEndsWithItsTimeAndItsKeeper(t *testing.T) {
	sign := func(g *game, who, what int) proto.Pinged {
		return proto.Pinged{Who: who, What: what, At: g.player.Pos, Until: g.sclock.server(g.now()) + proto.PingShown}
	}
	for name, ends := range map[string]func(g *game){
		"its time":            func(g *game) { setNow(g, g.now()+proto.PingShown+0.1) },
		"who left the server": func(g *game) { g.hear([]proto.Event{proto.Gone{Who: me + 1}}) },
		"who left the party":  func(g *game) { g.hear([]proto.Event{threeOf(me, me+2)}) },
		"another world":       func(g *game) { g.pingsHear(proto.Entered{}) },
	} {
		g, _ := trio(t)
		g.hear([]proto.Event{sign(g, me+1, proto.PingHeal)})
		if p, on := g.pingOf(me + 1); !on || p.what != proto.PingHeal {
			t.Fatalf("Bo's sign is %+v, %v", p, on)
		}
		ends(g)
		if _, on := g.pingOf(me + 1); on {
			t.Errorf("Bo's sign outlives %s", name)
		}
	}
	g, _ := trio(t)
	h, _ := listening(t, g)
	g.hear([]proto.Event{sign(g, me+1, proto.PingFollow), sign(g, me+2, proto.PingLook), sign(g, me, proto.PingHeal)})
	heardOnly(t, h, "the three signs", "progress.ping_follow", "progress.ping_look", "progress.ping_heal")
	g.pings.by = nil
	bad := sign(g, me+1, proto.PingLook)
	bad.At[1] = math.NaN()
	g.hear([]proto.Event{sign(g, me+1, -1), sign(g, me+1, proto.Pings), sign(g, me+9, proto.PingHeal), bad})
	if len(g.pings.by) != 0 {
		t.Errorf("bad signs show: %+v", g.pings.by)
	}
	heardOnly(t, h, "bad signs")
}

// The bars say the friends' health and state outside a run too.
func TestAFriendsBarKnowsTheirState(t *testing.T) {
	g, _ := trio(t)
	g.hear([]proto.Event{proto.Vitals{Who: me + 1, Health: 40, Most: 120}, proto.Vitals{Who: me + 2, Health: 0, Most: 90}})
	if f := g.friends[me+1]; f.health != 40 || f.most != 120 || g.friendIs(me+1) != friendWell {
		t.Errorf("Bo is %+v, %v", f, g.friendIs(me+1))
	}
	if g.friendIs(me+2) != friendDown {
		t.Error("Cat with no health is not down")
	}
	g.hear([]proto.Event{proto.Gone{Who: me + 1}})
	if g.friendIs(me+1) != friendAway {
		t.Error("Bo in another world is not away")
	}
	// A new run does not forget what the server says once.
	g.hear([]proto.Event{proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonStart, Rooms: 4}})
	if g.friends[me+1].health != 40 {
		t.Errorf("in a run Bo is %+v", g.friends[me+1])
	}
	if r := (&game{}).partyRoom(); r.H != 0 {
		t.Errorf("a keeper alone has a party of %+v", r)
	}
}

// The wheel leaves the middle and the bars free, and no tile is over
// another.
func TestTheWheelOfSignsFits(t *testing.T) {
	for _, size := range hudScreens {
		w, h := size[0], size[1]
		mid := ui.Rect{X: w/2 - 60, Y: h/2 - 60, W: 120, H: 120}
		for a := range pingLooks {
			r := pingTile(a, w, h)
			for _, o := range []ui.Rect{mid, {X: 0, Y: 0, W: hudMargin + friendWide, H: h}, {X: 0, Y: fightBandTop(h), W: w, H: h}, {X: w - hudMargin - questTrackWide, Y: 0, W: 400, H: 200}} {
				if rectsMeet(r, o) {
					t.Errorf("%v: tile %d at %+v is over %+v", size, a, r, o)
				}
			}
			for b := range a {
				if rectsMeet(r, pingTile(b, w, h)) {
					t.Errorf("%v: tiles %d and %d meet", size, a, b)
				}
			}
		}
	}
}

// Wherever the friends are, their arrows stand on the screen, off all that
// is there and off each other.
func TestArrowsCoverNothing(t *testing.T) {
	for _, size := range hudScreens {
		w, h := size[0], size[1]
		for _, m := range []mode{fighting, building} {
			g := &game{mode: m}
			g.party = threeOf(me, me+1, me+2, me+3)
			taken := append(g.footBoxes(w, h), g.partyRoom(),
				ui.Rect{X: w - hudMargin - questTrackWide, Y: hudMargin, W: questTrackWide, H: 260})
			for turn := range 72 {
				a := float64(turn) * math.Pi / 36
				var edges []edgeArrow
				for i := range 3 { // close together: the worst
					s, c := math.Sincos(a + float64(i)*0.04)
					edges = append(edges, edgeArrow{pin: placePin(0, 0, w, h, -1, 9*c, 9*s), what: -1})
				}
				rs := placeArrows(edges, taken, w, h)
				for i, r := range rs {
					if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
						t.Fatalf("%v: an arrow at %+v is off the screen", size, r)
					}
					for _, o := range append(append([]ui.Rect(nil), taken...), rs[:i]...) {
						if rectsMeet(r, o) {
							t.Fatalf("%v mode %d turn %d: an arrow at %+v is over %+v", size, m, turn, r, o)
						}
					}
				}
			}
		}
	}
}

// Each sign has a sound, words and a colour of its own, and none has the
// orange of danger.
func TestSignsAreToldApart(t *testing.T) {
	seen := map[any]bool{}
	for what, l := range pingLooks {
		for _, v := range []any{l.words, l.sound, l.ink} {
			if seen[v] || v == "" {
				t.Errorf("sign %d shares %v", what, v)
			}
			seen[v] = true
		}
		if l.ink == ui.Ember || l.ink == ui.Danger || l.ink.R == 0xFF && l.ink.G < 0xA0 {
			t.Errorf("sign %d has the colour of danger", what)
		}
	}
	if l := pingLooks[proto.PingHeal]; l.ink != ui.Sky {
		t.Errorf("Need heal! is %v", l.ink)
	}
}

func TestTheWheelKeepsTheSelectionKey(t *testing.T) {
	for _, key := range []int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree, rl.KeySpace} {
		g, _ := trio(t)
		g.pressPing()
		g.keepSpace(key == rl.KeySpace)
		g.pingKeys(keysOf(key))
		if g.playKeysFree(true) {
			t.Errorf("key %d reached play on the selection frame", key)
		}
		if key == rl.KeySpace {
			g.keepSpace(true)
			if !g.quests.spaceKept {
				t.Error("holding Space after choosing jumps")
			}
		}
	}
}

func TestASignEndsWhenISwitchParties(t *testing.T) {
	for _, party := range []proto.Party{threeOf(me), threeOf(me, me+3)} {
		g, _ := trio(t)
		g.hear([]proto.Event{proto.Pinged{Who: me, What: proto.PingLook, Until: 106}, party})
		if _, on := g.pingOf(me); on {
			t.Error("my sign survived leaving its party")
		}
	}
}

func TestPingPicturesShowTheHUD(t *testing.T) {
	for _, name := range []string{"party-hud", "pings", "ping-wheel"} {
		g := fighter()
		g.third = true
		showMenu(g, name)
		if !drawsGameUI("picture.png", false, g) {
			t.Errorf("-menu %s hides the party HUD", name)
		}
	}
}

func TestPingHUDLeavesTheGoldPinClear(t *testing.T) {
	g, _ := trio(t)
	p := placePin(100, 80, 1024, 600, 10, -3, 3)
	p = g.clearPartyPin(p)
	if rectsMeet(g.partyRoom(), ui.Rect{X: p.x - pinSide/2, Y: p.y - pinSide - 14, W: pinSide, H: pinSide}) {
		t.Errorf("gold pin %+v covers the party", p)
	}
}

func TestTheWheelYieldsToRunResults(t *testing.T) {
	for _, result := range []proto.Event{
		proto.DungeonState{Run: 1, Phase: proto.DungeonFell, Rooms: 4},
		proto.DungeonState{Run: 1, Phase: proto.DungeonClear, Rooms: 4},
		proto.SparState{Run: 1, Phase: proto.SparDone, Waves: 3},
	} {
		g, link := trio(t)
		g.pressPing()
		g.hear([]proto.Event{result})
		if !g.dungeonModal() && !g.sparUI.open() {
			t.Fatalf("no result screen for %+v", result)
		}
		g.pingKeys(keysOf(rl.KeyEnter))
		if len(pinged(link)) > 0 {
			t.Errorf("Enter on %+v also sent a sign", result)
		}
	}
}
