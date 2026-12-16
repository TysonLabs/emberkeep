package impact

import "testing"

func TestABlowsFillIsBrightAtTheHitThenEasesBack(t *testing.T) {
	const hit = 0.3
	for _, c := range []struct {
		since, want float64
	}{
		{0, BlowFill}, {hit - 0.01, BlowFill},
		{hit, HitFill}, {hit + HitGlow - 0.001, HitFill},
		{hit + HitGlow + HitFade/2, (HitFill + BlowFill) / 2},
		{hit + HitGlow + HitFade, BlowFill}, {hit + 1, BlowFill},
	} {
		if got := FillShare(c.since, hit); !near(got, c.want, 1e-9) {
			t.Errorf("at %v s the fill is %v, want %v", c.since, got, c.want)
		}
	}
}

func TestThePaleLineFlashesWideOnReleaseThenEasesBack(t *testing.T) {
	if ReleaseLine != 0.06 || !near(ReleaseHold, 0.08, 1e-12) || !near(ReleaseFade, 0.12, 1e-12) {
		t.Fatalf("the flash is %v wide for %v s, fading %v s; want 0.06, 0.08 and 0.12", ReleaseLine, ReleaseHold, ReleaseFade)
	}
	for _, c := range []struct {
		since float64
		want  float32
	}{
		{-0.01, EdgeWidth}, {0, ReleaseLine}, {ReleaseHold - 0.001, ReleaseLine},
		{ReleaseHold + ReleaseFade/2, (ReleaseLine + EdgeWidth) / 2},
		{ReleaseHold + ReleaseFade, EdgeWidth}, {1, EdgeWidth},
	} {
		if got := PaleWidth(c.since); !near(float64(got), float64(c.want), 1e-6) {
			t.Errorf("at %v s the pale line is %v wide, want %v", c.since, got, c.want)
		}
	}
}

func TestAWidePaleLineStaysInsideAndTheDarkLineKeepsItsWidth(t *testing.T) {
	sq := [][3]float32{{0, 0, 0}}
	normal := (&Shape{Side: 0.5, Squares: sq}).Edges()
	wide := (&Shape{Side: 0.5, Squares: sq, Pale: 0.06}).Edges()
	for i := range wide {
		in, out := wide[i].Inner, wide[i].Outer
		if w := min(in[2]-in[0], in[3]-in[1]); !near(float64(w), 0.06, 1e-6) {
			t.Errorf("a wide pale line is %v across, want 0.06", w)
		}
		if in[0] < 0 || in[1] < 0 || in[2] > 0.5 || in[3] > 0.5 {
			t.Errorf("a wide pale line %v is outside the square", in)
		}
		if out != normal[i].Outer {
			t.Errorf("the dark line moved: %v, was %v", out, normal[i].Outer)
		}
		if w := min(normal[i].Inner[2]-normal[i].Inner[0], normal[i].Inner[3]-normal[i].Inner[1]); !near(float64(w), EdgeWidth, 1e-6) {
			t.Errorf("a normal pale line is %v across, want %v", w, EdgeWidth)
		}
	}
}

func TestOwnShapesAreGoldNotRed(t *testing.T) {
	for _, share := range []float64{AimFill, BlowFill, HitFill} {
		c := WithShare(Friendly, share)
		if c.R != 0xD9 || c.G != 0xA4 || c.B != 0x41 {
			t.Errorf("a Friendly shape is %v, want the kit's gold", c)
		}
	}
	if WithShare(Friendly, AimFill).A >= WithShare(Friendly, BlowFill).A {
		t.Error("an aim is as strong as a blow")
	}
}

func TestTheEdgeRunsRoundTheBorderOnly(t *testing.T) {
	// A 2 by 2 block of squares and one more beside it: the block has 8
	// sides on its border, and the square beside it adds 3 and covers 1.
	s := &Shape{Side: 0.5, Squares: [][3]float32{
		{0, 1, 0}, {0.5, 1, 0}, {0, 1, 0.5}, {0.5, 1, 0.5}, {1, 1, 0},
	}}
	es := s.Edges()
	if len(es) != 10 {
		t.Fatalf("%d sides are on the border, want 10", len(es))
	}
	for _, e := range es {
		if e.Y != 1 {
			t.Errorf("an edge is at height %v, want the square's, 1", e.Y)
		}
		// The pale line is inside the square, the dark line outside it.
		in, out := e.Inner, e.Outer
		if in[0] < -1e-6 || in[1] < -1e-6 || in[2] > 1.5+1e-6 || in[3] > 1+1e-6 {
			t.Errorf("a pale line %v is outside the shape", in)
		}
		if (in[2]-in[0])*(in[3]-in[1]) <= 0 || (out[2]-out[0])*(out[3]-out[1]) <= 0 {
			t.Errorf("an edge has no area: %v %v", in, out)
		}
	}
	// A lone square: four sides, each dark line running on at both ends.
	lone := (&Shape{Side: 0.5, Squares: [][3]float32{{0, 0, 0}}}).Edges()
	if len(lone) != 4 {
		t.Fatalf("a lone square has %d border sides", len(lone))
	}
	for _, e := range lone {
		long := max(e.Outer[2]-e.Outer[0], e.Outer[3]-e.Outer[1])
		if !near(float64(long), 0.5+2*EdgeWidth, 1e-6) {
			t.Errorf("a dark line is %v long, want the side and both corners, %v", long, 0.5+2*EdgeWidth)
		}
	}
}
