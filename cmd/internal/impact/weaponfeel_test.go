package impact

import (
	"bytes"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// The shipped feel.json (#356) reads back as written, and gives each
// starter weapon its own feel: crisp for an arrow, harder for a Fire
// Bolt, softer for the ticks, none for a heal, and never harder than the
// Shield Slam on a target (impact.json's heavy).
func TestTheWeaponsFeelTheirOwn(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/feel.json")
	if err != nil {
		t.Fatal(err)
	}
	f, err := ReadWeaponFeel("feel.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteWeaponFeel(f); !bytes.Equal(got, b) {
		t.Errorf("feel.json is not written as it is read:\n%s", got)
	}
	was := tunedWeaponFeel
	defer UseWeaponFeel(was)
	UseWeaponFeel(f)
	s, err := BuiltInSettings()
	if err != nil {
		t.Fatal(err)
	}
	heavy := s.Kinds.Heavy
	for _, fam := range []string{"bow", "fire_staff", "ember_censer"} {
		for _, h := range []WeaponHit{BasicHit, SkillHit, BurnHit} {
			got, ok := FeelOf(fam, h)
			if !ok {
				t.Fatalf("%s has no feel", fam)
			}
			if got.Hold > heavy.HoldMS/1000 || got.Shake > heavy.ShakePX {
				t.Errorf("%s hit %d is felt harder than the Shield Slam: %+v", fam, h, got)
			}
		}
		basic, _ := FeelOf(fam, BasicHit)
		skill, _ := FeelOf(fam, SkillHit)
		if !(basic.Hold > 0) || skill.Hold != 0 {
			t.Errorf("%s: the basic hit holds %v, a tick or a heal %v: want a hold, then none", fam, basic.Hold, skill.Hold)
		}
	}
	if heal, _ := FeelOf("ember_censer", SkillHit); heal != (Feel{}) {
		t.Errorf("a heal is felt as %+v: want nothing", heal)
	}
	if _, ok := FeelOf("sword_shield", BasicHit); ok {
		t.Error("the Sword & Shield is felt by impact.json's kinds, not feel.json")
	}
	if bow, _ := FeelOf("bow", BurnHit); bow != (f.Weapons.Bow.Basic.Feel()) {
		t.Errorf("a burn of the Bow, which has none, is felt as %+v", bow)
	}
}

func TestAWrongFeelFileIsRefused(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/feel.json")
	if err != nil {
		t.Fatal(err)
	}
	good := string(b)
	for _, c := range []struct{ name, file, says string }{
		{"too long a hold", strings.Replace(good, `"hold_ms": 30`, `"hold_ms": 300`, 1), "weapons.bow.basic.hold_ms is 300"},
		{"a shake below 0", strings.Replace(good, `"shake_px": 1,`, `"shake_px": -1,`, 1), "weapons.bow.basic.shake_px is -1"},
		{"a shake with no time", strings.Replace(good, `"shake_ms": 60`, `"shake_ms": 0`, 1), "weapons.bow.basic: a shake needs shake_ms"},
		{"no burn for the staff", strings.Replace(good, `"burn"`, `"burnt"`, 1), "unknown field"},
		{"a weapon left out", strings.Replace(good, `"ember_censer"`, `"censer"`, 1), "unknown field"},
	} {
		if _, err := ReadWeaponFeel("feel.json", []byte(c.file)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.says)
		}
	}
	noBurn := strings.Replace(good, `"burn": {
        "hold_ms": 0,
        "shake_px": 0,
        "shake_ms": 0
      }`, `"burn": null`, 1)
	if _, err := ReadWeaponFeel("feel.json", []byte(noBurn)); err == nil {
		t.Error("a Fire Staff with no burn feel was read")
	}
}
