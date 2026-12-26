package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// ringed is a game on level ground, 3 blocks inside the edge of an arena round
// 64, 64 that it is told of.
func ringed(t *testing.T, inside ...int) *game {
	t.Helper()
	g := &game{valley: new(world.World), at: travel{realm: proto.Land}}
	for x := range 128 {
		for z := range 128 {
			g.valley.Set(x, 9, z, world.Stone)
		}
	}
	setNow(g, 0)
	g.player = physics.Spawn(g.valley, 71, 64)
	g.hear([]proto.Event{proto.Arena{Boss: 7, At: [3]float64{64, 10, 64}, Radius: 10, From: 1, Inside: inside}})
	return g
}

func (g *game) runsEast(ticks int) float64 {
	for range ticks {
		g.tick(physics.Input{Forward: 1})
	}
	return math.Hypot(g.player.Pos[0]-64, g.player.Pos[2]-64)
}

// A keeper in the fight is held, one who is not walks through, and once the
// arena opens nobody is held, whatever the way.
func TestAShutArenaHoldsTheKeeperInIt(t *testing.T) {
	if far := ringed(t, me).runsEast(200); far > 10 {
		t.Errorf("in the fight they went %v from the middle", far)
	}
	if far := ringed(t, me+1).runsEast(200); far < 12 {
		t.Errorf("not in it they were held %v from the middle", far)
	}
	for name, opens := range map[string]proto.Event{
		"it opens":    proto.Arena{Boss: 7, At: [3]float64{64, 10, 64}, Radius: 10, From: 1, Until: 2},
		"they are up": proto.Arena{Boss: 7, At: [3]float64{64, 10, 64}, Radius: 10, From: 1, Inside: []int{me + 1}},
	} {
		g := ringed(t, me)
		g.runsEast(100)
		g.hear([]proto.Event{opens})
		if far := g.runsEast(200); far < 12 {
			t.Errorf("%s: still held %v from the middle", name, far)
		}
	}
	g := ringed(t, me)
	g.hear([]proto.Event{proto.Entered{World: proto.Land, At: [3]float64{64, 10, 64}}})
	if len(g.arenas) != 0 || g.landBoss != nil {
		t.Error("the arena came along to another world")
	}
}

func TestNobodyFliesOutOfAnArena(t *testing.T) {
	g := ringed(t, me)
	g.at.realm = proto.Grounds // all of whose ground is open to land on
	if g.toggleFlying(); g.flying {
		t.Error("they fly in a shut arena")
	}
	g.flying = true // the fight began as they flew, far off
	g.cam.X, g.cam.Y, g.cam.Z = 100, 14, 64
	if g.toggleFlying(); g.flying || math.Hypot(g.player.Pos[0]-64, g.player.Pos[2]-64) > 10 {
		t.Errorf("flying %v, down at %v", g.flying, g.player.Pos)
	}
}

func TestAnArenasWordsThatAreWrongAreLeftOut(t *testing.T) {
	g := ringed(t)
	g.arenas = nil
	for _, e := range []proto.Arena{{Boss: 1, Radius: math.NaN()}, {Boss: 1, Radius: -1}, {Boss: 1, Radius: 1e9}, {Boss: 1, Half: [2]float64{-1, 1}}} {
		if g.hear([]proto.Event{e}); len(g.arenas) != 0 {
			t.Errorf("%+v was taken", e)
		}
	}
}

// The bar of a boss of the land comes and goes with the fight, and its first
// phase is not the Nature Elemental's.
func TestTheBarOfABossOfTheLand(t *testing.T) {
	creatureModelsForTest(t)
	g := ringed(t, me)
	g.hear([]proto.Event{
		proto.Thing{ID: 7, Kind: proto.CrystalTrollBoss, Pos: [3]float64{64, 10, 64}, Health: 800, Most: 800},
		proto.Boss{ID: 7, Kind: proto.CrystalTrollBoss, Phase: proto.PhaseWhole, Health: 800},
	})
	b, _ := g.bossNow()
	if b == nil || b.id != 7 || g.overhead()[7] != nil {
		t.Fatalf("the bar: %+v", b)
	}
	if m := g.gardenNow(g.now()); m.mendShow != 0 || m.weakShow != 0 {
		t.Errorf("he has the Elemental's marks: %+v", m)
	}
	g.hear([]proto.Event{proto.Boss{ID: 7, Kind: proto.CrystalTrollBoss}})
	if b, _ := g.bossNow(); b != nil || g.things[7].health != 800 {
		t.Errorf("out of the fight the bar is %+v", b)
	}
}
