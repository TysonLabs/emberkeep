package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func near(a, b, by float64) bool { return math.Abs(a-b) <= by }

func TestAHarmNumberPopsRisesAndFades(t *testing.T) {
	scale, rise, alpha := markLook(0)
	if !near(float64(scale), popScale, 1e-6) || rise != 0 || alpha != 1 {
		t.Errorf("at the blow: %v %v %v, want %v 0 1", scale, rise, alpha, popScale)
	}
	scale, rise, alpha = markLook(markPop)
	if scale != 1 || rise != 0 || alpha != 1 {
		t.Errorf("when the pop ends: %v %v %v, want 1 0 1", scale, rise, alpha)
	}
	_, rise, alpha = markLook(0.4)
	if rise <= 0 || rise >= markRise || alpha != 1 {
		t.Errorf("at 400 ms: rise %v, alpha %v; want part risen and solid", rise, alpha)
	}
	_, _, alpha = markLook(markFade)
	if alpha != 1 {
		t.Errorf("it starts to fade before %v s", markFade)
	}
	_, rise, alpha = markLook(markTime)
	if !near(float64(rise), markRise, 1e-3) || alpha > 1e-6 {
		t.Errorf("at the end: rise %v, alpha %v; want %v and gone", rise, alpha, markRise)
	}
	// It never goes the wrong way.
	lastRise, lastAlpha := float32(-1), float32(2)
	for a := 0.0; a <= markTime; a += 0.01 {
		_, r, al := markLook(a)
		if r < lastRise || al > lastAlpha {
			t.Fatalf("at %v s it sank or came back", a)
		}
		lastRise, lastAlpha = r, al
	}
}

func TestBlowsCloseTogetherStandApart(t *testing.T) {
	g := &game{}
	g.sees(proto.Thing{ID: 1, Kind: proto.Dummy, Health: 100, Most: 100})
	for i := 0; i < 4; i++ {
		g.hurts(proto.Hurt{ID: 1, By: me, Harm: 5, Health: 95 - 5*i})
	}
	var sides []float32
	for _, m := range g.things[1].marks {
		sides = append(sides, m.side)
	}
	want := []float32{0, markSide, -markSide, markSide}
	for i := range want {
		if sides[i] != want[i] {
			t.Fatalf("the blows stand at %v, want %v", sides, want)
		}
	}
	// Once they have gone, the next is in the middle again.
	g.ageThings(markTime + 0.01)
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 5, Health: 75})
	if s := g.things[1].marks[0].side; s != 0 {
		t.Errorf("a lone blow stands at %v, want the middle", s)
	}
}

func TestTheHealthBarLeavesATrailThatEasesOut(t *testing.T) {
	g := &game{}
	g.sees(proto.Thing{ID: 1, Kind: proto.Dummy, Health: 100, Most: 100})
	d := g.things[1]
	if d.trail() != 100 {
		t.Fatalf("an untouched thing has a trail to %v", d.trail())
	}
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 10, Health: 90})
	if d.trail() != 100 {
		t.Errorf("just after a blow the trail reaches %v, want 100", d.trail())
	}
	// A second blow while it holds keeps the trail from before the first.
	g.ageThings(trailHold / 2)
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 10, Health: 80})
	if d.trail() != 100 {
		t.Errorf("after two blows the trail reaches %v, want 100", d.trail())
	}
	g.ageThings(trailHold - 0.01)
	if d.trail() != 100 {
		t.Errorf("the trail moved before %v s", trailHold)
	}
	g.ageThings(0.01 + trailEase/2)
	if tr := d.trail(); tr >= 100 || tr <= 80 {
		t.Errorf("half way through easing the trail reaches %v", tr)
	}
	g.ageThings(trailEase)
	if d.trail() != 80 {
		t.Errorf("after easing the trail reaches %v, want the health, 80", d.trail())
	}
}

func TestABlowWhileTheTrailEasesKeepsItWhereItIs(t *testing.T) {
	g := &game{}
	g.sees(proto.Thing{ID: 1, Kind: proto.Dummy, Health: 100, Most: 100})
	d := g.things[1]
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 10, Health: 90})
	g.ageThings(trailHold + trailEase/2)
	shown := d.trail()
	g.hurts(proto.Hurt{ID: 1, By: me + 1, Harm: 10, Health: 80})
	if tr := d.trail(); tr != shown {
		t.Errorf("after a blow while the trail eased, it reaches %v, want where it was shown, %v: it must not grow back", tr, shown)
	}
}

func TestAThingMadeWholeHasNoTrail(t *testing.T) {
	g := &game{}
	g.sees(proto.Thing{ID: 1, Kind: proto.Dummy, Health: 10, Most: 100})
	// The blow that empties a target to practise on, then the server
	// making it whole again at once.
	g.hurts(proto.Hurt{ID: 1, By: me, Harm: 10, Health: 0})
	g.sees(proto.Thing{ID: 1, Kind: proto.Dummy, Health: 100, Most: 100})
	if tr := g.things[1].trail(); tr != 100 {
		t.Errorf("a whole thing shows a trail to %v", tr)
	}
}

func TestAFlashedColourIsNearWhite(t *testing.T) {
	c := flashed(dummyMark)
	if c.R < 220 || c.G < 200 || c.B < 200 || c.A != dummyMark.A {
		t.Errorf("the flashed mark is %v", c)
	}
}

func TestAPoppedHarmNumberStaysAboveTheHealthWords(t *testing.T) {
	const wordsY = 100
	for _, nominal := range []ui.Size{ui.Harm, ui.Heading + 8} {
		scale, rise, _ := markLook(0)
		size := ui.Size(float32(nominal) * scale)
		bottom := markTop(wordsY, nominal, size, rise) + float32(size) + ui.OutlineWidth + ui.ShadowDrop
		if bottom > wordsY-ui.Grid {
			t.Errorf("a %v px harm number reaches y=%v; want at or above %v", nominal, bottom, wordsY-ui.Grid)
		}
	}
}
