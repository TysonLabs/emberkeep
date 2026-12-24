package combat

import (
	"math"
	"testing"
)

func TestOffWayAndAside(t *testing.T) {
	const deg = math.Pi / 180
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }
	for _, rise := range []float64{-60, -20, 0, 35} {
		way := WayTo(0.7, rise*deg)
		if off := OffWay(way, way); !near(off, 0) {
			t.Errorf("rise %v: %v off itself", rise, off/deg)
		}
		if off := OffWay(way, Aside(way, 10*deg)); !near(off, 10*deg) {
			t.Errorf("rise %v: 10 degrees beside counts %v", rise, off/deg)
		}
		if off := OffWay(way, WayTo(0.7, (rise-10)*deg)); !near(off, 10*deg) {
			t.Errorf("rise %v: 10 degrees below counts %v", rise, off/deg)
		}
		if off := OffWay(way, WayTo(0.7, (rise+10)*deg)); !(off > 4.9*deg && off < 5.1*deg) {
			t.Errorf("rise %v: 10 degrees above counts %v, want about half", rise, off/deg)
		}
		if off := OffWay(way, [3]float64{-way[0], -way[1], -way[2]}); !math.IsInf(off, 1) {
			t.Errorf("rise %v: behind counts %v", rise, off)
		}
		if w := Aside(way, 0.3); !near(w[0]*w[0]+w[1]*w[1]+w[2]*w[2], 1) {
			t.Errorf("a fan's way is %v long", w)
		}
	}
	if w, want := Aside(WayTo(0.7, 0), 0.2), WayTo(0.9, 0); !near(w[0], want[0]) || !near(w[2], want[2]) {
		t.Errorf("a level fan goes %v, want %v", w, want)
	}
	for _, straight := range [][3]float64{{0, 1, 0}, {0, -1, 0}} {
		if w := Aside(straight, 0.2); !near(w[0]*w[0]+w[1]*w[1]+w[2]*w[2], 1) || OffWay(straight, straight) != 0 {
			t.Errorf("straight up or down: %v", w)
		}
	}
}

func TestMeetsBody(t *testing.T) {
	foot := [3]float64{10, 5, 0}
	from := [3]float64{0, 5, 0}
	if in, out, ok := MeetsBody(from, [3]float64{20, 7, 0}, foot, 1, 2, 0); !ok || math.Abs(in-0.45) > 1e-9 || math.Abs(out-0.55) > 1e-9 {
		t.Errorf("through it: %v to %v, %v", in, out, ok)
	}
	if _, _, ok := MeetsBody(from, [3]float64{20, 10, 0}, foot, 1, 2, 0); ok {
		t.Error("over its head it meets nothing")
	}
	if _, _, ok := MeetsBody(from, [3]float64{20, 10, 0}, foot, 1, 6, 0); !ok {
		t.Error("a taller one is met")
	}
}
