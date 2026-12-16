package pose

import (
	"errors"
	"fmt"
	"math"
)

// Editing an action's clip, for the playground's clip editor (issue #131).
// Each change keeps the action one a clip file can hold: keys in order,
// the first at the start and the last at the end, the hit in the strike,
// upper-layer leg joints held as shifts, and whole-body placement only in
// a full layer. A change that would break that returns an error and changes
// nothing. Times are kept to whole milliseconds, as a person sets them.

// keyGap is the least time between two keys, and the least length of a
// phase: one millisecond.
const keyGap = 0.001

// ClipState is everything about an action that a clip file holds, for
// undo and redo.
type ClipState struct {
	WindUp, Strike, Recover, Hit float64
	Keys                         []Key
	Full                         bool
	Blend                        float64
	FP                           []Key
}

// State gives a copy of the action's clip, sharing nothing with it.
func (a *Action) State() ClipState {
	return ClipState{a.WindUp, a.Strike, a.Recover, a.Hit, append([]Key(nil), a.Keys...), a.Full, a.Blend, append([]Key(nil), a.FP...)}
}

// SetState puts a clip back, as State gave it.
func (a *Action) SetState(s ClipState) {
	a.WindUp, a.Strike, a.Recover, a.Hit = s.WindUp, s.Strike, s.Recover, s.Hit
	a.Keys, a.Full, a.Blend = append([]Key(nil), s.Keys...), s.Full, s.Blend
	a.FP = append([]Key(nil), s.FP...)
	a.derive()
}

// derive works out what follows from the keys: which arms the action
// takes over.
func (a *Action) derive() {
	a.Arms = [2]bool{}
	for side, names := range armJoints {
		for i := range a.Keys {
			a.Arms[side] = a.Arms[side] || a.Keys[i].setsAny(names[:]...)
		}
	}
}

// toMS rounds a time to a whole millisecond.
func toMS(t float64) float64 { return math.Round(t*1000) / 1000 }

// cleanMS removes the few floating-point bits left by subtracting two
// whole-millisecond times. It leaves a deliberately fractional time alone.
func cleanMS(t float64) float64 {
	rounded := toMS(t)
	ulp := math.Abs(math.Nextafter(rounded, math.Inf(1)) - rounded)
	if math.Abs(t-rounded) <= 4*ulp {
		return rounded
	}
	return t
}

// KeyAt gives the place of the key at a time, to the millisecond, or -1.
func (a *Action) KeyAt(t float64) int {
	for i := range a.Keys {
		if math.Abs(a.Keys[i].At-t) < keyGap/2 {
			return i
		}
	}
	return -1
}

// KeyBefore gives the place of the last key at or before a time, or -1
// before the first: the key whose easing the time is in.
func (a *Action) KeyBefore(t float64) int {
	at := -1
	for i := range a.Keys {
		if a.Keys[i].At <= t+keyGap/2 {
			at = i
		}
	}
	return at
}

// Laid gives the pose of the action at a time, laid over the pose of the
// movement under it.
func (a *Action) Laid(t float64, under Pose) Pose {
	lay(a.Keys, t, &under, a.Full)
	return under
}

// AddKey puts a new key at a time, setting each joint the keys either side
// set, to the value it has there now, so adding a key does not change how
// the action looks at that moment. under is the movement's pose at that
// time. It gives the new key's place.
func (a *Action) AddKey(t float64, under Pose) (int, error) {
	t = toMS(t)
	if len(a.Keys) < 2 {
		return -1, errors.New("this action has no keys to add between")
	}
	if !(t >= keyGap && t <= a.Length()-keyGap) {
		return -1, fmt.Errorf("a new key goes between the start and the end, not at %v ms", t*1000)
	}
	i := a.KeyBefore(t)
	if math.Abs(a.Keys[i].At-t) < keyGap || math.Abs(a.Keys[i+1].At-t) < keyGap {
		return -1, fmt.Errorf("a key is already at %v ms", t*1000)
	}
	laid := a.Laid(t, under)
	k := Key{At: t, Ease: a.Keys[i].Ease}
	for j := range Joints {
		if !a.Keys[i].has[j] && !a.Keys[i+1].has[j] {
			continue
		}
		joint := &Joints[j]
		v := *joint.Field(&laid)
		if joint.adds(a.Full) {
			v -= *joint.Field(&under)
		}
		lo, hi := joint.Range(a.Full)
		k.Set(j, clamp(joint.FromInner(v), lo, hi))
	}
	a.Keys = append(a.Keys[:i+1], append([]Key{k}, a.Keys[i+1:]...)...)
	a.derive()
	return i + 1, nil
}

