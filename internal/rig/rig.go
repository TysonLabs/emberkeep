// Package rig is a skeleton: bones in a tree, each turning about the joint
// that joins it to its parent. Given how far each bone is turned, it works
// out where every bone is. It knows nothing about people: a body with two
// legs, four, or none is a different list of bones.
//
// It does no drawing. The client uses it to place the parts of a body, and
// a server can use it to find where a hand or a blade is.
//
// Lengths are in blocks. A body faces +X, up is +Y, and its right is +Z.
package rig

import (
	"fmt"
	"math"
)

// Axis is a way a bone can turn about its joint.
type Axis uint8

const (
	None  Axis = iota
	Pitch      // what points forwards lifts (positive) or drops
	Tilt       // the top tips to the right (positive) or the left
	Yaw        // it turns to the right (positive) or the left
)

// Turn is a turn about one axis, in radians.
type Turn struct {
	Axis  Axis
	Angle float64
}

// Turns are the turns of one bone, made in order: the second is about the
// axis as the first has left it.
type Turns [3]Turn

// Stance is how far every bone of a rig is turned, in the order of its
// bones.
type Stance []Turns

// Bone is one bone. Its joint is at At, measured in the frame of its
// parent: from the parent's joint, along the parent's axes.
type Bone struct {
	Name   string
	Parent int // the place of its parent in the rig, or -1 for the root
	At     [3]float64
	// Rest is how far the bone is pitched when nothing turns it, in
	// radians: a club's head hangs below the hand. Its turns come on top.
	Rest float64
}

// Rig is a skeleton. A bone comes after its parent in Bones.
type Rig struct {
	Bones []Bone
	named map[string]int
}

// New makes a rig from bones, and checks them: each bone has a name of its
// own, and comes after its parent.
func New(bones []Bone) (*Rig, error) {
	r := &Rig{Bones: bones, named: make(map[string]int, len(bones))}
	if len(bones) == 0 {
		return nil, fmt.Errorf("a rig needs at least one bone")
	}
	for i, b := range bones {
		if b.Name == "" {
			return nil, fmt.Errorf("bone %d has no name", i)
		}
		if _, twice := r.named[b.Name]; twice {
			return nil, fmt.Errorf("two bones are called %q", b.Name)
		}
		if b.Parent < -1 || b.Parent >= i {
			return nil, fmt.Errorf("bone %q must come after its parent", b.Name)
		}
		if math.IsNaN(b.Rest) || math.IsInf(b.Rest, 0) {
			return nil, fmt.Errorf("bone %q rests at an angle that is not a number", b.Name)
		}
		for _, v := range b.At {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("bone %q is at a place that is not a number", b.Name)
			}
		}
		r.named[b.Name] = i
	}
	return r, nil
}

// Find gives the place of a bone by its name.
func (r *Rig) Find(name string) (int, bool) {
	i, ok := r.named[name]
	return i, ok
}

// Mat moves a point from one frame to another: it turns it and then
// shifts it. The first nine numbers are the turn, by rows; the last three
// are the shift.
type Mat [12]float64

// Identity leaves a point where it is.
var Identity = Mat{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0}

// Shift moves a point by a distance.
func Shift(x, y, z float64) Mat { return Mat{1, 0, 0, 0, 1, 0, 0, 0, 1, x, y, z} }

// Scaled stretches a point away from the origin: by x along X, y along Y
// and z along Z. A creature that squashes is scaled about the ground: a
// y below 1 is shorter.
func Scaled(x, y, z float64) Mat { return Mat{x, 0, 0, 0, y, 0, 0, 0, z, 0, 0, 0} }

// Turned turns a point about an axis through the origin.
func Turned(t Turn) Mat {
	s, c := math.Sincos(t.Angle)
	switch t.Axis {
	case Pitch: // about +Z: +X goes towards +Y
		return Mat{c, -s, 0, s, c, 0, 0, 0, 1}
	case Tilt: // about +X: +Y goes towards +Z
		return Mat{1, 0, 0, 0, c, -s, 0, s, c}
	case Yaw: // about +Y, the other way: +X goes towards +Z
		return Mat{c, 0, -s, 0, 1, 0, s, 0, c}
	}
	return Identity
}

// Then gives the move that does b first and then a: a point in b's frame
// is taken to a's parent frame.
func (a Mat) Then(b Mat) Mat {
	var m Mat
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			m[r*3+c] = a[r*3]*b[c] + a[r*3+1]*b[3+c] + a[r*3+2]*b[6+c]
		}
		m[9+r] = a[r*3]*b[9] + a[r*3+1]*b[10] + a[r*3+2]*b[11] + a[9+r]
	}
	return m
}

// Apply moves a point.
func (a Mat) Apply(p [3]float64) [3]float64 {
	return [3]float64{
		a[0]*p[0] + a[1]*p[1] + a[2]*p[2] + a[9],
		a[3]*p[0] + a[4]*p[1] + a[5]*p[2] + a[10],
		a[6]*p[0] + a[7]*p[1] + a[8]*p[2] + a[11],
	}
}

// Origin is where the frame's own origin ends up.
func (a Mat) Origin() [3]float64 { return [3]float64{a[9], a[10], a[11]} }

// Place works out where every bone is. root is where the rig's own frame
// is. The frame of each bone is written to out, which is made longer if it
// is too short, and given back. A stance shorter than the rig leaves the
// rest of the bones unturned.
func (r *Rig) Place(s Stance, root Mat, out []Mat) []Mat {
	if cap(out) < len(r.Bones) {
		out = make([]Mat, len(r.Bones))
	}
	out = out[:len(r.Bones)]
	for i, b := range r.Bones {
		m := root
		if b.Parent >= 0 {
			m = out[b.Parent]
		}
		if b.At != ([3]float64{}) {
			m = m.Then(Shift(b.At[0], b.At[1], b.At[2]))
		}
		if b.Rest != 0 {
			m = m.Then(Turned(Turn{Pitch, b.Rest}))
		}
		if i < len(s) {
			for _, t := range s[i] {
				if t.Axis != None && t.Angle != 0 {
					m = m.Then(Turned(t))
				}
			}
		}
		out[i] = m
	}
	return out
}
