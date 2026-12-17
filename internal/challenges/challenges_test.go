package challenges

import (
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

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

func TestEveryShippedTierLoads(t *testing.T) {
	tiers, errs := Load(data.Challenges, "challenges")
	for _, err := range errs {
		t.Error(err)
	}
	if len(tiers) == 0 || len(tiers[0].Challenges) == 0 {
		t.Fatalf("tiers: %v", tiers)
	}
}

func TestAChallengeFileOfAnotherVersionIsRefused(t *testing.T) {
	b, err := data.Challenges.ReadFile("challenges/spring.json")
	if err != nil {
		t.Fatal(err)
	}
	for says, bad := range versionCases(t, b) {
		tiers, errs := Load(fstest.MapFS{"challenges/spring.json": {Data: bad}}, "challenges")
		if len(tiers) != 0 || len(errs) != 1 || !strings.Contains(errs[0].Error(), "challenges/spring.json: "+says+"1") {
			t.Errorf("got %v, want the file and %q", errs, says+"1")
		}
	}
}
