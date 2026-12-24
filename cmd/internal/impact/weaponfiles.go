package impact

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Each later weapon's effects are a file of its own (#469, docs/weapons.md):
// data/effects/weapons/<id>.json has how its hits are felt, as feel.json has
// the first weapons', and its abilities' emitters, as abilities.json has
// theirs. The file alone names its abilities: there is no list to add to.

// weaponEffectsVersion is the version of a weapon's effects file this code
// reads.
const weaponEffectsVersion = 1

// WeaponEffectsFile is a file data/effects/weapons/<id>.json.
type WeaponEffectsFile struct {
	Version int `json:"$schema_version"`
	// Feel is how the weapon's hits are felt. Left out, they are felt by
	// the kinds of impact.json, as the Sword & Shield's.
	Feel *WeaponFeel `json:"feel,omitempty"`
	// Abilities are its effects, by a name no other weapon has.
	Abilities map[string]WeaponAbility `json:"abilities,omitempty"`
}

// WeaponAbility is one effect, and how the playground stages it
// (-vfx NAME, with dashes).
type WeaponAbility struct {
	About string       `json:"about"` // one line for the playground's list
	Stage AbilityStage `json:"stage"`
	AbilityFile
}

// AbilityStage is where an effect plays in the playground, and the skill of
// the weapon its sizes and times are from.
type AbilityStage struct {
	Skill string `json:"skill,omitempty"` // a skill's id, or "" for the basic attack
	// Where is self (round the character), dummy, front, dash, shot (from
	// the character to the dummy), fall (from the sky to the dummy) or gather
	// (at the hand while the body winds up).
	Where  string  `json:"where"`
	Radius float64 `json:"radius_blocks,omitempty"` // 0 for the skill's own
	Life   float64 `json:"seconds,omitempty"`       // 0 for the skill's own
	Best   float64 `json:"best_s"`                  // its clearest moment, for -vfx-sheet
}

// StageWheres are the places a stage may have.
var StageWheres = []string{"self", "dummy", "front", "dash", "shot", "fall", "gather"}

const weaponsDir = "weapons/"

// weaponEffects are the weapons' files in use, by weapon id.
var weaponEffects = map[string]WeaponEffectsFile{}

func init() {
	files, err := weaponFiles(data.Effects)
	if err != nil {
		panic(err) // the files are built in
	}
	Files = append(Files, files...)
	// The others are in use already: settings.go's init comes before this.
	for _, f := range files {
		use, err := f.BuiltIn()
		if err != nil {
			panic("emberkeep: a weapon's built-in effects: " + err.Error())
		}
		use()
	}
}

// weaponFiles gives the weapons' files there are, in name order.
func weaponFiles(from fs.FS) ([]File, error) {
	names, err := fs.Glob(from, "effects/"+weaponsDir+"*.json")
	var out []File
	for _, name := range names {
		id := strings.TrimSuffix(strings.TrimPrefix(name, "effects/"+weaponsDir), ".json")
		out = append(out, File{Name: weaponsDir + id + ".json", Read: func(path string, b []byte) (func(), error) {
			f, err := ReadWeaponEffects(path, id, b)
			return func() { UseWeaponEffects(id, f) }, err
		}})
	}
	return out, err
}

// ReadWeaponEffects reads a weapon's effects file. name is for messages.
func ReadWeaponEffects(name, id string, b []byte) (WeaponEffectsFile, error) {
	var f WeaponEffectsFile
	if _, err := strictjson.Version(b, weaponEffectsVersion); err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(id); err != nil {
		return WeaponEffectsFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteWeaponEffects writes a weapon's effects file the same way every time.
func WriteWeaponEffects(f WeaponEffectsFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // the file holds only numbers, strings and lists
	}
	return append(b, '\n')
}

func (f *WeaponEffectsFile) check(id string) error {
	if _, ok := progress.TypeByID(id); !ok {
		return fmt.Errorf("the file is named after %q, which is no weapon", id)
	}
	var problems []string
	if f.Feel != nil {
		problems = f.Feel.check("feel")
	}
	plain := map[string]AbilityFile{}
	for name, a := range f.Abilities {
		if slices.Contains(AbilityNames, name) {
			problems = append(problems, fmt.Sprintf("abilities.%s is a name abilities.json has", name))
		}
		if a.About == "" || !slices.Contains(StageWheres, a.Stage.Where) || !(a.Stage.Best > 0) || a.Stage.Radius < 0 || a.Stage.Life < 0 {
			problems = append(problems, fmt.Sprintf("abilities.%s needs about, and a stage with where (%s) and best_s over 0", name, strings.Join(StageWheres, ", ")))
		}
		plain[name] = a.AbilityFile
	}
	if len(plain) > 0 { // a weapon may have the shared effects alone
		problems = append(problems, checkAbilities(plain)...)
	}
	return joined(problems)
}

// UseWeaponEffects puts a weapon's effects in use, as UseAbilities does.
func UseWeaponEffects(id string, f WeaponEffectsFile) {
	weaponEffects[id] = f
	readyAbilities()
}

// WeaponAbilities gives the abilities of the weapons' own files in use, by
// name, and the weapon each is of.
func WeaponAbilities() (names []string, of map[string]string, all map[string]WeaponAbility) {
	of, all = map[string]string{}, map[string]WeaponAbility{}
	for _, id := range slices.Sorted(maps.Keys(weaponEffects)) {
		for _, name := range slices.Sorted(maps.Keys(weaponEffects[id].Abilities)) {
			names, of[name], all[name] = append(names, name), id, weaponEffects[id].Abilities[name]
		}
	}
	return names, of, all
}
