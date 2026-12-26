package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func readGuide(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func quotedNames(names []string) string { return "`" + strings.Join(names, "`, `") + "`" }

func TestEffectDataGuideNamesTheStrictEmitterKeys(t *testing.T) {
	doc := readGuide(t, "animation.md")
	words := strings.Join(strings.Fields(doc), " ")
	for what, names := range map[string][]string{
		"moves":     impact.MoveNames[:],
		"materials": impact.MaterialNames,
	} {
		if want := quotedNames(names); !strings.Contains(words, want) {
			t.Errorf("the effect data guide does not give the strict %s keys %s", what, want)
		}
	}
	if strings.Count(doc, "there is no default") < 2 {
		t.Error("the effect data guide does not say that moves and materials have no default")
	}
}

func TestAnimationGuideSaysWhenAStanceLoopPlays(t *testing.T) {
	words := strings.Join(strings.Fields(readGuide(t, "animation.md")), " ")
	want := "the keys play round and round while the body stands still; while it moves on foot, the stance holds its first key"
	if !strings.Contains(words, want) {
		t.Errorf("the animation guide does not say %q", want)
	}
}

func TestToolingGuideNamesTheReadersThatAreNotStrict(t *testing.T) {
	words := strings.Join(strings.Fields(readGuide(t, "tooling.md")), " ")
	if !strings.Contains(words, "Except for the Codex and challenge files, the readers are strict") {
		t.Error("the tooling guide claims the Codex and challenge readers reject unknown and duplicate fields")
	}
}

func TestQualityHelpNamesTheFilesThatOwnTheCaps(t *testing.T) {
	if !strings.Contains(qualityUsage, "emitters.json") || !strings.Contains(qualityUsage, "impact.json") || strings.Contains(qualityUsage, "vfx.json") {
		t.Errorf("-quality help says %q", qualityUsage)
	}
}

func TestQualityHelpNamesTheMarksCaps(t *testing.T) {
	if !strings.Contains(qualityUsage, "marks.json") {
		t.Errorf("-quality help leaves out the trail, ripple and ember caps: %q", qualityUsage)
	}
}

func TestServerGuideNamesTheCurrentProtocol(t *testing.T) {
	doc := readGuide(t, "server.md")
	want := fmt.Sprintf("version is protocol %d", proto.Version)
	if !strings.Contains(doc, want) {
		t.Errorf("the server guide does not say %q", want)
	}
	example := regexp.MustCompile(`emberkeep-server [0-9.]+, protocol ([0-9]+)`).FindStringSubmatch(doc)
	if example == nil || example[1] != fmt.Sprint(proto.Version) {
		t.Errorf("the server guide's startup example says %q, want protocol %d", example, proto.Version)
	}
}

func TestPlaytestGuideNamesTheCurrentProtocol(t *testing.T) {
	doc := readGuide(t, "playtest.md")
	current := fmt.Sprintf("The next build is protocol %d", proto.Version)
	if !strings.Contains(doc, current) {
		t.Errorf("the current playtest guide does not say %q", current)
	}
	// Released sections are history: a protocol bump for the next build
	// must not rewrite which protocol the last release spoke.
	for _, released := range []string{"2.10.0 is protocol 36", "2.9.0 is protocol 35", "2.8.0 is protocol 34", "2.7.0 is protocol 32", "2.6.0 is protocol 32", "2.5.0 is protocol 31", "2.4.0 is protocol 30", "2.2.0 is protocol 29", "1.0.0 is protocol 27", "0.8.6 is protocol 13", "0.8.5 is protocol 13"} {
		if !strings.Contains(doc, released) {
			t.Errorf("the playtest guide does not keep %q", released)
		}
	}
}

// A character-record form changes independently of the saved-world form.
// Keep the architecture guide's current form and migration promise together
// when progress.Character gains another saved field (#371).
func TestArchitectureGuideNamesTheCurrentCharacterRecord(t *testing.T) {
	doc := strings.Join(strings.Fields(readGuide(t, "architecture.md")), " ")
	if want := "its own, now 3; form 1 still reads with the default skill loadout"; !strings.Contains(doc, want) {
		t.Errorf("the architecture guide does not say %q", want)
	}
}

func TestDebrisGuideGivesTheCreatureParticleLifetime(t *testing.T) {
	doc := readGuide(t, "ui.md")
	for _, move := range []string{"Sproutling land", "Cinderhound skid"} {
		line := "| " + move + " |"
		at := strings.Index(doc, line)
		if at < 0 {
			t.Errorf("the debris table has no %s row", move)
			continue
		}
		end := strings.IndexByte(doc[at:], '\n')
		if end < 0 || !strings.Contains(doc[at:at+end], "1000 ms (300)") {
			t.Errorf("the %s row does not give its 1000 ms life and 300 ms shrink", move)
		}
	}
}

func TestSeasonOneDocsNameTheBuiltGearAndSkillScreens(t *testing.T) {
	roadmap := strings.Join(strings.Fields(readGuide(t, "roadmap.md")), " ")
	roadmap = strings.ReplaceAll(roadmap, "**", "")
	for _, stale := range []string{
		"Not started: monsters, items, gear, dungeons, seasons.",
		"the screens for them and the other three weapon families are next",
	} {
		if strings.Contains(roadmap, stale) {
			t.Errorf("the roadmap still says %q", stale)
		}
	}
	if !strings.Contains(roadmap, "It is Season 1: three Spring dungeons, the Nature Elemental, four weapons, levels and gear") {
		t.Error("the roadmap does not name Season 1's gear")
	}

	ui := strings.Join(strings.Fields(readGuide(t, "ui.md")), " ")
	ui = strings.ReplaceAll(ui, "**", "")
	if strings.Contains(ui, "| Inventory, character pane, skills, map | Nothing | |") {
		t.Error("the current UI table still calls My Gear and Skills & Perks unbuilt")
	}
	for _, want := range []string{
		// #337 split My Gear into Character and Inventory and renamed
		// Skills & Perks.
		"Character (P), Weapons (U), Inventory (I) and Talents & Abilities (K)",
		"Built: Talents & Abilities for all four weapon families",
	} {
		if !strings.Contains(ui, want) {
			t.Errorf("the UI status does not say %q", want)
		}
	}
}

// A feature's old future-tense wording must leave every living guide when
// the feature ships. Otherwise the same build tells players both that a
// dungeon gives loot and that no dungeon or loot exists (#324, #325).
func TestDungeonDocsNameTheBuiltRunsAndCurrentLoot(t *testing.T) {
	root, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{
		"README.md":       string(root),
		"architecture.md": readGuide(t, "architecture.md"),
		"design.md":       readGuide(t, "design.md"),
		"roadmap.md":      readGuide(t, "roadmap.md"),
		"ui.md":           readGuide(t, "ui.md"),
	}
	stale := []string{
		"comes with the dungeons; until then",
		"when #324 and #325 add them",
		"Dungeons (#324) add their own rule",
		"Dungeons (not built yet)",
		"future home of dungeons",
		"Dungeons will hide it too",
		"once dungeons exist",
		"Nothing drops loot yet",
		"The end boss will add its loot (#325)",
	}
	for name, doc := range docs {
		for _, old := range stale {
			if strings.Contains(doc, old) {
				t.Errorf("%s still says %q", name, old)
			}
		}
	}
	for name, want := range map[string]string{
		"README.md":       "The Spring dungeons give materials and ember essence, and their chests can give pieces.",
		"architecture.md": "the Nature Elemental (`FromEndBoss`) for each keeper in the run (#325)",
		"design.md":       "The three Spring solo dungeons and the Elemental's Garden are built (#324, #325)",
		"roadmap.md":      "the mini-bosses and the Nature Elemental give boss loot, and the Nature Elemental gives each keeper the Spring Ember",
		"ui.md":           "The Nature Elemental gives each keeper their own end-boss loot and one Spring Ember (#325)",
	} {
		words := strings.Join(strings.Fields(docs[name]), " ")
		if !strings.Contains(words, want) {
			t.Errorf("%s does not say %q", name, want)
		}
	}
}

func TestSkillShotStatusNamesBuiltPlayerProjectilesAndHealing(t *testing.T) {
	design := strings.Join(strings.Fields(readGuide(t, "design.md")), " ")
	if strings.Contains(design, "Player projectiles and heals are not built") {
		t.Error("the skill-shot status calls the built player projectiles and healing unbuilt")
	}
	if want := "Player projectiles and healing shapes are built too (#321)"; !strings.Contains(design, want) {
		t.Errorf("the skill-shot status does not say %q", want)
	}
}

func TestGardenGuideNamesBuiltEndBossLoot(t *testing.T) {
	ui := strings.Join(strings.Fields(readGuide(t, "ui.md")), " ")
	if strings.Contains(ui, "The end boss will add its loot (#325)") {
		t.Error("the UI guide still calls the Nature Elemental's built loot future work")
	}
	if want := "The Nature Elemental gives each keeper their own end-boss loot and one Spring Ember (#325)"; !strings.Contains(ui, want) {
		t.Errorf("the UI guide does not say %q", want)
	}
}

func TestBramblebackGuideDoesNotCallTheBuiltAttackOff(t *testing.T) {
	ui := strings.Join(strings.Fields(readGuide(t, "ui.md")), " ")
	if strings.Contains(ui, "its attack is off") {
		t.Error("the UI guide calls the Brambleback's built dungeon attack off")
	}
	if want := "roll's pieces (its emitter is in the data with 30 pieces, but the game does not emit them yet)"; !strings.Contains(ui, want) {
		t.Errorf("the UI guide does not distinguish the missing roll particles: want %q", want)
	}
}

// Shuffle chooses a permutation; it does not guarantee that two runs have
// different room orders. The guides must describe the randomization rather
// than promise a change that a valid shuffle can leave unchanged.
func TestDungeonDocsDoNotPromiseADifferentLayoutEveryRun(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]string{
		"README.md":       string(readme),
		"architecture.md": readGuide(t, "architecture.md"),
		"roadmap.md":      readGuide(t, "roadmap.md"),
	} {
		words := strings.Join(strings.Fields(doc), " ")
		for _, stale := range []string{"Each run is a little different", "the rooms change places and the props move", "change places each run", "with some change each run"} {
			if strings.Contains(words, stale) {
				t.Errorf("%s promises %q", name, stale)
			}
		}
	}
	architecture := strings.Join(strings.Fields(readGuide(t, "architecture.md")), " ")
	if want := "the middle rooms without a chest are shuffled for each run"; !strings.Contains(architecture, want) {
		t.Errorf("the architecture guide does not say %q", want)
	}
}

