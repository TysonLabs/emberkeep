package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// What the Herb Satchel's skills stand on the ground (#468,
// docs/storyboards/herb-satchel.md): the teapot of Tea Time, the great
// flower of Big Bloom, and the weed that comes up to hug.

// GrowsKind is one of the things that stand.
type GrowsKind int

const (
	TeapotStands GrowsKind = iota
	TeapotFoot             // one of the Walking Teapot's
	Blossom                // the flower's head, from its middle, facing up and ahead
	Stalk                  // a block of its stalk with a leaf, from its foot
	SorryWeed              // the weed with its bow, from its middle
)

// Grows is a thing that stands where a skill put it.
type Grows struct {
	Kind GrowsKind
	of   *sculpture
	mesh rl.Mesh
}

// NewGrows makes one. With upload it is put on the graphics card.
func NewGrows(kind GrowsKind, upload bool) *Grows {
	g := &Grows{Kind: kind}
	switch kind {
	case TeapotStands:
		g.of = teapotSculpture()
	case TeapotFoot:
		g.of = teapotFootSculpture()
	case Blossom:
		g.of = blossomSculpture()
	case Stalk:
		g.of = stalkSculpture()
	case SorryWeed:
		g.of = weedSculpture(GrownGrand, SpringHerbs)
	default:
		return nil
	}
	if upload {
		mesh := g.of.grid().mesh()
		g.mesh = mesh
	}
	return g
}

// Tall gives how high above its own middle, and how far below, the thing
// goes, in blocks at its plain size.
func (g *Grows) Tall() (above, below float64) {
	lo, hi := boxOf(g.of.grid())
	return hi[1], -lo[1]
}

// Draw draws the thing at a place, turned by yaw and sized, inside a 3D
// view. sun is how much of the sun reaches it.
func (g *Grows) Draw(at [3]float64, yaw, size float64, sun float32) {
	if g == nil || !(size > 0) {
		return
	}
	rl.DrawRenderBatchActive()
	lightFigure(sun)
	part(g.mesh, rig.Shift(at[0], at[1], at[2]).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: yaw})).
		Then(rig.Scaled(size, size, size)))
}

// teapotFootSculpture is a small brass leg with a boot on it, from the top.
func teapotFootSculpture() *sculpture {
	gold, boot, sole := rgb(224, 180, 74), rgb(94, 66, 44), rgb(64, 44, 30)
	s := newSculpture()
	s.box(-1, -7, -1, 2, 0, 2, gold)
	s.box(-2, -11, -2, 6, -7, 3, boot)
	s.box(-2, -12, -2, 6, -11, 3, sole)
	return s
}

// blossomSculpture is a cream flower of eight petals in two rows, with a
// gold heart. It is a shallow bowl that looks up and a little ahead.
func blossomSculpture() *sculpture {
	cream, warm, shade := rgb(255, 244, 220), rgb(246, 226, 186), rgb(230, 206, 160)
	gold, deep := rgb(230, 184, 76), rgb(196, 146, 52)
	s := newSculpture()
	const reach = 24.0
	for x := -int(reach); x <= int(reach); x++ {
		for z := -int(reach); z <= int(reach); z++ {
			r, a := math.Hypot(float64(x), float64(z)), math.Atan2(float64(z), float64(x))
			petal := math.Abs(math.Cos(4 * a)) // eight round tips
			edge := reach * (0.66 + 0.34*math.Sqrt(petal))
			if r > edge {
				continue
			}
			up := int(r * r / 60) // the bowl
			c := cream
			switch {
			case petal < 0.22:
				c = shade // the line between two petals
			case r < 13:
				c = warm
			}
			for y := up - 2; y <= up; y++ {
				s.set(x, y, z, c)
			}
		}
	}
	s.ballOf(0, 2, 0, 8, 6, 8, func(x, y, z int) rl.Color {
		if (x+y+z)&1 == 0 {
			return gold
		}
		return deep
	})
	// Tipped to look ahead, so that whoever stands near sees its face.
	out := newSculpture()
	sin, cos := math.Sincos(35 * math.Pi / 180)
	for x := -30; x <= 30; x++ {
		for y := -30; y <= 30; y++ {
			for z := -int(reach); z <= int(reach); z++ {
				fx, fy := float64(x), float64(y)
				if c, ok := s.cells[[3]int{nearest(fx*cos - fy*sin), nearest(fx*sin + fy*cos), z}]; ok {
					out.set(x, y, z, c)
				}
			}
		}
	}
	return out
}

// stalkSculpture is a block-high piece of green stalk with one leaf.
func stalkSculpture() *sculpture {
	green, dark := rgb(111, 184, 74), rgb(76, 138, 56)
	s := newSculpture()
	s.boxOf(-3, 0, -3, 4, 16, 4, func(x, y, z int) rl.Color {
		if (y/3+x+z)&3 == 0 {
			return dark
		}
		return green
	})
	for i := range 12 {
		w := min(i, 12-i)/2 + 1
		s.box(3+i, 6+i/3, -w, 5+i, 8+i/3, w+1, green)
	}
	return s
}
