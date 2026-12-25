package main

import (
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// questGame is a game with the sample quests of internal/quest, and what it
// asks the server.
func questGame(t *testing.T) (*game, *[]proto.Request) {
	t.Helper()
	book, errs := quest.Load(os.DirFS("../../internal/quest/testdata"), "quests")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	g := fighter()
	g.quests.book = book
	asked := new([]proto.Request)
	g.link = linkFunc(func(r proto.Request) { *asked = append(*asked, r) })
	return g, asked
}

func on(id, step string, count int) quest.Entry {
	return quest.Entry{ID: id, Step: step, Count: count}
}

func following(id string, e ...quest.Entry) proto.Journal {
	j := quest.Journal{Following: id}
	for _, e := range e {
		j = j.With(e)
	}
	return proto.Journal{Journal: j}
}

// The objective is that of the quest followed. A step done has its tick; a
// first journal and another quest followed have none.
func TestAnObjectiveHasItsTickWhenItIsDone(t *testing.T) {
	g, _ := questGame(t)
	if _, ok := g.objective(); ok {
		t.Fatal("an objective with no journal")
	}
	g.hear([]proto.Event{following("late_book", on("late_book", "hear", 0))})
	o, ok := g.objective()
	if !ok || o.step.ID != "hear" || g.quests.doneLeft != 0 {
		t.Fatalf("the first journal gave %v %v, with a tick for %v s", o.step, ok, g.quests.doneLeft)
	}
	g.hear([]proto.Event{following("late_book", on("late_book", "bring", 0))})
	if g.quests.doneLeft != questTickTime || g.quests.done.step.ID != "hear" {
		t.Errorf("a step done has no tick: %v s", g.quests.doneLeft)
	}
	g.passQuests(questTickTime + 0.1)
	if g.quests.doneLeft != 0 {
		t.Error("the tick does not end")
	}
	// The quest done ticks too, though nothing is followed then.
	g.hear([]proto.Event{following("", quest.Entry{ID: "late_book", Done: true})})
	if g.quests.doneLeft == 0 || g.quests.done.step.ID != "bring" {
		t.Error("the last step has no tick")
	}

	g, _ = questGame(t)
	two := []quest.Entry{on("late_book", "hear", 0), on("every_kind", g.quests.book.Quest("every_kind").Steps[0].ID, 0)}
	g.hear([]proto.Event{following("late_book", two...)})
	g.hear([]proto.Event{following("every_kind", two...)})
	if g.quests.doneLeft != 0 {
		t.Error("another quest followed ticks as done")
	}
}

// A count shows only where there is something to count, and goes up as the
// server says.
func TestAnObjectiveCounts(t *testing.T) {
	g, _ := questGame(t)
	q := g.quests.book.Quest("every_kind")
	for i := range q.Steps {
		if s := &q.Steps[i]; s.Find != nil {
			g.hear([]proto.Event{following(q.ID, on(q.ID, s.ID, 0))})
			g.hear([]proto.Event{proto.QuestNote{Note: proto.NoteQuestCounted, Quest: q.ID, Step: s.ID, Count: 1, Of: s.Find.Count, Who: me}})
			if o, _ := g.objective(); o.count != 1 || o.of != s.Find.Count {
				t.Errorf("found one: %d of %d", o.count, o.of)
			}
			// A late count of a step that is over changes nothing.
			g.hear([]proto.Event{proto.QuestNote{Note: proto.NoteQuestCounted, Quest: q.ID, Step: "gone", Count: 5}})
			if o, _ := g.objective(); o.count != 1 {
				t.Errorf("a count of another step gave %d", o.count)
			}
			return
		}
	}
	t.Fatal("no step that finds")
}

// Quest fights use the common down/up events without a SparState,
// DungeonState or WardState to make their client-side run first.
func TestAQuestFightDownsAndRaisesTheKeeper(t *testing.T) {
	g, _ := questGame(t)
	g.hear([]proto.Event{
		following("every_kind", on("every_kind", "s_defeat", 0)),
		proto.Vitals{Who: me, Health: 80, Most: 80},
		proto.Downed{Who: me, At: 2, UpAt: 8},
	})
	if !g.downed() || g.vitals.health != 0 {
		t.Fatalf("a keeper downed in a quest fight is down=%v with %d health", g.downed(), g.vitals.health)
	}

	up := proto.Up{Who: me, Pos: [3]float64{20, 11, 22}, Yaw: 1, Health: 24, SafeUntil: 10}
	g.hear([]proto.Event{up})
	if g.downed() || g.player.Pos != up.Pos || g.vitals.health != up.Health {
		t.Fatalf("after Up: down=%v, at %v, health %d", g.downed(), g.player.Pos, g.vitals.health)
	}

	// A keeper who walks out while a friend is down receives their own
	// reset Vitals, then no longer receives that fight's Up events.
	g.hear([]proto.Event{proto.Downed{Who: 2, At: 12, UpAt: 18}})
	if g.fightRun() == nil || g.fightRun().fallenOf(2) == nil {
		t.Fatal("a friend downed in the quest fight has no fallen state")
	}
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 80, Most: 80}})
	if g.fightRun() != nil {
		t.Fatal("the quest fight remains after the keeper's terminal Vitals")
	}
}

