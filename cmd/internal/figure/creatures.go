package figure

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// A creature is drawn as a character is: a sculpted part on each bone of
// its skeleton. Only the skeleton and the sculpting are its own.

// houndParts sculpts the cinderhound: the part for each bone that has one.
// A part's joint is where its bone turns.
func houndParts() map[int]*grid {
	ash, pale, dark := rgb(62, 58, 60), rgb(92, 86, 84), rgb(40, 36, 40)
	ember, tooth := glow(255, 138, 36), smooth(rgb(226, 218, 196))

	// The trunk: a deep chest, a lean waist, and a ridge of ember along
	// the spine where the fire shows through.
	body := newGrid(34, 11, 9, 17, 5, 4.5)
	body.box(0, 3, 1, 15, 8, 7, ash)    // the haunches and the waist
	body.box(4, 2, 2, 13, 2, 6, dark)   // the tucked belly
	body.box(14, 1, 0, 33, 9, 8, ash)   // the chest
	body.box(16, 0, 2, 30, 0, 6, dark)  // its keel
	body.box(26, 9, 1, 33, 10, 7, pale) // the hackles over the shoulders
	body.box(0, 8, 2, 3, 8, 6, pale)
	for x := 3; x <= 30; x += 3 {
		body.set(x, 9, 4, ember)
	}
	for x := 16; x <= 30; x += 5 { // cracks down the flanks
		body.box(x, 4, 0, x, 6, 0, ember)
		body.box(x, 4, 8, x, 6, 8, ember)
	}

	// The head, from the neck: a long skull, a snout, and pricked ears.
	head := newGrid(13, 10, 7, 1, 4, 3.5)
	head.box(0, 1, 1, 3, 6, 5, ash)   // the neck
	head.box(2, 2, 0, 8, 7, 6, ash)   // the skull
	head.box(8, 3, 1, 12, 5, 5, pale) // the snout
	head.set(12, 5, 3, dark)          // the nose
	head.box(3, 8, 0, 4, 9, 1, ash)   // the ears
	head.box(3, 8, 5, 4, 9, 6, ash)
	head.set(7, 6, 0, ember) // the eyes
	head.set(7, 6, 6, ember)
	for x := 9; x <= 11; x += 2 { // the upper teeth
		head.set(x, 2, 1, tooth)
		head.set(x, 2, 5, tooth)
	}

	jaw := newGrid(9, 3, 5, 0, 2, 2.5)
	jaw.box(0, 1, 0, 8, 1, 4, dark)
	jaw.box(0, 0, 1, 6, 0, 3, dark)
	jaw.set(8, 2, 1, tooth)
	jaw.set(8, 2, 3, tooth)
	jaw.set(5, 2, 0, tooth)
	jaw.set(5, 2, 4, tooth)
	jaw.box(1, 2, 1, 4, 2, 3, ember) // the fire in its throat

	tail := newGrid(8, 3, 3, 8, 1.5, 1.5)
	tail.box(0, 0, 0, 7, 2, 2, ash)
	tip := newGrid(8, 2, 2, 8, 1, 1)
	tip.box(2, 0, 0, 7, 1, 1, ash)
	tip.box(0, 0, 0, 1, 1, 1, ember) // the tip burns

	// A leg hangs from its joint. The fore legs are straight and strong;
	// the hind legs have a heavier thigh.
	upper := func(hind bool) *grid {
		g := newGrid(6, 11, 4, 3, 9.5, 2)
		g.box(1, 0, 0, 4, 10, 3, ash)
		if hind {
			g.box(0, 5, 0, 5, 10, 3, ash)
		}
		g.box(2, 3, 3, 3, 6, 3, ember) // a crack on the outside
		return g
	}
	lower := func() *grid {
		g := newGrid(6, 11, 4, 2, 9.5, 2)
		g.box(0, 2, 0, 3, 10, 3, pale)
		g.box(0, 0, 0, 5, 1, 3, dark) // the paw
		g.set(5, 0, 0, tooth)         // its claws
		g.set(5, 0, 3, tooth)
		return g
	}
	fine := func(g *grid) *grid { return g.finer().soften() }
	fu, fl, hu, hl := fine(upper(false)), fine(lower()), fine(upper(true)), fine(lower())
	return map[int]*grid{
		creature.HoundBody: fine(body), creature.HoundHead: fine(head), creature.HoundJaw: fine(jaw),
		creature.HoundTail: fine(tail), creature.HoundTailTip: fine(tip),
		creature.HoundForeUpperR: fu, creature.HoundForeLowerR: fl,
		creature.HoundForeUpperL: fu.mirror(), creature.HoundForeLowerL: fl.mirror(),
		creature.HoundHindUpperR: hu, creature.HoundHindLowerR: hl,
		creature.HoundHindUpperL: hu.mirror(), creature.HoundHindLowerL: hl.mirror(),
	}
}

