package combat

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// What the Twists of the Sword & Shield and the Bow need beside the shared
// parts (#481, docs/skills.md, "Twists"): each is data of weapons.json,
// checked here and done by the server (internal/server/steel.go). They are
// fields of a skill as any other, so a weapon to come may use them too.

// Size is a melee blow's own rectangle, in place of its clip's: Length
// blocks from the body, Width across (The Whole Keep).
type Size struct {
	Length float64 `json:"length_blocks"`
	Width  float64 `json:"width_blocks"`
}

// After is a second blow by itself (Aftershock): Delay seconds after the
// first lands, a rectangle that starts where the first ended takes Harm
// from the enemies on it.
type After struct {
	Harm   int     `json:"harm"`
	Length float64 `json:"length_blocks"`
	Width  float64 `json:"width_blocks"`
	Delay  float64 `json:"delay_s"`
}

// Edge is a wall a blow leaves along the far end of its ground (Low Wall),
// Width across and Depth deep, for Seconds. With Sides it has a wall of so
// many blocks down each side too, back from the far end: a little castle,
// open towards its keeper (The Whole Keep). It is a solid thing as Raise's,
// and Shots is as there.
type Edge struct {
	Width   float64 `json:"width_blocks"`
	Depth   float64 `json:"depth_blocks"`
	Height  float64 `json:"height_blocks"`
	Seconds float64 `json:"seconds"`
	Sides   float64 `json:"sides_blocks,omitempty"`
	Shots   string  `json:"shots,omitempty"`
}

// Shelter shares a raised shield with friends (Umbrella): the Most nearest
// within Radius who stand behind its keeper take no more of a hit than the
// keeper would of it.
type Shelter struct {
	Most   int     `json:"most"`
	Radius float64 `json:"radius_blocks"`
}

// Trap is a parcel left where a move began (Parting Gift): the first enemy
// that comes within Radius of it in Seconds is held for Pin seconds.
type Trap struct {
	Pin     float64 `json:"pin_s,omitempty"`
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
	// Harm is what it takes as it goes off (#469), from that enemy, or
	// from every one within Blast of it, pushed Knock away.
	Harm  int     `json:"harm,omitempty"`
	Blast float64 `json:"blast_blocks,omitempty"`
	Knock float64 `json:"knock_blocks,omitempty"`
}

// Trail is the road a shot leaves on the ground under its flight (Light
// Path): Width across, for Seconds. Friends on it run faster.
type Trail struct {
	Width   float64 `json:"width_blocks"`
	Seconds float64 `json:"seconds"`
	Haste   Haste   `json:"haste"`
}

// Turns gives how many times a skill hits all round the body: once,
// or more for one that goes on turning while
// its keeper walks (Spinning Top).
func (s *Skill) Turns() int { return max(1, s.turns) }

// TurnEvery is how long after one turn the next hits, in seconds.
func (s *Skill) TurnEvery() float64 { return s.turnEvery }

// sized gives a blow's own rectangle as a clip's shape, or nil for a skill
// that has its clip's.
func (s *Skill) sized() *pose.Action {
	if s.Size == nil {
		return nil
	}
	return &pose.Action{Name: s.Act.Name, Reach: s.Size.Length, Wide: s.Size.Width}
}

