package quest

import (
	"reflect"
	"slices"
	"strings"
	"sync"
)

// A world made since 2.8.0 has the Home Hex in the place of the Keep (#549),
// and the places of a quest are at other spots. A text that is not true there
// has other words beside its own in the quest's file, as "home". An old world
// keeps every word and every recording.

// HomeWords are the words of a step in a Home world. Each that is "" is as in
// the other worlds.
type HomeWords struct {
	Objective string `json:"objective,omitempty"`
	Nudge     string `json:"nudge,omitempty"`
	Show      string `json:"show,omitempty"`
	// Marker is where the step's gold mark is there, when it is elsewhere: a
	// mark before a wall of the Keep leads to nothing where no wall is.
	Marker *Place `json:"marker,omitempty"`
}

// IsHome says whether this is the quest as a Home world tells it.
func (q *Quest) IsHome() bool { return q.home }

// homes are the books Home made, by the book each is of.
var homes sync.Map

// Home gives the book as a Home world tells it: the same quests, with their
// words and marks for such a world, and with the ids of the recordings of those
// (HomeID). It is made once, and neither book is to be changed after it.
func (b *Book) Home() *Book {
	if h, ok := homes.Load(b); ok {
		return h.(*Book)
	}
	h := &Book{Cast: b.Cast, Stages: b.Stages}
	for _, q := range b.Quests {
		h.Quests = append(h.Quests, q.InHome())
	}
	was, _ := homes.LoadOrStore(b, h)
	return was.(*Book)
}

// InHome gives a copy of a quest with its words and marks for a Home world.
func (q *Quest) InHome() *Quest {
	h := *q
	h.home = true
	h.Props, h.Talks, h.Steps = slices.Clone(q.Props), slices.Clone(q.Talks), slices.Clone(q.Steps)
	for i := range h.Props {
		p := &h.Props[i]
		p.Name = orElse(p.Home, p.Name)
	}
	for i := range h.Talks {
		t := &h.Talks[i]
		t.Lines = slices.Clone(t.Lines)
		for j := range t.Lines {
			if l := &t.Lines[j]; l.Home != "" {
				l.Speech = HomeID(q.LineID(t.ID, *l))
				l.Text = l.Home
			}
		}
	}
	for i := range h.Steps {
		if s := &h.Steps[i]; s.Home != nil {
			s.Objective = orElse(s.Home.Objective, s.Objective)
			s.Hints.Nudge = orElse(s.Home.Nudge, s.Hints.Nudge)
			s.Hints.Show = orElse(s.Home.Show, s.Hints.Show)
			if s.Home.Marker != nil {
				s.Marker = s.Home.Marker
			}
		}
	}
	return &h
}

func orElse(home, text string) string {
	if home != "" {
		return home
	}
	return text
}

// home checks a text's words for a Home world, if it has them.
func (f *faults) home(at, home, was string, most int) {
	if home == "" {
		return
	}
	f.add(text(at, home, most))
	if home == was {
		f.bad(at, "the same words as in the other worlds: leave it out")
	}
}

func (f *faults) objective(at, s string) {
	if n := len(strings.Fields(s)); n > MaxObjective {
		f.bad(at, "%d words, and the most is %d", n, MaxObjective)
	}
}

func (s *Step) checkHome(f *faults, at string) {
	h := s.Home
	if h == nil {
		return
	}
	if *h == (HomeWords{}) {
		f.bad(at, "it has no words and no marker")
	}
	f.objective(at+".objective", h.Objective)
	f.home(at+".objective", h.Objective, s.Objective, maxObjectiveText)
	f.home(at+".nudge", h.Nudge, s.Hints.Nudge, MaxText)
	f.home(at+".show", h.Show, s.Hints.Show, MaxText)
	if h.Marker != nil && reflect.DeepEqual(h.Marker, s.Marker) {
		f.bad(at+".marker", "the same mark as in the other worlds: leave it out")
	}
}
