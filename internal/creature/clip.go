package creature

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// A creature's clips: its actions and looping stances, one JSON file each
// in data/animation/<creature>/, in the format of a person's clips
// (docs/animation.md) with joints named by bone and axis. A clip is read
// strictly, against the creature's own bones and limits.

// The telegraph rule (design, #131): a clip that hits winds up for at
// least MinWindUp seconds, or it is refused, and the playground warns
// below WarnWindUp.
const (
	MinWindUp       = 0.4
	WarnWindUp      = 0.6
	SpringMinWindUp = 0.65 // #339: a fair reaction window once a keeper stops swinging
)

const (
	clipVersion = 1
	maxClips    = 64
	maxSpin     = 36000 // degrees: a hundred turns round
)

// The moves of the whole creature, set on the root.
const (
	MoveUp      = 1 + iota // blocks above standing
	MoveForward            // blocks forwards: an attack's travel
	MoveSide               // blocks to the right
	MoveSquash             // a scale up and down, about the ground: 1 is none
)

// Joint is one value a clip's key can set: a bone's turn about one axis,
// in degrees, or a move of the whole creature.
type Joint struct {
	Name   string // as a clip writes it: head.pitch, root.up
	Bone   int
	Axis   rig.Axis // the axis of a turn, or rig.None for a move
	Move   int      // MoveUp, MoveForward, MoveSide or MoveSquash for a move
	Lo, Hi float64  // in degrees, blocks, or for the squash a scale
	Spin   bool     // a turn that may go round: Lo and Hi are wide
	// Flip says the turn is a mirrored bone's yaw or roll: the clip writes
	// it as the bone it mirrors does, so the same number makes a mirror
	// image, and it is turned the other way.
	Flip bool
}

// ToInner turns a value as a clip writes it into the value the rig takes:
// radians for a turn.
func (j *Joint) ToInner(v float64) float64 {
	if j.Move != 0 {
		return v
	}
	r := v * math.Pi / 180
	if j.Flip {
		r = -r
	}
	return r
}

// FromInner turns a value the rig takes into the value a clip writes.
func (j *Joint) FromInner(v float64) float64 {
	if j.Move != 0 {
		return v
	}
	if j.Flip {
		v = -v
	}
	return v * 180 / math.Pi
}

// The moves of the root: what each is called, and its least and most.
var moves = []struct {
	name   string
	move   int
	lo, hi float64
}{{"up", MoveUp, -8, 8}, {"forward", MoveForward, -16, 16}, {"side", MoveSide, -16, 16}, {"squash", MoveSquash, 0.25, 2}}

// jointsOf lists every value a kind's clips can set, in the order a clip
// file writes them: each bone's turns in the order of its bones and its
// turns, the moves of the whole creature after the root's turns.
func jointsOf(k *Kind) []Joint {
	var out []Joint
	for b, bone := range k.Rig.Bones {
		for _, t := range k.Bones[b].Turns {
			j := Joint{Name: bone.Name + "." + AxisNames[t.Axis], Bone: b, Axis: t.Axis, Lo: t.Lo, Hi: t.Hi, Spin: t.Spin,
				Flip: k.Bones[b].Mirror && t.Axis != rig.Pitch}
			if t.Spin {
				j.Lo, j.Hi = -maxSpin, maxSpin
			}
			out = append(out, j)
		}
		if b == 0 {
			for _, m := range moves {
				out = append(out, Joint{Name: "root." + m.name, Bone: 0, Move: m.move, Lo: m.lo, Hi: m.hi})
			}
		}
	}
	return out
}

// JointNamed gives the place of a joint in Joints by its name, or -1.
func (k *Kind) JointNamed(name string) int {
	for i := range k.Joints {
		if k.Joints[i].Name == name {
			return i
		}
	}
	return -1
}

// move gives the place of a move of the whole creature in Joints.
func (k *Kind) move(m int) int {
	for i := range k.Joints {
		if k.Joints[i].Move == m {
			return i
		}
	}
	return -1
}

// Area is the ground a clip's hit covers: a circle, a strip, a sector or
// a ring.
type Area struct {
	Form   int     // combat.Circle, combat.Strip, combat.Sector or combat.Ring
	Radius float64 // of a circle; a sector's reach; a ring's outer radius
	Length float64 // of a strip, from the creature's middle
	Width  float64 // of a strip, across
	Arc    float64 // of a sector, in radians
	Inner  float64 // of a ring, its safe middle's radius
}

