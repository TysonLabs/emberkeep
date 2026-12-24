package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// peopleGame is a game with a quest that has all of quest_people.go in it.
func peopleGame(t *testing.T) (*game, *[]proto.Request) {
	t.Helper()
	g, asked := questGame(t)
	g.at.realm = proto.Land
	b := *g.quests.book
	b.Quests = append([]*quest.Quest{{
		ID: "loud_day", Name: "A Loud Day", Giver: "librarian", Chapter: "household",
		Steps: []quest.Step{
			{ID: "hear", Kind: quest.KindTalk, Objective: "Hear it.", Talk: &quest.TalkTo{Who: "librarian", Talk: "crash"},
				Look: []quest.Place{{In: quest.InKeep, At: &[3]float64{0, 40, 0}}, {In: quest.InKeep, At: &[3]float64{40, 0, 0}}}},
			{ID: "note", Kind: quest.KindCarry, Objective: "Take the note round.", Carry: &quest.Carry{Prop: "note", Count: 1, Round: []string{"librarian", "gardener", "pip"}}},
		},
		Talks: []quest.Talk{
			{ID: "crash", Lines: []quest.Line{
				{Who: "pip", Text: "Lovely.", Wait: 2, Cue: "far.crash", Picture: "far_shelf"},
				{Who: "librarian", Text: "That was my nice shelf."}},
				Choices: []quest.Choice{{ID: "sorry", Text: "Sorry!"}, {ID: "smith", Text: "It was the Smith.", If: "late_book"}, {ID: "who", Text: "Who was that?"}}},
		},
	}}, b.Quests...)
	g.quests.book = &b
	return g, asked
}

// A pause shows no words and no answers, its sound and its picture come in
// the middle of it, and a key goes on at once: the sound is heard all the same.
func TestAPauseBeforeALine(t *testing.T) {
	g, asked := peopleGame(t)
	p := &g.quests.people
	g.hear([]proto.Event{proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}})
	g.passQuests(0.5)
	if !g.quests.talk.waiting() || p.sounds != 0 || p.edgeLeft != 0 {
		t.Errorf("after half a second: waiting %v, %d sounds, the picture %v", g.quests.talk.waiting(), p.sounds, p.edgeLeft)
	}
	g.passQuests(0.5)
	if p.sounds != 1 || p.sound != "far.crash" || p.edge != "far_shelf" || p.edgeLeft == 0 {
		t.Errorf("in the pause: %+v", *p)
	}
	g.passQuests(0.9)
	if !g.quests.talk.waiting() || g.speaks("pip") {
		t.Error("the pause is over too early, or Pip speaks in it")
	}
	g.passQuests(0.2)
	if g.quests.talk.waiting() || p.sounds != 1 || !g.speaks("pip") {
		t.Errorf("after the pause: waiting %v, %d sounds", g.quests.talk.waiting(), p.sounds)
	}
	g.pressQuest(questKey{next: true})
	if g.quests.talk.at != 0 {
		t.Error("a key pressed in the pause passed the words by")
	}
	g.passQuests(4)
	if p.edgeLeft != 0 {
		t.Error("the picture stays")
	}

	g.closeTalk()
	g.hear([]proto.Event{proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}})
	g.passQuests(0.4)
	g.pressQuest(questKey{next: true})
	if talk := g.quests.talk; talk == nil || talk.at != 0 || talk.waiting() || p.sounds != 2 {
		t.Errorf("a key in the pause: %+v, %d sounds", talk, p.sounds)
	}
	g.passQuests(0.4)
	g.pressQuest(questKey{next: true})
	if g.quests.talk.at != 1 || len(*asked) != 0 {
		t.Errorf("then the next line: at %d, asked %v", g.quests.talk.at, *asked)
	}
}

