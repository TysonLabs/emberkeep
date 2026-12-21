package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// cleared is a game on Dungeon Clear with what the run gave.
func cleared(t *testing.T, f gear.Found) (*game, *said) {
	t.Helper()
	g, link := delver(t)
	g.hear([]proto.Event{
		proto.DungeonHaul{XP: 120, Found: f},
		proto.DungeonState{Run: 3, Dungeon: "root_cellar", Phase: proto.DungeonClear, Room: 3, Rooms: 4},
	})
	if !g.clearing() {
		t.Fatal("not on Dungeon Clear")
	}
	return g, link
}

// Dungeon Clear points to where the loot went, with a button for each
// place that has something to see (#338).
func TestDungeonClearPointsToTheLoot(t *testing.T) {
	said := strings.Join(clearPointer[:], " ")
	for _, want := range []string{"Inventory [I]", "Character [P]", "Hearth"} {
		if !strings.Contains(said, want) {
			t.Errorf("the pointer does not name %q", want)
		}
	}
	hood := gear.Piece{ID: 7, Slot: gear.Head, Quality: gear.Uncommon}
	for _, c := range []struct {
		f    gear.Found
		want []clearGo
	}{
		{gear.Found{}, []clearGo{goHearth}},
		{gear.Found{Essence: 14, Materials: map[string]int{"root_fibre": 3}}, []clearGo{goInventory, goHearth}},
		{gear.Found{Essence: 14, Pieces: []gear.Piece{hood}}, []clearGo{goInventory, goCharacter, goHearth}},
	} {
		got := clearGoes(proto.DungeonHaul{Found: c.f})
		if len(got) != len(c.want) {
			t.Errorf("%+v: buttons %v, want %v", c.f, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%+v: buttons %v, want %v", c.f, got, c.want)
			}
		}
	}
}

// Found gear is in Inventory until it is worn. Character shows equipped
// gear, so the clear screen must not tell a keeper that an unworn find is
// already visible there.
func TestDungeonClearSaysCharacterShowsEquippedGear(t *testing.T) {
	said := strings.Join(clearPointer[:], " ")
	if strings.Contains(said, "see it on your Character") || !strings.Contains(said, "Character [P] shows the gear you wear") {
		t.Errorf("loot pointer %q", said)
	}
}

// A menu opened by a Dungeon Clear button waits one frame before drawing.
// At supported window sizes, Open Inventory overlaps Inventory's next-page
// control; the release that opens the menu must not turn that page too.
func TestDungeonClearMenuWaitsOutItsOpeningRelease(t *testing.T) {
	hood := gear.Piece{ID: 7, Slot: gear.Head, Quality: gear.Uncommon}
	g, _ := cleared(t, gear.Found{Pieces: []gear.Piece{hood}})
	g.useClearGo(goInventory)
	if g.rpgDraws() {
		t.Error("Inventory drew in the frame whose release opened it")
	}
	if !g.rpgDraws() {
		t.Error("Inventory did not draw on the following frame")
	}
}

