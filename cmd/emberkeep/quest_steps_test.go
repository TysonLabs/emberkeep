package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// onStep is a game on a step of a written quest, with a clock of its own
// that is the server's too.
func onStep(t *testing.T, id, step string) (g *game, asked *[]proto.Request, now *float64) {
	t.Helper()
	g, asked = questGame(t)
	g.quests.book = quest.Written()
	if g.quests.book.Quest(id).Step(step) < 0 {
		t.Fatalf("%s has no step %q", id, step)
	}
	now = new(float64)
	*now = 100
	g.wall = func() float64 { return *now }
	g.sclock = serverClock{}
	g.hear([]proto.Event{following(id, on(id, step, 0))})
	return g, asked, now
}

func (g *game) beside(q, prop string, spot int, change func(*proto.QuestProp)) {
	e := proto.QuestProp{Quest: q, Prop: prop, Spot: spot, State: proto.PropHere, Pos: g.player.Pos}
	if change != nil {
		change(&e)
	}
	g.hear([]proto.Event{e})
}

func lastAct(t *testing.T, asked *[]proto.Request) proto.PropAct {
	t.Helper()
	for i := len(*asked) - 1; i >= 0; i-- {
		if a, ok := (*asked)[i].(proto.PropAct); ok {
			return a
		}
	}
	t.Fatal("nothing was asked")
	return proto.PropAct{}
}

// A thing in hand that must be turned has the key at its place, and one key
// goes round every way it can sit.
func TestTheKeyTurnsABrick(t *testing.T) {
	g, asked, _ := onStep(t, "last_brick", "zigzag")
	held := proto.QuestProp{Quest: "last_brick", Prop: "brick_zigzag", Spot: 1, State: proto.PropCarried, Who: me}
	g.hear([]proto.Event{held})
	if h, ok := g.questHere(); ok {
		t.Errorf("far from its place the key says %q", h.word)
	}
	g.hear([]proto.Event{proto.QuestMarker{Quest: "last_brick", Step: "zigzag", Marks: [][3]float64{g.player.Pos}, Within: 3}})
	seen := map[[2]int]bool{}
	for range 8 {
		if !g.useQuest() {
			t.Fatal("no key at its place")
		}
		a := lastAct(t, asked)
		if a.Act != proto.PropTurn {
			t.Fatalf("it asks %+v", a)
		}
		held.Yaw, held.Flip = a.Turn, a.Flip
		g.hear([]proto.Event{held})
		over := 0
		if a.Flip {
			over = 1
		}
		seen[[2]int{quartersOf(a.Turn), over}] = true
	}
	if len(seen) != 8 {
		t.Errorf("one key finds %d of the 8 ways it can sit", len(seen))
	}
	// As it fits it stands upright.
	c := quest.Written().Quest("last_brick").Steps[g.quests.book.Quest("last_brick").Step("zigzag")].Carry
	if roll, over := rollOf(c, proto.QuestProp{Yaw: float64(c.Turns) * math.Pi / 2, Flip: c.Flip}); roll != 0 || over {
		t.Errorf("the way it fits is drawn turned by %v, over %v", roll, over)
	}
}

// The key held turns the mirror whose turn it is, slowly near a star, and is
// told to the server a few times a second.
func TestAHeldKeyTurnsAMirror(t *testing.T) {
	g, asked, _ := onStep(t, "moved_the_moon", "star_spoon")
	id, p := "moved_the_moon", g.player.Pos
	g.beside(id, "mirror", 1, nil)
	g.beside(id, "mirror", 2, func(e *proto.QuestProp) { e.Pos[0] += 20 })
	h, ok := g.questHere()
	if !ok || !strings.Contains(h.word, "(hold)") {
		t.Fatalf("at the first mirror the key says %q", h.word)
	}
	turned := func(from float64) float64 {
		g.beside(id, "mirror", 1, func(e *proto.QuestProp) { e.Yaw = from })
		g.quests.keyed = questKeyed{}
		*asked = nil
		for range 20 {
			g.quests.age += 0.05
			g.holdQuestKey(true, 0.05)
		}
		if n := len(*asked); n < 5 || n > 11 {
			t.Errorf("one second of holding told the server %d times", n)
		}
		return math.Remainder(lastAct(t, asked).Turn-from, 2*math.Pi)
	}
	fast, slow := turned(2), turned(-0.2) // the next mirror is at 0
	if fast < 0.7 || slow > 0.6*fast {
		t.Errorf("a second turns it %.2f, and %.2f near its goal", fast, slow)
	}
	// Passed on, it stays, and the next one has the key.
	g.beside(id, "mirror", 1, func(e *proto.QuestProp) { e.State = proto.PropDone })
	if h, ok := g.questHere(); ok {
		t.Errorf("a mirror that passes the ray on says %q", h.word)
	}
	g.player.Pos[0] = p[0] + 20
	if _, ok := g.questHere(); !ok {
		t.Error("the last mirror has no key")
	}
	if rays := g.questRays(); len(rays) != 3 {
		t.Errorf("%d stretches of light: from the lamp, on, and out", len(rays))
	}
}

