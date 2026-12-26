package main

import (
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// sparrer is a player in the training grounds, standing in the Sparring
// ring, with a line to the server that keeps what it is told.
func sparrer() (*game, *said) {
	g := &game{valley: new(world.World), at: travel{realm: proto.Grounds}}
	g.vitals = vitals{health: playerMost, most: playerMost}
	g.player.Pos = [3]float64{proto.SparX + 1, 8, proto.SparZ}
	g.fight.Hold(combat.SwordAndShield)
	link := &said{}
	g.link = link
	setNow(g, 0)
	return g, link
}

// testClocks are the clocks tests hold games' time on, by game.
var testClocks = map[*game]*float64{}

// setNow sets a game's clock, in this game's seconds.
func setNow(g *game, t float64) {
	c := testClocks[g]
	if c == nil {
		c = new(float64)
		testClocks[g] = c
		g.wall = func() float64 { return *c }
	}
	*c = t
}

// spend lets dt seconds pass on a game's clock and for Sparring, as a
// frame does.
func spend(g *game, dt float64) {
	setNow(g, g.now()+dt)
	g.sparPass(dt)
}

// state tells the game where the run is, stamped at a server time.
func state(g *game, run, phase, wave, waves int, from float64) {
	g.hear([]proto.Event{proto.SparState{Run: run, Phase: phase, Wave: wave, Waves: waves, From: from}})
}

// spars gives the Spar acts the server was told.
func spars(l *said) []int {
	var out []int
	for _, r := range l.asked {
		if s, ok := r.(proto.Spar); ok {
			out = append(out, s.Act)
		}
	}
	return out
}

func TestTheRingIsAThinBandRoundTheMiddle(t *testing.T) {
	tris := ringTris(proto.SparX, proto.SparZ, sparRing, sparRingWidth, sparRingSides)
	if len(tris) != 2*sparRingSides {
		t.Fatalf("%d triangles for %d sides", len(tris), sparRingSides)
	}
	for _, tri := range tris {
		for _, p := range tri {
			r := math.Hypot(p[0]-proto.SparX, p[1]-proto.SparZ)
			if math.Abs(r-sparRing) > sparRingWidth/2+1e-9 {
				t.Fatalf("a corner %v is %.3f from the middle", p, r)
			}
		}
	}
	if ringTris(0, 0, 1, 0, 8) != nil || ringTris(0, 0, 1, 0.1, 2) != nil {
		t.Error("a ring with no width or too few sides has triangles")
	}
	// The ring is inside what the server accepts for SparStart.
	if !(sparRing < proto.SparReach) {
		t.Errorf("the ring (%v) reaches past what the server accepts (%v)", sparRing, proto.SparReach)
	}
}

func TestTabInTheRingOpensTheGuideAtSparring(t *testing.T) {
	g, _ := sparrer()
	if w := g.promptWord(); w != "Spar" {
		t.Errorf("in the ring the prompt says %q", w)
	}
	g.toggleGuide()
	if !g.at.menu || g.guide.entry != guideSparring || g.guideNote(guideSparring) != "Here" {
		t.Fatalf("Tab in the ring: Guide %v at %d", g.at.menu, g.guide.entry)
	}
	g.sparFromGuide()
	if g.sparUI.modal != modalReady || g.at.menu {
		t.Fatalf("Ready to spar? from the Guide: modal %d, Guide %v", g.sparUI.modal, g.at.menu)
	}
	if !g.inMenu() || g.promptWord() != "" {
		t.Error("with Ready to spar? open the body moves or the prompt shows")
	}
	g.sparBack()
	// Outside the ring the Guide opens at the grounds, and there is no
	// Ready to spar?.
	g.player.Pos = [3]float64{proto.SparX, 8, proto.SparZ - 8}
	if w := g.promptWord(); w != "Guide" {
		t.Errorf("outside the ring the prompt says %q", w)
	}
	g.toggleGuide()
	if !g.at.menu || g.guide.entry != guideGrounds {
		t.Errorf("Tab outside the ring: Guide %v at %d", g.at.menu, g.guide.entry)
	}
	g.sparFromGuide()
	if g.sparUI.open() {
		t.Error("Ready to spar? opened outside the ring")
	}
}

func TestTheGuideDoesNotOpenDuringARun(t *testing.T) {
	g, _ := sparrer()
	g.player.Pos = [3]float64{proto.SparX, 8, proto.SparZ - 8}
	state(g, 1, proto.SparFight, 1, 3, 10)
	if g.promptWord() != "" {
		t.Errorf("during a run the prompt says %q", g.promptWord())
	}
	g.toggleGuide()
	if g.at.menu {
		t.Error("the Guide opened during a run")
	}
}

func TestTheGuideClosesWhenAnotherPlayerStartsARun(t *testing.T) {
	g, _ := sparrer()
	g.toggleGuide()
	if !g.at.menu {
		t.Fatal("the Guide did not open before the run")
	}

	// A SparState can arrive because somebody else in the grounds pressed
	// Start while this player was reading the Guide.
	state(g, 1, proto.SparFight, 1, 3, 10)
	if g.at.menu || g.spar == nil {
		t.Errorf("after the run started: Guide %v, run %+v", g.at.menu, g.spar)
	}
}

func TestTheFirstStartShowsTheTeachingCard(t *testing.T) {
	g, link := sparrer()
	g.keepAt = filepath.Join(t.TempDir(), settingsFile)
	g.sparOpen()
	spend(g, 1)
	g.sparPrimary() // Start
	if g.sparUI.modal != modalTeach || len(spars(link)) != 0 {
		t.Fatalf("Start the first time: modal %d, told %v", g.sparUI.modal, spars(link))
	}
	if shown := g.sparShown(); shown != 0 {
		t.Errorf("the teaching card starts at fade %v, want 0", shown)
	}
	spend(g, sparFade/2)
	if shown := g.sparShown(); math.Abs(float64(shown)-0.5) > 1e-6 {
		t.Errorf("the teaching card half way through its fade is at %v", shown)
	}
	g.escape() // back to Ready to spar?
	if g.sparUI.modal != modalReady {
		t.Fatalf("Esc on the card: modal %d", g.sparUI.modal)
	}
	if shown := g.sparShown(); shown != 0 {
		t.Errorf("Ready to spar? did not begin a new fade: %v", shown)
	}
	g.sparPrimary()
	g.sparPrimary() // Go!
	if g.sparUI.open() || !reflect.DeepEqual(spars(link), []int{proto.SparStart}) {
		t.Fatalf("Go!: modal %d, told %v", g.sparUI.modal, spars(link))
	}
	// The server judges the ring from where it last heard the player is.
	if m, ok := link.asked[0].(proto.Moved); !ok || m.Pos != g.player.Pos {
		t.Errorf("before Spar the server was told %+v", link.asked[0])
	}
	if !g.settings.SeenSparringCard || !loadSettings(g.keepAt).SeenSparringCard {
		t.Error("the card was not kept as seen")
	}
	// Later starts go straight to wave 1; "How to play" opens the card.
	link.asked = nil
	g.sparOpen()
	g.sparPrimary()
	if g.sparUI.open() || !reflect.DeepEqual(spars(link), []int{proto.SparStart}) {
		t.Errorf("a later Start: modal %d, told %v", g.sparUI.modal, spars(link))
	}
	g.sparOpen()
	g.sparBack() // Back to hearth
	if g.sparUI.open() || len(spars(link)) != 1 {
		t.Error("Back to hearth on Ready to spar? did more than close it")
	}
}

func TestTheSeenCardIsKeptInTheSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	if err := saveSettings(path, settings{SeenSparringCard: true}); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(path); !got.SeenSparringCard || got.ReducedMotion {
		t.Errorf("read back %+v", got)
	}
}

