package flow

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// box fills the cells from lo up to, not including, hi with b.
func box(w *world.World, lo, hi cell, b world.BlockID) {
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				w.Set(x, y, z, b)
			}
		}
	}
}

// settle steps the water until nothing waits, and fails the test if that
// takes more than most steps. It gives how many steps it took.
func settle(t *testing.T, f *Water, most int) int {
	t.Helper()
	for i := 0; i < most; i++ {
		if f.Pending() == 0 {
			return i
		}
		f.Step()
	}
	t.Fatalf("the water is still moving after %d steps (%d cells wait)", most, f.Pending())
	return most
}

// pond makes a stone basin with a pond of still water 3 deep in it, from
// x 100 to 110 and z 100 to 110, its surface at y 102, with stone round it
// up to y 103. The ground round the pond is stone, its top at y 102.
func pond() *world.World {
	w := new(world.World)
	box(w, cell{90, 90, 90}, cell{130, 103, 130}, world.Stone)
	box(w, cell{100, 100, 100}, cell{110, 103, 110}, world.Water)
	return w
}

func TestHoleBesidePondFillsAndLevels(t *testing.T) {
	w := pond()
	f := New(w, nil)
	// A hole 3 wide, 3 long and 3 deep beside the pond, through its bank.
	box(w, cell{110, 100, 104}, cell{113, 103, 107}, world.Air)
	steps := settle(t, f, 200)
	for y := 100; y < 103; y++ {
		for z := 104; z < 107; z++ {
			for x := 110; x < 113; x++ {
				if b := w.At(x, y, z); b != world.Water {
					t.Fatalf("(%d %d %d) is %v %d deep after %d steps: the hole should fill level with the pond", x, y, z, b, b.Depth(), steps)
				}
			}
		}
	}
	if steps > 4/StepSeconds*3 {
		t.Errorf("the hole took %d steps (%.1f s) to fill: it should take a few seconds", steps, float64(steps)*StepSeconds)
	}
	// Nothing went over the bank.
	if b := w.At(111, 103, 105); b != world.Air {
		t.Errorf("above the hole is %v, want air", b)
	}
}

func TestHoleBesideShallowEdgeFills(t *testing.T) {
	w := pond()
	f := New(w, nil)
	// The pond is only 1 deep along its east edge: the hole beside it is
	// deeper than the water next to it.
	box(w, cell{109, 100, 100}, cell{110, 102, 110}, world.Stone)
	box(w, cell{110, 99, 104}, cell{111, 103, 105}, world.Air)
	settle(t, f, 200)
	// The water runs in at the top, falls to the bottom of the hole, and
	// fills it up to the pond's surface.
	for y := 99; y < 103; y++ {
		if b := w.At(110, y, 104); b != world.Water {
			t.Errorf("the hole at y %d is %v %d deep, want still water", y, b, b.Depth())
		}
	}
	if b := w.At(110, 103, 104); b != world.Air {
		t.Errorf("over the hole is %v, want air", b)
	}
}

func TestChannelDownASlopeRunsAndStops(t *testing.T) {
	w := pond()
	// A slope east of the pond: a step down every 2 blocks, from the
	// pond's floor level to y 95, then flat stone.
	box(w, cell{111, 91, 90}, cell{130, 103, 130}, world.Air)
	box(w, cell{111, 90, 90}, cell{130, 91, 130}, world.Stone)
	for x := 111; x < 120; x++ {
		top := 100 - (x-110)/2 // the slope's ground is under y top
		box(w, cell{x, 91, 90}, cell{x + 1, top, 130}, world.Stone)
	}
	box(w, cell{120, 91, 90}, cell{130, 95, 130}, world.Stone)
	f := New(w, nil)
	// Cut a channel 1 wide out of the pond, through its east bank.
	box(w, cell{110, 100, 104}, cell{111, 103, 105}, world.Air)
	settle(t, f, 400)
	wet, far := 0, 0
	for x := 110; x < 130; x++ {
		for z := 90; z < 130; z++ {
			for y := 91; y < 103; y++ {
				if w.At(x, y, z).Flowing() {
					wet++
					far = max(far, x)
				}
			}
		}
	}
	if wet == 0 {
		t.Fatal("no water ran down the slope")
	}
	// It reached the flat at the bottom, and stopped within 7 blocks.
	if far < 120 {
		t.Errorf("the water stopped at x %d, before the foot of the slope (120)", far)
	}
	if far > 120+7 {
		t.Errorf("the water ran to x %d, more than 7 blocks over the flat", far)
	}
	if f.Pending() != 0 {
		t.Errorf("%d cells still wait", f.Pending())
	}
}

