package combat

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The mixes (#484, docs/skills.md "Mixes"): put your skill through a
// friend's and something new comes of it. They are data, one file each
// (data/weapons/mixes/ID.json), read and checked here; the server decides and
// does them (internal/server/mixes.go).
//
// A mix changes the shape of what is there, not the power. What it gives is
// what was left in the first skill, with at most a quarter more.

// MixesDir is where the mixes are, in the data folder: one file each.
const MixesDir = WeaponsDir + "/mixes"

const mixVersion = 2

// MixBasic names a weapon's basic attack in a mix: it has no id of its own.
const MixBasic = "basic"

// MostMore is the most a mix may add to the harm of the skills in it.
const MostMore = 0.25

// Mix is one mix. First is a skill that lies on the ground, and Second one
// whose shape or shot touches it while it does. With Within, First leaves
// nothing on the ground: the same keeper did it at most so many seconds
// before.
//
// It does one of these:
//   - Burn: the shot leaves a small burn too. It leaves the ground as it is,
//     and both free to mix again.
//   - Mend: each of the shots with a hurt friend ahead harms no one and
//     mends that friend.
//   - Follow: what was left in the ground goes along with the shot.
//   - Burst: what was left is given in a circle round the ground's middle.
//   - Wave: what was left travels out from the ground's middle as a ring.
//   - Roll: what was left rolls along its strip, and on past its end.
//   - WardWaits: a ward given on the ground does not run out until its
//     keeper leaves it.
//   - Wider: the dash is so many times as wide.
//   - Longer: a dash that starts on the ground, or reaches it, goes so many
//     times as far. It leaves the ground as it is, for the next one.
//   - Kick: the shot flies so many times as far and throws who it hits up,
//     not back (#469: Rocket Boot). The ground stays.
//   - Grow: a strip that travels is so many times as big from where it
//     touches the ground on, and carries enemies along (The Giant Snowball).
//     The ground stays.
//   - Parade: the ghost called on the ground brings friends, and they copy
//     the cuts in turn, with More. The ground stays.
//   - Round: the shot flies on, and a spark of it runs once round the edge
//     of the ground: who is on it takes the shot's harm, nobody twice. With
//     Still, a ground that is over counts for so many seconds more.
//   - Cloud: the ground turns to a small cloud that follows one enemy.
//   - Flower, Lids and Tuck are the Herb Satchel's (mixes_herb.go): the First
//     stays.
//
// Roll may also be of a First that stands: a raised pillar falls and rolls
// the way of the blow (Bowling).
//
// Follow, Burst, Wave, Roll and Cloud use the First up.
type Mix struct {
	ID     string  `json:"id"` // its Codex entry's id too
	Name   string  `json:"name"`
	Line   string  `json:"line"`
	First  MixSide `json:"first"`
	Second MixSide `json:"second"`
	Within float64 `json:"within_s,omitempty"`

	Burn      *Burn    `json:"burn,omitempty"`
	Mend      int      `json:"mend,omitempty"`
	Follow    bool     `json:"follow,omitempty"`
	Burst     *Around  `json:"burst,omitempty"`
	Wave      *Wave    `json:"wave,omitempty"`
	Roll      *MixRoll `json:"roll,omitempty"`
	WardWaits bool     `json:"ward_waits,omitempty"`
	Wider     float64  `json:"wider,omitempty"`
	Longer    float64  `json:"longer,omitempty"` // #469: The Long Slide
	Kick      *MixKick `json:"kick,omitempty"`

	// Those of two later weapons (#469).
	Grow   *MixGrow  `json:"grow,omitempty"`
	Parade int       `json:"parade,omitempty"` // how many ghosts there are
	Round  *MixRound `json:"round,omitempty"`
	Still  float64   `json:"still_s,omitempty"`
	Cloud  *MixCloud `json:"cloud,omitempty"`

	// Those with the Herb Satchel (#469, mixes_herb.go).
	Flower *MixFlower `json:"flower,omitempty"`
	Lids   *MixLids   `json:"lids,omitempty"`
	Tuck   *MixTuck   `json:"tuck,omitempty"`

	// Toss throws the enemies of a Burst up, More is the share a Burst adds
	// to what was left, or a Parade to what one ghost copies, and Drowsy
	// slows whoever a Wave passes.
	Toss   float64    `json:"toss_blocks,omitempty"`
	More   float64    `json:"more,omitempty"`
	Drowsy *MixDrowsy `json:"drowsy,omitempty"`
}

// MixSide is one of a mix's two: any of some skills of one weapon type.
type MixSide struct {
	Weapon string   `json:"weapon"`
	Skills []string `json:"skills"`
}

// Is says whether a skill of a weapon type is one of the side's. A Twist
// keeps its skill's id.
func (d MixSide) Is(f progress.Type, k *Skill) bool {
	return k != nil && d.Weapon == f.ID() && slices.Contains(d.Skills, mixID(k))
}

func mixID(k *Skill) string {
	if k.ID == "" {
		return MixBasic
	}
	return k.ID
}

// MixRoll is how a strip rolls: Past blocks on from its end. A pillar rolls
// Past blocks from where it stood, with nothing left in it to give: it has
// Harm of its own, and knocks who it hits Knock blocks to the side.
type MixRoll struct {
	Past  float64 `json:"past_blocks"`
	Speed float64 `json:"blocks_s"`
	Thick float64 `json:"thick_blocks"`
	Harm  int     `json:"harm,omitempty"`
	Knock float64 `json:"knock_blocks,omitempty"`
}

// MixGrow makes a travelling strip Times as wide and as thick, which then
// carries the first Carries enemies it hits along, but for a steady one.
type MixGrow struct {
	Times   float64 `json:"times"`
	Carries int     `json:"carries"`
}

// MostGrown is the widest a strip grows, in blocks.
const MostGrown = 10.0

// MixRound is a spark on its way round a circle's edge.
type MixRound struct {
	Speed float64 `json:"blocks_s"`
	Thick float64 `json:"thick_blocks"`
}

// MixCloud is a small cloud over the enemy nearest the ground's middle, at
// the most Reach blocks from it. It takes Harm from that one enemy every
// Every seconds, Ticks times.
type MixCloud struct {
	Reach  float64 `json:"reach_blocks"`
	Radius float64 `json:"radius_blocks"`
	Harm   int     `json:"harm"`
	Ticks  int     `json:"ticks"`
	Every  float64 `json:"every_seconds"`
}

// MixDrowsy makes an enemy walk at Slow of its speed for Seconds.
type MixDrowsy struct {
	Slow    float64 `json:"slow"`
	Seconds float64 `json:"seconds"`
}

// MixKick sends a shot Farther times its range, and throws who it hits up.
type MixKick struct {
	Farther float64 `json:"farther"`
	Toss    float64 `json:"toss_blocks"`
}

// UsesUp says whether a mix uses the ground up.
func (m *Mix) UsesUp() bool {
	return m.Follow || m.Burst != nil || m.Wave != nil || m.Roll != nil || m.Cloud != nil
}

// Suits says whether what a mix does goes with a First that helps friends,
// or with one that does not (rule 9). A Round takes nothing from the ground,
// so either will do.
func (m *Mix) Suits(friendly bool) bool {
	return m.Round != nil || friendly == (m.Mend > 0 || m.WardWaits || m.Lids != nil)
}

// Mixes are the mixes whose weapons are built, in their order.
type Mixes []*Mix

// Of gives the mix of an id, or nil.
func (ms Mixes) Of(id string) *Mix {
	for _, m := range ms {
		if m.ID == id {
			return m
		}
	}
	return nil
}

// With gives the mixes a skill is the second of.
func (ms Mixes) With(f progress.Type, k *Skill) (out Mixes) {
	for _, m := range ms {
		if m.Second.Is(f, k) {
			out = append(out, m)
		}
	}
	return out
}

// BuiltWeapons gives the game's own weapons, to check mixes against.
func BuiltWeapons() map[progress.Type]*Weapon { return families }

// BuiltMixes gives the game's own mixes.
func BuiltMixes() Mixes { return builtMixes }

var builtMixes Mixes

// It runs after families.go's init: Go starts a package's files by name.
func init() {
	var errs []error
	if builtMixes, errs = ReadMixes(data.Weapons, families); len(errs) > 0 {
		panic(errors.Join(errs...)) // a test reads the built-in files
	}
}

// mixFile is one mix's file. Order is the mix's place among them all: the
// one its Codex page has.
type mixFile struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	Order   int    `json:"order"`
	Mix     *Mix   `json:"mix"`
	name    string
}

