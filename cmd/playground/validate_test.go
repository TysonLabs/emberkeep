package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dataFolder makes a data folder of files, by their path in it.
func dataFolder(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// shipped gives a shipped data file.
func shipped(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "data", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// shippedClips gives every shipped clip file of the player, by its path.
func shippedClips(t *testing.T) map[string][]byte {
	t.Helper()
	names, err := filepath.Glob(filepath.Join("..", "..", "data", "animation", "*.json"))
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	out := map[string][]byte{}
	for _, n := range names {
		out["animation/"+filepath.Base(n)] = shipped(t, "animation/"+filepath.Base(n))
	}
	return out
}

func TestTheShippedDataPasses(t *testing.T) {
	v := validate(filepath.Join("..", "..", "data"))
	if len(v.problems) > 0 || len(v.skipped) > 0 || len(v.unchecked) > 0 {
		t.Fatalf("problems %q, skipped %q, not checked %q", v.problems, v.skipped, v.unchecked)
	}
	var all int
	filepath.WalkDir(filepath.Join("..", "..", "data"), func(p string, d os.DirEntry, err error) error {
		if err == nil && filepath.Ext(p) == ".json" {
			all++
		}
		return nil
	})
	if v.checked != all {
		t.Errorf("checked %d files, the data folder has %d", v.checked, all)
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.HasPrefix(out.String(), "OK: ") || strings.Count(out.String(), "\n") != 1 {
		t.Errorf("printed %q, want one OK line", out.String())
	}
}

func TestABadFileFailsWithItsFileAndField(t *testing.T) {
	files := shippedClips(t)
	files["animation/slash.json"] = bytes.Replace(files["animation/slash.json"], []byte(`"hit_ms": 332`), []byte(`"hit_ms": 9999`), 1)
	files["effects/impact.json"] = bytes.Replace(shipped(t, "effects/impact.json"), []byte(`"hold_ms": 50`), []byte(`"hold_ms": -1`), 1)
	files["viewmodel/viewmodel.json"] = bytes.Replace(shipped(t, "viewmodel/viewmodel.json"), []byte(`"$schema_version": 1`), []byte(`"$schema_version": 7`), 1)
	files["codex/weapons.json"] = []byte(`{"category": {}}`)
	dir := dataFolder(t, files)
	v := validate(dir)
	for _, want := range []string{
		filepath.Join(dir, "animation", "slash.json") + ": hit_ms 9999",
		filepath.Join(dir, "effects", "impact.json") + ": kinds.light.hold_ms is -1",
		filepath.Join(dir, "viewmodel", "viewmodel.json") + ": $schema_version 7: this game reads version 1",
		filepath.Join(dir, "codex", "weapons.json") + ": no $schema_version",
		// Blending waits for good clips: the run fails already.
	} {
		found := false
		for _, p := range v.problems {
			found = found || strings.HasPrefix(p, want)
		}
		if !found {
			t.Errorf("no problem starting %q in %q", want, v.problems)
		}
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "problem: "+filepath.Join(dir, "animation", "slash.json")) || !strings.Contains(out.String(), "\nFAIL: ") {
		t.Errorf("printed %q", out.String())
	}
}

func TestAPartialFolderIsCheckedAndSaysWhatWasSkipped(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		"viewmodel/viewmodel.json": shipped(t, "viewmodel/viewmodel.json"),
		// A version (#227) alone: it plays beside the built-in clips.
		"animation/slash_v2.json": bytes.Replace(shipped(t, "animation/slash.json"), []byte(`"hit_ms": 332`), []byte(`"hit_ms": 330`), 1),
		"effects/impact.json":     shipped(t, "effects/impact.json"),
		"notes/todo.json":         []byte(`{}`),
	})
	v := validate(dir)
	if len(v.problems) > 0 || v.checked != 3 {
		t.Fatalf("problems %q, checked %d, want none and 3", v.problems, v.checked)
	}
	for _, want := range []string{"effects/vfx.json", "blending/blending.json", "codex/", "challenges/", "animation/<creature>/"} {
		if !strings.Contains(strings.Join(v.skipped, ","), want) {
			t.Errorf("skipped %q, want %s in it", v.skipped, want)
		}
	}
	if len(v.unchecked) != 1 || v.unchecked[0] != "notes/todo.json" {
		t.Errorf("not checked %q, want notes/todo.json", v.unchecked)
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "OK: "+dir+": 3 data files checked; skipped") {
		t.Errorf("printed %q", out.String())
	}
}

func TestABadVersionClipFails(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		"animation/slash_v2.json": bytes.Replace(shipped(t, "animation/slash.json"), []byte(`"hit_ms": 332`), []byte(`"hit_ms": 9999`), 1),
	})
	v := validate(dir)
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, "animation", "slash_v2.json")+": hit_ms 9999") {
		t.Errorf("problems %q", v.problems)
	}
}

func TestAFolderWithNoDataFails(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{"clips/slash.json": shipped(t, "animation/slash.json")})
	v := validate(dir)
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], "no data files") {
		t.Errorf("problems %q", v.problems)
	}
}

// without gives a shipped JSON file with fields taken out, each by its
// path ("kinds.stone").
func without(t *testing.T, name string, paths ...string) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(shipped(t, name), &doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		obj := doc
		parts := strings.Split(p, ".")
		for _, part := range parts[:len(parts)-1] {
			obj = obj[part].(map[string]any)
		}
		delete(obj, parts[len(parts)-1])
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Every field a file leaves out is a problem of its own, with the file
// and the field, in one run (#221): design fixed impact.json one field at
// a time before.
func TestEveryFieldLeftOutIsAProblem(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		"effects/impact.json": without(t, "effects/impact.json", "lights", "kinds.stone", "kinds.creature", "kinds.crystal",
			"ground_shape.release_line_blocks", "ground_shape.release_hold_ms", "ground_shape.release_fade_ms"),
		"effects/vfx.json": without(t, "effects/vfx.json", "decals", "shake.up_hz"),
	})
	v := validate(dir)
	impactFile, vfxFile := filepath.Join(dir, "effects", "impact.json"), filepath.Join(dir, "effects", "vfx.json")
	want := []string{
		impactFile + `: no "lights"`,
		impactFile + `: kinds: no "stone"`,
		impactFile + `: kinds: no "creature"`,
		impactFile + `: kinds: no "crystal"`,
		impactFile + `: ground_shape: no "release_line_blocks"`,
		impactFile + `: ground_shape: no "release_hold_ms"`,
		impactFile + `: ground_shape: no "release_fade_ms"`,
		vfxFile + `: no "decals"`,
		vfxFile + `: shake: no "up_hz"`,
	}
	if !slices.Equal(v.problems, want) {
		t.Errorf("problems\n%s\nwant\n%s", strings.Join(v.problems, "\n"), strings.Join(want, "\n"))
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "FAIL: "+dir+": 9 problems in 2 data files") {
		t.Errorf("printed %q", out.String())
	}
}