// A small bubble waits too, each line has its own speaker, and nothing shows
// in the pause.
func TestASmallBubbleWaits(t *testing.T) {
	g, asked := peopleGame(t)
	g.hear([]proto.Event{proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "pip", Small: true}})
	g.passQuests(1)
	b := &g.quests.bubbles[0]
	if !b.waiting() || bubbleNow(g) != "" || g.quests.people.sounds != 1 || g.inMenu() {
		t.Errorf("in the pause: waiting %v, shows %q, %d sounds", b.waiting(), bubbleNow(g), g.quests.people.sounds)
	}
	g.passQuests(1.1)
	if b.waiting() || b.speaker() != "pip" || bubbleNow(g) == "" {
		t.Error("no words after the pause")
	}
	g.passQuests(bubbleTime("Lovely."))
	if b.speaker() != "librarian" || b.lines[0] != "That was my nice shelf." {
		t.Errorf("then %s says %v", b.speaker(), b.lines)
	}
	g.passQuests(bubbleTime("That was my nice shelf."))
	if len(g.quests.bubbles) != 0 || len(*asked) != 1 {
		t.Errorf("%d bubbles left, asked %v", len(g.quests.bubbles), *asked)
	}
}

// A voice from the other end of the Keep is one from far off, and Pip's is not.
func TestAVoiceFromFarOff(t *testing.T) {
	g, _ := peopleGame(t)
	for _, c := range []struct {
		who string
		far float64
		off bool
	}{{"librarian", 10, false}, {"librarian", 150, true}, {"pip", 150, false}, {"nobody", 0, false}} {
		g.folk = []castSpot{{Key: "librarian", At: up(g.player.Pos, c.far)}, {Key: "pip", At: up(g.player.Pos, c.far)}}
		if got := g.farOff(c.who); got != c.off {
			t.Errorf("%s, %g blocks away: from far off is %v", c.who, c.far, got)
		}
	}
}

// Only who did the quest has its answer, and its number is the one shown.
func TestAnAnswerForWhoDidIt(t *testing.T) {
	for _, did := range []bool{false, true} {
		g, asked := peopleGame(t)
		j := quest.Journal{Following: "loud_day"}.With(on("loud_day", "hear", 0))
		if did {
			j = j.With(quest.Entry{ID: "late_book", Done: true})
		}
		g.hear([]proto.Event{proto.Journal{Journal: j}, proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}})
		g.quests.talk.at, g.quests.talk.age = 1, 1
		want, id := 2, "who"
		if did {
			want, id = 3, "smith"
		}
		if n := len(g.answers()); n != want {
			t.Errorf("did it %v: %d answers", did, n)
		}
		*asked = nil
		g.pressQuest(questKey{answer: 2})
		if a, ok := (*asked)[0].(proto.TalkAct); !ok || a.Choice != id {
			t.Errorf("did it %v: the second answer asked %v", did, *asked)
		}
	}
}

// The camera looks at each place in its turn as the talk opens, once, and is
// back as it was. What is aimed at does not move, and with Reduced motion it
// is a cut.
func TestTheCameraLooks(t *testing.T) {
	g, _ := peopleGame(t)
	g.hear([]proto.Event{following("loud_day", on("loud_day", "hear", 0))})
	g.passQuests(1)
	if len(g.quests.people.look) != 0 {
		t.Fatal("it looks before the talk")
	}
	x, y, z := g.land.KeepOrigin()
	g.cam = flycam.Camera{X: float32(x) - 60, Y: float32(y) + 2, Z: float32(z), Yaw: 1}
	cam := g.cam
	g.hear([]proto.Event{proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}})
	g.passQuests(0.01)
	if g.questCamera(cam) != cam {
		t.Error("it jumps as it begins")
	}
	faces := func(to [3]float64) float64 {
		c := g.questCamera(cam)
		fx, fy, fz := c.Forward()
		d := [3]float64{to[0] - float64(c.X), to[1] - float64(c.Y), to[2] - float64(c.Z)}
		l := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
		return (float64(fx)*d[0] + float64(fy)*d[1] + float64(fz)*d[2]) / l
	}
	at := func(dx, dy float64) [3]float64 { return [3]float64{float64(x) + dx, float64(y) + dy, float64(z)} }
	g.passQuests(1.5)
	if k := faces(at(0, 40)); k < 0.9999 {
		t.Errorf("the first place: %g", k)
	}
	g.passQuests(2)
	if k := faces(at(40, 0)); k < 0.999 {
		t.Errorf("the second place: %g", k)
	}
	g.passQuests(2)
	g.passQuests(0.1)
	if g.questCamera(cam) != cam || g.cam != cam || len(g.quests.people.look) != 0 {
		t.Error("it is not back as it was")
	}

	g.quests.people.looked = ""
	g.settings.ReducedMotion = true
	g.passQuests(0.01)
	g.passQuests(0.05)
	if k := faces(at(0, 40)); k < 0.9999 {
		t.Errorf("with reduced motion it is on its way: %g", k)
	}
}

