package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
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
	f := &duckFamily{way: wildlife.NewDucks(s)}
	const dt = 1.0 / 60
	wet, dry := 0, 0
	var was [3]float64
	for i := range 60 * 180 {
		pos, ok := f.stand(land, f.way.At(float64(i)*dt), dt)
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

// Where a player built on the bank they keep to the water, and where the
// stream is built over too they are not drawn in the blocks.
func TestTheDucksKeepOutOfWhatIsBuilt(t *testing.T) {
	w := brook()
	d := wildlife.Ducks{At: [2]float64{30.5, 36.5}, Water: [2]float64{30.5, 33.5}}
	land := wildlife.Terrain{W: w}
	f := &duckFamily{}
	if pos, ok := f.stand(land, d, 0); !ok || pos[2] != 36.5 {
		t.Fatalf("on a free bank they are at %v, %v", pos, ok)
	}
	for y := 20; y < 24; y++ {
		w.Set(30, y, 36, world.Brick)
	}
	for range 120 {
		f.stand(land, d, 1.0/60)
	}
	if pos, ok := f.stand(land, d, 1.0/60); !ok || pos[2] != 33.5 {
		t.Errorf("by a wall they are at %v, %v", pos, ok)
	}
	for y := 20; y < 24; y++ {
		w.Set(30, y, 33, world.Brick)
	}
	if pos, ok := f.stand(land, d, 1.0/60); ok {
		t.Errorf("in a built-up stream they are at %v", pos)
	}
	// Under a bridge they swim on, and do not climb it.
	for y := 20; y < 23; y++ {
		w.Set(30, y, 33, world.Air)
	}
	if pos, ok := f.stand(land, d, 1.0/60); !ok || pos[1] != 20-ducksSunk {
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
