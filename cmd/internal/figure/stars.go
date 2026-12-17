package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The open cue: three five-point stars circling over a creature while it
// is open after an attack, so a player sees it is safe to hit. The same on
// every creature. The design is in
// design/animation/creatures/creatures_sparring_v1.md, section 4, and
// "Creature cues" in docs/ui.md.
const (
	StarCount   = 3
	StarRadius  = 0.28 // of a star, from its middle to a point, in blocks
	StarOutline = 0.36 // of the dark star behind it, which makes its outline
	StarPath    = 0.70 // the circle the stars go round, in blocks
	starInner   = 0.45 // the inner corners of a star, as a share of its radius
	starBob     = 0.08 // how far a star rises and falls as it goes round
	starSpin    = 3.0  // how fast a star turns about its own middle, against the circling
)

// Their colours: pale cream with a dark outline, which is not ember, the
// flash or the gold of friendly shapes.
var (
	StarFill = rl.NewColor(0xFF, 0xF4, 0xDC, 255)
	StarEdge = rl.NewColor(0x14, 0x11, 0x0F, 230) // about 90%
)

// StarPlaces gives where the middles of the stars are, over a point: at
// over, turn turns round the circle.
func StarPlaces(over [3]float64, turn float64) [StarCount][3]float64 {
	var out [StarCount][3]float64
	for i := range out {
		a := 2*math.Pi*turn + float64(i)*2*math.Pi/StarCount
		out[i] = [3]float64{over[0] + StarPath*math.Cos(a), over[1] + starBob*math.Sin(2*a), over[2] + StarPath*math.Sin(a)}
	}
	return out
}

// starCorners gives the ten corners of a star, points and inner corners in
// turn, in the plane of right and up about its middle, turned by spin.
func starCorners(mid [3]float64, r, spin float64, right, up [3]float64) [10][3]float64 {
	var out [10][3]float64
	for i := range out {
		a := spin + math.Pi/2 + float64(i)*math.Pi/5
		rr := r
		if i%2 == 1 {
			rr *= starInner
		}
		u, v := rr*math.Cos(a), rr*math.Sin(a)
		for k := range out[i] {
			out[i][k] = mid[k] + u*right[k] + v*up[k]
		}
	}
	return out
}

// facing gives the right and up of a picture that faces the eye from a
// point.
func facing(at [3]float64, eye rl.Vector3) (right, up, toEye [3]float64) {
	toEye = norm([3]float64{float64(eye.X) - at[0], float64(eye.Y) - at[1], float64(eye.Z) - at[2]})
	right = norm(cross([3]float64{0, 1, 0}, toEye))
	if right == ([3]float64{}) {
		right = [3]float64{1, 0, 0} // straight above: any way will do
	}
	up = cross(toEye, right)
	return right, up, toEye
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

func norm(v [3]float64) [3]float64 {
	l := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if !(l > 1e-9) {
		return [3]float64{}
	}
	return [3]float64{v[0] / l, v[1] / l, v[2] / l}
}

// DrawStars draws the open cue over a point, showing show of its full
// opacity, 0 to 1, turn turns round its circle. eye is where the camera
// is: each star faces it. It must be called inside the 3D view, after the
// solid things.
func DrawStars(over [3]float64, show, turn float64, eye rl.Vector3) {
	if !(show > 0) {
		return
	}
	show = math.Min(show, 1)
	for _, mid := range StarPlaces(over, turn) {
		right, up, toEye := facing(mid, eye)
		spin := -starSpin * 2 * math.Pi * turn
		star(mid, StarOutline, spin, right, up, fade(StarEdge, show))
		// The fill sits a little nearer the eye than its outline, so the
		// two never fight over the same depth.
		near := [3]float64{mid[0] + 0.01*toEye[0], mid[1] + 0.01*toEye[1], mid[2] + 0.01*toEye[2]}
		star(near, StarRadius, spin, right, up, fade(StarFill, show))
	}
}

func star(mid [3]float64, r, spin float64, right, up [3]float64, c rl.Color) {
	cs := starCorners(mid, r, spin, right, up)
	m := vec(mid)
	for i := range cs {
		p, q := vec(cs[i]), vec(cs[(i+1)%len(cs)])
		// Both ways round, so it shows from either side.
		rl.DrawTriangle3D(m, p, q, c)
		rl.DrawTriangle3D(m, q, p, c)
	}
}

// The spawn cue's ring: pale, under a creature that is appearing.
const (
	SpawnRing      = 1.2  // its radius, in blocks
	spawnRingWidth = 0.12 // the width of its band
	spawnRingLift  = 0.02 // above the ground, so the ground does not hide it
)

// SpawnFill is the ring's colour, at 60%.
var SpawnFill = rl.NewColor(0xFF, 0xF4, 0xDC, 153)

// DrawSpawnRing draws the spawn cue's ring on the ground at a creature's
// feet, showing show of its opacity, 0 to 1.
func DrawSpawnRing(feet [3]float64, show float64) {
	if !(show > 0) {
		return
	}
	c := fade(SpawnFill, math.Min(show, 1))
	const n = 48
	y := float32(feet[1] + spawnRingLift)
	in, out := SpawnRing-spawnRingWidth/2, SpawnRing+spawnRingWidth/2
	for i := 0; i < n; i++ {
		a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		at := func(r, a float64) rl.Vector3 {
			return rl.NewVector3(float32(feet[0]+r*math.Cos(a)), y, float32(feet[2]+r*math.Sin(a)))
		}
		p, q, r, s := at(in, a0), at(out, a0), at(out, a1), at(in, a1)
		rl.DrawTriangle3D(p, r, q, c)
		rl.DrawTriangle3D(p, s, r, c)
		rl.DrawTriangle3D(p, q, r, c)
		rl.DrawTriangle3D(p, r, s, c)
	}
}

func fade(c rl.Color, share float64) rl.Color {
	c.A = uint8(math.Round(float64(c.A) * math.Max(0, math.Min(1, share))))
	return c
}

func vec(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
