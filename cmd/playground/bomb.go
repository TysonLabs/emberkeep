package main

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Acorn Slinger's giant acorn, as the reel shows it: carried through
// his clip, thrown, lying with its fuse burning, and the burst. It is a
// trial of the look: the game does not have it yet.
type bomb struct {
	cubes []bombCube
	bits  []bombBit
	burst float64    // seconds since it burst, or less than 0
	log   []bombCube // the bazooka (bazooka.go)
}

type bombCube struct {
	at  rl.Vector3
	ink rl.Color
}

type bombBit struct {
	at, v      [3]float64
	size, life float64
	ink        rl.Color
	floats     bool
}

const (
	bombVoxel  = 1.0 / 32
	bombWide   = 12.0 // half its width, in voxels
	bombFar    = 6.0  // blocks it is thrown
	bombFlight = 0.95 // seconds
	bombFuse   = 0.45 // seconds it lies there, as his clip waits for it
	bombLow    = 0.36 // its middle above the ground as it lies
)

// carried says where the giant acorn is in his clip: how far from the
// middle between his paws, and how big.
var carried = []struct{ ms, ahead, up, size float64 }{
	{440, -0.25, -0.05, 0}, {560, -0.15, 0, 0.35}, {680, 0.05, 0.05, 1.12}, {760, 0.08, 0.04, 1},
	{820, 0.08, 0.06, 1}, {930, 0.3, 0.3, 1}, {1040, 0, 0.66, 1}, {1540, -0.08, 0.6, 1}, {1650, 0.12, 0.35, 1},
}

func newBomb() *bomb {
	b := &bomb{burst: -1}
	r := rand.New(rand.NewPCG(4, 2))
	in := func(x, y, z float64) int { // 0 is air, 1 the nut, 2 the cap, 3 the stem, 4 the fuse's end
		d := math.Hypot(x, z)
		switch {
		case y >= 17:
			if y < 21 && d < 0.8 {
				return 4
			}
			return 0
		case y >= 12:
			if math.Hypot(x-(y-12)*0.3, z) < 2.2 {
				return 3
			}
			return 0
		case y >= 3:
			if d < 13.2*math.Sqrt(math.Max(0, 1-math.Pow((y-2)/11, 2))) {
				return 2
			}
			return 0
		}
		// The nut: round, and drawn out to a point.
		q := -(y - 3) / 18
		if q <= 1 && d < bombWide*math.Pow(math.Max(0, 1-q*q), 0.62) || y > -18 && d < 1.3 && y < 0 {
			return 1
		}
		return 0
	}
	for y := -18.0; y < 21; y++ {
		for x := -14.0; x <= 14; x++ {
			for z := -14.0; z <= 14; z++ {
				k := in(x, y, z)
				if k == 0 || in(x+1, y, z) > 0 && in(x-1, y, z) > 0 && in(x, y+1, z) > 0 && in(x, y-1, z) > 0 && in(x, y, z+1) > 0 && in(x, y, z-1) > 0 {
					continue
				}
				c := [...][3]float64{1: {186, 112, 42}, 2: {96, 60, 34}, 3: {74, 46, 28}, 4: {214, 190, 140}}[k]
				m := 0.93 + 0.1*r.Float64()
				turn := math.Atan2(z, x)
				if k == 2 { // the cap's scales
					if (int(math.Floor(turn*13/math.Pi))+int(y)/2)%2 == 0 {
						m *= 1.3
					}
				} else if k == 1 {
					m *= 0.86 + 0.2*(y+18)/21
					if math.Cos(turn-0.7) > 0.8 && y > -9 && y < 0 {
						m *= 1.22 // it shines
					}
				}
				m *= 0.9 + 0.1*x/14 + 0.08*z/14
				ink := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v*m))) }
				b.cubes = append(b.cubes, bombCube{rl.NewVector3(float32(x*bombVoxel), float32(y*bombVoxel), float32(z*bombVoxel)), rl.NewColor(ink(c[0]), ink(c[1]), ink(c[2]), 255)})
			}
		}
	}
	return b
}

