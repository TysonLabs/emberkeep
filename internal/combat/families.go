package combat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The weapons (#321, #371, #469). Each one's numbers are in a file of its
// own, data/weapons/ID.json, version 3: its skills, the signature first,
// each with its id and the weapon level that unlocks it. A weapon type with
// a file is built (progress.Type.Built); see docs/weapons.md. The Sword & Shield's basic attack, its combo and its
// finisher stay in code (SwordAndShield) and in fluidity.json; its skills
// are in the file.

// WeaponsDir is where the weapons are, in the data folder: one file each.
const WeaponsDir = "weapons"

// WeaponFile gives a weapon type's file, in the data folder.
func WeaponFile(f progress.Type) string { return WeaponsDir + "/" + f.ID() + ".json" }

// weaponVersion is the version of a weapon's file this code reads.
const weaponVersion = 3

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
	// Censer's Hearth-Mend).
	Pierce bool `json:"pierce,omitempty"`
	// Through is how many enemies it goes on through before it stops on
	// the next one (#606: a power shot, Draw.Through). 0 is none.
	// ThroughShare is the share of the harm that those after the first take.
	Through      int     `json:"-"`
	ThroughShare float64 `json:"-"`
	// Count is how many shots fly at once, in a fan Spread (radians once
	// read) apart, the middle one the way the blow faces (#371: Triple
	// Shot). Only a middle one leans with Assist. 0 is one shot.
	Count  int     `json:"count,omitempty"`
	Spread float64 `json:"spread_deg,omitempty"` // degrees in the file; radians once read
	// Pin is how long, in seconds, the enemy it hits cannot walk (#371,
	// S3: Snare Arrow); a rooted creature or a boss walks at PinBoss
	// instead. 0 is none.
	Pin float64 `json:"pin_s,omitempty"`
	// Burst is a ball that bursts (#371, S4: Fireball): on its first
	// enemy, a solid block or its range's end, every enemy within the
	// circle there takes the skill's harm and the shot's burn; the shot
	// itself hits nothing else. nil is none.
	Burst *Around `json:"burst,omitempty"`
	// #480's (parts.go): Returns turns the shot round where it stops, back
	// to its user, hitting every enemy on the way home once more; Hops
	// takes it on to the next enemy, Sticks leaves a mark where it stops,
	// and Mend makes it one that heals the first hurt friend it meets.
	Returns bool   `json:"returns,omitempty"`
	Hops    *Hops  `json:"hops,omitempty"`
	Sticks  *Stick `json:"sticks,omitempty"`
	Mend    int    `json:"mend,omitempty"`
	// #482's (parts_ember.go): what a ball that bursts does besides.
	Split *Split `json:"split,omitempty"`
	Rolls *Rolls `json:"rolls,omitempty"`
	// #481's (steel.go): it goes on off so many walls (Ricochet), and it
	// leaves a road under its flight (Light Path).
	Bounces int    `json:"bounces,omitempty"`
	Trail   *Trail `json:"trail,omitempty"`
	// Trap is a parcel it is where it stops (#469).
	Trap *Trap `json:"trap,omitempty"`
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
//
// #371 adds: AtSelf, a circle put at the user's feet as it lands (no
// Range); Strip, a rectangle from the body the way the blow faces in
// place of the circle (no Range, no Radius); and FirstHarm, harm once to
// the enemies inside as it lands, before its ticks.
type Spot struct {
	Range     float64     `json:"range_blocks,omitempty"`
	Radius    float64     `json:"radius_blocks,omitempty"`
	Strip     *StripShape `json:"strip,omitempty"`
	Fan       *Fan        `json:"fan,omitempty"` // a sector from the body in place of the circle (#469)
	AtSelf    bool        `json:"at_self,omitempty"`
	FirstHarm int         `json:"first_harm,omitempty"`
	Seconds   float64     `json:"seconds"`
	Every     float64     `json:"every_seconds"`
	Heal      int         `json:"heal"`
	// Slow is the share of their speed enemies inside walk at while it
	// lasts (#371, S3: Drowsy Smoke); 0 is none. Ward is a ward each
	// friend inside gets at each tick (Ember Shield).
	Slow float64 `json:"slow,omitempty"`
	Ward *Ward   `json:"ward,omitempty"`
	// Revive gets every downed friend inside up at once, as a friend's
	// help does, before its heal (#371, S4: Rekindle).
	Revive bool `json:"revive,omitempty"`
	// #480's (parts.go): Follow moves it, End acts as it ends, and Push
	// pushes the enemies inside out of its middle at each tick. Wander
	// makes each enemy that is inside at a tick wander about for so many
	// seconds, once; Sleep sends each to sleep, once; and with NoThrow no
	// enemy inside throws. Haste speeds the friends inside up, Hide hides
	// them from enemies until so many seconds after they leave, and Shots
	// meets the enemies' thrown shots.
	Follow  *Follow `json:"follow,omitempty"`
	End     *End    `json:"end,omitempty"`
	Push    float64 `json:"push_blocks,omitempty"`
	Wander  float64 `json:"wander_s,omitempty"`
	Sleep   *Sleep  `json:"sleep,omitempty"`
	NoThrow bool    `json:"no_throw,omitempty"`
	Haste   *Haste  `json:"haste,omitempty"`
	Hide    float64 `json:"hide_s,omitempty"`
	Shots   *Shots  `json:"shots,omitempty"`
	SpotVines
	Clings *Clings `json:"clings,omitempty"`
	Cups   *Cups   `json:"cups,omitempty"`
	// #482's (parts_ember.go): After lands small spots round it, Glow
	// gives friends a light that goes with them, and it Leaves an ember.
	After  *SmallSpots `json:"after,omitempty"`
	Glow   *Glow       `json:"glow,omitempty"`
	Leaves *Leaves     `json:"leaves,omitempty"`
}

// Ward is a shield of embers round a keeper (#371, S3): it takes the
// next Absorb harm they would take, within Seconds.
type Ward struct {
	Absorb  int     `json:"absorb"`
	Seconds float64 `json:"seconds"`
	// #482's (parts_ember.go): Pop pushes enemies as the last of it is used
	// up, and Mends is the share of what is left as its time is over that
	// its wearer is healed by (Keep Warm).
	Pop   *Pop    `json:"pop,omitempty"`
	Mends float64 `json:"mends_share,omitempty"`
}

// Guard is a raised shield (#371, S3: Raise Shield): for Seconds, a hit
// from within Arc (radians once read; the whole width, centred on the
// way the keeper faces) takes Share of its harm.
type Guard struct {
	Seconds float64 `json:"seconds"`
	Share   float64 `json:"share"`
	Arc     float64 `json:"arc_deg"` // degrees in the file; radians once read
	// Shots meets the enemies' thrown shots from the front (#480: Boing).
	Shots *Shots `json:"shots,omitempty"`
	// Shelter shares it with the friends behind (#481: Umbrella).
	Shelter *Shelter `json:"shelter,omitempty"`
}

// Friendly says whether a spot mends friends (heal, ward or revive, or a
// heal at its end) rather than acting on enemies (Harms, rule 9).
func (s *Spot) Friendly() bool {
	return s.Heal > 0 || s.Ward != nil || s.Revive || s.Glow != nil || s.Leaves != nil || s.End != nil && s.End.Heal > 0
}

// Move is a skill's dash (#371, S4: Shield Charge, Leap Back): the body
// moves Blocks forward, or back, over Seconds from the blow's start, in
// the physics ticks, stopping at walls and at a drop as a blow's forward
// step does (combat.MoveStep).
type Move struct {
	Blocks  float64 `json:"blocks"`
	Seconds float64 `json:"seconds"`
	Back    bool    `json:"back,omitempty"`
	// Up is how high it goes, in blocks (#480: Rocket, Eagle Hop). A move
	// that goes up may go with around, for a leap that lands with a hit,
	// and may have no Blocks: straight up.
	Up float64 `json:"up_blocks,omitempty"`
	// #481's (steel.go): Trap is a parcel left where it began (Parting
	// Gift), and Ready how long after it the next drawn shot is at its full
	// draw at once, in seconds (Eagle Hop).
	Trap  *Trap   `json:"trap,omitempty"`
	Ready float64 `json:"ready_s,omitempty"`
	// #469's (weaponshapes.go): To is where it goes, at the most Blocks far, when
	// that is not simply forward: ToAim, a leap to the reticule, or ToHome.
	// Width is how wide its strip is, for a clip with no width.
	To    string  `json:"to,omitempty"`
	Width float64 `json:"width_blocks,omitempty"`
}

// StripShape is a placed strip's size (#371): Length blocks from the body
// along the way the blow faces, Width across.
type StripShape struct {
	Length float64 `json:"length_blocks"`
	Width  float64 `json:"width_blocks"`
}

// Around is a circle round the body that a skill hits once, at its
// clip's hit (#371): Spin Slash, Fire Ring.
type Around struct {
	Radius float64 `json:"radius_blocks"`
	// Turns is how many times it hits, each Every seconds after the last,
	// round where its user is by then (#481: Spinning Top). 0 is once.
	Turns int     `json:"turns,omitempty"`
	Every float64 `json:"every_s,omitempty"`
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
	// Self, Around and Burn are #371's (S2): a skill used at once, with
	// no aim; a circle round the body; and a burn after an around hit.
	Self   bool    `json:"self,omitempty"`
	Around *Around `json:"around,omitempty"`
	Burn   *Burn   `json:"burn,omitempty"`
	// Guard, Taunt and Knock are S3's (#371): a raised shield; how long
	// the creatures an around hit reaches pick the user as their target;
	// and how far the creatures a hit reaches are pushed away.
	Guard *Guard  `json:"guard,omitempty"`
	Taunt float64 `json:"taunt_s,omitempty"`
	Knock float64 `json:"knock_blocks,omitempty"`
	// Move is S4's (#371): a dash forward or back.
	Move *Move `json:"move,omitempty"`
	// #480's shared parts (parts.go).
	Pull   float64 `json:"pull_to_blocks,omitempty"`
	Toss   float64 `json:"toss_blocks,omitempty"`
	Haste  *Haste  `json:"haste,omitempty"`
	Wave   *Wave   `json:"wave,omitempty"`
	Parry  *Parry  `json:"parry,omitempty"`
	Raise  *Raise  `json:"raise,omitempty"`
	Stars  *Stars  `json:"stars,omitempty"`
	Recall *Recall `json:"recall,omitempty"`
	Sip    *Sip    `json:"sip,omitempty"` // #468's (weapon_herb_satchel.go)
	// #481's (steel.go).
	Size  *Size  `json:"size,omitempty"`
	After *After `json:"after,omitempty"`
	Edge  *Edge  `json:"edge,omitempty"`
	// #469's (weaponshapes.go, own.go).
	shapesFile

	// set names the optional numbers the file wrote, at the skill
	// ("taunt_s"), in its shot ("shot.count") or in its spot
	// ("spot.first_harm"). It tells an omitted one (the old shape) from an
	// explicit zero, which is outside the field's range.
	set map[string]bool
	// raw is the skill as the file wrote it, for a Twist to change.
	raw json.RawMessage
}

// UnmarshalJSON remembers whether S2's optional numeric fields were
// written. Their zero value keeps older shots and spots unchanged, but a
// file that writes zero must still fail their 1-based validation.
func (sf *skillFile) UnmarshalJSON(b []byte) error {
	type plain skillFile
	var v plain
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*sf = skillFile(v)
	sf.raw = slices.Clone(b)
	sf.set = map[string]bool{}
	for k := range raw {
		sf.set[k] = true
	}
	for _, in := range []string{"shot", "spot"} {
		var inner map[string]json.RawMessage
		if r, ok := raw[in]; ok && json.Unmarshal(r, &inner) == nil {
			for k := range inner {
				sf.set[in+"."+k] = true
			}
		}
	}
	return nil
}

type weaponFile struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Family string  `json:"family"`
	Length float64 `json:"length_blocks"`
	// Basic is the basic attack: every weapon's but the Sword & Shield's,
	// which is in code.
	Basic *skillFile `json:"basic,omitempty"`
	// Combo is the later blows of the basic attack (#469), each as what it
	// changes of the basic.
	Combo  []json.RawMessage `json:"combo,omitempty"`
	Skills []skillFile       `json:"skills"`
	// Signature is a second skill open from level 1, that key 1 has unless
	// the keeper chose another (#606, Weapon.Signature).
	Signature *skillFile `json:"signature,omitempty"`
	// Twists are the two choices at each of progress's twist_levels, and
	// Masteries those at its mastery_level (#477, twists.go).
	Twists    [][2]twistFile `json:"twists,omitempty"`
	Masteries []twistFile    `json:"masteries,omitempty"`
}

