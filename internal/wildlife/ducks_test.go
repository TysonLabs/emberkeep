package wildlife

import (
	"math"
	"testing"
)

// winding is a stream that bends, 90 blocks long.
func winding() DuckStream {
	s := DuckStream{Width: 5}
	for x := 0.0; x <= 90; x += 2 {
		s.Points = append(s.Points, [2]float64{100 + x, 50 + 6*math.Sin(x/14)})
	}
	return s
}

// toLine is how far a place is from the middle of a stream.
func toLine(s DuckStream, p [2]float64) float64 {
	best := math.Inf(1)
	for _, q := range even(s.Points, 0.1) {
		best = math.Min(best, math.Hypot(p[0]-q[0], p[1]-q[1]))
	}
	return best
}

func turned(a, b float64) float64 { return math.Abs(math.Remainder(b-a, 2*math.Pi)) }

// The family keeps to its stream: it swims, waddles on both banks, rests at
// both, and never jumps, spins on the spot or goes faster than its pace, not
// even as its round starts again.
func TestTheDucksFollowTheirStream(t *testing.T) {
	t.Parallel()
	s := winding()
	f := NewDucks(s)
	if f == nil {
		t.Fatal("no ducks")
	}
	const dt = 0.05
	was := f.At(0)
	swims, waddles, restWet, restDry, ends := 0, 0, 0, 0, [2]bool{}
	side := map[bool]bool{}
	for now := dt; now < f.lap*2+1; now += dt {
		d := f.At(now)
		off := toLine(s, d.At)
		if off > s.Width/2+duckBank+0.05 {
			t.Fatalf("at %v they are %v from the middle of the stream", now, off)
		}
		_, water := f.Place(d.Along)
		if o := toLine(s, water); o > duckLane+0.05 {
			t.Fatalf("at %v their place in the water is %v from the middle", now, o)
		}
		step := math.Hypot(d.At[0]-was.At[0], d.At[1]-was.At[1])
		if step > duckPace*dt*1.01+1e-9 {
			t.Fatalf("at %v they went %v blocks in a frame", now, step)
		}
		if turned(was.Yaw, d.Yaw) > 0.08 {
			t.Fatalf("at %v they turned %v in a frame", now, turned(was.Yaw, d.Yaw))
		}
		if d.Walk < 0 || d.Walk > 1 || math.Abs(d.Walk-was.Walk) > dt/duckBlend+1e-9 {
			t.Fatalf("at %v they walk %v, after %v", now, d.Walk, was.Walk)
		}
		wet := off < s.Width/2
		switch {
		case d.Walk == 0 && wet:
			restWet++
		case d.Walk == 0:
			restDry++
		case wet:
			swims++
		case off > s.Width/2+1:
			waddles++
			side[d.At[1] > 50+6*math.Sin((d.At[0]-100)/14)] = true
		}
		if d.Walk == 1 && step > 0 && turned(math.Atan2(d.At[1]-was.At[1], d.At[0]-was.At[0]), d.Yaw) > 0.9 {
			t.Fatalf("at %v they look %v and go another way", now, d.Yaw)
		}
		ends[0] = ends[0] || d.At[0] < 102
		ends[1] = ends[1] || d.At[0] > 188
		was = d
	}
	if swims == 0 || waddles == 0 || restWet == 0 || restDry == 0 || !ends[0] || !ends[1] || len(side) != 2 {
		t.Errorf("swims %d, waddles %d, rests %d in the water and %d ashore, ends %v, banks %v", swims, waddles, restWet, restDry, ends, side)
	}
}

// Two games with the same stream and the same time show the same ducks.
func TestEveryGameShowsTheSameDucks(t *testing.T) {
	t.Parallel()
	a, b := NewDucks(winding()), NewDucks(winding())
	for now := 7.3; now < 1e6; now *= 1.7 {
		b.At(now / 3) // whatever it showed before
		if a.At(now) != b.At(now) {
			t.Fatalf("at %v they differ", now)
		}
	}
}

// A new day begins where the old one ends.
func TestTheDucksDoNotJumpAtMidnight(t *testing.T) {
	t.Parallel()
	f := NewDucks(winding())
	for _, day := range []float64{120, 1440, 14400} {
		a, b := f.On(1-1e-9, day), f.On(0, day)
		if math.Hypot(a.At[0]-b.At[0], a.At[1]-b.At[1]) > 0.01 {
			t.Errorf("a day of %v s ends at %v and starts at %v", day, a.At, b.At)
		}
		c, d := f.On(0.4, day), f.On(0.4+0.05/day, day)
		if step := math.Hypot(c.At[0]-d.At[0], c.At[1]-d.At[1]) / 0.05; day > 1000 && step > duckPace*1.15 {
			t.Errorf("in a day of %v s they go %v blocks a second", day, step)
		}
	}
}

func TestAWrongStreamHasNoDucks(t *testing.T) {
	t.Parallel()
	nan := math.NaN()
	for name, s := range map[string]DuckStream{
		"none":     {},
		"short":    {Points: [][2]float64{{0, 0}, {5, 0}}, Width: 4},
		"no width": {Points: [][2]float64{{0, 0}, {50, 0}}},
		"nan":      {Points: [][2]float64{{0, 0}, {nan, 0}, {50, 0}}, Width: 4},
	} {
		if NewDucks(s) != nil {
			t.Errorf("%s has ducks", name)
		}
	}
	if NewDucks(DuckStream{Points: [][2]float64{{0, 0}, {0, 0}, {9, 0}}, Width: 1}) == nil {
		t.Error("a small stream with a point twice has none")
	}
}
