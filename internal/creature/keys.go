package creature

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Keys are a creature's attack as poses at chosen moments: the key lists
// of the design (design/animation/creatures/creatures_sparring_v1.md,
// section 5). They are written in code: the clip files are for people's
// joints, and a creature's bones are its own.
//
// Each key is a whole pose, as the design's sheets were drawn: a bone or
// an axis a key does not name is at rest, the way the creature stands.
// Between two keys each value moves with the first key's easing. Times
// are seconds from the start of the wind-up, the clock of the creature's
// Attack. The last key is at the attack's RecoverEnd, so the creature is
// standing again when it may move.
//
// How far the creature's middle travels is not in the keys: it is the
// Attack's Path, which the server moves the creature by.
type Keys struct {
	// Rest is the body height the design's keys stand at, in blocks. A
	// key's Height is drawn as the kind's Stand plus how far it is from
	// Rest, so the keys keep their shape on a model of another height.
	Rest float64
	List []Key

	// Worked out once from List by compile: each key's value for every
	// bone and axis, in radians, rest filled in.
	vals [][]float64
}

// Key is the creature at one moment of its attack.
type Key struct {
	At   float64 // seconds from the start of the wind-up
	Name string  // what the design calls the moment
	Ease pose.Ease
	// Height is how high the rig's root is above the ground, in the
	// design's blocks (see Keys.Rest).
	Height float64
	// Squash is a scale of the whole body up and down, about the ground:
	// below 1 squashed, above 1 stretched. 0 is taken as 1.
	Squash float64
	Turns  []Set
}

// Set is one bone turned about one axis, in degrees, as the design writes
// it.
type Set struct {
	Bone  int
	Axis  rig.Axis
	Angle float64
}

// axes are the axes of a bone's turns, in the order they are made: the
// order the design's renderer used.
var axes = [3]rig.Axis{rig.Pitch, rig.Tilt, rig.Yaw}

func axisPlace(a rig.Axis) int {
	for i, x := range axes {
		if x == a {
			return i
		}
	}
	return -1
}

// rest gives the value of every bone and axis when the creature stands:
// 0, but for the bend a leg stands with.
func rest(k *Kind) []float64 {
	v := make([]float64, 3*len(k.Rig.Bones))
	for _, l := range k.Legs {
		v[3*l.Upper] = l.Rest[0]
		v[3*l.Lower] = l.Rest[1]
	}
	return v
}

// compile works out the value of every bone and axis at each key.
func (ks *Keys) compile(k *Kind) {
	ks.vals = make([][]float64, len(ks.List))
	for i, key := range ks.List {
		v := rest(k)
		for _, s := range key.Turns {
			if p := axisPlace(s.Axis); p >= 0 && s.Bone >= 0 && s.Bone < len(k.Rig.Bones) {
				v[3*s.Bone+p] = s.Angle * math.Pi / 180
			}
		}
		ks.vals[i] = v
	}
}

// check says what is wrong with the keys for a kind and its attack, if
// anything: they start at 0, one is at the hit, the last is at the end
// of the recovery, and each names bones the kind has.
func (ks *Keys) check(k *Kind, a *Attack) error {
	if len(ks.List) < 2 || !(ks.Rest > 0) {
		return fmt.Errorf("creature %q: its attack needs two keys or more, and a rest height", k.Name)
	}
	if ks.List[0].At != 0 || ks.List[len(ks.List)-1].At != a.RecoverEnd {
		return fmt.Errorf("creature %q: its keys must run from 0 to the end of the recovery, %v s", k.Name, a.RecoverEnd)
	}
	hit := false
	for i, key := range ks.List {
		if i > 0 && !(key.At > ks.List[i-1].At) {
			return fmt.Errorf("creature %q: key %d is not after the one before it", k.Name, i+1)
		}
		hit = hit || key.At == a.WindUp
		if !(key.Height >= 0) || !(key.Squash >= 0) || key.Ease > pose.Hold {
			return fmt.Errorf("creature %q: key %d has a wrong height, squash or easing", k.Name, i+1)
		}
		for _, s := range key.Turns {
			if s.Bone < 0 || s.Bone >= len(k.Rig.Bones) || axisPlace(s.Axis) < 0 || math.IsNaN(s.Angle) || math.IsInf(s.Angle, 0) {
				return fmt.Errorf("creature %q: key %d turns a bone it has not got, or by no number", k.Name, i+1)
			}
		}
	}
	if !hit {
		return fmt.Errorf("creature %q: no key is at the hit, %v s", k.Name, a.WindUp)
	}
	return nil
}

