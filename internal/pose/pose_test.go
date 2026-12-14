package pose

import (
	"math"
	"testing"
)

const frame = 1.0 / 120

// run advances an animator for a time with one input.
func run(a *Animator, in Input, seconds float64) {
	for t := 0.0; t < seconds; t += frame {
		a.Advance(in, frame)
	}
}

func each(p Pose) []float64 {
	return []float64{p.Hips, p.Lean, p.Roll, p.Twist, p.HeadYaw, p.HeadPitch,
		p.Hip[0], p.Hip[1], p.HipOut[0], p.HipOut[1], p.Knee[0], p.Knee[1],
		p.Arm[0], p.Arm[1], p.ArmOut[0], p.ArmOut[1], p.Elbow[0], p.Elbow[1]}
}

func TestStandingStillIsUprightAndOnTheGround(t *testing.T) {
	var a Animator
	run(&a, Input{Ground: true}, 3)
	p := a.Pose()
	if math.Abs(p.Hips-Standard.HipHeight()) > 1e-9 {
		t.Errorf("hips at %v, want the standing height %v", p.Hips, Standard.HipHeight())
	}
	for _, v := range []float64{p.Lean, p.Roll, p.Twist, p.Hip[0], p.Hip[1], p.Knee[0], p.Knee[1], p.Arm[0], p.Arm[1]} {
		if math.Abs(v) > 1e-6 {
			t.Errorf("a joint is at %v while standing still, want 0: %+v", v, p)
			break
		}
	}
	if p.Elbow[0] < 0.05 || p.Elbow[0] != p.Elbow[1] {
		t.Errorf("elbows at %v, want both a little bent, not locked straight", p.Elbow)
	}
}

func TestTheBodyHeightMatchesTheCollisionBox(t *testing.T) {
	// The physics body is 2.95 blocks tall with eyes at 2.69 (see the
	// physics package). The standard figure must fill the same space, with
	// its eyes in the middle of its head.
	if math.Abs(Standard.Height()-2.95) > 0.02 {
		t.Errorf("the figure is %v blocks tall, want 2.95", Standard.Height())
	}
	if eyes := Standard.EyeHeight(); math.Abs(eyes-2.69) > 0.02 {
		t.Errorf("the middle of the head is at %v, want the eye height 2.69", eyes)
	}
}

// TestAShortBodyTakesQuickerShorterSteps is why a short character does not
// look as if it is skating: the same speed is more steps, not longer ones.
func TestAShortBodyTakesQuickerShorterSteps(t *testing.T) {
	short := Body{Thigh: 0.4, Shin: 0.4, Foot: 0.16, Torso: 0.8, Neck: 0.02, Head: 0.9, UpperArm: 0.4, Forearm: 0.36}
	tall := Body{Thigh: 0.84, Shin: 0.78, Foot: 0.18, Torso: 1.12, Neck: 0.06, Head: 0.62, UpperArm: 0.62, Forearm: 0.6}
	steps := func(b Body) (count int, bob float64) {
		a := Animator{Body: b}
		run(&a, Input{Forward: 9, Ground: true}, 1)
		lo, hi, last := math.Inf(1), math.Inf(-1), 0.0
		for i := 0; i < 600; i++ {
			a.Advance(Input{Forward: 9, Ground: true}, frame)
			p := a.Pose()
			if p.Body != b {
				t.Fatalf("the pose is for body %+v, want %+v", p.Body, b)
			}
			if last < 0 && p.Hip[Right] >= 0 {
				count++
			}
			last = p.Hip[Right]
			lo, hi = math.Min(lo, p.Hips), math.Max(hi, p.Hips)
			if s := p.Soles(); math.Min(s[0], s[1]) < -1e-9 {
				t.Fatalf("a sole of the %v-block body is under the ground: %v", b.Height(), s)
			}
			if p.Hips > b.HipHeight()+hop {
				t.Fatalf("hips at %v, above standing height %v plus a hop", p.Hips, b.HipHeight())
			}
		}
		return count, hi - lo
	}
	tallSteps, tallBob := steps(tall)
	shortSteps, shortBob := steps(short)
	if !(float64(shortSteps) > float64(tallSteps)*1.6) {
		t.Errorf("in five seconds the short body took %d strides and the tall one %d: want clearly more", shortSteps, tallSteps)
	}
	if !(shortBob < tallBob) || shortBob < 0.02 {
		t.Errorf("the short body bobs by %v and the tall one by %v: want less, but still visible", shortBob, tallBob)
	}
	var zero Animator
	if zero.Pose().Body != Standard {
		t.Error("an animator with no body set does not use the standard body")
	}
}

