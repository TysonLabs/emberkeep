package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Outfits: weapons that are more than one thing in one hand (#476). The War
// Drum is a beater in the hand and a drum on the belly; the Herb Satchel is
// a trowel in the hand and a bag on the hip, with somebody in it. The Great
// Axe and the Frost Staff are here too, as outfits that wear nothing. They
// follow docs/storyboards. A weapon's own file in cmd/emberkeep gives them to
// the game (docs/weapons.md).

// Outfit is a weapon as a keeper has it: what the right hand holds, and
// what the body wears with it.
type Outfit struct {
	Name string
	// Rest is the first part of its stances' names: <rest>-idle and
	// <rest>-ready, and <rest>-run when it has one. They are
	// in data/animation.
	Rest string
	Main *Item
	Worn []*WornItem

	main *sculpture // what Main was made from
}

// WornItem is a thing on the body rather than in a hand.
type WornItem struct {
	Name string
	// Lo and Hi are the corners of the box it fits in, from its own
	// middle, in blocks.
	Lo, Hi [3]float64
	// Hangs says it hangs straight down from the hips, whichever way the
	// back leans: a bag does, a drum on two straps does not.
	Hangs bool
	// View is where it shows in first person, in the camera's frame (+X
	// ahead, +Y up, +Z right), or nil for a thing the eye does not see.
	View *rig.Mat

	bone int
	at   rig.Mat // from the bone's frame to its own
	of   *sculpture
	mesh rl.Mesh
}

// Grown is how grand a weapon looks. It grows with the weapon's level.
type Grown int

const (
	GrownPlain Grown = iota // from level 1
	GrownFine               // from level 5
	GrownGrand              // at level 10
)

// GrownAt gives how grand a weapon of a level looks.
func GrownAt(level int) Grown {
	switch {
	case level >= 10:
		return GrownGrand
	case level >= 5:
		return GrownFine
	}
	return GrownPlain
}

// clampGrown keeps a look that is none of the three among them.
func clampGrown(n Grown) Grown { return max(GrownPlain, min(GrownGrand, n)) }

// newOutfit makes an outfit of a thing for the right hand.
func newOutfit(name, rest, held string, s *sculpture, upload bool) *Outfit {
	g := s.grid()
	it := newItem(held, MainHand, g, 0)
	it.Alone = true
	if upload {
		it.mesh = g.mesh()
	}
	return &Outfit{Name: name, Rest: rest, Main: it, main: s}
}

// wear adds a thing worn on a bone.
func (o *Outfit) wear(name string, bone int, at rig.Mat, s *sculpture, upload bool) *WornItem {
	g := s.grid()
	w := &WornItem{Name: name, bone: bone, at: at, of: s}
	w.Lo, w.Hi = boxOf(g)
	if upload {
		w.mesh = g.mesh()
	}
	o.Worn = append(o.Worn, w)
	return w
}

// Unload takes the outfit off the graphics card.
func (o *Outfit) Unload() {
	o.Main.unload()
	for _, w := range o.Worn {
		gpumesh.Free(&w.mesh)
	}
}

// wornAt gives where in the world a worn thing is.
func (f *Figure) wornAt(w *WornItem, placed []rig.Mat) rig.Mat {
	if !w.Hangs {
		return placed[w.bone].Then(w.atIn(&f.Pose))
	}
	o := placed[w.bone].Origin()
	return rig.Shift(o[0], o[1], o[2]).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(f.Yaw)})).Then(w.at)
}

// DrawWorn draws what an outfit adds to the body. Call it after Draw,
// inside the 3D view. Draw does it for Worn.
func (f *Figure) DrawWorn(o *Outfit) {
	if o == nil || f.Model.Kind != nil || f.Fade >= 1 {
		return
	}
	lightFigure(f.Sun)
	if f.Fade > 0 {
		fadeFigure(f.Fade)
		defer fadeFigure(0)
	}
	placed := f.place()
	for _, w := range o.Worn {
		part(w.mesh, f.wornAt(w, placed))
	}
}