func TestTheRunDrivesTheWaveDotsAndBanners(t *testing.T) {
	g, _ := sparrer()
	setNow(g, 50)
	state(g, 1, proto.SparBanner, 1, 3, 1000)
	s := g.spar
	if s == nil || s.waves.total != 3 || s.waves.cleared != 0 || s.banner.kind != bannerWave || s.banner.wave != 1 {
		t.Fatalf("wave 1's banner: %+v", s)
	}
	if s.banner.at != 50 {
		t.Errorf("the banner begins at %v, want 50 (the server's 1000 on this game's clock)", s.banner.at)
	}
	spend(g, 3)
	state(g, 1, proto.SparClear, 1, 3, 1003)
	// The cleared dot fills 400 ms in, with "Wave clear!".
	if s.waves.cleared != 0 || s.banner.kind != bannerClear || s.banner.at != 53.4 {
		t.Fatalf("at the clear: %+v", s)
	}
	spend(g, 0.39)
	if s.waves.cleared != 0 {
		t.Error("the dot filled before 400 ms")
	}
	spend(g, 0.02)
	if s.waves.cleared != 1 || s.waves.pop != wavePop {
		t.Errorf("after 400 ms: %+v", s.waves)
	}
	state(g, 1, proto.SparBanner, 2, 3, 1007)
	if s.waves.cleared != 1 || s.banner.wave != 2 {
		t.Errorf("wave 2: %+v", s)
	}
	state(g, 1, proto.SparWon, 3, 3, 1020)
	spend(g, 0.01)
	if s.waves.cleared != 3 || s.banner.kind != bannerWon {
		t.Errorf("won: %+v", s)
	}
	state(g, 1, proto.SparDone, 3, 3, 1023)
	if g.sparUI.modal != modalEnd || !g.inMenu() {
		t.Errorf("done: modal %d", g.sparUI.modal)
	}
	// The same state again changes nothing.
	at := s.banner.at
	state(g, 1, proto.SparWon, 3, 3, 1020)
	if s.banner.at != at {
		t.Error("a state heard twice started its banner again")
	}
}

func TestAgainAndBackToHearthOnTheEndScreen(t *testing.T) {
	g, link := sparrer()
	state(g, 1, proto.SparFight, 3, 3, 10)
	g.hear([]proto.Event{proto.Dodged{Who: me, ID: 9, Count: 5, At: 11}})
	state(g, 1, proto.SparDone, 3, 3, 20)
	g.sparPrimary() // Again
	if !reflect.DeepEqual(spars(link), []int{proto.SparAgain}) || g.sparUI.modal != modalEnd {
		t.Fatalf("Again: told %v, modal %d", spars(link), g.sparUI.modal)
	}
	// The new run closes the end screen, and its counts start again.
	state(g, 2, proto.SparBanner, 1, 3, 21)
	if g.sparUI.open() || g.spar.dodges.n != 0 || g.spar.run != 2 {
		t.Fatalf("the new run: modal %d, %+v", g.sparUI.modal, g.spar)
	}
	state(g, 2, proto.SparDone, 3, 3, 40)
	link.asked = nil
	g.escape() // Esc is Back to hearth
	if !reflect.DeepEqual(spars(link), []int{proto.SparLeave}) || g.spar != nil || g.sparUI.open() {
		t.Fatalf("Back to hearth: told %v, run %+v", spars(link), g.spar)
	}
	// The run the player left is shown no more, even while others play on.
	state(g, 2, proto.SparDone, 3, 3, 40)
	if g.spar != nil || g.sparUI.open() {
		t.Error("the run that was left came back")
	}
	if g.promptWord() != "Spar" {
		t.Errorf("after leaving the prompt says %q", g.promptWord())
	}
	// A run that ends takes everyone out.
	state(g, 3, proto.SparFight, 1, 3, 50)
	state(g, 0, proto.SparOff, 0, 0, 60)
	if g.spar != nil {
		t.Error("SparOff left the run going")
	}
}