// Entered is sufficient to end the old world's quest display. The new world
// need not send an empty marker or any props of its own.
func TestQuestWorldStateEndsOnEntered(t *testing.T) {
	g, _ := questGame(t)
	g.entered = 4
	g.quests.entered = g.entered
	g.quests.marker = proto.QuestMarker{Quest: "late_book", Step: "bring", Marks: [][3]float64{{1, 2, 3}}}
	g.quests.props = map[questThing]proto.QuestProp{{quest: "late_book", prop: "book", spot: 1}: {Quest: "late_book", Prop: "book", Spot: 1, State: proto.PropHere, Pos: [3]float64{2, 2, 3}}}
	g.quests.trail = questTrail{on: true, goal: [3]float64{1, 2, 3}}

	g.hear([]proto.Event{proto.Entered{World: proto.Workshop, At: [3]float64{1, 2, 3}}})
	if len(g.quests.marker.Marks) != 0 || len(g.quests.props) != 0 || g.quests.trail.on {
		t.Fatalf("the old world's quest display remains: marker %+v, props %+v, trail %+v", g.quests.marker, g.quests.props, g.quests.trail)
	}
}

// A talk turns at the keeper's own speed: Next passes the extra lore by,
// Tell me more shows it, an answer goes to the server and on to the talk it
// leads to, and the end is told once.
func TestATalkIsReadAndAnswered(t *testing.T) {
	g, asked := questGame(t)
	g.hear([]proto.Event{proto.TalkOpened{Quest: "late_book", Talk: "ask", Who: "librarian"}})
	if !g.talkOpen() || !g.inMenu() {
		t.Fatal("the talk does not have the screen")
	}
	next, more := questKey{next: true}, questKey{more: true}
	g.pressQuest(next)
	if len(*asked) != 0 {
		t.Error("the click that was a blow ended the talk")
	}
	g.passQuests(1)
	talk := g.quests.talk
	if !talk.more() || talk.after() != -1 {
		t.Errorf("at the first line: more %v, next goes to %d", talk.more(), talk.after())
	}
	g.pressQuest(more)
	if !talk.line().More {
		t.Error("Tell me more shows no more")
	}
	g.passQuests(1)
	g.pressQuest(next)
	end := proto.TalkAct{Act: proto.TalkEnd, Who: "librarian", Quest: "late_book", Talk: "ask"}
	if g.talkOpen() || !reflect.DeepEqual(*asked, []proto.Request{end}) {
		t.Errorf("after the last line it asked %v", *asked)
	}

	*asked = nil
	g.hear([]proto.Event{proto.TalkOpened{Quest: "late_book", Talk: "thanks", Who: "librarian"}})
	g.passQuests(1)
	g.pressQuest(next) // an answer is needed
	g.pressQuest(questKey{answer: 3})
	if len(*asked) != 0 {
		t.Errorf("no answer asked %v", *asked)
	}
	g.pressQuest(questKey{answer: 2})
	if !reflect.DeepEqual(*asked, []proto.Request{proto.TalkAct{Act: proto.TalkAnswer, Who: "librarian", Quest: "late_book", Talk: "thanks", Choice: "which"}}) {
		t.Errorf("the answer asked %v", *asked)
	}
	if g.talkOpen() {
		t.Error("the talk is still open after its answer")
	}
	// The server goes on, and says it once more: the keeper reads on.
	stones := proto.TalkOpened{Quest: "late_book", Talk: "stones", Who: "librarian"}
	g.hear([]proto.Event{stones})
	g.passQuests(1)
	g.hear([]proto.Event{stones})
	if !g.talkOpen() || g.quests.talk.age != 1 {
		t.Error("the talk began again")
	}
	g.escape()
	if g.talkOpen() || g.menu.open || len(*asked) != 2 {
		t.Errorf("Esc: a talk open %v, the menu open %v, asked %v", g.talkOpen(), g.menu.open, *asked)
	}
}

// A talk waits while the keeper is hurt, and goes on where it was.
func TestATalkWaitsForAFight(t *testing.T) {
	g, _ := questGame(t)
	g.hear([]proto.Event{proto.TalkOpened{Quest: "late_book", Talk: "ask", Who: "librarian"}})
	g.passQuests(1)
	g.pressQuest(questKey{more: true})
	g.hear([]proto.Event{proto.PlayerHurt{Who: me, Harm: 3, Health: 90}})
	if g.talkOpen() || g.inMenu() {
		t.Error("the talk holds a keeper who is being hit")
	}
	g.passQuests(questCalm + 0.1)
	if !g.talkOpen() || g.quests.talk.at != 1 {
		t.Error("the talk did not go on where it was")
	}
}

