package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The HUD round the action bar: the player's health at the top left, the
// dodge beside the fighting bar, and the hint for the debug text. See
// "HUD" in docs/ui.md and issue #79. In build mode only what is about
// building shows.

const (
	hudMargin   = 4 * ui.Grid // between the HUD and the edge of the screen
	healthWide  = 280         // the player's health bar
	healthTall  = 20
	healthPadX  = 2 * ui.Grid // between the bar and its frame
	healthPadY  = 6
	healthWords = ui.Size(18)
	healthLow   = 0.25        // below this share of health the bar turns red and pulses
	pulseTime   = 1.0         // seconds of one pulse
	pulseDim    = 0.7         // the opacity at the faint end of a pulse
	dodgeGap    = 4 * ui.Grid // between the fighting bar and the dodge
	playerMost  = 100         // the player's health when whole
)

// vitals is what the HUD shows of the player's own health. The server
// does not hurt players yet, so it stays whole; the bar is ready for when
// it does.
type vitals struct {
	health, most int
	loss         lossTrail
}

// healthPlan is where the player's health goes: the frame, the bar in it,
// and the words beside it.
type healthPlan struct {
	frame, bar ui.Rect
	wordsX     float32
}

func planHealth() healthPlan {
	frame := ui.Rect{X: hudMargin, Y: hudMargin, W: healthWide + 2*healthPadX, H: healthTall + 2*healthPadY}
	return healthPlan{
		frame:  frame,
		bar:    ui.Rect{X: frame.X + healthPadX, Y: frame.Y + healthPadY, W: healthWide, H: healthTall},
		wordsX: frame.X + frame.W + 2*ui.Grid,
	}
}

// debugTop gives the first line of the old debug text. In fighting mode
// it starts below the player's health instead of drawing through it.
func debugTop(m mode) int32 {
	if m != fighting {
		return 12
	}
	p := planHealth()
	return int32(p.frame.Y + p.frame.H + 2*ui.Grid)
}

// healthColour gives the fill of the player's health bar at a share of
// health, at a time in seconds: green, or red and pulsing when low.
func healthColour(share float32, now float64) color.RGBA {
	if share >= healthLow {
		return ui.Good
	}
	c := ui.Danger
	// From whole to pulseDim and back over one pulse.
	dim := (1 - math.Cos(2*math.Pi*now/pulseTime)) / 2
	c.A = uint8(255 * (1 - (1-pulseDim)*dim))
	return c
}

// drawPlayerHealth draws the player's health at the top left.
func (s *scene) drawPlayerHealth(v vitals, now float64) {
	k := s.hud
	p := planHealth()
	most := max(1, v.most)
	share := float32(v.health) / float32(most)
	k.Frame(p.frame)
	k.BarTrail(p.bar, share, float32(v.loss.reach(v.health))/float32(most), healthColour(share, now))
	words := fmt.Sprintf("%d / %d", v.health, v.most)
	k.Label(p.wordsX, p.frame.Y+(p.frame.H-float32(healthWords))/2, words, healthWords, ui.Strong, ui.Text)
}

// dodgeBox is where the dodge goes: beside the fighting bar, at its foot.
func dodgeBox(p barPlan) ui.Rect {
	return ui.Rect{
		X: p.panel.X + p.panel.W + dodgeGap,
		Y: p.panel.Y + p.panel.H - ui.SlotSize,
		W: ui.SlotSize, H: ui.SlotSize,
	}
}

