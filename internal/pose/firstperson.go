package pose

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// The first-person block of a clip (issue #131): keys, at times of their
// own, that change only how the arms look in first person, the
// viewmodel. Both views share the clip's timing and its hit. A key sets
// arm and body joints, as an upper layer's key does, and the placement of
// each arm in the view: offsets from data/viewmodel/viewmodel.json. What
// a key leaves out follows what is under it: the third-person keys, and
// under an action the Ready stance's own first-person block.

// PlaceChannels are the names of an arm's placement channels, in order,
// as the viewmodel file names them. All but scale are added to the
// viewmodel file's numbers; scale multiplies its scale.
var PlaceChannels = [placeCount]string{"forward", "up", "out", "yaw", "pitch", "roll", "scale"}

const (
	placeCount = 7
	placeScale = 6
)

// placeRange are the least and most a key may set each channel to.
var placeRange = [placeCount][2]float64{{-3, 3}, {-3, 3}, {-3, 3}, {-180, 180}, {-180, 180}, {-180, 180}, {0.25, 3}}

// Offsets are how far each arm's placement is moved from the viewmodel
// file's, [0] the right arm and [1] the left, by channel.
type Offsets [2][placeCount]float64

// NoOffsets leaves the placement as the file has it.
var NoOffsets = Offsets{{0, 0, 0, 0, 0, 0, 1}, {0, 0, 0, 0, 0, 0, 1}}

// PlaceChannel gives a channel's place by its name, or -1.
func PlaceChannel(name string) int {
	for i, n := range PlaceChannels {
		if n == name {
			return i
		}
	}
	return -1
}

// Place gives a channel the key sets for an arm (0 right, 1 left), and
// whether it sets it.
func (k *Key) Place(side, channel int) (v float64, ok bool) {
	if side < 0 || side > 1 || channel < 0 || channel >= placeCount {
		return 0, false
	}
	return k.place[side][channel], k.placeHas[side][channel]
}

// SetPlace makes the key set a channel for an arm, kept within its range.
func (k *Key) SetPlace(side, channel int, v float64) {
	if side < 0 || side > 1 || channel < 0 || channel >= placeCount || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	r := placeRange[channel]
	k.place[side][channel], k.placeHas[side][channel] = clamp(v, r[0], r[1]), true
}

// UnsetPlace makes the key leave a channel to what is under it.
func (k *Key) UnsetPlace(side, channel int) {
	if side >= 0 && side <= 1 && channel >= 0 && channel < placeCount {
		k.place[side][channel], k.placeHas[side][channel] = 0, false
	}
}

// layFP lays a first-person block's keys over a pose and the offsets
// under it, at a time from the start of the clip.
func layFP(keys []Key, t float64, p *Pose, off *Offsets) {
	if len(keys) < 2 || t < keys[0].At || t >= keys[len(keys)-1].At {
		return
	}
	lay(keys, t, p, false, true)
	i := 0
	for i+2 < len(keys) && t >= keys[i+1].At {
		i++
	}
	from, to := &keys[i], &keys[i+1]
	k := from.share((t - from.At) / (to.At - from.At))
	for side := range off {
		for c := range off[side] {
			if !from.placeHas[side][c] && !to.placeHas[side][c] {
				continue
			}
			base := off[side][c]
			at := func(key *Key) float64 {
				if key.placeHas[side][c] {
					return key.place[side][c]
				}
				return base
			}
			a, b := at(from), at(to)
			off[side][c] = a + (b-a)*k
		}
	}
}

// layFPKey lays one first-person key's exact pose and placement over what
// is under it, for a clip held at its end.
func layFPKey(k *Key, p *Pose, off *Offsets) {
	layKey(k, p, false, true)
	for side := range off {
		for c := range off[side] {
			if k.placeHas[side][c] {
				off[side][c] = k.place[side][c]
			}
		}
	}
}

// fpFile is the first-person block as it is read.
type fpFile struct {
	Keys []fpKeyFile `json:"keys,omitempty"`
}

type fpKeyFile struct {
	MS     *float64           `json:"ms,omitempty"`
	Name   string             `json:"name,omitempty"`
	Ease   *string            `json:"ease,omitempty"`
	Curve  []float64          `json:"curve,omitempty"`
	Joints map[string]float64 `json:"joints,omitempty"`
	Right  map[string]float64 `json:"right,omitempty"`
	Left   map[string]float64 `json:"left,omitempty"`
}

