package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// oldKeeper is the game of a keeper from before the lessons, by the hearth:
// four weapons, and nothing in the journal.
func oldKeeper() (*game, *said) {
	g, link := newcomer()
	g.progress.Character = progress.New()
	return g, link
}

// After a quest there is always something to go to: the next one that is
// ready has its line, its star and its way, and only while no quest is on.
func TestAReadyQuestIsPointedAt(t *testing.T) {
	done := func(ids ...string) (j quest.Journal) {
		for _, id := range ids {
			j = j.With(quest.Entry{ID: id, Done: true})
		}
		return j
	}
	on := done("small_fire").With(quest.Entry{ID: "hats_off", Step: "take_bow"})
	followed := on
	followed.Following = "hats_off"
	all := []string{"small_fire", "hats_off", "burn_the_soup", "poorly_dummy", "better_together"}
	var every []string
	for _, q := range quest.Built().Quests {
		every = append(every, q.ID)
	}
	for name, c := range map[string]struct {
		j     quest.Journal
		quest string
		words string
	}{
		"new":              {quest.Journal{}, "small_fire", "Pip has a lesson for you."},
		"after one lesson": {done("small_fire"), "hats_off", "Pip has a lesson for you."},
		"after them all":   {done(all...), "polite_weeds", "Pip needs your help."},
		"knows them all":   {quest.Journal{KnowsAll: true}, "polite_weeds", "Pip needs your help."},
		"on one":           {followed, "", "Take the bow."},
		"put one aside":    {on, "", ""},
		"nothing left":     {done(every...), "", ""},
	} {
		g, _ := newcomer()
		if len(c.j.Quests) > 0 || c.j.KnowsAll {
			g.progress.Character = progress.New()
		}
		g.questHears(proto.Journal{Journal: c.j})
		g.valley = new(world.World)
		for x := range 16 {
			for z := range 16 {
				g.valley.Set(x, 7, z, world.Stone)
			}
		}
		g.quests.doneLeft = 0
		g.passTrail(questEyesEvery)
		p, ok := g.pointed()
		if ok != (c.quest != "") || ok && p.quest.ID != c.quest {
			t.Errorf("%s: it points at %+v", name, p.quest)
			continue
		}
		o, has := g.lineNow()
		if got := ""; has {
			if got = o.step.Objective; got != c.words && !(name == "on one" && !o.soft) {
				t.Errorf("%s: the line says %q", name, got)
			}
		} else if c.words != "" {
			t.Errorf("%s: no line", name)
		}
		if tr := g.quests.trail; tr.on != ok || ok && tr.goal != p.at {
			t.Errorf("%s: the way is %+v", name, tr)
		}
		// F by Pip takes the very quest that is pointed at.
		if ok {
			if give := g.gives("pip"); give == nil || give.ID != c.quest {
				t.Errorf("%s: Pip gives %+v", name, give)
			}
		}
		g.at.realm = proto.Grounds
		if _, ok := g.pointed(); ok {
			t.Errorf("%s: it points in the grounds", name)
		}
	}
}

// Pip says hello to a keeper from an older world too, once on a computer, and
// the lessons are an offer: put away, only the star is left.
func TestPipGreetsAnOldFriendOnce(t *testing.T) {
	g, link := oldKeeper()
	g.pipWakes()
	if g.quests.talk == nil || g.quests.talk.talk.ID != wakeBack || !g.settings.SeenPip {
		t.Fatalf("no hello: %+v", g.quests.talk)
	}
	g.skipTalk()
	if g.quests.talk == nil || g.quests.talk.talk.ID != wakeWhich {
		t.Fatal("no lessons after it")
	}
	g.skipTalk() // not now
	if _, line := g.lineNow(); line || g.talkOpen() || len(link.asked) != 0 {
		t.Error("the offer does not go away")
	}
	if _, ok := g.pointed(); !ok || !g.hushed() {
		t.Error("the star is gone too")
	}
	if g.pipWakes(); g.talkOpen() {
		t.Error("Pip says hello twice")
	}
	// In the next game the line is there, and no hello; and one who knows it
	// all says so, and that is the end of it.
	next, link := oldKeeper()
	next.settings.SeenPip = true
	if next.pipWakes(); next.talkOpen() {
		t.Error("Pip says hello in the next game too")
	}
	if _, ok := next.lineNow(); !ok {
		t.Error("no line in the next game")
	}
	next.player.Pos = [3]float64{0, 8, 5}
	if !next.useQuest() || next.quests.talk == nil || next.quests.talk.talk.ID != wakeWhich {
		t.Fatal("F by Pip does not bring the lessons")
	}
	next.pickLesson(5)
	next.quests.talk.age = 1
	next.pressTalk(questKey{next: true})
	if len(link.asked) != 1 || link.asked[0] != (proto.QuestAct{Act: proto.QuestKnowAll}) {
		t.Errorf("it asks %+v", link.asked)
	}
}

