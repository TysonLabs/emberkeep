package pose

import (
	"bytes"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
)

// slashV2 gives the slash's clip file with the arm at its hit key turned to
// 33°, as a design tool's other take on it would be.
func slashV2(t *testing.T) []byte {
	t.Helper()
	a, err := ReadClip("slash.json", WriteClip(Slash))
	if err != nil {
		t.Fatal(err)
	}
	i := a.KeyAt(a.Hit)
	if i < 0 {
		t.Fatal("no key at the slash's hit")
	}
	if err := a.KeyJoint(i, JointNamed("ArmR"), 33, Pose{}); err != nil {
		t.Fatal(err)
	}
	return WriteClip(a)
}

// builtInFolder gives the built-in clip files as a folder, with more files.
func builtInFolder(t *testing.T, more map[string][]byte) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	for name, a := range Clips() {
		out[name+".json"] = &fstest.MapFile{Data: WriteClip(a)}
	}
	for name, b := range more {
		out[name] = &fstest.MapFile{Data: b}
	}
	return out
}

// A version of a clip in a folder never takes the clip's place: LoadClips
// leaves it out, even one with a mistake in it, and LoadVersions reads it
// by its own name.
func TestAVersionNeverReplacesItsClip(t *testing.T) {
	v2 := slashV2(t)
	broken := bytes.Replace(v2, []byte(`"layer": "upper"`), []byte(`"layer": "sideways"`), 1)
	if bytes.Equal(broken, v2) {
		t.Fatal("the test's broken version is not broken")
	}
	for _, folder := range []fstest.MapFS{
		builtInFolder(t, map[string][]byte{"slash_v2.json": v2}),
		builtInFolder(t, map[string][]byte{"slash_v2.json": v2, "slash_bad.json": broken}),
	} {
		clips, err := LoadClips(folder)
		if err != nil {
			t.Fatal(err)
		}
		if clips["slash_v2"] != nil || clips["slash_bad"] != nil {
			t.Error("a version was read as a clip of its own")
		}
		if got, want := string(WriteClip(clips["slash"])), string(WriteClip(Slash)); got != want {
			t.Error("the version took the slash's place")
		}
	}
	vs, err := LoadVersions(builtInFolder(t, map[string][]byte{"slash_v2.json": v2}))
	if err != nil || len(vs) != 1 || vs["slash_v2"] == nil || vs["slash_v2"].Name != "slash" {
		t.Fatalf("versions %v, %v", vs, err)
	}
	if _, err := LoadVersions(builtInFolder(t, map[string][]byte{"slash_bad.json": broken})); err == nil || !strings.Contains(err.Error(), "slash_bad.json") {
		t.Errorf("a broken version: %v", err)
	}
	// A file named after a clip with a tag, holding its own name, is a new
	// movement as before.
	move := bytes.Replace(v2, []byte(`"action": "slash"`), []byte(`"action": "slash_two"`), 1)
	clips, err := LoadClips(builtInFolder(t, map[string][]byte{"slash_two.json": move}))
	if err != nil || clips["slash_two"] == nil {
		t.Errorf("a new movement named slash_two: %v", err)
	}
}

// A truncated version still has enough of its header to identify it. The
// game leaves it out while the design-tool reader reports its bad JSON.
func TestTheGameIgnoresATruncatedVersion(t *testing.T) {
	broken := []byte(`{"$schema_version":1,"action":"slash",`)
	folder := builtInFolder(t, map[string][]byte{"slash_draft.json": broken})
	clips, err := LoadClips(folder)
	if err != nil {
		t.Fatalf("the game's reader used a truncated version: %v", err)
	}
	if clips["slash"] == nil {
		t.Fatal("the version displaced the built-in slash")
	}
	if has, err := HasClipFiles(fstest.MapFS{"slash_draft.json": {Data: broken}}); err != nil || has {
		t.Fatalf("the truncated version was treated as a clip file: %v %v", has, err)
	}
	if _, err := LoadVersions(folder); err == nil || !strings.Contains(err.Error(), "slash_draft.json") {
		t.Fatalf("the design-tool reader did not report the truncated version: %v", err)
	}
}

