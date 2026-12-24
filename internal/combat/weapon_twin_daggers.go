package combat

import "fmt"

// The parts only the Twin Daggers have (#469,
// docs/storyboards/twin-daggers.md). What each does is in
// internal/server/weapon_twin_daggers.go.

// SecondCut is the other hand of the Quick Cuts: the same ground takes Harm
// once more, Delay seconds after the first cut.
type SecondCut struct {
	Harm  int     `json:"harm"`
	Delay float64 `json:"delay_s"`
}

// AfterImages shows the violet copies a run leaves on its way. It does
// nothing more.
type AfterImages struct{}

// EmptyCoat is Slip Away: a coat that stands where its keeper was for so
// many seconds. A blow on that ground lands on the coat and not on them, up
// to Blows of them. With Moths the first bursts it.
type EmptyCoat struct {
	Seconds float64 `json:"seconds"`
	Blows   int     `json:"blows"`
	Moths   *Moths  `json:"moths,omitempty"`
}

// SpentAt is when the coat is left: at once, before the hit. It may take an
// enemy's blow from then on, so giving this blow up never gives its wait back.
func (c EmptyCoat) SpentAt(*Skill) float64 { return 0 }

// Moths fly out of a Moth Coat: enemies within Radius take Harm, and forget
// whom they were after for Wander seconds.
type Moths struct {
	Radius float64 `json:"radius_blocks"`
	Wander float64 `json:"wander_s"`
	Harm   int     `json:"harm,omitempty"`
}

// CoatOn is the second press of Forgot My Hat: back in the coat, which takes
// the next Blows that would hit its keeper within so many seconds. A skill
// with it leaves no new EmptyCoat.
type CoatOn struct {
	Seconds float64 `json:"seconds"`
	Blows   int     `json:"blows"`
}

// LittleBoo copies its keeper's cuts for so many seconds: each lands again
// Late seconds after, for Share of its harm. With Startle it says Boo! as it
// goes. With Lend it goes to the friend its keeper faces, within Lend
// blocks, and copies their hits; with nobody there it stays.
type LittleBoo struct {
	Seconds float64  `json:"seconds"`
	Late    float64  `json:"late_s"`
	Share   float64  `json:"share"`
	Startle *Startle `json:"startle,omitempty"`
	Lend    float64  `json:"lend_blocks,omitempty"`
}

// Startle makes the enemies within Radius take Harm and run away for so many
// seconds.
type Startle struct {
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
	Harm    int     `json:"harm,omitempty"`
}

// Buttons lets an enemy that steps into the spot later slip as those did
// who stood there as it landed: once each, with the spot's first harm.
type Buttons struct{}

// Needle is Needle and Thread: After seconds after the buttons land, the
// enemies on them are pulled together and held for Hold seconds.
type Needle struct {
	After float64 `json:"after_s"`
	Hold  float64 `json:"hold_s"`
}

// GoldButtons is Lucky Button: so many of the buttons are gold, and who
// picks one up runs faster.
type GoldButtons struct {
	Count int   `json:"count"`
	Haste Haste `json:"haste"`
}

// Dance is Burglar's Dance: Taps hops in the clip's time, each to an enemy
// within Within blocks of where it began, and a tap of the skill's harm on
// each. Enemies not tapped yet come first; one alone gets them all. With
// Encore every tap lands once more, all at once, so long after the last.
type Dance struct {
	Taps   int     `json:"taps"`
	Within float64 `json:"within_blocks"`
	Encore float64 `json:"encore_s,omitempty"`
}

// The dance's clips tap at the hit and every DanceEvery before it, and the
// first hop starts DanceFirst before the first tap, in seconds.
const (
	DanceEvery = 0.175
	DanceFirst = 0.18
)

// TapsAt gives how long before the clip's hit a tap lands, from 0.
func (d Dance) TapsAt(i int) float64 { return DanceEvery * float64(d.Taps-1-i) }

// SpentAt is the first tap: a dance that has tapped somebody is not free.
func (d Dance) SpentAt(s *Skill) float64 { return max(0, s.Act.HitTime()-d.TapsAt(0)) }

// Hop gives a hop of the dance so many blocks far, as a move of the body.
func (d Dance) Hop(blocks float64) *Move { return &Move{Blocks: blocks, Seconds: 0.16, Up: 0.25} }

