package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The fighting bar is the action bar of fighting mode: the skills of the
// weapon in hand. See "Action bar" in docs/ui.md. A weapon has four
// skills in use; those it does not have yet are empty slots.
const fightSlots = ui.FightSlots

// drawFightBar draws the fighting bar: the mode, the basic attack's
// button, and a slot for each skill, with the aimed one marked and the
// wait of one just used counted down.
func (s *scene) drawFightBar(g *game) {
	k := s.hud
	p := planBar(fightSlots, k.W(), k.H())
	k.Panel(p.panel)

	// The first line: the mode and the basic attack's button. While a
	// skill is aimed it says how to use it and how to put it away. It is
	// in the bar, so that nothing lies over the shape on the ground.
	w := g.fight.Weapon()
	_, aimed := g.fight.Aimed()
	x := p.panel.X + barPad
	note := func(key, text string) {
		x += k.KeyCap(x, p.head, key) + 2*ui.Grid
		k.Label(x, p.head+(barHead-float32(ui.Body))/2, text, ui.Body, ui.Strong, ui.Text)
		x += k.Measure(text, ui.Body, ui.Strong) + 4*ui.Grid
	}
	switch {
	case aimed > 0:
		x += k.Tag(x, p.head, "AIMING", ui.Gold, ui.TextOnLight) + 3*ui.Grid
		note("LMB", "Use")
		note("RMB", "Cancel")
	default:
		x += k.Tag(x, p.head, "FIGHTING MODE", ui.Ember, ui.TextOnLight) + 3*ui.Grid
		if w != nil {
			note("LMB", w.Basic.Name)
		}
		// Not while a skill is aimed: that line needs the room, and the
		// player is busy with the skill.
		s.drawModeKey(p, "Build mode", g.ownLand())
	}

	for i, box := range p.slots {
		slot := ui.Slot{Key: fmt.Sprint(i + 1)}
		name := ""
		var left float64
		if w != nil && i < len(w.Skills) {
			name = w.Skills[i].Name
			var share float64
			left, share = g.fight.Waiting(i + 1)
			slot.Selected, slot.Cooling, slot.Draw = aimed == i+1, float32(share), shieldIcon
		}
		box.X += g.refused.shake(i + 1)
		k.Slot(box, slot)
		if left > 0 {
			ink := ui.Text
			if g.refused.flashing(i + 1) {
				ink = ui.White
			}
			k.LabelIn(box, fmt.Sprint(int(math.Ceil(left))), ui.Heading, ui.Strong, ink)
		}
		colour := ui.TextDim
		if slot.Selected {
			colour = ui.Gold
		}
		// A name wider than its slot is centred on it all the same.
		k.Label(box.X+(ui.SlotSize-k.Measure(name, ui.Small, ui.Plain))/2, p.names, name, ui.Small, ui.Plain, colour)
	}
}

// drawSaid draws the line last said to the player, above the action bar.
func (s *scene) drawSaid(line string) {
	k := s.hud
	p := planBar(fightSlots, k.W(), k.H())
	const h = 9 * ui.Grid
	wide := k.Measure(line, ui.Body, ui.Strong) + 2*barPad
	r := ui.Rect{X: (k.W() - wide) / 2, Y: p.panel.Y - 2*barGap - 2*h, W: wide, H: h}
	k.Panel(r)
	k.LabelIn(r, line, ui.Body, ui.Strong, ui.Text)
}

// shieldIcon draws the mark of the shield slam in a slot: a round shield
// with a boss, and the lines of a blow going out from it.
func shieldIcon(box rl.Rectangle) {
	cx, cy := box.X+box.Width*0.44, box.Y+box.Height/2
	r := box.Height * 0.36
	rl.DrawCircleV(rl.NewVector2(cx, cy), r, rl.NewColor(0x3E, 0x5F, 0x8A, 255))
	rl.DrawRing(rl.NewVector2(cx, cy), r*0.82, r, 0, 360, 32, rl.NewColor(0xB8, 0xBC, 0xC2, 255))
	rl.DrawCircleV(rl.NewVector2(cx, cy), r*0.26, rl.NewColor(0xD9, 0xA4, 0x41, 255))
	for _, a := range []float32{-0.5, 0, 0.5} {
		sin, cos := float32(math.Sin(float64(a))), float32(math.Cos(float64(a)))
		from := rl.NewVector2(cx+cos*r*1.15, cy+sin*r*1.15)
		to := rl.NewVector2(cx+cos*r*1.6, cy+sin*r*1.6)
		rl.DrawLineEx(from, to, box.Height*0.06, rl.NewColor(0xFF, 0x8A, 0x24, 255))
	}
}
