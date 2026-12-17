package creature

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

const deg = math.Pi / 180

// sampled gives a kind's pose t seconds into its attack.
func sampled(k *Kind, t float64) (rig.Stance, float64, float64) {
	return k.Keys.sample(t, make(rig.Stance, len(k.Rig.Bones)))
}

func turnOf(s rig.Stance, bone int, axis rig.Axis) float64 {
	return s[bone][axisPlace(axis)].Angle
}

// The hit lands when the ground is full: a key is exactly at the attack's
// WindUp, and the timeline the playground shows puts its hit there too.
func TestTheHitKeyIsAtTheWindUp(t *testing.T) {
	for _, k := range Kinds {
		at := k.Attack
		hit := -1
		for i, key := range k.Keys.List {
			if key.At == at.WindUp {
				hit = i
			}
		}
		if hit < 0 || k.Act.HitTime() != at.WindUp || k.Keys.List[len(k.Keys.List)-1].At != at.RecoverEnd {
			t.Errorf("%s: the hit key is %d, the timeline hits at %v, and the keys end at %v", k.Name, hit, k.Act.HitTime(), k.Keys.List[len(k.Keys.List)-1].At)
			continue
		}
		// At the hit the pose is the hit key's, with nothing of the next.
		s, height, _ := sampled(k, at.WindUp)
		for _, set := range k.Keys.List[hit].Turns {
			if got := turnOf(s, set.Bone, set.Axis); math.Abs(got-set.Angle*deg) > 1e-12 {
				t.Errorf("%s at the hit: bone %d is turned %v, want %v", k.Name, set.Bone, got, set.Angle*deg)
			}
		}
		if height != k.Keys.List[hit].Height {
			t.Errorf("%s at the hit: height %v", k.Name, height)
		}
		// The travel of the hound reaches 4 blocks at the hit, and a leap
		// lands on the middle of its circle.
		if f := at.Forward(at.WindUp, 5); at.Leap && f != 5 || !at.Leap && f != 4 {
			t.Errorf("%s at the hit is %v blocks along", k.Name, f)
		}
	}
}

func TestTheKeysAreTheDesigns(t *testing.T) {
	s, height, _ := sampled(Cinderhound, 0.2)
	if math.Abs(turnOf(s, HoundBody, rig.Pitch)-16*deg) > 1e-12 || math.Abs(turnOf(s, HoundHindLowerL, rig.Pitch)-60*deg) > 1e-12 || height != 1.16 {
		t.Errorf("the hound's crouch: body %v, hind leg %v, height %v", turnOf(s, HoundBody, rig.Pitch), turnOf(s, HoundHindLowerL, rig.Pitch), height)
	}
	// A splayed leg tilts out to its own side.
	s, _, _ = sampled(Cinderhound, 1.0)
	if !(turnOf(s, HoundForeUpperR, rig.Tilt) > 0 && turnOf(s, HoundForeUpperL, rig.Tilt) < 0) || math.Abs(turnOf(s, HoundHead, rig.Yaw)-10*deg) > 1e-12 {
		t.Error("the skid's legs do not splay, or its head does not turn")
	}
	// A bone a key does not name is at rest: the fore paws at 1.3 s.
	s, _, _ = sampled(Cinderhound, 1.3)
	if got := turnOf(s, HoundForeLowerR, rig.Pitch); got != Cinderhound.Legs[0].Rest[1] {
		t.Errorf("an unnamed bone is turned %v, and stands at %v", got, Cinderhound.Legs[0].Rest[1])
	}
	// The sproutling squashes, stretches as it leaps, and squashes as it lands.
	for _, c := range []struct{ at, squash, height float64 }{{0, 1, 0.25}, {0.6, 0.58, 0.25}, {0.7, 1.25, 0.45}, {0.85, 1.05, 1.9}, {1.0, 0.62, 0.25}, {2.7, 1, 0.25}} {
		s, height, squash := sampled(Sproutling, c.at)
		if squash != c.squash || height != c.height {
			t.Errorf("the sproutling at %v s: squash %v and height %v, want %v and %v", c.at, squash, height, c.squash, c.height)
		}
		if c.at == 0.85 && math.Abs(turnOf(s, SproutRoot, rig.Pitch)+20*deg) > 1e-12 {
			t.Errorf("at the top of the leap the whole body is pitched %v", turnOf(s, SproutRoot, rig.Pitch))
		}
	}
	// The open wobble rocks the whole body about 22 degrees each way.
	s, _, _ = sampled(Sproutling, 1.15)
	r, _, _ := sampled(Sproutling, 1.45)
	if math.Abs(turnOf(s, SproutRoot, rig.Tilt)-22*deg) > 1e-12 || math.Abs(turnOf(r, SproutRoot, rig.Tilt)+22*deg) > 1e-12 {
		t.Error("the sproutling does not wobble")
	}
}

