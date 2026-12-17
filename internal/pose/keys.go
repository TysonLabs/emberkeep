package pose

import "math"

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
)

// eases are the names of the easings, as a clip file writes them.
var eases = [...]string{InOut: "in-out", Linear: "linear", In: "in", Out: "out", Hold: "hold"}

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
// outside the package such as a creature's clips.
func EaseNamed(name string) (Ease, bool) { return easeNamed(name) }

// EaseNames are the names of the easings, in order.
func EaseNames() []string { return eases[:] }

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
	}
	return ease(x)
}

// Share is share for code outside the package, such as a creature's keys:
// how far a value has moved from one key toward the next, a share x of
// the time between them.
func (e Ease) Share(x float64) float64 { return e.share(x) }

// Key is the body at one moment of an action.
type Key struct {
	At   float64 // seconds from the start of the action
	Name string  // what the design calls this moment, if anything
	Ease Ease    // how the joints move from here to the next key
	vals [jointCount]float64
	has  [jointCount]bool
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
func lay(keys []Key, t float64, p *Pose, full, fp bool) {
	if len(keys) < 2 || t < keys[0].At || t >= keys[len(keys)-1].At {
		return
	}
	i := 0
	for i+2 < len(keys) && t >= keys[i+1].At {
		i++
	}
	from, to := &keys[i], &keys[i+1]
	k := from.Ease.share((t - from.At) / (to.At - from.At))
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
		*Joints[j].Field(p) = a + (b-a)*k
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
