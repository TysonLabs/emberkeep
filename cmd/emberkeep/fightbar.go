package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The fighting bar is the action bar of fighting mode (action bar v2,
// 16 December 2026): a row of slots centred at the bottom, with no panel
// behind it. The basic attack comes first, then the four skill slots of
// the keeper's loadout (keys 1 to 4, #371), then the dodge. Empty slots
// are not drawn. See "Action bar" and "HUD" in docs/ui.md.

// slotKind is what a slot of the fighting bar holds.
type slotKind int

const (
	basicSlot slotKind = iota // the weapon's basic attack, on the attack button
	skillSlot                 // a skill, on its number key
	dodgeSlot                 // the dodge roll, on Shift
)

// fightSlot is one slot of the fighting bar.
type fightSlot struct {
	kind  slotKind
	skill int // for a skill: its place in the weapon, from 1
	// bar is a skill's slot of the bar, from 0: its key is 1 more.
	bar       int
	key, name string
}

// fightRow gives the slots of the fighting bar for a weapon in hand and
// its bar (combat.Weapon.Bar: the place of the skill in each slot, 0 for
// none). With no weapon only the dodge is left.
func fightRow(w *combat.Weapon, bar [progress.BarSlots]int) []fightSlot {
	var row []fightSlot
	if w != nil {
		row = append(row, fightSlot{kind: basicSlot, key: "LMB", name: w.Basic.Name})
		for i, n := range bar {
			if sk := w.Pick(n); n >= 1 && sk != nil {
				row = append(row, fightSlot{kind: skillSlot, skill: n, bar: i, key: fmt.Sprint(i + 1), name: sk.Name})
			}
		}
	}
	return append(row, fightSlot{kind: dodgeSlot, key: "Shift", name: "Dodge"})
}

// skillBar gives the skills on the fighting bar of the weapon in hand, by slot:
// from the keeper's loadout and weapon level, as the server has them
// (#371). Before the server has told the progress, the level is 1: the
// signature skill is on the bar.
func (g *game) skillBar() [progress.BarSlots]int {
	w := g.fight.Weapon()
	if w == nil {
		return [progress.BarSlots]int{}
	}
	c := g.progress.Character
	return w.Bar(max(1, c.Weapons[w.Kind].Level), c.Loadout[w.Kind])
}

// row gives the slots of the fighting bar now.
func (g *game) row() []fightSlot { return fightRow(g.fight.Weapon(), g.skillBar()) }

// fightSlots gives how many slots the fighting bar has now.
func (g *game) fightSlots() int { return len(g.row()) }

// held says whether slot i of the row is held down: by its key, or by the
// pointer's button pressed on it. keyDown reads a key.
func (sl fightSlot) held(i, onSlot int, left bool, keyDown func(int32) bool) bool {
	if left && onSlot == i+1 {
		return true
	}
	switch sl.kind {
	case skillSlot:
		return keyDown(int32(rl.KeyOne) + int32(sl.bar))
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
	_, again := g.fight.Pressing(sl.skill)
	if again {
		left, share = 0, 0 // it may be pressed again now (#469)
	}
	_, aimed := g.fight.Aimed()
	flash := g.refused.flashing(sl.skill)
	return ui.Action{
		Key: sl.key, Name: sl.name,
		Aimed:   aimed == sl.skill,
		Again:   again,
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
	row := g.row()
	boxes := ui.FightRow(len(row), k.W(), k.H())
	still := g.settings.ReducedMotion
	if g.spar == nil && g.at.realm != proto.Dungeon {
		// The mode pill is hidden in Sparring (decided 16 December 2026),
		// and in a dungeon, where there is no building (#324).
		s.drawModePill(g, boxes[0].Y-ui.FightPillRise)
	}
	left := rl.IsMouseButtonDown(rl.MouseButtonLeft)
	for i, sl := range row {
		box := boxes[i]
		var a ui.Action
		switch sl.kind {
		case basicSlot:
			a = ui.Action{Key: sl.key, Name: sl.name, Draw: s.icons.skill(sl.name)}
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
		if tip := sl.tip(g.fight.Weapon()); tip != "" {
			k.Tooltip(box, sl.name, tip)
		}
	}
	return boxes
}

// pillPart is a key and what it does, in the mode pill.
type pillPart struct{ key, text string }

// pillClear gives how far to the right the mode pill starts: in the middle,
// or past the keeper strip where a short row has them meet.
func pillClear(r, strip ui.Rect) float32 {
	if r.Y < strip.Y+strip.H && strip.Y < r.Y+r.H && r.X < strip.X+strip.W+ui.Grid {
		return strip.X + strip.W + ui.Grid
	}
	return r.X
}

// drawModePill draws the pill above the fighting bar, with its top at y:
// the mode, and the key that changes it to build mode, drawn dim where
// build mode is refused. While a skill is aimed it says how to use it and
// how to put it away, and the mode key is left out.
func (s *scene) drawModePill(g *game, y float32) {
	k := s.hud
	title, dot := "Fighting mode", ui.Copper
	parts := []pillPart{{modeKey, "Build mode"}}
	if _, aimed := g.fight.Aimed(); aimed > 0 {
		title, dot = "Aiming", ui.Gold
		parts = []pillPart{{"LMB", "Use"}, {"RMB", "Cancel"}}
	}
	const pad, dotSize = 2 * ui.Grid, 2 * ui.Grid
	wide := pad + dotSize + ui.Grid + k.Measure(title, ui.PillText, ui.Strong) + 3*ui.Grid
	for _, p := range parts {
		wide += 2*ui.Grid + k.KeyCapWidthIn(p.key, ui.PillText) + 6 + k.Measure(p.text, ui.PillText, ui.Strong)
	}
	r := ui.Rect{X: (k.W() - wide) / 2, Y: y, W: wide, H: ui.FightPillTall}
	r.X = pillClear(r, g.stripAt(k, k.W(), k.H()))
	k.Pill(r, ui.Border, 0)
	text := func(x float32, t string, c color.RGBA) float32 {
		k.Label(x, y+(r.H-float32(ui.PillText))/2, t, ui.PillText, ui.Strong, c)
		return k.Measure(t, ui.PillText, ui.Strong)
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
			x += k.KeyCapIn(x, y, p.key, ui.PillText, true)
			word = ui.TextDim
		} else {
			x += k.KeyCapIn(x, y, p.key, ui.PillText, false)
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
	k.PlainPanel(r)
	k.LabelIn(r, line, ui.Body, ui.Strong, ui.Text)
}

// fightBandTop gives the top of the fighting bar's mode pill on a screen
// h design units high. The prompts above the bar keep clear of it in both
// modes.
func fightBandTop(h float32) float32 { return ui.FightBand(1, 0, h).Y }

// tip gives a slot's tooltip: one line from the copy (#321), or for a skill
// with a Twist or its mastery the line of that. The skill's own line may not
// hold for it: a Window lets the keeper's bricks through, a Little Wall not.
func (sl fightSlot) tip(w *combat.Weapon) string {
	switch {
	case sl.kind == dodgeSlot:
		return "Roll out of the way!"
	case w == nil:
		return ""
	case sl.kind == basicSlot:
		return w.Basic.Note
	case sl.skill >= 1 && sl.skill <= len(w.Skills):
		return skillLine(w, sl.skill)
	}
	return ""
}

// skillLine says in one line what skill n of a weapon does as it is now: its
// Twist's words, or its mastery's, and its own with none.
func skillLine(w *combat.Weapon, n int) string {
	if t := w.Choice(w.Skills[n-1].Twist); t != nil && t.Skill == n {
		return t.Line
	}
	return w.Skills[n-1].Note
}