// sproutParts sculpts the sproutling: a round green bulb with a face, a
// sprout of two leaves on top, and two stubby feet.
//
// STAND-IN. These are the design's stand-in parts for the sparring review
// (design/animation/creatures/src/emb17_renderer.patch), kept as they are
// so the game matches the approved sheets. They are replaced when the
// real model is made.
func sproutParts() map[int]*grid {
	leaf, leafDark := rgb(104, 160, 62), rgb(70, 120, 44)
	stem := rgb(118, 92, 58)
	cream, dark := rgb(226, 214, 170), rgb(40, 34, 30)

	// The bulb, round, darker below.
	body := newGrid(18, 22, 18, 9, 6, 9)
	for x := 0; x < 18; x++ {
		for y := 0; y < 16; y++ {
			for z := 0; z < 18; z++ {
				dx, dy, dz := (float64(x)-8.5)/8.5, (float64(y)-7.5)/7.5, (float64(z)-8.5)/8.5
				if dx*dx+dy*dy+dz*dz <= 1 {
					c := leaf
					if y < 4 {
						c = leafDark
					}
					body.set(x, y, z, c)
				}
			}
		}
	}
	// The face, on the front.
	body.box(15, 8, 4, 16, 10, 5, cream)
	body.box(15, 8, 12, 16, 10, 13, cream)
	body.set(16, 9, 5, dark)
	body.set(16, 9, 12, dark)
	body.box(16, 6, 8, 16, 6, 9, dark)

	sprout := newGrid(12, 10, 12, 6, 0, 6)
	sprout.box(5, 0, 5, 6, 4, 6, stem)
	sprout.box(0, 4, 5, 5, 5, 6, leaf)      // the leaf behind
	sprout.box(7, 5, 5, 11, 6, 6, leafDark) // the leaf in front

	foot := newGrid(5, 3, 4, 2, 2, 2)
	foot.box(0, 0, 0, 4, 2, 3, stem)
	return map[int]*grid{
		creature.SproutBody: body, creature.SproutSprout: sprout,
		creature.SproutFootR: foot, creature.SproutFootL: foot.mirror(),
	}
}

// sculpted gives the parts of a built-in creature.
var sculpted = map[*creature.Kind]func() map[int]*grid{
	creature.Cinderhound: houndParts,
	creature.Sproutling:  sproutParts, // a stand-in
}

// newCreature makes a creature's model from its kind and its parts. With
// upload set the parts are put on the graphics card, which needs the
// window open.
func newCreature(k *creature.Kind, parts map[int]*grid, upload bool) Model {
	m := Model{Name: k.Name, Note: k.Note, Rig: k.Rig, Kind: k}
	if upload {
		v := &voxParts{bones: make([]rl.Mesh, len(k.Rig.Bones))}
		for bone := range k.Rig.Bones {
			if g := parts[bone]; g != nil {
				v.bones[bone] = g.mesh()
				v.order = append(v.order, bone)
			}
		}
		m.vox = v
	}
	return m
}

// LoadCreatures puts the built-in creatures on the graphics card. The
// window must be open. Unload frees them, as it does characters.
func LoadCreatures() []Model {
	if !ready {
		setUp()
		ready = true
	}
	var out []Model
	for _, k := range creature.Kinds {
		out = append(out, newCreature(k, sculpted[k](), true))
	}
	return out
}
