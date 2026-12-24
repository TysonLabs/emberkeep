package quest

import "slices"

// What a quest file says about the trail of the wool and the way over the
// roofs since 2.5 (#473): group B of docs/quests/needs-2.5.md owns this file.

// OnSlip is when a keeper fell on a go step with Back, and is back.
const OnSlip = "slip"

// trailLacks is what group B has still to build.
var trailLacks = []lack{
	{"a thing that leads the way (follow.prop)", step(func(s *Step) bool { return s.Follow != nil && s.Follow.Prop != "" })},
	{"lamps that are lit as a keeper passes (go.lights)", step(func(s *Step) bool { return s.Go != nil && s.Go.Lights != "" })},
	{"a slip that costs nothing (go.back, says on slip)", step(func(s *Step) bool { return s.Go != nil && s.Go.Back })},
	{"the scene dragons_way", inStage("dragons_way")},
	{"the blanket cape and the high lantern (opens)", opens("blanket_cape", "high_lantern")},
}

// inStage makes a lack of a set piece that has no file yet.
func inStage(id string) func(*Quest) bool {
	return func(q *Quest) bool {
		for i := range q.Steps {
			if q.SceneOf(i) == id {
				return true
			}
		}
		return false
	}
}

// opens makes a lack of lasting things the game does not show yet.
func opens(ids ...string) func(*Quest) bool {
	return func(q *Quest) bool {
		return slices.ContainsFunc(q.Rewards.Opens, func(id string) bool { return slices.Contains(ids, id) })
	}
}

func (q *Quest) checkTrail(f *faults, at string, s *Step) {
	if g := s.Go; g != nil {
		if g.Lights != "" {
			q.some(f, at+".go.lights", g.Lights, len(g.Through)+1)
		}
	}
	for _, y := range s.Says {
		if y.On == OnSlip && (s.Go == nil || !s.Go.Back) {
			f.bad(at+".says", "slip is for a go step with back")
		}
	}
}