func TestWaterfallFallsAndPools(t *testing.T) {
	w := new(world.World)
	// A cavern as worldgen makes one: stone floor at y 100 with a pool of
	// still water 3 by 3 and 2 deep in it, level with the floor, and a
	// roof at y 120 with a pocket of still water in it over the pool.
	box(w, cell{90, 95, 90}, cell{130, 130, 130}, world.Stone)
	box(w, cell{95, 100, 95}, cell{125, 120, 125}, world.Air)
	box(w, cell{109, 98, 109}, cell{112, 100, 112}, world.Water)
	box(w, cell{109, 121, 109}, cell{112, 123, 112}, world.Water)
	f := New(w, nil)
	// The crack under the pocket opens.
	w.Set(110, 120, 110, world.Air)
	settle(t, f, 400)
	for y := 100; y <= 120; y++ {
		if b := w.At(110, y, 110); b != world.Falling {
			t.Fatalf("the fall at y %d is %v, want falling water", y, b)
		}
	}
	// It pours into the pool, and spills nowhere.
	for z := 95; z < 125; z++ {
		for x := 95; x < 125; x++ {
			for y := 98; y < 100; y++ {
				in := x >= 109 && x < 112 && z >= 109 && z < 112
				if b := w.At(x, y, z); in && b != world.Water {
					t.Errorf("the pool at (%d %d %d) is %v", x, y, z, b)
				}
			}
			if b := w.At(x, 100, z); b.Liquid() && (x != 110 || z != 110) {
				t.Errorf("water spilt on the floor at (%d 100 %d)", x, z)
			}
		}
	}
	// Once it falls, it stays as it is: the fall costs nothing.
	if f.Pending() != 0 {
		t.Errorf("%d cells wait", f.Pending())
	}
}

func TestWaterfallOntoTheFloorSpreads(t *testing.T) {
	w := new(world.World)
	box(w, cell{90, 99, 90}, cell{130, 100, 130}, world.Stone)
	box(w, cell{109, 121, 109}, cell{112, 122, 112}, world.Stone)
	f := New(w, nil)
	w.Set(110, 121, 110, world.Water) // a source in the rock, open under it
	settle(t, f, 400)
	for y := 100; y < 121; y++ {
		if b := w.At(110, y, 110); b != world.Falling {
			t.Fatalf("the fall at y %d is %v, want falling water", y, b)
		}
	}
	// Where it lands it runs 7 blocks every way, shallower each block.
	for d := 1; d <= 8; d++ {
		if b, want := w.At(110+d, 100, 110), world.FlowOf(8-d); b != want {
			t.Errorf("%d blocks from the fall is %v %d deep, want %d deep", d, b, b.Depth(), want.Depth())
		}
	}
}

