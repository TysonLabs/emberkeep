package main

import (
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/rack"
)

// The answers of a talk, read aloud to a player who cannot read them yet
// (docs/audio.md "Answers read aloud"): the one that is pointed at, or that
// the keyboard's ring is on. It is off until it is turned on, on the Reading
// page of Settings.

// readAfter is how long an answer is pointed at before it is read, in
// seconds: a pointer on its way to another answer reads none.
const readAfter = 0.2

// restsWithin is how soon after a line began an answer is pointed at because
// the pointer lay there already, in seconds. Nobody goes to one that fast.
const restsWithin = 0.1

// What questTalk.mark says besides the number of an answer, from 1.
const (
	markNone = 0
	markMore = -1 // "Tell me more"
)

// marks notes that the button that does this is pointed at. The keyboard's
// ring goes before a pointer that was left lying on another one.
func (t *questTalk) marks(do questKey, over, ring bool) {
	at := do.answer
	if do.more {
		at = markMore
	}
	if ring || over && t.mark == markNone {
		t.mark = at
	}
}

// answerHeard is the answer that is pointed at, as it is read.
type answerHeard struct {
	line spokenLine
	age  float64 // how long it has been pointed at
	// rests says that the pointer lay there as the bubble came, where the
	// button before it was: whoever talks is heard to the end first.
	rests bool
	since float64 // how long it has waited for its recording
	done  bool    // it was begun, or it is too late for it
	h     audio.Handle
}

// answerSounds reads the answer that is pointed at.
func (d *director) answerSounds(g *game, dt float64) {
	r := &d.read
	line := g.pointedAt()
	if line != r.line {
		d.stopReading()
		*r = answerHeard{line: line}
		if line.id != "" {
			// The sound runs before the drawing, so what the first frame
			// drew is known in the second, however long that took. A mouse
			// that a talk has just let go may be a frame later still.
			r.rests = d.voice.frames <= 2 || d.voice.up < restsWithin
			d.out.Fetch(line.who, line.id)
		}
	}
	if line.id == "" || r.done {
		return
	}
	if r.age += dt; r.age < readAfter || r.rests && d.talking() {
		return
	}
	h, _ := d.out.Speak(line.who, line.id, d.ears)
	if r.since += dt; h != 0 {
		r.h = h
		d.cutIn()
	}
	r.done = h != 0 || r.since > voiceLate
}

// stopReading stops the answer that is being read. It is not read again until
// it is pointed at again.
func (d *director) stopReading() {
	if d.read.h != 0 {
		d.out.End(d.read.h, voiceFade)
		d.read.h = 0
	}
}

// letTalk gives way to a line that begins. An answer that was not read yet
// waits for the end of it.
func (d *director) letTalk() {
	d.stopReading()
	d.read.age, d.read.rests = 0, true
}

// talking says whether the line of the bubble is being said, or is about to
// be.
func (d *director) talking() bool {
	v := &d.voice
	return v.line.id != "" && (!v.done || v.h != 0 && v.age < v.ends)
}

// cutIn stops whoever talks for the answer that is read. Their line does not
// begin again while its bubble shows.
func (d *director) cutIn() {
	if d.voice.h != 0 {
		d.out.End(d.voice.h, voiceFade)
	}
	d.voice.h, d.voice.done = 0, true
}

// pointedAt gives the recording of the answer that is pointed at. The zero
// line is none.
func (g *game) pointedAt() spokenLine {
	if !g.talkOpen() || g.quests.talk.waiting() {
		return spokenLine{}
	}
	return g.answerRead(g.quests.talk.mark)
}

// readable gives the recordings of all that may be pointed at in this bubble.
func (g *game) readable() (out []spokenLine) {
	t := g.quests.talk
	n := len(g.answers())
	if t.wake && t.talk.ID == wakeWhich {
		n = len(g.firstLessons()) + 1
	} else if t.wake && t.talk.ID == wakePick {
		n = len(rack.Built())
	}
	for i := range n {
		out = append(out, g.answerRead(i+1))
	}
	if t.more() {
		out = append(out, g.answerRead(markMore))
	}
	return out
}

// answerRead gives the recording of an answer of the bubble that shows, by
// its number, in the voice of the reader. The game's own answers are
// in tools/speech/lines/answers.json.
func (g *game) answerRead(mark int) spokenLine {
	who, t := g.settings.Sound.Reader, g.quests.talk
	if g.settings.Sound.reader() == 0 || mark == markNone {
		return spokenLine{}
	}
	if mark == markMore {
		return spokenLine{who, quest.ReadID(who, "more")}
	}
	if t.wake && t.talk.ID == wakeWhich {
		all := g.firstLessons()
		if mark > len(all) {
			return spokenLine{who, quest.ReadID(who, "wake", "knows")}
		}
		return spokenLine{who, quest.ReadID(who, "lesson", all[mark-1].Rewards.Weapon)}
	}
	if t.wake && t.talk.ID == wakePick {
		if all := rack.Built(); mark <= len(all) {
			return spokenLine{who, quest.ReadID(who, "lesson", all[mark-1].Type.ID())} // a weapon's name, as on the pictures
		}
		return spokenLine{}
	}
	answers := g.answers()
	if mark > len(answers) {
		return spokenLine{}
	}
	c := answers[mark-1]
	if t.wake {
		return spokenLine{who, quest.ReadID(who, "wake", t.talk.ID, c.ID)}
	}
	q := g.questBook().Quest(t.of.Quest)
	if q == nil {
		return spokenLine{}
	}
	return spokenLine{who, q.AnswerID(who, t.talk.ID, c.ID)}
}