// A folder of versions alone has no clip files: it plays the built-in
// clips.
func TestAFolderOfVersionsHasNoClipFiles(t *testing.T) {
	if has, err := HasClipFiles(fstest.MapFS{"slash_v2.json": {Data: slashV2(t)}}); err != nil || has {
		t.Errorf("versions alone: %v %v", has, err)
	}
	if has, err := HasClipFiles(builtInFolder(t, nil)); err != nil || !has {
		t.Errorf("the clips: %v %v", has, err)
	}
}

// A version is named after its clip, "_" and a tag, and is no movement
// already; it is read as its clip's file is.
func TestVersionNamesAndReading(t *testing.T) {
	for _, c := range []struct{ clip, name, says string }{
		{"slash", "slash_v2", ""},
		{"slash", "slash_rekey-1", ""},
		{"slash", "slash", "a tag"},
		{"slash", "chop_v2", "a tag"},
		{"slash", "slash_V2", "small letters"},
		{"walk", "walk_v2", "not a built-in"},
	} {
		err := CheckVersionName(c.clip, c.name)
		if (c.says == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.says)) {
			t.Errorf("%s of %s: %v, want %q", c.name, c.clip, err, c.says)
		}
	}
	if _, err := ReadVersion("x.json", "chop", slashV2(t)); err == nil || !strings.Contains(err.Error(), `not "chop"`) {
		t.Errorf("a slash read as a chop: %v", err)
	}
	ready, _ := data.Animation.ReadFile("animation/ready.json")
	asSlash := bytes.Replace(ready, []byte(`"action": "ready"`), []byte(`"action": "slash"`), 1)
	if _, err := ReadVersion("slash_loop.json", "slash", asSlash); err == nil || !strings.Contains(err.Error(), "does not loop") {
		t.Errorf("a slash that loops: %v", err)
	}
}

// A version in use is a movement of its own name: its clip's movement,
// playing the version, hitting as its clip hits. The clip is not
// touched, and a version taken out of use leaves Motions.
func TestAVersionIsAMovementBesideItsClip(t *testing.T) {
	t.Cleanup(func() {
		if err := UseVersions(nil); err != nil {
			t.Fatal(err)
		}
	})
	was := string(WriteClip(Slash))
	a, err := ReadVersion("slash_v2.json", "slash", slashV2(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := UseVersions(map[string]*Action{"slash_v2": a}); err != nil {
		t.Fatal(err)
	}
	m, ok := Motions["slash_v2"]
	if !ok || m.Act == nil || m.Act == Slash || m.Act.Version != "slash_v2" || m.Act.Name != "slash" {
		t.Fatalf("the version's movement: %+v", m)
	}
	if m.Act.Reach != Slash.Reach || m.Act.Arc != Slash.Arc || m.Lead != Motions["slash"].Lead {
		t.Error("the version does not hit or start as its clip")
	}
	if got, _ := m.Act.Keys[m.Act.KeyAt(m.Act.Hit)].Value(JointNamed("ArmR")); got != 33 {
		t.Errorf("the version's arm at the hit is %v, want 33", got)
	}
	if Motions["slash"].Act != Slash || string(WriteClip(Slash)) != was {
		t.Error("putting the version in use changed the slash")
	}
	if m.Act.File() != "slash_v2.json" || m.Act.ReadSaved(WriteClip(m.Act)) != nil || Slash.File() != "slash.json" {
		t.Error("the version is not saved as its own file")
	}
	held := m.Act
	if err := UseVersions(map[string]*Action{"slash_v2": a}); err != nil || Motions["slash_v2"].Act != held {
		t.Error("reading the version again gave a new action")
	}
	if err := UseVersions(nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := Motions["slash_v2"]; ok || Versions["slash_v2"] != nil {
		t.Error("a version taken out of use is still a movement")
	}
	if err := UseVersions(map[string]*Action{"slash": a}); err == nil {
		t.Error("a version named as its clip was put in use")
	}
}