// Four friends see all the answers side by side. A keeper alone sees none.
func TestTheAnswersSideBySide(t *testing.T) {
	g, _ := peopleGame(t)
	g.others = map[int]*other{2: {name: "Bob"}, 3: {name: "Cat"}}
	open := proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}
	g.hear([]proto.Event{open})
	g.quests.talk.at, g.quests.talk.age = 1, 1
	g.pressQuest(questKey{answer: 1})
	if len(g.answersNow()) != 0 {
		t.Error("a keeper alone is shown their own answer")
	}
	for _, e := range []proto.TalkAnswered{{Who: 2, Quest: "loud_day", Talk: "crash", Choice: "who"}, {Who: 3, Quest: "loud_day", Talk: "crash", Choice: "sorry"},
		{Who: 2, Quest: "loud_day", Talk: "crash", Choice: "sorry"}, {Who: 3, Quest: "loud_day", Talk: "crash", Choice: "nothing"}, {Who: 3, Quest: "none", Talk: "crash", Choice: "who"}} {
		g.hear([]proto.Event{e})
	}
	want := map[string]string{"You": "Sorry!", "Bob": "Sorry!", "Cat": "Sorry!"}
	if now := g.answersNow(); len(now) != 3 {
		t.Errorf("%+v", now)
	} else {
		for _, a := range now {
			if want[a.name] != a.text {
				t.Errorf("%s answered %q", a.name, a.text)
			}
		}
	}
	g.passQuests(answersFor + 0.1)
	if len(g.answersNow()) != 0 {
		t.Error("they stay for good")
	}
	// A friend was first: it is there as this keeper reads, however long.
	g.hear([]proto.Event{open, proto.TalkAnswered{Who: 2, Quest: "loud_day", Talk: "crash", Choice: "who"}})
	g.passQuests(60)
	if len(g.answersNow()) != 1 {
		t.Error("a slow reader does not see what a friend said")
	}
}

// The chips are side by side, on the screen, and none over another.
func TestTheAnswerChips(t *testing.T) {
	for _, w := range []float32{1280, 1920} {
		r := chipRows(w, 100, []float32{200, 300, 500, 2000})
		if len(r) != 4 || r[0].Y != r[1].Y {
			t.Fatalf("%g wide: %v", w, r)
		}
		for i, a := range r {
			if a.X < 0 || a.X+a.W > w-hudMargin-questTrackWide {
				t.Errorf("%g wide: chip %d is off the screen, or over the tracker: %v", w, i, a)
			}
			for _, b := range r[:i] {
				if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
					t.Errorf("%g wide: %v is over %v", w, a, b)
				}
			}
		}
	}
}

// The hint that shows the answer has the first answer glow.
func TestTheFirstAnswerGlows(t *testing.T) {
	g, _ := peopleGame(t)
	g.hear([]proto.Event{following("loud_day", on("loud_day", "hear", 0)), proto.TalkOpened{Quest: "loud_day", Talk: "crash", Who: "librarian"}})
	if g.glowsFirst() {
		t.Error("it glows before the hint")
	}
	g.hear([]proto.Event{proto.QuestNote{Note: proto.NoteQuestShow, Quest: "loud_day", Step: "hear"}})
	if !g.glowsFirst() {
		t.Error("it does not glow")
	}
}

// The note that goes round is counted by who had it: those who are awake, and
// the last place.
func TestTheRoundIsCounted(t *testing.T) {
	g, _ := peopleGame(t)
	e := on("loud_day", "note", 0)
	e.Marks = []string{"librarian"}
	j := quest.Journal{Following: "loud_day", Met: []string{"librarian", "pip"}}.With(e)
	g.hear([]proto.Event{proto.Journal{Journal: j}})
	if o, ok := g.objective(); !ok || o.count != 1 || o.of != 3 {
		t.Errorf("%d of %d", o.count, o.of)
	}
}

