package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sizes of the Codex, in design units, from the design.
const (
	codexWide    = 1100
	codexTall    = 640
	codexEdge    = 24  // from the panel's side to what is in it
	codexHead    = 76  // the header's height
	codexListW   = 280 // the category list
	codexRowH    = 40
	codexRowGap  = 6
	codexTileW   = 176
	codexTileH   = 128
	codexTileGap = 16
	codexCardW   = 320 // an entry's picture card
	codexPagerW  = 140
	codexPagerH  = 36
	codexSearchW = 320
	codexSearchH = 44
)

// blockNamed gives the block a Codex icon "block_<name>" shows, if any.
func blockNamed(icon string) (world.BlockID, bool) {
	name, ok := strings.CutPrefix(icon, "block_")
	if !ok {
		return 0, false
	}
	for b := world.BlockID(0); b.Known(); b++ {
		if b.String() == name {
			return b, true
		}
	}
	return 0, false
}

// drawEntryIcon draws an entry's icon in a square: a block's colour for a
// block, or the kit's icon.
func drawEntryIcon(k *ui.Kit, r ui.Rect, icon string, c color.RGBA) {
	if b, ok := blockNamed(icon); ok {
		in := r.Inset(r.W * 0.18)
		k.Swatch(in, atlas.Average(b.Tile(world.FaceTop)))
		return
	}
	k.Icon(r.X, r.Y, r.W, ui.IconNamed(icon), c)
}