func TestLeaveSparringIsAMenuRowOnlyDuringARun(t *testing.T) {
	g, link := sparrer()
	if g.rowShown(rowLeaveSpar) || g.shownRows() != menuRows-3 {
		t.Error("Leave sparring shows outside a run")
	}
	if got := nextRow(rowSettings, 1, g.rowShown); got != rowExit {
		t.Errorf("down from Settings outside a run goes to row %d", got)
	}
	g.choose(rowLeaveSpar)
	if len(link.asked) != 0 {
		t.Error("a hidden row could be chosen")
	}
	state(g, 1, proto.SparFight, 1, 3, 10)
	if !g.rowShown(rowLeaveSpar) || g.shownRows() != menuRows-2 {
		t.Error("Leave sparring does not show during a run")
	}
	if got := nextRow(rowSettings, 1, g.rowShown); got != rowLeaveSpar {
		t.Errorf("down from Settings during a run goes to row %d", got)
	}
	g.escape()
	g.choose(rowLeaveSpar)
	if !reflect.DeepEqual(spars(link), []int{proto.SparLeave}) || g.spar != nil || g.menu.open || g.sparUI.open() {
		t.Errorf("Leave sparring: told %v, run %+v, menu %v", spars(link), g.spar, g.menu.open)
	}
}

func TestLeaveSparringFadesOutAsTheMenuLooked(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.escape()
	g.menu.pass(menuFade, false)
	g.choose(rowLeaveSpar)
	if g.spar != nil || !g.menu.closing {
		t.Fatalf("run %+v, closing %v", g.spar, g.menu.closing)
	}
	// The run is over, but the menu fading out keeps its rows, so it does
	// not jump.
	if !g.rowShown(rowLeaveSpar) || g.shownRows() != menuRows-2 {
		t.Error("the menu lost the Leave sparring row as it faded out")
	}
	g.menu.pass(menuFade, false)
	if g.rowShown(rowLeaveSpar) {
		t.Error("Leave sparring shows after the run")
	}
}

func TestASparringScreenEndsTheMenuFadeWhenItOpens(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape()
	// The main loop passes the fade before it consumes server events. A
	// normal SparDone event received afterward opens the end screen now.
	g.menu.pass(menuFade/4, false)
	state(g, 1, proto.SparDone, 3, 3, 11)
	if g.sparUI.modal != modalEnd {
		t.Fatalf("SparDone opened modal %d, want the end screen", g.sparUI.modal)
	}
	if g.menu.closing || g.menu.drawn() {
		t.Error("the game menu still fades over the Sparring end screen")
	}
}

func TestHealthComesFromTheServer(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, By: 5, Harm: 12, Health: 88, At: 11}})
	if g.vitals.health != 88 || g.vitals.loss.reach(88) != playerMost {
		t.Errorf("hurt: %+v", g.vitals)
	}
	g.hear([]proto.Event{proto.PlayerHurt{Who: me + 1, By: 5, Harm: 12, Health: 10, At: 11}})
	if g.vitals.health != 88 {
		t.Error("another player's hurt took this player's health")
	}
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 100, Most: 100}})
	if g.vitals.health != 100 || g.vitals.loss.reach(100) != 100 {
		t.Errorf("vitals: %+v", g.vitals)
	}
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 50, Most: 0}})
	if g.vitals.health != 100 {
		t.Error("vitals with no most were taken")
	}
}

func TestADownedPlayerStaysAndGetsUpWhereTheServerSays(t *testing.T) {
	g, _ := sparrer()
	setNow(g, 5)
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.hear([]proto.Event{proto.Downed{Who: me, At: 12, UpAt: 15}})
	if !g.downed() || g.free() || g.vitals.health != 0 {
		t.Fatalf("downed: %v, free %v, health %d", g.downed(), g.free(), g.vitals.health)
	}
	in := g.held(physics.Input{Forward: 1, Right: 1, Jump: true, Roll: true, Sprint: true, Yaw: 2})
	if !reflect.DeepEqual(in, physics.Input{Yaw: 2}) {
		t.Errorf("a downed body takes %+v", in)
	}
	if a := upLook(g.now()+0.2, g.spar.downAt, g.spar.upAt); a != 1 {
		t.Errorf("Up you get! is at %v while down", a)
	}
	up := [3]float64{proto.SparX + 2.5, 8, proto.SparZ}
	g.hear([]proto.Event{proto.Up{Who: me, Pos: up, Yaw: 1, Health: 50, SafeUntil: 16.5}})
	if g.downed() || !g.free() || g.vitals.health != 50 {
		t.Fatalf("up: downed %v, free %v, health %d", g.downed(), g.free(), g.vitals.health)
	}
	if g.player.Pos != up || g.to != eye(&g.player) || g.turned != 1 || g.reported != up {
		t.Errorf("the body is at %v (eye %v), facing %v", g.player.Pos, g.to, g.turned)
	}
	if in := g.held(physics.Input{Forward: 1}); in.Forward != 1 {
		t.Error("the body still does not move once up")
	}
	// Another player's Up does not move this one.
	g.hear([]proto.Event{proto.Up{Who: me + 1, Pos: [3]float64{1, 2, 3}, Health: 50}})
	if g.player.Pos != up {
		t.Error("another player's Up moved this player")
	}
}

func TestAFriendWhoIsDownHasAMark(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Keeper", Pos: [3]float64{100, 8, 100}}})
	g.hear([]proto.Event{proto.Downed{Who: me + 1, At: 11, UpAt: 14}})
	if f := g.spar.fallen[me+1]; f == nil || f.rising || g.downed() || g.spar.downAt != 0 {
		t.Fatalf("a friend down: %+v; this player downed %v", g.spar.fallen, g.downed())
	}
	g.hear([]proto.Event{proto.Up{Who: me + 1, Pos: [3]float64{99, 8, 96}, Yaw: 0, Health: 50}})
	if f := g.spar.fallen[me+1]; f == nil || !f.rising || g.others[me+1].pos != [3]float64{99, 8, 96} {
		t.Errorf("the friend up: %+v, at %v", g.spar.fallen, g.others[me+1].pos)
	}
	// The friend's body gets up over 300 ms; then the entry goes.
	spend(g, downOut+0.01)
	if g.spar.fallen[me+1] != nil {
		t.Error("a friend who is up is still kept as down")
	}
}

