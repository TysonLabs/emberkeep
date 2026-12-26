package pose

import (
	"math"
	"os"
	"strings"
	"testing"
)

var censerActs = []*Action{CenserSwing, Blessing, CenserHug, CenserSpin, CenserBlow, CenserSet, CenserMend, CenserPulse}

// playCenser plays a clip from the censer's rest, a frame at a time, and
// calls see after each frame.
func playCenser(act *Action, in Input, dt float64, see func(t float64, p Pose)) {
	var a Animator
	for range 90 {
		a.Advance(in, 1.0/60)
	}
	a.Start(act)
	for t := dt; t < act.Length()+1; t += dt {
		a.Advance(in, dt)
		see(t, a.Pose())
	}
}

// Every link keeps its length, whatever the lantern does, at any frame
// rate, and nothing goes under the ground.
func TestTheChainHoldsTogether(t *testing.T) {
	for _, act := range censerActs {
		for _, in := range []Input{censerStanding, censerRunning} {
			for _, dt := range []float64{1.0 / 144, 1.0 / 60, 1.0 / 20} {
				playCenser(act, in, dt, func(at float64, p Pose) {
					c := p.Chain
					if !c.On {
						t.Fatalf("%s: no chain", act.Name)
					}
					for i := 1; i < chainPoints; i++ {
						far := ChainLink
						if i == ChainBottom {
							far = ChainLantern
						}
						if d := distance(c.At[i-1], c.At[i]); math.Abs(d-far) > 0.06 {
							t.Errorf("%s at %.3f s (dt %.4f, forward %v): link %d is %.3f long, want %.3f", act.Name, at, dt, in.Forward, i, d, far)
						}
						if c.At[i][1] < -0.03 {
							t.Errorf("%s at %.3f s: point %d is %.3f under the ground", act.Name, at, i, -c.At[i][1])
						}
					}
				})
			}
		}
	}
}

// The lantern hangs still at rest, trails a swing, and is quiet again.
func TestTheLanternHangsAndIsLate(t *testing.T) {
	var a Animator
	for range 240 {
		a.Advance(censerStanding, 1.0/60)
	}
	c := a.Pose().Chain
	if d := math.Hypot(c.At[ChainBottom][0]-c.At[0][0], c.At[ChainBottom][2]-c.At[0][2]); d > 0.2 {
		t.Errorf("at rest the lantern hangs %.2f blocks aside of the hand", d)
	}
	behind, ahead := 0.0, 0.0
	playCenser(CenserSwing, censerStanding, 1.0/120, func(at float64, p Pose) {
		d := p.Chain.At[ChainBottom][0] - p.Chain.At[0][0]
		if at < 0.28 {
			behind = math.Min(behind, d)
		} else if at < 0.45 {
			ahead = math.Max(ahead, d)
		}
	})
	if behind > -0.7 || ahead < 0.9 {
		t.Errorf("the swing takes the lantern from %.2f to %.2f blocks ahead of the hand", behind, ahead)
	}
}

// Rekindle sets the lantern down: at its hit it stands upright on the
// ground, let go, with the chain slack beside it; then the fist has it
// again. On the run it stays in the hand.
func TestRekindleStandsTheLanternDown(t *testing.T) {
	last := Chain{}
	playCenser(CenserSet, censerStanding, 1.0/120, func(at float64, p Pose) {
		c := p.Chain
		last = c
		if at < CenserSet.HitTime() || at > CenserSet.HitTime()+0.1 {
			return
		}
		b, r := c.At[ChainBottom], c.At[ChainRing]
		if c.Held != 0 || c.Stood != 1 || b[1] > 0.03 || r[1]-b[1] < ChainLantern-0.02 {
			t.Errorf("at %.3f s: held %v, stood %v, underside %v, ring %v", at, c.Held, c.Stood, b, r)
		}
		if c.At[0][1] > r[1]+0.2 {
			t.Errorf("at %.3f s the chain stands up by itself: %v over %v", at, c.At[0], r)
		}
	})
	if last.Held != 1 || last.Stood != 0 {
		t.Errorf("after it: held %v, stood %v", last.Held, last.Stood)
	}
	playCenser(CenserSet, censerRunning, 1.0/60, func(at float64, p Pose) {
		if p.Chain.Held != 1 {
			t.Fatalf("on the run the hand lets go at %.3f s", at)
		}
	})
}

