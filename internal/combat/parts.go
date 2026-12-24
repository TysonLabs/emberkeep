package combat

import (
	"fmt"
	"math"
)

// The shared skill parts of #480 (docs/skills.md, "Shared parts"): each
// new kind of skill once, as data in data/weapons, for the Twists and the
// new weapons to use. The reader checks them here, and the server does
// them (internal/server/parts*.go). No skill of the built-in file uses one
// yet.
//
// Rule 9 holds for every one of them: a spot, a spot's end and a shot
// either give health (or a ward) to friends or act on enemies, never
// both. Haste, Hide and Shots neither heal nor harm, so they may go with
// either: Frost Path speeds friends up and trips enemies on the same ice.

// Who a spot follows (Follow.Who).
const (
	FollowUser  = "user"  // it stays round its user: March!, Walking Ring, Hoop
	FollowEnemy = "enemy" // it drifts after the nearest enemy: Following Cloud
	FollowWay   = "way"   // it crawls the way the blow faced: Creeping Fire
)

// Follow makes a spot move. Speed is in blocks a second, and is 0 for one
// that stays round its user.
type Follow struct {
	Who   string  `json:"who"`
	Speed float64 `json:"blocks_s,omitempty"`
}

// End is something at a spot's end: harm to the enemies (Popcorn,
// Downpour), or a heal to the friends (Late Bloom), within Radius of its
// middle (0: the spot's own ground). Knock pushes the enemies it does not
// beat away from the middle. With a Wave the harm travels out from the
// middle in place of the circle (Kitchen Storm).
type End struct {
	Harm   int     `json:"harm,omitempty"`
	Heal   int     `json:"heal,omitempty"`
	Radius float64 `json:"radius_blocks,omitempty"`
	Knock  float64 `json:"knock_blocks,omitempty"`
	Wave   *Wave   `json:"wave,omitempty"`
	// Far puts it at a strip's far end, or at the first solid block on the
	// strip's middle line (Fuse, #482).
	Far bool `json:"at_far_end,omitempty"`
}

// Wave is a shape that travels and hits each enemy once as it passes: a
// strip Length long and Width across, from the body the way the blow
// faces (Giant Marble, Grand Parade), or a ring round the body from
// blocks From out to To. Its front goes Speed blocks a second, and it is
// Thick deep behind the front. A strip stops at the first solid block.
// Aside says it pushes (the skill's knock_blocks) to the sides of its way
// and not along it.
type Wave struct {
	Length float64 `json:"length_blocks,omitempty"`
	Width  float64 `json:"width_blocks,omitempty"`
	From   float64 `json:"from_blocks,omitempty"`
	To     float64 `json:"to_blocks,omitempty"`
	Speed  float64 `json:"blocks_s"`
	Thick  float64 `json:"thick_blocks"`
	Aside  bool    `json:"aside,omitempty"`
}

// Ring says whether a wave is a ring, not a strip.
func (w *Wave) Ring() bool { return w.To > 0 }

// Far gives how far a wave's front goes: a strip's length, a ring's outer
// radius.
func (w *Wave) Far() float64 {
	if w.Ring() {
		return w.To
	}
	return w.Length
}

// Swept gives the ground a wave covers as its front goes from one
// distance to another: at is where it started and yaw the way a strip
// runs.
func (w *Wave) Swept(at [3]float64, yaw, was, front float64) Area {
	back := math.Max(w.From, was-w.Thick)
	if w.Ring() {
		return Area{Form: Ring, At: at, Inner: back, Radius: front}
	}
	sin, cos := math.Sincos(yaw)
	return Area{Form: Strip, At: [3]float64{at[0] + cos*back, at[1], at[2] + sin*back}, Length: front - back, Width: w.Width, Facing: yaw}
}

// Hops makes a shot go on to the next enemy after a hit (Leapfrog,
// Bouncer): the nearest it has not hit within Reach with no solid block
// between, Count times at most.
type Hops struct {
	Count int     `json:"count"`
	Reach float64 `json:"reach_blocks"`
}

