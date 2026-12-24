package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dragon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// Every cue is of a step, a thing and one of the cast that are there, and its
// sound and its picture are the game's.
func TestEveryCueIsWhole(t *testing.T) {
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	cues := questprop.BuiltCues()
	if len(cues) == 0 {
		t.Fatal("there are no cues")
	}
	for _, err := range cues.Check(quest.Written(), func(n string) bool { return audio.Built().Events[n] != nil },
		func(n string) bool { return lib.Piece(n) != nil || questprop.IsShape(n) }) {
		t.Error(err)
	}
}

// byDragon gives a game in the set piece the dragon is in, on a step.
func byDragon(step string) *game {
	const id = "the_warm_thing"
	g := inWritten(quest.Entry{ID: id, Step: step})
	g.at.realm, g.at.scene = proto.Scene, "warm_way"
	g.settings.ReducedMotion = false
	return g
}

func (g *game) dragonStep(id string) {
	g.hear([]proto.Event{following("the_warm_thing", quest.Entry{ID: "the_warm_thing", Step: id})})
	g.passQuests(0.1)
}

// The dragon sleeps, stirs in its bad dream, hums as the song calms it, and
// then sleeps with its arms open: each as its step comes, and none skipped
// for who is there from the start.
func TestTheDragonGoesWithTheSteps(t *testing.T) {
	g := byDragon("tiptoe")
	g.passQuests(0.1)
	d := &g.quests.dragon
	if d.move() != dragon.Sleep {
		t.Fatalf("on tiptoe it does %q", d.move())
	}
	g.dragonStep("bad_dream")
	if d.move() != dragon.Stir {
		t.Errorf("in the bad dream it does %q", d.move())
	}
	for range 40 {
		g.passQuests(0.1)
	}
	if d.dim > 0.6 {
		t.Errorf("the light of the fire is %v in the bad dream", d.dim)
	}
	g.dragonStep("light_moves")
	if d.move() != dragon.Hum {
		t.Errorf("after the song it does %q", d.move())
	}
	for range int(dragon.Seconds(dragon.Hum)/0.1) + 60 {
		g.passQuests(0.1)
	}
	if d.move() != dragon.SleepOpen || d.dim < 0.9 {
		t.Errorf("then it does %q, with the light at %v", d.move(), d.dim)
	}
	if w := g.dragonNow(); w == nil || w.move != dragon.SleepOpen {
		t.Errorf("drawn is %+v", w)
	}
	g.at.realm, g.at.scene = proto.Land, ""
	if g.passQuests(0.1); d.scene != "" {
		t.Error("it is told of out in the world")
	}
}

// The egg taps back as often as the keeper tapped, after it has listened, and
// as often as they like once the step is done.
func TestTheEggTapsBack(t *testing.T) {
	g := byDragon("tuck_in")
	egg := proto.QuestProp{Quest: "the_warm_thing", Prop: "egg", Spot: 1, State: proto.PropDone, Pos: g.player.Pos}
	g.hear([]proto.Event{egg})
	g.passQuests(0.1)
	h, ok := g.questHere()
	if !ok || h.do == nil {
		t.Fatalf("by the egg there is %+v, %v", h, ok)
	}
	h.do()
	h.do()
	g.passQuests(0.5)
	if n := len(g.quests.dragon.egg); n != 0 {
		t.Errorf("it tapped back %d times, and has not listened yet", n)
	}
	for range 20 {
		g.passQuests(0.1)
	}
	if e := g.quests.dragon.egg; len(e) != 2 || e[1].at <= e[0].at {
		t.Errorf("it tapped back %+v, for two taps", e)
	}
}

// Nobody has a weapon out by the dragon; it is out again afterwards.
func TestTheWeaponIsAwayOnTiptoe(t *testing.T) {
	g := byDragon("tiptoe")
	g.mode = fighting
	g.passQuests(0.1)
	if g.weaponOut() || !g.quietStep() {
		t.Error("the weapon is out, or they may hop")
	}
	g.player.Vel = [3]float64{9, 0, 0}
	if g.passQuests(0.1); len(g.quests.bubbles) != 0 {
		t.Error("who walks is told to hush")
	}
	g.player.Vel = [3]float64{14, 0, 0}
	if g.passQuests(0.1); len(g.quests.bubbles) != 1 {
		t.Errorf("who runs has %d bubbles", len(g.quests.bubbles))
	}
	g.at.realm, g.at.scene = proto.Land, ""
	if g.passQuests(0.1); !g.weaponOut() {
		t.Error("the weapon stays away out in the world")
	}
}

