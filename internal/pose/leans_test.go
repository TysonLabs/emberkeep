package pose

import (
	"math"
	"testing"
)

// shippedLeans are the locomotion values data/movement/fluidity.json ships
// (internal/fluidity checks they stay the same).
var shippedLeans = Leans{
	StartDeg: 6, StopDeg: 4, SideDeg: 5,
	BuildMS: 120, EaseMS: 200, StopMS: 150, StopSettleMS: 200,
	CombatRunDeg: 4, LandSettleMS: 160, RollSettleMS: 150, RollKneeDeg: 8,
}

// useLeans puts values of grounded movement in use for a test.
func useLeans(t *testing.T, l Leans) {
	t.Helper()
	LeansFrom(func() Leans { return l })
	t.Cleanup(func() { LeansFrom(nil) })
}

// leanTrace plays a movement from its settled start for a time, and gives
// the leans at each frame of 1/120 s.
func leanTrace(m Motion, length float64) (fwd, side []float64) {
	var a Animator
	a.Settle(m)
	t := 0.0
	for t < length-1e-9 {
		a.passScript(m, &t, t+StrikeFrame)
		f, s := a.LeanNow()
		fwd, side = append(fwd, f), append(side, s)
	}
	return fwd, side
}

func extremes(v []float64) (lo, hi float64, hiAt int) {
	for i, x := range v {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi, hiAt = x, i
		}
	}
	return lo, hi, hiAt
}

// Starting to move, the body leans forward all the way (6°), over the
// build time, and eases back once at speed. Stopping, it leans back all
// the way (4°) and settles. A strafe leans to its side (5°), and a change
// of direction to the other side. Each ends upright.
func TestTheLeansReachTheirLimitsAndSettle(t *testing.T) {
	useLeans(t, shippedLeans)
	const near = 1e-5 // the speed is never quite reached, so a hair of lean is left
	start := Motions["start"]
	fwd, side := leanTrace(start, start.Period())
	lo, hi, at := extremes(fwd)
	if math.Abs(hi-6) > near || lo < -near {
		t.Errorf("start: the forward lean goes from %v to %v, want 0 to 6", lo, hi)
	}
	// It builds over 120 ms from the start of the run, at 0.4 s.
	if got := float64(at+1) * StrikeFrame; math.Abs(got-0.52) > 2*StrikeFrame {
		t.Errorf("start: the lean is whole at %.3f s, want 0.52 (0.4 + 120 ms)", got)
	}
	if lo, hi, _ := extremes(side); lo != 0 || hi != 0 {
		t.Errorf("start: a side lean from %v to %v", lo, hi)
	}
	if end := fwd[len(fwd)-1]; math.Abs(end) > near {
		t.Errorf("start: at speed the lean is %v, want 0", end)
	}

	stop := Motions["stop"]
	fwd, _ = leanTrace(stop, stop.Period())
	lo, hi, _ = extremes(fwd)
	if math.Abs(lo+4) > near || hi > near {
		t.Errorf("stop: the lean goes from %v to %v, want -4 to 0", lo, hi)
	}
	if end := fwd[len(fwd)-1]; math.Abs(end) > near {
		t.Errorf("stop: standing, the lean is %v, want 0", end)
	}

	strafe := Motions["strafe start"]
	_, side = leanTrace(strafe, strafe.Period())
	lo, hi, _ = extremes(side)
	if math.Abs(hi-5) > near || math.Abs(lo+5) > near {
		t.Errorf("strafe start: the side lean goes from %v to %v, want -5 to 5", lo, hi)
	}
	if end := side[len(side)-1]; math.Abs(end) > near {
		t.Errorf("strafe start: at speed the side lean is %v, want 0", end)
	}
}

// rampLean is the most forward lean of a start to a speed at a grip, from
// a speed.
func rampLean(from, to, grip float64) float64 {
	m := script(0, Part{In: Input{Forward: from, Ground: true}, For: 0.2},
		Part{In: Input{Forward: to, Ground: true}, For: 0.8, Grip: grip})
	fwd, _ := leanTrace(m, m.Period())
	_, hi, _ := extremes(fwd)
	return hi
}

