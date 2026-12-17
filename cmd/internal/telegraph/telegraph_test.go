package telegraph

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// The fill grows in a straight line with time and is full exactly when the
// hit lands; the flash starts 150 ms before the hit and changes over 40 ms.
func TestTheFillIsLinearAndTheFlashHolds(t *testing.T) {
	tg := Telegraph{Start: 10, WindUp: 0.8}
	for _, c := range []struct {
		now, fill, flash, fade float64
		shown                  bool
	}{
		{9.999, 0, 0, 0, false},
		{10, 0, 0, 1, true},
		{10.4, 0.5, 0, 1, true},
		{10.65, 0.8125, 0, 1, true}, // the flash starts here, at 81%
		{10.67, 0.8375, 0.5, 1, true},
		{10.69, 0.8625, 1, 1, true}, // and is whole 40 ms later
		{10.75, 0.9375, 1, 1, true}, // and holds: no blinking
		{10.8, 1, 1, 1, true},       // the hit
		{10.88, 1, 1, 1, true},      // holds 80 ms
		{10.94, 1, 1, 0.5, true},    // then fades over 120 ms
		{11.0, 0, 0, 0, false},
	} {
		l := tg.Look(c.now)
		if l.Shown != c.shown || (c.shown && (!near(l.Fill, c.fill) || !near(l.Flash, c.flash) || !near(l.Fade, c.fade))) {
			t.Errorf("at %v: %+v, want fill %v flash %v fade %v shown %v", c.now, l, c.fill, c.flash, c.fade, c.shown)
		}
	}
	if tg.Done(10.999) || !tg.Done(11.0) {
		t.Error("the telegraph is done at the wrong time")
	}
}

// A cancel freezes the look as it was and fades it over 120 ms, with no
// flash; a cancel after the hit changes nothing.
func TestACancelFadesWithNoFlash(t *testing.T) {
	tg := Telegraph{Start: 0, WindUp: 1, Cancelled: true, CancelAt: 0.5}
	for _, c := range []struct{ now, fade float64 }{{0.5, 1}, {0.56, 0.5}, {0.9, 0}} {
		l := tg.Look(c.now)
		if c.fade == 0 {
			if l.Shown {
				t.Errorf("at %v a cancelled telegraph still shows", c.now)
			}
			continue
		}
		if !near(l.Fill, 0.5) || l.Flash != 0 || !near(l.Fade, c.fade) {
			t.Errorf("at %v after a cancel: %+v", c.now, l)
		}
	}
	if !tg.Done(0.62) || tg.Done(0.61) {
		t.Error("a cancelled telegraph is done at the wrong time")
	}
	late := Telegraph{Start: 0, WindUp: 1, Cancelled: true, CancelAt: 1.05}
	if l := late.Look(1.05); l.Fill != 1 || l.Flash != 1 || l.Fade != 1 {
		t.Errorf("a cancel after the hit changed the hit's look: %+v", l)
	}
	// Cancelled in the last 150 ms: it fades from the flash it had.
	flashing := Telegraph{Start: 0, WindUp: 1, Cancelled: true, CancelAt: 0.95}
	if l := flashing.Look(1.0); !(l.Flash == 1 && l.Fill == 0.95 && l.Fade < 1 && l.Fade > 0) {
		t.Errorf("cancelled in its flash: %+v", l)
	}
}

// Nonsense times show nothing rather than a broken shape.
func TestBadTimesShowNothing(t *testing.T) {
	for _, tg := range []Telegraph{{Start: 0, WindUp: math.NaN()}, {Start: 0, WindUp: -1}, {Start: math.NaN(), WindUp: 1}} {
		if tg.Look(0.5).Shown {
			t.Errorf("%+v shows", tg)
		}
	}
	// A wind-up shorter than the flash starts in the flash.
	short := Telegraph{Start: 0, WindUp: 0.1}
	if l := short.Look(0.05); !(l.Shown && l.Flash > 0 && near(l.Fill, 0.5)) {
		t.Errorf("a short wind-up: %+v", l)
	}
}

func TestCoversFollowsTheShapeAndTheTime(t *testing.T) {
	strip := Telegraph{Shape: Shape{Form: Rect, At: [3]float32{10, 8, 20}, Length: 6, Width: 2, Facing: math.Pi / 2}, Start: 1, WindUp: 0.8}
	ring := Telegraph{Shape: Shape{Form: Circle, At: [3]float32{0, 8, 0}, Radius: 1.5}, Start: 0, WindUp: 1}
	for _, c := range []struct {
		name string
		t    Telegraph
		now  float64
		x, z float64
		want bool
	}{
		{"along a strip facing +Z", strip, 1.2, 10, 25, true},
		{"beside it", strip, 1.2, 11.5, 25, false},
		{"behind its near end", strip, 1.2, 10, 19.5, false},
		{"past its far end", strip, 1.2, 10, 26.5, false},
		{"before the wind-up", strip, 0.9, 10, 25, false},
		{"in the fade after the hit", strip, 1.8 + HitHold + FadeOut/2, 10, 25, true},
		{"after the fade", strip, 1.8 + HitHold + FadeOut + 0.01, 10, 25, false},
		{"in a circle", ring, 0.5, 1, 1, true},
		{"outside it", ring, 0.5, 1.2, 1.2, false},
	} {
		if got := c.t.Covers(c.now, c.x, c.z); got != c.want {
			t.Errorf("%s: Covers = %v, want %v", c.name, got, c.want)
		}
	}
	cancelled := ring
	cancelled.Cancelled, cancelled.CancelAt = true, 0.2
	if cancelled.Covers(0.2+FadeOut+0.01, 0, 0) {
		t.Error("a cancelled telegraph still covers its ground after its fade")
	}
}