// Stick leaves a mark where a shot stops, in the enemy it hit or in the
// ground, for Seconds, for the user's Recall to call home. A user has at
// most Most; the oldest goes first.
type Stick struct {
	Seconds float64 `json:"seconds"`
	Most    int     `json:"most"`
}

// Recall calls every mark of the user home (Come Back!): each flies to
// the user through everything on its way, Width wide at Speed blocks a
// second, and one enemy takes the skill's harm from at most MostHits.
type Recall struct {
	Speed    float64 `json:"speed_blocks_s"`
	Width    float64 `json:"width_blocks"`
	MostHits int     `json:"most_hits"`
}

// Haste makes friends run faster: Share times their speed, for Seconds
// after it was last given (March!, Hurrah, Light Path).
type Haste struct {
	Share   float64 `json:"share"`
	Seconds float64 `json:"seconds"`
}

// Sleep sends the enemies in a spot to sleep (Lullaby): each once walks at
// Slow of its speed for Drowsy seconds, then sleeps for Seconds. A hit or
// a keeper's touch wakes it. A boss and a rooted creature are only slowed.
type Sleep struct {
	Drowsy  float64 `json:"drowsy_s"`
	Slow    float64 `json:"slow"`
	Seconds float64 `json:"seconds"`
}

// What Shots does to a thrown shot (Shots.Does).
const (
	ShotStop  = "stop"  // it drops: Shush!, Fire Curtain, Little Wall
	ShotTurn  = "turn"  // it flies back to whoever threw it: Boing, Ring Back
	ShotCatch = "catch" // it is kept: Finders Keepers, or made a ward: Gift Wrap
)

// Shots is ground that no enemy's thrown shot passes, on a guard, a spot
// or by itself (Parry). A shot turned back does Harm to whom it meets. A
// caught one becomes Ward for the nearest friend; with no Ward it is kept,
// at most Most of them, and the user's next basic attack throws them all,
// each for Harm.
type Shots struct {
	Does string `json:"does"`
	Harm int    `json:"harm,omitempty"`
	Most int    `json:"most,omitempty"`
	Ward *Ward  `json:"ward,omitempty"`
}

// Parry is Shots on a fan before the user, Radius long and Arc wide
// (radians once read; 360 is all round), that turns with them for Seconds
// (Ring Back, Shush!, Pinwheel).
type Parry struct {
	Shots
	Arc     float64 `json:"arc_deg"` // degrees in the file; radians once read
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
}

// GuardShots is how far before a raised shield it meets a thrown shot
// (Boing), in blocks.
const GuardShots = 3.0

// What a raised thing's Shots lets through (Raise.Shots).
const (
	PassAll  = ""      // every shot flies over it: Low Wall
	StopFoes = "enemy" // it stops the enemies' shots: Little Wall with a Window
	StopAll  = "all"   // and the keepers' too: Little Wall
)

// Raise is a short-lived solid thing (Little Wall, Up You Go, Low Wall),
// known to the server's fight only: it is never a block, never saved, and
// goes after Seconds. A wall is Width across the way the blow faces and
// Depth deep; a pillar is a circle of Radius. It is put at the reticule
// within Range, or Ahead blocks before the body. No creature walks through
// it, and one that does not lob cannot hit past it.
//
// With harm, or toss_blocks, the skill does that to the enemies on its
// ground as it comes up.
type Raise struct {
	Range   float64 `json:"range_blocks,omitempty"`
	Ahead   float64 `json:"ahead_blocks,omitempty"`
	Width   float64 `json:"width_blocks,omitempty"`
	Depth   float64 `json:"depth_blocks,omitempty"`
	Radius  float64 `json:"radius_blocks,omitempty"`
	Height  float64 `json:"height_blocks"`
	Seconds float64 `json:"seconds"`
	Shots   string  `json:"shots,omitempty"`
	// Friends says keepers walk through it, and creatures do not (#468:
	// After You).
	Friends bool `json:"friends_pass,omitempty"`
	// Ring makes it a fence all round the body (#469): Radius to its
	// middle, Depth deep, with no Range and no Ahead. Walks makes a wall
	// go forward.
	Ring  bool   `json:"ring,omitempty"`
	Walks *Walks `json:"walks,omitempty"`
}

