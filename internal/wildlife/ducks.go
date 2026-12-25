package wildlife

import "math"

// The Duck Family of the Mossy Meadowlands (#570): a mother and three
// ducklings, one creature model, who follow a stream up and back for ever.
// They swim down it a while, waddle along its bank a while, and rest at
// both. Where they are is worked out from the stream and the land's time of
// day alone, so every game shows them at the same place and no message tells
// of them. They are not a thing of the server's: nothing can aim at them,
// hurt them or be hurt by them.

// DuckStream is the water a family follows: points along its middle, from
// one end to the other, and how wide it is, in blocks.
type DuckStream struct {
	Points [][2]float64
	Width  float64
}

// How the ducks go, in blocks and seconds.
const (
	duckStep  = 0.5  // between two points of their way
	duckPace  = 0.9  // blocks a second
	duckRest  = 5.0  // how long a rest is
	duckBlend = 0.5  // how long they take to start and to stop
	duckBank  = 1.2  // how far from the water they walk
	duckLane  = 1.0  // how far from the middle they swim, up one side and back on the other
	duckTurn  = 1.5  // half the length their heading is taken over: the family is 4 long
	duckLap   = 32.0 // a swim and a waddle
	duckLeast = 8.0  // a stream shorter than this has none
)

// Ducks is a family at a moment.
type Ducks struct {
	// At is where they are across the ground, and Along how far round their
	// way that is, in blocks (see Place).
	At    [2]float64
	Along float64
	Yaw   float64
	// Walk is how much of their walk they show, from 0 at rest to 1.
	Walk float64
}

type duckPoint struct{ at, water [2]float64 }

// DuckFamily is one family on its stream.
type DuckFamily struct {
	way   []duckPoint // round and round: the last leads to the first
	long  float64     // the length of all of it
	along []float64   // how far round each point is
	rests []float64   // how far round each rest is, in order
	lap   float64     // seconds once round
}

// NewDucks gives the family of a stream, or nil for one too short.
func NewDucks(s DuckStream) *DuckFamily {
	mid := even(s.Points, duckStep)
	if float64(len(mid)-1)*duckStep < duckLeast || !(s.Width > 0) || math.IsInf(s.Width, 0) {
		return nil
	}
	f := &DuckFamily{}
	lane := math.Min(duckLane, s.Width/4)
	bank := s.Width/2 + duckBank
	n := len(mid) - 1
	length := float64(n) * duckStep
	// Whole laps of swimming and waddling, so both ends are in the water.
	laps := math.Max(1, math.Round(length/duckLap))
	add := func(k int, side float64) {
		out := lane + (bank-lane)*ashore(float64(k)/float64(n)*laps)
		x, z := wayAcross(mid, k)
		m := mid[k]
		f.way = append(f.way, duckPoint{
			at:    [2]float64{m[0] + x*side*out, m[1] + z*side*out},
			water: [2]float64{m[0] + x*side*lane, m[1] + z*side*lane},
		})
	}
	round := func(k int, from float64) { // half a circle past the end
		x, z := wayAcross(mid, k)
		m := mid[k]
		for i := 1; i < 6; i++ {
			sin, cos := math.Sincos(float64(i) * math.Pi / 6)
			// Across turned a quarter towards the end is the way on.
			p := [2]float64{m[0] + from*lane*(x*cos+z*sin), m[1] + from*lane*(z*cos-x*sin)}
			f.way = append(f.way, duckPoint{p, p})
		}
	}
	for k := 0; k <= n; k++ {
		add(k, 1)
	}
	round(n, 1)
	for k := n; k >= 0; k-- {
		add(k, -1)
	}
	round(0, -1)
	f.along = make([]float64, len(f.way)+1)
	for i, p := range f.way {
		q := f.way[(i+1)%len(f.way)].at
		f.along[i+1] = f.along[i] + math.Hypot(q[0]-p.at[0], q[1]-p.at[1])
	}
	f.long = f.along[len(f.way)]
	// They rest in the middle of each swim and each waddle, both ways.
	for i := range int(laps) * 2 {
		k := int((float64(i) + 0.5) / (2 * laps) * float64(n))
		f.rests = append(f.rests, f.along[k])
	}
	for i := range int(laps) * 2 {
		k := n - int((float64(i)+0.5)/(2*laps)*float64(n))
		f.rests = append(f.rests, f.along[n+6+n-k])
	}
	f.lap = f.long/duckPace + float64(len(f.rests))*duckRest
	return f
}

