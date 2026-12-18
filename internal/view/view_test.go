package view

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func wall(w *world.World, x int) {
	for y := 0; y < 40; y++ {
		for z := 0; z < 128; z++ {
			w.Set(x, y, z, world.Stone)
		}
	}
}

func TestReachIsTheFullLengthInOpenAir(t *testing.T) {
	w := &world.World{}
	for _, dir := range [][3]float64{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {0.6, 0.8, 0}} {
		if got := Reach(w, [3]float64{64, 20, 64}, dir, 9); got != 9 {
			t.Errorf("direction %v: reach %v, want the full 9", dir, got)
		}
	}
}

func TestReachStopsShortOfAWall(t *testing.T) {
	w := &world.World{}
	wall(w, 70) // its near face is at x = 70
	wall(w, 58) // its near face is at x = 59
	from := [3]float64{64, 20, 64}
	for _, c := range []struct {
		dir  [3]float64
		face float64 // distance from the start to the wall's face
	}{{[3]float64{1, 0, 0}, 6}, {[3]float64{-1, 0, 0}, 5}} {
		got := Reach(w, from, c.dir, 20)
		if !near(got, c.face-0.5) {
			t.Errorf("direction %v: reach %v, want %v: half a block short of the face", c.dir, got, c.face-0.5)
		}
	}
}

func TestReachDoesNotSkipAThinWall(t *testing.T) {
	w := &world.World{}
	wall(w, 70)
	// Along a slanted line the wall is still one block thick in x.
	dir := [3]float64{math.Sqrt(0.5), 0, math.Sqrt(0.5)}
	if got := Reach(w, [3]float64{64, 20, 30}, dir, 40); !near(got, 6*math.Sqrt2-0.5) {
		t.Errorf("reach %v, want %v: half a block short of the wall", got, 6*math.Sqrt2-0.5)
	}
	// A direction of no length goes nowhere and must not hang.
	if got := Reach(w, [3]float64{64, 20, 30}, [3]float64{}, 7); got != 7 {
		t.Errorf("reach %v for a direction of no length, want the full 7", got)
	}
}

// TestReachSeesABlockClippedAtItsCorner sends the line through the corner of
// one lone block. The line is inside the block for only 0.03 of a block,
// which is less than any spacing of test points along it would catch.
func TestReachSeesABlockClippedAtItsCorner(t *testing.T) {
	w := &world.World{}
	w.Set(66, 20, 65, world.Stone)
	dir := [3]float64{math.Sqrt(0.5), 0, math.Sqrt(0.5)}
	// The line is z = x - 1.977. It enters the block at x = 66.977.
	enters := 2.977 * math.Sqrt2
	got := Reach(w, [3]float64{64, 20.5, 62.023}, dir, 9)
	if math.Abs(got-(enters-0.5)) > 1e-6 {
		t.Errorf("reach %v, want %v: half a block short of the corner %v away", got, enters-0.5, enters)
	}
}

func TestReachStopsShortOfABlockJustPastItsLength(t *testing.T) {
	w := &world.World{}
	wall(w, 70)
	// The wall is 6 away. A boom of 5.8 would end 0.2 from it.
	if got := Reach(w, [3]float64{64, 20, 64}, [3]float64{1, 0, 0}, 5.8); math.Abs(got-5.5) > 1e-9 {
		t.Errorf("reach %v, want 5.5: half a block short of the wall", got)
	}
}

func TestReachIsZeroWithNoRoom(t *testing.T) {
	w := &world.World{}
	wall(w, 65)
	from := [3]float64{64.8, 20, 64} // 0.2 from the wall: less than the margin
	if got := Reach(w, from, [3]float64{1, 0, 0}, 9); got != 0 {
		t.Errorf("reach %v beside a wall, want 0", got)
	}
	// From inside the wall, just behind its far face, with open air ahead.
	if got := Reach(w, [3]float64{65.9, 20, 64}, [3]float64{1, 0, 0}, 9); got != 0 {
		t.Errorf("reach %v from inside a block, want 0", got)
	}
	if got := Reach(w, [3]float64{64, 20, 64}, [3]float64{-1, 0, 0}, 0); got != 0 {
		t.Errorf("reach %v for a length of 0, want 0", got)
	}
}