// The leans scale with how hard the speed changes: from a walk to a
// sprint, or a slow start, leans less than a start from standing, in
// proportion to the change.
func TestTheLeansScaleWithTheChangeOfSpeed(t *testing.T) {
	useLeans(t, shippedLeans)
	full := rampLean(0, 9, 0.3)
	sprint := rampLean(9, 14, 0.3)
	slow := rampLean(0, 9, 0.05)
	if full != 6 {
		t.Errorf("a start from standing leans %v, want 6", full)
	}
	// The change of speed at its strongest, as a share of FullAccel.
	share := func(gap, grip float64) float64 { return math.Min(1, gap*grip/scriptTick/FullAccel) }
	if want := 6 * share(5, 0.3); math.Abs(sprint-want) > 1e-6 || sprint >= full {
		t.Errorf("a walk to a sprint leans %v, want %v", sprint, want)
	}
	if want := 6 * share(9, 0.05); math.Abs(slow-want) > 1e-6 || slow >= sprint {
		t.Errorf("a slow start leans %v, want %v", slow, want)
	}
	if none := rampLean(9, 9, 0.3); none != 0 {
		t.Errorf("an even speed leans %v", none)
	}
}

// fieldsOf gives every number of a pose, the first-person offsets after.
func fieldsOf(p Pose, off *Offsets) []float64 {
	out := append(v1Fields(&p), v2Fields(&p)...)
	out = append(out, p.Hips, p.Tumble)
	if off != nil {
		out = append(out, off[0][:]...)
		out = append(out, off[1][:]...)
	}
	return out
}

// samplesOf plays every movement, the scripted previews and the clips, and
// gives its poses in third person, then in first person with the offsets.
func samplesOf(names []string, fp bool) map[string][]float64 {
	out := map[string][]float64{}
	for _, name := range names {
		m := Motions[name]
		var a Animator
		a.Settle(m)
		length := m.Period()
		if length == 0 {
			length = 1
		}
		for i, t := 0, 0.0; t < length; i++ {
			a.Play(m, t, 1.0/60)
			t += 1.0 / 60
			var got []float64
			if fp {
				p, off := a.FirstPerson()
				got = fieldsOf(p, &off)
				g := a.Gait()
				got = append(got, g.Phase, g.Moving, g.Grounded, g.Speed, g.Settled)
			} else {
				got = fieldsOf(a.Pose(), nil)
			}
			out[name+string(rune('A'+i%26))+string(rune('0'+i/26%10))+string(rune('0'+i/260))] = got
		}
	}
	return out
}

var leanMotions = []string{"start", "stop", "strafe start", "combat run", "land settle", "roll exit", "land", "roll", "ready run", "slash", "slam", "run", "jump"}

func sameSamples(t *testing.T, what string, a, b map[string][]float64) {
	t.Helper()
	bad := 0
	for n, x := range a {
		y := b[n]
		for i := range x {
			if math.Abs(x[i]-y[i]) > 1e-12 {
				if bad++; bad < 5 {
					t.Errorf("%s: %s number %d is %v, was %v", what, n, i, y[i], x[i])
				}
				break
			}
		}
	}
	if len(a) != len(b) || len(a) == 0 {
		t.Errorf("%s: %d samples and %d", what, len(a), len(b))
	}
}

// With every lean at 0 and the settles off, every movement draws as it
// did before grounded movement: the features turned off in data.
func TestLeansAtZeroChangeNothing(t *testing.T) {
	LeansFrom(nil)
	before := samplesOf(leanMotions, false)
	off := shippedLeans
	off.StartDeg, off.StopDeg, off.SideDeg, off.CombatRunDeg, off.LandSettleMS, off.RollKneeDeg = 0, 0, 0, 0, 0, 0
	useLeans(t, off)
	sameSamples(t, "third person", before, samplesOf(leanMotions, false))
	// And with them on, they do change the third-person body.
	useLeans(t, shippedLeans)
	on := samplesOf(leanMotions, false)
	changed := 0
	for n, x := range before {
		for i := range x {
			if math.Abs(x[i]-on[n][i]) > 1e-6 {
				changed++
				break
			}
		}
	}
	if changed == 0 {
		t.Error("the shipped leans change nothing")
	}
}

// The first-person pose, its placement and its bob are the same with the
// leans and settles on: no lean or tilt reaches the view (#235).
func TestTheFirstPersonViewHasNoLeans(t *testing.T) {
	LeansFrom(nil)
	before := samplesOf(leanMotions, true)
	useLeans(t, shippedLeans)
	sameSamples(t, "first person", before, samplesOf(leanMotions, true))
}