func TestTheMarkOverAFriendHidesFarAndBehind(t *testing.T) {
	g, _ := sparrer()
	g.cam.X, g.cam.Y, g.cam.Z = 0, 0, 0
	g.cam.Yaw, g.cam.Pitch = 0, 0
	fx, _, fz := g.cam.Forward()
	ahead := func(d float64) [3]float64 { return [3]float64{float64(fx) * d, 0, float64(fz) * d} }
	if !fallenMark(&g.cam, ahead(10)) {
		t.Error("a friend 10 blocks ahead has no mark")
	}
	if fallenMark(&g.cam, ahead(friendSeen+1)) || fallenMark(&g.cam, ahead(-5)) {
		t.Error("a friend far away or behind has a mark")
	}
}

func TestCleanDodgesCountAndCheer(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 2, 3, 10)
	for n := 1; n <= 2; n++ {
		g.hear([]proto.Event{proto.Dodged{Who: me, ID: 4, Count: n, At: 11}})
	}
	if g.spar.dodges.n != 2 || !g.spar.plused || g.spar.niced {
		t.Fatalf("two dodges: %+v", g.spar)
	}
	g.hear([]proto.Event{proto.Dodged{Who: me, ID: 4, Count: 3, At: 12}})
	if !g.spar.niced || g.spar.niceAt != g.now() {
		t.Error("three in a row gave no Nice moves!")
	}
	// A hit ends the row; the count stays the server's.
	g.spar.niced = false
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, Harm: 8, Health: 92, At: 13}})
	for n := 4; n <= 5; n++ {
		g.hear([]proto.Event{proto.Dodged{Who: me, ID: 4, Count: n, At: 14}})
	}
	if g.spar.niced || g.spar.dodges.n != 5 {
		t.Errorf("after a hit: niced %v, count %d", g.spar.niced, g.spar.dodges.n)
	}
	g.hear([]proto.Event{proto.Dodged{Who: me + 1, ID: 4, Count: 9, At: 14}})
	if g.spar.dodges.n != 5 {
		t.Error("another player's dodge counted")
	}
	g.hear([]proto.Event{proto.Embers{Who: me, Dodges: 5, Embers: 2}})
	if r := g.spar.result; !r.got || r.embers != 2 || r.dodges != 5 {
		t.Errorf("embers: %+v", r)
	}
}

func TestTheClockKeepsTheSmallestOffset(t *testing.T) {
	var c serverClock
	c.hear(10, 100) // arrived late: offset -90 at most
	c.hear(11, 102) // nearer: -91
	c.hear(20, 105) // late again: -85 is not smaller
	if c.offset != -91 || c.local(102) != 11 {
		t.Errorf("offset %v", c.offset)
	}
	c.hear(21, math.NaN())
	if c.offset != -91 {
		t.Error("a stamp that is not a number moved the clock")
	}
}

func TestIgnoredSparStatesStillSetTheClock(t *testing.T) {
	g, _ := sparrer()
	setNow(g, 10)
	state(g, 1, proto.SparFight, 1, 3, 100)
	g.sparUI.left = 2
	setNow(g, 12)
	state(g, 2, proto.SparFight, 1, 3, 103)
	if g.sclock.offset != -91 || g.spar.run != 1 {
		t.Errorf("left run: offset %v, shown run %d", g.sclock.offset, g.spar.run)
	}
	// SparOff is not stamped: the server sends it with no time (From 0),
	// so it leaves the clock as it was.
	setNow(g, 13)
	state(g, 0, proto.SparOff, 0, 0, 105)
	if g.sclock.offset != -91 || g.spar != nil {
		t.Errorf("SparOff: offset %v, run %+v", g.sclock.offset, g.spar)
	}
}

func TestStampedFeedbackUsesTheEventTime(t *testing.T) {
	g, _ := sparrer()
	setNow(g, 10)
	state(g, 1, proto.SparFight, 1, 3, 100) // server 100 is local 10
	spend(g, 2)

	// These events arrive two seconds after their server stamp. Their short
	// feedback is therefore already over; packet arrival must not restart it.
	g.hear([]proto.Event{proto.Dodged{Who: me, ID: 4, Count: 1, At: 100}})
	if g.spar.plusAt != 10 || g.spar.dodges.since != 2 {
		t.Errorf("a delayed dodge began at %v with counter age %v", g.spar.plusAt, g.spar.dodges.since)
	}
	if alpha, _ := plusLook(g.now()-g.spar.plusAt, false); alpha != 0 {
		t.Errorf("a delayed dodge restarted +1 at opacity %v", alpha)
	}

	g.hear([]proto.Event{proto.Downed{Who: me, At: 100, UpAt: 103}})
	if g.spar.downAt != 10 || !g.spar.wasDowned {
		t.Errorf("a delayed down began at %v, wasDowned %v", g.spar.downAt, g.spar.wasDowned)
	}

	g.vitals.health = playerMost
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, Health: 80, At: 100}})
	if g.vitals.loss.age != 2 {
		t.Errorf("a delayed health trail has age %v", g.vitals.loss.age)
	}
}

func TestADownAtLocalTimeZeroStillShowsUpYouGet(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 100)
	g.hear([]proto.Event{proto.Downed{Who: me, At: 100, UpAt: 103}})
	if !g.spar.wasDowned || upLook(g.now(), g.spar.downAt, g.spar.upAt) != 0 {
		t.Fatalf("down at local zero was not recorded: %+v", g.spar)
	}
	spend(g, upIn)
	if upLook(g.now(), g.spar.downAt, g.spar.upAt) != 1 {
		t.Error("Up you get! did not fade in after a down at local time zero")
	}
}