// A small talk is a bubble and a hint a line of the tracker, and they take
// nothing from the keeper.
func TestASmallTalkTakesNothing(t *testing.T) {
	g, asked := questGame(t)
	g.hear([]proto.Event{following("late_book", on("late_book", "bring", 0)),
		proto.TalkOpened{Quest: "late_book", Talk: "ask", Who: "librarian", Small: true},
		proto.QuestNote{Note: proto.NoteQuestNudge, Quest: "late_book", Step: "hear"}, // an old one
		proto.QuestNote{Note: proto.NoteQuestNudge, Quest: "late_book", Step: "bring"}})
	if g.inMenu() || len(g.quests.bubbles) != 1 || g.quests.tracked.hint == "" {
		t.Fatalf("in a menu %v, %d bubbles, hint %q", g.inMenu(), len(g.quests.bubbles), g.quests.tracked.hint)
	}
	for range 200 {
		g.passQuests(0.1)
	}
	if len(g.quests.bubbles) != 0 || g.quests.tracked.hint != "" || len(*asked) != 1 {
		t.Errorf("%d bubbles left, asked %v", len(g.quests.bubbles), *asked)
	}
}

// The end of a quest shows after its tick, and is closed by hand.
func TestTheEndOfAQuestShowsItsReward(t *testing.T) {
	g, _ := questGame(t)
	g.hear([]proto.Event{following("late_book", on("late_book", "bring", 0))})
	g.hear([]proto.Event{following("", quest.Entry{ID: "late_book", Done: true}), proto.QuestReward{Quest: "late_book", XP: 60, Type: progress.NoWeapon}})
	if g.rewardOpen() {
		t.Error("the end is over the tick")
	}
	g.passQuests(questTickTime + 0.1)
	if !g.rewardOpen() || !g.inMenu() {
		t.Fatal("no end of the quest")
	}
	if r := g.rewardPages()[0]; r.name != "Reading Lamp" {
		t.Errorf("the reward is %q", r.name)
	}
	g.passQuests(1)
	g.pressQuest(questKey{next: true})
	if g.rewardOpen() || g.inMenu() {
		t.Error("the end does not close")
	}
}

// Every thing a quest gives has its page at the end, with its name and what it
// does: a keepsake that comes with a weapon too.
func TestEveryRewardIsShownAtTheEnd(t *testing.T) {
	for _, q := range quest.Written().Quests {
		g, link := newcomer()
		g.quests.book = quest.Written()
		ty := progress.NoWeapon
		var want []string
		if id := q.Rewards.Weapon; id != "" {
			ty, _ = progress.TypeByID(id)
			g.progress.Character = progress.New()
			g.progress.Character.Hand = progress.SwordShield
			g.progress.Character.Unlock(ty)
			want = append(want, typeName(ty))
		}
		if id := q.Rewards.Keepsake; id != "" {
			want = append(want, keepsakeName(id))
		}
		for _, id := range q.Rewards.Opens {
			name, _ := rewardOpens(id, false)
			want = append(want, name)
		}
		g.questHears(proto.QuestReward{Quest: q.ID, XP: 10, Type: ty})
		var got []string
		for g.rewardOpen() && len(got) < 9 {
			r := g.rewardPages()[g.quests.rewardPage]
			if r.does == "" {
				t.Errorf("%s: %s says nothing", q.ID, r.name)
			}
			g.quests.rewardAge = 1
			got = append(got, r.name)
			link.asked = nil
			g.pressQuest(questKey{hold: true})
			if may := r.weapon.Built() && r.weapon != progress.SwordShield; may != (len(link.asked) == 1 && link.asked[0] == (proto.SetWeapon{Family: ty})) {
				t.Errorf("%s: holding %s asks %v", q.ID, r.name, link.asked)
			}
			g.pressQuest(questKey{next: true})
		}
		if len(want) > 0 && !slices.Equal(got, want) {
			t.Errorf("%s shows %v, and gives %v", q.ID, got, want)
		}
	}
}

// A level's banner waits until the end of the quest that gave it is closed.
func TestALevelWaitsForTheEndOfTheQuest(t *testing.T) {
	g, _ := oldKeeper()
	g.levels.seen = true
	up := g.progress.Character
	up.Weapons[progress.FrostStaff].Level = 2
	g.learnProgress(proto.Progress{Character: up})
	g.questHears(proto.QuestReward{Quest: "slightly_overdue", XP: 200, Type: progress.FrostStaff})
	for range 100 {
		g.levels.wait = len(g.quests.rewards) > 0
		g.levels.pass(0.1)
	}
	if len(g.levels.banners) != 1 || g.levels.banners[0].age != 0 {
		t.Fatalf("the banner did not wait: %+v", g.levels.banners)
	}
	g.levels.wait = false
	g.levels.pass(0.1)
	if g.levels.banners[0].age == 0 {
		t.Error("the banner never comes")
	}
}

