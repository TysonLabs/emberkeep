package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The banners say what the copy on #322 says.
func TestTheLevelUpBanners(t *testing.T) {
	tu := progress.Built()
	old := progress.New()
	old.Level = 3
	old.Weapons[progress.Bow].Level = 2
	old.Weapons[progress.FireStaff].Level = 2
	old.Weapons[progress.EmberCenser].Level = 9
	now := old
	now.Level = 4
	now.Weapons[progress.Bow].Level = 3
	now.Weapons[progress.FireStaff].Level = 3
	now.Weapons[progress.EmberCenser].Level = 10
	got := levelUps(old, now, tu)
	want := []string{"Level 4!", "Level 3! Pick a perk!", "Level 3! Pick a perk!", "Level 10! Pick your mastery!"}
	if len(got) != len(want) {
		t.Fatalf("banners %+v", got)
	}
	for i := range want {
		if got[i].words != want[i] {
			t.Errorf("banner %d: %q, want %q", i, got[i].words, want[i])
		}
	}
	if !got[0].keeper || got[1].family != progress.Bow {
		t.Errorf("banners %+v", got)
	}
	// A level with no perk to pick names the weapon.
	was := now
	now.Weapons[progress.Bow].Perks[0] = 1
	was.Weapons[progress.Bow].Perks[0] = 1
	now.Weapons[progress.Bow].Level = 4
	was.Weapons[progress.Bow].Level = 3
	if b := levelUps(was, now, tu); len(b) != 1 || b[0].words != "Bow Level 4!" {
		t.Errorf("banners %+v", b)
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
		"Level 2!", "Level 3!", "Level 4!",
		"Bow Level 2!", "Level 3! Pick a perk!", "Bow Level 4!",
	}
	if len(got) != len(want) {
		t.Fatalf("banners %+v", got)
	}
	for i := range want {
		if got[i].words != want[i] {
			t.Errorf("banner %d: %q, want %q", i, got[i].words, want[i])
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

// Quick Slam shortens the slam's wait in the game as Progress says.
func TestAWaitPerkShortensTheWait(t *testing.T) {
	g := fighter()
	c := progress.New()
	c.Weapons[progress.SwordShield].Level, c.Weapons[progress.SwordShield].Perks[0] = 3, 2 // Quick Slam
	g.hear([]proto.Event{proto.Progress{Character: c}})
	g.fight.UseSkill(1, true)
	if left, _ := g.fight.Waiting(1); math.Abs(left-combat.SwordAndShield.Skills[0].Wait*0.85) > 1e-9 {
		t.Errorf("the slam waits %v", left)
	}
}

func TestThePerkButtons(t *testing.T) {
	for _, c := range []struct {
		picked, choice int
		reached        bool
		label          string
	}{{0, 1, false, ""}, {0, 1, true, "Pick"}, {1, 1, true, ""}, {2, 1, true, "Swap"}} {
		if got, _ := perkButton(c.picked, c.choice, c.reached); got != c.label {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

func TestEscapeFromSkillsReturnsToProgress(t *testing.T) {
	g := fighter()
	g.menu = gameMenu{open: true, pane: paneSkills}
	g.escape()
	if !g.menu.open || g.menu.pane != paneProgress {
		t.Fatalf("Esc left menu open %v at pane %d", g.menu.open, g.menu.pane)
	}
}

func TestProgressPictureUsesTheSampleWeaponInHand(t *testing.T) {
	g := fighter()
	showMenu(g, "progress")
	if g.progress.Character.Hand != progress.Bow || g.inHand() != progress.Bow {
		t.Fatalf("sample hand %v, displayed weapon %v", g.progress.Character.Hand, g.inHand())
	}
}
