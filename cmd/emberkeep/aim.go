package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/view"
)

// The aim (#235, section 4, and the engineering answer 5): in third person
// the point on the ground under the cursor; in first person the middle of
// the screen, which is where the body faces. In fighting mode in third
// person the legs follow the movement and the upper body turns toward the
// aim; standing still the hips turn toward it; a blow turns the body to
// face it and goes its way.

// aimState is what the game keeps of the aim.
type aimState struct {
	yaw  float64 // the way to the aim from the body, in radians; 0 until seen
	seen bool    // the cursor has been on the world since fighting mode began
	// hipTurn says the hips are turning toward the aim standing still.
	hipTurn bool
	// The blow going: the way it goes and the body faces while it plays,
	// and the body's turn to face it.
	blowYaw  float64
	blowHeld bool
	turn     pose.BlowTurn
	// camera: the right button is held, so the cursor is hidden and the
	// character faces the camera. The aim is then the camera's way.
	camera bool
}

// aimReach is how far the cursor's ray looks for the ground, in blocks.
const aimReach = 96

// aiming says the upper body aims apart from the legs: in fighting mode in
// third person on foot, with the aim twist on in data.
func (g *game) aiming() bool {
	return g.third && !g.flying && g.mode == fighting && pose.AimNow().On()
}

// aimAtGround takes the aim from the cursor's ray (lookAt's): the point on
// the ground under it, the top of the block the ray meets, or where the
// ray crosses the level of the feet. Above the horizon with nothing in
// the way, the ray's own way. A point under the body keeps the aim.
func (g *game) aimAtGround() {
	from, dir := g.rayFrom, g.rayDir
	if !finite3(from) || !finite3(dir) {
		return
	}
	var at [2]float64
	if hit, _, ok := view.Pick(g.valley, from, dir, aimReach); ok {
		at = [2]float64{float64(hit[0]) + 0.5, float64(hit[2]) + 0.5}
	} else if feet := g.player.Pos[1]; dir[1] < -1e-6 && from[1] > feet {
		t := (feet - from[1]) / dir[1]
		at = [2]float64{from[0] + dir[0]*t, from[2] + dir[2]*t}
	} else if math.Hypot(dir[0], dir[2]) > 1e-9 {
		g.aiml.yaw, g.aiml.seen = math.Atan2(dir[2], dir[0]), true
		return
	} else {
		return
	}
	dx, dz := at[0]-g.player.Pos[0], at[1]-g.player.Pos[2]
	if math.Hypot(dx, dz) < physics.HalfWidth {
		return // under the body: no way to it
	}
	g.aiml.yaw, g.aiml.seen = math.Atan2(dz, dx), true
}

func finite3(v [3]float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// aimYaw is the aim now, in radians: the cursor's in fighting mode in third
// person, and otherwise the way the body faces (the middle of the screen
// in first person). While the right button turns the character with the
// camera, the aim is the camera's way. The cursor hidden while the left
// button turns only the camera keeps the last aim; when the cursor comes
// back, the aim is what it points at in the new view (aimFromCursor).
func (g *game) aimYaw() float64 {
	if g.aiming() && g.aiml.camera {
		return float64(g.cam.Yaw)
	}
	if g.aiming() && g.aiml.seen {
		return g.aiml.yaw
	}
	return g.turned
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
		if act, _, _, _ := g.anim.Acting(); act == nil || g.anim.Tucked() || !g.aiming() {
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

// aimFromCursor takes the aim from the free cursor at x, y, in pixels on a
// screen of a size, in the view as the camera is now (#271). It runs every
// frame the cursor is free in fighting mode, so the aim follows the
// cursor's ray as the camera moves under a still cursor, and when a held
// button is let go and the cursor is put back at its spot. onWorld is
// false while the cursor is on the bar: then the aim stays. The aim the
// right button gave, the camera's way, stays the aim until the cursor
// aims, so letting go never snaps back to the spot before the turn. Only
// the aim changes: what a click acts on is as before.
func (g *game) aimFromCursor(x, y, width, height float64, onWorld bool) {
	if !g.aiming() {
		return
	}
	if g.aiml.camera {
		g.aiml.yaw, g.aiml.seen, g.aiml.camera = float64(g.cam.Yaw), true, false
	}
	if onWorld {
		keep, from, dir := g.target, g.rayFrom, g.rayDir
		g.aimAtPointer(x, y, width, height)
		g.target, g.rayFrom, g.rayDir = keep, from, dir
	}
}