// DrawWorn draws the worn things the eye sees in first person. Call it
// after Draw, inside the same 3D view.
func (f *FirstPerson) DrawWorn(o *Outfit) {
	if o == nil || f.Build {
		return
	}
	lightFigure(f.Sun)
	cam := f.Camera()
	for _, w := range o.Worn {
		if w.View != nil {
			part(w.mesh, cam.Then(*w.View))
		}
	}
}

// inView places a worn thing in the camera's frame, tipped and sized.
func inView(ahead, up, right, yaw, tip, size float64) *rig.Mat {
	const deg = math.Pi / 180
	m := rig.Shift(ahead, up, right).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: yaw * deg})).
		Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: tip * deg})).
		Then(rig.Scaled(size, size, size))
	return &m
}

// sculpture is a thing being sculpted with no edges to its block: its
// voxels are measured from the grip, or from its middle, and the grid is
// cut to fit when it is done. x is forwards, y up and z to the right.
type sculpture struct {
	cells map[[3]int]rl.Color
	made  *grid
}

func newSculpture() *sculpture { return &sculpture{cells: map[[3]int]rl.Color{}} }

func (s *sculpture) set(x, y, z int, c rl.Color) { s.cells[[3]int{x, y, z}] = c }

// box fills from one corner up to but not including the other.
func (s *sculpture) box(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	s.boxOf(x0, y0, z0, x1, y1, z1, func(int, int, int) rl.Color { return c })
}

// boxOf is box with a colour for each voxel.
func (s *sculpture) boxOf(x0, y0, z0, x1, y1, z1 int, c func(x, y, z int) rl.Color) {
	for x := x0; x < x1; x++ {
		for y := y0; y < y1; y++ {
			for z := z0; z < z1; z++ {
				s.set(x, y, z, c(x, y, z))
			}
		}
	}
}

// ball fills a round thing about a middle, rx by ry by rz.
func (s *sculpture) ball(cx, cy, cz, rx, ry, rz float64, c rl.Color) {
	s.ballOf(cx, cy, cz, rx, ry, rz, func(int, int, int) rl.Color { return c })
}

// ballOf is ball with a colour for each voxel.
func (s *sculpture) ballOf(cx, cy, cz, rx, ry, rz float64, c func(x, y, z int) rl.Color) {
	for x := int(math.Floor(cx - rx)); float64(x) <= cx+rx; x++ {
		for y := int(math.Floor(cy - ry)); float64(y) <= cy+ry; y++ {
			for z := int(math.Floor(cz - rz)); float64(z) <= cz+rz; z++ {
				dx, dy, dz := (float64(x)-cx)/rx, (float64(y)-cy)/ry, (float64(z)-cz)/rz
				if dx*dx+dy*dy+dz*dz <= 1 {
					s.set(x, y, z, c(x, y, z))
				}
			}
		}
	}
}

// grid gives the part, cut to fit, in the characters' own fine voxels.
func (s *sculpture) grid() *grid {
	if s.made != nil {
		return s.made
	}
	lo, hi := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}, [3]int{math.MinInt, math.MinInt, math.MinInt}
	for at := range s.cells {
		for k, v := range at {
			lo[k], hi[k] = min(lo[k], v), max(hi[k], v)
		}
	}
	g := newGrid(hi[0]-lo[0]+1, hi[1]-lo[1]+1, hi[2]-lo[2]+1, float32(-lo[0]), float32(-lo[1]), float32(-lo[2]))
	g.size = fineVoxel
	for at, c := range s.cells {
		g.set(at[0]-lo[0], at[1]-lo[1], at[2]-lo[2], c)
	}
	s.made = g
	return g
}

// nearest gives a number rounded to the nearest voxel.
func nearest(v float64) int { return int(math.Floor(v + 0.5)) }

// Colours the outfits share.
var (
	outfitGold  = glow(230, 184, 76)
	outfitCream = rgb(255, 244, 220)
)

// The bones the outfits hang on.
const (
	wornHips = pose.BoneRoot
	wornBack = pose.BoneTorso
)
