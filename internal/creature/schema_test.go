package creature

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

// versionField is a data file's "$schema_version" and what follows it.
var versionField = regexp.MustCompile(`"\$schema_version":\s*\d+,\s*`)

// versionCases are a shipped file with no version, and with a version
// this game does not know and a field only that version has: the version
// is refused first, not the field.
func versionCases(t *testing.T, b []byte) map[string][]byte {
	t.Helper()
	if !versionField.Match(b) {
		t.Fatal("the file has no $schema_version to change")
	}
	return map[string][]byte{
		"no $schema_version: this game reads version ": versionField.ReplaceAllLiteral(b, nil),
		"$schema_version 99: this game reads version ": versionField.ReplaceAllLiteral(b, []byte(`"$schema_version": 99, "only_in_version_99": true, `)),
	}
}

func TestACreatureOrItsClipOfAnotherVersionIsRefused(t *testing.T) {
	clip, err := os.ReadFile("../../data/animation/cinderhound/lunge.json")
	if err != nil {
		t.Fatal(err)
	}
	for says, b := range versionCases(t, clip) {
		_, err := Cinderhound.ReadClip("lunge.json", b)
		if err == nil || !strings.Contains(err.Error(), "lunge.json: "+says+"1") {
			t.Errorf("clip: got %v, want the file and %q", err, says+"1")
		}
	}
	real := os.DirFS("../../models/creatures/sproutling")
	file, err := fs.ReadFile(real, File)
	if err != nil {
		t.Fatal(err)
	}
	for says, b := range versionCases(t, file) {
		folder := fstest.MapFS{File: {Data: b}}
		entries, err := fs.ReadDir(real, ".")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != File {
				vox, err := fs.ReadFile(real, e.Name())
				if err != nil {
					t.Fatal(err)
				}
				folder[e.Name()] = &fstest.MapFile{Data: vox}
			}
		}
		_, err = ReadKind(folder, "sproutling", nil, "")
		if err == nil || !strings.Contains(err.Error(), "sproutling/"+File+": "+says+"1") {
			t.Errorf("creature: got %v, want the file and %q", err, says+"1")
		}
	}
}
