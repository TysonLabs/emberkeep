package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// model is the player's character in one set of gear, sculpted and on the
// graphics card.
type model struct {
	name string
	note string // one line for the overlay
	body pose.Body
	vox  *voxParts
}

// models are the looks to switch between, one for each gear set. It is
// filled by loadVoxelModels once the window is open.
var models []model

func rgb(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 255) }

// Turns about the character's axes, by an angle in radians.
func pitch(a float64)  { rl.Rotatef(float32(a)*rl.Rad2deg, 0, 0, 1) }  // positive lifts what points forwards
func tilt(a float64)   { rl.Rotatef(float32(a)*rl.Rad2deg, 1, 0, 0) }  // positive tips the top to the right
func swivel(a float64) { rl.Rotatef(-float32(a)*rl.Rad2deg, 0, 1, 0) } // positive turns to the right

// draw renders the character in a pose with the hips at the origin, facing
// +X. It must be called inside the 3D view.
func (m *model) draw(p *pose.Pose) { m.vox.draw(&m.body, p) }