// ReadMixes reads the mixes of a data folder, every file of MixesDir, for
// some weapons, in the order the files give. A mix with a weapon type that
// is planned and not built yet is checked as far as it can be and left out:
// it is there once the weapon is. A file that is wrong is left out, and why
// is in the errors, each with its file's name.
func ReadMixes(files fs.FS, weapons map[progress.Type]*Weapon) (Mixes, []error) {
	names, err := fs.Glob(files, MixesDir+"/*.json")
	if err != nil {
		return nil, []error{err}
	}
	var errs []error
	var all []mixFile
	for _, name := range names {
		f := mixFile{name: name}
		b, err := fs.ReadFile(files, name)
		if err == nil {
			_, err = strictjson.Version(b, mixVersion)
		}
		if err == nil {
			err = strictjson.Decode(b, &f)
		}
		if err == nil && f.Mix == nil {
			err = errors.New("needs a mix")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		all = append(all, f)
	}
	slices.SortStableFunc(all, func(a, b mixFile) int { return a.Order - b.Order })
	var out Mixes
	pairs := map[[2]string]string{}
	for _, f := range all {
		built, err := f.Mix.check(f, weapons, pairs)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.name, err))
		} else if built {
			out = append(out, f.Mix)
		}
	}
	return out, errs
}

