package dragon

import (
	"math"
	"sync"
)

// The colours of the dragon: cream and gold, and a warm brown. No orange:
// orange is danger, and there is none here.
const (
	air paint = iota
	gold
	goldDeep // the edge of a scale
	goldPale
	cream
	creamDeep
	brown // the mane and the dapples
	brownDeep
	sail // the skin of the wing
	blush
	pad   // under the paws, and in the ears
	claw  // round, and soft as a bean
	horn  // the two small horns
	white // of the eye
	iris
	pupil
	shine
	lash
	lid
	mouthIn
	tongue
	lip // the muzzle where a mouth is painted
)

var coat = []hue{
	gold:      {c: [3]uint8{0xF2, 0xCC, 0x74}},
	goldDeep:  {c: [3]uint8{0xE8, 0xBC, 0x60}},
	goldPale:  {c: [3]uint8{0xF8, 0xDE, 0x98}},
	cream:     {c: [3]uint8{0xFF, 0xF2, 0xD4}},
	creamDeep: {c: [3]uint8{0xF3, 0xDF, 0xB4}},
	brown:     {c: [3]uint8{0xA8, 0x78, 0x4C}},
	brownDeep: {c: [3]uint8{0x7F, 0x54, 0x31}},
	sail:      {c: [3]uint8{0xFA, 0xE4, 0xBC}},
	blush:     {c: [3]uint8{0xF2, 0xB3, 0xA0}},
	pad:       {c: [3]uint8{0xE2, 0xA5, 0x98}},
	claw:      {c: [3]uint8{0xB4, 0x8C, 0x64}},
	horn:      {c: [3]uint8{0xFB, 0xEB, 0xCB}},
	white:     {c: [3]uint8{0xFF, 0xFB, 0xF0}, glow: 0.25},
	iris:      {c: [3]uint8{0xB0, 0x7A, 0x2C}, glow: 0.15},
	pupil:     {c: [3]uint8{0x3A, 0x25, 0x1C}},
	shine:     {c: [3]uint8{0xFF, 0xFF, 0xFF}, glow: 1},
	lash:      {c: [3]uint8{0x4A, 0x2F, 0x22}},
	lid:       {c: [3]uint8{0xF7, 0xDC, 0x96}},
	mouthIn:   {c: [3]uint8{0x9A, 0x56, 0x50}},
	tongue:    {c: [3]uint8{0xF0, 0xA0, 0x9A}},
	lip:       {c: [3]uint8{0xFF, 0xF2, 0xD4}},
}

// knot is one place on the line of the back: x, z and the radius there.
type knot struct{ x, z, r float64 }

// back goes from the chest round behind the fire to the hips and on into the
// tail. The rest of the tail, and the neck, are bones of their own.
var back = []knot{
	{14.6, 5.2, 5.2}, {15.8, 0, 6.6}, {13.4, -8.4, 7.4}, {5.4, -14.4, 7.9},
	{-5, -14.8, 7.9}, {-13, -9.8, 7.5}, {-16.4, -2, 6.6}, {-17.4, 5.6, 4.7}, {-15.6, 12.2, 3.5}, {-12.4, 15.8, 2.9},
}

type station struct {
	at   V3 // the middle of the body
	r, s float64
}

// spine is the line of the back in short steps, with how far along each is.
var spine = sync.OnceValue(func() (out []station) {
	const steps = 6
	n := len(back) - 1
	get := func(i int) knot { return back[int(clamp(float64(i), 0, float64(n)))] }
	s := 0.0
	for i := range n {
		for k := range steps + 1 {
			if k == steps && i < n-1 {
				break
			}
			t := float64(k) / steps
			curve := func(f func(knot) float64) float64 {
				a, b, c, d := f(get(i-1)), f(get(i)), f(get(i+1)), f(get(i+2))
				return 0.5 * (2*b + (c-a)*t + (2*a-5*b+4*c-d)*t*t + (3*b-a-3*c+d)*t*t*t)
			}
			r := curve(func(k knot) float64 { return k.r })
			at := V3{curve(func(k knot) float64 { return k.x }), r * 0.9, curve(func(k knot) float64 { return k.z })}
			if len(out) > 0 {
				s += length(sub(at, out[len(out)-1].at))
			}
			out = append(out, station{at, r, s})
		}
	}
	return out
})

// near is a place next to the body: how far from its skin, how far along the
// back, how far round (0 straight out from the curl, 90 up, 180 in to the
// fire), the radius there, and how far out of the curl from the middle.
type near struct{ d, s, round, r, side float64 }

