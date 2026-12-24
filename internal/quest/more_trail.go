package quest

import (
	"fmt"
	"math"
	"slices"
)

// What a quest file says about the trail of the wool and the way over the
// roofs since 2.5 (#473): group B of docs/quests/needs-2.5.md owns this file.

// OnSlip is when a keeper fell on a go step with Back, and is back.
const OnSlip = "slip"

// trailLacks is what group B has still to build: nothing.
var trailLacks []lack

// The lasting things of group B (Rewards.Opens): a look to wear, that friends
// see too (proto.Outfit), and the way between HighLanterns.
const (
	BlanketCape = "blanket_cape"
	HighLantern = "high_lantern"
)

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

// Slipped gives the talk that is said to a keeper who slipped, or "".
func (s *Step) Slipped() string {
	for _, y := range s.Says {
		if y.On == OnSlip {
			return y.Talk
		}
	}
	return ""
}

// HighLanterns are the two ends of the way the high lantern opens, as places
// in the Keep: at the foot of the great stair beside the notice
// board, and on the wall-walk over the
// middle gate. Yaw is the way a keeper looks who comes out there.
var HighLanterns = [2]StageSpot{
	{At: [3]float64{10.5, 0, 133}, Yaw: -90},
	{At: [3]float64{3.5, 72, 75.5}, Yaw: 180},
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

// StageBounce is a box of a set piece that throws up who jumps in it, Up
// blocks high, and who lands in it a little: washing on a line. StageSlide is
// one that carries off who stands in it, Way blocks a second along x and z: a
// steep roof. A keeper's own game does both, as it moves its keeper. A way
// never needs either: whoever only walks gets there too.
type StageBounce struct {
	From [3]int  `json:"from"`
	To   [3]int  `json:"to"`
	Up   float64 `json:"up"`
}

type StageSlide struct {
	From [3]int     `json:"from"`
	To   [3]int     `json:"to"`
	Way  [2]float64 `json:"way"`
}

const (
	maxBounce = 8.0  // as physics.Input.Hop goes
	maxSlide  = 20.0 // blocks a second
)

func inStageBox(p [3]float64, from, to [3]int) bool {
	for k, v := range p {
		if v < float64(from[k]) || v >= float64(to[k]+1) {
			return false
		}
	}
	return true
}

// BounceAt gives how high somebody with their feet at a point is thrown, 0
// for not at all. The point is among the blocks.
func (s *Stage) BounceAt(p [3]float64) float64 {
	for _, b := range s.Bounces {
		if inStageBox(p, b.From, b.To) {
			return b.Up
		}
	}
	return 0
}

// SlideAt gives the way somebody with their feet at a point is carried, in
// blocks a second along x and z.
func (s *Stage) SlideAt(p [3]float64) (way [2]float64, ok bool) {
	for _, l := range s.Slides {
		if inStageBox(p, l.From, l.To) {
			return l.Way, true
		}
	}
	return way, false
}

func (s *Stage) raiseTrail(u int) {
	for i := range s.Bounces {
		s.Bounces[i].From[1] += u
		s.Bounces[i].To[1] += u
	}
	for i := range s.Slides {
		s.Slides[i].From[1] += u
		s.Slides[i].To[1] += u
	}
}

func (s *Stage) checkTrail(f *faults) {
	box := func(at string, from, to [3]int) {
		for k := range 3 {
			f.count(fmt.Sprintf("%s.from[%d]", at, k+1), from[k], 0, s.Size[k]-1)
			f.count(fmt.Sprintf("%s.to[%d]", at, k+1), to[k], from[k], s.Size[k]-1)
		}
	}
	for i, b := range s.Bounces {
		at := fmt.Sprintf("bounces[%d]", i+1)
		box(at, b.From, b.To)
		if !(b.Up > 0 && b.Up <= maxBounce) {
			f.bad(at+".up", "%v is not over 0 and up to %v", b.Up, maxBounce)
		}
	}
	for i, l := range s.Slides {
		at := fmt.Sprintf("slides[%d]", i+1)
		box(at, l.From, l.To)
		if v := math.Hypot(l.Way[0], l.Way[1]); !(v > 0 && v <= maxSlide) {
			f.bad(at+".way", "%v blocks a second is not over 0 and up to %v", v, maxSlide)
		}
	}
}
