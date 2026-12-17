package pose

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Clip versions (#220): a design tool's other take on a built-in clip, to
// play and compare beside it. A version is a clip file whose action is a
// built-in clip and whose file is named after it with a tag:
// slash_v2.json holds "action": "slash". The game never plays one:
// LoadClips leaves version files out, so slash_v2 never takes the place of
// slash. A tool puts versions in Motions with UseVersions, each as a
// movement of its own name.

// Versions are the versions in use, by name: each a copy of its built-in
// action, with the version's clip, and Version set to its name.
var Versions = map[string]*Action{}

// versionOf says whether a clip file of a folder is a version: its action
// is a built-in clip, and the file is named after it with "_" and a tag.
// It gives the clip's name. Only the action is read, so a version with a
// mistake in it is still left out of LoadClips: the game never reads one.
func versionOf(file string, b []byte) (clip string, ok bool) {
	var f struct {
		Action string `json:"action"`
	}
	if json.Unmarshal(b, &f) != nil {
		// A version may itself be malformed, but the game must still leave
		// it out. Clip files write action near the start, so recover that
		// field from the valid prefix when a later field or the tail is bad.
		dec := json.NewDecoder(bytes.NewReader(b))
		if token, err := dec.Token(); err != nil || token != json.Delim('{') {
			return "", false
		}
		for dec.More() {
			token, err := dec.Token()
			if err != nil {
				return "", false
			}
			name, ok := token.(string)
			if !ok {
				return "", false
			}
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return "", false
			}
			if name == "action" {
				if json.Unmarshal(raw, &f.Action) != nil {
					return "", false
				}
				break
			}
		}
	}
	base := strings.TrimSuffix(path.Base(file), ".json")
	if Clips()[f.Action] == nil || !strings.HasPrefix(base, f.Action+"_") {
		return "", false
	}
	// Classification is about this file, not what a previous folder read
	// left in Moves. The desired clip/version sets are checked together
	// before either is put in use.
	return f.Action, checkVersionName(f.Action, base, false) == nil
}

// IsVersion says whether a clip file of a folder is a version of a
// built-in clip, as LoadClips and LoadVersions tell them apart, and gives
// the clip's name. The playground's -validate uses it to read each file
// with the right reader.
func IsVersion(file string, b []byte) (clip string, ok bool) { return versionOf(file, b) }

// CheckVersionName says why a version of a clip may not be called name, or
// nil: it is the clip's name, "_" and a tag of small letters, digits, -
// and _, and it is no movement's name already.
func CheckVersionName(clip, name string) error {
	return checkVersionName(clip, name, Moves[name] != nil)
}

func checkVersionName(clip, name string, moveNamed bool) error {
	tag, ok := strings.CutPrefix(name, clip+"_")
	switch {
	case Clips()[clip] == nil:
		return fmt.Errorf("%s is not a built-in action or stance: only those have versions", clip)
	case !ok || tag == "":
		return fmt.Errorf("a version of %s is called %s_ and a tag, such as %s_v2", clip, clip, clip)
	case codeMotions[name] || Clips()[name] != nil || moveNamed:
		return fmt.Errorf("%s is a movement already: a version needs a name of its own", name)
	}
	for _, r := range tag {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return fmt.Errorf("the version %q: its tag is written in small letters, digits, - and _", name)
		}
	}
	return nil
}

// ReadVersion reads a version of a built-in clip from a clip file. name is
// the file's name, for messages; the file's action must be clip. It is
// checked as LoadClips checks the clip's own file: a stance stays a stance
// and an action an action, with phases and a hit.
func ReadVersion(name, clip string, b []byte) (*Action, error) {
	a, err := readClipNamed(name, b, false)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if a.Name != clip {
		return nil, fmt.Errorf("%s: the action is %q, not %q: a version of %s holds \"action\": %q", name, a.Name, clip, clip, clip)
	}
	if err := checkBuiltIn(name, a); err != nil {
		return nil, err
	}
	return a, nil
}