// In the fight of a quest step the leaves of an Echo have no words.
func TestLeavesAreWordlessInAQuestStep(t *testing.T) {
	g, _ := questGame(t)
	if g.leavesHush() {
		t.Error("no words without a quest")
	}
	g.hear([]proto.Event{following("late_book", on("late_book", "bring", 0))})
	if !g.leavesHush() {
		t.Error("words over a quest step")
	}
	g.at.realm = proto.Dungeon
	if g.leavesHush() {
		t.Error("no words in a dungeon")
	}
}

// A mark on a key in place of its lock says so in the objective.
func TestTheKeyIsTheObjectiveBeforeItsLock(t *testing.T) {
	g, _ := oldKeeper()
	g.quests.book = quest.Written()
	g.hear([]proto.Event{following("slightly_overdue", on("slightly_overdue", "stacks", 0))})
	var rest [3]float64
	for _, r := range g.keepSecrets().Rests {
		if r.Key == "gardeners_key" {
			rest = [3]float64{float64(r.At[0]) + 0.5, float64(r.At[1]), float64(r.At[2]) + 0.5}
		}
	}
	says := func(at [3]float64) string {
		g.questHears(proto.QuestMarker{Quest: "slightly_overdue", Step: "stacks", Marks: [][3]float64{at}})
		o, _ := g.lineNow()
		return o.step.Objective
	}
	if got := says(rest); got != "First take the Gardener's Key." {
		t.Errorf("at the key the line says %q", got)
	}
	if got := says([3]float64{1, 2, 3}); got != "Open the gold lock with your key." {
		t.Errorf("at the lock the line says %q", got)
	}
}

// A quest that is not yet ready says plainly what is missing.
func TestTheLogSaysWhatIsMissing(t *testing.T) {
	g := fighter()
	demoJournal(g, "herbs", 1)
	for id, want := range map[string]standing{
		"first_spark":   {state: questDone},
		"missing_ladle": {state: questStarted},
		"night_light":   {state: questReady},
		"hide":          {state: questNotYet, missing: []string{`First do "The Missing Ladle".`}},
		"nobody_said":   {state: questNotYet, missing: []string{"Reach Keeper Level 9.", "Get the Ember Censer first."}},
	} {
		if got := g.standing(g.quests.book.Quest(id)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", id, got, want)
		}
	}
	var asked []proto.Request
	g.link = linkFunc(func(r proto.Request) { asked = append(asked, r) })
	g.openQuests()
	if g.quests.log.chosen != "missing_ladle" {
		t.Errorf("the log opens at %q", g.quests.log.chosen)
	}
	g.stepQuests(1)
	if g.quests.log.chosen != "late_again" {
		t.Errorf("down goes to %q", g.quests.log.chosen)
	}
}

// Every picture is whole, and every kind of step has one.
func TestTheQuestPicturesAreWhole(t *testing.T) {
	for name, art := range questArt {
		rows := strings.Split(strings.TrimPrefix(art, "\n"), "\n")
		if len(rows) != questPixels {
			t.Errorf("%s has %d rows", name, len(rows))
		}
		for i, r := range rows {
			if len(r) != questPixels {
				t.Errorf("%s row %d has %d letters", name, i+1, len(r))
			}
			for _, c := range []byte(r) {
				if _, ok := questInk[c]; !ok && c != '.' {
					t.Errorf("%s row %d has the letter %q", name, i+1, c)
				}
			}
		}
	}
	for also, name := range questAlso {
		if _, ok := questArt[name]; !ok {
			t.Errorf("%s is another name of %q, which is not there", also, name)
		}
	}
	for _, kind := range []string{quest.KindTalk, quest.KindGo, quest.KindFind, quest.KindCarry, quest.KindUse, quest.KindOrder, quest.KindMatch, quest.KindDefeat,
		quest.KindProtect, quest.KindFollow, quest.KindChase, quest.KindWearOrHold, quest.KindBuild, quest.KindChoose, quest.KindScene} {
		if got := stepPicture(&quest.Step{Kind: kind, Icon: "nothing_like_it"}); got == "gift" {
			t.Errorf("a %s step has no picture", kind)
		}
	}
	if got := questPicture("late_book", "gift"); got != "book" {
		t.Errorf("late_book looks like %q", got)
	}
}

