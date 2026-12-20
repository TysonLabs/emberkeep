package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// An attack's telegraph is its own ground, filling over its wind-up: full
// when its hit lands. The hound's is the design's 6 x 1.5 strip from its
// middle; the sproutling's is a circle where its leap is drawn to land.
func TestTheTelegraphIsTheAttacksGround(t *testing.T) {
	k := creature.Cinderhound
	tg := attackTelegraph(k)
	if tg.Form != telegraph.Rect || tg.Length != 6 || tg.Width != 1.5 || tg.At != [3]float32{} || tg.Start != 0 {
		t.Errorf("the lunge is %+v", tg.Shape)
	}
	if l := tg.Look(k.Attack.WindUp); l.Fill != 1 || l.Flash != 1 {
		t.Errorf("at the lunge's hit its telegraph shows %+v", l)
	}
	if l := tg.Look(k.Attack.WindUp / 2); math.Abs(l.Fill-0.5) > 1e-9 {
		t.Errorf("half way to the hit the lunge is %v full", l.Fill)
	}
	hop := attackTelegraph(creature.Sproutling)
	if hop.Form != telegraph.Circle || hop.Radius != 1.5 || hop.At != [3]float32{3, 0, 0} || hop.WindUp != 1 {
		t.Errorf("the hop is %+v", hop)
	}
}

// -telegraph needs a creature's attack.
func TestTelegraphNeedsAnAttack(t *testing.T) {
	if err := checkTelegraph(creature.Cinderhound, "attack"); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		k      *creature.Kind
		motion string
	}{{nil, "attack"}, {creature.Cinderhound, "walk"}, {&creature.Kind{}, "attack"}} {
		if checkTelegraph(c.k, c.motion) == nil {
			t.Errorf("-telegraph was taken with %v %s", c.k, c.motion)
		}
	}
}

// -at takes an attack's moments by name and in ms, within the attack.
func TestAnAttacksMomentsByName(t *testing.T) {
	a := creature.EmberLunge
	for asked, want := range map[string]float64{"start": 0, "travel": a.Travel, " HIT": a.WindUp, "recover": a.OpenEnd, "end": a.RecoverEnd, "1250": 1.25} {
		if got, _, err := attackTimeNamed(a, asked); err != nil || math.Abs(got-want) > 1e-12 {
			t.Errorf("-at %q gives %v (%v), want %v", asked, got, err, want)
		}
	}
	for _, bad := range []string{"", "middle", "-5", "99999"} {
		if _, _, err := attackTimeNamed(a, bad); err == nil {
			t.Errorf("-at %q was taken", bad)
		}
	}
	label, hit := attackLabel(1, a, a.WindUp, "hit", true)
	if !hit || !strings.Contains(label, "fill 100%") || !strings.Contains(label, "HIT") || !strings.Contains(label, "open") {
		t.Errorf("the hit is labelled %q", label)
	}
	for at, want := range map[float64]string{0.1: "wind-up", 0.6: "travel", 1.5: "open", 2.4: "recovery", 2.6: ""} {
		if got := attackPart(a, at); got != want {
			t.Errorf("at %v s the lunge is in its %q, want %q", at, got, want)
		}
	}
}

// A sheet of a creature's attack at picked moments, with the telegraph:
// each cell is the attack at that moment.
func TestASheetOfAnAttacksMoments(t *testing.T) {
	r := request{kind: "motion", motion: "attack", model: 0, angle: 90, item: -1, at: []string{"start", "200", "hit", "1450"},
		kinds: []*creature.Kind{creature.Sproutling}, telegraph: true}
	cells, title, err := r.cells([]string{"Sproutling"}, nil, pose.Standard)
	if err != nil || len(cells) != 4 || !strings.Contains(title, "Seedling Hop") {
		t.Fatalf("%d cells, %q, %v", len(cells), title, err)
	}
	for i, want := range []float64{0, 0.2, 1, 1.45} {
		if c := cells[i]; c.beast == nil || math.Abs(c.since-want) > 1e-12 || c.act != creature.Sproutling.Act {
			t.Errorf("cell %d is at %v, want %v", i, c.since, want)
		}
	}
	if !cells[2].hit || !strings.Contains(cells[1].label, "fill 20%") {
		t.Errorf("the labels are %q and %q", cells[1].label, cells[2].label)
	}
	// At the hit it has landed on the circle, squashed; open, it wobbles.
	if c := cells[2].beast; c.shift != 3 || c.squash != 0.62 {
		t.Errorf("at the hit it is %v blocks along, squashed %v", c.shift, c.squash)
	}
	if c := cells[3].beast; math.Abs(c.stance[0][1].Angle+22*math.Pi/180) > 1e-9 {
		t.Errorf("open at 1450 ms it rocks %v", c.stance[0][1].Angle)
	}
	r.motion = "walk"
	if _, _, err := r.cells([]string{"Sproutling"}, nil, pose.Standard); err == nil {
		t.Error("-at was taken for a walk")
	}
}