func TestRemovingTheSourceDrains(t *testing.T) {
	w := new(world.World)
	box(w, cell{90, 99, 90}, cell{130, 100, 130}, world.Stone)
	w.Set(110, 100, 110, world.Stone)
	f := New(w, nil)
	w.Set(110, 101, 110, world.Water) // a spring on a stone, over the floor
	settle(t, f, 200)
	// It runs off the stone every way, falls, and runs on over the floor.
	if b := w.At(111, 101, 110); b != world.Flow7 {
		t.Fatalf("beside the spring is %v, want water 7 deep", b)
	}
	if b := w.At(111, 100, 110); b != world.Falling {
		t.Fatalf("under that is %v, want falling water", b)
	}
	if b := w.At(118, 100, 110); b != world.Flow1 {
		t.Fatalf("8 blocks from the spring is %v %d deep, want the shallowest water", b, b.Depth())
	}
	if b := w.At(119, 100, 110); b != world.Air {
		t.Fatalf("9 blocks from the spring is %v, want air", b)
	}
	w.Set(110, 101, 110, world.Stone) // built over
	steps := settle(t, f, 200)
	for z := 100; z < 121; z++ {
		for x := 100; x < 121; x++ {
			for y := 100; y < 102; y++ {
				if b := w.At(x, y, z); b.Liquid() {
					t.Fatalf("(%d %d %d) is still %v after the spring was built over", x, y, z, b)
				}
			}
		}
	}
	if steps > 4/StepSeconds*3 {
		t.Errorf("draining took %d steps (%.1f s)", steps, float64(steps)*StepSeconds)
	}
}

func TestWaterNeverBreaksBlocks(t *testing.T) {
	w := pond()
	f := New(w, nil)
	box(w, cell{110, 100, 104}, cell{113, 103, 107}, world.Air)
	w.Set(111, 101, 105, world.Planks) // something built in the hole
	settle(t, f, 200)
	if b := w.At(111, 101, 105); b != world.Planks {
		t.Errorf("the planks are %v", b)
	}
}

func TestBuildingIntoWaterReplacesIt(t *testing.T) {
	w := pond()
	f := New(w, nil)
	box(w, cell{110, 102, 104}, cell{125, 103, 105}, world.Air) // a long channel, 1 deep
	settle(t, f, 200)
	// The channel is the pond's now, level with it, as far as it goes.
	for x := 110; x < 125; x++ {
		if b := w.At(x, 102, 104); b != world.Water {
			t.Fatalf("the channel at x %d is %v, want still water", x, b)
		}
	}
	w.Set(112, 102, 104, world.Brick)
	settle(t, f, 200)
	if b := w.At(112, 102, 104); b != world.Brick {
		t.Errorf("the brick built in the water is %v", b)
	}
}

func TestStillWaterCostsNothing(t *testing.T) {
	w := new(world.World)
	box(w, cell{0, 99, 0}, cell{300, 100, 300}, world.Stone)
	box(w, cell{0, 100, 0}, cell{300, 104, 300}, world.Water)
	f := New(w, nil)
	for range 100 {
		if got := f.Step(); len(got) != 0 {
			t.Fatalf("still water changed %d cells", len(got))
		}
	}
	if f.Looked() != 0 || f.Pending() != 0 {
		t.Errorf("still water: %d looked at, %d waiting; want none", f.Looked(), f.Pending())
	}
	// A block placed far from the water wakes nothing.
	w.Set(150, 120, 150, world.Brick)
	f.Step()
	if f.Looked() != 0 {
		t.Errorf("a block placed in the air: %d cells looked at, want 0", f.Looked())
	}
}

func TestAFloodIsCapped(t *testing.T) {
	w := new(world.World)
	// A wide lake on a shelf, over a wide floor: when the wall goes the
	// whole lake's edge pours down at once.
	box(w, cell{0, 90, 0}, cell{1500, 91, 300}, world.Stone)
	box(w, cell{0, 91, 0}, cell{1500, 110, 100}, world.Stone)
	box(w, cell{0, 110, 0}, cell{1500, 113, 99}, world.Water)
	f := New(w, nil)
	box(w, cell{0, 91, 99}, cell{1500, 113, 100}, world.Air) // the dam goes
	most, steps := 0, 0
	for ; f.Pending() > 0 && steps < 400; steps++ {
		f.Step()
		most = max(most, f.Looked())
	}
	if most > MaxCells {
		t.Errorf("a step looked at %d cells, more than %d", most, MaxCells)
	}
	if most < MaxCells {
		t.Errorf("the flood never filled a step (at most %d cells): the test does not reach the cap", most)
	}
}

