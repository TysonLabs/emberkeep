package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Nothing shades what an effect draws, so a white spike or ball of one
// colour is a flat patch. These draw one in tones between two colours.

// toneBetween gives a colour some of the way from one to another.
func toneBetween(a, b rl.Color, share float64) rl.Color {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*share)) }
	return rl.NewColor(mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), mix(a.A, b.A))
}

// facetShade is how far each side of a spike is from its light colour to its
// dark one. No two sides that meet are alike.
var facetShade = [6]float64{0, 0.45, 1, 0.65, 0.9, 0.3}

// cutSpike draws a six-sided spike from a to b, as thick as given at each
// end, each side in a tone of its own.
func cutSpike(a, b rl.Vector3, thickA, thickB float32, light, dark rl.Color) {
	axis := rl.Vector3Normalize(rl.Vector3Subtract(b, a))
	beside := rl.NewVector3(1, 0, 0)
	if math.Abs(float64(axis.X)) > 0.8 {
		beside = rl.NewVector3(0, 0, 1)
	}
	u := rl.Vector3Normalize(rl.Vector3CrossProduct(axis, beside))
	v := rl.Vector3CrossProduct(axis, u)
	at := func(mid rl.Vector3, r float32, i int) rl.Vector3 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 3)
		return rl.Vector3Add(mid, rl.Vector3Add(rl.Vector3Scale(u, r*float32(cos)), rl.Vector3Scale(v, r*float32(sin))))
	}
	for i, share := range facetShade {
		quad(at(a, thickA, i), at(a, thickA, i+1), at(b, thickB, i+1), at(b, thickB, i), toneBetween(light, dark, share))
	}
}

// paleBall draws a ball that is dimmer at its foot.
func paleBall(at rl.Vector3, r float32, light, dark rl.Color) {
	rl.DrawSphereEx(at, r, 12, 16, dark)
	rl.DrawSphereEx(rl.NewVector3(at.X, at.Y+0.14*r, at.Z), 0.94*r, 12, 16, light)
}
