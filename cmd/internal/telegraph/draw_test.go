package telegraph

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// pixel is one pixel of a frame: colour and opacity, each 0 to 1.
type pixel [4]float64

// factor works out an OpenGL blend factor for one pixel.
func factor(f int32, src, dst pixel) float64 {
	switch f {
	case glZero:
		return 0
	case glOne:
		return 1
	case glSrcAlpha:
		return src[3]
	case glOneMinusSrcAlpha:
		return 1 - src[3]
	case glDstAlpha:
		return dst[3]
	case glOneMinusDstAlpha:
		return 1 - dst[3]
	}
	panic("an unknown blend factor")
}

// apply blends a colour into a pixel as OpenGL does with the factors and
// equations of a blend.
func (b blend) apply(src, dst pixel) pixel {
	eq := func(e int32, s, d, sf, df float64) float64 {
		switch e {
		case glAdd:
			return math.Min(1, s*sf+d*df)
		case glMax:
			return math.Max(s, d) // MAX takes no factors
		}
		panic("an unknown blend equation")
	}
	var out pixel
	for i := 0; i < 3; i++ {
		out[i] = eq(b.eqRGB, src[i], dst[i], factor(b.srcRGB, src, dst), factor(b.dstRGB, src, dst))
	}
	out[3] = eq(b.eqA, src[3], dst[3], factor(b.srcA, src, dst), factor(b.dstA, src, dst))
	return out
}

// inside reports whether a point is in a triangle, either way round.
func inside(p pt, v [3][3]float32) bool {
	var t [3]pt
	for i, q := range v {
		t[i] = pt{float64(q[0]), float64(q[2])}
	}
	side := func(a, b pt) float64 { return (b[0]-a[0])*(p[1]-a[1]) - (b[1]-a[1])*(p[0]-a[0]) }
	d1, d2, d3 := side(t[0], t[1]), side(t[1], t[2]), side(t[2], t[0])
	neg := d1 < 0 || d2 < 0 || d3 < 0
	pos := d1 > 0 || d2 > 0 || d3 > 0
	return !(neg && pos)
}

// render works out one pixel of the ground at a point after the
// telegraphs are drawn, as the graphics card would: every pass in turn,
// every triangle that covers the point once.
func render(ts []Telegraph, now float64, at pt, ground pixel) pixel {
	px := ground
	for _, p := range plan(ts, now) {
		for _, t := range p.tris {
			if inside(at, t.p) {
				c := t.c
				px = p.how.apply(pixel{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255, float64(c.A) / 255}, px)
			}
		}
	}
	return px
}

var sand = pixel{206.0 / 255, 187.0 / 255, 126.0 / 255, 1}

func samePixel(a, b pixel) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1.0/255 {
			return false
		}
	}
	return true
}

// expect gives the colour of the ground under a wash and a fill, as the
// design works it out: the wash laid over the ground, then the fill.
func expect(ground pixel, layers ...rl.Color) pixel {
	px := ground
	for _, c := range layers {
		a := float64(c.A) / 255
		for i, v := range []uint8{c.R, c.G, c.B} {
			px[i] = float64(v)/255*a + px[i]*(1-a)
		}
	}
	px[3] = 1
	return px
}

// washAt gives the wash at a point: stronger on a stripe.
func washAt(p pt, flash bool) rl.Color {
	share := washShare
	switch {
	case striped(p) && flash:
		share = stripeFlashShare
	case striped(p):
		share = stripeShare
	case flash:
		share = washFlashShare
	}
	return mix(Ember, Ember, 0, share)
}

// Where shapes overlap, the wash and the fill take the highest opacity, not
// the sum: the overlap looks the same as either shape alone.
func TestOverlapsTakeTheHighestOpacity(t *testing.T) {
	circle := Telegraph{Shape: Shape{Form: Circle, Radius: 1.5}, Start: 0, WindUp: 1}
	rect := Telegraph{Shape: Shape{Form: Rect, At: [3]float32{-3, 0, 0}, Length: 6, Width: 1.5}, Start: 0, WindUp: 1}
	now := 0.5 // both half full, neither in its flash
	mid := pt{-0.2, 0.1}
	alone := render([]Telegraph{circle}, now, mid, sand)
	both := render([]Telegraph{circle, rect}, now, mid, sand)
	if !samePixel(alone, both) {
		t.Errorf("the overlap is %v, one shape alone %v: the opacities added up", both, alone)
	}
	want := expect(sand, washAt(mid, false), mix(Ember, Ember, 0, fillShare))
	if !samePixel(alone, want) {
		t.Errorf("a half-full fill over sand is %v, want %v", alone, want)
	}
	// Outside every fill, only the washes overlap.
	washOnly := pt{1.2, 0}
	if got, one := render([]Telegraph{circle, rect}, 0.1, washOnly, sand), render([]Telegraph{circle}, 0.1, washOnly, sand); !samePixel(got, one) {
		t.Errorf("overlapping washes are %v, one wash %v", got, one)
	}
	// The frame's opacity is whole again afterwards.
	if both[3] != 1 {
		t.Errorf("the frame's opacity is left at %v", both[3])
	}
}

