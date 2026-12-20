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

// The My Gear pane (#323): the seven slots on a paper doll at the left,
// the Backpack in the middle, and the piece chosen at the right, compared
// with the one worn in its slot. It opens from a button on the Progress
// pane, beside Skills & Perks: the game menu has no room for an eighth row
// (menu_test.go). See "My Gear" in docs/ui.md.

const (
	dollW      = 268 // the paper doll's width
	dollTile   = 56  // a slot's tile
	dollPitch  = 96  // from one slot to the next, down
	packW      = 300 // the Backpack's width
	packRowH   = 34  // a row of the Backpack
	packRowGap = 4
)

// packGroup is a group of the Backpack: its tab.
type packGroup int

const (
	packWeapons packGroup = iota
	packArmour
	packMaterials
	packEssence
	packFragments
	packEmbers
	packGroups
)

// packGroupNames are the groups' tabs, in the copy's words.
var packGroupNames = [packGroups]string{"Weapons", "Armour", "Materials", "Ember Essence", "Fragments", "Embers"}

// gearView is the My Gear pane's state.
type gearView struct {
	sel   uint32 // the piece chosen, 0 for none
	group packGroup
	page  int
}

// dollSlots are where each slot is on the paper doll: the column (0 left,
// 1 right) and the row.
var dollSlots = [gear.Slots]struct{ col, row int }{
	gear.Head:   {0, 0},
	gear.Chest:  {0, 1},
	gear.Arms:   {0, 2},
	gear.Legs:   {0, 3},
	gear.Weapon: {1, 0},
	gear.Hands:  {1, 1},
	gear.Charm:  {1, 2},
}

// openGear opens My Gear, from the Progress pane.
func (g *game) openGear() {
	g.menu.pane = paneGear
	g.menu.gear = gearView{}
}

// equipWords gives the button that puts a piece on: "Hold it" for a
// weapon, "Wear it" for the rest.
func equipWords(p gear.Piece) string {
	if p.Slot == gear.Weapon {
		return "Hold it"
	}
	return "Wear it"
}

