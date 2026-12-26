package creature

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// farthest gives the most any bone is turned between two stances, in
// radians.
func farthest(a, b rig.Stance) (most float64) {
	for i := range a {
		for _, axis := range []rig.Axis{rig.Pitch, rig.Yaw, rig.Tilt} {
			most = math.Max(most, math.Abs(angle(a[i], axis)-angle(b[i], axis)))
		}
	}
	return most
}

func angle(ts rig.Turns, axis rig.Axis) (sum float64) {
	for _, t := range ts {
		if t.Axis == axis {
			sum += t.Angle
		}
	}
	return sum
}

// Every creature with a hurt clip flinches: the body is thrown well off
// what it did within 0.1 s, and is back on it when the flinch ends.
func TestAFlinchIsShortAndLeavesTheBodyAsItWas(t *testing.T) {
	n := 0
	for _, k := range Kinds {
		if k.HurtClip() == nil {
			continue
		}
		n++
		a := Animator{Kind: k}
		a.Settle(Motions["walk"])
		was, high := a.Stance(nil)
		swell := a.Squash() // one with a life of its own breathes
		most := 0.0
		for at := 0.0; at < 0.1; at += 0.005 {
			a.FlinchAt(at)
			s, _ := a.Stance(nil)
			most = math.Max(most, farthest(was, s))
			if a.Shift() != 0 || a.Side() != 0 {
				t.Fatalf("%s: a flinch carries it %v, %v", k.Folder, a.Shift(), a.Side())
			}
		}
		if most < 5*math.Pi/180 {
			t.Errorf("%s: a flinch turns no bone more than %.1f degrees", k.Folder, most*180/math.Pi)
		}
		a.FlinchAt(math.Nextafter(FlinchTime, 0))
		s, lift := a.Stance(nil)
		if by := farthest(was, s); by > 1e-6 || math.Abs(lift-high) > 1e-6 || math.Abs(a.Squash()-swell) > 1e-6 {
			t.Errorf("%s: at the end of its flinch it is still %v off", k.Folder, by)
		}
		a.FlinchAt(FlinchTime)
		if s, _ := a.Stance(nil); farthest(was, s) != 0 {
			t.Errorf("%s: it flinches after its flinch", k.Folder)
		}
	}
	if n < 16 {
		t.Errorf("%d creatures flinch, want the 16 with a hurt clip", n)
	}
}

// A flinch is added to what the body does: an attack's pose under it stays.
func TestAFlinchLiesOverAnAttack(t *testing.T) {
	k := Named("goblin_scavenger")
	a := Animator{Kind: k}
	a.PlayAttackAt(k.Attack, k.Attack.WindUp+0.05, 0)
	was, _ := a.Stance(nil)
	stand := Animator{Kind: k}
	rest, _ := stand.Stance(nil)
	a.FlinchAt(0.05)
	stand.FlinchAt(0.05)
	hit, _ := a.Stance(nil)
	alone, _ := stand.Stance(nil)
	for i := range hit {
		for _, axis := range []rig.Axis{rig.Pitch, rig.Yaw, rig.Tilt} {
			by, want := angle(hit[i], axis)-angle(was[i], axis), angle(alone[i], axis)-angle(rest[i], axis)
			if math.Abs(by-want) > 1e-9 {
				t.Errorf("%s: the flinch adds %v over an attack and %v standing", k.Rig.Bones[i].Name, by, want)
			}
		}
	}
}

// At and after the end of its death clip a creature lies as the last key
// has it, and does not stand up again.
func TestTheFallenLieAsTheLastKeyHasIt(t *testing.T) {
	for _, k := range Kinds {
		c := k.DeathClip()
		if c == nil {
			continue
		}
		a := Animator{Kind: k}
		a.Settle(Motions["walk"])
		stood, _ := a.Stance(nil)
		vals := make([]float64, len(k.Joints))
		for i, v := range c.Keys[len(c.Keys)-1].vals {
			vals[i] = v
		}
		for _, after := range []float64{c.Length(), c.Length() + 0.1, 60} {
			a.DieAt(after)
			s, lift := a.Stance(nil)
			if farthest(stood, s) < 0.2 && math.Abs(a.Squash()-1) < 0.1 {
				t.Errorf("%s: %v s after its defeat it stands", k.Folder, after)
			}
			for i, j := range k.Joints {
				if j.Move == 0 && math.Abs(angle(s[j.Bone], j.Axis)-vals[i]) > 1e-9 {
					t.Errorf("%s: %v s after its defeat %s is %v, and its last key has %v", k.Folder, after, j.Name, angle(s[j.Bone], j.Axis), vals[i])
				}
				if j.Move == MoveUp && math.Abs(lift-k.Stand-vals[i]) > 1e-9 {
					t.Errorf("%s: it lies at %v", k.Folder, lift-k.Stand)
				}
			}
		}
	}
}

// A creature with neither clip does as it did.
func TestACreatureWithNoClipsToReactWith(t *testing.T) {
	a := Animator{Kind: Sproutling}
	a.Settle(Motions["walk"])
	was, high := a.Stance(nil)
	a.FlinchAt(0.05)
	a.DieAt(0.5)
	if s, lift := a.Stance(nil); farthest(was, s) != 0 || lift != high || a.Squash() != 1 {
		t.Error("a sproutling, which has no clip for it, reacts")
	}
	var none *Kind
	if none.HurtClip() != nil || none.DeathClip() != nil || none.LookOf(true, 0, 1) != "" {
		t.Error("no kind has a clip or a look")
	}
}

func TestWhichLookACreatureWears(t *testing.T) {
	both := &Kind{Looks: map[string]Look{DamagedLook: {}, StaggeredLook: {}}}
	hurt := &Kind{Looks: map[string]Look{DamagedLook: {}}}
	for _, c := range []struct {
		k            *Kind
		staggered    bool
		health, most int
		want         string
	}{
		{both, false, 100, 100, ""},
		{both, false, 50, 100, ""}, // at half it is not below it
		{both, false, 49, 100, DamagedLook},
		{both, false, 0, 100, DamagedLook},
		{both, true, 100, 100, StaggeredLook},
		{both, true, 10, 100, StaggeredLook},
		{hurt, true, 100, 100, ""}, // a look it does not have
		{hurt, true, 10, 100, DamagedLook},
		{&Kind{}, true, 1, 100, ""},
	} {
		if got := c.k.LookOf(c.staggered, c.health, c.most); got != c.want {
			t.Errorf("staggered %v at %d of %d: look %q, want %q", c.staggered, c.health, c.most, got, c.want)
		}
	}
}
