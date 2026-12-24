package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A tap of F at a mirror is one turn, and holding goes on from there.
func TestATapTurnsAMirrorOnce(t *testing.T) {
	g, asked, _ := onStep(t, "moved_the_moon", "star_keeper")
	g.beside("moved_the_moon", "mirror", 1, func(e *proto.QuestProp) { e.Yaw = 2 })
	*asked = nil
	g.quests.age = 5
	g.pressUse() // both in one frame, as in main
	g.holdQuestKey(true, 1.0/60)
	if n := len(*asked); n != 1 {
		t.Fatalf("a tap asks for %d turns: %+v", n, *asked)
	}
	tap := lastAct(t, asked)
	if tap.Act != proto.PropTurn || math.Abs(tap.Turn-2-tapWorth) > 1e-9 {
		t.Fatalf("a tap asks for %+v", tap)
	}
	for range 12 {
		g.quests.age += 1.0 / 60
		g.holdQuestKey(true, 1.0/60)
	}
	if on := lastAct(t, asked); len(*asked) < 2 || on.Turn <= tap.Turn {
		t.Errorf("held on, it goes from %.3f to %.3f in %d turns", tap.Turn, on.Turn, len(*asked))
	}
}

// A keeper shut in has no trail. Once there is a doorway it comes, though
// they stand still; and until then few frames search.
func TestTheTrailComesWhenAWallIsOpened(t *testing.T) {
	g, _ := questGame(t)
	w := roomWithDoor()
	for z := 30; z <= 32; z++ {
		for y := 11; y < 20; y++ {
			w.Set(20, y, z, world.Stone)
		}
	}
	g.valley = w
	g.player.Pos = [3]float64{5.5, 11, 5.5}
	g.cam.X, g.cam.Y, g.cam.Z = 5.5, 13.7, 5.5
	g.hear([]proto.Event{proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{{45.5, 11, 35.5}}}})
	tr := &g.quests.trail
	pass := func(seconds float64) (searching int) {
		for range int(seconds * 60) {
			if g.passTrail(1.0 / 60); tr.next != nil {
				searching++
			}
		}
		return searching
	}
	pass(3)
	if n := pass(20); !tr.failed || len(tr.dots) > 0 || n > 20*60/5 {
		t.Fatalf("shut in: failed %v, %d embers, %d frames of 1200 searched", tr.failed, len(tr.dots), n)
	}
	for z := 30; z <= 32; z++ {
		for y := 11; y < 20; y++ {
			w.Set(20, y, z, world.Air)
		}
	}
	if pass(trailRetryMost + 2); len(tr.dots) == 0 || tr.failed {
		t.Errorf("with a doorway: failed %v, %d embers", tr.failed, len(tr.dots))
	}
}

// News of a quest shows for its whole time, however long it was behind a book
// or had no room.
func TestNewsWaitsUntilItIsSeen(t *testing.T) {
	g := inWritten(on("one_boot", "right_house", 0))
	news := func() int { return len(g.quests.tracked.news) }
	pass := func(seconds, high float64) {
		for range int(math.Round(seconds * 10)) {
			g.passTracker(0.1)
			g.sawTracker(g.planTrackerIn(1280, float32(high), asWide)) // as drawTracker
		}
	}
	g.addNews(g.quests.book.Quest("slightly_overdue"), "New quest!")
	g.at.menu = true
	if pass(2*questNewsTime, 720); news() != 1 {
		t.Fatal("it went by behind the book")
	}
	g.at.menu = false
	if pass(2*questNewsTime, 300); news() != 1 {
		t.Fatal("it went by with no room for it")
	}
	if pass(questNewsTime-0.5, 720); news() != 1 {
		t.Error("it does not show for its whole time")
	}
	if pass(1, 720); news() != 0 {
		t.Error("it does not go")
	}
}

// A hint is of its step: it goes when another quest is tracked.
func TestAHintGoesWithItsQuest(t *testing.T) {
	boot, late := on("one_boot", "right_house", 0), on("slightly_overdue", "", 0)
	g := inWritten(boot)
	late.Step = g.quests.book.Quest("slightly_overdue").Steps[0].ID
	g.hear([]proto.Event{following("one_boot", boot, late), proto.QuestNote{Note: proto.NoteQuestShow, Quest: "one_boot", Step: "right_house"}})
	g.hear([]proto.Event{following("one_boot", boot, late)})
	if g.quests.tracked.hint == "" {
		t.Fatal("no hint, or the same journal took it")
	}
	g.hear([]proto.Event{following("slightly_overdue", boot, late)})
	if tr := g.quests.tracked; tr.hint != "" || tr.hintFor != 0 {
		t.Errorf("under the other quest it says %q for %.0f s", tr.hint, tr.hintFor)
	}
}
