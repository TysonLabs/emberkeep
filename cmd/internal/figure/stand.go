package figure

import (
	"bytes"
	"io/fs"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
	"github.com/TysonLabs/emberkeep/models"
)

// The armour stand (#604): a wooden stand that has a Look on, as a keeper
// would. It is only drawn. Nothing places it in the world yet.

// StandName is the stand's name.
const StandName = "Armour stand"

// The stand is as tall as a keeper who stands on its foot: its bar is at
// their shoulders. placeholder: Design has not said how large it is.
const (
	standPerBlock = 14
	standFoot     = 4.0 / standPerBlock // the top of its foot, where boots stand
)

// Stand is an armour stand with a look on, at a place: X, Y and Z are the
// middle of its foot, on the ground.
type Stand struct {
	X, Y, Z float32
	Yaw     float32
	Sun     float32

	parts []standPart
}

type standPart struct {
	g    *grid
	mesh rl.Mesh
	at   rig.Mat // from the stand's middle on the ground to the part
}

// NewStand makes a stand with a look on. A slot with no model leaves its place
// bare. With upload set it is put on the graphics card, which needs the window
// open; Unload frees it.
func NewStand(look Look, upload bool) (*Stand, error) {
	for _, slot := range ShownSlots() {
		if err := new(Look).Put(slot, *look.at(slot)); err != nil {
			return nil, err
		}
	}
	b, err := fs.ReadFile(models.Props, "props/armor_stand.vox")
	if err != nil {
		return nil, err
	}
	v, err := voxfile.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	wood, err := fromVox(v, [3]float64{13, 9.5, 0}, nil, standPerBlock, true)
	if err != nil {
		return nil, err
	}
	s := &Stand{parts: []standPart{{g: wood, at: rig.Shift(0, 0, 0)}}}
	add := func(g *grid, at rig.Mat) {
		if g != nil {
			s.parts = append(s.parts, standPart{g: g, at: at})
		}
	}

	// What a keeper would wear hangs where a keeper would have it.
	d, err := gearSets[0].sculpt().dressed(look)
	if err != nil {
		return nil, err
	}
	still := pose.Pose{Body: voxBody}
	placed := voxBody.Rig().Place(still.Stance(nil), rig.Shift(0, standFoot+voxBody.Thigh+voxBody.Shin+voxBody.Foot, 0), nil)
	for bone := range placed {
		if isArm(bone) && bone != pose.BoneUpperArmR && bone != pose.BoneUpperArmL {
			// No arm fills the sleeves: the gloves hang from the bar.
			placed[bone] = rig.Shift(0, voxBody.UpperArm, 0).Then(placed[bone])
			add(d.swap[bone], placed[bone])
		} else if !isArm(bone) {
			add(d.swap[bone], placed[bone])
		}
	}
	for _, l := range d.over {
		if !l.body {
			add(l.g, placed[l.bone])
		}
	}
	cape, err := capeOf(look.Cape)
	if err != nil {
		return nil, err
	}
	if cape != nil {
		add(cape.collar.of.grid(), placed[wornBack])
		add(cape.cloth.of.grid(), cape.clothAt(placed[wornBack], capeHangs/2))
	}
	main, off, err := heldBy(look)
	if err != nil {
		return nil, err
	}
	// A weapon stands at the right of the foot: a blade on its point, a long
	// haft on its end. A shield leans on the front of it.
	if main != nil {
		lo, hi := boxOf(main.shape)
		at := rig.Shift(0.1, hi[1], 1.15).Then(rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: math.Pi}))
		if main.haft != nil && main.haft[1] > 0 {
			at = rig.Shift(0.1, -lo[1], 1.15)
		}
		add(main.shape, at.Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Pi / 2})))
	}
	if off != nil {
		// After the quarter turn, the bottom and back corner of each
		// filled cell is lowest in the lean. Ignore empty border rows.
		const lean = 0.2
		sin, cos := math.Sincos(lean)
		g := off.shape
		low := math.Inf(1)
		for y := range g.ny {
			for z := range g.nz {
				for x := range g.nx {
					if g.filled(x, y, z) {
						low = min(low, (float64(y)-float64(g.py))*cos-(float64(z+1)-float64(g.pz))*sin)
						break
					}
				}
			}
		}
		add(g, rig.Shift(0.75, -low*float64(g.voxel()), -0.45).
			Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: lean})).
			Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Pi / 2})))
	}
	if upload {
		for i := range s.parts {
			s.parts[i].mesh = s.parts[i].g.mesh()
		}
	}
	return s, nil
}

// Draw renders the stand, lit by the sun and the sky. It must be called inside
// the 3D view.
func (s *Stand) Draw() {
	lightFigure(s.Sun)
	s.body()
}

func (s *Stand) body() {
	rl.DrawRenderBatchActive()
	s.drawAt(rig.Shift(float64(s.X), float64(s.Y), float64(s.Z)).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: float64(s.Yaw)})))
}

func (s *Stand) drawAt(at rig.Mat) {
	for i := range s.parts {
		part(s.parts[i].mesh, at.Then(s.parts[i].at))
	}
}

// CastShadow draws the stand as the sun sees it, as CastShadow does for a
// character.
func (s *Stand) CastShadow() {
	castShadow(s.X, s.Y, s.Z, s.Sun, s.body)
}

// Unload takes the stand off the graphics card.
func (s *Stand) Unload() {
	for i := range s.parts {
		gpumesh.Free(&s.parts[i].mesh)
	}
}

// Box gives the corners of the box the stand and all it has on fit in, from
// the middle of its foot, in blocks.
func (s *Stand) Box() (lo, hi [3]float64) {
	for k := range lo {
		lo[k], hi[k] = math.Inf(1), math.Inf(-1)
	}
	for i := range s.parts {
		a, b := boxOf(s.parts[i].g)
		for c := range 8 {
			p := a
			for k := range p {
				if c>>k&1 == 1 {
					p[k] = b[k]
				}
			}
			p = s.parts[i].at.Apply(p)
			for k := range p {
				lo[k], hi[k] = min(lo[k], p[k]), max(hi[k], p[k])
			}
		}
	}
	return lo, hi
}

// Item gives the stand as a thing to look at on its own (Display), as the
// playground shows it. No hand holds it.
func (s *Stand) Item() *Item {
	it := &Item{Name: StandName, stand: s}
	it.Lo, it.Hi = s.Box()
	return it
}
