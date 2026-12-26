package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// bannerGame has a keeper at the first banner of a land.
func bannerGame(t *testing.T) (*game, worldgen.Banner) {
	t.Helper()
	g := fighter()
	g.land = worldgen.FreshHome(7, 4)
	b := g.land.Banners()[0]
	g.player.Pos = b.Pos
	return g, b
}

// The prompt at a banner says what F does, and it follows the server.
func TestTheBannersPromptFollowsTheServer(t *testing.T) {
	g, b := bannerGame(t)
	if w := g.promptWord(); w != "Turn Heroic on" || promptKey(w) != "F" {
		t.Fatalf("the prompt says %q", w)
	}
	g.pressUse()
	if g.heroicOn(b.Boss) {
		t.Error("it is on before the server says so")
	}
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss, On: true, Who: me}})
	if w := g.promptWord(); w != "Turn Heroic off" || len(g.gear.toasts) != 1 {
		t.Errorf("on, the prompt says %q, with %d toasts", w, len(g.gear.toasts))
	}
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss}, proto.Heroic{Boss: "nobody", On: true, Who: me}})
	if g.heroicOn(b.Boss) || len(g.heroic.on) != 0 || len(g.gear.toasts) != 1 {
		t.Errorf("turned off by itself: %v on, %d toasts", g.heroic.on, len(g.gear.toasts))
	}
	g.player.Pos[0] += heroicUse + 1
	if w := g.promptWord(); strings.Contains(w, "Heroic") {
		t.Errorf("away from it the prompt says %q", w)
	}
}

// In a fight the server answers how the banner is, and the keeper hears why.
func TestARefusedBannerSaysWhy(t *testing.T) {
	g, b := bannerGame(t)
	clock := 50.0
	g.wall = func() float64 { return clock }
	g.pressUse()
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss}})
	if !strings.HasPrefix(g.said, "Not now!") || len(g.gear.toasts) != 0 {
		t.Errorf("refused, it says %q with %d toasts", g.said, len(g.gear.toasts))
	}
	g.said = ""
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss}})
	if g.said != "" {
		t.Errorf("not asked, it says %q", g.said)
	}
}

// Those near and those in the party are told at once; anyone else, and one who
// has just joined, as they come near, once.
func TestWhoIsToldOfAHeroicChallenge(t *testing.T) {
	g, b := bannerGame(t)
	far := b.Pos
	far[0] += heroicTell + 10
	on := proto.Heroic{Boss: b.Boss, On: true, Who: 2}
	g.others = map[int]*other{2: {name: "Bob"}}

	g.hear([]proto.Event{on})
	if len(g.gear.toasts) != 1 || !strings.Contains(g.gear.toasts[0].hint, "Bob") {
		t.Fatalf("near, there are %v", g.gear.toasts)
	}
	g.passHeroic()
	if len(g.gear.toasts) != 1 {
		t.Error("told twice")
	}
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss}})

	g.player.Pos, g.gear.toasts = far, nil
	g.hear([]proto.Event{on})
	g.passHeroic()
	if len(g.gear.toasts) != 0 {
		t.Error("a stranger far away is told")
	}
	g.player.Pos = b.Pos
	g.passHeroic()
	g.passHeroic()
	if len(g.gear.toasts) != 1 {
		t.Errorf("coming near, there are %d toasts", len(g.gear.toasts))
	}
	g.hear([]proto.Event{proto.Heroic{Boss: b.Boss}})

	g.player.Pos, g.gear.toasts = far, nil
	g.party.Members = []proto.PartyKeeper{{Who: me}, {Who: 2}}
	g.hear([]proto.Event{on})
	if len(g.gear.toasts) != 1 {
		t.Error("a friend of the party is not told")
	}
}

// The plate has a line for each way, at the banner and at the boss's pedestal
// of the Trophy Hall, and only a new time is told of.
func TestTheBestTimesOfABoss(t *testing.T) {
	g, b := bannerGame(t)
	first := feats.Bests{{Boss: b.Boss, Heroic: true, Party: true, MS: 61_250, Names: []string{"Ann", "Bob"}}}
	g.hear([]proto.Event{proto.BestTimes{Bests: first}})
	if len(g.gear.toasts) != 0 {
		t.Error("the times on joining are told as new")
	}
	rows := g.timesRows(b.Boss)
	if rows[3] != (timesRow{"Heroic, party", "1:01.2", "Ann, Bob", true}) || rows[0] != (timesRow{"Normal, alone", "No time yet", "", false}) {
		t.Errorf("the rows are %+v", rows)
	}
	next := feats.Bests{{Boss: b.Boss, MS: 600_000, Names: []string{"Ann"}}, first[0]}
	g.hear([]proto.Event{proto.BestTimes{Bests: next}})
	if len(g.gear.toasts) != 1 || g.gear.toasts[0].words != "New best time! 10:00.0" {
		t.Errorf("a new time gives %+v", g.gear.toasts)
	}

	if boss, ok := g.timesOf(); !ok || boss != b.Boss {
		t.Error("no times at the banner")
	}
	if len(g.heroicPlaques()) != 0 {
		t.Error("a ruin has plaques")
	}
	g.land.KeepStage = plaqueStage
	w := g.land.Generate()
	plaques := g.heroicPlaques()
	if len(plaques) != len(heroic.Built().Bosses) {
		t.Fatalf("%d plaques", len(plaques))
	}
	for _, q := range plaques {
		x, y, z := int(math.Floor(q.at[0])), int(q.at[1]), int(math.Floor(q.at[2]))
		if !w.At(x, y+1, z).Solid() || w.At(x+int(q.side), y+1, z).Solid() {
			t.Errorf("%s's plaque is not on the open side of its pedestal", q.boss)
		}
		g.player.Pos = [3]float64{q.at[0] + q.side*1.2, q.at[1], q.at[2]}
		if boss, ok := g.timesOf(); !ok || boss != q.boss {
			t.Errorf("at %s's pedestal are the times of %q", q.boss, boss)
		}
	}
}

// A Heroic boss moves faster through its own way, so that it is where its hit
// is as it hits: the creature the player sees and the server's agree.
func TestAHeroicAttackIsShownFaster(t *testing.T) {
	for _, a := range []*creature.Attack{creature.MaulChop, creature.CrystalSlam, creature.DreadCleave} {
		k := creature.Kinds[slices.IndexFunc(creature.Kinds, func(k *creature.Kind) bool { return k.Attack == a || k.Special == a })]
		w := &attacking{attack: a, shift: heroic.Built().WindUp(a.WindUp) - a.WindUp}
		up := a.WindUp + w.shift
		if w.shift >= 0 {
			t.Fatalf("%s is not faster", a.Name)
		}
		if got := k.ClipAt(w.timing(), up); math.Abs(got-a.WindUp) > 1e-9 {
			t.Errorf("%s's clip is at %v as it hits, not at %v", a.Name, got, a.WindUp)
		}
		if got, want := a.Forward(a.Clock(up, w.shift), 0), a.Forward(a.WindUp, 0); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s has gone %v as it hits, not %v", a.Name, got, want)
		}
		for s := 0.0; s < a.RecoverEnd; s += 0.05 {
			late := s // a later hit leaves its own times be, or waits raised for it (#635)
			if a.Hold > 0 {
				late = min(s, max(a.Hold, s-0.5))
			}
			if a.Clock(s, 0) != s || a.Clock(s, 0.5) != late {
				t.Errorf("%s's own clock is changed at %v", a.Name, s)
			}
		}
	}
}