// roomWithDoor is a wall between two places, with a door, and a stair to a
// floor above behind it.
func roomWithDoor() *world.World {
	w := new(world.World)
	for x := 0; x < 60; x++ {
		for z := 0; z < 40; z++ {
			w.Set(x, 10, z, world.Stone)
			if x == 20 && (z < 30 || z > 32) {
				for y := 11; y < 20; y++ {
					w.Set(x, y, z, world.Stone)
				}
			}
		}
	}
	for i := range 8 { // a stair up to a floor eight blocks up
		for z := 3; z < 7; z++ {
			w.Set(30+i, 11+i, z, world.Stone)
		}
	}
	for x := 38; x < 50; x++ {
		for z := 0; z < 12; z++ {
			w.Set(x, 18, z, world.Stone)
		}
	}
	return w
}

func walkAll(w *world.World, from, to [3]float64) *questPath {
	q := startPath(w, from, to)
	for !q.done {
		q.search(w, pathPerFrame)
	}
	return q
}

// The way goes through the door and up the stair, and never through a wall.
func TestTheWayGoesByTheDoorAndTheStair(t *testing.T) {
	w := roomWithDoor()
	q := walkAll(w, [3]float64{5.5, 11, 5.5}, [3]float64{45.5, 19, 5.5})
	if !q.whole {
		t.Fatalf("no way, after %d places", q.looked)
	}
	door := false
	for i, p := range q.way {
		if free, stands := pathOpen(w, p); !free || !stands {
			t.Fatalf("the way goes through %v", p)
		}
		if i > 0 && abs(p[0]-q.way[i-1][0])+abs(p[2]-q.way[i-1][2]) != 1 {
			t.Fatalf("the way jumps from %v to %v", q.way[i-1], p)
		}
		door = door || p[0] == 20 && p[2] >= 30 && p[2] <= 32
	}
	if !door {
		t.Error("the way does not go by the door")
	}
	// One who strays from it is led back to it, and on.
	r := q.rejoin(w, [3]float64{q.way[10].middle()[0], 11, 15.5}, 10)
	for !r.done {
		r.search(w, pathPerFrame)
	}
	if last := q.way[len(q.way)-1]; !r.whole || r.way[len(r.way)-1] != last || r.looked > pathShort {
		t.Errorf("strayed: whole %v, ends at %v, want %v", r.whole, r.way[len(r.way)-1], last)
	}
	// A place that cannot be reached: as near as it goes, and it ends.
	for z := 30; z <= 32; z++ {
		for y := 11; y < 20; y++ {
			w.Set(20, y, z, world.Stone)
		}
	}
	if q := walkAll(w, [3]float64{5.5, 11, 5.5}, [3]float64{45.5, 19, 5.5}); q.whole || len(q.way) < 2 {
		t.Errorf("shut in: whole %v, %d places", q.whole, len(q.way))
	}
}

// The mark of a place out of sight leads: it stands where the keeper sees
// it, before the wall, and the trail runs to it. In sight it is the place.
func TestTheMarkIsNeverBehindAWall(t *testing.T) {
	g, _ := questGame(t)
	g.valley = roomWithDoor()
	g.player.Pos = [3]float64{5.5, 11, 5.5}
	g.cam.X, g.cam.Y, g.cam.Z = 5.5, 13.7, 5.5
	g.hear([]proto.Event{proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{{45.5, 11, 35.5}}}})
	for range 100 {
		g.passTrail(questEyesEvery)
	}
	tr := &g.quests.trail
	if tr.seen || !tr.leads {
		t.Fatalf("behind the wall: seen %v, leads %v", tr.seen, tr.leads)
	}
	if !g.sees3(tr.lead) {
		t.Errorf("the mark at %v is not in sight", tr.lead)
	}
	for _, d := range g.questWorldNow().trail {
		p := d.at
		if g.valley.At(int(p[0]), int(p[1]), int(p[2])).Solid() {
			t.Errorf("an ember of the trail is in a block, at %v", p)
		}
	}
	g.hear([]proto.Event{proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{{12.5, 11, 30.5}}}})
	for range 100 {
		g.passTrail(questEyesEvery)
	}
	if !g.quests.trail.seen {
		t.Error("a place in sight is not")
	}
	g.hear([]proto.Event{proto.QuestMarker{}})
	g.passTrail(0.1)
	if g.quests.trail.on {
		t.Error("a mark is left when there is none")
	}
}