// Whoever is asked first sings first, with their picture over their head: the
// lines of the song come in any order.
func TestTheLineThatIsAskedForIsSung(t *testing.T) {
	const id = "the_lullaby"
	g := inWritten(quest.Entry{ID: id, Step: "line_smith"})
	g.at.realm, g.at.scene = proto.Scene, "hall_supper"
	g.hear([]proto.Event{proto.CastAt{Who: "giant_child", Shown: true, Pos: g.player.Pos}})
	g.passQuests(0.1)
	if len(g.quests.cues.on) != 0 {
		t.Fatalf("nobody was asked, and %d cues are on", len(g.quests.cues.on))
	}
	g.hear([]proto.Event{proto.TalkOpened{Quest: id, Talk: "line_giant_child", Who: "giant_child"}})
	g.passQuests(0.1)
	if c := g.quests.cues.on; len(c) != 1 || c[0].Who != "giant_child" {
		t.Errorf("the cues are %+v", c)
	}
}

// A cue that asks the camera to look keeps it there long enough to see. Unlike
// a step's own Look, this begins from the cue when its sound and picture come.
func TestAQuestCueKeepsTheCameraLooking(t *testing.T) {
	const id = "the_lullaby"
	g := inWritten(quest.Entry{ID: id, Step: "all_together"})
	g.at.realm, g.at.scene = proto.Scene, "hall_supper"
	g.hear([]proto.Event{proto.CastAt{Who: "captain", Shown: true, Awake: true, Pos: g.player.Pos}})

	g.passQuests(0.1) // begin the step's cues
	g.passQuests(1.0) // the Captain's cue comes after one second
	if len(g.quests.people.look) != 1 {
		t.Fatalf("the cue began %d camera looks", len(g.quests.people.look))
	}
	g.passQuests(0.1)
	if len(g.quests.people.look) != 1 {
		t.Error("the cue's camera look ended on the next tick")
	}
}

// The true page comes to the Codex with what the quest gives, with the old
// line that somebody crossed out.
func TestTheTruePage(t *testing.T) {
	b, errs := codex.Load(data.Codex, "codex")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	e := b.Entry("the_true_page")
	if e == nil || e.Struck == "" {
		t.Fatalf("the page is %+v", e)
	}
	if got := b.Meet(codex.Found{}, codex.QuestOpens, truePage); !slices.Contains(got, e) {
		t.Errorf("it brings %+v", got)
	}
}

// Supper is offered at the stair lantern to who earned it, and the way home
// up there.
func TestSupperIsOffered(t *testing.T) {
	g := inWritten(quest.Entry{ID: "seat_at_the_table", Done: true})
	at, scene, ok := g.supperWay()
	if !ok {
		t.Fatal("there is no way up")
	}
	offered := func() (n int) {
		g.supperOffer(func([3]float64, float64, questHere) { n++ })
		return n
	}
	g.player.Pos = at
	if offered() != 0 {
		t.Error("it is offered to who did not earn it")
	}
	g.quests.journal.Opens = []string{supperAny}
	if offered() != 1 {
		t.Error("it is not offered at the lantern")
	}
	g.at.realm, g.at.scene = proto.Scene, scene
	if !g.atSupper() || offered() != 1 {
		t.Error("the way home is not offered up there")
	}
}

// The camera is on the egg from before the dragon's arms begin to open until a
// while after they are open, for who played it the song and for who comes in
// again as the scene plays.
func TestTheCameraStaysForTheReveal(t *testing.T) {
	const opens = 4.2 // SleepOpen's fade: how long the arms take (internal/dragon/move.go)
	for _, song := range []bool{true, false} {
		g := byDragon("bad_dream")
		if g.passQuests(0.1); !song {
			g = byDragon("light_moves")
		}
		g.dragonStep("light_moves")
		var began, seen float64 // since the arms began to open, and looked at since they were open
		looks := false
		_, scene := g.objective()
		if !scene {
			t.Fatal("she is on no step")
		}
		for at := 0.0; at < 16; at += 0.05 {
			g.passQuests(0.05)
			if g.quests.dragon.move() == dragon.SleepOpen {
				began += 0.05
			}
			if len(g.quests.people.look) == 0 {
				continue
			}
			if !looks && song && began > 0.5 {
				t.Errorf("the arms open for %.1f s before it looks", began)
			}
			if looks = true; began > opens {
				seen += 0.05
			}
		}
		if seen < 1.2 {
			t.Errorf("with the song %v: it looks at the egg for %.1f s once it is free", song, seen)
		}
	}
}
