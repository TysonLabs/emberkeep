package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestAnArrivalFadesFromBlackOnceTheWorldIsDrawn(t *testing.T) {
	var a arrival
	if a.cover() != 0 {
		t.Fatal("black before any arrival")
	}
	a.begin()
	// Black while the world comes in, however long it takes up to the cap.
	for i := 0; i < 60; i++ {
		a.pass(1.0/60, false)
	}
	if a.cover() != 1 {
		t.Fatalf("not black while the world comes in: %v", a.cover())
	}
	// Drawn: it fades over 300 ms.
	a.pass(1.0/60, true)
	if c := a.cover(); c != 1 {
		t.Errorf("the fade began at %v, want 1", c)
	}
	a.pass(0.15, true)
	if c := a.cover(); math.Abs(c-0.5) > 1e-9 {
		t.Errorf("half way through the fade the cover is %v", c)
	}
	a.pass(0.15, true)
	if a.cover() != 0 {
		t.Errorf("the fade did not end at 300 ms: %v", a.cover())
	}
}

func TestASlowWorldFadesInAfterTheWait(t *testing.T) {
	var a arrival
	a.begin()
	for w := 0.0; w < arrivalWait+0.1; w += 0.1 {
		a.pass(0.1, false)
	}
	if a.dark || a.cover() >= 1 {
		t.Errorf("still black after %v s", arrivalWait)
	}
}

func TestEveryArrivalBeginsBlack(t *testing.T) {
	for _, to := range []int{proto.Grounds, proto.Land} {
		g := fighter()
		if !g.enters(proto.Entered{World: to, At: [3]float64{1, 2, 3}, Chunks: 3}) {
			t.Fatalf("world %d was not entered", to)
		}
		if g.coming.cover() != 1 {
			t.Errorf("arriving in world %d does not begin black", to)
		}
	}
}