// Ground gives the ground a raised thing stands on, its middle at at, for
// a blow that faces yaw.
func (r *Raise) Ground(at [3]float64, yaw float64) Area {
	if r.Ring {
		return Area{Form: Ring, At: at, Inner: r.Radius - r.Depth/2, Radius: r.Radius + r.Depth/2}
	}
	if r.Radius > 0 {
		return Area{Form: Circle, At: at, Radius: r.Radius}
	}
	sin, cos := math.Sincos(yaw)
	near := [3]float64{at[0] - cos*r.Depth/2, at[1], at[2] - sin*r.Depth/2}
	return Area{Form: Strip, At: near, Length: r.Depth, Width: r.Width, Facing: yaw}
}

// Stars is a triangle on the ground from three presses (Join the Stars):
// each puts a star at the reticule within Range, at most Apart from the
// others, and Delay after the third everyone inside takes the skill's
// harm. The three must come within Seconds of the first. The wait starts
// at the third (Fighter.UseSkill).
type Stars struct {
	Range   float64 `json:"range_blocks"`
	Apart   float64 `json:"apart_blocks"`
	Seconds float64 `json:"seconds"`
	Delay   float64 `json:"delay_s"`
}

// StarCount is how many stars make a shape: three, a triangle.
const StarCount = 3

// Place holds a new star to at most Apart from each of those already
// down, along the ground.
func (st *Stars) Place(down [][3]float64, at [3]float64) [3]float64 {
	for range 32 {
		moved := false
		for _, o := range down {
			dx, dz := at[0]-o[0], at[2]-o[2]
			if d := math.Hypot(dx, dz); d > st.Apart+1e-9 {
				at[0], at[2] = o[0]+dx/d*st.Apart, o[2]+dz/d*st.Apart
				moved = true
			}
		}
		if !moved {
			break
		}
	}
	return at
}

// Placed gives how far from the body a skill is put at the reticule, or 0
// for one that is not: a spot, a raised thing or a star.
func (s *Skill) Placed() float64 {
	switch {
	case s.Spot != nil:
		return s.Spot.Range
	case s.Raise != nil:
		return s.Raise.Range
	case s.Stars != nil:
		return s.Stars.Range
	case s.Move != nil && s.Move.To == ToAim:
		return s.Move.Blocks
	}
	return 0
}

// Harms says whether a spot acts on enemies, for a skill of so much harm.
// With Friendly it is rule 9: a spot is never both.
func (s *Spot) Harms(harm int) bool {
	e := s.End
	return harm > 0 || s.FirstHarm > 0 || s.Slow > 0 || s.Push > 0 || s.Wander > 0 || s.Sleep != nil || s.NoThrow || s.After != nil || s.Pin > 0 || s.Clings != nil || e != nil && (e.Harm > 0 || e.Knock > 0)
}

// neutral says whether a spot does something that neither heals nor harms.
func (s *Spot) neutral() bool { return s.Haste != nil || s.Hide > 0 || s.Shots != nil }

// scaled gives a skill's copy c its own parts with their harm and their
// heals changed (Stronger, Levelled): c shares what it does not change
// with the weapon's skill.
func (c *Skill) scaled(harm, heal func(int) int) {
	c.scaledSatchel(heal)
	shots := func(s *Shots) *Shots {
		if s == nil {
			return nil
		}
		o := *s
		o.Harm = harm(o.Harm)
		if o.Ward != nil {
			w := *o.Ward
			w.Absorb = heal(w.Absorb)
			o.Ward = &w
		}
		return &o
	}
	if c.After != nil {
		a := *c.After
		a.Harm = harm(a.Harm)
		c.After = &a
	}
	if c.Shot != nil && c.Shot.Mend > 0 {
		sh := *c.Shot
		sh.Mend = heal(sh.Mend)
		c.Shot = &sh
	}
	if c.Spot != nil && (c.Spot.End != nil || c.Spot.Shots != nil) {
		sp := *c.Spot
		if sp.End != nil {
			e := *sp.End
			e.Harm, e.Heal = harm(e.Harm), heal(e.Heal)
			sp.End = &e
		}
		sp.Shots = shots(sp.Shots)
		c.Spot = &sp
	}
	if c.Guard != nil && c.Guard.Shots != nil {
		g := *c.Guard
		g.Shots = shots(g.Shots)
		c.Guard = &g
	}
	if c.Parry != nil {
		p := *c.Parry
		p.Shots = *shots(&p.Shots)
		c.Parry = &p
	}
	c.emberScaled(harm, heal) // #482
	c.laterScaled(harm, heal) // #469
}

