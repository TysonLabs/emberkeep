package quest

import "slices"

// What a quest file says about the song, the dragon and the feast since 2.5
// (#473): group C of docs/quests/needs-2.5.md owns this file.

// feastLacks is what group C has still to build.
var feastLacks = []lack{
	{"walking on tiptoe (go.quiet)", step(func(s *Step) bool { return s.Go != nil && s.Go.Quiet })},
	{"a thing that is there for some keepers only (spots.when)", func(q *Quest) bool {
		return slices.ContainsFunc(q.Props, func(p Prop) bool {
			return slices.ContainsFunc(p.Spots, func(s Spot) bool { return s.When != nil })
		})
	}},
	{"the scene warm_way, with the dragon in it", inStage("warm_way")},
	{"the song and its hum from the well", step(func(s *Step) bool { return s.Order != nil && s.Order.Prop == "song_picture" })},
	{"the true page, the keeper's own seat and supper at any time (opens)", opens("true_page", "own_seat", "supper_any_time")},
}

func (q *Quest) checkFeast(f *faults, at string, s *Step) {
	if g := s.Go; g != nil && g.Quiet && (g.Jumps > 0 || s.Lend != "") {
		f.bad(at+".go.quiet", "nobody jumps or holds a weapon on tiptoe")
	}
}