// Clip is one of a creature's actions or looping stances.
type Clip struct {
	Name string
	// Layer is the set of bones the clip moves: "full" for every bone, or
	// one of the kind's Layers. A bone outside it follows what is under.
	Layer string
	// Loop marks a stance that plays round and round; Blend is how long
	// the creature takes to go into it and out of it, in seconds.
	Loop  bool
	Blend float64
	// How long each part lasts, in seconds, and when the hit lands, from
	// the start. None for a loop.
	WindUp, Strike, Recover, Hit float64
	// Area is the ground the hit covers, or nil for a clip that hits
	// nothing. Leap says the creature lands on the middle of a circle,
	// wherever it is: its root.forward is drawn for a leap as long as
	// its last value.
	Area *Area
	Leap bool
	Keys []Key
	// Sounds are the clip's sound marks, in the clip's own time. A clip
	// played stretched stretches them too: see SoundTime.
	Sounds []pose.SoundMark
	// Marks are the effects and the cues that start at a bone, in the
	// clip's own time and in time order (bonemark.go).
	Marks []BoneMark
	// Hides are the bones it does not show for a while, or nil (hides.go).
	Hides *Hides

	ms    [3]float64 // the phases as written, in ms, so their sums are exact
	layer []bool     // the bones in the layer, or nil for every bone
}

// Key is the creature at one moment of a clip.
type Key struct {
	At   float64 // seconds from the start of the clip
	Name string
	Ease pose.Ease
	vals []float64 // by the place in Joints, as the rig takes it
	has  []bool
}

// Value gives a joint the key sets, as a clip writes it. ok is false when
// the key leaves the joint to what is under the clip.
func (k *Key) Value(kind *Kind, joint int) (v float64, ok bool) {
	if joint < 0 || joint >= len(k.has) || !k.has[joint] {
		return 0, false
	}
	return kind.Joints[joint].FromInner(k.vals[joint]), true
}

// Set makes the key set a joint to a value, as a clip writes it. A value
// that is not a number is not set. The clip's checks keep it in limits.
func (k *Key) Set(kind *Kind, joint int, v float64) {
	if joint < 0 || joint >= len(kind.Joints) || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	k.grow(len(kind.Joints))
	k.vals[joint], k.has[joint] = kind.Joints[joint].ToInner(v), true
}

// Unset leaves a joint to what is under the clip.
func (k *Key) Unset(joint int) {
	if joint >= 0 && joint < len(k.has) {
		k.has[joint] = false
	}
}

func (k *Key) grow(n int) {
	if len(k.has) < n {
		k.vals = append(k.vals, make([]float64, n-len(k.vals))...)
		k.has = append(k.has, make([]bool, n-len(k.has))...)
	}
}

// OpenEnd is when the strike ends, in seconds from the start: for an
// attack, when the creature stops being open.
func (c *Clip) OpenEnd() float64 { return (c.ms[0] + c.ms[1]) / 1000 }

// Length is how long the clip lasts, in seconds: for a loop, its last
// key's time.
func (c *Clip) Length() float64 {
	if c.Loop {
		return c.Keys[len(c.Keys)-1].At
	}
	return (c.ms[0] + c.ms[1] + c.ms[2]) / 1000
}

// SoundTime gives when a moment of the clip (a sound mark's At) comes in
// a playing stretched as the game stretches a creature's attack: its hit
// to hit seconds and its whole length to end seconds. A loop is never
// stretched.
func (c *Clip) SoundTime(at, hit, end float64) float64 {
	if c.Loop {
		return at
	}
	if at <= c.Hit {
		return at * hit / c.Hit
	}
	return hit + (at-c.Hit)*(end-hit)/(c.Length()-c.Hit)
}

// Warning says what is close to wrong with a clip, or "": a clip that hits
// and winds up for less than WarnWindUp, which players may find hard to
// see coming. The playground shows it.
func (c *Clip) Warning() string {
	if c.Area == nil || c.WindUp >= WarnWindUp {
		return ""
	}
	return fmt.Sprintf("%s winds up for %v ms: under %v ms, players may not see it coming (at least %v ms is the rule)", c.Name, c.ms[0], WarnWindUp*1000, MinWindUp*1000)
}

