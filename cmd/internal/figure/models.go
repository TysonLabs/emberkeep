// Package figure draws a character: a body of sculpted voxel parts on
// joints, lit by the sun and the sky, with a shadow of its own shape. The
// game and the playground both use it.
//
// It uses the graphics library, so it lives under cmd and not under the
// top-level internal folder, which must work with no window. It keeps its
// materials and the shadow's picture in the package, so one program has
// one of each. Call Load once the window is open.
package figure

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Model is a character in one set of gear, sculpted and on the graphics
// card.
type Model struct {
	Name string
	Note string // one line to show the player
	Body pose.Body
	vox  *voxParts
}

func rgb(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 255) }

// Turns about the character's axes, by an angle in radians.
func pitch(a float64)  { rl.Rotatef(float32(a)*rl.Rad2deg, 0, 0, 1) }  // positive lifts what points forwards
func tilt(a float64)   { rl.Rotatef(float32(a)*rl.Rad2deg, 1, 0, 0) }  // positive tips the top to the right
func swivel(a float64) { rl.Rotatef(-float32(a)*rl.Rad2deg, 0, 1, 0) } // positive turns to the right

// draw renders the character in a pose with the hips at the origin, facing
// +X. It must be called inside the 3D view.
func (m *Model) draw(p *pose.Pose) { m.vox.draw(&m.Body, p) }

// Figure is a character as seen from outside: which Model it is, where the
// feet of its body are, which way it faces in radians, and its pose. Sun is
// how much of the sun reaches it, from 0 to 1.
type Figure struct {
	Model   *Model
	X, Y, Z float32
	Yaw     float32
	Pose    pose.Pose
	Sun     float32
}

// Draw renders the character, lit by the sun and the sky. It must be
// called inside the 3D view.
func (f *Figure) Draw() {
	lightFigure(f.Sun)
	f.body()
}

// body draws the character's parts with whatever material is in use.
func (f *Figure) body() {
	p := &f.Pose
	rl.PushMatrix()
	rl.Translatef(f.X, f.Y+float32(p.Hips), f.Z)
	// A yaw of 0 faces +X, and a positive yaw turns towards +Z.
	swivel(float64(f.Yaw))
	// A dodge roll turns the whole body over, about the middle of the ball
	// it is tucked into, which is a little above the hips.
	ball := float32(f.Model.Body.Torso) * 0.4
	rl.Translatef(0, ball, 0)
	pitch(-p.Tumble)
	rl.Translatef(0, -ball, 0)
	f.Model.draw(p)
	rl.PopMatrix()
}

func shaderLoadFailed(id, defaultID uint32) bool {
	return id == 0 || id == defaultID
}
