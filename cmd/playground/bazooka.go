package main

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Acorn Slinger's bazooka, as the reel shows it: a hollow log and a
// rocket of an acorn. It is a trial of the look, as the giant acorn is.
const (
	bazookaScene = "bazooka"
	bazookaFires = 1.64 // seconds into his clip
	bazookaSpeed = 30.0 // blocks a second
	bazookaFar   = 16.0 // blocks it flies here
)

// logAt says where the log is in his clip: how far ahead of his feet and
// above them its middle is, how far it is tipped up, in degrees, and how big.
var logAt = []struct{ ms, ahead, up, tip, size float64 }{
	{150, -0.7, 0.7, 60, 0}, {230, -0.4, 1.5, 120, 0.9}, {340, 0.78, 0.7, 90, 1}, {390, 0.78, 0.76, 90, 1}, {440, 0.78, 0.7, 90, 1},
	{820, 0.78, 0.7, 90, 1}, {920, 0.6, 1.35, 50, 1}, {1020, 0.15, 1.72, 6, 1}, {1140, 0.15, 1.24, 0, 1}, {1640, 0.15, 1.24, 0, 1},
	{1700, 0, 1.5, 14, 1}, {1800, 0.1, 1.5, 40, 1}, {2010, 0.5, 0.5, 14, 1}, {2100, 0.62, 0.26, 0, 1}, {2700, 0.62, 0.26, 0, 1}, {2860, 0.62, 0.2, 0, 0},
}

// newLog makes the log's cubes: hollow, its bark rough, a pale ring at each
// end, two bands of vine and a leaf for a sight.
func newLog() []bombCube {
	r := rand.New(rand.NewPCG(7, 7))
	var out []bombCube
	const half, wide = 25, 7.4
	for x := -half; x <= half; x++ {
		for y := -10; y <= 12; y++ {
			for z := -9; z <= 9; z++ {
				d := math.Hypot(float64(y), float64(z))
				edge := wide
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
				m := 0.9 + 0.2*r.Float64() + 0.012*float64(y)
				ink := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v*m))) }
				out = append(out, bombCube{rl.NewVector3(float32(x)*bombVoxel, float32(y)*bombVoxel, float32(z)*bombVoxel), rl.NewColor(ink(c[0]), ink(c[1]), ink(c[2]), 255)})
			}
		}
	}
	return out
}

func cubesAt(cubes []bombCube, at [3]float64, yaw, tip, size float64) {
	rl.PushMatrix()
	rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
	rl.Rotatef(float32(-yaw*180/math.Pi), 0, 1, 0)
	rl.Rotatef(float32(tip), 0, 0, 1)
	rl.Scalef(float32(size), float32(size), float32(size))
	for _, c := range cubes {
		rl.DrawCube(c.at, bombVoxel, bombVoxel, bombVoxel, c.ink)
	}
	rl.PopMatrix()
}

// bazooka shows the log and its rocket a time in seconds into his clip. He
// stands at (x, z), moved shift by his clip and raised by up, and faces yaw;
// paw is where his right hand is.
func (b *bomb) bazooka(at float64, paw [3]float64, x, z, yaw, shift, up, dt float64) {
	if b.log == nil {
		b.log = newLog()
	}
	cos, sin := math.Cos(yaw), math.Sin(yaw)
	ahead := func(a, y float64) [3]float64 { return [3]float64{x + a*cos, y, z + a*sin} }
	ms := at * 1000
	if ms < 0 {
		b.burst = -1
	}
	if last := len(logAt) - 1; ms >= logAt[0].ms && ms < logAt[last].ms {
		i := 1
		for logAt[i].ms <= ms {
			i++
		}
		p, q := logAt[i-1], logAt[i]
		s := (ms - p.ms) / (q.ms - p.ms)
		mix := func(a, b float64) float64 { return a + (b-a)*s }
		if ms < 1640 {
			up = 0
		}
		m := ahead(mix(p.ahead, q.ahead)+shift, mix(p.up, q.up)+math.Max(0, up)*0.6)
		cubesAt(b.log, m, yaw, mix(p.tip, q.tip), 0.86*mix(p.size, q.size))
		if ms > 1900 && ms < 2600 && dt > 0 && rand.Float64() < 20*dt { // it smokes
			b.puff([3]float64{m[0] + 0.8*cos, m[1] + 0.1, m[2] + 0.8*sin}, [3]float64{0, 0.7, 0}, 0.12)
		}
	}
	if ms > 430 && ms < 660 { // the acorn in his paw, and into the log
		b.one([3]float64{paw[0], paw[1] + 0.05, paw[2]}, yaw, 0, 0.42, 0.42)
	}
	mouth := ahead(0.9, 1.32)
	switch fly := at - bazookaFires; {
	case fly < 0:
		return
	case fly*bazookaSpeed < bazookaFar:
		if b.burst < 0 { // the blast at both its ends
			b.burst = 0
			for range 26 {
				w, v := rand.Float64()*2*math.Pi, 1+3*rand.Float64()
				b.puff(mouth, [3]float64{v*math.Cos(w) + 4*cos, v * 0.5, v*math.Sin(w) + 4*sin}, 0.09+0.13*rand.Float64())
				b.puff(ahead(-0.6, 1.32), [3]float64{v*math.Cos(w)*0.6 - 7*cos, v * 0.4, v*math.Sin(w)*0.6 - 7*sin}, 0.09+0.13*rand.Float64())
			}
		}
		if fly < 0.07 {
			rl.DrawSphere(rl.NewVector3(float32(mouth[0]), float32(mouth[1]), float32(mouth[2])), float32(0.35+4*fly), rl.NewColor(255, 226, 140, 220))
		}
		a := 1.0 + fly*bazookaSpeed
		p := ahead(a, 1.32-0.6*fly*bazookaSpeed/bazookaFar)
		b.one(p, yaw+fly*0, math.Pi/2, 0.5, 0.62)
		for n := range 6 {
			back := a - 0.4 - float64(n)*0.16
			q := ahead(back, p[1])
			b.puff(q, [3]float64{0, 0.3 + 0.4*rand.Float64(), 0}, 0.07+0.09*rand.Float64())
			b.sparks(q, 1, dt)
		}
	case b.burst == 0:
		b.burst = dt
		b.bang(ahead(1+bazookaFar, 0.4))
	default:
		if b.burst += dt; b.burst < 0.18 {
			to := ahead(1+bazookaFar, 0.5)
			rl.DrawSphere(rl.NewVector3(float32(to[0]), 0.5, float32(to[2])), float32(0.5+7*b.burst), rl.NewColor(255, 236, 170, uint8(230*(1-b.burst/0.18))))
		}
	}
}

func (b *bomb) puff(at, v [3]float64, size float64) {
	g := uint8(196 + rand.IntN(50))
	b.bits = append(b.bits, bombBit{at, v, size, 0.35 + 0.5*rand.Float64(), rl.NewColor(g, g-6, g-18, 255), true})
}
