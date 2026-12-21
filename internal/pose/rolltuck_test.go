package pose

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"testing"
)

// noRollFile holds the poses of every action and stance laid over every
// movement but the dodge roll, recorded from main before the roll took
// the whole body (issue #202), and again with the melee v2 slash, slam
// and Ready (#232). Set EMBERKEEP_RECORD_NO_ROLL=1 to write it again from
// the code under test.
const noRollFile = "testdata/no_roll_poses.json"

// noRollSamples gives every action and stance, watched and played over
// and over on its own and over each movement but the dodge roll, in third
// and first person, by name. Each sample is the pose's fields, and for a
// first-person sample its placement offsets after them.
func noRollSamples() map[string][]float64 {
	out := map[string][]float64{}
	fields := func(p *Pose) []float64 { return append(v1Fields(p), v2Fields(p)...) }
	var clips, bases []string
	for _, n := range MotionNames() {
		m := Motions[n]
		switch {
		case m.Act == Combo || m.Act == ComboBroken:
			// Added after the samples were recorded (#243).
		case skillClip(m.Act):
			// The weapon skills' own clips, added after them too (#371 S5).
		case m.Then.Rest != RestGuard:
			// The relaxed rest's, added after them too (#270).
		case m.Act != nil || m.Stance != nil:
			clips = append(clips, n)
		case !m.Through && !m.Then.Ready && !m.Then.Swim && m.Next == nil && m.Script == nil: // the scripts are since #235
			bases = append(bases, n)
		}
	}
	for _, c := range clips {
		for _, b := range append([]string{""}, bases...) {
			m, name := Motions[c], c
			if b != "" {
				m, name = m.OnBase(Motions[b]), c+" on "+b
			}
			var a Animator
			a.Watch(m, 8, 0.1, func(i int, p Pose) {
				out[fmt.Sprintf("%s watch %d", name, i)] = fields(&p)
				fp, off := a.FirstPerson()
				f := fields(&fp)
				for side := range off {
					f = append(f, off[side][:]...)
				}
				out[fmt.Sprintf("%s watch %d fp", name, i)] = f
			})
			var s Animator
			s.Strike(m)
			p := s.Pose()
			out[name+" strike"] = fields(&p)
			var c Animator
			c.Settle(m)
			clock := 0.0
			for i := 1; i <= 120; i++ {
				c.Play(m, clock, 1.0/60)
				clock += 1.0 / 60
				if i%20 == 0 {
					p := c.Pose()
					out[fmt.Sprintf("%s play %d", name, i)] = fields(&p)
				}
			}
		}
	}
	return out
}

// Everything without a dodge roll draws as it did before the roll took
// the whole body: every action and stance, on its own and over every
// other movement, in third and first person.
func TestWithoutARollEveryClipDrawsAsBefore(t *testing.T) {
	got := noRollSamples()
	if os.Getenv("EMBERKEEP_RECORD_NO_ROLL") == "1" {
		kept := map[string][]float64{}
		for n, f := range got { // 11 places keep the file small, well inside the test's 1e-9
			kept[n] = make([]float64, len(f))
			for i, v := range f {
				kept[n][i] = math.Round(v*1e11) / 1e11
			}
		}
		b, err := json.Marshal(kept)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(noRollFile, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skip("recorded " + noRollFile)
	}
	b, err := os.ReadFile(noRollFile)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]float64
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(got) {
		t.Errorf("%d samples, want %d", len(got), len(want))
	}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)
	bad := 0
	for _, n := range names {
		g, ok := got[n]
		if !ok || len(g) != len(want[n]) {
			t.Errorf("%s: no such sample now", n)
			continue
		}
		for i := range g {
			if math.Abs(g[i]-want[n][i]) > 1e-9 && bad < 10 {
				bad++
				t.Errorf("%s: field %d is %v, want %v", n, i, g[i], want[n][i])
			}
		}
	}
}

