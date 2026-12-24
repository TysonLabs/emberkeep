package pose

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

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Clip files: each action's timing and keys, one JSON file per action in
// data/animation, built into the game, the server and the playground so
// that all three play the same action and land its hit at the same
// moment. A file is read strictly: anything wrong stops the program with
// a message naming the file, and a file is never half read. The format is
// in docs/animation.md.

// clipVersion is the version of the clip file format this code reads.
const clipVersion = 1

// clipFile is a clip file as it is read. A pointer is a field that must be
// there: a field left out is not read as 0.
type clipFile struct {
	Version *int       `json:"$schema_version,omitempty"`
	Action  *string    `json:"action,omitempty"`
	Layer   *string    `json:"layer,omitempty"`
	Phases  *phaseFile `json:"phases,omitempty"`
	HitMS   *float64   `json:"hit_ms,omitempty"`
	Hold    *bool      `json:"hold,omitempty"`
	Loop    *bool      `json:"loop,omitempty"`
	BlendMS *float64   `json:"blend_ms,omitempty"`
	// Events are the clip's sound marks (soundmark.go).
	Events []SoundMarkFile `json:"events,omitempty"`
	Keys   []keyFile       `json:"keys,omitempty"`
	// FirstPerson is the optional first-person block (firstperson.go).
	FirstPerson *fpFile `json:"first_person,omitempty"`
	// Chain is the optional chain block (chain.go).
	Chain *chainFile `json:"chain,omitempty"`
}

type phaseFile struct {
	WindUp  *float64 `json:"windup_ms,omitempty"`
	Strike  *float64 `json:"strike_ms,omitempty"`
	Recover *float64 `json:"recover_ms,omitempty"`
}

type keyFile struct {
	MS     *float64           `json:"ms,omitempty"`
	Name   string             `json:"name,omitempty"`
	Ease   *string            `json:"ease,omitempty"`
	Curve  []float64          `json:"curve,omitempty"`
	Joints map[string]float64 `json:"joints,omitempty"`
}

// ReadClip reads an action from a clip file. name is the file's name, for
// messages; the action must be called the same, without ".json".
func ReadClip(name string, b []byte) (*Action, error) {
	a, err := readClipNamed(name, b, true)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return a, nil
}

// readClipNamed reads a clip file; with named set, the action must be
// called as the file is. A version (version.go) is named apart.
func readClipNamed(name string, b []byte, named bool) (*Action, error) {
	// The clip's own checks below say what is missing; strictjson refuses
	// what is twice, misspelled, unknown or after the clip.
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
	case named && *f.Action+".json" != path.Base(name):
		return nil, fmt.Errorf("the action is %q, but a clip file is named after its action", *f.Action)
	case f.Layer == nil:
		return nil, errors.New("no layer: upper or full")
	case *f.Layer != "upper" && *f.Layer != "full":
		return nil, fmt.Errorf("layer %q: it is upper or full", *f.Layer)
	case f.Loop != nil && !*f.Loop:
		return nil, errors.New("loop is written only for a stance, as true")
	case f.Hold != nil && !*f.Hold:
		return nil, errors.New("hold is written only to hold the last pose, as true")
	case f.Loop != nil:
		return readLoop(&f)
	case f.BlendMS != nil:
		return nil, errors.New("blend_ms is for a stance that loops, not an action")
	case f.Phases == nil && f.HitMS == nil:
		return readOnce(&f)
	case f.Phases == nil:
		return nil, errors.New("no phases: a clip with a hit_ms has phases; a clip that does not hit has neither")
	case f.Phases.WindUp == nil || f.Phases.Strike == nil || f.Phases.Recover == nil:
		return nil, errors.New("phases needs windup_ms, strike_ms and recover_ms")
	}
	a := &Action{Name: *f.Action, Full: *f.Layer == "full", Hold: f.Hold != nil}
	for _, p := range []struct {
		name string
		ms   float64
		to   *float64
	}{{"windup_ms", *f.Phases.WindUp, &a.WindUp}, {"strike_ms", *f.Phases.Strike, &a.Strike}, {"recover_ms", *f.Phases.Recover, &a.Recover}} {
		if !(p.ms > 0) || math.IsInf(p.ms, 0) {
			return nil, fmt.Errorf("%s is %v: it is a time above 0", p.name, p.ms)
		}
		*p.to = p.ms / 1000
	}
	if f.HitMS == nil {
		return nil, errors.New("no hit_ms: when the hit lands, in the strike, even for an action that reaches nothing; a clip that does not hit has neither phases nor hit_ms")
	}
	a.Hit = *f.HitMS / 1000
	if !(a.Hit >= a.WindUp && a.Hit <= a.WindUp+a.Strike) {
		return nil, fmt.Errorf("hit_ms %v is not in the strike, from %v to %v", *f.HitMS, *f.Phases.WindUp, *f.Phases.WindUp+*f.Phases.Strike)
	}
	if err := readKeys(a, f.Keys, a.Length()); err != nil {
		return nil, err
	}
	if err := readFP(a, f.FirstPerson, a.Length()); err != nil {
		return nil, err
	}
	if err := a.readSounds(f.Events); err != nil {
		return nil, err
	}
	if err := readChain(a, f.Chain); err != nil {
		return nil, err
	}
	a.derive()
	return a, nil
}

