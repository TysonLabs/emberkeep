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
