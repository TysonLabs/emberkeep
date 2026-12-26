package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Build Library (#311, #637): one picker for everything the build bar can
// hold, in tabs. The picture tabs (Favorites, Furniture, Doors & Windows,
// Building Blocks and one for each place of the world) hold what the game
// gives every player, by what it is for: see libtabs.go. My Blocks and
// Blueprints hold what the player made. X (or the
// Library button at the right end of the bar) opens it in build mode;
// X, Esc or a click outside it closes it. The bar stays shown under it. A
// click on a picture puts the thing in hand and closes the Library; a click
// on one of the player's own waits for a click on a slot. Anything can also
// be dragged onto a slot, or pointed at and put in one with 1 to 8. See
// "Build Library" in docs/ui.md.

// libraryKey opens and closes the Build Library. It was the key that
// showed the blueprints on the bar before #311.
const libraryKey = "X"

// library is the Build Library's state.
type library struct {
	open bool
	tab  libTab
	// held is the item clicked, waiting for a click on a slot.
	held    proto.BarSlot
	holding bool
	// skipButtonRelease is set when the bar's Library button opens this
	// menu on a press. Its matching release must not close the menu again.
	skipButtonRelease bool
	// A press on an item is a drag once the pointer moves: pressed is the
	// item and from where the press began.
	pressed  proto.BarSlot
	pressing bool
	dragging bool
	from     [2]float32
	scroll   int // the first row shown
}

// dragFrom is how far the pointer moves, in design units, before a press
// on an item becomes a drag.
const dragFrom = 6

// toggleLibrary opens the Build Library on the tab it last showed, or
// closes it. Favorites with nothing in it gives way to Building Blocks. It opens only in build mode, with no other menu open.
func (g *game) toggleLibrary() {
	if g.library.open {
		g.closeLibrary()
		return
	}
	if g.mode != building || g.inMenu() || g.busy() {
		return
	}
	g.library = library{open: true, tab: g.library.tab}
	if g.library.tab == libFavorites && len(g.favoriteSections()) == 0 {
		g.library.tab = libBuilding
	}
	g.pasting = false
	g.said, g.saidFor = "", 0 // a line from before would cover its names
}

// openLibraryButton opens the Library from its bar button. The button is
// handled on the press while play is still active; when the button is
// still down (or raylib has a release for this frame), remember that press
// so drawLibrary does not treat its release as a second use. A complete
// quick click caught only by takeClicks has no later release to skip.
func (g *game) openLibraryButton(releasePending bool) {
	g.toggleLibrary()
	if g.library.open && releasePending {
		g.library.skipButtonRelease = true
	}
}

// releaseLibraryPointer handles a mouse release while the Library is
// open. The release that completes the button press which opened it is
// consumed; a later release over the button closes it.
func (g *game) releaseLibraryPointer(overButton bool) {
	skip := g.library.skipButtonRelease
	g.library.skipButtonRelease = false
	if overButton && !g.library.pressing && !skip {
		g.closeLibrary()
	}
}

// closeLibrary closes the Build Library. The click that closed it is not
// also a blow or a block.
func (g *game) closeLibrary() {
	if !g.library.open {
		return
	}
	g.library = library{tab: g.library.tab}
	g.settle()
}

// putOnBar puts an item in the bar's slot i, chooses that slot and asks
// the server to keep the bar.
func (g *game) putOnBar(i int, item proto.BarSlot) {
	if i < 0 || i >= barSlots {
		return
	}
	bar := g.bar
	bar[i] = item
	g.setBar(bar)
	g.pickBar(i)
	g.library.holding = false
}

// resetBar puts the 8 built-in blocks back on the bar.
func (g *game) resetBar() {
	g.setBar(proto.DefaultBar())
	g.pickBar(g.slot)
	g.library.holding = false
}

// libraryItems gives what a tab holds: the player's painted own blocks,
// their filled blueprint slots, in slot order, or the pictures of a tab of
// the game's own things (librarySections).
func (g *game) libraryItems(t libTab) []proto.BarSlot {
	var out []proto.BarSlot
	switch t {
	case libMine:
		for i := range world.CustomSlots {
			if _, b := g.mine(i); b != nil {
				out = append(out, proto.BarSlot{Kind: proto.BarMyBlock, Index: i})
			}
		}
	case libPlans:
		for i, sh := range g.blueprints {
			if sh != nil {
				out = append(out, proto.BarSlot{Kind: proto.BarBlueprint, Index: i})
			}
		}
	default:
		for _, s := range g.librarySections(t) {
			out = append(out, s.items...)
		}
	}
	return out
}

// earnedOf gives the kinds of a group that the player may put down: those a
// quest gives are there once it gave them (fitting.Spec.Earned).
func (g *game) earnedOf(group fitting.Group) fitting.Group {
	var kinds []fitting.Spec
	for _, s := range group.Kinds {
		if s.Earned == "" || g.opened(s.Earned) {
			kinds = append(kinds, s)
		}
	}
	group.Kinds = kinds
	return group
}

// libraryKeys does what the keys do while the Build Library is open: 1 to
// 8 put the item currently pointed at, or else the item clicked, in that
// slot. drawLibrary passes this frame's pointer target, rather than the
// previous frame's, so a key pressed as the pointer moves cannot use a
// stale item.
func (g *game) libraryKeys(hover proto.BarSlot, hovering bool, pressed func(i int) bool) {
	for i := range barSlots {
		if !pressed(i) {
			continue
		}
		switch {
		case hovering:
			g.putOnBar(i, hover)
		case g.library.holding:
			g.putOnBar(i, g.library.held)
		}
	}
}

// paintNewBlock leaves the Library for the painter, on the first own
// block slot that is not painted.
func (g *game) paintNewBlock() {
	slot := -1
	for i := range world.CustomSlots {
		if _, b := g.mine(i); b == nil {
			slot = i
			break
		}
	}
	if slot < 0 {
		g.say(fmt.Sprintf("All %d My Blocks are painted: forget one in the Game Guide", world.CustomSlots))
		return
	}
	g.closeLibrary()
	g.toggleGuide()
	if g.at.menu {
		g.guide.entry = guideMyBlocks
		g.myPage.chosen = slot
		g.openPainter(slot)
	}
}

// openWorkshop leaves the Library for the player's workshop.
func (g *game) openWorkshop() {
	g.closeLibrary()
	g.travel(proto.Workshop)
}

// The Build Library's layout, in design units: above the bar and wider than
// it, two rows of tabs over the pictures of one of them.
const (
	libWide    = 880
	libTabCols = 6 // to a row; Reset bar is the last cell
	libTabH    = 36
	libTitleH  = 40
	libHead    = libTitleH + 2*(libTabH+ui.BarGap) // the title and the tabs
	libFoot    = 28                                // the line under all of it
	libAbove   = 12                                // between the Library and the bar
	libTopRoom = 12                                // between the screen's top and the Library
	// A picture tab: rows of 6 under small headings, and the strip of
	// favorites under them.
	smallCols  = 6
	smallThumb = 88
	smallRow   = smallThumb + 6*ui.Grid
	libHeading = 22
	libMaxBody = 3*smallRow + 2*libHeading
	libStrip   = libQuick + 2*ui.Grid
	libQuick   = 44 // a picture of the strip
	libStar    = 28 // the star in a picture's corner, and where a click meets it
	// My Blocks and Blueprints: a grid of the bar's slots.
	libCols    = 8
	libRow     = ui.SlotSize + ui.Grid + 4*ui.Grid + ui.BarGap
	libMinRows = 2
	libMaxRows = 3
)

// The lines under the pictures; libMore ends one when there are more rows.
const (
	libHint      = "Drag onto the bar, click then a slot, or point and press 1-8"
	libSmallHint = "Click a picture, then point at your land. Stars go in Favorites"
	libMore      = ". Turn the wheel for more"
	libNoStars   = "Star things you like and they show up here."
)

// libraryPlan is where the Library's parts go.
type libraryPlan struct {
	panel ui.Rect
	tabs  [libTabs]ui.Rect
	reset ui.Rect
	// body holds a picture tab's pictures, and full is body with the
	// strip's room, for a tab that has no strip.
	body, full ui.Rect
	pitch      float32   // from one picture to the next
	quick      []ui.Rect // the strip's pictures
	cells      []ui.Rect // the grid's slots of the player's own, rows from the top
	rows       int
	foot       float32
}

// planLibrary lays the Library out above a bar on a screen of w by h.
func planLibrary(w, h float32) libraryPlan {
	bar := planBar(barCells, w, h)
	const around = libHead + libStrip + libFoot
	body := min(bar.panel.Y-libAbove-libTopRoom-around, libMaxBody)
	p := libraryPlan{}
	p.panel = ui.Rect{X: (w - libWide) / 2, Y: bar.panel.Y - libAbove - around - body, W: libWide, H: around + body}
	x, inner := p.panel.X+barPad, p.panel.W-2*barPad
	tab := func(i int) ui.Rect {
		wide := (inner - (libTabCols-1)*ui.BarGap) / libTabCols
		return ui.Rect{
			X: x + float32(i%libTabCols)*(wide+ui.BarGap), Y: p.panel.Y + libTitleH + float32(i/libTabCols)*(libTabH+ui.BarGap),
			W: wide, H: libTabH,
		}
	}
	for t := range p.tabs {
		p.tabs[t] = tab(t)
	}
	p.reset = tab(int(libTabs))
	p.body = ui.Rect{X: x, Y: p.panel.Y + libHead, W: inner, H: body}
	p.full = p.body
	p.full.H += libStrip
	p.pitch = inner / smallCols
	for at := float32(0); at+libQuick <= inner; at += libQuick + ui.BarGap {
		p.quick = append(p.quick, ui.Rect{X: x + at, Y: p.body.Y + body + ui.Grid, W: libQuick, H: libQuick})
	}
	p.rows = min(max(int(p.full.H/libRow), libMinRows), libMaxRows)
	for r := range p.rows {
		for c := range libCols {
			p.cells = append(p.cells, ui.Rect{
				X: bar.slots[c].X, Y: p.body.Y + float32(r*libRow), W: ui.SlotSize, H: ui.SlotSize,
			})
		}
	}
	p.foot = p.full.Y + p.full.H + ui.Grid
	return p
}

// libCell is an item of the Library and where it is drawn.
type libCell struct {
	at   ui.Rect
	item proto.BarSlot
}

// libTitle is a heading over pictures and where it is drawn.
type libTitle struct {
	x, y float32
	name string
}

// pictures lays out the lines of a picture tab that fit in a box, from line
// first. The first shown has its heading over it, so a player who turned the
// wheel still sees what they look at.
func (p *libraryPlan) pictures(in ui.Rect, lines []libLine, first int) (cells []libCell, titles []libTitle) {
	y := in.Y
	for i := first; i < first+libShown(lines, first, in.H); i++ {
		if i == first || lines[i].first {
			titles = append(titles, libTitle{x: in.X, y: y, name: lines[i].name})
			y += libHeading
		}
		for c, it := range lines[i].items {
			cells = append(cells, libCell{item: it, at: ui.Rect{
				X: in.X + float32(c)*p.pitch + (p.pitch-smallThumb)/2, Y: y, W: smallThumb, H: smallThumb,
			}})
		}
		y += smallRow
	}
	return cells, titles
}

// starAt is the star's corner of a picture.
func starAt(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + r.W - libStar, Y: r.Y, W: libStar, H: libStar}
}

