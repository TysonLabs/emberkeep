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
	Hold                         bool
	Sounds                       []SoundMark
	Chain                        []ChainKey
}

// State gives a copy of the action's clip, sharing nothing with it.
func (a *Action) State() ClipState {
	return ClipState{
		WindUp: a.WindUp, Strike: a.Strike, Recover: a.Recover, Hit: a.Hit,
		Keys: append([]Key(nil), a.Keys...), Full: a.Full, Blend: a.Blend,
		FP: append([]Key(nil), a.FP...), Hold: a.Hold,
		Sounds: append([]SoundMark(nil), a.Sounds...), Chain: append([]ChainKey(nil), a.Chain...),
	}
}

// SetState puts a clip back, as State gave it.
func (a *Action) SetState(s ClipState) {
	a.WindUp, a.Strike, a.Recover, a.Hit = s.WindUp, s.Strike, s.Recover, s.Hit
	a.Keys, a.Full, a.Blend = append([]Key(nil), s.Keys...), s.Full, s.Blend
	a.FP = append([]Key(nil), s.FP...)
	a.Hold = s.Hold
	a.Sounds = append([]SoundMark(nil), s.Sounds...)
	a.Chain = append([]ChainKey(nil), s.Chain...)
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

// Track is the keys of a clip the editor works on: the clip's own, or
// its first-person block's (FP). Its edits keep the clip as the clip
// files allow it.
type Track struct {
	A  *Action
	FP bool
}

// Track gives the clip's own keys, or its first-person block's.
func (a *Action) Track(fp bool) Track { return Track{a, fp} }

func (tr Track) keys() *[]Key {
	if tr.FP {
		return &tr.A.FP
	}
	return &tr.A.Keys
}

// full says whether the keys may set the legs as a full layer does. A
// first-person block never sets them.
func (tr Track) full() bool { return !tr.FP && tr.A.Full }

// Keys gives the track's keys. They are the clip's: do not change them.
func (tr Track) Keys() []Key { return *tr.keys() }

// Ensure gives a first-person track its block when the clip has none: a
// key at the start and one at the end that set nothing, so the view is as
// it was. The clip's own track always has its keys.
func (tr Track) Ensure() {
	if tr.FP && len(tr.A.FP) < 2 {
		tr.A.FP = []Key{{At: 0, Ease: InOut}, {At: tr.A.Length()}}
	}
}

// KeyAt gives the place of the key at a time, to the millisecond, or -1.
func (tr Track) KeyAt(t float64) int {
	keys := *tr.keys()
	for i := range keys {
		if math.Abs(keys[i].At-t) < keyGap/2 {
			return i
		}
	}
	return -1
}

// KeyBefore gives the place of the last key at or before a time, or -1
// before the first: the key whose easing the time is in.
func (tr Track) KeyBefore(t float64) int {
	at := -1
	for i, k := range *tr.keys() {
		if k.At <= t+keyGap/2 {
			at = i
		}
	}
	return at
}

// Laid gives the pose of the track at a time, laid over the pose under it.
func (tr Track) Laid(t float64, under Pose) Pose {
	lay(*tr.keys(), t, &under, tr.full(), tr.FP)
	return under
}

// AddKey puts a new key at a time, setting each scalar joint (and, in a
// first-person block, each placement channel) the keys either side set.
// When they set any channel of a turn group, it sets all three channels.
// It uses the value each has there now, so adding a key does not change
// how the clip looks at that moment. under and off are the pose and the
// placement offsets under the track at that time. It gives the new key's
// place.
func (tr Track) AddKey(t float64, under Pose, off Offsets) (int, error) {
	a, keys := tr.A, tr.keys()
	t = toMS(t)
	if len(*keys) < 2 {
		return -1, errors.New("this clip has no keys to add between")
	}
	if !(t >= keyGap && t <= a.Length()-keyGap) {
		return -1, fmt.Errorf("a new key goes between the start and the end, not at %v ms", t*1000)
	}
	i := tr.KeyBefore(t)
	ks := *keys
	if math.Abs(ks[i].At-t) < keyGap || math.Abs(ks[i+1].At-t) < keyGap {
		return -1, fmt.Errorf("a key is already at %v ms", t*1000)
	}
	full := tr.full()
	laid, moved := under, off
	if tr.FP {
		layFP(ks, t, &laid, &moved)
	} else {
		lay(ks, t, &laid, full, false)
	}
	k := Key{At: t, Ease: ks[i].Ease, Handles: ks[i].Handles}
	for j := range Joints {
		set := ks[i].has[j] || ks[i+1].has[j]
		if g := groupOf[j]; g != nil {
			for _, grouped := range g.joint {
				set = set || ks[i].has[grouped] || ks[i+1].has[grouped]
			}
		}
		if !set {
			continue
		}
		joint := &Joints[j]
		v := *joint.Field(&laid)
		if joint.adds(full) && !tr.FP {
			v -= *joint.Field(&under)
		}
		lo, hi := joint.Range(full)
		shown := joint.FromInner(v)
		// A quaternion's shortest path can leave the Euler-channel box even
		// when both keys are inside it. Such a turn cannot be represented by
		// a valid clip key. Refuse the split instead of clamping the sampled
		// value: clamping silently changes the animation the edit is meant to
		// preserve.
		if groupOf[j] != nil && (shown < lo-1e-9 || shown > hi+1e-9) {
			return -1, fmt.Errorf("a key here cannot hold the blended %s value %v: it is outside %v to %v", joint.Name, shown, lo, hi)
		}
		k.Set(j, clamp(shown, lo, hi))
	}
	for side := range 2 {
		for c := range placeCount {
			if ks[i].placeHas[side][c] || ks[i+1].placeHas[side][c] {
				k.SetPlace(side, c, moved[side][c])
			}
		}
	}
	*keys = append(ks[:i+1], append([]Key{k}, ks[i+1:]...)...)
	a.derive()
	return i + 1, nil
}

// inner checks a key's place is one between the first and the last.
func (tr Track) inner(i int) error {
	n := len(*tr.keys())
	switch {
	case i < 0 || i >= n:
		return errors.New("no key there")
	case i == 0:
		return errors.New("the first key stays at the start")
	case i == n-1:
		return errors.New("the last key stays at the end")
	}
	return nil
}

// DeleteKey takes a key away. The first and the last stay.
func (tr Track) DeleteKey(i int) error {
	if err := tr.inner(i); err != nil {
		return err
	}
	keys := tr.keys()
	*keys = append((*keys)[:i:i], (*keys)[i+1:]...)
	tr.A.derive()
	return nil
}

// MoveKey moves a key to a time between the keys either side of it.
func (tr Track) MoveKey(i int, t float64) error {
	if err := tr.inner(i); err != nil {
		return err
	}
	keys := *tr.keys()
	t = toMS(t)
	lo, hi := keys[i-1].At+keyGap, keys[i+1].At-keyGap
	if t < lo-keyGap/2 || t > hi+keyGap/2 {
		return fmt.Errorf("a key moves between the keys either side, from %v to %v ms", toMS(lo)*1000, toMS(hi)*1000)
	}
	keys[i].At = t
	return nil
}

// SetEase sets how the joints move from a key to the next. The last key
// has none.
func (tr Track) SetEase(i int, e Ease) error {
	keys := *tr.keys()
	switch {
	case i < 0 || i >= len(keys):
		return errors.New("no key there")
	case i == len(keys)-1:
		return errors.New("the last key has no easing: nothing comes after it")
	case int(e) >= len(eases):
		return errors.New("no such easing")
	}
	if e == Curve && keys[i].Ease != Curve && keys[i].Handles == ([4]float64{}) {
		keys[i].Handles = DefaultCurve
	}
	keys[i].Ease = e
	return nil
}

// SetHandles sets the handles of a key's curve, and makes the key follow
// it.
func (tr Track) SetHandles(i int, h [4]float64) error {
	keys := *tr.keys()
	switch {
	case i < 0 || i >= len(keys)-1:
		return errors.New("no key with an easing there")
	case CheckHandles(h) != nil:
		return CheckHandles(h)
	}
	keys[i].Ease, keys[i].Handles = Curve, h
	return nil
}

// NextEase gives the easing after e, round the end: in-out, linear, in,
// out, hold. It is for a creature's keys, which have no curve.
func NextEase(e Ease) Ease { return Ease((int(e) + 1) % int(Curve)) }

// NextKeyEase gives the easing after e for a person's key, round the end:
// in-out, linear, in, out, hold, curve.
func NextKeyEase(e Ease) Ease { return Ease((int(e) + 1) % len(eases)) }

// KeyJoint makes a key set a joint so that the body shows the value
// shown, in degrees or blocks: for a joint that adds to the movement
// (Lean), the key holds the difference from under, the pose under the
// track at the key's time.
func (tr Track) KeyJoint(i, j int, shown float64, under Pose) error {
	keys := *tr.keys()
	switch {
	case i < 0 || i >= len(keys):
		return errors.New("no key there")
	case j < 0 || j >= jointCount:
		return errors.New("no such joint")
	}
	joint := &Joints[j]
	full := tr.full()
	switch {
	case tr.FP && joint.Leg:
		return fmt.Errorf("%s: the first-person block sets the arms and the turn of the body, not the legs", joint.Name)
	case joint.Leg && !joint.Shift && !full:
		return fmt.Errorf("%s moves the whole body: it needs the full layer (F in the editor)", joint.Name)
	}
	if joint.adds(full) && !tr.FP { // a first-person key puts every joint in place
		shown -= joint.Value(&under)
	}
	lo, hi := joint.Range(full)
	keys[i].Set(j, clamp(shown, lo, hi))
	tr.A.derive()
	return nil
}

// UnsetJoint leaves a joint of a key to what is under the track.
func (tr Track) UnsetJoint(i, j int) error {
	keys := *tr.keys()
	if i < 0 || i >= len(keys) || j < 0 || j >= jointCount {
		return errors.New("no such key or joint")
	}
	keys[i].Unset(j)
	tr.A.derive()
	return nil
}

// KeyPlace makes a key of a first-person block set a placement channel of
// an arm (0 right, 1 left): an offset from the viewmodel file, or for
// scale a multiple of it.
func (tr Track) KeyPlace(i, side, channel int, v float64) error {
	keys := *tr.keys()
	switch {
	case !tr.FP:
		return errors.New("the placement is keyed in the first-person block (Tab)")
	case i < 0 || i >= len(keys):
		return errors.New("no key there")
	case side < 0 || side > 1 || channel < 0 || channel >= placeCount:
		return errors.New("no such placement")
	}
	keys[i].SetPlace(side, channel, v)
	return nil
}

// UnsetPlace leaves a placement channel of a key to what is under it.
func (tr Track) UnsetPlace(i, side, channel int) error {
	keys := *tr.keys()
	if !tr.FP || i < 0 || i >= len(keys) {
		return errors.New("no such key")
	}
	keys[i].UnsetPlace(side, channel)
	return nil
}

// The clip's own keys, as the editor and the tests change them.

func (a *Action) KeyAt(t float64) int             { return a.Track(false).KeyAt(t) }
func (a *Action) KeyBefore(t float64) int         { return a.Track(false).KeyBefore(t) }
func (a *Action) Laid(t float64, under Pose) Pose { return a.Track(false).Laid(t, under) }
func (a *Action) DeleteKey(i int) error           { return a.Track(false).DeleteKey(i) }
func (a *Action) MoveKey(i int, t float64) error  { return a.Track(false).MoveKey(i, t) }
func (a *Action) SetEase(i int, e Ease) error     { return a.Track(false).SetEase(i, e) }
func (a *Action) UnsetJoint(i, j int) error       { return a.Track(false).UnsetJoint(i, j) }
func (a *Action) AddKey(t float64, under Pose) (int, error) {
	return a.Track(false).AddKey(t, under, NoOffsets)
}
func (a *Action) KeyJoint(i, j int, shown float64, under Pose) error {
	return a.Track(false).KeyJoint(i, j, shown, under)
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

// SetHold makes a new movement's clip that plays once hold its last pose
// at the end, or not.
func (a *Action) SetHold(hold bool) error {
	switch {
	case a.Loop:
		return errors.New("a stance has no hold: it never ends")
	case Moves[a.Name] != a:
		return errors.New("a built-in action has no hold: the game ends it")
	}
	a.Hold = hold
	return nil
}

// errNoHit is the answer to a change of a phase of a clip that does not
// hit.
var errNoHit = errors.New("this clip does not hit: it has no hit, wind-up or strike, only its end (ctrl 3)")

// SetHit moves the hit to a time in the strike.
func (a *Action) SetHit(t float64) error {
	if a.Loop {
		return errors.New("a stance has no hit")
	}
	if a.NoHit {
		return errNoHit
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
	if a.NoHit {
		return errNoHit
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
	if a.NoHit {
		return errNoHit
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
	if s := len(a.Sounds); s > 0 && (t < a.Sounds[s-1].At || a.Loop && t == a.Sounds[s-1].At) {
		return fmt.Errorf("a sound starts at %v ms: the clip ends after it", toMS(a.Sounds[s-1].At)*1000)
	}
	if c := len(a.Chain); c > 0 && t < a.Chain[c-1].At-keyGap/2 {
		return fmt.Errorf("the chain block has a key at %v ms: the clip ends after it", toMS(a.Chain[c-1].At)*1000)
	}
	// The first-person block ends with the clip, after its own last key
	// but one.
	fpLeast := 0.0
	if f := len(a.FP); f >= 2 {
		fpLeast = a.FP[f-2].At + keyGap
	}
	if a.Loop || a.NoHit {
		what := "a stance's loop"
		if a.NoHit {
			what = "the clip"
		}
		if n < 2 || t < a.Keys[n-2].At+keyGap-keyGap/2 {
			return fmt.Errorf("%s ends after its last key but one", what)
		}
		if t < fpLeast-keyGap/2 {
			return fmt.Errorf("%s ends after its first-person block's last key but one", what)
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