// A build of many blocks put down or taken back at once is looked round a
// part at a time, each cell once a step, and no water is lost by the wait.
func TestAManyBlockChangeIsLookedRoundInParts(t *testing.T) {
	w := new(world.World)
	box(w, cell{0, 80, 0}, cell{300, 100, 300}, world.Stone)
	box(w, cell{140, 99, 100}, cell{150, 100, 110}, world.Water)
	f := New(w, nil)
	lo, hi := cell{100, 100, 100}, cell{132, 132, 132}
	for _, b := range []world.BlockID{world.Brick, world.Air} {
		box(w, lo, hi, b)
		changed, steps := f.Pending(), 0
		if changed <= 4*MaxBlocks {
			t.Fatalf("only %d blocks changed: the test does not reach the limit", changed)
		}
		for ; f.Pending() > 0 && steps < 100; steps++ {
			f.Step()
			if f.around > MaxAround+400 {
				t.Fatalf("a step looked at %d cells round the blocks, more than %d", f.around, MaxAround)
			}
		}
		if f.Pending() > 0 {
			t.Errorf("%d still wait after %d steps", f.Pending(), steps)
		}
	}
	// The last block changed is beside the pond: its hole fills, though the
	// blocks before it take many steps. A save in between keeps it.
	for _, saved := range []bool{false, true} {
		w.Set(139, 99, 105, world.Stone)
		settle(t, f, 100)
		box(w, lo, hi, world.Brick)
		w.Set(139, 99, 105, world.Air)
		f.Step()
		if len(f.touched) == 0 {
			t.Fatal("no block waits after one step")
		}
		if saved {
			waiting := f.Waiting()
			f.Stop()
			f = New(w, nil)
			for _, c := range waiting {
				f.Wake(c)
			}
		}
		settle(t, f, 100)
		if b := w.At(139, 99, 105); b != world.Water {
			t.Errorf("saved %v: the hole beside the pond is %v, want still water", saved, b)
		}
		box(w, lo, hi, world.Air)
	}
}

func TestTickSteps4ASecond(t *testing.T) {
	f := New(pond(), nil)
	for range 20 { // one second, at the server's 50 ms
		f.Tick(0.05)
	}
	if f.steps != 4 {
		t.Errorf("%d steps in a second, want 4", f.steps)
	}
	// A long pause makes one step, not a burst.
	f.Tick(10)
	f.Tick(0.05)
	if f.steps != 5 {
		t.Errorf("%d steps after a pause of 10 s, want 5", f.steps)
	}
}

func TestWaitingCarriesOn(t *testing.T) {
	w := pond()
	f := New(w, nil)
	box(w, cell{110, 100, 104}, cell{113, 103, 107}, world.Air)
	f.Step()
	waiting := f.Waiting()
	if len(waiting) == 0 {
		t.Fatal("nothing waits after the first step")
	}
	f.Stop()
	// As a server that saved the world and starts again.
	g := New(w, nil)
	for _, c := range waiting {
		g.Wake(c)
	}
	settle(t, g, 200)
	if b := w.At(112, 100, 106); b != world.Water {
		t.Errorf("the far corner of the hole is %v, want still water", b)
	}
}

// BenchmarkFloodStep is a step of a large flood: one with MaxCells to
// look at. Its time is the most a step adds to a server tick.
func BenchmarkFloodStep(b *testing.B) {
	flood := func() *Water {
		w := new(world.World)
		box(w, cell{0, 90, 0}, cell{1500, 91, 300}, world.Stone)
		box(w, cell{0, 91, 0}, cell{1500, 110, 100}, world.Stone)
		box(w, cell{0, 110, 0}, cell{1500, 113, 99}, world.Water)
		f := New(w, nil)
		box(w, cell{0, 91, 99}, cell{1500, 113, 100}, world.Air)
		for range 10 {
			f.Step()
		}
		return f
	}
	f := flood()
	b.ResetTimer()
	for range b.N {
		if f.Pending() < MaxCells { // it is nearly over: another
			b.StopTimer()
			f = flood()
			b.StartTimer()
		}
		f.Step()
	}
}
