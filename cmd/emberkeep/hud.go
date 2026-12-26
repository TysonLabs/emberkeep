package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The player's health at the bottom left of the screen, and the hint for the
// debug text. See "HUD" in docs/ui.md (#542). In build mode only what is
// about building shows.

const (
	hudMargin  = 4 * ui.Grid         // between the HUD and the edge of the screen
	healthLow  = 0.25                // below this share of health the bar turns red and pulses
	pulseTime  = 1.0                 // seconds of one pulse
	pulseDim   = 0.7                 // the opacity at the faint end of a pulse
	playerMost = progress.BaseHealth // the player's health when whole, at keeper level 1 with no gear
	debugTop   = 12                  // the first line of the old debug text
)

// vitals is what the HUD shows of the player's own health. Outside
// Sparring nothing hurts the player, so it stays whole; in Sparring the
// server's PlayerHurt, Up and Vitals set it (sparscreens.go).
type vitals struct {
	health, most int
	loss         lossTrail
	// marks are the harm of the last hits the player took, rising from
	// the health bar in danger red (#168 item 2).
	marks []mark
	// ward is what the player's ward still takes (#371 S3), shown in sky
	// blue after their health; 0 for none. It is set as the HUD is drawn
	// (shownVitals).
	ward int
	// states are the words for what a friend's skill gave the player
	// (#480: "Fast 3"), under the bar.
	states []string
	// soothed is the healing that goes on (#670), set as states are.
	soothed soothed
}

// takeHarm shows the harm of a hit the player took late seconds ago: a
// hit heard late is shown as far on as it would be, and not at all once
// its time is over.
func (v *vitals) takeHarm(harm int, late float64) {
	if harm > 0 && late < markTime {
		v.marks = append(v.marks, mark{harm: harm, side: nextSide(v.marks), age: max(0, late)})
	}
}

// pass lets dt seconds pass for the health bar's trail and the harm shown.
func (v *vitals) pass(dt float64) {
	v.loss.pass(dt)
	keep := v.marks[:0]
	for _, m := range v.marks {
		if m.age += dt; m.age < markTime {
			keep = append(keep, m)
		}
	}
	v.marks = keep
}

// The sizes of the bottom left, in design units.
const (
	healthMost = 280 // the widest the health bar is
	healthTall = 22
	levelWide  = 52 // the "Lv 6" pill
	levelTall  = 24
	quietTall  = 24  // the weapon in hand, and the charm
	xpWide     = 140 // the XP line in build mode, where no health shows
	healthFoot = 70  // from the top of the health bar to the bottom of the screen
)

// vitalsPlan is where the parts at the bottom left are: the health bar, the
// level's pill and the XP line, and over them, one above the other, the
// weapon in hand, the charm, the states and the hearth embers. room is how
// wide the last ones may be, and top where all of it begins.
type vitalsPlan struct {
	bar, level, xp ui.Rect
	potion         ui.Rect // the Potion slot (potions.go), in fighting mode
	weapon, charm  ui.Rect // their widths come from their words
	states, embers float32
	room, top      float32
}

// planVitals places them on a screen of w by h design units.
func planVitals(m mode, w, h float32, charm, states, embers bool) (p vitalsPlan) {
	const x = float32(hudMargin)
	y := h - healthFoot
	if m == fighting {
		p.potion = potionTile(w, h) // #670
		p.room = p.potion.X - 2*x
		p.bar = ui.Rect{X: x, Y: y, W: min(healthMost, p.room-levelWide-2*ui.Grid), H: healthTall}
		p.level = ui.Rect{X: x + p.bar.W + 2*ui.Grid, Y: y - 1, W: levelWide, H: levelTall}
		p.xp = ui.Rect{X: x, Y: y + healthTall + 5, W: p.bar.W, H: 2}
	} else {
		p.room = min(healthMost, ui.BarPanel(barCells, w, h).X-2*x)
		p.level = ui.Rect{X: x, Y: y - 1, W: levelWide, H: levelTall}
		p.xp = ui.Rect{X: x, Y: y + healthTall + 5, W: min(xpWide, p.room), H: 2}
	}
	y -= 12 + quietTall
	p.weapon = ui.Rect{X: x, Y: y, H: quietTall}
	if charm {
		y -= 6 + quietTall
		p.charm = ui.Rect{X: x, Y: y, H: quietTall}
	}
	if states {
		y -= 20
		p.states = y
	}
	if embers {
		y -= 36
		p.embers = y
	}
	p.top = y
	return p
}

