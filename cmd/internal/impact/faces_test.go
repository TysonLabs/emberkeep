package impact

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func vec(a rl.Vector3) [3]float64 { return [3]float64{float64(a.X), float64(a.Y), float64(a.Z)} }

func sub(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func TestADebrisPieceShowsLitAndShadedFaces(t *testing.T) {
	for _, turn := range []float64{0, 37, 120, 250, 900} {
		axis := [3]float32{0.4, 1, -0.7}
		at := [3]float64{3, 11, -2}
		faces := boxFaces(at, [3]float64{0.25, 0.25, 0.25}, turn, axis)
		lo, hi := 2.0, -1.0
		for i, f := range faces {
			lo, hi = math.Min(lo, f.light), math.Max(hi, f.light)
			// The corners go round counter-clockwise seen from outside:
			// their turning points away from the middle of the piece.
			c := [3]float64{}
			for _, p := range f.at {
				for a := range c {
					c[a] += vec(p)[a] / 4
				}
			}
			n := cross(sub(vec(f.at[1]), vec(f.at[0])), sub(vec(f.at[2]), vec(f.at[1])))
			out := sub(c, at)
			if n[0]*out[0]+n[1]*out[1]+n[2]*out[2] <= 0 {
				t.Errorf("turn %v, face %d faces inward: raylib would not draw it", turn, i)
			}
			if d := math.Sqrt(out[0]*out[0] + out[1]*out[1] + out[2]*out[2]); math.Abs(d-0.125) > 1e-6 {
				t.Errorf("turn %v, face %d is %v from the middle, want half the size", turn, i, d)
			}
		}
		if hi-lo < 0.2 || hi > 1 || lo <= 0 {
			t.Errorf("turn %v: the faces' light runs from %v to %v; they must differ so the piece reads solid", turn, lo, hi)
		}
	}
}

func TestAnUnturnedPieceShowsItsColourOnTop(t *testing.T) {
	f := boxFaces([3]float64{}, [3]float64{1, 1, 1}, 0, [3]float32{0, 1, 0})
	if f[2].light != 1 {
		t.Errorf("the top shows %v of the colour, want all of it", f[2].light)
	}
	if f[3].light >= f[2].light || f[3].light >= f[0].light {
		t.Errorf("the bottom (%v) is not the darkest", f[3].light)
	}
}

func TestTurningMatchesRaylib(t *testing.T) {
	// A quarter turn about +Y takes +X to -Z, as rl.Rotatef does.
	got := turning(90, [3]float32{0, 2, 0}).apply([3]float64{1, 0, 0})
	if math.Abs(got[0]) > 1e-9 || math.Abs(got[2]+1) > 1e-9 {
		t.Errorf("got %v", got)
	}
	if turning(45, [3]float32{}) != turning(0, [3]float32{0, 1, 0}) {
		t.Error("a zero axis turned")
	}
}
