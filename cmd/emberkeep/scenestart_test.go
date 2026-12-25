package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// The server puts the weapon away as a scene starts again: the game takes it
// out again, or no blow would count, and forgets what it kept itself.
func TestASceneStartsAgainReadyToFight(t *testing.T) {
	scene, err := playtest.Find("crystal_troll")
	if err != nil {
		t.Fatal(err)
	}
	s, err := server.New(server.Config{Seed: 5, Capacity: 1, Playtest: true})
	if err != nil {
		t.Fatal(err)
	}
	who, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey})
	if err != nil {
		t.Fatal(err)
	}
	oldServer, oldScene, oldMe := playtestServer, playtestScene, me
	t.Cleanup(func() { playtestServer, playtestScene, me = oldServer, oldScene, oldMe })
	playtestServer, playtestScene, me = s, scene.Clone(), who
	g := &game{mode: building}
	var told []proto.Request
	g.link = linkFunc(func(r proto.Request) { told = append(told, r) })
	g.fight.Hold(combat.SwordAndShield)
	g.fight.UseSkill(1, true)
	g.quests.props = map[questThing]proto.QuestProp{{quest: "last_brick"}: {}}
	g.sceneAgain()
	if g.mode != fighting || len(told) == 0 || told[len(told)-1] != proto.Request(proto.Stance{Fighting: true}) {
		t.Errorf("mode %v, told %v: want the weapon out", g.mode, told)
	}
	if left, _ := g.fight.Waiting(1); left != 0 || len(g.quests.props) != 0 {
		t.Errorf("a skill still waits %.1f s, or %d things of the quest are left", left, len(g.quests.props))
	}
}

// The game's own server counts at most server.MaxTick of a wait, such as the
// land's loading. A creature told of before the wait must not leave the game
// ahead of the server: its wind-ups would be over before they were drawn.
func TestTheClockIsLearntAgainAfterAWait(t *testing.T) {
	now := 100.0
	g := &game{ownServer: true, wall: func() float64 { return now }}
	g.hear([]proto.Event{proto.Vanished{ID: 1, At: 1}}) // before the land loads
	now += 8                                            // it loads, and the server counts 1 s
	g.hear(nil)
	g.hear([]proto.Event{proto.Vanished{ID: 2, At: 2}})
	if got := g.sclock.server(now); got != 2 {
		t.Errorf("the game has the server at %.1f s, and it is at 2", got)
	}
	now += 0.5 // a short wait is counted whole, and a late event changes nothing
	g.hear([]proto.Event{proto.Vanished{ID: 3, At: 2.3}})
	if got := g.sclock.server(now); got != 2.5 {
		t.Errorf("after a short wait the game has the server at %.1f s, and it is at 2.5", got)
	}
}

func TestSceneNamedFindsTheCatalogue(t *testing.T) {
	// A scene made in code, with no file.
	if s, err := sceneNamed("quest_one_boot"); err != nil || s.Quest != "one_boot" {
		t.Errorf("a made scene: %q, %v", s.Quest, err)
	}
	// One with a file has the gear that the commands give it.
	if s, err := sceneNamed("crystal_troll"); err != nil || len(s.Gear) == 0 {
		t.Errorf("the troll has %d pieces of gear, %v", len(s.Gear), err)
	}
	if _, err := sceneNamed("crystal_trol"); err == nil {
		t.Error("a wrong id gave a scene")
	}
}
