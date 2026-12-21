package combat

import (
	"fmt"
	"math"
	"regexp"
	"slices"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The four starter weapon families (#321, #371). Their numbers are in
// data/weapons/weapons.json (WeaponsFile), version 2: each weapon's
// skills, the signature first, each with its id and the weapon level that
// unlocks it. The Sword & Shield's basic attack, its combo and its
// finisher stay in code (SwordAndShield) and in fluidity.json; its skills
// are in the file.

// WeaponsFile is where the weapons are, in the data folder.
const WeaponsFile = "weapons/weapons.json"

// weaponsVersion is the version of weapons.json this code reads.
const weaponsVersion = 2

// Shot is a skill that throws something along a line (skill-shot rule 8):
// an arrow or a bolt. It flies at Speed blocks a second from the middle of
// the body, and stops on a solid block, on the first enemy it meets, or at
// Range. Width is how wide it is, in blocks. It leans toward the enemy
// nearest the aim by up to Assist (radians), the soft aim of kid-friendly
// play. Burn, when it has ticks, is harm the enemy takes again after the
// hit.
type Shot struct {
	Speed  float64 `json:"speed_blocks_s"`
	Range  float64 `json:"range_blocks"`
	Width  float64 `json:"width_blocks"`
	Assist float64 `json:"assist_deg"` // degrees in the file; radians once read
	Burn   *Burn   `json:"burn,omitempty"`
	// Pierce says it flies on through what it hits, hitting each enemy
	// in its path once, until a solid block or its range (#343: the Ember
	// Censer's Ember Wave).
	Pierce bool `json:"pierce,omitempty"`
	// Far is the share of harm Far Shot adds on the far half of the range
	// (#322, Perked); never in the file.
	Far float64 `json:"-"`
}

// Burn is harm taken again after a hit: Harm every Every seconds, Ticks
// times.
type Burn struct {
	Harm  int     `json:"harm"`
	Ticks int     `json:"ticks"`
	Every float64 `json:"every_seconds"`
}

// Spot is a skill placed as a circle at the reticule (rule 6, #284),
// within Range blocks of the body. Every Every seconds for Seconds it takes
// the skill's Harm from enemies inside it, or gives Heal to friends inside
// it, the user too (rule 9: a healing shape touches friends only).
type Spot struct {
	Range   float64 `json:"range_blocks"`
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
	Every   float64 `json:"every_seconds"`
	Heal    int     `json:"heal"`
	// Sticky is how long, in seconds, the circle stays as a sticky patch
	// after it ends, slowing creatures in it: the Sticky Rain mastery
	// (#322, Perked); never in the file.
	Sticky float64 `json:"-"`
}

// Ticks gives how many times a spot acts: once each Every, the first at
// Every after it is placed.
func (s *Spot) Ticks() int { return int(math.Floor(s.Seconds/s.Every + 1e-9)) }

type skillFile struct {
	// ID and Level are a skill's, not a basic attack's (#371).
	ID    string  `json:"id,omitempty"`
	Level int     `json:"level,omitempty"`
	Name  string  `json:"name"`
	Note  string  `json:"note"`
	Clip  string  `json:"clip"`
	Harm  int     `json:"harm"`
	Wait  float64 `json:"wait_s"`
	Shot  *Shot   `json:"shot,omitempty"`
	Spot  *Spot   `json:"spot,omitempty"`
	Draw  *Draw   `json:"draw,omitempty"`
	Cast  bool    `json:"cast,omitempty"`
}

type weaponFile struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Family string  `json:"family"`
	Length float64 `json:"length_blocks"`
	// Basic is the basic attack: every weapon's but the Sword & Shield's,
	// which is in code.
	Basic  *skillFile  `json:"basic,omitempty"`
	Skills []skillFile `json:"skills"`
}

type weaponsFile struct {
	Version int          `json:"$schema_version"`
	Note    string       `json:"note,omitempty"`
	Weapons []weaponFile `json:"weapons"`
}

// clips are the clips a skill of weapons.json may play: their timing is
// the skill's, and a melee one's shape is its hit (#131 keeps shapes in
// code).
var clips = map[string]*pose.Action{"cast": pose.Cast, "chop": pose.Chop, "thrust": pose.Thrust, "slash": pose.Slash, "slam": pose.Slam, "block": pose.Block,
	"bow-shot": pose.BowShot, "volley": pose.Volley, "staff-bolt": pose.StaffBolt, "staff-cast": pose.StaffCast, "censer-swing": pose.CenserSwing, "blessing": pose.Blessing}

// clipNames lists the clips a skill may play, for messages.
const clipNames = "cast, chop, thrust, slash, slam, block, bow-shot, volley, staff-bolt, staff-cast, censer-swing or blessing"

// ReadWeapons reads a weapons.json. It gives the four starter weapons, by
// family: the Sword & Shield with its basic attack, combo and finisher
// from code (SwordAndShield) and its skills from the file. name is the
// file's name, for messages.
func ReadWeapons(name string, b []byte) (map[progress.Family]*Weapon, error) {
	w, err := readWeapons(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return w, nil
}

// MaxSkills is the most skills a weapon has: its signature skill and one
// at each of the four skill levels (#371).
const MaxSkills = 5

// skillID is the form of a skill's id: snake case, 3 to 32 letters.
var skillID = regexp.MustCompile(`^[a-z_]{3,32}$`)

func readWeapons(b []byte) (map[progress.Family]*Weapon, error) {
	if _, err := strictjson.Version(b, weaponsVersion); err != nil {
		return nil, err
	}
	var f weaponsFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	want := []progress.Family{progress.SwordShield, progress.Bow, progress.FireStaff, progress.EmberCenser}
	if len(f.Weapons) != len(want) {
		return nil, fmt.Errorf("weapons: has %d, want %d: sword_shield, bow, fire_staff and ember_censer", len(f.Weapons), len(want))
	}
	out := map[progress.Family]*Weapon{}
	for i, wf := range f.Weapons {
		at := fmt.Sprintf("weapons[%d]", i+1)
		fam := want[i]
		switch {
		case wf.ID != fam.ID():
			return nil, fmt.Errorf("%s: id %q, want %q", at, wf.ID, fam.ID())
		case wf.Name == "" || wf.Family == "":
			return nil, fmt.Errorf("%s: needs a name and a family", at)
		case !(wf.Length >= 0 && wf.Length <= 4):
			return nil, fmt.Errorf("%s: length_blocks %v is not from 0 to 4", at, wf.Length)
		case fam == progress.SwordShield && wf.Basic != nil:
			return nil, fmt.Errorf("%s.basic: the Sword & Shield's basic attack is in code: leave it out", at)
		case fam != progress.SwordShield && wf.Basic == nil:
			return nil, fmt.Errorf("%s: needs a basic", at)
		case len(wf.Skills) < 1 || len(wf.Skills) > MaxSkills:
			return nil, fmt.Errorf("%s.skills: has %d, want 1 to %d", at, len(wf.Skills), MaxSkills)
		}
		w := &Weapon{Name: wf.Name, Family: wf.Family, Kind: fam, Length: wf.Length}
		if fam == progress.SwordShield {
			w.Basic, w.Back, w.Finisher = SwordAndShield.Basic, SwordAndShield.Back, SwordAndShield.Finisher
		} else {
			if wf.Basic.ID != "" || wf.Basic.Level != 0 {
				return nil, fmt.Errorf("%s.basic: a basic attack has no id and no level", at)
			}
			basic, err := wf.Basic.skill(at + ".basic")
			if err != nil {
				return nil, err
			}
			if basic.Spot != nil {
				return nil, fmt.Errorf("%s.basic: a basic attack is not placed: no spot", at)
			}
			w.Basic = basic
		}
		ids := map[string]bool{}
		for j, sf := range wf.Skills {
			sat := fmt.Sprintf("%s.skills[%d]", at, j+1)
			switch {
			case !skillID.MatchString(sf.ID):
				return nil, fmt.Errorf("%s: id %q is not 3 to 32 of a to z and _", sat, sf.ID)
			case ids[sf.ID]:
				return nil, fmt.Errorf("%s: id %q is used twice", sat, sf.ID)
			case j == 0 && sf.Level != 1:
				return nil, fmt.Errorf("%s: level %d: the first skill is the signature, at level 1", sat, sf.Level)
			case j > 0 && !(sf.Level >= 2 && sf.Level <= progress.MaxLevel):
				return nil, fmt.Errorf("%s: level %d is not from 2 to %d", sat, sf.Level, progress.MaxLevel)
			case j > 0 && sf.Level <= wf.Skills[j-1].Level:
				return nil, fmt.Errorf("%s: level %d is not after %d: one skill a level, in order", sat, sf.Level, wf.Skills[j-1].Level)
			}
			ids[sf.ID] = true
			skill, err := sf.skill(sat)
			if err != nil {
				return nil, err
			}
			if skill.Draw != nil {
				return nil, fmt.Errorf("%s: only a basic attack is drawn", sat)
			}
			w.Skills = append(w.Skills, skill)
		}
		out[fam] = w
	}
	return out, nil
}

// CheckLevels says whether every skill after the signature is at one of
// the tuning's skill levels (#371): weapons.json and progress.json are
// read apart, so a data check holds the two together.
func CheckLevels(weapons map[progress.Family]*Weapon, t *progress.Tuning) error {
	for f := progress.Family(0); f < progress.Families; f++ {
		w := weapons[f]
		if w == nil {
			continue
		}
		for j, s := range w.Skills[min(1, len(w.Skills)):] {
			if !slices.Contains(t.SkillLevels[:], s.Level) {
				return fmt.Errorf("%s skills[%d] %s: level %d is not one of skill_levels %v", f.ID(), j+2, s.ID, s.Level, t.SkillLevels)
			}
		}
	}
	return nil
}

// skill checks a skill of the file against the skill-shot rules and
// gives it.
func (sf skillFile) skill(at string) (Skill, error) {
	act := clips[sf.Clip]
	s := Skill{ID: sf.ID, Level: sf.Level, Name: sf.Name, Note: sf.Note, Act: act, Wait: sf.Wait, Harm: sf.Harm, Shot: sf.Shot, Spot: sf.Spot, Draw: sf.Draw, Cast: sf.Cast}
	switch {
	case sf.Name == "" || sf.Note == "":
		return s, fmt.Errorf("%s: needs a name and a note", at)
	case act == nil:
		return s, fmt.Errorf("%s: clip %q is not one of %s", at, sf.Clip, clipNames)
	case sf.Harm < 0 || sf.Harm > 1000:
		return s, fmt.Errorf("%s: harm %d is not from 0 to 1000", at, sf.Harm)
	case !(sf.Wait >= 0 && sf.Wait <= 120):
		return s, fmt.Errorf("%s: wait_s %v is not from 0 to 120", at, sf.Wait)
	case sf.Shot != nil && sf.Spot != nil:
		return s, fmt.Errorf("%s: a skill is a shot or a spot, not both", at)
	case sf.Shot == nil && sf.Spot == nil && act.Reach == 0:
		return s, fmt.Errorf("%s: clip %q hits nothing: give the skill a shot or a spot", at, sf.Clip)
	}
	if sh := sf.Shot; sh != nil {
		switch {
		case !(sh.Speed >= 1 && sh.Speed <= 60):
			return s, fmt.Errorf("%s.shot: speed_blocks_s %v is not from 1 to 60", at, sh.Speed)
		case !(sh.Range >= 1 && sh.Range <= 32):
			return s, fmt.Errorf("%s.shot: range_blocks %v is not from 1 to 32 (rule 3)", at, sh.Range)
		case !(sh.Width >= 1 && sh.Width <= 4):
			return s, fmt.Errorf("%s.shot: width_blocks %v is not from 1 to 4 (rule 4)", at, sh.Width)
		case !(sh.Assist >= 0 && sh.Assist <= 30):
			return s, fmt.Errorf("%s.shot: assist_deg %v is not from 0 to 30", at, sh.Assist)
		case sf.Harm < 1:
			return s, fmt.Errorf("%s: a shot needs harm", at)
		}
		if b := sh.Burn; b != nil && (b.Harm < 1 || b.Harm > 100 || b.Ticks < 1 || b.Ticks > 20 || !(b.Every >= 0.1 && b.Every <= 5)) {
			return s, fmt.Errorf("%s.shot.burn: harm 1 to 100, ticks 1 to 20, every_seconds 0.1 to 5", at)
		}
		c := *sh
		c.Assist = sh.Assist * math.Pi / 180
		s.Shot = &c
	}
	if sf.Cast {
		switch hit := act.HitTime(); {
		case sf.Shot == nil && sf.Spot == nil:
			return s, fmt.Errorf("%s.cast: only a shot or a spot is cast", at)
		case sf.Draw != nil:
			return s, fmt.Errorf("%s.cast: a drawn shot is not also cast", at)
		case !(hit >= 0.3 && hit <= 1.5):
			return s, fmt.Errorf("%s.cast: clip %q lands at %.2f s: a cast bar is from 0.3 to 1.5 s", at, sf.Clip, hit)
		}
	}
	if d := sf.Draw; d != nil {
		switch {
		case sf.Shot == nil:
			return s, fmt.Errorf("%s.draw: only a shot is drawn", at)
		case !(d.Full >= 0.2 && d.Full <= 2):
			return s, fmt.Errorf("%s.draw: full_s %v is not from 0.2 to 2", at, d.Full)
		case !(d.TapPower >= 0.2 && d.TapPower <= 1):
			return s, fmt.Errorf("%s.draw: tap_power %v is not from 0.2 to 1", at, d.TapPower)
		case !(d.TapSpeed >= 0.2 && d.TapSpeed <= 1):
			return s, fmt.Errorf("%s.draw: tap_speed %v is not from 0.2 to 1", at, d.TapSpeed)
		case d.FullBonus != 0 && !(d.FullBonus >= 1 && d.FullBonus <= 2):
			return s, fmt.Errorf("%s.draw: full_bonus %v is not from 1 to 2", at, d.FullBonus)
		case act.WindUp <= 0:
			return s, fmt.Errorf("%s.draw: clip %q has no wind-up to draw in", at, sf.Clip)
		}
	}
	if sp := sf.Spot; sp != nil {
		switch {
		case !(sp.Range >= 1 && sp.Range <= 32):
			return s, fmt.Errorf("%s.spot: range_blocks %v is not from 1 to 32 (rule 3)", at, sp.Range)
		case !(sp.Radius >= 1.5 && sp.Radius <= 8):
			return s, fmt.Errorf("%s.spot: radius_blocks %v is not from 1.5 to 8 (rule 4)", at, sp.Radius)
		case !(sp.Every >= 0.1 && sp.Every <= 5) || !(sp.Seconds >= sp.Every && sp.Seconds <= 30):
			return s, fmt.Errorf("%s.spot: every_seconds 0.1 to 5, and seconds from every_seconds to 30", at)
		case sp.Heal < 0 || sp.Heal > 100:
			return s, fmt.Errorf("%s.spot: heal %d is not from 0 to 100", at, sp.Heal)
		case (sp.Heal > 0) == (sf.Harm > 0):
			return s, fmt.Errorf("%s: a spot either harms enemies or heals friends (rule 9): one of harm and heal is 0", at)
		}
	}
	return s, nil
}

// families are the weapons of the built-in weapons.json, read once as
// the program starts (init), so SwordAndShield has its skills before any
// other package's values are made.
var families map[progress.Family]*Weapon

func init() {
	b, err := data.Weapons.ReadFile(WeaponsFile)
	if err == nil {
		families, err = ReadWeapons(WeaponsFile, b)
	}
	if err != nil {
		panic(err) // a test reads the built-in file
	}
	// The Sword & Shield keeps its one value, so a map keyed by weapon
	// (the Codex's) still finds it.
	ss := families[progress.SwordShield]
	SwordAndShield.Name, SwordAndShield.Family, SwordAndShield.Length, SwordAndShield.Skills = ss.Name, ss.Family, ss.Length, ss.Skills
	families[progress.SwordShield] = SwordAndShield
}

// Of gives the weapon of a family, from the built-in weapons.json. It
// gives the Sword & Shield for a family that is not one.
func Of(f progress.Family) *Weapon {
	if w := families[f]; w != nil {
		return w
	}
	return SwordAndShield
}