func TestReachStaysInsideTheWorld(t *testing.T) {
	w := &world.World{}
	if got := Reach(w, [3]float64{3, 20, 64}, [3]float64{-1, 0, 0}, 9); !near(got, 2.5) {
		t.Errorf("reach %v, want 2.5: half a block short of the world's west edge 3 away", got)
	}
	if got := Reach(w, [3]float64{64, 2, 64}, [3]float64{0, -1, 0}, 9); !near(got, 1.5) {
		t.Errorf("reach %v, want 1.5: half a block short of the world floor 2 away", got)
	}
	if got := Reach(w, [3]float64{64, world.WorldSizeY - 2, 64}, [3]float64{0, 1, 0}, 9); got != 9 {
		t.Errorf("reach %v above the world, want the full 9: the top is open", got)
	}
}

func TestReachIgnoresWaterAndStopsAtLeaves(t *testing.T) {
	w := &world.World{}
	for x := 66; x < 70; x++ {
		w.Set(x, 20, 64, world.Water)
	}
	if got := Reach(w, [3]float64{64.5, 20.5, 64.5}, [3]float64{1, 0, 0}, 9); got != 9 {
		t.Errorf("reach %v through water, want the full 9", got)
	}
	w.Set(68, 20, 64, world.Leaves)
	if got := Reach(w, [3]float64{64.5, 20.5, 64.5}, [3]float64{1, 0, 0}, 9); !near(got, 3) {
		t.Errorf("reach %v, want 3: half a block short of leaves 3.5 away", got)
	}
}

func TestReachWithValuesThatAreNotNumbers(t *testing.T) {
	w := &world.World{}
	nan, inf := math.NaN(), math.Inf(1)
	ok := [3]float64{64, 20, 64}
	for _, c := range []struct {
		from, dir [3]float64
		length    float64
	}{
		{[3]float64{nan, 20, 64}, [3]float64{1, 0, 0}, 9},
		{ok, [3]float64{nan, 0, 0}, 9},
		{ok, [3]float64{1, 0, 0}, nan},
		{ok, [3]float64{1, 0, 0}, inf},
		{ok, [3]float64{inf, 0, 0}, 9},
	} {
		if got := Reach(w, c.from, c.dir, c.length); got != 0 {
			t.Errorf("Reach(%v, %v, %v) = %v, want 0", c.from, c.dir, c.length, got)
		}
	}
}

func TestWrap(t *testing.T) {
	for _, c := range [][2]float64{
		{0, 0}, {1, 1}, {-1, -1},
		{math.Pi + 0.5, -math.Pi + 0.5},
		{-math.Pi - 0.5, math.Pi - 0.5},
		{7 * math.Pi / 2, -math.Pi / 2},
		{-9 * math.Pi / 2, -math.Pi / 2},
		{math.NaN(), 0}, {math.Inf(1), 0}, {math.Inf(-1), 0},
	} {
		if got := Wrap(c[0]); math.Abs(got-c[1]) > 1e-9 {
			t.Errorf("Wrap(%v) = %v, want %v", c[0], got, c[1])
		}
	}
}

func TestMouseDeltaIgnoresTheCursorRecenteringWhenCaptureStarts(t *testing.T) {
	if x, y := MouseDelta(false, 430, -210); x != 0 || y != 0 {
		t.Errorf("first captured frame returned (%v, %v), want no turn", x, y)
	}
	if x, y := MouseDelta(true, 3, -2); x != 3 || y != -2 {
		t.Errorf("continued capture returned (%v, %v), want the real delta (3, -2)", x, y)
	}
}