// readLoop reads a stance that loops: keys, a blend time, and neither
// phases nor a hit. Its length is its last key's time.
func readLoop(f *clipFile) (*Action, error) {
	switch {
	case f.Phases != nil:
		return nil, errors.New("a stance that loops has no phases: its length is its last key's time")
	case f.HitMS != nil:
		return nil, errors.New("a stance that loops has no hit_ms")
	case f.Hold != nil:
		return nil, errors.New("a stance that loops has no hold: it never ends")
	case f.BlendMS == nil:
		return nil, errors.New("no blend_ms: how long the body takes to go into the stance and out of it")
	case !(*f.BlendMS >= 0 && *f.BlendMS <= 2000):
		return nil, fmt.Errorf("blend_ms is %v: it is from 0 to 2000", *f.BlendMS)
	}
	a := &Action{Name: *f.Action, Full: *f.Layer == "full", Loop: true, Blend: *f.BlendMS / 1000}
	if len(f.Keys) > 0 && f.Keys[len(f.Keys)-1].MS != nil {
		if end := *f.Keys[len(f.Keys)-1].MS; !(end > 0) {
			return nil, fmt.Errorf("key %d: a loop's last key is after 0 ms", len(f.Keys))
		}
	}
	if err := readKeys(a, f.Keys, -1); err != nil {
		return nil, err
	}
	if err := readFP(a, f.FirstPerson, a.Length()); err != nil {
		return nil, err
	}
	if err := a.readSounds(f.Events); err != nil {
		return nil, err
	}
	if err := readChain(a, f.Chain); err != nil {
		return nil, err
	}
	a.derive()
	return a, nil
}

// readOnce reads a clip that plays once and does not hit: keys, and
// neither phases nor a hit. Its length is its last key's time.
func readOnce(f *clipFile) (*Action, error) {
	a := &Action{Name: *f.Action, Full: *f.Layer == "full", NoHit: true, Hold: f.Hold != nil}
	if len(f.Keys) > 0 && f.Keys[len(f.Keys)-1].MS != nil {
		if end := *f.Keys[len(f.Keys)-1].MS; !(end > 0) {
			return nil, fmt.Errorf("key %d: the last key is after 0 ms", len(f.Keys))
		}
	}
	if err := readKeys(a, f.Keys, -1); err != nil {
		return nil, err
	}
	if err := readFP(a, f.FirstPerson, a.Length()); err != nil {
		return nil, err
	}
	if err := a.readSounds(f.Events); err != nil {
		return nil, err
	}
	if err := readChain(a, f.Chain); err != nil {
		return nil, err
	}
	a.derive()
	return a, nil
}