// What was won shows before the first words of the quest it leads on to.
func TestTheRewardComesBeforeTheNextQuest(t *testing.T) {
	g, _ := oldKeeper()
	g.questHears(proto.QuestReward{Quest: "better_together", XP: 100})
	g.questHears(proto.TalkOpened{Quest: "polite_weeds", Talk: "stairs", Who: "pip"})
	if !g.rewardOpen() || g.talkOpen() {
		t.Fatalf("the reward shows: %v, the talk: %v", g.rewardOpen(), g.talkOpen())
	}
	for range g.rewardPages() {
		g.quests.rewardAge = 1
		g.closeReward()
	}
	if g.rewardOpen() || !g.talkOpen() {
		t.Error("the talk does not come after it")
	}
	// The last words of the quest itself are read first.
	g, _ = oldKeeper()
	g.questHears(proto.QuestReward{Quest: "polite_weeds", XP: 100})
	g.questHears(proto.TalkOpened{Quest: "polite_weeds", Talk: "wet_floor", Who: "old_keeper"})
	if g.rewardOpen() || !g.talkOpen() {
		t.Error("the reward covers the quest's own last words")
	}
}

// The pin is over the one the step is about, and where a tall one is drawn.
func TestThePinIsOverTheRightOne(t *testing.T) {
	g, _ := oldKeeper()
	j := (quest.Journal{}).With(quest.Entry{ID: "better_together", Step: "large"})
	j.Following = "better_together"
	g.questHears(proto.Journal{Journal: j})
	g.at.realm, g.at.scene = proto.Scene, "bramble_ground" // where the step is
	at := [3]float64{2, 8, 6}
	g.folk = append(g.folk, castSpot{Key: "old_keeper", Who: "old_keeper", At: at, Rest: "stand"})
	g.giant.said = &proto.OldKeeper{Pos: [3]float64{at[0] - 4.5, at[1], at[2]}}
	if top := g.markTop(at); top[0] != at[0]-4.5 || top[1] < at[1]+castTall {
		t.Errorf("the pin is at %v, over Pip's head", top)
	}
	// One who sleeps in a cold brazier has no head to be over.
	bowl := [3]float64{40, 8, 40}
	g.folk = append(g.folk, castSpot{Key: "gardener", Who: "gardener", At: bowl, Rest: "stand", Asleep: true})
	if top := g.markTop(bowl); top[1] > bowl[1]+4 {
		t.Errorf("the pin of a cold brazier is at %v", top)
	}
}

// Pip stands beside the logs that are to be chopped: the pin is over the logs.
func TestThePinIsNotOverOneWhoIsThereByChance(t *testing.T) {
	g, _ := oldKeeper()
	j := (quest.Journal{}).With(quest.Entry{ID: "small_fire", Step: "logs"})
	j.Following = "small_fire"
	g.questHears(proto.Journal{Journal: j})
	g.at.realm, g.at.scene = proto.Scene, "lesson_ground"
	log := [3]float64{20, 8, 20}
	g.folk = []castSpot{{Key: "pip", Who: "pip", At: [3]float64{log[0] + 3, log[1], log[2]}, Rest: "stand"}}
	if top := g.markTop(log); top[0] != log[0] || top[2] != log[2] {
		t.Errorf("the pin for the logs is at %v, over Pip", top)
	}
	// And over Pip when they are the one to talk to.
	g.questHears(proto.Journal{Journal: j.With(quest.Entry{ID: "small_fire", Step: "tell_pip"})})
	if top := g.markTop(log); top[0] != log[0]+3 {
		t.Errorf("the pin for a talk with Pip is at %v", top)
	}
}

// The banner's signs say which jobs a party has, and it stands by the hearth
// of one who has it.
func TestThePartyBanner(t *testing.T) {
	has := partyJobs([]proto.PartyKeeper{{Weapon: progress.SwordShield}, {Weapon: progress.EmberCenser}, {Weapon: progress.NoWeapon}})
	if has != [4]bool{true, false, false, true} {
		t.Errorf("a sword and a censer are %v", has)
	}
	for _, id := range quest.Lasting {
		if w, ok := opensWords[id]; !ok || w[0] == "" || w[1] == "" {
			t.Errorf("the end of a quest says nothing of %q", id)
		}
	}
	for _, art := range bannerSigns {
		if questPainted()[art] == nil {
			t.Errorf("no picture %q", art)
		}
	}
}

// What is in a keeper's own hands has its name beside the objective, and what
// a friend carries has not.
func TestWhatIsInHandIsShown(t *testing.T) {
	g, _ := oldKeeper()
	j := (quest.Journal{}).With(quest.Entry{ID: "polite_weeds", Step: "beds"})
	j.Following = "polite_weeds"
	g.questHears(proto.Journal{Journal: j})
	carry := func(who int) {
		g.questHears(proto.QuestProp{Quest: "polite_weeds", Prop: "sun_flower", Spot: 1, State: proto.PropCarried, Who: who})
	}
	if carry(2); true {
		if _, _, ok := g.carried(); ok {
			t.Error("a friend's flower is in the keeper's hands")
		}
	}
	carry(me)
	if _, pr, ok := g.carried(); !ok || carriedWords(pr.Name) != "Sun flower" {
		t.Errorf("in hand: %v %q", ok, carriedWords(pr.Name))
	}
}

// The pill of the mode is never under the keeper strip: with bare hands the
// bar is so short that the two meet.
func TestTheModePillIsClearOfTheStrip(t *testing.T) {
	strip := ui.Rect{X: 283, Y: 588, W: 310, H: 40}
	if x := pillClear(ui.Rect{X: 545, Y: 580, W: 190, H: 24}, strip); x < strip.X+strip.W {
		t.Errorf("the pill starts at %v, under the strip", x)
	}
	if x := pillClear(ui.Rect{X: 700, Y: 580, W: 190, H: 24}, strip); x != 700 {
		t.Errorf("a pill with room moves to %v", x)
	}
}
