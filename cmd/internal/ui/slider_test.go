package ui

import "testing"

func close32(a, b float32) bool { return a-b < 1e-4 && b-a < 1e-4 }

func TestTheKeysSlideByWholeSteps(t *testing.T) {
	for _, c := range []struct {
		share float32
		by    int
		want  float32
	}{
		{0.5, 1, 0.55}, {0.5, -1, 0.45}, {0, -1, 0}, {1, 1, 1}, {0.98, 1, 1}, {0.02, -1, 0},
		{0.52, 1, 0.55}, {0.52, -1, 0.5}, // between two steps: to the next one that way
		{0.5, 0, 0.5}, {0.9, 5, 1},
	} {
		if got := Slide(c.share, 0.05, c.by); !close32(got, c.want) {
			t.Errorf("Slide(%v, %d) = %v, want %v", c.share, c.by, got, c.want)
		}
	}
	// Every step up to the top and back is one step, with nothing lost to
	// rounding.
	v := float32(0)
	for i := 1; i <= 20; i++ {
		if v = Slide(v, 0.05, 1); !close32(v, float32(i)*0.05) {
			t.Fatalf("step %d up is %v", i, v)
		}
	}
	for i := 19; i >= 0; i-- {
		if v = Slide(v, 0.05, -1); !close32(v, float32(i)*0.05) {
			t.Fatalf("step %d down is %v", i, v)
		}
	}
}

func TestThePointerFindsTheKnobItDraws(t *testing.T) {
	r := Rect{100, 40, 220, 44}
	for i := 0; i <= 20; i++ {
		want := float32(i) * 0.05
		x := sliderKnob(r, want)
		if x-SliderKnobW/2 < r.X-0.01 || x+SliderKnobW/2 > r.X+r.W+0.01 {
			t.Errorf("the knob at %v is outside the box", want)
		}
		if got := sliderShare(r, x, 0.05); !close32(got, want) {
			t.Errorf("the pointer on the knob at %v gives %v", want, got)
		}
	}
	if sliderShare(r, -500, 0.05) != 0 || sliderShare(r, 5000, 0.05) != 1 {
		t.Error("a pointer dragged past an end does not stop at the end")
	}
}

func TestASliderKeepsThePointerUntilItIsLetGo(t *testing.T) {
	a, b := Rect{0, 0, 200, 44}, Rect{0, 60, 200, 44}
	var g grip
	// Pressed on a, then dragged over b with the button down.
	g.begin(true)
	if !g.take(a, true, true, true) || g.take(b, true, false, true) {
		t.Fatal("a press on a slider does not take hold of it alone")
	}
	g.begin(true)
	if !g.take(a, true, false, false) || g.take(b, true, true, false) {
		t.Error("a drag that leaves the slider lets go of it, or moves another")
	}
	if !g.begin(false) {
		t.Error("letting go also uses the part under the pointer")
	}
	if g.take(a, true, true, false) || g.begin(false) {
		t.Error("the slider is held with the button up")
	}
	// A button that went down somewhere else moves no slider.
	g.begin(true)
	if g.take(a, true, true, false) {
		t.Error("a drag from elsewhere moves a slider")
	}
	if g.take(a, false, true, true) {
		t.Error("a slider that cannot be used is moved")
	}
}
