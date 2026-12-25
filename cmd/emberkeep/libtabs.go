package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the tabs of the Build Library hold (#637). A tab is a list of
// sections: a small heading and its items. A small thing goes to a tab by
// its heading in data/fittings/fittings.json (smallTab), so a new one needs
// an entry there and nothing here. A block goes where libBlockLists says.

// libTab is a tab of the Build Library.
type libTab int

const (
	libFavorites libTab = iota
	libFurniture
	libDoors
	libBuilding
	libMeadow
	libCrags
	libBog
	libAmberwood
	libKeep
	libMine
	libPlans
	libTabs
)

var libTabNames = [libTabs]string{
	libFavorites: "Favorites", libFurniture: "Furniture", libDoors: "Doors & Windows", libBuilding: "Building Blocks",
	libMeadow: "Meadow", libCrags: "Crags", libBog: "Bog", libAmberwood: "Amberwood", libKeep: "Keep",
	libMine: "My Blocks", libPlans: "Blueprints",
}

// smallTab gives the tab of the small things under a heading. One that is
// not named here is furniture, so none is out of reach.
func smallTab(group string) libTab {
	switch group {
	case "Doors", "Windows":
		return libDoors
	case "Garden":
		return libMeadow
	}
	return libFurniture
}

// smallOrder is the order of the headings in a tab, where the catalogue's
// is not the best one: a player looks under Furniture for a bed, not a lamp.
var smallOrder = []string{"Home", "Friends", "Lights", "Signs"}

// libBlockList is a heading of blocks in a tab.
type libBlockList struct {
	tab    libTab
	name   string
	blocks []world.BlockID
}

// libBlockLists are the headings of blocks, in the order shown. A block may
// be in more than one. Each block of build.Palette is in one at least.
var libBlockLists = []libBlockList{
	{libFurniture, "Blocks", []world.BlockID{world.Bookshelf, world.Crate, world.Barrel, world.Chest}},
	{libDoors, "Glass", []world.BlockID{world.LitWindow, world.StainedGlass, world.GlassAqua, world.GlassLavender, world.GlassGold}},
	{libBuilding, "Every day", build.Palette[:build.Everyday]},
	{libBuilding, "House", []world.BlockID{
		world.Plaster, world.Timber, world.Slate, world.RoofTile, world.Flagstone, world.Bookshelf,
		world.Crate, world.Barrel, world.Chest, world.Iron, world.IronBars, world.IronBarsZ,
		world.Banner, world.BannerBlue}},
	{libMeadow, "Blocks", []world.BlockID{world.Clover, world.GlassAqua, world.GlassLavender, world.GlassGold}},
	{libCrags, "Rock", []world.BlockID{
		world.CragEarth, world.Terracotta, world.TerracottaPale, world.TerracottaDark, world.CragScree,
		world.QuarrySlate, world.QuarrySlateDark, world.CrystalVein, world.CyanCrystal}},
	{libCrags, "Goblin camp", []world.BlockID{world.ScrapMetal, world.ScrapPlate, world.TentHide, world.TentHideDark, world.GoblinEmbers}},
	{libBog, "Blocks", []world.BlockID{
		world.Peat, world.PeatMoss, world.SwampSlate, world.CypressLog, world.CypressLeaves, world.BogPlanks,
		world.BogPool, world.BogLantern, world.GlowCapTeal, world.GlowCapLime, world.GlowStem}},
	{libAmberwood, "Blocks", []world.BlockID{
		world.AmberLitter, world.AmberMoss, world.AmberEarth, world.AmberBark, world.AmberLeavesGold, world.AmberLeavesHoney,
		world.AmberLeavesRusset, world.ShrineStone, world.ShrineRune, world.BridgeStone, world.LanternCap, world.LanternGill}},
	{libKeep, "Keep stone", []world.BlockID{
		world.KeepStone, world.KeepStonePale, world.KeepStoneDark, world.MossStone, world.CrackedStone, world.Ivy,
		world.CragRock, world.CragRockDark, world.Embers}},
	{libKeep, "Dragon's mountain", []world.BlockID{
		world.MountainBrick, world.MountainBrickWorn, world.CourtPaving, world.Basalt, world.BasaltPale, world.AshEarth,
		world.DragonScale, world.DragonHorn, world.DragonEye, world.EmberVent, world.EmberCrack, world.FireBowl,
		world.SummitDoor}},
}

// libSection is a heading of a tab and what is under it.
type libSection struct {
	name  string
	items []proto.BarSlot
}

// blockItem gives the bar item of a built-in block that players may place.
func blockItem(b world.BlockID) (proto.BarSlot, bool) {
	i := slices.Index(build.Palette, b)
	return proto.BarSlot{Kind: proto.BarBlock, Index: i}, i >= 0
}

// librarySections gives what a tab holds: only what the player may place,
// and no heading with nothing under it.
func (g *game) librarySections(t libTab) []libSection {
	if t == libFavorites {
		return g.favoriteSections()
	}
	small := g.smallSections(smallKinds().Groups(), t)
	var blocks []libSection
	for _, l := range libBlockLists {
		if l.tab != t {
			continue
		}
		s := libSection{name: l.name}
		for _, b := range l.blocks {
			if it, ok := blockItem(b); ok {
				s.items = append(s.items, it)
			}
		}
		blocks = append(blocks, s)
	}
	if t != libKeep {
		if t == libMeadow {
			return append(blocks, small...) // the zone's own first
		}
		return append(small, blocks...)
	}
	ready := libSection{name: "Ready to place"}
	for i := range keep.FreePieces() {
		if keep.Free(keep.FreeSlot+i) != nil {
			ready.items = append(ready.items, proto.BarSlot{Kind: proto.BarBlueprint, Index: keep.FreeSlot + i})
		}
	}
	return append(blocks, ready)
}

// smallSections gives the headings of small things that go in a tab. A gift
// that the player does not have is not in them, and neither is a heading
// with nothing left under it.
func (g *game) smallSections(groups []fitting.Group, t libTab) []libSection {
	var out []libSection
	for _, group := range groups {
		if smallTab(group.Name) != t {
			continue
		}
		if items := smallItems(g.earnedOf(group)); len(items) > 0 {
			out = append(out, libSection{name: group.Name, items: items})
		}
	}
	place := func(s libSection) int {
		if i := slices.Index(smallOrder, s.name); i >= 0 {
			return i
		}
		return len(smallOrder)
	}
	slices.SortStableFunc(out, func(a, b libSection) int { return place(a) - place(b) })
	return out
}

// offered reports whether an item is one the picture tabs offer the player:
// a built-in block, a small thing they may put down or a free piece of the
// Keep. Their own blocks and blueprints are not: a slot's number means
// another thing in another world.
func (g *game) offered(it proto.BarSlot) bool {
	switch it.Kind {
	case proto.BarBlock:
		return it.Index >= 0 && it.Index < len(build.Palette)
	case proto.BarFitting:
		if it.Index <= 0 || it.Index >= int(world.FittingEnd) {
			return false
		}
		s := smallKinds().Spec(world.FittingID(it.Index))
		return s != nil && (s.Earned == "" || g.opened(s.Earned))
	case proto.BarBlueprint:
		return keep.Free(it.Index) != nil
	}
	return false
}

// Favorites (#637) are the player's own and stay on their computer, with the
// settings: what they starred, in that order, and what they placed last.

// keptItem is an item of the Library in the settings file. Its numbers are
// those of a bar slot, which never change.
type keptItem struct {
	Kind  int `json:"kind"`
	Index int `json:"index"`
}

func (k keptItem) slot() proto.BarSlot {
	return proto.BarSlot{Kind: proto.BarKind(k.Kind), Index: k.Index}
}

func keptOf(it proto.BarSlot) keptItem { return keptItem{Kind: int(it.Kind), Index: it.Index} }

// librarySettings is what the settings keep of the Library.
type librarySettings struct {
	Stars  []keptItem `json:"stars,omitempty"`
	Recent []keptItem `json:"recent,omitempty"` // the last placed first
}

// recentMost is how many placed items are kept.
const recentMost = 12

// favorites gives what the settings keep of the Library.
func (g *game) favorites() librarySettings {
	if l := g.settings.Library; l != nil {
		return *l
	}
	return librarySettings{}
}

// starred reports whether an item has a star.
func (g *game) starred(it proto.BarSlot) bool {
	return slices.Contains(g.favorites().Stars, keptOf(it))
}

// star gives an item a star or takes it away.
func (g *game) star(it proto.BarSlot) {
	if !g.offered(it) {
		return
	}
	l, k := g.favorites(), keptOf(it)
	if g.starred(it) {
		l.Stars = slices.DeleteFunc(slices.Clone(l.Stars), func(s keptItem) bool { return s == k })
	} else {
		l.Stars = append(slices.Clone(l.Stars), k)
	}
	g.settings.Library = &l
	g.keepSettings()
}

// placedItem puts an item at the front of the last placed.
func (g *game) placedItem(it proto.BarSlot) {
	l, k := g.favorites(), keptOf(it)
	if !g.offered(it) || len(l.Recent) > 0 && l.Recent[0] == k {
		return
	}
	next := []keptItem{k}
	for _, r := range l.Recent {
		if r != k && len(next) < recentMost {
			next = append(next, r)
		}
	}
	l.Recent = next
	g.settings.Library = &l
	g.keepSettings()
}

// favoriteSections are the Favorites tab: the starred, then the placed last
// that have no star.
func (g *game) favoriteSections() []libSection {
	stars, recent := libSection{name: "Starred"}, libSection{name: "Placed last"}
	for _, k := range g.favorites().Stars {
		if g.offered(k.slot()) {
			stars.items = append(stars.items, k.slot())
		}
	}
	for _, k := range g.favorites().Recent {
		if it := k.slot(); g.offered(it) && !slices.Contains(stars.items, it) {
			recent.items = append(recent.items, it)
		}
	}
	return slices.DeleteFunc([]libSection{stars, recent}, func(s libSection) bool { return len(s.items) == 0 })
}

// libLine is a row of pictures of a tab, and the heading over it when it is
// the first of its section.
type libLine struct {
	name  string // the heading it is under
	first bool
	items []proto.BarSlot
}

// libLines lays sections out in rows of cols pictures.
func libLines(sections []libSection, cols int) []libLine {
	var out []libLine
	for _, s := range sections {
		for i := 0; i < len(s.items); i += cols {
			out = append(out, libLine{name: s.name, first: i == 0, items: s.items[i:min(i+cols, len(s.items))]})
		}
	}
	return out
}

// libShown gives how many lines from line first fit in room, one at least:
// the top line has its heading over it, and each first line of a section.
func libShown(lines []libLine, first int, room float32) int {
	n, used := 0, float32(0)
	for i := first; i < len(lines); i++ {
		used += smallRow
		if i == first || lines[i].first {
			used += libHeading
		}
		if used > room && n > 0 {
			break
		}
		n++
	}
	return n
}

// libLast gives the furthest line a tab scrolls to: the first from which
// the rest fit.
func libLast(lines []libLine, room float32) int {
	first := 0
	for first < len(lines)-1 && first+libShown(lines, first, room) < len(lines) {
		first++
	}
	return first
}

// freeShapes gives the shapes of the Keep's free pieces, for their pictures.
func freeShapes() []*build.Shape {
	var out []*build.Shape
	for _, p := range keep.FreePieces() {
		out = append(out, p.Shape)
	}
	return out
}