func byBody(p V3) near {
	line := spine()
	best, far := 0, math.Inf(1)
	for i, st := range line {
		x, z := p[0]-st.at[0], p[2]-st.at[2]
		if d := x*x + z*z; d < far {
			best, far = i, d
		}
	}
	out := near{d: math.Inf(1)}
	for i := max(best-1, 0); i <= min(best, len(line)-2); i++ {
		a, b := line[i], line[i+1]
		dx, dz := b.at[0]-a.at[0], b.at[2]-a.at[2]
		t := clamp(((p[0]-a.at[0])*dx+(p[2]-a.at[2])*dz)/(dx*dx+dz*dz), 0, 1)
		mid, r := mix(a.at, b.at, t), lerp(a.r, b.r, t)
		side := V3{-dz, 0, dx} // out of the curl
		if l := math.Hypot(dx, dz); l > 0 {
			side = mul(side, 1/l)
		}
		v := sub(p, mid)
		out_ := dot(v, side)
		flat := math.Hypot(v[0], v[2])
		// A body that lies is a little wider than it is high, and wider below.
		wide := 1.07 - 0.05*clamp(v[1]/r, -1, 1)
		if d := (math.Hypot(flat/wide, v[1]) - r); d < out.d {
			out = near{d, lerp(a.s, b.s, t), math.Atan2(v[1], out_) * 180 / math.Pi, r, out_}
		}
	}
	return out
}

// thigh, and the bones' own places.
var (
	thighAt = V3{-19.8, 5.4, -4.6}
	thighR  = V3{4.9, 5.9, 6.4}
	footAt  = V3{-20.6, 0, -9.4}
	chestAt = V3{15.4, 6.4, 3.4}
)

func bodySkin(p V3) (d float64, n near) {
	n = byBody(p)
	d = melt(n.d, oval(p, thighAt, thighR), 0.7)
	d = melt(d, oval(p, V3{18.6, 5.6, 2.8}, V3{4.1, 5.0, 4.6}), 0.9) // the outer shoulder
	return d, n
}

// scale says how the coat is at a place on the skin: a soft row of scales
// goes over the flank, each with a darker edge.
func scale(along, round float64) paint {
	const long, high = 2.5, 1.9
	row := math.Floor(round / high)
	shift := 0.0
	if int(row)&1 != 0 {
		shift = 0.5
	}
	x := along/long + shift
	x = (x - math.Floor(x) - 0.5) * 2
	y := round/high - row
	if y < 0.30*x*x+0.16 && y > 0.30*x*x-0.08 {
		return goldDeep
	}
	return gold
}

func coatAt(p V3, n near) paint {
	up := n.round // 0 out, 90 up, 180 in
	switch {
	case up > 128 || up < -55:
		if math.Mod(n.s, 2.6) < 0.32 && up > 100 {
			return creamDeep // the soft rolls of a tummy
		}
		return cream
	case up > 119 || up < -44:
		return goldPale
	}
	if up > 50 && speck(p, 3.6, 0.5, 0.40) {
		return brown
	}
	return scale(n.s, up*math.Pi/180*n.r)
}

// ridge is the row of soft round tufts along the back.
func ridge(p V3) bool {
	line := spine()
	const every = 3.1
	long := line[len(line)-1].s
	for s := 0.6; s < long; s += every {
		i := 1
		for i < len(line)-1 && line[i].s < s {
			i++
		}
		t := (s - line[i-1].s) / (line[i].s - line[i-1].s)
		mid, r := mix(line[i-1].at, line[i].at, t), lerp(line[i-1].r, line[i].r, t)
		if math.Abs(p[0]-mid[0]) > 3 || math.Abs(p[2]-mid[2]) > 3 {
			continue
		}
		k := 0.35 + 0.65*r/8
		mid[1] += r - 0.5
		// Soft leaves: wide at the foot, and round at the top.
		up := (p[1] - mid[1]) / (2.9 * k)
		if up < 0 || up > 1 {
			continue
		}
		wide := 1.5 * k * math.Sqrt(1-up*up) * (1 - 0.35*up)
		if math.Hypot(p[0]-mid[0], p[2]-mid[2]) < wide {
			return true
		}
	}
	return false
}

func bodyAt(p V3) paint {
	if p[1] < 0 {
		return air
	}
	d, n := bodySkin(p)
	if d > 2.5 {
		return air
	}
	if d < 0 {
		if d < -1.2 {
			return gold
		}
		return coatAt(p, n)
	}
	if ridge(p) {
		return brown
	}
	return air
}

