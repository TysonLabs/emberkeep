package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The player comes into a world, at the start and after every travel, only
// when it is ready (#545, and #84 before it): its land is all drawn, and so
// are the plants and the fine detail near the player. Until then it is
// covered, and the controls wait. Then it fades in by itself.
const (
	arrivalFade = 0.3 // seconds the fade into the world takes
	// screenAfter is how long a travel stays plain dark before the loading
	// screen shows: a quick one never shows it.
	screenAfter = 0.6
	// nearWait and nearWaitFirst are the longest the player waits for the
	// plants and the detail near them once the land is drawn, after a
	// travel and at the start: a slow computer still gets in.
	nearWait, nearWaitFirst = 3.0, 8.0
	// wholeFrames is how many frames running everything near must be there.
	// What is missing is looked for as a frame is drawn, so one frame alone
	// may be from before it was.
	wholeFrames = 3
)

// arrival is the cover over the screen as the player comes into a world.
type arrival struct {
	dark   bool    // the world is not ready: it is covered
	first  bool    // it is the start of the game: the loading screen shows at once
	waited float64 // seconds it has been covered
	landed float64 // seconds since all its land was drawn
	whole  int     // frames running that everything near was there
	left   float64 // seconds of the fade still to go
}

// begin covers the screen: the player is in another world.
func (a *arrival) begin() {
	// A benchmark measures the scene as soon as the land is drawn.
	*a = arrival{dark: benchSeconds == 0}
}

// start covers it as the game starts, with the loading screen from the
// first frame.
func (a *arrival) start() { *a = arrival{dark: true, first: true} }

// covered says the world is hidden: the body stays, and the keys and the
// mouse do nothing in it.
func (a arrival) covered() bool { return a.dark }

// screen says whether the loading screen shows.
func (a arrival) screen() bool { return a.dark && (a.first || a.waited >= screenAfter) }

// pass lets time pass. land says all the land is drawn and play goes on,
// near that the plants and detail near the player are there too. It reports
// whether the player has just come in.
func (a *arrival) pass(dt float64, land, near bool) (in bool) {
	if !(dt > 0) {
		return false
	}
	if !a.dark {
		a.left = max(0, a.left-dt)
		return false
	}
	a.waited += dt
	if !land {
		a.landed, a.whole = 0, 0
		return false
	}
	a.landed += dt
	if a.whole++; !near {
		a.whole = 0
	}
	most := nearWait
	if a.first {
		most = nearWaitFirst
	}
	if a.whole < wholeFrames && a.landed < most {
		return false
	}
	a.dark, a.left = false, arrivalFade
	return true
}

// cover gives how much of the world is hidden, from 0 to 1.
func (a arrival) cover() float64 {
	if a.dark {
		return 1
	}
	return a.left / arrivalFade
}

// draw lays the cover over the world, under the HUD.
func (a arrival) draw() {
	c := a.cover()
	if c <= 0 {
		return
	}
	dark := ui.Ground
	dark.A = uint8(c*255 + 0.5)
	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), dark)
}

// comesIn starts play in a world that is ready. The server keeps a player
// from harm until their game first says where they stand, so it says so now,
// though they have not moved.
func (g *game) comesIn() {
	g.settle()
	g.reported[0] = math.NaN()
}
