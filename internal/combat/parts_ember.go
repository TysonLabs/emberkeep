package combat

import (
	"fmt"
	"math"
)

// The skill parts of the Twists and masteries of the Fire Staff and the
// Ember Censer (#482, docs/skills.md, "Shared parts"), as data in
// weapons.json for any skill to use. They are checked on load here, and
// internal/server/parts_ember.go does them. Rule 9 holds for each: a spot
// gives health or acts on enemies, never both. (A ward that pops pushes
// enemies and harms nobody.)

// Split makes a ball that bursts send out Count little shots, each to the
// nearest enemy within Reach that no other little one goes to, and none
// through a wall (Three Little Fires). Each does Harm and has no burn. The
// one the ball itself hit comes last. Those with no enemy fly out a short
// way and harm nothing.
type Split struct {
	Count int     `json:"count"`
	Harm  int     `json:"harm"`
	Reach float64 `json:"reach_blocks"`
}

// Rolls makes a ball that bursts land and roll on first (Snowball Effect):
// Blocks far at Speed, growing from From blocks across to To. Each enemy it
// meets takes the skill's harm and the shot's burn once and rides along to
// the end. There it bursts, for those it has not hit yet. With a wall right
// before it, it just bursts.
type Rolls struct {
	Blocks float64 `json:"blocks"`
	Speed  float64 `json:"blocks_s"`
	From   float64 `json:"from_blocks"`
	To     float64 `json:"to_blocks"`
}

// Wide gives how wide the ball is, in blocks, when it has rolled a share u
// (0 to 1) of its way.
func (r *Rolls) Wide(u float64) float64 { return r.From + (r.To-r.From)*max(0, min(1, u)) }

// SmallSpots is small spots that land one after the other round a spot (Star
// Family): Count of them Out blocks from its middle, the first Delay after
// it landed and then one each Every. Each takes Harm once from the enemies
// within Radius.
type SmallSpots struct {
	Count  int     `json:"count"`
	Harm   int     `json:"harm"`
	Out    float64 `json:"out_blocks"`
	Radius float64 `json:"radius_blocks"`
	Delay  float64 `json:"delay_s"`
	Every  float64 `json:"every_seconds"`
}

// Place gives where the i-th small spot of one at at lands, and how long
// after it: the first the way the blow faced, and on round.
func (a *SmallSpots) Place(i int, at [3]float64, yaw float64) ([3]float64, float64) {
	sin, cos := math.Sincos(yaw + 2*math.Pi*float64(i)/float64(a.Count))
	return [3]float64{at[0] + cos*a.Out, at[1], at[2] + sin*a.Out}, a.Delay + a.Every*float64(i)
}

// Glow is a little light that goes with a keeper and heals them alone:
// Heal every Every seconds for Seconds. With Reach, one goes out as the
// spot ends, to the most hurt friend within so many blocks, or to its own
// user when no friend is hurt (Pass It On). With none, everyone the spot
// reaches gets one at each of its ticks (Good Morning).
type Glow struct {
	Heal    int     `json:"heal"`
	Seconds float64 `json:"seconds"`
	Every   float64 `json:"every_seconds"`
	Reach   float64 `json:"reach_blocks,omitempty"`
}

// Leaves is an ember a spot leaves in its middle as it ends, for Seconds
// (Pocket Ember). The first hurt keeper to come within Reach takes it and is
// healed by Heal; its own user only after they stepped away from it. A
// user has one at a time.
type Leaves struct {
	Heal    int     `json:"heal"`
	Seconds float64 `json:"seconds"`
	Reach   float64 `json:"reach_blocks"`
}

// Pop is what a ward does as the last of it is used up (Pop): the enemies
// within Radius of its wearer are pushed Knock blocks away.
type Pop struct {
	Knock  float64 `json:"knock_blocks"`
	Radius float64 `json:"radius_blocks"`
}

