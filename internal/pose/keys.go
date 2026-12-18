package pose

import (
	"fmt"
	"math"
)

// Keys: an action's poses at chosen moments. Between two keys each joint
// moves from its value in the first to its value in the second, with the
// first key's easing; the fists and the chest turn as one turn (blend.go). A key that does not set a joint leaves it to the
// movement under the action, so an action starts from and goes back to
// whatever the body was doing. See docs/animation.md.

// Ease is how a joint moves from one key to the next.
type Ease uint8

const (
	InOut  Ease = iota // slow at both ends: the game's easing
	Linear             // at one speed
	In                 // slow at the start
	Out                // slow at the end
	Hold               // stays until the next key, then jumps
	// Curve follows the key's own curve: a cubic bezier from (0, 0) to
	// (1, 1) with two handles, as design draws it (#202). Only a person's
	// clips have it.
	Curve
)

// eases are the names of the easings, as a clip file writes them.
var eases = [...]string{InOut: "in-out", Linear: "linear", In: "in", Out: "out", Hold: "hold", Curve: "curve"}

// DefaultCurve is the handles a key's curve starts with: slow at both
// ends, near the in-out easing.
var DefaultCurve = [4]float64{0.42, 0, 0.58, 1}

func (e Ease) String() string {
	if int(e) < len(eases) {
		return eases[e]
	}
	return "unknown"
}

// easeNamed gives an easing by its name.
func easeNamed(name string) (Ease, bool) {
	for i, n := range eases {
		if n == name {
			return Ease(i), true
		}
	}
	return 0, false
}

// EaseNamed gives an easing by the name a clip file writes, for code
// outside the package such as a creature's clips: every easing but Curve,
// which needs a person's key to hold its handles.
func EaseNamed(name string) (Ease, bool) {
	e, ok := easeNamed(name)
	return e, ok && e != Curve
}

// KeyEaseNamed gives a person's key's easing by the name a clip file
// writes: every easing, Curve too.
func KeyEaseNamed(name string) (Ease, bool) { return easeNamed(name) }

// EaseNames are the names of the easings EaseNamed takes, in order.
func EaseNames() []string { return eases[:Curve] }

// share gives how far a joint has moved from one key toward the next, a
// share x of the time between them.
func (e Ease) share(x float64) float64 {
	x = clamp(x, 0, 1)
	switch e {
	case Linear:
		return x
	case In:
		return x * x
	case Out:
		return 1 - (1-x)*(1-x)
	case Hold:
		return 0
	case Curve:
		return bezier(DefaultCurve, x)
	}
	return ease(x)
}

