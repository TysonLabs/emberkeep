package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The beat goes round every two seconds, and a press counts as on it from a
// little before to a little after the square meets the feet.
func TestDrumBeat(t *testing.T) {
	for now, want := range map[float64]float64{1.5: 0, 3.5: 0, 101.4: -0.1, 0: 0.5, 1: -0.5, 7.7: 0.2} {
		if got := DrumOff(now); math.Abs(got-want) > 1e-9 {
			t.Errorf("at %v it is %v off, want %v", now, got, want)
		}
	}
	w := Of(progress.WarDrum)
	o, ok := Own[OnBeat](&w.Basic)
	if !ok || !o.Hits(1.5-o.Early+0.01) || !o.Hits(1.5+o.Late-0.01) || o.Hits(1.5-o.Early-0.01) || o.Hits(1.5+o.Late+0.01) {
		t.Fatalf("the beat of a Boom is %+v", o)
	}
	big := o.Bigger(&w.Basic)
	if big.Fan.Reach != o.Reach || w.Basic.Fan.Reach == o.Reach || big.Harm != o.Harm || w.Basic.Harm == o.Harm {
		t.Errorf("the big one does %d, the plain one %d", big.Harm, w.Basic.Harm)
	}
}

// A drum roll takes its beat off every wait but its own, and Louder,
// Louder! takes more.
func TestDrumHurry(t *testing.T) {
	w := Of(progress.WarDrum)
	f := Fighter{weapon: w, waits: make([]float64, len(w.Skills))}
	for i := range w.Skills {
		f.waits[i] = 5
	}
	f.waits[0] = 0.1
	give := DrumGives(0, 0)
	f.Hurry(give)
	for i, left := range f.waits {
		want := 5 - give
		switch i {
		case 0:
			want = 0
		case 2:
			want = 5
		}
		if math.Abs(left-want) > 1e-9 {
			t.Errorf("%s waits %v, want %v", w.Skills[i].Name, left, want)
		}
	}
	if loud := DrumGives(2, 1); give <= 0 || loud <= give {
		t.Errorf("a beat gives %v, a loud one %v", give, loud)
	}
}