func TestComingIntoAWorldForgetsTheRun(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparDone, 3, 3, 10)
	g.sparUI.left = 7
	g.hear([]proto.Event{proto.Entered{World: proto.Land, At: [3]float64{1, 2, 3}}})
	if g.spar != nil || g.sparUI.open() || g.sparUI.left != 0 || g.sclock.known {
		t.Errorf("after Entered: %+v, %+v", g.spar, g.sparUI)
	}
}

func TestBadSparStatesAreIgnored(t *testing.T) {
	g, _ := sparrer()
	for _, e := range []proto.SparState{
		{Run: 1, Phase: 9, Wave: 1, Waves: 3},
		{Run: 1, Phase: proto.SparFight, Wave: 4, Waves: 3},
		{Run: 1, Phase: proto.SparFight, Wave: 1, Waves: 99},
		{Run: 1, Phase: proto.SparFight, Wave: 1, Waves: 3, From: math.Inf(1)},
	} {
		g.hear([]proto.Event{e})
		if g.spar != nil {
			t.Errorf("%+v started a run", e)
			g.spar = nil
		}
	}
}

func TestTheBannerSlidesInHoldsAndFades(t *testing.T) {
	if a, up := bannerLook(0, false); a != 0 || up != bannerRise {
		t.Errorf("at the start: %v %v", a, up)
	}
	if a, up := bannerLook(bannerIn/2, false); a != 0.5 || up <= 0 || up >= bannerRise/2 {
		t.Errorf("half way in: %v %v (an ease-out is past half way)", a, up)
	}
	if a, up := bannerLook(bannerIn/2, true); up != 0 || a != 0.5 {
		t.Errorf("reduced motion: %v %v", a, up)
	}
	if a, up := bannerLook(bannerIn+1, false); a != 1 || up != 0 {
		t.Errorf("holding: %v %v", a, up)
	}
	if a, _ := bannerLook(bannerIn+bannerHold+bannerOut/2, false); a != 0.75 {
		t.Errorf("half way out: %v, want 0.75 (ease-in)", a)
	}
	if a, _ := bannerLook(2.44, false); a != 0 {
		t.Errorf("after 2440 ms: %v", a)
	}
	if bannerIn+bannerHold+bannerOut != 2.44 {
		t.Error("the banner does not last the spec's 2440 ms")
	}
}

func TestThePartsOverTheCounter(t *testing.T) {
	if a, r := plusLook(0.04, false); a != 0.5 || r <= 0 {
		t.Errorf("+1 at 40 ms: %v %v", a, r)
	}
	if a, r := plusLook(0.5, true); a != 1 || r != plusRise {
		t.Errorf("+1 with reduced motion: %v %v", a, r)
	}
	if a, _ := plusLook(plusTime-0.1, false); math.Abs(float64(a)-0.5) > 1e-6 {
		t.Errorf("+1 100 ms before its end: %v", a)
	}
	if a, _ := plusLook(plusTime, false); a != 0 {
		t.Error("+1 shows past 900 ms")
	}
	for _, c := range []struct {
		age  float64
		want float32
	}{{0.06, 0.5}, {0.12, 1}, {1.32, 1}, {1.42, 0.5}, {1.52, 0}} {
		if a := holdLook(c.age, niceIn, niceHold, niceOut); math.Abs(float64(a-c.want)) > 1e-6 {
			t.Errorf("Nice moves! at %v: %v, want %v", c.age, a, c.want)
		}
	}
}

func TestUpYouGetHoldsAtLeastItsTime(t *testing.T) {
	if a := upLook(10.06, 10, 0); a != 0.5 {
		t.Errorf("fading in: %v", a)
	}
	if a := upLook(13, 10, 0); a != 1 {
		t.Errorf("still down: %v", a)
	}
	// Up at 13: it fades out over 200 ms from then.
	if a := upLook(13.1, 10, 13); math.Abs(float64(a)-0.5) > 1e-6 {
		t.Errorf("getting up: %v", a)
	}
	if a := upLook(13.3, 10, 13); a != 0 {
		t.Errorf("after: %v", a)
	}
	// Up at once: it still holds 1.5 seconds after its fade in.
	if a := upLook(11.5, 10, 10.5); a != 1 {
		t.Errorf("a quick Up cut it short: %v", a)
	}
}

func TestTheEmbersPopOneAfterAnother(t *testing.T) {
	if a, s := emberLook(0, 0, false); a != 0 || s != emberSmall {
		t.Errorf("before: %v %v", a, s)
	}
	peak := float32(0)
	for ms := 0; ms <= 320; ms++ {
		_, s := emberLook(float64(ms)/1000, 0, false)
		peak = max(peak, s)
	}
	if math.Abs(float64(peak)-emberBig) > 0.005 {
		t.Errorf("the pop peaks at %v, want 1.15", peak)
	}
	if a, s := emberLook(emberPop, 0, false); a != 1 || s != 1 {
		t.Errorf("landed: %v %v", a, s)
	}
	// The second starts 180 ms after the first.
	if a, _ := emberLook(emberStep, 1, false); a != 0 {
		t.Error("the second ember began with the first")
	}
	if _, s := emberLook(0.1, 0, true); s != 1 {
		t.Error("the ember scales with reduced motion")
	}
	// The goal row and line come after the last lit ember lands.
	if restLook(0.67, 3) != 0 || restLook(0.68+sparFade, 3) != 1 || restLook(0.32+sparFade, 1) != 1 {
		t.Error("the rest of the end screen does not wait for the embers")
	}
	if wavePop != 0.2 {
		t.Errorf("the wave dot pops over %v s, the spec says 200 ms", wavePop)
	}
}

