package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// What a keeper holds for the length of one skill, in place of the weapon
// or beside it: the Herb Satchel's teapot, cup and jar, and the War Drum's
// second beater (docs/storyboards). Nothing in the game refers to them yet.

// PropKind is one of the things held for one skill.
type PropKind int

const (
	NoProp       PropKind = iota
	TeapotProp            // Tea Time: between both hands
	TeacupProp            // Quick Sip: in the right hand, for the trowel
	StinkJarProp          // Stinky Cloud: in the right hand, for the trowel
	BeaterProp            // the War Drum's second beater, in the left hand
)

// Prop is a thing held for one skill.
type Prop struct {
	Kind PropKind
	of   *sculpture
	mesh rl.Mesh
}

// NewProp makes a prop. With upload it is put on the graphics card.
func NewProp(kind PropKind, upload bool) *Prop {
	p := &Prop{Kind: kind}
	switch kind {
	case TeapotProp:
		p.of = teapotSculpture()
	case TeacupProp:
		p.of = teacupSculpture()
	case StinkJarProp:
		p.of = stinkJarSculpture()
	case BeaterProp:
		p.of = beaterSculpture(GrownPlain)
	default:
		return nil
	}
	if upload {
		mesh := p.of.grid().mesh()
		p.mesh = mesh
	}
	return p
}

// HidesWeapon says the prop is held in place of what the right hand has.
func (p *Prop) HidesWeapon() bool { return p != nil && p.Kind != BeaterProp }

// at gives where a prop is, from the placed bones of a body or of a pair of
// first-person arms.
func (p *Prop) at(placed []rig.Mat) rig.Mat {
	right, left := placed[pose.BoneGripR], placed[pose.BoneGripL]
	switch p.Kind {
	case BeaterProp:
		return left.Then(held(MainHand, 0))
	case TeapotProp:
		// Level, between the fists, its spout ahead of whoever holds it.
		a, b := left.Origin(), right.Origin()
		yaw := math.Atan2(-(b[0] - a[0]), b[2]-a[2])
		return rig.Shift((a[0]+b[0])/2, (a[1]+b[1])/2, (a[2]+b[2])/2).
			Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: yaw}))
	}
	return right.Then(held(MainHand, 0))
}

func teapotSculpture() *sculpture {
	china, shade, leaf, gold := rgb(247, 238, 220), rgb(226, 212, 188), rgb(111, 184, 74), rgb(224, 180, 74)
	s := newSculpture()
	s.ballOf(0, 0, 0, 12.5, 10.5, 12.5, func(_, y, _ int) rl.Color {
		switch {
		case y >= -1 && y <= 1:
			return leaf
		case y < -6:
			return shade
		}
		return china
	})
	s.box(-6, -11, -6, 6, -9, 6, shade) // the foot
	s.box(-6, 9, -6, 6, 11, 6, gold)    // the lid
	s.box(-2, 12, -2, 2, 14, 2, gold)
	for i := range 9 { // the spout, up and ahead
		s.box(10+i, -4+i, -2, 13+i, i, 2, china)
	}
	s.box(-17, 4, -1, -11, 6, 1, gold) // the handle
	s.box(-19, -5, -1, -17, 5, 1, gold)
	s.box(-17, -7, -1, -11, -5, 1, gold)
	return s
}

// teacupSculpture is held by its handle: the grip is behind the cup.
func teacupSculpture() *sculpture {
	china, leaf, tea := rgb(247, 238, 220), rgb(111, 184, 74), rgb(185, 143, 82)
	s := newSculpture()
	for y := -4; y <= 5; y++ {
		r := 25 + float64(y+4)*1.4
		for x := -7; x <= 7; x++ {
			for z := -7; z <= 7; z++ {
				d := float64(x*x + z*z)
				switch {
				case d > r:
				case d > r-14 || y == -4:
					c := china
					if y == 2 {
						c = leaf
					}
					s.set(x+8, y, z, c)
				case y == 4:
					s.set(x+8, y, z, tea)
				}
			}
		}
	}
	s.box(0, -3, -1, 2, 3, 1, china)
	return s
}

func stinkJarSculpture() *sculpture {
	stink, glass, wood, label := rgb(169, 196, 85), rgb(223, 232, 207), rgb(138, 90, 50), rgb(243, 230, 200)
	s := newSculpture()
	s.ballOf(0, 6, 0, 8, 8, 8, func(_, y, _ int) rl.Color {
		if y < 8 {
			return stink
		}
		return glass
	})
	s.box(-4, 12, -4, 4, 15, 4, glass)
	s.box(-5, 16, -5, 5, 18, 5, wood)
	s.box(-3, 3, -9, 3, 8, -7, label)
	return s
}
