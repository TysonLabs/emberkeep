package pose

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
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
	Version *int       `json:"$schema_version"`
	Action  *string    `json:"action"`
	Layer   *string    `json:"layer"`
	Phases  *phaseFile `json:"phases"`
	HitMS   *float64   `json:"hit_ms"`
	Keys    []keyFile  `json:"keys"`
}

type phaseFile struct {
	WindUp  *float64 `json:"windup_ms"`
	Strike  *float64 `json:"strike_ms"`
	Recover *float64 `json:"recover_ms"`
}

type keyFile struct {
	MS     *float64           `json:"ms"`
	Name   string             `json:"name"`
	Ease   *string            `json:"ease"`
	Joints map[string]float64 `json:"joints"`
}

// ReadClip reads an action from a clip file. name is the file's name, for
// messages; the action must be called the same, without ".json".
func ReadClip(name string, b []byte) (*Action, error) {
	a, err := readClip(name, b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return a, nil
}

func readClip(name string, b []byte) (*Action, error) {
	if err := noTwinKeys(b); err != nil {
		return nil, err
	}
	if err := exactFieldNames(b); err != nil {
		return nil, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var f clipFile
	if err := d.Decode(&f); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("more after the clip")
	}
	switch {
	case f.Version == nil:
		return nil, errors.New("no $schema_version")
	case *f.Version != clipVersion:
		return nil, fmt.Errorf("$schema_version %d: this game reads version %d", *f.Version, clipVersion)
	case f.Action == nil:
		return nil, errors.New("no action")
	case *f.Action+".json" != path.Base(name):
		return nil, fmt.Errorf("the action is %q, but a clip file is named after its action", *f.Action)
	case f.Layer == nil:
		return nil, errors.New("no layer: upper or full")
	case *f.Layer != "upper" && *f.Layer != "full":
		return nil, fmt.Errorf("layer %q: it is upper or full", *f.Layer)
	case f.Phases == nil || f.Phases.WindUp == nil || f.Phases.Strike == nil || f.Phases.Recover == nil:
		return nil, errors.New("phases needs windup_ms, strike_ms and recover_ms")
	}
	a := &Action{Name: *f.Action, Full: *f.Layer == "full"}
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
		return nil, errors.New("no hit_ms: when the hit lands, in the strike, even for an action that reaches nothing")
	}
	a.Hit = *f.HitMS / 1000
	if !(a.Hit >= a.WindUp && a.Hit <= a.WindUp+a.Strike) {
		return nil, fmt.Errorf("hit_ms %v is not in the strike, from %v to %v", *f.HitMS, *f.Phases.WindUp, *f.Phases.WindUp+*f.Phases.Strike)
	}
	if len(f.Keys) < 2 {
		return nil, errors.New("a clip needs at least two keys: its start and its end")
	}
	length := a.Length()
	for i, kf := range f.Keys {
		k, err := readKey(kf, i == len(f.Keys)-1, a.Full)
		if err != nil {
			return nil, fmt.Errorf("key %d: %w", i+1, err)
		}
		switch {
		case i == 0 && k.At != 0:
			return nil, errors.New("key 1: the first key is at 0 ms")
		case i > 0 && !(k.At > a.Keys[i-1].At):
			return nil, fmt.Errorf("key %d: at %v ms, not after the key before", i+1, *kf.MS)
		case i == len(f.Keys)-1 && math.Abs(k.At-length) > 1e-9:
			return nil, fmt.Errorf("key %d: the last key is at the end, %v ms", i+1, length*1000)
		}
		if i == len(f.Keys)-1 {
			k.At = length // exactly, whatever the rounding of the sum
		}
		a.Keys = append(a.Keys, k)
	}
	for side, names := range armJoints {
		for i := range a.Keys {
			a.Arms[side] = a.Arms[side] || a.Keys[i].setsAny(names[:]...)
		}
	}
	return a, nil
}

// exactFieldNames checks object field names before decoding into structs.
// encoding/json also matches struct fields without regard to case, which
// would otherwise let a misspelling such as "Action" pass strict loading.
func exactFieldNames(b []byte) error {
	var clip map[string]json.RawMessage
	if err := json.Unmarshal(b, &clip); err != nil {
		return nil // the typed decoder below gives the syntax or type error
	}
	if unknown := unknownField(clip, "$schema_version", "action", "layer", "phases", "hit_ms", "keys"); unknown != "" {
		return fmt.Errorf("unknown field %q", unknown)
	}
	if raw := clip["phases"]; raw != nil {
		var phases map[string]json.RawMessage
		if json.Unmarshal(raw, &phases) == nil {
			if unknown := unknownField(phases, "windup_ms", "strike_ms", "recover_ms"); unknown != "" {
				return fmt.Errorf("phases: unknown field %q", unknown)
			}
		}
	}
	if raw := clip["keys"]; raw != nil {
		var keys []json.RawMessage
		if json.Unmarshal(raw, &keys) == nil {
			for i, raw := range keys {
				var key map[string]json.RawMessage
				if json.Unmarshal(raw, &key) == nil {
					if unknown := unknownField(key, "ms", "name", "ease", "joints"); unknown != "" {
						return fmt.Errorf("key %d: unknown field %q", i+1, unknown)
					}
				}
			}
		}
	}
	return nil
}