// twistParts checks the fields of this file.
func (sf skillFile) twistParts(at string, act *pose.Action) error {
	// A blow of the shield or the blade where the body stands.
	blow := sf.Shot == nil && sf.Spot == nil && sf.Around == nil && sf.Guard == nil && sf.Move == nil && len(sf.alone()) == 0 && sf.Skips == nil && sf.Harm > 0
	if z := sf.Size; z != nil {
		if !blow {
			return fmt.Errorf("%s.size: it is for a blow where the body stands", at)
		}
		if err := first(within(at+".size", "length_blocks", z.Length, 2, 10), within(at+".size", "width_blocks", z.Width, 1, 8)); err != nil {
			return err
		}
	}
	if a := sf.After; a != nil {
		at := at + ".after"
		switch {
		case !blow:
			return fmt.Errorf("%s: it is for a blow where the body stands", at)
		case a.Harm < 1 || a.Harm > 1000:
			return fmt.Errorf("%s: harm %d is not from 1 to 1000", at, a.Harm)
		}
		if err := first(within(at, "length_blocks", a.Length, 1, 8), within(at, "width_blocks", a.Width, 1, 8), within(at, "delay_s", a.Delay, 0.2, 2)); err != nil {
			return err
		}
	}
	if e := sf.Edge; e != nil {
		at := at + ".edge"
		switch {
		case !blow || !(act.Wide > 0):
			return fmt.Errorf("%s: it is for a blow with a clip that has a width", at)
		case e.Shots != PassAll && e.Shots != StopFoes && e.Shots != StopAll:
			return fmt.Errorf("%s: shots %q is not %q or %q", at, e.Shots, StopFoes, StopAll)
		}
		if e.Sides != 0 {
			if err := within(at, "sides_blocks", e.Sides, 1, 8); err != nil {
				return err
			}
		}
		if err := first(within(at, "width_blocks", e.Width, 1, 10), within(at, "depth_blocks", e.Depth, 0.5, 3), within(at, "height_blocks", e.Height, 0.5, 4), within(at, "seconds", e.Seconds, 0.5, 10)); err != nil {
			return err
		}
	}
	if r := sf.Around; r != nil {
		at := at + ".around"
		switch {
		case r.Turns < 0 || r.Turns == 1 || r.Turns > 5:
			return fmt.Errorf("%s: turns %d is not from 2 to 5", at, r.Turns)
		case r.Turns > 1 && sf.Move != nil:
			return fmt.Errorf("%s: a leap lands once: no turns", at)
		case r.Turns == 0 && r.Every != 0:
			return fmt.Errorf("%s: every_s is for turns", at)
		case r.Turns > 1:
			if err := within(at, "every_s", r.Every, 0.2, 1); err != nil {
				return err
			}
		}
	}
	if g := sf.Guard; g != nil && g.Shelter != nil {
		at := at + ".guard.shelter"
		if g.Shelter.Most < 1 || g.Shelter.Most > 5 {
			return fmt.Errorf("%s: most %d is not from 1 to 5", at, g.Shelter.Most)
		}
		if err := within(at, "radius_blocks", g.Shelter.Radius, 1.5, 6); err != nil {
			return err
		}
	}
	if m := sf.Move; m != nil {
		at := at + ".move"
		if t := m.Trap; t != nil {
			if err := t.check(at + ".trap"); err != nil {
				return err
			}
		}
		if m.Ready != 0 {
			if err := within(at, "ready_s", m.Ready, 1, 15); err != nil {
				return err
			}
		}
	}
	if sh := sf.Shot; sh != nil {
		at := at + ".shot"
		if t := sh.Trap; t != nil {
			if sh.Burst != nil || sh.Returns || sh.Hops != nil || sh.Sticks != nil || sh.Mend > 0 || sh.Bounces > 0 || sh.Trail != nil {
				return fmt.Errorf("%s.trap: the shot stops and waits: no burst, returns, hops, sticks, mend, bounces or trail", at)
			}
			if err := t.check(at + ".trap"); err != nil {
				return err
			}
		}
		switch {
		case sh.Bounces < 0 || sh.Bounces > 3:
			return fmt.Errorf("%s: bounces %d is not from 1 to 3", at, sh.Bounces)
		case (sh.Bounces > 0 || sh.Trail != nil) && (sh.Burst != nil || sh.Returns || sh.Hops != nil || sh.Sticks != nil || sh.Mend > 0):
			return fmt.Errorf("%s: a shot that bounces or leaves a trail does not burst, return, hop, stick or mend", at)
		case sh.Trail != nil && sh.Count > 1:
			return fmt.Errorf("%s.trail: one shot: no count", at)
		}
		if t := sh.Trail; t != nil {
			return first(within(at+".trail", "width_blocks", t.Width, 1, 4), within(at+".trail", "seconds", t.Seconds, 1, 10), t.Haste.check(at+".trail.haste"))
		}
	}
	return nil
}