// The way from the Hearthyard to the Great Hall's fire is found, in the
// real Keep.
func TestTheWayUpToTheGreatHall(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	at, _, ok := oldKeepersPlace(w, l)
	if !ok {
		t.Fatal("no Great Hall")
	}
	x, y, z := l.KeepOrigin()
	out := [3]float64{float64(x) + 0.5, float64(y) + hallFloor, float64(z) + 4.5}
	q := walkAll(w, out, at)
	t.Logf("%d places long, %d looked at", len(q.way), q.looked)
	if !q.whole {
		t.Errorf("from the citadel no way to the fire: it ends at %v", q.way[len(q.way)-1])
	}
	lx, lz, _ := l.KeepLanding()
	q = walkAll(w, [3]float64{float64(lx), floorUnder(w, float64(lx), 380, float64(lz)), float64(lz)}, at)
	t.Logf("from the Hearthyard: whole %v, %d places long, %d looked at, ends at %v", q.whole, len(q.way), q.looked, q.way[len(q.way)-1])
	if !q.whole {
		t.Error("from the Hearthyard there is no way to the fire")
	}
	hx, hz := l.Grid().Centre(hexgrid.Old.Place(me))
	began := time.Now()
	q = walkLand(w, l, [3]float64{hx + 4, floorUnder(w, hx+4, 300, hz), hz}, at)
	t.Logf("from the keeper's hearth: whole %v, %d places long, %d looked at in %v, ends at %v", q.whole, len(q.way), q.looked, time.Since(began), q.way[len(q.way)-1])
	if !q.whole {
		t.Error("from the keeper's own land there is no way to the fire")
	}
}

// A pin is always whole on the screen, wherever its place is.
func TestAPinStaysOnTheScreen(t *testing.T) {
	for _, s := range [][2]float32{{1024, 600}, {1280, 720}, {1920, 1080}, {683, 400}} {
		w, h := s[0], s[1]
		for a := 0.0; a < 2*math.Pi; a += 0.1 {
			for _, up := range []float64{-40, -3, 0, 5, 60} {
				p := placePin(w/2, h/2, w, h, math.Cos(a)*30, math.Sin(a)*30, up)
				if p.x < pinSide || p.x > w-pinSide || p.y < 0 || p.y > h {
					t.Fatalf("%v: a pin at %v, %v", s, p.x, p.y)
				}
				if behind := math.Cos(a) < 0; behind && !p.edge {
					t.Fatalf("%v: a place behind is shown ahead", s)
				}
			}
		}
	}
	if p := placePin(500, 300, 1280, 720, 10, 0, 0); p.edge || p.x != 500 {
		t.Errorf("a place in view: %+v", p)
	}
	if p := placePin(0, 0, 1280, 720, -10, 8, 0); !p.edge || p.dx <= 0 {
		t.Errorf("behind to the right points %v", p.dx)
	}
}

// The talk fits every window and UI size, with six long answers and Tell me
// more, and leaves the top of the screen free.
func TestATalkFitsEveryWindow(t *testing.T) {
	for _, s := range [][2]int{{1024, 600}, {1280, 720}, {1920, 1080}, {2560, 1440}} {
		for _, off := range []float32{-0.5, -0.25, 0, 0.25, 0.5, 1} {
			sc := ui.AutoScale(s[0], s[1], off)
			w, h := float32(s[0])/sc, float32(s[1])/sc
			room := min(talkWide, w-2*hudMargin) - 3*talkPad - talkFace
			long := strings.Repeat("Wide words ", quest.MaxText/11)
			lines := len(ui.Wrap(long, room, func(t string) float32 { return wideText(t, ui.Heading, ui.Plain) }))
			for _, c := range []struct {
				buttons int
				widest  float32
			}{{1, 0}, {2, 200}, {4, 260}, {4, 460}} {
				p := planTalk(w, h, lines, c.buttons, c.buttons > 1, c.widest)
				in := func(r ui.Rect) bool {
					return r.X >= p.panel.X && r.Y >= p.panel.Y && r.X+r.W <= p.panel.X+p.panel.W+0.5 && r.Y+r.H <= p.panel.Y+p.panel.H+0.5
				}
				if p.panel.X < 0 || p.panel.Y < 60 || p.panel.Y+p.panel.H > h {
					t.Errorf("%v at %v: the panel is %+v on %v x %v", s, off, p.panel, w, h)
				}
				last := p.text.Y + p.text.H
				for _, b := range append(p.buttons, p.face, p.skip) {
					if !in(b) {
						t.Errorf("%v at %v: %+v is outside %+v", s, off, b, p.panel)
					}
				}
				for i, b := range p.buttons {
					if b.Y < last || c.buttons > 1 && b.W < c.widest && c.widest < 400 {
						t.Errorf("%v at %v: button %d %+v is over the words, or narrow", s, off, i, b)
					}
				}
			}
		}
	}
}

// The answers of a talk look the same, so that no colour gives one away,
// until the answer was shown. An answer alone is the way on.
func TestNoColourTellsTheAnswer(t *testing.T) {
	for n := 1; n <= 6; n++ {
		for i := range n {
			for _, shown := range []bool{false, true} {
				want := ui.Quiet
				if n == 1 || shown && i == 0 {
					want = ui.Primary
				}
				if got := answerKind(i, n, shown); got != want {
					t.Errorf("answer %d of %d, shown %v: kind %v, want %v", i+1, n, shown, got, want)
				}
			}
		}
	}
}

