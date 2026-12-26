package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The effects language (#479, docs/animation.md "The four beats"): what
// the game tells the effects of besides where they are. Whose each is, so
// a friend's shows fainter than the player's own; the level of the weapon
// that made it, so it grows; when a blow began and hits, so it plays its
// four beats; and the ground under it, so the ground answers.

// friend says whether a keeper is another than the player.
func friend(who int) bool { return who != me }

// weaponLevel gives the level of the weapon a keeper made an effect with:
// the player's own from their character. Another keeper's is not told to
// this game, so it is 0, not known: their effects show at the first stage.
func (g *game) weaponLevel(who int, f progress.Type) int {
	if friend(who) || f < 0 || f >= progress.Types {
		return 0
	}
	if *castLevelFlag > 0 {
		return *castLevelFlag // for a picture
	}
	return g.progress.Character.Weapons[f].Level
}

// familyOf gives the family of the weapon a keeper holds. One not known
// holds the Sword & Shield, as every keeper starts.
func (g *game) familyOf(who int) progress.Type {
	if who == me {
		return g.inHand()
	}
	if o := g.others[who]; o != nil {
		return o.weapon
	}
	return progress.SwordShield
}

// tellGround gives the effects the ground as it is now: the block under a
// point and where an enemy's telegraph shows.
func (g *game) tellGround() {
	g.thrown.Ground = func(x, y, z float64) world.BlockID { return g.groundNear(y)(x, z) }
	g.thrown.Danger = g.danger()
}

// gatherLook plays the gather of a skill: a little light at the hand
// while the body winds up, in every game. A blow given up takes it away
// (cancelBlowSpots). A drawn arrow has its own (bow_draw).
func (g *game) gatherLook(who int, seed uint32, at [3]float64, yaw float64, place int, f progress.Type, s *combat.Skill) {
	if s == nil || s.Act == nil || s.Draw != nil || place < 1 || !impact.HasAbility("gather_"+f.ID()) {
		return // the basic attack comes too often to announce, and a weapon may have no gather
	}
	from := g.sclock.server(g.now())
	hit := s.Act.HitTime()
	g.blowSpots = append(g.blowSpots, blowSpot{
		look: spotLook{at: at, radius: 1, yaw: yaw, id: int(seed), ability: "gather_" + f.ID(), fxOnly: true, friend: g.faint(who), level: g.weaponLevel(who, f)},
		who:  who, seed: seed, from: from, until: from + hit, follow: true, ride: true, timed: true, began: from, hitAt: hit,
	})
}

// nearMend says whether a mending circle of a friend's is near enough to
// the player to show in full: they need to find it.
func (g *game) nearMend(at [3]float64, radius float64) bool {
	away := math.Hypot(at[0]-g.player.Pos[0], at[2]-g.player.Pos[2]) - radius
	return away <= impact.TunedBeats().Friend.MendFullWithinBlocks
}

// tipAt keeps where a keeper's weapon ends as it is drawn: the blade's or
// the staff's tip, or where a bow's string is held. Their gather plays there.
func (g *game) tipAt(who int, tip [3]float64, ok bool) {
	if !ok {
		delete(g.tips, who)
		return
	}
	if g.tips == nil {
		g.tips = map[int][3]float64{}
	}
	g.tips[who] = tip
}
