package main

import rl "github.com/gen2brain/raylib-go/raylib"

// buildRepeat is the time between edits while a mouse button is held in
// build mode, in seconds: 5 a second, for both breaking and placing (#280,
// design decision 3).
const buildRepeat = 0.2

// holdRepeat turns one mouse button into edits: one at once on a press, and
// one every buildRepeat while the button stays down. The wait keeps what is
// left of it from frame to frame, so the rate is the same at any frame
// rate. The zero value is a button that is up.
type holdRepeat struct {
	held bool    // the button has been down since a press that acted
	wait float64 // seconds until the next edit while it stays down
}

// step takes one frame of dt seconds. pressed says the button went down
// since the last frame, also if it came up again before this frame; down
// says it is down now. It reports whether to edit in this frame.
//
// At most one edit is made in a frame. After a stall longer than
// buildRepeat the missed edits are dropped: the next one comes buildRepeat
// later, not in a burst.
func (r *holdRepeat) step(pressed, down bool, dt float64) bool {
	if pressed {
		r.held, r.wait = down, buildRepeat
		return true
	}
	if !down || !r.held {
		*r = holdRepeat{}
		return false
	}
	if !(dt > 0) {
		return false // no time passed, or a time that is not a number
	}
	if r.wait -= dt; r.wait > 0 {
		return false
	}
	if r.wait += buildRepeat; r.wait <= 0 {
		r.wait = buildRepeat // more than one was missed
	}
	return true
}

// takeClicks says which of the left and right mouse buttons went down since
// the last call. It is called once a frame. The library sees a button as
// down only if it is down when the frame begins, and on some systems a
// quick click is pressed and let go between two frames: the system's own
// record of presses (osClicks) catches those.
func takeClicks() [2]bool {
	left, right := osClicks()
	return [2]bool{
		left || rl.IsMouseButtonPressed(rl.MouseButtonLeft),
		right || rl.IsMouseButtonPressed(rl.MouseButtonRight),
	}
}