// bezier gives the height of a cubic bezier from (0, 0) to (1, 1), with
// handles (x1, y1) and (x2, y2), where it is a share x of the way along.
// With x1 and x2 from 0 to 1 there is one height for each x.
func bezier(h [4]float64, x float64) float64 {
	x = clamp(x, 0, 1)
	if x == 0 || x == 1 {
		return x
	}
	at := func(t, a, b float64) float64 { // one coordinate at t
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	// The t whose x is x: Newton's steps, and halving if they stray.
	lo, hi, t := 0.0, 1.0, x
	for range 40 {
		got := at(t, h[0], h[2]) - x
		if math.Abs(got) < 1e-12 {
			break
		}
		if got > 0 {
			hi = t
		} else {
			lo = t
		}
		u := 1 - t
		slope := 3*u*u*h[0] + 6*u*t*(h[2]-h[0]) + 3*t*t*(1-h[2])
		if next := t - got/slope; slope > 1e-9 && next > lo && next < hi {
			t = next
		} else {
			t = (lo + hi) / 2
		}
	}
	return at(t, h[1], h[3])
}

// CurveAt is bezier for code outside the package: the clip editor's graph.
func CurveAt(handles [4]float64, x float64) float64 { return bezier(handles, x) }

// Share is share for code outside the package, such as a creature's keys:
// how far a value has moved from one key toward the next, a share x of
// the time between them.
func (e Ease) Share(x float64) float64 { return e.share(x) }

// Key is the body at one moment of an action.
type Key struct {
	At   float64 // seconds from the start of the action
	Name string  // what the design calls this moment, if anything
	Ease Ease    // how the joints move from here to the next key
	// Handles are the curve's two handles, x1, y1, x2, y2, when Ease is
	// Curve.
	Handles [4]float64
	vals    [jointCount]float64
	has     [jointCount]bool
	// The first-person block's keys only: the arms' placement in the view.
	place    [2][placeCount]float64
	placeHas [2][placeCount]bool
}

// Value gives a joint the key sets, in degrees or blocks, by its place in
// Joints. ok is false when the key leaves the joint to the movement.
func (k *Key) Value(joint int) (v float64, ok bool) {
	if joint < 0 || joint >= jointCount || !k.has[joint] {
		return 0, false
	}
	return Joints[joint].FromInner(k.vals[joint]), true
}

// Set makes the key set a joint to a value in degrees or blocks. A value
// that is not a number is not set. It is not kept to the joint's range:
// what may be set depends on the clip's layer (see Joint.Range), so the
// clip's own checks keep it.
func (k *Key) Set(joint int, v float64) {
	if joint < 0 || joint >= jointCount || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	k.vals[joint], k.has[joint] = Joints[joint].ToInner(v), true
}

// Unset leaves a joint to the movement under the action.
func (k *Key) Unset(joint int) {
	if joint >= 0 && joint < jointCount {
		k.has[joint] = false
	}
}

// setsAny reports whether the key sets any of the named joints.
func (k *Key) setsAny(names ...string) bool {
	for _, n := range names {
		if i := JointNamed(n); i >= 0 && k.has[i] {
			return true
		}
	}
	return false
}

// lay lays keys over a pose at a time from the start of the action. full
// is the clip's layer: in an upper layer the legs add to the pose. fp says
// the keys are a first-person block's, where every joint is put in place:
// Lean there replaces the body's lean rather than adding to it (#131), so
// the third-person clip's lean does not tip the first-person arms.
func lay(keys []Key, t float64, p *Pose, full, fp bool) { layFrom(keys, t, t, p, full, fp) }

// layFrom is lay for a clip that a blend has taken since the time since,
// in seconds from its start (#243). A joint that wraps (Joint.Wraps), keyed
// through half a turn after since, goes on past it: +180 held, then -180,
// is laid as +180 and on to +181, not back to -180. A blend from since
// on then turns the same way all through, and never back the long way.
// With since at t it is lay: the keys as written.
func layFrom(keys []Key, t, since float64, p *Pose, full, fp bool) {
	if len(keys) < 2 || t < keys[0].At || t >= keys[len(keys)-1].At {
		return
	}
	i := 0
	for i+2 < len(keys) && t >= keys[i+1].At {
		i++
	}
	from, to := &keys[i], &keys[i+1]
	k := from.share((t - from.At) / (to.At - from.At))
	under := *p
	at := func(key *Key, j int) float64 {
		joint := &Joints[j]
		base := *joint.Field(&under)
		switch {
		case !key.has[j]:
			return base
		case joint.adds(full) && !fp:
			return base + key.vals[j]
		}
		return key.vals[j]
	}
	for j := range Joints {
		if (!from.has[j] && !to.has[j]) || groupOf[j] != nil {
			continue
		}
		a, b := at(from, j), at(to, j)
		v := a + (b-a)*k
		if Joints[j].Wraps && since < t {
			v += wrapsAfter(keys, j, since, i)
		}
		*Joints[j].Field(p) = v
	}
	// A turn group goes from one key's turn to the next as one turn, the
	// joints a key leaves out at the movement's values (blend.go).
	for _, g := range turnGroups {
		var a, b [3]float64
		set := false
		for i, j := range g.joint {
			set = set || from.has[j] || to.has[j]
			a[i], b[i] = at(from, j), at(to, j)
		}
		if set {
			g.put(p, g.blend(a, b, k))
		}
	}
}

// layKey lays one key's exact pose over p. It is used for a clip held at
// its end: going to just before the last key is not the same pose when the
// key before it uses Hold easing.
// wrapsAfter gives the turns a wrapping joint is keyed through after the
// time since and up to the start of the keys' part i, in the joint's own
// unit: a whole turn for each wrap (wrapAt). A part of the keys has one
// turn throughout, so a blend over a wrap stays the same way round.
func wrapsAfter(keys []Key, j int, since float64, i int) float64 {
	out := 0.0
	for w := 1; w <= i && w < len(keys); w++ {
		if keys[w].At > since {
			out += wrapAt(keys, j, w)
		}
	}
	return out
}

// wrapAt gives the turn a wrapping joint is keyed through at key w: a key
// held (Hold) at a value, then key w more than half a turn from it, the
// same way round. It is the whole turns between them, in the joint's own
// unit, or 0 at a key that does not wrap.
func wrapAt(keys []Key, j, w int) float64 {
	a, b := &keys[w-1], &keys[w]
	if a.Ease != Hold || !a.has[j] || !b.has[j] {
		return 0
	}
	turn := Joints[j].ToInner(360) - Joints[j].ToInner(0)
	d := a.vals[j] - b.vals[j]
	if math.Abs(d) <= turn/2 {
		return 0
	}
	return turn * math.Round(d/turn)
}

func layKey(k *Key, p *Pose, full, fp bool) {
	under := *p
	for j := range Joints {
		if !k.has[j] {
			continue
		}
		joint := &Joints[j]
		v := k.vals[j]
		if joint.adds(full) && !fp {
			v += *joint.Field(&under)
		}
		*joint.Field(p) = v
	}
}

// share is how far a joint has moved from this key toward the next, a
// share x of the time between them: by the key's easing, or its own
// curve.
func (k *Key) share(x float64) float64 {
	if k.Ease == Curve {
		return bezier(k.Handles, x)
	}
	return k.Ease.share(x)
}

// CheckHandles says why a curve's handles may not be used, or nil: x1 and
// x2 are from 0 to 1, so the curve goes on in time, and y1 and y2 from -1
// to 2, so it may overshoot a little.
func CheckHandles(h [4]float64) error {
	for i, v := range h {
		lo, hi := 0.0, 1.0
		if i%2 == 1 {
			lo, hi = -1, 2
		}
		if math.IsNaN(v) || v < lo || v > hi {
			return fmt.Errorf("curve %s is %v: it is from %v to %v", [4]string{"x1", "y1", "x2", "y2"}[i], v, lo, hi)
		}
	}
	return nil
}