// checkBuiltIn checks a clip read for a built-in action or stance is one
// the game can play in its place.
func checkBuiltIn(file string, a *Action) error {
	shell := Clips()[a.Name]
	switch {
	case shell == nil:
		return fmt.Errorf("%s: %s is not a built-in action or stance", file, a.Name)
	case shell.Loop && !a.Loop:
		return fmt.Errorf("%s: %s is a stance: it loops (\"loop\": true, with blend_ms and no phases)", file, a.Name)
	case !shell.Loop && a.Loop:
		return fmt.Errorf("%s: %s is an action, with phases and a hit: it does not loop", file, a.Name)
	case a.NoHit:
		return fmt.Errorf("%s: %s is a built-in action: it has phases and a hit_ms, even if it reaches nothing", file, a.Name)
	case a.Hold:
		return fmt.Errorf("%s: %s is a built-in action: it has no hold, as the game ends it", file, a.Name)
	}
	return nil
}

// LoadVersions reads every version file in a folder of a file system
// (versionOf), by the version's name.
func LoadVersions(fsys fs.FS) (map[string]*Action, error) {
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
		clip, ok := versionOf(n, b)
		if !ok {
			continue
		}
		a, err := ReadVersion(n, clip, b)
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(n, ".json")] = a
	}
	return out, nil
}

// HasClipFiles says whether a folder holds a clip file that is not a
// version. One that holds only versions plays the built-in clips, with
// the versions beside them.
func HasClipFiles(fsys fs.FS) (bool, error) {
	names, err := fs.Glob(fsys, "*.json")
	if err != nil {
		return false, err
	}
	for _, n := range names {
		b, err := fs.ReadFile(fsys, n)
		if err != nil {
			return false, err
		}
		if _, ok := versionOf(n, b); !ok {
			return true, nil
		}
	}
	return false, nil
}

// UseVersions puts versions in use, in place of the last ones, each in
// Motions as a movement of its own name: its built-in clip's movement,
// playing the version. A version with the same name as one before keeps
// its *Action, so what holds it sees the new clip. What the action hits
// comes from the built-in action.
func UseVersions(vs map[string]*Action) error {
	if err := CheckVersions(vs); err != nil {
		return err
	}
	for name := range Versions {
		if vs[name] == nil {
			old := Versions[name]
			delete(Versions, name)
			m := Motions[name]
			if m.Act == old || m.Stance == old {
				delete(Motions, name)
			}
		}
	}
	for name, read := range vs {
		shell := Clips()[read.Name]
		v := Versions[name]
		if v == nil {
			v = &Action{}
			Versions[name] = v
		}
		*v = *shell // what it hits
		v.SetState(read.State())
		v.Version = name
		m := Motions[read.Name]
		if m.Act == shell {
			m.Act = v
		} else {
			m.Stance = v
		}
		Motions[name] = m
	}
	return nil
}

// CheckVersions says why versions cannot be put in use, or nil: each is
// named as a version of its clip (CheckVersionName), and its clip is a
// movement that plays it.
func CheckVersions(vs map[string]*Action) error {
	return checkVersions(vs, func(name string) bool { return Moves[name] != nil })
}

// CheckVersionsForClips checks versions against the clips about to be put
// in use. Unlike CheckVersions it does not mistake a move from the previous
// read for a collision when a watched file has become a version.
func CheckVersionsForClips(vs, clips map[string]*Action) error {
	return checkVersions(vs, func(name string) bool {
		return clips[name] != nil && Clips()[name] == nil
	})
}

func checkVersions(vs map[string]*Action, moveNamed func(string) bool) error {
	for name, a := range vs {
		if err := checkVersionName(a.Name, name, moveNamed(name)); err != nil {
			return err
		}
		shell := Clips()[a.Name]
		if m, ok := Motions[a.Name]; !ok || (m.Act != shell && m.Stance != shell) {
			return fmt.Errorf("%s: %s is not a movement that plays its clip, so it has no versions", name, a.Name)
		}
	}
	return nil
}

// File gives the name of the clip file an action is saved in: its own
// name, or a version's.
func (a *Action) File() string {
	if a.Version != "" {
		return a.Version + ".json"
	}
	return a.Name + ".json"
}

// ReadSaved reads back a clip file written for an action, as the folder
// will read it: a version as a version.
func (a *Action) ReadSaved(b []byte) error {
	if a.Version != "" {
		_, err := ReadVersion(a.File(), a.Name, b)
		return err
	}
	_, err := ReadClip(a.File(), b)
	return err
}
