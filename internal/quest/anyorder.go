package quest

import "slices"

// Steps in any order (Step.AnyOrder, #470). Steps in a row that share a name
// are a group: a keeper may do any of them, and goes on when all are done.
//
// Their entry stays on the first that is not done, so that a quest never goes
// back. One further on that is done is in Entry.Did, and what is done of one
// that is not is in Entry.Marks, which name each thing by its prop: so a
// closed game loses nothing of any of them.

// anyKinds are the kinds a step of a group may have: those that are done at
// once, or a thing at a time.
var anyKinds = []string{KindTalk, KindChoose, KindGo, KindFind, KindCarry, KindUse, KindWearOrHold}

// marks says whether a step is done a thing at a time (Entry.Marks).
func (s *Step) marks() bool {
	return s.Find != nil || s.Carry != nil || s.Use != nil || s.Order != nil || s.Match != nil
}

// Opened gives the steps a keeper may do now, by their number: the one their
// entry is on, and the rest of its group.
func (q *Quest) Opened(e Entry) []int {
	i := q.Step(e.Step)
	if i < 0 || e.Done {
		return nil
	}
	out := []int{i}
	name := q.Steps[i].AnyOrder
	for j := i + 1; name != "" && j < len(q.Steps) && q.Steps[j].AnyOrder == name; j++ {
		if !slices.Contains(e.Did, q.Steps[j].ID) && !q.under(e, i, j) {
			out = append(out, j)
		}
	}
	return out
}

// under says whether a thing of step j lies where a thing of an earlier step
// of its group is that is still to do: the mouse is found first, and then
// carried.
func (q *Quest) under(e Entry, i, j int) bool {
	for _, pl := range q.thingsOf(&q.Steps[j]) {
		for k := i; k < j; k++ {
			if slices.Contains(e.Did, q.Steps[k].ID) {
				continue
			}
			if slices.ContainsFunc(q.thingsOf(&q.Steps[k]), pl.same) {
				return true
			}
		}
	}
	return false
}

// thingsOf gives where the things of a step lie.
func (q *Quest) thingsOf(s *Step) (out []Place) {
	id := ""
	switch {
	case s.Find != nil:
		id = s.Find.Prop
	case s.Carry != nil:
		id = s.Carry.Prop
	case s.Use != nil:
		id = s.Use.Prop
	}
	p, _ := q.Prop(id)
	for _, sp := range p.Spots {
		out = append(out, sp.Place)
	}
	return out
}

func (p Place) same(o Place) bool {
	at := func(v *[3]float64) [3]float64 {
		if v == nil {
			return [3]float64{}
		}
		return *v
	}
	return p.In == o.In && p.ID == o.ID && p.Near == o.Near && (p.At == nil) == (o.At == nil) && at(p.At) == at(o.At)
}

// Past says whether step i is done, for a keeper with entry e.
func (q *Quest) Past(e Entry, i int) bool {
	return e.Done || i < q.Step(e.Step) || i >= 0 && i < len(q.Steps) && slices.Contains(e.Did, q.Steps[i].ID)
}

// Part gives an entry as step i of its group sees it: with its own things and
// count. A step of no group sees all of it.
func (q *Quest) Part(e Entry, i int) Entry {
	s := &q.Steps[i]
	if s.AnyOrder == "" {
		return e
	}
	if e.Step != s.ID {
		e.Count = 0
	}
	all := e.Marks
	e.Marks = nil
	if s.marks() {
		for _, m := range all {
			if q.wants(s, m, len(e.Marks)) {
				e.Marks = append(e.Marks, m)
			}
		}
		e.Count = len(e.Marks)
	}
	return e
}

// Do gives what something the keeper did does to step i, one of those Opened.
// With StepDone the entry still has the step to do: After moves it on.
func (q *Quest) Do(e Entry, i int, d Did, helped bool) (Entry, Outcome) {
	s := &q.Steps[i]
	if s.AnyOrder == "" {
		return s.Do(e, d, helped)
	}
	mine := q.Part(e, i)
	n, out := s.Do(mine, d, helped)
	if out == Nothing {
		return e, out
	}
	e.Marks = append(q.rest(e, i), n.Marks...)
	if e.Step == s.ID {
		e.Count = n.Count
	}
	return e, out
}

// rest gives the marks of an entry that are not step i's.
func (q *Quest) rest(e Entry, i int) (out []string) {
	mine := q.Part(e, i).Marks
	for _, m := range e.Marks {
		if !slices.Contains(mine, m) {
			out = append(out, m)
		}
	}
	return out
}

// After moves an entry on from step i, which is done: one of a group that is
// not the first still to do is kept as done.
func (q *Quest) After(e Entry, i int) Entry {
	s := &q.Steps[i]
	if e.Step == s.ID {
		return q.Next(e)
	}
	if !slices.Contains(e.Did, s.ID) {
		e.Did = append(slices.Clone(e.Did), s.ID)
	}
	e.Marks = q.rest(e, i)
	return e
}

// Next moves an entry on from its step: to the next that is not done, or to
// Done.
func (q *Quest) Next(e Entry) Entry {
	i := q.Step(e.Step)
	var left []string
	name := ""
	if i >= 0 {
		if name = q.Steps[i].AnyOrder; name != "" {
			left = q.rest(e, i)
		}
	}
	e.Count, e.Marks = 0, nil
	for i++; i < len(q.Steps) && slices.Contains(e.Did, q.Steps[i].ID); {
		i++
	}
	if i >= len(q.Steps) {
		e.Step, e.Done, e.Did = "", true, nil
		return e
	}
	e.Step = q.Steps[i].ID
	if name == "" || q.Steps[i].AnyOrder != name {
		e.Did = nil
		return e
	}
	e.Marks = left
	e.Did = q.didAfter(e, i)
	e.Count = q.Part(e, i).Count
	return e
}

// didAfter gives the steps of an entry's Did that are further on in the group
// than step i.
func (q *Quest) didAfter(e Entry, i int) (did []string) {
	for _, id := range e.Did {
		if j := q.Step(id); j > i && q.Steps[j].AnyOrder == q.Steps[i].AnyOrder {
			did = append(did, id)
		}
	}
	return did
}

// mendGroup is mend for an entry on step i of a group.
func (q *Quest) mendGroup(e Entry, i int) Entry {
	if did := q.didAfter(e, i); len(did) != len(e.Did) {
		e.Did = did
	}
	var keep []string
	for _, j := range q.Opened(e) {
		mine := q.Part(e, j).Marks
		// All of it done would wait for ever: the last thing is to do again.
		keep = append(keep, mine[:min(len(mine), q.Steps[j].Of()-1)]...)
	}
	var marks []string
	for _, m := range e.Marks {
		if slices.Contains(keep, m) {
			marks = append(marks, m)
		}
	}
	e.Marks = marks
	e.Count = min(q.Part(e, i).Count, q.Steps[i].Of()-1)
	return e
}