// emberScaled gives the parts above of a skill's copy their harm and heals
// changed (scaled).
func (c *Skill) emberScaled(harm, heal func(int) int) {
	if c.Shot != nil && c.Shot.Split != nil {
		sh, sp := *c.Shot, *c.Shot.Split
		sp.Harm = harm(sp.Harm)
		sh.Split = &sp
		c.Shot = &sh
	}
	if c.Spot == nil || c.Spot.After == nil && c.Spot.Glow == nil && c.Spot.Leaves == nil {
		return
	}
	sp := *c.Spot
	if sp.After != nil {
		a := *sp.After
		a.Harm = harm(a.Harm)
		sp.After = &a
	}
	if sp.Glow != nil {
		g := *sp.Glow
		g.Heal = heal(g.Heal)
		sp.Glow = &g
	}
	if sp.Leaves != nil {
		l := *sp.Leaves
		l.Heal = heal(l.Heal)
		sp.Leaves = &l
	}
	c.Spot = &sp
}

// whole gives an error for a whole number outside lo to hi.
func whole(at, name string, v, lo, hi int) error {
	if v >= lo && v <= hi {
		return nil
	}
	return fmt.Errorf("%s: %s %d is not from %d to %d", at, name, v, lo, hi)
}

// emberParts checks the parts above.
func (sf skillFile) emberParts(at string) error {
	if sh := sf.Shot; sh != nil {
		at := at + ".shot"
		if (sh.Split != nil || sh.Rolls != nil) && (sh.Burst == nil || sh.Split != nil && sh.Rolls != nil) {
			return fmt.Errorf("%s: a ball that bursts splits or rolls, one of them", at)
		}
		if p := sh.Split; p != nil {
			at := at + ".split"
			if err := first(whole(at, "count", p.Count, 1, 5), whole(at, "harm", p.Harm, 1, 1000), within(at, "reach_blocks", p.Reach, 2, 10)); err != nil {
				return err
			}
		}
		if r := sh.Rolls; r != nil {
			at := at + ".rolls"
			if err := first(within(at, "blocks", r.Blocks, 2, 16), within(at, "blocks_s", r.Speed, 2, 20),
				within(at, "from_blocks", r.From, 1, 4), within(at, "to_blocks", r.To, r.From, 4)); err != nil {
				return err
			}
		}
	}
	sp := sf.Spot
	if sp == nil {
		return nil
	}
	at += ".spot"
	if sp.End != nil && sp.End.Far && (sp.Strip == nil || sp.End.Radius == 0 || sp.Follow != nil) {
		return fmt.Errorf("%s.end: at_far_end is for a strip that lies still, with radius_blocks", at)
	}
	if a := sp.After; a != nil {
		at := at + ".after"
		if sp.Follow != nil || sp.Strip != nil {
			return fmt.Errorf("%s: it is for a circle that lies still", at)
		}
		if err := first(whole(at, "count", a.Count, 1, 8), whole(at, "harm", a.Harm, 1, 1000), within(at, "out_blocks", a.Out, 1, 10),
			within(at, "radius_blocks", a.Radius, 1.5, 4), within(at, "delay_s", a.Delay, 0.4, 3), within(at, "every_seconds", a.Every, 0.1, 2)); err != nil {
			return err
		}
	}
	if g := sp.Glow; g != nil {
		at := at + ".glow"
		if err := first(whole(at, "heal", g.Heal, 1, 100), within(at, "every_seconds", g.Every, 0.1, 5), within(at, "seconds", g.Seconds, g.Every, 15)); err != nil {
			return err
		}
		if g.Reach != 0 {
			if err := within(at, "reach_blocks", g.Reach, 2, 16); err != nil {
				return err
			}
		}
	}
	if l := sp.Leaves; l != nil {
		at := at + ".leaves"
		if err := first(whole(at, "heal", l.Heal, 1, 100), within(at, "seconds", l.Seconds, 1, 30), within(at, "reach_blocks", l.Reach, 0.5, 3)); err != nil {
			return err
		}
	}
	if w := sp.Ward; w != nil {
		at := at + ".ward"
		if w.Mends != 0 {
			if err := within(at, "mends_share", w.Mends, 0.1, 1); err != nil {
				return err
			}
		}
		if p := w.Pop; p != nil {
			return first(within(at+".pop", "knock_blocks", p.Knock, 0.5, 4), within(at+".pop", "radius_blocks", p.Radius, 1.5, 6))
		}
	}
	return nil
}
