package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Every block a player may place is in a tab, no tab names one that they
// may not, and no heading is empty.
func TestEveryBlockIsInATab(t *testing.T) {
	g, _ := shopGame(t, false)
	in := map[world.BlockID]bool{}
	for _, l := range libBlockLists {
		for _, b := range l.blocks {
			in[b] = true
			if _, ok := blockItem(b); !ok {
				t.Errorf("%s of %s is not in build.Palette: it can not be placed", b, l.name)
			}
		}
	}
	for _, b := range build.Palette {
		if !in[b] {
			t.Errorf("%s is in no tab", b)
		}
	}
	for tab := range libTabs {
		if tab.own() || tab == libFavorites {
			continue
		}
		sections := g.librarySections(tab)
		if len(sections) == 0 {
			t.Errorf("%s is empty", libTabNames[tab])
		}
		for _, s := range sections {
			if len(s.items) == 0 || s.name == "" {
				t.Errorf("%s has the heading %q over %d items", libTabNames[tab], s.name, len(s.items))
			}
			for _, it := range s.items {
				if !g.offered(it) {
					t.Errorf("%s shows %+v, which is not offered", libTabNames[tab], it)
				}
			}
		}
	}
}

// A new prop needs an entry in fittings.json and nothing here: under a
// heading of today, or one that the game has not seen.
func TestANewPropIsInItsTabByItsEntryAlone(t *testing.T) {
	g, _ := shopGame(t, false)
	groups := slices.Clone(smallKinds().Groups())
	const cozy, window = 900, 901
	for i := range groups {
		if groups[i].Name == "Home" {
			groups[i].Kinds = append(slices.Clone(groups[i].Kinds), fitting.Spec{ID: cozy, Name: "Cozy Chair"})
		}
	}
	groups = append(groups, fitting.Group{Name: "Windows", Kinds: []fitting.Spec{{ID: window, Name: "Round Window"}}},
		fitting.Group{Name: "Kitchen", Kinds: []fitting.Spec{{ID: 902, Name: "Pie"}}},
		fitting.Group{Name: "Attic"})
	has := func(tab libTab, id int) bool {
		for _, s := range g.smallSections(groups, tab) {
			if s.name == "Attic" {
				t.Error("a heading with nothing under it is shown")
			}
			if slices.Contains(s.items, proto.BarSlot{Kind: proto.BarFitting, Index: id}) {
				return true
			}
		}
		return false
	}
	if !has(libFurniture, cozy) || !has(libDoors, window) || !has(libFurniture, 902) {
		t.Error("a new prop is in no tab")
	}
}

// What must be earned is in no tab, and neither is the Keep's armour stand.
func TestTheLibraryOffersNothingThatMustBeEarned(t *testing.T) {
	g, _ := shopGame(t, false)
	gifts := 0
	for _, s := range smallKinds().All() {
		if s.Earned == "" {
			continue
		}
		gifts++
		it := proto.BarSlot{Kind: proto.BarFitting, Index: int(s.ID)}
		g.star(it)
		g.placedItem(it)
		for tab := range libTabs {
			if slices.Contains(g.libraryItems(tab), it) {
				t.Errorf("%s offers %s", libTabNames[tab], s.Name)
			}
		}
	}
	if gifts != 9 {
		t.Errorf("%d gifts, want 9", gifts)
	}
	for _, id := range []world.BlockID{world.Lever, world.LeverPulled, world.GoldKey, world.GoldLock, world.EmberOre} {
		if _, ok := blockItem(id); ok {
			t.Errorf("%s is offered", id)
		}
	}
}

