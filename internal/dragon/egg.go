package dragon

import (
	"math"
	"slices"
	"sync"
)

// The egg is as high as a keeper and speckled gold. Forty blankets are wound
// round it, with one enormous button. Its 0, 0, 0 is the floor under it, and
// the button looks along z.

// The egg's movements. EggRest and EggHappy go on; the others are made once.
const (
	EggRest   = "rest"
	EggWobble = "wobble" // it rocks, and comes to rest
	EggTap    = "tap"    // one knock from inside
	EggHappy  = "happy"  // a small, wrong, happy knocking, all through a song
)

// EggMoves are all of the egg's movements.
var EggMoves = []string{EggRest, EggWobble, EggTap, EggHappy}

const (
	cornerIn  = "corner_tucked"
	cornerOut = "corner_loose"
)

const (
	boneBlankets = iota
	boneEgg
	boneCorner
)

const (
	eggShell paint = iota + 1
	eggSpeck
	eggPale
	buttonRim
	buttonMid
	hem
	wool // and those after it
)

var eggCoat = []hue{
	eggShell:  {c: [3]uint8{0xF8, 0xDC, 0x92}, glow: 0.42},
	eggSpeck:  {c: [3]uint8{0xD9, 0xA4, 0x3C}, glow: 0.30},
	eggPale:   {c: [3]uint8{0xFF, 0xF1, 0xC8}, glow: 0.50},
	buttonRim: {c: [3]uint8{0x7C, 0x50, 0x34}},
	buttonMid: {c: [3]uint8{0xA8, 0x74, 0x4C}},
	hem:       {c: [3]uint8{0xFF, 0xF4, 0xDC}},
	wool:      {c: [3]uint8{0xF6, 0xE8, 0xCB}}, // cream
	wool + 1:  {c: [3]uint8{0x8F, 0xB4, 0xCB}}, // sky
	wool + 2:  {c: [3]uint8{0xE0, 0xA3, 0xA4}}, // rose
	wool + 3:  {c: [3]uint8{0xA6, 0xBF, 0x8C}}, // moss
	wool + 4:  {c: [3]uint8{0xB9, 0xA5, 0xCC}}, // heather
	wool + 5:  {c: [3]uint8{0xE9, 0xCF, 0x80}}, // straw
	wool + 6:  {c: [3]uint8{0xA9, 0x86, 0x68}}, // nut
}

// eggMid is the middle of the egg, high in the blankets.
var eggMid = V3{0, 2.6, 0}

func eggAt(p V3) paint { // from eggMid
	r := 1.62
	if p[1] > 0 { // a rounder foot and a narrower head
		r *= 1 - 0.10*p[1]/1.75
	}
	if oval(p, V3{}, V3{r, 1.8, r}) > 0 {
		return air
	}
	if speck(p, 0.56, 0.9, 0.46) {
		return eggSpeck
	}
	if speck(add(p, V3{9, 4, 7}), 0.8, 0.6, 0.36) {
		return eggPale
	}
	return eggShell
}

// wound is how thick the blankets are at a height.
func wound(y float64) float64 { return 2.72 - 0.30*math.Pow(max(y-0.9, 0)/1.7, 2)*1.6 }

