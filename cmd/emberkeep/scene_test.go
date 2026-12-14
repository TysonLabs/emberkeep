package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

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

func TestChipDoesNotReachPastTheArmInFirstPerson(t *testing.T) {
	w := new(world.World)
	if !w.Set(11, 10, 10, world.Stone) || !w.Set(28, 10, 10, world.Stone) {
		t.Fatal("could not arrange targets")
	}
	// Picking still sees the near block as whole, but its centre has already
	// been chipped away. Chip follows that hole to the next remaining piece.
	w.Carve(11, 10, 10, func(_, sy, sz int) bool { return sy == 4 && sz == 4 })
	g := &game{
		valley:  w,
		eye:     [3]float64{10.5, 10.5, 10.5},
		target:  target{hit: [3]int{11, 10, 10}, ok: true},
		rayFrom: [3]float64{10.5, 10.5, 10.5},
		rayDir:  [3]float64{1, 0, 0},
	}
	if e := g.chipAway(); e.Changed != 0 || w.PartAt(28, 10, 10) != nil {
		t.Fatalf("first-person chip reached a block beyond the arm: %+v", e)
	}
}

func TestPlainLookDropsDistantPropPatches(t *testing.T) {
	p := newProps(new(world.World))
	p.patches[[2]int{0, 0}] = rl.Mesh{}
	s := scene{look: plain, props: p}

	if s.prepareProps(float32((propReach+2)*propSpan), 0) {
		t.Fatal("plain look asked to draw props")
	}
	if len(p.patches) != 0 {
		t.Fatalf("plain look kept %d distant prop patches", len(p.patches))
	}
}
