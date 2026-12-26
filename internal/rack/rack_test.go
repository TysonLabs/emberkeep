package rack

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The game's rack has the four basic weapons, from left to right.
func TestTheRackHasTheFourBasicWeapons(t *testing.T) {
	got := Built()
	if len(got) != progress.Basics {
		t.Fatalf("%d weapons", len(got))
	}
	for i, c := range got {
		if c.Type != progress.Type(i) || !Has(c.Type) {
			t.Errorf("place %d has %v", i, c.Type)
		}
	}
	for _, f := range []progress.Type{progress.NoWeapon, progress.Spear, progress.Types, -7} {
		if Has(f) {
			t.Errorf("%d is on the rack", f)
		}
	}
}

func text(weapons string) []byte {
	return []byte(`{"$schema_version": 1, "note": "", "weapons": [` + weapons + `]}`)
}

// A weapon that is planned and not built is left out, not shown as broken.
func TestAPlannedWeaponIsLeftOut(t *testing.T) {
	b := text(`{"weapon": "bow", "line": "Far."}, {"weapon": "spear", "line": "Long."}, {"weapon": "fire_staff", "line": "Hot."}`)
	got, err := read(b, func(f progress.Type) bool { return f != progress.Spear })
	if err != nil || len(got) != 2 || got[0].Type != progress.Bow || got[1].Type != progress.FireStaff {
		t.Errorf("%v, %v", got, err)
	}
	if _, err := read(b, func(progress.Type) bool { return false }); err == nil {
		t.Error("an empty rack was read")
	}
}

func TestABadRackIsRefused(t *testing.T) {
	bow := `{"weapon": "bow", "line": "Far."}`
	for _, c := range []struct{ weapons, says string }{
		{``, "want 1 to 4"},
		{strings.Join([]string{bow, bow, bow, bow, bow}, ","), "want 1 to 4"},
		{`{"weapon": "spoon", "line": "Stir."}`, `no weapon type "spoon"`},
		{bow + "," + bow, "twice"},
		{`{"weapon": "bow", "line": " "}`, "letters"},
		{`{"weapon": "bow", "line": "` + strings.Repeat("a", maxLine+1) + `"}`, "letters"},
		{`{"weapon": "bow", "line": "Far.", "harm": 3}`, "harm"},
	} {
		if _, err := Read(File, text(c.weapons)); err == nil || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), File) {
			t.Errorf("%s: %v", c.weapons, err)
		}
	}
}
