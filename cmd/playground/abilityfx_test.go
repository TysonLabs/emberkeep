package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Every ability effect of abilities.json can be shown with -vfx (#355).
func TestEveryAbilityEffectHasAVFXName(t *testing.T) {
	var shown []string
	for _, a := range abilityShows {
		shown = append(shown, a.ability)
		e, err := effectNamed(a.name)
		if err != nil || e.ability != a.ability || !e.effects {
			t.Errorf("-vfx %s: %+v, %v", a.name, e, err)
		}
	}
	for _, name := range impact.AbilityNames {
		if !slices.Contains(shown, name) {
			t.Errorf("abilities.json's %s has no -vfx name", name)
		}
	}
}

func TestPickingAnAbilityEffectPlaysIt(t *testing.T) {
	p, err := pickEffect("fire-bolt", "", func(string) bool { return false }, picked{})
	if err != nil {
		t.Fatal(err)
	}
	if p.ability != "fire_bolt" || !p.effects || p.motion != "stand" {
		t.Errorf("-vfx fire-bolt picked %+v", p)
	}
}

func TestPreviewReducedMotionCalmsAbilityData(t *testing.T) {
	if err := impact.UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	impact.SetQuality(impact.High)
	impact.SetReducedMotion(false)
	t.Cleanup(func() { impact.SetReducedMotion(false) })

	burst := func(id int) int {
		var e impact.Effects
		key := impact.AbilityKey{Ability: "fire_bolt", ID: id}
		e.Track(key, impact.Anchor{Dir: [3]float64{1, 0, 0}})
		e.Strike(key, [3]float64{})
		return len(e.Motes())
	}
	full := burst(1)
	var v viewer
	v.preview(preview{on: true, reduced: true, ability: "fire_bolt"}) // as M does
	calm := burst(2)
	if calm == 0 || calm >= full {
		t.Errorf("M changed a Lantern Bolt hit from %d motes to %d; want fewer but still visible", full, calm)
	}
}

// A shot flies to the dummy, hits it once it gets there, and is gone a
// moment later; the next playing is a new run.
func TestAnArrowHitsTheDummyAndEnds(t *testing.T) {
	var hitAt, goneAt float64
	for t0 := 0.0; t0 < abilityLoop("arrow"); t0 += 0.005 {
		runs, shown := abilityStage("arrow", t0, 3)
		if len(runs) > 0 && runs[0].id != 3 {
			t.Fatalf("playing 3 has run %d", runs[0].id)
		}
		switch {
		case len(runs) > 0 && runs[0].hit && hitAt == 0:
			hitAt = t0
			if d := dummyAt[0] - runs[0].at.At[0]; d < 0 || d > 0.3 {
				t.Errorf("the arrow stops %v short of the dummy's middle", d)
			}
			if !shown.on {
				t.Error("the arrow is not drawn where it hit")
			}
		case len(runs) == 0 && hitAt > 0 && goneAt == 0:
			goneAt = t0
		}
	}
	if hitAt == 0 || goneAt == 0 || goneAt-hitAt > arrowLinger+0.01 {
		t.Errorf("hit at %v, gone at %v", hitAt, goneAt)
	}
}

func TestTheHearthMendPassesThroughAndEnds(t *testing.T) {
	ended := false
	for t0 := 0.0; t0 < abilityLoop("hearth_mend"); t0 += 0.01 {
		runs, shown := abilityStage("hearth_mend", t0, 0)
		if shown.on {
			t.Fatal("the wave draws an arrow")
		}
		for _, r := range runs {
			if r.hit {
				t.Fatal("the wave stopped on the dummy: it goes through")
			}
			if r.at.Width <= 1 {
				t.Errorf("the wave is %v wide", r.at.Width)
			}
		}
		if t0 > shotLeaves && len(runs) == 0 {
			ended = true
		}
	}
	if !ended {
		t.Error("the wave never ends within its playing")
	}
}

func TestACircleLastsItsWholeLife(t *testing.T) {
	sp := spotOf("burning_ground")
	runs, _ := abilityStage("burning_ground", spotFrom+sp.Seconds/2, 0)
	if len(runs) != 1 || runs[0].at.Life != sp.Seconds || runs[0].at.Radius != sp.Radius {
		t.Fatalf("half way: %+v", runs)
	}
	if runs, _ := abilityStage("burning_ground", spotFrom+sp.Seconds+0.01, 0); len(runs) != 0 {
		t.Error("the circle outlives its life")
	}
}

func TestEachDoubleSparkIsItsOwnRun(t *testing.T) {
	ids := map[int]bool{}
	for n := range 2 {
		for _, at := range sparkAt {
			runs, _ := abilityStage("double_spark", at+0.01, n)
			if len(runs) != 1 {
				t.Fatalf("playing %d at %v: %d runs", n, at, len(runs))
			}
			ids[runs[0].id] = true
		}
	}
	if len(ids) != 2*len(sparkAt) {
		t.Errorf("%d sparks share %d runs", 2*len(sparkAt), len(ids))
	}
}

// The stage plays an effect on the clip's own time line, so a moment is
// the same however it was reached.
func TestAnAbilityEffectIsTheSameHoweverItsMomentIsReached(t *testing.T) {
	if err := impact.UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	c := newClipWith(pose.Motions["stand"], pose.Standard, preview{on: true, ability: "fire_bolt"})
	far := c.at(0.45)
	c.at(0.1)
	again := c.at(0.45)
	if len(far.thrown.Motes()) == 0 {
		t.Fatal("no motes at 450 ms of a fire bolt")
	}
	if a, b := far.thrown.Motes(), again.thrown.Motes(); len(a) != len(b) {
		t.Errorf("450 ms gave %d motes, then %d after going back", len(a), len(b))
	}
}

func TestTheVFXSheetShowsEveryAbilityInBothViews(t *testing.T) {
	shots := vfxSheetShots()
	if len(shots) != 2*len(abilityShows) {
		t.Fatalf("%d pictures for %d effects", len(shots), len(abilityShows))
	}
	for i, s := range shots {
		want := thirdView
		if i%2 == 1 {
			want = firstView
		}
		if s.view != want || s.ability != abilityShows[i/2].ability || s.t <= 0 {
			t.Errorf("picture %d: %+v", i, s)
		}
	}
	err := checkVFXSheet(func(o string) bool { return o == "vfx" })
	if err == nil || !strings.Contains(err.Error(), "leave out -vfx") {
		t.Errorf("-vfx-sheet with -vfx: %v", err)
	}
}

// An effect of a weapon's own file (#469) is on the list and staged as its
// file says, with its skill's sizes.
func TestAWeaponsOwnEffectIsStaged(t *testing.T) {
	was := abilityShows
	t.Cleanup(func() { abilityShows = was; delete(skillStages, "a_test_ring"); delete(sheetAt, "a_test_ring") })
	weaponShows([]string{"a_test_ring"}, map[string]impact.WeaponAbility{"a_test_ring": {About: "a ring",
		Stage: impact.AbilityStage{Skill: "spin_slash", Where: "self", Life: 0.4, Best: 0.3}}})
	if last := abilityShows[len(abilityShows)-1]; last.name != "a-test-ring" || last.about != "a ring" {
		t.Errorf("the list ends with %+v", last)
	}
	if runs, _ := abilityStage("a_test_ring", spotFrom+0.1, 0); len(runs) != 1 || runs[0].at.Radius != skillByID("spin_slash").Around {
		t.Errorf("it is staged as %+v", runs)
	}
}