// within gives an error for a number outside lo to hi (NaN too).
func within(at, name string, v, lo, hi float64) error {
	if v >= lo && v <= hi {
		return nil
	}
	return fmt.Errorf("%s: %s %v is not from %v to %v", at, name, v, lo, hi)
}

// first gives the first error of several, or nil.
func first(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// alone gives the names of the parts of a skill that are a whole skill by
// themselves.
func (sf skillFile) alone() (names []string) {
	for name, has := range map[string]bool{"wave": sf.Wave != nil, "parry": sf.Parry != nil, "raise": sf.Raise != nil, "stars": sf.Stars != nil, "recall": sf.Recall != nil, "sip": sf.Sip != nil} {
		if has {
			names = append(names, name)
		}
	}
	return names
}

// parts checks #480's shared parts.
func (sf skillFile) parts(at string) error {
	if own := sf.alone(); len(own) > 0 {
		name := own[0]
		switch {
		case len(own) > 1 || sf.Shot != nil || sf.Spot != nil || sf.Around != nil || sf.Guard != nil || sf.Move != nil || sf.Cast || sf.Draw != nil:
			return fmt.Errorf("%s.%s: a skill is one of a shot, a spot, around, a guard, a move, a wave, a parry, a raise, stars or a recall, and only a shot or a spot is cast", at, name)
		case (sf.Raise != nil && !sf.Raise.Ring || sf.Stars != nil) && sf.Self:
			return fmt.Errorf("%s.%s: it is aimed: not self", at, name)
		case sf.Recall != nil && !sf.Self:
			return fmt.Errorf("%s.recall: it is used at once: give it \"self\": true", at)
		case (sf.Wave != nil || sf.Stars != nil || sf.Recall != nil) && sf.Harm < 1:
			return fmt.Errorf("%s.%s: it needs harm", at, name)
		case sf.Parry != nil && sf.Harm != 0:
			return fmt.Errorf("%s.parry: the harm of a shot it turns or keeps is in the parry: harm 0", at)
		}
	}
	return first(sf.bodies(at), sf.shotParts(at), sf.spotParts(at), sf.lone(at), sf.emberParts(at), sf.satchel(at))
}

// bodies checks what a blow does to the bodies it reaches: a pull, a toss
// and a haste, and a move's height.
func (sf skillFile) bodies(at string) error {
	blow := sf.Shot == nil && (sf.Spot == nil || sf.Spot.FirstHarm > 0) && sf.Guard == nil && sf.Parry == nil && sf.Stars == nil && sf.Recall == nil && (sf.Harm > 0 || sf.Spot != nil)
	if sf.set["pull_to_blocks"] {
		switch {
		case !blow || sf.Wave != nil || sf.Raise != nil || sf.Spot != nil:
			return fmt.Errorf("%s: pull_to_blocks is for a blow or an around hit with harm", at)
		case sf.Knock > 0:
			return fmt.Errorf("%s: a skill pulls or pushes, not both", at)
		}
		if err := within(at, "pull_to_blocks", sf.Pull, 1, 4); err != nil {
			return err
		}
	}
	if sf.set["toss_blocks"] {
		if !blow && sf.Raise == nil {
			return fmt.Errorf("%s: toss_blocks is for a blow, an around hit, a wave, a raise, or a spot with a first_harm", at)
		}
		if err := within(at, "toss_blocks", sf.Toss, 0.5, 5); err != nil {
			return err
		}
	}
	if sf.Knock > 0 && sf.Raise != nil {
		return fmt.Errorf("%s: knock_blocks is not for a raise: it moves out what stands on its ground", at)
	}
	if h := sf.Haste; h != nil {
		if sf.Around == nil {
			return fmt.Errorf("%s.haste: a skill's own haste is for an around skill; a spot's is in the spot", at)
		}
		return h.check(at + ".haste")
	}
	return nil
}

func (h *Haste) check(at string) error {
	return first(within(at, "share", h.Share, 1.05, 2), within(at, "seconds", h.Seconds, 0.5, 15))
}

// shotParts checks a shot that returns, sticks, hops or mends.
func (sf skillFile) shotParts(at string) error {
	sh := sf.Shot
	if sh == nil {
		return nil
	}
	at += ".shot"
	if sf.set["shot.mend"] {
		if sh.Mend < 1 || sh.Mend > 100 {
			return fmt.Errorf("%s: mend %d is not from 1 to 100", at, sh.Mend)
		}
		if sf.Harm != 0 || sh.Burn != nil || sh.Burst != nil || sh.Pin > 0 || sh.Pierce || sh.Returns || sh.Hops != nil || sh.Sticks != nil || sf.Draw != nil {
			return fmt.Errorf("%s: a shot that mends touches friends only: harm 0, and no burn, burst, pin_s, pierce, returns, hops, sticks or draw (rule 9)", at)
		}
	}
	if sh.Returns && (sh.Burst != nil || sh.Hops != nil || sh.Sticks != nil) {
		return fmt.Errorf("%s: a shot that returns does not burst, hop or stick", at)
	}
	if h := sh.Hops; h != nil {
		switch {
		case sh.Pierce || sh.Burst != nil || sh.Count > 1:
			return fmt.Errorf("%s.hops: one shot that stops on what it hits: no pierce, burst or count", at)
		case h.Count < 1 || h.Count > 6:
			return fmt.Errorf("%s.hops: count %d is not from 1 to 6", at, h.Count)
		}
		if err := within(at+".hops", "reach_blocks", h.Reach, 2, 10); err != nil {
			return err
		}
	}
	if st := sh.Sticks; st != nil {
		switch {
		case sh.Burst != nil:
			return fmt.Errorf("%s.sticks: a ball that bursts leaves nothing to stick", at)
		case st.Most < 1 || st.Most > 8:
			return fmt.Errorf("%s.sticks: most %d is not from 1 to 8", at, st.Most)
		}
		return within(at+".sticks", "seconds", st.Seconds, 1, 30)
	}
	return nil
}

// spotParts checks a spot that moves, does something at its end or leaves
// a state.
func (sf skillFile) spotParts(at string) error {
	if g := sf.Guard; g != nil && g.Shots != nil {
		if err := g.Shots.check(at + ".guard.shots"); err != nil {
			return err
		}
	}
	sp := sf.Spot
	if sp == nil {
		return nil
	}
	at += ".spot"
	if f := sp.Follow; f != nil {
		at := at + ".follow"
		switch f.Who {
		case FollowUser:
			if !sp.AtSelf || f.Speed != 0 {
				return fmt.Errorf("%s: a spot that follows its user is at_self, and has no blocks_s", at)
			}
		case FollowEnemy, FollowWay:
			if f.Who == FollowEnemy && sp.Strip != nil {
				return fmt.Errorf("%s: a strip does not follow an enemy", at)
			}
			if err := within(at, "blocks_s", f.Speed, 0.5, 6); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: who %q is not %s, %s or %s", at, f.Who, FollowUser, FollowEnemy, FollowWay)
		}
	}
	if e := sp.End; e != nil {
		at := at + ".end"
		switch {
		case e.Harm < 0 || e.Harm > 1000 || e.Heal < 0 || e.Heal > 200:
			return fmt.Errorf("%s: harm is from 1 to 1000, or heal from 1 to 200", at)
		case (e.Harm > 0) == (e.Heal > 0):
			return fmt.Errorf("%s: it harms enemies or heals friends, one of them (rule 9)", at)
		case e.Knock != 0 && e.Heal > 0:
			return fmt.Errorf("%s: a heal does not push: no knock_blocks", at)
		case e.Wave != nil && (e.Heal > 0 || e.Radius != 0 || !e.Wave.Ring()):
			return fmt.Errorf("%s.wave: it is a ring that harms, in place of radius_blocks", at)
		}
		if e.Radius != 0 {
			if err := within(at, "radius_blocks", e.Radius, 1.5, 8); err != nil {
				return err
			}
		}
		if e.Knock != 0 {
			if err := within(at, "knock_blocks", e.Knock, 0.5, 4); err != nil {
				return err
			}
		}
		if e.Wave != nil {
			if err := e.Wave.check(at + ".wave"); err != nil {
				return err
			}
		}
	}
	for _, v := range []struct {
		name   string
		v      float64
		lo, hi float64
	}{{"push_blocks", sp.Push, 0.5, 4}, {"wander_s", sp.Wander, 0.5, 5}, {"hide_s", sp.Hide, 0.1, 5}} {
		if sf.set["spot."+v.name] {
			if err := within(at, v.name, v.v, v.lo, v.hi); err != nil {
				return err
			}
		}
	}
	if h := sp.Haste; h != nil {
		if err := h.check(at + ".haste"); err != nil {
			return err
		}
	}
	if sl := sp.Sleep; sl != nil {
		at := at + ".sleep"
		if err := first(within(at, "drowsy_s", sl.Drowsy, 0.5, 5), within(at, "slow", sl.Slow, 0.2, 0.9), within(at, "seconds", sl.Seconds, 0.5, 8)); err != nil {
			return err
		}
	}
	if sp.Shots != nil {
		return sp.Shots.check(at + ".shots")
	}
	return nil
}

func (s *Shots) check(at string) error {
	switch s.Does {
	case ShotStop:
		if s.Harm != 0 || s.Most != 0 || s.Ward != nil {
			return fmt.Errorf("%s: a stopped shot just drops: no harm, most or ward", at)
		}
	case ShotTurn:
		if s.Harm < 1 || s.Harm > 1000 || s.Most != 0 || s.Ward != nil {
			return fmt.Errorf("%s: a turned shot has harm from 1 to 1000, and no most or ward", at)
		}
	case ShotCatch:
		if w := s.Ward; w != nil {
			if s.Harm != 0 || s.Most != 0 || w.Absorb < 1 || w.Absorb > 200 || !(w.Seconds >= 1 && w.Seconds <= 15) {
				return fmt.Errorf("%s: a caught shot that becomes a ward has absorb from 1 to 200, seconds from 1 to 15, and no harm or most", at)
			}
		} else if s.Harm < 1 || s.Harm > 1000 || s.Most < 1 || s.Most > 5 {
			return fmt.Errorf("%s: a caught shot has a ward, or harm from 1 to 1000 and most from 1 to 5", at)
		}
	default:
		return fmt.Errorf("%s: does %q is not %s, %s or %s", at, s.Does, ShotStop, ShotTurn, ShotCatch)
	}
	return nil
}

func (w *Wave) check(at string) error {
	if err := first(within(at, "blocks_s", w.Speed, 2, 20), within(at, "thick_blocks", w.Thick, 0.5, 8)); err != nil {
		return err
	}
	if w.Ring() {
		if w.Length != 0 || w.Width != 0 || w.Aside {
			return fmt.Errorf("%s: a ring has from_blocks and to_blocks, not length_blocks, width_blocks or aside", at)
		}
		if !(w.From >= 0 && w.From <= w.To-1) {
			return fmt.Errorf("%s: from_blocks %v is not from 0 to a block less than to_blocks", at, w.From)
		}
		return within(at, "to_blocks", w.To, 1.5, 12)
	}
	if w.From != 0 {
		return fmt.Errorf("%s: from_blocks is a ring's, with to_blocks", at)
	}
	return first(within(at, "length_blocks", w.Length, 2, 20), within(at, "width_blocks", w.Width, 1, 8))
}

// lone checks the parts that are a whole skill by themselves.
func (sf skillFile) lone(at string) error {
	if w := sf.Wave; w != nil {
		if w.Ring() != sf.Self {
			return fmt.Errorf("%s.wave: a ring is a self skill, and a strip is aimed", at)
		}
		return w.check(at + ".wave")
	}
	if p := sf.Parry; p != nil {
		at := at + ".parry"
		return first(p.Shots.check(at), within(at, "arc_deg", p.Arc, 60, 360), within(at, "radius_blocks", p.Radius, 1.5, 8), within(at, "seconds", p.Seconds, 0.1, 5))
	}
	if r := sf.Raise; r != nil {
		at := at + ".raise"
		if r.Ring {
			if r.Range != 0 || r.Ahead != 0 || r.Width != 0 || r.Walks != nil || !sf.Self {
				return fmt.Errorf("%s: a ring stands round the body: a self skill with radius_blocks and depth_blocks, and no range_blocks, ahead_blocks, width_blocks or walks", at)
			}
			if r.Shots != PassAll && r.Shots != StopFoes && r.Shots != StopAll {
				return fmt.Errorf("%s: shots %q is not %q or %q", at, r.Shots, StopFoes, StopAll)
			}
			return first(within(at, "radius_blocks", r.Radius, 1.5, 6), within(at, "depth_blocks", r.Depth, 0.5, 2), within(at, "height_blocks", r.Height, 0.5, 8), within(at, "seconds", r.Seconds, 0.5, 10))
		}
		if w := r.Walks; w != nil {
			if !(r.Width > 0) {
				return fmt.Errorf("%s.walks: it is for a wall, with width_blocks and depth_blocks", at)
			}
			if err := first(within(at+".walks", "blocks_s", w.Speed, 0.5, 12), within(at+".walks", "blocks", w.Blocks, 1, 16)); err != nil {
				return err
			}
		}
		if (r.Range > 0) == (r.Ahead > 0) {
			return fmt.Errorf("%s: it has range_blocks (at the reticule) or ahead_blocks (before the body), one of them", at)
		}
		if r.Shots != PassAll && r.Shots != StopFoes && r.Shots != StopAll {
			return fmt.Errorf("%s: shots %q is not %q or %q", at, r.Shots, StopFoes, StopAll)
		}
		where := within(at, "range_blocks", r.Range, 1, 32)
		if r.Ahead != 0 {
			where = within(at, "ahead_blocks", r.Ahead, 1, 8)
		}
		size := within(at, "radius_blocks", r.Radius, 1, 4)
		if r.Width != 0 || r.Depth != 0 {
			if r.Radius != 0 {
				return fmt.Errorf("%s: a wall has width_blocks and depth_blocks, a pillar radius_blocks", at)
			}
			size = first(within(at, "width_blocks", r.Width, 1, 10), within(at, "depth_blocks", r.Depth, 0.5, 3))
		}
		return first(where, size, within(at, "height_blocks", r.Height, 0.5, 8), within(at, "seconds", r.Seconds, 0.5, 10))
	}
	if st := sf.Stars; st != nil {
		at := at + ".stars"
		return first(within(at, "range_blocks", st.Range, 1, 32), within(at, "apart_blocks", st.Apart, 2, 12), within(at, "seconds", st.Seconds, 1, 15), within(at, "delay_s", st.Delay, 0.1, 2))
	}
	if rc := sf.Recall; rc != nil {
		at := at + ".recall"
		if rc.MostHits < 1 || rc.MostHits > 8 {
			return fmt.Errorf("%s: most_hits %d is not from 1 to 8", at, rc.MostHits)
		}
		return first(within(at, "speed_blocks_s", rc.Speed, 1, 60), within(at, "width_blocks", rc.Width, 1, 4))
	}
	return nil
}