// segment gives the key before t, the one after it, and how far between
// them t is, eased: the same key twice at either end.
func (ks *Keys) segment(t float64) (i, j int, share float64) {
	n := len(ks.List)
	if !(t > ks.List[0].At) {
		return 0, 0, 0
	}
	if t >= ks.List[n-1].At {
		return n - 1, n - 1, 0
	}
	for j = 1; j < n && ks.List[j].At <= t; j++ {
	}
	i = j - 1
	a, b := ks.List[i], ks.List[j]
	return i, j, a.Ease.Share((t - a.At) / (b.At - a.At))
}

// sample gives the pose t seconds into the attack: how far each bone is
// turned, written into s, the height of the root in the design's blocks,
// and the squash.
func (ks *Keys) sample(t float64, s rig.Stance) (rig.Stance, float64, float64) {
	i, j, u := ks.segment(t)
	a, b := ks.vals[i], ks.vals[j]
	for bone := range s {
		for p, axis := range axes {
			s[bone][p] = rig.Turn{Axis: axis, Angle: a[3*bone+p] + (b[3*bone+p]-a[3*bone+p])*u}
		}
	}
	ki, kj := ks.List[i], ks.List[j]
	height := ki.Height + (kj.Height-ki.Height)*u
	return s, height, squashOf(ki) + (squashOf(kj)-squashOf(ki))*u
}

func squashOf(k Key) float64 {
	if k.Squash == 0 {
		return 1
	}
	return k.Squash
}

// The open cue: stars over a creature while it is open. The design's
// times (creatures_sparring_v1.md, section 4).
const (
	StarsIn   = 0.150 // the stars fade in over this long, from the start of the open time
	StarsOut  = 0.200 // and out over this long, from its end, as the recovery starts
	StarsTurn = 0.700 // they go once round in this long
)

// StarsShow gives how much the stars show, 0 to 1: sinceOpen seconds after
// the open time began, and sinceClose seconds after it ended, which is
// below zero while it has not.
func StarsShow(sinceOpen, sinceClose float64) float64 {
	if !(sinceOpen >= 0) || math.IsInf(sinceOpen, 0) {
		return 0
	}
	show := math.Min(1, sinceOpen/StarsIn)
	if sinceClose >= 0 {
		show = math.Min(show, 1-sinceClose/StarsOut)
	}
	return clamp(show, 0, 1)
}

// Helpers to write the keys as the design does.

func pitch(bone int, deg float64) Set { return Set{bone, rig.Pitch, deg} }
func tilt(bone int, deg float64) Set  { return Set{bone, rig.Tilt, deg} }
func yaw(bone int, deg float64) Set   { return Set{bone, rig.Yaw, deg} }

// both turns a right bone and its left one alike.
func both(right, left int, deg float64) []Set {
	return []Set{pitch(right, deg), pitch(left, deg)}
}

func turns(parts ...any) []Set {
	var out []Set
	for _, p := range parts {
		switch p := p.(type) {
		case Set:
			out = append(out, p)
		case []Set:
			out = append(out, p...)
		}
	}
	return out
}

