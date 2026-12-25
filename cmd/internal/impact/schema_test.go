package impact

import (
	"fmt"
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

func TestAnEffectFileOfAnotherVersionIsRefused(t *testing.T) {
	reads := map[string]int{"impact.json": settingsVersion, "vfx.json": vfxVersion, "emitters.json": emittersVersion, "marks.json": marksVersion, "feel.json": weaponFeelVersion, "carve.json": 1, "abilities.json": abilitiesVersion, "beats.json": beatsVersion, "loot.json": lootVersion}
	for _, f := range Files {
		if strings.HasPrefix(f.Name, weaponsDir) {
			reads[f.Name] = weaponEffectsVersion
		}
		b, err := data.Effects.ReadFile("effects/" + f.Name)
		if err != nil {
			t.Fatal(err)
		}
		for says, bad := range versionCases(t, b) {
			_, err := f.Read("effects/"+f.Name, bad)
			want := fmt.Sprintf("effects/%s: %s%d", f.Name, says, reads[f.Name])
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: got %v, want %q", f.Name, err, want)
			}
		}
	}
}
