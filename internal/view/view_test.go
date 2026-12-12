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

func TestGaitSwingsWhileWalkingAndRestsWhenStill(t *testing.T) {
	var g Gait
	if g.Swing() != 0 {
		t.Fatalf("a new gait swings %v, want 0", g.Swing())
	}
	widest, forwards, backwards := 0.0, false, false
	for i := 0; i < 240; i++ { // four seconds of walking
		g.Advance(9, 1.0/60)
		s := g.Swing()
		widest = math.Max(widest, math.Abs(s))
		forwards, backwards = forwards || s > 0.3, backwards || s < -0.3
	}
	if !forwards || !backwards {
		t.Errorf("the limbs did not swing both ways (forwards %v, backwards %v)", forwards, backwards)
	}
	if widest > fullSwing+1e-9 || widest < fullSwing*0.9 {
		t.Errorf("widest swing %v, want close to %v and never more", widest, fullSwing)
	}
	for i := 0; i < 120; i++ {
		g.Advance(0, 1.0/60)
	}
	if g.Swing() != 0 || g != (Gait{}) {
		t.Errorf("two seconds after stopping the gait is %+v, want at rest", g)
	}
}

func TestGaitStrideMatchesTheDistanceWalked(t *testing.T) {
	// The same distance at different frame rates ends at the same point.
	var a, b Gait
	for i := 0; i < 600; i++ {
		a.Advance(9, 1.0/60)
	}
	for i := 0; i < 1440; i++ {
		b.Advance(9, 1.0/144)
	}
	if d := math.Abs(a.phase - b.phase); d > 1e-6 && math.Abs(d-2*math.Pi) > 1e-6 {
		t.Errorf("stride phase %v at 60 frames a second, %v at 144", a.phase, b.phase)
	}
	// A faster walk swings wider, up to the limit.
	var slow, fast Gait
	for i := 0; i < 120; i++ {
		slow.Advance(3, 1.0/60)
		fast.Advance(30, 1.0/60)
	}
	if !(slow.width < fast.width) || !near(fast.width, 1) {
		t.Errorf("swing width %v slow, %v fast: want slow < fast = 1", slow.width, fast.width)
	}
}

func TestGaitIgnoresBadValues(t *testing.T) {
	var g Gait
	g.Advance(9, 0.5)
	before := g
	for _, c := range [][2]float64{{math.NaN(), 0.1}, {math.Inf(1), 0.1}, {9, math.NaN()}, {9, -1}, {9, 0}, {9, math.Inf(1)}} {
		g.Advance(c[0], c[1])
		if g != before {
			t.Fatalf("Advance(%v, %v) changed the gait to %+v", c[0], c[1], g)
		}
	}
	// Walking backwards swings the same as forwards.
	var back Gait
	back.Advance(-9, 0.5)
	if back != before {
		t.Errorf("gait %+v walking backwards, %+v forwards", back, before)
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

func TestSettleBringsTheCameraBackTheShortWay(t *testing.T) {
	for _, start := range []float64{2.5, -2.5, 0.3, math.Pi + 1} { // the last is 1 short of a full turn the other way
		swing, last := Wrap(start), math.Abs(Wrap(start))
		for i := 0; i < 600 && swing != 0; i++ {
			swing = Settle(swing, 1.0/60)
			if now := math.Abs(swing); now >= last {
				t.Fatalf("from %v: the swing grew from %v to %v", start, last, now)
			} else {
				last = now
			}
			if swing*Wrap(start) < 0 {
				t.Fatalf("from %v: the swing crossed to the other side (%v)", start, swing)
			}
		}
		if swing != 0 {
			t.Errorf("from %v: still %v away after ten seconds", start, swing)
		}
	}
}

func TestSettleDoesNotDependOnTheFrameRate(t *testing.T) {
	a, b := 2.0, 2.0
	for i := 0; i < 30; i++ {
		a = Settle(a, 1.0/60)
	}
	for i := 0; i < 72; i++ {
		b = Settle(b, 1.0/144)
	}
	if math.Abs(a-b) > 1e-9 {
		t.Errorf("after half a second the swing is %v at 60 frames a second and %v at 144", a, b)
	}
	if a > 0.5 || a < 0.2 {
		t.Errorf("after half a second a swing of 2 is %v, want most of the way back", a)
	}
}

func TestSettleLeavesTheSwingAloneForABadFrameTime(t *testing.T) {
	for _, dt := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if got := Settle(1.25, dt); got != 1.25 {
			t.Errorf("Settle(1.25, %v) = %v, want 1.25", dt, got)
		}
	}
	if got := Settle(math.NaN(), 0.1); got != 0 {
		t.Errorf("Settle(NaN, 0.1) = %v, want 0", got)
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
		{"values that are not numbers count as nothing", Controls{Forward: math.NaN(), Turn: math.NaN(), Strafe: math.NaN()}, Steering{}},
		{"oversized values are held to full", Controls{Forward: 9, Turn: -9, Strafe: 9}, Steering{Forward: 1, Right: 1, KeyTurn: -1}},
	} {
		if got := Steer(c.in); got != c.want {
			t.Errorf("%s:\n got  %+v\n want %+v", c.name, got, c.want)
		}
	}
}
