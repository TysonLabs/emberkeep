package main

import (
	"math"
	"testing"
)

func aMap(x, z float64) *mapView {
	v := &mapView{}
	v.size(900, 480, x, z)
	return v
}

func mapWithin(a, b, by float64) bool { return math.Abs(a-b) <= by }

func TestTheMapOpensOnTheKeeper(t *testing.T) {
	v := aMap(900, 800)
	if v.x != 900 || v.z != 800 || v.level() != mapPart {
		t.Errorf("it opens at %v %v, level %d", v.x, v.z, v.level())
	}
}

// The block under the cursor stays there through the whole zoom.
func TestTheWheelZoomsAboutTheCursor(t *testing.T) {
	for _, still := range []bool{false, true} {
		v := aMap(900, 900)
		x, z := v.block(200, -90)
		for range 3 {
			v.zoom(mapNotch, 200, -90, still)
			for range 90 {
				v.pass(1.0/60, still)
				if px, py := v.at(x, z); !mapWithin(px, 200, 0.6) || !mapWithin(py, -90, 0.6) {
					t.Fatalf("still %v: the block under the cursor is at %v %v", still, px, py)
				}
			}
		}
		if want := 480 / mapRegion * math.Pow(mapNotch, 3); !mapWithin(v.per, want, 1e-9) {
			t.Errorf("still %v: zoom %v, want %v", still, v.per, want)
		}
	}
}

func TestTheZoomHasTwoEndsAndThreeLevels(t *testing.T) {
	v := aMap(300, 300)
	seen := map[mapLevel]bool{}
	for range 40 {
		v.zoom(1/mapNotch, 100, 50, true)
	}
	if v.x != mapWorldSide/2 || v.z != mapWorldSide/2 || !mapWithin(480/v.per, mapWorldSide, 1e-6) {
		t.Errorf("farthest it shows %v blocks round %v %v", 480/v.per, v.x, v.z)
	}
	for range 40 {
		seen[v.level()] = true
		v.zoom(mapNotch, 0, 0, true)
	}
	if len(seen) != 3 || !mapWithin(480/v.per, mapNearest, 1e-6) {
		t.Errorf("levels %v, nearest %v blocks", seen, 480/v.per)
	}
}

// drag pulls the picture by dx a second for a while, and lets go.
func drag(v *mapView, dx, seconds, dt float64, still bool) {
	v.pointer(0, 0, false, true, dt, still)
	v.pointer(0, 0, true, true, dt, still)
	n := int(math.Round(seconds / dt))
	for i := 1; i <= n; i++ {
		v.pointer(dx*float64(i)*dt, 0, true, true, dt, still)
		v.pass(dt, still)
	}
	v.pointer(dx*seconds, 0, false, true, dt, still)
}

func TestADragMovesTheLandWithThePointer(t *testing.T) {
	v := aMap(900, 900)
	v.pointer(10, 10, false, true, 0.016, true)
	v.pointer(10, 10, true, true, 0.016, true)
	x, z := v.block(10, 10)
	v.pointer(70, -30, true, true, 0.016, true)
	if px, py := v.at(x, z); !mapWithin(px, 70, 1e-9) || !mapWithin(py, -30, 1e-9) {
		t.Errorf("the block taken is at %v %v", px, py)
	}
	if v.pointer(70, -30, false, true, 0.016, true) {
		t.Error("a drag was also a click")
	}
}

// A slide is as long at 30 frames a second as at 144, and there is none with
// reduced motion.
func TestTheSlideDoesNotDependOnTheFrameRate(t *testing.T) {
	slid := func(rate float64, still bool) float64 {
		v := aMap(900, 900)
		drag(v, -600, 0.2, 1/rate, still)
		from := v.x
		for range int(rate * 2) {
			v.pass(1/rate, still)
		}
		if v.vx != 0 {
			t.Errorf("at %v it still slides", rate)
		}
		return v.x - from
	}
	a, b := slid(30, false), slid(144, false)
	if a < 20 || !mapWithin(a, b, a*0.03) {
		t.Errorf("it slides %v blocks at 30 and %v at 144", a, b)
	}
	if d := slid(60, true); d != 0 {
		t.Errorf("with reduced motion it slides %v", d)
	}
}

func TestADragHeldStillDoesNotSlide(t *testing.T) {
	v := aMap(900, 900)
	drag(v, -600, 0.3, 0.016, false)
	v.vx = 0
	v.pointer(0, 0, true, true, 0.016, false)
	v.pointer(-60, 0, true, true, 0.016, false)
	for range 60 {
		v.pointer(-60, 0, true, true, 0.016, false)
	}
	v.pointer(-60, 0, false, true, 0.016, false)
	if v.vx != 0 || v.vz != 0 {
		t.Errorf("it slides at %v", v.vx)
	}
}