// rollTuckAt starts a swing from Ready on its feet, and a dodge roll the
// given time into it, and gives the animator after another time into
// the roll. The roll's own tuck is held at its middle (Roll 0.5).
func rollTuckAt(t *testing.T, into, after float64) *Animator {
	t.Helper()
	in := Input{Ground: true, Ready: true}
	a := settled(in)
	if !a.Start(Slash) {
		t.Fatal("the slash does not start")
	}
	a.pass(in, into)
	in.Roll = 0.5
	a.pass(in, after)
	return a
}

// withoutAction is the pose of the body with no action and no fade: the
// body a roll has fully taken over shows. Unlike Under it keeps the
// planted feet.
func withoutAction(a *Animator) Pose {
	c := *a
	c.act, c.fade, c.tucked = nil, fade{}, nil
	return c.Pose()
}

// A dodge roll during an attack takes the whole body within the shipped
// 80 ms: the arms leave the attack and tuck as in a roll with no attack,
// in third and first person. The attack goes on to its end unseen.
func TestARollDuringAnAttackTucksWithin80ms(t *testing.T) {
	if got := Crossfade("slash", FadeRoll); got != 0.08 {
		t.Fatalf("the shipped crossfade from slash into the roll is %v s, want 0.08", got)
	}
	into := Slash.WindUp / 2
	near := func(p, q *Pose) bool {
		return same(append(v1Fields(p), v2Fields(p)...), append(v1Fields(q), v2Fields(q)...), 1e-9)
	}
	half := rollTuckAt(t, into, 0.04)
	if p, u := half.Pose(), half.Under(); near(&p, &u) {
		t.Error("40 ms into the roll the body is fully tucked already: there is no crossfade")
	}
	if p := half.Pose(); math.Abs(p.Arm[Right]-0.9) < 1e-6 {
		t.Error("40 ms into the roll the arm is the ball's already")
	}
	full := rollTuckAt(t, into, 0.08+StrikeFrame)
	p, u := full.Pose(), full.Under()
	if !near(&p, &u) {
		t.Errorf("80 ms into the roll the arm is %v, want the tucked body's %v", p.Arm[Right], u.Arm[Right])
	}
	fp, off := full.FirstPerson()
	c := *full
	c.act, c.fade, c.tucked = nil, fade{}, nil
	ufp, uoff := c.FirstPerson()
	if !near(&fp, &ufp) || off != uoff {
		t.Error("80 ms into the roll the first-person arms are not the tucked body's")
	}
	if act, _, _, _ := full.Acting(); act != Slash || !full.Tucked() {
		t.Errorf("the attack is %v, tucked %v: it should go on, taken over", act, full.Tucked())
	}
	// With no roll the attack is not taken over.
	plain := settled(Input{Ground: true, Ready: true})
	plain.Start(Slash)
	plain.pass(Input{Ground: true, Ready: true}, into+0.09)
	if plain.Tucked() {
		t.Error("an attack with no roll is taken over")
	}
}

// The animator keeps the attack's clock through the roll: its hit moment
// comes when it would, and Tucked then says the roll cancelled it (the
// game lands nothing for it).
func TestARollDuringAnAttackKeepsTheHitMoment(t *testing.T) {
	landsAt := func(roll bool) float64 {
		in := Input{Ground: true, Ready: true}
		a := settled(in)
		a.Start(Slash)
		for k := 0; k < 120; k++ {
			if roll && k == 10 {
				in.Roll = 0.3
			}
			_, _, _, was := a.Acting()
			a.Advance(in, 1.0/120)
			if act, _, _, now := a.Acting(); act != nil && act.Lands(was, now) {
				return now
			}
		}
		return -1
	}
	plain, rolled := landsAt(false), landsAt(true)
	if plain < 0 || rolled != plain {
		t.Errorf("with a roll the hit lands at %v s, without at %v s", rolled, plain)
	}
}

