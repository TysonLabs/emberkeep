package combat

import (
	"fmt"
	"math"
)

// The parts only the Storm Rod has (#469, docs/storyboards/storm-rod.md).
// What each does is in internal/server/weapon_storm_rod.go. A harm that is
// not here is the skill's own.

// LeapWater lets Leapfrog's lightning hop Reach blocks on from an enemy that
// stands in water, or over it.
type LeapWater struct {
	Reach float64 `json:"reach_blocks"`
}

// LeapHome is Round Trip: after its last hop the lightning flies home, and
// its user runs Share times as fast for Seconds.
type LeapHome struct {
	Share   float64 `json:"share"`
	Seconds float64 `json:"seconds"`
}

// LeapStar is You're It: the last enemy wears a star, which pops Delay
// seconds later on every enemy within Radius of it.
type LeapStar struct {
	Harm   int     `json:"harm"`
	Radius float64 `json:"radius_blocks"`
	Delay  float64 `json:"delay_s"`
}

// TakeHand is Take My Hand: for Seconds after a Blink a friend within Reach
// of where it began goes along, if they press Use.
type TakeHand struct {
	Reach   float64 `json:"reach_blocks"`
	Seconds float64 `json:"seconds"`
}

// StaticSocks gathers stars: the shuffle of the clip gives the first, and
// each Every blocks walked in the next Seconds another, up to Stars. Then
// the next hit of whoever wears them lets them go, each the skill's harm, on
// every enemy within Radius of the one hit. They wait Keep seconds for it.
type StaticSocks struct {
	Stars   int     `json:"stars"`
	Every   float64 `json:"every_blocks"`
	Seconds float64 `json:"seconds"`
	Radius  float64 `json:"radius_blocks"`
	Keep    float64 `json:"keep_s"`
}

// HairRaising lets the enemies the stars reach float for so many seconds.
type HairRaising struct {
	Seconds float64 `json:"seconds"`
}

// PassSpark gives the stars to the first friend its user touches: one within
// Reach blocks of them.
type PassSpark struct {
	Reach float64 `json:"reach_blocks"`
}

// VaneStrikes makes the skill's spot strike the enemy nearest its middle
// with the skill's harm: First seconds after it was planted, and then each
// second.
type VaneStrikes struct {
	First float64 `json:"first_s"`
}

// VaneWind blows the enemy each strike hits on, the way the arrow points.
type VaneWind struct {
	Blocks float64 `json:"blocks"`
}

// VaneCatch makes the next strike bigger for each enemy shot the rod caught,
// up to Most: Share more harm each, on every enemy within Wider blocks each.
type VaneCatch struct {
	Most  int     `json:"most"`
	Share float64 `json:"share"`
	Wider float64 `json:"wider_blocks"`
}

// StarPoke is the clip of the presses that put up a star which is not the
// last: a poke. The last one plays the skill's own.
type StarPoke struct {
	Clip string `json:"clip"`
}

// Poked gives the skill of a press that only puts a star up: the same, with
// the clip of its StarPoke. The game and the server both ask.
func (k *Skill) Poked() *Skill {
	p, ok := Own[StarPoke](k)
	if !ok {
		return k
	}
	c := *k
	c.Act = clipOf(p.Clip)
	return &c
}

// HandMove is the move of a friend who took a hand, from where they stand to
// where its owner is, and its yaw.
func HandMove(from, to [3]float64) (*Move, float64) {
	dx, dz := to[0]-from[0], to[2]-from[2]
	return &Move{Blocks: math.Min(math.Hypot(dx, dz), mostMove), Seconds: handTime}, math.Atan2(dz, dx)
}

const handTime = 0.2

func (l LeapWater) Check(at string) error { return within(at, "reach_blocks", l.Reach, 2, 10) }
func (l LeapHome) Check(at string) error {
	return first(within(at, "share", l.Share, 1.05, 2), within(at, "seconds", l.Seconds, 0.5, 8))
}
func (l LeapStar) Check(at string) error {
	return first(within(at, "harm", float64(l.Harm), 1, 1000), within(at, "radius_blocks", l.Radius, 1.5, 6), within(at, "delay_s", l.Delay, 0.5, 5))
}
func (h TakeHand) Check(at string) error {
	return first(within(at, "reach_blocks", h.Reach, 1, 5), within(at, "seconds", h.Seconds, 1, 6))
}
func (o StaticSocks) Check(at string) error {
	return first(within(at, "stars", float64(o.Stars), 1, 8), within(at, "every_blocks", o.Every, 0.5, 5), within(at, "seconds", o.Seconds, 0.5, 6),
		within(at, "radius_blocks", o.Radius, 1.5, 6), within(at, "keep_s", o.Keep, 2, 15))
}
func (h HairRaising) Check(at string) error { return within(at, "seconds", h.Seconds, 0.5, 3) }
func (p PassSpark) Check(at string) error   { return within(at, "reach_blocks", p.Reach, 0.5, 4) }
func (v VaneStrikes) Check(at string) error { return within(at, "first_s", v.First, 0.1, 1) }
func (v VaneWind) Check(at string) error    { return within(at, "blocks", v.Blocks, 0.5, 5) }
func (v VaneCatch) Check(at string) error {
	return first(within(at, "most", float64(v.Most), 1, 5), within(at, "share", v.Share, 0.1, 3), within(at, "wider_blocks", v.Wider, 0.5, 2))
}
func (p StarPoke) Check(at string) error {
	if clipOf(p.Clip) == nil {
		return fmt.Errorf("%s: clip %q is not one of %s", at, p.Clip, clipNames())
	}
	return nil
}

func (l LeapWater) Scaled(harm, heal func(int) int) Part { return l }
func (l LeapHome) Scaled(harm, heal func(int) int) Part  { return l }
func (l LeapStar) Scaled(harm, heal func(int) int) Part {
	l.Harm = harm(l.Harm)
	return l
}
func (h TakeHand) Scaled(harm, heal func(int) int) Part    { return h }
func (o StaticSocks) Scaled(harm, heal func(int) int) Part { return o }
func (h HairRaising) Scaled(harm, heal func(int) int) Part { return h }
func (p PassSpark) Scaled(harm, heal func(int) int) Part   { return p }
func (v VaneStrikes) Scaled(harm, heal func(int) int) Part { return v }
func (v VaneWind) Scaled(harm, heal func(int) int) Part    { return v }
func (v VaneCatch) Scaled(harm, heal func(int) int) Part   { return v }
func (p StarPoke) Scaled(harm, heal func(int) int) Part    { return p }

var (
	_ = OwnPart("leap_water", LeapWater{})
	_ = OwnPart("leap_home", LeapHome{})
	_ = OwnPart("leap_star", LeapStar{})
	_ = OwnPart("take_hand", TakeHand{})
	_ = OwnPart("static_socks", StaticSocks{})
	_ = OwnPart("hair_raising", HairRaising{})
	_ = OwnPart("pass_spark", PassSpark{})
	_ = OwnPart("vane_strikes", VaneStrikes{})
	_ = OwnPart("vane_wind", VaneWind{})
	_ = OwnPart("vane_catch", VaneCatch{})
	_ = OwnPart("star_poke", StarPoke{})
)
