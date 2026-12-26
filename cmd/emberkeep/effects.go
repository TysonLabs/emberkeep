package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// How the player's own hits look and feel. The effects themselves are in
// cmd/internal/impact, which the playground shares, so what it previews is
// what the game plays. See issues #87, #88 and #131, and "Combat impact"
// in docs/ui.md.

// feel starts the feel of a hit: the player's own, or a creature's on the
// player. With reduced motion on the body does not hold and the view does
// not shake; with Screen shake off the body holds and the view does not
// shake.
func (g *game) feel(k impact.Kind) {
	switch {
	case g.settings.ReducedMotion:
	case !g.shakes():
		g.impact.Hold(k)
	default:
		g.impact.Kick(k)
	}
}

// shakes reports whether the view may shake: Screen shake is on and
// reduced motion is off.
func (g *game) shakes() bool { return !g.settings.NoShake && !g.settings.ReducedMotion }

// glow starts the flash of light of a kind of hit at a place, in blocks.
// Reduced motion keeps it: it is light, not motion. How many shine at
// once is the effects quality's (impact.SetQuality).
//
// At most three bright flashes start in a second (#479, beats.json); one
// of them is kept for a creature's.
func (g *game) glow(k impact.Kind, at [3]float64) {
	if g.thrown.MayFlash(k == impact.Creature) {
		g.glows.Light(k, at)
	}
}

// middle gives the middle of a shape on the ground, at its height.
func middle(s *impact.Shape) [3]float64 {
	var m [3]float64
	if s == nil || len(s.Squares) == 0 {
		return m
	}
	for _, q := range s.Squares {
		m[0] += float64(q[0])
		m[1] += float64(q[1])
		m[2] += float64(q[2])
	}
	n := float64(len(s.Squares))
	half := float64(s.Side) / 2
	return [3]float64{m[0]/n + half, m[1] / n, m[2]/n + half}
}

// What the hits throw up (issue #204). Each hit is seeded from numbers
// every game in the world knows of it, so every player sees the same
// pieces: a player's blow from the seed its striker sent with it (Strike
// and Blow), a creature's attack from its number and the server's time
// of the hit (Landed). A dodge is seen by the one who rolls alone.

// blowSeed gives the seed of a player's blow: from the world, the
// striker, the skill and how many blows the striker has started.
func blowSeed(realm, who, skill int, n uint32) uint32 {
	return impact.HitSeed(int64(realm), int64(who), int64(skill), int64(n))
}

// attackSeed gives the seed of a creature's attack: from the world, the
// creature, its attack and the server's time of the hit, in ms.
func attackSeed(realm, id, attack int, at float64) uint32 {
	return impact.HitSeed(int64(realm), -int64(id), int64(attack), int64(math.Round(at*1000)))
}

// groundNear gives the block whose top is under a point, near a height:
// the colour of the pieces and the material that adds its extras.
func (g *game) groundNear(feet float64) func(x, z float64) world.BlockID {
	return func(x, z float64) world.BlockID {
		bx, bz := int(math.Floor(x)), int(math.Floor(z))
		if y, ok := floorNear(g.valley, bx, bz, feet); ok {
			return g.valley.At(bx, int(y)-1, bz)
		}
		return world.Air
	}
}

// danger reports whether a point on the ground is inside a creature's
// telegraph that shows now: there a player's hit throws less, so the
// telegraph stays easy to read (spec section 4). nil when none shows.
func (g *game) danger() func(x, z float64) bool {
	if len(g.warnings) == 0 {
		return nil
	}
	now := g.sclock.server(g.now())
	ws := append([]warning(nil), g.warnings...)
	return func(x, z float64) bool {
		for i := range ws {
			if !ws[i].quiet && ws[i].t.Covers(now, x, z) {
				return true
			}
		}
		return false
	}
}

// slamLands throws up what a slam in the ground throws, over the shape
// it covers: its pieces, dust and sparks, the flash, the crack ring and
// the ripple. theirs says another keeper struck: it shows fainter (#479).
func (g *game) slamLands(theirs bool, seed uint32, shape *impact.Shape, from [3]float64, yaw float64) {
	if shape == nil || len(shape.Squares) == 0 {
		return
	}
	level := 0
	if !theirs {
		level = g.weaponLevel(me, progress.SwordShield)
	}
	g.thrown.Slam(impact.Hit{Move: impact.MoveSlam, Seed: seed, At: middle(shape), From: from, Facing: yaw,
		Shape: shape, Ground: g.groundNear(from[1]), Danger: g.danger(), Friend: theirs, Level: level})
}

