package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Build Library (#311): one picker for everything the build bar can
// hold, in tabs: the built-in Blocks, My Blocks,
// Blueprints and Small Things. X (or the
// Library button at the right end of the bar) opens it in build mode;
// X, Esc or a click outside it closes it. The bar stays shown under it,
// and an item goes on the bar in three ways: drag it onto a slot, click it
// and then a slot, or point at it and press 1 to 8. A click on a small
// thing puts it in hand at once and closes the Library. See "Build Library" in
// docs/ui.md.

// libraryKey opens and closes the Build Library. It was the key that
// showed the blueprints on the bar before #311.
const libraryKey = "X"

// libTab is a tab of the Build Library. A tab for creatures (#247) can be
// added after Small Things.
type libTab int

const (
	libBlocks libTab = iota
	libMine
	libPlans
	libSmall // #459 part 5
	libTabs
)

var libTabNames = [libTabs]string{libBlocks: "Blocks", libMine: "My Blocks", libPlans: "Blueprints", libSmall: "Small Things"}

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
	scroll   int // the first row of the grid shown
	group    int // the heading of Small Things shown, of the catalogue's Groups
}

// dragFrom is how far the pointer moves, in design units, before a press
// on an item becomes a drag.
const dragFrom = 6

// toggleLibrary opens the Build Library on the tab it last showed, or
// closes it. It opens only in build mode, with no other menu open.
func (g *game) toggleLibrary() {
	if g.library.open {
		g.closeLibrary()
		return
	}
	if g.mode != building || g.inMenu() || g.busy() {
		return
	}
	g.library = library{open: true, tab: g.library.tab, group: g.library.group}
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
	g.library = library{tab: g.library.tab, group: g.library.group}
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

// libraryItems gives what a tab holds: the built-in blocks, the player's painted
// own blocks, their filled blueprint slots, in slot order, or the small
// things under the heading chosen.
func (g *game) libraryItems(t libTab) []proto.BarSlot {
	var out []proto.BarSlot
	switch t {
	case libBlocks:
		for i := range build.Palette {
			out = append(out, proto.BarSlot{Kind: proto.BarBlock, Index: i})
		}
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
	case libSmall:
		if groups := smallKinds().Groups(); len(groups) > 0 {
			out = smallItems(g.earnedOf(groups[min(max(g.library.group, 0), len(groups)-1)]))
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

// The Build Library's layout, in design units: a grid of the bar's slot
// size, as wide as the bar, above it.
const (
	libCols    = 8
	libHead    = 96 // the title and the tabs
	libFoot    = 40 // the line under the grid
	libRow     = ui.SlotSize + ui.Grid + 4*ui.Grid + ui.BarGap
	libAbove   = 12 // between the Library and the bar
	libMinRows = 2
	libMaxRows = 3
	libTabW    = 124
	libResetW  = 100
)

// The lines under the grid; libMore ends one when there are more rows.
const (
	libHint      = "Drag onto the bar, click then a slot, or point and press 1-8"
	libSmallHint = "Click a picture, then point at your house"
	libMore      = ". Turn the wheel for more"
)

// libraryPlan is where the Library's parts go.
type libraryPlan struct {
	panel ui.Rect
	tabs  [libTabs]ui.Rect
	reset ui.Rect
	cells []ui.Rect // the grid's slots shown, rows from the top
	rows  int
	foot  float32
	// The Small Things tab: its headings in a row, and larger pictures,
	// smallCols to a row.
	groups     []ui.Rect
	small      []ui.Rect
	smallRows  int
	smallPitch float32 // from one picture to the next
}

// The Small Things tab, in design units.
const (
	smallCols  = 6
	smallThumb = 88 // a picture
	smallRow   = smallThumb + 6*ui.Grid + ui.Grid
	smallHead  = 36 + 2*ui.Grid // the headings
)

// planSmall lays out the Small Things tab with n headings, in the room of
// the other tabs' grid.
func (p *libraryPlan) planSmall(n int) {
	x, top := p.panel.X+barPad, p.panel.Y+libHead
	inner := p.panel.W - 2*barPad
	if n > 0 {
		w := (inner - float32(n-1)*ui.BarGap) / float32(n)
		for i := range n {
			p.groups = append(p.groups, ui.Rect{X: x + float32(i)*(w+ui.BarGap), Y: top, W: w, H: 36})
		}
	}
	p.smallRows = max(1, int((float32(p.rows*libRow)-smallHead)/smallRow))
	p.smallPitch = inner / smallCols
	for r := range p.smallRows {
		for c := range smallCols {
			p.small = append(p.small, ui.Rect{
				X: x + float32(c)*p.smallPitch + (p.smallPitch-smallThumb)/2,
				Y: top + smallHead + float32(r*smallRow), W: smallThumb, H: smallThumb,
			})
		}
	}
}

// planLibrary lays the Library out above a bar on a screen of w by h.
func planLibrary(w, h float32) libraryPlan {
	bar := planBar(barCells, w, h)
	rows := libMaxRows
	for rows > libMinRows && bar.panel.Y-libAbove-float32(libHead+rows*libRow+libFoot) < 16 {
		rows--
	}
	height := float32(libHead + rows*libRow + libFoot)
	p := libraryPlan{rows: rows}
	p.panel = ui.Rect{X: bar.panel.X, Y: bar.panel.Y - libAbove - height, W: bar.panel.W, H: height}
	x := p.panel.X + barPad
	for t := range p.tabs {
		p.tabs[t] = ui.Rect{X: x + float32(t)*(libTabW+ui.BarGap), Y: p.panel.Y + 48, W: libTabW, H: 36}
	}
	p.reset = ui.Rect{X: p.panel.X + p.panel.W - barPad - libResetW, Y: p.panel.Y + 48, W: libResetW, H: 36}
	top := p.panel.Y + libHead
	for r := range rows {
		for c := range libCols {
			p.cells = append(p.cells, ui.Rect{
				X: x + float32(c*(ui.SlotSize+ui.BarGap)), Y: top + float32(r*libRow),
				W: ui.SlotSize, H: ui.SlotSize,
			})
		}
	}
	p.foot = top + float32(rows*libRow) + 8
	p.planSmall(len(smallKinds().Groups()))
	return p
}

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
		if k.Choice(p.tabs[t], libTabNames[t], ui.Quiet, lib.tab == t) && lib.tab != t {
			lib.tab, lib.scroll, lib.holding = t, 0, false
		}
	}
	if k.ChoiceIf(p.reset, "Reset bar", ui.Quiet, g.bar != proto.DefaultBar(), false) {
		g.resetBar()
	}

	// The grid: the tab's items, then its shortcut, a row of the grid at a
	// time as the wheel turns.
	items := g.libraryItems(lib.tab)
	shortcut := ""
	switch lib.tab {
	case libMine:
		shortcut = "+ Paint new block"
	case libPlans:
		if g.at.realm != proto.Workshop {
			shortcut = "+ Open Workshop"
		}
	}
	boxes, cols, rows, pitch := p.cells, libCols, p.rows, float32(ui.SlotSize+ui.BarGap)
	if lib.tab == libSmall {
		for i, group := range smallKinds().Groups() {
			if len(g.earnedOf(group).Kinds) == 0 {
				continue // gifts, and none yet
			}
			if k.Choice(p.groups[i], group.Name, ui.Quiet, lib.group == i) && lib.group != i {
				lib.group, lib.scroll, lib.holding = i, 0, false
				items = g.libraryItems(lib.tab)
			}
		}
		boxes, cols, rows, pitch = p.small, smallCols, p.smallRows, p.smallPitch
	}
	cells := len(items)
	if shortcut != "" {
		cells++
	}
	maxScroll := max(0, (cells+cols-1)/cols-rows)
	if wheel := rl.GetMouseWheelMove(); wheel != 0 && p.panel.Has(mx, my) {
		lib.scroll -= int(wheel)
	}
	lib.scroll = min(max(lib.scroll, 0), maxScroll)
	first := lib.scroll * cols
	var hover proto.BarSlot
	hovering := false
	for i, r := range boxes {
		n := first + i
		if n >= len(items) {
			if n == len(items) && shortcut != "" {
				s.drawShortcut(g, r, shortcut)
			}
			continue
		}
		it := items[n]
		chosen := lib.holding && lib.held == it
		s.drawItem(r, g.barItemFor(it), "", chosen)
		name, colour := fitText(k, g.barItemFor(it).name, pitch-2), ui.TextDim
		if chosen {
			colour = ui.Gold
		}
		w := k.Measure(name, ui.Small, ui.Plain)
		k.Label(r.X+(r.W-w)/2, r.Y+r.H+ui.Grid, name, ui.Small, ui.Plain, colour)
		if r.Has(mx, my) {
			hover, hovering = it, true
			if whole := g.barItemFor(it).name; lib.tab == libSmall && name != whole {
				k.Tooltip(r, whole, "") // the name did not fit under it
			}
			if pressed {
				lib.pressed, lib.pressing, lib.dragging, lib.from = it, true, false, [2]float32{mx, my}
			}
		}
	}
	if len(items) == 0 {
		empty := "No blocks painted yet. Paint one and it shows here!"
		if lib.tab == libPlans {
			empty = "No blueprints yet. Build something in your workshop and save it!"
		}
		k.Label(p.panel.X+barPad, p.cells[0].Y+ui.SlotSize+4*ui.Grid, empty, ui.Body, ui.Plain, ui.TextDim)
	}
	g.libraryKeys(hover, hovering, func(i int) bool { return rl.IsKeyPressed(int32(rl.KeyOne + i)) })

	// The line under the grid: what to do next.
	hint := libHint
	colour := ui.TextDim
	if lib.tab == libSmall {
		hint = libSmallHint
	}
	if maxScroll > lib.scroll {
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
	case lib.pressing && !lib.dragging && p.panel.Has(mx, my) && lib.pressed.Kind == proto.BarFitting:
		g.chooseSmall(lib.pressed)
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
