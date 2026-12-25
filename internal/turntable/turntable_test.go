package turntable

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const wide, tall = 640.0, 400.0

func near(a, b, by float64) bool { return math.Abs(a-b) <= by }

// facing gives a table that looks at a side of the cube.
func facing(f Face) *Table {
	t := New()
	switch f {
	case Up:
		t.Look(Top)
	case Down:
		t.Look(Under)
	default:
		t.Look(Front)
		t.goal.turn = map[Face]float64{South: 0, East: math.Pi / 2, North: math.Pi, West: -math.Pi / 2}[f]
	}
	t.Step(0, true)
	return t
}

// The pixel under the pointer is the pixel that is there, on every side and
// for both sizes of picture.
func TestEveryPixelOfEverySideIsPicked(t *testing.T) {
	for f := Face(0); f < Faces; f++ {
		table := facing(f)
		for _, size := range []int{16, 32} {
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					p := f.At((float64(x)+0.5)/float64(size), (float64(y)+0.5)/float64(size))
					px, py := table.Point(p, wide, tall)
					spot, ok := table.Ray(px, py, wide, tall).Cube()
					if !ok || spot.Face != f || spot.Cell(size) != [2]int{x, y} {
						t.Fatalf("side %d, %d pixels: %d, %d is picked as %+v (%v), pixel %v", f, size, x, y, spot, ok, spot.Cell(size))
					}
				}
			}
		}
	}
}

// Every way the table can stand agrees with itself, turned over or halfway.
func TestAPointSeenIsThePointPicked(t *testing.T) {
	for _, over := range []float64{0, 0.7, math.Pi / 2, 2.4, math.Pi} {
		for turn := -7.0; turn < 7; turn += 0.9 {
			for _, tilt := range []float64{MinTilt, 0.4, 1.1, MaxTilt} {
				for _, away := range []float64{Near, startAway, Far} {
					table := &Table{now: pose{turn, tilt, away, over}}
					for f := Face(0); f < Faces; f++ {
						p := f.At(0.3, 0.8)
						eye, _ := table.Camera()
						if eye.sub(table.Turned(p)).dot(table.Direction(f.Out())) < 0.01 {
							continue // turned away
						}
						x, y := table.Point(p, wide, tall)
						spot, ok := table.Ray(x, y, wide, tall).Cube()
						if !ok || spot.Face != f || !near(spot.U, 0.3, 1e-6) || !near(spot.V, 0.8, 1e-6) {
							t.Fatalf("over %v turn %v tilt %v away %v side %d: %+v, %v", over, turn, tilt, away, f, spot, ok)
						}
					}
				}
			}
		}
	}
}

// A picture lies on each side as internal/mesh draws a placed block.
func TestThePictureLiesAsInTheWorld(t *testing.T) {
	w := &world.World{}
	b := world.Grass // three pictures
	w.Set(5, 6, 7, b)
	m := &mesh.Build(w, 0, 0, 0).Opaque
	if m.VertexCount() != 36 {
		t.Fatalf("one block has %d vertices", m.VertexCount())
	}
	seen := map[Face]int{}
	for i := 0; i < m.VertexCount(); i++ {
		n := Vec{float64(m.Normals[3*i]), float64(m.Normals[3*i+1]), float64(m.Normals[3*i+2])}
		for f := Face(0); f < Faces; f++ {
			if f.Out() != n {
				continue
			}
			seen[f]++
			u0, v0, u1, v1 := atlas.UV(b.Tile(f.Picture()))
			u, v := float64((m.UVs[2*i]-u0)/(u1-u0)), float64((m.UVs[2*i+1]-v0)/(v1-v0))
			at := f.At(math.Round(u), math.Round(v)).add(Vec{5.5, 6.5, 7.5})
			for a := range at {
				if !near(at[a], float64(m.Positions[3*i+a]), 1e-3) {
					t.Fatalf("side %d: picture %.2f, %.2f is at %v in the world, and %v on the table", f, u, v, m.Positions[3*i:3*i+3], at)
				}
			}
		}
	}
	for f := Face(0); f < Faces; f++ {
		if seen[f] != 6 {
			t.Errorf("side %d: %d vertices compared, want 6", f, seen[f])
		}
	}
}