func blanketAt(p V3) paint {
	if p[1] < 0 || p[1] > 3.4 {
		return air
	}
	turn := math.Atan2(p[0], p[2]) / (2 * math.Pi) // 0 before it
	r := math.Hypot(p[0], p[2])
	const each = 0.56
	h := p[1]/each + turn + 0.5
	n := int(math.Floor(h))
	in := h - float64(n) - 0.5 // -0.5 to 0.5 over one fold
	slump := 0.10*math.Sin(turn*2*math.Pi*3+float64(n)*1.9) + 0.06*math.Sin(turn*2*math.Pi*7+float64(n))
	top := 2.36 + 0.18*math.Sin(turn*2*math.Pi*2+0.7)
	if p[1] > top {
		return air
	}
	out := wound(p[1]) + 0.30*math.Sqrt(max(1-4*in*in, 0)) - 0.2 + slump
	if p[1] > top-0.35 { // the last fold is round
		out -= 0.5 * math.Pow((p[1]-top+0.35)/0.35, 2)
	}
	// The button.
	b := math.Hypot(p[0], p[1]-1.35)
	if p[2] > 0 && b < 0.78 && r < out+0.36 {
		if r < out {
			return wool
		}
		if b > 0.56 {
			return buttonRim
		}
		if math.Abs(math.Abs(p[0])-0.2) < 0.10 && math.Abs(math.Abs(p[1]-1.35)-0.2) < 0.10 {
			return buttonRim
		}
		if p[2] < math.Sqrt(max(out*out-p[0]*p[0], 0))+0.24 {
			return buttonMid
		}
		return air
	}
	if r > out || r < 0.9 {
		return air
	}
	// Forty blankets, and no two next to each other alike.
	base := wool + paint((n*3+7)%7)
	round := turn * 2 * math.Pi * 2.7
	switch n % 4 {
	case 0: // checks
		if int(math.Floor(round/0.5))&1 == 0 && in > 0 || int(math.Floor(round/0.5))&1 == 1 && in < 0 {
			return wool
		}
	case 1: // a stripe
		if math.Abs(in) < 0.14 {
			return hem
		}
	case 2: // dots
		x := round/0.55 - math.Floor(round/0.55) - 0.5
		if math.Hypot(x*0.55, in*each) < 0.13 {
			return hem
		}
	}
	return base
}

// cornerAt is the corner of a blanket, from its fold: tucked in it is a
// small roll, and loose it hangs down before the others.
func cornerAt(loose bool) func(V3) paint {
	return func(p V3) paint {
		if !loose {
			if oval(p, V3{0, 0.05, 0}, V3{0.62, 0.26, 0.30}) < 0 {
				return wool + 1
			}
			return air
		}
		// A three-cornered flap with a hem.
		y := -p[1]
		if y < -0.15 || y > 1.7 {
			return air
		}
		wide := 0.95 * (1 - y/1.7)
		wave := 0.10 * math.Sin(p[0]*4+y*2)
		if math.Abs(p[0]) > wide || math.Abs(p[2]-0.16-0.12*y-wave) > 0.12 {
			return air
		}
		if wide-math.Abs(p[0]) < 0.2 {
			return hem
		}
		return wool + 1
	}
}

// cornerPlace is the fold the corner is of, a little to one side of the
// button.
var cornerPlace = Placed{Turn: turned(38, 0, 0), At: V3{1.72, 2.12, 2.06}}

const eggPer = 8.0

// SculptEgg makes the egg's parts. They are kept, and nobody may change them.
var SculptEgg = sync.OnceValue(func() (out []Part) {
	part := func(bone int, show string, lo, hi V3, of func(V3) paint) {
		out = append(out, Part{Bone: bone, Show: show, PerBlock: eggPer, Quads: carve(eggPer, lo, hi, of).faces(eggCoat, nil)})
	}
	part(boneBlankets, "", V3{-3.6, 0, -3.6}, V3{3.6, 3.6, 3.6}, blanketAt)
	part(boneEgg, "", V3{-2, -2, -2}, V3{2, 2, 2}, eggAt)
	part(boneCorner, cornerIn, V3{-1, -1, -1}, V3{1, 1, 1}, cornerAt(false))
	part(boneCorner, cornerOut, V3{-1.2, -2, -1}, V3{1.2, 1, 1}, cornerAt(true))
	return out
})

// Egg is the egg in its blankets.
type Egg struct {
	// Loose says that a corner of a blanket has slipped.
	Loose bool
	move  string
	t     float64
	age   float64
}

// NewEgg gives the egg at rest.
func NewEgg() *Egg { return &Egg{move: EggRest} }

