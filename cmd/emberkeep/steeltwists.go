package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twists of the Sword & Shield and the Bow in the game (#481,
// docs/skills.md, "Twists"): what the player's own body does for them, and
// which look each shape of a skill has. steeldraw.go draws the looks.

// twistID names the Twist or mastery a number of proto.TwistLook is, by its
// id in data/weapons, or "" for none.
func twistID(f progress.Type, look int) string {
	if look <= 0 {
		return ""
	}
	if c := combat.Of(f).Choice(combat.Pick{At: look / 16, Choice: look % 16}); c != nil {
		return c.ID
	}
	return ""
}

// skillTwist names the Twist that made a skill what it is, or "". The skill
// says which weapon it is of by its id: the same place and choice is
// another Twist on another weapon.
func skillTwist(s *combat.Skill) string {
	if s == nil || s.Twist.Choice == 0 {
		return ""
	}
	for _, f := range progress.AllBuilt() {
		w := combat.Of(f)
		if w != nil && slices.ContainsFunc(w.Skills, func(o combat.Skill) bool { return o.ID == s.ID }) {
			return twistID(f, proto.TwistLook(s.Twist.At, s.Twist.Choice))
		}
	}
	return ""
}

// turning is a body that goes on turning round after its first turn
// (Spinning Top): its clip plays the turn again until none is left.
type turning struct {
	s    *combat.Skill
	left int // turns still to start
}

// startTurns gives the turns of a skill whose clip has just started.
func startTurns(s *combat.Skill) turning {
	if s == nil || s.Turns() < 2 {
		return turning{}
	}
	return turning{s: s, left: s.Turns() - 1}
}

// on says whether the body is in the turns now.
func (t *turning) on(a *pose.Animator) bool {
	if t.s == nil {
		return false
	}
	act, _, _, _ := a.Acting()
	return act == t.s.Act && !a.Tucked()
}

// turnFade is how long the body blends from one turn into the next, in
// seconds.
const turnFade = 0.06

// pass starts the next turn at its time, or forgets the turns once the clip
// has ended or something else has the body.
func (t *turning) pass(a *pose.Animator) {
	if t.s == nil {
		return
	}
	if !t.on(a) {
		*t = turning{}
		return
	}
	_, _, _, since := a.Acting()
	if hit := t.s.Act.HitTime(); t.left > 0 && since >= hit+t.s.TurnEvery() {
		t.left--
		a.Continue(t.s.Act, max(hit, since-t.s.TurnEvery()), turnFade)
	}
}

// stopTurns ends the player's own turns still to come, as a dodge roll
// does, and says whether there were any: the server is told then.
func (g *game) stopTurns() bool {
	was := g.turns.left > 0 && g.turns.on(&g.anim)
	g.turns = turning{}
	if was {
		g.cancelBlowSpots(me, g.blowSeed)
	}
	return was
}

// readyBow keeps that the next arrow needs no draw (Eagle Hop), from a leap
// that starts now.
func (g *game) readyBow(s *combat.Skill) {
	if s != nil && s.Move != nil && s.Move.Ready > 0 {
		g.bowReady = g.sclock.server(g.now()) + s.Act.HitTime() + s.Move.Ready
	}
}

// readyDraw lets a draw start at its full after an Eagle Hop, until one
// arrow is let go.
func (g *game) readyDraw() {
	if g.sclock.server(g.now()) < g.bowReady && g.draw.skill != nil {
		g.draw.held = g.draw.skill.Draw.Full - 1e-3 // a frame more is full, with its glint
	}
}

// wingTime is how long an Eagle Hop's wings show, in seconds.
const wingTime = 0.7

// twistDash shows what a Twist adds to a dash back: an Eagle Hop's wings
// ride on the keeper's back.
func (g *game) twistDash(who int, seed uint32, at [3]float64, yaw float64, s *combat.Skill) {
	if skillTwist(s) != "eagle_hop" {
		return
	}
	from := g.sclock.server(g.now())
	g.blowSpots = append(g.blowSpots, blowSpot{look: spotLook{at: at, radius: 1, yaw: yaw, id: int(seed), look: "eagle_hop", patch: true, friend: g.faint(who), faint: g.faint(who)},
		who: who, seed: seed, from: from, until: from + wingTime, follow: true, ride: true})
}

// shapeOf gives the ground another keeper's blow hits as it lands: its
// clip's, or its own size (The Whole Keep).
func shapeOf(s *combat.Skill) *pose.Action {
	if s.Size != nil || s.Act.Reach == 0 { // a later weapon's clip has no reach of its own (#469)
		return s.Shape()
	}
	return s.Act
}

// twistsOf gives the Twists on the weapon of a family a keeper holds.
func (g *game) twistsOf(who int, f progress.Type) progress.Twists {
	if who == me {
		return g.progress.Character.TwistsOn(progress.Built(), f)
	}
	if o := g.others[who]; o != nil {
		return o.twists
	}
	return progress.Twists{}
}

// guardLook names the Twist of a keeper's raised shield.
func (g *game) guardLook(who int) string { return skillTwist(g.guardSkill(who)) }
