package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestHoldingAltFreesTheMouse(t *testing.T) {
	g := new(game)
	if !g.wantsMouse(true, false) || g.wantsMouse(true, true) {
		t.Error("holding Left Alt does not free the mouse, or the mouse is free without it")
	}
	g.at.menu = true // the Guide frees it too
	if g.wantsMouse(true, false) {
		t.Error("the Guide does not free the mouse")
	}
}

func TestEveryGuideEntryHasWords(t *testing.T) {
	for e := guideEntry(0); e < guideEntries; e++ {
		// The ideas page has its cards instead of words, the Dungeons
		// page its dungeons' cards (#324), and Statistics its tiles (#337).
		if guideRows[e].name == "" || ui.IconNamed(guideRows[e].icon) == ui.NoIcon || guideText[e] == "" && e != guideIdeas && e != guideDungeons && e != guideStats {
			t.Errorf("entry %d has no name, icon or words", e)
		}
	}
}

func TestTheGuideUsesTheCurrentTravelAndBlueprintControls(t *testing.T) {
	if text := guideText[guideLand]; !strings.Contains(text, "from anywhere") || strings.Contains(text, "stand beside") {
		t.Errorf("the land entry gives the old travel rule: %q", text)
	}
	if text := guideText[guideWorkshop]; !strings.Contains(text, "1/8") || !strings.Contains(text, "Build Library (X)") || strings.Contains(text, "Blueprint brush") {
		t.Errorf("the workshop entry gives the old brush controls: %q", text)
	}

	w := workshop.Build()
	w.Set(workshop.Min, workshop.Floor, workshop.Min, world.Brick)
	g := &game{valley: w, link: new(said)}
	g.saveBlueprint(0, "Wall")
	if !strings.Contains(g.said, "Press X to put it on your build bar") || strings.Contains(g.said, "Blueprint brush") {
		t.Errorf("saving a blueprint gives the old brush controls: %q", g.said)
	}
}

// TestNoCopyNamesTheOldBarKeys checks #311: nothing tells players of the
// [ ] pages or of X showing the blueprints.
func TestNoCopyNamesTheOldBarKeys(t *testing.T) {
	for e, text := range guideText {
		if strings.Contains(text, "[ or ]") || strings.Contains(text, "press X to show") || strings.Contains(text, "press X in build mode") {
			t.Errorf("entry %d names the old keys: %q", e, text)
		}
	}
}

// TestCurrentDocsNameTheBuildLibrary checks #311's design and playtest
// copy, including the old-release notes that players can still read.
func TestCurrentDocsNameTheBuildLibrary(t *testing.T) {
	design, err := os.ReadFile("../../docs/design.md")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(design); !strings.Contains(text, "The Build Library (X) puts a blueprint") || strings.Contains(text, "X\nshows the blueprints in the build bar") {
		t.Error("the design document gives the old blueprint-bar controls")
	}

	playtest, err := os.ReadFile("../../docs/playtest.md")
	if err != nil {
		t.Fatal(err)
	}
	// The current build's section names the current protocol. The 0.8.3
	// section, where the Build Library came, keeps its controls; the
	// older sections are history, kept as released.
	section := func(from string) string {
		_, text, _ := strings.Cut(string(playtest), from)
		text, _, _ = strings.Cut(text, "\n## ")
		return text
	}
	if current := section("## What to try in "); !strings.Contains(current, fmt.Sprintf("protocol %d", proto.Version)) {
		t.Error("the playtest's current section does not give the current protocol")
	}
	if text := section("## What to try in 0.8.3\n"); !strings.Contains(text, "Build Library") || strings.Contains(text, "press ] for") || strings.Contains(text, "the bar shows your\n  blueprints") {
		t.Error("the playtest's 0.8.3 section gives the old build-bar controls")
	}
}

// The newest playtest section, a next-build note or a just-released
// version, must keep telling testers which servers it can join.
func TestAbilityDataPlaytestSectionNamesTheCurrentProtocol(t *testing.T) {
	playtest, err := os.ReadFile("../../docs/playtest.md")
	if err != nil {
		t.Fatal(err)
	}
	// The newest section: "the next build" between releases, or the
	// version just released.
	_, current, ok := strings.Cut(string(playtest), "## What to try in ")
	if !ok {
		t.Fatal("no playtest section")
	}
	current, _, _ = strings.Cut(current, "\n## ")
	if want := fmt.Sprintf("protocol %d", proto.Version); !strings.Contains(current, want) {
		t.Errorf("the ability-effects playtest section does not name %s", want)
	}
}

