package quest

import (
	"fmt"
	"slices"
	"strings"
)

// The ids of the spoken lines (docs/speech.md). The game works them out from
// the quest files, and tools/speech/speech.py works out the same: a recording
// is data/speech/<who>/<id>.mp3. No id of a quest file has a "-", so an id
// can only mean one line. TestEverySpokenLineHasAnIDOfItsOwn holds the two
// together.

// LineID gives the id of the recording of a line of one of the quest's
// talks, or "" when the talk has no such line. A talk as a keeper hears it
// may leave lines out (Talk.For), so the line is looked for in the file's.
func (q *Quest) LineID(talk string, l Line) string {
	if l.Speech != "" {
		return l.Speech
	}
	t, ok := q.Talk(talk)
	if !ok {
		return ""
	}
	i := slices.IndexFunc(t.Lines, func(o Line) bool { return o.Who == l.Who && o.Text == l.Text })
	if i < 0 {
		return ""
	}
	return SpokenID(q.ID, talk, i+1)
}

// HintID gives the id of the recording of a hint of one of the quest's
// steps: the nudge, or the one that shows the answer.
func (q *Quest) HintID(step string, show bool) string {
	id, home := q.ID+"-"+step+"-nudge", ""
	if show {
		id = q.ID + "-" + step + "-show"
	}
	if i := q.Step(step); q.home && i >= 0 && q.Steps[i].Home != nil {
		if home = q.Steps[i].Home.Nudge; show {
			home = q.Steps[i].Home.Show
		}
	}
	if home != "" {
		return HomeID(id)
	}
	return id
}

// Readers are the voices that may read a talk's answers aloud to the player
// (docs/speech.md, "Answers read aloud"). They are nobody in the world, so
// they are not in the cast.
var Readers = []string{"hero"}

// AnswerID gives the id of the recording of an answer of one of the quest's
// talks, as a reader says it.
func (q *Quest) AnswerID(reader, talk, choice string) string {
	return ReadID(reader, q.ID, talk, choice)
}

// ReadID is the id of a recording of a reader: every reader has the same
// words, so it starts with who says them.
func ReadID(reader string, parts ...string) string {
	return reader + "-" + strings.Join(parts, "-")
}

// HomeID is the id of the recording of a line's words for a Home world
// (home.go), by the id of the line.
func HomeID(id string) string { return id + "-home" }

// SpokenID is the id of the nth line, from 1, of a talk of a quest.
func SpokenID(quest, talk string, n int) string { return fmt.Sprintf("%s-%s-%d", quest, talk, n) }