func TestTheMapNeverLeavesTheLand(t *testing.T) {
	v := aMap(900, 900)
	for range 6 {
		drag(v, 4000, 0.4, 0.016, false)
		for range 60 {
			v.pass(0.016, false)
		}
	}
	if left, _ := v.block(-450, 0); !mapWithin(left, 0, 1e-6) || v.vx != 0 {
		t.Errorf("the left edge shows block %v", left)
	}
	v.keys(0, 0, 0.016)
	v.keys(1, 1, 60)
	if x, z := v.block(450, 240); !mapWithin(x, mapWorldSide, 1e-6) || !mapWithin(z, mapWorldSide, 1e-6) {
		t.Errorf("by the keys the far corner shows %v %v", x, z)
	}
}

// Center on Me brings the keeper to the middle, and nearer from the whole land.
func TestCenterOnMe(t *testing.T) {
	for _, still := range []bool{false, true} {
		v := aMap(900, 900)
		for range 30 {
			v.zoom(1/mapNotch, 0, 0, true)
		}
		v.look(700, 1000, still)
		if still && (v.x != 700 || v.z != 1000) {
			t.Error("with reduced motion it is not there at once")
		}
		for range 120 {
			v.pass(1.0/60, still)
		}
		if v.x != 700 || v.z != 1000 || v.level() != mapPart || v.home {
			t.Errorf("still %v: at %v %v, level %d", still, v.x, v.z, v.level())
		}
	}
}

// A press that began before the Map, or on a part over it, or was lost with
// the window's focus, drags and chooses nothing.
func TestOnlyAPressOnTheMapIsItsOwn(t *testing.T) {
	v := aMap(900, 900)
	v.pointer(0, 0, true, true, 0.016, false)
	v.pointer(80, 0, true, true, 0.016, false)
	if v.x != 900 || v.pointer(80, 0, false, true, 0.016, false) {
		t.Error("the press that opened the Map moved it, or clicked")
	}
	v.pointer(0, 0, true, false, 0.016, false)
	v.pointer(80, 0, true, true, 0.016, false)
	if v.x != 900 {
		t.Error("a press on a button dragged the Map")
	}
	v.pointer(0, 0, false, true, 0.016, false)
	v.pointer(0, 0, true, true, 0.016, false)
	v.pointer(-50, 0, true, true, 0.016, false)
	v.drop()
	at := v.x
	v.pointer(-300, 0, true, true, 0.016, false)
	v.pass(0.016, false)
	if v.x != at || v.pointer(-300, 0, false, true, 0.016, false) || v.vx != 0 {
		t.Error("a drag lost with the window's focus went on")
	}
	v.pointer(5, 5, true, true, 0.016, false)
	if !v.pointer(6, 5, false, true, 0.016, false) {
		t.Error("a press and release on the Map is no click")
	}
}

func TestANewWindowKeepsThePlace(t *testing.T) {
	v := aMap(700, 1100)
	blocks := 480 / v.per
	v.size(600, 300, 0, 0)
	if v.x != 700 || v.z != 1100 || !mapWithin(300/v.per, blocks, 1e-6) {
		t.Errorf("at %v %v showing %v blocks, was %v", v.x, v.z, 300/v.per, blocks)
	}
}

// A keeper who walks as they press M has the Map open on them: the keys move
// it only once they were let go.
func TestTheKeysThatWalkedDoNotMoveTheMap(t *testing.T) {
	v := new(mapView)
	v.size(900, 500, 896, 896)
	v.keys(0, -1, 0.1)
	if v.z != 896 {
		t.Errorf("a key held since before moved it to %v", v.z)
	}
	v.keys(0, 0, 0.1)
	v.keys(0, -1, 0.1)
	if v.z >= 896 {
		t.Error("the keys do not move it")
	}
}

func TestADragReleasedBetweenFrames(t *testing.T) {
	v := aMap(900, 900)
	v.pointer(0, 0, false, true, 0.016, true)
	v.pointer(0, 0, true, true, 0.016, true)
	if v.pointer(60, 0, false, true, 0.016, true) || !mapWithin(v.x, 900-60/v.per, 1e-6) {
		t.Error("a quick drag clicked instead of moving the map")
	}
}

func TestADragCannotUseAButton(t *testing.T) {
	v := aMap(900, 900)
	v.pointer(0, 0, false, true, 0.016, false)
	v.pointer(0, 0, true, true, 0.016, false)
	v.pointer(500, 0, true, false, 0.016, false)
	if v.controls() {
		t.Error("letting go over a button would use it")
	}
	v.drop()
	if v.controls() {
		t.Error("a lost drag can use a button")
	}
	v.pointer(500, 0, false, false, 0.016, false)
	v.pointer(500, 0, true, false, 0.016, false)
	if !v.controls() {
		t.Error("a press on the button cannot use it")
	}
}
