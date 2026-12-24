package main

import (
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/detail/dress"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// lifeTestView is a view with no window: its meshes go nowhere.
func lifeTestView(t *testing.T, w *world.World) *lifeView {
	t.Helper()
	old := cardUpload
	cardUpload = func(*rl.Mesh) {}
	t.Cleanup(func() { cardUpload = old })
	return &lifeView{w: w, quality: detail.High, on: true, patches: map[[3]int]*lifePatch{}, lamps: map[[3]int]mesh.Lamps{}, life: dress.LifeNew(nil, nil)}
}

// tendAll makes every patch that is wanted, a frame at a time.
func (v *lifeView) tendAll(eye [3]float64, frames int) {
	for range frames {
		v.tend(eye, 32)
	}
}

// A torch that is broken loses its flame in the same frame: the patch of
// its chunk is dropped at once. The patches beside it stay drawn, and are
// made again when their turn comes.
func TestAnEditDropsItsOwnPatchAtOnce(t *testing.T) {
	w := new(world.World)
	const x, y, z = 912, 80, 912
	w.Set(x, y-1, z, world.Planks)
	w.Set(x, y, z, world.Torch)
	w.Set(x-32, y, z, world.Torch)
	v := lifeTestView(t, w)
	eye := [3]float64{x, y, z}
	v.tendAll(eye, 40)
	at, beside := [3]int{x / 32, y / 32, z / 32}, [3]int{x/32 - 1, y / 32, z / 32}
	if p := v.patches[at]; p == nil || p.quads == 0 || len(p.glows) != 1 {
		t.Fatalf("the torch's patch: %+v", p)
	}
	w.Set(x, y, z, world.Air)
	v.forget([][3]int{at})
	if v.patches[at] != nil {
		t.Error("the patch of the edited chunk is still held")
	}
	if p := v.patches[beside]; p == nil || !p.stale || p.quads == 0 {
		t.Errorf("the patch beside it: %+v, want it kept, and to be made again", p)
	}
	v.tend(eye, 32) // the next frame
	if p := v.patches[at]; p == nil || p.quads != 0 || len(p.glows) != 0 {
		t.Errorf("after the edit: %+v, want an empty patch", p)
	}
	v.tendAll(eye, 40)
	if p := v.patches[beside]; p == nil || p.stale {
		t.Errorf("the patch beside it was not made again: %+v", p)
	}
}

// Only what is near is made, one patch a frame, and what is far is freed.
func TestLifeIsMadeOnlyNear(t *testing.T) {
	w := new(world.World)
	v := lifeTestView(t, w)
	v.tend([3]float64{900.5, 80.5, 900.5}, 32)
	if len(v.patches) != 1 {
		t.Errorf("%d patches made in the first frame, want the one the eye is in", len(v.patches))
	}
	v.tendAll([3]float64{900.5, 80.5, 900.5}, 100)
	n := len(v.patches)
	for c := range v.patches {
		if d := lifeAway(c, [3]float64{900.5, 80.5, 900.5}); d > 32 {
			t.Errorf("patch %v is held %g blocks away", c, d)
		}
	}
	v.tend([3]float64{200.5, 80.5, 200.5}, 32)
	if len(v.patches) >= n {
		t.Errorf("%d patches held after going far away", len(v.patches))
	}
}

// A nil view, -life off, does nothing and does not flicker; neither does
// reduced motion.
func TestLifeOffIsNothing(t *testing.T) {
	var v *lifeView
	v.forget([][3]int{{1, 1, 1}})
	v.draw(nil, rl.Camera3D{}, [3]float64{}, [3]float64{}, 1, fog{})
	v.unload()
	if v.flicker() >= 0 {
		t.Error("the lamps flicker with life off")
	}
	if (&lifeView{on: true, calm: true, t: 4}).flicker() >= 0 {
		t.Error("the lamps flicker with reduced motion")
	}
	if (&lifeView{on: true, t: 4}).flicker() != 4 {
		t.Error("the lamps do not breathe")
	}
}

// No lamp's light changes by more than 8%, and none faster than twice a
// second: the two waves of the breath, as the shaders have them.
func TestTheLampsBreathGently(t *testing.T) {
	if !strings.Contains(lifeFragmentShader, "0.06 * (0.6 * sin(t * 6.1 + h) + 0.4 * sin(t * 9.7") {
		t.Fatal("the shader's breath is not the one tested here")
	}
	if 9.7/(2*math.Pi) > 2 || 0.07 > 0.08 {
		t.Error("too fast or too strong")
	}
}

// A hen steps out of a keeper's way, stays in its pen, and comes back.
func TestAHenStepsAsideAndComesBack(t *testing.T) {
	v := &lifeView{near: true, dt: 1.0 / 60}
	hen := func() dress.LifeAnimal {
		return dress.LifeAnimal{Kind: "hen", Pose: dress.LifeStand, Pos: [3]float64{10, 0, 10}, Lo: [2]float64{9.8, 5}, Hi: [2]float64{14, 14}}
	}
	pet := &lifePet{}
	v.keeper = [3]float64{11, 0, 10}
	was := 10.0
	for range 120 {
		a := hen()
		v.notice(&a, pet)
		if a.Pos[0] < 9.8-1e-9 {
			t.Fatalf("it leaves its pen: %v", a.Pos)
		}
		if math.Abs(a.Pos[0]-was) > 0.2 {
			t.Fatalf("it jumps from %g to %g", was, a.Pos[0])
		}
		was = a.Pos[0]
	}
	if was > 9.9 {
		t.Errorf("it did not step aside: %g", was)
	}
	v.keeper = [3]float64{100, 0, 100}
	for range 300 {
		a := hen()
		v.notice(&a, pet)
		was = a.Pos[0]
	}
	if math.Abs(was-10) > 0.01 {
		t.Errorf("it did not come back: %g", was)
	}
}

// A cat smiles at a keeper who stands still by it, and not at once.
func TestACatSmilesAtAFriend(t *testing.T) {
	v := &lifeView{near: true, dt: 0.1, keeper: [3]float64{1.5, 0, 0}}
	pet := &lifePet{}
	first, count := -1, 0
	for i := range 100 {
		a := dress.LifeAnimal{Kind: "cat", Pose: dress.LifeSit}
		if v.notice(&a, pet) {
			count++
			if first < 0 {
				first = i
			}
		}
	}
	if first < 29 || first > 32 || count == 100-first {
		t.Errorf("the first smile after %d tenths of a second, %d in all", first, count)
	}
	if pet.head < 1 {
		t.Errorf("its head is turned %g to a keeper at its side", pet.head)
	}
	v.speed = 5
	a := dress.LifeAnimal{Kind: "cat", Pose: dress.LifeSit}
	if v.notice(&a, pet) {
		t.Error("it smiles at one who walks by")
	}
}
