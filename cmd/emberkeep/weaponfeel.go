package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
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

// burnFeel remembers the family of a shot that left a burn on a thing.
// The player may change weapons before its later ticks arrive.
type burnFeel struct {
	family progress.Type
	until  float64
}

// ownHitFeel gives how the player's own hit on thing t is felt, and
// false when its source is felt by impact.json's kinds (the Sword &
// Shield).
func (g *game) ownHitFeel(id int, t *seen) (impact.Feel, bool) {
	family, hit := g.whichHit(id, t)
	return impact.FeelOf(family.ID(), hit)
}

// whichHit works out which of the player's hits hurt thing t, keeping
// the family of the shot or spot that caused it rather than assuming
// the weapon the player happens to hold when the Hurt arrives.
func (g *game) whichHit(id int, t *seen) (progress.Type, impact.WeaponHit) {
	now := g.sclock.server(g.now())
	for _, f := range g.flights {
		if f.shot.Who == me && shotCouldHit(f, t, now) {
			g.rememberBurn(id, f.shot.Family, now)
			return f.shot.Family, impact.BasicHit
		}
	}
	for _, s := range g.spots {
		if s.Who != me || s.Heal || s.Patch || now < s.From-shotHitWindow || now > s.Until+shotHitWindow {
			continue
		}
		inside := math.Hypot(t.pos[0]-s.At[0], t.pos[2]-s.At[2]) <= s.Radius+spotMargin
		if s.Length > 0 {
			area := combat.Area{Form: combat.Strip, At: s.At, Length: s.Length, Width: s.Width, Facing: s.Yaw}
			inside = footing.Inside(g.valley, area, t.pos, spotMargin)
		}
		if inside {
			return s.Family, impact.SkillHit
		}
	}
	if b, ok := g.hitBurns[id]; ok {
		if now <= b.until {
			return b.family, impact.BurnHit
		}
		delete(g.hitBurns, id)
	}
	if w := g.fight.Weapon(); w != nil && w.Basic.Shot != nil && w.Basic.Shot.Burn != nil {
		return w.Kind, impact.BurnHit
	}
	return g.inHand(), impact.BasicHit
}

// shotCouldHit reports whether a current or just-ended shot's travelled
// segment reaches this thing. Looking only for any shot made an arrow on
// the other side of the room turn an unrelated spot tick or burn into a
// basic hit.
func shotCouldHit(f *flight, t *seen, now float64) bool {
	if f.ended && now-f.endAt > shotHitWindow {
		return false
	}
	to := f.end
	if !f.ended {
		gone := min(f.shot.Range, max(0, now-f.shot.At)*f.shot.Speed)
		to = f.shot.From
		for i := range to {
			to[i] += f.shot.Dir[i] * gone
		}
	}
	center := t.pos
	center[1] += 1 // shots leave at the middle of a body's two-block height
	wide := 0.0
	if w := combat.Of(f.shot.Family); w != nil && w.Basic.Shot != nil {
		wide = w.Basic.Shot.Width / 2
	}
	return pointSegmentDistance(center, f.shot.From, to) <= spotMargin+wide
}

func pointSegmentDistance(p, from, to [3]float64) float64 {
	var along, length2 float64
	for i := range p {
		d := to[i] - from[i]
		along += (p[i] - from[i]) * d
		length2 += d * d
	}
	share := 0.0
	if length2 > 0 {
		share = max(0, min(1, along/length2))
	}
	closest := from
	for i := range closest {
		closest[i] += (to[i] - from[i]) * share
	}
	return dist(p, closest)
}

func (g *game) rememberBurn(id int, family progress.Type, now float64) {
	w := combat.Of(family)
	if w == nil || w.Basic.Shot == nil || w.Basic.Shot.Burn == nil {
		return
	}
	if g.hitBurns == nil {
		g.hitBurns = map[int]burnFeel{}
	}
	b := w.Basic.Shot.Burn
	g.hitBurns[id] = burnFeel{family: family, until: now + b.Every*float64(b.Ticks) + shotHitWindow}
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
	if e.Who != me || e.By == 0 || e.Heal <= 0 { // a potion and an orb have their own look (#670)
		return
	}
	if f, ok := impact.FeelOf(progress.EmberCenser.ID(), impact.SkillHit); ok {
		g.feelAs(f)
	}
}