// soles gives the lower sole's height at each 1/60 s of a movement.
func soles(m Motion) (lower []float64, standing []bool) {
	var a Animator
	a.Settle(m)
	for clock := 0.0; clock < m.Period(); clock += 1.0 / 60 {
		in := m.Loop(clock)
		a.Play(m, clock, 1.0/60)
		p := a.Pose()
		s := p.Soles()
		lower = append(lower, math.Min(s[0], s[1]))
		standing = append(standing, in.Ground && in.Roll == 0 && math.Hypot(in.Forward, in.Right) < 1e-3)
	}
	return lower, standing
}

// The leans are pose only: they never take a sole lower than it is
// without them, and standing still the feet are where they are without
// them, whatever the knees and the torso do. (Where the body is comes
// from the game's movement, which the pose never reads.)
func TestTheLeansKeepTheFeetOnTheGround(t *testing.T) {
	for _, name := range []string{"start", "stop", "strafe start", "combat run", "land settle", "roll exit"} {
		LeansFrom(nil)
		was, _ := soles(Motions[name])
		useLeans(t, shippedLeans)
		now, standing := soles(Motions[name])
		for i := range now {
			if now[i] < math.Min(0, was[i])-1e-9 {
				t.Errorf("%s at frame %d: a sole %v into the ground, %v without the leans", name, i, now[i], was[i])
			}
		}
		if last := len(now) - 1; standing[last] && math.Abs(now[last]-was[last]) > 1e-9 {
			t.Errorf("%s: standing at its end, the lower sole is %v, %v without the leans", name, now[last], was[last])
		}
	}
}

// trace plays a movement from its settled start and gives the
// third-person pose at each 1/120 s.
func trace(m Motion) []Pose {
	var a Animator
	a.Settle(m)
	var out []Pose
	for t := 0.0; t < m.Period()-1e-9; {
		a.passScript(m, &t, t+StrikeFrame)
		out = append(out, a.Pose())
	}
	return out
}

// After a landing the crouch goes as deep as it did, and from its deepest
// the body is up again in the landing settle's 160 ms. Without the settle
// it is still crouched then.
func TestTheLandingSettlesOverItsTime(t *testing.T) {
	m := Motions["land settle"]
	knee := func(on bool) (deepest float64, at int, poses []Pose) {
		if on {
			useLeans(t, shippedLeans)
		} else {
			LeansFrom(nil)
		}
		poses = trace(m)
		for i, p := range poses {
			if p.Knee[Right] > deepest {
				deepest, at = p.Knee[Right], i
			}
		}
		return deepest, at, poses
	}
	oldDeep, oldAt, old := knee(false)
	deep, at, now := knee(true)
	if math.Abs(deep-oldDeep) > 0.02 || at < oldAt-1 || at > oldAt {
		t.Errorf("the crouch is %v deep at frame %d, was %v at %d", deep, at, oldDeep, oldAt)
	}
	stand := now[len(now)-1].Knee[Right]
	after := at + int(math.Ceil(0.160/StrikeFrame))
	if got := now[after].Knee[Right]; math.Abs(got-stand) > 1e-3 {
		t.Errorf("160 ms after the deepest the knee is %v, standing %v", got, stand)
	}
	if got := now[after-6].Knee[Right]; !(got > stand+0.01) {
		t.Errorf("before the settle ends the knee is %v: it has not settled gradually", got)
	}
	if got := old[after].Knee[Right]; !(got > stand+0.1) {
		t.Errorf("without the settle the knee is %v then, want still crouched", got)
	}
}

// Out of a roll the knees are bent by about 8° and straighten over the
// roll settle's 150 ms.
func TestTheRollExitRisesAndSettles(t *testing.T) {
	m := Motions["roll exit"]
	LeansFrom(nil)
	old := trace(m)
	useLeans(t, shippedLeans)
	now := trace(m)
	end := int(math.Round((0.4 + RollTime) / StrikeFrame)) // the first frame after the roll
	bent := (now[end].Knee[Right] - old[end].Knee[Right]) * 180 / math.Pi
	if bent < 7 || bent > 8.001 {
		t.Errorf("as the roll ends the knees bend %v° more, want about 8", bent)
	}
	settled := end + int(math.Ceil(0.150/StrikeFrame))
	if d := now[settled].Knee[Right] - old[settled].Knee[Right]; math.Abs(d) > 1e-9 {
		t.Errorf("150 ms after the roll the knees still bend %v° more", d*180/math.Pi)
	}
	if d := now[end-60].Knee[Right] - old[end-60].Knee[Right]; d < 0 {
		t.Errorf("in the roll the knees straighten by %v", d)
	}
}

