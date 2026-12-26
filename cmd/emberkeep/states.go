package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A keeper's raised shield and ward (#371, S3, docs/skills.md): the
// server tells every game of them (Guarded, Warded), and each game shows
// them under the keeper until design draws their own effects (S5): a gold
// half-circle in front for a raised shield, and a small sky-blue circle at
// the feet for a ward. The player's own ward shows beside their health.

// guardSeen is a raised shield as a game knows it: up from from to until,
// in server seconds, covering arc (radians, its whole width) round the
// way its keeper faces.
type guardSeen struct {
	from, until, arc float64
}

// wardSeen is a ward as a game knows it: left harm it takes, until a
// server moment.
type wardSeen struct {
	left  int
	until float64
}

// guardRadius is how far the raised shield's half-circle reaches in front
// of the feet, in blocks (docs/skills.md: "a gold half-circle of 2
// blocks").
const guardRadius = 2.0

// wardRadius is the radius of a ward's circle at a keeper's feet.
const wardRadius = 0.9

// raiseGuard shows the player's own raised shield from its hit, as the
// server will (Guarded tells the same), so the walk slows at once.
func (g *game) raiseGuard(s *combat.Skill) {
	if s == nil || s.Guard == nil {
		return
	}
	from := g.sclock.server(g.now()) + s.Act.HitTime()
	if g.guards == nil {
		g.guards = map[int]guardSeen{}
	}
	g.guards[me] = guardSeen{from: from, until: from + s.Guard.Seconds, arc: s.Guard.Arc}
}

// lowerGuard takes the player's own raised shield down, as a dodge roll
// does, and says whether it was up or still to come.
func (g *game) lowerGuard() bool {
	gs, ok := g.guards[me]
	delete(g.guards, me)
	return ok && g.sclock.server(g.now()) < gs.until
}

// guarding says whether the player's own shield is up now.
func (g *game) guarding() bool {
	gs, ok := g.guards[me]
	now := g.sclock.server(g.now())
	return ok && now >= gs.from && now < gs.until
}

// guardClip is the clip that raises the shield, or nil.
func guardClip() *pose.Action {
	for _, s := range combat.Of(progress.SwordShield).Skills {
		if s.Guard != nil {
			return s.Act
		}
	}
	return nil
}

// holdGuard keeps a keeper's body behind the raised shield for as long as
// it guards them: the clip is shorter than the guard, so it waits at the
// end of its strike and lowers the shield when the guard ends. out says
// the shield is in the hand. A blow or a roll takes the body as always.
func (g *game) holdGuard(who int, a *pose.Animator, out bool) {
	gs, ok := g.guards[who]
	if ok && out && who != me {
		raiseOther(gs, a, g.sclock.server(g.now())) // #635
	}
	act, _, _, since := a.Acting()
	if act == nil || act != guardClip() {
		return
	}
	if who == me && g.shield.up {
		gs, ok = guardSeen{until: math.Inf(1)}, true
	}
	if !ok || !out || a.Tucked() || g.sclock.server(g.now()) >= gs.until {
		a.Let()
		return
	}
	if at := act.WindUp + act.Strike; since >= at {
		a.Hold(at)
	}
}

// guardRested says the player's own shield is held up past the length of
// its clip: the blow itself is over, so the next one may start, and the
// body turns freely, as if the clip had ended. A held block (#635) is no
// blow at all.
func (g *game) guardRested() bool {
	act, _, _, since := g.anim.Acting()
	return act != nil && act == guardClip() && (g.shield.up || since+g.anim.HeldFor() >= act.Length())
}

// guardShare is the share of its speed the body keeps while the shield
// is up: the attack share, as for a blow (docs/skills.md, Raise Shield), or
// a held block's own.
func (g *game) guardShare() float64 {
	if g.shield.up {
		return fluidity.Tuned().Block.MoveShare
	}
	if !g.guarding() {
		return 0
	}
	return fluidity.Tuned().Attack.MoveShare
}

