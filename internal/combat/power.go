package combat

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/gear"
)

// What a keeper's gear and levels give a blow's skill. Their Twists come
// first, and change what it does (twists.go).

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
