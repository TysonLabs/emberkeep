package pose

import (
	"math"
	"testing"
)

// shippedAim are the aim values data/movement/fluidity.json ships
// (internal/fluidity checks they stay the same).
var shippedAim = AimLimits{ChestDeg: 60, NeckDeg: 30, StandStartDeg: 45, StandStopDeg: 20, HipDegS: 360, UpperDegS: 540, UpperSmoothMS: 80, BlowTurnMS: 100}

func useAim(t *testing.T, l AimLimits) {
	t.Helper()
	AimFrom(func() AimLimits { return l })
	t.Cleanup(func() { AimFrom(nil) })
}

const rad = math.Pi / 180

// settledTwist gives the chest's and the neck's twist after the body has
// aimed at an aim (degrees to the right) long enough to settle.
func settledTwist(aimDeg float64, in Input) (chest, neck float64) {
	var a Animator
	in.Aim, in.Aiming = aimDeg*rad, true
	for i := 0; i < 240; i++ {
		a.Advance(in, 1.0/120)
	}
	return a.AimTwist()
}

// The chest turns toward the aim up to 60°, the neck up to 30° more, and
// never past 90° in all: past it the upper body holds at the limit.
func TestTheTwistKeepsItsLimits(t *testing.T) {
	useAim(t, shippedAim)
	moving := Input{Forward: 9, Ground: true, Ready: true}
	for _, c := range []struct{ aim, chest, neck float64 }{
		{0, 0, 0}, {40, 40, 0}, {60, 60, 0}, {75, 60, 15}, {90, 60, 30}, {120, 60, 30}, {179, 60, 30},
		{-40, -40, 0}, {-90, -60, -30}, {-150, -60, -30},
	} {
		chest, neck := settledTwist(c.aim, moving)
		if math.Abs(chest-c.chest) > 1e-6 || math.Abs(neck-c.neck) > 1e-6 {
			t.Errorf("aim %v°: chest %v°, neck %v°; want %v° and %v°", c.aim, chest, neck, c.chest, c.neck)
		}
	}
}

// An aim that swings round behind the body does not flip the upper body
// to the other side: it holds at its limit until the aim is in front again.
func TestTheTwistDoesNotFlip(t *testing.T) {
	useAim(t, shippedAim)
	var a Animator
	in := Input{Forward: 9, Ground: true, Ready: true, Aiming: true}
	for deg := 0.0; deg <= 270; deg += 1 { // round from ahead, by the right, to the left
		in.Aim = wrapAngle(deg * rad)
		for i := 0; i < 4; i++ {
			a.Advance(in, 1.0/120)
		}
		chest, neck := a.AimTwist()
		if deg > 110 && deg < 260 && chest+neck < 89.9 {
			t.Fatalf("aim %v°: the twist is %v°, want held at 90 on the right", deg, chest+neck)
		}
	}
	in.Aim = -60 * rad // in front again, on the left
	for i := 0; i < 240; i++ {
		a.Advance(in, 1.0/120)
	}
	if chest, _ := a.AimTwist(); math.Abs(chest+60) > 1e-6 {
		t.Errorf("back in front on the left the chest is %v°, want -60", chest)
	}
}

// The upper body turns at up to 540° a second, smoothed over about 80 ms:
// a snap of the aim does not snap the torso.
func TestTheTwistTurnsAtItsRate(t *testing.T) {
	useAim(t, shippedAim)
	var a Animator
	in := Input{Ground: true, Ready: true, Aiming: true, Aim: 90 * rad}
	last := 0.0
	for i := 1; i <= 60; i++ {
		a.Advance(in, 1.0/120)
		if a.aim.limited-last > 540*rad/120+1e-12 {
			t.Fatalf("frame %d the twist turned %v°, over 540° a second", i, (a.aim.limited-last)/rad)
		}
		last = a.aim.limited
		chest, neck := a.AimTwist()
		if i == 1 && chest+neck > 4.5 {
			t.Errorf("after one frame the twist is %v°: no smoothing", chest+neck)
		}
	}
	// 90° at 540° a second takes 1/6 s; the smoothing follows close behind.
	if chest, neck := a.AimTwist(); math.Abs(chest+neck-90) > 1 {
		t.Errorf("after 0.5 s the twist is %v°", chest+neck)
	}
}

// Standing still the hips turn toward an aim more than 45° off, at up to
// 360° a second, and stop within 20°. An aim within 45° does not turn
// them.
func TestTheHipsTurnTowardTheAimStandingStill(t *testing.T) {
	l := shippedAim
	if f, turning := HipTurn(0, 44*rad, false, l, 1.0/60); f != 0 || turning {
		t.Errorf("an aim 44° off turned the hips to %v°", f/rad)
	}
	f, turning := 0.0, false
	steps := 0
	for i := 0; i < 120; i++ {
		was := f
		f, turning = HipTurn(f, 100*rad, turning, l, 1.0/60)
		if f-was > 360*rad/60+1e-12 {
			t.Fatalf("the hips turned %v° in a tick, over 360° a second", (f-was)/rad)
		}
		if turning {
			steps++
		}
	}
	if math.Abs(f/rad-80) > 1e-6 || turning {
		t.Errorf("the hips stop at %v° turning %v, want 80 (20° from the aim)", f/rad, turning)
	}
	if want := int(math.Ceil(80.0 / 6)); steps < want-1 || steps > want {
		t.Errorf("the turn took %d ticks, want about %d", steps, want)
	}
	// Once stopped, an aim that moves within 45° does not turn them.
	if g, turning := HipTurn(f, f+40*rad, false, l, 1.0/60); g != f || turning {
		t.Errorf("an aim 40° off turned the hips again")
	}
	// Off, nothing turns.
	if g, _ := HipTurn(0, 100*rad, false, AimLimits{}, 1); g != 0 {
		t.Errorf("with the twist off the hips turned to %v°", g/rad)
	}
}

