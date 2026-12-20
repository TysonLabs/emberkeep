package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// gardener gives a game in a run of the Elemental's Garden, with the
// Nature Elemental out as thing 7.
func gardener(t *testing.T) *game {
	t.Helper()
	creatureModelsForTest(t)
	g, _ := delver(t)
	g.hear([]proto.Event{
		proto.DungeonState{Run: 4, Dungeon: dungeonTier().End.ID, Phase: proto.DungeonFight, Rooms: 4, Room: 3},
		proto.Thing{ID: 7, Kind: proto.NatureElemental, Pos: [3]float64{10, 1, 10}, Health: 1500, Most: 1500},
		proto.Thing{ID: 8, Kind: proto.Seedling, Pos: [3]float64{12, 1, 10}, Health: 30, Most: 30},
	})
	if g.dungeon == nil || g.things[7] == nil || g.things[7].beast == nil {
		t.Fatalf("the boss is not out: %+v", g.things)
	}
	return g
}

func TestTheBossBarFollowsTheBoss(t *testing.T) {
	g := gardener(t)
	if b, _ := g.bossNow(); b != nil || g.bannerDrop() != 0 {
		t.Fatal("a bar shows before the server names the boss")
	}
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseThorns, Health: 900}})
	b, thing := g.bossNow()
	if b == nil || b.phase != proto.PhaseThorns || thing.health != 900 {
		t.Fatalf("the bar is %+v, health %v", b, thing)
	}
	if g.bannerDrop() == 0 {
		t.Error("the banners do not move under the bar")
	}
	// Its health does not also show over its head; the seedling's does.
	if over := g.overhead(); over[7] != nil || over[8] == nil {
		t.Errorf("over heads %v", over)
	}
	// Mending grows its health back.
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseBlossom, Health: 1000}})
	if g.things[7].health != 1000 {
		t.Errorf("health %d after mending", g.things[7].health)
	}
	// Wrong words are left out.
	for _, e := range []proto.Boss{
		{ID: 7, Kind: 99, Phase: 0, Health: 10},
		{ID: 7, Kind: proto.NatureElemental, Phase: 3, Health: 10},
		{ID: 7, Kind: proto.NatureElemental, Phase: 0, Health: 10, Weak: [2]float64{math.NaN(), 0}},
		{ID: 7, Kind: proto.NatureElemental, Phase: 0, Health: 2000},
	} {
		g.hear([]proto.Event{e})
		if g.things[7].health == 10 || g.things[7].health == 2000 || g.dungeon.boss.phase == 3 {
			t.Errorf("%+v was taken", e)
		}
	}
	// A boss calmed: the bar goes as it fades.
	g.hear([]proto.Event{proto.Vanished{ID: 7, At: 1}})
	if b, _ := g.bossNow(); b != nil {
		t.Error("the bar stays after the boss is calmed")
	}
}

func TestTheBossesWordsAreKind(t *testing.T) {
	want := map[int]string{
		proto.NoteBoss:    "Nature Elemental",
		proto.NoteThorns:  "Thorns!",
		proto.NoteBlossom: "Blossom!",
		proto.NoteWeak:    "Hit the Nature Elemental while it glows for ×2 damage!",
		proto.NoteMend:    "It's healing!",
		proto.NoteCalmed:  "Nature Elemental calmed!",
		proto.NoteEmber:   "You got the Spring Ember!",
	}
	g := gardener(t)
	for note, words := range want {
		if say, _, ok := bossWords(note); !ok || say != words {
			t.Errorf("note %d says %q", note, say)
		}
		g.dungeon.banners = nil
		g.hear([]proto.Event{proto.DungeonNote{Note: note}})
		if len(g.dungeon.banners) != 1 || g.dungeon.banners[0].say != words {
			t.Errorf("note %d shows %+v", note, g.dungeon.banners)
		}
	}
	// The glow's banner says what to do in plain words (#340): it has a
	// short form for a narrow window, and neither speaks of a spot.
	g.dungeon.banners = nil
	g.hear([]proto.Event{proto.DungeonNote{Note: proto.NoteWeak}})
	b := g.dungeon.banners[0]
	if b.short != "Hit it while it glows!" {
		t.Errorf("the glow's short banner is %q", b.short)
	}
	for _, w := range []string{b.say, b.short} {
		if strings.Contains(w, "spot") {
			t.Errorf("%q speaks of a spot", w)
		}
	}
}

