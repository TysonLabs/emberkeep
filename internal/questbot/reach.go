package questbot

import (
	"cmp"
	"slices"
)

// Reach is one thing the robot put its hand on, and where the gold marks of
// the step were then: a keeper follows the trail to a mark, so the thing must
// be within reach of one (reach_test.go).
type Reach struct {
	Step  string
	What  string // the prop's id, who of the cast it was, or "" for a place alone
	Spot  int    // the prop's, 0 for one of the cast
	Put   bool   // it is the place where the thing in hand goes
	At    [3]float64
	Marks [][3]float64
}

// reached notes what the robot is at, once for each thing of a step. A place
// it goes to is noted anew each time, for the marks of a set piece come just
// after the keeper does.
func (k *keeper) reached(what string, spot int, put bool, at [3]float64) {
	n := Reach{cmp.Or(k.doing, k.step), what, spot, put, at, slices.Clone(k.marks())}
	r := &k.p.report.Reached
	i := slices.IndexFunc(*r, func(o Reach) bool {
		return o.Step == n.Step && o.What == what && o.Spot == spot && o.Put == put
	})
	switch {
	case i < 0:
		*r = append(*r, n)
	case what == "":
		(*r)[i] = n
	}
}
