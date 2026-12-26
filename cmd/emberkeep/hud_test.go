package main

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// hudScreens are the sizes of the HUD in design units: 1280x720, 1920x1080,
// the smallest window, and 1920x1080 and 1280x720 at the largest text.
var hudScreens = [][2]float32{{1280, 720}, {1920 / 1.5, 1080 / 1.5}, {1024, 600}, {1920 / 1.75, 1080 / 1.75}, {1720, 720}}

// Everything of the HUD has its own place, on every screen and in both modes,
// with all of it on at once (#542).
func TestNothingOfTheHUDIsOverAnother(t *testing.T) {
	for _, size := range hudScreens {
		w, h := size[0], size[1]
		for _, m := range []mode{fighting, building} {
			p := planVitals(m, w, h, true, true, true)
			wide := func(r ui.Rect) ui.Rect { r.W = p.room; return r }
			micro, _ := microPanel(m, w, h)
			parts := map[string]ui.Rect{
				"the level": p.level, "the XP": p.xp, "the weapon": wide(p.weapon), "the charm": wide(p.charm),
				"the menus' bar": micro,
				"the debug hint": {X: hudMargin, Y: h - hudMargin - float32(ui.Small), W: 70, H: float32(ui.Small)},
				"the party":      {X: hudMargin, Y: hudMargin, W: friendWide, H: partyBannerTall + 3*friendRowTall + inviteTall + partyWarpTall},
			}
			top := buildBandTop(h)
			if m == fighting {
				top = fightBandTop(h)
				parts["the health"] = p.bar
				parts["the potions"] = ui.Rect{X: p.potion.X, Y: p.potion.Y - pipRise - 3, W: p.potion.W, H: p.potion.H + pipRise + 3}
				parts["the states"] = ui.Rect{X: hudMargin, Y: p.states, W: p.room, H: 18}
				parts["the embers"] = ui.Rect{X: hudMargin, Y: p.embers, W: 70, H: 30}
				parts["the lantern and its words"] = ui.Rect{X: hudMargin, Y: p.top - 14 - lanternTall - 50, W: p.room, H: lanternTall + 50}
				parts["the counters"] = sparringAt(w, h)
				parts["the mode pill"] = ui.Rect{X: w/2 - 160, Y: top, W: 320, H: ui.FightPillTall}
				for i, r := range ui.FightRow(6, w, h) {
					parts[fmt.Sprint("tile ", i)] = r
				}
			} else {
				bar := planBar(barCells, w, h)
				parts["the build bar"] = ui.BarPanel(barCells, w, h)
				if lib := bar.slots[libraryCell]; rectsMeet(lib, micro) {
					t.Errorf("%v: the menus' bar covers the Build Library", size)
				}
			}
			parts["a prompt"] = ui.PromptAbove(top, 300, w)
			for a, r := range parts {
				if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h || r.W <= 0 || r.H <= 0 {
					t.Errorf("%v mode %d: %s at %+v is off the screen", size, m, a, r)
				}
				for b, o := range parts {
					if a < b && rectsMeet(r, o) {
						t.Errorf("%v mode %d: %s at %+v is over %s at %+v", size, m, a, r, b, o)
					}
				}
			}
		}
	}
}

// The health bar is slim, at the bottom left, with the level beside it and the
// XP under it; what is not there leaves no hole.
func TestThePlayersHealthIsAtTheBottomLeft(t *testing.T) {
	p := planVitals(fighting, 1280, 720, false, false, false)
	if p.bar != (ui.Rect{X: 16, Y: 650, W: 280, H: 22}) || p.level.X != 304 || p.xp.X != p.bar.X || p.xp.W != p.bar.W || p.xp.H != 2 || p.xp.Y < p.bar.Y+p.bar.H {
		t.Errorf("the health is at %+v", p)
	}
	if p.top != p.weapon.Y || p.charm.H != 0 {
		t.Errorf("with nothing more it begins at %v, %+v", p.top, p)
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