// check checks a mix, and says whether both its weapons are built. pairs
// has the mix of each two skills so far.
func (m *Mix) check(f mixFile, weapons map[progress.Type]*Weapon, pairs map[[2]string]string) (bool, error) {
	const at = "mix"
	switch {
	case f.Order < 1:
		return false, fmt.Errorf("order: %d is not 1 or more", f.Order)
	case !skillID.MatchString(m.ID):
		return false, fmt.Errorf("%s: id %q is not 3 to 32 of a to z and _", at, m.ID)
	case m.ID != strings.TrimSuffix(path.Base(f.name), ".json"):
		return false, fmt.Errorf("%s: id %q: the file is named after its mix", at, m.ID)
	case m.Name == "" || utf8.RuneCountInString(m.Name) > maxTwistName:
		return false, fmt.Errorf("%s: name %q is not 1 to %d letters", at, m.Name, maxTwistName)
	case m.Line == "" || utf8.RuneCountInString(m.Line) > maxTwistLine:
		return false, fmt.Errorf("%s: line %q is not 1 to %d letters: one short sentence", at, m.Line, maxTwistLine)
	}
	first, ok1, err := m.First.skills(at+".first", weapons)
	if err != nil {
		return false, err
	}
	second, ok2, err := m.Second.skills(at+".second", weapons)
	if err != nil {
		return false, err
	}
	for _, a := range m.First.Skills {
		for _, b := range m.Second.Skills {
			k := [2]string{m.First.Weapon + "." + a, m.Second.Weapon + "." + b}
			if was := pairs[k]; was != "" {
				return false, fmt.Errorf("%s: %s with %s is %s already", at, k[0], k[1], was)
			}
			pairs[k] = m.ID
		}
	}
	if err := m.numbers(at); err != nil {
		return false, err
	}
	if !ok1 || !ok2 {
		return false, nil // a weapon that is not built yet
	}
	return true, m.fits(at, first, second)
}

