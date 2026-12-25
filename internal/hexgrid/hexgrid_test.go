package hexgrid

import (
	"math"
	"testing"
)

func grid(t *testing.T, acres float64) Grid {
	t.Helper()
	g, ok := ForAcres(acres, 256, 256)
	if !ok {
		t.Fatalf("ForAcres(%v) failed", acres)
	}
	return g
}

func TestSizes(t *testing.T) {
	for _, tc := range []struct{ acres, across float64 }{{1, 136.7}, {2, 193.4}, {5, 305.7}, {10, 432.3}} {
		g := grid(t, tc.acres)
		if math.Abs(g.Across()-tc.across) > 0.1 {
			t.Errorf("%v acres is %v blocks across, want %v", tc.acres, g.Across(), tc.across)
		}
		if math.Abs(g.Acres()-tc.acres) > 1e-9 {
			t.Errorf("a grid for %v acres reports %v", tc.acres, g.Acres())
		}
	}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, ok := ForAcres(bad, 0, 0); ok {
			t.Errorf("ForAcres(%v) succeeded", bad)
		}
	}
	if _, ok := ForAcres(2, math.NaN(), 0); ok {
		t.Error("ForAcres succeeded with a middle that is not a number")
	}
	if _, ok := ForAcres(2, 0, math.Inf(-1)); ok {
		t.Error("ForAcres succeeded with a middle that is not finite")
	}
}

func TestAtAndCentreAgree(t *testing.T) {
	g := grid(t, 2)
	for q := -4; q <= 4; q++ {
		for r := -4; r <= 4; r++ {
			h := Hex{q, r}
			x, z := g.Centre(h)
			if got := g.At(x, z); got != h {
				t.Fatalf("the middle of %v is in %v", h, got)
			}
			// Every point most of the way to each corner and each side is
			// still inside.
			for i, c := range g.Corners(h) {
				px, pz := x+(c[0]-x)*0.97, z+(c[1]-z)*0.97
				if got := g.At(px, pz); got != h {
					t.Fatalf("a point near corner %d of %v is in %v", i, h, got)
				}
				n := g.Corners(h)[(i+1)%6]
				mx, mz := (c[0]+n[0])/2, (c[1]+n[1])/2
				if got := g.At(x+(mx-x)*0.99, z+(mz-z)*0.99); got != h {
					t.Fatalf("a point just inside side %d of %v is in %v", i, h, got)
				}
				// Just outside the same side is the neighbour across it.
				out := g.At(x+(mx-x)*1.01, z+(mz-z)*1.01)
				if out == h || out.Q-h.Q < -1 || out.Q-h.Q > 1 || out.R-h.R < -1 || out.R-h.R > 1 {
					t.Fatalf("a point just outside side %d of %v is in %v", i, h, out)
				}
			}
		}
	}
}

func TestEveryPointIsInTheNearestHexagon(t *testing.T) {
	g := grid(t, 2)
	for x := -300.0; x < 800; x += 1.3 {
		for z := -300.0; z < 800; z += 1.1 {
			h := g.At(x, z)
			cx, cz := g.Centre(h)
			own := math.Hypot(x-cx, z-cz)
			for _, n := range h.Neighbours() {
				nx, nz := g.Centre(n)
				if d := math.Hypot(x-nx, z-nz); d < own-1e-6 {
					t.Fatalf("(%v, %v) is in %v, but %v is nearer", x, z, h, n)
				}
			}
			if own > g.Side+1e-6 {
				t.Fatalf("(%v, %v) is %v from the middle of its hexagon, more than a side", x, z, own)
			}
		}
	}
}

func TestNeighboursAreOneAcrossAway(t *testing.T) {
	g := grid(t, 5)
	h := Hex{2, -1}
	x, z := g.Centre(h)
	seen := map[Hex]bool{}
	for _, n := range h.Neighbours() {
		nx, nz := g.Centre(n)
		if d := math.Hypot(nx-x, nz-z); math.Abs(d-g.Across()) > 1e-6 {
			t.Errorf("%v is %v from %v, want %v", n, d, h, g.Across())
		}
		seen[n] = true
	}
	if len(seen) != 6 || seen[h] {
		t.Errorf("neighbours of %v are %v", h, h.Neighbours())
	}
}

