package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// face is one side of a piece of debris: its corners in the world, in
// order round it as seen from outside, and how much of the piece's colour
// it shows in the light.
type face struct {
	at    [4]rl.Vector3
	light float64
}

// boxFaces gives the six faces of a piece of debris or a splinter of a
// size (across, up, along), at a place, turned by degrees about an axis. A face is lit as the land is:
// the sky's light, and the sun's on a face that looks at it, as a share of
// what the top of the ground gets, so a face looking up shows the piece's
// own colour and the others are darker.
func boxFaces(at [3]float64, size [3]float64, turn float64, axis [3]float32) [6]face {
	r := turning(turn, axis)
	sun, sky, direct := mesh.Sun()
	bright := func(n [3]float64) float64 {
		d := math.Max(0, n[0]*float64(sun[0])+n[1]*float64(sun[1])+n[2]*float64(sun[2]))
		return float64(lum(sky)) + float64(lum(direct))*d
	}
	top := bright([3]float64{0, 1, 0})
	half := [3]float64{size[0] / 2, size[1] / 2, size[2] / 2}
	var out [6]face
	for i, n := range [6][3]float64{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
		// u and v lie in the face, with u × v = n, so the corners go round
		// it counter-clockwise seen from outside, as raylib draws a front.
		u := [3]float64{n[1], n[2], n[0]}
		v := cross(n, u)
		var corners [4]rl.Vector3
		for k, s := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			var local [3]float64
			for a := range local {
				local[a] = half[a] * (n[a] + s[0]*u[a] + s[1]*v[a])
			}
			w := r.apply(local)
			corners[k] = rl.NewVector3(float32(at[0]+w[0]), float32(at[1]+w[1]), float32(at[2]+w[2]))
		}
		out[i] = face{at: corners, light: math.Min(1, bright(r.apply(n))/top)}
	}
	return out
}

// lum is how bright a light is, the mean of its colours.
func lum(c [3]float32) float32 { return (c[0] + c[1] + c[2]) / 3 }

// turn3 is a turning, as a matrix of rows.
type turn3 [3][3]float64

// turning is the turning by degrees about an axis, as rl.Rotatef turns:
// counter-clockwise looking down the axis. A zero axis does not turn.
func turning(deg float64, axis [3]float32) turn3 {
	x, y, z := float64(axis[0]), float64(axis[1]), float64(axis[2])
	l := math.Sqrt(x*x + y*y + z*z)
	if l == 0 {
		return turn3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	}
	x, y, z = x/l, y/l, z/l
	s, c := math.Sincos(deg * math.Pi / 180)
	t := 1 - c
	return turn3{
		{t*x*x + c, t*x*y - s*z, t*x*z + s*y},
		{t*x*y + s*z, t*y*y + c, t*y*z - s*x},
		{t*x*z - s*y, t*y*z + s*x, t*z*z + c},
	}
}

func (m turn3) apply(v [3]float64) [3]float64 {
	return [3]float64{
		m[0][0]*v[0] + m[0][1]*v[1] + m[0][2]*v[2],
		m[1][0]*v[0] + m[1][1]*v[1] + m[1][2]*v[2],
		m[2][0]*v[0] + m[2][1]*v[1] + m[2][2]*v[2],
	}
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