// Warnings gives the Warning of each of the kind's clips that has one, in
// the order of the clips' names.
func (k *Kind) Warnings() []string {
	var names []string
	for n := range k.Clips {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []string
	for _, n := range names {
		if w := k.Clips[n].Warning(); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// InLayer says whether the clip moves a bone.
func (c *Clip) InLayer(bone int) bool {
	return c.layer == nil || bone >= 0 && bone < len(c.layer) && c.layer[bone]
}

// clipFile is a clip file as it is read. A pointer is a field that must be
// there.
type clipFile struct {
	Version *int       `json:"$schema_version,omitempty"`
	Action  *string    `json:"action,omitempty"`
	Layer   *string    `json:"layer,omitempty"`
	Loop    *bool      `json:"loop,omitempty"`
	BlendMS *float64   `json:"blend_ms,omitempty"`
	Phases  *phaseFile `json:"phases,omitempty"`
	HitMS   *float64   `json:"hit_ms,omitempty"`
	Hit     *hitFile   `json:"hit,omitempty"`
	Leap    *bool      `json:"leap,omitempty"`
	Hides   *hidesFile `json:"hides,omitempty"`
	// Events are the clip's sound marks, as a person's clip has them, and
	// its effects and cues at a bone.
	Events []pose.SoundMarkFile `json:"events,omitempty"`
	Keys   []keyFile            `json:"keys,omitempty"`
}

type phaseFile struct {
	WindUp  *float64 `json:"windup_ms,omitempty"`
	Strike  *float64 `json:"strike_ms,omitempty"`
	Recover *float64 `json:"recover_ms,omitempty"`
}

type hitFile struct {
	Shape  *string  `json:"shape,omitempty"`
	Radius *float64 `json:"radius,omitempty"`
	Length *float64 `json:"length,omitempty"`
	Width  *float64 `json:"width,omitempty"`
	Arc    *float64 `json:"arc,omitempty"`   // a sector's, in degrees
	Inner  *float64 `json:"inner,omitempty"` // a ring's safe middle
}

type keyFile struct {
	MS     *float64           `json:"ms,omitempty"`
	Name   string             `json:"name,omitempty"`
	Ease   *string            `json:"ease,omitempty"`
	Joints map[string]float64 `json:"joints,omitempty"`
}

// ReadClip reads one of the kind's clips from a clip file. name is the
// file's name, for messages; the clip must be called the same, without
// ".json".
func (k *Kind) ReadClip(name string, b []byte) (*Clip, error) {
	c, err := k.readClip(name, b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

func (k *Kind) readClip(name string, b []byte) (*Clip, error) {
	if _, err := strictjson.Version(b, clipVersion); err != nil {
		return nil, err
	}
	var f clipFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	switch {
	case f.Action == nil:
		return nil, errors.New("no action")
	case *f.Action+".json" != name[strings.LastIndexAny(name, `/\`)+1:]: // a path on Windows too
		return nil, fmt.Errorf("the action is %q, but a clip file is named after its action", *f.Action)
	case !nameRule.MatchString(*f.Action):
		return nil, fmt.Errorf("action %q: small letters, digits and _, starting with a letter", *f.Action)
	case f.Layer == nil:
		return nil, errors.New("no layer: full, or one of the creature's layers")
	}
	c := &Clip{Name: *f.Action, Layer: *f.Layer}
	if c.Layer != "full" {
		in, ok := k.Layers[c.Layer]
		if !ok {
			return nil, fmt.Errorf("layer %q: it is full, or one of the creature's layers%s", c.Layer, layerList(k))
		}
		c.layer = in
	}
	length := -1.0
	switch {
	case f.Loop != nil && !*f.Loop:
		return nil, errors.New("loop is written only for a stance, as true")
	case f.Loop != nil:
		switch {
		case f.Phases != nil || f.HitMS != nil || f.Hit != nil || f.Leap != nil:
			return nil, errors.New("a stance that loops has no phases, hit_ms, hit or leap: its length is its last key's time")
		case f.BlendMS == nil:
			return nil, errors.New("no blend_ms: how long the creature takes to go into the stance and out of it")
		case !(*f.BlendMS >= 0 && *f.BlendMS <= 2000):
			return nil, fmt.Errorf("blend_ms is %v: it is from 0 to 2000", *f.BlendMS)
		}
		c.Loop, c.Blend = true, *f.BlendMS/1000
	case f.BlendMS != nil:
		return nil, errors.New("blend_ms is for a stance that loops, not an action")
	case f.Phases == nil || f.Phases.WindUp == nil || f.Phases.Strike == nil || f.Phases.Recover == nil:
		return nil, errors.New("phases needs windup_ms, strike_ms and recover_ms")
	default:
		for i, p := range []struct {
			name string
			ms   float64
			to   *float64
		}{{"windup_ms", *f.Phases.WindUp, &c.WindUp}, {"strike_ms", *f.Phases.Strike, &c.Strike}, {"recover_ms", *f.Phases.Recover, &c.Recover}} {
			if !(p.ms > 0 && p.ms <= 60000) {
				return nil, fmt.Errorf("phases.%s is %v: it is a time above 0, at most 60000", p.name, p.ms)
			}
			*p.to, c.ms[i] = p.ms/1000, p.ms
		}
		if f.HitMS == nil {
			return nil, errors.New("no hit_ms: when the hit lands, in the strike, even for an action that reaches nothing")
		}
		if !(*f.HitMS >= c.ms[0] && *f.HitMS <= c.ms[0]+c.ms[1]) {
			return nil, fmt.Errorf("hit_ms %v is not in the strike, from %v to %v", *f.HitMS, c.ms[0], c.ms[0]+c.ms[1])
		}
		c.Hit = *f.HitMS / 1000
		if f.Hit != nil {
			area, err := readHit(f.Hit)
			if err != nil {
				return nil, fmt.Errorf("hit: %w", err)
			}
			if c.WindUp < MinWindUp {
				return nil, fmt.Errorf("phases.windup_ms is %v: a clip that hits winds up for at least %v ms, so players can see it coming (the telegraph rule)", c.ms[0], MinWindUp*1000)
			}
			c.Area = area
		}
		if f.Leap != nil && *f.Leap {
			if c.Area == nil || c.Area.Form != combat.Circle {
				return nil, errors.New("leap: only a clip whose hit is a circle leaps, onto the circle's middle")
			}
			c.Leap = true
		}
		length = c.Length()
	}
	if f.Hides != nil {
		h, err := k.readHides(f.Hides, length)
		if err != nil {
			return nil, fmt.Errorf("hides: %w", err)
		}
		c.Hides = h
	}
	if err := k.readKeys(c, f.Keys, length); err != nil {
		return nil, err
	}
	if err := k.readEvents(c, f.Events); err != nil {
		return nil, err
	}
	if c.Area != nil {
		side := k.move(MoveSide)
		for i := range c.Keys {
			if c.Keys[i].has[side] {
				return nil, fmt.Errorf("key %d: root.side: a clip that hits travels only forwards, as the server moves the creature", i+1)
			}
		}
	}
	if c.Leap {
		if path := c.travel(k); len(path) < 2 || path[len(path)-1].Forward <= 0 {
			return nil, errors.New("leap: its root.forward keys draw the leap, ending ahead of where it starts")
		}
	}
	return c, nil
}

func layerList(k *Kind) string {
	if len(k.Layers) == 0 {
		return " (it has none)"
	}
	var names []string
	for n := range k.Layers {
		names = append(names, n)
	}
	sort.Strings(names)
	return ": " + strings.Join(names, ", ")
}

// readHit reads the ground a hit covers.
func readHit(h *hitFile) (*Area, error) {
	if h.Shape == nil {
		return nil, errors.New("no shape: circle, strip, sector or ring")
	}
	if (h.Arc != nil) != (*h.Shape == "sector") || (h.Inner != nil) != (*h.Shape == "ring") {
		return nil, errors.New("arc is a sector's only, and inner a ring's only")
	}
	switch *h.Shape {
	case "sector":
		if h.Length != nil || h.Width != nil {
			return nil, errors.New("a sector has a radius and an arc")
		}
		r, err := sized("radius", h.Radius, 16)
		if err != nil {
			return nil, err
		}
		// The skill-shot rules' size floor: a sector is at least 25°.
		if !(*h.Arc >= 25 && *h.Arc <= 180) {
			return nil, fmt.Errorf("arc is %v: from 25 to 180 degrees", *h.Arc)
		}
		return &Area{Form: combat.Sector, Radius: r, Arc: *h.Arc * math.Pi / 180}, nil
	case "ring":
		if h.Length != nil || h.Width != nil {
			return nil, errors.New("a ring has a radius and an inner radius")
		}
		r, err := sized("radius", h.Radius, 16)
		if err != nil {
			return nil, err
		}
		in, err := sized("inner", h.Inner, 16)
		if err == nil && !(in >= 1.5 && in+1 <= r) {
			err = fmt.Errorf("inner is %v: at least 1.5, and at least a block inside the radius, %v", in, r)
		}
		return &Area{Form: combat.Ring, Radius: r, Inner: in}, err
	case "circle":
		if h.Length != nil || h.Width != nil {
			return nil, errors.New("a circle has a radius only")
		}
		r, err := sized("radius", h.Radius, 16)
		return &Area{Form: combat.Circle, Radius: r}, err
	case "strip":
		if h.Radius != nil {
			return nil, errors.New("a strip has a length and a width, and no radius")
		}
		l, err := sized("length", h.Length, 32)
		if err != nil {
			return nil, err
		}
		w, err := sized("width", h.Width, 16)
		return &Area{Form: combat.Strip, Length: l, Width: w}, err
	}
	return nil, fmt.Errorf("shape %q: circle, strip, sector or ring", *h.Shape)
}

// readKeys reads a clip's keys. length is where the last key must be, or
// below 0 for anywhere after the key before it (a loop).
func (k *Kind) readKeys(c *Clip, keys []keyFile, length float64) error {
	if len(keys) < 2 {
		return errors.New("a clip needs at least two keys: its start and its end")
	}
	for i, kf := range keys {
		key, err := k.readKey(c, kf, i == len(keys)-1)
		if err != nil {
			return fmt.Errorf("key %d: %w", i+1, err)
		}
		switch {
		case i == 0 && key.At != 0:
			return errors.New("key 1: the first key is at 0 ms")
		case i > 0 && !(key.At > c.Keys[i-1].At):
			return fmt.Errorf("key %d: at %v ms, not after the key before", i+1, *kf.MS)
		case i == len(keys)-1 && length >= 0 && math.Abs(key.At-length) > 1e-9:
			return fmt.Errorf("key %d: the last key is at the end, %v ms", i+1, length*1000)
		case i == len(keys)-1 && length < 0 && !(key.At > 0):
			return fmt.Errorf("key %d: a loop's last key is after 0 ms", i+1)
		}
		if i == len(keys)-1 && length >= 0 {
			key.At = length // exactly, whatever the rounding of the sum
		}
		c.Keys = append(c.Keys, key)
	}
	return nil
}

func (k *Kind) readKey(c *Clip, kf keyFile, last bool) (Key, error) {
	var key Key
	switch {
	case kf.MS == nil:
		return key, errors.New("no ms")
	case math.IsNaN(*kf.MS) || math.IsInf(*kf.MS, 0) || *kf.MS < 0 || *kf.MS > 600000:
		return key, fmt.Errorf("ms %v is not a time", *kf.MS)
	case kf.Joints == nil:
		return key, errors.New("no joints: write {} for a key that leaves every joint to what is under the clip")
	case last && kf.Ease != nil:
		return key, errors.New("the last key has no ease: nothing comes after it")
	case !last && kf.Ease == nil:
		return key, fmt.Errorf("no ease: one of %s", strings.Join(pose.EaseNames(), ", "))
	}
	key.At, key.Name = *kf.MS/1000, kf.Name
	if kf.Ease != nil {
		e, ok := pose.EaseNamed(*kf.Ease)
		if !ok {
			return key, fmt.Errorf("ease %q: one of %s", *kf.Ease, strings.Join(pose.EaseNames(), ", "))
		}
		key.Ease = e
	}
	key.grow(len(k.Joints))
	// In the order of Joints, so the first mistake is the same each time.
	names := make([]string, 0, len(kf.Joints))
	for name := range kf.Joints {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		v := kf.Joints[name]
		i := k.JointNamed(name)
		if i < 0 {
			return key, k.noJoint(name)
		}
		j := &k.Joints[i]
		if !c.InLayer(j.Bone) {
			return key, fmt.Errorf("%s: %s is not in the layer %s", name, k.Rig.Bones[j.Bone].Name, c.Layer)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) || v < j.Lo || v > j.Hi {
			return key, fmt.Errorf("%s is %v: it is from %v to %v", name, v, j.Lo, j.Hi)
		}
		key.vals[i], key.has[i] = j.ToInner(v), true
	}
	return key, nil
}

// noJoint says why a joint's name is not one of the kind's.
func (k *Kind) noJoint(name string) error {
	bone, _, ok := strings.Cut(name, ".")
	if !ok {
		return fmt.Errorf("no joint called %q: a joint is <bone>.<axis>, as head.pitch, or root.up, root.forward, root.side or root.squash", name)
	}
	b, found := k.Rig.Find(bone)
	if !found {
		return fmt.Errorf("no joint called %q: there is no bone called %q", name, bone)
	}
	var has []string
	for _, t := range k.Bones[b].Turns {
		has = append(has, AxisNames[t.Axis])
	}
	if len(has) == 0 {
		return fmt.Errorf("no joint called %q: %s does not turn (it has no turns)", name, bone)
	}
	return fmt.Errorf("no joint called %q: %s turns about %s", name, bone, strings.Join(has, ", "))
}

// readClips reads every clip file in a creature's clip folder.
func (k *Kind) readClips(fsys fs.FS, where string) error {
	clips, err := k.readClipFiles(fsys, where)
	if err != nil {
		return err
	}
	k.Clips = clips
	return nil
}

// readClipFiles reads every clip file in a folder, by the clips' names.
func (k *Kind) readClipFiles(fsys fs.FS, where string) (map[string]*Clip, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	if len(names) > maxClips {
		return nil, fmt.Errorf("%s: %d clips; the most is %d", where, len(names), maxClips)
	}
	out := map[string]*Clip{}
	for _, n := range names {
		b, err := readCapped(fsys, n, maxFileBytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(where, n), err)
		}
		c, err := k.ReadClip(path.Join(where, n), b)
		if err != nil {
			return nil, err
		}
		out[c.Name] = c
	}
	return out, nil
}

// travel gives how far the clip carries the creature's middle forwards,
// from its root.forward keys, as an attack's Path: the last key that
// stands at 0 before it moves, the keys while it moves, and nothing
// after it has stopped. A key that leaves root.forward out is at 0.
// root.forward moves at one speed between keys, whatever their easing:
// the server moves the creature along it.
func (c *Clip) travel(k *Kind) []Step {
	f := k.move(MoveForward)
	var all []Step
	for _, key := range c.Keys {
		v := 0.0
		if key.has[f] {
			v = key.vals[f]
		}
		all = append(all, Step{At: key.At, Forward: v})
	}
	first := 0
	for first+1 < len(all) && all[first+1].Forward == 0 {
		first++
	}
	last := len(all) - 1
	for last > first && all[last].Forward == all[last-1].Forward {
		last--
	}
	if last <= first {
		return nil
	}
	return all[first : last+1]
}

// lay lays a clip's keys over values t seconds from its start: vals by the
// place in Joints, as the rig takes them. It marks in touched each value
// it sets. A loop is laid at t round its length; an action from its start
// to its end, both included.
func (c *Clip) lay(k *Kind, t float64, vals []float64, touched []bool) {
	keys := c.Keys
	if c.Loop && t >= 0 {
		t = math.Mod(t, c.Length())
	}
	if len(keys) < 2 || !(t >= keys[0].At) || t > keys[len(keys)-1].At {
		return
	}
	if last := &keys[len(keys)-1]; t == last.At {
		// At its very end the clip holds its last key.
		for j := range vals {
			if j < len(last.has) && last.has[j] {
				vals[j], touched[j] = last.vals[j], true
			}
		}
		return
	}
	i := 0
	for i+2 < len(keys) && t >= keys[i+1].At {
		i++
	}
	from, to := &keys[i], &keys[i+1]
	x := (t - from.At) / (to.At - from.At)
	u := from.Ease.Share(x)
	for j := range vals {
		if j >= len(from.has) || j >= len(to.has) || (!from.has[j] && !to.has[j]) {
			continue
		}
		base := vals[j]
		a, b := base, base
		if from.has[j] {
			a = from.vals[j]
		}
		if to.has[j] {
			b = to.vals[j]
		}
		share := u
		if k.Joints[j].Move == MoveForward {
			share = pose.Linear.Share(x)
		}
		vals[j] = a + (b-a)*share
		touched[j] = true
	}
}

// WriteClip writes one of the kind's clips as a clip file, always the
// same way for the same clip: the fields in a fixed order, the keys in
// time order, each key's joints in the order of Joints, two spaces for
// each level, and each number written short but read back exactly as it
// is held.
func (k *Kind) WriteClip(c *Clip) []byte {
	var b bytes.Buffer
	ms := func(s float64) string { return pose.Shortest(s*1000, func(v float64) float64 { return v / 1000 }, s) }
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	fmt.Fprintf(&b, "{\n  \"$schema_version\": %d,\n  \"action\": %q,\n  \"layer\": %q,\n", clipVersion, c.Name, c.Layer)
	if c.Loop {
		fmt.Fprintf(&b, "  \"loop\": true,\n  \"blend_ms\": %s,\n", ms(c.Blend))
	} else {
		fmt.Fprintf(&b, "  \"phases\": {\n    \"windup_ms\": %s,\n    \"strike_ms\": %s,\n    \"recover_ms\": %s\n  },\n", num(c.ms[0]), num(c.ms[1]), num(c.ms[2]))
		fmt.Fprintf(&b, "  \"hit_ms\": %s,\n", ms(c.Hit))
		if a := c.Area; a != nil {
			switch a.Form {
			case combat.Circle:
				fmt.Fprintf(&b, "  \"hit\": {\n    \"shape\": \"circle\",\n    \"radius\": %s\n  },\n", num(a.Radius))
			case combat.Sector:
				fmt.Fprintf(&b, "  \"hit\": {\n    \"shape\": \"sector\",\n    \"radius\": %s,\n    \"arc\": %s\n  },\n", num(a.Radius), num(math.Round(a.Arc*180/math.Pi*1e6)/1e6))
			case combat.Ring:
				fmt.Fprintf(&b, "  \"hit\": {\n    \"shape\": \"ring\",\n    \"radius\": %s,\n    \"inner\": %s\n  },\n", num(a.Radius), num(a.Inner))
			default:
				fmt.Fprintf(&b, "  \"hit\": {\n    \"shape\": \"strip\",\n    \"length\": %s,\n    \"width\": %s\n  },\n", num(a.Length), num(a.Width))
			}
		}
		if c.Leap {
			b.WriteString("  \"leap\": true,\n")
		}
	}
	b.WriteString(c.Hides.write(ms))
	b.WriteString(c.writeEvents())
	b.WriteString("  \"keys\": [\n")
	keys := append([]Key(nil), c.Keys...)
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].At < keys[j].At })
	for i := range keys {
		key := &keys[i]
		at := ms(key.At)
		if i == len(keys)-1 && !c.Loop {
			at = num(c.ms[0] + c.ms[1] + c.ms[2])
		}
		fmt.Fprintf(&b, "    {\n      \"ms\": %s,\n", at)
		if key.Name != "" {
			nm, _ := json.Marshal(key.Name)
			fmt.Fprintf(&b, "      \"name\": %s,\n", nm)
		}
		if i < len(keys)-1 {
			fmt.Fprintf(&b, "      \"ease\": %q,\n", key.Ease.String())
		}
		var set []string
		for j := range k.Joints {
			if j < len(key.has) && key.has[j] {
				jt := &k.Joints[j]
				set = append(set, fmt.Sprintf("        %q: %s", jt.Name, pose.Shortest(jt.FromInner(key.vals[j]), jt.ToInner, key.vals[j])))
			}
		}
		if len(set) == 0 {
			b.WriteString("      \"joints\": {}\n")
		} else {
			fmt.Fprintf(&b, "      \"joints\": {\n%s\n      }\n", strings.Join(set, ",\n"))
		}
		b.WriteString("    }")
		if i < len(keys)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteString("  ]\n}\n")
	return b.Bytes()
}
