package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The starter weapons' own effects (#341): drawn from what the server
// told of a shot or a spot, the same in every game. They keep to the
// player's colours, cream and warm gold, never the enemies' orange or red.

var (
	fxCream    = rl.NewColor(0xFF, 0xF4, 0xDC, 255) // #FFF4DC
	fxGold     = rl.NewColor(0xE6, 0xB8, 0x4C, 255) // #E6B84C
	fxGoldPale = rl.NewColor(0xF6, 0xD9, 0x8A, 255) // #F6D98A
)

// withAlpha gives a colour at a share of its opacity.
func withAlpha(c rl.Color, share float64) rl.Color {
	c.A = uint8(float64(c.A) * math.Max(0, math.Min(1, share)))
	return c
}

// along gives a point d blocks along a direction from a point.
func along(from rl.Vector3, dir [3]float64, d float64) rl.Vector3 {
	return rl.NewVector3(from.X+float32(dir[0]*d), from.Y+float32(dir[1]*d), from.Z+float32(dir[2]*d))
}

// The arrow's trail, in blocks: how long it is, and how far apart its
// motes are. A fully drawn arrow's is longer and brighter.
const (
	trailLong     = 2.2
	trailLongFull = 3.2
	trailStep     = 0.22
)

// drawFletching draws an arrow's cream feathers at its back, and the soft
// cream and gold trail behind it (#341).
func drawFletching(s shotLook, back rl.Vector3) {
	// Two small feathers, crossed, just in front of the back.
	side := [3]float64{-s.dir[2], 0, s.dir[0]}
	if l := math.Hypot(side[0], side[2]); l > 1e-6 {
		side[0], side[2] = side[0]/l, side[2]/l
	} else {
		side = [3]float64{1, 0, 0}
	}
	mid := along(back, s.dir, 0.12)
	for _, d := range [][3]float64{side, {0, 1, 0}} {
		a, b := along(mid, d, 0.11), along(mid, d, -0.11)
		rl.DrawCylinderEx(a, b, 0.025, 0.025, 4, fxCream)
	}
	long, bright := trailLong, 0.55
	if s.full {
		long, bright = trailLongFull, 0.85
	}
	long = math.Min(long, math.Max(0, s.gone-1.1))
	for d := trailStep; d <= long; d += trailStep {
		fade := 1 - d/(long+trailStep)
		c := fxCream
		if int(d/trailStep)%2 == 1 {
			c = fxGoldPale
		}
		rl.DrawSphere(along(back, s.dir, -d), float32(0.05+0.04*fade), withAlpha(c, bright*fade))
	}
}

// hash01 gives a number from 0 to 1 from a spot and a count: the same in
// every game.
func hash01(id, n, salt int) float64 {
	h := uint32(id)*2654435761 ^ uint32(n)*2246822519 ^ uint32(salt)*3266489917
	h ^= h >> 15
	h *= 2246822519
	h ^= h >> 13
	return float64(h%10000) / 10000
}

// How Rain of Arrows rains (#341): an arrow every rainEvery seconds,
// falling rainFall seconds from rainHigh blocks up, then a puff where it
// lands for rainPuff seconds. Arrows stop falling rainFall before the
// circle ends, so the last ones land in it.
const (
	rainEvery = 0.07
	rainFall  = 0.3
	rainHigh  = 7.0
	rainPuff  = 0.4
)

// drawRain draws Rain of Arrows on its gold circle: arrows streaking down
// at a slant into it, each with a small cream and gold puff where it
// lands. It reads apart from Burning Ground's flames: arrows from above,
// not fire from below.
func drawRain(s spotLook) {
	ground := rl.NewVector3(float32(s.at[0]), float32(s.at[1]+spotLift), float32(s.at[2]))
	last := int(math.Max(0, s.life-rainFall) / rainEvery)
	first := int(math.Max(0, s.age-rainFall-rainPuff) / rainEvery)
	slant := [3]float64{0.35, -1, 0.2} // they come down from the sky at a slant
	l := math.Sqrt(slant[0]*slant[0] + slant[1]*slant[1] + slant[2]*slant[2])
	for i := range slant {
		slant[i] /= l
	}
	for n := first; n <= last; n++ {
		start := float64(n) * rainEvery
		t := s.age - start
		if t < 0 {
			break
		}
		r := s.radius * 0.9 * math.Sqrt(hash01(s.id, n, 1))
		a := 2 * math.Pi * hash01(s.id, n, 2)
		land := rl.NewVector3(ground.X+float32(r*math.Cos(a)), ground.Y, ground.Z+float32(r*math.Sin(a)))
		if t < rainFall {
			// Falling: the tip comes down the slant to the ground.
			left := (1 - t/rainFall) * rainHigh / -slant[1]
			tip := along(land, slant, -left)
			tail := along(tip, slant, -1.0)
			rl.DrawCylinderEx(tail, tip, 0.045, 0.045, 5, arrowWood)
			rl.DrawSphere(tip, 0.07, arrowTip)
			rl.DrawSphere(along(tail, slant, -0.25), 0.06, withAlpha(fxCream, 0.6))
			continue
		}
		p := (t - rainFall) / rainPuff
		if p >= 1 {
			continue
		}
		// Landed: the arrow stands in the ground a moment, and a soft
		// puff of cream and gold rises and fades round it.
		stuck := along(land, slant, -0.5)
		rl.DrawCylinderEx(stuck, along(land, slant, 0.1), 0.04, 0.04, 5, withAlpha(arrowWood, 1-p))
		puff := float32(0.22 + 0.5*p)
		rl.DrawSphere(rl.NewVector3(land.X, land.Y+0.1+puff*0.3, land.Z), puff, withAlpha(fxCream, 0.7*(1-p)))
		for k := range 4 {
			ka := a + float64(k)*1.6
			rl.DrawSphere(rl.NewVector3(land.X+float32(math.Cos(ka)*0.55*p), land.Y+float32(0.2+0.7*p), land.Z+float32(math.Sin(ka)*0.55*p)),
				0.09, withAlpha(fxGold, 0.9*(1-p)))
		}
	}
}

// How thick the drawn string is, in blocks.
const (
	stringThird = 0.025
	stringFirst = 0.008
)

// drawString draws a bow's string pulled back from its two ends to the
// hand that draws it (#341), in cream, width blocks thick: thinner in
// first person, where it is close to the eye.
func drawString(width float32, top, bottom, hand [3]float64, ok bool) {
	if !ok {
		return
	}
	r := width / 2
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	rl.DrawCylinderEx(v(top), v(hand), r, r, 4, fxCream)
	rl.DrawCylinderEx(v(bottom), v(hand), r, r, 4, fxCream)
}