// readKeys reads a clip's keys into a. length is where the last key must
// be, or below 0 for anywhere after the key before it (a loop).
func readKeys(a *Action, keys []keyFile, length float64) error {
	f := struct{ Keys []keyFile }{keys}
	if len(f.Keys) < 2 { // two keys at least: the start and the end
		return errors.New("a clip needs at least two keys: its start and its end")
	}
	for i, kf := range f.Keys {
		k, err := readKey(kf, i == len(f.Keys)-1, a.Full)
		if err != nil {
			return fmt.Errorf("key %d: %w", i+1, err)
		}
		switch {
		case i == 0 && k.At != 0:
			return errors.New("key 1: the first key is at 0 ms")
		case i > 0 && !(k.At > a.Keys[i-1].At):
			return fmt.Errorf("key %d: at %v ms, not after the key before", i+1, *kf.MS)
		case i == len(f.Keys)-1 && length >= 0 && math.Abs(k.At-length) > 1e-9:
			return fmt.Errorf("key %d: the last key is at the end, %v ms", i+1, length*1000)
		}
		if i == len(f.Keys)-1 && length >= 0 {
			k.At = length // exactly, whatever the rounding of the sum
		}
		a.Keys = append(a.Keys, k)
	}
	return nil
}

// readKey reads one key of a clip. The last key has no easing: nothing
// comes after it.
func readKey(kf keyFile, last, full bool) (Key, error) {
	var k Key
	switch {
	case kf.MS == nil:
		return k, errors.New("no ms")
	case math.IsNaN(*kf.MS) || math.IsInf(*kf.MS, 0) || *kf.MS < 0:
		return k, fmt.Errorf("ms %v is not a time", *kf.MS)
	case kf.Joints == nil:
		return k, errors.New("no joints: write {} for a key that leaves every joint to the movement")
	case last && kf.Ease != nil:
		return k, errors.New("the last key has no ease: nothing comes after it")
	case !last && kf.Ease == nil:
		return k, fmt.Errorf("no ease: one of %s", strings.Join(eases[:], ", "))
	}
	k.At, k.Name = *kf.MS/1000, kf.Name
	if kf.Ease != nil {
		e, ok := easeNamed(*kf.Ease)
		if !ok {
			return k, fmt.Errorf("ease %q: one of %s", *kf.Ease, strings.Join(eases[:], ", "))
		}
		k.Ease = e
	}
	switch {
	case k.Ease == Curve && kf.Ease != nil && len(kf.Curve) != 4:
		return k, errors.New("ease curve needs \"curve\": [x1, y1, x2, y2], its two handles")
	case k.Ease != Curve && kf.Curve != nil:
		return k, errors.New("curve is written only with \"ease\": \"curve\"")
	case k.Ease == Curve:
		copy(k.Handles[:], kf.Curve)
		if err := CheckHandles(k.Handles); err != nil {
			return k, err
		}
	}
	for name, v := range kf.Joints {
		i := JointNamed(name)
		if i < 0 {
			return k, fmt.Errorf("no joint called %q", name)
		}
		j := &Joints[i]
		if j.Leg && !j.Shift && !full {
			return k, fmt.Errorf("%s moves the whole body: only a full layer may set it", name)
		}
		if lo, hi := j.Range(full); math.IsNaN(v) || math.IsInf(v, 0) || v < lo || v > hi {
			what := ""
			if j.adds(full) && !j.Adds {
				what = ", added to the movement in an upper layer"
			}
			return k, fmt.Errorf("%s is %v: it is from %v to %v%s", name, v, lo, hi, what)
		}
		k.vals[i], k.has[i] = j.ToInner(v), true
	}
	return k, nil
}