// Pip offers the quest of a giant who sleeps, and the giant does once awake.
func TestPipOffersWhileTheGiverSleeps(t *testing.T) {
	g, _ := questGame(t)
	g.at.realm = proto.Land
	q := g.quests.book.Quest("late_book")
	p := g.player.Pos
	g.folk = []castSpot{{Key: "pip", At: p}, {Key: q.Giver, At: p, Asleep: true}}
	j := quest.Journal{Met: []string{"pip"}}
	for _, id := range q.Needs.Quests {
		j = j.With(quest.Entry{ID: id, Done: true})
	}
	g.progress.Character.Level = 30
	for _, who := range []string{"pip", q.Giver} {
		j, _ = j.Meet(who)
		g.hear([]proto.Event{proto.Journal{Journal: j}})
		other := map[string]string{"pip": q.Giver, q.Giver: "pip"}[who]
		if got := g.gives(who); got != q {
			t.Errorf("%s offers %v", who, got)
		}
		if got := g.gives(other); got == q {
			t.Errorf("%s offers it too", other)
		}
		if at, ok := g.pointed(); !startArmed && (!ok || at.who != who) {
			t.Errorf("the star is over %q", at.who)
		}
	}
}

// Who walks is drawn on the way from step to step, and one who is somewhere
// else at once is there at once. So are the things that walk.
func TestTheyWalkSmoothly(t *testing.T) {
	was, to := [3]float64{0, 5, 0}, [3]float64{0.5, 5, 0}
	at := walked(was, to, 1.0/60)
	if at[0] <= 0 || at[0] >= 0.5 {
		t.Errorf("a frame later they are at %v", at)
	}
	if at := walked(was, [3]float64{50, 5, 0}, 1.0/60); at[0] != 50 {
		t.Errorf("they fly through the Keep: %v", at)
	}
	g, _ := peopleGame(t)
	key := questThing{"loud_day", "note", 1}
	p := proto.QuestProp{State: proto.PropHere, Pos: was}
	if g.glides(key, p) != was {
		t.Error("it is not where it is at first")
	}
	p.Pos = to
	g.quests.age += 1.0 / 60
	if at := g.glides(key, p); at[0] <= 0 || at[0] >= 0.5 {
		t.Errorf("a frame later the thing is at %v", at)
	}
	g.quests.age += 2
	if at := g.glides(key, p); math.Abs(at[0]-0.5) > 0.001 {
		t.Errorf("it never comes: %v", at)
	}
}

// A statue is there to talk to, and only the Keep's stones are drawn.
func TestAStatueIsNotDrawnTwice(t *testing.T) {
	g, _ := peopleGame(t)
	g.castAt(proto.CastAt{Who: "gate_guardian", Shown: true, Awake: true, Pos: g.player.Pos})
	g.castAt(proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: g.player.Pos})
	v := newCastView(nil)
	v.tend(g, true, 0.1)
	if len(g.folk) != 2 || len(v.actors) != 1 || v.actors[0].spot.Key != "gardener" {
		t.Errorf("%d are here, %d are drawn", len(g.folk), len(v.actors))
	}
}

// Every sound and picture a line of a quest names is there.
func TestTheLinesCuesAreThere(t *testing.T) {
	n := 0
	for _, q := range quest.Written().Quests {
		for _, talk := range q.Talks {
			for i, l := range talk.Lines {
				if l.Cue != "" && audio.Built().Events[l.Cue] == nil {
					t.Errorf("%s, talk %s, line %d: no sound %q", q.ID, talk.ID, i+1, l.Cue)
				}
				if l.Picture != "" && questPicture(l.Picture, "") != l.Picture {
					t.Errorf("%s, talk %s, line %d: no picture %q", q.ID, talk.ID, i+1, l.Picture)
				}
				if l.Cue != "" || l.Picture != "" {
					n++
				}
			}
		}
	}
	if n == 0 {
		t.Error("no line has any")
	}
}
