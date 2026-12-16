package figure

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// FirstPerson is a character's arms, and what they hold, as the player
// sees them through the character's own eyes: the viewmodel. Each arm is
// bent by the body's pose, as in third person, and hangs from its
// shoulder; the shoulder is placed in the camera's frame by View (see
// package viewmodel). Nothing else of the body is drawn.
type FirstPerson struct {
	Model     *Model
	Pose      pose.Pose
	Sun       float32
	Main, Off *Item // what the right hand and the left hold
	// The camera: where the eye is in the world, and which way it looks, in
	// radians, as the game's camera has them (a yaw of 0 looks along +X, a
	// positive pitch looks up).
	Eye        [3]float64
	Yaw, Pitch float64
	View       viewmodel.Settings

	placed []rig.Mat
}

// armBones are the bones of the right arm and of the left, from the
// shoulder out.
var armBones = [2][3]int{
	{pose.BoneUpperArmR, pose.BoneForearmR, pose.BoneHandR},
	{pose.BoneUpperArmL, pose.BoneForearmL, pose.BoneHandL},
}

// Camera gives the camera's frame in the world: +X ahead, +Y up and +Z to
// the right.
func (f *FirstPerson) Camera() rig.Mat {
	return rig.Shift(f.Eye[0], f.Eye[1], f.Eye[2]).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: f.Yaw})).
		Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: f.Pitch}))
}

// place works out where each arm bone is in the world. The other bones
// are left where the body has them, at the origin, and are not drawn.
func (f *FirstPerson) place() []rig.Mat {
	m := f.Model
	m.stance = f.Pose.Stance(m.stance)
	body := m.Rig.Place(m.stance, rig.Shift(0, f.Pose.Hips, 0), m.placed)
	m.placed = body
	f.placed = append(f.placed[:0], body...)
	cam := f.Camera()
	for side, bones := range armBones {
		p := f.View.Side(side == 1)
		out := 1.0 // the right arm's own side is +Z
		if side == 1 {
			out = -1
		}
		rad := func(deg float64) float64 { return deg * math.Pi / 180 }
		shoulder := body[bones[0]].Origin()
		s := p.Scale
		put := cam.
			Then(rig.Shift(p.Forward, p.Up, out*p.Out)).
			Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -out * rad(p.Yaw)})).  // in toward the middle
			Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -rad(p.Pitch)})).    // tips down
			Then(rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: out * rad(p.Roll)})). // top out to its side
			Then(rig.Mat{s, 0, 0, 0, s, 0, 0, 0, s, 0, 0, 0}).
			Then(rig.Shift(-shoulder[0], -shoulder[1], -shoulder[2]))
		for _, b := range bones {
			f.placed[b] = put.Then(body[b])
		}
	}
	return f.placed
}

// isArm reports whether a bone is a bone of an arm.
func isArm(bone int) bool {
	for _, bones := range armBones {
		for _, b := range bones {
			if b == bone {
				return true
			}
		}
	}
	return false
}

// Draw draws the arms and what they hold. It must be called inside a 3D
// view seen from the eye.
func (f *FirstPerson) Draw() {
	placed := f.place()
	if f.Model.vox == nil {
		return
	}
	lightFigure(f.Sun)
	f.Model.vox.drawSome(placed, [slotCount]*Item{MainHand: f.Main, OffHand: f.gripped()}, isArm)
}

// gripped gives the shield as first person holds it: moved on the hand by
// the viewmodel's shield grip. Third person keeps it where it was.
func (f *FirstPerson) gripped() *Item {
	if f.Off == nil {
		return nil
	}
	g := f.View.ShieldGrip
	it := *f.Off // the same mesh; only where it sits changes
	// The shield is flat in its x-y plane, its face toward +z: the side
	// the fist pokes through.
	it.at = it.at.Then(rig.Shift(g.Side*vox, g.Up*vox, g.Out*vox))
	return &it
}

// ItemCorners gives the eight corners, in the world, of the box of the
// item held in a slot, as the viewmodel shows it, and whether a hand
// holds one there.
func (f *FirstPerson) ItemCorners(slot Slot) (corners [8][3]float64, ok bool) {
	it := f.Main
	if slot == OffHand {
		it = f.gripped()
	}
	if it == nil {
		return corners, false
	}
	at := f.place()[slot.bone()].Then(it.at)
	for i := range corners {
		p := it.Lo
		for k := range 3 {
			if i&(1<<k) != 0 {
				p[k] = it.Hi[k]
			}
		}
		corners[i] = at.Apply(p)
	}
	return corners, true
}

// ShieldFacing gives how much the shield's face is turned toward the eye:
// the cosine between the face's outward direction and the way to the eye,
// from 1 (face on) through 0 (rim on) to -1 (its back to the eye), and
// whether the left hand holds a shield. Design's rule (#131): in first
// person a shield shows its face or its rim, never its back.
func (f *FirstPerson) ShieldFacing() (float64, bool) {
	it := f.gripped()
	if it == nil {
		return 0, false
	}
	at := f.place()[OffHand.bone()].Then(it.at)
	mid := func(z float64) [3]float64 {
		return at.Apply([3]float64{(it.Lo[0] + it.Hi[0]) / 2, (it.Lo[1] + it.Hi[1]) / 2, z})
	}
	// The face, with the boss, is the low-z side as the shield is sculpted.
	front, back := mid(it.Lo[2]), mid(it.Hi[2])
	var out, eye [3]float64
	for k := range 3 {
		out[k] = front[k] - back[k]
		eye[k] = f.Eye[k] - (front[k]+back[k])/2
	}
	n := math.Sqrt(out[0]*out[0]+out[1]*out[1]+out[2]*out[2]) * math.Sqrt(eye[0]*eye[0]+eye[1]*eye[1]+eye[2]*eye[2])
	if n == 0 {
		return 0, true
	}
	return (out[0]*eye[0] + out[1]*eye[1] + out[2]*eye[2]) / n, true
}
