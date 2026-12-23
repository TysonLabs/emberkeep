package combat

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Perks (#322). A perk is a stat and a fraction in
// data/progress/progress.json; Character.Bonus sums the picked perks of a
// weapon that change a stat (0.15 is 15% more, -0.15 15% less). Perked
// gives a blow's skill with them: the server uses it for what a blow does,
// and the game for a skill's wait and the swing's forward step, so the two
// agree on every number.

// The perk stats, as progress.json names them.
const (
	StatSlamHarm     = "slam_harm"
	StatSlamWait     = "slam_wait"
	StatFinisherHarm = "finisher_harm"
	StatSwingStep    = "swing_step"
	StatArrowSpeed   = "arrow_speed"
	StatRainSize     = "rain_size"
	StatFarHarm      = "far_harm"
	StatRainWait     = "rain_wait"
	StatBurningTime  = "burning_time"
	StatBurningSize  = "burning_size"
	StatBoltHarm     = "bolt_harm"
	StatBoltBurn     = "bolt_burn"
	StatRingHeal     = "ring_heal"
	StatRingSize     = "ring_size"
	StatWaveHarm     = "wave_harm"
	StatRingWait     = "ring_wait"
)

// Stats are every perk stat the game knows, by weapon family. The data
// check holds progress.json to them.
var Stats = [progress.Families][]string{
	progress.SwordShield: {StatSlamHarm, StatSlamWait, StatFinisherHarm, StatSwingStep},
	progress.Bow:         {StatArrowSpeed, StatRainSize, StatFarHarm, StatRainWait},
	progress.FireStaff:   {StatBurningTime, StatBurningSize, StatBoltHarm, StatBoltBurn},
	progress.EmberCenser: {StatRingHeal, StatRingSize, StatWaveHarm, StatRingWait},
}

// FarShare is how far along its range an arrow has flown before Far Shot
// adds its harm: the far half.
const FarShare = 0.5

// Bonus gives the sum of a weapon's picked perks for a stat.
type Bonus func(stat string) float64

// waitStat is the stat that shortens a family's signature skill's wait;
// the Fire Staff has none.
var waitStat = [progress.Families]string{StatSlamWait, StatRainWait, "", StatRingWait}

// The masteries' effects (#322 item 6), on the signature skill (n 1) of a
// weapon whose mastery is picked. Mighty Burning Ground and Mighty Ring of
// Embers are drafts waiting on design's words.
const (
	MasteryKnock      = 2.0 // Mighty Shield Slam: blocks a creature is pushed
	MasterySticky     = 4.0 // Sticky Rain: seconds the patch stays
	StickySlow        = 0.5 // how fast a creature walks in a sticky patch
	MasteryBlazeSize  = 1.5 // Mighty Burning Ground: its radius
	MasteryRingLonger = 1.5 // Mighty Ring of Embers: its seconds
)

// Perked gives a blow's skill with the perks of its weapon, and with its
// mastery when mastered: n is its place (0 the basic attack) and step its
// combo step. A skill a perk does not change is given back as it is; one
// it changes is a copy, with its own Shot and Spot, so the weapon's skills
// never change.
func Perked(w *Weapon, s *Skill, n, step int, bonus Bonus, mastered bool) *Skill {
	if w == nil || s == nil || bonus == nil {
		return s
	}
	c := *s
	if c.Shot != nil {
		sh := *c.Shot
		c.Shot = &sh
		if sh.Burn != nil {
			b := *sh.Burn
			c.Shot.Burn = &b
		}
	}
	if c.Spot != nil {
		sp := *c.Spot
		c.Spot = &sp
	}
	more := func(stat string) float64 { return 1 + bonus(stat) }
	harm := func(stat string) { c.Harm = int(math.Round(float64(c.Harm) * more(stat))) }
	switch w.Kind {
	case progress.SwordShield:
		switch {
		case n == 1:
			harm(StatSlamHarm)
			if mastered {
				c.Knock = max(c.Knock, MasteryKnock)
			}
		case n == 0 && step == StepFinisher:
			harm(StatFinisherHarm)
		}
	case progress.Bow:
		switch {
		case n == 0 && c.Shot != nil:
			c.Shot.Speed *= more(StatArrowSpeed)
			c.Shot.Far = bonus(StatFarHarm)
		case n == 1 && c.Spot != nil:
			c.Spot.Radius *= more(StatRainSize)
			if mastered {
				c.Spot.Sticky = MasterySticky
			}
		}
	case progress.FireStaff:
		switch {
		case n == 0:
			harm(StatBoltHarm)
			if c.Shot != nil && c.Shot.Burn != nil {
				c.Shot.Burn.Ticks = int(math.Ceil(float64(c.Shot.Burn.Ticks) * more(StatBoltBurn)))
			}
		case n == 1 && c.Spot != nil:
			c.Spot.Radius *= more(StatBurningSize)
			c.Spot.Seconds *= more(StatBurningTime)
			if mastered {
				c.Spot.Radius *= MasteryBlazeSize
			}
		}
	case progress.EmberCenser:
		switch {
		case n == 0:
			harm(StatWaveHarm)
		case n == 1 && c.Spot != nil:
			c.Spot.Radius *= more(StatRingSize)
			c.Spot.Heal = int(math.Round(float64(c.Spot.Heal) * more(StatRingHeal)))
			if mastered {
				c.Spot.Seconds *= MasteryRingLonger
			}
		}
	}
	return &c
}

// WaitShare gives the share of its whole wait a weapon's skill n (from 1)
// waits with the perks: 0.85 with one 15% shorter wait. The Fire Staff has
// no wait perk.
func WaitShare(f progress.Family, n int, bonus Bonus) float64 {
	if n != 1 || f < 0 || f >= progress.Families || bonus == nil || waitStat[f] == "" {
		return 1
	}
	return math.Max(0.1, 1+bonus(waitStat[f]))
}

// StepShare gives the share of its forward step a swing of the Sword &
// Shield takes with Long Step.
func StepShare(f progress.Family, bonus Bonus) float64 {
	if f != progress.SwordShield || bonus == nil {
		return 1
	}
	return math.Max(0, 1+bonus(StatSwingStep))
}

// Stronger gives a blow's skill with damage percent more harm, from the
// keeper's worn weapon (#323): its hits, a spot's first harm and its own
// or a shot's burn. Healing is not harm and stays as it is. The skill
// given is a copy; s is not changed.
func Stronger(s *Skill, damage float64) *Skill {
	if s == nil || damage == 0 {
		return s
	}
	more := func(h int) int { return gear.Harm(h, damage) }
	c := *s
	c.Harm = more(c.Harm)
	if c.Burn != nil {
		b := *c.Burn
		b.Harm = more(b.Harm)
		c.Burn = &b
	}
	if c.Spot != nil && c.Spot.FirstHarm > 0 {
		sp := *c.Spot
		sp.FirstHarm = more(sp.FirstHarm)
		c.Spot = &sp
	}
	if c.Shot != nil && c.Shot.Burn != nil {
		sh, b := *c.Shot, *c.Shot.Burn
		b.Harm = more(b.Harm)
		sh.Burn = &b
		c.Shot = &sh
	}
	c.scaled(more, func(h int) int { return h })
	return &c
}

// Levelled gives a blow's skill with what the keeper's levels give it
// (#367 part 1, progress.Tuning.Harm and Heal): harm times its hits, its
// own or a shot's burn, a spot's harm and a spot's first harm (#371);
// heal times a spot's heal and its ward (#371, S3: the weapon level
// scales heals and wards, the keeper level does not). An amount above 0
// stays at least 1. The skill given is a copy; s is not changed.
func Levelled(s *Skill, harm, heal float64) *Skill {
	if s == nil || harm == 1 && heal == 1 {
		return s
	}
	times := func(h int, by float64) int {
		if h <= 0 {
			return h
		}
		return max(1, int(math.Round(float64(h)*by)))
	}
	more := func(h int) int { return times(h, harm) }
	c := *s
	c.Harm = more(c.Harm)
	if c.Burn != nil {
		b := *c.Burn
		b.Harm = more(b.Harm)
		c.Burn = &b
	}
	if c.Spot != nil {
		sp := *c.Spot
		sp.FirstHarm = more(sp.FirstHarm)
		sp.Heal = times(sp.Heal, heal)
		if sp.Ward != nil {
			w := *sp.Ward
			w.Absorb = times(w.Absorb, heal)
			sp.Ward = &w
		}
		c.Spot = &sp
	}
	if c.Shot != nil && c.Shot.Burn != nil {
		sh, b := *c.Shot, *c.Shot.Burn
		b.Harm = more(b.Harm)
		sh.Burn = &b
		c.Shot = &sh
	}
	c.scaled(more, func(h int) int { return times(h, heal) })
	return &c
}