// readFP reads a clip's first-person block into a. length is where its
// last key must be: the end of the action, or of the stance's loop.
func readFP(a *Action, f *fpFile, length float64) error {
	if f == nil {
		return nil
	}
	if len(f.Keys) < 2 {
		return errors.New("first_person: it needs at least two keys, its start and its end")
	}
	for i, kf := range f.Keys {
		last := i == len(f.Keys)-1
		for name := range kf.Joints {
			if j := JointNamed(name); j >= 0 && Joints[j].Leg {
				return fmt.Errorf("first_person key %d: %s: the first-person block sets the arms and the turn of the body, not the legs", i+1, name)
			}
		}
		k, err := readKey(keyFile{MS: kf.MS, Name: kf.Name, Ease: kf.Ease, Curve: kf.Curve, Joints: kf.Joints}, last, false)
		if err != nil {
			return fmt.Errorf("first_person key %d: %w", i+1, err)
		}
		for side, m := range []map[string]float64{kf.Right, kf.Left} {
			for name, v := range m {
				c := PlaceChannel(name)
				if c < 0 {
					return fmt.Errorf("first_person key %d: no placement called %q: one of %s", i+1, name, strings.Join(PlaceChannels[:], ", "))
				}
				if r := placeRange[c]; math.IsNaN(v) || v < r[0] || v > r[1] {
					return fmt.Errorf("first_person key %d: %s %s is %v: it is from %v to %v", i+1, sideName(side), name, v, r[0], r[1])
				}
				k.place[side][c], k.placeHas[side][c] = v, true
			}
		}
		switch {
		case i == 0 && k.At != 0:
			return errors.New("first_person key 1: the first key is at 0 ms")
		case i > 0 && !(k.At > a.FP[i-1].At):
			return fmt.Errorf("first_person key %d: at %v ms, not after the key before", i+1, *kf.MS)
		case last && math.Abs(k.At-length) > 1e-9:
			return fmt.Errorf("first_person key %d: the last key is at the end, %v ms", i+1, math.Round(length*1e6)/1e3)
		}
		if last {
			k.At = length
		}
		a.FP = append(a.FP, k)
	}
	return nil
}

func sideName(side int) string {
	if side == 1 {
		return "left"
	}
	return "right"
}

// writeFP writes a clip's first-person block, as WriteClip writes its
// keys, ending in a comma-free line for the caller to close.
func writeFP(b *bytes.Buffer, a *Action, ms func(float64) string, end string) {
	keys := append([]Key(nil), a.FP...)
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].At < keys[j].At })
	b.WriteString("  \"first_person\": {\n    \"keys\": [\n")
	for i := range keys {
		k := &keys[i]
		at := ms(k.At)
		if i == len(keys)-1 {
			at = end
		}
		var fields []string
		fields = append(fields, fmt.Sprintf("\"ms\": %s", at))
		if k.Name != "" {
			nm, _ := json.Marshal(k.Name)
			fields = append(fields, fmt.Sprintf("\"name\": %s", nm))
		}
		if i < len(keys)-1 {
			fields = append(fields, fmt.Sprintf("\"ease\": %q", k.Ease.String()))
			if k.Ease == Curve {
				fields = append(fields, "\"curve\": "+writeHandles(k.Handles))
			}
		}
		var set []string
		for j := range Joints {
			if k.has[j] {
				jt := &Joints[j]
				set = append(set, fmt.Sprintf("%q: %s", jt.Name, shortest(jt.FromInner(k.vals[j]), jt.ToInner, k.vals[j])))
			}
		}
		fields = append(fields, "\"joints\": {"+strings.Join(set, ", ")+"}")
		for side := range 2 {
			var ch []string
			for c, name := range PlaceChannels {
				if k.placeHas[side][c] {
					v := k.place[side][c]
					ch = append(ch, fmt.Sprintf("%q: %s", name, shortest(v, func(x float64) float64 { return x }, v)))
				}
			}
			if len(ch) > 0 {
				fields = append(fields, fmt.Sprintf("%q: {%s}", sideName(side), strings.Join(ch, ", ")))
			}
		}
		fmt.Fprintf(b, "      {%s}", strings.Join(fields, ", "))
		if i < len(keys)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("    ]\n  }")
}

// FirstPerson gives the pose and the arms' placement offsets the
// first-person view shows: as Pose, with each clip's first-person block
// laid over its own keys.
func (a *Animator) FirstPerson() (Pose, Offsets) {
	c := *a
	off := NoOffsets
	c.fp = &off
	p := c.Pose()
	return p, off
}

// UnderFirstPerson gives what a clip's first-person block is laid over:
// the first-person pose and offsets with that block left out. It is what
// the editor keys a first-person joint against.
func (a *Animator) UnderFirstPerson(clip *Action) (Pose, Offsets) {
	c := *a
	c.fpSkip = clip
	return c.FirstPerson()
}

// FirstPersonTravel is FirstPerson with an action's movement laid only a
// share of the way (0 to 1) from what is under it: Reduced motion's
// smaller travel in first person. The third-person pose is not changed.
func (a *Animator) FirstPersonTravel(share float64) (Pose, Offsets) {
	c := *a
	c.travel = clamp(share, 0.01, 1)
	return c.FirstPerson()
}

// Gait is what the first-person bob and sway follow: how far through the
// stride and how much the body is striding, how fast, how long the
// animator has run, and how far an action has let the bob back in.
type Gait struct {
	Phase    float64 // radians through the stride; a step every half turn
	Moving   float64 // 0 standing, 1 striding; fades to 0 in the air or the water
	Grounded float64 // 1 on the ground, 0 in the air or the water
	Speed    float64 // blocks a second over the ground
	Clock    float64 // seconds
	Settled  float64 // 0 while an action's wind-up and strike play, back to 1 over its recovery
}

// Gait gives the stride and the action now, for the bob and the sway.
func (a *Animator) Gait() Gait {
	grounded := (1 - a.air) * (1 - a.swim)
	g := Gait{Phase: a.phase, Moving: a.moving * grounded, Grounded: grounded, Speed: a.speed, Clock: a.clock, Settled: 1}
	// A clip that does not hit, such as Build Mode's swing (#280), has
	// no wind-up or strike: the bob and the sway go on under it.
	if act := a.act; act != nil && !act.NoHit {
		into := a.actAt - act.WindUp - act.Strike
		g.Settled = 0
		if into > 0 && act.Recover > 0 {
			g.Settled = clamp(into/act.Recover, 0, 1)
		}
	}
	return g
}