// skills gives a side's skills, and false when its weapon is not built.
func (d MixSide) skills(at string, weapons map[progress.Type]*Weapon) ([]*Skill, bool, error) {
	f, ok := progress.TypeByID(d.Weapon)
	switch {
	case !ok:
		return nil, false, fmt.Errorf("%s: weapon %q is not a weapon type", at, d.Weapon)
	case len(d.Skills) == 0:
		return nil, false, fmt.Errorf("%s: needs skills", at)
	}
	for i, id := range d.Skills {
		if slices.Contains(d.Skills[:i], id) {
			return nil, false, fmt.Errorf("%s: skill %q is there twice", at, id)
		}
	}
	w := weapons[f]
	if !f.Built() || w == nil {
		return nil, false, nil
	}
	var out []*Skill
	for _, id := range d.Skills {
		k := &w.Basic
		if id != MixBasic {
			i := slices.IndexFunc(w.Skills, func(s Skill) bool { return s.ID == id })
			if i < 0 {
				return nil, false, fmt.Errorf("%s: %s has no skill %q", at, d.Weapon, id)
			}
			k = &w.Skills[i]
		}
		out = append(out, k)
	}
	return out, true, nil
}

// numbers checks what a mix does by itself.
func (m *Mix) numbers(at string) error {
	does := 0
	for _, on := range []bool{m.Burn != nil, m.Mend != 0, m.Follow, m.Burst != nil, m.Wave != nil, m.Roll != nil, m.WardWaits, m.Wider != 0, m.Longer != 0, m.Kick != nil,
		m.Grow != nil, m.Parade != 0, m.Round != nil, m.Cloud != nil, m.Flower != nil, m.Lids != nil, m.Tuck != nil} {
		if on {
			does++
		}
	}
	in := func(v, lo, hi float64) bool { return v >= lo && v <= hi }
	switch {
	case does != 1:
		return fmt.Errorf("%s: does %d things, want one of burn, mend, follow, burst, wave, roll, ward_waits, wider, longer, kick, grow, parade, round, cloud, flower, lids and tuck (a mix never both heals and harms: rule 9)", at, does)
	case (m.Within != 0) != (m.Wider != 0):
		return fmt.Errorf("%s: within_s and wider go together", at)
	case m.Within != 0 && !in(m.Within, 0.5, 10):
		return fmt.Errorf("%s: within_s %v is not from 0.5 to 10", at, m.Within)
	case m.Wider != 0 && !in(m.Wider, 1.1, 2):
		return fmt.Errorf("%s: wider %v is not from 1.1 to 2", at, m.Wider)
	case m.Longer != 0 && !in(m.Longer, 1.1, 2):
		return fmt.Errorf("%s: longer %v is not from 1.1 to 2", at, m.Longer)
	case m.Mend != 0 && !in(float64(m.Mend), 1, 100):
		return fmt.Errorf("%s: mend %d is not from 1 to 100", at, m.Mend)
	case m.Burst != nil && !in(m.Burst.Radius, 1.5, 8):
		return fmt.Errorf("%s.burst: radius_blocks %v is not from 1.5 to 8 (rule 4)", at, m.Burst.Radius)
	case m.Toss != 0 && m.Burst == nil, m.More != 0 && m.Burst == nil && m.Parade == 0:
		return fmt.Errorf("%s: toss_blocks and more go with a burst, and more with a parade too", at)
	case m.Parade != 0 && !in(float64(m.Parade), 2, 6):
		return fmt.Errorf("%s: parade %d is not from 2 to 6", at, m.Parade)
	case (m.Still != 0) && m.Round == nil:
		return fmt.Errorf("%s: still_s goes with round", at)
	case m.Still != 0 && !in(m.Still, 0.5, 5):
		return fmt.Errorf("%s: still_s %v is not from 0.5 to 5", at, m.Still)
	case m.Toss != 0 && !in(m.Toss, 0.5, 5):
		return fmt.Errorf("%s: toss_blocks %v is not from 0.5 to 5", at, m.Toss)
	case !in(m.More, 0, MostMore):
		return fmt.Errorf("%s: more %v is not from 0 to %v: a mix changes the shape, not the power", at, m.More, MostMore)
	case m.Drowsy != nil && m.Wave == nil:
		return fmt.Errorf("%s: drowsy goes with a wave", at)
	case m.Drowsy != nil && !(in(m.Drowsy.Slow, 0.2, 0.9) && in(m.Drowsy.Seconds, 0.5, 10)):
		return fmt.Errorf("%s.drowsy: slow 0.2 to 0.9, seconds 0.5 to 10", at)
	}
	if k := m.Kick; k != nil && !(in(k.Farther, 1.1, 3) && in(k.Toss, 0.5, 5)) {
		return fmt.Errorf("%s.kick: farther 1.1 to 3, toss_blocks 0.5 to 5", at)
	}
	if b := m.Burn; b != nil && !(in(float64(b.Harm), 1, 100) && in(float64(b.Ticks), 1, 20) && in(b.Every, 0.1, 5)) {
		return fmt.Errorf("%s.burn: harm 1 to 100, ticks 1 to 20, every_seconds 0.1 to 5", at)
	}
	if w := m.Wave; w != nil && !(w.Length == 0 && w.Width == 0 && !w.Aside && w.From == 0 && in(w.To, 1.5, 12) && in(w.Speed, 2, 30) && in(w.Thick, 0.5, 4)) {
		return fmt.Errorf("%s.wave: a ring: to_blocks 1.5 to 12, blocks_s 2 to 30, thick_blocks 0.5 to 4, and nothing else", at)
	}
	if g := m.Grow; g != nil && !(in(g.Times, 1.1, 2) && in(float64(g.Carries), 1, 5)) {
		return fmt.Errorf("%s.grow: times 1.1 to 2, carries 1 to 5", at)
	}
	if r := m.Round; r != nil && !(in(r.Speed, 2, 40) && in(r.Thick, 0.5, 4)) {
		return fmt.Errorf("%s.round: blocks_s 2 to 40, thick_blocks 0.5 to 4", at)
	}
	if c := m.Cloud; c != nil && !(in(c.Reach, 2, 16) && in(c.Radius, 0.5, 3) && in(float64(c.Harm), 1, 100) && in(float64(c.Ticks), 1, 20) && in(c.Every, 0.1, 5)) {
		return fmt.Errorf("%s.cloud: reach_blocks 2 to 16, radius_blocks 0.5 to 3, harm 1 to 100, ticks 1 to 20, every_seconds 0.1 to 5", at)
	}
	if r := m.Roll; r != nil && !(in(float64(r.Harm), 0, 100) && in(r.Knock, 0, 5)) {
		return fmt.Errorf("%s.roll: harm 0 to 100, knock_blocks 0 to 5", at)
	}
	if r := m.Roll; r != nil && !(in(r.Past, 1, 16) && in(r.Speed, 2, 30) && in(r.Thick, 0.5, 4)) {
		return fmt.Errorf("%s.roll: past_blocks 1 to 16, blocks_s 2 to 30, thick_blocks 0.5 to 4", at)
	}
	return m.herbNumbers(at)
}