// WriteClip writes an action as a clip file, always the same way for the
// same action: the fields in a fixed order, the keys in time order, each
// key's joints in the order of Joints, two spaces for each level, and
// each number written short but read back exactly as it is held.
func WriteClip(a *Action) []byte {
	var b bytes.Buffer
	layer := "upper"
	if a.Full {
		layer = "full"
	}
	ms := func(s float64) string { return shortest(s*1000, func(v float64) float64 { return v / 1000 }, s) }
	fmt.Fprintf(&b, "{\n  \"$schema_version\": %d,\n  \"action\": %q,\n  \"layer\": %q,\n", clipVersion, a.Name, layer)
	switch {
	case a.Loop:
		fmt.Fprintf(&b, "  \"loop\": true,\n  \"blend_ms\": %s,\n", ms(a.Blend))
	case !a.NoHit:
		fmt.Fprintf(&b, "  \"phases\": {\n    \"windup_ms\": %s,\n    \"strike_ms\": %s,\n    \"recover_ms\": %s\n  },\n", ms(a.WindUp), ms(a.Strike), ms(a.Recover))
		fmt.Fprintf(&b, "  \"hit_ms\": %s,\n", ms(a.Hit))
	}
	if a.Hold && !a.Loop {
		b.WriteString("  \"hold\": true,\n")
	}
	b.WriteString(WriteSoundMarks(a.Sounds))
	b.WriteString("  \"keys\": [\n")
	keys := append([]Key(nil), a.Keys...)
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].At < keys[j].At })
	// The last key is at the end, whatever the rounding of the sum: the
	// sum of the phases as written, which reads back as the end.
	var end float64
	for _, p := range []float64{a.WindUp, a.Strike, a.Recover} {
		v, _ := strconv.ParseFloat(ms(p), 64)
		end += v
	}
	for i := range keys {
		k := &keys[i]
		at := ms(k.At)
		if i == len(keys)-1 && !a.Loop && !a.NoHit {
			at = strconv.FormatFloat(end, 'f', -1, 64)
		}
		fmt.Fprintf(&b, "    {\n      \"ms\": %s,\n", at)
		if k.Name != "" {
			nm, _ := json.Marshal(k.Name)
			fmt.Fprintf(&b, "      \"name\": %s,\n", nm)
		}
		if i < len(keys)-1 {
			fmt.Fprintf(&b, "      \"ease\": %q,\n", k.Ease.String())
			if k.Ease == Curve {
				fmt.Fprintf(&b, "      \"curve\": %s,\n", writeHandles(k.Handles))
			}
		}
		var set []string
		for j := range Joints {
			if k.has[j] {
				jt := &Joints[j]
				v := shortest(jt.FromInner(k.vals[j]), jt.ToInner, k.vals[j])
				set = append(set, fmt.Sprintf("        %q: %s", jt.Name, v))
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
	if len(a.FP) == 0 && len(a.Chain) == 0 {
		b.WriteString("  ]\n}\n")
		return b.Bytes()
	}
	last := strconv.FormatFloat(end, 'f', -1, 64)
	if a.Loop || a.NoHit {
		last = ms(a.Length())
	}
	b.WriteString("  ],\n")
	if len(a.FP) > 0 {
		writeFP(&b, a, ms, last)
		if len(a.Chain) > 0 {
			b.WriteString(",\n")
		}
	}
	if len(a.Chain) > 0 {
		writeChain(&b, a, ms)
	}
	b.WriteString("\n}\n")
	return b.Bytes()
}

// Shortest is shortest for code outside the package, such as a creature's
// clips: a number written as short as it can be while reading it back,
// through back, gives exactly want.
func Shortest(v float64, back func(float64) float64, want float64) string {
	return shortest(v, back, want)
}

// shortest writes a number in the file's unit as short as it can be while
// reading it back, through back, gives exactly want: the value as held.
// So a file the playground saves reads back as what it held, and saving
// it again writes the same bytes. (An angle set from a number of degrees,
// as every angle read from a file or typed in the editor is, can always
// be written so.)
func shortest(v float64, back func(float64) float64, want float64) string {
	for prec := 0; prec <= 17; prec++ {
		s := strconv.FormatFloat(v, 'f', prec, 64)
		if r, err := strconv.ParseFloat(s, 64); err == nil && back(r) == want {
			if s == "-0" {
				s = "0"
			}
			return s
		}
	}
	// No short decimal reads back exactly: one of the numbers next to v
	// does, written in full.
	up, down := v, v
	for range 64 {
		for _, x := range []float64{up, down} {
			if back(x) == want {
				return strconv.FormatFloat(x, 'f', -1, 64)
			}
		}
		up, down = math.Nextafter(up, math.Inf(1)), math.Nextafter(down, math.Inf(-1))
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// LoadClips reads every clip file in a folder of a file system, and checks
// that there is one for each built-in action and stance (Clips), each as
// it must be. A file with a name of its own is a new movement (Moves): its
// name is not one of the code's movements, and is written in small
// letters, digits, - and _. A version of a built-in clip (slash_v2.json
// holding "action": "slash") is left out: the game never plays one.
func LoadClips(fsys fs.FS) (map[string]*Action, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return nil, err
	}
	out := map[string]*Action{}
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return nil, err
		}
		if _, ok := versionOf(n, b); ok {
			continue // a design tool's version: never the game's clip
		}
		a, err := ReadClip(n, b)
		if err != nil {
			return nil, err
		}
		if Clips()[a.Name] == nil {
			// A new movement: any clip the format allows, with a name of
			// its own.
			if err := CheckMoveName(a.Name); err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
		} else if err := checkBuiltIn(n, a); err != nil {
			return nil, err
		}
		out[a.Name] = a
	}
	for name := range Clips() {
		if out[name] == nil {
			return nil, fmt.Errorf("no clip file for %s: it is %s.json", name, name)
		}
	}
	return out, nil
}

// CheckMoveName says why a new movement may not be called name, or nil:
// the name is not a built-in clip's or a movement of the code's, and is
// written in small letters, digits, - and _, starting with a letter.
func CheckMoveName(name string) error {
	switch {
	case Clips()[name] != nil:
		return fmt.Errorf("%s is a built-in action or stance: a new movement needs a name of its own", name)
	case codeMotions[name]:
		return fmt.Errorf("%s is a movement of the code: a new movement needs a name of its own", name)
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
		case i > 0 && (r >= '0' && r <= '9' || r == '-' || r == '_'):
		default:
			return fmt.Errorf("the action %q: a new movement's name is written in small letters, digits, - and _, starting with a letter", name)
		}
	}
	if name == "" {
		return errors.New("a new movement needs a name")
	}
	return nil
}