// quickItems are the items of the strip: the first of the Favorites tab.
func (g *game) quickItems(most int) []proto.BarSlot {
	items := g.libraryItems(libFavorites)
	return items[:min(len(items), most)]
}

// own reports whether a tab holds what the player made.
func (t libTab) own() bool { return t == libMine || t == libPlans }

// libTabPicture is the picture beside a tab's name: an icon, or a block of
// the place. My Blocks has its own (drawTab).
var libTabPicture = [libTabs]struct {
	icon  ui.Icon
	block world.BlockID
}{
	libFavorites: {icon: ui.IconStar}, libFurniture: {block: world.Bookshelf}, libDoors: {icon: ui.IconDoor},
	libBuilding: {block: world.Brick}, libMeadow: {block: world.Clover}, libCrags: {block: world.Terracotta},
	libBog: {block: world.PeatMoss}, libAmberwood: {block: world.AmberLeavesGold}, libKeep: {block: world.KeepStone},
	libPlans: {icon: ui.IconHome},
}

// drawTab draws a tab, and reports whether it was used.
func (s *scene) drawTab(r ui.Rect, t libTab, chosen bool) bool {
	k := s.hud
	used := k.Choice(r, "", ui.Quiet, chosen)
	side := float32(libTabPictureSide)
	x, y := r.X+ui.Grid+2, r.Y+(r.H-side)/2
	if t == libMine {
		// Four colours: a block somebody painted.
		for i, b := range [4]world.BlockID{world.GlassLavender, world.AmberLeavesGold, world.PeatMoss, world.GlassAqua} {
			h := side / 2
			k.TexturePart(ui.Rect{X: x + float32(i%2)*h, Y: y + float32(i/2)*h, W: h - 1, H: h - 1}, s.atlas, tileSource(b))
		}
	} else if look := libTabPicture[t]; look.icon != ui.NoIcon {
		k.Icon(x, y, side, look.icon, ui.Gold)
	} else {
		k.TexturePart(ui.Rect{X: x, Y: y, W: side, H: side}, s.atlas, tileSource(look.block))
	}
	colour := ui.Text
	if chosen {
		colour = ui.Gold
	}
	k.Label(x+side+ui.Grid+2, r.Y+(r.H-float32(ui.Small))/2, libTabNames[t], ui.Small, ui.Strong, colour)
	return used
}

