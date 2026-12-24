package combat

// The parts only the Frost Staff has (#469, docs/storyboards/frost-staff.md).
// What each does is in internal/server/weapon_frost_staff.go. None has a
// harm of its own: the skill's is levelled with it.

// OverdueStamp is Overdue: a stamp on the Marks enemies nearest the spot
// the skill was put on, which goes with them. When the spot's time is over,
// or as soon as one of them is beaten, every stamp shatters at once, and
// each enemy within Burst blocks of one takes the skill's harm once. With no
// enemy there the ground is stamped.
type OverdueStamp struct {
	Marks int     `json:"marks"`
	Burst float64 `json:"burst_blocks"`
}

// SkiRamp is Ski Jump: whoever of the keepers runs to the end of the path
// is thrown Up high and Blocks on along it, once for each path.
type SkiRamp struct {
	Up      float64 `json:"up_blocks"`
	Blocks  float64 `json:"blocks"`
	Seconds float64 `json:"seconds"`
}

// Jump gives the throw as a move of the body.
func (r SkiRamp) Jump() *Move { return &Move{Blocks: r.Blocks, Seconds: r.Seconds, Up: r.Up} }

// Snowman hides its user from enemies for Hide seconds, or until they move.
type Snowman struct {
	Hide float64 `json:"hide_s"`
}

// CatchingCold lets the cold go on from an enemy the skill froze to one
// that bumps it, for Stop seconds, up to Times times in all.
type CatchingCold struct {
	Times int     `json:"times"`
	Stop  float64 `json:"stop_s"`
}

// IceShelf is a wall of ice across the way the skill faces, Ahead blocks
// from the body. It stops the enemies' thrown shots.
type IceShelf struct {
	Ahead   float64 `json:"ahead_blocks"`
	Width   float64 `json:"width_blocks"`
	Height  float64 `json:"height_blocks"`
	Seconds float64 `json:"seconds"`
}

// Raised gives the shelf as a raised thing.
func (i IceShelf) Raised() *Raise {
	return &Raise{Ahead: i.Ahead, Width: i.Width, Depth: 0.6, Height: i.Height, Seconds: i.Seconds, Shots: StopFoes}
}

// IndoorVoices keeps the enemies the skill reaches from starting an attack
// for so many seconds. One they have begun goes on, and a boss is not kept.
type IndoorVoices struct {
	Seconds float64 `json:"seconds"`
}

// IceBlocks shows the ice round each enemy the skill stops, for as long as
// it stands, and with Ground the ice on the skill's own circle. It does
// nothing more.
type IceBlocks struct {
	Ground bool `json:"ground,omitempty"`
}

// GlobeShake is the second press of Shake It: it tosses whoever is in its
// user's Snow Globe, wherever that is.
type GlobeShake struct {
	Toss float64 `json:"toss_blocks"`
}

// GlobeRolls lets a Snow Globe that rolls carry up to so many enemies along.
type GlobeRolls struct {
	Carries int `json:"carries"`
}

func (o OverdueStamp) Check(at string) error {
	return first(within(at, "marks", float64(o.Marks), 1, 12), within(at, "burst_blocks", o.Burst, 1.5, 6))
}
func (r SkiRamp) Check(at string) error {
	return first(within(at, "up_blocks", r.Up, 1, 5), within(at, "blocks", r.Blocks, 2, mostMove), within(at, "seconds", r.Seconds, 0.2, 1))
}
func (h Snowman) Check(at string) error { return within(at, "hide_s", h.Hide, 0.5, 5) }
func (c CatchingCold) Check(at string) error {
	return first(within(at, "times", float64(c.Times), 1, 6), within(at, "stop_s", c.Stop, 0.3, 4))
}
func (i IceShelf) Check(at string) error {
	return first(within(at, "ahead_blocks", i.Ahead, 1, 8), within(at, "width_blocks", i.Width, 1, 8),
		within(at, "height_blocks", i.Height, 1.5, 4), within(at, "seconds", i.Seconds, 1, 10))
}
func (v IndoorVoices) Check(at string) error { return within(at, "seconds", v.Seconds, 0.5, 5) }
func (g GlobeShake) Check(at string) error   { return within(at, "toss_blocks", g.Toss, 0.5, 5) }
func (g GlobeRolls) Check(at string) error   { return within(at, "carries", float64(g.Carries), 1, 12) }

func (i IceBlocks) Check(string) error { return nil }

func (i IceBlocks) Scaled(harm, heal func(int) int) Part    { return i }
func (o OverdueStamp) Scaled(harm, heal func(int) int) Part { return o }
func (r SkiRamp) Scaled(harm, heal func(int) int) Part      { return r }
func (h Snowman) Scaled(harm, heal func(int) int) Part      { return h }
func (c CatchingCold) Scaled(harm, heal func(int) int) Part { return c }
func (i IceShelf) Scaled(harm, heal func(int) int) Part     { return i }
func (v IndoorVoices) Scaled(harm, heal func(int) int) Part { return v }
func (g GlobeShake) Scaled(harm, heal func(int) int) Part   { return g }
func (g GlobeRolls) Scaled(harm, heal func(int) int) Part   { return g }

// Slid gives a dash that starts on ice or reaches it: longer by a mix's
// Longer, as fast as it was up to slideMost seconds. The game that moves the
// body and the server that hits with it both ask.
func (m *Mix) Slid(k *Skill) *Skill {
	c, move := *k, *k.Move
	move.Blocks = min(move.Blocks*m.Longer, mostMove)
	move.Seconds = min(move.Seconds*m.Longer, slideMost)
	c.Move = &move
	return &c
}

const slideMost = 0.7

var (
	_ = OwnPart("overdue_stamp", OverdueStamp{})
	_ = OwnPart("ski_ramp", SkiRamp{})
	_ = OwnPart("snowman", Snowman{})
	_ = OwnPart("catching_cold", CatchingCold{})
	_ = OwnPart("ice_shelf", IceShelf{})
	_ = OwnPart("indoor_voices", IndoorVoices{})
	_ = OwnPart("ice_blocks", IceBlocks{})
	_ = OwnPart("globe_shake", GlobeShake{})
	_ = OwnPart("globe_rolls", GlobeRolls{})
)
