package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The lunge's telegraph fills over the bite's own wind-up: full when the
// bite's hit lands, and it is the design's 6 x 1.5 rectangle from the
// hound's middle.
func TestTheLungeFillsOverTheBite(t *testing.T) {
	k := creature.Cinderhound
	tg := lunge(k)
	if tg.Length != 6 || tg.Width != 1.5 || tg.At != [3]float32{} || tg.Start != 0 {
		t.Errorf("the lunge is %+v", tg.Shape)
	}
	if l := tg.Look(k.Bite.HitTime()); l.Fill != 1 || l.Flash != 1 {
		t.Errorf("at the bite's hit the lunge shows %+v", l)
	}
	if l := tg.Look(k.Bite.HitTime() / 2); math.Abs(l.Fill-0.5) > 1e-9 {
		t.Errorf("half way to the hit the lunge is %v full", l.Fill)
	}
}

// -telegraph needs a creature's bite.
func TestTelegraphNeedsABite(t *testing.T) {
	if err := checkTelegraph(creature.Cinderhound, "bite"); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		k      *creature.Kind
		motion string
	}{{nil, "bite"}, {creature.Cinderhound, "walk"}, {&creature.Kind{}, "bite"}} {
		if checkTelegraph(c.k, c.motion) == nil {
			t.Errorf("-telegraph was taken with %v %s", c.k, c.motion)
		}
	}
}

// -at takes a bite's moments by name and in ms, within the bite.
func TestABitesMomentsByName(t *testing.T) {
	b := creature.Cinderhound.Bite
	for asked, want := range map[string]float64{"start": 0, "windup": b.WindUp, " HIT": b.HitTime(), "strike": b.WindUp + b.Strike, "end": b.Length(), "250": 0.25} {
		if got, _, err := biteTimeNamed(b, asked); err != nil || math.Abs(got-want) > 1e-12 {
			t.Errorf("-at %q gives %v (%v), want %v", asked, got, err, want)
		}
	}
	for _, bad := range []string{"", "middle", "-5", "99999"} {
		if _, _, err := biteTimeNamed(b, bad); err == nil {
			t.Errorf("-at %q was taken", bad)
		}
	}
	label, hit := biteLabel(1, b, b.HitTime(), "hit", true)
	if !hit || !strings.Contains(label, "fill 100%") || !strings.Contains(label, "HIT") {
		t.Errorf("the hit is labelled %q", label)
	}
}

// A sheet of a creature's bite at picked moments, with the telegraph:
// each cell is the bite at that moment.
func TestASheetOfABitesMoments(t *testing.T) {
	r := request{kind: "motion", motion: "bite", model: 0, angle: 90, item: -1, at: []string{"start", "200", "hit"},
		kinds: []*creature.Kind{creature.Cinderhound}, telegraph: true}
	cells, _, err := r.cells([]string{"Cinderhound"}, nil, pose.Standard)
	if err != nil || len(cells) != 3 {
		t.Fatalf("%d cells, %v", len(cells), err)
	}
	for i, want := range []float64{0, 0.2, creature.Cinderhound.Bite.HitTime()} {
		if c := cells[i]; c.beast == nil || math.Abs(c.since-want) > 1e-12 || c.act != creature.Cinderhound.Bite {
			t.Errorf("cell %d is at %v, want %v", i, c.since, want)
		}
	}
	if !cells[2].hit || !strings.Contains(cells[1].label, "fill 55%") {
		t.Errorf("the labels are %q and %q", cells[1].label, cells[2].label)
	}
	r.motion = "walk"
	if _, _, err := r.cells([]string{"Cinderhound"}, nil, pose.Standard); err == nil {
		t.Error("-at was taken for a walk")
	}
}

// The window pictures a creature's bite at picked moments too.
func TestSnapPicksABitesMoments(t *testing.T) {
	v := viewer{beast: creature.Animator{Kind: creature.Cinderhound}, motions: creature.MotionNames(), telegraph: true}
	for i, n := range v.motions {
		if n == "bite" {
			v.motion = i
		}
	}
	shots, err := v.snapShots([]string{"start", "hit"})
	if err != nil || len(shots) != 2 || shots[1].t != creature.Cinderhound.Bite.HitTime() || !shots[1].hit {
		t.Fatalf("%+v, %v", shots, err)
	}
	v.jump(0.2)
	if _, _, since := v.beast.Biting(); math.Abs(since-0.2) > 1e-9 || !v.paused {
		t.Errorf("jumped to 0.2 s, the bite is at %v s", since)
	}
}

// A creature is forced to third person even when -view asks for another
// view, so the saved sheet's title must describe the picture it contains.
func TestCreatureSnapTitleUsesItsActualView(t *testing.T) {
	v := viewer{
		models:  []figure.Model{{Name: "Cinderhound", Kind: creature.Cinderhound}},
		motions: []string{"bite"},
		beast:   creature.Animator{Kind: creature.Cinderhound},
		view:    firstView,
	}
	got := v.shotTitleFor([]string{"hit"})
	if !strings.Contains(got, "third person") || strings.Contains(got, "first person") {
		t.Errorf("the forced third-person creature picture is titled %q", got)
	}
}

// The sheet of telegraphs shows the design's moments, or times in ms.
func TestTheTelegraphSheetsMoments(t *testing.T) {
	cols, err := telegraphColumns(nil)
	if err != nil || len(cols) != 5 {
		t.Fatalf("%d columns, %v", len(cols), err)
	}
	for i, want := range []float64{0, 0.4, 0.72, 0.8, 0.94} {
		if got := cols[i].at(0.8); math.Abs(got-want) > 1e-9 {
			t.Errorf("column %q is at %v for an 800 ms wind-up, want %v", cols[i].name, got, want)
		}
	}
	cols, err = telegraphColumns([]string{"0", " 650"})
	if err != nil || len(cols) != 2 || cols[1].at(1) != 0.65 {
		t.Errorf("-at 0,650 gives %v", err)
	}
	if _, err := telegraphColumns([]string{"hit"}); err == nil {
		t.Error("-telegraphs took a name")
	}
}

// -telegraphs is a standalone sheet and must not silently ignore ordinary
// playground flags.
func TestTheTelegraphSheetRejectsOtherOptions(t *testing.T) {
	if err := checkTelegraphSheetOptions([]string{"at", "ground", "telegraphs"}); err != nil {
		t.Errorf("the sheet's own options were rejected: %v", err)
	}
	for _, name := range []string{"cell", "data", "frames", "hold", "light", "models", "pictures", "pose", "reduced", "tune", "view"} {
		if err := checkTelegraphSheetOptions([]string{"telegraphs", name}); err == nil || !strings.Contains(err.Error(), "-"+name) {
			t.Errorf("-%s with -telegraphs gave %v", name, err)
		}
	}
}

// The telegraph's picture holds the hound's tail and the lunge's far end.
func TestTheTelegraphFocusHoldsTheLunge(t *testing.T) {
	k := creature.Cinderhound
	for _, aspect := range []float64{0.75, 1.6} {
		f := telegraphFocus(k, aspect)
		half := f.span * aspect / 2
		if f.along-half > -k.Long/2 || f.along+half < lungeLength {
			t.Errorf("at %v wide the picture shows %v to %v", aspect, f.along-half, f.along+half)
		}
	}
}
