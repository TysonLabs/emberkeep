package main

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func TestSkillWeaponRowsFitEveryBuiltType(t *testing.T) {
	for _, screenTall := range []float32{ui.MinHeight, 720, 1080} {
		pane := paneRect(1280, screenTall)
		roomTall := pane.H - rpgHead - 16 - rpgFoot - 12
		listTall := roomTall - rpgSecHead - rpgSecPad
		for rows := 1; rows <= int(progress.Types); rows++ {
			rh := talentWeaponRowHeight(listTall, rows)
			bottom := float32(rows)*rh + float32(rows-1)*talentGap(rows)
			if rh < float32(ui.Body)+2 || bottom > listTall+0.01 {
				t.Errorf("at %.0f px tall, %d weapon rows of %.1f use %.1f of the %.1f panel", screenTall, rows, rh, bottom, listTall)
			}
		}
	}
}

// The banners say what the copy on #322 says, and what each weapon level
// gives and where to pick it (#338).
func TestTheLevelUpBanners(t *testing.T) {
	tu := progress.Built()
	old := progress.New()
	old.Level = 3
	old.Weapons[progress.FireStaff].Level = 2
	old.Weapons[progress.SwordShield].Level = 2
	old.Weapons[progress.Bow].Level = 9
	old.Weapons[progress.Bow].Twists.Picks = [progress.Perks]uint8{1, 2, 1, 0}
	now := old
	now.Level = 4
	now.Weapons[progress.SwordShield].Level = 3
	now.Weapons[progress.Bow].Level = 10
	now.Weapons[progress.FireStaff].Level = 3
	got := levelUps(old, now, tu)
	want := []string{"Keeper Level 4! +8 Health · +1% Damage", "Sword & Shield Level 3! +6% Damage · Pick a Twist! Press K",
		"Bow Level 10! +6% Damage · Pick your mastery! Press K", "Fire Staff Level 3! +6% Damage · Pick a Twist! Press K"}
	if len(got) != len(want) {
		t.Fatalf("banners %+v", got)
	}
	for i := range want {
		if said := bannerSays(got[i]); said != want[i] {
			t.Errorf("banner %d: %q, want %q", i, said, want[i])
		}
	}
	if !got[0].keeper || got[2].family != progress.Bow {
		t.Errorf("banners %+v", got)
	}
	// A level with no Twist to pick names the weapon.
	was := now
	now.Weapons[progress.Bow].Level = 4
	was.Weapons[progress.Bow].Level = 3
	if b := levelUps(was, now, tu); len(b) != 1 || bannerSays(b[0]) != "Bow Level 4! +6% Damage · New skill: Triple Shot!" {
		t.Errorf("banners %+v", b)
	}
	if levelBannerTime < 3.5 || levelBannerTime > 4.5 {
		t.Errorf("a banner shows %v s, want about 4", levelBannerTime)
	}
}

// bannerSays is a banner's words and what the level gives, as one line.
func bannerSays(b levelUp) string {
	if b.more == "" {
		return b.words
	}
	return b.words + " " + b.more
}

// The second line makes a weapon-level banner taller. The +XP tick starts
// below that actual bottom instead of being covered by the banner.
func TestXPTickStartsBelowTheTwoLineBanner(t *testing.T) {
	b := levelUp{words: "Bow Level 3!", more: "Pick a Twist! Press K"}
	lv := levels{banners: []levelUp{b}}
	bottom := levelBannerTop + levelBannerHeight(b)
	if got, want := levelTickTop(lv), bottom+16; got != want {
		t.Errorf("XP tick starts at %v, want %v below the banner", got, want)
	}
}

// A gain can cross more than one level; each level gets the banner whose
// words belong to that level, rather than only the last level getting one.
func TestEveryGainedLevelGetsABanner(t *testing.T) {
	tu := progress.Built()
	old := progress.New()
	now := old
	now.Level = 4
	now.Weapons[progress.Bow].Level = 4
	got := levelUps(old, now, tu)
	want := []string{
		"Keeper Level 2! +8 Health · +1% Damage", "Keeper Level 3! +8 Health · +1% Damage", "Keeper Level 4! +8 Health · +1% Damage",
		"Bow Level 2! +6% Damage · New skill: Leap Back!", "Bow Level 3! +6% Damage · Pick a Twist! Press K", "Bow Level 4! +6% Damage · New skill: Triple Shot!",
	}
	if len(got) != len(want) {
		t.Fatalf("banners %+v", got)
	}
	for i := range want {
		if said := bannerSays(got[i]); said != want[i] {
			t.Errorf("banner %d: %q, want %q", i, said, want[i])
		}
	}
}

