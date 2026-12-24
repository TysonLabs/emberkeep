package quest

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The rules that move a journal on (#462). They know nothing of a world:
// the server says what a keeper did (a Did), and a rule says what that does
// to their entry. Nothing here can fail a quest: a wrong thing changes
// nothing, or starts a row again.

// Keeper is what a quest's needs are held against, besides the journal.
type Keeper struct {
	Level int
	// Has says whether a weapon type is unlocked.
	Has func(progress.Type) bool
}

// lessons is the chapter "I know all this!" stands in for.
const lessons = "lessons"

// Met says whether the keeper has what a quest needs. One who told Pip "I
// know all this!" counts as having done the lessons.
func (b *Book) Met(q *Quest, j Journal, k Keeper) bool {
	did := func(id string) bool {
		if j.Done(id) {
			return true
		}
		o := b.Quest(id)
		return j.KnowsAll && o != nil && o.Chapter == lessons
	}
	if slices.ContainsFunc(q.Needs.Quests, func(id string) bool { return !did(id) }) {
		return false
	}
	if len(q.Needs.Any) > 0 && !slices.ContainsFunc(q.Needs.Any, did) {
		return false
	}
	if k.Level < q.Needs.Level {
		return false
	}
	if w, ok := progress.TypeByID(q.Needs.Weapon); ok && (k.Has == nil || !k.Has(w)) {
		return false
	}
	return true
}

// Open says whether the keeper may take a quest now: they have what it needs
// and never took it.
func (b *Book) Open(q *Quest, j Journal, k Keeper) bool {
	_, taken := j.Quest(q.ID)
	return !taken && b.Met(q, j, k)
}

// The things a keeper does that a step may want.
const (
	DidTalk  = iota + 1 // had talk Talk to its end, or skipped it; with Choice if they gave an answer
	DidReach            // came to the place of a go step
	DidTake             // took thing Spot of Prop: a find step
	DidBring            // brought thing Spot of Prop where it goes
	DidUse              // used thing Spot of Prop
	DidCalm             // calmed N foes of the step
	DidWave             // calmed a whole wave
	DidWalk             // walked as far as place N of a path
	DidCatch            // caught the one they chase
	DidHold             // holds or wears what the step asks for
	DidBuild            // what they built passes N checks
	DidScene            // the set piece is over
	DidDodge            // got out of a danger shape in time
)

// Did is something a keeper did.
type Did struct {
	What         int
	Who          string // who was given what goes round (DidGive)
	Talk, Choice string
	Prop         string
	Spot         int
	N            int
	// Passed are the checks that what they built passes, and At is where it is
	// (more_builds.go).
	Passed []string
	At     [3]int
	// Quiet says that nobody says a word to it: a place of a path that is not
	// there any more was passed.
	Quiet bool
}

// Outcome is what a Did did.
type Outcome int

const (
	Nothing  Outcome = iota // the step does not want it, or has it already
	Again                   // a wrong one: the row starts again, and no blame
	Counted                 // it counts, and there is more to do
	StepDone                // the step is done
)

func total(fs []Foe) int {
	n := 0
	for _, f := range fs {
		n += f.Count
	}
	return n
}

// Of gives how many things a step asks for: 1 for one that is done at once.
func (s *Step) Of() int {
	switch {
	case s.Go != nil:
		return s.Go.of()
	case s.Find != nil:
		return s.Find.Count
	case s.Carry != nil:
		return s.Carry.Count
	case s.Use != nil:
		return s.Use.Count
	case s.Order != nil:
		return len(s.Order.Spots)
	case s.Match != nil:
		return len(s.Match.Pairs)
	case s.Defeat != nil && s.Defeat.Dodges > 0:
		return s.Defeat.Dodges
	case s.Defeat != nil:
		return total(s.Defeat.Foes)
	case s.Protect != nil:
		return len(s.Protect.Waves)
	case s.Follow != nil:
		return len(s.Follow.Path)
	case s.Chase != nil:
		return s.Chase.Catches
	case s.Build != nil:
		return s.Build.of()
	case s.Scene != nil && len(s.Scene.Foes) > 0:
		return total(s.Scene.Foes)
	}
	return 1
}

// Do gives what something the keeper did does to their entry, which is on
// this step. helped says that they were shown the answer: then a wrong one
// of an order never starts the row again. With StepDone the entry is still
// on the step: Next moves it on.
func (s *Step) Do(e Entry, d Did, helped bool) (Entry, Outcome) {
	switch d.What {
	case DidTalk:
		switch {
		case s.Talk != nil && d.Talk == s.Talk.Talk:
			return e, StepDone
		case s.Choose != nil && d.Talk == s.Choose.Talk && d.Choice != "":
			return e, StepDone
		}
	case DidReach:
		if s.Go != nil {
			return s.reach(e, d.N)
		}
	case DidJump, DidStill:
		if s.Go != nil {
			return s.there(e, d.What)
		}
	case DidWrong:
		if s.Match != nil || s.Find != nil || s.Use != nil || s.Carry != nil {
			return e, Again
		}
	case DidTake:
		if s.Find != nil && d.Prop == s.Find.Prop {
			return s.mark(e, d)
		}
	case DidGive:
		return s.give(e, d.Who)
	case DidBring:
		if s.Carry != nil && d.Prop == s.Carry.Prop || s.Match != nil && d.Spot == 1 && s.pair(d.Prop) >= 0 {
			return s.mark(e, d)
		}
	case DidUse:
		switch {
		case s.Use != nil && d.Prop == s.Use.Prop:
			return s.mark(e, d)
		case s.Order != nil && d.Prop == s.Order.Prop:
			m := (Prop{ID: d.Prop}).Mark(d.Spot)
			if slices.Contains(e.Marks, m) {
				return e, Nothing
			}
			if n := len(e.Marks); n < len(s.Order.Spots) && s.Order.Spots[n] == d.Spot {
				return s.mark(e, d)
			}
			switch n := len(e.Marks); {
			case helped || s.Order.Keeps || n == 0:
			case s.Order.Back:
				e.Marks, e.Count = slices.Clone(e.Marks[:n-1]), n-1
			default:
				e.Marks, e.Count = nil, 0
			}
			return e, Again
		}
	case DidDodge:
		if s.Defeat != nil && s.Defeat.Dodges > 0 {
			return s.to(e, e.Count+1)
		}
	case DidCalm:
		if s.Defeat != nil && s.Defeat.Dodges > 0 && !helped {
			return e, Nothing
		}
		if s.Defeat != nil || s.Scene != nil && len(s.Scene.Foes) > 0 {
			return s.to(e, e.Count+max(0, d.N))
		}
	case DidWave:
		if s.Protect != nil {
			return s.to(e, e.Count+1)
		}
	case DidWalk:
		if s.Follow != nil {
			return s.to(e, d.N)
		}
	case DidCatch:
		if s.Chase != nil && d.Spot > 0 {
			return s.mark(e, d) // each of them is caught once
		}
		if s.Chase != nil {
			return s.to(e, e.Count+1)
		}
	case DidHold:
		if s.WearOrHold != nil {
			return e, StepDone
		}
	case DidBuild:
		return s.built(e, d)
	case DidScene:
		if s.Scene != nil {
			return e, StepDone
		}
	}
	return e, Nothing
}

// pair gives a prop's place in a match, or -1.
func (s *Step) pair(prop string) int {
	return slices.IndexFunc(s.Match.Pairs, func(p Pair) bool { return p.Prop == prop })
}

// mark counts one of a prop's things, once.
func (s *Step) mark(e Entry, d Did) (Entry, Outcome) {
	m := (Prop{ID: d.Prop}).Mark(d.Spot)
	if d.Spot < 1 || slices.Contains(e.Marks, m) || len(e.Marks) >= MaxMarks {
		return e, Nothing
	}
	e.Marks = append(slices.Clone(e.Marks), m)
	return s.to(e, len(e.Marks))
}

// to raises the count, which never falls here.
func (s *Step) to(e Entry, n int) (Entry, Outcome) {
	n = min(n, s.Of())
	if n <= e.Count {
		return e, Nothing
	}
	e.Count = n
	if n >= s.Of() {
		return e, StepDone
	}
	return e, Counted
}

// Start gives the entry of a quest just taken.
func (q *Quest) Start() Entry { return Entry{ID: q.ID, Step: q.Steps[0].ID} }

// Answered keeps an answer for later talks to remember, once.
func (e Entry) Answered(choice string) Entry {
	if !slices.Contains(e.Choices, choice) && len(e.Choices) < MaxAnswers {
		e.Choices = append(slices.Clone(e.Choices), choice)
	}
	return e
}

// Finish gives the journal of a keeper who did a quest: its Memories, the
// lasting things, and those who take their seat are awake.
func (j Journal) Finish(q *Quest) Journal {
	for _, m := range q.Memories {
		if len(j.Memories) < MaxMemories {
			j, _ = j.Remember(m.ID)
		}
	}
	for _, id := range q.Rewards.Opens {
		if len(j.Opens) < MaxOpens {
			j, _ = j.Open(id)
		}
	}
	for _, id := range q.Rewards.Seats {
		if len(j.Met) < MaxMet {
			j, _ = j.Meet(id)
		}
	}
	if j.Following == q.ID {
		j.Following = ""
	}
	return j
}

// Mend puts a saved journal right for the quests as they are now: a quest
// may have been changed since. A step that is gone starts the quest's first
// one, and marks and counts that a step cannot have are left out. A quest
// that is not in the book is left alone: it may come back. A step that is not
// for the keeper (Step.When) is passed.
func (b *Book) Mend(j Journal) Journal {
	for _, e := range j.Quests {
		q := b.Quest(e.ID)
		if q == nil || e.Done {
			continue
		}
		if n := q.Pass(q.mend(e), j); !n.same(e) {
			j = j.With(n)
		}
	}
	if e, ok := j.Quest(j.Following); j.Following != "" && (!ok || e.Done) {
		j.Following = ""
	}
	return j
}

func (q *Quest) mend(e Entry) Entry {
	i := q.Step(e.Step)
	if i < 0 {
		choices, at := e.Choices, e.At
		e = q.Start()
		e.Choices, e.At = choices, at
		return e
	}
	s := &q.Steps[i]
	if s.AnyOrder != "" {
		return q.mendGroup(e, i)
	}
	e.Did = nil
	switch {
	case s.marks(), s.Chase != nil && len(e.Marks) > 0:
		var marks []string
		for _, m := range e.Marks {
			if q.wants(s, m, len(marks)) {
				marks = append(marks, m)
			}
		}
		if len(marks) != len(e.Marks) {
			e.Marks = marks
		}
		e.Count = len(marks)
		if s.round() {
			e.Count = 0
		}
	case s.Build != nil && s.Build.Whole(): // which of its pictures are filled
		e.Marks = slices.DeleteFunc(slices.Clone(e.Marks), func(m string) bool {
			return !slices.ContainsFunc(s.Build.Checks, func(c BuildCheck) bool { return c.What == m })
		})
	default:
		e.Marks = nil
	}
	// A step with all of it done would wait for ever: the last thing is to
	// do again.
	if most := s.Of() - 1; e.Count > most {
		e.Count = most
		if len(e.Marks) > most {
			e.Marks = e.Marks[:most:most]
		}
	}
	return e
}

// wants says whether mark m, the n-th from 0, is one a step may have.
func (q *Quest) wants(s *Step, m string, n int) bool {
	is := func(prop string, spot int) bool {
		p, ok := q.Prop(prop)
		return ok && spot <= len(p.Spots) && p.Mark(spot) == m
	}
	any := func(prop string) bool {
		p, _ := q.Prop(prop)
		for i := range p.Spots {
			if is(prop, i+1) {
				return true
			}
		}
		return false
	}
	switch {
	case s.Find != nil:
		return any(s.Find.Prop)
	case s.Carry != nil:
		return any(s.Carry.Prop) || slices.Contains(s.Carry.Round, m)
	case s.Use != nil:
		return any(s.Use.Prop)
	case s.Chase != nil:
		return any(s.Chase.Prop)
	case s.Order != nil:
		return n < len(s.Order.Spots) && is(s.Order.Prop, s.Order.Spots[n])
	case s.Match != nil:
		return slices.ContainsFunc(s.Match.Pairs, func(p Pair) bool { return is(p.Prop, 1) })
	}
	return false
}

// Calls gives which step has the lantern that calls the Old Keeper
// (Use.Calls), or -1.
func (q *Quest) Calls() int {
	return slices.IndexFunc(q.Steps, func(s Step) bool { return s.Use != nil && s.Use.Calls })
}

// SceneOf gives the set piece a step takes place in, "" for the world: its
// own, the one it names, or, for a step with a place in a scene, that of the
// nearest scene step, before it if there is one.
func (q *Quest) SceneOf(i int) string {
	if i < 0 || i >= len(q.Steps) {
		return ""
	}
	s := &q.Steps[i]
	if s.Scene != nil {
		return s.Scene.stage()
	}
	if s.In != "" {
		return s.In
	}
	in := false
	q.stepPlaces(s, func(p Place) { in = in || p.In == InScene })
	if !in {
		return ""
	}
	id := func(o *Step) string {
		if o.Scene != nil {
			return o.Scene.stage()
		}
		return o.In
	}
	for k := i - 1; k >= 0; k-- {
		if at := id(&q.Steps[k]); at != "" {
			return at
		}
	}
	for k := i + 1; k < len(q.Steps); k++ {
		if at := id(&q.Steps[k]); at != "" {
			return at
		}
	}
	return ""
}

// stage gives the set piece of a scene, "" for one that plays in the world.
func (c *Scene) stage() string {
	if c.At != nil {
		return ""
	}
	return c.ID
}

// StepPlaces calls do with every place step i is about: where its things
// are, and where it goes.
func (q *Quest) StepPlaces(i int, do func(Place)) { q.stepPlaces(&q.Steps[i], do) }

// StepNear says whether a place of step i, or its marker, is near one of the
// cast.
func (q *Quest) StepNear(i int, who string) bool {
	is := false
	q.stepPlaces(&q.Steps[i], func(p Place) { is = is || p.Near == who })
	m := q.Steps[i].Marker
	return is || m != nil && m.Near == who
}

func (q *Quest) stepPlaces(s *Step, do func(Place)) {
	prop := func(id string) {
		p, _ := q.Prop(id)
		for _, sp := range p.Spots {
			do(sp.Place)
		}
	}
	all := func(ps []Place) {
		for _, p := range ps {
			do(p)
		}
	}
	switch {
	case s.Go != nil:
		do(s.Go.To)
		all(s.Go.Any)
		all(s.Go.Through)
	case s.Find != nil:
		prop(s.Find.Prop)
	case s.Carry != nil:
		prop(s.Carry.Prop)
		do(s.Carry.To)
	case s.Use != nil:
		prop(s.Use.Prop)
	case s.Order != nil:
		prop(s.Order.Prop)
	case s.Match != nil:
		for _, p := range s.Match.Pairs {
			prop(p.Prop)
			do(p.To)
		}
	case s.Defeat != nil:
		do(s.Defeat.At)
		all(s.Defeat.Also)
	case s.Protect != nil:
		do(s.Protect.At)
	case s.Follow != nil:
		all(s.Follow.Path)
	case s.Chase != nil:
		all(s.Chase.Path)
		if s.Chase.Prop != "" {
			prop(s.Chase.Prop)
		}
	case s.Scene != nil && s.Scene.At != nil:
		do(*s.Scene.At)
	}
}