// EggSeconds is how long a movement takes: once, or once round.
func EggSeconds(move string) float64 {
	switch move {
	case EggRest:
		return 4
	case EggWobble:
		return 2.4
	case EggTap:
		return 0.45
	case EggHappy:
		return 4.8
	}
	return 0
}

// Play asks for a movement, and says whether there is one of that name. A
// tap asked for again starts again: three taps are three calls.
func (e *Egg) Play(move string) bool {
	if !slices.Contains(EggMoves, move) {
		return false
	}
	if move != e.move || move == EggWobble || move == EggTap {
		e.move, e.t = move, 0
	}
	return true
}

// Move is the movement it makes now.
func (e *Egg) Move() string { return e.move }

// Update moves it on by some seconds.
func (e *Egg) Update(dt float64) {
	if !(dt > 0) {
		return
	}
	dt = min(dt, 1)
	e.t += dt
	e.age += dt
	if (e.move == EggWobble || e.move == EggTap) && e.t >= EggSeconds(e.move) {
		e.move, e.t = EggRest, 0
	}
}

// happyBeats are when it knocks, and to which side: not quite the song.
var happyBeats = [][2]float64{{0, 1}, {0.55, -1}, {0.75, -1}, {1.45, 1}, {2.3, -1}, {2.5, 1}, {2.7, -1}, {3.6, 1}, {3.95, 1}}

// jolt is one knock: quick out, and it shakes back. 0 before and after.
func jolt(t float64) float64 {
	if t < 0 || t > 0.45 {
		return 0
	}
	return math.Sin(t*2*math.Pi/0.24) * math.Exp(-t*9) * (1 - t/0.45)
}

// Pose is how it is now.
func (e *Egg) Pose() Pose {
	var lean, nod, hop, bright float64
	switch e.move {
	case EggWobble:
		k := e.t / EggSeconds(EggWobble)
		fall := (1 - k) * (1 - k)
		lean = 13 * math.Sin(e.t*2*math.Pi/0.62) * fall
		nod = 5 * math.Sin(e.t*2*math.Pi/0.83) * fall
		hop = 0.10 * math.Abs(math.Sin(e.t*2*math.Pi/0.62)) * fall
		bright = 0.35 * math.Sin(math.Pi*k)
	case EggTap:
		j := jolt(e.t)
		lean, hop = 7*j, 0.10*math.Abs(j)
		bright = 0.9 * math.Exp(-e.t*7) * (1 - e.t/EggSeconds(EggTap))
	case EggHappy:
		t := math.Mod(e.t, EggSeconds(EggHappy))
		for _, b := range happyBeats {
			j := jolt(t - b[0])
			lean += 7 * j * b[1]
			hop += 0.12 * math.Abs(j)
			if s := t - b[0]; s >= 0 && s < 0.45 {
				bright += 0.6 * math.Exp(-s*7) * (1 - s/0.45)
			}
		}
		nod = 2.5 * math.Sin(t*2*math.Pi/EggSeconds(EggHappy)*3)
	}
	// It turns about its foot, deep in the blankets.
	foot := V3{0, -1.6, 0}
	egg := Placed{Turn: turned(0, nod, -lean)}
	egg.At = sub(add(eggMid, V3{0, hop, 0}), sub(egg.To(foot), foot))
	// The blankets give a little to the side it leans to.
	soft := Placed{Turn: [3]V3{{1, 0, 0}, {lean * 0.004, 1 + hop*0.25, nod * 0.004}, {0, 0, 1}}}
	corner := cornerIn
	if e.Loose {
		corner = cornerOut
	}
	return Pose{
		Bones: []Placed{soft, egg, {Turn: inner(soft.Turn, cornerPlace.Turn), At: soft.To(cornerPlace.At)}},
		Glow:  1 + bright + 0.08*math.Sin(e.age*2*math.Pi/5),
		show:  []string{corner},
	}
}
