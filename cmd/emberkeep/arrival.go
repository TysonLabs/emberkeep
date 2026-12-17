package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Every arrival in another world, both ways, ends in a fade from black, so
// the new world is not seen coming in chunk by chunk. See issue #84.
const (
	arrivalFade = 0.3 // seconds the fade from black takes
	// arrivalWait is the longest the screen stays black for a world that
	// is slow to draw: then it fades in all the same.
	arrivalWait = 3.0
)

// arrival is the black over the screen as the player comes into a world.
type arrival struct {
	dark   bool    // the new world is not drawn yet: the screen is black
	waited float64 // seconds it has been black
	left   float64 // seconds of the fade still to go
}

// begin makes the screen black: the player is in another world.
func (a *arrival) begin() { *a = arrival{dark: true} }

// pass lets time pass. ready says the new world is drawn and play goes on:
// the fade then begins.
func (a *arrival) pass(dt float64, ready bool) {
	if !(dt > 0) {
		return
	}
	if a.dark {
		a.waited += dt
		if ready || a.waited >= arrivalWait {
			a.dark, a.left = false, arrivalFade
		}
		return
	}
	a.left = max(0, a.left-dt)
}

// cover gives how black the screen is, from 0 to 1.
func (a arrival) cover() float64 {
	if a.dark {
		return 1
	}
	return a.left / arrivalFade
}

// draw lays the black over the world, under the HUD.
func (a arrival) draw() {
	c := a.cover()
	if c <= 0 {
		return
	}
	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), rl.NewColor(0, 0, 0, uint8(c*255+0.5)))
}