// NewMove gives a new movement's first clip: an upper layer that plays
// once for a length, in seconds, and does not hit, with a key at the
// start and one at the end that set nothing. So it shows the movement
// under it until joints are keyed.
func NewMove(name string, length float64) *Action {
	return &Action{Name: name, NoHit: true, Keys: []Key{{At: 0, Ease: InOut}, {At: length}}}
}

// UseClips puts actions read from clip files in place of the named
// actions' timing and keys, keeping what each hits. Every *Action handed
// out before (a weapon's skill, a movement) sees the new clip. The other
// clips become the new movements (Moves), in place of the last ones: one
// with the same name keeps its *Action, so it too sees the new clip.
func UseClips(clips map[string]*Action) {
	useMoves(clips)
	for name, a := range Clips() {
		c := clips[name]
		if c == nil {
			continue
		}
		a.WindUp, a.Strike, a.Recover, a.Hit = c.WindUp, c.Strike, c.Recover, c.Hit
		a.Keys, a.Full, a.Arms, a.Blend, a.FP = c.Keys, c.Full, c.Arms, c.Blend, c.FP
		a.Sounds, a.Chain = c.Sounds, c.Chain
	}
}

// useMoves makes the clips that are not built-in actions or stances the
// new movements, and puts each in Motions.
func useMoves(clips map[string]*Action) {
	builtIn := Clips()
	for name := range Moves {
		if clips[name] == nil || builtIn[name] != nil {
			delete(Moves, name)
			delete(Motions, name)
		}
	}
	defer useWeaponClips() // from the rest of the weapon each is of
	for name, c := range clips {
		if builtIn[name] != nil || codeMotions[name] {
			continue
		}
		a := Moves[name]
		if a == nil {
			a = &Action{}
			Moves[name] = a
		}
		*a = *c
		a.Name = name
		a.Steps = a.Full && !a.Loop && !a.NoHit // a weapon's skill (weaponclips.go)
		Motions[name] = moveMotion(a)
	}
}

// BuiltInClips reads the clip files built into the program.
func BuiltInClips() (map[string]*Action, error) {
	sub, err := fs.Sub(data.Animation, "animation")
	if err != nil {
		return nil, err
	}
	return LoadClips(sub)
}

func init() {
	clips, err := BuiltInClips()
	if err != nil {
		panic("emberkeep: the built-in clip files: " + err.Error())
	}
	UseClips(clips)
	// The blending file names clips, so it is read after them.
	b, err := BuiltInBlending()
	if err != nil {
		panic("emberkeep: the built-in blending file: " + err.Error())
	}
	UseBlending(b)
}

// writeHandles writes a curve's handles as the clip file holds them.
func writeHandles(h [4]float64) string {
	var parts []string
	for _, v := range h {
		parts = append(parts, shortest(v, func(x float64) float64 { return x }, v))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
