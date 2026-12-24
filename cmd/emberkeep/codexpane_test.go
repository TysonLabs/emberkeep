package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// inCodex gives a new game with the Codex open.
func inCodex(t *testing.T) *game {
	t.Helper()
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	g.toggleGuide()
	g.guide.entry = guideCodex
	g.openFromGuide(paneCodex)
	if g.menu.pane != paneCodex || g.at.menu {
		t.Fatal("the Guide's Codex page did not open the Codex")
	}
	return g
}

func catIndex(t *testing.T, id string) int {
	t.Helper()
	for i, c := range codexBook.Categories {
		if c.ID == id {
			return i
		}
	}
	t.Fatalf("no category %s", id)
	return -1
}

func TestEscGoesBackOneLevelAtATime(t *testing.T) {
	g := inCodex(t)
	g.menu.codex.text = "sword"
	g.menu.codex.open(codexBook.Entry("sword_and_shield"))
	g.escape()
	if v := g.menu.codex; v.entry != nil || v.on != onResults || v.text != "sword" {
		t.Fatalf("Esc on a page opened from search: entry %v, on %d, text %q", v.entry, v.on, v.text)
	}
	g.escape()
	if v := g.menu.codex; v.text != "" || v.on != onList {
		t.Fatalf("Esc with search text did not clear it first: %q", v.text)
	}
	g.escape()
	if g.menu.open || g.menu.pane != paneHub || !g.at.menu || g.guide.entry != guideCodex {
		t.Fatalf("Esc on the categories: menu %v pane %d, guide %v at %d; want the Guide's Codex page", g.menu.open, g.menu.pane, g.at.menu, g.guide.entry)
	}
	g.escape()
	if g.at.menu || g.inMenu() {
		t.Error("Esc in the Guide did not go back to play")
	}
}

func TestTheKeysMoveThroughTheCodex(t *testing.T) {
	g := inCodex(t)
	v := &g.menu.codex
	v.cat = catIndex(t, "building_materials")
	g.press(menuKeys{right: true})
	if v.on != onTiles || v.tile != 0 {
		t.Fatalf("Right from the list: on %d, tile %d", v.on, v.tile)
	}
	v.cols = 4
	g.press(menuKeys{down: true})
	g.press(menuKeys{right: true})
	if v.tile != 5 {
		t.Errorf("Down then Right went to tile %d, want 5", v.tile)
	}
	g.press(menuKeys{down: true}) // the third row: the lights (#400)
	if v.tile != 9 {
		t.Errorf("Down to the third row went to tile %d, want 9", v.tile)
	}
	g.press(menuKeys{down: true}) // the fourth: fine building (#459)
	g.press(menuKeys{down: true}) // no row below: stays
	if v.tile != 13 {
		t.Errorf("Down past the last row went to %d, want 13", v.tile)
	}
	g.press(menuKeys{up: true})
	g.press(menuKeys{up: true})
	if v.tile != 5 {
		t.Errorf("Up from the last row went to %d, want 5", v.tile)
	}
	g.press(menuKeys{space: true}) // Space opens, like Enter
	if v.entry == nil || v.entry.ID != "block_sand" {
		t.Fatalf("opened %v, want sand", v.entry)
	}
	if g.found["block_sand"] {
		t.Fatal("sand is found already: the test needs a locked entry")
	}
	g.press(menuKeys{right: true})
	if v.entry.ID != "block_log" {
		t.Errorf("Right on a page went to %s, want the next, locked or not", v.entry.ID)
	}
	g.escape()
	if v.on != onTiles || v.tile != 6 {
		t.Fatalf("Esc on the log's page: on %d, tile %d; want its tile", v.on, v.tile)
	}
	for i := 0; i < 3; i++ { // tile 6 is in the third column
		g.press(menuKeys{left: true})
	}
	if v.on != onList {
		t.Errorf("Left from the first column did not go back to the list: on %d", v.on)
	}
}

