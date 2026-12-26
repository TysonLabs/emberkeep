package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// newcomer is the game of a keeper who has just come, by the hearth.
func newcomer() (*game, *said) {
	link := &said{}
	g := &game{link: link}
	g.progress.Character = progress.Newcomer()
	g.questHears(proto.Journal{})
	g.castAt(proto.CastAt{Who: "pip", Shown: true, Awake: true, Pos: [3]float64{0, 8, 6}})
	return g, link
}

// Pip wakes once, and each of the four pictures starts its lesson.
func TestPipWakesForANewKeeper(t *testing.T) {
	for n := 1; n <= 4; n++ {
		g, link := newcomer()
		g.pipWakes()
		if !g.talkOpen() || g.quests.talk.talk.ID != wakeHello {
			t.Fatal("Pip does not wake")
		}
		press := func(k questKey) {
			g.quests.talk.age = 1
			g.pressTalk(k)
		}
		press(questKey{answer: 1 + n%2})
		press(questKey{next: true})
		press(questKey{next: true})
		if g.quests.talk == nil || g.quests.talk.talk.ID != wakeWhich {
			t.Fatal("the pictures do not come")
		}
		press(questKey{next: true}) // Enter picks nothing
		press(questKey{answer: n})
		want := proto.QuestAct{Act: proto.QuestTake, Quest: g.firstLessons()[n-1].ID}
		if len(link.asked) != 1 || link.asked[0] != want || g.talkOpen() {
			t.Fatalf("picture %d asks %+v, want %+v", n, link.asked, want)
		}
		if g.pipWakes(); g.talkOpen() {
			t.Fatal("Pip wakes twice")
		}
	}
}

// In a new world Pip sends the keeper to the rack in the courtyard, and F by
// Pip still brings the pictures.
func TestPipSendsANewKeeperToTheRack(t *testing.T) {
	for name, hello := range map[string]func(g *game){
		"read": func(g *game) {
			for _, k := range []questKey{{answer: 1}, {next: true}, {next: true}} {
				g.quests.talk.age = 1
				g.pressTalk(k)
			}
		},
		"skipped": func(g *game) { g.skipTalk() },
	} {
		g, link := newcomer()
		g.land = worldgen.FreshHome(7, 1)
		g.pipWakes()
		if hello(g); g.quests.talk == nil || g.quests.talk.talk.ID != wakeRack {
			t.Fatalf("%s: after the hello comes %+v", name, g.quests.talk)
		}
		g.quests.talk.age = 1
		if g.pressTalk(questKey{next: true}); g.quests.talk != nil || len(link.asked) != 0 {
			t.Fatalf("%s: then %+v", name, g.quests.talk)
		}
		rack, _ := g.land.StarterRack()
		p, ok := g.pointed()
		if marks, whose, _ := g.questPlaces(); !ok || p.at != rack || len(marks) != 1 || marks[0] != rack || whose != rackWay {
			t.Errorf("%s: the way is to %+v", name, p)
		}
		if o, ok := g.lineNow(); !ok || o.step.Objective != rackFind {
			t.Errorf("%s: the line is %+v", name, o)
		}
		g.player.Pos = [3]float64{0, 8, 5}
		if !g.useQuest() || g.quests.talk == nil || g.quests.talk.talk.ID != wakeWhich {
			t.Errorf("%s: F by Pip brings %+v", name, g.quests.talk)
		}
		if g.skipTalk(); g.quests.talk != nil {
			t.Errorf("%s: the pictures do not go", name)
		}
	}
}

func TestIKnowAllThis(t *testing.T) {
	g, link := newcomer()
	g.pipWakes()
	g.skipTalk() // the words are skipped, and the pictures come
	if g.quests.talk.talk.ID != wakeWhich {
		t.Fatal("no pictures")
	}
	g.pickLesson(5)
	g.quests.talk.age = 1
	g.pressTalk(questKey{next: true})
	if len(link.asked) != 1 || link.asked[0] != (proto.QuestAct{Act: proto.QuestKnowAll}) {
		t.Fatalf("it asks %+v", link.asked)
	}
	// Esc on the pictures leaves them, and F by Pip brings them again.
	g, link = newcomer()
	g.openWake(wakeWhich)
	g.skipTalk()
	if g.talkOpen() || len(link.asked) != 0 {
		t.Fatal("Esc does not leave the pictures")
	}
	g.player.Pos = [3]float64{0, 8, 5}
	if !g.useQuest() || g.quests.talk == nil || g.quests.talk.talk.ID != wakeWhich || len(link.asked) != 0 {
		t.Error("Pip does not bring them again")
	}
}

