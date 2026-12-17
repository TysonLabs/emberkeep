package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// -aim turns the upper body toward the aim in the window's time line, as
// the game does: standing, the hips turn toward an aim past 45° and stop
// 20° from it, the chest taking the rest; on the move the hips follow the
// movement and the upper body holds at 60° and 30°. A time gives the same
// pose however it is reached.
func TestTheAimTwistsTheBodyInTheTimeLine(t *testing.T) {
	pose.AimFrom(fluidity.TunedAim)
	t.Cleanup(func() { pose.AimFrom(nil) })
	aim := preview{aim: 90 * math.Pi / 180, aimOn: true}
	stand := newClipWith(pose.Motions["ready"], pose.Standard, aim).at(1.5)
	if f := stand.anim.Facing() * 180 / math.Pi; math.Abs(f-70) > 1e-6 {
		t.Errorf("standing, the hips face %v°, want 70", f)
	}
	if c, n := stand.anim.AimTwist(); math.Abs(c-20) > 1e-3 || math.Abs(n) > 1e-3 {
		t.Errorf("standing, the twist is %v° and %v°, want 20 and 0", c, n)
	}
	c := newClipWith(pose.Motions["ready run"], pose.Standard, aim)
	run := c.at(1)
	if f := run.anim.Facing(); f != 0 {
		t.Errorf("running, the hips turned to %v°", f*180/math.Pi)
	}
	if ch, n := run.anim.AimTwist(); math.Abs(ch-60) > 0.01 || math.Abs(n-30) > 0.01 {
		t.Errorf("running, the twist is %v° and %v°, want 60 and 30", ch, n)
	}
	c.at(0.2)
	if again := c.at(1); again.anim.Pose() != run.anim.Pose() {
		t.Error("going back and forward again gives another pose")
	}
	if moveAim(170*math.Pi/180, true)*180/math.Pi > -174 {
		t.Error("the aim does not wrap past half a turn")
	}
}
