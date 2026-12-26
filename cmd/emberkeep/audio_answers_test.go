package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/rack"
)

// asked opens a talk of one line with two answers or more, with a reader
// picked, and gives the ids of the line and of its answers.
func asked(t *testing.T, g *game, reader string) (line string, answers []string) {
	t.Helper()
	g.settings.Sound.Reader = reader
	q, talk := talkOf(t, func(k quest.Talk) bool {
		return len(k.Lines) == 1 && len(k.Choices) > 1 && !slices.ContainsFunc(k.Choices, func(c quest.Choice) bool { return c.If != "" })
	})
	g.openTalk(proto.TalkOpened{Quest: q.ID, Talk: talk.ID, Who: talk.Lines[0].Who})
	for _, c := range talk.Choices {
		answers = append(answers, q.AnswerID(reader, talk.ID, c.ID))
	}
	return q.LineID(talk.ID, talk.Lines[0]), answers
}

// passes lets a talk go on for some seconds, with an answer pointed at.
func passes(g *game, frame func(float64), mark int, seconds float64) {
	for range int(seconds*60 + 0.5) {
		if g.quests.talk != nil {
			g.quests.talk.mark = mark
		}
		g.passTalk(1.0 / 60)
		frame(1.0 / 60)
	}
}

// Pointing at an answer reads it, once, and stops whoever talks. Another
// answer stops it, and going back reads the first again.
func TestAnAnswerIsReadAsItIsPointedAt(t *testing.T) {
	for _, reader := range quest.Readers {
		g := keeperOnTheLand(t)
		h, frame := listening(t, g)
		line, answers := asked(t, g, reader)
		passes(g, frame, markNone, 1)
		if !slices.Contains(h.fetched, answers[0]) || !slices.Contains(h.fetched, answers[1]) {
			t.Errorf("the answers are not read ahead: %v", h.fetched)
		}
		passes(g, frame, 1, 0.1)
		if got := h.said(); !slices.Equal(got, []string{line}) || len(h.ended) != 0 {
			t.Fatalf("a pointer passing by: %v was said, %d stopped", got, len(h.ended))
		}
		passes(g, frame, 1, 1)
		if len(h.spoken) != 1 || h.spoken[0].who != reader || len(h.ended) != 1 {
			t.Fatalf("pointed at: %v was said, %d stopped", h.spoken, len(h.ended))
		}
		if got := h.said(); got[0] != answers[0] {
			t.Fatalf("%v was read, want %s", got, answers[0])
		}
		passes(g, frame, 2, 1)
		passes(g, frame, 1, 1)
		if got := h.said(); !slices.Equal(got, []string{answers[1], answers[0]}) || len(h.ended) != 3 {
			t.Errorf("%v was read, %d stopped", got, len(h.ended))
		}
		g.skipTalk()
		frame(1.0 / 60)
		if len(h.ended) != 4 {
			t.Error("the end of the talk does not stop the answer")
		}
	}
}

// A pointer that lay on the button before is on an answer as the bubble
// comes: the line is said to its end first.
func TestAPointerThatLiesThereWaitsForTheLine(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	line, answers := asked(t, g, "hero")
	passes(g, frame, 1, 5) // the test's lines last 6 seconds
	if got := h.said(); !slices.Equal(got, []string{line}) || len(h.ended) != 0 {
		t.Fatalf("while the line is said: %v, %d stopped", got, len(h.ended))
	}
	passes(g, frame, 1, 2)
	if got := h.said(); !slices.Equal(got, []string{answers[0]}) {
		t.Fatalf("after it: %v, want %s", got, answers[0])
	}
	// A menu over the talk: it says its line again, and the answer waits.
	g.menu.open = true
	passes(g, frame, 1, 1)
	g.menu.open = false
	passes(g, frame, 1, 5)
	if got := h.said(); !slices.Equal(got, []string{line}) {
		t.Errorf("back from a menu: %v", got)
	}
}

// Nobody reads until a reader is picked, and a file with a name that is not
// known picks nobody.
func TestNobodyReadsUntilOneIsPicked(t *testing.T) {
	for _, reader := range []string{"", "pip"} {
		g := keeperOnTheLand(t)
		h, frame := listening(t, g)
		line, _ := asked(t, g, reader)
		passes(g, frame, 1, 9)
		if got := h.said(); !slices.Equal(got, []string{line}) {
			t.Errorf("reader %q: %v was said", reader, got)
		}
	}
}

