package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Character and Inventory menus share with the Hearth (#323,
// #337): putting a piece on, comparing it with the one worn, and the
// lists of pieces. The menus are drawn in rpgdraw.go.

const (
	packRowH   = 34 // a row of a list of pieces (the Hearth)
	packRowGap = 4
)

// gearWhy says why gear cannot be changed now, or "".
func (g *game) gearWhy() string {
	switch {
	case g.clearing():
		return "Wear it when you are home!" // Dungeon Clear (#338)
	case g.at.realm == proto.Dungeon:
		return "Not inside a dungeon!" // #324
	case g.spar != nil:
		return "Not while fighting!"
	}
	return ""
}

// packTab draws a tab of the Backpack's groups and reports whether it was
// used. The open one is gold.
func (s *scene) packTab(r ui.Rect, words string, on bool) bool {
	k := s.hud
	used, over := k.Pressed(r, !on)
	body, edge, ink := ui.PanelRaised, ui.Border, ui.Text
	switch {
	case on:
		body, edge, ink = ui.Gold, ui.Gold, ui.TextOnLight
	case over:
		edge = ui.Gold
	}
	k.Box(r, body, edge, ui.BorderWidth)
	k.LabelIn(r, words, ui.Small, ui.Strong, ink)
	return used
}

// pieceRow draws a piece as a row of a list: its slot's picture, its
// quality word in its colour and its name, and its gild. It reports
// whether it was chosen.
func (s *scene) pieceRow(r ui.Rect, t *gear.Tuning, p gear.Piece, on bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
	if over || on {
		body, edge = ui.PanelActive, ui.Gold
	}
	if on {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	s.drawSlotIcon(p.Slot, ui.Rect{X: r.X + 6, Y: r.Y + 5, W: r.H - 10, H: r.H - 10}, p, qualityInk(p.Rarity))
	w := s.drawNamed(r.X+r.H+4, r.Y+(r.H-float32(ui.Small))/2-1, "", t, p, ui.Small, ui.Strong)
	s.drawGild(r.X+r.H+4+w+6, r.Y+(r.H-float32(ui.Small))/2-1, p.Gild)
	return used
}

// drawPager draws ‹ and › with "page / pages" between them, at x, y,
// across wide, and turns the page.
func (s *scene) drawPager(page *int, pages int, x, y, wide float32) {
	k := s.hud
	words := fmt.Sprintf("%d / %d", *page+1, pages)
	mid := x + wide/2
	k.Label(mid-k.Measure(words, ui.Small, ui.Plain)/2, y+6, words, ui.Small, ui.Plain, ui.TextDim)
	if k.ChoiceIf(ui.Rect{X: mid - 90, Y: y, W: 40, H: 28}, "‹", ui.Quiet, *page > 0, false) {
		*page--
	}
	if k.ChoiceIf(ui.Rect{X: mid + 50, Y: y, W: 40, H: 28}, "›", ui.Quiet, *page < pages-1, false) {
		*page++
	}
}

// drawFragmentRow draws the row of fragment icons, filled up to have,
// and "Fragments 6 / 10" under it (the copy shows both).
func (s *scene) drawFragmentRow(x, y float32, have, need int) {
	k := s.hud
	n := min(need, int(fragmentsWide))
	for i := range n {
		fx := x + float32(i)*24
		if i < have {
			drawFragment(k.Scale(), fx, y, 20, ui.Gold)
		} else {
			drawFragmentHole(k.Scale(), fx, y, 20, ui.TextDim)
		}
	}
	k.Label(x, y+30, fmt.Sprintf("Fragments %d / %d", have, need), ui.Body, ui.Strong, ui.Text)
}
