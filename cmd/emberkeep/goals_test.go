package main

import (
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestAchievementsAreEarnedFromTheStats(t *testing.T) {
	s := stats{walked: 140, placed: 37, hits: 50, visits: 1, backs: 1}
	earned := map[string]bool{}
	for _, a := range shown(showEarned, &s) {
		earned[a.name] = true
	}
	for _, want := range []string{"First steps", "Practice makes perfect", "Home sweet home"} {
		if !earned[want] {
			t.Errorf("%s is not earned", want)
		}
	}
	if len(earned) != 3 || len(shown(showNotYet, &s)) != 3 || len(shown(showAll, &s)) != len(achievements) {
		t.Errorf("the filters split %d achievements wrongly", len(achievements))
	}
	b := &achievements[1] // Builder
	if done, at := b.earned(&stats{placed: 500}); !done || at != b.goal {
		t.Errorf("past the goal: done %v at %d; the bar never runs over", done, at)
	}
}

func TestEveryChallengeFileLoads(t *testing.T) {
	for _, err := range tiersWrong {
		t.Error(err)
	}
	if len(gameTiers) == 0 || gameTiers[0].Name != "Spring tier" || len(gameTiers[0].Challenges) != 9 {
		t.Fatalf("tiers: %v", gameTiers)
	}
	tiers, errs := loadTiers(fstest.MapFS{
		"c/a.json": {Data: []byte(`{"$schema_version":1,"tier":{"name":"Summer","order":2},"challenges":[{"id":"x","name":"X","body":"Do x.","unlocks":"A thing"},{"id":"y","name":"Y"}]}`)},
		"c/b.json": {Data: []byte(`{"$schema_version":2,"tier":{"name":"Autumn"}}`)},
		"c/c.json": {Data: []byte(`nope`)},
		"c/d.json": {Data: []byte(`{"$schema_version":1,"tier":{"name":"Spring","order":1},"challenges":[]}`)},
	}, "c")
	if len(errs) != 3 || len(tiers) != 2 || tiers[0].Name != "Spring" || len(tiers[1].Challenges) != 1 {
		t.Errorf("loaded %d tiers with %d errors: %v", len(tiers), len(errs), errs)
	}
}

func TestTheKeysOfTheGoalPanes(t *testing.T) {
	g := newGame(worldgen.New(1, 1), new(world.World), ownX+0.5, ownZ+0.5)
	g.toggleGuide()
	g.guide.entry = guideAchievements
	g.openFromGuide(paneAchievements)
	g.press(menuKeys{left: true})
	if g.menu.goals.filter != showNotYet {
		t.Errorf("Left from All went to filter %d, want Not yet (round the end)", g.menu.goals.filter)
	}
	g.escape()
	if g.menu.open || !g.at.menu || g.guide.entry != guideAchievements {
		t.Fatal("Esc from Achievements did not go back to its page in the Guide")
	}
	g.guide.entry = guideChallenges
	g.openFromGuide(paneChallenges)
	for i := 0; i < 20; i++ {
		g.press(menuKeys{down: true})
	}
	if g.menu.goals.row != len(gameTiers[0].Challenges)-1 {
		t.Errorf("Down stopped at row %d", g.menu.goals.row)
	}
	g.press(menuKeys{left: true}) // no tier before spring
	if g.menu.goals.tier != 0 {
		t.Error("Left went to a tier that is not there")
	}
	g.escape()
	if g.menu.open || !g.at.menu || g.guide.entry != guideChallenges {
		t.Error("Esc from Challenges did not go back to its page in the Guide")
	}
}

func TestTheChosenRowIsAlwaysInView(t *testing.T) {
	for _, c := range []struct{ sel, fits, rows, want int }{{0, 6, 8, 0}, {5, 6, 8, 0}, {6, 6, 8, 1}, {7, 6, 8, 2}, {3, 6, 4, 0}} {
		if got := listStart(c.sel, c.fits, c.rows); got != c.want {
			t.Errorf("listStart(%d, %d, %d) = %d, want %d", c.sel, c.fits, c.rows, got, c.want)
		}
	}
}

func TestOnlyComingBackHomeEarnsHomeSweetHome(t *testing.T) {
	var home *achievement
	for i := range achievements {
		if achievements[i].name == "Home sweet home" {
			home = &achievements[i]
		}
	}
	if home == nil {
		t.Fatal("no Home sweet home")
	}
	if done, _ := home.earned(&stats{visits: 1}); done {
		t.Error("earned by going to the training grounds without coming back")
	}
	if done, _ := home.earned(&stats{visits: 1, backs: 1}); !done {
		t.Error("not earned after coming back home")
	}
}
