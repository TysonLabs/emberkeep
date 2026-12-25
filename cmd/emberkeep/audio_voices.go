package main

import (
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The spoken lines (docs/speech.md, docs/audio.md "Spoken lines"): as a
// bubble shows, its line is heard from whoever says it. Only the bubble on
// the screen speaks: the next one, Skip, a menu or the end of the talk stops
// it at once. The game waits for none of it, and a line with no recording is
// only silent.

const (
	// voiceFade is how fast a line that is stopped goes, in seconds: soft
	// enough not to click, and gone before the next one is heard.
	voiceFade = 0.06
	// voiceLate is how long after its bubble came a line may still begin. One
	// that is read later than that is not spoken at all.
	voiceLate = 1.0
	// voiceNear is how far off a speaker is heard from where they stand, in
	// blocks. Farther, or when nobody sees them, they are heard as if beside
	// the keeper: the words must be clear.
	voiceNear = 20.0
	// voiceRest is how long a small bubble stays after its line was said.
	voiceRest = 0.5
)

// spokenLine names a recording: who says it, and its id.
type spokenLine struct{ who, id string }

// voiceHeard is the bubble that is on the screen, and its line.
type voiceHeard struct {
	line   spokenLine
	age    float64 // of its bubble, in the last frame
	since  float64 // how long it has waited for its recording
	up     float64 // how long it has been on the screen, in seconds
	frames int     // and in frames
	done   bool    // it was begun, or it is too late for it
	h      audio.Handle
	// ends is the age of the bubble at which the line is said.
	ends float64
}

// voiceSounds lets the line of the bubble that shows be heard.
func (d *director) voiceSounds(g *game, dt float64) {
	v := &d.voice
	line, age := bubbleLine(g)
	if line != v.line || age < v.age {
		d.hush()
		d.letTalk() // audio_answers.go
		v.line = line
		if line.id != "" {
			for _, l := range nextLines(g) {
				d.out.Fetch(l.who, l.id)
			}
		}
	}
	v.age = age
	v.up += dt
	v.frames++
	if line.id == "" {
		return
	}
	at := d.mouth(g, line.who)
	if v.h != 0 {
		d.out.Move(v.h, at)
	}
	if v.done {
		return
	}
	h, seconds := d.out.Speak(line.who, line.id, at)
	v.since += dt
	if h != 0 {
		v.h, v.ends = h, age+seconds
	}
	v.done = h != 0 || v.since > voiceLate
}

// hush stops the line that is being said.
func (d *director) hush() {
	if d.voice.h != 0 {
		d.out.End(d.voice.h, voiceFade)
	}
	d.voice = voiceHeard{}
}

// stillSays says whether a small bubble must wait for its line to be said.
// It asks the bubble's own time and not the mixer, so a sound that hangs
// holds nothing.
func (d *director) stillSays(g *game, b *questBubble) bool {
	return d != nil && d.voice.h != 0 && d.says(b.recording(g), b.age)
}

// stillHints says the same of Pip's hint in the tracker.
func (d *director) stillHints(g *game) bool {
	t := &g.quests.tracked
	return d != nil && d.voice.h != 0 && d.says(spokenLine{"pip", t.hintVoice}, t.hintAge)
}

func (d *director) says(l spokenLine, age float64) bool {
	return d.voice.line == l && age < d.voice.ends+voiceRest
}

// mouth gives where a speaker is heard from.
func (d *director) mouth(g *game, who string) [3]float64 {
	if at, ok := g.bubbleAt(who); ok && dist3(at, d.ears) <= voiceNear {
		return at
	}
	return d.ears
}

// bubbleLine gives the line that shows, and how long its bubble has shown.
// The zero line is none.
func bubbleLine(g *game) (spokenLine, float64) {
	if g.talkOpen() {
		t := g.quests.talk
		if t.waiting() {
			return spokenLine{}, 0
		}
		return g.recording(t, t.line(), t.age), t.age
	}
	if g.inMenu() || bubbleNow(g) == "" {
		return spokenLine{}, 0
	}
	if !bubbleShows(g) { // it is Pip's hint, in the tracker
		return spokenLine{"pip", g.quests.tracked.hintVoice}, g.quests.tracked.hintAge
	}
	b := &g.quests.bubbles[0]
	return b.recording(g), b.age
}

// recording gives the recording of a line of a talk.
func (g *game) recording(t *questTalk, l quest.Line, age float64) spokenLine {
	if l.Who == quest.You {
		return spokenLine{}
	}
	if t.wake {
		return spokenLine{l.Who, wakeRecording(t.talk, l, age, g.oldFriend())}
	}
	q := g.questBook().Quest(t.of.Quest)
	if q == nil {
		return spokenLine{}
	}
	return spokenLine{l.Who, q.LineID(t.talk.ID, l)}
}

// wakeRecording gives the id of a line of Pip's own talk as they wake
// (quest_first.go, tools/speech/lines/wake.json). Over the pictures the words
// change with the time.
func wakeRecording(t quest.Talk, l quest.Line, age float64, friend bool) string {
	if t.ID == wakeWhich {
		switch {
		case friend && age < wakeNudge:
			return "wake-friend-1"
		case age >= wakeShow:
			return "wake-show-1"
		case age >= wakeNudge:
			return "wake-nudge-1"
		}
	}
	for i, o := range t.Lines {
		if o.Text == l.Text {
			return quest.SpokenID("wake", t.ID, i+1)
		}
	}
	return ""
}

// recording gives the recording of the line a small bubble shows.
func (b *questBubble) recording(g *game) spokenLine {
	if len(b.lines) == 0 {
		return spokenLine{}
	}
	return b.recordingOf(g, b.line())
}

func (b *questBubble) recordingOf(g *game, l quest.Line) spokenLine {
	if b.voice != "" {
		return spokenLine{b.who, b.voice}
	}
	if l.Speech != "" {
		return spokenLine{b.who, l.Speech} // one of Pip's jokes, which is of no quest
	}
	q := g.questBook().Quest(b.over.Quest)
	if q == nil || l.Who == quest.You {
		return spokenLine{}
	}
	return spokenLine{l.Who, q.LineID(b.over.Talk, l)}
}

// nextLines gives the recordings that may be heard after this bubble: they
// are read now, so that none of them is late.
func nextLines(g *game) (out []spokenLine) {
	add := func(l spokenLine) {
		if l.id != "" {
			out = append(out, l)
		}
	}
	t := g.quests.talk
	if !g.talkOpen() {
		if b := g.quests.bubbles; len(b) > 0 {
			if n := len(b[0].said) - len(b[0].lines) + 1; len(b[0].lines) > 1 && n < len(b[0].said) {
				add(b[0].recordingOf(g, b[0].said[n]))
			}
			if len(b) > 1 {
				add(b[1].recording(g))
			}
		}
		return out
	}
	if t.more() {
		add(g.recording(t, t.talk.Lines[t.at+1], 0))
	}
	for _, l := range g.readable() {
		add(l)
	}
	if n := t.after(); n >= 0 {
		add(g.recording(t, t.talk.Lines[n], 0))
		return out
	}
	q := g.questBook().Quest(t.of.Quest)
	for _, c := range g.answers() {
		if t.wake {
			if w, ok := wakeTalks[c.ID]; ok {
				add(spokenLine{w.Lines[0].Who, quest.SpokenID("wake", w.ID, 1)})
			}
		} else if q != nil {
			if then, ok := q.Talk(c.Then); ok {
				then = then.For(g.quests.journal)
				add(spokenLine{then.Lines[0].Who, q.LineID(then.ID, then.Lines[0])})
			}
		}
	}
	return out
}
