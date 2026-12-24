package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// spacePress is Space as questKeys reads it.
var spacePress = questKey{next: true, space: true}

func talking(lines ...quest.Line) (*game, *said) {
	g, link := newcomer()
	g.quests.greeted = true
	g.quests.talk = &questTalk{of: proto.TalkOpened{Quest: "late_book", Talk: "t", Who: "pip"}, talk: quest.Talk{ID: "t", Lines: lines}}
	return g, link
}

// Space goes on from line to line and through a pause, and ends the talk; but
// a second press right after the first skips nothing (#500).
func TestSpaceGoesOnInATalk(t *testing.T) {
	g, link := talking(pipSays("One."), quest.Line{Who: "pip", Text: "Two.", Wait: 3}, pipSays("Three."))
	at := func(want int, when string) {
		t.Helper()
		if g.quests.talk == nil || g.quests.talk.at != want {
			t.Fatalf("%s: the talk is %+v, not at line %d", when, g.quests.talk, want)
		}
	}
	g.passQuests(0.5) // they were jumping as it opened
	g.pressQuest(spacePress)
	at(0, "a jump as the talk opens")
	g.passQuests(0.3)
	g.pressQuest(spacePress)
	at(1, "Space")
	g.passQuests(0.2)
	g.pressQuest(spacePress)
	if !g.quests.talk.waiting() {
		t.Fatal("pressed twice, the pause was skipped")
	}
	g.passQuests(0.2)
	g.pressQuest(spacePress)
	if g.quests.talk.waiting() {
		t.Fatal("Space does not go on through a pause")
	}
	g.passQuests(0.2)
	g.pressQuest(spacePress)
	at(1, "pressed twice in a pause")
	g.passQuests(0.2)
	g.pressQuest(spacePress)
	at(2, "after the pause")
	g.passQuests(0.4)
	g.pressQuest(spacePress)
	if want := (proto.TalkAct{Act: proto.TalkEnd, Who: "pip", Quest: "late_book", Talk: "t"}); g.talkOpen() || !slices.Contains(link.asked, proto.Request(want)) {
		t.Errorf("the talk is not over: asked %+v", link.asked)
	}
}

// Space never gives an answer and never picks a picture.
func TestSpaceChoosesNothing(t *testing.T) {
	g, link := newcomer()
	g.pipWakes()
	for _, id := range []string{wakeHello, wakeWhich} {
		g.openWake(id)
		for range 20 {
			g.passQuests(0.5)
			g.pressQuest(spacePress)
		}
		if g.quests.talk == nil || g.quests.talk.talk.ID != id || len(link.asked) != 0 {
			t.Fatalf("Space chose something at %s: %+v, asked %+v", id, g.quests.talk, link.asked)
		}
	}
	g.openWake(wakeGood) // and goes on where Pip only says hello
	for range 4 {
		g.passQuests(1)
		g.pressQuest(spacePress)
	}
	if g.quests.talk == nil || g.quests.talk.talk.ID != wakeWhich {
		t.Errorf("Pip's hello does not go on to the pictures: %+v", g.quests.talk)
	}
}

// Space turns the pages of a reward, and the server hears when they are over:
// till then its creatures wait (#501).
func TestSpaceTurnsThePagesOfAReward(t *testing.T) {
	g, asked := questGame(t)
	g.hear([]proto.Event{following("", quest.Entry{ID: "late_book", Done: true}), proto.QuestReward{Quest: "late_book", XP: 60, Type: progress.NoWeapon}})
	g.passQuests(questTickTime + 0.1)
	for !g.rewardOpen() {
		g.passQuests(0.1)
	}
	g.quests.rewardAge = 0.4
	g.pressQuest(spacePress)
	if !g.rewardOpen() || g.quests.rewardPage != 0 {
		t.Fatal("a jump as it opens closes the reward")
	}
	over := proto.Request(proto.TalkAct{Act: proto.TalkEnd, Quest: "late_book"})
	for range 9 {
		if !g.rewardOpen() {
			break
		}
		if slices.Contains(*asked, over) {
			t.Fatal("the server hears it before the last page")
		}
		g.passQuests(1)
		g.pressQuest(spacePress)
	}
	if g.rewardOpen() || !slices.Contains(*asked, over) {
		t.Errorf("open %v, asked %+v", g.rewardOpen(), *asked)
	}
}

// The Space that ends a talk is not also a jump, for as long as it is held:
// not in the moment between two talks either.
func TestSpaceHeldFromATalkDoesNotJump(t *testing.T) {
	g, _ := talking(pipSays("Bye."))
	jumps := func(down bool) bool { g.keepSpace(down); return down && !g.quests.spaceKept }
	if jumps(false) || jumps(true) {
		t.Fatal("a jump in a talk")
	}
	g.passQuests(1)
	g.pressQuest(spacePress)
	if g.talkOpen() {
		t.Fatal("the talk is not over")
	}
	for range 50 {
		if jumps(true) {
			t.Fatal("the keeper jumps with the key that ended the talk")
		}
	}
	jumps(false)
	if !jumps(true) {
		t.Error("the next press does not jump")
	}
	// Held as a talk opens, and still held as Esc or a click ends it.
	g.quests.talk = &questTalk{talk: quest.Talk{ID: "t", Lines: []quest.Line{pipSays("Hello.")}}}
	jumps(true)
	g.skipTalk()
	if jumps(true) {
		t.Error("it jumps as the talk is skipped")
	}
}
