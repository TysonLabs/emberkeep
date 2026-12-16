package main

import "testing"

func TestABlowsFillIsBrightAtTheHitThenEasesBack(t *testing.T) {
	const hit = 0.3
	for _, c := range []struct {
		since, want float64
	}{
		{0, blowFill}, {hit - 0.01, blowFill},
		{hit, hitFill}, {hit + hitGlow - 0.001, hitFill},
		{hit + hitGlow + hitFade/2, (hitFill + blowFill) / 2},
		{hit + hitGlow + hitFade, blowFill}, {hit + 1, blowFill},
	} {
		if got := fillShare(c.since, hit); !near(got, c.want, 1e-9) {
			t.Errorf("at %v s the fill is %v, want %v", c.since, got, c.want)
		}
	}
}

func TestOwnShapesAreGoldNotRed(t *testing.T) {
	for _, share := range []float64{aimFill, blowFill, hitFill} {
		c := withShare(friendly, share)
		if c.R != 0xD9 || c.G != 0xA4 || c.B != 0x41 {
			t.Errorf("a friendly shape is %v, want the kit's gold", c)
		}
	}
	if withShare(friendly, aimFill).A >= withShare(friendly, blowFill).A {
		t.Error("an aim is as strong as a blow")
	}
}

func TestTheEdgeRunsRoundTheBorderOnly(t *testing.T) {
	// A 2 by 2 block of squares and one more beside it: the block has 8
	// sides on its border, and the square beside it adds 3 and covers 1.
	s := &groundShape{side: 0.5, squares: [][3]float32{
		{0, 1, 0}, {0.5, 1, 0}, {0, 1, 0.5}, {0.5, 1, 0.5}, {1, 1, 0},
	}}
	es := s.edges()
	if len(es) != 10 {
		t.Fatalf("%d sides are on the border, want 10", len(es))
	}
	for _, e := range es {
		if e.y != 1 {
			t.Errorf("an edge is at height %v, want the square's, 1", e.y)
		}
		// The pale line is inside the square, the dark line outside it.
		in, out := e.inner, e.outer
		if in[0] < -1e-6 || in[1] < -1e-6 || in[2] > 1.5+1e-6 || in[3] > 1+1e-6 {
			t.Errorf("a pale line %v is outside the shape", in)
		}
		if (in[2]-in[0])*(in[3]-in[1]) <= 0 || (out[2]-out[0])*(out[3]-out[1]) <= 0 {
			t.Errorf("an edge has no area: %v %v", in, out)
		}
	}
	// A lone square: four sides, each dark line running on at both ends.
	lone := (&groundShape{side: 0.5, squares: [][3]float32{{0, 0, 0}}}).edges()
	if len(lone) != 4 {
		t.Fatalf("a lone square has %d border sides", len(lone))
	}
	for _, e := range lone {
		long := max(e.outer[2]-e.outer[0], e.outer[3]-e.outer[1])
		if !near(float64(long), 0.5+2*edgeWidth, 1e-6) {
			t.Errorf("a dark line is %v long, want the side and both corners, %v", long, 0.5+2*edgeWidth)
		}
	}
}