// drawCodex draws the Codex pane.
func (s *scene) drawCodex(g *game) {
	k := s.hud
	v := &g.menu.codex
	cats := codexBook.Categories
	w := min(codexWide, k.W()-128) // the panel keeps 64 at each side
	h := min(codexTall, k.H()-48)
	p := ui.Rect{X: (k.W() - w) / 2, Y: (k.H() - h) / 2, W: w, H: h}
	k.SolidFrame(p)

	// The header: Back, the title, and the search box.
	if k.Choice(ui.Rect{X: p.X + codexEdge, Y: p.Y + 22, W: 96, H: 36}, "‹ Back", ui.Quiet, false) {
		g.codexBack()
		if g.menu.pane != paneCodex {
			return
		}
	}
	title := "CODEX"
	if v.entry != nil {
		title = "CODEX › " + strings.ToUpper(v.entry.Category.Name)
		k.Label(p.X+132, p.Y+26, title, ui.Dialog, ui.Display, ui.Gold)
	} else {
		k.Label(p.X+132, p.Y+22, title, ui.Title, ui.Display, ui.Gold)
	}
	sr := ui.Rect{X: p.X + p.W - codexEdge - codexSearchW, Y: p.Y + 18, W: codexSearchW, H: codexSearchH}
	if k.Search(sr, &v.text, v.on == onSearch && v.entry == nil, "Search the Codex") {
		v.entry, v.on = nil, onSearch
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	top := p.Y + codexHead + 16
	if len(cats) == 0 {
		k.Label(p.X+codexEdge, top, "The Codex is empty.", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	v.cat = min(max(v.cat, 0), len(cats)-1)

	if v.entry != nil {
		s.drawCodexPage(g, p, top)
		s.drawCodexHints(fmt.Sprintf("Back to %s", v.entry.Category.Name), true, len(links(v.entry, g.found)) > 0)
		return
	}

	// The categories.
	y := top
	for i, c := range cats {
		r := ui.Rect{X: p.X + codexEdge, Y: y, W: codexListW, H: codexRowH}
		n, all := c.Count(g.found)
		if s.codexRow(r, ui.IconNamed(c.Icon), c.Name, fmt.Sprintf("%d / %d", n, all), i == v.cat, v.on == onList && i == v.cat && g.menu.keys) {
			// A category click acts on that category, so it leaves search and
			// exposes the tiles the list selection controls.
			v.cat, v.tile, v.text, v.on = i, 0, "", onList
		}
		y += codexRowH + codexRowGap
	}

	// The right side: what search found, or the tiles of a category.
	x := p.X + codexEdge + codexListW + 48
	right := p.X + p.W - codexEdge
	if v.text != "" {
		s.drawCodexResults(g, x, top, right-x)
	} else {
		s.drawCodexTiles(g, cats[v.cat], x, top, right-x, p.Y+p.H-codexEdge)
	}
	back := g.backWords()
	if v.text != "" {
		back = "Clear search"
	}
	s.drawCodexHints(back, false, false)
}

// codexRow draws a row of a list: an icon, a name and a note at the right.
// It reports whether the pointer chose it.
func (s *scene) codexRow(r ui.Rect, icon ui.Icon, name, note string, selected, focused bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
	if over || selected {
		body, edge = ui.PanelActive, ui.Gold
	}
	if selected {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	if selected {
		k.Box(ui.Rect{X: r.X + width, Y: r.Y + 8, W: ui.RowBar, H: r.H - 16}, ui.Gold, ui.Gold, 0)
	}
	k.Icon(r.X+14, r.Y+(r.H-24)/2, 24, icon, ui.Gold)
	k.Label(r.X+52, r.Y+(r.H-float32(ui.Body))/2-1, name, ui.Body, ui.Strong, ui.Text)
	nw := k.Measure(note, ui.Small, ui.Plain)
	k.Label(r.X+r.W-14-nw, r.Y+(r.H-float32(ui.Small))/2-1, note, ui.Small, ui.Plain, ui.TextDim)
	if focused {
		k.Box(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, color.RGBA{}, ui.Gold, ui.SelectWidth)
	}
	return used
}

// drawCodexTiles draws a category's entries as tiles, a row at a time, so
// that the tile the keys are on shows.
func (s *scene) drawCodexTiles(g *game, c *codex.Category, x, y, wide, bottom float32) {
	k := s.hud
	v := &g.menu.codex
	k.Label(x, y, strings.ToUpper(c.Name), ui.Dialog, ui.Display, ui.Gold)
	n, all := c.Count(g.found)
	count := fmt.Sprintf("Found %d of %d", n, all)
	k.Label(x+wide-k.Measure(count, ui.Body, ui.Plain), y+6, count, ui.Body, ui.Plain, ui.TextDim)
	cols := max(1, int((wide+codexTileGap)/(codexTileW+codexTileGap)))
	v.cols = cols
	ty := y + 44
	tall := float32(codexTileH)
	if c.Entries[0].Hinted() {
		tall = hintTileH // all the mixes show at once (#483)
	}
	fits := max(1, int((bottom-ty+codexTileGap)/(tall+codexTileGap)))
	first := 0 // the first row shown
	if v.on == onTiles {
		first = max(0, v.tile/cols-fits+1)
	}
	for i, e := range c.Entries {
		row := i/cols - first
		if row < 0 || row >= fits {
			continue
		}
		r := ui.Rect{X: x + float32(i%cols)*(codexTileW+codexTileGap), Y: ty + float32(row)*(tall+codexTileGap), W: codexTileW, H: tall}
		mine := v.on == onTiles && i == v.tile
		tile := s.codexTile
		if e.Hinted() {
			tile = s.hintTile(g)
		}
		if tile(r, e, g.found[e.ID], mine, mine && g.menu.keys) {
			v.open(e)
		}
	}
	if rows := (len(c.Entries) + cols - 1) / cols; first+fits < rows {
		more := "More below"
		k.Label(x+(wide-k.Measure(more, ui.Small, ui.Plain))/2, bottom-float32(ui.Small), more, ui.Small, ui.Plain, ui.TextDim)
	}
}

// codexTile draws one tile, and reports whether the pointer opened it.
func (s *scene) codexTile(r ui.Rect, e *codex.Entry, found, selected, focused bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	body, edge, width := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
	if over || selected {
		body, edge = ui.PanelActive, ui.Gold
	}
	if selected {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	well := ui.Rect{X: r.X + (r.W-72)/2, Y: r.Y + 14, W: 72, H: 72}
	k.Box(well, ui.Well, ui.Border, ui.BorderWidth)
	name := "???"
	if found {
		drawEntryIcon(k, well.Inset(16), e.Icon, ui.Gold)
		name = e.Name
	} else {
		k.Label(well.X+(well.W-k.Measure("?", ui.Title, ui.Display))/2, well.Y+(well.H-float32(ui.Title))/2-4, "?", ui.Title, ui.Display, ui.Unknown)
		k.Icon(r.X+r.W-22, r.Y+8, 14, ui.IconLock, ui.TextDim)
	}
	for k.Measure(name, ui.Body, ui.Strong) > r.W-16 && len(name) > 1 {
		name = name[:len(name)-1]
	}
	k.Label(r.X+(r.W-k.Measure(name, ui.Body, ui.Strong))/2, r.Y+r.H-34, name, ui.Body, ui.Strong, ui.Text)
	if focused {
		k.Box(ui.Rect{X: r.X - 3, Y: r.Y - 3, W: r.W + 6, H: r.H + 6}, color.RGBA{}, ui.Gold, ui.SelectWidth)
	}
	return used
}

// drawCodexResults draws what search found, under the category of each.
func (s *scene) drawCodexResults(g *game, x, y, wide float32) {
	k := s.hud
	v := &g.menu.codex
	found := codexBook.Search(g.found, v.text)
	k.Label(x, y, "SEARCH", ui.Dialog, ui.Display, ui.Gold)
	y += 44
	if len(found) == 0 {
		k.Label(x, y, "Nothing found. Try another word.", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	var last *codex.Category
	for i, e := range found {
		if e.Category != last {
			last = e.Category
			k.Label(x, y, e.Category.Name, ui.Small, ui.Strong, ui.TextDim)
			y += 22
		}
		mine := v.on == onResults && i == v.hit
		if s.codexRow(ui.Rect{X: x, Y: y, W: min(wide, 560), H: codexRowH}, ui.IconNamed(e.Icon), e.Name, e.Summary, mine, mine && g.menu.keys) {
			v.open(e)
		}
		y += codexRowH + codexRowGap
	}
}

// drawCodexPage draws an entry's page: found or locked.
func (s *scene) drawCodexPage(g *game, p ui.Rect, top float32) {
	k := s.hud
	v := &g.menu.codex
	e := v.entry
	found := g.found[e.ID]
	bottom := p.Y + p.H - codexEdge
	card := ui.Rect{X: p.X + codexEdge, Y: top, W: codexCardW, H: bottom - codexPagerH - 12 - top}
	if e.Hinted() {
		s.drawHintPage(g, e, ui.Rect{X: card.X, Y: card.Y, W: p.W - 2*codexEdge, H: card.H})
	} else {
		k.Box(card, ui.Well, ui.Border, ui.BorderWidth)
	}
	x := card.X + card.W + 32
	wide := min(p.X+p.W-codexEdge-x, 720)
	y := top + 4
	if e.Hinted() {
		// It is drawn above: shapes and a riddle, or its picture.
	} else if found {
		art := ui.Rect{X: card.X + (card.W-120)/2, Y: card.Y + 64, W: 120, H: 120}
		if _, own := questPainted()[e.Art]; own {
			art = ui.Rect{X: card.X + 24, Y: card.Y + 32, W: card.W - 48, H: card.W - 48}
			drawQuestPicture(k, e.Art, art.X, art.Y, art.W, 1, 1)
		} else {
			drawEntryIcon(k, art, e.Icon, ui.Gold)
		}
		fy := card.Y + card.H - 16 - float32(len(e.Facts))*30
		for _, f := range e.Facts {
			k.Label(card.X+24, fy+6, f.Label, ui.Small, ui.Plain, ui.TextDim)
			k.Label(card.X+card.W-24-k.Measure(f.Value, ui.Body, ui.Strong), fy+4, f.Value, ui.Body, ui.Strong, ui.Text)
			k.Rule(card.X+24, fy+28, card.W-48)
			fy += 30
		}
		k.Label(x, y, e.Name, ui.Title, ui.Display, ui.Gold)
		y += 52
		cx := x
		for _, c := range e.Chips {
			cx += k.Chip(cx, y, c, ui.Gold) + 8
		}
		k.Chip(cx, y, "Found", ui.Good)
		y += 44
		if e.Struck != "" {
			k.Label(x, y, e.Struck, ui.Body, ui.Plain, ui.TextDim)
			k.Box(ui.Rect{X: x - 4, Y: y + float32(ui.Body)/2, W: k.Measure(e.Struck, ui.Body, ui.Plain) + 8, H: 2}, ui.Gold, ui.Gold, 0)
			y += 36
		}
		y += k.Lines(x, y, wide, e.Body, ui.Body, ui.Plain, ui.Text) + 20
		if len(e.Skills) > 0 {
			k.Label(x, y, "SKILLS", ui.Heading, ui.Display, ui.Gold)
			y += 32
			for i, sk := range e.Skills {
				r := ui.Rect{X: x + float32(i)*76, Y: y, W: 64, H: 64}
				k.Box(r, ui.Well, ui.Gold, ui.BorderWidth)
				k.Icon(r.X+16, r.Y+16, 32, ui.IconNamed(sk.Icon), ui.Gold)
				lw := k.Measure(sk.Name, ui.Small, ui.Plain)
				k.Label(r.X+(r.W-lw)/2, r.Y+72, sk.Name, ui.Small, ui.Plain, ui.Text)
			}
			y += 104
		}
		y = drawCodexTwists(k, x, y, wide, e)
		if len(e.SeeAlso) > 0 {
			k.Label(x, y, "SEE ALSO", ui.Heading, ui.Display, ui.Gold)
			y += 32
			cx, n := x, 0
			for _, id := range e.SeeAlso {
				to := codexBook.Entry(id)
				if to == nil {
					continue
				}
				can := g.found[id]
				name := "???"
				if can {
					name = to.Name
				}
				marked := can && v.on == onLinks && n == v.link
				if k.ChipButton(cx, y, name, can, marked) {
					v.open(to)
					return
				}
				if can {
					n++
				}
				cx += k.ChipWidth(name) + 8
			}
		}
	} else {
		q := "?"
		k.Label(card.X+(card.W-k.Measure(q, ui.Mark, ui.Display))/2, card.Y+card.H/2-120, q, ui.Mark, ui.Display, ui.Unknown)
		k.Icon(card.X+(card.W-32)/2, card.Y+card.H/2+20, 32, ui.IconLock, ui.TextDim)
		k.Label(x, y, "???", ui.Title, ui.Display, ui.TextDim)
		y += 52
		cx := x
		for _, c := range e.LockedChips {
			cx += k.Chip(cx, y, c, ui.TextDim) + 8
		}
		k.Chip(cx, y, "Not found yet", ui.TextDim)
		y += 52
		k.Label(x, y, "Not discovered yet", ui.Heading, ui.Strong, ui.Text)
		y += 30
		k.Label(x, y, howToFind(e), ui.Body, ui.Plain, ui.TextDim)
		y += 36
		if e.LockedHint != "" {
			inner := wide - 32
			tall := 48 + k.Lines(0, -1000, inner, e.LockedHint, ui.Body, ui.Plain, color.RGBA{})
			box := ui.Rect{X: x, Y: y, W: wide, H: tall}
			k.Box(box, ui.PanelRaised, ui.Border, ui.BorderWidth)
			k.Label(x+16, y+12, "HINT", ui.Body, ui.Display, ui.Gold)
			k.Lines(x+16, y+36, inner, e.LockedHint, ui.Body, ui.Plain, ui.Text)
		}
	}

	// The pager steps through the category, locked entries too.
	i, all := e.Index(), len(e.Category.Entries)
	py := bottom - codexPagerH
	if k.ChoiceIf(ui.Rect{X: p.X + codexEdge, Y: py, W: codexPagerW, H: codexPagerH}, "‹ Previous", ui.Quiet, i > 0, false) {
		v.open(e.Category.Entries[i-1])
	}
	if k.ChoiceIf(ui.Rect{X: p.X + p.W - codexEdge - codexPagerW, Y: py, W: codexPagerW, H: codexPagerH}, "Next ›", ui.Quiet, i+1 < all, false) {
		v.open(e.Category.Entries[i+1])
	}
	at := pageOf(e)
	k.Label(p.X+(p.W-k.Measure(at, ui.Small, ui.Plain))/2, py+(codexPagerH-float32(ui.Small))/2, at, ui.Small, ui.Plain, ui.TextDim)
}

// drawCodexHints draws the keys the Codex answers to.
func (s *scene) drawCodexHints(back string, page, linked bool) {
	if page {
		h := []menuHint{{key: "ESC", words: back}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Previous / Next"}}
		if linked {
			h = append(h, menuHint{key: "Tab", words: "See also"}, menuHint{key: "Enter", words: "Open link"})
		}
		s.drawHintRow(h)
		return
	}
	s.drawHintRow([]menuHint{
		{key: "ESC", words: back},
		{arrows: []ui.Arrow{ui.ArrowUp, ui.ArrowDown, ui.ArrowLeft, ui.ArrowRight}, words: "Move"},
		{key: "Enter", words: "Open"},
		{key: "Tab", words: "Search"},
		{key: "Mouse", words: "Click"},
	})
}
