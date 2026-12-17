package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func TestTheWaveDots(t *testing.T) {
	w := waveTrack{total: 3, cleared: 1}
	d := w.dots(false)
	if len(d) != 3 {
		t.Fatalf("%d dots for 3 waves", len(d))
	}
	want := []dotLook{{ui.Gold, ui.Ground, 1}, {waveDark, ui.Text, 1}, {waveDark, ui.TextDim, 1}}
	for i := range want {
		if d[i] != want[i] {
			t.Errorf("dot %d is %+v, want %+v", i, d[i], want[i])
		}
	}
	// The stretch wave adds a fourth dot.
	if n := len((waveTrack{total: 4}).dots(false)); n != 4 {
		t.Errorf("%d dots with the stretch wave", n)
	}
	// No waves, no dots: nothing shows outside a mode with waves.
	if n := len((waveTrack{}).dots(false)); n != 0 {
		t.Errorf("%d dots with no waves", n)
	}
}

func TestAClearedWaveDotPops(t *testing.T) {
	sp := &sparring{waves: waveTrack{total: 3, cleared: 1}}
	sp.waves.clear()
	if sp.waves.cleared != 2 || sp.waves.dots(false)[1].fill != ui.Gold {
		t.Fatalf("clearing gave %+v", sp.waves)
	}
	if s := sp.waves.dots(false)[1].scale; s != 1 {
		t.Errorf("at the start of the pop the dot is %v", s)
	}
	sp.pass(wavePop / 2)
	if s := sp.waves.dots(false)[1].scale; s < 1.249 || s > 1.251 {
		t.Errorf("half way through the pop the dot is %v, want 1.25", s)
	}
	if s := sp.waves.dots(true)[1].scale; s != 1 {
		t.Errorf("with reduced motion the dot grows to %v", s)
	}
	sp.pass(wavePop)
	if s := sp.waves.dots(false)[1].scale; s != 1 {
		t.Errorf("after the pop the dot is %v", s)
	}
	// Past the last wave nothing more is cleared.
	sp.waves.clear()
	sp.waves.clear()
	if sp.waves.cleared != 3 {
		t.Errorf("%d of 3 waves cleared", sp.waves.cleared)
	}
	var none *sparring
	none.pass(1) // outside Sparring there is nothing to pass
}

func TestTheCleanDodgeCounterPops(t *testing.T) {
	sp := &sparring{}
	if g, gold := sp.dodges.look(false); g != 0 || gold {
		t.Errorf("before a dodge: %v %v", g, gold)
	}
	sp.dodges.add()
	if sp.dodges.n != 1 {
		t.Errorf("the count is %d", sp.dodges.n)
	}
	// Grown and gold, held for 250 ms.
	for _, at := range []float64{0, 0.1, 0.24} {
		s := *sp
		s.pass(at)
		if g, gold := s.dodges.look(false); g != 1 || !gold {
			t.Errorf("%v s after: %v %v", at, g, gold)
		}
	}
	// Then it eases back over 150 ms.
	s := *sp
	s.pass(tallyHold + tallyEase/2)
	if g, gold := s.dodges.look(false); g <= 0 || g >= 1 || !gold {
		t.Errorf("half way back: %v %v", g, gold)
	}
	s.pass(tallyEase)
	if g, gold := s.dodges.look(false); g != 0 || gold {
		t.Errorf("after: %v %v", g, gold)
	}
	// With reduced motion it does not grow; the count is gold for 400 ms.
	s = *sp
	s.pass(0.39)
	if g, gold := s.dodges.look(true); g != 0 || !gold {
		t.Errorf("reduced motion, 0.39 s: %v %v", g, gold)
	}
	s.pass(0.02)
	if _, gold := s.dodges.look(true); gold {
		t.Error("reduced motion: still gold after 400 ms")
	}
}

func TestTheCleanDodgeCountGrowsWithItsPill(t *testing.T) {
	// 28 px at rest and 33 px fully grown (design answer on #162).
	for _, c := range []struct {
		grown float32
		want  ui.Size
	}{{0, 28}, {1, 33}, {0.4, 30}} {
		if got := tallySize(c.grown); got != c.want {
			t.Errorf("grown %v: the count is %v px, want %v", c.grown, got, c.want)
		}
	}
	// With reduced motion the pill does not grow, so neither does the count.
	sp := &sparring{}
	sp.dodges.add()
	if g, _ := sp.dodges.look(true); tallySize(g) != ui.TallyCount {
		t.Errorf("reduced motion: the count is %v px", tallySize(g))
	}
}