// inner checks a key's place is one between the first and the last.
func (a *Action) inner(i int) error {
	switch {
	case i < 0 || i >= len(a.Keys):
		return errors.New("no key there")
	case i == 0:
		return errors.New("the first key stays at the start")
	case i == len(a.Keys)-1:
		return errors.New("the last key stays at the end")
	}
	return nil
}

// DeleteKey takes a key away. The first and the last stay.
func (a *Action) DeleteKey(i int) error {
	if err := a.inner(i); err != nil {
		return err
	}
	a.Keys = append(a.Keys[:i:i], a.Keys[i+1:]...)
	a.derive()
	return nil
}

// MoveKey moves a key to a time between the keys either side of it.
func (a *Action) MoveKey(i int, t float64) error {
	if err := a.inner(i); err != nil {
		return err
	}
	t = toMS(t)
	lo, hi := a.Keys[i-1].At+keyGap, a.Keys[i+1].At-keyGap
	if t < lo-keyGap/2 || t > hi+keyGap/2 {
		return fmt.Errorf("a key moves between the keys either side, from %v to %v ms", toMS(lo)*1000, toMS(hi)*1000)
	}
	a.Keys[i].At = t
	return nil
}

// SetEase sets how the joints move from a key to the next. The last key
// has none.
func (a *Action) SetEase(i int, e Ease) error {
	switch {
	case i < 0 || i >= len(a.Keys):
		return errors.New("no key there")
	case i == len(a.Keys)-1:
		return errors.New("the last key has no easing: nothing comes after it")
	case int(e) >= len(eases):
		return errors.New("no such easing")
	}
	a.Keys[i].Ease = e
	return nil
}

// NextEase gives the easing after e, round the end: in-out, linear, in,
// out, hold.
func NextEase(e Ease) Ease { return Ease((int(e) + 1) % len(eases)) }

// KeyJoint makes a key set a joint so that the body shows the value
// shown, in degrees or blocks: for a joint that adds to the movement
// (Lean), the key holds the difference from under, the movement's pose
// at the key's time.
func (a *Action) KeyJoint(i, j int, shown float64, under Pose) error {
	switch {
	case i < 0 || i >= len(a.Keys):
		return errors.New("no key there")
	case j < 0 || j >= jointCount:
		return errors.New("no such joint")
	}
	joint := &Joints[j]
	if joint.Leg && !joint.Shift && !a.Full {
		return fmt.Errorf("%s moves the whole body: it needs the full layer (F in the editor)", joint.Name)
	}
	if joint.adds(a.Full) {
		shown -= joint.Value(&under)
	}
	lo, hi := joint.Range(a.Full)
	a.Keys[i].Set(j, clamp(shown, lo, hi))
	a.derive()
	return nil
}

// UnsetJoint leaves a joint of a key to the movement under the action.
func (a *Action) UnsetJoint(i, j int) error {
	if i < 0 || i >= len(a.Keys) || j < 0 || j >= jointCount {
		return errors.New("no such key or joint")
	}
	a.Keys[i].Unset(j)
	a.derive()
	return nil
}

