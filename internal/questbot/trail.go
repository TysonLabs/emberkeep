package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// How the robot follows a thing that leads the way, and goes a way on which it
// may slip (#473).

// slipTime is how long after a fall a keeper must be back, in seconds.
const slipTime = 1.0

// after goes after a thing that leads the way: there must be one, and not
// far from where the last keeper to look saw it.
func (k *keeper) after(prop string) {
	b, ok := k.props[thingOf{prop, 1}]
	if !ok {
		if k.p.now-k.stepAt > 2 {
			k.wrong("nothing leads the way: there is no %s", prop)
		}
		return
	}
	k.walk(b.Pos, near)
}

// overRoofs goes to the next lamp of a way on which it may slip, and sees that
// those behind it are lit. It does not know where the floor is, so it is there
// at once: a test of the set piece walks the way. By the second lamp it falls
// off, once, and must be back there.
func (k *keeper) overRoofs(g *quest.Go) {
	if len(k.marks()) == 0 {
		return
	}
	e, _ := k.entry()
	if k.fell > 0 {
		switch {
		case apart(k.pos, k.lamp) <= near:
			k.fell = 0
		case k.p.now-k.fell > slipTime:
			k.wrong("it fell off by %.0f and is still at %.0f", k.lamp, k.pos)
		}
		return
	}
	if g.Lights != "" && k.p.now-k.stepAt > 2 {
		for n := 1; n <= e.Count; n++ {
			if p, ok := k.props[thingOf{g.Lights, n}]; ok && p.State != proto.PropDone && k.p.now-k.acted > 1 {
				k.wrong("%s %d is behind it and dark", g.Lights, n)
			}
		}
	}
	if k.p.now-k.acted < 0.5 {
		return
	}
	k.acted = k.p.now
	if at, ok := k.at(g.Through[min(1, len(g.Through)-1)]); ok && e.Count == 2 && !k.slid && apart(k.pos, at) <= near {
		k.slid, k.fell, k.lamp = true, k.p.now, at
		k.pos[1] -= 6
	} else {
		to := k.marks()[0]
		k.yaw = math.Atan2(to[2]-k.pos[2], to[0]-k.pos[0])
		k.pos = to
	}
	k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
}