func TestRing(t *testing.T) {
	for h, want := range map[Hex]int{{0, 0}: 0, {1, 0}: 1, {0, -1}: 1, {1, -1}: 1, {-1, 1}: 1, {2, -1}: 2, {-2, 0}: 2, {3, -3}: 3, {-1, -2}: 3} {
		if got := h.Ring(); got != want {
			t.Errorf("%v is in ring %d, want %d", h, got, want)
		}
	}
}

func TestPlaceWindsOutwardsWithoutGapsOrRepeats(t *testing.T) {
	if Old.Place(0) != (Hex{}) || Old.Place(-3) != (Hex{}) {
		t.Fatal("the first place is not the heart")
	}
	// The order is fixed, because a saved world depends on it: the plots
	// start in the ring past the Heart, and each ring starts straight
	// south of the heart (towards +Z), where the Keep's gate faces, and
	// goes round towards the west.
	k := Old.HeartRings() + 1
	for n, want := range map[int]Hex{1: {0, k}, 2: {-1, k}, 3: {-2, k}, 6 * k: {1, k - 1}, 6*k + 1: {0, k + 1}, 6*k + 2: {-1, k + 1}, 12*k + 6: {1, k}, 12*k + 7: {0, k + 2}} {
		if got := Old.Place(n); got != want {
			t.Errorf("place %d is %v, want %v", n, got, want)
		}
	}
	// The Heart is the middle and its rings.
	placed := map[Hex]int{}
	for q := -Old.HeartRings(); q <= Old.HeartRings(); q++ {
		for r := -Old.HeartRings(); r <= Old.HeartRings(); r++ {
			if h := (Hex{q, r}); h.Ring() <= Old.HeartRings() {
				placed[h] = 0
			}
		}
	}
	last := Hex{}
	plots := 3*(Old.HeartRings()+6)*(Old.HeartRings()+7) - (Old.HeartHexes() - 1) // six rings past the Heart, whole
	for n := 1; n <= plots; n++ {
		h := Old.Place(n)
		if at, taken := placed[h]; taken {
			t.Fatalf("place %d is %v, which place %d (or the Heart) already has", n, h, at)
		}
		// Rings fill in order: ring k holds places 3k(k-1)+1 to 3k(k+1),
		// counted with the Heart's hexagons.
		ring, m := h.Ring(), n+Old.HeartHexes()-1
		if ring <= Old.HeartRings() || m <= 3*(ring-1)*ring || m > 3*ring*(ring+1) {
			t.Fatalf("place %d is %v, in ring %d", n, h, ring)
		}
		// Every new hexagon touches one placed before it or the Heart, so
		// a road can always reach it; and but for the first of a ring it
		// touches the one placed just before it.
		touches, touchesLast := false, false
		for _, nb := range h.Neighbours() {
			if _, ok := placed[nb]; ok {
				touches = true
			}
			touchesLast = touchesLast || nb == last
		}
		if !touches {
			t.Fatalf("place %d is %v, which touches nothing placed before it", n, h)
		}
		if first := 3*(ring-1)*ring + 1; m != first && !touchesLast {
			t.Fatalf("place %d is %v, which does not touch place %d at %v", n, h, n-1, last)
		}
		placed[h] = n
		last = h
	}
	if len(placed) != Old.HeartHexes()+plots {
		t.Fatalf("%d hexagons placed, want %d", len(placed), Old.HeartHexes()+plots)
	}
}

