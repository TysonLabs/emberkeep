package impact

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The effects language (#479, docs/storyboards/effects.md), in
// data/effects/beats.json: the rules every effect shares, whoever made
// it. Every effect has four beats, gather, release, hit and leave, and
// each emitter of abilities.json says which it is of. This file says how
// long the beats last, how the look grows with the weapon's level, how
// much fainter a friend's effect is than the player's own, how many
// bright flashes may come in a second, what Reduced motion calms, and how
// each ground answers a hit with cubes of its own colour. See "The four
// beats" in docs/animation.md.

// beatsVersion is the version of beats.json this code reads.
const beatsVersion = 1

// The beats, by the name abilities.json gives them.
const (
	BeatGather  = "gather"  // the body winds up
	BeatRelease = "release" // the blow or the shot is on its way
	BeatHit     = "hit"     // it lands
	BeatLeave   = "leave"   // what stays a moment
)

// BeatNames are the four beats, in their order.
var BeatNames = []string{BeatGather, BeatRelease, BeatHit, BeatLeave}

// BeatsFile is the file data/effects/beats.json.
type BeatsFile struct {
	Version int `json:"$schema_version"`
	// ReleaseMS is how long before its hit a blow's release starts: all of
	// the wind-up before it is the gather. HitMS is how long the hit
	// lasts, the same at every level; the leave comes after it.
	ReleaseMS float64 `json:"release_ms"`
	HitMS     float64 `json:"hit_ms"`
	// Growth is how the look grows, by the weapon's level: the stage in
	// use is the last whose from_level the level has reached.
	Growth []GrowthFile `json:"growth"`
	// Friend is what is kept of another keeper's effects.
	Friend FriendFile `json:"friend"`
	// Flashes caps the bright flashes.
	Flashes FlashesFile `json:"flashes"`
	// Calm is what Reduced motion keeps, besides abilities.json's
	// reduced_motion.
	Calm CalmFile `json:"calm"`
	// Cubes is the share of the cubes of the ground each effects quality
	// keeps.
	Cubes CubesFile `json:"cubes"`
	// Grounds are how each ground answers a hit, by the names of
	// emitters.json's materials.
	Grounds map[string]GroundFile `json:"grounds"`
	// Weapons are each weapon's own shape of light at a hit, by family id:
	// emitters that fire where the hit lands, from the level each names.
	Weapons map[string][]AbilityEmitterFile `json:"weapons"`
}

// GrowthFile is one stage of the look.
type GrowthFile struct {
	FromLevel  int     `json:"from_level"`
	SizeShare  float64 `json:"size_share"`  // of each mote's and ribbon's size; never of what lies on the ground
	CountShare float64 `json:"count_share"` // of each emitter's rate and count
	HaloShare  float64 `json:"halo_share"`  // of each halo's opacity
	CubesShare float64 `json:"cubes_share"` // of the cubes a skill's hit throws
}

// FriendFile is what is kept of another keeper's effects, so that the
// player's own are the plain ones and the danger is plainer still.
type FriendFile struct {
	AlphaShare float64 `json:"alpha_share"` // of each opacity
	CountShare float64 `json:"count_share"` // of each emitter's rate and count
	CubesShare float64 `json:"cubes_share"` // of the cubes
	Glow       bool    `json:"glow"`        // their halos
	Flash      bool    `json:"flash"`       // their flashes and stars
	FillShare  float64 `json:"fill_share"`  // of the fill of their ground shapes: the line stays whole
	// MotesShare is the most of the motes on screen that may be friends',
	// so theirs never keep the player's own from showing.
	MotesShare float64 `json:"motes_share"`
	// MendFullWithinBlocks shows a friend's mending circle in full while
	// the player is this near its edge: they need to find it.
	MendFullWithinBlocks float64 `json:"mend_full_within_blocks"`
}

// FlashesFile caps the bright flashes: the pale flash over a slam, the
// flash of light of a hit, and every emitter marked flash.
type FlashesFile struct {
	MostASecond int `json:"most_a_second"`
	// KeptForDanger of them are kept for the enemies' own.
	KeptForDanger int `json:"kept_for_danger"`
	// TogetherMS counts flashes that start this close together as one.
	TogetherMS float64 `json:"together_ms"`
}

// CalmFile is what Reduced motion keeps.
type CalmFile struct {
	SpeedShare   float64 `json:"speed_share"`    // of how fast each mote starts
	CubesShare   float64 `json:"cubes_share"`    // of the cubes
	CubesUpShare float64 `json:"cubes_up_share"` // of how fast the cubes rise; they do not spin or hop
	FlashShare   float64 `json:"flash_share"`    // of each flash's opacity
	FlashesMost  int     `json:"flashes_most"`   // flashes a second
	// Still keeps a wave on the ground at its full size while it fades,
	// and shows no ripple of the ground.
	Still bool `json:"still"`
}

// CubesFile is the share of the cubes each effects quality keeps.
type CubesFile struct {
	High float64 `json:"high"`
	Low  float64 `json:"low"`
	Off  float64 `json:"off"`
}

// GroundFile is how one ground answers a hit: what becomes of the cubes a
// slam, a swing or a skill throws. The shares are of the move's own
// numbers.
type GroundFile struct {
	CubesShare float64 `json:"cubes_share"` // how many
	// SizeBlocks is the size of a cube: along, up and across. A plank's is
	// a board. SizeJitter makes each larger or smaller by up to this share.
	SizeBlocks   [3]float64 `json:"size_blocks"`
	SizeJitter   float64    `json:"size_jitter"`
	UpShare      float64    `json:"up_share"`
	OutShare     float64    `json:"out_share"`
	GravityShare float64    `json:"gravity_share"`
	SpinShare    float64    `json:"spin_share"`
	BounceShares []float64  `json:"bounce_shares"` // as an emitter's; empty: it stays where it falls
	LifeShare    float64    `json:"life_share"`
}

// ReadBeats reads a beats.json file. name is for messages.
func ReadBeats(name string, b []byte) (BeatsFile, error) {
	var f BeatsFile
	if _, err := strictjson.Version(b, beatsVersion); err != nil {
		return BeatsFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return BeatsFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return BeatsFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// WriteBeats writes a beats.json file the same way every time.
func WriteBeats(f BeatsFile) []byte {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		panic(err) // the file holds only numbers, strings and lists
	}
	return append(b, '\n')
}

// WeaponNames are the weapons that may have a shape of light, by family
// id. A new weapon goes at the end.
var WeaponNames = []string{"sword_shield", "bow", "fire_staff", "ember_censer", "herb_satchel"}

func (f *BeatsFile) check() error {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	amount := func(name string, v, least, most float64) {
		if !(v >= least && v <= most) {
			say("%s is %v: from %v to %v", name, v, least, most)
		}
	}
	amount("release_ms", f.ReleaseMS, 0, 1000)
	amount("hit_ms", f.HitMS, 1, 1000)
	if len(f.Growth) == 0 || f.Growth[0].FromLevel != 1 {
		say("growth starts at from_level 1")
	}
	for i, g := range f.Growth {
		n := fmt.Sprintf("growth[%d]", i+1)
		if i > 0 && g.FromLevel <= f.Growth[i-1].FromLevel {
			say("%s.from_level is %d: above the stage before it", n, g.FromLevel)
		}
		amount(n+".size_share", g.SizeShare, 0.1, 3)
		amount(n+".count_share", g.CountShare, 0, 4)
		amount(n+".halo_share", g.HaloShare, 0, 4)
		amount(n+".cubes_share", g.CubesShare, 0, 10)
	}
	r := f.Friend
	amount("friend.alpha_share", r.AlphaShare, 0, 1)
	amount("friend.count_share", r.CountShare, 0, 1)
	amount("friend.cubes_share", r.CubesShare, 0, 1)
	amount("friend.fill_share", r.FillShare, 0, 1)
	amount("friend.motes_share", r.MotesShare, 0, 1)
	amount("friend.mend_full_within_blocks", r.MendFullWithinBlocks, 0, 64)
	fl := f.Flashes
	// Three a second is the most that is safe for people whom flashing
	// light harms (WCAG 2.3.1), so the file may ask for less, never more.
	if fl.MostASecond < 0 || fl.MostASecond > 3 {
		say("flashes.most_a_second is %d: from 0 to 3", fl.MostASecond)
	}
	if fl.KeptForDanger < 0 || fl.KeptForDanger > fl.MostASecond {
		say("flashes.kept_for_danger is %d: from 0 to most_a_second", fl.KeptForDanger)
	}
	amount("flashes.together_ms", fl.TogetherMS, 0, 200)
	c := f.Calm
	amount("calm.speed_share", c.SpeedShare, 0, 1)
	amount("calm.cubes_share", c.CubesShare, 0, 1)
	amount("calm.cubes_up_share", c.CubesUpShare, 0, 1)
	amount("calm.flash_share", c.FlashShare, 0, 1)
	if c.FlashesMost < 0 || c.FlashesMost > fl.MostASecond {
		say("calm.flashes_most is %d: from 0 to flashes.most_a_second", c.FlashesMost)
	}
	amount("cubes.high", f.Cubes.High, 0, 1)
	amount("cubes.low", f.Cubes.Low, 0, f.Cubes.High)
	amount("cubes.off", f.Cubes.Off, 0, f.Cubes.Low)
	for name, g := range f.Grounds {
		n := "grounds." + name
		if !slices.Contains(MaterialNames, name) {
			say("grounds has %q: the materials are %s", name, strings.Join(MaterialNames, ", "))
		}
		amount(n+".cubes_share", g.CubesShare, 0, 4)
		for i, s := range g.SizeBlocks {
			// Today's debris: no piece is larger than half a block.
			amount(fmt.Sprintf("%s.size_blocks[%d]", n, i+1), s, 0.01, 0.5)
		}
		amount(n+".size_jitter", g.SizeJitter, 0, 0.9)
		amount(n+".up_share", g.UpShare, 0, 4)
		amount(n+".out_share", g.OutShare, 0, 4)
		amount(n+".gravity_share", g.GravityShare, 0.05, 4)
		amount(n+".spin_share", g.SpinShare, 0, 4)
		amount(n+".life_share", g.LifeShare, 0.1, 4)
		if len(g.BounceShares) > 8 {
			say("%s.bounce_shares has %d: at most 8", n, len(g.BounceShares))
		}
		for i, s := range g.BounceShares {
			amount(fmt.Sprintf("%s.bounce_shares[%d]", n, i+1), s, 0, 1)
		}
	}
	for name, ems := range f.Weapons {
		if !slices.Contains(WeaponNames, name) {
			say("weapons has %q: the weapons are %s", name, strings.Join(WeaponNames, ", "))
		}
		for i := range ems {
			n := fmt.Sprintf("weapons.%s[%d]", name, i+1)
			problems = append(problems, ems[i].check(n, PlayerSide)...)
			if ems[i].Attach != "projectile" || ems[i].When != whenHit || ems[i].Beat != BeatHit {
				say("%s: a weapon's shape shows where the hit lands: attach projectile, when hit, beat hit", n)
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

// Set from beats.json (UseBeats).
var (
	tunedBeats  BeatsFile
	weaponUses  = map[string][]*abilityEmitter{}
	wholeGrowth = GrowthFile{FromLevel: 1, SizeShare: 1, CountShare: 1, HaloShare: 1, CubesShare: 1}
)

// TunedBeats gives the beats.json in use.
func TunedBeats() BeatsFile { return tunedBeats }

// UseBeats puts a beats.json in use. It must have been read with
// ReadBeats. It is not safe to call while effects are drawn or passed on
// another goroutine.
func UseBeats(f BeatsFile) {
	tunedBeats = f
	weaponUses = map[string][]*abilityEmitter{}
	for name, ems := range f.Weapons {
		for _, e := range ems {
			weaponUses[name] = append(weaponUses[name], readyAbilityEmitter(e))
		}
	}
}

// BuiltInBeats reads the beats.json built into the program.
func BuiltInBeats() (BeatsFile, error) {
	b, err := data.Effects.ReadFile("effects/beats.json")
	if err != nil {
		return BeatsFile{}, err
	}
	return ReadBeats("beats.json", b)
}

// GrowthAt gives the stage of the look at a weapon's level. A level not
// known (0) is the first.
func GrowthAt(level int) GrowthFile {
	out := wholeGrowth
	for i, g := range tunedBeats.Growth {
		if i == 0 || level >= g.FromLevel {
			out = g
		}
	}
	return out
}

// beatOf gives the beat an emitter of a file with none is of: what it
// does tells it.
func beatOf(f AbilityEmitterFile) string {
	switch {
	case f.Beat != "":
		return f.Beat
	case f.When == whenCastStart || f.When == whenHit || f.When == whenAfter:
		return BeatHit
	case f.When == whenLoop && f.Attach == "projectile":
		return BeatRelease
	}
	return BeatLeave
}

// BeatAt gives the beat a blow is in, since seconds after it began, for a
// blow that hits at hit seconds.
func BeatAt(since, hit float64) string {
	switch {
	case since >= hit+tunedBeats.HitMS/1000:
		return BeatLeave
	case since >= hit:
		return BeatHit
	case since >= hit-tunedBeats.ReleaseMS/1000:
		return BeatRelease
	}
	return BeatGather
}

// cubesShare gives the share of a hit's cubes that are kept: by the
// effects quality, for a friend's and with Reduced motion.
func cubesShare(friend bool) float64 {
	c := tunedBeats.Cubes
	share := c.High
	switch quality {
	case Low:
		share = c.Low
	case EffectsOff:
		share = c.Off
	}
	if friend {
		share *= tunedBeats.Friend.CubesShare
	}
	if reducedMotion {
		share *= tunedBeats.Calm.CubesShare
	}
	return share
}

// answered gives an emitter as a ground answers it: cubes of the ground's
// own size, number and way of flying, grown by a share, of which kept is
// the share that shows. All of them are made, so what shows is the same
// cubes in every game, only fewer. Other emitters, and a ground with no
// answer, are as they were.
func answered(em emitter, on string, share, kept float64) emitter {
	if em.kind != kindDebris || !em.ground {
		return em
	}
	if g, ok := tunedBeats.Grounds[on]; ok {
		share *= g.CubesShare
		em.size, em.sizeJitter = g.SizeBlocks, g.SizeJitter
		em.up = [2]float64{em.up[0] * g.UpShare, em.up[1] * g.UpShare}
		em.out = [2]float64{em.out[0] * g.OutShare, em.out[1] * g.OutShare}
		em.gravity *= g.GravityShare
		em.spin *= g.SpinShare
		em.bounces = g.BounceShares
		em.life = [2]float64{em.life[0] * g.LifeShare, em.life[1] * g.LifeShare}
		em.shrink = math.Min(em.shrink, em.life[0])
	}
	if reducedMotion {
		up := tunedBeats.Calm.CubesUpShare
		em.up = [2]float64{em.up[0] * up, em.up[1] * up}
		em.spin, em.bounces = 0, nil
	}
	em.count = int(math.Round(float64(em.count) * share))
	em.drop = 1 - kept
	return em
}

// thrownAt gives what a player's hit throws from a ground, ready for it:
// each emitter answered by the ground, and with a friend's hit no sparks
// and fainter, fewer extras.
func thrownAt(ems []emitter, on string, friend bool, grown float64) []emitter {
	out := make([]emitter, 0, len(ems))
	fr := tunedBeats.Friend
	for _, em := range ems {
		em = answered(em, on, grown, cubesShare(friend))
		if friend && em.kind != kindDebris {
			if em.kind == kindSpark && !fr.Flash {
				continue
			}
			em.drop = 1 - fr.CountShare
			em.opacity *= fr.AlphaShare
		}
		if em.count > 0 {
			out = append(out, em)
		}
	}
	return out
}

// groundOf gives the name of the material of a block, or "".
func groundOf(b world.BlockID) string {
	if m := materialOf[b]; m != nil {
		return m.name
	}
	return ""
}

// flashGate counts the bright flashes of the last second.
type flashGate struct {
	at []float64 // when each started, by the effects' clock, the oldest first
}

// allow says whether a bright flash may start now, and counts it if so.
// danger is an enemy's: it may use those kept for it.
func (f *flashGate) allow(now float64, danger bool) bool {
	rules := tunedBeats.Flashes
	most, kept := rules.MostASecond, rules.KeptForDanger
	if reducedMotion {
		most = min(most, tunedBeats.Calm.FlashesMost)
		kept = min(kept, most-1) // one is left for the player's own
	}
	keep := make([]float64, 0, len(f.at)+1)
	for _, t := range f.at {
		if now-t < 1 {
			keep = append(keep, t)
		}
	}
	f.at = keep
	if n := len(keep); n > 0 && now-keep[n-1] <= rules.TogetherMS/1000 {
		return true // the same flash, to the eye
	}
	if !danger {
		most -= max(0, kept)
	}
	if len(keep) >= most {
		return false
	}
	f.at = append(f.at, now)
	return true
}

// MayFlash says whether a bright flash may start now, and counts it:
// flashes.most_a_second in beats.json caps them, so a busy fight never
// strobes. danger is an enemy's flash, which some are kept for.
func (e *Effects) MayFlash(danger bool) bool { return e.gate.allow(e.clock, danger) }

// FlashShare is the share of a flash's strength that shows: less with
// Reduced motion.
func FlashShare() float64 {
	if reducedMotion {
		return tunedBeats.Calm.FlashShare
	}
	return 1
}
