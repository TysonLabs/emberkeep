package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What the player's hands and body do for the shapes the later weapons
// share (#469, docs/weapons.md, "Shapes"): a skill held, a second press, a
// combo of the weapon's own, and a move that goes to a place. The server
// does the hits (internal/server/weaponshapes.go).

// holding is a body in a held skill (combat.Held): its clip goes round and
// round between its keys "loop from" and "loop to" until it is let go.
type holding struct {
	s  *combat.Skill
	n  int     // the skill's place
	at float64 // seconds since the clip began
	// soon is one let go before its hit, whose clip has a place to go on
	// from (pose.Action.LetsGo): it goes there at the hit.
	soon bool
}

// startHold gives the hold of a skill whose clip has just started.
func startHold(s *combat.Skill, n int) holding {
	if s == nil || s.Held == nil {
		return holding{}
	}
	return holding{s: s, n: n}
}

// on says whether the body holds the skill now.
func (h *holding) on(a *pose.Animator) bool {
	if h.s == nil {
		return false
	}
	act, _, _, _ := a.Acting()
	return act == h.s.Act && !a.Tucked()
}

// pass moves the hold on. It ends by itself at the skill's most.
func (h *holding) pass(a *pose.Animator, dt float64) {
	if h.s == nil {
		return
	}
	if !h.on(a) {
		*h = holding{}
		return
	}
	if h.at += dt; h.at >= h.s.Act.HitTime()+h.s.Held.Most || h.soon && h.at >= h.s.Act.HitTime() {
		h.let(a)
		return
	}
	a.Hold(h.s.Act.Round(h.at))
}

// letFade is the crossfade to where a held clip goes on from, in seconds.
const letFade = 0.05

// let lets the clip run on to its end from where it is, or from its own key
// for that.
func (h *holding) let(a *pose.Animator) {
	if h.s != nil {
		if at, ok := h.s.Act.LetsGo(); !ok {
			a.Let()
		} else if h.at < h.s.Act.HitTime() {
			h.soon = true
			return
		} else {
			a.Continue(h.s.Act, at, letFade)
		}
	}
	*h = holding{}
}

// holdWork is a frame of a held skill: down says whether a button that holds
// one is down. Letting go is told to the server.
func (g *game) holdWork(down bool) {
	if down || g.held1.soon || !g.held1.on(&g.anim) {
		return
	}
	g.tell(proto.Hold{Skill: g.held1.n})
	g.held1.let(&g.anim)
}

// stopHold ends a held skill at once, as a dodge roll does, and says whether
// one was going: the server is told then. One whose hit has not come costs no
// wait.
func (g *game) stopHold() bool {
	if !g.held1.on(&g.anim) {
		g.held1 = holding{}
		return false
	}
	if g.held1.at < g.held1.s.Act.HitTime() {
		g.fight.Refund(g.held1.n)
	} else {
		g.blowHit = 0 // it has landed, wherever in its round the clip is
	}
	g.anim.Let()
	g.held1 = holding{}
	g.cancelBlowSpots(me, g.blowSeed)
	return true
}

// heldShare is the share of its speed the body keeps in a held skill, and
// whether it is in one.
func (g *game) heldShare() (float64, bool) {
	if !g.held1.on(&g.anim) {
		return 0, false
	}
	return max(1e-3, g.held1.s.Held.Walk), true // 0 would say that nothing slows it
}

// ownStep gives the blow a basic attack starts with a weapon that has a combo
// of its own (combat.Weapon.Steps), and its step.
func (g *game) ownStep(s *combat.Skill) (int, *combat.Skill) {
	step, next := g.fight.NextStep(max(0, g.now()-g.comboEnds))
	if next == nil {
		return combat.StepSlash, s
	}
	g.comboEnds = g.now() + next.Act.Length()
	return step, next
}

// placeMove turns a blow whose move goes to a place there (combat.Move.To),
// and gives the skill with that move.
func (g *game) placeMove(s *combat.Skill) *combat.Skill {
	if s.Again != nil {
		g.pressFrom = g.player.Pos
	}
	if s.Move == nil || s.Move.To == "" {
		return s
	}
	to := g.pressFrom
	if s.Move.To == combat.ToAim {
		to = g.spotAt(s.Move.Blocks)
	}
	c := *s
	c.Move, g.blowYaw = s.Move.Toward(g.player.Pos, to, g.blowYaw)
	return &c
}

// ofBlow says whether a clip is that of the player's blow: the shape of a
// blow that has a ground of its own keeps its clip's name.
func (g *game) ofBlow(act *pose.Action) bool {
	return act != nil && g.blowShape != nil && (act == g.blowShape || act.Name == g.blowShape.Name)
}

// strikesGround says whether a body's clip is a blow that lands on a ground of
// its own: by its clip's reach, or by its skill's data for a later weapon,
// whose clips have none.
func strikesGround(f progress.Type, act, shape *pose.Action) bool {
	return act.Reach > 0 || lookAt(f) != nil && shape != nil && shape.Reach > 0 && act.Name == shape.Name
}

// pressOf gives the skill another keeper's blow is: its second press has a
// skill of its own.
func pressOf(s *combat.Skill, e proto.Blow) *combat.Skill {
	if s != nil && e.Press > 0 && s.Again != nil {
		return s.Again.Skill
	}
	return s
}

// aimedShapes gives the ground of an aimed skill that is one of these shapes.
func (g *game) aimedShapes(s *combat.Skill, add func(combat.Area)) {
	at, yaw := g.player.Pos, g.aimYaw()
	if l := lookAt(g.inHand()); l != nil && l.aims != nil {
		l.aims(g, s, add)
	}
	switch {
	case s.Skips != nil:
		sin, cos := math.Sincos(yaw)
		for i := range s.Skips.Count {
			d := s.Skips.Apart * float64(i+1)
			add(combat.Area{Form: combat.Circle, At: [3]float64{at[0] + cos*d, at[1], at[2] + sin*d}, Radius: s.Skips.Radius})
		}
	case s.Spot != nil && s.Spot.Fan != nil:
		add(combat.Area{Form: combat.Sector, At: at, Radius: s.Spot.Fan.Reach, Arc: s.Spot.Fan.Arc, Facing: yaw})
	case s.Move != nil && s.Move.To == combat.ToAim:
		add(combat.Area{Form: combat.Circle, At: g.spotAt(s.Move.Blocks), Radius: max(s.Around, 1)})
	}
}

// again keeps a raised or a laid thing told of again: a wall that walks
// (combat.Walks) is told of where it is now, and stays as high as it stood. It
// is no wall for the body then: the server puts nobody out of its way.
func (l *laidSeen) again(e proto.Laid) {
	l.moves = l.moves || l.Pos != e.Pos
	l.Laid = e
}
