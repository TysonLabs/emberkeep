package figure

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The two big things of the Acorn Slinger: an acorn as big as he is, with a
// fuse, and the hollow log he shoots acorns from. Both lie round the middle.

func shadeOf(c [3]float64, m float64) rl.Color {
	v := func(x float64) uint8 { return uint8(math.Max(0, math.Min(255, x*m))) }
	return rl.NewColor(v(c[0]), v(c[1]), v(c[2]), 255)
}

// GiantAcornItem makes the acorn: its point down, its fuse up.
func GiantAcornItem(upload bool) *Item {
	p := cellPen{}
	r := rand.New(rand.NewPCG(4, 2))
	for i := -14; i <= 14; i++ {
		for j := -18; j < 21; j++ {
			for k := -14; k <= 14; k++ {
				x, y, z := float64(i), float64(j), float64(k)
				d, turn := math.Hypot(x, z), math.Atan2(z, x)
				m := 0.93 + 0.1*r.Float64()
				var c [3]float64
				switch {
				case j >= 17:
					if d >= 0.8 {
						continue
					}
					c = [3]float64{214, 190, 140}
				case j >= 12:
					if math.Hypot(x-(y-12)*0.3, z) >= 2.2 {
						continue
					}
					c = [3]float64{74, 46, 28}
				case j >= 3:
					if d >= 13.2*math.Sqrt(math.Max(0, 1-math.Pow((y-2)/11, 2))) {
						continue
					}
					c = [3]float64{96, 60, 34}
					if (int(math.Floor(turn*13/math.Pi))+j/2)%2 == 0 { // its scales
						m *= 1.3
					}
				default:
					q := -(y - 3) / 18
					if !(q <= 1 && d < 12*math.Pow(math.Max(0, 1-q*q), 0.62)) && d >= 1.3 {
						continue
					}
					c = [3]float64{186, 112, 42}
					m *= 0.86 + 0.2*(y+18)/21
					if math.Cos(turn-0.7) > 0.8 && j > -9 && j < 0 {
						m *= 1.22 // it shines
					}
				}
				p.set(i, j, k, shadeOf(c, m))
			}
		}
	}
	return laterItem("Giant acorn", MainHand, p.grid(), upload)
}

// HollowLogItem makes the log: it lies along x, its mouth at +x, with two
// bands of vine and a leaf for a sight.
func HollowLogItem(upload bool) *Item {
	p := cellPen{}
	r := rand.New(rand.NewPCG(7, 7))
	const half, wide = 25, 7.4
	for x := -half; x <= half; x++ {
		for y := -11; y <= 12; y++ {
			for z := -11; z <= 11; z++ {
				d, edge := math.Hypot(float64(y), float64(z)), wide
				if x > half-5 { // it widens at the mouth
					edge += float64(x-half+5) * 0.35
				}
				c, band := [3]float64{104, 72, 44}, (x+12)*(x+12) < 4 || (x-11)*(x-11) < 4
				switch {
				case band && d >= edge-1 && d < edge+0.9:
					c = [3]float64{74, 128, 52}
				case x > 2 && x < 9 && z == 0 && y > 6 && float64(y) < 12-math.Abs(float64(x)-5.5):
					c = [3]float64{96, 168, 62}
				case d >= edge || d < edge-2.2:
					continue
				case x == half || x == -half:
					c = [3]float64{214, 176, 122}
				case int(math.Atan2(float64(z), float64(y))*4+float64(x)/9)%2 == 0:
					c = [3]float64{84, 57, 35}
				}
				p.set(x, y, z, shadeOf(c, 0.9+0.2*r.Float64()+0.012*float64(y)))
			}
		}
	}
	return laterItem("Hollow log", MainHand, p.grid(), upload)
}