// F at a thing of the quest picks it up, and at one who waits for the
// keeper talks.
func TestTabServesTheQuest(t *testing.T) {
	g, asked := questGame(t)
	p := g.player.Pos
	if g.useQuest() {
		t.Error("with no quest F is taken")
	}
	g.hear([]proto.Event{following("late_book", on("late_book", "hear", 0)), proto.CastAt{Who: "librarian", Shown: true, Awake: true, Pos: [3]float64{p[0] + 5, p[1], p[2]}}})
	if h, ok := g.questHere(); !ok || h.word != "Talk to The Librarian" {
		t.Errorf("beside the Librarian: %+v %v", h, ok)
	}
	g.useQuest()
	g.hear([]proto.Event{following("late_book", on("late_book", "bring", 0)),
		proto.QuestProp{Quest: "late_book", Prop: "book", Spot: 1, State: proto.PropHere, Pos: [3]float64{p[0] + 1, p[1], p[2]}}})
	if h, _ := g.questHere(); h.word != "Pick up the late book" {
		t.Errorf("at the book: %q", h.word)
	}
	g.useQuest()
	g.hear([]proto.Event{proto.QuestProp{Quest: "late_book", Prop: "book", Spot: 1, State: proto.PropCarried, Who: me}})
	if h, ok := g.questHere(); ok {
		t.Errorf("with the book in hand: %+v", h)
	}
	want := []proto.Request{
		proto.TalkAct{Act: proto.TalkStart, Who: "librarian", Quest: "late_book"},
		proto.PropAct{Act: proto.PropTake, Quest: "late_book", Prop: "book", Spot: 1, At: p},
	}
	if !reflect.DeepEqual(*asked, want) {
		t.Errorf("asked %+v\nwant %+v", *asked, want)
	}
}

// The hall seats those the keeper helped, for that keeper alone, and the
// fire of each burns by their Memories.
func TestTheGreatHallFillsUp(t *testing.T) {
	g := fighter()
	x, _, z := g.land.KeepOrigin()
	g.cam.X, g.cam.Z = float32(x), float32(z)-30
	if len(g.withHall()) != 0 || len(g.hallNow()) != 0 {
		t.Error("the hall is not empty at the start")
	}
	demoJournal(g, "herbs", 1)
	var who []string
	for _, s := range g.withHall() {
		who = append(who, s.Key)
	}
	if want := []string{"gardener", "librarian"}; !slices.Equal(who, want) {
		t.Errorf("in their seats are %v, want %v", who, want)
	}
	for _, h := range g.hallGuests() {
		if want := map[string]float64{"gardener": 1, "librarian": 1, "cook": 0.5}[h.who.ID]; h.lit() != want {
			t.Errorf("%s's fire is %v, want %v", h.who.ID, h.lit(), want)
		}
	}
	// One the server has placed is only there.
	g.castAt(proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: [3]float64{1, 11, 1}})
	n := 0
	for _, s := range g.withHall() {
		if s.Key == "gardener" {
			n++
		}
	}
	if n != 1 || len(g.folk) != 1 {
		t.Errorf("the Gardener is there %d times; the server's list has %d", n, len(g.folk))
	}
}

// Every giant fits in their seat: in no wall, bench or pillar, and with
// room for a keeper to walk between.
func TestTheHallHasRoomForAll(t *testing.T) {
	w, l := buildLand(), worldgen.New(1, 2)
	c, err := castmodel.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	g := &game{valley: w, land: l}
	x, _, z := l.KeepOrigin()
	g.cam.X, g.cam.Z = float32(x), float32(z)-30
	for _, m := range quest.Built().Cast.Members {
		if m.Seat == 0 {
			continue
		}
		if m.Seat > len(hallSeats) {
			t.Errorf("%s has seat %d, and the hall has %d", m.ID, m.Seat, len(hallSeats))
			continue
		}
		s := hallSeats[m.Seat-1]
		fire, _ := g.hallAt(s.fire)
		for dx := -1; dx <= 1; dx++ {
			for dz := -1; dz <= 1; dz++ {
				bx, by, bz := int(fire[0])+dx, int(fire[1]), int(fire[2])+dz
				if !w.At(bx, by-1, bz).Solid() || w.At(bx, by, bz).Solid() || w.At(bx, by+2, bz).Solid() {
					t.Errorf("%s's brazier has no room at %d, %d, %d", m.ID, bx, by, bz)
				}
			}
		}
		if s.stays {
			continue
		}
		at, _ := g.hallAt(s.at)
		if at[1] != floorUnder(w, at[0], at[1]+2, at[2]) {
			t.Errorf("%s does not sit on the floor", m.ID)
		}
		b := c.New(m.Model, 1)
		b.Rest(castmodel.Sit, true)
		b.Settle()
		a := &castActor{spot: castSpot{Who: m.Model, At: at, Yaw: s.yaw * math.Pi / 180, Rest: castmodel.Sit}, body: b, pose: b.Pose()}
		if n := castTouches(w, a, b.Figure.Sculpt()); n > 0 {
			t.Errorf("%s is in the walls or the benches with %d faces", m.ID, n)
		}
	}
}

