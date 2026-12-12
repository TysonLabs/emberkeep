package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// model is one design for the player's character: its bones, how thick its
// parts are, its colours, and what it wears. Sizes are in blocks: depth is
// front to back and width is side to side.
type model struct {
	name string
	note string // one line for the overlay
	body pose.Body

	hipGap   float32    // from the middle of the body to each hip joint
	shoulder float32    // from the middle of the body to each shoulder joint
	leg, arm float32    // how thick the limbs are
	foot     float32    // how long the foot is
	hips     [2]float32 // depth and width
	waist    [2]float32
	chest    [2]float32

	skin, hair, top, sleeve, belt, legs, boot rl.Color
	trim                                      rl.Color // the colour of whatever extras it wears

	hairStyle int // one of the hair constants
	beard     bool
	hood      bool // a hood, up, in the trim colour
	hat       bool // a wide-brimmed hat in the trim colour
	helmet    bool // a metal cap in the trim colour
	scarf     bool
	pack      bool // a backpack
	pauldrons bool // shoulder plates
	cape      bool
	apron     bool
	lantern   bool // an ember lantern at the belt

	// vox, when set, is a character sculpted from small voxels. It is drawn
	// in place of the boxes.
	vox *voxParts
}

const (
	hairShort = iota
	hairNone
	hairLong // tied back, down to the shoulders
)

var (
	edge  = rl.NewColor(30, 22, 18, 255)
	ember = rl.NewColor(255, 170, 60, 255)
	iron  = rl.NewColor(120, 126, 138, 255)
)

func rgb(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 255) }

