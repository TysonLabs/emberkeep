package pose

import (
	"math"
	"testing"
)

// The Fire Staff's bodies kept the timing of the clips the skills shared
// before (#478), but for the Lantern Bolt and Arcane Nova, which are quick (#606): the server lands their hits, and frees the keeper for the
// next blow, when it did.
func TestTheFireStaffsBodiesKeepTheirTiming(t *testing.T) {
	for _, c := range []struct {
		act                      *Action
		windUp, strike, back, at float64
	}{
		{StaffBolt, 0.14, 0.08, 0.3, 0.18}, {StaffNova, 0.26, 0.09, 0.4, 0.3}, {StaffRing, 0.35, 0.16, 0.4, 0.446},
		{StaffLine, 0.35, 0.16, 0.4, 0.446}, {StaffFireball, 0.35, 0.16, 0.4, 0.446},
		{StaffCast, 0.7, 0.12, 0.4, 0.7}, {StaffMeteor, 0.7, 0.12, 0.4, 0.7},
	} {
		if a := c.act; a.WindUp != c.windUp || a.Strike != c.strike || a.Recover != c.back || a.HitTime() != c.at || a.Reach != 0 {
			t.Errorf("%s: %v, %v and %v s, the hit at %v; want %v, %v, %v and %v, hitting nothing itself",
				a.Name, a.WindUp, a.Strike, a.Recover, a.HitTime(), c.windUp, c.strike, c.back, c.at)
		}
	}
}

// Standing, a body that moves its own feet takes them with it, and never
// puts a sole into the ground, not between its keys either.
func TestTheFireStaffsBodiesStandOnTheGround(t *testing.T) {
	for _, act := range append([]*Action{StaffBolt, StaffCast}, staffSkills...) {
		var a Animator
		a.Settle(Motions[act.Name])
		start, _ := ankles(ptr(a.Pose()))
		a.Start(act)
		lowest, moved := math.Inf(1), 0.0
		for a.act != nil {
			p := a.Pose()
			lowest = min(lowest, lowestSole(&p))
			now, _ := ankles(&p)
			moved = max(moved, distance(now[Left], start[Left]), distance(now[Right], start[Right]))
			a.Advance(staffStanding, 0.005)
		}
		if lowest < -1e-9 {
			t.Errorf("%s puts a sole %.3f blocks into the ground", act.Name, -lowest)
		}
		if moved < 0.3 {
			t.Errorf("%s moves a foot only %.2f blocks: the feet are planted", act.Name, moved)
		}
	}
}

// On foot the legs keep the stride, as under every action.
func TestTheFireStaffsBodiesLeaveTheStride(t *testing.T) {
	for _, act := range append([]*Action{StaffBolt, StaffCast}, staffSkills...) {
		var plain, acting Animator
		for range 200 {
			plain.Advance(staffRunning, 0.01)
			acting.Advance(staffRunning, 0.01)
		}
		acting.Start(act)
		for acting.act != nil {
			p, q := plain.Pose(), acting.Pose()
			for side := range p.Hip {
				if math.Abs(p.Hip[side]-q.Hip[side])+math.Abs(p.Knee[side]-q.Knee[side])+math.Abs(p.Hips-q.Hips) > 1e-9 {
					t.Fatalf("%s changes the running legs at %v s", act.Name, acting.actAt)
				}
			}
			plain.Advance(staffRunning, 0.01)
			acting.Advance(staffRunning, 0.01)
		}
	}
}
