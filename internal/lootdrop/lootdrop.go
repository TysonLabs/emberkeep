// Package lootdrop has how a dropped piece of loot flies, where a fountain
// of them lands, what is heard of it, and which piece the keeper looks at
// (#604). See "Loot on the ground" in docs/ui.md.
//
// A drop is a few fixed inputs, and where it is at a moment follows from
// them alone. So whoever makes the drop chooses where it lands: the game's
// demo today, a server later.
//
// It does not use the graphics library.
package lootdrop

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/loot"
)

// Drop is one piece thrown up. Places are in blocks, and the time is in
// seconds on the clock of the game that shows it.
type Drop struct {
	Item loot.Item
	From [3]float64 // where it pops up: the middle of what dropped it
	To   [3]float64 // where it lies in the end, on the ground
	At   float64    // when it pops up
	Seed uint32     // its own small differences: how high it goes and how it turns
}

// The flight.
const (
	gravity = 24.0 // blocks a second a second: a little quick, as the game's pace is
	// touchShare is how much of the way it has gone when it first touches
	// the ground: the bounces take it the rest.
	touchShare = 0.8
)

// bounces are how high each bounce goes, as a share of the first arc.
var bounces = [...]float64{0.16, 0.035}

// popHeights are how high a piece goes over the higher of where it starts
// and where it lands, in blocks: the rarer, the higher.
var popHeights = [loot.Rarities]float64{1.4, 1.8, 2.3, 3.0, 3.8}

// Pose is how a piece is at a moment.
type Pose struct {
	At     [3]float64 // the point it stands on
	Yaw    float64    // how far it is turned, in radians
	Tumble float64    // how far it is tipped over, in radians: 0 when it lies
	Out    bool       // it has popped up: false before its time
	Lies   bool       // it is where it lands, and stays
	// Since is how long it has been lying, in seconds.
	Since float64
}

// Share gives a number from 0 to 1 of a seed: another for each n.
func Share(seed uint32, n uint32) float64 {
	h := seed*0x9E3779B1 ^ (n+1)*0x85EBCA6B
	h ^= h >> 15
	h *= 0xC2B2AE35
	h ^= h >> 13
	h *= 0x27D4EB2F
	h ^= h >> 16
	return float64(h) / math.MaxUint32
}

// arcs gives how fast it goes up and how long the first arc and each bounce
// take.
func (d Drop) arcs() (up, first float64, hops [len(bounces)]float64) {
	r := min(max(d.Item.Rarity, 0), loot.Rarities-1)
	rise := popHeights[r] * (0.9 + 0.2*Share(d.Seed, 0))
	over := max(0, d.To[1]-d.From[1]) + rise // over where it starts
	up = math.Sqrt(2 * gravity * over)
	first = up/gravity + math.Sqrt(2*(over+d.From[1]-d.To[1])/gravity)
	for i, b := range bounces {
		hops[i] = 2 * math.Sqrt(2*rise*b/gravity)
	}
	return up, first, hops
}

// Touches is when it first touches the ground.
func (d Drop) Touches() float64 {
	_, first, _ := d.arcs()
	return d.At + first
}

// Lies is when it lies still.
func (d Drop) Lies() float64 {
	_, t, hops := d.arcs()
	for _, h := range hops {
		t += h
	}
	return d.At + t
}

// Pose gives how it is at a moment. With still, for Reduced motion, it does
// not fly: it lies where it lands from the start.
func (d Drop) Pose(now float64, still bool) Pose {
	yaw := 2 * math.Pi * Share(d.Seed, 1)
	t := now - d.At
	if t < 0 {
		return Pose{At: d.From, Yaw: yaw}
	}
	if still {
		return Pose{At: d.To, Yaw: yaw, Out: true, Lies: true, Since: t}
	}
	up, first, hops := d.arcs()
	whole := d.Lies() - d.At
	if t >= whole {
		return Pose{At: d.To, Yaw: yaw, Out: true, Lies: true, Since: t - whole}
	}
	p := Pose{Out: true}
	left := 1 - t/whole
	turns := (1.5 + Share(d.Seed, 2)) * 2 * math.Pi
	p.Yaw = yaw + turns*left*left
	gone := 0.0
	if t < first {
		gone = touchShare * t / first
		p.At[1] = d.From[1] + up*t - gravity*t*t/2
		p.Tumble = 2 * math.Pi * (1 - t/first)
	} else {
		gone = touchShare + (1-touchShare)*(t-first)/(whole-first)
		p.At[1] = d.To[1]
		t -= first
		for _, h := range hops {
			if t < h {
				p.At[1] += gravity * t * (h - t) / 2
				break
			}
			t -= h
		}
	}
	p.At[0] = d.From[0] + (d.To[0]-d.From[0])*gone
	p.At[2] = d.From[2] + (d.To[2]-d.From[2])*gone
	return p
}

// Gap is how far apart the pieces of a fountain land at the least, in
// blocks: more than the widest piece, so no two lie on each other.
const Gap = 1.5

// innermost is how far from the middle the nearest piece lands, so that
// none lies on what dropped it.
const innermost = 1.6