func TestEmberGoalsAndWords(t *testing.T) {
	for _, c := range []struct{ dodges, waves, embers int }{{0, 3, 1}, {3, 3, 1}, {4, 3, 2}, {8, 3, 3}, {4, 4, 1}, {5, 4, 2}, {10, 4, 3}} {
		if got := embersFor(c.dodges, c.waves); got != c.embers {
			t.Errorf("%d dodges in %d waves: %d embers, want %d", c.dodges, c.waves, got, c.embers)
		}
	}
	if have, need, show := goalRow(2, 1, 3); !show || have != 2 || need != 4 {
		t.Errorf("1 ember, 2 dodges: %d / %d %v", have, need, show)
	}
	if have, need, show := goalRow(6, 2, 3); !show || have != 6 || need != 8 {
		t.Errorf("2 embers, 6 dodges: %d / %d %v", have, need, show)
	}
	if _, _, show := goalRow(9, 3, 3); show {
		t.Error("the goal row shows with all three embers")
	}
	for n, want := range map[int]string{1: "Well done, keeper!", 2: "Great dodging!", 3: "Amazing! All three embers!"} {
		if got := endLine(n); got != want {
			t.Errorf("%d embers: %q", n, got)
		}
	}
}

func TestTheScreensAreWhereTheSpecPutsThem(t *testing.T) {
	first, later := planReady(false), planReady(true)
	if first.panel != (ui.Rect{X: 380, Y: 200, W: 520, H: 304}) || first.start != (ui.Rect{X: 500, Y: 356, W: 280, H: 64}) ||
		first.back != (ui.Rect{X: 530, Y: 432, W: 220, H: 48}) || first.how != (ui.Rect{}) || first.titleY != 240 {
		t.Errorf("the first Ready to spar?: %+v", first)
	}
	if later.panel != (ui.Rect{X: 380, Y: 160, W: 520, H: 392}) || later.start.Y != 324 || later.back.Y != 400 ||
		later.how != (ui.Rect{X: 560, Y: 456, W: 160, H: 48}) || later.titleY != 224 {
		t.Errorf("a later Ready to spar?: %+v", later)
	}
	// Every button is at least the least target, and inside its panel.
	for _, r := range []ui.Rect{first.start, first.back, later.how, teachGo, endAgain, endBack} {
		if r.H < ui.MinTarget {
			t.Errorf("%+v is smaller than the least target", r)
		}
	}
	for _, c := range []struct{ in, out ui.Rect }{{first.back, first.panel}, {later.how, later.panel}, {teachGo, teachPanel}, {endBack, endPanel}} {
		if c.in.X < c.out.X || c.in.Y < c.out.Y || c.in.X+c.in.W > c.out.X+c.out.W || c.in.Y+c.in.H > c.out.Y+c.out.H {
			t.Errorf("%+v is outside its panel %+v", c.in, c.out)
		}
	}
	// The last button of a screen keeps the panel's padding under it, and the
	// title is clear of the portraits (#542).
	for _, c := range []struct{ in, out ui.Rect }{{first.back, first.panel}, {later.how, later.panel}, {teachGo, teachPanel}, {endBack, endPanel}} {
		if gap := c.out.Y + c.out.H - c.in.Y - c.in.H; gap < 24 {
			t.Errorf("%+v is %v from the foot of its panel, want 24 or more", c.in, gap)
		}
	}
	for _, p := range []readyPlan{first, later} {
		if p.titleY+20+8 > p.folkY {
			t.Errorf("the title at %v is on the portraits at %v", p.titleY, p.folkY)
		}
	}
	// The spec's banner widths, from its text widths.
	if w := bannerWidth(2, 131, 0); w != 283 {
		t.Errorf("Wave 1 is %v wide, want 283", w)
	}
	if w := bannerWidth(1, 140, tagWide); w != 331 {
		t.Errorf("Wave 4 with Bonus! is %v wide, want 331", w)
	}
	if w := bannerWidth(0, 100, 0); w != 148 {
		t.Errorf("a banner with no icons is %v wide", w)
	}
	if n := len(waveFolk(3)); n != 3 || waveFolk(9) != nil {
		t.Error("the wave banners show the wrong creatures")
	}
}

func TestTheSparScreenPicturesComeFromEvents(t *testing.T) {
	for name := range sparScreens {
		g, _ := sparrer()
		showSpar(g, name, -1)
		switch name {
		case "ready", "ready-later":
			if g.sparUI.modal != modalReady {
				t.Errorf("%s: modal %d", name, g.sparUI.modal)
			}
		case "teach":
			if g.sparUI.modal != modalTeach {
				t.Errorf("%s: modal %d", name, g.sparUI.modal)
			}
		case "end1", "end2", "end3":
			if want := int(name[3] - '0'); g.sparUI.modal != modalEnd || g.spar.result.embers != want {
				t.Errorf("%s: modal %d, %+v", name, g.sparUI.modal, g.spar.result)
			}
		case "hurt":
			if len(g.vitals.marks) != 2 || g.vitals.health != 80 {
				t.Errorf("%s: %d harm marks, health %d; want 2 and 80", name, len(g.vitals.marks), g.vitals.health)
			}
		case "up":
			if !g.downed() {
				t.Errorf("%s: not down", name)
			}
		case "duel-page":
			if len(g.duelMates()) != 3 || g.duel.on {
				t.Errorf("%s: %d to ask", name, len(g.duelMates()))
			}
		case "duel-asked", "duel-count", "duel-fight", "duel-out", "duel-over":
			if title, _ := g.duelWords(); title == "" || g.duel.side(me) < 0 || len(g.duel.scores) != 3 {
				t.Errorf("%s: the card says %q", name, title)
			}
		case "friend":
			if g.spar.fallen[me+1] == nil {
				t.Errorf("%s: no friend down", name)
			}
		default:
			if g.spar == nil {
				t.Errorf("%s: no run", name)
			} else if name != "dodge" {
				if a, _ := bannerLook(g.now()-g.spar.banner.at, false); a != 1 {
					t.Errorf("%s: the banner is at %v", name, a)
				}
			}
		}
	}
}