func TestSteer(t *testing.T) {
	for _, c := range []struct {
		name string
		in   Controls
		want Steering
	}{
		{"nothing pressed", Controls{}, Steering{}},
		{"forward key, free cursor", Controls{Forward: 1}, Steering{Forward: 1}},
		{"turn keys turn without the right button", Controls{Turn: -1}, Steering{KeyTurn: -1}},
		{"strafe keys always strafe", Controls{Strafe: 1}, Steering{Right: 1}},
		{"right button: mouse turns the character", Controls{RightButton: true},
			Steering{MouseCaptured: true, MouseTurnsCharacter: true}},
		{"right button: turn keys strafe", Controls{RightButton: true, Turn: 1},
			Steering{Right: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"right button: turn and strafe keys do not add up", Controls{RightButton: true, Turn: 1, Strafe: 1},
			Steering{Right: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"right button: opposite keys cancel", Controls{RightButton: true, Turn: 1, Strafe: -1},
			Steering{MouseCaptured: true, MouseTurnsCharacter: true}},
		{"left button: mouse turns only the camera", Controls{LeftButton: true},
			Steering{MouseCaptured: true}},
		{"left button: turn keys still turn", Controls{LeftButton: true, Turn: 1},
			Steering{KeyTurn: 1, MouseCaptured: true}},
		{"both buttons walk forward", Controls{LeftButton: true, RightButton: true},
			Steering{Forward: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"both buttons and the forward key are no faster", Controls{LeftButton: true, RightButton: true, Forward: 1},
			Steering{Forward: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"both buttons and the back key stand still", Controls{LeftButton: true, RightButton: true, Forward: -1},
			Steering{MouseCaptured: true, MouseTurnsCharacter: true}},
		{"fighting mode: both buttons do not walk forward", Controls{LeftButton: true, RightButton: true, LeftAttacks: true},
			Steering{MouseCaptured: true, MouseTurnsCharacter: true}},
		{"fighting mode: both buttons and the forward key walk", Controls{LeftButton: true, RightButton: true, LeftAttacks: true, Forward: 1},
			Steering{Forward: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"fighting mode: the right button still turns the character", Controls{RightButton: true, LeftAttacks: true, Turn: 1},
			Steering{Right: 1, MouseCaptured: true, MouseTurnsCharacter: true}},
		{"values that are not numbers count as nothing", Controls{Forward: math.NaN(), Turn: math.NaN(), Strafe: math.NaN()}, Steering{}},
		{"oversized values are held to full", Controls{Forward: 9, Turn: -9, Strafe: 9}, Steering{Forward: 1, Right: 1, KeyTurn: -1}},
	} {
		if got := Steer(c.in); got != c.want {
			t.Errorf("%s:\n got  %+v\n want %+v", c.name, got, c.want)
		}
	}
}

func TestPickFindsTheBlockAndTheCellBeforeIt(t *testing.T) {
	w := &world.World{}
	w.Set(70, 20, 64, world.Stone)
	from := [3]float64{64.5, 20.5, 64.5}
	hit, before, ok := Pick(w, from, [3]float64{1, 0, 0}, 12)
	if !ok || hit != [3]int{70, 20, 64} || before != [3]int{69, 20, 64} {
		t.Errorf("hit %v before %v ok %v, want the block at 70 and the cell at 69", hit, before, ok)
	}
	// From above, the cell before is the one on top.
	hit, before, ok = Pick(w, [3]float64{70.5, 25.5, 64.5}, [3]float64{0, -1, 0}, 12)
	if !ok || hit != [3]int{70, 20, 64} || before != [3]int{70, 21, 64} {
		t.Errorf("from above: hit %v before %v ok %v", hit, before, ok)
	}
	// From the far side, looking back.
	hit, before, ok = Pick(w, [3]float64{75.5, 20.5, 64.5}, [3]float64{-1, 0, 0}, 12)
	if !ok || hit != [3]int{70, 20, 64} || before != [3]int{71, 20, 64} {
		t.Errorf("from the far side: hit %v before %v ok %v", hit, before, ok)
	}
}

func TestPickPointIsOnTheHitFace(t *testing.T) {
	w := &world.World{}
	w.Set(70, 20, 64, world.Stone)
	d := [3]float64{3, -0.5, 0.25}
	n := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	dir := [3]float64{d[0] / n, d[1] / n, d[2] / n}
	from := [3]float64{64.2, 21.4, 64.1}
	hit, before, at, ok := PickPoint(w, from, dir, 12)
	if !ok || hit != [3]int{70, 20, 64} || before != [3]int{69, 20, 64} {
		t.Fatalf("hit %v before %v ok %v", hit, before, ok)
	}
	// On the west face of the block, at x 70, and inside the face.
	if math.Abs(at[0]-70) > 1e-9 || at[1] < 20 || at[1] > 21 || at[2] < 64 || at[2] > 65 {
		t.Errorf("the point %v is not on the hit face", at)
	}
	// On the line.
	k := (at[0] - from[0]) / dir[0]
	if math.Abs(from[1]+dir[1]*k-at[1]) > 1e-9 || math.Abs(from[2]+dir[2]*k-at[2]) > 1e-9 {
		t.Errorf("the point %v is not on the line", at)
	}
}

func TestPickHasALimitedReach(t *testing.T) {
	w := &world.World{}
	w.Set(70, 20, 64, world.Stone) // its near face is 5.5 away
	from := [3]float64{64.5, 20.5, 64.5}
	if _, _, ok := Pick(w, from, [3]float64{1, 0, 0}, 5.4); ok {
		t.Error("picked a block 5.5 away with a reach of 5.4")
	}
	if _, _, ok := Pick(w, from, [3]float64{1, 0, 0}, 5.6); !ok {
		t.Error("did not pick a block 5.5 away with a reach of 5.6")
	}
	if _, _, ok := Pick(w, from, [3]float64{0, 1, 0}, 500); ok {
		t.Error("picked something looking up into open sky")
	}
}

func TestPickSeesThroughWaterAndStopsAtLeaves(t *testing.T) {
	w := &world.World{}
	w.Set(66, 20, 64, world.Water)
	w.Set(68, 20, 64, world.Leaves)
	w.Set(70, 20, 64, world.Stone)
	hit, before, ok := Pick(w, [3]float64{64.5, 20.5, 64.5}, [3]float64{1, 0, 0}, 12)
	if !ok || hit != [3]int{68, 20, 64} || before != [3]int{67, 20, 64} {
		t.Errorf("hit %v before %v ok %v, want the leaves past the water", hit, before, ok)
	}
}

func TestPickCatchesABlockClippedAtItsCorner(t *testing.T) {
	w := &world.World{}
	w.Set(66, 20, 65, world.Stone)
	dir := [3]float64{math.Sqrt(0.5), 0, math.Sqrt(0.5)}
	hit, before, ok := Pick(w, [3]float64{64, 20.5, 62.023}, dir, 9)
	if !ok || hit != [3]int{66, 20, 65} || before != [3]int{66, 20, 64} {
		t.Errorf("hit %v before %v ok %v, want the block at (66,20,65) entered from z = 64", hit, before, ok)
	}
}

func TestPickRefusesBadStarts(t *testing.T) {
	w := &world.World{}
	w.Set(64, 20, 64, world.Stone)
	w.Set(70, 20, 64, world.Stone)
	if _, _, ok := Pick(w, [3]float64{64.5, 20.5, 64.5}, [3]float64{1, 0, 0}, 12); ok {
		t.Error("picked from inside a block")
	}
	if _, _, ok := Pick(w, [3]float64{-5, 20.5, 64.5}, [3]float64{1, 0, 0}, 500); ok {
		t.Error("picked from outside the world")
	}
	// The line leaves the world before it reaches anything.
	if _, _, ok := Pick(w, [3]float64{3.5, 20.5, 3.5}, [3]float64{-1, 0, 0}, 500); ok {
		t.Error("picked something past the world's edge")
	}
	nan := math.NaN()
	for _, c := range [][2][3]float64{{{nan, 20, 64}, {1, 0, 0}}, {{66, 20.5, 64.5}, {nan, 0, 0}}, {{66, 20.5, 64.5}, {math.Inf(1), 0, 0}}} {
		if _, _, ok := Pick(w, c[0], c[1], 12); ok {
			t.Errorf("picked with from %v dir %v", c[0], c[1])
		}
	}
	if _, _, ok := Pick(w, [3]float64{66, 20.5, 64.5}, [3]float64{1, 0, 0}, nan); ok {
		t.Error("picked with a reach that is not a number")
	}
}

func length(v [3]float64) float64 { return math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2]) }

func TestScreenRay(t *testing.T) {
	fov := 70 * math.Pi / 180
	half := math.Tan(fov / 2)
	const aspect = 16.0 / 9
	east := [3]float64{1, 0, 0} // looking along +X: +Z is to the right

	if got := ScreenRay(east, fov, aspect, 0, 0); got != east {
		t.Errorf("the middle of the screen gives %v, want straight ahead", got)
	}
	for _, c := range []struct {
		name string
		x, y float64
		want [3]float64 // before it is made a unit vector
	}{
		{"right edge", 1, 0, [3]float64{1, 0, half * aspect}},
		{"left edge", -1, 0, [3]float64{1, 0, -half * aspect}},
		{"top edge", 0, 1, [3]float64{1, half, 0}},
		{"bottom edge", 0, -1, [3]float64{1, -half, 0}},
		{"top right corner", 1, 1, [3]float64{1, half, half * aspect}},
	} {
		got := ScreenRay(east, fov, aspect, c.x, c.y)
		n := length(c.want)
		for a := range got {
			if math.Abs(got[a]-c.want[a]/n) > 1e-9 {
				t.Errorf("%s: %v, want %v", c.name, got, [3]float64{c.want[0] / n, c.want[1] / n, c.want[2] / n})
				break
			}
		}
		if math.Abs(length(got)-1) > 1e-9 {
			t.Errorf("%s: length %v, want 1", c.name, length(got))
		}
	}

	// Looking down at 45 degrees towards +Z: the top of the screen is nearer
	// the horizon, and the right of the screen is towards -X.
	down := [3]float64{0, -math.Sqrt(0.5), math.Sqrt(0.5)}
	if top := ScreenRay(down, fov, aspect, 0, 0.5); !(top[1] > down[1]) || math.Abs(top[0]) > 1e-9 {
		t.Errorf("above the middle while looking down gives %v, want it to point higher", top)
	}
	if right := ScreenRay(down, fov, aspect, 0.5, 0); !(right[0] < 0) {
		t.Errorf("right of the middle while facing +Z gives %v, want it towards -X", right)
	}
}

func TestScreenRayFallsBackToForward(t *testing.T) {
	up := [3]float64{0, 1, 0}
	if got := ScreenRay(up, 1.2, 1.5, 0.5, 0.5); got != up {
		t.Errorf("looking straight up gives %v, want forward unchanged", got)
	}
	east := [3]float64{1, 0, 0}
	for _, c := range [][4]float64{{math.NaN(), 1.5, 0, 0}, {1.2, math.Inf(1), 0, 0}, {1.2, 1.5, math.NaN(), 0}, {1.2, 1.5, 0, math.Inf(-1)}} {
		if got := ScreenRay(east, c[0], c[1], c[2], c[3]); got != east {
			t.Errorf("ScreenRay with %v gives %v, want forward unchanged", c, got)
		}
	}
}

func TestNear(t *testing.T) {
	cell := [3]int{10, 20, 30}
	for _, c := range []struct {
		name  string
		from  [3]float64
		reach float64
		want  bool
	}{
		{"inside the cell", [3]float64{10.5, 20.5, 30.5}, 0, true},
		{"straight out from a face, in reach", [3]float64{5, 20.5, 30.5}, 5, true},
		{"straight out from a face, just out of reach", [3]float64{5, 20.5, 30.5}, 4.99, false},
		{"past the far face", [3]float64{14, 20.5, 30.5}, 3, true}, // the far face is at 11
		{"past the far face, out of reach", [3]float64{14, 20.5, 30.5}, 2.99, false},
		{"off a corner", [3]float64{7, 16, 30.5}, 5, true}, // 3 and 4 away: 5 in all
		{"off a corner, out of reach", [3]float64{7, 16, 30.5}, 4.99, false},
		{"not a number", [3]float64{math.NaN(), 20.5, 30.5}, 5, false},
	} {
		if got := Near(c.from, cell, c.reach); got != c.want {
			t.Errorf("%s: Near = %v, want %v", c.name, got, c.want)
		}
	}
}

// press runs a button through a list of frames and reports the frame on
// which a click was seen, or -1.
func press(frames [][4]float64, spoilAt int) int {
	var tap Tap
	clicked := -1
	for i, f := range frames {
		if tap.Update(f[0] == 1, i == spoilAt, f[1], f[2], f[3]) {
			clicked = i
		}
	}
	return clicked
}

func TestTap(t *testing.T) {
	const dt = 1.0 / 60
	down, up := [4]float64{1, 0, 0, dt}, [4]float64{0, 0, 0, dt}
	if got := press([][4]float64{up, down, down, down, up, up}, -1); got != 4 {
		t.Errorf("a short press clicked on frame %d, want frame 4, when the button comes up", got)
	}
	if got := press([][4]float64{up, up, up}, -1); got != -1 {
		t.Errorf("no press at all clicked on frame %d", got)
	}
	// Held too long: 0.3 s is 18 frames.
	long := [][4]float64{up}
	for i := 0; i < 25; i++ {
		long = append(long, down)
	}
	if got := press(append(long, up), -1); got != -1 {
		t.Errorf("a long press clicked on frame %d", got)
	}
	// Dragged: 4 pixels and then 4 more is past the limit of 6.
	drag := [4]float64{1, 4, 0, dt}
	if got := press([][4]float64{down, drag, drag, up}, -1); got != -1 {
		t.Errorf("a drag clicked on frame %d", got)
	}
	// A small wobble is still a click.
	wobble := [4]float64{1, 2, -2, dt}
	if got := press([][4]float64{down, wobble, wobble, up}, -1); got != 3 {
		t.Errorf("a press with a small wobble clicked on frame %d, want 3", got)
	}
	// The other button at any point rules the click out: at the press, in
	// the middle, and at the release.
	for _, at := range []int{0, 1, 3} {
		if got := press([][4]float64{down, down, down, up}, at); got != -1 {
			t.Errorf("a press with the other button down on frame %d clicked on frame %d", at, got)
		}
	}
	// One click only, and the next press starts fresh.
	if got := press([][4]float64{down, drag, drag, up, down, down, up}, -1); got != 6 {
		t.Errorf("a click after a drag was seen on frame %d, want 6", got)
	}
	// Movement that is not a number never makes a click.
	if got := press([][4]float64{down, {1, math.NaN(), 0, dt}, up}, -1); got != -1 {
		t.Errorf("a press with bad movement clicked on frame %d", got)
	}
}

func TestTapCountsTheReleaseInterval(t *testing.T) {
	// A drag can finish between the last down frame and the release frame.
	// That final movement must still rule out the click.
	if got := press([][4]float64{{1, 0, 0, 0}, {0, 7, 0, 0.01}}, -1); got != -1 {
		t.Errorf("movement on release clicked on frame %d", got)
	}
	// Likewise, the release interval is part of how long the button was
	// held. Without it this 0.31 second press is reported as a click.
	if got := press([][4]float64{{1, 0, 0, 0}, {1, 0, 0, 0.20}, {0, 0, 0, 0.11}}, -1); got != -1 {
		t.Errorf("a press held past the limit clicked on frame %d", got)
	}
}

func TestTravelTurnsTheBodyToTheWayItRuns(t *testing.T) {
	const h = 0.5
	for _, c := range []struct {
		name           string
		forward, right float64
		turned         bool
		push, yaw, aim float64
	}{
		{"forwards", 1, 0, false, 1, h, h},
		{"backwards turns right round", -1, 0, false, 1, Wrap(h + math.Pi), Wrap(h + math.Pi)},
		{"to the right", 0, 1, false, 1, h + math.Pi/2, h + math.Pi/2},
		{"to the left", 0, -1, false, 1, h - math.Pi/2, h - math.Pi/2},
		{"a diagonal is no faster", 1, 1, false, 1, h + math.Pi/4, h + math.Pi/4},
		{"a light push is slower", 0.5, 0, false, 0.5, h, h},
		{"standing still keeps the way the body looks", 0, 0, false, 0, 2, 2},
		{"turning on the spot brings the body to the heading", 0, 0, true, 0, h, h},
	} {
		f, r, yaw, aim := Travel(c.forward, c.right, h, 2, c.turned)
		if math.Abs(f-c.push) > 1e-9 || r != 0 || math.Abs(yaw-c.yaw) > 1e-9 || math.Abs(aim-c.aim) > 1e-9 {
			t.Errorf("%s: forward %v right %v yaw %v aim %v, want forward %v right 0 yaw %v aim %v", c.name, f, r, yaw, aim, c.push, c.yaw, c.aim)
		}
	}
	nan := math.NaN()
	if f, r, yaw, aim := Travel(nan, 0, h, 2, false); f != 0 || r != 0 || yaw != h || aim != h {
		t.Errorf("a bad key value gave %v %v %v %v, want no movement along the heading", f, r, yaw, aim)
	}
	if f, _, yaw, aim := Travel(1, 0, nan, 2, false); f != 0 || yaw != 0 || aim != 0 {
		t.Errorf("a bad heading gave forward %v yaw %v aim %v, want 0 0 0", f, yaw, aim)
	}
}

func TestInView(t *testing.T) {
	eye, forward := [3]float64{10, 20, 30}, [3]float64{1, 0, 0}
	fov, aspect := 70*math.Pi/180, 16.0/9
	at := func(x, y, z float64) [3]float64 { return [3]float64{eye[0] + x, eye[1] + y, eye[2] + z} }
	for _, tc := range []struct {
		name   string
		centre [3]float64
		radius float64
		want   bool
	}{
		{"straight ahead", at(100, 0, 0), 1, true},
		{"straight behind", at(-100, 0, 0), 1, false},
		{"behind, but the camera is inside it", at(-5, 0, 0), 6, true},
		{"beside", at(0, 0, 100), 1, false},
		{"above", at(0, 100, 0), 1, false},
		// The picture's edge at the middle height is at atan(tan(35°)·16/9), about 51°.
		{"inside the side edge", at(100, 0, 100*math.Tan(50*math.Pi/180)), 0.01, true},
		// The corner of the picture is at about 55°: a ball at 58° is out.
		{"past the corner", at(100, 0, 100*math.Tan(58*math.Pi/180)), 0.01, false},
		{"past the corner, but big enough to reach in", at(100, 0, 100*math.Tan(58*math.Pi/180)), 30, true},
		{"the corner itself", at(100, 100*math.Tan(35*math.Pi/180)*0.99, 100*math.Tan(35*math.Pi/180)*aspect*0.99), 0.01, true},
		{"behind and big, not reaching", at(-100, 0, 0), 50, false},
	} {
		if got := InView(eye, forward, fov, aspect, tc.centre, tc.radius); got != tc.want {
			t.Errorf("%s: InView = %v, want %v", tc.name, got, tc.want)
		}
	}
	nan := math.NaN()
	if !InView(eye, forward, fov, aspect, [3]float64{nan, 0, 0}, 1) || !InView(eye, forward, nan, aspect, at(-100, 0, 0), 1) {
		t.Error("a value that is not a number did not give true")
	}
}

func TestInViewDoesNotNeedAUnitDirection(t *testing.T) {
	// A camera's direction comes as float32 numbers, so its length is only
	// nearly one. The answer must not depend on the length.
	fov, aspect := 70*math.Pi/180, 16.0/9
	for _, scale := range []float64{1, 0.25, 3, 0.9999999} {
		forward := [3]float64{scale, 0, 0}
		// The picture's corner is at about 55 degrees: 54 is in, 57 is out.
		in := [3]float64{100, 0, 100 * math.Tan(54*math.Pi/180)}
		out := [3]float64{100, 0, 100 * math.Tan(57*math.Pi/180)}
		if !InView([3]float64{}, forward, fov, aspect, in, 0.01) {
			t.Errorf("scale %v: a ball inside the corner is not in view", scale)
		}
		if InView([3]float64{}, forward, fov, aspect, out, 0.01) {
			t.Errorf("scale %v: a ball outside the corner is in view", scale)
		}
	}
	// A direction of no length says nothing: draw.
	if !InView([3]float64{}, [3]float64{}, fov, aspect, [3]float64{-100, 0, 0}, 1) {
		t.Error("a direction of no length did not give true")
	}
}
