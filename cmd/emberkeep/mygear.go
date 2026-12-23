package main

import (
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the Character and Inventory menus share with the Hearth (#323,
// #337): putting a piece on, comparing it with the one worn, and the
// lists of pieces. The menus are drawn in rpgdraw.go.

const (
	packRowH   = 34 // a row of a list of pieces (the Hearth)
	packRowGap = 4
)

// gearView is the state of the gear in the Character and Inventory menus.
type gearView struct {
	page int
	// only shows the pieces for slot alone: a slot clicked on Character.
	only bool
	slot gear.Slot
}

// equipWords gives the button that puts a piece on: "Hold it" for a
// weapon, "Wear it" for the rest.
func equipWords(p gear.Piece) string {
	if p.Slot == gear.Weapon {
		return "Hold it"
	}
	return "Wear it"
}

// compared is one stat of a piece beside the one worn: its words, and
// whether it is better or weaker (both false: the same, or nothing worn).
type compared struct {
	name, value    string
	better, weaker bool
	nothingToMatch bool
}

// compare gives a piece's stats beside the one worn in its slot, as the
// keeper holding hand would have them. A weapon is compared as it would
// be held.
func compare(t *gear.Tuning, k gear.Kit, p gear.Piece, hand progress.Type) []compared {
	of := func(q gear.Piece) gear.Stats {
		if f, ok := q.WeaponType(); ok {
			return t.Of(q, f)
		}
		return t.Of(q, hand)
	}
	mine := of(p)
	worn, wearing := k.WornIn(p.Slot)
	was := gear.Stats{}
	if wearing {
		was = of(worn)
	}
	row := func(name, value string, now, before float64) compared {
		c := compared{name: name, value: value, nothingToMatch: !wearing || worn.ID == p.ID}
		if !c.nothingToMatch {
			c.better, c.weaker = now > before+1e-9, now < before-1e-9
		}
		return c
	}
	switch {
	case p.Slot == gear.Weapon:
		return []compared{row("Damage", fmt.Sprintf("+%.0f%%", mine.Damage), mine.Damage, was.Damage)}
	case p.Slot.Armour():
		return []compared{
			row("Armour", fmt.Sprintf("%.0f", mine.Armour), mine.Armour, was.Armour),
			row("Health", fmt.Sprintf("+%.0f", mine.Health), mine.Health, was.Health),
		}
	}
	return []compared{row("Ember Essence", fmt.Sprintf("+%.0f%%", mine.Essence), mine.Essence, was.Essence)}
}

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
	s.drawSlotIcon(p.Slot, ui.Rect{X: r.X + 6, Y: r.Y + 5, W: r.H - 10, H: r.H - 10}, p, qualityInk(p.Quality))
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

// drawArrow draws an arrow side across, up or down, its middle at x, y,
// in design units.
func drawArrow(scale, x, y, side float32, up bool, c color.RGBA) {
	h := side / 2
	tip, a, b := rl.NewVector2((x+h)*scale, (y-h)*scale), rl.NewVector2(x*scale, y*scale), rl.NewVector2((x+side)*scale, y*scale)
	stem := rl.NewRectangle((x+h-2)*scale, y*scale, 4*scale, h*scale)
	if !up {
		tip, a, b = rl.NewVector2((x+h)*scale, (y+h)*scale), rl.NewVector2((x+side)*scale, y*scale), rl.NewVector2(x*scale, y*scale)
		stem = rl.NewRectangle((x+h-2)*scale, (y-h)*scale, 4*scale, h*scale)
	}
	rl.DrawTriangle(tip, a, b, c)
	rl.DrawTriangle(tip, b, a, c)
	rl.DrawRectangleRec(stem, c)
}