// models are the designs to choose from. The first is the one the game
// starts with.
var models = []model{
	{
		name: "Keeper", note: "tall and slim, 1.8 m",
		body:   pose.Standard,
		hipGap: 0.21, shoulder: 0.59, leg: 0.38, arm: 0.28, foot: 0.62,
		hips: [2]float32{0.46, 0.8}, waist: [2]float32{0.44, 0.76}, chest: [2]float32{0.5, 0.9},
		skin: rgb(226, 172, 132), hair: rgb(84, 52, 30), top: rgb(196, 84, 40), sleeve: rgb(168, 68, 34),
		belt: rgb(60, 40, 28), legs: rgb(70, 74, 96), boot: rgb(52, 36, 26), trim: rgb(60, 40, 28),
		lantern: true,
	},
	{
		name: "Stout", note: "short and sturdy, 1.5 m, bearded, with a pack",
		body:   pose.Body{Thigh: 0.56, Shin: 0.5, Foot: 0.2, Torso: 0.96, Neck: 0.03, Head: 0.78, UpperArm: 0.5, Forearm: 0.46},
		hipGap: 0.25, shoulder: 0.68, leg: 0.46, arm: 0.36, foot: 0.7,
		hips: [2]float32{0.6, 0.98}, waist: [2]float32{0.62, 1.0}, chest: [2]float32{0.64, 1.08},
		skin: rgb(222, 164, 126), hair: rgb(150, 74, 36), top: rgb(78, 112, 68), sleeve: rgb(64, 94, 58),
		belt: rgb(66, 44, 28), legs: rgb(92, 72, 52), boot: rgb(48, 34, 26), trim: rgb(120, 88, 54),
		beard: true, pack: true, lantern: true,
	},
	{
		name: "Sprout", note: "small with a big head, 1.3 m, hooded",
		body:   pose.Body{Thigh: 0.38, Shin: 0.34, Foot: 0.16, Torso: 0.74, Neck: 0.02, Head: 0.94, UpperArm: 0.4, Forearm: 0.36},
		hipGap: 0.2, shoulder: 0.54, leg: 0.36, arm: 0.28, foot: 0.56,
		hips: [2]float32{0.5, 0.78}, waist: [2]float32{0.5, 0.78}, chest: [2]float32{0.52, 0.84},
		skin: rgb(236, 186, 150), hair: rgb(60, 44, 34), top: rgb(214, 170, 60), sleeve: rgb(190, 148, 50),
		belt: rgb(70, 46, 30), legs: rgb(74, 90, 110), boot: rgb(58, 40, 30), trim: rgb(176, 58, 46),
		hood: true, scarf: true, lantern: true,
	},
	{
		name: "Bulwark", note: "broad and heavy, 1.65 m, armoured",
		body:   pose.Body{Thigh: 0.68, Shin: 0.62, Foot: 0.22, Torso: 1.08, Neck: 0.03, Head: 0.68, UpperArm: 0.58, Forearm: 0.54},
		hipGap: 0.27, shoulder: 0.8, leg: 0.5, arm: 0.42, foot: 0.76,
		hips: [2]float32{0.6, 1.0}, waist: [2]float32{0.58, 0.98}, chest: [2]float32{0.72, 1.3},
		skin: rgb(200, 146, 108), hair: rgb(40, 34, 32), top: rgb(74, 92, 124), sleeve: rgb(60, 76, 104),
		belt: rgb(52, 38, 30), legs: rgb(56, 58, 70), boot: rgb(40, 34, 32), trim: iron,
		helmet: true, pauldrons: true, beard: true,
	},
	{
		name: "Wanderer", note: "lean, 1.7 m, cloaked and hooded",
		body:   pose.Body{Thigh: 0.82, Shin: 0.76, Foot: 0.16, Torso: 1.0, Neck: 0.04, Head: 0.62, UpperArm: 0.6, Forearm: 0.58},
		hipGap: 0.19, shoulder: 0.54, leg: 0.32, arm: 0.24, foot: 0.56,
		hips: [2]float32{0.42, 0.7}, waist: [2]float32{0.4, 0.66}, chest: [2]float32{0.46, 0.82},
		skin: rgb(214, 160, 120), hair: rgb(54, 40, 30), top: rgb(60, 104, 104), sleeve: rgb(50, 88, 90),
		belt: rgb(58, 40, 30), legs: rgb(66, 64, 60), boot: rgb(44, 32, 26), trim: rgb(52, 58, 76),
		hood: true, cape: true, scarf: true, lantern: true,
	},
	{
		name: "Tinker", note: "compact, 1.4 m, wide hat, apron and pack",
		body:   pose.Body{Thigh: 0.5, Shin: 0.46, Foot: 0.18, Torso: 0.92, Neck: 0.03, Head: 0.72, UpperArm: 0.48, Forearm: 0.44},
		hipGap: 0.22, shoulder: 0.6, leg: 0.4, arm: 0.3, foot: 0.62,
		hips: [2]float32{0.52, 0.86}, waist: [2]float32{0.52, 0.84}, chest: [2]float32{0.54, 0.94},
		skin: rgb(190, 132, 96), hair: rgb(230, 222, 204), top: rgb(126, 82, 132), sleeve: rgb(104, 68, 110),
		belt: rgb(64, 44, 30), legs: rgb(84, 80, 74), boot: rgb(50, 36, 28), trim: rgb(170, 132, 70),
		hairStyle: hairLong, hat: true, apron: true, pack: true, lantern: true,
	},
}

// box draws one part of a character with dark edges, so that parts of one
// flat colour still read as separate shapes.
func box(cx, cy, cz, sx, sy, sz float32, c rl.Color) {
	at, size := rl.NewVector3(cx, cy, cz), rl.NewVector3(sx, sy, sz)
	rl.DrawCubeV(at, size, c)
	rl.DrawCubeWiresV(at, size, edge)
}

// Turns about the character's axes, by an angle in radians.
func pitch(a float64)  { rl.Rotatef(float32(a)*rl.Rad2deg, 0, 0, 1) }  // positive lifts what points forwards
func tilt(a float64)   { rl.Rotatef(float32(a)*rl.Rad2deg, 1, 0, 0) }  // positive tips the top to the right
func swivel(a float64) { rl.Rotatef(-float32(a)*rl.Rad2deg, 0, 1, 0) } // positive turns to the right