// vitalsAt gives the bottom left as the game is now.
func (g *game) vitalsAt(w, h float32) vitalsPlan {
	d := g.dungeon
	return planVitals(g.mode, w, h, g.charmUse() != nil, len(g.shownVitals().states) > 0, d != nil && d.windsMost > 0)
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

// drawPlayerHealth draws the player's health: a slim bar with "100/100" in
// it at its right, what a ward still takes at its left, and over it the
// words for what a friend's skill gave.
func (s *scene) drawPlayerHealth(v vitals, now float64, p vitalsPlan) {
	k := s.hud
	most := max(1, v.most)
	share := float32(v.health) / float32(most)
	k.Box(p.bar.Inset(-1), ui.Well, ui.Border, ui.BorderWidth)
	k.BarTrail(p.bar, share, float32(v.loss.reach(v.health))/float32(most), healthColour(share, now))
	v.soothed.draw(k, p.bar, share, float32(most), now, s.still) // #670
	words := fmt.Sprintf("%d/%d", v.health, v.most)
	y := p.bar.Y + (p.bar.H-float32(ui.Body))/2 - 1
	k.Outline(p.bar.X+p.bar.W-8-k.Measure(words, ui.Body, ui.Strong), y, words, ui.Body, ui.Strong, ui.Text, 2)
	if v.ward > 0 {
		// A ward (#371 S3): the harm it still takes, in the sky blue of
		// heals and wards.
		k.Outline(p.bar.X+8, y, fmt.Sprintf("+%d", v.ward), ui.Body, ui.Strong, reviveSky, 2)
	}
	if len(v.states) > 0 {
		k.Outline(p.bar.X, p.states, strings.Join(v.states, "   "), ui.Body, ui.Strong, ui.Gold, 2)
	}
	// The harm of each hit taken rises from over the bar's middle, as a
	// blow's harm does over a thing, in danger red and at the size of
	// another player's blow: its place and colour tell it apart.
	middle := p.bar.X + p.bar.W/2
	for _, m := range v.marks {
		grow, rise, alpha := markLook(m.age)
		size := ui.Size(float32(harmTaken) * grow)
		colour, words := ui.Danger, fmt.Sprintf("-%d", m.harm)
		if m.heal {
			colour, words = ui.Good, fmt.Sprintf("+%d", m.harm) // healing (#168 item 2)
		}
		colour.A = uint8(255 * alpha)
		k.Outlined(middle+m.side-k.Measure(words, size, ui.Strong)/2, markTop(p.bar.Y, harmTaken, size, rise), words, size, ui.Strong, colour)
	}
}

// harmTaken is the size of the harm of a hit the player took.
const harmTaken = ui.Heading + 8

// heartSize is the box heartShape is drawn in.
const heartSize = 24

// heartShape is the outline of the heart in a box 24 across, and the
// heart inside it: the dark edge, then the red.
var heartShape = [2][][2]float32{
	{{12, 22}, {1, 11}, {1, 6}, {5, 2}, {9, 2}, {12, 6}, {15, 2}, {19, 2}, {23, 6}, {23, 11}},
	{{12, 19}, {3, 10}, {3, 7}, {6, 4}, {9, 4}, {12, 8}, {15, 4}, {18, 4}, {21, 7}, {21, 10}},
}

// drawHeartIn draws the heart in a box with an edge and a body of the
// colours given.
func drawHeartIn(scale float32, box ui.Rect, edge, body color.RGBA) {
	for i, c := range []color.RGBA{edge, body} {
		pts := heartShape[i]
		at := func(v [2]float32) rl.Vector2 {
			return rl.NewVector2((box.X+v[0]*box.W/heartSize)*scale, (box.Y+v[1]*box.H/heartSize)*scale)
		}
		mid := at([2]float32{12, 11})
		for j := range pts {
			a, b := at(pts[j]), at(pts[(j+1)%len(pts)])
			rl.DrawTriangle(mid, a, b, c)
			rl.DrawTriangle(mid, b, a, c)
		}
	}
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
// the middle of the box.
func rollGlyph(box rl.Rectangle, ink color.RGBA) {
	r := box.Width * 0.25
	centre := rl.NewVector2(box.X+box.Width/2, box.Y+box.Height/2)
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