// Spread gives where n pieces land about a middle, as steps along X and Z:
// in a sunflower's order, each at least Gap from the others. seed turns the
// whole.
func Spread(n int, seed uint32) [][2]float64 {
	golden := math.Pi * (3 - math.Sqrt(5))
	turn := 2 * math.Pi * Share(seed, 3)
	// Neighbours in a sunflower whose nth seed is c·√n out are never
	// nearer than about 1.6·c past the first few.
	const c = Gap / 1.5
	out := make([][2]float64, n)
	for i := range out {
		r := c * math.Sqrt(float64(i)+(innermost/c)*(innermost/c))
		s, k := math.Sincos(turn + golden*float64(i))
		out[i] = [2]float64{r * k, r * s}
	}
	return out
}

// Fountain throws pieces up together from one place, one shortly after the
// other and the best last. ground gives the height of the ground at a
// place. The pieces keep the order given.
func Fountain(items []loot.Item, from [3]float64, at float64, seed uint32, ground func(x, z float64) float64) []Drop {
	best := bestOf(items)
	out := make([]Drop, len(items))
	n := 0
	for i, s := range Spread(len(items), seed) {
		x, z := from[0]+s[0], from[2]+s[1]
		when := at + between*float64(n)
		if i == best {
			when = at + between*float64(len(items)-1)
		} else {
			n++
		}
		out[i] = Drop{Item: items[i], From: from, To: [3]float64{x, ground(x, z), z}, At: when, Seed: seed + uint32(i)*7919}
	}
	return out
}

// between is how long after each other the pieces of a fountain pop up.
const between = 0.06

// bestOf gives the first piece of the best rarity, and -1 for no pieces.
func bestOf(items []loot.Item) int {
	best := -1
	for i, it := range items {
		if best < 0 || it.Rarity > items[best].Rarity {
			best = i
		}
	}
	return best
}

// Chime is one sound of a fountain.
type Chime struct {
	Rarity loot.Rarity
	At     float64 // when it is heard
	Pos    [3]float64
	Gain   float64 // 1 is in full
}

// The sounds of a fountain beside the best one's.
const (
	softChimes = 2    // how many
	softGain   = 0.25 // how loud: about 12 dB under
)

// Chimes gives what is heard of drops thrown up together: the best rarity's
// chime in full as its first piece lands, and before it at most two others
// softly, each of another rarity. So a fountain of any size is at most three
// sounds. With still they are heard at once, as the pieces lie at once.
func Chimes(drops []Drop, still bool) []Chime {
	var first [loot.Rarities]*Drop
	best := loot.Rarity(-1)
	heard := func(d *Drop) float64 {
		if still {
			return d.At
		}
		return d.Touches()
	}
	for i := range drops {
		d := &drops[i]
		r := d.Item.Rarity
		if r < 0 || r >= loot.Rarities {
			continue
		}
		if first[r] == nil || heard(d) < heard(first[r]) {
			first[r] = d
		}
		best = max(best, r)
	}
	if best < 0 {
		return nil
	}
	full := first[best]
	out := []Chime{{Rarity: best, At: heard(full), Pos: full.To, Gain: 1}}
	for r := best - 1; r >= 0 && len(out) <= softChimes; r-- {
		// One that lands after the best chime began would only blur it.
		if d := first[r]; d != nil && heard(d) < heard(full) {
			out = append(out, Chime{Rarity: r, At: heard(d), Pos: d.To, Gain: softGain})
		}
	}
	return out
}

// How near a piece must be for its card to show, in blocks, and how near
// the middle of the view it must be to count as aimed at.
const (
	Near    = 6.0
	aimedAt = 0.97 // the cosine: about 14 degrees
)

// Looked gives which piece's card shows: of those that lie within Near of
// the keeper's feet the one aimed at, else the nearest, and -1 for none.
// eye and ahead are the camera's: ahead is one block long.
func Looked(drops []Drop, now float64, still bool, feet, eye, ahead [3]float64) int {
	near, nearest, aimed, straightest := -1, Near, -1, aimedAt
	for i, d := range drops {
		if !d.Pose(now, still).Lies {
			continue
		}
		far := dist(feet, d.To)
		if far > Near {
			continue
		}
		if far < nearest || near < 0 {
			near, nearest = i, far
		}
		to := [3]float64{d.To[0] - eye[0], d.To[1] + 0.4 - eye[1], d.To[2] - eye[2]}
		if l := math.Sqrt(to[0]*to[0] + to[1]*to[1] + to[2]*to[2]); l > 1e-9 {
			if c := (to[0]*ahead[0] + to[1]*ahead[1] + to[2]*ahead[2]) / l; c > straightest {
				aimed, straightest = i, c
			}
		}
	}
	if aimed >= 0 {
		return aimed
	}
	return near
}

func dist(a, b [3]float64) float64 {
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return math.Sqrt(x*x + y*y + z*z)
}

// TakesOff gives the worn pieces that come off for item: the one in its
// slot, for a two-handed weapon the off-hand piece too, and for an off-hand
// piece the two-handed weapon. An empty slot gives nothing. It is what
// loot.ChangeAll compares with.
func TakesOff(item loot.Item, worn map[loot.Slot]*loot.Item) []*loot.Item {
	var off []*loot.Item
	add := func(p *loot.Item) {
		if p != nil {
			off = append(off, p)
		}
	}
	add(worn[item.Slot])
	switch item.Slot {
	case loot.MainHand:
		if item.TwoHanded {
			add(worn[loot.OffHand])
		}
	case loot.OffHand:
		if m := worn[loot.MainHand]; m != nil && m.TwoHanded {
			add(m)
		}
	}
	return off
}
