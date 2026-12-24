package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/view"
)

// The aim (#235, section 4; #284): the way the camera looks, which is
// where the reticle in the middle of the screen points, in first and third
// person. In fighting mode in third person the legs follow the movement
// and the upper body turns toward the aim; standing still the hips turn
// toward it; a blow turns the body to face it and goes its way.

// aimState is what the game keeps of the aim.
type aimState struct {
	yaw  float64 // the camera's yaw as the last frame left it, in radians
	seen bool    // yaw has been taken since the game began
	// hipTurn says the hips are turning toward the aim standing still.
	hipTurn bool
	// The blow going: the way it goes and the body faces while it plays,
	// and the body's turn to face it.
	blowYaw  float64
	blowHeld bool
	turn     pose.BlowTurn
}

// aiming says the upper body aims apart from the legs: in fighting mode in
// third person on foot, with the aim twist on in data.
func (g *game) aiming() bool {
	return g.third && !g.flying && g.mode == fighting && pose.AimNow().On()
}

// aimFromCamera takes the aim from the camera (#284). update calls it
// every frame, after the mouse and the turn keys have turned the camera
// and before the body is steered, so the aim is never older than the view
// on the screen: there is no cursor whose last spot could be left behind
// (#271).
func (g *game) aimFromCamera() {
	g.aiml.yaw, g.aiml.seen = float64(g.cam.Yaw), true
}

func finite3(v [3]float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// aimYaw is the aim now, in radians: the camera's way in fighting mode in
// third person, and otherwise the way the body faces (the middle of the
// screen in first person).
func (g *game) aimYaw() float64 {
	if g.aiming() && g.aiml.seen {
		return g.aiml.yaw
	}
	return g.turned
}

// placedAt is where a placed shape lands (#284; skill-shot rules,
// "Aiming"): on the ground under the reticle, held to the skill's maximum
// range, in blocks from the middle of the body. The reticle's line starts
// at the camera and goes the way it looks. Where it meets a block, the
// shape lands there; below the horizon with nothing in the way, where the
// line crosses the level of the feet. Above the horizon (also where a
// block stands in the way up there), or past the range, it lands at the maximum range along the camera's way. It gives
// the point's x and z. No skill is a placed shape yet.
func (g *game) placedAt(maxRange float64) (x, z float64) {
	fx, fy, fz := g.cam.Forward()
	from := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	dir := [3]float64{float64(fx), float64(fy), float64(fz)}
	body := g.player.Pos
	if !(maxRange >= 0) {
		maxRange = 0
	}
	// The camera's way on the ground. Looking straight down it has none:
	// the body's own way stands in.
	way := math.Atan2(dir[2], dir[0])
	if math.Hypot(dir[0], dir[2]) < 1e-9 {
		way = g.turned
	}
	far := [2]float64{body[0] + math.Cos(way)*maxRange, body[2] + math.Sin(way)*maxRange}
	if !finite3(from) || !finite3(dir) || !(dir[1] < -1e-6) {
		return far[0], far[1] // above the horizon, or level with it
	}
	// The line is long enough to pass the range from a camera on its boom.
	reach := maxRange + boomLength + boomLift + physics.Height
	var at [2]float64
	if _, _, hit, ok := view.PickPoint(g.valley, from, dir, reach); ok {
		at = [2]float64{hit[0], hit[2]}
	} else if feet := body[1]; from[1] > feet {
		t := (feet - from[1]) / dir[1]
		at = [2]float64{from[0] + dir[0]*t, from[2] + dir[2]*t}
	} else {
		return far[0], far[1] // the camera is below the feet
	}
	if !(math.Hypot(at[0]-body[0], at[1]-body[2]) <= maxRange) {
		return far[0], far[1]
	}
	return at[0], at[1]
}

// steer sets the way the body should face after the movement keys: while
// a blow plays, the blow's way; standing still, the hips turn toward the
// aim past its start angle. was is the way before the keys, and pushing
// says a movement key is down. It gives the yaw a standing dodge roll
// goes.
func (g *game) steer(was float64, pushing bool, dt float64) {
	if !g.aiming() {
		g.aiml.hipTurn = false
		return
	}
	switch {
	case g.aiml.blowHeld:
		g.bodyAim = g.aiml.blowYaw
	case pushing || g.player.Rolling() > 0:
		g.aiml.hipTurn = false // the legs follow the movement
	default:
		g.bodyAim, g.aiml.hipTurn = pose.HipTurn(was, g.aimYaw(), g.aiml.hipTurn, pose.AimNow(), dt)
	}
}

// aimBlow starts a blow's aim: it goes toward the aim, and the body turns
// to face it if it is more than 20° off. It gives the blow's yaw, for the
// server.
func (g *game) aimBlow() float64 {
	if !g.aiming() {
		g.aiml.blowHeld = false
		return g.turned
	}
	yaw := g.aimYaw()
	g.aiml.turn = pose.StartBlowTurn(g.turned, yaw, pose.AimNow())
	g.aiml.blowYaw, g.aiml.blowHeld = yaw, true
	g.bodyAim = yaw
	return yaw
}

// turnBody moves the drawn body's facing on by dt seconds: through a
// blow's turn, or after bodyAim as before. A blow that ended or a roll
// took over lets the facing go again.
func (g *game) turnBody(dt float64) {
	if g.aiml.blowHeld {
		if act, _, _, _ := g.anim.Acting(); act == nil || g.anim.Tucked() || g.guardRested() || !g.aiming() {
			g.aiml.blowHeld, g.aiml.turn = false, pose.BlowTurn{}
		}
	}
	if g.aiml.turn.On() {
		g.turned, _ = g.aiml.turn.Pass(dt)
		return
	}
	g.turned = pose.Turn(g.turned, g.bodyAim, turnRate, dt)
}

// aimInput is the aim twist's part of the body's input: the aim, to the
// right of the way the body faces.
func (g *game) aimInput(in *pose.Input) {
	if !g.aiming() {
		return
	}
	in.Aim, in.Aiming = view.Wrap(g.aimYaw()-g.turned), true
	in.LookYaw = 0 // the head turns with the neck toward the aim
}