func TestOnTheGroundFeetStayOutOfItAndNeverFloatHigh(t *testing.T) {
	for _, in := range []Input{
		{Forward: 9, Ground: true}, {Forward: 14, Ground: true}, {Forward: -6, Ground: true},
		{Right: 8, Ground: true}, {Forward: 6, Right: -6, Ground: true}, {Ground: true},
	} {
		var a Animator
		lifted := 0.0
		for i := 0; i < 600; i++ {
			a.Advance(in, frame)
			p := a.Pose()
			s := p.Soles()
			// The lower foot is on the ground, or off it by no more than the
			// bounce of a step.
			if low := math.Min(s[0], s[1]); low > hop+1e-9 {
				t.Fatalf("%+v frame %d: the lower sole is at %v, want no more than the hop %v", in, i, low, hop)
			}
			if p.Blended[0] < 1e-6 && math.Abs(math.Min(s[0], s[1])) > 1e-6 {
				t.Fatalf("%+v frame %d: standing still with the lower sole at %v", in, i, math.Min(s[0], s[1]))
			}
			if s[0] < -1e-9 || s[1] < -1e-9 {
				t.Fatalf("%+v frame %d: a sole is under the ground: %v", in, i, s)
			}
			lifted = math.Max(lifted, math.Max(s[0], s[1]))
		}
		moving := in.Forward != 0 || in.Right != 0
		if moving && lifted < 0.05 {
			t.Errorf("%+v: no foot ever left the ground (highest %v)", in, lifted)
		}
		if !moving && lifted > 1e-9 {
			t.Errorf("standing still, a foot was lifted to %v", lifted)
		}
	}
}

func TestStridingBobsAndSwingsOppositeLimbs(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: 9, Ground: true}, 1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := 0; i < 240; i++ {
		a.Advance(Input{Forward: 9, Ground: true}, frame)
		p := a.Pose()
		lo, hi = math.Min(lo, p.Hips), math.Max(hi, p.Hips)
		if p.Hip[Right]*p.Hip[Left] > 1e-9 {
			t.Fatalf("both thighs swing the same way: %v", p.Hip)
		}
		if p.Hip[Right]*p.Arm[Right] > 1e-9 {
			t.Fatalf("the right arm swings with the right leg: hip %v arm %v", p.Hip[Right], p.Arm[Right])
		}
		if p.Lean <= 0 {
			t.Fatalf("leaning %v while running forwards, want forwards", p.Lean)
		}
	}
	if bob := hi - lo; bob < 0.06 || bob > 0.4 {
		t.Errorf("the hips rise and fall by %v blocks in a stride, want a visible but small bob", bob)
	}
	if hi > Standard.HipHeight()+hop+1e-9 {
		t.Errorf("the hips rose to %v, more than a hop above the standing height %v", hi, Standard.HipHeight())
	}
}

func TestSprintingStridesWiderAndLeansMore(t *testing.T) {
	widest := func(speed float64) (swing, lean float64) {
		var a Animator
		run(&a, Input{Forward: speed, Ground: true}, 1)
		for i := 0; i < 240; i++ {
			a.Advance(Input{Forward: speed, Ground: true}, frame)
			p := a.Pose()
			swing, lean = math.Max(swing, p.Hip[Right]), p.Lean
		}
		return
	}
	jogSwing, jogLean := widest(9)
	runSwing, runLean := widest(14)
	if !(runSwing > jogSwing*1.15) || !(runLean > jogLean*1.2) {
		t.Errorf("sprint swing %v lean %v, jog swing %v lean %v: want the sprint clearly bigger", runSwing, runLean, jogSwing, jogLean)
	}
}

func TestWalkingBackwardsLeansBackAndSidewaysSpreadsTheLegs(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: -6, Ground: true}, 1)
	if p := a.Pose(); !(p.Lean < 0) {
		t.Errorf("leaning %v while walking backwards, want backwards", p.Lean)
	}
	var b Animator
	run(&b, Input{Right: 8, Ground: true}, 1)
	out, fore := 0.0, 0.0
	for i := 0; i < 240; i++ {
		b.Advance(Input{Right: 8, Ground: true}, frame)
		p := b.Pose()
		out, fore = math.Max(out, math.Abs(p.HipOut[Right])), math.Max(fore, math.Abs(p.Hip[Right]))
		if !(p.Roll > 0) {
			t.Fatalf("roll %v while stepping right, want to the right", p.Roll)
		}
	}
	if !(out > 0.1) || !(fore < 0.02) {
		t.Errorf("stepping sideways: legs go out by %v and forwards by %v, want out and not forwards", out, fore)
	}
}

