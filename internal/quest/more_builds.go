package quest

import "slices"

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

// newChecks are the checks the server does not make yet.
var newChecks = []string{CheckWayIn, CheckBed, CheckFlowers, CheckSeat, CheckBack}

// Parts of what a keeper built for a quest (Place.ID with InBuild). Where the
// whole of it is, is in their journal (Entry.At); the server finds the part
// near there.
var buildParts = []string{"room", "door", "bed", "light", "window", "seat"}

// buildsLacks is what group A has still to build.
var buildsLacks = []lack{
	{"a build's way_in, bed, flowers, giant_seat and giant_back", step(func(s *Step) bool {
		return s.Build != nil && slices.ContainsFunc(s.Build.Checks, func(c BuildCheck) bool { return slices.Contains(newChecks, c.What) })
	})},
	{"a build that counts (build.counts)", step(func(s *Step) bool { return s.Build != nil && s.Build.Counts })},
	{"a place in what was built (in build)", func(q *Quest) bool {
		is := false
		q.places(func(_ string, p *Place) { is = is || p.In == InBuild })
		return is
	}},
	{"a scene that plays in the world (scene.at)", step(func(s *Step) bool { return s.Scene != nil && s.Scene.At != nil })},
	{"one of the cast at another size (people.size)", step(func(s *Step) bool {
		return slices.ContainsFunc(s.People, func(p Person) bool { return p.Size != 0 })
	})},
	{"the toys, flowers, stand and visits it gives for good (opens)", opens("toy_marble", "toy_paper_boat", "rag_mouse", "childs_drawing", "child_visits",
		"giant_daisy", "giant_tulip", "giant_sunflower", "first_prize_ribbon", "trophy_stand", "captain_visits")},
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
	built := slices.ContainsFunc(q.Steps[:i], func(o Step) bool { return o.Build != nil })
	q.stepPlaces(s, func(p Place) {
		if p.In == InBuild && !built {
			f.bad(at, "a place in a build, and no step before it is one")
		}
	})
}
