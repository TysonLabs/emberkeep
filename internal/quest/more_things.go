package quest

import (
	"math"
	"slices"
)

// What a quest file says about steps, things and places since 2.4 (#462,
// #467): group B of docs/quests/needs-2.4.md owns this file.

// What a thing does by itself, or as somebody tries it (Spot.Does). Each has
// breath for a while only, and after the Show hint each waits to be taken: so
// that everybody gets it in the end.
const (
	DoesHops    = "hops_away"    // it hops off as a keeper comes near
	DoesFar     = "flies_far"    // it flies to the next place of the chase's path
	DoesSlow    = "flies_slow"   // it flies round its place, low and slowly
	DoesUnseen  = "lands_unseen" // it is up in the air, and comes down when nobody looks
	DoesWaits   = "waits"        // it waits to be asked
	DoesCreeps  = "creeps_after" // it backs off from one who looks at it, and follows one who does not
	DoesSneezes = "sneezes"      // a danger circle, then it flies back and sits dizzy
	DoesAnyBeat = "any_beat"     // with use.beat: a press off the beat counts too
	DoesNothing = "does_nothing" // a wrong guess: it does nothing, very well
)

var propDoes = []string{DoesHops, DoesFar, DoesSlow, DoesUnseen, DoesWaits, DoesCreeps, DoesSneezes, DoesAnyBeat, DoesNothing}

// DizzyFor is how long one that sneezed sits dizzy, in seconds.
const DizzyFor = 3.0

// The things a keeper does that a step may want, besides those of play.go.
const (
	DidJump  = 101 + iota // jumped at the place of a go step
	DidStill              // stood there for one more second without moving
	DidWrong              // tried a wrong thing, or the right one at the wrong moment: it costs nothing
)

// of gives how many things a go step counts: the places on the way, then the
// jumps or the seconds at its place, or being there.
func (g *Go) of() int { return len(g.Through) + max(1, g.Jumps, int(math.Ceil(g.Still))) }

// Way gives how many of the places on the way are behind the keeper, and
// whether all are.
func (g *Go) Way(e Entry) (n int, all bool) {
	return min(e.Count, len(g.Through)), e.Count >= len(g.Through)
}

// reach is that a keeper came to a place of a go step: n is that of one on the
// way, from 1, or 0 for where the step goes.
func (s *Step) reach(e Entry, n int) (Entry, Outcome) {
	at, all := s.Go.Way(e)
	switch {
	case !all && n == at+1:
		return s.to(e, n)
	case !all || n != 0 || s.Go.Jumps > 0 || s.Go.Still > 0:
		return e, Nothing
	}
	return e, StepDone
}

// there is one more jump, or one more second of standing still, at the place
// of a go step.
func (s *Step) there(e Entry, did int) (Entry, Outcome) {
	if _, all := s.Go.Way(e); !all || did == DidJump && s.Go.Jumps == 0 || did == DidStill && s.Go.Still == 0 {
		return e, Nothing
	}
	return s.to(e, e.Count+1)
}

// Fits says whether a thing turned so many quarters, and turned over or not,
// goes in where a carry step brings it.
func (c *Carry) Fits(turn int, flip bool) bool {
	return !c.Fitted() || ((turn-c.Turns)%4+4)%4 == 0 && flip == c.Flip
}

// Fitted says whether the thing must be turned to fit.
func (c *Carry) Fitted() bool { return c.Turns > 0 || c.Flip }

// Turned gives how a thing sits after one more press of the key: a quarter
// further, and where it can be turned over, over after each time round. So one
// key finds every way it can sit.
func (c *Carry) Turned(turn int, flip bool) (int, bool) {
	turn++
	if turn > 3 {
		return 0, c.Flip && !flip
	}
	return turn, flip
}

// Things of the Keep itself a prop may be (Prop.Keep): the quest draws no
// second one, and one that is found, open or pulled already is done.
var keepThings = []string{"key", "lock", "lever", "bars"}

// How a thing is carried (Carry.How), "" for in the hand.
var carryHows = []string{"arms", "worn"}

// thingsLacks is what group B has still to build: nothing.
var thingsLacks []lack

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

// Shares gives how many things a step brings to the very place of a prop
// before it: three that go into one pot do not stand in one another.
func (s *Step) Shares(prop string) (n int) {
	if s.Match == nil {
		return 0
	}
	i := s.pair(prop)
	for k := 0; k < i; k++ {
		if s.Match.Pairs[k].To.same(s.Match.Pairs[i].To) {
			n++
		}
	}
	return n
}

func (p Place) same(o Place) bool {
	at := p.At == o.At || p.At != nil && o.At != nil && *p.At == *o.At
	return at && p.In == o.In && p.ID == o.ID && p.Near == o.Near
}

// Early is how long before a ring closes a press counts already, in seconds:
// the ring looks different then.
func (u *Use) Early() float64 { return max(0.35, min(0.6, u.Beat*0.35)) }

// Mistaken says whether a prop is one that another thing of a match goes to,
// and not the one named: a keeper may try, and hears that it is not there.
func (q *Quest) Mistaken(s *Step, carried, prop string) bool {
	pr, ok := q.Prop(prop)
	if !ok || s.Match == nil || s.pair(carried) < 0 || s.pair(prop) >= 0 {
		return false
	}
	own := s.Match.Pairs[s.pair(carried)].To
	for _, sp := range pr.Spots {
		for _, m := range s.Match.Pairs {
			if sp.Place.same(m.To) && !m.To.same(own) {
				return true
			}
		}
	}
	return false
}
