package combat

import (
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// MoveShare gives the share of its speed the body keeps this tick
// (#339), for physics.Input.AttackShare: fluidity's attack.move_share
// while an attack clip plays, and 0 (full speed) otherwise. act is the
// action going (pose.Animator.Acting) and tucked whether a dodge roll has
// taken it over (pose.Animator.Tucked).
//
// An attack clip is one that hits: a blow, a shot or a cast, a basic
// attack's or a skill's, with any of the four weapons. A clip that does
// not hit (the build swing) or loops (a stance) is not an attack, and an
// aimed skill plays no clip until it is fired. A roll takes the attack
// over and is never slowed, and the full speed comes back the tick the
// clip ends, or a move cancel stops it.
func MoveShare(act *pose.Action, tucked bool, f *fluidity.Fluidity) float64 {
	if act == nil || act.NoHit || act.Loop || tucked || f == nil {
		return 0
	}
	return f.Attack.MoveShare
}
