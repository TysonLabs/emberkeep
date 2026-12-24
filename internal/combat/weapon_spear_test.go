package combat

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Spear has its five skills at their levels, three jabs, four pairs of
// Twists and a mastery, all of them built.
func TestTheSpearIsWhole(t *testing.T) {
	w := Of(progress.Spear)
	if w.Kind != progress.Spear || len(w.Skills) != 5 || len(w.Steps) != 2 {
		t.Fatalf("it has %d skills and %d more jabs", len(w.Skills), len(w.Steps))
	}
	for i, id := range []string{"straight_through", "vault_back", "hold_the_line", "pinwheel", "sky_drop"} {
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

func TestSpearPartsAreChecked(t *testing.T) {
	for _, c := range []struct {
		name, part string
		ok         bool
	}{
		{"spear_waits", `{"seconds":0.28}`, true},
		{"spear_waits", `{"seconds":0.4}`, false}, // no skill holds a keeper so long
		{"spear_waits", `{"seconds":1,"walks":true}`, true},
		{"spear_waits", `{"seconds":2,"walks":true}`, false},
		{"spear_stare", `{"seconds":2,"falls_harm":12}`, true},
		{"spear_stare", `{"seconds":2}`, false},
		{"spear_stare", `{"seconds":9,"falls_harm":12}`, false},
		{"spear_face", `{"seconds":1}`, true},
		{"spear_face", `{"seconds":0}`, false},
		{"spear_perch", `{"seconds":2,"height_blocks":3.2,"thump_blocks":3,"thump_harm":11,"knock_blocks":1}`, true},
		{"spear_perch", `{"seconds":2,"height_blocks":2,"thump_blocks":3,"thump_harm":11,"knock_blocks":1}`, false}, // a blow reaches that
		{"spear_perch", `{"seconds":2,"height_blocks":3.2,"thump_blocks":3,"knock_blocks":1}`, false},
		{"spear_slings", `{"after_s":0.45,"blocks":9,"width_blocks":2,"harm":12,"knock_blocks":1}`, true},
		{"spear_slings", `{"after_s":0.45,"blocks":9,"width_blocks":2,"harm":0,"knock_blocks":1}`, false},
		{"spear_slings", `{"after_s":0.45,"blocks":90,"width_blocks":2,"harm":12,"knock_blocks":1}`, false},
		{"spear_fence", `{"knock_blocks":2,"every_s":1}`, true},
		{"spear_fence", `{"knock_blocks":2,"every_s":0}`, false},
		{"spear_floats", `{"up_blocks":2.8,"sink_blocks_s":0.5}`, true},
		{"spear_floats", `{"up_blocks":9,"sink_blocks_s":0.5}`, false},
		{"spear_breeze", `{"length_blocks":8,"width_blocks":3,"blocks_s":14,"thick_blocks":1.5,"harm":3,"knock_blocks":1}`, true},
		{"spear_breeze", `{"length_blocks":8,"blocks_s":14,"thick_blocks":1.5,"harm":3,"knock_blocks":1}`, false},
		{"spear_breeze", `{"length_blocks":8,"width_blocks":3,"blocks_s":14,"thick_blocks":1.5,"harm":3}`, false},
	} {
		if _, err := readOwn("x", map[string]json.RawMessage{c.name: json.RawMessage(c.part)}); (err == nil) != c.ok {
			t.Errorf("%s %s: %v, want it good: %v", c.name, c.part, err, c.ok)
		}
	}
}

// A move that waits stands still, and then goes all its way, up too.
func TestAStepWaits(t *testing.T) {
	s := MoveStep(&Move{Blocks: 8, Seconds: 0.2, Up: 2}, 0).After(0.28)
	if s2 := s.After(0.28); s2 != s {
		t.Error("it waits twice")
	}
	far, up := 0.0, 0.0
	for i := range 60 {
		waits := s.Waits()
		h := s.Hop()
		x, _ := s.Advance(physics.Tick)
		far, up = far+x, up+h
		if now := float64(i) * physics.Tick; waits != (now < 0.28-1e-9) || waits && h != 0 || now < 0.26 && x != 0 {
			t.Fatalf("at %.3f s: it waits %v, goes %.2f and hops %.2f", now, waits, x, h)
		}
	}
	if math.Abs(far-8) > 1e-9 || up != 2 || s.On() {
		t.Errorf("it went %.2f and %.2f up, want 8 and 2", far, up)
	}
}

// The way home of There and Back goes as soon as the plain line does, with
// the mastery as well: its keeper does not walk about before it.
func TestSpearsWayHomeIsQuick(t *testing.T) {
	for _, mastery := range []uint8{0, 1} {
		tw := progress.Twists{Mastery: mastery}
		tw.Picks[0] = 2
		s := Of(progress.Spear).Twisted(tw).Pick(1)
		if s.Again == nil {
			t.Fatal("no second press")
		}
		v, ok := Own[SpearWaits](s.Again.Skill)
		if !ok || v.Seconds != 0.28 || v.Walks {
			t.Errorf("mastery %d: it waits %+v", mastery, v)
		}
		if _, face := SpearFaceOf(s.Again.Skill); face {
			t.Errorf("mastery %d: the face comes again on the way home", mastery)
		}
	}
}
