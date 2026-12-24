package quest

import "slices"

// What a quest file says about steps, things and places since 2.4 (#462,
// #467): group B of docs/quests/needs-2.4.md owns this file.

// propDoes is what a thing may do (Spot.Does), and thingsNew those of it that
// nothing does yet.
var (
	propDoes  = append([]string{"hops_away"}, thingsNew...)
	thingsNew = []string{
		"flies_far",    // the ship book: it goes furthest
		"flies_slow",   // the pie book
		"lands_unseen", // the moon book: it comes down when nobody looks
		"waits",        // the crown book: it waits to be asked
		"creeps_after", // the carrot: it runs from one who looks, and follows one who does not
		"sneezes",      // the pepper: a danger circle, then it sits dizzy for 3 seconds
	}
)

// Things of the Keep itself a prop may be (Prop.Keep): the quest draws no
// second one, and one that is found, open or pulled already is done.
var keepThings = []string{"key", "lock", "lever", "bars"}

// How a thing is carried (Carry.How), "" for in the hand.
var carryHows = []string{"arms", "worn"}

// thingsLacks is what group B has still to build.
var thingsLacks = []lack{
	{"a spot's new does", func(q *Quest) bool {
		return anySpot(q, func(s Spot) bool { return slices.Contains(thingsNew, s.Does) })
	}},
	{"a spot's behind", func(q *Quest) bool { return anySpot(q, func(s Spot) bool { return s.Behind != nil }) }},
	{"a prop's keep", func(q *Quest) bool {
		return slices.ContainsFunc(q.Props, func(p Prop) bool { return p.Keep != "" })
	}},
	{"picture", step(func(s *Step) bool { return s.Picture != "" })},
	{"go.any", step(func(s *Step) bool { return s.Go != nil && len(s.Go.Any) > 0 })},
	{"go.through", step(func(s *Step) bool { return s.Go != nil && len(s.Go.Through) > 0 })},
	{"go.jumps", step(func(s *Step) bool { return s.Go != nil && s.Go.Jumps > 0 })},
	{"go.still", step(func(s *Step) bool { return s.Go != nil && s.Go.Still > 0 })},
	{"carry.how", step(func(s *Step) bool { return s.Carry != nil && s.Carry.How != "" })},
	{"carry.turns", step(func(s *Step) bool { return s.Carry != nil && (s.Carry.Turns > 0 || s.Carry.Flip) })},
	{"use.one_by_one", step(func(s *Step) bool { return s.Use != nil && s.Use.OneByOne })},
	{"use.beat", step(func(s *Step) bool { return s.Use != nil && s.Use.Beat > 0 })},
	{"use.hold", step(func(s *Step) bool { return s.Use != nil && s.Use.Hold > 0 })},
	{"use.aim", step(func(s *Step) bool { return s.Use != nil && s.Use.Aim != "" })},
}

func anySpot(q *Quest, is func(Spot) bool) bool {
	return slices.ContainsFunc(q.Props, func(p Prop) bool { return slices.ContainsFunc(p.Spots, is) })
}

func (q *Quest) checkThings(f *faults, at string, s Step) {
	real := func(at string, v, most float64) {
		if !(v >= 0 && v <= most) {
			f.bad(at, "%v is not from 0 to %v", v, most)
		}
	}
	if s.Picture != "" {
		f.id(at+".picture", s.Picture)
	}
	if g := s.Go; g != nil {
		f.count(at+".go.any", len(g.Any), 0, 8)
		f.count(at+".go.through", len(g.Through), 0, 8)
		f.count(at+".go.jumps", g.Jumps, 0, 9)
		real(at+".go.still", g.Still, 30)
		if g.Jumps > 0 && g.Still > 0 {
			f.bad(at+".go", "jumps and still, and a keeper can do one of them")
		}
	}
	if c := s.Carry; c != nil {
		f.count(at+".carry.turns", c.Turns, 0, 3)
		if c.How != "" && !slices.Contains(carryHows, c.How) {
			f.bad(at+".carry.how", "%q is not one of %v", c.How, carryHows)
		}
	}
	if u := s.Use; u != nil {
		real(at+".use.beat", u.Beat, 10)
		real(at+".use.hold", u.Hold, 10)
		if u.Aim != "" {
			q.some(f, at+".use.aim", u.Aim, max(1, u.Mirrors))
		} else if u.Mirrors != 0 {
			f.bad(at+".use.mirrors", "it is for a use with aim")
		}
	}
}
