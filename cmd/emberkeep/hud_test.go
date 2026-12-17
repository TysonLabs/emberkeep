package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func TestThePlayersHealthIsAtTheBottomLeftOfTheBar(t *testing.T) {
	row := ui.FightRow(3, 1280, 720)
	p := planHealth(row[0])
	if p.heart != (ui.Rect{X: 214, Y: 638, W: 24, H: 24}) {
		t.Errorf("the heart is %+v, want 24 across at 214, 638", p.heart)
	}
	if p.bar != (ui.Rect{X: 246, Y: 638, W: 200, H: 20}) {
		t.Errorf("the bar is %+v, want 200 by 20 at 246, 638", p.bar)
	}
	if p.frame != (ui.Rect{X: 242, Y: 634, W: 208, H: 28}) {
		t.Errorf("the frame is %+v, want 4 round the bar", p.frame)
	}
	if p.wordsX != 458 {
		t.Errorf("the words start at %v, want 458", p.wordsX)
	}
	// With more slots the bar is wider, and the health moves out with it.
	wide := planHealth(ui.FightRow(6, 1280, 720)[0])
	if wide.heart.X != p.heart.X-3*36 || wide.heart.X < 0 {
		t.Errorf("with six slots the heart is at %v", wide.heart.X)
	}
}

func TestLowHealthTurnsRedAndPulses(t *testing.T) {
	if c := healthColour(1, 0); c != ui.Good {
		t.Errorf("whole health is %v, want good", c)
	}
	if c := healthColour(healthLow, 0.5); c != ui.Good {
		t.Errorf("health at the line is %v, want good: only below it is low", c)
	}
	lo, hi := uint8(255), uint8(0)
	for now := 0.0; now < 2*pulseTime; now += 0.01 {
		c := healthColour(0.2, now)
		if c.R != ui.Danger.R || c.G != ui.Danger.G || c.B != ui.Danger.B {
			t.Fatalf("low health is %v, want danger", c)
		}
		lo, hi = min(lo, c.A), max(hi, c.A)
	}
	want := 255 * pulseDim
	if hi != 255 || float64(lo) > want+1 || float64(lo) < want-1 {
		t.Errorf("low health pulses from %v to %v, want from 255 to about %v", lo, hi, 255*pulseDim)
	}
}

func TestThePlayersBarKeepsATrail(t *testing.T) {
	v := vitals{health: 100, most: 100}
	v.loss.lose(v.health)
	v.health = 70
	if r := v.loss.reach(v.health); r != 100 {
		t.Errorf("just after a loss the trail reaches %v, want 100", r)
	}
	v.loss.pass(trailHold + trailEase)
	if r := v.loss.reach(v.health); r != 70 {
		t.Errorf("after the trail the bar reaches %v, want 70", r)
	}
}

func TestTheBorderLabelFadesInAndOut(t *testing.T) {
	const frame = 1.0 / 60
	v := float32(0)
	for i := 0; i < 8; i++ { // 0.133 s: not yet whole
		v = fade(v, true, frame, borderIn, borderOut)
	}
	if v >= 1 || v < 0.8 {
		t.Errorf("after 0.13 s the label is at %v", v)
	}
	v = fade(v, true, 0.05, borderIn, borderOut)
	if v != 1 {
		t.Errorf("after 0.18 s the label is at %v, want whole", v)
	}
	v = fade(v, false, 0.1, borderIn, borderOut)
	if !near(float64(v), 0.5, 1e-6) {
		t.Errorf("0.1 s after the border is hidden the label is at %v, want half", v)
	}
	v = fade(v, false, 0.2, borderIn, borderOut)
	if v != 0 {
		t.Errorf("the label stays at %v after it has faded out", v)
	}
}

func TestTheDodgeFollowsReducedMotion(t *testing.T) {
	// Normally a recharging dodge is swept, and its ring stays gold.
	if sweep, ink := dodgeLook(0.5, false); !sweep || ink != ui.Gold {
		t.Errorf("recharging: sweep %v, ink %v", sweep, ink)
	}
	// With reduced motion it is never swept: dim while it recharges, gold
	// at once when it is ready.
	if sweep, ink := dodgeLook(0.5, true); sweep || ink != dodgeDim {
		t.Errorf("recharging, reduced: sweep %v, ink %v", sweep, ink)
	}
	if sweep, ink := dodgeLook(0, true); sweep || ink != ui.Gold {
		t.Errorf("ready, reduced: sweep %v, ink %v", sweep, ink)
	}
}
