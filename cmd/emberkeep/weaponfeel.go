package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The hit-stop and the shake of the player's own hits with a starter
// weapon (#356): each weapon's are its own, in data/effects/feel.json.
// The server's Hurt does not say which of the player's hits it was, so
// the game works it out from what it knows: one of the player's shots
// flying or just stopped is the basic attack's hit, one of the player's
// harming circles over the thing is a tick of the skill, and with
// neither it is the burn the basic attack left. The Sword & Shield's are
// impact.json's kinds, as before.

// shotHitWindow is how long after one of the player's shots stopped a
// hurt is still its hit, in seconds: the Hurt and the ShotEnded come in
// the same server tick, but a frame or two apart here.
const shotHitWindow = 0.3

// spotMargin is how far outside a circle's edge a thing may stand and be
// hurt by it, in blocks: the server measures to the thing, this game to
// its drawn place.
const spotMargin = 1.5

// ownHitFeel gives how the player's own hit on thing t is felt, and
// false when the weapon in hand is felt by impact.json's kinds (the
// Sword & Shield).
func (g *game) ownHitFeel(t *seen) (impact.Feel, bool) {
	return impact.FeelOf(g.inHand().ID(), g.whichHit(t))
}

// whichHit works out which of the player's hits hurt thing t.
func (g *game) whichHit(t *seen) impact.WeaponHit {
	now := g.sclock.server(g.now())
	for _, f := range g.flights {
		if f.shot.Who == me && (!f.ended || now-f.endAt <= shotHitWindow) {
			return impact.BasicHit
		}
	}
	for _, s := range g.spots {
		if s.Who != me || s.Heal || s.Patch || now < s.From-shotHitWindow || now > s.Until+shotHitWindow {
			continue
		}
		if math.Hypot(t.pos[0]-s.At[0], t.pos[2]-s.At[2]) <= s.Radius+spotMargin {
			return impact.SkillHit
		}
	}
	if w := g.fight.Weapon(); w != nil && w.Basic.Shot != nil && w.Basic.Shot.Burn != nil {
		return impact.BurnHit
	}
	return impact.BasicHit
}

// feelAs starts the hit-stop and the shake of a hit felt as f, under the
// same settings as feel: none with Reduced motion, the hold alone with
// Screen shake off.
func (g *game) feelAs(f impact.Feel) {
	switch {
	case g.settings.ReducedMotion:
	case !g.shakes():
		g.impact.HoldWith(f)
	default:
		g.impact.KickWith(f)
	}
}

// healFelt feels a heal of the player's: Ring of Embers' (the only
// healing skill, #343), soft by feel.json.
func (g *game) healFelt(e proto.Mended) {
	if e.Who != me || e.Heal <= 0 {
		return
	}
	if f, ok := impact.FeelOf(progress.EmberCenser.ID(), impact.SkillHit); ok {
		g.feelAs(f)
	}
}
