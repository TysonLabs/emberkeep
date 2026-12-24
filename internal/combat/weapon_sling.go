package combat

// The parts only the Sling has (docs/storyboards/sling.md): what it throws
// goes up and comes down, a ball has little ones, ants carry off a guest of the
// picnic, and a cloud stays where its keeper popped out of it. The server's half
// is internal/server/weapon_sling.go.
var (
	_ = OwnPart("sling_lob", SlingLob{})
	_ = OwnPart("sling_puppies", SlingPuppies{})
	_ = OwnPart("sling_ants", SlingAnts{})
	_ = OwnPart("sling_cloud", SlingCloud{})
)

// SlingLob makes a spot land Air seconds after the throw, wherever it was put:
// its circle shows while the pot is up. What it leaves on the ground is
// seen for Leaves seconds, and does nothing.
type SlingLob struct {
	Air    float64 `json:"air_s"`
	Leaves float64 `json:"leaves_s,omitempty"`
}

func (l SlingLob) Check(at string) error {
	return first(within(at, "air_s", l.Air, 0.2, 1), within(at, "leaves_s", l.Leaves, 0, 3))
}

func (l SlingLob) Scaled(_, _ func(int) int) Part { return l }

// SlingPuppies is a little ball at each of a skill's skips: it hops to the
// nearest enemy within Reach that no other one of the throw goes to, for Harm.
type SlingPuppies struct {
	Harm  int     `json:"harm"`
	Reach float64 `json:"reach_blocks"`
}

func (p SlingPuppies) Check(at string) error {
	return first(whole(at, "harm", p.Harm, 1, 1000), within(at, "reach_blocks", p.Reach, 2, 10))
}

func (p SlingPuppies) Scaled(harm, _ func(int) int) Part { p.Harm = harm(p.Harm); return p }

// SlingAnts carry one enemy the spot reaches Blocks away from the spot's keeper,
// in Carry seconds, Wait after they came to it. It does nothing meanwhile, and
// takes Harm as they put it down. A boss or a rooted creature is only tickled:
// it stays, walks slower for that time, and takes the harm.
type SlingAnts struct {
	Harm   int     `json:"harm"`
	Blocks float64 `json:"blocks"`
	Wait   float64 `json:"wait_s"`
	Carry  float64 `json:"carry_s"`
}

func (a SlingAnts) Check(at string) error {
	return first(whole(at, "harm", a.Harm, 1, 1000), within(at, "blocks", a.Blocks, 1, 10), within(at, "wait_s", a.Wait, 0.1, 2), within(at, "carry_s", a.Carry, 0.3, 3))
}

func (a SlingAnts) Scaled(harm, _ func(int) int) Part { a.Harm = harm(a.Harm); return a }

// SlingCloud is smoke a move leaves where it began: friends in it are hidden,
// and its keeper is for Hide seconds after they left it.
type SlingCloud struct {
	Radius  float64 `json:"radius_blocks"`
	Seconds float64 `json:"seconds"`
	Hide    float64 `json:"hide_s"`
}

func (c SlingCloud) Check(at string) error {
	return first(within(at, "radius_blocks", c.Radius, 1.5, 6), within(at, "seconds", c.Seconds, 0.5, 8), within(at, "hide_s", c.Hide, 0.1, 5))
}

func (c SlingCloud) Scaled(_, _ func(int) int) Part { return c }
