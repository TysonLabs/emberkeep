package quest

import (
	"fmt"
	"slices"
)

// What a quest file says about talk and people since 2.4 (#462, #463): group
// A of docs/quests/needs-2.4.md owns this file.

// When a Say is said.
const (
	OnWrong = "wrong" // a wrong one was tried
	OnCount = "count" // N of the step are done
	OnThing = "thing" // thing Spot of Prop was used, right or wrong
	OnGiven = "given" // what is carried reached Who
)

var onSay = []string{OnWrong, OnCount, OnThing, OnGiven, OnSlip, OnGone}

// Say is a talk in the middle of a step (Step.SaysAt).
type Say struct {
	Talk string `json:"talk"`
	On   string `json:"on"`
	N    int    `json:"n,omitempty"`
	Prop string `json:"prop,omitempty"`
	Spot int    `json:"spot,omitempty"`
	Who  string `json:"who,omitempty"`
	// When says who hears it (when.go).
	When *When `json:"when,omitempty"`
}

// SaysAt gives the talk to say as something the keeper did came to out. The
// step had was of it done, and has n now: more than one may be done at once.
func (s *Step) SaysAt(d Did, was, n int, out Outcome) string {
	if out == Nothing {
		return ""
	}
	if s.Build != nil && s.Build.Whole() {
		return s.buildSays(was, n, out)
	}
	for _, y := range s.Says {
		said := false
		switch y.On {
		case OnThing:
			said = d.What == DidUse && d.Prop == y.Prop && d.Spot == y.Spot
		case OnCount:
			said = out != Again && was < y.N && y.N <= n
		case OnWrong:
			said = out == Again
		case OnGiven:
			said = d.What == DidGive && d.Who == y.Who
		}
		if said {
			return y.Talk
		}
	}
	return ""
}

// Aside says whether the talk of a Say must be a small bubble that waits for
// nobody: in the middle of a fight, a run or a beat no big one may open.
func (s *Step) Aside() bool {
	switch {
	case s.Defeat != nil, s.Protect != nil, s.Follow != nil, s.Chase != nil, s.Scene != nil, s.Go != nil:
		return true
	case s.Use != nil:
		return s.Use.Beat > 0 || s.Use.Hit != nil || s.Use.Hold > 0
	case s.Order != nil:
		return len(s.Order.Foes) > 0
	}
	return false
}

// DidGive is that a keeper gave Did.Who, one of a carry step's Round, what
// goes round. The number is away from those of play.go, which grow.
const DidGive = 30

func (s *Step) round() bool { return s.Carry != nil && len(s.Carry.Round) > 0 }

// Stops gives those a carry step's thing goes to for this keeper, in order:
// each of the Round who is there (Book.There), and always the last of them.
// Its To comes after them.
func (s *Step) Stops(there func(who string) bool) []string {
	if !s.round() {
		return nil
	}
	var out []string
	for i, who := range s.Carry.Round {
		if i == len(s.Carry.Round)-1 || there(who) {
			out = append(out, who)
		}
	}
	return out
}

// There says who of the cast is there for the round of a quest's step i: who
// is awake, or in the Great Hall at supper (Stage.Seats) who sits in it. A
// giant who is awake and has no seat yet is no voice from an empty chair.
func (b *Book) There(q *Quest, i int, j Journal) func(who string) bool {
	if st := b.Stage(q.SceneOf(i)); st != nil && st.Seats {
		return func(who string) bool { return b.Seated(j, who) }
	}
	return func(who string) bool { return slices.Contains(j.Met, who) }
}

// Seated says whether a keeper has done a quest that seats one of the cast.
func (b *Book) Seated(j Journal, who string) bool {
	return slices.ContainsFunc(b.Quests, func(q *Quest) bool {
		return slices.Contains(q.Rewards.Seats, who) && j.Done(q.ID)
	})
}

// NextStop gives who of the Stops is next, "" once all have had it.
func (s *Step) NextStop(e Entry, there func(string) bool) string {
	for _, who := range s.Stops(there) {
		if !slices.Contains(e.Marks, who) {
			return who
		}
	}
	return ""
}

// RoundOf gives how many of the stops had it, and how many there are with To.
// ok is false for a step with no round.
func (s *Step) RoundOf(e Entry, there func(string) bool) (n, of int, ok bool) {
	stops := s.Stops(there)
	for _, who := range stops {
		if slices.Contains(e.Marks, who) {
			n++
		}
	}
	return n, len(stops) + 1, len(stops) > 0
}

// give marks one of the round as having had it. It is not in the count: the
// step is done as the thing is at To.
func (s *Step) give(e Entry, who string) (Entry, Outcome) {
	if !s.round() || !slices.Contains(s.Carry.Round, who) || slices.Contains(e.Marks, who) || len(e.Marks) >= MaxMarks-1 {
		return e, Nothing
	}
	e.Marks = append(slices.Clone(e.Marks), who)
	return e, Counted
}

// Offered gives the answers a keeper may give: one with an If is only for who
// did that quest.
func (t Talk) Offered(j Journal) []Choice {
	return slices.DeleteFunc(slices.Clone(t.Choices), func(c Choice) bool { return c.If != "" && !j.Done(c.If) })
}