// drawDodge draws the dodge beside the fighting bar: a ring of gold when
// a roll is ready, and a sweep that clears as the wait runs out.
//
// With reduced motion there is no sweep: while the dodge recharges its
// ring is dim, and it turns gold at once when it is ready (design answer
// on #88).
func (s *scene) drawDodge(wait float64, still bool) {
	k := s.hud
	box := dodgeBox(planBar(fightSlots, k.W(), k.H()))
	ready := wait <= 0
	sweep, ink := dodgeLook(wait, still)
	k.Slot(box, ui.Slot{Selected: ready, Draw: func(r rl.Rectangle) { rollGlyph(r, ink) }})
	if sweep {
		k.Sweep(box, float32(wait))
	}
	key := "Shift"
	w := k.KeyCapWidth(key)
	k.KeyCap(box.X+(box.W-w)/2, box.Y+box.H-6*ui.Grid-ui.Grid, key)
	word := "Dodge"
	k.OutlinedThin(box.X+(box.W-k.Measure(word, ui.Small, ui.Strong))/2, box.Y-float32(ui.Small)-ui.Grid, word, ui.Small, ui.Strong, ui.Text)
}

// dodgeDim is the dodge's ring while it recharges, with reduced motion.
var dodgeDim = color.RGBA{0x8A, 0x81, 0x78, 0xFF}

// dodgeLook gives how the dodge shows: whether its wait is swept, and the
// colour of its ring. still is reduced motion.
func dodgeLook(wait float64, still bool) (sweep bool, ink color.RGBA) {
	if !still {
		return wait > 0, ui.Gold
	}
	if wait > 0 {
		return false, dodgeDim
	}
	return false, ui.Gold
}

// rollGlyph draws a roll: an arrow that turns most of the way round, in
// the upper part of the box.
func rollGlyph(box rl.Rectangle, ink color.RGBA) {
	r := box.Width * 0.2
	centre := rl.NewVector2(box.X+box.Width/2, box.Y+box.Height*0.36)
	thick := box.Width * 0.06
	rl.DrawRing(centre, r-thick, r, 200, 480, 32, ink)
	// The head, at the end of the turn, pointing on round.
	end := 480 * math.Pi / 180
	tip := rl.NewVector2(centre.X+float32(math.Cos(end))*(r-thick/2), centre.Y+float32(math.Sin(end))*(r-thick/2))
	ahead := [2]float64{-math.Sin(end), math.Cos(end)} // the way round, clockwise on the screen
	out := [2]float64{math.Cos(end), math.Sin(end)}
	h := float64(thick) * 2.2
	a := rl.NewVector2(tip.X+float32(ahead[0]*h), tip.Y+float32(ahead[1]*h))
	b := rl.NewVector2(tip.X+float32(out[0]*h), tip.Y+float32(out[1]*h))
	c := rl.NewVector2(tip.X-float32(out[0]*h), tip.Y-float32(out[1]*h))
	rl.DrawTriangle(a, c, b, ink)
	rl.DrawTriangle(a, b, c, ink)
}

// drawDebugHint draws the small hint for the debug text, at the bottom
// left. It is faint, and outlined so it still reads over sand and snow.
func (s *scene) drawDebugHint() {
	k := s.hud
	c := ui.TextDim
	c.A = 0xB3 // 70%
	k.OutlinedThin(hudMargin, k.H()-hudMargin-float32(ui.Small), "F3 debug", ui.Small, ui.Plain, c)
}

// The label that says the land border is shown. See issue #82 and "HUD"
// in docs/ui.md.
const (
	borderTop  = 150  // the label's top, from the top of the screen
	borderIn   = 0.15 // seconds to fade in
	borderOut  = 0.20 // and out
	borderText = "Your land border"
)

// fade moves a share of opacity toward 1 while on, and toward 0 while
// off, taking in or out seconds for the whole way.
func fade(v float32, on bool, dt, in, out float64) float32 {
	if on {
		v += float32(dt / in)
	} else {
		v -= float32(dt / out)
	}
	return max(0, min(v, 1))
}

// drawBorderLabel draws the label while the player's land border shows,
// and fades it out once the border is hidden. H only ever shows the
// player's own border.
func (s *scene) drawBorderLabel(shown bool, dt float64) {
	s.border = fade(s.border, shown, dt, borderIn, borderOut)
	if s.border > 0 {
		k := s.hud
		k.Notice(k.W()/2, borderTop, borderText, "H", "hide", s.border)
	}
}
