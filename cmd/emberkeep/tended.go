package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// The tended grass round a hearth (#570, docs/meadow.md "The home beside
// it"): mown short and a lighter green, so that home does not look like the
// wild land. It is only drawn. No block changes, here or in a saved world.

// The look, for Design to tune, in blocks. The green is in the block shader.
const (
	tendedMost  = 4  // hearths whose grass is drawn tended at once
	tendedReach = 26 // from a hearth to where the green has faded out
	tendedFade  = 10 // over how many blocks it fades
	tendedMown  = 21 // from a hearth to where the grass is long again
)

// tendedGreens are the blades of mown grass.
var tendedGreens = [4]rl.Color{rgb(122, 190, 88), rgb(106, 174, 78), rgb(138, 202, 98), rgb(116, 184, 84)}

// tended says whether a column's grass is mown.
func (s *scene) tended(x, z int) bool { return mown(s.hearths, x, z) }

func mown(hearths [][2]float64, x, z int) bool {
	return slices.ContainsFunc(hearths, func(h [2]float64) bool {
		return math.Hypot(float64(x)+0.5-h[0], float64(z)+0.5-h[1]) < tendedMown
	})
}

// mow gives what is left of a meadow's cover on mown grass: no long grass,
// no molehill and no toadstool. The flowers stay.
func mow(k meadowKind) meadowKind {
	switch k {
	case meadowTuft, meadowLong:
		return meadowShort
	case meadowMolehill, meadowToadstool:
		return meadowNone
	}
	return k
}

// neat says whether a prop may stand on mown grass: only a flower.
func neat(p prop) bool {
	return p != nil && slices.ContainsFunc(flowers, func(f prop) bool { return &f[0] == &p[0] })
}

// tend tells the block shader the hearths nearest to the camera.
func (s *scene) tend(x, z float64) {
	three := tendedNear(s.hearths, x, z)
	rl.SetShaderValueV(s.material.Shader, s.tendedLoc[0], three, rl.ShaderUniformVec3, tendedMost)
	first, _ := detail.Named("ground.turf")
	last, _ := detail.Named("ground.turf_dry")
	rl.SetShaderValue(s.material.Shader, s.tendedLoc[1], []float32{float32(first), float32(last)}, rl.ShaderUniformVec2)
}

// tendedNear lists the hearths nearest to a place as the shader reads them:
// where each is, and 1 for one that is there.
func tendedNear(hearths [][2]float64, x, z float64) []float32 {
	near := slices.Clone(hearths)
	away := func(h [2]float64) float64 { return math.Hypot(h[0]-x, h[1]-z) }
	slices.SortFunc(near, func(a, b [2]float64) int {
		if away(a) < away(b) {
			return -1
		}
		return 1
	})
	out := make([]float32, 3*tendedMost)
	for i, h := range near[:min(len(near), tendedMost)] {
		copy(out[3*i:], []float32{float32(h[0]), float32(h[1]), 1})
	}
	return out
}
