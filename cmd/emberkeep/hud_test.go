package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func TestWhereThePlayersHealthGoes(t *testing.T) {
	p := planHealth()
	if p.frame != (ui.Rect{X: 16, Y: 16, W: 296, H: 32}) {
		t.Errorf("the frame is %+v, want 296 by 32 at 16, 16", p.frame)
	}
	if p.bar.W != 280 || p.bar.H != 20 || p.bar.X != p.frame.X+8 || p.bar.Y != p.frame.Y+6 {
		t.Errorf("the bar is %+v, want 280 by 20, centred in the frame", p.bar)
	}
	if p.wordsX != p.frame.X+p.frame.W+8 {
		t.Errorf("the words start at %v, want 8 past the frame", p.wordsX)
	}
}

func TestDebugTextDoesNotCoverThePlayersHealth(t *testing.T) {
	p := planHealth()
	if top := float32(debugTop(fighting)); top < p.frame.Y+p.frame.H {
		t.Errorf("fighting debug text starts at %v, over the health frame ending at %v", top, p.frame.Y+p.frame.H)
	}
	if top := debugTop(building); top != 12 {
		t.Errorf("building debug text starts at %v, want its old position 12", top)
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

func TestTheDodgeStandsBesideTheFightingBar(t *testing.T) {
	p := planBar(fightSlots, 1280, 720)
	d := dodgeBox(p)
	if d.X != p.panel.X+p.panel.W+16 || d.W != 64 || d.H != 64 {
		t.Errorf("the dodge is %+v, want 64 by 64, 16 past the bar", d)
	}
	if d.Y+d.H != p.panel.Y+p.panel.H {
		t.Errorf("the dodge's foot is at %v, want the bar's, %v", d.Y+d.H, p.panel.Y+p.panel.H)
	}
	if d.X+d.W > 1280-16 {
		t.Error("the dodge runs off the screen")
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
