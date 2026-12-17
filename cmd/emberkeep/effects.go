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

// feel starts the feel of a hit: the player's own, or a creature's on the
// player. With reduced motion on the body does not hold and the view does
// not shake; with Screen shake off the body holds and the view does not
// shake.
func (g *game) feel(k impact.Kind) {
	switch {
	case g.settings.ReducedMotion:
	case !g.shakes():
		g.impact.Hold(k)
	default:
		g.impact.Kick(k)
	}
}

// shakes reports whether the view may shake: Screen shake is on and
// reduced motion is off.
func (g *game) shakes() bool { return !g.settings.NoShake && !g.settings.ReducedMotion }

// glow starts the flash of light of a kind of hit at a place, in blocks.
// Reduced motion keeps it: it is light, not motion. How many shine at
// once is the effects quality's (impact.SetQuality).
func (g *game) glow(k impact.Kind, at [3]float64) { g.glows.Light(k, at) }

// middle gives the middle of a shape on the ground, at its height.
func middle(s *impact.Shape) [3]float64 {
	var m [3]float64
	if s == nil || len(s.Squares) == 0 {
		return m
	}
	for _, q := range s.Squares {
		m[0] += float64(q[0])
		m[1] += float64(q[1])
		m[2] += float64(q[2])
	}
	n := float64(len(s.Squares))
	half := float64(s.Side) / 2
	return [3]float64{m[0]/n + half, m[1] / n, m[2]/n + half}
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