// If any overlapping shape is in its flash, the overlap shows the flash
// colour, whichever was given first.
func TestAFlashWinsTheOverlap(t *testing.T) {
	calm := Telegraph{Shape: Shape{Form: Circle, Radius: 1.5}, Start: 0.5, WindUp: 1}
	hot := Telegraph{Shape: Shape{Form: Rect, At: [3]float32{-3, 0, 0}, Length: 6, Width: 1.5}, Start: 0, WindUp: 1}
	now := 1.0 // the rectangle is at its hit, the circle half full
	at := pt{0, 0}
	for _, order := range [][]Telegraph{{calm, hot}, {hot, calm}} {
		got := render(order, now, at, sand)
		want := expect(sand, washAt(at, true), mix(Hot, Hot, 0, fillFlashShare))
		if !samePixel(got, want) {
			t.Errorf("the overlap is %v, want the flash %v", got, want)
		}
	}
}

// Every outline and spike is drawn after every fill.
func TestOutlinesComeAfterAllFills(t *testing.T) {
	ts := []Telegraph{
		{Shape: Shape{Form: Circle, Radius: 1.5}, Start: 0, WindUp: 1},
		{Shape: Shape{Form: Rect, Length: 6, Width: 1.5}, Start: 0, WindUp: 1},
	}
	var names []string
	for _, p := range plan(ts, 0.5) {
		names = append(names, p.name)
	}
	want := []string{"clear", "wash most", "wash once", "fill most", "fill once", "leads", "edges", "restore"}
	if len(names) != len(want) {
		t.Fatalf("the passes are %v", names)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("the passes are %v, want %v", names, want)
		}
	}
	// The pale line is outside the ember line, and the dark line outside it.
	edge := pt{1.5 + EmberOut + PaleWidth/2, 0}
	if got := render(ts[:1], 0.5, edge, sand); !samePixel(got, expect(sand, mix(Pale, Pale, 0, edgeShare))) {
		t.Errorf("the pale line is %v", got)
	}
	dark := pt{1.5 + EmberOut + PaleWidth + DarkWidth/2, 0}
	if got := render(ts[:1], 0.5, dark, sand); !samePixel(got, expect(sand, mix(Dark, Dark, 0, darkShare))) {
		t.Errorf("the dark line is %v", got)
	}
	// In the flash the pale line doubles, and the ember line turns hot.
	flashPale := pt{1.5 + EmberOut + 0.08, 0}
	if got := render(ts[:1], 1.0, flashPale, sand); !samePixel(got, expect(sand, mix(Pale, Pale, 0, edgeShare))) {
		t.Errorf("in the flash, 0.08 out is %v, want the pale line", got)
	}
	ember := pt{1.5 + 0.01, 0}
	if got := render(ts[:1], 1.0, ember, sand); !samePixel(got, expect(sand, mix(Hot, Hot, 0, edgeShare))) {
		t.Errorf("in the flash the ember line is %v", got)
	}
}