// The window pictures a creature's attack at picked moments too.
func TestSnapPicksAnAttacksMoments(t *testing.T) {
	v := viewer{beast: creature.Animator{Kind: creature.Cinderhound}, motions: creature.MotionNames(), telegraph: true}
	for i, n := range v.motions {
		if n == "attack" {
			v.motion = i
		}
	}
	shots, err := v.snapShots([]string{"start", "hit"})
	if err != nil || len(shots) != 2 || shots[1].t != creature.EmberLunge.WindUp || !shots[1].hit {
		t.Fatalf("%+v, %v", shots, err)
	}
	v.jump(0.2)
	if _, _, since := v.beast.Attacking(); math.Abs(since-0.2) > 1e-9 || !v.paused {
		t.Errorf("jumped to 0.2 s, the attack is at %v s", since)
	}
}

// A creature is forced to third person even when -view asks for another
// view, so the saved sheet's title must describe the picture it contains.
func TestCreatureSnapTitleUsesItsActualView(t *testing.T) {
	v := viewer{
		models:  []figure.Model{{Name: "Cinderhound", Kind: creature.Cinderhound}},
		motions: []string{"attack"},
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

// An attack picture, with or without its telegraph, holds the creature's
// tail, its whole travel, its stars and the far end of its ground.
func TestTheAttackFocusHoldsTheAttack(t *testing.T) {
	for _, k := range creature.Kinds {
		for _, aspect := range []float64{0.75, 1.6} {
			f := attackFocus(k, aspect)
			half := f.span * aspect / 2
			if f.along-half > -k.Long/2 || f.along+half < attackFar(k) {
				t.Errorf("%s at %v wide: the picture shows %v to %v", k.Name, aspect, f.along-half, f.along+half)
			}
			ordinary := creatureFocus(k, "attack", aspect)
			if ordinary != f {
				t.Errorf("%s's ordinary attack focus is %+v, want %+v", k.Name, ordinary, f)
			}
		}
	}
	if got, want := creatureFocus(creature.Cinderhound, "walk", 0.75), func() focus {
		f, _ := focusKind("body", creature.Cinderhound)
		return f
	}(); got != want {
		t.Errorf("a walk's focus is %+v, want %+v", got, want)
	}
}

// A ring reaches behind the creature as far as it reaches ahead. The
// attack preview must frame that ground too, not stop at the creature's
// tail.
func TestTheAttackFocusHoldsARingBehindTheCreature(t *testing.T) {
	k := creature.Named("bloomwarden")
	if k == nil || k.Attack == nil || k.Attack.Form != combat.Ring {
		t.Fatal("the Bloomwarden does not have its ring attack")
	}
	for _, aspect := range []float64{0.75, 1.6} {
		f := attackFocus(k, aspect)
		half := f.span * aspect / 2
		if left := f.along - half; left > -k.Attack.Radius {
			t.Errorf("at %v wide the picture starts at %v, after the ring's rear edge %v", aspect, left, -k.Attack.Radius)
		}
	}
}

func TestAtHelpNamesCreatureAttackMoments(t *testing.T) {
	for _, name := range attackMoments {
		if !strings.Contains(atUsage, name) {
			t.Errorf("-at help does not name the creature moment %q: %s", name, atUsage)
		}
	}
}