func TestTheViewStopsAtItsLimits(t *testing.T) {
	table := New()
	for i := 0; i < 500; i++ {
		table.Orbit(0.1, 0.1)
		table.Zoom(1)
	}
	if table.now.tilt != MaxTilt || table.now.away != Near {
		t.Errorf("up and near: %+v", table.now)
	}
	if _, up := table.Camera(); up[1] < -1e-9 {
		t.Errorf("the camera is upside down: up is %v", up)
	}
	for i := 0; i < 500; i++ {
		table.Orbit(0.1, -0.1)
		table.Zoom(-1)
	}
	if eye, _ := table.Camera(); table.now.tilt != MinTilt || !near(table.now.away, Far, 1e-9) || eye[1] < 0 {
		t.Errorf("down and far: %+v, camera at %v", table.now, eye)
	}
	table.Orbit(0, 0.2) // it comes off the limit at once
	if table.now.tilt != 0.2 {
		t.Errorf("tilt %v after 0.2 up from the lowest", table.now.tilt)
	}
}

func TestTheViewsComeBackFromAnywhere(t *testing.T) {
	want := map[View]Face{Front: South, Side: East, Top: Up, Under: Down}
	for v := Start; v <= Under; v++ {
		table := New()
		table.Flip()
		table.Orbit(100, 3)
		table.Zoom(50)
		table.Look(v)
		if math.Abs(table.goal.turn-table.now.turn) > math.Pi+1e-9 {
			t.Errorf("view %d goes the long way round", v)
		}
		table.Step(0, true)
		if table.now != table.goal || table.now.away > startAway || table.now.away < closeAway {
			t.Errorf("view %d: at %+v, going to %+v", v, table.now, table.goal)
		}
		if spot, ok := table.Ray(wide/2, tall/2, wide, tall).Cube(); v != Start && (!ok || spot.Face != want[v]) {
			t.Errorf("view %d looks at %+v, %v", v, spot, ok)
		}
		if v == Start {
			for f, p := range map[Face]bool{South: true, East: true, Up: true, North: false} {
				eye, _ := table.Camera()
				if got := eye.dot(f.Out()) > 0.5; got != p {
					t.Errorf("the start view sees side %d: %v", f, got)
				}
			}
		}
	}
}

// Top and Under show their picture the right way up: its top at the top.
func TestThePictureIsUprightFromAboveAndTurnedOver(t *testing.T) {
	for _, f := range []Face{Up, Down, South, East} {
		table := facing(f)
		x0, y0 := table.Point(f.At(0.2, 0.2), wide, tall)
		x1, y1 := table.Point(f.At(0.8, 0.8), wide, tall)
		if x1 <= x0 || y1 <= y0 {
			t.Errorf("side %d: from %.0f, %.0f to %.0f, %.0f", f, x0, y0, x1, y1)
		}
	}
}

func TestSpinAndFlip(t *testing.T) {
	table := facing(South)
	x0, _ := table.Point(South.At(0.5, 0.5), wide, tall)
	table.Spin(-1)
	table.Step(0, true)
	if x, _ := table.Point(South.At(0.5, 0.5), wide, tall); x >= x0 {
		t.Errorf("Spin Left took the front from %v to %v", x0, x)
	}
	table.Spin(1)
	table.Spin(1)
	table.Step(0, true)
	if x, _ := table.Point(South.At(0.5, 0.5), wide, tall); x <= x0 {
		t.Errorf("Spin Right took the front from %v to %v", x0, x)
	}
	table.Flip()
	table.Step(0, true)
	if spot, ok := table.Ray(wide/2, tall/2-100, wide, tall).Cube(); !table.Flipped() || !ok || spot.Face != Down {
		t.Errorf("turned over, the top shows %+v, %v", spot, ok)
	}
	table.Flip()
	table.Step(0, true)
	if table.Flipped() || table.now.over != 0 {
		t.Error("the second Flip did not turn it back")
	}
}

