package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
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

func TestPlotPreviewStepsThroughSizesAndFollowsTheGround(t *testing.T) {
	w := new(world.World)
	// Flat ground 10 high.
	for x := 0; x < world.WorldSizeX; x++ {
		for z := 0; z < world.WorldSizeZ; z++ {
			for y := 0; y < 10; y++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	p := newPlot()
	if p.choice != -1 || len(p.lines) != 0 {
		t.Fatal("a new preview shows something")
	}
	if got := p.label(0, 0); !strings.Contains(got, "H show") {
		t.Fatalf("label with nothing shown: %q", got)
	}
	for i, acres := range plotSizes {
		p.next(w)
		if p.choice != i || math.Abs(p.grid.Acres()-acres) > 1e-9 {
			t.Fatalf("step %d shows choice %d of %v acres, want %v", i, p.choice, p.grid.Acres(), acres)
		}
		if len(p.lines) == 0 || len(p.lines)%2 != 0 || len(p.posts) < 6 {
			t.Fatalf("step %d: %d line points and %d posts", i, len(p.lines), len(p.posts))
		}
		// The border is a closed loop on the hexagon's edge, on the ground.
		cx, cz := p.grid.Centre(hexgrid.Hex{})
		for j := 0; j < len(p.lines); j += 2 {
			a, b := p.lines[j], p.lines[j+1]
			next := p.lines[(j+2)%len(p.lines)]
			if b != next {
				t.Fatalf("step %d: segment %d ends at %v and the next starts at %v", i, j/2, b, next)
			}
			d := math.Hypot(float64(a.X)-cx, float64(a.Z)-cz)
			if d > p.grid.Side+1e-3 || d < p.grid.Across()/2-1e-3 {
				t.Fatalf("step %d: a border point is %v from the middle; a side is %v", i, d, p.grid.Side)
			}
			inWorld := a.X >= 0 && a.X < world.WorldSizeX && a.Z >= 0 && a.Z < world.WorldSizeZ
			if want := float32(10); inWorld && a.Y != want {
				t.Fatalf("step %d: a border point is at height %v, want %v", i, a.Y, want)
			}
		}
		if got := p.label(cx, cz); !strings.Contains(got, "inside it") || !strings.Contains(got, fmt.Sprintf("%.0f acres", acres)) {
			t.Fatalf("label at the middle: %q", got)
		}
		if got := p.label(cx+p.grid.Side*1.2, cz); !strings.Contains(got, "outside it") {
			t.Fatalf("label past a corner: %q", got)
		}
	}
	p.next(w)
	if p.choice != -1 || len(p.lines) != 0 || len(p.posts) != 0 {
		t.Fatal("stepping past the last size still shows a border")
	}
	p.next(w)
	if p.choice != 0 {
		t.Fatal("the sizes do not come round again")
	}
}

func TestGroundAtSkipsTreesAndStopsOnWater(t *testing.T) {
	w := new(world.World)
	w.Set(5, 0, 5, world.Stone)
	w.Set(5, 1, 5, world.Grass)
	w.Set(5, 2, 5, world.Log)
	w.Set(5, 3, 5, world.Leaves)
	if got := groundAt(w, 5, 5); got != 2 {
		t.Errorf("ground under a tree is at %v, want 2", got)
	}
	w.Set(6, 0, 5, world.Sand)
	w.Set(6, 1, 5, world.Water)
	w.Set(6, 2, 5, world.Water)
	if got := groundAt(w, 6, 5); got != 3 {
		t.Errorf("the top of water is at %v, want 3", got)
	}
	if got := groundAt(w, 9, 9); got != 0 {
		t.Errorf("an empty column has ground at %v, want 0", got)
	}
	if got := groundAt(w, -4, 9000); got != 0 {
		t.Errorf("a column outside the world has ground at %v, want 0", got)
	}
}
