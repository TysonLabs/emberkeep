package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/rack"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// byTheRack is the game of a new keeper before the rack of a land.
func byTheRack(l worldgen.Land) (*game, *said) {
	g, link := newcomer()
	g.land, g.valley = l, new(world.World)
	at, _ := l.StarterRack()
	g.player.Pos = [3]float64{at[0], at[1], at[2] + 2}
	return g, link
}

// F by the rack opens the picker, in a new world and in an old one, and each
// key takes its weapon.
func TestTheRackAsksForTheWeaponThatIsPicked(t *testing.T) {
	for _, l := range []worldgen.Land{worldgen.FreshHome(7, 1), worldgen.FreshOld(7, 1)} {
		for i, c := range rack.Built() {
			g, link := byTheRack(l)
			if w := g.promptWord(); w != rackTake {
				t.Fatalf("the prompt says %q", w)
			}
			g.pressUse()
			if !g.talkOpen() || g.quests.talk.talk.ID != wakePick || g.promptWord() != "" || !g.inMenu() {
				t.Fatalf("F brings %+v", g.quests.talk)
			}
			g.pressTalk(questKey{answer: i + 1}) // too soon: it was held from before
			g.quests.talk.age = 1
			for _, k := range []questKey{{next: true}, {answer: 5}, {answer: 9}} {
				g.pressTalk(k)
			}
			if len(link.asked) != 0 || g.quests.talk == nil {
				t.Fatalf("it asks %+v", link.asked)
			}
			g.pressTalk(questKey{answer: i + 1})
			if want := (proto.ArrivalAct{Act: proto.ArrivalTake, Type: c.Type}); len(link.asked) != 1 || link.asked[0] != want || g.quests.talk != nil {
				t.Errorf("key %d asks %+v, want %+v", i+1, link.asked, want)
			}
		}
	}
}

func TestEscLeavesTheRack(t *testing.T) {
	g, link := byTheRack(worldgen.FreshHome(7, 1))
	g.pressUse()
	g.escape()
	if g.quests.talk != nil || len(link.asked) != 0 || !g.rackHere() {
		t.Errorf("then %+v, asked %+v", g.quests.talk, link.asked)
	}
}

// The rack is for a keeper with no weapon at all, by it and on their feet.
func TestTheRackHasNoPromptForOthers(t *testing.T) {
	for name, set := range map[string]func(g *game){
		"has a weapon":  func(g *game) { g.progress.Character.Unlock(progress.Spear) },
		"too far":       func(g *game) { g.player.Pos[0] += rackUse },
		"over it":       func(g *game) { g.player.Pos[1] += rackHigh + 1 },
		"in the ground": func(g *game) { g.at.realm = proto.Grounds },
		"flying":        func(g *game) { g.flying = true },
		"not heard yet": func(g *game) { g.quests.heard = false },
	} {
		g, link := byTheRack(worldgen.FreshHome(7, 1))
		if set(g); g.rackHere() || g.useRack() || g.quests.talk != nil || len(link.asked) != 0 {
			t.Errorf("%s: the rack opens", name)
		}
	}
}

// With a weapon from the rack Pip offers the lesson of another first, and the
// lesson of that one last, but before what comes after the lessons.
func TestPipOffersTheOtherLessonsAfterTheRack(t *testing.T) {
	for own, want := range map[progress.Type]string{progress.SwordShield: "hats_off", progress.Bow: "small_fire"} {
		g, _ := byTheRack(worldgen.FreshHome(7, 1))
		g.progress.Character.Unlock(own)
		if p, ok := g.pointed(); !ok || p.quest == nil || p.quest.ID != want {
			t.Errorf("with %v it points at %+v, want %s", own, p.quest, want)
		}
		g.player.Pos = [3]float64{0, 8, 5} // by Pip
		if g.pipWakes(); g.quests.talk == nil || g.quests.talk.talk.ID != wakeBack {
			t.Errorf("with %v Pip says %+v", own, g.quests.talk)
		}
	}
	g, _ := byTheRack(worldgen.FreshHome(7, 1))
	g.progress.Character = progress.New()
	var j quest.Journal
	for _, id := range []string{"hats_off", "burn_the_soup", "poorly_dummy"} {
		j = j.With(quest.Entry{ID: id, Done: true})
	}
	g.questHears(proto.Journal{Journal: j})
	if p, ok := g.pointed(); !ok || p.quest == nil || p.quest.ID != "small_fire" {
		t.Errorf("at the end it points at %+v", p.quest)
	}
}