// A body on its own legs touches the ground, neither over it nor in it.
func TestTheCensersClipsStandOnTheGround(t *testing.T) {
	for _, act := range censerActs {
		playCenser(act, censerStanding, 1.0/120, func(at float64, p Pose) {
			if at < groundIn || at > act.Length()-groundIn {
				return
			}
			if gap := p.Hips - p.standing(); math.Abs(gap) > 0.01 {
				t.Errorf("%s at %.3f s is %.3f over the ground", act.Name, at, gap)
			}
		})
	}
}

// The skills keep the timings of the clips they played before (#478).
func TestTheCensersTimingsAreAsTheyWere(t *testing.T) {
	want := map[*Action][4]float64{
		CenserSwing: {.300, .130, .380, .330}, CenserBlow: {.300, .130, .380, .330},
		Blessing: {.350, .160, .400, .446}, CenserHug: {.350, .160, .400, .446},
		CenserSpin: {.350, .160, .400, .446}, CenserSet: {.350, .160, .400, .446},
		CenserMend: {.160, .090, .400, .200}, CenserPulse: {.210, .120, .570, .250}, // #606
	}
	for a, w := range want {
		if got := [4]float64{a.WindUp, a.Strike, a.Recover, a.Hit}; got != w {
			t.Errorf("%s: %v, want %v", a.Name, got, w)
		}
	}
}

// The chain block reads back as it was written, and a wrong one is
// refused with a message.
func TestTheChainBlockReadsAndWrites(t *testing.T) {
	for _, a := range censerActs {
		name := "../../data/animation/" + a.Name + ".json"
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if os.Getenv("REWRITE_CENSER") != "" {
			if err := os.WriteFile(name, WriteClip(a), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if string(WriteClip(a)) != string(b) {
			t.Errorf("%s is not as WriteClip writes it", name)
		}
		if len(a.Chain) < 2 {
			t.Errorf("%s has no chain block", name)
		}
	}
	good := string(WriteClip(CenserSet))
	for _, c := range [][3]string{
		{`"pull": 0,`, `"pull": 2,`, "pull is 2"},
		{`"free": true`, `"loose": true`, "loose"},
		{`"chain": {
    "keys": [
      {"ms": 0`, `"chain": {
    "keys": [
      {"ms": 5`, "the first is at 0"},
	} {
		bad := strings.Replace(good, c[0], c[1], 1)
		if bad == good {
			t.Fatalf("%q is not in the clip", c[0])
		}
		if _, err := ReadClip("censer-set.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: %v", c[1], err)
		}
	}
}

// Another weapon's body carries no chain.
func TestOnlyTheCenserHasAChain(t *testing.T) {
	var a Animator
	a.Advance(censerStanding, 0.1)
	a.Advance(staffStanding, 0.1)
	if a.Pose().Chain.On {
		t.Error("the staff has a chain")
	}
}

func BenchmarkCenserAdvance(b *testing.B) {
	var a Animator
	for b.Loop() {
		a.Advance(censerRunning, 1.0/60)
	}
}

// The editor does not end a clip before its chain block's last key: the
// file it writes would not be read back.
func TestAClipEndsAfterItsChain(t *testing.T) {
	a := &Action{Name: "censer-hug", WindUp: 0.3, Strike: 0.1, Recover: 0.4, Hit: 0.35,
		Keys:  []Key{{At: 0}, {At: 0.8}},
		Chain: []ChainKey{{At: 0, Up: -90}, {At: 0.6, Up: -90}}}
	if err := a.EndAt(0.5); err == nil || a.Length() != 0.8 {
		t.Errorf("the clip ends at %v s, before its chain's last key (%v)", a.Length(), err)
	}
	if err := a.EndAt(0.7); err != nil {
		t.Error(err)
	}
}

// A clip snapshot is also used for versions and the playground's compare,
// undo and redo. It keeps the chain block and shares none of its keys.
func TestAClipStateKeepsItsChain(t *testing.T) {
	a := &Action{Chain: []ChainKey{{At: 0, Up: -90}, {At: 0.4, Turn: 180, Pull: 1}}}
	s := a.State()
	a.Chain[1].Turn = 90
	if s.Chain[1].Turn != 180 {
		t.Fatal("the snapshot shares its chain keys with the action")
	}
	a.Chain = nil
	a.SetState(s)
	if len(a.Chain) != 2 || a.Chain[1].Turn != 180 {
		t.Fatalf("the restored chain is %+v", a.Chain)
	}
	s.Chain[1].Turn = 45
	if a.Chain[1].Turn != 180 {
		t.Fatal("the restored action shares its chain keys with the snapshot")
	}
}