// In fighting mode on the move the body leans forward 4° more and bends
// its knees: the combat run. Standing still in Ready there is none.
func TestTheCombatRunLeansForward(t *testing.T) {
	run := script(0, Part{In: Input{Forward: 9, Ground: true, Ready: true}, For: 1})
	off := shippedLeans
	off.CombatRunDeg = 0
	useLeans(t, off)
	was := trace(run)
	useLeans(t, shippedLeans)
	now := trace(run)
	last := len(now) - 1
	if d := (now[last].Lean - was[last].Lean) * 180 / math.Pi; math.Abs(d-4) > 1e-6 {
		t.Errorf("the combat run leans %v° more, want 4", d)
	}
	if d := (now[last].Knee[Right] - was[last].Knee[Right]) * 180 / math.Pi; math.Abs(d-6) > 1e-6 {
		t.Errorf("the combat run bends the knees %v° more, want 6", d)
	}
	still := script(0, Part{In: Input{Ground: true, Ready: true}, For: 1})
	useLeans(t, off)
	was = trace(still)
	useLeans(t, shippedLeans)
	now = trace(still)
	if d := now[last].Lean - was[last].Lean; d != 0 {
		t.Errorf("standing in Ready the body leans %v more", d)
	}
}

// During a blow its clip owns the upper body: a slash struck as the body
// starts to run in fighting mode has the same torso with the leans as
// without them, and the leans come back after it.
func TestABlowOwnsTheUpperBody(t *testing.T) {
	m := Motions["combat run"]
	play := func() (torso [][3]float64) {
		var a Animator
		a.Settle(m)
		t := 0.0
		a.passScript(m, &t, 0.4) // the run starts here
		a.Start(Slash)
		for t < 0.4+Slash.Length()+0.5 {
			a.passScript(m, &t, t+StrikeFrame)
			p := a.Pose()
			torso = append(torso, [3]float64{p.Lean, p.Roll, p.HeadPitch})
		}
		return torso
	}
	LeansFrom(nil)
	was := play()
	useLeans(t, shippedLeans)
	now := play()
	fadeIn := int(math.Ceil(Crossfade(Ready.Name, Slash.Name)/StrikeFrame)) + 1
	playing := int(Slash.Length() / StrikeFrame)
	for i := fadeIn; i < playing; i++ {
		if now[i] != was[i] {
			t.Fatalf("%.3f s into the slash the torso is %v, %v without the leans", float64(i+1)*StrikeFrame, now[i], was[i])
		}
	}
	last := len(now) - 1
	if now[last] == was[last] {
		t.Error("after the slash the combat run's lean has not come back")
	}
}

// Another player's body has only the speeds their reports give: the
// animator works the change of speed out itself. A start leans; the
// steps of the reports at an even speed do not, at any frame rate. The
// lean is smaller than the player's own: the reports smooth the start.
func TestAnotherPlayersLeansComeFromTheirSpeed(t *testing.T) {
	useLeans(t, shippedLeans)
	// As cmd/emberkeep draws another player: a report every 0.05 s, and
	// the drawn body follows it at 14 a second.
	run := func(fps float64, speed func(t float64) float64) (most float64) {
		var a Animator
		pos, shown := 0.0, 0.0
		next := 0.0
		dt := 1 / fps
		for t := 0.0; t < 2; t += dt {
			if t >= next {
				pos += speed(t) * 0.05
				next += 0.05
			}
			step := (pos - shown) * math.Min(1, 14*dt)
			shown += step
			a.Advance(Input{Forward: step / dt, Ground: true}, dt)
			if f, _ := a.LeanNow(); t > 0.5 {
				most = math.Max(most, math.Abs(f))
			}
		}
		return most
	}
	for _, fps := range []float64{30, 60, 120, 144, 240} {
		if even := run(fps, func(float64) float64 { return 9 }); even != 0 {
			t.Errorf("%v frames a second: at an even speed the body leans %v°", fps, even)
		}
		if start := run(fps, func(t float64) float64 { return 9 * b2f(t > 1) }); start < 0.75 {
			t.Errorf("%v frames a second: a start leans %v°, want a clear lean", fps, start)
		}
	}
}