// A circle fills from its middle; a rectangle from the creature's end, at
// full width; only the circle has a pale leading edge.
func TestTheFillGrowsFromItsOrigin(t *testing.T) {
	circle := Telegraph{Shape: Shape{Form: Circle, Radius: 1.5}, Start: 0, WindUp: 1}
	washed := func(p pt) pixel { return expect(sand, washAt(p, false)) }
	filled := func(p pt) pixel { return expect(sand, washAt(p, false), mix(Ember, Ember, 0, fillShare)) }
	if p := (pt{0.5, 0}); !samePixel(render([]Telegraph{circle}, 0.5, p, sand), filled(p)) {
		t.Errorf("inside half a circle's fill: %v", render([]Telegraph{circle}, 0.5, p, sand))
	}
	if p := (pt{1.1, 0}); !samePixel(render([]Telegraph{circle}, 0.5, p, sand), washed(p)) {
		t.Errorf("outside half a circle's fill: %v", render([]Telegraph{circle}, 0.5, p, sand))
	}
	if p := (pt{0, 0.75}); samePixel(render([]Telegraph{circle}, 0.5, p, sand), filled(p)) || samePixel(render([]Telegraph{circle}, 0.5, p, sand), washed(p)) {
		t.Errorf("the circle's leading edge does not show")
	}
	rect := Telegraph{Shape: Shape{Form: Rect, Length: 6, Width: 1.5, Facing: math.Pi / 2}, Start: 0, WindUp: 1}
	// Facing +Z: half full covers z from 0 to 3, at full width.
	if p := (pt{0.6, 2.9}); !samePixel(render([]Telegraph{rect}, 0.5, p, sand), filled(p)) {
		t.Errorf("inside half a rectangle's fill: %v", render([]Telegraph{rect}, 0.5, p, sand))
	}
	if p := (pt{0, 3.1}); !samePixel(render([]Telegraph{rect}, 0.5, p, sand), washed(p)) {
		t.Errorf("past half a rectangle's fill: %v", render([]Telegraph{rect}, 0.5, p, sand))
	}
	if _, _, _, ok := rect.lead(0.5); ok {
		t.Error("a rectangle has a leading edge")
	}
}

// Spikes point inward, on both long sides and the far end of a rectangle,
// one every 0.75 blocks, and never on the creature's end.
func TestSpikes(t *testing.T) {
	s := Shape{Form: Rect, Length: 6, Width: 1.5}
	ks := s.spikes()
	if len(ks) != 8+8+2 {
		t.Fatalf("a 6 x 1.5 rectangle has %d spikes, want 18", len(ks))
	}
	for _, k := range ks {
		c := k.corners()
		tip := c[2]
		if !(tip[0] > 0 && tip[0] < 6 && math.Abs(tip[1]) < 0.75) {
			t.Errorf("a spike's tip %v is not inside", tip)
		}
		if math.Abs(math.Hypot(c[1][0]-c[0][0], c[1][1]-c[0][1])-SpikeBase) > 1e-9 {
			t.Error("a spike's base is the wrong size")
		}
		if near(k.base[0], 0) {
			t.Error("a spike is on the creature's end")
		}
	}
	circle := Shape{Form: Circle, Radius: 1.5}
	if n := len(circle.spikes()); n != 13 {
		t.Errorf("a circle of radius 1.5 has %d spikes, want 13", n)
	}
	for _, k := range circle.spikes() {
		tip := k.corners()[2]
		if r := math.Hypot(tip[0], tip[1]); math.Abs(r-(1.5-SpikeLength)) > 1e-9 {
			t.Errorf("a circle's spike reaches %v from the middle", r)
		}
	}
}

