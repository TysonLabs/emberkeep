package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/view"
)

// The camera (#641): behind and above the player, the game's only view on
// foot. A wall brings it in and it goes back out when there is room, both
// smoothly, and it is never in a wall or behind one.

const (
	// camInTime and camOutTime are how fast it goes in and out: the seconds
	// in which it covers about two thirds of the way.
	camInTime  = 0.04
	camOutTime = 0.25
	// camJump is how far the eye must move in a frame for the camera to be
	// put in its place at once, in blocks: the player was put elsewhere.
	camJump = 6.0
	// ownFadeFar and ownFadeNear are the distances from the camera to the
	// player's head at which the body starts to fade, and is gone, in blocks.
	// Nearer than that it would fill the view.
	ownFadeFar  = 1.8
	ownFadeNear = 1.25
)

// followCam is where the camera is about the player's eye.
type followCam struct {
	on   bool // false until the first frame on foot: it is then put in place at once
	eye  [3]float64
	lift float64 // how far the point it turns about is above the eye
	back float64 // how far behind that point it is
}

// camBack is the way from the player to the camera.
func (g *game) camBack() [3]float64 {
	fx, fy, fz := g.cam.Forward()
	return [3]float64{-float64(fx), -float64(fy), -float64(fz)}
}

// easeCamera lets dt seconds pass for the camera's distance.
func (g *game) easeCamera(dt float64) {
	f := &g.follow
	if g.flying {
		f.on = false
		return
	}
	if f.on && dist(f.eye, g.eye) > camJump {
		f.on = false
	}
	f.eye = g.eye
	at := g.eye
	lift := view.Boom(g.valley, at, [3]float64{0, 1, 0}, boomLift)
	if !f.on {
		f.lift = lift
	}
	f.lift = min(lift, easedBoom(f.lift, lift, dt))
	at[1] += f.lift
	back := view.SoftBoom(g.valley, at, g.camBack(), boomLength)
	if !f.on {
		f.back = back
	}
	f.back = easedBoom(f.back, back, dt)
	f.on = true
}

// easedBoom takes a distance dt seconds of the way to where it should be.
func easedBoom(now, want, dt float64) float64 {
	time := camOutTime
	if want < now {
		time = camInTime
	}
	return want + (now-want)*math.Exp(-max(0, dt)/time)
}

// aim puts the camera where this frame is seen from. On foot that is a point
// above and behind the eye on the line of sight, as far as easeCamera has
// brought it and never past something solid. The middle of the screen is the
// same line whatever the distance, so easing does not move what is aimed at.
func (g *game) aim() {
	if g.flying {
		return
	}
	at, back := g.eye, g.camBack()
	lift := view.Boom(g.valley, at, [3]float64{0, 1, 0}, boomLift)
	if g.follow.on {
		lift = min(lift, g.follow.lift)
	}
	at[1] += lift
	var reach float64
	if g.follow.on {
		reach = view.Boom(g.valley, at, back, g.follow.back)
	} else {
		reach = view.SoftBoom(g.valley, at, back, boomLength)
	}
	g.cam.X, g.cam.Y, g.cam.Z = float32(at[0]+back[0]*reach), float32(at[1]+back[1]*reach), float32(at[2]+back[2]*reach)
}

// ownFade is how far the player's own body has faded out, from 0 whole to 1
// gone, for a camera a wall has brought close to it. A picture asked for from close
// by (-boom) shows it whole.
func (g *game) ownFade() float32 {
	if g.flying || boomLength < ownFadeFar {
		return 0
	}
	d := dist([3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}, g.eye)
	return float32(max(0, min(1, (ownFadeFar-d)/(ownFadeFar-ownFadeNear))))
}
