package combat

import "fmt"

// The Warding Bell's own parts (docs/storyboards/warding-bell.md): every
// ring rings twice, and what the bell does that no shared part does. The
// server's half is internal/server/weapon_warding_bell.go. Each part either
// guards friends or acts on enemies, never both (rule 9).

// BellEcho is Ding's second ring: the same shot once more, Delay seconds
// after the first, softer, wider and slower, and it goes through
// everyone on its way, where the first stops on whom it meets.
type BellEcho struct {
	Harm  int     `json:"harm"`
	Delay float64 `json:"delay_s"`
	Width float64 `json:"width_blocks"`
	Speed float64 `json:"speed_blocks_s"`
}

func (e BellEcho) Check(at string) error {
	return first(whole(at, "harm", e.Harm, 1, 100), within(at, "delay_s", e.Delay, 0.1, 1), within(at, "width_blocks", e.Width, 1, 4), within(at, "speed_blocks_s", e.Speed, 4, 14))
}

func (e BellEcho) Scaled(harm, _ func(int) int) Part { e.Harm = harm(e.Harm); return e }

// BellSwell is Big Bell's echo: Delay seconds after the ring it adds Absorb
// to the ward of each friend in the same circle, up to the ring's ward and
// itself together. With Sing it sounds from the keeper and from each friend
// the ring reached, Sing blocks round each, and helps each friend once.
type BellSwell struct {
	Absorb int     `json:"absorb"`
	Delay  float64 `json:"delay_s"`
	Sing   float64 `json:"sing_blocks,omitempty"`
}

func (e BellSwell) Check(at string) error {
	err := first(whole(at, "absorb", e.Absorb, 1, 100), within(at, "delay_s", e.Delay, 0.3, 3))
	if err == nil && e.Sing != 0 {
		err = within(at, "sing_blocks", e.Sing, 1.5, 8)
	}
	return err
}

func (e BellSwell) Scaled(_, heal func(int) int) Part { e.Absorb = heal(e.Absorb); return e }

// BellDoor is the Doorbell: the bell stays where it rang for Seconds, and an
// enemy that comes within Radius of it is pushed Knock blocks out, at most
// once each Every seconds. It harms nobody.
type BellDoor struct {
	Seconds float64 `json:"seconds"`
	Radius  float64 `json:"radius_blocks"`
	Knock   float64 `json:"knock_blocks"`
	Every   float64 `json:"every_s"`
}

func (d BellDoor) Check(at string) error {
	return first(within(at, "seconds", d.Seconds, 1, 8), within(at, "radius_blocks", d.Radius, 1.5, 8), within(at, "knock_blocks", d.Knock, 0.5, 4), within(at, "every_s", d.Every, 0.3, 3))
}

func (d BellDoor) Scaled(_, _ func(int) int) Part { return d }

// BellCover is a bell of light over a keeper while their ward holds: over
// the user and each friend the skill's circle reaches. With Absorb it gives
// the user the ward itself, for Seconds; with Reach the nearest other friend
// within so many blocks gets one as well (Room for Two).
type BellCover struct {
	Absorb  int     `json:"absorb"`
	Seconds float64 `json:"seconds"`
	Reach   float64 `json:"reach_blocks,omitempty"`
}

func (c BellCover) Check(at string) error {
	err := first(whole(at, "absorb", c.Absorb, 1, 200), within(at, "seconds", c.Seconds, 1, 15))
	if err == nil && c.Reach != 0 {
		err = within(at, "reach_blocks", c.Reach, 2, 16)
	}
	return err
}

func (c BellCover) Scaled(_, heal func(int) int) Part { c.Absorb = heal(c.Absorb); return c }

// BellBed is Off to Bed: whom the lullaby put to sleep shuffles, asleep, to
// the place Ahead blocks before its keeper, Speed blocks a second.
type BellBed struct {
	Speed float64 `json:"blocks_s"`
	Ahead float64 `json:"ahead_blocks"`
}

func (b BellBed) Check(at string) error {
	return first(within(at, "blocks_s", b.Speed, 0.5, 5), within(at, "ahead_blocks", b.Ahead, 3, 16))
}

func (b BellBed) Scaled(_, _ func(int) int) Part { return b }

// BellYawn is Pass the Yawn: each sleeper of a lullaby yawns as it falls
// asleep, and the nearest enemy awake within Reach gets drowsy too, Most of
// them for each lullaby.
type BellYawn struct {
	Most  int     `json:"most"`
	Reach float64 `json:"reach_blocks"`
}

func (y BellYawn) Check(at string) error {
	return first(whole(at, "most", y.Most, 1, 6), within(at, "reach_blocks", y.Reach, 2, 10))
}

func (y BellYawn) Scaled(_, _ func(int) int) Part { return y }

// BellSong is the Evening Song: rings round the user, one each Every
// seconds, each a ward for the friends in it, the fallen ones too, for
// Seconds. A larger ward stays. With Again every friend the last ring
// reached rings it on once, from where they are (the mastery).
type BellSong struct {
	Rings   []BellRing `json:"rings"`
	Every   float64    `json:"every_s"`
	Seconds float64    `json:"seconds"`
	Again   bool       `json:"again,omitempty"`
}

// BellRing is one ring of an Evening Song.
type BellRing struct {
	Radius float64 `json:"radius_blocks"`
	Absorb int     `json:"absorb"`
}

func (g BellSong) Check(at string) error {
	if n := len(g.Rings); n < 1 || n > 5 {
		return fmt.Errorf("%s: has %d rings, want 1 to 5", at, n)
	}
	for i, r := range g.Rings {
		at := fmt.Sprintf("%s.rings[%d]", at, i)
		if err := first(within(at, "radius_blocks", r.Radius, 1.5, 16), whole(at, "absorb", r.Absorb, 1, 200)); err != nil {
			return err
		}
	}
	return first(within(at, "every_s", g.Every, 0.2, 2), within(at, "seconds", g.Seconds, 1, 15))
}

func (g BellSong) Scaled(_, heal func(int) int) Part {
	rings := make([]BellRing, len(g.Rings))
	for i, r := range g.Rings {
		rings[i] = BellRing{Radius: r.Radius, Absorb: heal(r.Absorb)}
	}
	g.Rings = rings
	return g
}

var (
	_ = OwnPart("bell_echo", BellEcho{})
	_ = OwnPart("bell_swell", BellSwell{})
	_ = OwnPart("bell_door", BellDoor{})
	_ = OwnPart("bell_cover", BellCover{})
	_ = OwnPart("bell_bed", BellBed{})
	_ = OwnPart("bell_yawn", BellYawn{})
	_ = OwnPart("bell_song", BellSong{})
)
