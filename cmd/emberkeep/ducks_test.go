package main

import (
	"math"
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// brook is a small world: grass whose top is at 20, with a stream one block
// deep along z = 32, 5 wide.
func brook() *world.World {
	w := &world.World{}
	for x := 0; x < 64; x++ {
		for z := 16; z < 48; z++ {
			for y := 0; y < 19; y++ {
				w.Set(x, y, z, world.Stone)
			}
			top := world.Grass
			if z >= 30 && z < 35 {
				top = world.Water
			}
			w.Set(x, 19, z, top)
		}
	}
	return w
}

// The ducks sit in the water, stand on the bank, and go from one to the
// other without a jump.
func TestTheDucksSwimAndStand(t *testing.T) {
	land := wildlife.Terrain{W: brook()}
	s := wildlife.DuckStream{Width: 5}
	for x := 4.0; x <= 60; x += 2 {
		s.Points = append(s.Points, [2]float64{x, 32.5})
	}
	f := wildlife.NewDucks(s)
	const dt = 1.0 / 60
	wet, dry := 0, 0
	var was [3]float64
	for i := range 60 * 180 {
		pos, ok := duckStand(land, f, f.At(float64(i)*dt).Along)
		if !ok {
			t.Fatalf("after %d frames they are nowhere", i)
		}
		switch {
		case pos[1] == 20-ducksSunk:
			wet++
		case pos[1] == 20:
			dry++
		}
		if i > 0 && math.Hypot(math.Hypot(pos[0]-was[0], pos[1]-was[1]), pos[2]-was[2]) > 0.1 {
			t.Fatalf("frame %d: they jumped from %v to %v", i, was, pos)
		}
		was = pos
	}
	if wet < 1000 || dry < 1000 {
		t.Errorf("%d frames in the water, %d on the bank", wet, dry)
	}
}

// Where a wall crosses their bank they swim round it, without a jump.
func TestTheDucksGoRoundAWallWithoutAJump(t *testing.T) {
	w := brook()
	for x := 12; x < 52; x += 8 {
		for z := 35; z < 40; z++ {
			for y := 20; y < 24; y++ {
				w.Set(x, y, z, world.Brick)
				w.Set(x, y, 64-z, world.Brick)
			}
		}
	}
	land := wildlife.Terrain{W: w}
	f := wildlife.NewDucks(wildlife.DuckStream{Points: [][2]float64{{4, 32.5}, {60, 32.5}}, Width: 5})
	var was [3]float64
	aside := false
	for i := range 60 * 180 {
		at := f.At(float64(i) / 60)
		pos, ok := duckStand(land, f, at.Along)
		if !ok {
			t.Fatalf("after %d frames they are nowhere", i)
		}
		aside = aside || math.Abs(pos[2]-at.At[1]) > 2
		if pos[1] > 20 {
			t.Fatalf("frame %d: they are up on the wall at %v", i, pos)
		}
		// The mother's bill to the last duckling's tail.
		yaw := duckYaw(land, f, at)
		for back := -0.8; back <= 2.6; back += 0.2 {
			x, z := pos[0]-math.Cos(yaw)*back, pos[2]-math.Sin(yaw)*back
			if w.At(int(math.Floor(x)), 20, int(math.Floor(z))) == world.Brick {
				t.Fatalf("frame %d: at %v they are in the wall %v blocks back", i, pos, back)
			}
		}
		if i > 0 && math.Hypot(math.Hypot(pos[0]-was[0], pos[1]-was[1]), pos[2]-was[2]) > 0.1 {
			t.Fatalf("frame %d: they jumped from %v to %v", i, was, pos)
		}
		was = pos
	}
	if !aside {
		t.Error("they never met the wall")
	}
}

// Two games at one time of the land's day show the ducks in the same step,
// whatever their own clocks say.
func TestTheDucksStepByTheLandsTime(t *testing.T) {
	oldModels, oldStreams := creatureModels, duckStreams
	t.Cleanup(func() { creatureModels, duckStreams = oldModels, oldStreams })
	creatureModels = []figure.Model{{Kind: creature.Named("duck_family")}}
	duckStreams = func(*game) []wildlife.DuckStream {
		return []wildlife.DuckStream{{Points: [][2]float64{{4, 32.5}, {60, 32.5}}, Width: 5}}
	}
	draw := func(now float64) []*figure.Figure {
		g := &game{valley: brook()}
		g.wall = func() float64 { return now }
		g.day.Set(0.1, 1440, now)
		return new(ducks).update(g, true)
	}
	if a, b := draw(1), draw(15.37); len(a) != 1 || !reflect.DeepEqual(a, b) {
		t.Fatal("two games at the same time of day drew different ducks")
	}
}

// Where a player built on the bank they keep to the water, and where the
// stream is built over too they are not drawn in the blocks.
func TestTheDucksKeepOutOfWhatIsBuilt(t *testing.T) {
	w := brook()
	land := wildlife.Terrain{W: w}
	f := wildlife.NewDucks(wildlife.DuckStream{Points: [][2]float64{{4, 32.5}, {60, 32.5}}, Width: 5})
	along := 0.0 // the first place well up a bank
	for ; ; along += 0.1 {
		if at, _ := f.Place(along); math.Abs(at[1]-32.5) > 3.6 {
			break
		}
	}
	at, water := f.Place(along)
	near := func(pos [3]float64, p [2]float64) bool { return math.Hypot(pos[0]-p[0], pos[2]-p[1]) < 0.05 }
	set := func(p [2]float64, top int, b world.BlockID) {
		for y := 20; y < top; y++ {
			w.Set(int(math.Floor(p[0])), y, int(math.Floor(p[1])), b)
		}
	}
	if pos, ok := duckStand(land, f, along); !ok || !near(pos, at) || pos[1] != 20 {
		t.Fatalf("on a free bank they are at %v, %v", pos, ok)
	}
	set(at, 24, world.Brick)
	if pos, ok := duckStand(land, f, along); !ok || !near(pos, water) || pos[1] != 20-ducksSunk {
		t.Errorf("by a wall they are at %v, %v", pos, ok)
	}
	set(water, 24, world.Brick)
	if pos, ok := duckStand(land, f, along); ok {
		t.Errorf("in a built-up stream they are at %v", pos)
	}
	// Under a bridge they swim on, and do not climb it.
	set(water, 23, world.Air)
	if pos, ok := duckStand(land, f, along); !ok || pos[1] != 20-ducksSunk {
		t.Errorf("under a bridge they are at %v, %v", pos, ok)
	}
}

// A family is a figure and never one of the game's things, and no kind of
// thing is a duck: nothing can aim at one, hit one or be hit by one.
func TestTheDucksAreNoThing(t *testing.T) {
	for kind, folder := range creatureFolders {
		if folder == "duck_family" {
			t.Errorf("kind %d is a duck", kind)
		}
	}
	if k := creature.Named("duck_family"); k == nil || k.Attack != nil || k.Special != nil || k.Wild != nil {
		t.Error("the ducks have an attack, or are not in the game")
	}
}

// The ducks' rest and walk run into each other.
func TestTheDucksPoseBlends(t *testing.T) {
	k := creature.Named("duck_family")
	walk := creature.NewLoop(k, creature.Motions["stand"], k.Clips["walk"], 0)
	idle := creature.NewLoop(k, creature.Motions["stand"], k.Clips["idle"], 0)
	at := func(share float64) (float64, float64) {
		s, lift, _ := duckPose(walk.At(0.4), idle.At(0.4), share)
		sum := 0.0
		for _, b := range s {
			for _, turn := range b {
				sum += turn.Angle
			}
		}
		return sum, lift
	}
	for share := 0.0; share < 1; share += 0.01 {
		a, la := at(share)
		b, lb := at(share + 0.01)
		if math.Abs(a-b) > 0.1 || math.Abs(la-lb) > 0.02 {
			t.Fatalf("from %v the pose jumps", share)
		}
	}
	if a, _ := at(0); func() bool { b, _ := at(1); return a == b }() {
		t.Error("they rest as they walk")
	}
}

func BenchmarkTheDucksStand(b *testing.B) {
	land := wildlife.Terrain{W: brook()}
	f := wildlife.NewDucks(wildlife.DuckStream{Points: [][2]float64{{4, 32.5}, {60, 32.5}}, Width: 5})
	for i := range b.N {
		duckStand(land, f, float64(i%100))
	}
}

// Each stream of a generated meadow has a family, which goes along it, in its
// water or on its bank, all the way round; a land with no meadow has none.
func TestTheDucksFollowTheMeadowsStreams(t *testing.T) {
	oldModels := creatureModels
	t.Cleanup(func() { creatureModels = oldModels })
	creatureModels = []figure.Model{{Kind: creature.Named("duck_family")}}
	if got := duckStreams(&game{land: worldgen.New(1, 1)}); len(got) != 0 {
		t.Errorf("a land with no meadow has %d streams", len(got))
	}
	l := worldgen.FreshOld(1, 1).WithMeadow(hexgrid.Hex{Q: 1, R: 3}, hexgrid.Hex{Q: 2, R: 2})
	streams := duckStreams(&game{land: l})
	if len(streams) != len(l.Meadow().Streams) || len(streams) == 0 {
		t.Fatalf("%d streams of %d", len(streams), len(l.Meadow().Streams))
	}
	valley := l.Generate()
	land := wildlife.Terrain{W: valley}
	for i, st := range streams {
		f := wildlife.NewDucks(st)
		if f == nil {
			t.Fatalf("stream %d has no family", i)
		}
		seen, wet, all := 0, 0, 0
		for along := 0.0; along < f.Long(); along += 0.5 {
			all++
			pos, ok := duckStand(land, f, along)
			if !ok {
				continue
			}
			seen++
			if l.KindAt(int(math.Floor(pos[0])), int(math.Floor(pos[2]))) != worldgen.Meadow {
				t.Fatalf("stream %d: they are out of the meadow at %v", i, pos)
			}
			if _, in, _ := ducksHeight(land, [2]float64{pos[0], pos[2]}); in {
				wet++
			}
		}
		t.Logf("stream %d: seen at %d of %d places, %d in the water", i, seen, all, wet)
		if seen < all*9/10 || wet < all/3 {
			t.Errorf("stream %d: seen at %d of %d places, %d in the water", i, seen, all, wet)
		}
		// The game draws the family to a player beside it.
		g := &game{land: l, valley: valley}
		g.wall = func() float64 { return 1 }
		g.day.Set(0.1, 1440, 1)
		at := f.On(g.day.Phase(1), g.daySeconds())
		g.player.Pos = [3]float64{at.At[0], 0, at.At[1]}
		if figs := new(ducks).update(g, true); len(figs) == 0 {
			t.Errorf("stream %d: the family beside the player is not drawn", i)
		}
	}
}
