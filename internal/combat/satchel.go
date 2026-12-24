package combat

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The skill parts the Herb Satchel brought (#468, docs/skills.md). They
// are read and checked as #480's are (parts.go), and any weapon may use
// them. The server does them in internal/server/parts_satchel.go.

// Sip mends the user bit by bit as they walk about (Quick Sip): Heal every
// Every seconds for Seconds. A spot at_self would stay behind.
type Sip struct {
	Heal    int     `json:"heal"`
	Every   float64 `json:"every_seconds"`
	Seconds float64 `json:"seconds"`
	// Share gives the same to the most hurt friend within so many blocks,
	// each time it mends (Two Straws).
	Share float64 `json:"share_blocks,omitempty"`
	// Hiccups push the enemies near the user back (Hiccups).
	Hiccups *Hiccups `json:"hiccups,omitempty"`
}

// Hiccups are Count pushes, one each Every seconds: enemies within Radius
// go Knock blocks back. They harm nothing.
type Hiccups struct {
	Count  int     `json:"count"`
	Every  float64 `json:"every_seconds"`
	Radius float64 `json:"radius_blocks"`
	Knock  float64 `json:"knock_blocks"`
}

// Ticks gives how many times a sip mends.
func (s *Sip) Ticks() int { return (&Spot{Every: s.Every, Seconds: s.Seconds}).Ticks() }

// SpotVines is what a spot does once, as it lands, to the enemies there:
// Gather drags those within so many blocks to its middle (Group Hug), then
// Pin holds those inside for so many seconds (Vine Hug). A boss and a
// rooted creature are not moved, and walk at PinBoss in place of being held.
type SpotVines struct {
	Pin    float64 `json:"pin_s,omitempty"`
	Gather float64 `json:"gather_blocks,omitempty"`
}

// Clings makes a harming spot stick to the enemies that leave it (It
// Clings): each takes the spot's harm on for Seconds more, and gives the
// same to one other enemy it comes within Reach of, once.
type Clings struct {
	Seconds float64 `json:"seconds"`
	Reach   float64 `json:"reach_blocks"`
}

// Cups are what a teapot fills as it is put down (One for the Road): Count
// cups round it that stand for Seconds. A keeper who walks to one takes it,
// one each, and drinks it the first time they are hurt to half their
// health or less: Heal at once.
type Cups struct {
	Count   int     `json:"count"`
	Heal    int     `json:"heal"`
	Seconds float64 `json:"seconds"`
}

// satchel checks these parts.
func (sf skillFile) satchel(at string) error {
	if s := sf.Sip; s != nil {
		at := at + ".sip"
		switch {
		case !sf.Self || sf.Harm != 0:
			return fmt.Errorf("%s: it mends the user: give it \"self\": true, and harm 0", at)
		case s.Heal < 1 || s.Heal > 100:
			return fmt.Errorf("%s: heal %d is not from 1 to 100", at, s.Heal)
		case s.Ticks() < 1:
			return fmt.Errorf("%s: seconds %v is less than every_seconds %v", at, s.Seconds, s.Every)
		}
		if err := first(within(at, "every_seconds", s.Every, 0.1, 5), within(at, "seconds", s.Seconds, 0.1, 30)); err != nil {
			return err
		}
		if s.Share != 0 {
			if err := within(at, "share_blocks", s.Share, 1.5, 16); err != nil {
				return err
			}
		}
		if h := s.Hiccups; h != nil {
			at := at + ".hiccups"
			if h.Count < 1 || h.Count > 5 {
				return fmt.Errorf("%s: count %d is not from 1 to 5", at, h.Count)
			}
			return first(within(at, "every_seconds", h.Every, 0.5, 5), within(at, "radius_blocks", h.Radius, 1.5, 8), within(at, "knock_blocks", h.Knock, 0.5, 4))
		}
	}
	if r := sf.Raise; r != nil && r.Friends && r.Radius > 0 {
		return fmt.Errorf("%s.raise: friends_pass is for a wall: a pillar comes up under them", at)
	}
	sp := sf.Spot
	if sp == nil {
		return nil
	}
	at += ".spot"
	if sf.set["spot.pin_s"] {
		if err := within(at, "pin_s", sp.Pin, 0.5, 4); err != nil {
			return err
		}
	}
	if sf.set["spot.gather_blocks"] {
		switch {
		case sp.Pin == 0 || sp.Strip != nil:
			return fmt.Errorf("%s: gather_blocks is for a circle with pin_s", at)
		case sp.Gather <= sp.Radius:
			return fmt.Errorf("%s: gather_blocks %v is not over radius_blocks %v", at, sp.Gather, sp.Radius)
		}
		if err := within(at, "gather_blocks", sp.Gather, 1.5, 8); err != nil {
			return err
		}
	}
	if c := sp.Clings; c != nil {
		if sf.Harm < 1 {
			return fmt.Errorf("%s.clings: it is the skill's harm that clings: it needs harm", at)
		}
		if err := first(within(at+".clings", "seconds", c.Seconds, 0.5, 10), within(at+".clings", "reach_blocks", c.Reach, 0.5, 4)); err != nil {
			return err
		}
	}
	if c := sp.Cups; c != nil {
		at := at + ".cups"
		switch {
		case !sp.Friendly():
			return fmt.Errorf("%s: cups are for friends: the spot heals (rule 9)", at)
		case c.Count < 1 || c.Count > 6:
			return fmt.Errorf("%s: count %d is not from 1 to 6", at, c.Count)
		case c.Heal < 1 || c.Heal > 100:
			return fmt.Errorf("%s: heal %d is not from 1 to 100", at, c.Heal)
		}
		return within(at, "seconds", c.Seconds, 1, 60)
	}
	return nil
}

// scaledSatchel gives c its own sip and cups with their heals changed.
func (c *Skill) scaledSatchel(heal func(int) int) {
	if c.Sip != nil {
		s := *c.Sip
		s.Heal = heal(s.Heal)
		c.Sip = &s
	}
	if c.Spot != nil && c.Spot.Cups != nil {
		sp, cups := *c.Spot, *c.Spot.Cups
		cups.Heal = heal(cups.Heal)
		sp.Cups = &cups
		c.Spot = &sp
	}
}

// The Herb Satchel's clips, which weapons.json may name. It is a variable's
// value so that it runs before init reads the file.
var _ = func() bool {
	for _, a := range pose.SatchelClips {
		clips[a.Name] = a
	}
	return true
}()