// The S1 skills spec's description of what exists today must move with the
// implementation, rather than retaining the pre-S1 one-skill data model.
func TestWeaponSkillsDocsDescribeBuiltS1(t *testing.T) {
	doc, err := os.ReadFile("../../docs/skills.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(doc)
	for _, stale := range []string{
		"Today\nthose level-ups say \"New skill: Coming soon!\"",
		"Each family has one\n  skill, its signature",
		"the other three are read from\n  `data/weapons/weapons.json`",
	} {
		if strings.Contains(text, stale) {
			t.Errorf("skills.md retains the pre-S1 claim %q", stale)
		}
	}
	if !strings.Contains(text, "the Bow has Rain of Arrows and\n  its level-6 Piercing Arrow") ||
		!strings.Contains(text, "All four weapons and their skills are read from") {
		t.Error("skills.md does not describe the built S1 weapon data")
	}
}

// S1 has only two built Bow skills, so both auto-fill the bar and no Bow
// tile can offer Put on bar yet. The current playtest must not ask for it.
func TestLoadoutPlaytestOnlyAsksForBuiltS1Controls(t *testing.T) {
	doc, err := os.ReadFile("../../docs/playtest.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(doc)
	if strings.Contains(text, "Move a skill with \"Put on bar\"") {
		t.Error("the S1 playtest asks for a Put on bar button no current skill can show")
	}
}

func TestTheWorkshopGuideFitsTheSmallestWindow(t *testing.T) {
	intro := guideIntro(guideWorkshop, proto.Workshop)
	introHeight := float32(0)
	if intro != "" {
		// Even one line and the normal space below it is too tall; the real
		// workshop introduction wraps to several lines at this width.
		introHeight = float32(ui.Body) + 8 + 16
	}
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	goHomeBottom := float32(codexHead+16+44+shopTall+8+ui.ButtonHeight) + introHeight
	if goHomeBottom > footerTop {
		t.Errorf("the workshop's Go home button ends at %v, under the Guide footer at %v", goHomeBottom, footerTop)
	}
}

func TestTheGuideEndsTheGameMenuFadeWhenItOpens(t *testing.T) {
	g := fighter()
	g.at.realm = proto.Grounds
	g.escape()
	g.menu.pass(menuFade, false)
	g.escape()
	if !g.menu.closing || !g.menu.drawn() {
		t.Fatal("the game menu is not fading out")
	}

	g.toggleGuide()
	if !g.at.menu {
		t.Fatal("the Guide did not open during the game menu fade")
	}
	if g.menu.closing || g.menu.drawn() {
		t.Error("the game menu still fades over the Guide")
	}
}

func TestShowMenuReplacesTheAutomaticWorkshopGuide(t *testing.T) {
	for _, what := range []string{"guide", "settings", "sound"} {
		t.Run(what, func(t *testing.T) {
			g := fighter()
			g.at.realm = proto.Workshop
			g.at.menu = true // -workshop -demo opened its default Guide

			showMenu(g, what)
			switch what {
			case "guide":
				if !g.at.menu || g.guide.entry != guideWorkshop || g.menu.open {
					t.Errorf("explicit Guide: open %v, entry %d, game menu %v", g.at.menu, g.guide.entry, g.menu.open)
				}
			case "sound":
				if g.at.menu || !g.menu.open || g.menu.pane != paneSettings || g.menu.set.page != pageSound {
					t.Errorf("explicit Sound: Guide %v, game menu %v, pane %d, page %d", g.at.menu, g.menu.open, g.menu.pane, g.menu.set.page)
				}
			case "settings":
				if g.at.menu || !g.menu.open || g.menu.pane != paneSettings {
					t.Errorf("explicit Settings: Guide %v, game menu %v, pane %d", g.at.menu, g.menu.open, g.menu.pane)
				}
			}
		})
	}
}

func TestGuideScreenshotDrawsTheRequestedPageWithoutDemo(t *testing.T) {
	for _, what := range []string{"ideas", "blueprints"} {
		t.Run(what, func(t *testing.T) {
			g := fighter()
			showMenu(g, what)
			if !drawsGameUI("guide.png", false, g) {
				t.Error("a build-mode screenshot omits the requested Guide")
			}
			if drawsBuildHUD("guide.png", false) {
				t.Error("a Guide screenshot without -demo includes the build HUD")
			}
		})
	}
	if drawsGameUI("world.png", false, &game{}) {
		t.Error("an ordinary build-mode screenshot includes the HUD")
	}
}

func TestTheBlueprintsLibraryFitsTheSmallestWindowFromAnywhere(t *testing.T) {
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	measure := func(text string) float32 { return float32(len(text)) * 9 } // wider than Body Plain
	for _, realm := range []int{proto.Land, proto.Grounds} {
		// The title, the words (wrapped at the page's narrowest), then the
		// library.
		lines := len(ui.Wrap(guideIntro(guideBlueprints, realm), 440, measure))
		bottom := float32(codexHead+16+44) + float32(lines)*(float32(ui.Body)+8) + 16 + libraryTall
		if bottom > footerTop {
			t.Errorf("from %d the library ends at %v, under the Guide footer at %v", realm, bottom, footerTop)
		}
	}
	if guideIntro(guideBlueprints, proto.Workshop) != "" {
		t.Error("in the workshop the Blueprints page has words above the full panel")
	}
}

func TestTheGuideRowsAndIdeasFitTheSmallestWindow(t *testing.T) {
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	rowH := guideRowH(panelHeight)
	if bottom := codexHead + 16 + float32(guideEntries)*(rowH+guideRowGap) - guideRowGap; bottom > footerTop-8+0.01 {
		t.Errorf("the Guide's rows end at %v, at the footer at %v", bottom, footerTop)
	}
	if rowH < 26 {
		t.Errorf("the Guide's rows are %v high at the smallest window: too small to read", rowH)
	}
	if got := guideRowH(1200); got != codexRowH {
		t.Errorf("with room the rows are %v high, want %v", got, codexRowH)
	}
	if guideIntro(guideIdeas, proto.Land) != "" {
		t.Error("the ideas page has words above its cards")
	}
	if bottom := float32(codexHead + 16 + 44 + len(ideas)*(ideaTall+ideaGap) - ideaGap); bottom > footerTop {
		t.Errorf("the ideas end at %v, under the footer at %v", bottom, footerTop)
	}
}

func TestTheComingRowsAndTheIdeasPictures(t *testing.T) {
	if (&game{}).guideNote(guideCreatures) != "Soon" {
		t.Error("the Creature Workshop is not marked Soon")
	}
	// Dungeons are built (#324): Here inside one, nothing elsewhere.
	if (&game{}).guideNote(guideDungeons) != "" || (&game{at: travel{realm: proto.Dungeon}}).guideNote(guideDungeons) != "Here" {
		t.Error("Dungeons is not marked as built")
	}
	if (&game{}).guideNote(guideMyBlocks) != "" {
		t.Error("My Blocks, which is here, is marked Soon (#297)")
	}
	shapes := ideaShapes()
	for i, c := range ideas {
		n := 0
		for _, has := range []bool{shapes[i] != nil, c.icon != "", ideaSmall(c) != nil} {
			if has {
				n++
			}
		}
		if n != 1 {
			t.Errorf("idea %q has %d pictures", c.title, n)
		}
	}
	if shapes[1].Blocks != 1 || shapes[1].World().PartAt(ideaAt, 0, ideaAt) == nil {
		t.Error("the tiny furniture is not small cubes in one block")
	}
}

func TestMyBlocksAndThePainterFitTheSmallestWindow(t *testing.T) {
	panel := ui.Rect{X: 64, Y: 24, W: ui.MinWidth - 128, H: ui.MinHeight - 48}
	footerTop := panel.Y + panel.H - codexEdge - float32(ui.Small)
	x := panel.X + codexEdge + codexListW + 48
	wide := panel.X + panel.W - codexEdge - x
	lines := len(ui.Wrap(guideIntro(guideMyBlocks, proto.Land), wide, func(text string) float32 {
		return wideText(text, ui.Body, ui.Plain)
	}))
	pageTop := panel.Y + codexHead + 16 + 44 + float32(lines)*(float32(ui.Body)+8) + 16
	// The page words, then ten rows of slots.
	if bottom := pageTop + 10*29; bottom > footerTop {
		t.Errorf("the My Blocks slots end at %v, under the footer at %v", bottom, footerTop)
	}
	f := paintLayout(panel)
	if f.right.W < 7*(paintSwatch+3)-3 {
		t.Errorf("the colours column is %v wide: under 7 colours a row", f.right.W)
	}
	if per, side := paletteGrid(f.right.W, len(myblock.Palette)); float32(per)*(side+3)-3 > f.right.W+0.01 {
		t.Errorf("%v colours a row of %v are wider than the column, %v", per, side, f.right.W)
	}
	if hint := f.canvas.Y + f.canvas.H + 10 + float32(ui.Small); hint > panel.Y+panel.H-8 {
		t.Errorf("the canvas's hint ends at %v, past the panel at %v", hint, panel.Y+panel.H)
	}
}

// TestThePaletteRowsAreFull checks #310: the 32 colours fill every row, 16
// by 2 or 8 by 4, at every column width, and the swatches fit the column.
func TestThePaletteRowsAreFull(t *testing.T) {
	n := len(myblock.Palette)
	if n != 32 {
		t.Fatalf("the palette has %d colours; this test expects 32", n)
	}
	for w := float32(150); w <= 700; w += 1 {
		per, side := paletteGrid(w, n)
		if n%per != 0 {
			t.Fatalf("at %v wide, %d colours a row leave a part row of %d", w, per, n%per)
		}
		if per != 8 && per != 16 && per != 32 {
			t.Fatalf("at %v wide, %d colours a row: want 8, 16 or 32", w, per)
		}
		if got := float32(per)*(side+3) - 3; got > w+0.01 {
			t.Fatalf("at %v wide, the row is %v wide", w, got)
		}
		if side > paintSwatch || side < 16 {
			t.Fatalf("at %v wide, a swatch is %v", w, side)
		}
	}
	// The width the 0.8.2 playtest saw (15 a row before): now 8 by 4.
	if per, side := paletteGrid(15*(paintSwatch+3)-3, n); per != 8 || side != paintSwatch {
		t.Errorf("at the playtest's width: %d a row of %v, want 8 of %v", per, side, float32(paintSwatch))
	}
	if per, _ := paletteGrid(16*(paintSwatch+3)-3, n); per != 16 {
		t.Errorf("at sixteen swatches wide: %d a row, want 16", per)
	}
}

// TestMyBlocksForgetFitsTheSmallestWindow checks that Forget's question
// still fits above the Guide footer at 1024x600 with Put on bar added.
func TestMyBlocksForgetFitsTheSmallestWindow(t *testing.T) {
	panel := ui.Rect{X: 64, Y: 24, W: ui.MinWidth - 128, H: ui.MinHeight - 48}
	footerTop := panel.Y + panel.H - codexEdge - float32(ui.Small)
	x := panel.X + codexEdge + codexListW + 48
	wide := panel.X + panel.W - codexEdge - x
	lines := len(ui.Wrap(guideIntro(guideMyBlocks, proto.Land), wide, func(text string) float32 {
		return wideText(text, ui.Body, ui.Plain)
	}))
	pageTop := panel.Y + codexHead + 16 + 44 + float32(lines)*(float32(ui.Body)+8) + 16
	// A normal Forget question must still fit after the four action buttons.
	question := forgetQuestionLines("Red bricks", 180, func(text string) float32 {
		return wideText(text, ui.Small, ui.Plain)
	})
	questionTop := pageTop + 56 + 4*(ui.ButtonHeight+barGap)
	questionBottom := questionTop + float32(len(question)-1)*float32(ui.Small)*1.35 + float32(ui.Small)
	if questionBottom > footerTop {
		t.Errorf("the My Blocks Forget question ends at %v, under the footer at %v", questionBottom, footerTop)
	}
}

// The help for fine building fits the Your land page at home, at the
// smallest window.
func TestTheFineHelpFitsTheSmallestWindow(t *testing.T) {
	panelHeight := float32(ui.MinHeight - 48)
	footerTop := panelHeight - codexEdge - float32(ui.Small)
	wide := float32(ui.MinWidth - 128 - 2*codexEdge - codexListW - 48)
	lines := len(ui.Wrap(guideIntro(guideLand, proto.Land), wide, func(text string) float32 { return wideText(text, ui.Body, ui.Plain) }))
	top := codexHead + 16 + 44 + float32(lines)*(float32(ui.Body)+8) + 16 + ui.ButtonHeight + 8 + float32(ui.Small) + 20
	if bottom := top + fineHelpHead + float32(len(fineHelp)*fineHelpRow); bottom > footerTop {
		t.Errorf("the lines end at %v, under the footer at %v", bottom, footerTop)
	}
	for _, h := range fineHelp {
		if w := fineHelpKeys + wideText(h.text, ui.Body, ui.Plain); w > wide {
			t.Errorf("%q is %v wide, and the page %v", h.text, w, wide)
		}
	}
}