func unknownField(fields map[string]json.RawMessage, allowed ...string) string {
	for name := range fields {
		known := false
		for _, want := range allowed {
			known = known || name == want
		}
		if !known {
			return name
		}
	}
	return ""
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
	for name, v := range kf.Joints {
		i := JointNamed(name)
		if i < 0 {
			return k, fmt.Errorf("no joint called %q", name)
		}
		j := &Joints[i]
		switch {
		case j.Leg && !full:
			return k, fmt.Errorf("%s moves the legs: only a full layer may set it", name)
		case math.IsNaN(v) || math.IsInf(v, 0) || v < j.Lo || v > j.Hi:
			return k, fmt.Errorf("%s is %v: it is from %v to %v", name, v, j.Lo, j.Hi)
		}
		k.vals[i], k.has[i] = j.ToInner(v), true
	}
	return k, nil
}

// noTwinKeys reports an error when an object in a JSON document has the
// same name twice: encoding/json keeps the last one, so the first would be
// lost without a word.
func noTwinKeys(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	type frame struct {
		object bool
		names  map[string]bool
		key    bool // the next token in an object is a name
	}
	var stack []*frame
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		var top *frame
		if len(stack) > 0 {
			top = stack[len(stack)-1]
		}
		if top != nil && top.object && top.key {
			if name, ok := t.(string); ok {
				if top.names[name] {
					return fmt.Errorf("%q is written twice in one object", name)
				}
				top.names[name] = true
				top.key = false
				continue
			}
		}
		switch t {
		case json.Delim('{'):
			stack = append(stack, &frame{object: true, names: map[string]bool{}, key: true})
			continue
		case json.Delim('['):
			stack = append(stack, &frame{})
			continue
		case json.Delim('}'), json.Delim(']'):
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 && stack[len(stack)-1].object {
			stack[len(stack)-1].key = true // a value ended; a name comes next
		}
	}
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
	fmt.Fprintf(&b, "  \"phases\": {\n    \"windup_ms\": %s,\n    \"strike_ms\": %s,\n    \"recover_ms\": %s\n  },\n", ms(a.WindUp), ms(a.Strike), ms(a.Recover))
	fmt.Fprintf(&b, "  \"hit_ms\": %s,\n", ms(a.Hit))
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
		if i == len(keys)-1 {
			at = strconv.FormatFloat(end, 'f', -1, 64)
		}
		fmt.Fprintf(&b, "    {\n      \"ms\": %s,\n", at)
		if k.Name != "" {
			nm, _ := json.Marshal(k.Name)
			fmt.Fprintf(&b, "      \"name\": %s,\n", nm)
		}
		if i < len(keys)-1 {
			fmt.Fprintf(&b, "      \"ease\": %q,\n", k.Ease.String())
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
	b.WriteString("  ]\n}\n")
	return b.Bytes()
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
// that there is one for each action with a name and none for an action
// that does not exist.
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
		a, err := ReadClip(n, b)
		if err != nil {
			return nil, err
		}
		if Actions[a.Name] == nil {
			return nil, fmt.Errorf("%s: there is no action called %q", n, a.Name)
		}
		out[a.Name] = a
	}
	for name := range Actions {
		if out[name] == nil {
			return nil, fmt.Errorf("no clip file for %s: it is %s.json", name, name)
		}
	}
	return out, nil
}

// UseClips puts actions read from clip files in place of the named
// actions' timing and keys, keeping what each hits. Every *Action handed
// out before (a weapon's skill, a movement) sees the new clip.
func UseClips(clips map[string]*Action) {
	for name, a := range Actions {
		c := clips[name]
		if c == nil {
			continue
		}
		a.WindUp, a.Strike, a.Recover, a.Hit = c.WindUp, c.Strike, c.Recover, c.Hit
		a.Keys, a.Full, a.Arms = c.Keys, c.Full, c.Arms
	}
}

func init() {
	sub, err := fs.Sub(data.Animation, "animation")
	if err == nil {
		var clips map[string]*Action
		if clips, err = LoadClips(sub); err == nil {
			UseClips(clips)
			return
		}
	}
	panic("emberkeep: the built-in clip files: " + err.Error())
}