// The gold glow wraps the boss's whole body, not a spot on its chest
// (#340).
func TestTheGlowWrapsTheBossesBody(t *testing.T) {
	g := gardener(t)
	setNow(g, 0)
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseThorns, Health: 900,
		Weak: [2]float64{2, 4}}})
	_, boss := g.bossNow()
	k, at := boss.beast.kind, boss.beast.shown
	m := g.gardenNow(3)
	if m.weakShow == 0 {
		t.Fatal("no glow while the blast charges")
	}
	if m.glowHalf[0] < k.Long/2 || m.glowHalf[1] < k.Tall/2 || m.glowHalf[2] < k.Wide/2 {
		t.Errorf("the glow %v does not wrap a body %v long, %v tall, %v wide", m.glowHalf, k.Long, k.Tall, k.Wide)
	}
	if math.Hypot(m.glow[0]-at[0], m.glow[2]-at[2]) > 1e-9 || math.Abs(m.glow[1]-(at[1]+k.Tall/2)) > 1e-9 {
		t.Errorf("the glow is at %v, the body's middle at %v", m.glow, at)
	}
}

// A blow in the glow shows a larger gold ×2! and a gold spark on the
// boss, whoever struck it; a plain blow shows as before (#340).
func TestABlowInTheGlowShowsItsDoubleHarm(t *testing.T) {
	g := gardener(t)
	setNow(g, 0)
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseThorns, Health: 900,
		Weak: [2]float64{0, 4}}})
	boss := g.things[7]
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 890})
	if boss.spark != 0 || g.gardenNow(1).sparking {
		t.Error("a plain blow sparks")
	}
	if size, ink, words := markStyle(boss.marks[0]); size >= ui.Harm || ink != ui.White || words != "-10" {
		t.Errorf("a friend's plain blow shows %q at %v in %v", words, size, ink)
	}
	for _, by := range []int{me, me + 1} {
		g.hurts(proto.Hurt{ID: 7, By: by, Harm: 20, Health: boss.health - 20, Weak: true})
		m := boss.marks[len(boss.marks)-1]
		size, ink, words := markStyle(m)
		if !m.weak || size <= ui.Harm || ink != ui.Gold || words != "-20 ×2!" {
			t.Errorf("a blow by %d in the glow shows %q at %v in %v", by, words, size, ink)
		}
		if !g.gardenNow(1).sparking {
			t.Errorf("a blow by %d in the glow does not spark", by)
		}
	}
	g.ageThings(sparkTime)
	if g.gardenNow(1).sparking {
		t.Error("the spark stays")
	}
}

// Server events are collected between frames, so two keepers can land
// weak blows before the garden is drawn. Each blow still starts its own
// data-driven double_spark run (#355).
func TestEveryWeakBlowStartsItsOwnDoubleSpark(t *testing.T) {
	g := gardener(t)
	setNow(g, 0)
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseThorns, Health: 900,
		Weak: [2]float64{0, 4}}})

	g.hear([]proto.Event{
		proto.Hurt{ID: 7, By: me, Harm: 20, Health: 880, Weak: true},
		proto.Hurt{ID: 7, By: me + 1, Harm: 20, Health: 860, Weak: true},
	})
	runs := gardenRuns(g.gardenNow(1))
	var ids []int
	for _, run := range runs {
		if run.key.Ability == doubleSpark {
			ids = append(ids, run.key.ID)
		}
	}
	if !slices.Equal(ids, []int{1, 2}) {
		t.Errorf("two weak blows before one frame started double_spark runs %v, want [1 2]", ids)
	}
}