// A blow that starts more than 20° off the aim turns the body to face it
// over 100 ms; within 20° it does not turn.
func TestABlowTurnsToFaceTheAim(t *testing.T) {
	b := StartBlowTurn(0, 90*rad, shippedAim)
	if !b.On() {
		t.Fatal("no turn")
	}
	var f float64
	for i := 1; i <= 12; i++ {
		var on bool
		f, on = b.Pass(1.0 / 120)
		if i < 12 && (!on || f >= 90*rad) {
			t.Fatalf("at %v ms the turn is over at %v°", float64(i)*1000/120, f/rad)
		}
		if i == 12 && (on || math.Abs(f-90*rad) > 1e-9) {
			t.Fatalf("at 100 ms the body faces %v°, turning %v", f/rad, on)
		}
	}
	if StartBlowTurn(0, 19*rad, shippedAim).On() {
		t.Error("a blow 19° off turned the body")
	}
	if StartBlowTurn(0, 90*rad, AimLimits{}).On() {
		t.Error("with the twist off a blow turned the body")
	}
	// The short way round.
	b = StartBlowTurn(150*rad, -150*rad, shippedAim)
	by := b.by
	f, _ = b.Pass(1)
	if math.Abs(wrapAngle(f-(-150*rad))) > 1e-9 || math.Abs(by-60*rad) > 1e-9 {
		t.Errorf("a turn from 150° to -150° went %v°", by/rad)
	}
}

// aimSamples plays movements with an aim and gives the poses.
func aimSamples(fp bool) [][]float64 {
	var out [][]float64
	for _, name := range []string{"stand", "run", "strafe", "ready", "ready run", "slash", "slam", "roll"} {
		m := Motions[name]
		var a Animator
		a.Settle(m)
		for i, t := 0, 0.0; i < 90; i, t = i+1, t+1.0/60 {
			in := m.Loop(t)
			in.Aim, in.Aiming = 75*rad, true
			a.Advance(in, 1.0/60)
			var p Pose
			var off Offsets
			if fp {
				p, off = a.FirstPerson()
			} else {
				p = a.Pose()
			}
			f := append(v1Fields(&p), v2Fields(&p)...)
			out = append(out, append(f, off[0][0], off[1][0], p.Hips))
		}
	}
	return out
}

func sameRows(t *testing.T, what string, a, b [][]float64) {
	t.Helper()
	if len(a) != len(b) {
		t.Fatalf("%s: %d rows and %d", what, len(a), len(b))
	}
	for i := range a {
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				t.Fatalf("%s: row %d number %d is %v, was %v", what, i, j, b[i][j], a[i][j])
			}
		}
	}
}

// With the limits at 0 the aim changes nothing: the features turned off
// in data. On, it changes the third-person body but not the first-person
// one.
func TestTheAimAtZeroChangesNothingAndNeverFirstPerson(t *testing.T) {
	AimFrom(nil)
	third, first := aimSamples(false), aimSamples(true)
	off := shippedAim
	off.ChestDeg, off.NeckDeg = 0, 0
	useAim(t, off)
	sameRows(t, "limits 0", third, aimSamples(false))
	useAim(t, shippedAim)
	sameRows(t, "first person", first, aimSamples(true))
	on := aimSamples(false)
	differ := false
	for i := range on {
		for j := range on[i] {
			differ = differ || on[i][j] != third[i][j]
		}
	}
	if !differ {
		t.Error("the aim changes nothing in third person")
	}
}

// During a blow its clip owns the upper body: the twist gives way to it.
func TestABlowOwnsTheUpperBodyOverTheTwist(t *testing.T) {
	useAim(t, shippedAim)
	play := func(aim bool) []float64 {
		var a Animator
		in := Input{Forward: 9, Ground: true, Ready: true, Aiming: aim, Aim: 75 * rad}
		for i := 0; i < 120; i++ {
			a.Advance(in, 1.0/120)
		}
		a.Start(Slash)
		var out []float64
		for i := 0; i < int(Slash.Length()*120); i++ {
			a.Advance(in, 1.0/120)
			p := a.Pose()
			out = append(out, p.Twist, p.NeckTwist)
		}
		return out
	}
	with, without := play(true), play(false)
	fadeIn := 2 * (int(math.Ceil(Crossfade(Ready.Name, Slash.Name)*120)) + 1)
	for i := fadeIn; i < len(with); i++ {
		if with[i] != without[i] {
			t.Fatalf("value %d of the slash: %v with the aim, %v without", i, with[i], without[i])
		}
	}
}