// Open Inventory (on the loot) and Open Character open over Dungeon Clear;
// their keys and Esc close them, back to the screen, whose Enter waits.
func TestDungeonClearOpensTheMenusOnTheLoot(t *testing.T) {
	hood := gear.Piece{ID: 7, Slot: gear.Head, Quality: gear.Uncommon}
	g, link := cleared(t, gear.Found{Essence: 14, Pieces: []gear.Piece{hood}})
	g.useClearGo(goInventory)
	if g.rpg.open != rpgInventory || !g.rpg.gear.only || g.rpg.gear.slot != gear.Head {
		t.Fatalf("Inventory %d at %+v", g.rpg.open, g.rpg.gear)
	}
	if g.gearWhy() == "" || g.gearWhy() == "Not inside a dungeon!" {
		t.Errorf("Wear on Dungeon Clear says %q", g.gearWhy())
	}
	if !g.rpgKeysWork() {
		t.Error("I does not close the Inventory opened from Dungeon Clear")
	}
	g.pressRPG(rpgInventory)
	if g.rpg.open != rpgNone || !g.clearing() {
		t.Fatalf("I: menu %d, clearing %v", g.rpg.open, g.clearing())
	}
	g.useClearGo(goCharacter)
	if g.rpg.open != rpgCharacter {
		t.Fatalf("Character %d at %+v", g.rpg.open, g.rpg.gear)
	}
	g.escape()
	if g.rpg.open != rpgNone || !g.clearing() || len(dungeonActs(link)) != 0 {
		t.Errorf("Esc: menu %d, clearing %v, told %+v", g.rpg.open, g.clearing(), dungeonActs(link))
	}
	// With nothing open the keys still wait on Dungeon Clear (#337).
	if g.rpgKeysWork() {
		t.Error("the menu keys work on Dungeon Clear")
	}
	if v := lootView(gear.Found{Essence: 3}); v.only {
		t.Errorf("materials only: %+v", v)
	}
	if v := lootView(gear.Found{Pieces: []gear.Piece{{ID: 9, Slot: gear.Weapon}}}); !v.only || v.slot != gear.Weapon {
		t.Errorf("a weapon: %+v", v)
	}
}

// Visit Hearth leaves the dungeon, and the Hearth opens once home.
func TestVisitHearthOpensTheHearthAtHome(t *testing.T) {
	g, link := cleared(t, gear.Found{Essence: 14})
	g.useClearGo(goHearth)
	if a := dungeonActs(link); len(a) != 1 || a[0].Act != proto.DungeonLeave || !g.hearthNext {
		t.Fatalf("told %+v, waiting %v", a, g.hearthNext)
	}
	g.visitHearth(true)
	if g.guide.hearth.open || !g.hearthNext {
		t.Fatal("the Hearth opened before the keeper was home")
	}
	// Home: the server moved the keeper and the land is drawn.
	g.at = travel{realm: proto.Land}
	g.dungeon = nil
	g.visitHearth(false)
	if g.guide.hearth.open {
		t.Fatal("the Hearth opened before the land was drawn")
	}
	g.visitHearth(true)
	if !g.at.menu || !g.guide.hearth.open || g.guide.entry != guideLand || g.hearthNext {
		t.Errorf("guide %v, hearth %v, entry %d, waiting %v", g.at.menu, g.guide.hearth.open, g.guide.entry, g.hearthNext)
	}
}

// Loot toasts say where the loot went (#338).
func TestLootToastsPointToTheInventory(t *testing.T) {
	f := gear.Found{Essence: 5, Fragments: 1, Materials: map[string]int{"root_fibre": 2},
		Pieces: []gear.Piece{{ID: 1, Slot: gear.Head, Quality: gear.Uncommon}}}
	got, _ := toastsFor(gear.Built(), f)
	for _, ts := range got {
		want := materialHint
		if ts.kind == toastPiece {
			want = gearHint
		}
		if ts.hint != want {
			t.Errorf("%q: hint %q, want %q", ts.words, ts.hint, want)
		}
	}
	if !strings.Contains(gearHint, "I for Inventory to wear it") || !strings.Contains(materialHint, "Hearth") {
		t.Errorf("hints %q, %q", gearHint, materialHint)
	}
}

// Talents & Abilities shows the skills still to come at levels 2, 4, 6
// and 8, and says so in its Abilities header (#338).
func TestTalentsShowTheSkillsToCome(t *testing.T) {
	tu := progress.Built()
	var levels []string
	for level := 1; level <= progress.MaxLevel; level++ {
		if isSkillLevel(tu, level) {
			levels = append(levels, fmt.Sprint(level))
		}
	}
	if got := strings.Join(levels, ","); got != "2,4,6,8" {
		t.Fatalf("skill levels %s", got)
	}
	if skillsGive != "New skills at Levels 2, 4, 6 and 8" {
		t.Errorf("header %q", skillsGive)
	}
}

