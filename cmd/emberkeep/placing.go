package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Placing a copy (#296): the nudge keys move the copy one block at a time
// before it is placed, and on the land Ctrl+Z takes back the last copy
// placed, once (the workshop has its own undo).

// nudgeKeys moves the copy while planning: the arrow keys one block away,
// back, left or right as the camera looks (on the axis nearest its way),
// Page Up and Page Down one block up or down.
func (g *game) nudgeKeys(away, back, left, right, up, down bool) {
	if !g.planning() {
		return
	}
	fx, _, fz := g.cam.Forward()
	ahead := nearestAxis(float64(fx), float64(fz))
	side := [3]int{-ahead[2], 0, ahead[0]} // to the right of ahead
	add := func(on bool, d [3]int, sign int) {
		if on {
			for i := range g.nudge {
				g.nudge[i] += sign * d[i]
			}
		}
	}
	add(away, ahead, 1)
	add(back, ahead, -1)
	add(right, side, 1)
	add(left, side, -1)
	add(up, [3]int{0, 1, 0}, 1)
	add(down, [3]int{0, 1, 0}, -1)
	for i := range g.nudge {
		g.nudge[i] = max(-maxNudge, min(maxNudge, g.nudge[i]))
	}
}

// maxNudge is how far the copy can be moved from where the aim puts it,
// in blocks on each axis: the workshop room's width.
const maxNudge = 32

// nearestAxis gives the axis on the ground nearest a way to look: one
// block along x or z.
func nearestAxis(x, z float64) [3]int {
	if math.Abs(x) >= math.Abs(z) {
		if x >= 0 {
			return [3]int{1, 0, 0}
		}
		return [3]int{-1, 0, 0}
	}
	if z >= 0 {
		return [3]int{0, 0, 1}
	}
	return [3]int{0, 0, -1}
}

// planAt gives where a copy goes: where the aim puts it, moved by the
// nudge keys.
func (g *game) planAt() [3]int {
	at := g.target.before
	for i := range at {
		at[i] += g.nudge[i]
	}
	return at
}

// planCopy is where and how the copy in hand goes.
func (g *game) planCopy() build.Copy {
	return build.Copy{At: g.planAt(), Turn: g.turn, Mirror: g.mirror}
}

// rules is what the player's own edits keep to, as the server has it for
// them. count says that the edit may add fittings: then the plot's are
// counted.
func (g *game) rules(count bool) build.Rules {
	r := build.Rules{May: g.may, KeepOut: g.bodies()}
	if count {
		var own func(x, z int) bool // all of a workshop's
		if g.at.realm == proto.Land {
			own = func(x, z int) bool { return g.land.Owner(g.land.HexAt(x, z)) == me }
		}
		r.Fittings = build.FittingsOn(g.valley, own)
	}
	return r
}

// undoCopy asks the server to take back the last copy placed on the land.
func (g *game) undoCopy() {
	if !g.copyPlaced || g.busy() || g.at.realm == proto.Workshop {
		return
	}
	g.copyPlaced = false
	g.tell(proto.Undo{})
	g.say("Took back the copy")
}