func TestJointsNeverBendTheWrongWay(t *testing.T) {
	inputs := []Input{
		{Ground: true}, {Forward: 14, Ground: true}, {Forward: -6, Ground: true}, {Right: -9, Ground: true},
		{Forward: 9, Up: 18}, {Forward: 3, Up: -40}, {Swim: true}, {Forward: 5, Swim: true}, {Up: -60}, {Ground: true},
	}
	var a Animator
	for round := 0; round < 3; round++ {
		for _, in := range inputs {
			for i := 0; i < 50; i++ {
				a.Advance(in, frame)
				p := a.Pose()
				for side := 0; side < 2; side++ {
					if p.Knee[side] < 0 || p.Knee[side] > 2.4 {
						t.Fatalf("%+v: knee at %v", in, p.Knee[side])
					}
					if p.Elbow[side] < 0 || p.Elbow[side] > 2.4 {
						t.Fatalf("%+v: elbow at %v", in, p.Elbow[side])
					}
					if p.ArmOut[side] < 0 || p.ArmOut[side] > 1.6 {
						t.Fatalf("%+v: arm out at %v", in, p.ArmOut[side])
					}
					if math.Abs(p.Hip[side]) > 1.5 || math.Abs(p.HipOut[side]) > 0.8 {
						t.Fatalf("%+v: thigh at %v, out %v", in, p.Hip[side], p.HipOut[side])
					}
				}
				if math.Abs(p.Lean) > 1 || math.Abs(p.Roll) > 0.3 || p.Hips < 0.6 || p.Hips > Standard.HipHeight()+hop+1e-9 {
					t.Fatalf("%+v: lean %v roll %v hips %v", in, p.Lean, p.Roll, p.Hips)
				}
			}
		}
	}
}

// TestNothingSnaps is the point of the package: however the input changes,
// no joint jumps from one frame to the next.
func TestNothingSnaps(t *testing.T) {
	inputs := []Input{
		{Ground: true}, {Forward: 14, Ground: true}, {Forward: -6, Ground: true}, {Right: 9, Ground: true},
		{Forward: 9, Up: 18.5}, {Forward: 9, Up: -30}, {Forward: 9, Ground: true}, {Swim: true},
		{Forward: 5, Swim: true}, {Ground: true, LookYaw: 3, LookUp: -2}, {Up: -80}, {Ground: true},
	}
	var a Animator
	last := each(a.Pose())
	for round := 0; round < 2; round++ {
		for _, in := range inputs {
			for i := 0; i < 40; i++ {
				a.Advance(in, frame)
				now := each(a.Pose())
				for j := range now {
					// The fastest thing here is a landing, which is an impact.
					// 0.25 in a 120th of a second still takes several frames
					// to move a limb through a right angle.
					if d := math.Abs(now[j] - last[j]); d > 0.25 || math.IsNaN(d) {
						t.Fatalf("%+v frame %d: value %d jumped by %v", in, i, j, d)
					}
				}
				last = now
			}
		}
	}
}

func TestAJumpTucksAndAFallSpreadsTheArms(t *testing.T) {
	var a Animator
	run(&a, Input{Ground: true}, 0.5)
	run(&a, Input{Up: 16}, 0.25)
	up := a.Pose()
	if !(up.Knee[Right] > 0.6) || !(up.Hip[Right] > 0.4) || up.Blended[1] < 0.9 {
		t.Errorf("rising: right knee %v, right thigh %v, in the air %v: want a knee drawn up", up.Knee[Right], up.Hip[Right], up.Blended[1])
	}
	if s := up.Soles(); !(s[Right] > 0.12) {
		t.Errorf("rising: the right foot is %v above the box's feet, want it drawn up", s[Right])
	}
	run(&a, Input{Up: -30}, 0.3)
	down := a.Pose()
	if !(down.ArmOut[Right] > up.ArmOut[Right]+0.3) || down.ArmOut[Right] != down.ArmOut[Left] {
		t.Errorf("falling: arms out %v, rising %v: want them spread wider when falling", down.ArmOut, up.ArmOut)
	}
	if math.Abs(down.Hips-Standard.HipHeight()) > 0.01 {
		t.Errorf("in the air the hips are at %v, want the standing height", down.Hips)
	}
}

