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

var onSay = []string{OnWrong, OnCount, OnThing, OnGiven}

// Say is a talk in the middle of a step (Step.SaysAt).
type Say struct {
	Talk string `json:"talk"`
	On   string `json:"on"`
	N    int    `json:"n,omitempty"`
	Prop string `json:"prop,omitempty"`
	Spot int    `json:"spot,omitempty"`
	Who  string `json:"who,omitempty"`
}

// SaysAt gives the talk to say as something the keeper did came to out, with
// n of the step done, or "".
func (s *Step) SaysAt(d Did, n int, out Outcome) string {
	if out == Nothing {
		return ""
	}
	for _, y := range s.Says {
		switch y.On {
		case OnThing:
			if d.What == DidUse && d.Prop == y.Prop && d.Spot == y.Spot {
				return y.Talk
			}
		case OnCount:
			if out != Again && n == y.N {
				return y.Talk
			}
		case OnWrong:
			if out == Again {
				return y.Talk
			}
		}
	}
	return ""
}

// Person is where one of the cast, or a prop that walks (a carrot, a family
// of sproutlings), is while a step lasts. The next step that does not name
// them has them at their own place again.
type Person struct {
	Who  string `json:"who,omitempty"`
	Prop string `json:"prop,omitempty"`
	// At is where they stand. Without it they walk behind the keeper
	// (Follows) or are nowhere (Gone).
	At      *Place `json:"at,omitempty"`
	Follows bool   `json:"follows,omitempty"`
	Gone    bool   `json:"gone,omitempty"`
}

// peopleLacks is what group A has still to build.
var peopleLacks = []lack{
	{"says on given", step(func(s *Step) bool {
		return slices.ContainsFunc(s.Says, func(y Say) bool { return y.On == OnGiven })
	})},
	{"says on wrong, but in an order", step(func(s *Step) bool {
		return s.Order == nil && slices.ContainsFunc(s.Says, func(y Say) bool { return y.On == OnWrong })
	})},
	{"people", step(func(s *Step) bool { return len(s.People) > 0 })},
	{"look", step(func(s *Step) bool { return len(s.Look) > 0 })},
	{"carry.round", step(func(s *Step) bool { return s.Carry != nil && len(s.Carry.Round) > 0 })},
	{"follow.also", step(func(s *Step) bool { return s.Follow != nil && len(s.Follow.Also) > 0 })},
	{"a line's wait", line(func(l Line) bool { return l.Wait > 0 })},
	{"a line's cue", line(func(l Line) bool { return l.Cue != "" })},
	{"a line's picture", line(func(l Line) bool { return l.Picture != "" })},
	{"an answer's if", func(q *Quest) bool {
		return slices.ContainsFunc(q.Talks, func(t Talk) bool {
			return slices.ContainsFunc(t.Choices, func(c Choice) bool { return c.If != "" })
		})
	}},
}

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
	}
	f.count(at+".look", len(s.Look), 0, 4)
	if c := s.Carry; c != nil && len(c.Round) > 0 && c.Count != 1 {
		f.bad(at+".carry.round", "it is for one thing that goes round")
	}
}