func TestTheWeakSpotAndTheMendingShowInTheirWindows(t *testing.T) {
	g := gardener(t)
	setNow(g, 0)
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseBlossom, Health: 500,
		Weak: [2]float64{2, 4}, Mend: [2]float64{6, 9}, MendAt: [3]float64{10, 1, 10}, MendRadius: 4.5}})
	for _, c := range []struct {
		at         float64
		weak, mend bool
	}{{1, false, false}, {3, true, false}, {5, false, false}, {7, false, true}, {10, false, false}} {
		m := g.gardenNow(c.at)
		if (m.weakShow > 0) != c.weak || (m.mendShow > 0) != c.mend {
			t.Errorf("at %v: weak %v, mend %v", c.at, m.weakShow, m.mendShow)
		}
	}
}

func TestALobsSeedFliesToWhereItLands(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := delver(t)
	setNow(g, 0)
	from, to := [3]float64{0, 1, 0}, [3]float64{8, 1, 0}
	g.hear([]proto.Event{
		proto.Thing{ID: 2, Kind: proto.MireNewt, Pos: from, Health: 18, Most: 18},
		proto.WindUp{ID: 2, Attack: proto.MudLob, Form: proto.Circle, At: to, Radius: 1.5, Start: 0, WindUp: 2, Lob: 11},
	})
	if len(g.warnings) != 1 {
		t.Fatalf("warnings %+v", g.warnings)
	}
	throw, hit := g.warnings[0].throw, g.warnings[0].t.HitAt()
	if m := g.gardenNow(throw - 0.01); len(m.seeds) != 0 {
		t.Error("a seed flies before it is thrown")
	}
	mid := g.gardenNow((throw + hit) / 2)
	if len(mid.seeds) != 1 || math.Abs(mid.seeds[0][0]-4) > 0.01 || mid.seeds[0][1] <= 2 {
		t.Errorf("half way the seed is at %v", mid.seeds)
	}
	if m := g.gardenNow(hit); len(m.seeds) != 0 {
		t.Error("the seed flies on after it lands")
	}
}

func TestTheHearthTakesTheEmberAndSaysSo(t *testing.T) {
	g, _ := delver(t)
	old := g.kit()
	if s := gearSaid(gear.Built(), old, proto.Gear{Act: proto.ActHearth, Refused: proto.Kept}); s != "Your hearth burns brighter!" {
		t.Errorf("upgraded: %q", s)
	}
	if s := gearSaid(gear.Built(), old, proto.Gear{Act: proto.ActHearth, Refused: proto.NotAgain}); s == "" {
		t.Error("a second upgrade says nothing")
	}
	if s := gearSaid(gear.Built(), old, proto.Gear{Act: proto.ActHearth, Refused: proto.NotEnough}); s != "Bring the Spring Ember home first!" {
		t.Errorf("no ember: %q", s)
	}
	g.guide.hearth.ask = true
	g.learnGear(proto.Gear{Act: proto.ActHearth, Refused: proto.Kept})
	if g.guide.hearth.ask || !g.guide.hearth.season {
		t.Error("the Season 1 complete screen does not follow the upgrade")
	}
}

func TestTheSeasonScreenSurvivesLeavingWhileTheUpgradeAnswers(t *testing.T) {
	g, _ := delver(t)
	g.guide.hearth = hearthView{open: true, ask: true}
	g.closeHearth() // the server's answer has not arrived yet
	g.learnGear(proto.Gear{Kit: g.kit(), Act: proto.ActHearth, Refused: proto.Kept})
	if g.guide.hearth.open || !g.guide.hearth.season {
		t.Fatalf("closed Hearth after the answer: %+v", g.guide.hearth)
	}
	g.openHearth()
	if !g.guide.hearth.season {
		t.Error("the next Hearth open lost the Season 1 complete screen")
	}
}

func TestTheEndCardWaitsForEachDungeon(t *testing.T) {
	g, _ := delver(t)
	g.at.realm = proto.Land
	if g.endWhy() == "" {
		t.Error("the end dungeon is open with nothing cleared")
	}
	for _, d := range dungeonTier().Dungeons {
		g.deeds, _ = g.deeds.Clear(d.ID)
	}
	g.dungeon = nil
	if why := g.endWhy(); why != "" {
		t.Errorf("each dungeon cleared and the end says %q", why)
	}
	if !isEnd(dungeon.Built().End.ID) || dungeonOf(dungeonTier().End.ID) == nil {
		t.Error("the end dungeon is not found by its ID")
	}
}
