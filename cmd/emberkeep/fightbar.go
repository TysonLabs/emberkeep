package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
)

// The fighting bar is the action bar of fighting mode (action bar v2,
// 16 December 2026): a row of slots centred at the bottom, with no panel
// behind it. The basic attack comes first, then the weapon's skills, then
// the dodge. Slots a weapon does not have are not drawn. See "Action bar"
// and "HUD" in docs/ui.md.

// slotKind is what a slot of the fighting bar holds.
type slotKind int

const (
	basicSlot slotKind = iota // the weapon's basic attack, on the attack button
	skillSlot                 // a skill, on its number key
	dodgeSlot                 // the dodge roll, on Shift
)

// fightSlot is one slot of the fighting bar.
type fightSlot struct {
	kind      slotKind
	skill     int // for a skill: its place from 1
	key, name string
}

// fightRow gives the slots of the fighting bar for a weapon in hand. With
// no weapon only the dodge is left.
func fightRow(w *combat.Weapon) []fightSlot {
	var row []fightSlot
	if w != nil {
		row = append(row, fightSlot{kind: basicSlot, key: "LMB", name: w.Basic.Name})
		for i, sk := range w.Skills {
			row = append(row, fightSlot{kind: skillSlot, skill: i + 1, key: fmt.Sprint(i + 1), name: sk.Name})
		}
	}
	return append(row, fightSlot{kind: dodgeSlot, key: "Shift", name: "Dodge"})
}

// fightSlots gives how many slots the fighting bar has now.
func (g *game) fightSlots() int { return len(fightRow(g.fight.Weapon())) }

// held says whether slot i of the row is held down: by its key, or by the
// pointer's button pressed on it. keyDown reads a key.
func (sl fightSlot) held(i, onSlot int, left bool, keyDown func(int32) bool) bool {
	if left && onSlot == i+1 {
		return true
	}
	switch sl.kind {
	case skillSlot:
		return keyDown(int32(rl.KeyOne) + int32(sl.skill-1))
	case dodgeSlot:
		return keyDown(rl.KeyLeftShift) // the roll is on the left Shift only
	}
	return false
}

// waitSeconds gives the seconds of a wait as a slot shows them: rounded
// up, and none once it is over.
func waitSeconds(left float64) int {
	if !(left > 0) {
		return 0
	}
	return int(math.Ceil(left))
}

// skillAction gives how the slot of skill n looks now. still is reduced
// motion: a refused press then turns the edge red for the flash instead
// of shaking the slot.
func (g *game) skillAction(sl fightSlot, still bool) ui.Action {
	left, share := g.fight.Waiting(sl.skill)
	_, aimed := g.fight.Aimed()
	flash := g.refused.flashing(sl.skill)
	return ui.Action{
		Key: sl.key, Name: sl.name,
		Aimed:   aimed == sl.skill,
		Wait:    float32(share),
		Seconds: waitSeconds(left),
		Flash:   flash,
		Warn:    flash && still,
		Still:   still,
	}
}

// dodgeAction gives how the dodge's slot looks for a share of its wait
// left: a gold ring when a roll is ready, and a sweep that clears as the
// wait runs out. With reduced motion there is no sweep: the ring is dim
// while the dodge recharges, and gold at once when it is ready (design
// answer on #88).
func dodgeAction(sl fightSlot, wait float64, still bool) (ui.Action, color.RGBA) {
	sweep, ink := dodgeLook(wait, still)
	a := ui.Action{Key: sl.key, Name: sl.name, Ready: wait <= 0, Still: still}
	if sweep {
		a.Wait = float32(wait)
	}
	return a, ink
}

// drawFightBar draws the fighting bar and the mode pill above it, and
// gives the boxes of the slots, so that the HUD round it can be placed.
func (s *scene) drawFightBar(g *game) []ui.Rect {
	k := s.hud
	row := fightRow(g.fight.Weapon())
	boxes := ui.FightRow(len(row), k.W(), k.H())
	still := g.settings.ReducedMotion
	if g.spar == nil {
		// The mode pill is hidden in Sparring (decided 16 December 2026).
		s.drawModePill(g, boxes[0].Y-ui.FightPillRise)
	}
	left := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	for i, sl := range row {
		box := boxes[i]
		var a ui.Action
		switch sl.kind {
		case basicSlot:
			a = ui.Action{Key: sl.key, Name: sl.name, Draw: swingIcon}
		case skillSlot:
			a = g.skillAction(sl, still)
			a.Draw = s.icons.skill(sl.name)
			if !still {
				box.X += g.refused.shake(sl.skill)
			}
		case dodgeSlot:
			var ink color.RGBA
			a, ink = dodgeAction(sl, g.player.RollWait(), still)
			a.Draw = func(r rl.Rectangle, tint color.RGBA) { rollGlyph(r, ui.Tinted(ink, tint)) }
		}
		a.Pressed = sl.held(i, g.onSlot, left, rl.IsKeyDown)
		k.ActionSlot(box, a)
	}
	return boxes
}