// Party dungeon worlds, creatures and server-side combat are built. Keep
// their old future-tense architecture notes from contradicting the current
// party protocol section (#326).
func TestPartyArchitectureDoesNotCallBuiltRunsFutureWork(t *testing.T) {
	doc := strings.Join(strings.Fields(readGuide(t, "architecture.md")), " ")
	for _, stale := range []string{
		"More worlds than the two, and one made for a party when it is asked for",
		"Creatures that move and strike back, and players' health. Protocol 4 has their messages",
		"Decided, for later:",
		"A dungeon instance is another world the server runs beside the land",
	} {
		if strings.Contains(doc, stale) {
			t.Errorf("the architecture guide still calls built party-run behavior future work: %q", stale)
		}
	}
	if want := "Parties of one to four keepers on one server, who run dungeons together"; !strings.Contains(doc, want) {
		t.Errorf("the architecture guide does not say %q", want)
	}
}

func TestPartyDocsExcludeTheBossArenaFromExtraFoes(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	root := strings.Join(strings.Fields(string(readme)), " ")
	if want := "rooms bring out more foes for a bigger party, except the Elemental's arena"; !strings.Contains(root, want) {
		t.Errorf("README.md does not say %q", want)
	}
	architecture := strings.Join(strings.Fields(readGuide(t, "architecture.md")), " ")
	if want := "the boss's arena has no common foe, so it gets no extra one"; !strings.Contains(architecture, want) {
		t.Errorf("architecture.md does not say %q", want)
	}
}