// Levels 7 and 9 offer the level 3 and 5 perks again: they show their
// rank, and the total once picked twice, for every weapon (#338).
func TestPerksOfferedAgainShowTheirRank(t *testing.T) {
	tu := progress.Built()
	for f := progress.Family(0); f < progress.Families; f++ {
		for at := range tu.Weapons[f].Perks {
			for i, p := range tu.Weapons[f].Perks[at] {
				name, line := perkWords(tu, f, at, i)
				if at < 2 {
					if name != p.Name || line != p.Line {
						t.Errorf("%v level %d: %q %q", f, tu.PerkLevels[at], name, line)
					}
					continue
				}
				if name != p.Name+" II" || rankLines[p.ID] == "" || line != rankLines[p.ID] {
					t.Errorf("%v level %d: %q %q", f, tu.PerkLevels[at], name, line)
				}
			}
		}
	}
	c := progress.New()
	c.Weapons[progress.Bow].Level = 7
	c.Weapons[progress.Bow].Perks[0] = 1 // Swift Arrows at 3
	if got := perkTotal(tu, c, progress.Bow, 2, 0); got != "" {
		t.Errorf("before the second pick: %q", got)
	}
	c.Weapons[progress.Bow].Perks[2] = 1 // and again at 7
	if got := perkTotal(tu, c, progress.Bow, 2, 0); got != "Now +30%" {
		t.Errorf("picked twice: %q", got)
	}
	c.Weapons[progress.Bow].Perks[0] = 2 // Wide Rain at 3: Swift Arrows only once
	if got := perkTotal(tu, c, progress.Bow, 2, 0); got != "" {
		t.Errorf("picked once: %q", got)
	}
}

// What the levels give is said plainly (#338), and the Keeper Level says
// what it really gives (#367): the server's numbers from the tuning.
func TestWhatLevelsGiveIsPlain(t *testing.T) {
	for _, line := range []string{weaponGives, skillsGive} {
		low := strings.ToLower(line)
		for _, no := range []string{"bonus", "health", "stronger", "progress →", "my gear"} {
			if strings.Contains(low, no) {
				t.Errorf("%q says %q", line, no)
			}
		}
	}
	tu := progress.Built()
	for _, c := range []struct {
		level int
		want  string
	}{{1, "Level up for more Health and Damage!"}, {4, "Gives +24 Health · +3% Damage"}, {10, "Gives +72 Health · +9% Damage"}} {
		if got := keeperGives(tu, c.level); got != c.want {
			t.Errorf("keeper level %d: %q, want %q", c.level, got, c.want)
		}
	}
	for _, c := range []struct {
		f     progress.Family
		level int
		want  string
	}{{progress.Bow, 1, weaponGives}, {progress.Bow, 6, "+30% Damage · Perks and skills: Press K"}, {progress.SwordShield, 10, "+54% Damage · Perks and skills: Press K"},
		// The weapon level heals more too (#371 S3).
		{progress.EmberCenser, 6, "+30% Damage and Healing · Perks and skills: Press K"}} {
		if got := weaponGivesAt(tu, c.f, c.level); got != c.want {
			t.Errorf("%s level %d: %q, want %q", c.f.ID(), c.level, got, c.want)
		}
	}
}

// Character's stats add what the levels give to the gear's (#367), as
// the server does.
func TestKeeperStatsAddTheLevels(t *testing.T) {
	tu, pt := gear.Built(), progress.Built()
	c := progress.New()
	c.Level, c.Weapons[progress.Bow].Level = 10, 10
	st := keeperStats(tu, pt, gear.Kit{}, c, progress.Bow)
	if st[0][1] != "172" || st[1][1] != "+63%" {
		t.Errorf("level 10, no gear: %v, want 172 health and +63%%", st)
	}
	if st := keeperStats(tu, pt, gear.Kit{}, progress.New(), progress.Bow); st[0][1] != "100" || st[1][1] != "+0%" {
		t.Errorf("a new keeper: %v", st)
	}
}
