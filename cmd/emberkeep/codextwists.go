package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Codex says what each Twist and mastery of a weapon does (#482), in the
// same words as the choice screen: they are read from weapons.json, so the
// two never differ.

// codexTwist is one skill with the Twists or masteries that change it.
type codexTwist struct {
	skill   string
	choices []combat.Twist
}

// codexTwists gives a weapon's page its Twists, in the order they open. A
// page that lists skills of its own has no room for them, and shows none.
func codexTwists(e *codex.Entry) (out []codexTwist) {
	f, ok := codexWeapon(e)
	if !ok || len(e.Skills) > 0 {
		return nil
	}
	w := combat.Of(f)
	for at := range progress.TwistMastery + 1 {
		t := codexTwist{}
		for _, c := range w.Choices(at) {
			if c.Built {
				t.skill = w.Pick(c.Skill).Name
				t.choices = append(t.choices, c)
			}
		}
		if len(t.choices) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// codexWeapon gives the weapon a Codex page is about.
func codexWeapon(e *codex.Entry) (progress.Type, bool) {
	for f := progress.Type(0); f < progress.Types; f++ {
		if e.Unlock.Type == codex.HoldWeapon && e.ID == e.Unlock.Target && f.ID() == e.ID && f.Built() {
			return f, true
		}
	}
	return 0, false
}

// meetWeapon finds the page of a weapon held.
func (g *game) meetWeapon(f progress.Type) {
	if e := codexBook.Entry(f.ID()); f.Built() && e != nil && !g.found[e.ID] {
		g.meet(codex.HoldWeapon, f.ID())
	}
}

// drawCodexTwists draws a weapon's Twists and gives where the page goes on.
func drawCodexTwists(k *ui.Kit, x, y, wide float32, e *codex.Entry) float32 {
	rows := codexTwists(e)
	if len(rows) == 0 {
		return y
	}
	k.Label(x, y, "TWISTS", ui.Heading, ui.Display, ui.Gold)
	y += 32
	const skillW, nameW, line = 124, 140, 21
	for _, r := range rows {
		k.Label(x, y, r.skill, ui.Small, ui.Plain, ui.TextDim)
		for _, c := range r.choices {
			k.Label(x+skillW, y, c.Name, ui.Small, ui.Strong, ui.Gold)
			k.Label(x+skillW+nameW, y, c.Line, ui.Small, ui.Plain, ui.Text)
			y += line
		}
		y += 7
	}
	return y + 8
}