// Outlines are offset along each side, with square corners.
func TestOffset(t *testing.T) {
	sq := []pt{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	got := offset(sq, 0.1)
	want := []pt{{-0.1, -0.1}, {1.1, -0.1}, {1.1, 1.1}, {-0.1, 1.1}}
	for i := range want {
		if math.Hypot(got[i][0]-want[i][0], got[i][1]-want[i][1]) > 1e-9 {
			t.Fatalf("offset gives %v, want %v", got, want)
		}
	}
	// A circle's outline is smooth: short pieces.
	c := Shape{Form: Circle, Radius: 1.5}
	if o := c.outline(); len(o) < 90 {
		t.Errorf("a circle of radius 1.5 has only %d corners", len(o))
	}
}

// Nothing is planned when nothing shows.
func TestNothingToDraw(t *testing.T) {
	if p := plan([]Telegraph{{Start: 5, WindUp: 1}}, 1); p != nil {
		t.Errorf("before the wind-up: %d passes", len(p))
	}
}

// The wash has stripes, the enemy's mark (skill-shot rule 5): a point on
// one is a stronger ember than a point beside it, and the stripes are cut
// to the shape.
func TestTheWashHasStripes(t *testing.T) {
	circle := Telegraph{Shape: Shape{Form: Circle, Radius: 3}, Start: 0, WindUp: 1}
	// Along the slant, a stripe's middle and the middle of the gap after
	// it, away from the middle and its leading edge.
	u := 2*StripeEvery + StripeWidth/2
	on := pt{u / math.Sqrt2, u / math.Sqrt2}
	u += StripeEvery / 2
	off := pt{u / math.Sqrt2, u / math.Sqrt2}
	if !striped(on) || striped(off) {
		t.Fatalf("on %v off %v", striped(on), striped(off))
	}
	a, b := render([]Telegraph{circle}, 0.01, on, sand), render([]Telegraph{circle}, 0.01, off, sand)
	if samePixel(a, b) || !samePixel(a, expect(sand, mix(Ember, Ember, 0, stripeShare))) {
		t.Errorf("a stripe is %v, the gap %v", a, b)
	}
	for _, st := range stripes(circle.outline()) {
		for _, p := range st {
			if math.Hypot(p[0], p[1]) > 3+1e-9 {
				t.Fatalf("a stripe reaches %v, outside the circle", p)
			}
		}
	}
	if got := render([]Telegraph{circle}, 0.01, pt{3.3, 0.5}, sand); !samePixel(got, sand) {
		t.Errorf("a stripe shows outside the shape: %v", got)
	}
}

// A fan fills from its point outward and is safe behind it; a ring fills
// from its inside edge outward and is safe in its middle (#325).
func TestAFanAndARing(t *testing.T) {
	fan := Telegraph{Shape: Shape{Form: Sector, Radius: 4, Arc: math.Pi / 2}, Start: 0, WindUp: 1}
	if !fan.Contains(3, 0.5) || fan.Contains(-1, 0) || fan.Contains(2, 2.5) {
		t.Error("the fan covers the wrong ground")
	}
	filled := func(p pt) pixel { return expect(sand, washAt(p, false), mix(Ember, Ember, 0, fillShare)) }
	if p := (pt{1, 0.1}); !samePixel(render([]Telegraph{fan}, 0.5, p, sand), filled(p)) {
		t.Error("the fan's half fill is not at its point")
	}
	if p := (pt{3, 0.1}); samePixel(render([]Telegraph{fan}, 0.5, p, sand), filled(p)) {
		t.Error("the fan's fill reached its arc at half")
	}
	if got := render([]Telegraph{fan}, 0.5, pt{-1, 0}, sand); !samePixel(got, sand) {
		t.Errorf("behind the fan is %v", got)
	}
	ring := Telegraph{Shape: Shape{Form: Ring, Radius: 4, Inner: 2}, Start: 0, WindUp: 1}
	if got := render([]Telegraph{ring}, 0.5, pt{0.5, 0.5}, sand); !samePixel(got, sand) {
		t.Errorf("the ring's middle is %v", got)
	}
	if p := (pt{0, 2.5}); !samePixel(render([]Telegraph{ring}, 0.5, p, sand), filled(p)) {
		t.Error("the ring's fill does not start at its inside edge")
	}
	if p := (pt{0, 3.6}); samePixel(render([]Telegraph{ring}, 0.5, p, sand), filled(p)) {
		t.Error("the ring's fill reached its outside at half")
	}
	// Both edges are lined: the ember line just inside each.
	line := expect(sand, mix(Ember, Ember, 0, edgeShare))
	for _, r := range []float64{2 - 0.02, 4 + 0.02} {
		p := pt{r * math.Cos(0.3), r * math.Sin(0.3)}
		if got := render([]Telegraph{ring}, 0.5, p, sand); !samePixel(got, line) {
			t.Errorf("the ring's edge at %v is %v", p, got)
		}
	}
	for _, k := range ring.spikes() {
		tip := k.corners()[2]
		if r := math.Hypot(tip[0], tip[1]); r < 2 || r > 4 {
			t.Errorf("a ring's spike points out of it, to %v", r)
		}
	}
	for _, k := range fan.spikes() {
		tip := k.corners()[2]
		if !fan.Contains(tip[0], tip[1]) {
			t.Errorf("a fan's spike points out of it, to %v", tip)
		}
	}
}

// Every pass is a flush to the graphics card, and flushes are what a fight
// costs there (docs/skills.md, "What effects cost"). Many telegraphs share
// the passes of one.
func TestManyTelegraphsTakeNoMorePasses(t *testing.T) {
	const most = 8
	var ts []Telegraph
	for i := range 12 {
		ts = append(ts,
			Telegraph{Shape: Shape{Form: Circle, At: [3]float32{float32(i), 0, 0}, Radius: 2.5}, WindUp: 1},
			Telegraph{Shape: Shape{Form: Rect, At: [3]float32{float32(i), 0, 5}, Length: 14, Width: 2}, WindUp: 1})
	}
	for _, now := range []float64{0.3, 0.6, 0.95} {
		one, many := len(plan(ts[:1], now)), len(plan(ts, now))
		if one == 0 || many != one || many > most {
			t.Errorf("at %g s: %d passes for one telegraph, %d for %d; want the same, at most %d", now, one, many, len(ts), most)
		}
	}
}