// With reduced motion a view jumps; without, it goes there and stops.
func TestStepEasesOrJumps(t *testing.T) {
	table := New()
	table.Look(Top)
	table.Step(1.0/60, false)
	if table.now == table.goal || table.now.tilt <= startTilt {
		t.Errorf("after one frame: %+v", table.now)
	}
	for i := 0; i < 120; i++ {
		table.Step(1.0/60, false)
	}
	if table.now != table.goal {
		t.Errorf("after two seconds: %+v, want %+v", table.now, table.goal)
	}
	before := table.now
	table.Step(100, false) // nothing asked: it stands still
	if table.now != before {
		t.Error("the table turns by itself")
	}
}

// While the creation turns over, no part of it goes through the pedestal.
func TestTurningOverStaysOnThePedestal(t *testing.T) {
	for over := 0.0; over <= math.Pi; over += 0.05 {
		table := &Table{now: pose{over: over}}
		for f := Face(0); f < Faces; f++ {
			for _, c := range [][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				if p := table.Turned(f.At(c[0], c[1])); p[1] < -0.5-1e-9 {
					t.Fatalf("turned %v, a corner is at %v", over, p)
				}
			}
		}
	}
}

// A fast stroke has every side it crossed, joined, and nothing off the cube.
func TestAcrossHasEverySideOfAStroke(t *testing.T) {
	table := New()
	ray := func(p Vec) Ray {
		x, y := table.Point(p, wide, tall)
		return table.Ray(x, y, wide, tall)
	}
	// From the front to the right side, over their edge.
	got := Across(ray(South.At(0.5, 0.5)), ray(East.At(0.5, 0.5)))
	if len(got) != 2 || got[0].From.Face != South || got[1].To.Face != East {
		t.Fatalf("front to side: %+v", got)
	}
	if !near(got[0].To.U, 1, 1e-6) || !near(got[1].From.U, 0, 1e-6) || !near(got[0].To.V, got[1].From.V, 1e-6) {
		t.Errorf("the pieces do not meet at the edge: %+v", got)
	}
	// On one side: the same ends.
	got = Across(ray(Up.At(0.1, 0.2)), ray(Up.At(0.9, 0.7)))
	if len(got) != 1 || got[0].From.Cell(16) != [2]int{1, 3} || got[0].To.Cell(16) != [2]int{14, 11} {
		t.Errorf("on the top: %+v", got)
	}
	// From off the cube to off the cube, right over it, in one frame.
	got = Across(table.Ray(0, tall/2, wide, tall), table.Ray(wide, tall/2, wide, tall))
	if len(got) < 2 || got[0].From.Face != South || got[len(got)-1].To.Face != East {
		t.Errorf("right over it: %+v", got)
	}
	// Past it, and standing still off it.
	if got = Across(table.Ray(0, 0, wide, tall), table.Ray(wide, 0, wide, tall)); len(got) != 0 {
		t.Errorf("past it: %+v", got)
	}
	r := ray(South.At(0.5, 0.5))
	if got = Across(r, r); len(got) != 1 || got[0].From != got[0].To {
		t.Errorf("standing still: %+v", got)
	}
}

func TestSideHoldsADragToItsSide(t *testing.T) {
	table := facing(South)
	spot, ok := table.Ray(wide, tall/2, wide, tall).Side(South)
	if !ok || spot.Face != South || spot.U != 1 || spot.Cell(16)[0] != 15 {
		t.Errorf("past the right edge: %+v, %v", spot, ok)
	}
	if _, ok := table.Ray(wide/2, tall/2, wide, tall).Side(North); ok {
		t.Error("the back is seen from the front")
	}
}