// ashore says how far out on the bank they are, from 0 in the water to 1:
// t is how many swims and waddles along the stream they are. Each lap is a
// swim, a climb out, a waddle and a slide back in.
func ashore(t float64) float64 {
	t -= math.Floor(t)
	ease := func(x float64) float64 { x = math.Max(0, math.Min(1, x)); return x * x * (3 - 2*x) }
	return ease((t-0.45)/0.15) * (1 - ease((t-0.85)/0.15))
}

// wayAcross gives the way across a line at one of its points: a unit, a
// quarter turn from the way along.
func wayAcross(line [][2]float64, k int) (x, z float64) {
	a, b := line[max(k-3, 0)], line[min(k+3, len(line)-1)]
	dx, dz := b[0]-a[0], b[1]-a[1]
	d := math.Hypot(dx, dz)
	if d < 1e-9 {
		return 0, 1
	}
	return -dz / d, dx / d
}

// even gives a line's points at even steps. Points that are not numbers
// give none.
func even(line [][2]float64, step float64) (out [][2]float64) {
	left := 0.0 // from the last point put out to the end of the piece before
	for i, p := range line {
		if s := p[0] + p[1]; math.IsNaN(s) || math.IsInf(s, 0) {
			return nil
		}
		if i == 0 {
			out = append(out, p)
			continue
		}
		q := line[i-1]
		d := math.Hypot(p[0]-q[0], p[1]-q[1])
		at := step - left
		for ; at <= d; at += step {
			out = append(out, [2]float64{q[0] + (p[0]-q[0])*at/d, q[1] + (p[1]-q[1])*at/d})
		}
		left = d - (at - step)
	}
	return out
}

// On gives the family at a moment of the land's day, which every game knows
// from the server: phase is how much of the day is gone, from 0 to 1, and
// day how long all of it is, in seconds. They go round a whole number of
// times a day, a little slower or faster for it, so a new day does not make
// them jump.
func (f *DuckFamily) On(phase, day float64) Ducks {
	if !(phase >= 0 && phase <= 1) || !(day > 0) || math.IsInf(day, 0) {
		return f.At(0)
	}
	return f.At(phase * math.Max(1, math.Round(day/f.lap)) * f.lap)
}

// At gives the family so many seconds into its rounds.
func (f *DuckFamily) At(now float64) Ducks {
	t := math.Mod(now, f.lap)
	if t < 0 {
		t += f.lap
	}
	// Walk from rest to rest until the time is used up.
	gone, walk := 0.0, 1.0
	for _, r := range f.rests {
		d := (r - gone) / duckPace
		if t < d {
			walk = math.Min(walk, (d-t)/duckBlend)
			break
		}
		t -= d
		gone = r
		if t < duckRest {
			walk = 0
			t = 0
			break
		}
		t -= duckRest
	}
	if walk > 0 && gone > 0 {
		walk = math.Min(walk, t/duckBlend)
	}
	s := gone + t*duckPace
	at, _ := f.Place(s)
	a, _ := f.Place(s - duckTurn)
	b, _ := f.Place(s + duckTurn)
	return Ducks{At: at, Along: s, Yaw: math.Atan2(b[1]-a[1], b[0]-a[0]), Walk: walk}
}

// Long gives how long their way is once round, in blocks.
func (f *DuckFamily) Long() float64 { return f.long }

// Place gives the place so far round their way, and the place in the water
// beside it, for ducks whose bank is built on.
func (f *DuckFamily) Place(s float64) (at, water [2]float64) {
	s = math.Mod(s, f.long)
	if s < 0 {
		s += f.long
	}
	lo, hi := 0, len(f.way)-1
	for lo < hi {
		if m := (lo + hi + 1) / 2; f.along[m] <= s {
			lo = m
		} else {
			hi = m - 1
		}
	}
	p, q := f.way[lo], f.way[(lo+1)%len(f.way)]
	k := 0.0
	if d := f.along[lo+1] - f.along[lo]; d > 0 {
		k = (s - f.along[lo]) / d
	}
	mix := func(a, b [2]float64) [2]float64 { return [2]float64{a[0] + (b[0]-a[0])*k, a[1] + (b[1]-a[1])*k} }
	return mix(p.at, q.at), mix(p.water, q.water)
}