// houndKeys are the Ember Lunge, from the design's Cinderhound key list.
// The design's dust, stars and forward columns are not here: the stars
// follow the server's Opened and Closed, and the travel is EmberLunge's
// Path.
func houndKeys() *Keys {
	fu := func(deg float64) []Set { return both(HoundForeUpperR, HoundForeUpperL, deg) }
	fl := func(deg float64) []Set { return both(HoundForeLowerR, HoundForeLowerL, deg) }
	hu := func(deg float64) []Set { return both(HoundHindUpperR, HoundHindUpperL, deg) }
	hl := func(deg float64) []Set { return both(HoundHindLowerR, HoundHindLowerL, deg) }
	return &Keys{Rest: 1.3125, List: []Key{
		{At: 0, Name: "stand, the telegraph appears", Ease: pose.Out, Height: 1.312},
		{At: 0.2, Name: "tell: crouch", Ease: pose.InOut, Height: 1.16, Turns: turns(
			pitch(HoundBody, 16), pitch(HoundHead, -10), pitch(HoundJaw, -14), pitch(HoundTail, 8), pitch(HoundTailTip, 4),
			fu(16), fl(-56), hu(-34), hl(60))},
		{At: 0.55, Name: "crouch held: the lunge starts", Ease: pose.Out, Height: 1.1, Turns: turns(
			pitch(HoundBody, 22), pitch(HoundHead, -14), pitch(HoundJaw, -20), pitch(HoundTail, 10), pitch(HoundTailTip, 5),
			fu(22), fl(-75), hu(-45), hl(80))},
		{At: 0.68, Name: "lunge: in the air", Ease: pose.In, Height: 1.45, Turns: turns(
			pitch(HoundBody, -8), pitch(HoundHead, -5), pitch(HoundJaw, -42), pitch(HoundTail, 15), pitch(HoundTailTip, 8),
			fu(60), fl(-10), hu(-60), hl(20))},
		{At: 0.8, Name: "snap and hit", Ease: pose.Out, Height: 1.1, Turns: turns(
			pitch(HoundBody, 10), pitch(HoundHead, -8), pitch(HoundJaw, -4), pitch(HoundTail, 5),
			fu(40), fl(-20), hu(-50), hl(60))},
		{At: 1.0, Name: "skid: slides, legs splay", Ease: pose.Out, Height: 1.12, Turns: turns(
			pitch(HoundBody, -14), pitch(HoundHead, -22), yaw(HoundHead, 10), pitch(HoundJaw, -22), pitch(HoundTail, -20),
			pitch(HoundForeUpperR, 45), tilt(HoundForeUpperR, 20), pitch(HoundForeUpperL, 45), tilt(HoundForeUpperL, -20),
			fl(-15),
			pitch(HoundHindUpperR, 45), tilt(HoundHindUpperR, 15), pitch(HoundHindUpperL, 45), tilt(HoundHindUpperL, -15),
			hl(25))},
		{At: 1.3, Name: "open: sits back, head down", Ease: pose.Linear, Height: 1.2, Turns: turns(
			pitch(HoundBody, -25), pitch(HoundHead, -15), yaw(HoundHead, -28), pitch(HoundJaw, -30), pitch(HoundTail, -10),
			fu(20), hu(-40), hl(90))},
		{At: 1.65, Name: "open: head shake right", Ease: pose.Linear, Height: 1.2, Turns: turns(
			pitch(HoundBody, -23), pitch(HoundHead, -13), yaw(HoundHead, 28), pitch(HoundJaw, -30), pitch(HoundTail, -10),
			fu(20), hu(-40), hl(90))},
		{At: 2.0, Name: "open: head shake left", Ease: pose.Linear, Height: 1.2, Turns: turns(
			pitch(HoundBody, -25), pitch(HoundHead, -15), yaw(HoundHead, -28), pitch(HoundJaw, -30), pitch(HoundTail, -10),
			fu(20), hu(-40), hl(90))},
		{At: 2.2, Name: "open ends", Ease: pose.InOut, Height: 1.2, Turns: turns(
			pitch(HoundBody, -24), pitch(HoundHead, -13), yaw(HoundHead, 20), pitch(HoundJaw, -30), pitch(HoundTail, -10),
			fu(20), hu(-40), hl(90))},
		{At: 2.4, Name: "recover: rising", Ease: pose.InOut, Height: 1.26, Turns: turns(
			pitch(HoundBody, -10), pitch(HoundHead, -6), pitch(HoundJaw, -10), pitch(HoundTail, -4),
			fu(10), hu(-20), hl(40))},
		{At: 2.6, Name: "stand", Ease: pose.Hold, Height: 1.312},
	}}
}

// sproutKeys are the Seedling Hop, from the design's Sproutling key list.
// As for the hound, the travel is SeedlingHop's Path, stretched to where
// the circle is.
func sproutKeys() *Keys {
	open := func(at float64, name string, sprout, root, squash float64) Key {
		return Key{At: at, Name: name, Ease: pose.InOut, Height: 0.25, Squash: squash,
			Turns: []Set{tilt(SproutSprout, sprout), tilt(SproutRoot, root)}}
	}
	return &Keys{Rest: 0.25, List: []Key{
		{At: 0, Name: "rest, the circle appears", Ease: pose.Out, Height: 0.25, Squash: 1},
		{At: 0.2, Name: "tell: squash", Ease: pose.InOut, Height: 0.25, Squash: 0.72, Turns: []Set{pitch(SproutSprout, -35)}},
		{At: 0.6, Name: "squash held: the leap starts", Ease: pose.Out, Height: 0.25, Squash: 0.58, Turns: []Set{pitch(SproutSprout, -60)}},
		{At: 0.7, Name: "leap: push off, stretched", Ease: pose.Out, Height: 0.45, Squash: 1.25, Turns: turns(
			pitch(SproutSprout, 20), both(SproutFootR, SproutFootL, 30))},
		{At: 0.85, Name: "leap: top of the arc", Ease: pose.In, Height: 1.9, Squash: 1.05, Turns: []Set{
			pitch(SproutSprout, 10), pitch(SproutRoot, -20)}},
		{At: 1.0, Name: "land and hit", Ease: pose.Out, Height: 0.25, Squash: 0.62, Turns: []Set{pitch(SproutSprout, -55)}},
		open(1.15, "open: wobble right", -35.2, 22, 0.92),
		open(1.45, "open: wobble left", 35.2, -22, 0.92),
		open(1.75, "open: wobble right", -32, 20, 0.92),
		open(2.05, "open: wobble left", 32, -20, 0.92),
		open(2.3, "open ends: the wobble settles", -12.8, 8, 0.96),
		{At: 2.5, Name: "recover", Ease: pose.InOut, Height: 0.25, Squash: 1},
		{At: 2.7, Name: "rest", Ease: pose.Hold, Height: 0.25, Squash: 1},
	}}
}