// checkOffered checks that everyone is offered a real choice.
func (t Talk) checkOffered(f *faults, at string) {
	if n := len(t.Offered(Journal{})); len(t.Choices) > 0 && n < 2 && len(t.Choices) > 1 {
		f.bad(at+".choices", "%d without an if, and everyone needs 2", n)
	}
}

// pip offers a quest while its giver cannot.
const pip = "pip"

// OfferedBy gives who offers a quest: its giver, once the keeper has met
// them, and Pip until then. A giant who still sleeps asks for nothing.
func (q *Quest) OfferedBy(j Journal) string {
	if slices.Contains(j.Met, q.Giver) {
		return q.Giver
	}
	return pip
}

// Person is where one of the cast, or a prop that walks (a carrot, a family
// of sproutlings), is while a step lasts. The next step that does not name
// them has them at their own place again.
type Person struct {
	Who  string `json:"who,omitempty"`
	Prop string `json:"prop,omitempty"`
	// At is where they stand. Without it they walk behind the keeper
	// (Follows) or are nowhere (Gone).
	At *Place `json:"at,omitempty"`
	// Yaw is the way they face there, in degrees: 0 is east, 90 south.
	Yaw     float64 `json:"yaw,omitempty"`
	Follows bool    `json:"follows,omitempty"`
	Gone    bool    `json:"gone,omitempty"`
	// Wakes says that this step wakes them, and not a brazier: until it
	// starts they sleep.
	Wakes bool `json:"wakes,omitempty"`
	// Finds says that they come to the keeper of a go step once its answer is
	// shown, and that the step is done as they are there: nobody can hide too
	// well.
	Finds bool `json:"finds,omitempty"`
	// Size is how many times as large as they are they stand there, 0 for
	// once: a giant who remembers being small (more_builds.go).
	Size float64 `json:"size,omitempty"`
}

// peopleLacks is what group A has still to build: nothing.
var peopleLacks []lack

func (q *Quest) checkPeople(f *faults, at string, s Step) {
	for i, y := range s.Says {
		at := fmt.Sprintf("%s.says[%d]", at, i+1)
		q.talk(f, at+".talk", y.Talk)
		if !slices.Contains(onSay, y.On) {
			f.bad(at+".on", "%q is not one of %v", y.On, onSay)
		}
		if y.On == OnCount {
			f.count(at+".n", y.N, 1, maxCount)
		} else if y.N != 0 {
			f.bad(at+".n", "it is for on count")
		}
		if y.On == OnThing {
			q.some(f, at, y.Prop, 1)
			p, _ := q.Prop(y.Prop)
			f.count(at+".spot", y.Spot, 1, max(1, len(p.Spots)))
		} else if y.Prop != "" || y.Spot != 0 {
			f.bad(at, "prop and spot are for on thing")
		}
		if (y.On == OnGiven) != (y.Who != "") {
			f.bad(at+".who", "it is for on given, which needs it")
		}
		if y.On == OnGiven && (s.Carry == nil || !slices.Contains(s.Carry.Round, y.Who)) {
			f.bad(at+".who", "%q is not in carry.round", y.Who)
		}
	}
	seen := map[string]bool{}
	for i, p := range s.People {
		at := fmt.Sprintf("%s.people[%d]", at, i+1)
		if (p.Who == "") == (p.Prop == "") {
			f.bad(at, "it needs who or prop, one of them")
		}
		if p.Prop != "" {
			q.some(f, at, p.Prop, 1)
		}
		if seen[p.Who+"/"+p.Prop] {
			f.bad(at, "they are there twice")
		}
		seen[p.Who+"/"+p.Prop] = true
		n := 0
		for _, is := range []bool{p.At != nil, p.Follows, p.Gone} {
			if is {
				n++
			}
		}
		if n != 1 {
			f.bad(at, "it needs at, follows or gone, one of them")
		}
		if (p.Wakes || p.Finds) && p.Who == "" {
			f.bad(at, "wakes and finds are for one of the cast")
		}
		if p.Wakes && s.wakes() != p.Who {
			f.bad(at+".wakes", "a step wakes one of them")
		}
		if p.Finds && (s.Go == nil || p.At == nil) {
			f.bad(at+".finds", "it is for who stands somewhere in a go step")
		}
	}
	f.count(at+".look", len(s.Look), 0, 4)
	for _, t := range [...]struct {
		name string
		s    float64
	}{{".look_after", s.LookAfter}, {".look_for", s.LookFor}} {
		if !(t.s >= 0 && t.s <= 20) || t.s > 0 && len(s.Look) == 0 {
			f.bad(at+t.name, "%v: from 0 to 20 seconds, with a look", t.s)
		}
	}
	if c := s.Carry; c != nil && len(c.Round) > 0 {
		if c.Count != 1 {
			f.bad(at+".carry.round", "it is for one thing that goes round")
		}
		for i, who := range c.Round {
			at := fmt.Sprintf("%s.carry.round[%d]", at, i+1)
			f.id(at, who)
			if slices.Contains(c.Round[:i], who) {
				f.bad(at, "%q is there twice", who)
			}
		}
	}
	if s.Follow != nil {
		f.count(at+".follow.also", len(s.Follow.Also), 0, 3)
		for i, who := range s.Follow.Also {
			f.id(fmt.Sprintf("%s.follow.also[%d]", at, i+1), who)
		}
	}
}
