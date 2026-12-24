package combat

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The axe has its five skills at their levels, four pairs of Twists and a
// mastery, all of them built.
func TestTheGreatAxeIsWhole(t *testing.T) {
	w := Of(progress.GreatAxe)
	if w.Kind != progress.GreatAxe || len(w.Skills) != 5 || len(w.Steps) != 1 {
		t.Fatalf("it has %d skills and %d more sweeps", len(w.Skills), len(w.Steps))
	}
	for i, id := range []string{"big_chop", "second_helping", "hook_and_haul", "round_and_round", "ground_breaker"} {
		if s := w.Skills[i]; s.ID != id || s.Level != []int{1, 2, 4, 6, 8}[i] {
			t.Errorf("skill %d is %s at level %d, want %s", i+1, s.ID, s.Level, id)
		}
	}
	for at := range progress.TwistMastery + 1 {
		for _, tw := range w.Choices(at) {
			if !tw.Built {
				t.Errorf("%s is not built", tw.ID)
			}
		}
	}
}

func TestGreatAxePartsAreChecked(t *testing.T) {
	for _, c := range []struct {
		name, part string
		ok         bool
	}{
		{"axe_ground", `{"prongs":1}`, true},
		{"axe_ground", `{"prongs":3,"apart_deg":28}`, true},
		{"axe_ground", `{"prongs":1,"back_after_s":0.6,"back_harm":5,"back_to_blocks":2}`, true},
		{"axe_ground", `{"prongs":2,"apart_deg":28}`, false},
		{"axe_ground", `{"prongs":3}`, false},
		{"axe_ground", `{"prongs":1,"apart_deg":28}`, false},
		{"axe_ground", `{"prongs":1,"back_harm":5}`, false},
		{"axe_ground", `{"prongs":1,"back_after_s":0.6,"back_to_blocks":2}`, false},
		{"axe_bites", `{"heal":8}`, true},
		{"axe_bites", `{"heal":0}`, false},
		{"axe_bites", `{"heal":8,"share":0.5}`, false},
		{"axe_bites", `{"heal":8,"again_from":3}`, false},
		{"axe_bites", `{"heal":8,"again_from":3,"again_in_s":9}`, false},
		{"axe_hook", `{}`, true},
		{"axe_hook", `{"reel":true}`, true},
		{"axe_hook", `{"behind_blocks":3,"land_blocks":2,"land_harm":4}`, true},
		{"axe_hook", `{"behind_blocks":3,"land_blocks":2,"land_harm":4,"reel":true}`, false},
		{"axe_hook", `{"behind_blocks":3,"land_blocks":2}`, false},
		{"axe_hook", `{"land_harm":4}`, false},
		{"axe_flies", `{"harm":7,"blocks":8,"speed_blocks_s":20,"width_blocks":2.5}`, true},
		{"axe_flies", `{"harm":0,"blocks":8,"speed_blocks_s":20,"width_blocks":2.5}`, false},
		{"axe_flies", `{"harm":7,"blocks":80,"speed_blocks_s":20,"width_blocks":2.5}`, false},
	} {
		if _, err := readOwn("x", map[string]json.RawMessage{c.name: json.RawMessage(c.part)}); (err == nil) != c.ok {
			t.Errorf("%s %s: %v, want it to pass: %v", c.name, c.part, err, c.ok)
		}
	}
}

// Levels and gear make each part stronger, and not the weapon's own copy.
func TestGreatAxePartsGrow(t *testing.T) {
	double := func(v int) int { return 2 * v }
	triple := func(v int) int { return 3 * v }
	if g := (AxeGround{BackHarm: 5}).Scaled(double, triple).(AxeGround); g.BackHarm != 10 {
		t.Errorf("a wave home takes %d, want 10", g.BackHarm)
	}
	if b := (AxeBites{Heal: 8, Share: 0.5}).Scaled(double, triple).(AxeBites); b.Heal != 24 || b.Shared() != 12 {
		t.Errorf("a bite is %d and %d for the friend, want 24 and 12", b.Heal, b.Shared())
	}
	if h := (AxeHook{LandHarm: 4}).Scaled(double, triple).(AxeHook); h.LandHarm != 8 {
		t.Errorf("a bump takes %d, want 8", h.LandHarm)
	}
	if f := (AxeFlies{Harm: 7}).Scaled(double, triple).(AxeFlies); f.Harm != 14 {
		t.Errorf("the axe takes %d, want 14", f.Harm)
	}
	s := Of(progress.GreatAxe).Skills[1]
	if up := Levelled(&s, 1, 2); up == nil {
		t.Fatal("no skill")
	} else if b, _ := Own[AxeBites](up); b.Heal != 16 {
		t.Errorf("a levelled bite is %d, want 16", b.Heal)
	}
	if b, _ := Own[AxeBites](&s); b.Heal != 8 {
		t.Errorf("the weapon's own bite became %d", b.Heal)
	}
}

func TestGreatAxeWaysAndReel(t *testing.T) {
	if w := (AxeGround{Prongs: 3, Apart: 30}).Ways(1); len(w) != 3 || w[0] != 1 || math.Abs(w[2]-w[1]-math.Pi/3) > 1e-9 {
		t.Errorf("the prongs run %v", w)
	}
	if got := AxeReel(5); math.Abs(got-4.1) > 1e-9 {
		t.Errorf("to something 5 off it is %v, want 4.1", got)
	}
	if got := AxeReel(1.5); got != 0 {
		t.Errorf("something at arm's length is %v away, want no way", got)
	}
}