// A key held is told again and again; so is no other.
func TestAKeyIsHeldOnlyWhereAThingWantsIt(t *testing.T) {
	g, asked, _ := onStep(t, "forgotten_song", "sock")
	g.beside("forgotten_song", "bell_sock", 1, nil)
	for range 20 {
		g.quests.age += 0.05
		g.holdQuestKey(true, 0.05)
	}
	if n := len(*asked); n < 5 {
		t.Errorf("a second of holding on is told %d times", n)
	}
	g, asked, _ = onStep(t, "statue_blinked", "lamp")
	g.beside("statue_blinked", "stone_lamp", 1, nil)
	for range 20 {
		g.quests.age += 0.05
		g.holdQuestKey(true, 0.05)
	}
	if n := len(*asked); n != 0 {
		t.Errorf("a lamp to light once is told %d times", n)
	}
}

// The last of many presses uses nothing else that is near.
func TestALatePressUsesNothingElse(t *testing.T) {
	g, _, _ := onStep(t, "nobody_said_stop", "drum")
	g.beside("nobody_said_stop", "beat", 1, nil)
	g.quests.age = 5
	g.pressUse()
	g.beside("nobody_said_stop", "beat", 1, func(e *proto.QuestProp) { e.State = proto.PropAway })
	g.quests.age += 0.3
	if !g.useQuest() {
		t.Error("a press just after the last beat goes to something else")
	}
	g.quests.age += keyAfter + 1
	if g.useQuest() {
		t.Error("the key stays taken")
	}
}

// The ring opens and closes by the server's clock, is seen with no sound,
// and says when a press counts.
func TestTheRingSaysWhenAPressCounts(t *testing.T) {
	g, _, now := onStep(t, "until_a_spoon", "spoon_one")
	g.beside("until_a_spoon", "small_glow", 1, func(e *proto.QuestProp) { e.From, e.Until = 101, 103 })
	look := func(at float64) (rings []questRing, state string) {
		*now = at
		q := g.quests.book.Quest("until_a_spoon")
		return g.questRings(), g.thingNow(q, g.quests.props[questThing{"until_a_spoon", "small_glow", 1}]).State
	}
	if r, s := look(100.5); len(r) != 0 || s == questprop.Ready {
		t.Errorf("before it opens: %v, %q", r, s)
	}
	if r, s := look(102); len(r) != 1 || r[0].ready || math.Abs(r[0].share-0.5) > 1e-9 || s == questprop.Ready {
		t.Errorf("half closed: %+v, %q", r, s)
	}
	if r, s := look(102.8); len(r) != 1 || !r[0].ready || s != questprop.Ready {
		t.Errorf("about to close: %+v, %q", r, s)
	}
}

// A wrong guess shakes and says why, and is offered as the right one is: the
// words must not give it away.
func TestAWrongThingCanBeTried(t *testing.T) {
	g, asked, _ := onStep(t, "hide_and_seek", "statue")
	g.beside("hide_and_seek", "stone_statue", 1, nil)
	h, ok := g.questHere()
	if !ok || !strings.HasPrefix(h.word, "Tap") || !g.useQuest() || lastAct(t, asked).Act != proto.PropUse {
		t.Fatalf("a stone statue says %q", h.word)
	}
	note := proto.QuestNote{Note: proto.NoteQuestAgain, Quest: "hide_and_seek", Step: "statue", Prop: "stone_statue", Spot: 1}
	if w := g.againWords(note); w != "A stone statue does nothing." {
		t.Errorf("it says %q", w)
	}
	g.hear([]proto.Event{note})
	q := g.quests.props[questThing{"hide_and_seek", "stone_statue", 1}]
	if still, bodies, _ := g.questParts(q); len(still) != 0 || len(bodies) != 1 {
		t.Errorf("it does not shake: %d still, %d moving", len(still), len(bodies))
	}
	g.passThings(0.01)
	g.quests.age += thingShake + 0.1
	g.passThings(0.01)
	if still, _, _ := g.questParts(q); len(still) != 1 {
		t.Error("it shakes on for ever")
	}

	// A book before another book's shelf.
	g, asked, _ = onStep(t, "slightly_overdue", "shelves")
	g.hear([]proto.Event{proto.QuestProp{Quest: "slightly_overdue", Prop: "ship_book", Spot: 1, State: proto.PropCarried, Who: me}})
	g.beside("slightly_overdue", "pie_shelf", 1, nil)
	if !g.useQuest() {
		t.Fatal("no key at the wrong shelf")
	}
	if a := lastAct(t, asked); a.Act != proto.PropPut || a.Prop != "ship_book" {
		t.Errorf("it asks %+v", a)
	}
	g.beside("slightly_overdue", "pie_shelf", 1, func(e *proto.QuestProp) { e.State = proto.PropAway })
	g.beside("slightly_overdue", "ship_shelf", 1, nil)
	if h, ok := g.questHere(); ok {
		t.Errorf("at its own shelf it goes in by itself, and the key says %q", h.word)
	}
}