func TestTheHurtPictureLetsItsHarmMarksExpire(t *testing.T) {
	g, _ := sparrer()
	showSpar(g, "hurt", markTime)
	if len(g.vitals.marks) != 0 {
		t.Errorf("hurt picture at markTime still shows %+v", g.vitals.marks)
	}
}

func TestAnUpWithNoDownedShowsNoUpYouGet(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 1, 3, 10)
	g.hear([]proto.Event{proto.Up{Who: me, Pos: [3]float64{proto.SparX, 8, proto.SparZ + 2.5}, Health: 50}})
	if g.spar.downAt != 0 || g.spar.upAt != 0 {
		t.Errorf("an Up heard alone started Up you get!: %v %v", g.spar.downAt, g.spar.upAt)
	}
}

func TestTheEndScreenClosesOnSparOff(t *testing.T) {
	g, link := sparrer()
	state(g, 1, proto.SparDone, 3, 3, 10)
	if g.sparUI.modal != modalEnd {
		t.Fatal("no end screen")
	}
	g.changingMode = false
	// The server ends the end screen after 30 s, or once everyone has
	// picked: SparOff.
	state(g, 0, proto.SparOff, 0, 0, 40)
	if g.spar != nil || g.sparUI.open() || g.inMenu() || len(link.asked) != 0 {
		t.Errorf("after SparOff: run %+v, modal %d, told %v", g.spar, g.sparUI.modal, link.asked)
	}
	if !g.changingMode {
		t.Error("the click that closed the screen could also be a blow")
	}
	if g.promptWord() != "Spar" {
		t.Errorf("after SparOff the prompt says %q", g.promptWord())
	}
}

func TestBeingDownedEndsTheNiceMovesRow(t *testing.T) {
	g, _ := sparrer()
	state(g, 1, proto.SparFight, 2, 3, 10)
	dodge := func(n int) { g.hear([]proto.Event{proto.Dodged{Who: me, ID: 4, Count: n, At: 11}}) }
	dodge(1)
	dodge(2)
	g.hear([]proto.Event{proto.Downed{Who: me, At: 12, UpAt: 15}})
	g.hear([]proto.Event{proto.Up{Who: me, Pos: [3]float64{proto.SparX + 2.5, 8, proto.SparZ}, Health: 50}})
	dodge(3)
	if g.spar.niced || g.spar.streak != 1 {
		t.Errorf("a dodge after being down cheered: niced %v, row %d", g.spar.niced, g.spar.streak)
	}
	dodge(4)
	dodge(5)
	if !g.spar.niced {
		t.Error("three clean dodges after getting up gave no Nice moves!")
	}
}

func TestTheDownedSitLowersSwaysAndGetsUp(t *testing.T) {
	// 0 to 250 ms down, with an ease-out; held; 300 ms back up.
	if downShare(9.9, 10, 0, false) != 0 || downShare(10, 10, 0, false) != 0 || downShare(10.25, 10, 0, false) != 1 || downShare(12, 10, 0, false) != 1 {
		t.Error("the sit does not take 250 ms")
	}
	if s := downShare(10.125, 10, 0, false); s <= 0.5 || s >= 1 {
		t.Errorf("half way down the sit is %v: it eases out", s)
	}
	if downShare(13, 10, 13, true) != 1 || math.Abs(downShare(13.15, 10, 13, true)-0.5) > 1e-9 || downShare(13.3, 10, 13, true) != 0 {
		t.Error("getting up does not take 300 ms")
	}
	// Up before the sit was whole goes back from where it was.
	if downShare(13, 10, 13, false) != 1 {
		t.Error("the body rose while still down")
	}
	if s := downShare(10.1, 10, 10.1, true); s >= 1 || s <= 0 {
		t.Errorf("an early Up starts from %v", s)
	}
	// The pose: hips 0.4 lower, tipped 10° back, arms down, feet under.
	stand := pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight(), Arm: [2]float64{0.5, -0.3}, Elbow: [2]float64{1, 1}}
	sat := downPose(stand, 1, 0)
	if math.Abs(stand.Hips-sat.Hips-downDrop) > 1e-9 || math.Abs(sat.Lean+downTilt) > 1e-9 {
		t.Errorf("sat: hips %v (from %v), lean %v", sat.Hips, stand.Hips, sat.Lean)
	}
	if sat.Arm != [2]float64{} || sat.Elbow != [2]float64{} {
		t.Errorf("the arms are not down: %v %v", sat.Arm, sat.Elbow)
	}
	twisted := stand
	twisted.WristRoll, twisted.ChestTwist, twisted.ShoulderUp, twisted.AutoBendOff, twisted.BladeEdge = [2]float64{1, -1}, 0.4, [2]float64{0.2, 0.1}, 1, 2
	if sat := downPose(twisted, 1, 0); sat.WristRoll != [2]float64{} || sat.ChestTwist != 0 || sat.ShoulderUp != [2]float64{} || sat.AutoBendOff != 0 || sat.BladeEdge != 0 {
		t.Errorf("rig v2's joints are not let go: %v %v %v %v %v", sat.WristRoll, sat.ChestTwist, sat.ShoulderUp, sat.AutoBendOff, sat.BladeEdge)
	}
	if half := downPose(twisted, 0.5, 0); half.AutoBendOff != 0.5 {
		t.Errorf("half way down AutoBendOff is %v, want it half let go", half.AutoBendOff)
	}
	b := pose.Standard
	knee := b.Thigh*math.Cos(sat.Hip[0]) + b.Shin*math.Cos(sat.Hip[0]-sat.Knee[0])
	if math.Abs(b.Thigh+b.Shin-knee-downDrop) > 1e-9 {
		t.Errorf("the legs lower the hips %v, want %v", b.Thigh+b.Shin-knee, downDrop)
	}
	if forward := b.Thigh*math.Sin(sat.Hip[0]) + b.Shin*math.Sin(sat.Hip[0]-sat.Knee[0]); math.Abs(forward) > 0.1 {
		t.Errorf("the feet are %v from under the hips", forward)
	}
	if downPose(stand, 0, 0.2) != stand {
		t.Error("no sit changed the pose")
	}
	// The sway: ±3° on a 1.6 s loop; none with reduced motion.
	if a := swayAngle(10+swayLoop/4, 10, 1, false); math.Abs(a-swayMost) > 1e-9 {
		t.Errorf("the sway peaks at %v", a)
	}
	if swayAngle(10+swayLoop/4, 10, 1, true) != 0 {
		t.Error("the body sways with reduced motion")
	}
}

