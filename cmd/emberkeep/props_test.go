package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// No cairn stands on the stones of a hearth, which are a seat, and the
// ground beside it keeps what it had.
func TestNoPropStandsOnAHearth(t *testing.T) {
	w := new(world.World)
	const x0, z0, y, side = 900, 900, 40, 40
	for x := x0; x < x0+side; x++ {
		for z := z0; z < z0+side; z++ {
			w.Set(x, y, z, world.Stone)
		}
	}
	p := newProps(w)
	count := func(on bool) (n int) {
		for x := x0; x < x0+side; x++ {
			for z := z0; z < z0+side; z++ {
				if _, kind := p.at(x, z); kind != nil && (x < x0+side/2) == on {
					n++
				}
			}
		}
		return n
	}
	was, beside := count(true), count(false)
	if was == 0 || beside == 0 {
		t.Fatalf("%d and %d cairns on bare stone: this test shows nothing", was, beside)
	}
	p.hearth = func(x, _ int) bool { return x < x0+side/2 }
	if n := count(true); n != 0 {
		t.Errorf("%d props stand on the hearth", n)
	}
	if n := count(false); n != beside {
		t.Errorf("%d props beside the hearth, want the %d there were", n, beside)
	}
}
