package quest

import "testing"

// A step with dodges counts them and nothing else, and once the answer was
// shown calming its foes will do.
func TestAStepOfDodges(t *testing.T) {
	s := &Step{ID: "roll", Kind: KindDefeat, Defeat: &Defeat{Dodges: 2, Foes: []Foe{{Kind: "sproutling", Count: 1}}}}
	e := Entry{ID: "q", Step: "roll"}
	if s.Of() != 2 {
		t.Errorf("it counts to %d", s.Of())
	}
	if _, out := s.Do(e, Did{What: DidCalm}, false); out != Nothing {
		t.Errorf("a calmed foe gives %v", out)
	}
	n, out := s.Do(e, Did{What: DidDodge}, false)
	if out != Counted || n.Count != 1 {
		t.Errorf("the first dodge gives %v and %d", out, n.Count)
	}
	if _, out = s.Do(n, Did{What: DidDodge}, false); out != StepDone {
		t.Errorf("the second dodge gives %v", out)
	}
}