// libTabPictureSide is the side of the picture on a tab.
const libTabPictureSide = 22

// drawLibrary draws the Build Library over the play, above the bar, and
// does what its pointer does: tabs, Reset bar, the shortcuts, and items
// dragged or clicked onto the bar. It runs after the bar is drawn.
func (s *scene) drawLibrary(g *game) {
	k, lib := s.hud, &g.library
	p := planLibrary(k.W(), k.H())
	bar := planBar(barCells, k.W(), k.H())
	mx, my, down := k.Pointer()
	pressed := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	released := rl.IsMouseButtonReleased(rl.MouseButtonLeft)

	k.Panel(p.panel)
	k.Label(p.panel.X+barPad, p.panel.Y+14, "BUILD LIBRARY", ui.Heading, ui.Display, ui.Gold)
	close := "close"
	cw := k.KeyCapWidth(libraryKey) + 2*ui.Grid + k.Measure(close, ui.Body, ui.Strong)
	cx := p.panel.X + p.panel.W - barPad - cw
	cx += k.KeyCap(cx, p.panel.Y+12, libraryKey) + 2*ui.Grid
	k.Label(cx, p.panel.Y+12+(barHead-float32(ui.Body))/2, close, ui.Body, ui.Strong, ui.Text)

	for t := range libTabs {
		if s.drawTab(p.tabs[t], t, lib.tab == t) && lib.tab != t {
			lib.tab, lib.scroll, lib.holding = t, 0, false
		}
	}
	if k.ChoiceIf(p.reset, "Reset bar", ui.Quiet, g.bar != proto.DefaultBar(), false) {
		g.resetBar()
	}

	// What the tab shows from the row the wheel turned to.
	turn := 0
	if wheel := rl.GetMouseWheelMove(); wheel != 0 && p.panel.Has(mx, my) {
		turn = -int(wheel)
		if turn == 0 { // a touchpad turns by less than one
			turn = 1
			if wheel > 0 {
				turn = -1
			}
		}
	}
	var cells []libCell
	var more bool
	if lib.tab.own() {
		cells, more = s.drawOwnGrid(g, p, turn)
	} else {
		cells, more = s.drawPictures(g, p, turn)
	}
	var hover proto.BarSlot
	hovering := false
	for _, c := range cells {
		r, it := c.at, c.item
		chosen := lib.holding && lib.held == it
		s.drawItem(r, g.barItemFor(it), "", chosen)
		whole := g.barItemFor(it).name
		if r.H > libQuick {
			wide := float32(ui.SlotSize + ui.BarGap)
			if !lib.tab.own() {
				wide = p.pitch
			}
			name, colour := fitText(k, whole, wide-2), ui.TextDim
			if chosen {
				colour = ui.Gold
			}
			w := k.Measure(name, ui.Small, ui.Plain)
			k.Label(r.X+(r.W-w)/2, r.Y+r.H+ui.Grid, name, ui.Small, ui.Plain, colour)
			if !lib.tab.own() && name != whole {
				k.Tooltip(r, whole, "") // the name did not fit under it
			}
		} else {
			k.Tooltip(r, whole, "") // the strip has no names
		}
		star := !lib.tab.own() && r.H > libQuick
		if star {
			s.drawStar(starAt(r), g.starred(it), starAt(r).Has(mx, my))
		}
		if !r.Has(mx, my) {
			continue
		}
		hover, hovering = it, true
		switch {
		case pressed && star && starAt(r).Has(mx, my):
			g.star(it)
		case pressed:
			lib.pressed, lib.pressing, lib.dragging, lib.from = it, true, false, [2]float32{mx, my}
		}
	}
	g.libraryKeys(hover, hovering, func(i int) bool { return rl.IsKeyPressed(int32(rl.KeyOne + i)) })

	// The line under it all: what to do next.
	hint := libHint
	colour := ui.TextDim
	if !lib.tab.own() {
		hint = libSmallHint
		if len(cells) == 0 {
			hint = "" // the empty Favorites say what to do
		}
	}
	if more {
		hint += libMore
	}
	if lib.holding {
		hint, colour = "Click a slot 1-8", ui.Cream
	}
	k.Label(p.panel.X+barPad, p.foot, hint, ui.Body, ui.Strong, colour)

	// A press on an item becomes a drag once the pointer moves.
	if lib.pressing && down && !lib.dragging {
		if dx, dy := mx-lib.from[0], my-lib.from[1]; dx*dx+dy*dy > dragFrom*dragFrom {
			lib.dragging = true
		}
	}
	slot := slotAt(bar.slots[:barSlots], mx, my)
	if lib.dragging {
		ghost := ui.Rect{X: mx - ui.SlotSize/2, Y: my - ui.SlotSize/2, W: ui.SlotSize, H: ui.SlotSize}
		s.drawItem(ghost, g.barItemFor(lib.pressed), "", true)
	}
	if !released {
		if pressed && !lib.pressing && slot < 0 && !p.panel.Has(mx, my) && !bar.slots[libraryCell].Has(mx, my) && !bar.panel.Has(mx, my) {
			g.closeLibrary() // a click outside it
		}
		return
	}
	g.releaseLibraryPointer(bar.slots[libraryCell].Has(mx, my))
	if !g.library.open {
		return
	}
	// A release: the end of a drag, a click on an item, or a click on the
	// bar.
	switch {
	case lib.dragging && slot >= 0:
		g.putOnBar(slot, lib.pressed)
	case lib.pressing && !lib.dragging && p.panel.Has(mx, my) && !lib.tab.own():
		g.choosePicture(lib.pressed)
		return
	case lib.pressing && !lib.dragging && p.panel.Has(mx, my):
		if lib.holding && lib.held == lib.pressed {
			lib.holding = false // a second click lets it go
		} else {
			lib.held, lib.holding = lib.pressed, true
		}
	case !lib.pressing && slot >= 0 && lib.holding:
		g.putOnBar(slot, lib.held)
	case !lib.pressing && slot >= 0:
		g.pickBar(slot)
	}
	lib.pressing, lib.dragging = false, false
}