func TestLandingCrouchesByHowHardItWas(t *testing.T) {
	crouch := func(fall float64) float64 {
		var a Animator
		run(&a, Input{Up: -fall}, 0.4)
		deepest := Standard.HipHeight()
		for i := 0; i < 60; i++ {
			a.Advance(Input{Ground: true}, frame)
			deepest = math.Min(deepest, a.Pose().Hips)
		}
		run(&a, Input{Ground: true}, 2)
		if rest := a.Pose().Hips; math.Abs(rest-Standard.HipHeight()) > 0.01 {
			t.Errorf("after a fall at %v the hips settle at %v, want standing", fall, rest)
		}
		return Standard.HipHeight() - deepest
	}
	step, jump, drop := crouch(3), crouch(18), crouch(40)
	if step > 0.02 {
		t.Errorf("a step down crouches by %v, want nothing to notice", step)
	}
	if !(jump > 0.05) || !(drop > jump*1.5) || drop > 0.9 {
		t.Errorf("crouch after a jump %v and after a long drop %v: want both visible and the drop deeper", jump, drop)
	}
}

func TestSwimmingLiesForwardAndTreadingStaysUpright(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: 5, Swim: true}, 2)
	moving := a.Pose()
	var b Animator
	run(&b, Input{Swim: true}, 2)
	still := b.Pose()
	if !(moving.Lean > 0.5) || !(still.Lean < 0.2) {
		t.Errorf("lean %v swimming and %v treading water: want forward when swimming, upright when still", moving.Lean, still.Lean)
	}
	if !(still.ArmOut[Right] > 0.5) {
		t.Errorf("treading water with arms out by %v, want them out at the sides", still.ArmOut[Right])
	}
	// The limbs keep moving in the water even when the body is still.
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := 0; i < 240; i++ {
		b.Advance(Input{Swim: true}, frame)
		h := b.Pose().Hip[Right]
		lo, hi = math.Min(lo, h), math.Max(hi, h)
	}
	if hi-lo < 0.2 {
		t.Errorf("treading water the legs move through %v, want a kick", hi-lo)
	}
}

func TestTheHeadFollowsTheEyesWithinLimits(t *testing.T) {
	var a Animator
	run(&a, Input{Ground: true, LookYaw: 0.6, LookUp: 0.3}, 1)
	if p := a.Pose(); math.Abs(p.HeadYaw-0.6) > 0.01 || math.Abs(p.HeadPitch-0.3) > 0.01 {
		t.Errorf("head at yaw %v pitch %v, want 0.6 and 0.3", p.HeadYaw, p.HeadPitch)
	}
	run(&a, Input{Ground: true, LookYaw: -3, LookUp: 1.5}, 1)
	if p := a.Pose(); math.Abs(p.HeadYaw+maxHeadYaw) > 0.01 || math.Abs(p.HeadPitch-maxHeadUp) > 0.01 {
		t.Errorf("head at yaw %v pitch %v, want the limits %v and %v", p.HeadYaw, p.HeadPitch, -maxHeadYaw, maxHeadUp)
	}
}

func TestBadFramesAreIgnored(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: 9, Ground: true}, 1)
	before := a
	nan, inf := math.NaN(), math.Inf(1)
	for _, in := range []Input{{Forward: nan}, {Right: inf}, {Up: nan}, {LookYaw: inf}, {LookUp: nan}} {
		a.Advance(in, frame)
	}
	a.Advance(Input{Forward: 9}, 0)
	a.Advance(Input{Forward: 9}, -1)
	a.Advance(Input{Forward: 9}, nan)
	if a != before {
		t.Error("a bad frame changed the animation")
	}
	// A very long frame does not throw the pose about.
	a.Advance(Input{Forward: 9, Ground: true}, 30)
	for _, v := range each(a.Pose()) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatal("a long frame gave a value that is not a number")
		}
	}
}

func TestBreathingGoesInAndOut(t *testing.T) {
	var a Animator
	lo, hi := 1.0, 0.0
	for i := 0; i < 1200; i++ {
		a.Advance(Input{Ground: true}, frame)
		b := a.Pose().Breath
		lo, hi = math.Min(lo, b), math.Max(hi, b)
	}
	if lo > 0.05 || hi < 0.95 || lo < 0 || hi > 1 {
		t.Errorf("breath ran from %v to %v in ten seconds, want 0 to 1", lo, hi)
	}
}