// What runs is drawn on its way and not in jumps, spreads its wings, warns
// with a circle before it sneezes, and can be taken while it sits dizzy.
func TestARunawayIsSeenRunning(t *testing.T) {
	g, _, now := onStep(t, "soup_of_the_century", "pepper")
	id := "soup_of_the_century"
	at := questThing{id, "pepper", 1}
	g.beside(id, "pepper", 1, nil)
	g.passThings(0.02)
	g.beside(id, "pepper", 1, func(e *proto.QuestProp) { e.Pos[0] += 2 })
	g.passThings(0.05)
	w := g.quests.moved.things[at]
	if x := w.at[0] - g.player.Pos[0]; x <= 0.1 || x >= 1.9 {
		t.Errorf("a twentieth of a second takes it %.2f of 2 blocks", x)
	}
	q := g.quests.book.Quest(id)
	if s := g.thingNow(q, g.quests.props[at]).State; s != questprop.Moves {
		t.Errorf("on its way it is %q", s)
	}
	if _, ok := g.questHere(); ok {
		t.Error("it can be taken before it sneezed")
	}
	g.beside(id, "pepper", 1, func(e *proto.QuestProp) { e.From, e.Until = *now-0.5, *now+1 })
	if d := g.questDangers(); len(d) != 1 || d[0].WindUp != 1.5 {
		t.Errorf("before the sneeze there are the circles %+v", d)
	}
	g.beside(id, "pepper", 1, func(e *proto.QuestProp) { e.Flip, e.From, e.Until = true, *now-1, *now+2 })
	if s := g.thingNow(q, g.quests.props[at]).State; s != questprop.Dizzy || len(g.questDangers()) != 0 {
		t.Errorf("after it, it is %q", s)
	}
	if _, ok := g.questHere(); !ok {
		t.Error("dizzy, it cannot be taken")
	}
}

// What is carried is in the arms, on the feet or on a rope, as the quest
// says, and a keeper's own boot is not before their eyes.
func TestHowAThingIsCarried(t *testing.T) {
	held := func(id, step, prop string) (*game, []questBody) {
		g, _, _ := onStep(t, id, step)
		p := proto.QuestProp{Quest: id, Prop: prop, Spot: 1, State: proto.PropCarried, Who: me}
		g.hear([]proto.Event{p})
		for range 40 {
			g.player.Pos[0] += 0.25
			g.passThings(0.05)
		}
		_, b, ok := g.questParts(p)
		if !ok {
			t.Fatalf("%s is a picture", prop)
		}
		return g, b
	}
	if g, b := held("one_boot", "moving_day", "small_one"); len(b) != 1 || b[0].at[1] >= g.player.Pos[1]+headHigh || g.carriedTitle() != "In your arms" {
		t.Errorf("in the arms: %+v", b)
	}
	g, b := held("one_boot", "hop_home", "giant_boot")
	if len(b) != 0 {
		t.Errorf("a keeper's own boot is before their eyes: %+v", b)
	}
	g.third = true
	if _, b, _ := g.questParts(g.quests.props[questThing{"one_boot", "giant_boot", 1}]); len(b) != 1 || b[0].name != "quest_boot_hop" {
		t.Errorf("from behind they wear %+v", b)
	}
	if g, b := held("until_a_spoon", "big_iron", "big_iron"); len(b) != 2 || b[1].name != "quest_order_slip" || math.Abs(g.player.Pos[0]-b[0].at[0]-ropeLong) > 0.1 {
		t.Errorf("on the rope: %+v behind %v", b, g.player.Pos)
	}
}