func TestReadmeWaitsForSecondWindsBeforeTryAgain(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Join(strings.Fields(string(b)), " ")
	want := "If everyone is down with no second wind coming, \"So close! Try again?\" shows"
	if !strings.Contains(words, want) {
		t.Errorf("README.md does not say %q", want)
	}
}

func TestReadmeSaysOnlyOnePartyInvitationShowsAtATime(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Join(strings.Fields(string(b)), " ")
	words = strings.ReplaceAll(words, "**", "")
	want := "a friend who was invited sees one invitation at a time with Join"
	if !strings.Contains(words, want) {
		t.Errorf("README.md does not say %q", want)
	}
}

func TestGearQualityColoursDoNotForbidDestructiveControls(t *testing.T) {
	ui := strings.Join(strings.Fields(readGuide(t, "ui.md")), " ")
	want := "Orange and red are never gear colours; they still mark danger and destructive actions, including Salvage."
	if !strings.Contains(ui, want) {
		t.Errorf("the quality-colour rule does not say %q", want)
	}
}

func TestGearComparisonGuideNamesTheNoComparisonCases(t *testing.T) {
	ui := strings.Join(strings.Fields(readGuide(t, "ui.md")), " ")
	// #337, #604: the pack and the card say what a piece gives over the one worn.
	for _, want := range []string{
		"A piece that is not better says nothing in its row; its card has what goes up and what goes down.",
		`With nothing worn in the slot, the card says "You wear nothing here yet" and counts all the piece gives; the worn piece says "You wear this" and has no comparison.`,
	} {
		if !strings.Contains(ui, want) {
			t.Errorf("the guide to the Gear page does not say %q", want)
		}
	}
}
