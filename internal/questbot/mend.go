package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// kind has the robot win a fight by being nice (#468): it puts the healing
// circle of the weapon it was lent on the nearest thirsty thing. It is false
// when there is nothing to mend, or the circle is not ready: then the robot
// uses its attack, as a child does.
func (k *keeper) kind(m *quest.Mends) bool {
	if m == nil || !k.char.Hand.Built() || k.p.now < k.pours {
		return false
	}
	w := combat.Of(k.char.Hand)
	sk := w.Pick(1)
	if sk == nil || sk.Spot == nil || sk.Spot.Heal <= 0 {
		return false
	}
	best, far := proto.QuestProp{}, math.Inf(1)
	for t, p := range k.props {
		if t.prop != m.Prop || p.State != proto.PropHere {
			continue
		}
		if d := apart(k.pos, p.Pos); d < far || d == far && t.spot < best.Spot {
			best, far = p, d
		}
	}
	if math.IsInf(far, 1) {
		return false
	}
	if !k.fights {
		k.fights = true
		k.handle(proto.Stance{Fighting: true})
	}
	if !k.walk(best.Pos, near) {
		return true
	}
	if k.p.now-k.acted < 0.5 {
		return true // ask would drop it
	}
	k.yaw = math.Atan2(best.Pos[2]-k.pos[2], best.Pos[0]-k.pos[0])
	k.handle(proto.Moved{Pos: k.pos, Yaw: k.yaw, Aim: k.yaw})
	k.ask(proto.Strike{Skill: 1, Yaw: k.yaw, Point: best.Pos, Seed: uint32(best.Spot)})
	k.pours = k.p.now + sk.Wait + 0.5
	return true
}
