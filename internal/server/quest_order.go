package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Steps that may be done in any order (quest.Step.AnyOrder): a keeper has a
// view of each that is open, all with their one entry. What their quest's
// first open step is about comes first.

// opened says whether step i of a quest may be done now by one with entry e.
func opened(q *quest.Quest, e quest.Entry, i int) bool { return slices.Contains(q.Opened(e), i) }

// open gives the views of every step that may be done now: this one, and the
// others of its group.
func (v questView) open() []questView {
	out := []questView{v}
	if v.s.AnyOrder == "" {
		return out
	}
	for _, i := range v.q.Opened(v.e) {
		if i != v.i {
			o := v
			o.i, o.s = i, &v.q.Steps[i]
			out = append(out, o)
		}
	}
	return out
}

// about gives the view of the open step that does something with a prop, or
// the view itself.
func (v questView) about(prop string) questView {
	for _, o := range v.open() {
		if u, _ := uses(o.s, prop); u != propIdle {
			return o
		}
	}
	return v
}

// over says whether step k is behind the keeper.
func (v questView) over(k int) bool {
	if v.s.AnyOrder == "" {
		return k < v.i
	}
	return v.q.Past(v.e, k)
}

// sayOpened says what is said before each step that is open now and was not
// before.
func (s *Server) sayOpened(p *player, q *quest.Quest, e quest.Entry, was []int) {
	for _, i := range q.Opened(e) {
		if !slices.Contains(was, i) {
			s.say(p, q, q.Steps[i].Before, "")
		}
	}
}

// marker gives where the gold marks of every step a keeper may do now are, in
// the world they are in.
func (s *Server) marker(p *player) proto.QuestMarker {
	v, ok := s.current(p)
	if !ok {
		return proto.QuestMarker{}
	}
	out := s.markerOf(p, v)
	for _, o := range v.open()[1:] {
		m := s.markerOf(p, o)
		n := min(len(m.Marks), proto.MaxMarkers-len(out.Marks))
		out.Marks = append(out.Marks, m.Marks[:n]...)
		out.Within = max(out.Within, m.Within)
	}
	return out
}