func TestSearchTakesSpaceAndOpensOnlyWhatIsFound(t *testing.T) {
	g := inCodex(t)
	v := &g.menu.codex
	g.press(menuKeys{next: true})
	if v.on != onSearch {
		t.Fatalf("Tab did not go to search: on %d", v.on)
	}
	g.press(menuKeys{space: true})
	if v.entry != nil || v.on != onSearch {
		t.Error("Space in the search box did something other than type")
	}
	v.text = "sand" // a block not placed yet: locked
	g.press(menuKeys{down: true})
	if v.on != onSearch {
		t.Error("search moved into results that cannot be there")
	}
	v.text = "SWORD"
	g.press(menuKeys{choose: true})
	g.press(menuKeys{choose: true})
	if v.entry == nil || v.entry.ID != "sword_and_shield" {
		t.Fatalf("Enter, Enter on a search for sword opened %v", v.entry)
	}
}

func TestChoosingACategoryLeavesSearch(t *testing.T) {
	g := inCodex(t)
	v := &g.menu.codex
	v.cat = catIndex(t, "building_materials")
	v.text, v.on = "sword", onList // Tab from a populated search box.
	g.press(menuKeys{right: true})
	if v.text != "" || v.on != onTiles || v.tile != 0 {
		t.Fatalf("choosing a category with search text: text %q, on %d, tile %d", v.text, v.on, v.tile)
	}
	g.press(menuKeys{choose: true})
	if v.entry == nil || v.entry.ID != "block_planks" {
		t.Fatalf("Enter opened %v, want the first tile now shown for building materials", v.entry)
	}
}

func TestLockedMenuPictureStaysLockedAfterFindingItsEntry(t *testing.T) {
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	const id = "place_training_grounds"
	g.found[id] = true // -grounds finds it before showMenu takes the picture.
	showMenu(g, "locked")
	if g.menu.codex.entry == nil || g.menu.codex.entry.ID != id {
		t.Fatalf("locked picture opened %v, want %s", g.menu.codex.entry, id)
	}
	if g.found[id] {
		t.Fatal("the entry selected for the locked picture is still found")
	}
}

func TestOnlyFoundLinksCanBeFollowed(t *testing.T) {
	g := inCodex(t)
	v := &g.menu.codex
	v.open(codexBook.Entry("sword_and_shield"))
	near := links(v.entry, g.found)
	for _, e := range near {
		if !g.found[e.ID] {
			t.Errorf("a link to %s, which is locked, can be followed", e.ID)
		}
	}
	// Its Twists are found with it (#481); the training grounds are not yet.
	if len(near) != 2 || near[0].ID != "family_melee" || near[1].ID != "twists_of_the_sword" {
		t.Fatalf("links that can be followed: %v", near)
	}
	g.press(menuKeys{next: true})
	g.press(menuKeys{choose: true})
	if v.entry.ID != "family_melee" || v.cat != catIndex(t, "weapon_families") {
		t.Errorf("following the link opened %s in category %d", v.entry.ID, v.cat)
	}
}

func TestEveryIconInTheCodexCanBeDrawn(t *testing.T) {
	known := func(name string) bool {
		_, block := blockNamed(name)
		return name == "" || block || ui.IconNamed(name) != ui.NoIcon
	}
	for _, c := range codexBook.Categories {
		if !known(c.Icon) {
			t.Errorf("category %s: icon %q", c.ID, c.Icon)
		}
		for _, e := range c.Entries {
			if !known(e.Icon) {
				t.Errorf("entry %s: icon %q", e.ID, e.Icon)
			}
			for _, s := range e.Skills {
				if !known(s.Icon) {
					t.Errorf("entry %s, skill %s: icon %q", e.ID, s.Name, s.Icon)
				}
			}
		}
	}
	if howToFind(&codex.Entry{Unlock: codex.Unlock{Type: codex.PlaceBlock}}) == howToFind(&codex.Entry{Unlock: codex.Unlock{Type: codex.HitEnemy}}) {
		t.Error("the plain words for finding an entry do not change with what finds it")
	}
}