// SetFull makes the action set the legs and the hips (full), or shift them
// on top of the movement under it (upper). A leg value a key holds cannot
// mean both, so the layer changes only while no key sets a leg joint.
func (a *Action) SetFull(full bool) error {
	for i := range a.Keys {
		for j := range Joints {
			if Joints[j].Leg && a.Keys[i].has[j] {
				return fmt.Errorf("key %d sets %s, a leg joint: clear the leg joints first (U)", i+1, Joints[j].Name)
			}
		}
	}
	a.Full = full
	return nil
}

// SetHit moves the hit to a time in the strike.
func (a *Action) SetHit(t float64) error {
	if a.Loop {
		return errors.New("a stance has no hit")
	}
	t = toMS(t)
	if t < a.WindUp-keyGap/2 || t > a.WindUp+a.Strike+keyGap/2 {
		return fmt.Errorf("the hit lands in the strike, from %v to %v ms", toMS(a.WindUp)*1000, toMS(a.WindUp+a.Strike)*1000)
	}
	a.Hit = math.Max(a.WindUp, math.Min(a.WindUp+a.Strike, t))
	return nil
}

// EndWindUp ends the wind-up at a time, so the strike starts there and
// still ends where it did. A hit before it moves to it.
func (a *Action) EndWindUp(t float64) error {
	if a.Loop {
		return errors.New("a stance has no wind-up: it loops")
	}
	t = toMS(t)
	end := cleanMS(a.WindUp + a.Strike)
	if !(t >= keyGap && t <= end-keyGap) {
		return fmt.Errorf("the wind-up ends after the start and before the strike ends, at %v ms", toMS(end)*1000)
	}
	a.WindUp, a.Strike = t, cleanMS(end-t)
	a.Hit = math.Max(a.Hit, t)
	return nil
}

// EndStrike ends the strike at a time, so the recovery starts there and
// still ends where it did. A hit after it moves to it.
func (a *Action) EndStrike(t float64) error {
	if a.Loop {
		return errors.New("a stance has no strike: it loops")
	}
	t = toMS(t)
	length := cleanMS(a.Length())
	if !(t >= a.WindUp+keyGap && t <= length-keyGap) {
		return fmt.Errorf("the strike ends after the wind-up, at %v ms, and before the end, at %v ms", toMS(a.WindUp)*1000, toMS(length)*1000)
	}
	a.Strike, a.Recover = cleanMS(t-a.WindUp), cleanMS(length-t)
	a.Hit = math.Min(a.Hit, t)
	return nil
}

// EndAt ends the action at a time, after the strike and after every key
// but the last, which moves there.
func (a *Action) EndAt(t float64) error {
	t = toMS(t)
	n := len(a.Keys)
	// The first-person block ends with the clip, after its own last key
	// but one.
	fpLeast := 0.0
	if f := len(a.FP); f >= 2 {
		fpLeast = a.FP[f-2].At + keyGap
	}
	if a.Loop {
		if n < 2 || t < a.Keys[n-2].At+keyGap-keyGap/2 {
			return errors.New("a stance's loop ends after its last key but one")
		}
		if t < fpLeast-keyGap/2 {
			return errors.New("a stance's loop ends after its first-person block's last key but one")
		}
		a.Keys[n-1].At = t
		a.endFP()
		return nil
	}
	least := math.Max(a.WindUp+a.Strike+keyGap, fpLeast)
	if n >= 2 {
		least = math.Max(least, a.Keys[n-2].At+keyGap)
	}
	if t < least-keyGap/2 {
		return fmt.Errorf("the action ends after the strike and after the last key but one, at %v ms or later", toMS(least)*1000)
	}
	a.Recover = cleanMS(t - a.WindUp - a.Strike)
	if n >= 1 {
		a.Keys[n-1].At = a.Length()
	}
	a.endFP()
	return nil
}

// endFP puts the first-person block's last key at the clip's end.
func (a *Action) endFP() {
	if f := len(a.FP); f >= 1 {
		a.FP[f-1].At = a.Length()
	}
}