// The end of a lesson says so when its weapon was theirs, and gives it as ever
// when it was not.
func TestALessonOfAnOwnedWeaponSaysSo(t *testing.T) {
	g, _ := byTheRack(worldgen.FreshHome(7, 1))
	q := g.questBook().Quest("hats_off")
	if p := g.rewardsOf(proto.QuestReward{Quest: q.ID, Type: progress.Bow}, q); p[0].how == "" {
		t.Error("it does not say that it was theirs")
	}
	if p := g.rewardsOf(proto.QuestReward{Quest: q.ID, Type: progress.Bow, Piece: 7}, q); p[0].how != "" {
		t.Errorf("a new bow says %q", p[0].how)
	}
}

// The picker fits the screens the pictures fit, with room for its words.
func TestTheRackFitsTheScreen(t *testing.T) {
	for _, s := range [][2]float32{{1280, 720}, {1920, 1080}, {960, 540}, {800, 600}, {853, 480}} {
		for n := 1; n <= rack.Places; n++ {
			p := planRack(s[0], s[1], n)
			if p.panel.X < 0 || p.panel.Y < 0 || p.panel.X+p.panel.W > s[0] || p.panel.Y+p.panel.H > s[1] {
				t.Errorf("%v: the panel is %+v", s, p.panel)
			}
			for _, c := range p.cards {
				if c.art.W < 72 || c.art.X < c.r.X || c.r.W < 130 || c.r.X+c.r.W > p.panel.X+p.panel.W || c.line.Y+c.line.H > c.r.Y+c.r.H || c.r.Y+c.r.H > p.later.Y {
					t.Errorf("%v: a weapon is at %+v", s, c)
				}
			}
		}
	}
}

// On a real server: the picker's weapon is in the hand, and the toast says so
// once.
func TestTheRackOnAServer(t *testing.T) {
	s, err := server.New(server.Config{Seed: 3, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	link, err := client.Local(s, proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey})
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	g := &game{valley: new(world.World), land: s.Land(), link: link}
	old := me
	defer func() { me = old }()
	take := func() {
		for _, e := range link.Events() {
			switch e := e.(type) {
			case proto.Welcome:
				me = e.You
			case proto.Chunk: // the land is not needed
			default:
				g.hear([]proto.Event{e})
			}
		}
		g.passQuests(0.1)
	}
	take()
	at, _ := g.land.StarterRack()
	g.player.Pos = [3]float64{at[0], at[1], at[2] + 2}
	g.tell(proto.Moved{Pos: g.player.Pos})
	take()
	if !g.useRack() {
		t.Fatalf("no rack at %v", g.player.Pos)
	}
	g.quests.talk.age = 1
	g.pressTalk(questKey{answer: 3})
	take()
	c := g.progress.Character
	if !c.Has(progress.FireStaff) || c.Hand != progress.FireStaff || c.Has(progress.Bow) || g.rackHere() {
		t.Errorf("the keeper is %+v", c)
	}
	says := func(o toast) bool { return o.words == "You took the "+weaponName(progress.FireStaff)+"!" }
	take()
	if n := len(slices.DeleteFunc(slices.Clone(g.gear.toasts), func(o toast) bool { return !says(o) })); n != 1 {
		t.Errorf("%d toasts: %+v", n, g.gear.toasts)
	}
}
