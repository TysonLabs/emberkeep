package quest

import (
	"fmt"
	"slices"
)

// When says for whom a part of a quest is there: a step, a line of a talk, a
// talk in the middle of a step, or one of a prop's things (#472, #473). All
// that it names must be so. It asks the keeper's own journal only, so the
// server and the game answer it alike.
type When struct {
	// Done is a quest the keeper must have done, and NotDone one they must not.
	Done    string `json:"done,omitempty"`
	NotDone string `json:"not_done,omitempty"`
	// Awake is one of the cast who must be awake for them.
	Awake string `json:"awake,omitempty"`
	// Answer is an answer, by its id, they must have given in quest Of.
	Answer string `json:"answer,omitempty"`
	Of     string `json:"of,omitempty"`
}

// Holds says whether it is so for a keeper. None is so for everybody.
func (w *When) Holds(j Journal) bool {
	if w == nil {
		return true
	}
	e, _ := j.Quest(w.Of)
	return (w.Done == "" || j.Done(w.Done)) && (w.NotDone == "" || !j.Done(w.NotDone)) &&
		(w.Awake == "" || slices.Contains(j.Met, w.Awake)) && (w.Answer == "" || slices.Contains(e.Choices, w.Answer))
}

// For gives a talk as a keeper hears it: without the lines that are not for
// them. One line is for everybody, so none is ever empty.
func (t Talk) For(j Journal) Talk {
	if slices.ContainsFunc(t.Lines, func(l Line) bool { return !l.When.Holds(j) }) {
		t.Lines = slices.DeleteFunc(slices.Clone(t.Lines), func(l Line) bool { return !l.When.Holds(j) })
	}
	return t
}

// For gives a step as a keeper has it: without the talks in its middle that
// are not for them.
func (s *Step) For(j Journal) *Step {
	if !slices.ContainsFunc(s.Says, func(y Say) bool { return !y.When.Holds(j) }) {
		return s
	}
	o := *s
	o.Says = slices.DeleteFunc(slices.Clone(s.Says), func(y Say) bool { return !y.When.Holds(j) })
	return &o
}

// Pass moves an entry on over the steps that are not for a keeper: whoever
// lit a giant's brazier in another quest does not light it again. The last
// step is for everybody, so this never ends a quest.
func (q *Quest) Pass(e Entry, j Journal) Entry {
	for !e.Done {
		i := q.Step(e.Step)
		if i < 0 || q.Steps[i].When.Holds(j) {
			break
		}
		e = q.Next(e)
	}
	return e
}

func (w *When) check(f *faults, at string) {
	if w == nil {
		return
	}
	at += ".when"
	if *w == (When{}) {
		f.bad(at, "it says nothing")
	}
	for _, x := range []struct{ name, id string }{{"done", w.Done}, {"not_done", w.NotDone}, {"awake", w.Awake}, {"answer", w.Answer}, {"of", w.Of}} {
		if x.id != "" {
			f.id(at+"."+x.name, x.id)
		}
	}
	if (w.Answer == "") != (w.Of == "") {
		f.bad(at, "answer and of go together: an answer, and the quest it was given in")
	}
}

// whens calls do with every When of the file.
func (q *Quest) whens(do func(at string, w *When)) {
	add := func(at string, w *When) {
		if w != nil {
			do(at, w)
		}
	}
	for i, p := range q.Props {
		for k, s := range p.Spots {
			add(fmt.Sprintf("props[%d].spots[%d]", i+1, k+1), s.When)
		}
	}
	for i, t := range q.Talks {
		for k, l := range t.Lines {
			add(fmt.Sprintf("talks[%d].lines[%d]", i+1, k+1), l.When)
		}
	}
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		add(at, s.When)
		for k, y := range s.Says {
			add(fmt.Sprintf("%s.says[%d]", at, k+1), y.When)
		}
	}
}

func (q *Quest) checkWhens(f *faults) {
	q.whens(func(at string, w *When) { w.check(f, at) })
	for i, t := range q.Talks {
		if len(t.Lines) > 0 && !slices.ContainsFunc(t.Lines, func(l Line) bool { return l.When == nil }) {
			f.bad(fmt.Sprintf("talks[%d].lines", i+1), "every line has a when, and somebody would hear nothing: put it on what says the talk")
		}
	}
	for i, s := range q.Steps {
		if s.When == nil {
			continue
		}
		at := fmt.Sprintf("steps[%d].when", i+1)
		if i == len(q.Steps)-1 {
			f.bad(at, "the last step is for everybody: a quest ends with it")
		}
		if s.AnyOrder != "" {
			f.bad(at, "a step of a group is for everybody")
		}
	}
}

// checkWhens checks the quests and the answers a quest's Whens name against
// the others.
func (b *Book) checkWhens(q *Quest, bad func(f string, a ...any)) {
	q.whens(func(at string, w *When) {
		for _, id := range []string{w.Done, w.NotDone, w.Of} {
			if id != "" && b.Quest(id) == nil {
				bad("%s.when: there is no quest %q", at, id)
			}
		}
		if o := b.Quest(w.Of); o != nil && !slices.ContainsFunc(o.Talks, func(t Talk) bool {
			return slices.ContainsFunc(t.Choices, func(c Choice) bool { return c.ID == w.Answer })
		}) {
			bad("%s.when: %s has no answer %q", at, w.Of, w.Answer)
		}
	})
}
