package pose

import (
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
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

func TestAClipOrBlendingFileOfAnotherVersionIsRefused(t *testing.T) {
	clip, err := data.Animation.ReadFile("animation/slash.json")
	if err != nil {
		t.Fatal(err)
	}
	for says, b := range versionCases(t, clip) {
		_, err := ReadClip("animation/slash.json", b)
		if err == nil || !strings.Contains(err.Error(), "animation/slash.json: "+says+"1") {
			t.Errorf("clip: got %v, want the file and %q", err, says+"1")
		}
		if _, err := ReadVersion("slash_v2.json", "slash", b); err == nil || !strings.Contains(err.Error(), "slash_v2.json: "+says+"1") {
			t.Errorf("version: got %v, want the file and %q", err, says+"1")
		}
	}
	blend, err := data.Blending.ReadFile(BlendingFile)
	if err != nil {
		t.Fatal(err)
	}
	clips, err := BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	for says, b := range versionCases(t, blend) {
		_, err := ReadBlending(BlendingFile, b, clips)
		if err == nil || !strings.Contains(err.Error(), BlendingFile+": "+says+"1") {
			t.Errorf("blending: got %v, want the file and %q", err, says+"1")
		}
	}
}
