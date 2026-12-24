package main

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheServerIsToldOfTheStanceAndTheBlows(t *testing.T) {
	g := fighter()
	link := &said{}
	g.link = link
	g.turned = 1.25
	g.changeMode()
	g.attack()
	g.attack() // in the middle of the first: nothing starts, and nothing is said
	g.pass(pose.Slash.Length() + 0.05)
	g.fight.Aim(1)
	g.attack()
	g.pass(pose.Slam.Length() + 0.05)
	g.changeMode()
	want := []proto.Request{
		proto.Stance{Fighting: true},
		proto.Strike{Skill: 0, Yaw: 1.25, Seed: blowSeed(proto.Land, me, 0, 1)},
		proto.Strike{Skill: 1, Yaw: 1.25, Seed: blowSeed(proto.Land, me, 1, 2)},
		proto.Stance{Fighting: false},
	}
	if !reflect.DeepEqual(link.asked, want) {
		t.Errorf("the server was told %+v", link.asked)
	}
	// Build mode refused away from home says nothing to the server.
	g.changeMode()
	link.asked = nil
	g.player.Pos[0], g.player.Pos[2] = world.WorldSizeX/2, world.WorldSizeZ/2
	g.changeMode()
	if len(link.asked) != 0 {
		t.Errorf("a refused change was told: %+v", link.asked)
	}
}

func TestWhatTheServerSaysOfAFight(t *testing.T) {
	g := fighter()
	old := me
	me = 1
	defer func() { me = old }()
	at := [3]float64{ownX + 3, 11, ownZ}
	nan := math.NaN()
	g.hear([]proto.Event{
		proto.Stanced{Who: 2, Fighting: true}, // nobody is player 2 yet: nothing
		proto.Blow{Who: 2},
		proto.Player{Who: 2, Name: "Bob", Pos: at},
	})
	bob := g.others[2]
	if bob == nil || bob.fighting {
		t.Fatalf("Bob is %+v", bob)
	}
	g.hear([]proto.Event{proto.Stanced{Who: 2, Fighting: true}, proto.Blow{Who: 2, Skill: 1}, proto.Blow{Who: 2, Skill: 9}})
	if act, _, _, _ := bob.anim.Acting(); !bob.fighting || act != pose.Slam {
		t.Errorf("Bob's weapon is out: %v, and his body does %+v", bob.fighting, act)
	}
	g.hear([]proto.Event{proto.Stanced{Who: 2}})
	if bob.fighting {
		t.Error("Bob's weapon is still out")
	}

	// A thing, and blows on it.
	dummy := proto.Thing{ID: 1, Kind: proto.Dummy, Pos: at, Yaw: 2, Health: 100, Most: 100}
	g.hear([]proto.Event{
		dummy,
		proto.Thing{ID: 2, Kind: 77, Pos: at, Health: 1, Most: 1},                  // no kind this game knows
		proto.Thing{ID: 3, Kind: proto.Dummy, Pos: [3]float64{nan, 0, 0}, Most: 1}, // no place
		proto.Thing{ID: 4, Kind: proto.Dummy, Pos: at, Health: 5, Most: 0},         // no health to have
		proto.Thing{ID: 5, Kind: proto.Dummy, Pos: at, Health: 9, Most: 5},         // more than whole
		proto.Hurt{ID: 9, By: 1, Harm: 5, Health: 1},                               // nothing is thing 9
		proto.Hurt{ID: 1, By: 2, Harm: 10, Health: 90},
		proto.Hurt{ID: 1, By: 1, Harm: 25, Health: 65},
		proto.Hurt{ID: 1, By: 1, Harm: -4, Health: 60},  // not a blow
		proto.Hurt{ID: 1, By: 1, Harm: 4, Health: 1000}, // more than whole
	})
	d := g.things[1]
	if len(g.things) != 1 || d == nil {
		t.Fatalf("the game sees %d things", len(g.things))
	}
	if d.health != 65 || d.struck != 0 || len(d.marks) != 2 || d.marks[0] != (mark{harm: 10}) || d.marks[1] != (mark{harm: 25, mine: true, side: markSide}) {
		t.Errorf("the dummy is %+v", d)
	}
	// The marks go, and the time since the blow runs.
	g.ageThings(markTime / 2)
	g.hurts(proto.Hurt{ID: 1, By: 1, Harm: 10, Health: 55})
	g.ageThings(markTime/2 + 0.01)
	if len(d.marks) != 1 || d.marks[0].harm != 10 || d.struck < markTime/2 {
		t.Errorf("after a while the dummy is %+v", d)
	}
	// Whole again: the server says so with the thing itself.
	g.hear([]proto.Event{dummy})
	if d.health != 100 || g.things[1] != d {
		t.Errorf("made whole, the dummy is %+v", d)
	}
	// No more marks than fit, and no more things than a game keeps.
	for i := 0; i < 3*maxMarks; i++ {
		g.hurts(proto.Hurt{ID: 1, By: 2, Harm: 1, Health: 50})
	}
	if len(d.marks) != maxMarks {
		t.Errorf("%d marks show", len(d.marks))
	}
	for id := 10; id < 10+2*maxThings; id++ {
		g.sees(proto.Thing{ID: id, Kind: proto.Dummy, Pos: at, Health: 1, Most: 1})
	}
	if len(g.things) != maxThings {
		t.Errorf("the game keeps %d things", len(g.things))
	}
}

func TestASwingLandsOnADummyOnARealServer(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1, AllWeapons: true})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	var welcome proto.Welcome
	for _, e := range link.Events() {
		if w, ok := e.(proto.Welcome); ok {
			welcome = w
		}
	}
	old := me
	me = welcome.You
	defer func() { me = old }()

	at := welcome.At
	g := &game{valley: s.World(), land: s.Land(), link: link}
	g.player.Pos, g.eye = at, [3]float64{at[0], at[1] + physics.EyeHeight, at[2]}
	g.fight.Hold(combat.SwordAndShield)
	id := s.Spawn(proto.Dummy, [3]float64{at[0] + 2.5, at[1], at[2]}, 0)
	g.hear(link.Events())
	if g.things[id] == nil {
		t.Fatal("the game does not see the dummy")
	}
	g.turned = 0 // facing the dummy
	g.tell(proto.Moved{Pos: at, Yaw: 0})
	g.changeMode()
	if g.mode != fighting || !g.attack() {
		t.Fatalf("mode %v; the swing did not start", g.mode)
	}
	// The server's time is the clock's: the hit lands a third of a second on.
	for end := time.Now().Add(5 * time.Second); g.things[id].health == g.things[id].most; {
		if time.Now().After(end) {
			t.Fatal("the swing did not land in 5 s")
		}
		time.Sleep(10 * time.Millisecond)
		g.hear(link.Events())
	}
	want := combat.SwordAndShield.Basic.Harm
	d := g.things[id]
	if d.health != d.most-want || len(d.marks) != 1 || d.marks[0] != (mark{harm: want, mine: true}) {
		t.Errorf("after the swing the dummy is %+v", d)
	}
}
