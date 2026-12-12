package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestShaderLoadFailed(t *testing.T) {
	const defaultID = 7
	for _, test := range []struct {
		name string
		id   uint32
		want bool
	}{
		{"compile failure", 0, true},
		{"link failure fallback", defaultID, true},
		{"custom shader", 12, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := shaderLoadFailed(test.id, defaultID); got != test.want {
				t.Fatalf("shaderLoadFailed(%d, %d) = %t, want %t", test.id, defaultID, got, test.want)
			}
		})
	}
}

func TestAimAtPointerUsesThePressPosition(t *testing.T) {
	w := new(world.World)
	if !w.Set(16, 10, 10, world.Stone) || !w.Set(16, 10, 12, world.Stone) {
		t.Fatal("could not arrange targets")
	}
	g := &game{valley: w, eye: [3]float64{10.5, 10.5, 10.5}}
	g.cam.X, g.cam.Y, g.cam.Z = 10.5, 10.5, 10.5

	// The previous frame aimed through the centre. The pointer then moved
	// before the press was sampled, to a different visible block.
	g.aimAtPointer(50, 50, 100, 100)
	if !g.target.ok || g.target.hit != [3]int{16, 10, 10} {
		t.Fatalf("centre target = %+v, want (16,10,10)", g.target)
	}
	g.aimAtPointer(75, 50, 100, 100)
	if !g.target.ok || g.target.hit != [3]int{16, 10, 12} {
		t.Fatalf("press target = %+v, want (16,10,12)", g.target)
	}
}

func TestAnEditNeedsTheTargetStillInReach(t *testing.T) {
	w := new(world.World)
	w.Set(20, 10, 10, world.Stone)
	g := &game{valley: w, eye: [3]float64{10.5, 10.5, 10.5}, brush: 1}
	g.target = target{hit: [3]int{20, 10, 10}, before: [3]int{19, 10, 10}, ok: true}

	// The player ran on after the press: the block is now 14.5 blocks away.
	g.eye[0] = 5.5
	if e := g.dig(); e.Changed != 0 || w.At(20, 10, 10) != world.Stone {
		t.Errorf("broke a block out of reach: %+v", e)
	}
	if e := g.place(); e.Changed != 0 || w.At(19, 10, 10) != world.Air {
		t.Errorf("placed a block out of reach: %+v", e)
	}
	// Back in reach, both work.
	g.eye[0] = 10.5
	if e := g.place(); e.Changed != 1 || w.At(19, 10, 10) != world.Planks {
		t.Errorf("in reach, place changed %d blocks and left %v", e.Changed, w.At(19, 10, 10))
	}
	if e := g.dig(); e.Changed != 1 || w.At(20, 10, 10) != world.Air {
		t.Errorf("in reach, dig changed %d blocks", e.Changed)
	}
}