// swingLands throws up what a swing's blade tip throws from the ground,
// at the hit moment: a chip of the ground and its material's extras.
// The tip is read from the body (#204); with no body or no blade, the
// data's place in front of the feet (moves.swing.at_blocks) stands in.
func (g *game) swingLands(theirs bool, seed uint32, feet [3]float64, yaw float64, body *figure.Figure) {
	h := impact.Hit{Move: impact.MoveSwing, Seed: seed, At: feet, From: feet, Facing: yaw,
		Ground: g.groundNear(feet[1]), Danger: g.danger(), Friend: theirs}
	if tip, ok := bladeTip(body); ok {
		h.At, h.Placed = [3]float64{tip[0], feet[1], tip[2]}, true
	}
	g.thrown.Emit(h)
}

// bladeTip gives where a body's blade tip is, or false when it has none.
func bladeTip(body *figure.Figure) ([3]float64, bool) {
	if body == nil || body.Model == nil {
		return [3]float64{}, false
	}
	_, tip, ok := body.BladeLine()
	return tip, ok
}

// swinging reports whether an animator is in a melee basic attack's
// swing at the time its trail is laid: a shot (the Bow, the Fire Staff,
// the Ember Censer's wave, #343) lays no blade trail. A dodge roll that takes the swing over
// stops the trail with the tuck (#202). held is the family of the
// weapon in that body's hand: the player's own, or another keeper's own
// (#356: not the player's). Spin Slash's spin lays one too, round the
// body (#371 S5): its clip reaches nothing itself, its circle hits.
func (g *game) swinging(a *pose.Animator, held progress.Type) bool {
	act, _, _, since := a.Acting()
	w := combat.Of(held)
	melee := act != nil && w != nil && act == w.Basic.Act && act.Reach > 0
	spin := act == pose.Spin && held == progress.SwordShield
	if lookAt(held) != nil {
		return weaponSwings(held, a) // #469
	}
	return (melee || spin) && impact.TrailLays(since) && !a.Tucked()
}

// followTrails moves the swings' trails on by dt seconds: the player's
// own, from the arms in first person or the body in third, and the
// other players', from their bodies.
func (g *game) followTrails(dt float64, arms *figure.FirstPerson, body *figure.Figure) {
	laying := g.swinging(&g.anim, g.inHand())
	var low, tip [3]float64
	ok := false
	switch {
	case arms != nil:
		low, tip, ok = arms.BladeLine()
	case body != nil:
		low, tip, ok = body.BladeLine()
	}
	g.trail.Follow(dt, laying && ok, low, tip)
	if !ok { // a bow: where its string is held
		switch {
		case arms != nil:
			tip, ok = arms.BowNock()
		case body != nil:
			tip, ok = body.BowNock()
		}
	}
	g.tipAt(me, tip, ok)
}

// trails gives the trails to draw in the world: the player's own when
// the body shows, and the other players'.
func (g *game) trails(firstPerson bool) []*impact.Trail {
	var out []*impact.Trail
	if !firstPerson {
		out = append(out, &g.trail)
	}
	for _, o := range g.others {
		o.trail.Friend = true // fainter than the player's own (#479)
		out = append(out, &o.trail)
	}
	return out
}

// dodged throws up the puffs of a dodge roll: at its start behind the
// feet, at its end at them.
func (g *game) dodged(start bool) {
	m := impact.MoveDodgeEnd
	if start {
		m = impact.MoveDodgeStart
	}
	d := g.player.RollDir()
	g.dodges++
	feet := g.player.Pos
	g.thrown.Emit(impact.Hit{Move: m, Seed: blowSeed(g.at.realm, me, -1, g.dodges), At: feet, From: feet,
		Facing: math.Atan2(d[1], d[0]), Ground: g.groundNear(feet[1]), Danger: g.danger()})
}
