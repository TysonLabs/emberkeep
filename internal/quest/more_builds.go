package quest

import (
	"fmt"
	"slices"
)

// What a quest file says about what a keeper builds since 2.5 (#472): group A
// of docs/quests/needs-2.5.md owns this file.

// More that a build may be asked for (BuildWhat).
const (
	CheckWayIn   = "way_in"     // a room of Count blocks of floor with a way in of any shape: a gap does
	CheckBed     = "bed"        // a bed, or a flat place of 2 by 4 at knee height
	CheckFlowers = "flowers"    // flowers within 3 blocks of a window; a box of them is three
	CheckSeat    = "giant_seat" // a flat top of Count by Count blocks, 7 to 13 over the ground
	CheckBack    = "giant_back" // what stands Count blocks higher than such a seat, along one side
)

// newChecks are those that are looked for on the whole land (internal/homecheck),
// and not only round the keeper.
var newChecks = []string{CheckWayIn, CheckBed, CheckFlowers, CheckSeat, CheckBack}

// Parts of what a keeper built for a quest (Place.ID with InBuild). Where the
// whole of it is, is in their journal (Entry.At); the server finds the part
// near there.
var buildParts = []string{"room", "door", "bed", "light", "window", "seat"}

// buildsLacks is what group A has still to build: nothing.
var buildsLacks []lack

// OnGone is said once when a keeper comes to where they built, and what they
// built is not there any more. Nothing is lost by it.
const OnGone = "gone"

// Gone gives the talk a step says then, "" for none.
func (s *Step) Gone() string {
	for _, y := range s.Says {
		if y.On == OnGone {
			return y.Talk
		}
	}
	return ""
}

// Whole says whether a check is for something anywhere on the land, and not
// only round the keeper.
func (c BuildCheck) Whole() bool { return slices.Contains(newChecks, c.What) }

// Whole says whether any check of a build is one of those. Then a light may be
// anywhere too.
func (b *Build) Whole() bool { return slices.ContainsFunc(b.Checks, BuildCheck.Whole) }

// of gives how many pictures a build has: one for each check, or for each
// thing that is counted.
func (b *Build) of() int {
	if b.Counts && len(b.Checks) == 1 {
		return b.Checks[0].Count
	}
	return len(b.Checks)
}

// Main says whether a part is what a build is all about: where it was, when it
// is not there any more, is where the keeper finished it (Entry.At).
func (b *Build) Main(part string) bool {
	for _, c := range b.Checks {
		switch c.What {
		case CheckWayIn, "room":
			if part == "room" || part == "door" {
				return true
			}
		case CheckFlowers:
			if part == "window" {
				return true
			}
		case CheckSeat:
			if part == "seat" {
				return true
			}
		}
	}
	return false
}

// BuildBefore gives the build that a step's places in a build are of: the last
// before it, or nil.
func (q *Quest) BuildBefore(i int) *Build {
	for i = min(i, len(q.Steps)) - 1; i >= 0; i-- {
		if b := q.Steps[i].Build; b != nil {
			return b
		}
	}
	return nil
}

// built gives what the keeper built to the entry: how many of the checks pass,
// and with Did.Passed which ones, so that each has its own picture. It goes
// down too: a wall may be taken away again.
func (s *Step) built(e Entry, d Did) (Entry, Outcome) {
	if s.Build == nil || d.N == e.Count && (d.Passed == nil || slices.Equal(d.Passed, e.Marks)) {
		return e, Nothing
	}
	e.Count, e.Marks = max(0, min(d.N, s.Of())), slices.Clone(d.Passed)
	if e.Count < s.Of() {
		return e, Counted
	}
	if d.At != ([3]int{}) {
		e.At = d.At
	}
	return e, StepDone
}

// buildSays gives the words as more of a build is there. A whole house may
// come at once: only the last of them are said then, and those of the end when
// it is all there.
func (s *Step) buildSays(was, n int, out Outcome) (talk string) {
	for _, y := range s.Says {
		if out == Counted && y.On == OnCount && was < y.N && y.N <= n {
			talk = y.Talk
		}
	}
	return talk
}

// Passes says which checks of a build a keeper's entry has.
func (b *Build) Passes(e Entry) []bool {
	out := make([]bool, len(b.Checks))
	for i, c := range b.Checks {
		out[i] = slices.Contains(e.Marks, c.What)
	}
	return out
}

func (q *Quest) checkBuilds(f *faults, at string, i int) {
	s := &q.Steps[i]
	if b := s.Build; b != nil && b.Counts && len(b.Checks) != 1 {
		f.bad(at+".build.counts", "it counts the things of one check")
	}
	if c := s.Scene; c != nil {
		if c.At != nil && len(c.Foes) > 0 {
			f.bad(at+".scene.at", "a scene with foes is in a set piece")
		}
		if !(c.Seconds >= 0 && c.Seconds <= 120) {
			f.bad(at+".scene.seconds", "%v is not from 0 to 120", c.Seconds)
		}
	}
	for _, p := range s.People {
		if !(p.Size >= 0 && p.Size <= 4) {
			f.bad(at+".people.size", "%v is not from 0 to 4", p.Size)
		}
	}
	for k, y := range s.Says {
		if y.On == OnGone && q.BuildBefore(i) == nil {
			f.bad(fmt.Sprintf("%s.says[%d].on", at, k+1), "nothing was built before this step")
		}
	}
	built := q.BuildBefore(i) != nil
	q.stepPlaces(s, func(p Place) {
		if p.In == InBuild && !built {
			f.bad(at, "a place in a build, and no step before it is one")
		}
	})
	if b := s.Build; b != nil && s.Of() > MaxMarks {
		f.bad(at+".build", "more than %d", MaxMarks)
	}
}

// Those who drop in at what a keeper built for them, once the quest is done
// (Rewards.Opens): the server puts them there now and then.
const (
	ChildVisits   = "child_visits"
	CaptainVisits = "captain_visits"
)