// pillPart is a key and what it does, in the mode pill.
type pillPart struct{ key, text string }

// drawModePill draws the pill above the fighting bar, with its top at y:
// the mode, and the key that changes it to build mode, drawn dim where
// build mode is refused. While a skill is aimed it says how to use it and
// how to put it away, and the mode key is left out.
func (s *scene) drawModePill(g *game, y float32) {
	k := s.hud
	title, dot := "Fighting mode", ui.Ember
	parts := []pillPart{{modeKey, "Build mode"}}
	if _, aimed := g.fight.Aimed(); aimed > 0 {
		title, dot = "Aiming", ui.Gold
		parts = []pillPart{{"LMB", "Use"}, {"RMB", "Cancel"}}
	}
	const pad, dotSize = 2 * ui.Grid, 2 * ui.Grid
	wide := pad + dotSize + ui.Grid + k.Measure(title, ui.Small, ui.Strong) + 3*ui.Grid
	for _, p := range parts {
		wide += 2*ui.Grid + k.KeyCapWidth(p.key) + 6 + k.Measure(p.text, ui.Small, ui.Strong)
	}
	r := ui.Rect{X: (k.W() - wide) / 2, Y: y, W: wide, H: ui.FightPillTall}
	k.Pill(r, ui.Border, 0)
	text := func(x float32, t string, c color.RGBA) float32 {
		k.Label(x, y+(r.H-float32(ui.Small))/2, t, ui.Small, ui.Strong, c)
		return k.Measure(t, ui.Small, ui.Strong)
	}
	x := r.X + pad
	k.Dot(x+dotSize/2, y+r.H/2, dotSize, dot, dot, 0)
	x += dotSize + ui.Grid
	x += text(x, title, ui.Text)
	can := g.ownLand()
	for _, p := range parts {
		x += 2 * ui.Grid
		word := ui.Text
		if p.key == modeKey && !can {
			x += k.KeyCapOff(x, y, p.key)
			word = ui.TextDim
		} else {
			x += k.KeyCap(x, y, p.key)
		}
		x += 6
		x += text(x, p.text, word)
	}
}

// drawSaid draws the line last said to the player, above the action bar.
func (s *scene) drawSaid(line string) {
	k := s.hud
	const h = 9 * ui.Grid
	wide := k.Measure(line, ui.Body, ui.Strong) + 2*barPad
	prompt := ui.PromptAbove(fightBandTop(k.H()), 0, k.W())
	r := ui.Rect{X: (k.W() - wide) / 2, Y: prompt.Y - barGap - h, W: wide, H: h}
	k.Panel(r)
	k.LabelIn(r, line, ui.Body, ui.Strong, ui.Text)
}

// fightBandTop gives the top of the fighting bar's mode pill on a screen
// h design units high. The prompts above the bar keep clear of it in both
// modes.
func fightBandTop(h float32) float32 { return ui.FightBand(1, 0, h).Y }

// swingIcon draws the mark of a swing of the sword: a pale arc of the
// blow behind a sword held to strike. It stands in until the icon is
// drawn (design calls the mock-up's a placeholder).
func swingIcon(box rl.Rectangle, tint color.RGBA) {
	u := box.Width / 48
	at := func(x, y float32) rl.Vector2 { return rl.NewVector2(box.X+x*u, box.Y+y*u) }
	out := ui.Tinted(ui.Ground, tint)
	blade := ui.Tinted(ui.Text, tint)
	guard := ui.Tinted(ui.Gold, tint)
	trail := ui.Tinted(color.RGBA{0xFF, 0xF4, 0xDC, 0xFF}, tint)
	rl.DrawRing(at(17, 19), 8*u, 16*u, 150, 265, 24, out)
	rl.DrawRing(at(17, 19), 11*u, 15*u, 152, 263, 24, trail)
	rl.DrawLineEx(at(12, 38), at(36, 12), 8*u, out)
	rl.DrawLineEx(at(13, 37), at(35, 13), 4*u, blade)
	tip := [3]rl.Vector2{at(34, 14), at(39, 9), at(37, 16)}
	rl.DrawTriangle(tip[0], tip[1], tip[2], blade)
	rl.DrawTriangle(tip[0], tip[2], tip[1], blade)
	rl.DrawLineEx(at(9, 30), at(19, 40), 6*u, out)
	rl.DrawLineEx(at(10, 31), at(18, 39), 3*u, guard)
	rl.DrawLineEx(at(12, 38), at(8, 43), 5*u, out)
	rl.DrawLineEx(at(12, 38), at(8, 43), 2*u, guard)
}