func TestTheDownedFeetStayOnTheGroundWhileSitting(t *testing.T) {
	stand := pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight()}
	for _, share := range []float64{0.1, 0.25, 0.5, 0.75, 1} {
		sat := downPose(stand, share, 0)
		for side, sole := range sat.Soles() {
			if math.Abs(sole) > 1e-9 {
				t.Errorf("at share %v, sole %d is %v blocks above the ground", share, side, sole)
			}
		}
	}
	// A down can start before the animator has settled from a long stride.
	stride := pose.Pose{Body: pose.Standard, Hip: [2]float64{-1.2, -1.2}}
	before := stride.Soles()
	stride.Hips -= min(before[0], before[1])
	sat := downPose(stride, 0.75, 0)
	for side, sole := range sat.Soles() {
		if sole < -1e-9 {
			t.Errorf("a stride put sole %d %v blocks through the ground", side, -sole)
		}
	}
}

func TestGettingUpReversesTheSwayFromWhereItWas(t *testing.T) {
	down, up := 10.0, 10.0+swayLoop/4 // Up arrives at the positive peak.
	if got, want := fallSway(up+downOut/2, down, up, 0.5, true, false), swayMost/2; math.Abs(got-want) > 1e-9 {
		t.Errorf("halfway up the sway is %v, want %v", got, want)
	}
}

func TestTheDownedBodySitsInBothViews(t *testing.T) {
	g, _ := sparrer()
	setNow(g, 20)
	state(g, 1, proto.SparFight, 1, 3, 20)
	g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Keeper", Pos: [3]float64{100, 8, 100}}})
	g.hear([]proto.Event{proto.Downed{Who: me, At: 20, UpAt: 23}, proto.Downed{Who: me + 1, At: 20, UpAt: 23}})
	spend(g, 1)
	stand := pose.Pose{Body: pose.Standard, Hips: pose.Standard.HipHeight()}
	if p := g.ownPose(stand); math.Abs(stand.Hips-p.Hips-downDrop) > 1e-9 {
		t.Errorf("the own body's hips are %v", p.Hips)
	}
	if p := g.otherPose(me+1, stand); math.Abs(stand.Hips-p.Hips-downDrop) > 1e-9 {
		t.Errorf("the friend's hips are %v", p.Hips)
	}
	if p := g.otherPose(me+2, stand); p != stand {
		t.Error("a player who is not down sits")
	}
	// In first person the view lowers with the body.
	g.eye = [3]float64{100, 10, 100}
	g.aim()
	if math.Abs(float64(g.cam.Y)-(10-downDrop)) > 1e-5 {
		t.Errorf("the first-person view is at %v", g.cam.Y)
	}
	g.hear([]proto.Event{proto.Up{Who: me, Pos: [3]float64{proto.SparX + 2.5, 8, proto.SparZ}, Health: 50}})
	spend(g, downOut)
	if g.downDrop() != 0 || g.ownPose(stand) != stand {
		t.Error("the body is still down after getting up")
	}
}

// The creatures and the Sparring screens keep one offset from the
// server's clock (#185): a stamped event either side hears moves it for
// both, so a banner and a creature's cue stamped at one server time show
// at one moment in this game.
func TestOneServerClockForCreaturesAndScreens(t *testing.T) {
	// A creature's late WindUp, then a Sparring event heard sooner: the
	// screen's event moves the offset the creature's telegraph uses.
	creatureModelsForTest(t)
	g, _ := sparrer()
	feet := [3]float64{proto.SparX + 4, 8, proto.SparZ}
	setNow(g, 10.5)
	g.hear([]proto.Event{
		proto.Thing{ID: 5, Kind: proto.Sproutling, Pos: feet, Health: 30, Most: 30}, // no spawn cue: no stamp
		proto.WindUp{ID: 5, Attack: proto.SeedlingHop, Form: proto.Circle, At: feet, Radius: 1.5, Start: 100, WindUp: 3},
	})
	if g.sclock.offset != -89.5 {
		t.Fatalf("after the WindUp the offset is %v", g.sclock.offset)
	}
	setNow(g, 11.25)
	state(g, 1, proto.SparBanner, 1, 3, 101.25) // heard at once: -90
	if g.sclock.offset != -90 {
		t.Errorf("after the SparState the offset is %v, want -90", g.sclock.offset)
	}
	if ts := g.telegraphs(g.now()); len(ts) != 1 || ts[0].Start != 10 {
		t.Errorf("the telegraph starts at %+v, want 10 on this game's clock", ts)
	}
	if g.spar == nil || g.spar.banner.at != 11.25 {
		t.Errorf("the banner shows from %+v", g.spar)
	}

	// The other way round: a Sparring event heard late, then a creature's
	// event heard sooner moves the offset the screens use.
	g, _ = sparrer()
	setNow(g, 20.5)
	g.hear([]proto.Event{proto.Dodged{Who: me + 1, ID: 4, Count: 1, At: 100}})
	setNow(g, 21)
	g.hear([]proto.Event{proto.Landed{ID: 5, At: 101}}) // heard at once: -80
	if g.sclock.offset != -80 {
		t.Fatalf("after the Landed the offset is %v, want -80", g.sclock.offset)
	}
	state(g, 1, proto.SparClear, 1, 3, 100.5)
	if g.spar == nil || g.spar.fillAt != 20.5+clearDelay {
		t.Errorf("the clear fills at %+v, want %v", g.spar, 20.5+clearDelay)
	}
}
