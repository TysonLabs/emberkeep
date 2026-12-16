package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How the player's own hits look and feel. The effects themselves are in
// cmd/internal/impact, which the playground shares, so what it previews is
// what the game plays. See issues #87, #88 and #131, and "Combat impact"
// in docs/ui.md.

// feel starts the feel of the player's own hit, unless reduced motion is
// on: then the body does not hold and the view does not shake.
func (g *game) feel(k impact.Kind) {
	if g.settings.ReducedMotion {
		return
	}
	g.impact.Kick(k)
}

// throw throws up what a hit of a kind throws, over the shape it covers,
// in the colours of the ground under it.
func (g *game) throw(k impact.Kind, shape *impact.Shape) {
	if shape == nil {
		return
	}
	g.thrown.Throw(k, shape, g.eye, func(q [3]float32) rl.Color {
		x := int(math.Floor(float64(q[0] + shape.Side/2)))
		z := int(math.Floor(float64(q[2] + shape.Side/2)))
		return atlas.Average(g.valley.At(x, int(q[1])-1, z).Tile(world.FaceTop))
	})
}