// An answer with no recording lets whoever talks go on.
func TestAnAnswerWithNoRecordingStopsNobody(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	line, answers := asked(t, g, "hero")
	h.silent = map[string]bool{answers[0]: true}
	passes(g, frame, markNone, 1)
	passes(g, frame, 1, 3)
	if got := h.said(); !slices.Equal(got, []string{line}) || len(h.ended) != 0 {
		t.Errorf("%v was said, %d stopped", got, len(h.ended))
	}
}

// The keyboard's ring goes before a pointer left lying on another answer.
func TestTheRingGoesBeforeThePointer(t *testing.T) {
	for _, c := range []struct{ over, ring, want int }{{1, 2, 2}, {2, 1, 1}, {2, 0, 2}, {0, 1, 1}, {0, 0, markNone}, {3, 0, markMore}} {
		var k questTalk
		for n := 1; n <= 3; n++ {
			do := questKey{answer: n}
			if n == 3 {
				do = questKey{more: true}
			}
			k.marks(do, c.over == n, c.ring == n)
		}
		k.marks(questKey{next: true}, false, false)
		if k.mark != c.want {
			t.Errorf("over %d, ring %d: %d is read, want %d", c.over, c.ring, k.mark, c.want)
		}
	}
}

// The answers and pictures that the game itself has are the ones recorded,
// by both readers.
func TestTheGamesOwnAnswersAreTheOnesRecorded(t *testing.T) {
	b, err := os.ReadFile("../../tools/speech/lines/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Lines []struct{ ID, Who, Text string }
	}
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	texts := map[spokenLine]string{}
	for _, l := range file.Lines {
		texts[spokenLine{l.Who, l.ID}] = l.Text
	}
	for _, reader := range quest.Readers {
		g := keeperOnTheLand(t)
		g.settings.Sound.Reader = reader
		is := func(mark int, text string) {
			t.Helper()
			l := g.answerRead(mark)
			if got := texts[l]; strings.TrimRight(got, ".") != strings.TrimRight(strings.ReplaceAll(text, "&", "and"), ".") {
				t.Errorf("%v is recorded as %q, and the game shows %q", l, got, text)
			}
			delete(texts, l)
		}
		for id, k := range wakeTalks {
			g.openWake(id)
			for i, c := range k.Choices {
				is(i+1, c.Text)
			}
		}
		g.openWake(wakeWhich)
		all := g.firstLessons()
		for i, q := range all {
			is(i+1, lessonName(q))
		}
		is(len(all)+1, wakeKnowIt)
		is(markMore, tellMore)
		if n := len(g.readable()); n != len(all)+1 {
			t.Errorf("%d pictures are read ahead", n)
		}
		g.openWake(wakePick) // the rack's weapons have the recordings of their pictures
		for i, l := range g.readable() {
			if want := (spokenLine{reader, quest.ReadID(reader, "lesson", rack.Built()[i].Type.ID())}); l != want || i >= len(all) {
				t.Errorf("weapon %d of the rack is read as %v", i+1, l)
			}
		}
		if g.answerRead(len(rack.Built())+1) != (spokenLine{}) {
			t.Error("Not yet has a recording")
		}
	}
	if len(texts) > 0 {
		t.Errorf("the game never shows %v", texts)
	}
}

func TestPointerAlreadyOnLessonWaitsForPip(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	g.settings.Sound.Reader = "hero"
	g.openWake(wakeWhich)
	var k ui.Kit // pointer at the origin
	card := ui.Rect{X: -10, Y: -10, W: 100, H: 100}
	for range 60 {
		g.passTalk(1.0 / 60)
		frame(1.0 / 60)
		talk := g.quests.talk
		talk.mark = markNone
		_, over := k.Pressed(card, talk.age >= talkGrace)
		talk.markLesson(&k, card, 1, over, false)
	}
	if len(h.spoken) != 1 || h.spoken[0].who != "pip" || len(h.ended) != 0 {
		t.Fatalf("Pip was interrupted: %v, ended %v", h.spoken, h.ended)
	}
}

func TestPointerMovesBetweenAnswersDuringClickDelay(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	line, answers := asked(t, g, "hero")
	passes(g, frame, 1, 0.1)
	passes(g, frame, 2, 0.5)
	if got := h.said(); !slices.Equal(got, []string{line, answers[1]}) || len(h.ended) != 1 {
		t.Fatalf("moving to the second answer: said %v, ended %v", got, h.ended)
	}
}
