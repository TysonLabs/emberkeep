package main

import (
	"encoding/json"
	"github.com/TysonLabs/emberkeep/internal/jokebook"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// talkOf gives a quest and a talk of it that a test may open.
func talkOf(t *testing.T, fits func(quest.Talk) bool) (*quest.Quest, quest.Talk) {
	t.Helper()
	for _, q := range quest.Built().Quests {
		for _, k := range q.Talks {
			if !slices.ContainsFunc(k.Lines, func(l quest.Line) bool { return l.When != nil || l.Wait > 0 || l.More }) && fits(k) {
				return q, k
			}
		}
	}
	t.Fatal("no quest has such a talk")
	return nil, quest.Talk{}
}

func (h *heardList) said() (out []string) {
	for _, s := range h.spoken {
		out = append(out, s.id)
	}
	h.spoken = nil
	return out
}

// The line of a bubble is heard as it opens, once, and stops at once as the
// next one comes, and as the talk is skipped.
func TestABubbleSpeaksAndTheNextOneStopsIt(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	q, talk := talkOf(t, func(k quest.Talk) bool { return len(k.Lines) == 2 && len(k.Choices) == 0 })
	g.openTalk(proto.TalkOpened{Quest: q.ID, Talk: talk.ID, Who: talk.Lines[0].Who})
	one, two := q.LineID(talk.ID, talk.Lines[0]), q.LineID(talk.ID, talk.Lines[1])
	for range 60 {
		g.passTalk(1.0 / 60)
		frame(1.0 / 60)
	}
	if got := h.said(); !slices.Equal(got, []string{one}) {
		t.Fatalf("%v was said, want %s once", got, one)
	}
	if !slices.Contains(h.fetched, two) {
		t.Errorf("the next line is not read ahead: %v", h.fetched)
	}
	if len(h.ended) != 0 {
		t.Fatal("it was stopped while its bubble showed")
	}
	g.pressTalk(questKey{next: true})
	frame(1.0 / 60)
	if got := h.said(); !slices.Equal(got, []string{two}) || len(h.ended) != 1 {
		t.Fatalf("%v was said and %d lines were stopped", got, len(h.ended))
	}
	g.skipTalk()
	frame(1.0 / 60)
	if got := h.said(); len(got) != 0 || len(h.ended) != 2 {
		t.Errorf("after Skip %v was said and %d lines were stopped", got, len(h.ended))
	}
}

// A line that is read a moment late is still spoken, one that is much too
// late is not, and one with no recording holds nothing up.
func TestALateLineAndOneWithNoRecording(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	q, talk := talkOf(t, func(k quest.Talk) bool { return len(k.Lines) == 1 && len(k.Choices) == 0 })
	id := q.LineID(talk.ID, talk.Lines[0])
	open := func() {
		g.openTalk(proto.TalkOpened{Quest: q.ID, Talk: talk.ID, Who: talk.Lines[0].Who})
	}
	for _, c := range []struct {
		late float64
		want int
	}{{0.2, 1}, {2 * voiceLate, 0}} {
		h.unread = map[string]bool{id: true}
		open()
		for range int(c.late * 60) {
			frame(1.0 / 60)
		}
		h.unread = nil
		frame(1.0 / 60)
		if got := h.said(); len(got) != c.want {
			t.Errorf("read after %v s: %v was said", c.late, got)
		}
		g.skipTalk()
		frame(1.0 / 60)
	}
	h.silent = map[string]bool{id: true}
	open()
	g.quests.talk.age = 1
	frame(1.0 / 60)
	g.pressTalk(questKey{next: true})
	if g.quests.talk != nil {
		t.Error("a talk with no recording does not go on")
	}
}

// A small bubble stays until its line was said, and no longer; without
// sound it takes its own time.
func TestASmallBubbleWaitsForItsLine(t *testing.T) {
	took := func(sound bool) float64 {
		g := keeperOnTheLand(t)
		h, frame := listening(t, g)
		if !sound {
			h.silent = map[string]bool{"small_fire-army-nudge": true}
		}
		g.quests.bubbles = []questBubble{{who: "pip", lines: []string{"Hop!"}, voice: "small_fire-army-nudge"}}
		s := 0.0
		for len(g.quests.bubbles) > 0 && s < 30 {
			g.passTalk(1.0 / 60)
			frame(1.0 / 60)
			s += 1.0 / 60
		}
		if n := len(h.said()); sound && n != 1 || !sound && n != 0 {
			t.Errorf("sound %v: it was said %d times", sound, n)
		}
		return s
	}
	if s := took(false); s > bubbleTime("Hop!")+0.1 {
		t.Errorf("with no recording it shows for %v s", s)
	}
	if s := took(true); s < 6 || s > 7 { // the test's lines last 6 seconds
		t.Errorf("it shows for %v s, and its line lasts 6", s)
	}
}

// A small bubble that a menu covers waits, and is heard after it.
func TestASmallBubbleWaitsBehindAMenu(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	g.quests.bubbles = []questBubble{{who: "pip", lines: []string{"Hop!"}, voice: "small_fire-army-nudge"}}
	g.menu.open = true
	for range 20 * 60 {
		g.passTalk(1.0 / 60)
		frame(1.0 / 60)
	}
	if n := len(h.said()); len(g.quests.bubbles) != 1 || n != 0 {
		t.Fatalf("behind the menu %d bubbles are left, and %d lines were said", len(g.quests.bubbles), n)
	}
	g.menu.open = false
	frame(1.0 / 60)
	if got := h.said(); len(got) != 1 {
		t.Errorf("after the menu %v was said", got)
	}
}

// Pip's hint is in the tracker and not in a bubble: it is heard once, and
// stays until it was said.
func TestAHintInTheTrackerIsHeard(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	g.quests.bubbles = nil
	g.giveHint("Hop!", "small_fire-army-nudge")
	g.quests.tracked.hintFor = 1
	s := 0.0
	for g.quests.tracked.hint != "" && s < 30 {
		g.passTracker(1.0 / 60)
		frame(1.0 / 60)
		s += 1.0 / 60
	}
	if got := h.said(); !slices.Equal(got, []string{"small_fire-army-nudge"}) {
		t.Errorf("%v was said, want the hint once", got)
	}
	if s < 6 || s > 7 { // the test's lines last 6 seconds
		t.Errorf("it shows for %v s, and its line lasts 6", s)
	}
	g.giveHint("Hop!", "small_fire-army-nudge")
	frame(1.0 / 60)
	if got := h.said(); len(got) != 1 {
		t.Errorf("given again, %v was said", got)
	}
}

// A speaker is heard from where they stand, and as if beside the keeper when
// they are far off or not there.
func TestASpeakerIsHeardFromWhereTheyStand(t *testing.T) {
	g := keeperOnTheLand(t)
	h, frame := listening(t, g)
	g.folk = nil
	ears := g.snd.ears
	if at := g.snd.mouth(g, "smith"); at != ears {
		t.Errorf("one who is not there is heard from %v", at)
	}
	spot := castSpot{Who: "smith", Key: "smith", At: [3]float64{ears[0] + 8, ears[1] - 3, ears[2]}}
	g.folk = []castSpot{spot}
	if at := g.snd.mouth(g, "smith"); at[0] != spot.At[0] {
		t.Errorf("one near by is heard from %v", at)
	}
	g.folk[0].At[0] = ears[0] + 200
	if at := g.snd.mouth(g, "smith"); at != ears {
		t.Errorf("one far off is heard from %v", at)
	}
	frame(1.0 / 60)
	_ = h
}

// The words that the game itself has for Pip are the ones recorded.
func TestTheGamesOwnLinesAreTheOnesRecorded(t *testing.T) {
	b, err := os.ReadFile("../../tools/speech/lines/wake.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Lines []struct{ ID, Who, Text string }
	}
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{}
	for _, l := range file.Lines {
		texts[l.ID] = l.Text
	}
	is := func(id, text string) {
		t.Helper()
		if texts[id] != text {
			t.Errorf("%q is recorded as %q, and the game says %q", id, texts[id], text)
		}
		delete(texts, id)
	}
	for _, k := range wakeTalks {
		for _, l := range k.Lines {
			is(wakeRecording(k, l, 0, false), l.Text)
		}
	}
	which := wakeTalks[wakeWhich]
	for _, c := range []struct {
		age    float64
		friend bool
	}{{0, true}, {wakeNudge, false}, {wakeShow, true}} {
		is(wakeRecording(which, which.Lines[0], c.age, c.friend), wakeLine(c.age, c.friend))
	}
	is("wake-shh-1", shhWord)
	if len(texts) > 0 {
		t.Errorf("the game never says %v", texts)
	}
}

// Everyone who talks has a voice in voices.json, and every recording is of
// one of them.
func TestEveryoneWhoTalksIsHeardAsAVoice(t *testing.T) {
	c := quest.Built().Cast
	for _, s := range c.Members {
		if audio.Built().Voices["voices."+s.ID] == nil {
			t.Errorf("voices.json has no %s", s.ID)
		}
	}
	files, err := fs.Glob(data.Audio, "speech/*/*.mp3")
	if err != nil || len(files) == 0 {
		t.Fatal("the game holds no recordings", err)
	}
	for _, f := range files {
		if who := strings.Split(f, "/")[1]; audio.Built().Voices["voices."+who] == nil {
			t.Errorf("%s is of nobody", f)
		}
	}
}

// A joke is of no quest: its lines have ids of their own, and the answer is
// read ahead while the question shows.
func TestPipsJokesAreSpoken(t *testing.T) {
	g := newJokeGame(t)
	j, ok := jokebook.Built().Joke("riddle_stick")
	if !ok {
		t.Fatal("no such joke")
	}
	g.tellJoke(j, 0)
	b := &g.quests.bubbles[0]
	if got, want := b.recording(g.game), (spokenLine{"pip", "joke-riddle_stick-1"}); got != want {
		t.Errorf("the question is %v, want %v", got, want)
	}
	want := spokenLine{"pip", "joke-riddle_stick-2"}
	if next := nextLines(g.game); len(next) != 1 || next[0] != want {
		t.Errorf("read ahead: %v, want %v", next, want)
	}
	b.lines = b.lines[1:]
	if got := b.recording(g.game); got != want {
		t.Errorf("the answer is %v, want %v", got, want)
	}
}