// drawLeg draws one leg hanging from the hip joint at the origin. side is +1
// for the right leg and -1 for the left.
func (m *model) drawLeg(p *pose.Pose, i int, side float32) {
	thigh, shin, foot := float32(m.body.Thigh), float32(m.body.Shin), float32(m.body.Foot)
	rl.PushMatrix()
	rl.Translatef(0, 0, side*m.hipGap)
	tilt(-float64(side) * p.HipOut[i])
	pitch(p.Hip[i])
	box(0, -thigh/2, 0, m.leg+0.02, thigh+0.06, m.leg, m.legs)
	rl.Translatef(0, -thigh, 0)
	pitch(-p.Knee[i])
	cuff := shin * 0.45 // the boot comes this far up the shin
	box(0, -(shin-cuff)/2, 0, m.leg-0.04, shin-cuff+0.04, m.leg-0.04, m.legs)
	box(0, -shin+cuff/2, 0, m.leg+0.02, cuff, m.leg+0.02, m.boot)
	box((m.foot-m.leg)/2, -shin-foot/2, 0, m.foot, foot, m.leg+0.02, m.boot) // the foot, longer in front
	rl.PopMatrix()
}

// drawArm draws one arm hanging from the shoulder joint at the origin.
func (m *model) drawArm(p *pose.Pose, i int, side float32) {
	upper, fore := float32(m.body.UpperArm), float32(m.body.Forearm)
	rl.PushMatrix()
	tilt(-float64(side) * p.ArmOut[i])
	pitch(p.Arm[i])
	box(0, -upper/2+0.04, 0, m.arm+0.02, upper+0.08, m.arm, m.sleeve)
	if m.pauldrons {
		box(0, 0.06, side*0.03, m.arm+0.2, 0.26, m.arm+0.18, m.trim)
	}
	rl.Translatef(0, -upper, 0)
	pitch(p.Elbow[i])
	hand := m.arm * 0.85
	box(0, -(fore-hand)/2, 0, m.arm-0.03, fore-hand+0.04, m.arm-0.04, m.sleeve)
	box(0, -fore+hand/2, 0, hand, hand, hand-0.04, m.skin)
	rl.PopMatrix()
}

