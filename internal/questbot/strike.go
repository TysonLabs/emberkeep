package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// How far off the robot stands to use a thing that wants a blow (#467): out
// of the way of a shot, and close for a sword.
const (
	shootFrom = 7.0
	swingFrom = 1.5
	fullDraw  = 1000 // ms: every bow is drawn by then
	// strikeFor is how long it tries, in seconds. After it the robot presses
	// the key, which the game takes once it has shown the answer.
	strikeFor = 120.0
)

// strike uses one of a prop's things with the blow the step asks for: the
// weapon that was lent, the skill, and a drawn bow. A robot that only pressed
// the key would wait three minutes for the answer, as no child does.
func (k *keeper) strike(prop string, h *quest.Hit) {
	t, ok := k.nearest(prop)
	if !ok {
		k.toMark(near)
		return
	}
	w, any := progress.TypeByID(h.Weapon)
	if any && k.char.Hand != w {
		if k.char.Has(w) {
			k.sheathe()
			k.ask(proto.SetWeapon{Family: w})
		}
		return // it is being lent
	}
	if !k.fights {
		k.fights = true
		k.handle(proto.Stance{Fighting: true})
	}
	from := shootFrom
	if k.char.Hand == progress.SwordShield {
		from = swingFrom
	}
	if !k.walk([3]float64{t.Pos[0], k.pos[1], t.Pos[2]}, from) {
		return
	}
	k.reached(prop, t.Spot, false, t.Pos)
	k.yaw = math.Atan2(t.Pos[2]-k.pos[2], t.Pos[0]-k.pos[0])
	k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
	s := proto.Strike{Yaw: k.yaw, Point: t.Pos, Target: t.Pos, Seed: uint32(t.Spot)}
	if h.Skill != nil {
		s.Skill = *h.Skill
	}
	if s.Skill == 0 {
		s.Draw = fullDraw
	}
	k.ask(s)
}

// nearest gives the nearest of a prop's things that is still to do.
func (k *keeper) nearest(prop string) (proto.QuestProp, bool) {
	best, far := proto.QuestProp{}, math.Inf(1)
	for t, p := range k.props {
		if t.prop != prop || p.State != proto.PropHere {
			continue
		}
		if d := apart(k.pos, p.Pos); d < far || d == far && t.spot < best.Spot {
			best, far = p, d
		}
	}
	return best, !math.IsInf(far, 1)
}

// call holds the lantern's key beside it, until the step is done.
func (k *keeper) call(prop string) {
	if t, ok := k.nearest(prop); !ok {
		k.toMark(near)
	} else if k.walk(t.Pos, near) {
		k.reached(prop, t.Spot, false, t.Pos)
		k.ask(proto.HoldKey{On: true})
	}
}
