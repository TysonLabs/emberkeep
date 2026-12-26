package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The placeholder downed pose of Sparring (design, #177, 17 December
// 2026), until a drawn one comes: over 250 ms the body lowers 0.4 blocks
// to a sit, tipped 10° back with the arms down; while down it sways ±3°
// on a 1.6 s loop; getting up is the reverse over 300 ms. Reduced motion
// keeps the sit and drops the sway. It is laid over whatever the body's
// animator gives, so nothing in internal/pose changes. In first person the
// view lowers with the body. See "Sparring" in docs/ui.md.
const (
	downIn   = 0.25 // seconds to sit
	downOut  = 0.3  // seconds to get up
	downDrop = 0.4  // blocks the hips lower
	swayLoop = 1.6  // seconds
)

var (
	downTilt = 10 * math.Pi / 180 // the torso tips back
	swayMost = 3 * math.Pi / 180  // the sway, each way
	// The legs fold so the hips lower downDrop with the feet under them:
	// the thighs swing forwards a and the shins fold back 2a, so the hip
	// is (thigh+shin)·cos a above the ankle.
	downThigh = math.Acos(1 - downDrop/(pose.Standard.Thigh+pose.Standard.Shin))
)

// fall is another player who is down, or getting up: when, in this game's
// seconds. up counts only once rising.
type fall struct {
	down, up float64
	rising   bool
	opens    float64 // when their Hearth-Bubble opens, 0 for none (hearthbubble.go)
}

// fallenOf gives another player's fall, or nil. It is safe on a nil run.
func (s *sparring) fallenOf(who int) *fall {
	if s == nil {
		return nil
	}
	return s.fallen[who]
}

// downShare gives how far into the sit the body is at now: it sits from
// down over 250 ms with an ease-out, stays, and once rising goes back
// from up over 300 ms, from where it was.
func downShare(now, down, up float64, rising bool) float64 {
	sat := func(t float64) float64 { return easeOut((t - down) / downIn) }
	if !rising || now < up {
		if now < down {
			return 0
		}
		return sat(now)
	}
	t := min(1, (now-up)/downOut)
	return sat(up) * (1 - t*t*(3-2*t))
}

// swayAngle gives the sway while down, at now: ±3° on a 1.6 s loop, as
// much as the body is in the sit. Reduced motion (still) has none.
func swayAngle(now, down, share float64, still bool) float64 {
	if still || share <= 0 {
		return 0
	}
	return swayMost * share * math.Sin(2*math.Pi*(now-down)/swayLoop)
}

// fallSway gives the sway of a fall. Once the body starts rising, the
// angle it had then reverses with the rest of the pose instead of carrying
// on around the sway loop.
func fallSway(now, down, up, share float64, rising, still bool) float64 {
	if rising && now >= up {
		now = up
	}
	return swayAngle(now, down, share, still)
}

// downPose lays the sit over a pose, share of the way, with a sway.
func downPose(p pose.Pose, share, sway float64) pose.Pose {
	share = max(0, min(share, 1))
	if share == 0 {
		return p
	}
	to := func(v *float64, want float64) { *v += (want - *v) * share }
	// Folding by downThigh*share would not lower the feet by
	// downDrop*share: the reach of a leg changes with the cosine of its
	// angles. Choose the fold for this frame's drop so the soles stay on
	// the ground throughout the sit.
	fold := math.Acos(1 - downDrop*share/(pose.Standard.Thigh+pose.Standard.Shin))
	p.Hips -= downDrop * share
	to(&p.Lean, -downTilt)
	to(&p.Tumble, 0)
	to(&p.Wrist, 0)
	to(&p.BladeEdge, 0)
	to(&p.ChestTwist, 0)
	to(&p.ChestLean, 0)
	to(&p.ChestRoll, 0)
	to(&p.AutoBendOff, 0)
	for i := range 2 {
		// Rig v2's joints (#201) let go as the arms do.
		for _, v := range []*float64{&p.ShoulderUp[i], &p.ShoulderFwd[i], &p.ForearmRoll[i], &p.WristRoll[i], &p.WristBend[i], &p.WristSide[i]} {
			to(v, 0)
		}
		p.Hip[i] = p.Hip[i]*(1-share) + fold
		to(&p.HipOut[i], 0)
		p.Knee[i] = p.Knee[i]*(1-share) + 2*fold
		to(&p.Arm[i], 0)
		to(&p.ArmOut[i], 0)
		to(&p.Elbow[i], 0)
	}
	// A down can begin in the middle of a stride. Keep either sole from
	// passing through the ground while that animator pose blends away.
	soles := p.Soles()
	p.Hips -= min(0, soles[0], soles[1])
	p.Roll += sway
	return p
}

// ownDown gives how far the player's own body is in the sit, and its
// sway, now.
func (g *game) ownDown() (share, sway float64) {
	s := g.fightRun()
	if s == nil || !s.wasDowned {
		return 0, 0
	}
	now := g.now()
	share = downShare(now, s.downAt, s.upAt, !s.downed)
	return share, fallSway(now, s.downAt, s.upAt, share, !s.downed, g.settings.ReducedMotion)
}

// ownPose gives the pose of the player's own body: the animator's, with
// the downed sit over it while down or getting up.
func (g *game) ownPose(p pose.Pose) pose.Pose {
	p = g.echoPose(me, g.charmPose(me, p)) // #466, #486
	share, sway := g.ownDown()
	return downPose(p, share, sway)
}

// downDrop gives how far the first-person view is lowered: as far as the
// hips, while the player is down.
func (g *game) downDrop() float64 {
	share, _ := g.ownDown()
	return downDrop * share
}

// otherPose gives the pose of another player's body: the animator's, with
// the sit over it while the server says they are down.
func (g *game) otherPose(who int, p pose.Pose) pose.Pose {
	p = g.echoPose(who, g.charmPose(who, p)) // #466, #486
	f := g.fightRun().fallenOf(who)
	if f == nil {
		return p
	}
	now := g.now()
	share := downShare(now, f.down, f.up, f.rising)
	return downPose(p, share, fallSway(now, f.down, f.up, share, f.rising, g.settings.ReducedMotion))
}
