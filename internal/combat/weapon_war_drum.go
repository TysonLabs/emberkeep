package combat

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The parts of a skill that only the War Drum has (#469,
// docs/storyboards/war-drum.md): its beat, the march, and what its Twists
// leave behind. The server's half is internal/server/weapon_war_drum.go.

// The beat is one for every drum there is, by the server's time: two
// drummers beside each other are always on the same one.
const (
	DrumRound = 2.0 // a round is four beats, in seconds
	DrumBeat  = DrumRound / 4
	DrumBig   = 3 * DrumBeat // when in a round the square meets the feet
)

// Two sizes of a Spot that say what it is: DrumSquare is the square that
// closes in on a drummer's feet, as far out as it starts, and DrumMark one
// beat of a drum roll on a keeper, whose own game takes it off their waits.
const (
	DrumSquare = 3.0
	DrumMark   = 0.8
)

// DrumOff gives how far a moment is from the nearest big beat, in seconds:
// below 0 before it, above 0 after it.
func DrumOff(now float64) float64 {
	off := math.Mod(now-DrumBig, DrumRound)
	if off < 0 {
		off += DrumRound
	}
	if off > DrumRound/2 {
		off -= DrumRound
	}
	return off
}

// OnBeat makes a blow with a fan bigger when it was started on the big
// beat: up to Early seconds before the square meets the feet, or Late after.
type OnBeat struct {
	Harm  int     `json:"harm"`
	Reach float64 `json:"reach_blocks"`
	Early float64 `json:"early_s"`
	Late  float64 `json:"late_s"`
}

func (o OnBeat) Check(at string) error {
	return first(harmIn(at, o.Harm), within(at, "reach_blocks", o.Reach, 1.5, 16), within(at, "early_s", o.Early, 0.05, 0.4), within(at, "late_s", o.Late, 0.05, 0.4))
}

func (o OnBeat) Scaled(harm, _ func(int) int) Part { o.Harm = harm(o.Harm); return o }

// Hits says whether a press at a moment is on the beat.
func (o OnBeat) Hits(now float64) bool {
	off := DrumOff(now)
	return off >= -o.Early && off <= o.Late
}

// Bigger gives the blow as it is on the beat.
func (o OnBeat) Bigger(s *Skill) *Skill {
	c := *s
	c.Harm = o.Harm
	if s.Fan != nil {
		f := *s.Fan
		f.Reach = o.Reach
		c.Fan = &f
	}
	return &c
}

// Big says whether a blow is the bigger one.
func (o OnBeat) Big(s *Skill) bool { return s.Fan != nil && s.Fan.Reach == o.Reach }

// InStep is what a keeper who marches has: every blow Harder times as hard,
// for Seconds after they were last in the march. On a spot it is for all
// inside. On a wave it is for those in its way as it starts, who run Faster
// too.
type InStep struct {
	Harder  float64 `json:"harder"`
	Seconds float64 `json:"seconds"`
	Faster  float64 `json:"faster,omitempty"`
}

func (o InStep) Check(at string) error {
	if o.Faster != 0 {
		if err := within(at, "faster", o.Faster, 1.05, 2); err != nil {
			return err
		}
	}
	return first(within(at, "harder", o.Harder, 1.05, 1.5), within(at, "seconds", o.Seconds, 0.1, 15))
}
func (o InStep) Scaled(_, _ func(int) int) Part { return o }

// Footprints are what a march leaves where its drummer walked (Lay a
// Trail): one each Apart blocks, Radius round, for Seconds. A keeper on one
// is in the march.
type Footprints struct {
	Apart   float64 `json:"apart_blocks"`
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
}

func (o Footprints) Check(at string) error {
	return first(within(at, "apart_blocks", o.Apart, 1, 4), within(at, "radius_blocks", o.Radius, 0.5, 3), within(at, "seconds", o.Seconds, 1, 15))
}
func (o Footprints) Scaled(_, _ func(int) int) Part { return o }

// Boots stamp on each big beat of a march (Big Boots): on the enemy nearest
// the drummer within Reach, or beside them. The ground they stamp shows
// from the beat before.
type Boots struct {
	Harm   int     `json:"harm"`
	Radius float64 `json:"radius_blocks"`
	Reach  float64 `json:"within_blocks"`
	Toss   float64 `json:"toss_blocks"`
}

func (o Boots) Check(at string) error {
	return first(harmIn(at, o.Harm), within(at, "radius_blocks", o.Radius, 1.5, 4), within(at, "within_blocks", o.Reach, 1, 10), within(at, "toss_blocks", o.Toss, 0.5, 5))
}
func (o Boots) Scaled(harm, _ func(int) int) Part { o.Harm = harm(o.Harm); return o }

// Hurry makes the waits of the skills of all in a held circle run Times as
// fast. Two drums do not add up, and no Drum Roll comes back sooner by it.
type Hurry struct {
	Times float64 `json:"times"`
}

func (o Hurry) Check(at string) error          { return within(at, "times", o.Times, 1.1, 3) }
func (o Hurry) Scaled(_, _ func(int) int) Part { return o }

// Gives is how many seconds one beat of a held skill takes off each wait.
func (o Hurry) Gives(s *Skill) float64 {
	if s == nil || s.Held == nil {
		return 0
	}
	return (o.Times - 1) * s.Held.Every
}

// SmallDrums are given to each friend in the circle as a drum roll ends
// (Everybody Drum): each beats on for Seconds, for all within Radius of it.
type SmallDrums struct {
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
}

func (o SmallDrums) Check(at string) error {
	return first(within(at, "radius_blocks", o.Radius, 1, 6), within(at, "seconds", o.Seconds, 0.5, 8))
}
func (o SmallDrums) Scaled(_, _ func(int) int) Part { return o }

// SoftGround stays where a circle hit (Bouncy Ground), for Seconds: the
// enemies in it bounce Toss high each Every seconds and take Harm, and a
// keeper's jump there goes Jump high.
type SoftGround struct {
	Seconds float64 `json:"seconds"`
	Every   float64 `json:"every_s"`
	Harm    int     `json:"harm"`
	Toss    float64 `json:"toss_blocks"`
	Jump    float64 `json:"jump_blocks"`
}

func (o SoftGround) Check(at string) error {
	return first(harmIn(at, o.Harm), within(at, "seconds", o.Seconds, 1, 10), within(at, "every_s", o.Every, 0.5, 2), within(at, "toss_blocks", o.Toss, 0.5, 5),
		within(at, "jump_blocks", o.Jump, 2, 6))
}
func (o SoftGround) Scaled(harm, _ func(int) int) Part { o.Harm = harm(o.Harm); return o }

func harmIn(at string, harm int) error {
	if harm < 1 || harm > 1000 {
		return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, harm)
	}
	return nil
}