// Between two keys a value moves with the first key's easing, and stays
// between the two.
func TestKeysEaseBetween(t *testing.T) {
	ks := Cinderhound.Keys
	a, b := ks.List[1], ks.List[2] // in-out, from 16 to 22 degrees of body pitch
	mid := (a.At + b.At) / 2
	s, height, _ := sampled(Cinderhound, mid)
	want := 16 + 6*pose.InOut.Share(0.5)
	if got := turnOf(s, HoundBody, rig.Pitch) / deg; math.Abs(got-want) > 1e-9 {
		t.Errorf("half way the body is pitched %v degrees, want %v", got, want)
	}
	if !(height < a.Height && height > b.Height) {
		t.Errorf("half way the height is %v", height)
	}
	// The out easing from the stand moves fast at first.
	s, _, _ = sampled(Cinderhound, 0.05)
	if got := turnOf(s, HoundBody, rig.Pitch) / deg; !(got > 16*0.25) {
		t.Errorf("a quarter of the way into the crouch the body is pitched only %v degrees", got)
	}
}

// The attack starts and ends in the pose the creature stands in, so it
// does not jump into it or out of it.
func TestKeysStartAndEndStanding(t *testing.T) {
	for _, k := range Kinds {
		for _, at := range []float64{0, k.Attack.RecoverEnd} {
			s, height, squash := sampled(k, at)
			want := rest(k)
			for bone := range s {
				for p := range axes {
					if math.Abs(s[bone][p].Angle-want[3*bone+p]) > 1e-12 {
						t.Errorf("%s at %v s: bone %d is turned %v, and stands at %v", k.Name, at, bone, s[bone][p].Angle, want[3*bone+p])
					}
				}
			}
			if math.Abs(height-k.Keys.Rest) > 0.001 || squash != 1 {
				t.Errorf("%s at %v s: height %v, squash %v", k.Name, at, height, squash)
			}
		}
		a := Animator{Kind: k}
		a.AttackAt(0, 0)
		if _, lift := a.Stance(nil); math.Abs(lift-k.Stand) > 0.001 {
			t.Errorf("%s: at the start of its attack its root is at %v, and it stands at %v", k.Name, lift, k.Stand)
		}
	}
}

func TestCheckFindsWrongKeys(t *testing.T) {
	for name, spoil := range map[string]func(ks *Keys){
		"no rest":        func(ks *Keys) { ks.Rest = 0 },
		"one key":        func(ks *Keys) { ks.List = ks.List[:1] },
		"a late start":   func(ks *Keys) { ks.List[0].At = 0.1 },
		"an early end":   func(ks *Keys) { ks.List = ks.List[:len(ks.List)-1] },
		"out of order":   func(ks *Keys) { ks.List[2].At = ks.List[1].At },
		"no hit key":     func(ks *Keys) { ks.List[4].At = 0.79 },
		"a bone too far": func(ks *Keys) { ks.List[1].Turns = []Set{pitch(HoundBones, 1)} },
		"no axis":        func(ks *Keys) { ks.List[1].Turns = []Set{{Bone: HoundBody}} },
		"not a number":   func(ks *Keys) { ks.List[1].Turns = []Set{pitch(HoundBody, math.NaN())} },
		"a wrong squash": func(ks *Keys) { ks.List[1].Squash = -1 },
	} {
		ks := houndKeys()
		spoil(ks)
		if ks.check(Cinderhound, EmberLunge) == nil {
			t.Errorf("%s: not found", name)
		}
	}
	if err := houndKeys().check(Cinderhound, EmberLunge); err != nil {
		t.Error(err)
	}
}

func TestStarsFadeInAndOut(t *testing.T) {
	for _, c := range []struct{ open, close, want float64 }{
		{-0.01, -1, 0}, {0, -1, 0}, {0.075, -1, 0.5}, {0.15, -1, 1}, {1, -1, 1},
		{1, 0, 1}, {1, 0.1, 0.5}, {1, 0.2, 0}, {1, 5, 0}, {0.05, 0.05, 1.0 / 3},
		{math.NaN(), -1, 0}, {math.Inf(1), -1, 0},
	} {
		if got := StarsShow(c.open, c.close); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("open %v s, closed %v s: the stars show %v, want %v", c.open, c.close, got, c.want)
		}
	}
	// From the attack's own times: none in the wind-up, full while open,
	// gone in the recovery.
	a := Animator{Kind: Cinderhound}
	for _, c := range []struct{ at, want float64 }{{0.5, 0}, {1.5, 1}, {2.3, 0.5}, {2.5, 0}} {
		a.AttackAt(c.at, 0)
		if show, turn := a.Stars(); math.Abs(show-c.want) > 1e-9 || (c.at > EmberLunge.WindUp) != (turn > 0) {
			t.Errorf("at %v s the stars show %v and have turned %v", c.at, show, turn)
		}
	}
}

func TestSquashFollowsTheKeys(t *testing.T) {
	a := Animator{Kind: Sproutling}
	if a.Squash() != 1 {
		t.Error("standing, it is squashed")
	}
	a.AttackAt(0.6, 0)
	if a.Squash() != 0.58 {
		t.Errorf("squashed for the leap it is %v", a.Squash())
	}
}