func (c SecondCut) Check(at string) error {
	return first(within(at, "harm", float64(c.Harm), 1, 100), within(at, "delay_s", c.Delay, 0.05, 1))
}
func (AfterImages) Check(string) error { return nil }
func (Buttons) Check(string) error     { return nil }
func (c EmptyCoat) Check(at string) error {
	if err := first(within(at, "seconds", c.Seconds, 1, 6), within(at, "blows", float64(c.Blows), 1, 6)); err != nil || c.Moths == nil {
		return err
	}
	at += ".moths"
	return first(within(at, "radius_blocks", c.Moths.Radius, 1.5, 5), within(at, "wander_s", c.Moths.Wander, 0.5, 5), within(at, "harm", float64(c.Moths.Harm), 0, 100))
}
func (c CoatOn) Check(at string) error {
	return first(within(at, "seconds", c.Seconds, 0.5, 6), within(at, "blows", float64(c.Blows), 1, 3))
}
func (b LittleBoo) Check(at string) error {
	err := first(within(at, "seconds", b.Seconds, 1, 10), within(at, "late_s", b.Late, 0.1, 1), within(at, "share", b.Share, 0.1, 1))
	switch {
	case err != nil:
		return err
	case b.Lend != 0 && !(b.Lend >= 2 && b.Lend <= 32):
		return fmt.Errorf("%s: lend_blocks %v is not from 2 to 32", at, b.Lend)
	case b.Startle != nil:
		return first(within(at+".startle", "radius_blocks", b.Startle.Radius, 1.5, 6), within(at+".startle", "seconds", b.Startle.Seconds, 0.5, 4), within(at+".startle", "harm", float64(b.Startle.Harm), 0, 100))
	}
	return nil
}
func (n Needle) Check(at string) error {
	return first(within(at, "after_s", n.After, 0.1, 3), within(at, "hold_s", n.Hold, 0.3, 4))
}
func (g GoldButtons) Check(at string) error {
	return first(within(at, "count", float64(g.Count), 1, 8), within(at+".haste", "share", g.Haste.Share, 1.05, 2), within(at+".haste", "seconds", g.Haste.Seconds, 0.5, 6))
}
func (d Dance) Check(at string) error {
	if d.Encore != 0 {
		if err := within(at, "encore_s", d.Encore, 0.1, 1); err != nil {
			return err
		}
	}
	return first(within(at, "taps", float64(d.Taps), 1, 4), within(at, "within_blocks", d.Within, 2, 12))
}

func (c SecondCut) Scaled(harm, heal func(int) int) Part {
	c.Harm = harm(c.Harm)
	return c
}
func (c EmptyCoat) Scaled(harm, heal func(int) int) Part {
	if c.Moths != nil && c.Moths.Harm > 0 {
		m := *c.Moths
		m.Harm = harm(m.Harm)
		c.Moths = &m
	}
	return c
}
func (b LittleBoo) Scaled(harm, heal func(int) int) Part {
	if b.Startle != nil && b.Startle.Harm > 0 {
		v := *b.Startle
		v.Harm = harm(v.Harm)
		b.Startle = &v
	}
	return b
}
func (a AfterImages) Scaled(harm, heal func(int) int) Part { return a }
func (c CoatOn) Scaled(harm, heal func(int) int) Part      { return c }
func (b Buttons) Scaled(harm, heal func(int) int) Part     { return b }
func (n Needle) Scaled(harm, heal func(int) int) Part      { return n }
func (g GoldButtons) Scaled(harm, heal func(int) int) Part { return g }
func (d Dance) Scaled(harm, heal func(int) int) Part       { return d }

var (
	_ = OwnPart("second_cut", SecondCut{})
	_ = OwnPart("after_images", AfterImages{})
	_ = OwnPart("empty_coat", EmptyCoat{})
	_ = OwnPart("coat_on", CoatOn{})
	_ = OwnPart("little_boo", LittleBoo{})
	_ = OwnPart("buttons", Buttons{})
	_ = OwnPart("needle", Needle{})
	_ = OwnPart("gold_buttons", GoldButtons{})
	_ = OwnPart("burglars_dance", Dance{})
)