type wholeFile struct {
	Version int        `json:"$schema_version"`
	Note    string     `json:"note,omitempty"`
	Weapon  weaponFile `json:"weapon"`
}

// clips are the code's clips a skill may play: their timing is the skill's,
// and a melee one's shape is its hit (#131 keeps shapes in code). A later
// weapon's clips are named after it (pose.SkillClip), and need no line here:
// their skills say what they hit in the data (size, arc, around and so on).
var clips = map[string]*pose.Action{"cast": pose.Cast, "chop": pose.Chop, "thrust": pose.Thrust, "slash": pose.Slash, "slam": pose.Slam, "block": pose.Block,
	"bow-shot": pose.BowShot, "volley": pose.Volley, "staff-bolt": pose.StaffBolt, "staff-cast": pose.StaffCast, "censer-swing": pose.CenserSwing, "blessing": pose.Blessing,
	"spin": pose.Spin, "shield-bang": pose.ShieldBang, "shield-charge": pose.ShieldCharge, "bow-leap": pose.BowLeap,
	"censer-hug": pose.CenserHug, "censer-spin": pose.CenserSpin, "censer-blow": pose.CenserBlow, "censer-set": pose.CenserSet, "censer-mend": pose.CenserMend, "censer-pulse": pose.CenserPulse,
	"bow-triple": pose.BowTriple, "bow-pierce": pose.BowPierce, "bow-snare": pose.BowSnare, "bow-volley": pose.BowVolley}

