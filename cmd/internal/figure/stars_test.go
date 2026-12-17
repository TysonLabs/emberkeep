package figure

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestStarsCircleOverAPoint(t *testing.T) {
	over := [3]float64{10, 2.3, -4}
	for _, turn := range []float64{0, 0.25, 1.3} {
		places := StarPlaces(over, turn)
		for i, p := range places {
			if r := math.Hypot(p[0]-over[0], p[2]-over[2]); math.Abs(r-StarPath) > 1e-9 || math.Abs(p[1]-over[1]) > starBob+1e-9 {
				t.Errorf("turn %v: star %d is at %v", turn, i+1, p)
			}
		}
		// They are a third of a turn apart.
		a := math.Atan2(places[1][2]-over[2], places[1][0]-over[0]) - math.Atan2(places[0][2]-over[2], places[0][0]-over[0])
		if d := math.Mod(a+4*math.Pi, 2*math.Pi); math.Abs(d-2*math.Pi/3) > 1e-9 {
			t.Errorf("turn %v: the first two stars are %v radians apart", turn, d)
		}
	}
	// A whole turn brings them back.
	if a, b := StarPlaces(over, 0.2), StarPlaces(over, 1.2); math.Abs(a[0][0]-b[0][0]) > 1e-9 || math.Abs(a[0][2]-b[0][2]) > 1e-9 {
		t.Error("a whole turn did not bring the stars back")
	}
}

func TestAStarHasFivePointsAndFacesTheEye(t *testing.T) {
	mid := [3]float64{0, 2, 0}
	right, up, toEye := facing(mid, rl.NewVector3(0, 12, 10))
	dot := func(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	if math.Abs(dot(right, toEye)) > 1e-9 || math.Abs(dot(up, toEye)) > 1e-9 || math.Abs(dot(right, up)) > 1e-9 || !(up[1] > 0) {
		t.Errorf("right %v, up %v, to the eye %v", right, up, toEye)
	}
	cs := starCorners(mid, StarRadius, 0, right, up)
	for i, c := range cs {
		r := math.Sqrt(math.Pow(c[0]-mid[0], 2) + math.Pow(c[1]-mid[1], 2) + math.Pow(c[2]-mid[2], 2))
		want := StarRadius
		if i%2 == 1 {
			want *= starInner
		}
		if math.Abs(r-want) > 1e-9 || math.Abs(dot([3]float64{c[0] - mid[0], c[1] - mid[1], c[2] - mid[2]}, toEye)) > 1e-9 {
			t.Errorf("corner %d is %v from the middle, want %v, or off the plane", i, r, want)
		}
	}
	// With no spin, the first point is straight up the picture.
	if p := [3]float64{mid[0] + StarRadius*up[0], mid[1] + StarRadius*up[1], mid[2] + StarRadius*up[2]}; math.Abs(cs[0][0]-p[0])+math.Abs(cs[0][1]-p[1])+math.Abs(cs[0][2]-p[2]) > 1e-9 {
		t.Errorf("the first point is at %v", cs[0])
	}
	// Straight above, there is still a way to face.
	if r, _, _ := facing(mid, rl.NewVector3(0, 20, 0)); r == ([3]float64{}) {
		t.Error("from straight above a star has no right")
	}
}

func TestTheStarColoursAreTheDesigns(t *testing.T) {
	if StarFill != (rl.Color{R: 0xFF, G: 0xF4, B: 0xDC, A: 255}) || StarEdge.R != 0x14 || StarEdge.G != 0x11 || StarEdge.B != 0x0F {
		t.Errorf("fill %v, outline %v", StarFill, StarEdge)
	}
	if c := fade(StarFill, 0.5); c.A != 128 || fade(StarFill, 2).A != 255 || fade(StarFill, -1).A != 0 {
		t.Errorf("half faded, the fill is %v", c)
	}
}