// The first Progress after joining shows nothing; later ones show the XP
// and the levels gained.
func TestProgressShowsXPAfterTheFirst(t *testing.T) {
	g := fighter()
	c := progress.New()
	g.hear([]proto.Event{proto.Progress{Character: c, XP: 0}})
	if len(g.levels.ticks) != 0 || len(g.levels.banners) != 0 {
		t.Fatalf("joining showed %+v", g.levels)
	}
	c.Level = 2
	g.hear([]proto.Event{proto.Progress{Character: c, XP: 30}})
	if len(g.levels.ticks) != 1 || g.levels.ticks[0].n != 30 || len(g.levels.banners) != 1 {
		t.Errorf("after a level: %+v", g.levels)
	}
	g.levels.pass(levelBannerTime + xpTickTime)
	if len(g.levels.ticks) != 0 || len(g.levels.banners) != 0 {
		t.Errorf("still showing: %+v", g.levels)
	}
}

func TestEscapeFromTalentsReturnsToPlay(t *testing.T) {
	g := fighter()
	g.openRPG(rpgTalents)
	g.escape()
	if g.rpg.open != rpgNone || g.menu.open {
		t.Fatalf("Esc left the menu %d open, game menu %v", g.rpg.open, g.menu.open)
	}
}

func TestCharacterPictureUsesTheSampleWeaponInHand(t *testing.T) {
	g := fighter()
	showMenu(g, "character")
	if g.progress.Character.Hand != progress.Bow || g.inHand() != progress.Bow {
		t.Fatalf("sample hand %v, displayed weapon %v", g.progress.Character.Hand, g.inHand())
	}
}

// A skill level's banner names the skill it brings (#371), and says to
// press K when the fighting bar was full.
func TestASkillLevelNamesItsSkill(t *testing.T) {
	tu := progress.Built()
	was := progress.New()
	was.Weapons[progress.Bow].Level = 5
	was.Weapons[progress.Bow].Twists.Picks = [progress.Perks]uint8{1, 2, 1, 0}
	now := was
	now.Weapons[progress.Bow].Level = 6
	if b := levelUps(was, now, tu); len(b) != 1 || bannerSays(b[0]) != "Bow Level 6! +6% Damage · New skill: Piercing Arrow! Press K to put it on your bar" { // Volley is on it too (#606)
		t.Errorf("banners %+v", b)
	}
	// A bow of five skills: the fifth, at level 8, finds the bar full.
	bow := *combat.Of(progress.Bow)
	bow.Skills, bow.Signature = nil, 0
	for i, l := range []int{1, 2, 4, 6, 8} {
		sk := combat.Of(progress.Bow).Skills[0]
		sk.Level, sk.Name = l, fmt.Sprintf("Skill %d", i+1)
		bow.Skills = append(bow.Skills, sk)
	}
	now.Weapons[progress.Bow].Level = 8
	if got := newSkill(&bow, now, progress.Bow); got != "New skill: Skill 5! Press K to put it on your bar" {
		t.Errorf("at level 8: %q", got)
	}
	now.Weapons[progress.Bow].Level = 6
	if got := newSkill(&bow, now, progress.Bow); got != "New skill: Skill 4!" {
		t.Errorf("at level 6: %q", got)
	}
}

// ABILITIES has a tile for the signature skill and each skill level
// (#371): a locked one waits for its level, and an unlocked one shows its
// slot. Putting one on the bar takes the place of what was in that slot.
func TestTheAbilitiesTilesFollowTheLevelAndTheBar(t *testing.T) {
	tu := progress.Built()
	bow := combat.Of(progress.Bow)
	pa := 0
	for i, s := range bow.Skills {
		if s.ID == "piercing_arrow" {
			pa = i + 1
		}
	}
	tiles := abilityTiles(bow, tu, 5, [progress.BarSlots]uint8{})
	if len(tiles) != 6 {
		t.Fatalf("tiles %+v", tiles)
	}
	if a := tiles[0]; a.sk == nil || a.sk.ID != "volley" || !a.open || a.slot != 1 {
		t.Errorf("the signature: %+v", a)
	}
	if a := tiles[1]; a.sk == nil || a.sk.ID != "rain_of_arrows" || !a.open || a.slot != 2 {
		t.Errorf("rain of arrows, still to choose: %+v", a)
	}
	if a := tiles[4]; a.level != 6 || a.sk == nil || a.sk.ID != "piercing_arrow" || a.open || a.slot != 0 {
		t.Errorf("piercing arrow at level 5: %+v", a)
	}
	tiles = abilityTiles(bow, tu, 6, [progress.BarSlots]uint8{6})
	if a := tiles[4]; !a.open || a.slot != 1 || tiles[1].slot != 2 {
		t.Errorf("piercing arrow in slot 1: %+v, rain %+v", a, tiles[1])
	}
	// From a bar of only Rain of Arrows and Piercing Arrow.
	kept := [progress.BarSlots]uint8{1, 6}
	only := func(level int) [progress.BarSlots]uint8 { return bow.Loadout(bow.Bar(level, kept)) }
	if got := putOnBar(bow, 6, kept, pa, 1); got[0] != 6 || got[1] != 1 {
		t.Errorf("piercing arrow into slot 1: %v, from %v", got, only(6))
	}
	if err := bow.CheckLoadout(6, putOnBar(bow, 6, kept, 1, 2)); err != nil {
		t.Errorf("a put the server refuses: %v", err)
	}
}