// clipOf gives the clip of a name, or nil.
func clipOf(name string) *pose.Action {
	if a := clips[name]; a != nil {
		return a
	}
	return pose.SkillClip(name)
}

// clipNames lists the clips a skill may play, for messages.
func clipNames() string {
	return strings.Join(slices.Sorted(maps.Keys(clips)), ", ") + ", or a clip of data/animation that hits, named after its weapon"
}

// ReadWeapons reads the weapons of a data folder: every file of
// WeaponsDir, each one weapon. A file that is wrong is left out, and why is
// in the errors, each with its file's name.
func ReadWeapons(files fs.FS) (map[progress.Type]*Weapon, []error) {
	names, err := fs.Glob(files, WeaponsDir+"/*.json") // in order
	if err != nil {
		return nil, []error{err}
	}
	out := map[progress.Type]*Weapon{}
	var errs []error
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		var w *Weapon
		if err == nil {
			w, err = ReadWeapon(name, b)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out[w.Kind] = w
	}
	return out, errs
}

// ReadWeapon reads one weapon's file. The file is named after the weapon's
// id. The Sword & Shield has its basic attack, combo and finisher from code
// (SwordAndShield) and its skills from the file. name is the file's name,
// for messages.
func ReadWeapon(name string, b []byte) (*Weapon, error) {
	w, err := readWeapon(b)
	if err == nil {
		if id := strings.TrimSuffix(path.Base(filepath.ToSlash(name)), ".json"); id != w.Kind.ID() {
			err = fmt.Errorf("weapon: id %q: the file is named after its weapon, so want %q", w.Kind.ID(), id)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return w, nil
}

// MaxSkills is the most skills in a weapon's "skills": the one of level 1 and
// one at each of the four skill levels (#371). A weapon may have a "signature"
// besides (#606).
const MaxSkills = 5

// skillID is the form of a skill's id: snake case, 3 to 32 letters.
var skillID = regexp.MustCompile(`^[a-z_]{3,32}$`)

func readWeapon(b []byte) (*Weapon, error) {
	if _, err := strictjson.Version(b, weaponVersion); err != nil {
		return nil, err
	}
	var f wholeFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	const at = "weapon"
	wf := f.Weapon
	fam, ok := progress.TypeByID(wf.ID)
	switch {
	case !ok:
		return nil, fmt.Errorf("%s: id %q is not a weapon type (internal/progress/types.go)", at, wf.ID)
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
		if err := w.readCombo(wf, at); err != nil {
			return nil, err
		}
	}
	if fam == progress.SwordShield && wf.Combo != nil {
		return nil, fmt.Errorf("%s.combo: the Sword & Shield's combo is in code: leave it out", at)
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
	if sf := wf.Signature; sf != nil {
		sat := at + ".signature"
		switch {
		case !skillID.MatchString(sf.ID):
			return nil, fmt.Errorf("%s: id %q is not 3 to 32 of a to z and _", sat, sf.ID)
		case ids[sf.ID]:
			return nil, fmt.Errorf("%s: id %q is used twice", sat, sf.ID)
		case sf.Level != 0:
			return nil, fmt.Errorf("%s: it is open from level 1: leave level out", sat)
		case sf.Draw != nil:
			return nil, fmt.Errorf("%s: only a basic attack is drawn", sat)
		}
		skill, err := sf.skill(sat)
		if err != nil {
			return nil, err
		}
		skill.Level = 1
		w.Skills = append(w.Skills, skill)
		w.Signature = len(w.Skills)
		wf.Skills = append(wf.Skills, *sf) // for a Twist of it
	}
	if err := w.readTwists(wf, at); err != nil {
		return nil, err
	}
	return w, nil
}

// readCombo reads the later blows of a weapon's basic attack (Weapon.Steps).
// Each is the basic with what it changes, read and checked as the basic is.
func (w *Weapon) readCombo(wf weaponFile, at string) error {
	if wf.Combo == nil {
		return nil
	}
	if n := len(wf.Combo); n < 1 || n > StepFinisher || w.Basic.Draw != nil || w.Basic.Held != nil {
		return fmt.Errorf("%s.combo: has %d blows, want 1 to %d after the basic, which is not drawn or held", at, n, StepFinisher)
	}
	for i, c := range wf.Combo {
		at := fmt.Sprintf("%s.combo[%d]", at, i+1)
		s, err := twistSkill(wf.Basic.raw, at, c)
		if err != nil {
			return err
		}
		if s.Spot != nil || s.Draw != nil {
			return fmt.Errorf("%s: a basic attack's blow is not placed and not drawn here", at)
		}
		w.Steps = append(w.Steps, s)
	}
	return nil
}

// CheckLevels says whether every skill after the signature is at one of
// the tuning's skill levels (#371), and every Twist is picked at a level
// that has its skill already (#477): the weapons and progress.json are
// read apart, so a data check holds the two together.
func CheckLevels(weapons map[progress.Type]*Weapon, t *progress.Tuning) error {
	for f := range progress.Types {
		w := weapons[f]
		if w == nil {
			continue
		}
		for j, s := range w.Skills[min(1, len(w.Skills)):] {
			if w.Signature == j+2 {
				continue // open from level 1
			}
			if !slices.Contains(t.SkillLevels[:], s.Level) {
				return fmt.Errorf("%s skills[%d] %s: level %d is not one of skill_levels %v", f.ID(), j+2, s.ID, s.Level, t.SkillLevels)
			}
		}
		if err := w.checkTwistLevels(t); err != nil {
			return err
		}
	}
	return nil
}

// skill checks a skill of the file against the skill-shot rules and
// gives it.
func (sf skillFile) skill(at string) (Skill, error) {
	act := clipOf(sf.Clip)
	s := Skill{ID: sf.ID, Level: sf.Level, Name: sf.Name, Note: sf.Note, Act: act, Wait: sf.Wait, Harm: sf.Harm, Shot: sf.Shot, Spot: sf.Spot, Draw: sf.Draw, Cast: sf.Cast,
		Self: sf.Self, Burn: sf.Burn, Taunt: sf.Taunt, Knock: sf.Knock, Move: sf.Move,
		Pull: sf.Pull, Toss: sf.Toss, Haste: sf.Haste, Wave: sf.Wave, Raise: sf.Raise, Stars: sf.Stars, Recall: sf.Recall,
		Size: sf.Size, After: sf.After, Edge: sf.Edge, Sip: sf.Sip}
	if sf.Parry != nil {
		p := *sf.Parry
		p.Arc *= math.Pi / 180
		s.Parry = &p
	}
	if sf.Around != nil {
		s.Around, s.turns, s.turnEvery = sf.Around.Radius, sf.Around.Turns, sf.Around.Every
	}
	if g := sf.Guard; g != nil {
		c := *g
		c.Arc = g.Arc * math.Pi / 180
		s.Guard = &c
	}
	switch {
	case sf.Name == "" || sf.Note == "":
		return s, fmt.Errorf("%s: needs a name and a note", at)
	case act == nil:
		return s, fmt.Errorf("%s: clip %q is not one of %s", at, sf.Clip, clipNames())
	case sf.Harm < 0 || sf.Harm > 1000:
		return s, fmt.Errorf("%s: harm %d is not from 0 to 1000", at, sf.Harm)
	case !(sf.Wait >= 0 && sf.Wait <= 120):
		return s, fmt.Errorf("%s: wait_s %v is not from 0 to 120", at, sf.Wait)
	case sf.Shot != nil && sf.Spot != nil:
		return s, fmt.Errorf("%s: a skill is a shot or a spot, not both", at)
	case sf.Shot == nil && sf.Spot == nil && sf.Around == nil && sf.Guard == nil && sf.Move == nil && len(sf.alone()) == 0 && !sf.shapesFile.alone() && sf.Size == nil && act.Reach == 0:
		return s, fmt.Errorf("%s: clip %q hits nothing: give the skill a shot, a spot, around, a guard or a move", at, sf.Clip)
	}
	if err := sf.states(at); err != nil {
		return s, err
	}
	if err := sf.moves(at, act); err != nil {
		return s, err
	}
	if err := sf.shapes(at); err != nil {
		return s, err
	}
	if err := sf.parts(at); err != nil {
		return s, err
	}
	if err := sf.twistParts(at, act); err != nil {
		return s, err
	}
	if err := sf.later(at, &s); err != nil {
		return s, err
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
		case sf.Harm < 1 && sh.Mend == 0:
			return s, fmt.Errorf("%s: a shot needs harm", at)
		}
		if b := sh.Burn; b != nil && (b.Harm < 1 || b.Harm > 100 || b.Ticks < 1 || b.Ticks > 20 || !(b.Every >= 0.1 && b.Every <= 5)) {
			return s, fmt.Errorf("%s.shot.burn: harm 1 to 100, ticks 1 to 20, every_seconds 0.1 to 5", at)
		}
		switch {
		case sf.set["shot.count"] && (sh.Count < 1 || sh.Count > 5):
			return s, fmt.Errorf("%s.shot: count %d is not from 1 to 5", at, sh.Count)
		case sh.Count > 1 && !(sh.Spread >= 4 && sh.Spread <= 30):
			return s, fmt.Errorf("%s.shot: spread_deg %v is not from 4 to 30", at, sh.Spread)
		case sh.Count <= 1 && sh.Spread != 0:
			return s, fmt.Errorf("%s.shot: spread_deg is for a count of 2 or more", at)
		}
		c := *sh
		c.Assist = sh.Assist * math.Pi / 180
		c.Spread = sh.Spread * math.Pi / 180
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
		case !(d.Starts >= 0 && d.Starts <= d.Full-0.1):
			return s, fmt.Errorf("%s.draw: starts_s %v is not from 0 to 0.1 before full_s", at, d.Starts)
		case d.FullThrough < 0 || d.FullThrough > 5:
			return s, fmt.Errorf("%s.draw: full_through %d is not from 0 to 5", at, d.FullThrough)
		case (d.FullThrough > 0) != (d.ThroughShare > 0) || !(d.ThroughShare >= 0 && d.ThroughShare <= 1):
			return s, fmt.Errorf("%s.draw: through_share %v is not above 0 and at most 1 beside a full_through, or left out with it", at, d.ThroughShare)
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
		placed := !sp.AtSelf && sp.Strip == nil && sp.Fan == nil // at the reticule
		if f := sp.Fan; f != nil {
			if sp.AtSelf || sp.Strip != nil || sp.Radius != 0 || sp.Follow != nil || sf.Self {
				return s, fmt.Errorf("%s.spot.fan: it is aimed, from the body: no at_self, strip, radius_blocks, follow or self", at)
			}
			if err := f.check(at + ".spot.fan"); err != nil {
				return s, err
			}
			c := *sp
			c.Fan = f.read()
			s.Spot = &c
		}
		switch {
		case placed && !(sp.Range >= 1 && sp.Range <= 32):
			return s, fmt.Errorf("%s.spot: range_blocks %v is not from 1 to 32 (rule 3)", at, sp.Range)
		case !placed && sp.Range != 0:
			return s, fmt.Errorf("%s.spot: a spot at_self or a strip is put at the body: no range_blocks", at)
		case sp.AtSelf && sp.Strip != nil:
			return s, fmt.Errorf("%s.spot: a spot is at_self or a strip, not both", at)
		case sp.Strip == nil && sp.Fan == nil && !(sp.Radius >= 1.5 && sp.Radius <= 8):
			return s, fmt.Errorf("%s.spot: radius_blocks %v is not from 1.5 to 8 (rule 4)", at, sp.Radius)
		case sp.Strip != nil && sp.Radius != 0:
			return s, fmt.Errorf("%s.spot: a strip has length_blocks and width_blocks, not radius_blocks", at)
		case sp.Strip != nil && !(sp.Strip.Length >= 2 && sp.Strip.Length <= 16):
			return s, fmt.Errorf("%s.spot.strip: length_blocks %v is not from 2 to 16", at, sp.Strip.Length)
		case sp.Strip != nil && !(sp.Strip.Width >= 1 && sp.Strip.Width <= 4):
			return s, fmt.Errorf("%s.spot.strip: width_blocks %v is not from 1 to 4 (rule 4)", at, sp.Strip.Width)
		case !(sp.Every >= 0.1 && sp.Every <= 5) || !(sp.Seconds >= sp.Every && sp.Seconds <= 30):
			return s, fmt.Errorf("%s.spot: every_seconds 0.1 to 5, and seconds from every_seconds to 30", at)
		case sp.Heal < 0 || sp.Heal > 100:
			return s, fmt.Errorf("%s.spot: heal %d is not from 0 to 100", at, sp.Heal)
		case sf.set["spot.first_harm"] && (sp.FirstHarm < 1 || sp.FirstHarm > 1000):
			return s, fmt.Errorf("%s.spot: first_harm %d is not from 1 to 1000", at, sp.FirstHarm)
		case sp.Friendly() && sp.Harms(sf.Harm) || !sp.Friendly() && !sp.Harms(sf.Harm) && !sp.neutral():
			return s, fmt.Errorf("%s: a spot either acts on enemies (harm, first_harm, slow, push_blocks, wander_s, sleep, no_throw, an end's harm) or on friends (heal, ward, revive, an end's heal), never both and not neither (rule 9)", at)
		case sp.AtSelf != sf.Self:
			return s, fmt.Errorf("%s.spot: a spot at_self is a self skill, and a self skill's spot is at_self", at)
		}
	}
	return s, nil
}

// shapes checks #371's self, around and burn (S2).
func (sf skillFile) shapes(at string) error {
	switch {
	case sf.Self && sf.Shot != nil:
		return fmt.Errorf("%s: a self skill is not aimed: no shot", at)
	case sf.Self && sf.Cast:
		return fmt.Errorf("%s: a self skill is used at once: not cast", at)
	case sf.Self && sf.Around == nil && sf.Spot == nil && sf.Guard == nil && sf.Move == nil && len(sf.alone()) == 0 && !sf.shapesFile.alone():
		return fmt.Errorf("%s: a self skill needs around, a spot at_self, a guard or a move", at)
	case sf.Around != nil && !sf.Self && (sf.Move == nil || sf.Move.To != ToAim):
		return fmt.Errorf("%s.around: a circle round the body is a self skill: give it \"self\": true", at)
	case sf.Around != nil && (sf.Shot != nil || sf.Spot != nil):
		return fmt.Errorf("%s.around: a skill is around, a shot or a spot, one of them", at)
	case sf.Around != nil && !(sf.Around.Radius >= 1.5 && sf.Around.Radius <= 8):
		return fmt.Errorf("%s.around: radius_blocks %v is not from 1.5 to 8 (rule 4)", at, sf.Around.Radius)
	case sf.Around != nil && sf.Harm < 1 && len(sf.Own) == 0: // an own part may need the circle alone (#469)
		return fmt.Errorf("%s: an around skill needs harm", at)
	case sf.Burn != nil && sf.Around == nil:
		return fmt.Errorf("%s.burn: a skill's own burn is for an around hit; a shot's is in the shot", at)
	}
	if b := sf.Burn; b != nil && (b.Harm < 1 || b.Harm > 100 || b.Ticks < 1 || b.Ticks > 20 || !(b.Every >= 0.1 && b.Every <= 5)) {
		return fmt.Errorf("%s.burn: harm 1 to 100, ticks 1 to 20, every_seconds 0.1 to 5", at)
	}
	return nil
}

// PinBoss is how fast a rooted creature or a boss walks while a pin holds
// it (#371, S3: Snare Arrow): it is slowed, not stopped.
const PinBoss = 0.5

// states checks #371's guard, taunt_s, knock_blocks, a shot's pin_s and a
// spot's slow and ward (S3).
func (sf skillFile) states(at string) error {
	switch g := sf.Guard; {
	case g == nil:
	case !sf.Self:
		return fmt.Errorf("%s.guard: a raised shield is a self skill: give it \"self\": true", at)
	case sf.Around != nil || sf.Shot != nil || sf.Spot != nil:
		return fmt.Errorf("%s.guard: a skill with a guard has no around, shot or spot", at)
	case sf.Harm != 0:
		return fmt.Errorf("%s.guard: a raised shield harms nothing: harm 0", at)
	case !(g.Seconds >= 0.5 && g.Seconds <= 5):
		return fmt.Errorf("%s.guard: seconds %v is not from 0.5 to 5", at, g.Seconds)
	case !(g.Share >= 0 && g.Share <= 0.9):
		return fmt.Errorf("%s.guard: share %v is not from 0 to 0.9", at, g.Share)
	case !(g.Arc >= 60 && g.Arc <= 180):
		return fmt.Errorf("%s.guard: arc_deg %v is not from 60 to 180", at, g.Arc)
	}
	switch {
	case sf.set["taunt_s"] && !(sf.Taunt >= 0.5 && sf.Taunt <= 10):
		return fmt.Errorf("%s: taunt_s %v is not from 0.5 to 10", at, sf.Taunt)
	case sf.Taunt > 0 && sf.Around == nil:
		return fmt.Errorf("%s: taunt_s is for an around hit", at)
	case sf.set["knock_blocks"] && !(sf.Knock >= 0.5 && sf.Knock <= 4):
		return fmt.Errorf("%s: knock_blocks %v is not from 0.5 to 4", at, sf.Knock)
	case sf.Knock > 0 && sf.Around == nil && (sf.Shot != nil && sf.Shot.Mend > 0 || sf.Spot != nil && sf.Spot.FirstHarm == 0 || sf.Guard != nil):
		return fmt.Errorf("%s: knock_blocks is for what hits: not a guard, a shot that mends or a spot with no first_harm", at)
	}
	if sh := sf.Shot; sh != nil && sf.set["shot.pin_s"] && !(sh.Pin >= 0.5 && sh.Pin <= 4) {
		return fmt.Errorf("%s.shot: pin_s %v is not from 0.5 to 4", at, sh.Pin)
	}
	if sp := sf.Spot; sp != nil {
		switch w := sp.Ward; {
		case sf.set["spot.slow"] && !(sp.Slow >= 0.2 && sp.Slow <= 0.9):
			return fmt.Errorf("%s.spot: slow %v is not from 0.2 to 0.9", at, sp.Slow)
		case w != nil && !(w.Absorb >= 1 && w.Absorb <= 200):
			return fmt.Errorf("%s.spot.ward: absorb %d is not from 1 to 200", at, w.Absorb)
		case w != nil && !(w.Seconds >= 1 && w.Seconds <= 15):
			return fmt.Errorf("%s.spot.ward: seconds %v is not from 1 to 15", at, w.Seconds)
		}
	}
	return nil
}

// mostMove is the farthest a skill's move goes, in blocks.
const mostMove = 16

// moves checks #371's move, a shot's burst and a spot's revive (S4).
func (sf skillFile) moves(at string, act *pose.Action) error {
	if m := sf.Move; m != nil {
		switch {
		case sf.Shot != nil || sf.Spot != nil || sf.Around != nil && m.Up == 0 && m.To != ToAim || sf.Guard != nil || sf.Cast:
			return fmt.Errorf("%s.move: a dash is a blow: no shot, spot, around, guard or cast (around only with up_blocks or to aim)", at)
		case m.Up != 0 && !(m.Up >= 1 && m.Up <= 5):
			return fmt.Errorf("%s.move: up_blocks %v is not from 1 to 5", at, m.Up)
		case m.To != "" && (m.To != ToAim && m.To != ToHome || m.Back):
			return fmt.Errorf("%s.move: to %q is not %s or %s, and it is not back too", at, m.To, ToAim, ToHome)
		case m.Width != 0 && !(m.Width >= 1 && m.Width <= 6):
			return fmt.Errorf("%s.move: width_blocks %v is not from 1 to 6", at, m.Width)
		case !(m.Blocks >= 2 && m.Blocks <= mostMove) && !(m.Blocks == 0 && m.Up > 0 && !m.Back):
			return fmt.Errorf("%s.move: blocks %v is not from 2 to %d", at, m.Blocks, mostMove)
		case !(m.Seconds >= 0.2 && m.Seconds <= 0.6) && !(sf.Skips != nil && m.Seconds >= 0.2 && m.Seconds <= 3):
			return fmt.Errorf("%s.move: seconds %v is not from 0.2 to 0.6 (to 3 with skips)", at, m.Seconds)
		case sf.Skips != nil && !m.Back:
			// It goes along with the skips, which do the harm.
		case sf.Around != nil:
			// A leap: it goes the way the body faces, and the circle hits.
		case m.Up > 0 && m.Blocks == 0 && sf.Self && sf.Harm == 0 && sf.Knock == 0:
			// Straight up, and nothing else.
		case m.Back && (!sf.Self || sf.Harm != 0 || sf.Knock != 0):
			return fmt.Errorf("%s.move: a dash back is a self skill that harms nothing", at)
		case !m.Back && sf.Harm == 0 && sf.Knock == 0:
			// It only goes there: a blink, or a leap with no landing hit.
		case !m.Back && (sf.Self || !(act.Wide > 0 || m.Width > 0)):
			return fmt.Errorf("%s.move: a dash forward that harms is aimed, along a strip: not self, and a clip with a width or width_blocks", at)
		}
	}
	if sh := sf.Shot; sh != nil && sh.Burst != nil {
		switch {
		case !(sh.Burst.Radius >= 1.5 && sh.Burst.Radius <= 6):
			return fmt.Errorf("%s.shot.burst: radius_blocks %v is not from 1.5 to 6 (rule 4)", at, sh.Burst.Radius)
		case sh.Pierce:
			return fmt.Errorf("%s.shot.burst: a ball that bursts does not fly on through: no pierce", at)
		case sh.Count > 1:
			return fmt.Errorf("%s.shot.burst: one ball: no count", at)
		}
	}
	return nil
}

// families are the weapons of the game, read once as the program starts
// (init), so SwordAndShield has its skills before any other package's
// values are made.
var families map[progress.Type]*Weapon

func init() {
	read, errs := ReadWeapons(data.Weapons)
	if len(errs) > 0 {
		panic(errors.Join(errs...)) // a test reads the built-in files
	}
	families = read
	// A skill is known by its id alone in many places (its look, its
	// picture, its words), so no two weapons have the same one.
	if err := CheckIDs(families); err != nil {
		panic(err)
	}
	// The Sword & Shield keeps its one value, so a map keyed by weapon
	// (the Codex's) still finds it.
	ss := families[progress.SwordShield]
	SwordAndShield.Name, SwordAndShield.Family, SwordAndShield.Length, SwordAndShield.Skills = ss.Name, ss.Family, ss.Length, ss.Skills
	SwordAndShield.Signature = ss.Signature
	SwordAndShield.Twists, SwordAndShield.Masteries, SwordAndShield.twisted = ss.Twists, ss.Masteries, ss.twisted
	families[progress.SwordShield] = SwordAndShield
}

// CheckIDs says whether no two weapons have a skill, a Twist or a mastery of
// the same id.
func CheckIDs(weapons map[progress.Type]*Weapon) error {
	ids := map[string]progress.Type{}
	for f := range progress.Types {
		w := weapons[f]
		if w == nil {
			continue
		}
		for _, s := range w.Skills {
			if of, ok := ids[s.ID]; ok {
				return fmt.Errorf("%s: skill %q is used by %s too", WeaponFile(f), s.ID, of.ID())
			}
			ids[s.ID] = f
		}
		for at := range progress.TwistMastery + 1 {
			for _, tw := range w.Choices(at) {
				if of, ok := ids[tw.ID]; ok {
					return fmt.Errorf("%s: twist %q is used by %s too", WeaponFile(f), tw.ID, of.ID())
				}
				ids[tw.ID] = f
			}
		}
	}
	return nil
}

// Of gives the weapon of a type, from the game's own files. It gives the
// Sword & Shield for one that is not built, and for empty hands.
func Of(f progress.Type) *Weapon {
	if f.Built() && families[f] != nil {
		return families[f]
	}
	return SwordAndShield
}