// fits checks what a mix does against its skills.
func (m *Mix) fits(at string, first, second []*Skill) error {
	for _, k := range first {
		sp, id := k.Spot, mixID(k)
		if err := m.herbFits(at, k, true); err != nil {
			return err
		}
		if m.Flower != nil {
			continue // a fence stands
		}
		if m.Within > 0 {
			if sp != nil {
				return fmt.Errorf("%s.first: %s lies on the ground: no within_s", at, id)
			}
			continue
		}
		if r := k.Raise; m.Roll != nil && r != nil && r.Radius > 0 && !r.Ring {
			if m.Roll.Harm == 0 {
				return fmt.Errorf("%s.roll: %s stands and has nothing left to give: it needs harm", at, id)
			}
			continue
		}
		if sp == nil {
			return fmt.Errorf("%s.first: %s leaves nothing on the ground to go through", at, id)
		}
		if !m.Suits(sp.Friendly()) {
			return fmt.Errorf("%s: %s and what the mix does: one heals and the other harms (rule 9)", at, id)
		}
		switch {
		case m.Roll != nil && sp.Strip == nil:
			return fmt.Errorf("%s.roll: %s is not a strip", at, id)
		case m.Roll != nil && (m.Roll.Harm != 0 || m.Roll.Knock != 0):
			return fmt.Errorf("%s.roll: harm and knock_blocks are a pillar's: %s gives what was left in it", at, id)
		case (m.Round != nil || m.Cloud != nil) && (sp.Strip != nil || sp.Fan != nil):
			return fmt.Errorf("%s: %s is not a circle", at, id)
		case m.Burst != nil && !(sp.Strip == nil && m.Burst.Radius >= sp.Radius), m.Wave != nil && !(sp.Strip == nil && m.Wave.To >= sp.Radius):
			return fmt.Errorf("%s: it is smaller than %s, whose ground it is given on", at, id)
		}
	}
	for _, k := range second {
		sh, id := k.Shot, mixID(k)
		if err := m.herbFits(at, k, false); err != nil {
			return err
		}
		flies := sh != nil && sh.Mend == 0 && sh.Burst == nil
		switch {
		case (m.Burn != nil || m.Mend > 0 || m.Follow || m.Kick != nil || m.Round != nil) && !flies:
			return fmt.Errorf("%s.second: %s is not a shot that flies and hits", at, id)
		case m.WardWaits && !(k.Spot != nil && k.Spot.Ward != nil):
			return fmt.Errorf("%s.second: %s gives no ward", at, id)
		case (m.Wider > 0 || m.Longer > 0) && !(k.Move != nil && !k.Move.Back && k.Harm > 0):
			return fmt.Errorf("%s.second: %s is not a dash that harms", at, id)
		case m.Grow != nil && (k.Wave == nil || k.Wave.Ring()):
			return fmt.Errorf("%s.second: %s is not a strip that travels", at, id)
		case m.Cloud != nil && k.Spot == nil:
			return fmt.Errorf("%s.second: %s stays nowhere for a cloud to come of", at, id)
		}
		if _, boo := Own[LittleBoo](k); m.Parade > 0 && !boo {
			return fmt.Errorf("%s.second: %s calls no ghost", at, id)
		}
		what, adds, whole := "", 0, k.Harm
		switch {
		case m.Burn != nil:
			what, adds = "burn", m.Burn.Harm*m.Burn.Ticks
		case m.Roll != nil:
			what, adds = "roll", m.Roll.Harm
		case m.Cloud != nil:
			what, adds, whole = "cloud", m.Cloud.Harm*m.Cloud.Ticks, k.Whole()
		}
		for _, f := range first {
			if most := MostMore * float64(f.Whole()+whole); float64(adds) > most {
				return fmt.Errorf("%s.%s: %d harm is more than a quarter of %s and %s (%v)", at, what, adds, mixID(f), id, most)
			}
		}
	}
	return nil
}

// Whole gives the harm a skill takes from an enemy: a spot, from one that
// stays in it.
func (k *Skill) Whole() int {
	sp := k.Spot
	if sp == nil {
		return k.Harm
	}
	whole := sp.FirstHarm + k.Harm*sp.Ticks()
	if sp.End != nil {
		whole += sp.End.Harm
	}
	return whole
}