// packed gives the pieces of the Backpack in a group: weapons, or armour
// and charms.
func packed(k gear.Kit, group packGroup) []gear.Piece {
	var out []gear.Piece
	for _, p := range k.Pack() {
		if (p.Slot == gear.Weapon) == (group == packWeapons) {
			out = append(out, p)
		}
	}
	return out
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
func compare(t *gear.Tuning, k gear.Kit, p gear.Piece, hand progress.Family) []compared {
	of := func(q gear.Piece) gear.Stats {
		if f, ok := q.Family(); ok {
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
	case g.at.realm == proto.Dungeon:
		return "Not inside a dungeon!" // #324
	case g.spar != nil:
		return "Not while fighting!"
	}
	return ""
}

// drawGear draws the My Gear pane.
func (s *scene) drawGear(g *game) {
	p, back := s.paneFrame("MY GEAR", "")
	if back {
		g.menu.pane = paneProgress // My Gear opens from Progress
		return
	}
	t, kit, v := gear.Built(), g.kit(), &g.menu.gear
	if _, ok := kit.Piece(v.sel); !ok {
		v.sel = 0
	}
	top := p.Y + codexHead + 20
	left := p.X + codexEdge
	s.drawDoll(g, t, kit, left, top)
	x := left + dollW + 16
	s.drawPack(g, t, kit, x, top, p.Y+p.H-codexEdge)
	x += packW + 16
	s.drawChosen(g, t, kit, x, top, p.X+p.W-codexEdge-x)
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Progress"}, {key: "Mouse", words: "Click"}})
}

// drawDoll draws the paper doll: a figure, and the seven slots round it,
// each with its picture, its name and the quality word of what is worn.
func (s *scene) drawDoll(g *game, t *gear.Tuning, kit gear.Kit, x, y float32) {
	k := s.hud
	v := &g.menu.gear
	// The figure, plain, between the columns.
	cx := x + dollW/2
	shade := ui.PanelRaised
	sc := k.Scale()
	rl.DrawCircleV(rl.NewVector2(cx*sc, (y+34)*sc), 22*sc, shade)
	k.Box(ui.Rect{X: cx - 30, Y: y + 62, W: 60, H: 130}, shade, shade, 0)
	k.Box(ui.Rect{X: cx - 48, Y: y + 66, W: 16, H: 110}, shade, shade, 0)
	k.Box(ui.Rect{X: cx + 32, Y: y + 66, W: 16, H: 110}, shade, shade, 0)
	k.Box(ui.Rect{X: cx - 28, Y: y + 196, W: 24, H: 150}, shade, shade, 0)
	k.Box(ui.Rect{X: cx + 4, Y: y + 196, W: 24, H: 150}, shade, shade, 0)
	for slot := gear.Slot(0); slot < gear.Slots; slot++ {
		at := dollSlots[slot]
		mid := x + 46
		if at.col == 1 {
			mid = x + dollW - 46
		}
		r := ui.Rect{X: mid - dollTile/2, Y: y + float32(at.row)*dollPitch, W: dollTile, H: dollTile}
		worn, ok := kit.WornIn(slot)
		used, over := k.Pressed(r, ok)
		edge, width, ink := ui.Border, float32(ui.BorderWidth), ui.TextDim
		if ok {
			edge, ink = qualityInk(worn.Quality), qualityInk(worn.Quality)
		}
		body := ui.PanelRaised
		if over || ok && v.sel == worn.ID {
			body = ui.PanelActive
		}
		if ok && v.sel == worn.ID {
			width = ui.SelectWidth
		}
		k.Box(r, body, edge, width)
		if !ok {
			ink.A = 0x80
		}
		s.drawSlotIcon(slot, r.Inset(8), worn, ink)
		if ok {
			s.drawGild(r.X+r.W-18, r.Y+2, worn.Gild)
		}
		name := t.SlotList[slot].Name
		k.Label(mid-k.Measure(name, ui.Small, ui.Plain)/2, r.Y+r.H+3, name, ui.Small, ui.Plain, ui.TextDim)
		q, qi := "Empty", ui.TextDim
		if ok {
			q, qi = t.Qualities[worn.Quality].Name, qualityInk(worn.Quality)
		}
		k.Label(mid-k.Measure(q, ui.Small, ui.Strong)/2, r.Y+r.H+19, q, ui.Small, ui.Strong, qi)
		if used {
			v.sel = worn.ID
		}
	}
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

// drawPack draws the Backpack: its groups' tabs, then the group open.
func (s *scene) drawPack(g *game, t *gear.Tuning, kit gear.Kit, x, y, bottom float32) {
	k := s.hud
	v := &g.menu.gear
	k.Label(x, y, "BACKPACK", ui.Heading, ui.Display, ui.Gold)
	count := fmt.Sprintf("%d / %d", len(kit.Pack()), t.PackSize)
	k.Label(x+packW-k.Measure(count, ui.Small, ui.Plain), y+6, count, ui.Small, ui.Plain, ui.TextDim)
	y += 32
	tabW := float32(packW-2*6) / 3
	for i := packGroup(0); i < packGroups; i++ {
		r := ui.Rect{X: x + float32(i%3)*(tabW+6), Y: y + float32(i/3)*32, W: tabW, H: 28}
		if s.packTab(r, packGroupNames[i], v.group == i) {
			v.group, v.page = i, 0
		}
	}
	y += 2*32 + 8
	switch v.group {
	case packWeapons, packArmour:
		pieces := packed(kit, v.group)
		per := max(1, int((bottom-y-36)/(packRowH+packRowGap)))
		pages := max(1, (len(pieces)+per-1)/per)
		v.page = min(v.page, pages-1)
		if len(pieces) == 0 {
			k.Label(x, y+8, "Nothing here yet.", ui.Small, ui.Plain, ui.TextDim)
		}
		for i := v.page * per; i < min(len(pieces), (v.page+1)*per); i++ {
			pc := pieces[i]
			r := ui.Rect{X: x, Y: y, W: packW, H: packRowH}
			if s.pieceRow(r, t, pc, v.sel == pc.ID) {
				v.sel = pc.ID
			}
			y += packRowH + packRowGap
		}
		if pages > 1 {
			s.drawPager(&v.page, pages, x, bottom-28, packW)
		}
	case packMaterials:
		some := false
		for _, m := range t.Materials {
			n := kit.Materials[m.ID]
			if n == 0 {
				continue
			}
			some = true
			drawMaterial(k.Scale(), x+4, y+4, 24, ui.Cream)
			k.Label(x+40, y+6, m.Name, ui.Body, ui.Plain, ui.Text)
			c := fmt.Sprint(n)
			k.Label(x+packW-k.Measure(c, ui.Body, ui.Strong), y+6, c, ui.Body, ui.Strong, ui.Text)
			y += packRowH
		}
		if !some {
			k.Label(x, y+8, "Nothing here yet.", ui.Small, ui.Plain, ui.TextDim)
		}
	case packEssence:
		drawEssence(k.Scale(), x+4, y+4, 32, ui.Gold)
		k.Label(x+48, y+8, fmt.Sprint(kit.Essence), ui.Title, ui.Strong, ui.Text)
		k.Lines(x, y+56, packW, "Makes and gilds gear at the Hearth.", ui.Small, ui.Plain, ui.TextDim)
	case packFragments:
		s.drawFragmentRow(x, y, kit.Fragments, t.ForgeFragments)
		k.Lines(x, y+64, packW, "Collect fragments to forge Ember-Forged gear!", ui.Small, ui.Plain, ui.TextDim)
	case packEmbers:
		drawEssence(k.Scale(), x+4, y+4, 32, ui.Cream)
		k.Label(x+48, y+8, fmt.Sprintf("Spring Ember %d", kit.Embers), ui.Heading, ui.Strong, ui.Text)
	}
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

// drawChosen draws the piece chosen: its quality and name, its stats
// beside the one worn, "Better" or "Weaker", and Wear it or Hold it.
func (s *scene) drawChosen(g *game, t *gear.Tuning, kit gear.Kit, x, y, wide float32) {
	k := s.hud
	p, ok := kit.Piece(g.menu.gear.sel)
	if !ok {
		k.Lines(x, y+4, wide, "Pick a piece to see it.", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	k.Label(x, y, t.Qualities[p.Quality].Name, ui.Heading, ui.Strong, qualityInk(p.Quality))
	y += 26
	y += k.Lines(x, y, wide, t.Plain(p), ui.Heading, ui.Strong, ui.Text) + 2
	k.Label(x, y, t.SlotList[p.Slot].Name, ui.Small, ui.Plain, ui.TextDim)
	s.drawGild(x+k.Measure(t.SlotList[p.Slot].Name, ui.Small, ui.Plain)+8, y, p.Gild)
	y += 24
	hand := g.inHand()
	if gear.OffFamily(p, hand) {
		y += k.Lines(x, y, wide, "Fits, but a bit weaker.", ui.Small, ui.Strong, ui.Text) + 6
	}
	for _, c := range compare(t, kit, p, hand) {
		r := ui.Rect{X: x, Y: y, W: wide, H: 52}
		k.Box(r, ui.PanelRaised, ui.PanelRaised, 0)
		k.Label(r.X+12, r.Y+6, c.name, ui.Small, ui.Plain, ui.TextDim)
		k.Label(r.X+12, r.Y+24, c.value, ui.Heading, ui.Strong, ui.Text)
		switch {
		case c.better:
			s.drawCompare(r.X+r.W-12, r.Y+26, "Better", true)
		case c.weaker:
			s.drawCompare(r.X+r.W-12, r.Y+26, "Weaker", false)
		}
		y += 60
	}
	y += 4
	why := g.gearWhy()
	if kit.IsWorn(p.ID) {
		words := "Worn"
		if p.Slot == gear.Weapon {
			words = "In your hands"
		}
		k.Label(x, y+12, words, ui.Body, ui.Strong, ui.Gold)
	} else if k.Button(ui.Rect{X: x, Y: y, W: min(wide, 200), H: ui.ButtonHeight}, equipWords(p), ui.Primary, why == "") {
		g.tell(proto.Equip{Piece: p.ID})
	}
	y += ui.ButtonHeight + 8
	said := why
	if said == "" {
		said = g.gear.said
	}
	if said != "" {
		k.Lines(x, y, wide, said, ui.Small, ui.Strong, ui.Text)
	}
}

// drawCompare draws "Better" with a green up arrow, or "Weaker" with a
// plain down arrow, its right end at x, its middle at y. The word is
// always there: the colour is never the only sign.
func (s *scene) drawCompare(x, y float32, word string, up bool) {
	k := s.hud
	w := k.Measure(word, ui.Small, ui.Strong)
	k.Label(x-w, y-float32(ui.Small)/2-1, word, ui.Small, ui.Strong, ui.Text)
	ax := x - w - 18
	ink := ui.Text
	if up {
		ink = ui.Good
	}
	drawArrow(k.Scale(), ax, y, 12, up, ink)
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