// drawPictures draws what is round the pictures of a picture tab, scrolled
// by turn lines: its headings and the strip. It gives where each picture
// goes, and whether there are more under them.
func (s *scene) drawPictures(g *game, p libraryPlan, turn int) (cells []libCell, more bool) {
	k, lib := s.hud, &g.library
	in := p.body
	if lib.tab == libFavorites {
		in = p.full // it is what the strip shows
	}
	lines := libLines(g.librarySections(lib.tab), smallCols)
	last := libLast(lines, in.H)
	lib.scroll = min(max(lib.scroll+turn, 0), last)
	cells, titles := p.pictures(in, lines, lib.scroll)
	for _, t := range titles {
		k.Label(t.x, t.y+(libHeading-float32(ui.Body))/2-2, t.name, ui.Body, ui.Strong, ui.Gold)
	}
	if lib.tab == libFavorites {
		if len(lines) == 0 {
			k.LabelIn(in, libNoStars, ui.Heading, ui.Strong, ui.Text)
		}
		return cells, lib.scroll < last
	}
	quick := g.quickItems(len(p.quick))
	if len(quick) == 0 {
		k.Label(p.quick[0].X, p.quick[0].Y+(libQuick-float32(ui.Body))/2, libNoStars, ui.Body, ui.Plain, ui.TextDim)
	}
	for i, it := range quick {
		cells = append(cells, libCell{item: it, at: p.quick[i]})
	}
	return cells, lib.scroll < last
}