// draw renders the character in a pose with the hips at the origin, facing
// +X. It must be called inside the 3D view.
func (m *model) draw(p *pose.Pose) {
	if m.vox != nil {
		m.vox.draw(&m.body, p)
		return
	}
	torso, neck, h := float32(m.body.Torso), float32(m.body.Neck), float32(m.body.Head)

	m.drawLeg(p, pose.Right, 1)
	m.drawLeg(p, pose.Left, -1)
	box(0, 0, 0, m.hips[0], 0.3, m.hips[1], m.top) // the hips, which do not tip with the torso
	if m.apron {
		box(m.hips[0]/2+0.02, -0.16, 0, 0.04, 0.62, m.hips[1]*0.7, m.trim)
	}

	// The torso and everything on it tips about the hips.
	pitch(-p.Lean)
	tilt(p.Roll)
	box(0, 0.16, 0, m.waist[0]+0.06, 0.14, m.waist[1]+0.08, m.belt)
	if m.lantern {
		// The ember every keeper carries, hung at the right hip.
		box(0.08, 0.02, m.waist[1]/2+0.12, 0.16, 0.22, 0.16, ember)
		box(0.08, 0.15, m.waist[1]/2+0.12, 0.2, 0.05, 0.2, m.belt)
	}
	swivel(p.Twist)
	low := torso * 0.42 // the waist takes this much of the torso
	box(0, 0.2+low/2, 0, m.waist[0], low, m.waist[1], m.top)
	puff := 0.035 * float32(p.Breath)
	box(0, 0.2+low+(torso-low-0.2)/2, 0, m.chest[0]+puff, torso-low-0.2, m.chest[1], m.top)
	if m.pack {
		box(-m.chest[0]/2-0.2, torso*0.58, 0, 0.36, torso*0.62, m.chest[1]*0.72, m.trim)
		box(-m.chest[0]/2-0.2, torso*0.94, 0, 0.3, 0.16, m.chest[1]*0.8, m.belt) // a bedroll on top
	}
	if m.cape {
		rl.PushMatrix()
		rl.Translatef(-m.chest[0]/2-0.04, torso-0.04, 0)
		pitch(-0.12 - 0.9*p.Lean) // it trails out behind a run
		box(0, -torso*0.75, 0, 0.06, torso*1.5, m.chest[1]+0.1, m.trim)
		rl.PopMatrix()
	}
	for i, side := range [2]float32{1, -1} {
		rl.PushMatrix()
		rl.Translatef(0, torso-0.1, side*m.shoulder)
		m.drawArm(p, i, side)
		rl.PopMatrix()
	}

	rl.Translatef(0, torso, 0)
	box(0, neck/2, 0, 0.24, neck+0.1, 0.26, m.skin)
	if m.scarf {
		box(0, 0.02, 0, m.chest[0]*0.8, 0.16, m.chest[1]*0.62, m.trim)
	}
	rl.Translatef(0, neck, 0)
	swivel(p.HeadYaw)
	pitch(p.HeadPitch)
	box(0, h/2, 0, h, h, h, m.skin)
	eye := h * 0.17
	box(h/2+0.005, h*0.58, h*0.24, 0.02, eye, eye, edge)
	box(h/2+0.005, h*0.58, -h*0.24, 0.02, eye, eye, edge)
	box(h/2+0.03, h*0.42, 0, 0.06, h*0.14, h*0.16, m.skin) // nose
	if m.beard {
		box(h/2-0.02, h*0.2, 0, 0.14, h*0.44, h*0.86, m.hair)
		box(h/2+0.02, h*0.02, 0, 0.12, h*0.3, h*0.5, m.hair)
	}
	covered := m.hood || m.helmet
	if !covered {
		switch m.hairStyle {
		case hairShort:
			box(-0.03, h-0.06, 0, h+0.08, 0.2, h+0.08, m.hair)
			box(-h/2+0.03, h/2+0.04, 0, 0.14, h-0.12, h+0.08, m.hair)
		case hairLong:
			box(-0.03, h-0.06, 0, h+0.08, 0.2, h+0.08, m.hair)
			box(-h/2+0.03, h/2-0.04, 0, 0.14, h+0.04, h+0.08, m.hair)
			box(-h/2-0.06, h*0.1, 0, 0.16, h*0.7, h*0.3, m.hair) // tied back
		}
	}
	switch {
	case m.hood:
		box(-0.05, h-0.04, 0, h+0.16, 0.2, h+0.14, m.trim)
		box(-h/2-0.02, h/2-0.02, 0, 0.16, h+0.1, h+0.14, m.trim)
		for _, side := range [2]float32{1, -1} {
			box(-0.05, h/2, side*(h/2+0.04), h+0.1, h+0.06, 0.07, m.trim)
		}
	case m.helmet:
		box(0, h-0.02, 0, h+0.12, 0.3, h+0.12, m.trim)
		box(-h/2-0.02, h*0.55, 0, 0.1, h*0.7, h+0.12, m.trim)
		box(h/2+0.04, h*0.62, 0, 0.06, h*0.5, 0.1, m.trim) // a nose guard
	}
	if m.hat {
		box(0, h+0.03, 0, h+0.7, 0.06, h+0.7, m.trim)
		box(0, h+0.2, 0, h*0.8, 0.3, h*0.8, m.trim)
		box(0, h+0.1, 0, h*0.84, 0.08, h*0.84, m.belt)
	}
}