// draw shows the giant acorn a time in seconds into his clip. mid is the
// middle between his paws; he stands at (x, z) and faces yaw.
func (b *bomb) draw(at float64, mid [3]float64, x, z, yaw, dt float64) {
	cos, sin := math.Cos(yaw), math.Sin(yaw)
	release := carried[len(carried)-1].ms / 1000
	lands, bursts := release+bombFlight, release+bombFlight+bombFuse
	from := [3]float64{x + 1.0*cos, 1.75, z + 1.0*sin}
	to := [3]float64{x + bombFar*cos, bombLow, z + bombFar*sin}
	switch ms := at * 1000; {
	case ms < carried[0].ms:
		b.burst = -1
	case at < release:
		i := 1
		for carried[i].ms < ms {
			i++
		}
		p, q := carried[i-1], carried[i]
		s := (ms - p.ms) / (q.ms - p.ms)
		mix := func(a, b float64) float64 { return a + (b-a)*s }
		ahead := mix(p.ahead, q.ahead)
		place := [3]float64{mid[0] + ahead*cos, mid[1] + mix(p.up, q.up), mid[2] + ahead*sin}
		b.one(place, yaw, 0, mix(p.size, q.size), mix(p.size, q.size))
	case at < lands:
		s := (at - release) / bombFlight
		var p [3]float64
		for i := range p {
			p[i] = from[i] + (to[i]-from[i])*s
		}
		p[1] += 4 * 1.7 * s * (1 - s)
		b.one(p, yaw, -s*2*math.Pi, 1, 1)
		b.sparks(p, 2, dt)
	case at < bursts:
		s := (at - lands) / bombFuse
		p := to
		p[1] += math.Abs(math.Sin(s*math.Pi*2)) * 0.14 * (1 - s)
		swell := 1 + 0.05*math.Sin(s*s*40) + 0.22*s*s
		b.one(p, yaw, 0, swell*(1+0.12*math.Exp(-s*9)), swell*(1-0.2*math.Exp(-s*9)))
		p[1] += 0.62 * swell
		b.sparks(p, 5, dt)
	default:
		if b.burst < 0 {
			b.burst = 0
			b.bang(to)
		}
		b.burst += dt
		if s := b.burst / 0.16; s < 1 {
			rl.DrawSphere(rl.NewVector3(float32(to[0]), 0.4, float32(to[2])), float32(0.5+1.5*s), rl.NewColor(255, 236, 170, uint8(230*(1-s))))
		}
		if s := b.burst / 0.4; s < 1 {
			r := float32(3 * math.Sqrt(s))
			rl.DrawCylinderEx(rl.NewVector3(float32(to[0]), 0.02, float32(to[2])), rl.NewVector3(float32(to[0]), 0.05, float32(to[2])), r, r, 40, rl.NewColor(232, 150, 60, uint8(120*(1-s))))
		}
	}
	b.fly(dt)
}

// fly moves and draws the loose bits.
func (b *bomb) fly(dt float64) {
	keep := b.bits[:0]
	for _, q := range b.bits {
		if q.life -= dt; q.life <= 0 {
			continue
		}
		for i := range q.at {
			q.at[i] += q.v[i] * dt
		}
		if q.floats {
			slow := math.Exp(-3 * dt)
			q.v[0], q.v[1], q.v[2] = q.v[0]*slow, q.v[1]*slow, q.v[2]*slow
		} else if q.v[1] -= 14 * dt; q.at[1] < q.size/2 && q.v[1] < 0 {
			q.at[1], q.v[0], q.v[1], q.v[2] = q.size/2, q.v[0]*0.6, -q.v[1]*0.4, q.v[2]*0.6
		}
		e := float32(q.size * math.Min(1, q.life*4))
		rl.DrawCube(rl.NewVector3(float32(q.at[0]), float32(q.at[1]), float32(q.at[2])), e, e, e, q.ink)
		keep = append(keep, q)
	}
	b.bits = keep
}

// one draws the acorn's cubes: wide and tall are its size.
func (b *bomb) one(at [3]float64, yaw, tumble, wide, tall float64) {
	if wide <= 0 {
		return
	}
	rl.PushMatrix()
	rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
	rl.Rotatef(float32(-yaw*180/math.Pi), 0, 1, 0)
	rl.Rotatef(float32(tumble*180/math.Pi), 0, 0, 1)
	rl.Scalef(float32(wide), float32(tall), float32(wide))
	for _, c := range b.cubes {
		rl.DrawCube(c.at, bombVoxel, bombVoxel, bombVoxel, c.ink)
	}
	rl.PopMatrix()
}

func (b *bomb) sparks(at [3]float64, n int, dt float64) {
	if dt <= 0 {
		return
	}
	for range n {
		b.bits = append(b.bits, bombBit{at, [3]float64{rand.NormFloat64() * 0.9, 1 + 1.6*rand.Float64(), rand.NormFloat64() * 0.9}, 0.05, 0.12 + 0.2*rand.Float64(), rl.NewColor(255, uint8(180+rand.IntN(70)), 90, 255), false})
	}
}

// bang throws out shell, small acorns and dust.
func (b *bomb) bang(at [3]float64) {
	for i := range 120 {
		w, v := rand.Float64()*2*math.Pi, 2+5*rand.Float64()
		q := bombBit{at, [3]float64{v * math.Cos(w), 2 + 5*rand.Float64(), v * math.Sin(w)}, 0.06 + 0.1*rand.Float64(), 0.6 + 0.7*rand.Float64(), rl.NewColor(206, 128, 46, 255), false}
		if i%3 == 0 {
			q.ink = rl.NewColor(96, 60, 34, 255)
		}
		b.bits = append(b.bits, q)
	}
	for i := range 44 {
		w := float64(i) * 2 * math.Pi / 44
		b.bits = append(b.bits, bombBit{[3]float64{at[0], 0.2, at[2]}, [3]float64{9 * math.Cos(w), 0.5 + rand.Float64(), 9 * math.Sin(w)}, 0.28 + 0.2*rand.Float64(), 0.5 + 0.3*rand.Float64(), rl.NewColor(226, 206, 170, 255), true})
	}
}