// Nobody else is woken for: not one from an older world who had their hello,
// one on a lesson, or one who knows it all.
func TestPipLetsOthersBe(t *testing.T) {
	for name, set := range map[string]func(g *game){
		"greeted, with four weapons": func(g *game) {
			g.progress.Character = progress.New()
			g.settings.SeenPip = true
		},
		"on a lesson": func(g *game) {
			g.questHears(proto.Journal{Journal: quest.Journal{Quests: []quest.Entry{{ID: "hats_off"}}}})
		},
		"knows all":     func(g *game) { g.questHears(proto.Journal{Journal: quest.Journal{KnowsAll: true}}) },
		"far away":      func(g *game) { g.player.Pos[0] = 100 },
		"in the ground": func(g *game) { g.at.realm = proto.Grounds },
	} {
		g, _ := newcomer()
		set(g)
		if g.pipWakes(); g.quests.talk != nil {
			t.Errorf("%s: Pip wakes", name)
		}
	}
}

// The party page has the lesson of a weapon that nobody holds.
func TestThePartyPageOffersOneLesson(t *testing.T) {
	g, _ := newcomer()
	g.party.Members = []proto.PartyKeeper{{Who: me, Weapon: progress.NoWeapon}, {Who: me + 1, Weapon: progress.SwordShield}, {Who: me + 2, Weapon: progress.Bow}}
	if q := g.partyLesson(); q == nil || q.Rewards.Weapon != "fire_staff" {
		t.Errorf("the lesson is %+v", q)
	}
	g.questHears(proto.Journal{Journal: quest.Journal{Quests: []quest.Entry{{ID: "burn_the_soup"}}}})
	if q := g.partyLesson(); q != nil {
		t.Errorf("on a lesson, %s is offered", q.ID)
	}
	g.progress.Character.Unlock(progress.Bow)
	g.questHears(proto.Journal{})
	if q := g.partyLesson(); q != nil {
		t.Errorf("with a bow, %s is offered", q.ID)
	}
}

func TestTheLessonsFitTheScreen(t *testing.T) {
	for _, s := range [][2]float32{{1280, 720}, {1920, 1080}, {960, 540}, {800, 600}} {
		p := planLessons(s[0], s[1], 4)
		if p.panel.X < 0 || p.panel.Y < 0 || p.panel.X+p.panel.W > s[0] || p.panel.Y+p.panel.H > s[1] {
			t.Errorf("%v: the panel is %+v", s, p.panel)
		}
		for _, c := range p.cards {
			if c.W < 130 || c.H < 110 || c.X < p.panel.X || c.X+c.W > p.panel.X+p.panel.W || c.Y+c.H > p.know.Y {
				t.Errorf("%v: a picture is at %+v", s, c)
			}
		}
	}
}

// Every icon of the lessons is painted.
func TestTheLessonsArePainted(t *testing.T) {
	for _, q := range quest.Built().Quests {
		if q.Chapter != quest.Chapters[0].ID {
			continue
		}
		for _, s := range append([]quest.Step{{ID: "the quest", Icon: q.Icon}}, q.Steps...) {
			if questPainted()[s.Icon] == nil {
				t.Errorf("%s: %s has no picture %q", q.ID, s.ID, s.Icon)
			}
		}
	}
}

// The first minute on a real server: a new keeper joins, Pip is near enough
// to wake, a picture is picked, and the server starts that lesson. It is the
// same for "I know all this!", which gives the four weapons.
func TestTheFirstMinuteOnAServer(t *testing.T) {
	for _, pick := range []int{2, 5} {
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
					me, g.player.Pos = e.You, e.At
				case proto.Chunk: // the land is not needed
				default:
					g.hear([]proto.Event{e})
				}
			}
			g.passQuests(0.1)
		}
		take()
		for range 40 { // the server tells of the cast in time
			if g.pipWakes(); g.quests.talk != nil {
				break
			}
			s.Tick(0.1)
			take()
		}
		if g.quests.talk == nil {
			t.Fatalf("Pip does not wake: the cast is %+v, the keeper at %v", g.folk, g.player.Pos)
		}
		g.skipTalk() // the hello: what comes is the way to the rack
		g.skipTalk()
		g.openWake(wakeWhich) // F by Pip
		g.pickLesson(pick)
		if pick == 5 {
			g.quests.talk.age = 1
			g.pressTalk(questKey{next: true})
		}
		for range 10 {
			s.Tick(0.1)
			take()
		}
		if pick == 5 {
			for f := range progress.Type(progress.Basics) {
				if !g.progress.Character.Has(f) {
					t.Errorf("no %s", weaponName(f))
				}
			}
			continue
		}
		if q, ok := g.quests.journal.Quest("hats_off"); !ok || q.Step != "take_bow" || !g.unarmed() {
			t.Errorf("the journal is %+v", g.quests.journal)
		}
	}
}