// learnGuarded keeps a raised shield the server tells of. One whose
// until is not after its from is lowered.
func (g *game) learnGuarded(e proto.Guarded) {
	was, known := g.guards[e.Who]
	if !finite(e.From) || !finite(e.Until) || e.Until <= e.From {
		if e.Who == me && known && was.from > g.sclock.server(g.now()) {
			return // of the held block that this Raise Shield ended
		}
		delete(g.guards, e.Who)
		if o := g.others[e.Who]; o != nil && known && heldGuard(was.from, was.until) {
			if act, _, _, _ := o.anim.Acting(); act != nil && act == guardClip() && !o.anim.Tucked() {
				o.anim.StopOver(blockLower)
			}
		}
		return
	}
	arc := 0.0
	if heldGuard(e.From, e.Until) {
		if e.Who == me {
			return // this game shows its own block at once (g.shield)
		}
	} else if s := g.guardSkill(e.Who); s != nil {
		arc = s.Guard.Arc
	}
	if g.guards == nil {
		g.guards = map[int]guardSeen{}
	}
	g.guards[e.Who] = guardSeen{from: e.From, until: e.Until, arc: arc}
}

// guardSkill gives the skill with a guard of the weapon a keeper holds,
// for the width of its half-circle.
func (g *game) guardSkill(who int) *combat.Skill {
	if who != me && g.others[who] == nil {
		return nil
	}
	f := g.familyOf(who)
	w := combat.Of(f).Twisted(g.twistsOf(who, f)) // an Umbrella is another shield (#481)
	for i := range w.Skills {
		if w.Skills[i].Guard != nil {
			return &w.Skills[i]
		}
	}
	return nil
}

// learnWarded keeps what is left of a ward the server tells of.
func (g *game) learnWarded(e proto.Warded) {
	if e.Left <= 0 || !finite(e.Until) {
		delete(g.wards, e.Who)
		return
	}
	if g.wards == nil {
		g.wards = map[int]wardSeen{}
	}
	g.wards[e.Who] = wardSeen{left: e.Left, until: e.Until}
}

// wardLeft gives what a keeper's ward still takes at a server moment, 0
// for none.
func (g *game) wardLeft(who int, now float64) int {
	if w, ok := g.wards[who]; ok && now < w.until {
		return w.left
	}
	return 0
}

// shownVitals gives the player's health as the HUD shows it, with their
// ward and the states the shared parts gave them now.
func (g *game) shownVitals() vitals {
	v := g.vitals
	v.states = g.stateWords()
	v.soothed = g.soothedNow(g.now())
	v.ward = g.wardLeft(me, g.sclock.server(g.now()))
	return v
}

// statesAt gives the shapes of the raised shields and wards to draw at a
// server moment, under their keepers, and forgets those over.
func (g *game) statesAt(now float64) []spotLook {
	var out []spotLook
	where := func(who int) ([3]float64, float64, bool) {
		if who == me {
			return g.player.Pos, g.turned, true
		}
		if o := g.others[who]; o != nil {
			return o.shown, o.turned, true
		}
		return [3]float64{}, 0, false
	}
	for who, gs := range g.guards {
		if now >= gs.until {
			delete(g.guards, who)
			continue
		}
		at, yaw, ok := where(who)
		if !ok || now < gs.from || !(gs.arc > 0) {
			continue
		}
		out = append(out, spotLook{at: at, radius: guardRadius, yaw: yaw, arc: gs.arc / 2, patch: true,
			age: now - gs.from, life: gs.until - gs.from, id: who, ability: shieldRaise, look: g.guardLook(who),
			friend: g.faint(who), faint: g.faint(who), level: g.weaponLevel(who, progress.SwordShield)})
	}
	for who, w := range g.wards {
		if now >= w.until {
			delete(g.wards, who)
			continue
		}
		if at, _, ok := where(who); ok {
			out = append(out, spotLook{at: at, radius: wardRadius, heal: true, patch: true, ward: true, id: who, ability: emberWard,
				friend: g.faint(who), faint: g.faint(who) && !g.nearMend(at, wardRadius)})
		}
	}
	return out
}
