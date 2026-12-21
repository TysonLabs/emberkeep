package main

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A gain that says where it came from rises from there; one that does
// not shows the tick by the banner (#367 part 4).
func TestXPRisesFromWhatGaveIt(t *testing.T) {
	g := new(game)
	c := progress.New()
	g.learnProgress(proto.Progress{Character: c}) // the join's
	at := [3]float64{3, 40, 5}
	g.learnProgress(proto.Progress{Character: c, XP: 10, For: proto.XPEnemy, At: at})
	if len(g.levels.floats) != 1 || len(g.levels.ticks) != 0 || g.levels.floats[0].at != at || g.levels.floats[0].n != 10 {
		t.Fatalf("floats %+v, ticks %+v", g.levels.floats, g.levels.ticks)
	}
	g.learnProgress(proto.Progress{Character: c, XP: 5})
	if len(g.levels.floats) != 1 || len(g.levels.ticks) != 1 {
		t.Fatalf("a gain from nowhere: floats %+v, ticks %+v", g.levels.floats, g.levels.ticks)
	}
	g.levels.pass(xpFloatTime + 0.01)
	if len(g.levels.floats) != 0 {
		t.Errorf("a +XP outlived its time: %+v", g.levels.floats)
	}
	// An enemy's is small, a clear's bigger, the day's first clear says so.
	if _, size, under := xpWords(xpFloat{n: 10, what: proto.XPEnemy}); size >= xpBig || under != "" {
		t.Errorf("an enemy's +XP is size %v with %q", size, under)
	}
	if words, size, under := xpWords(xpFloat{n: 100, what: proto.XPDaily}); words != "+100 XP" || size != xpBig || under != "First clear today!" {
		t.Errorf("the day's first clear: %q %v %q", words, size, under)
	}
	// The clear's and the day's +XP from the keeper do not cover each other.
	fs := []xpFloat{{n: 100, what: proto.XPClear}, {n: 100, what: proto.XPDaily}}
	if up := stackedAt(fs, 1); up < xpTall(fs[1]) || stackedAt(fs, 0) != 0 {
		t.Errorf("the second rises %v over the first, want at least %v", up, xpTall(fs[1]))
	}
	if a, r := xpFloatLook(xpFloatTime/2, true); r != 0 || a <= 0 {
		t.Errorf("with reduced motion: alpha %v, rise %v", a, r)
	}
}

// A level gained starts the burst of light and the sound cue; a gain with
// no level does not (#367 part 4).
func TestALevelUpBurstsAndCues(t *testing.T) {
	g := new(game)
	c := progress.New()
	g.learnProgress(proto.Progress{Character: c})
	g.learnProgress(proto.Progress{Character: c, XP: 10, For: proto.XPEnemy})
	if len(g.bursts) != 0 || g.lastCue != "" {
		t.Fatalf("no level: bursts %+v, cue %q", g.bursts, g.lastCue)
	}
	up := c
	up.Level = 2
	g.learnProgress(proto.Progress{Character: up, XP: 250, For: proto.XPClear})
	if len(g.bursts) != 1 || g.lastCue != cueLevelUp || len(g.levels.banners) != 1 {
		t.Fatalf("a level: bursts %+v, cue %q, banners %d", g.bursts, g.lastCue, len(g.levels.banners))
	}
	if runs := g.burstRuns(); len(runs) != 1 || runs[0].key.Ability != levelUpAbility {
		t.Fatalf("runs %+v", runs)
	}
	g.passBursts(levelBurstTime + 0.01)
	if len(g.bursts) != 0 || len(g.burstRuns()) != 0 {
		t.Errorf("a burst outlived its time: %+v", g.bursts)
	}
}

// A level gained while an opaque menu is open waits to start its
// one-shot light until play can show it. A burst already seen keeps its
// run through a menu, so it is not ended and restarted.
func TestALevelUpBurstStartsWhereItCanBeSeen(t *testing.T) {
	g := new(game)
	g.rpg.open = rpgCharacter
	g.levelBurst()
	if runs := g.burstRuns(); len(runs) != 0 {
		t.Fatalf("a new burst started behind Character: %+v", runs)
	}
	g.rpg.open = rpgNone
	if runs := g.burstRuns(); len(runs) != 1 || !g.bursts[0].started {
		t.Fatalf("the visible burst did not start: runs %+v, burst %+v", runs, g.bursts[0])
	}
	g.rpg.open = rpgCharacter
	if runs := g.burstRuns(); len(runs) != 1 {
		t.Fatalf("Character ended a burst already under way: %+v", runs)
	}
}

// The strip's bar fills toward the XP, fills a level to the end and
// shines, and with reduced motion is there at once (#367 part 4).
func TestTheStripFills(t *testing.T) {
	var f stripFill
	f.pass(0.1, 2, 0.2, false)
	if f.level != 2 || f.share != 0.2 {
		t.Fatalf("the first: %+v", f)
	}
	f.pass(0.1, 2, 0.8, false)
	if f.share <= 0.2 || f.share >= 0.8 {
		t.Fatalf("it jumped or did not move: %+v", f)
	}
	f.pass(10, 2, 0.8, false)
	if f.share != 0.8 {
		t.Fatalf("it did not get there: %+v", f)
	}
	f.pass(0.1, 3, 0.1, false) // a level gained
	if f.level != 2 || f.share <= 0.8 || f.flash != 0 {
		t.Fatalf("it skipped to the new level: %+v", f)
	}
	f.pass(0.2, 3, 0.1, false)
	if f.level != 3 || f.flash <= 0 {
		t.Fatalf("the level did not fill and shine: %+v", f)
	}
	f.pass(10, 3, 0.1, false)
	if f.level != 3 || f.share != 0.1 || f.flash != 0 {
		t.Fatalf("after: %+v", f)
	}
	f.pass(0.01, 5, 0.5, true)
	if f.level != 5 || f.share != 0.5 {
		t.Errorf("reduced motion: %+v", f)
	}
}

// Character's Power is the server's sum's (gear.Tuning.Might), and the
// Ember-Forged card counts down to a sure one (#367 part 4).
func TestPowerAndTheEmberForgedCard(t *testing.T) {
	tu, pt := gear.Built(), progress.Built()
	c := progress.New()
	if p := powerOf(tu, pt, gear.Kit{}, c, progress.Bow); p != 100 {
		t.Errorf("a fresh keeper's power is %d", p)
	}
	c.Level = 6
	if p := powerOf(tu, pt, gear.Kit{}, c, progress.Bow); p != tu.Might(gear.Kit{}, c, progress.Bow, pt).Power() || p <= 100 {
		t.Errorf("a level 6 keeper's power is %d", p)
	}
	var k gear.Kit
	n := tu.Loot.EndBoss.EmberForgedPity
	if w, want := pityWords(tu, k), fmt.Sprintf("Ember-Forged piece: sure within %d Nature Elemental wins", n+1); w != want {
		t.Errorf("a new keeper: %q", w)
	}
	k.EndBossDry = n
	if w := pityWords(tu, k); w != "Your next Nature Elemental win gives an Ember-Forged piece!" {
		t.Errorf("a sure one: %q", w)
	}
}
