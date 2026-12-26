package impact

import (
	"encoding/json"
	"fmt"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// How a starter weapon's own hits are felt (#356), in
// data/effects/feel.json: the hit-stop and the camera shake of each of
// the Bow's, the Fire Staff's and the Ember Censer's hits on an enemy,
// crisp for an arrow, softer for the ticks of a placed circle and a
// burn, and none for a heal. The Sword & Shield's are the kinds of
// impact.json: light for a swing, heavy for the Shield Slam and the
// finisher on a target, ground for the slam in the ground. Reduced motion
// and the Screen shake setting apply to them as to every hit. See
// "Effect settings" in docs/animation.md.

// weaponFeelVersion is the version of feel.json this code reads.
const weaponFeelVersion = 1

// WeaponFeelFile is the file data/effects/feel.json.
type WeaponFeelFile struct {
	Version int `json:"$schema_version"`
	// Weapons are the starter weapons by family id.
	Weapons WeaponsFeelFile `json:"weapons"`
}

// WeaponsFeelFile is each starter weapon's feel, by family id. The
// Sword & Shield is not here: it is felt by the kinds of impact.json.
type WeaponsFeelFile struct {
	Bow         WeaponFeel `json:"bow"`
	FireStaff   WeaponFeel `json:"fire_staff"`
	EmberCenser WeaponFeel `json:"ember_censer"`
}

// WeaponFeel is one weapon's hits: its basic attack's hit (an arrow, a
// Lantern Bolt, an Ember Wave), its skill's (each tick of Rain of Arrows and
// Burning Ground; each heal of Ring of Embers), and for a weapon whose
// basic attack burns, each tick of the burn.
type WeaponFeel struct {
	Basic HitFeel  `json:"basic"`
	Skill HitFeel  `json:"skill"`
	Burn  *HitFeel `json:"burn,omitempty"`
}

// HitFeel is how one hit is felt: the hit-stop and the shake, in the
// units of impact.json's kinds.
type HitFeel struct {
	HoldMS  float64 `json:"hold_ms"`  // how long the body holds
	ShakePX float64 `json:"shake_px"` // how far the view shakes at its start, in pixels at 720 high
	ShakeMS float64 `json:"shake_ms"` // how long the shake lasts
}

// Feel gives the hit's feel in seconds and pixels.
func (h HitFeel) Feel() Feel {
	return Feel{Hold: h.HoldMS / 1000, Shake: h.ShakePX, Last: h.ShakeMS / 1000}
}

// ReadWeaponFeel reads a feel.json file. name is for messages.
func ReadWeaponFeel(name string, b []byte) (WeaponFeelFile, error) {
	var f WeaponFeelFile
	if _, err := strictjson.Version(b, weaponFeelVersion); err != nil {
		return WeaponFeelFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return WeaponFeelFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return WeaponFeelFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteWeaponFeel writes a feel.json file the same way every time.
func WriteWeaponFeel(f WeaponFeelFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // it holds only numbers
	}
	return append(b, '\n')
}

func (f *WeaponFeelFile) check() error {
	var problems []string
	for _, w := range []struct {
		id   string
		feel WeaponFeel
		burn bool
	}{{"bow", f.Weapons.Bow, false}, {"fire_staff", f.Weapons.FireStaff, true}, {"ember_censer", f.Weapons.EmberCenser, false}} {
		at := "weapons." + w.id
		problems = append(problems, w.feel.check(at)...)
		switch {
		case w.burn && w.feel.Burn == nil:
			problems = append(problems, at+": needs burn (its basic attack burns)")
		case !w.burn && w.feel.Burn != nil:
			problems = append(problems, at+": has burn, but its basic attack does not burn")
		}
	}
	return joined(problems)
}

// check checks a weapon's hits, named at in messages.
func (w WeaponFeel) check(at string) (problems []string) {
	hit := func(name string, h HitFeel) {
		amount := func(field string, x, most float64) {
			if !(x >= 0 && x <= most) {
				problems = append(problems, fmt.Sprintf("%s.%s is %v: from 0 to %v", name, field, x, most))
			}
		}
		// At most the Shield Slam's ground hit's limits: a weapon's hit is
		// never felt harder than the heaviest blow.
		amount("hold_ms", h.HoldMS, 150)
		amount("shake_px", h.ShakePX, 12)
		amount("shake_ms", h.ShakeMS, 400)
		if h.ShakePX > 0 && h.ShakeMS <= 0 {
			problems = append(problems, name+": a shake needs shake_ms")
		}
	}
	hit(at+".basic", w.Basic)
	hit(at+".skill", w.Skill)
	if w.Burn != nil {
		hit(at+".burn", *w.Burn)
	}
	return problems
}

// tunedWeaponFeel is the feel.json in use.
var tunedWeaponFeel WeaponFeelFile

// TunedWeaponFeel gives the feel.json in use.
func TunedWeaponFeel() WeaponFeelFile { return tunedWeaponFeel }

// UseWeaponFeel puts a feel.json in use. It must have been read with
// ReadWeaponFeel.
func UseWeaponFeel(f WeaponFeelFile) { tunedWeaponFeel = f }

// WeaponHit is which of a weapon's hits it is.
type WeaponHit int

const (
	BasicHit WeaponHit = iota // its basic attack's hit
	SkillHit                  // its skill's: a tick of a placed circle, or a heal
	BurnHit                   // a tick of its basic attack's burn
)

// FeelOf gives how a starter weapon's hit is felt, by the weapon's family
// id, and false for a weapon with no feel of its own (the Sword &
// Shield's are the kinds of impact.json). A burn of a weapon with no burn
// is felt as its basic hit.
func FeelOf(family string, hit WeaponHit) (Feel, bool) {
	var w WeaponFeel
	switch family {
	case "bow":
		w = tunedWeaponFeel.Weapons.Bow
	case "fire_staff":
		w = tunedWeaponFeel.Weapons.FireStaff
	case "ember_censer":
		w = tunedWeaponFeel.Weapons.EmberCenser
	default:
		own := weaponEffects[family].Feel
		if own == nil {
			return Feel{}, false
		}
		w = *own
	}
	switch {
	case hit == SkillHit:
		return w.Skill.Feel(), true
	case hit == BurnHit && w.Burn != nil:
		return w.Burn.Feel(), true
	}
	return w.Basic.Feel(), true
}

// BuiltInWeaponFeel reads the feel.json built into the program.
func BuiltInWeaponFeel() (WeaponFeelFile, error) {
	b, err := data.Effects.ReadFile("effects/feel.json")
	if err != nil {
		return WeaponFeelFile{}, err
	}
	return ReadWeaponFeel("feel.json", b)
}