// drawStar draws the star in a picture's corner: gold when the player
// starred it.
func (s *scene) drawStar(r ui.Rect, on, over bool) {
	colour := ui.TextDim
	if on || over {
		colour = ui.Gold
	}
	const edge = 3
	s.hud.Icon(r.X+edge, r.Y+edge, r.W-2*edge, ui.IconStar, ui.Ground)
	if on || over {
		s.hud.Icon(r.X+edge+2, r.Y+edge+2, r.W-2*edge-4, ui.IconStar, colour)
		return
	}
	s.hud.Icon(r.X+edge+3, r.Y+edge+3, r.W-2*edge-6, ui.IconStar, colour)
}

// drawOwnGrid draws what is round the items of My Blocks or Blueprints,
// scrolled by turn rows: the tab's shortcut after the last, and a line when
// there are none. It gives where each item goes, and whether there are more
// under them.
func (s *scene) drawOwnGrid(g *game, p libraryPlan, turn int) (cells []libCell, more bool) {
	k, lib := s.hud, &g.library
	items := g.libraryItems(lib.tab)
	shortcut := ""
	switch {
	case lib.tab == libMine:
		shortcut = "+ Paint new block"
	case g.at.realm != proto.Workshop:
		shortcut = "+ Open Workshop"
	}
	n := len(items)
	if shortcut != "" {
		n++
	}
	last := max(0, (n+libCols-1)/libCols-p.rows)
	lib.scroll = min(max(lib.scroll+turn, 0), last)
	for i, r := range p.cells {
		switch n := lib.scroll*libCols + i; {
		case n < len(items):
			cells = append(cells, libCell{item: items[n], at: r})
		case n == len(items) && shortcut != "":
			s.drawShortcut(g, r, shortcut)
		}
	}
	if len(items) == 0 {
		empty := "No blocks painted yet. Paint one and it shows here!"
		if lib.tab == libPlans {
			empty = "No blueprints yet. Build something in your workshop and save it!"
		}
		k.Label(p.cells[0].X, p.cells[0].Y+ui.SlotSize+4*ui.Grid, empty, ui.Body, ui.Plain, ui.TextDim)
	}
	return cells, lib.scroll < last
}

// drawShortcut draws a tab's shortcut in the grid's next cell: a button
// as wide as two slots that leaves the Library for the painter or the
// workshop.
func (s *scene) drawShortcut(g *game, r ui.Rect, label string) {
	k := s.hud
	b := ui.Rect{X: r.X, Y: r.Y + (ui.SlotSize-36)/2, W: 2*ui.SlotSize + ui.BarGap, H: 36}
	if !k.ChoiceIf(b, label, ui.Quiet, !g.busy(), false) {
		return
	}
	if g.library.tab == libMine {
		g.paintNewBlock()
	} else {
		g.openWorkshop()
	}
}