// A real server's quest is played through its screens alone: the talk, the
// thing to use, the tick and the end.
func TestAQuestOnARealServer(t *testing.T) {
	book, errs := quest.Load(os.DirFS("../../internal/questcheck/testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	start := func(step int) (g *game, turn func()) {
		// The guide's example stands in the giant Keep. Only the places of
		// the game's own quests have a spot in the Home Hex (#549).
		s, err := server.New(server.Config{Seed: 3, Capacity: 1, Armed: true, Quests: book, OldLayout: true})
		if err != nil {
			t.Fatal(err)
		}
		h := proto.Hello{Version: proto.Version, Name: "Ann", Key: localKey}
		who, err := s.Join(h)
		if err != nil {
			t.Fatal(err)
		}
		s.Leave(who)
		at, err := s.SkipToStep(who, book, "big_spoon", step)
		if err != nil {
			t.Fatal(err)
		}
		link, err := client.Local(s, h)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(link.Close)
		g = &game{link: link, valley: new(world.World), land: s.Land()}
		g.quests.book = book
		g.player.Pos = at
		turn = func() {
			for range 10 {
				s.Tick(0.1)
				g.hear(link.Events())
			}
			g.passQuests(1)
		}
		turn()
		return g, turn
	}

	g, turn := start(1)
	if o, ok := g.objective(); !ok || o.step.ID != "hear" {
		t.Fatalf("the objective is %+v %v", o.step, ok)
	}
	if h, ok := g.questHere(); !ok || h.word != "Talk to The Cook" {
		t.Fatalf("beside the Cook: %+v %v, with %+v", h.word, ok, g.folk)
	}
	g.useQuest()
	turn()
	if !g.talkOpen() {
		t.Fatal("no talk opened")
	}
	for range 2 {
		g.passQuests(1)
		g.pressQuest(questKey{next: true})
	}
	turn()
	if o, _ := g.objective(); o.step == nil || o.step.ID != "bring" {
		t.Errorf("after the talk the objective is %+v", o.step)
	}
	if len(g.quests.marker.Marks) == 0 {
		t.Error("the spoon has no mark")
	}

	g, turn = start(3)
	if h, ok := g.questHere(); !ok || h.word != "Use the soup bell" {
		t.Fatalf("at the bell: %+v %v, things %+v", h.word, ok, g.quests.props)
	}
	g.useQuest()
	turn()
	for i := 0; i < 10 && !g.rewardOpen(); i++ {
		turn()
		if g.talkOpen() {
			g.questBack()
		}
	}
	if !g.rewardOpen() || !slices.Contains(g.quests.journal.Memories, "twelve_bowls") {
		t.Errorf("the quest did not end: %+v", g.quests.journal)
	}
}

// One of several quests opens the next, and a keeper who knows it all has
// Pip's lessons behind them, as on the server.
func TestWhatOpensAQuest(t *testing.T) {
	g := &game{}
	lesson := &quest.Quest{ID: "a", Name: "One", Chapter: "lessons"}
	any := &quest.Quest{ID: "c", Name: "Three", Needs: quest.Needs{Any: []string{"a", "b"}}}
	all := &quest.Quest{ID: "d", Name: "Four", Needs: quest.Needs{Quests: []string{"a"}}}
	g.quests.book = &quest.Book{Quests: []*quest.Quest{lesson, {ID: "b", Name: "Two"}, any, all}}
	if st := g.standing(any); st.state != questNotYet || !slices.Equal(st.missing, []string{`First do "One" or "Two".`}) {
		t.Errorf("nothing done: %+v", st)
	}
	if st := g.standing(all); st.state != questNotYet || !slices.Equal(st.missing, []string{`First do "One".`}) {
		t.Errorf("nothing done: %+v", st)
	}
	g.quests.journal = quest.Journal{}.With(quest.Entry{ID: "b", Done: true})
	if st := g.standing(any); st.state != questReady {
		t.Errorf("with one of them done: %+v", st)
	}
	g.quests.journal = quest.Journal{KnowsAll: true}
	if g.standing(any).state != questReady || g.standing(all).state != questReady {
		t.Error("the lessons still stand in the way of one who knows it all")
	}
}