// Favorites are what was starred, then what was placed last, and are kept in
// the player's own settings file.
func TestFavoritesAreKept(t *testing.T) {
	g, _ := shopGame(t, false)
	g.keepAt = filepath.Join(t.TempDir(), settingsFile)
	brick := proto.BarSlot{Kind: proto.BarBlock, Index: 1}
	peat, _ := blockItem(world.Peat)
	bed := proto.BarSlot{Kind: proto.BarBlueprint, Index: keep.FreeSlot + 2}
	if len(g.libraryItems(libFavorites)) != 0 {
		t.Fatal("a new player has favorites")
	}
	g.at.menu, g.mode = false, building
	g.toggleLibrary()
	if g.library.tab != libBuilding {
		t.Errorf("with no favorites the Library opens on %s", libTabNames[g.library.tab])
	}
	g.closeLibrary()
	g.star(peat)
	g.star(bed)
	g.placedItem(brick)
	g.placedItem(peat) // starred: shown once
	g.placedItem(proto.BarSlot{Kind: proto.BarMyBlock, Index: 0})
	g.placedItem(proto.BarSlot{Kind: proto.BarBlueprint, Index: 3}) // of this world only
	again := &game{settings: loadSettings(g.keepAt)}
	want := []proto.BarSlot{peat, bed, brick}
	if got := again.libraryItems(libFavorites); !slices.Equal(got, want) {
		t.Fatalf("after a new start the favorites are %+v, want %+v", got, want)
	}
	again.star(peat)
	if got, want := again.libraryItems(libFavorites), []proto.BarSlot{bed, peat, brick}; !slices.Equal(got, want) {
		t.Errorf("without its star peat leaves %+v, want %+v", got, want)
	}
	for i := range build.Palette[:30] {
		again.placedItem(proto.BarSlot{Kind: proto.BarBlock, Index: i})
	}
	if n := len(again.favorites().Recent); n != recentMost {
		t.Errorf("%d placed things are kept, want %d", n, recentMost)
	}
}

// A picture of the Keep's free pieces puts its own shape in hand, and the
// stamp names it by its number.
func TestAKeepPieceIsStamped(t *testing.T) {
	g, _ := shopGame(t, false)
	g.at.menu, g.mode = false, building
	chosen := g.chosenPlan
	for i, p := range keep.FreePieces() {
		it := proto.BarSlot{Kind: proto.BarBlueprint, Index: keep.FreeSlot + i}
		if !slices.Contains(g.libraryItems(libKeep), it) {
			t.Fatalf("%s is not in the Keep tab", p.Name)
		}
		g.choosePicture(it)
		shape, slot := g.planShape()
		if !g.planning() || shape != p.Shape || slot != it.Index || g.barItemFor(it).name != p.Name {
			t.Errorf("%s in hand: planning %v, slot %d", p.Name, g.planning(), slot)
		}
		if g.chosenPlan != chosen {
			t.Fatal("a piece of the Keep became the blueprint slot a save goes to")
		}
	}
}

// R and G both turn a small thing in hand; with a block, R is the brush.
func TestRTurnsASmallThing(t *testing.T) {
	g, _, _ := smallGame(t, testLantern)
	brush := g.brush
	g.brushOrTurn()
	if g.small.turn != 1 || g.brush != brush {
		t.Errorf("after R the turn is %d and the brush %d", g.small.turn, g.brush)
	}
	g.turnHand()
	if g.small.turn != 2 {
		t.Errorf("after G the turn is %d", g.small.turn)
	}
	g.setBar(proto.DefaultBar())
	g.brushOrTurn()
	if g.brush == brush {
		t.Error("with a block in hand R did not change the brush")
	}
}

// What may be placed is cream and gold, whatever the block; paint keeps its
// own colour; what is refused is not either (refusedOrange).
func TestTheGhostOfAValidPlaceIsCreamAndGold(t *testing.T) {
	g, _, _ := smallGame(t, testLantern)
	g.setBar(proto.DefaultBar())
	pv := &preview{block: world.Brick}
	if fill, line := pv.placeColours(); fill != ghostCream || line != ghostGold {
		t.Errorf("a place is %v and %v", fill, line)
	}
	pv = &preview{block: world.Brick, paint: true, colour: g.previewColour(world.Brick)}
	if fill, _ := pv.placeColours(); fill == ghostCream {
		t.Error("paint is shown in cream")
	}
}

func TestLibraryDirectionsForSmallThings(t *testing.T) {
	g, _ := shopGame(t, false)
	lantern := ideaSmall(ideas[0])
	if lantern == nil || !slices.Contains(g.libraryItems(libFurniture), proto.BarSlot{Kind: proto.BarFitting, Index: int(lantern.ID)}) {
		t.Fatal("the lantern in the Guide is missing from Furniture")
	}
	for _, text := range []string{ideas[0].text, fineHelp[0].text, codexBook.Entry("block_small_things").LockedHint} {
		if !strings.Contains(text, libTabNames[libFurniture]) {
			t.Errorf("missing the lantern's tab in %q", text)
		}
	}
}

func TestSmallThingDebugHelpNamesTurnKey(t *testing.T) {
	g, _, _ := smallGame(t, testLantern)
	for _, third := range []bool{false, true} {
		g.third = third
		if help := g.buildToolHelp(); !strings.Contains(help, "R/G turn") || strings.Contains(help, "R/T brush") {
			t.Errorf("wrong controls with a lantern in hand: %s", help)
		}
	}
}