// The shut wing, flat: how far along the back, and how high.
var wingArm = [][2]float64{{3.4, 7.4}, {4.6, 12.6}, {7.2, 16.8}, {10.4, 18.2}, {15, 17.0}, {23, 13.6}, {31, 10.2}, {38.5, 7.2}}

// wingAt is a wing shut against the flank, outside (sign 1) or inside (-1)
// of the curl: a skin on long fingers, from the wrist, which stands up over
// the shoulder, to the tip at the hips.
func wingAt(sign float64) func(V3) paint {
	flat := func(s, h float64) V3 { return V3{s, h, 0} }
	first, last := wingArm[0], wingArm[len(wingArm)-1]
	return func(p V3) paint {
		n := byBody(p)
		if n.s < first[0]-1 || n.s > last[0]+1 || n.d < -2.5 || n.d > 9 {
			return air
		}
		// The sheet lies on the flank, and above it goes up and leans in.
		out, h := n.side*sign, p[1]
		k := clamp((h-n.r*0.9)/n.r, -1, 0.62)
		sheet := n.r*(1.07-0.05*k)*math.Sqrt(1-k*k) + 0.35 - 0.24*max(h-1.52*n.r, 0)
		off := out - sheet
		if off < -1.1 || off > 1.6 {
			return air
		}
		here := flat(n.s, h)
		arm, top := math.Inf(1), -1.0
		for i := 1; i < len(wingArm); i++ {
			a, b := wingArm[i-1], wingArm[i]
			t := (n.s - first[0]) / (last[0] - first[0])
			d, _ := limb(here, flat(a[0], a[1]), flat(b[0], b[1]), 0, 0)
			arm = min(arm, d-lerp(1.05, 0.55, clamp(t, 0, 1)))
			if n.s >= a[0] && n.s <= b[0] {
				top = lerp(a[1], b[1], (n.s-a[0])/(b[0]-a[0]))
			}
		}
		if arm < 0 && math.Abs(off) < min(1.1, 0.35+1.1*math.Sqrt(-arm)) {
			return goldDeep
		}
		if h > top || off < -0.3 {
			return air
		}
		// The fingers fan out from the wrist to the points of the edge.
		wrist := flat(10.4, 17.4)
		points := [4][2]float64{{4.2, 5.6}, {15.5, 3.4}, {27, 4.0}, {38.2, 7.0}}
		low := 0.0
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			if n.s < a[0] || n.s > b[0] {
				continue
			}
			// The edge hangs in soft bows from point to point.
			t := (n.s - a[0]) / (b[0] - a[0])
			low = lerp(a[1], b[1], t) + 2.0*4*t*(1-t)
		}
		if low == 0 || h < low {
			return air
		}
		for _, q := range points[1:3] {
			if d, t := limb(here, wrist, flat(q[0], q[1]), 0.42, 0.26); d < 0 && t < 1 {
				if off < 0.8 {
					return brown
				}
				return air
			}
		}
		if off < 0.34 {
			if h-low < 0.6 {
				return blush
			}
			return sail
		}
		return air
	}
}

// The neck and the end of the tail are rods in a row, each along its z.
const (
	neckBones = 7
	neckLong  = 13.0 // as it lies
	tailBones = 6
	tailLong  = 11.0
)

func neckRadius(t float64) float64 { return lerp(4.5, 3.25, ease(t)) }
func tailRadius(t float64) float64 { return lerp(2.9, 1.35, t) }

func neckAt(i int) func(V3) paint {
	step := neckLong / neckBones
	t := (float64(i) + 0.5) / neckBones
	ra, rb := neckRadius(float64(i)/neckBones), neckRadius(float64(i+1)/neckBones)
	return func(p V3) paint {
		d, _ := limb(p, V3{0, 0, -step / 2}, V3{0, 0, step / 2}, ra, rb)
		if d < 0 {
			round := math.Atan2(p[1], math.Abs(p[0])) * 180 / math.Pi
			switch {
			case round < -28:
				if math.Abs(p[2]) < 0.14 {
					return creamDeep
				}
				return cream
			case round < -18:
				return goldPale
			case round > 68:
				return brown
			}
			return scale(p[2]+float64(i)*step+50, round*math.Pi/180*ra+20)
		}
		// The mane: a soft row of locks, fuller to the head.
		r := lerp(ra, rb, 0.5)
		k := lerp(1.15, 1.35, t)
		if oval(p, V3{0, r + 0.1, 0}, V3{1.1 * k, 1.45 * k, 1.25 * k}) < 0 ||
			oval(p, V3{0.9 * k, r - 0.35, -0.5}, V3{0.9 * k, 1.05 * k, 1.0 * k}) < 0 ||
			oval(p, V3{-0.9 * k, r - 0.35, 0.5}, V3{0.9 * k, 1.05 * k, 1.0 * k}) < 0 {
			return brown
		}
		return air
	}
}

