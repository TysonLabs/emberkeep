package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestWalkingCountsStepsNotJumpsOfPlace(t *testing.T) {
	var s stats
	s.walk([3]float64{0, 5, 0}, [3]float64{0.3, 9, 0.4}) // up does not count
	s.walk([3]float64{0, 0, 0}, [3]float64{40, 0, 0})    // arriving somewhere else
	if !near(s.walked, 0.5, 1e-9) {
		t.Errorf("walked %v, want 0.5", s.walked)
	}
}

func TestStatsCountTheGamesOwnEvents(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {kind: proto.Dummy, health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if g.stats.hits != 1 {
		t.Errorf("dummy hits %d, want 1: another player's blow is not this player's", g.stats.hits)
	}
	g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{1, 2, 3}})
	g.enters(proto.Entered{World: proto.Land, At: [3]float64{1, 2, 3}})
	if g.stats.visits != 1 {
		t.Errorf("visits %d, want 1", g.stats.visits)
	}
}

func TestARollIsCountedOnceAndWalkingAddsUp(t *testing.T) {
	g := fighter()
	for i := 0; i < 20; i++ { // land on the stone
		g.tick(physics.Input{})
	}
	if !g.player.OnGround {
		t.Fatal("the player did not land")
	}
	for i := 0; i < 20; i++ { // the roll key held all through one roll
		g.tick(physics.Input{Roll: true})
	}
	if g.stats.rolls != 1 {
		t.Errorf("one held roll counted %d times", g.stats.rolls)
	}
	if g.stats.walked <= 0 {
		t.Error("rolling along the ground moved no distance")
	}
}

func TestTheWordsOfProgress(t *testing.T) {
	for in, want := range map[float64]string{0: "0 s", 59.9: "59 s", 61: "1 min", 3725: "1 h 2 min"} {
		if got := playedFor(in); got != want {
			t.Errorf("playedFor(%v) = %q, want %q", in, got, want)
		}
	}
	if blocksAway(1.4) != "1 block" || blocksAway(12.9) != "12 blocks" {
		t.Error("distance words")
	}
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	facts := g.gameFacts(aloneNoSave)
	want := map[string]string{"Where you are": "Your land", "Weapon in hand": "Sword & Shield", "Mode": "Build mode", "Friends online": "None", "World": "This world won't be saved."}
	for _, f := range facts {
		if w, ok := want[f[0]]; ok && f[1] != w {
			t.Errorf("%s: %q, want %q", f[0], f[1], w)
		}
	}
	if g.gameFacts(friends)[5][1] != "Kept on the server" {
		t.Error("a friend's server says it saves every minute, which this game cannot know")
	}
	if got := g.gameFacts(playingWhere("localhost:27400"))[5][1]; got != "Kept on the server" {
		t.Errorf("a server on this computer says %q: -save-every can change its save interval", got)
	}
	for _, tile := range g.stats.tiles() {
		if tile[1] == "" || tile[1] == "—" {
			t.Errorf("%s shows %q: every stat is counted", tile[0], tile[1])
		}
	}
}

// The Guide's Statistics page has the former Progress pane's facts and
// stats (#337), and the game menu has no Progress row.
func TestStatisticsAreInTheGuideNotTheGameMenu(t *testing.T) {
	for i := 0; i < menuRows; i++ {
		switch menuRow[i].label {
		case "Progress", "Codex", "Achievements", "Challenges":
			t.Errorf("the game menu still has %s", menuRow[i].label)
		}
	}
	if guideRows[guideStats].name != "Statistics" {
		t.Errorf("the Guide's Statistics row is %q", guideRows[guideStats].name)
	}
	for _, e := range []guideEntry{guideCodex, guideAchievements, guideChallenges} {
		if guidePanes[e].label == "" {
			t.Errorf("the Guide's %s page opens nothing", guideRows[e].name)
		}
	}
}
