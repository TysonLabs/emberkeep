package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Bone gives where a bone of the character is in the world and how it is
// turned, by the bone's name, and whether the character has it.
func (f *Figure) Bone(name string) (rig.Mat, bool) {
	i, ok := f.Model.Rig.Find(name)
	if !ok {
		return rig.Identity, false
	}
	return f.place()[i], true
}

// OnBone draws something as if it were part of a bone: draw's own places
// are from the bone's joint, +Y along the bone away from the body's feet and
// +X the way the character faces.
func OnBone(m rig.Mat, draw func()) {
	at := m.Origin()
	axis, angle := rl.Vector3{}, float32(0)
	rl.QuaternionToAxisAngle(rl.QuaternionFromMatrix(matrix(m)), &axis, &angle)
	rl.PushMatrix()
	rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
	rl.Rotatef(angle*180/math.Pi, axis.X, axis.Y, axis.Z)
	draw()
	rl.PopMatrix()
}