var (
	_ = OwnPart("on_beat", OnBeat{})
	_ = OwnPart("in_step", InStep{})
	_ = OwnPart("footprints", Footprints{})
	_ = OwnPart("boot_stamps", Boots{})
	_ = OwnPart("hurry", Hurry{})
	_ = OwnPart("small_drums", SmallDrums{})
	_ = OwnPart("soft_ground", SoftGround{})
)

// DrumGives is what one beat of a drum roll takes off each wait, in seconds,
// for the drummer's Twist: its place and its choice, 0 for none.
func DrumGives(at, choice int) float64 {
	w := Of(progress.WarDrum)
	var tw progress.Twists
	if choice > 0 && at >= 0 && at < len(tw.Picks) {
		tw.Picks[at] = uint8(choice)
	}
	if w = w.Twisted(tw); w == nil {
		return 0
	}
	for i := range w.Skills {
		if o, ok := Own[Hurry](&w.Skills[i]); ok {
			return o.Gives(&w.Skills[i])
		}
	}
	return 0
}

// Hurry takes seconds off the wait of every skill of the weapon in hand but
// one that hurries others itself.
func (f *Fighter) Hurry(seconds float64) {
	if f.weapon == nil || !(seconds > 0) {
		return
	}
	for i := range f.waits {
		if _, drums := Own[Hurry](&f.weapon.Skills[i]); !drums {
			f.waits[i] = max(0, f.waits[i]-seconds)
		}
	}
}