func tailAt(i int) func(V3) paint {
	step := tailLong / tailBones
	ra, rb := tailRadius(float64(i)/tailBones), tailRadius(float64(i+1)/tailBones)
	return func(p V3) paint {
		d, _ := limb(p, V3{0, 0, -step / 2}, V3{0, 0, step / 2}, ra, rb)
		if i == tailBones-1 { // the plume
			q := V3{p[0], p[1], p[2] - 1.9}
			b := oval(q, V3{}, V3{1.9, 1.8, 2.9})
			b = melt(b, oval(q, V3{0.9, 0.3, 2.2}, V3{0.9, 0.9, 1.8}), 0.5)
			b = melt(b, oval(q, V3{-0.9, 0.2, 1.7}, V3{0.9, 0.9, 1.7}), 0.5)
			if b < 0 {
				if q[2] > 2.1 {
					return cream
				}
				return brown
			}
		}
		if d < 0 {
			round := math.Atan2(p[1], math.Abs(p[0])) * 180 / math.Pi
			switch {
			case round < -45:
				return cream
			case round < -32:
				return goldPale
			}
			return scale(p[2]+float64(i)*step+70, round*math.Pi/180*ra+20)
		}
		if i < tailBones-1 && oval(p, V3{0, ra, 0}, V3{0.6, 0.7, 0.6}) < 0 {
			return brown
		}
		return air
	}
}

// The arm: two rods along z, and a paw like a mitten.
const (
	upperLong = 9.6
	foreLong  = 9.6
)

func upperAt(p V3) paint {
	if d, _ := limb(p, V3{}, V3{0, 0, upperLong}, 3.1, 2.3); d < 0 {
		return scale(p[2]+30, math.Atan2(p[1], p[0])*2.6+20)
	}
	return air
}

func foreAt(p V3) paint {
	d, t := limb(p, V3{}, V3{0, 0, foreLong}, 2.3, 1.75)
	if d < 0 {
		if t > 0.80 {
			return cream // a mitten's cuff
		}
		if t > 0.75 {
			return goldPale
		}
		return scale(p[2]+30, math.Atan2(p[1], p[0])*2.1+20)
	}
	return air
}

// pawAt has the wrist at 0 and the fingers along z. The back of the paw is
// up.
func pawAt(p V3) paint {
	d := oval(p, V3{0, 0, 1.5}, V3{2.45, 1.7, 2.5})
	for _, x := range [4]float64{-1.75, -0.6, 0.6, 1.75} {
		long := 4.1 - 0.18*x*x
		f, _ := limb(p, V3{x, -0.1, 2.2}, V3{x * 1.08, -0.35, long}, 0.82, 0.74)
		d = min(d, f)
		if oval(p, V3{x * 1.08, 0.02, long + 0.62}, V3{0.36, 0.36, 0.62}) < 0 {
			return claw
		}
	}
	if d > 0 {
		return air
	}
	if p[1] < -0.7 { // the pads
		if oval(p, V3{0, -1.6, 1.4}, V3{1.4, 0.8, 1.15}) < 0 {
			return pad
		}
		for _, x := range [4]float64{-1.8, -0.62, 0.62, 1.8} {
			if oval(p, V3{x, -1.0, 3.8 - 0.18*x*x}, V3{0.5, 0.45, 0.6}) < 0 {
				return pad
			}
		}
	}
	return cream
}

// footAtBone is the back foot, long and round, from the heel along z.
func footShape(p V3) paint {
	d := melt(oval(p, V3{0, 1.7, 1.2}, V3{2.4, 1.9, 3.4}), oval(p, V3{0, 1.6, 4.2}, V3{2.6, 1.7, 2.2}), 0.8)
	for _, x := range [4]float64{-1.85, -0.62, 0.62, 1.85} {
		long := 6.1 - 0.2*x*x
		d = min(d, oval(p, V3{x, 1.15, long}, V3{0.85, 0.95, 1.15}))
		if oval(p, V3{x, 1.2, long + 1.15}, V3{0.38, 0.4, 0.62}) < 0 {
			return claw
		}
	}
	if d > 0 || p[1] < 0 {
		return air
	}
	if p[2] > 2.2 {
		return cream
	}
	return gold
}
