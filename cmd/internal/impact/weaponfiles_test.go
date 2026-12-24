package impact

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// aWeaponsFile gives a weapon's effects file with one ability, made of an
// emitter abilities.json has.
func aWeaponsFile(t *testing.T, name string, more string) []byte {
	t.Helper()
	f, err := BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	e, err := json.Marshal(f.Abilities["spin_slash"].Emitters)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(`{"$schema_version": 1, "feel": {"basic": {"hold_ms": 60, "shake_px": 4, "shake_ms": 120}, "skill": {"hold_ms": 90, "shake_px": 6, "shake_ms": 200}},
		"abilities": {"` + name + `": {"about": "a sweep", "stage": {"where": "self", "best_s": 0.3}, "emitters": ` + string(e) + `}}` + more + `}`)
}

// A weapon's own file is found by its name, and its feel and its effects are
// in use beside the first weapons', whichever is read last.
func TestAWeaponsOwnEffects(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	was := weaponEffects
	weaponEffects = map[string]WeaponEffectsFile{} // whatever the weapons have by now
	readyAbilities()
	t.Cleanup(func() { weaponEffects = was; readyAbilities() })
	files, err := weaponFiles(fstest.MapFS{"effects/weapons/great_axe.json": {}, "effects/abilities.json": {}})
	if err != nil || len(files) != 1 || files[0].Name != "weapons/great_axe.json" {
		t.Fatalf("found %+v, %v", files, err)
	}
	if _, ok := FeelOf("great_axe", BasicHit); ok || HasAbility("axe_sweep") {
		t.Fatal("it has effects before its file is read")
	}
	use, err := files[0].Read("great_axe.json", aWeaponsFile(t, "axe_sweep", ""))
	if err != nil {
		t.Fatal(err)
	}
	use()
	if f, ok := FeelOf("great_axe", SkillHit); !ok || f.Hold != 0.09 {
		t.Errorf("its skill is felt as %+v, %v", f, ok)
	}
	if f, ok := FeelOf("great_axe", BurnHit); !ok || f.Hold != 0.06 {
		t.Errorf("with no burn, a burn is felt as %+v, %v", f, ok)
	}
	UseAbilities(TunedAbilities())
	names, of, all := WeaponAbilities()
	if !HasAbility("axe_sweep") || !HasAbility("spin_slash") || !slices.Contains(names, "axe_sweep") || of["axe_sweep"] != "great_axe" || all["axe_sweep"].About != "a sweep" {
		t.Errorf("the abilities are %v of %v", names, of)
	}
}

func TestAWrongWeaponsEffectsFileIsRefused(t *testing.T) {
	for says, b := range map[string][]byte{
		"is no weapon":             nil,
		"a name abilities.json":    aWeaponsFile(t, "spin_slash", ""),
		"a stage with where":       []byte(strings.Replace(string(aWeaponsFile(t, "x", "")), `"self"`, `"moon"`, 1)),
		"feel.basic.hold_ms is 60": []byte(strings.Replace(string(aWeaponsFile(t, "x", "")), `"hold_ms": 60`, `"hold_ms": 6000`, 1)),
		"unknown field":            aWeaponsFile(t, "x", `, "colour": 1`),
	} {
		id := "great_axe"
		if b == nil {
			id, b = "great_ax", aWeaponsFile(t, "x", "")
		}
		if _, err := ReadWeaponEffects("f.json", id, b); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("got %v, want %q", err, says)
		}
	}
}

// No two weapons' files name the same ability.
func TestTheWeaponsAbilitiesHaveTheirOwnNames(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	of := map[string]string{}
	for id, f := range weaponEffects {
		for name := range f.Abilities {
			if of[name] != "" {
				t.Errorf("%s is of %s and of %s", name, of[name], id)
			}
			of[name] = id
		}
	}
}
