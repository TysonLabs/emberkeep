package pose

import "fmt"

// Where a first-person pose's joints come from (#220). A first-person key
// sets only the joints it lists; the rest follow what is under the block:
// the clip's own third-person keys, then the stance and the movement.
// Design keys the viewmodel by itself, so a joint that silently follows a
// third-person key can break it (the slam's shield dropped to 9% on screen
// when third-person keys turned the chest). The playground marks such
// joints and warns about the body's.

// FPBody are the joints of the body whose third-person values most move
// the viewmodel: the playground warns when a first-person key leaves one
// to a third-person key that sets it.
var FPBody = []string{"ChestTwist", "ChestLean", "ChestRoll", "ShoulderUpR", "ShoulderUpL", "ShoulderFwdR", "ShoulderFwdL", "Lean"}

// Source is where a joint of a clip's first-person pose comes from at a
// moment.
type Source struct {
	// Own says the first-person keys either side of the moment set it.
	Own bool
	// Third says they do not, and the clip's own third-person keys either
	// side of the moment do: Key is the one of those nearest the moment
	// that sets it (its place in Keys), and Value what it sets, in degrees
	// or blocks. Neither says it follows the stance or the movement.
	Third bool
	Key   int
	Value float64
}

// around gives the places of the keys either side of a time: the same key
// twice before the first or from the last.
func around(keys []Key, t float64) (from, to int) {
	n := len(keys)
	switch {
	case n == 0:
		return -1, -1
	case t < keys[0].At:
		return 0, 0
	case t >= keys[n-1].At:
		return n - 1, n - 1
	}
	i := 0
	for i+2 < n && t >= keys[i+1].At {
		i++
	}
	return i, i + 1
}

// FPSource gives where a joint of the first-person pose comes from at a
// time, in seconds from the start of the clip. A clip with no
// first-person block has every joint from its third-person keys or under
// them, as the third-person view does.
func (a *Action) FPSource(joint int, t float64) Source {
	if joint < 0 || joint >= jointCount {
		return Source{}
	}
	if f, l := around(a.FP, t); f >= 0 && (a.FP[f].has[joint] || a.FP[l].has[joint]) {
		return Source{Own: true}
	}
	f, l := around(a.Keys, t)
	if f < 0 {
		return Source{}
	}
	pick := []int{f, l}
	if t-a.Keys[f].At > a.Keys[l].At-t {
		pick = []int{l, f}
	}
	for _, i := range pick {
		if a.Keys[i].has[joint] {
			return Source{Third: true, Key: i, Value: Joints[joint].FromInner(a.Keys[i].vals[joint])}
		}
	}
	return Source{}
}

// FPBodyWarnings gives a line for each joint of FPBody that the clip's
// first-person keys leave, at a time, to a third-person key that sets it
// to other than 0. A clip with no first-person block gives none.
func (a *Action) FPBodyWarnings(t float64) []string {
	if len(a.FP) == 0 {
		return nil
	}
	var out []string
	for _, name := range FPBody {
		s := a.FPSource(JointNamed(name), t)
		if !s.Third || s.Value == 0 {
			continue
		}
		key := fmt.Sprintf("key %d", s.Key+1)
		if n := a.Keys[s.Key].Name; n != "" {
			key += " (" + n + ")"
		}
		out = append(out, fmt.Sprintf("first person follows third-person %s %.4g from %s: set it in the first_person keys", name, s.Value, key))
	}
	return out
}
