package main

import "github.com/TysonLabs/emberkeep/cmd/internal/ui"

// fineHelp is what the Guide's "Your land" page says of building in fine
// detail (#459 part 5): a key and what it does, one line each. The first
// is all a small player needs.
var fineHelp = []barKey{
	{key: "X", text: "Small Things: lamps, signs, doors and friends"},
	{key: "T", text: "Smaller brush: put two kinds of block in one"},
	{key: "N", text: "Hold it, and right click paints with your block"},
	{key: "G", text: "Turn what is in your hand. J flips it"},
	{key: "Arrows", text: "Move a small thing by a tiny step"},
	{key: "Ctrl+Z", text: "Undo. Ctrl+Y does it again"},
}

// Sizes, in design units.
const (
	fineHelpHead = 28
	fineHelpRow  = 26
	fineHelpKeys = 72 // the room for the key
)

// drawFineHelp draws those lines from (x, y).
func (s *scene) drawFineHelp(x, y float32) {
	k := s.hud
	k.Label(x, y, "Make it your own", ui.Heading, ui.Strong, ui.Gold)
	y += fineHelpHead
	for _, h := range fineHelp {
		k.KeyCap(x, y, h.key)
		k.Label(x+fineHelpKeys, y+(barHead-float32(ui.Body))/2, h.text, ui.Body, ui.Plain, ui.Text)
		y += fineHelpRow
	}
}