func TestTheHeartIsItsRingsOfHexagons(t *testing.T) {
	if Old.HeartHexes() != 1+3*Old.HeartRings()*(Old.HeartRings()+1) {
		t.Fatalf("the Heart has %d hexagons for %d rings", Old.HeartHexes(), Old.HeartRings())
	}
	in := 0
	for q := -Old.HeartRings() - 3; q <= Old.HeartRings()+3; q++ {
		for r := -Old.HeartRings() - 3; r <= Old.HeartRings()+3; r++ {
			h := Hex{q, r}
			if Old.InHeart(h) != (h.Ring() <= Old.HeartRings()) {
				t.Fatalf("%v in the Heart is %v", h, Old.InHeart(h))
			}
			if Old.InHeart(h) {
				in++
				if Old.Index(h) != 0 {
					t.Fatalf("Old.Index(%v) = %d, but it is the Heart's", h, Old.Index(h))
				}
			}
		}
	}
	if in != Old.HeartHexes() {
		t.Fatalf("%d hexagons are in the Heart, want %d", in, Old.HeartHexes())
	}
	seen := map[Hex]bool{}
	for i, h := range Old.Heart() {
		if !Old.InHeart(h) || seen[h] || i > 0 && h.Ring() < Old.Heart()[i-1].Ring() {
			t.Fatalf("Old.Heart()[%d] is %v", i, h)
		}
		seen[h] = true
	}
	if len(seen) != Old.HeartHexes() || Old.Heart()[0] != (Hex{}) {
		t.Fatalf("Old.Heart() has %d hexagons, want %d from the middle", len(seen), Old.HeartHexes())
	}
}

func TestIndexUndoesPlace(t *testing.T) {
	for n := 0; n <= 3*(Old.HeartRings()+7)*(Old.HeartRings()+8)-(Old.HeartHexes()-1); n++ { // seven rings past the Heart
		if got := Old.Index(Old.Place(n)); got != n {
			t.Fatalf("Old.Index(Old.Place(%d)) = %d", n, got)
		}
	}
	for q := -6; q <= 6; q++ {
		for r := -6; r <= 6; r++ {
			if h := (Hex{q, r}); !Old.InHeart(h) && Old.Place(Old.Index(h)) != h {
				t.Fatalf("Old.Place(Old.Index(%v)) = %v", h, Old.Place(Old.Index(h)))
			}
		}
	}
}

func TestOutside(t *testing.T) {
	g := grid(t, 5)
	h := Hex{1, -2}
	cx, cz := g.Centre(h)
	half := g.Across() / 2
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if got := g.Outside(h, cx, cz); !near(got, -half) {
		t.Errorf("at the middle Outside = %v, want %v", got, -half)
	}
	// Straight out through the middle of each side, the number is the
	// distance past the side.
	for i, c := range g.Corners(h) {
		n := g.Corners(h)[(i+1)%6]
		mx, mz := (c[0]+n[0])/2-cx, (c[1]+n[1])/2-cz
		for _, past := range []float64{-30, 0, 12.5, 200} {
			k := (half + past) / half
			if got := g.Outside(h, cx+mx*k, cz+mz*k); !near(got, past) {
				t.Errorf("side %d, %v past it: Outside = %v", i, past, got)
			}
		}
		// A corner is on the edge.
		if got := g.Outside(h, c[0], c[1]); !near(got, 0) {
			t.Errorf("corner %d: Outside = %v, want 0", i, got)
		}
	}
	// It agrees with At about which side of the border a point is on, and
	// outside it is never more than the true distance to the hexagon.
	for x := cx - 400; x < cx+400; x += 3.7 {
		for z := cz - 400; z < cz+400; z += 4.3 {
			out := g.Outside(h, x, z)
			if in := g.At(x, z) == h; in != (out < 0) && math.Abs(out) > 1e-6 {
				t.Fatalf("(%v, %v): Outside = %v, but At says inside is %v", x, z, out, in)
			}
			if out > 0 {
				// The nearest corner or side middle is no nearer than that.
				for _, c := range g.Corners(h) {
					if d := math.Hypot(x-c[0], z-c[1]); d < out-1e-6 {
						t.Fatalf("(%v, %v): Outside = %v, but a corner is %v away", x, z, out, d)
					}
				}
			}
		}
	}
}
