package creature

import "github.com/TysonLabs/emberkeep/internal/rig"

// The bones of the sproutling, in the order of its rig.
const (
	SproutRoot = iota
	SproutBody
	SproutSprout
	SproutFootR
	SproutFootL
	SproutBones
)

// Sproutling is a small hopping plant: a round green bulb with a sprout on
// top and two stubby feet. It attacks with the Seedling Hop.
//
// STAND-IN. This is the design's stand-in for the sparring review
// (design/animation/creatures/src/emb17_renderer.patch), not a finished
// creature: its bones and sizes are the stand-in's, and they change when
// the real model is made.
var Sproutling = func() *Kind {
	const v = 1.0 / 16
	b := func(name string, parent int, x, y, z float64) rig.Bone {
		return rig.Bone{Name: name, Parent: parent, At: [3]float64{x, y, z}}
	}
	r, err := rig.New([]rig.Bone{
		SproutRoot:   b("root", -1, 0, 0, 0),
		SproutBody:   b("body", SproutRoot, 0, 0, 0),
		SproutSprout: b("sprout", SproutBody, -1*v, 8.5*v, 0),
		SproutFootR:  b("foot_r", SproutBody, 0, -6.5*v, 4*v),
		SproutFootL:  b("foot_l", SproutBody, 0, -6.5*v, -4*v),
	})
	if err != nil {
		panic("creature: the sproutling's rig is wrong: " + err.Error()) // a mistake in this file
	}
	k := &Kind{
		Name: "Sproutling", Note: "a small hopping plant (stand-in model)",
		Rig: r, Stand: 6.5 * v,
		Long: 1.2, Tall: 1.6, Wide: 1.1,
		Body: SproutBody, Head: -1, Jaw: -1,
		// It has no legs to stride with: it bobs along.
		Trot: 4, Stride: 0.8,
		Over: [2]float64{0, 1.9},
	}
	k.arm(SeedlingHop, sproutKeys())
	if err := k.Check(); err != nil {
		panic("creature: " + err.Error())
	}
	return k
}()