func TestTurn(t *testing.T) {
	// Part of the way each frame, and never past the target.
	f := 0.0
	for i := 0; i < 600; i++ {
		next := Turn(f, 1, 12, frame)
		if next < f || next > 1 {
			t.Fatalf("turned from %v to %v on the way to 1", f, next)
		}
		f = next
	}
	if math.Abs(f-1) > 1e-6 {
		t.Errorf("after five seconds facing %v, want 1", f)
	}
	// The short way round: from just under a half turn left to just under a half turn right.
	if got := Turn(3, -3, 12, frame); !(got > 3) {
		t.Errorf("from 3 towards -3 went to %v, want on past 3, the short way", got)
	}
	if got := Turn(1, 2, 12, math.NaN()); got != 2 {
		t.Errorf("with a bad time, Turn gave %v, want the target", got)
	}
	if got := Turn(1, 2, 12, 0); got != 1 {
		t.Errorf("with no time, Turn gave %v, want the facing unchanged", got)
	}
}

func TestADodgeRollTurnsRightOverLowToTheGround(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: 9, Ground: true}, 1)
	before := a.Pose()
	if before.Tumble != 0 {
		t.Fatalf("tumble %v before a roll", before.Tumble)
	}
	lastTumble, lowest := 0.0, Standard.HipHeight()
	last := each(before)
	const frames = 50 // a roll of about 0.42 s
	for i := 1; i <= frames; i++ {
		a.Advance(Input{Forward: 19, Ground: true, Roll: float64(i) / frames}, frame)
		p := a.Pose()
		if p.Tumble < lastTumble || p.Tumble > 2*math.Pi+1e-9 {
			t.Fatalf("frame %d: tumble went from %v to %v", i, lastTumble, p.Tumble)
		}
		if d := p.Tumble - lastTumble; d > 0.35 {
			t.Fatalf("frame %d: tumble jumped by %v", i, d)
		}
		now := each(p)
		for j := range now {
			// A roll is the fastest move there is, at twice a run.
			if d := math.Abs(now[j] - last[j]); d > 0.3 {
				t.Fatalf("frame %d: value %d jumped by %v", i, j, d)
			}
		}
		last, lastTumble, lowest = now, p.Tumble, math.Min(lowest, p.Hips)
		if i == frames/2 {
			if !(p.Knee[0] > 1.5) || !(p.Hip[0] > 1) || !(p.Hips < 0.9) {
				t.Errorf("half way: knee %v thigh %v hips %v, want a tight ball near the ground", p.Knee[0], p.Hip[0], p.Hips)
			}
			if math.Abs(p.Tumble-math.Pi) > 0.2 {
				t.Errorf("half way: tumble %v, want about half a turn", p.Tumble)
			}
		}
	}
	if math.Abs(lastTumble-2*math.Pi) > 1e-9 {
		t.Errorf("the roll ended at %v, want a full turn", lastTumble)
	}
	// After the roll the body is upright again, with no turn left over.
	a.Advance(Input{Forward: 9, Ground: true}, frame)
	if p := a.Pose(); p.Tumble != 0 || p.Hips < Standard.HipHeight()*0.65 {
		t.Errorf("after the roll: tumble %v, hips %v", p.Tumble, p.Hips)
	}
	// A roll value outside 0 to 1 is brought into range.
	a.Advance(Input{Ground: true, Roll: 7}, frame)
	if p := a.Pose(); math.Abs(p.Tumble-2*math.Pi) > 1e-9 {
		t.Errorf("a roll of 7 gave tumble %v, want a full turn", p.Tumble)
	}
}

func TestADodgeRollKeepsTheSolesAboveTheGround(t *testing.T) {
	var a Animator
	run(&a, Input{Forward: 9, Ground: true}, 1)
	for i := 1; i <= 50; i++ {
		a.Advance(Input{Forward: 19, Ground: true, Roll: float64(i) / 50}, frame)
		p := a.Pose()
		if soles := p.Soles(); soles[Right] < -1e-9 || soles[Left] < -1e-9 {
			t.Fatalf("frame %d: a grounded roll put a sole below the ground: %v", i, soles)
		}
	}
}
