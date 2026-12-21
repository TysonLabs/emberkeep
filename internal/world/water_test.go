package world

import "testing"

func TestWaterDepths(t *testing.T) {
	if Water.Depth() != FullDepth || Falling.Depth() != FullDepth || Water.Flowing() || !Falling.Flowing() {
		t.Error("still water and falling water are not full, or still water flows")
	}
	for d := 1; d < FullDepth; d++ {
		b := FlowOf(d)
		if b.Depth() != d || !b.Liquid() || !b.Flowing() || b == Water {
			t.Errorf("FlowOf(%d) is %v %d deep", d, b, b.Depth())
		}
	}
	if FlowOf(0) != Air || FlowOf(FullDepth) != Falling || FlowOf(9) != Falling {
		t.Error("FlowOf of 0 or of a full depth is wrong")
	}
	for _, b := range []BlockID{Air, Stone, EmberOre, CustomBase} {
		if b.Liquid() || b.Flowing() || b.Depth() != 0 {
			t.Errorf("%v counts as water", b)
		}
	}
}

func TestWaterHeight(t *testing.T) {
	w := new(World)
	w.Set(1, 1, 1, Flow3)
	w.Set(2, 1, 1, Water)
	w.Set(3, 1, 1, Flow3)
	w.Set(3, 2, 1, Falling)
	for _, c := range []struct {
		x    int
		want float64
	}{{0, 0}, {1, 3.0 / 8}, {2, 1}, {3, 1}} {
		if got := w.WaterHeight(c.x, 1, 1); got != c.want {
			t.Errorf("water height at x %d is %v, want %v", c.x, got, c.want)
		}
	}
}

func TestWatchIsToldOfChanges(t *testing.T) {
	w := new(World)
	var told [][3]int
	w.Watch(func(x, y, z int) {
		if w.At(x, y, z) != Stone && w.At(x, y, z) != Air {
			t.Errorf("told before the block was stored")
		}
		told = append(told, [3]int{x, y, z})
	})
	w.Set(1, 2, 3, Stone)
	w.Set(1, 2, 3, Stone) // no change
	w.Set(-1, 2, 3, Stone)
	w.Set(4, 5, 6, Air) // air already
	w.Set(1, 2, 3, Air)
	if len(told) != 2 || told[0] != [3]int{1, 2, 3} || told[1] != [3]int{1, 2, 3} {
		t.Errorf("told of %v, want (1 2 3) twice", told)
	}
	w.Watch(nil)
	w.Set(1, 2, 3, Stone)
	if len(told) != 2 {
		t.Error("told after the watch stopped")
	}
}