// After the roll the attack stays unseen until it ends: the body does not
// snap back into it, nor into its fade out. The next attack is seen.
func TestAnAttackTheRollTookStaysUnseen(t *testing.T) {
	in := Input{Ground: true, Ready: true}
	a := settled(in)
	a.Start(Slash)
	a.pass(in, 0.05)
	in.Roll = 0.5
	a.pass(in, 0.15)
	in.Roll = 0 // the roll ends; the slash goes on
	a.pass(in, StrikeFrame)
	if act, _, _, _ := a.Acting(); act != Slash {
		t.Fatal("the slash ended with the roll; make the roll shorter")
	}
	if p, u := a.Pose(), withoutAction(a); !same(v1Fields(&p), v1Fields(&u), 1e-9) {
		t.Error("after the roll the slash is seen again")
	}
	for a.act != nil {
		a.Advance(in, StrikeFrame)
	}
	if !a.fade.on {
		t.Fatal("the slash's end has no fade out")
	}
	if p, u := a.Pose(), withoutAction(a); !same(v1Fields(&p), v1Fields(&u), 1e-9) {
		t.Error("the slash's fade out shows it again")
	}
	if !a.Start(Slash) {
		t.Fatal("the next slash does not start")
	}
	a.pass(in, Slash.HitTime())
	if p, u := a.Pose(), withoutAction(a); same(v1Fields(&p), v1Fields(&u), 1e-9) || a.Tucked() {
		t.Error("the next slash is not seen")
	}
}

// An action still counts as playing when it ends during the first frame
// of a roll. Its ordinary fade must not remain visible past the roll's
// 80 ms takeover.
func TestARollTakesAnActionEndingInItsFirstFrame(t *testing.T) {
	in := Input{Ground: true, Ready: true}
	swing := swingClip(t) // it ends away from Ready: its fade shows
	a := settled(in)
	a.Start(swing)
	a.pass(in, swing.Length()-StrikeFrame/2)
	if act, _, _, _ := a.Acting(); act != swing {
		t.Fatal("the swing ended before the roll began")
	}
	in.Roll = 0.1              // early in the roll: the ball does not yet cover the arms
	a.Advance(in, StrikeFrame) // the swing ends in this frame
	a.pass(in, 0.08)
	if p, u := a.Pose(), withoutAction(a); !same(v1Fields(&p), v1Fields(&u), 1e-9) {
		t.Error("the action's fade remains visible after the roll has taken it over")
	}
}

// The preview of an action over a dodge roll (-motion slash -base dodge)
// starts the roll as the strike starts, for the game's roll time.
func TestThePreviewRollsDuringTheAction(t *testing.T) {
	r := Motions["slash"].OnBase(Motions["roll"])
	from := RollFrom(Slash)
	if from != Slash.WindUp || !(from+RollTime < Slash.Length()) {
		t.Fatalf("the roll is from %v s for %v s, in a slash of %v s", from, RollTime, Slash.Length())
	}
	for _, c := range []struct{ at, roll float64 }{
		{from / 2, 0}, {from + RollTime/2, 0.5}, {from + RollTime + 0.01, 0},
	} {
		if in := r.Loop(c.at); math.Abs(in.Roll-c.roll) > 1e-9 {
			t.Errorf("at %v s the roll is %v, want %v", c.at, in.Roll, c.roll)
		}
	}
	var a Animator
	tucked := false
	a.Watch(r, 24, 0.1, func(int, Pose) { tucked = tucked || a.Tucked() })
	if !tucked {
		t.Error("watched over a dodge roll, the slash is never taken over")
	}
	// Thrust ends 380 ms after its strike starts. The roll still has its
	// last 40 ms to play while the action rests before its next playing.
	// Cutting Roll off at the action's end made this shipped preview short.
	r = Motions["thrust"].OnBase(Motions["roll"])
	afterAction := Thrust.Length() + 0.02
	if want := (afterAction - RollFrom(Thrust)) / RollTime; math.Abs(r.Loop(afterAction).Roll-want) > 1e-9 {
		t.Errorf("after thrust ends the roll is %v, want %v through its full 420 ms", r.Loop(afterAction).Roll, want)
	}
}
