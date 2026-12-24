package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Fire Staff's and the Ember Censer's Twists (#482) for -skill-fx: each
// a moment into it, as a server would tell of it.

// twistFXName is a Twist's name for -skill-fx: "twist-late-bloom".
func twistFXName(id string) string { return "twist-" + strings.ReplaceAll(id, "_", "-") }

// emberFXNames are the names of all of them.
var emberFXNames = func() (out []string) {
	for _, f := range []progress.Type{progress.FireStaff, progress.EmberCenser} {
		for at := range progress.TwistMastery + 1 {
			for _, c := range combat.Of(f).Choices(at) {
				out = append(out, twistFXName(c.ID))
			}
		}
	}
	return out
}()

// emberFX gives the weapon, the place and the choice of a name.
func emberFX(name string) (f progress.Type, at, choice int, ok bool) {
	for _, f := range []progress.Type{progress.FireStaff, progress.EmberCenser} {
		for at := range progress.TwistMastery + 1 {
			for i, c := range combat.Of(f).Choices(at) {
				if twistFXName(c.ID) == name {
					return f, at, i + 1, true
				}
			}
		}
	}
	return 0, 0, 0, false
}

// showEmber stages a Twist, and says whether the name is one of these.
func showEmber(g *game, name string, now float64) bool {
	f, at, choice, ok := emberFX(name)
	if !ok {
		return false
	}
	c := &g.progress.Character
	c.Weapons[f].Level = progress.MaxLevel
	if at == progress.TwistMastery {
		c.Weapons[f].Twists.Mastery = uint8(choice)
	} else {
		c.Weapons[f].Twists.Picks[at] = uint8(choice)
	}
	sk := twistedSkill(f, at, choice)
	place := combat.Of(f).Choices(at)[choice-1].Skill
	c.Loadout[f] = [progress.BarSlots]uint8{uint8(sk.Level)}
	g.wield(f)
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	ground := func(d, right float64) [3]float64 {
		p := [3]float64{g.player.Pos[0] + cos*d - sin*right, g.player.Pos[1], g.player.Pos[2] + sin*d + cos*right}
		if top, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(top)-p[1]) < 1.5 {
			p[1] = float64(top)
		}
		return p
	}
	const id = 1<<30 + 300
	look := proto.TwistLook(at, choice)
	n := 0
	tell := func(e proto.Spot, age, life float64) {
		n++
		e.ID, e.Who, e.Family, e.Skill, e.Twist, e.From, e.Until = id+n, me, f, place, look, now-age, now-age+life
		g.learnSpot(e)
	}
	friend := func(who int, name string, p [3]float64) {
		g.hear([]proto.Event{proto.Player{Who: who, Name: name, Pos: p, Yaw: yaw + math.Pi}})
	}
	thing := func(n, kind int, p [3]float64) {
		g.sees(proto.Thing{ID: id + 50 + n, Kind: kind, Pos: p, Yaw: yaw + math.Pi, Health: 60, Most: 60})
	}
	sp := sk.Spot
	warm := 0.4
	switch sk.ID + "/" + combat.Of(f).Choices(at)[choice-1].ID {
	case "burning_ground/creeping_fire":
		v := sp.Follow.Speed
		tell(proto.Spot{At: ground(6, -6), Radius: sp.Radius, Vel: [3]float64{-sin * v, 0, cos * v}}, 2.4, sp.Seconds)
	case "burning_ground/popcorn":
		tell(proto.Spot{At: ground(5, -3.2), Radius: sp.Radius}, 2, sp.Seconds)
		tell(proto.Spot{At: ground(6, 3.2), Radius: sp.Radius, Patch: true}, 0.14, 0.35)
	case "fire_ring/hoop":
		tell(proto.Spot{At: g.player.Pos, Radius: sp.Radius, Follow: me}, 1, sp.Seconds)
		thing(1, proto.Sproutling, ground(4.6, 1.5))
	case "fire_ring/rocket":
		p := ground(5, 2.5)
		friend(2, "Bob", [3]float64{p[0], p[1] + 2.4, p[2]})
		g.others[2].shown = g.others[2].pos
		g.rocketLook(2, 1, p, sk)
		g.passShapes(0.2)
	case "flame_line/fire_curtain":
		// Across the view, so that its height shows.
		tell(proto.Spot{At: ground(8, -5), Length: sp.Strip.Length, Width: sp.Strip.Width, Yaw: yaw + math.Pi/2}, 1.2, sp.Seconds)
	case "flame_line/fuse":
		tell(proto.Spot{At: ground(3, -4), Length: sp.Strip.Length, Width: sp.Strip.Width, Yaw: yaw}, 0.45, sp.Seconds)
		tell(proto.Spot{At: ground(9, 5), Radius: sp.End.Radius, Patch: true}, 0.1, 0.35)
	case "fireball/three_little_fires":
		from := ground(8, 0)
		from[1] += 1.4
		tell(proto.Spot{At: ground(8, 0), Radius: sk.Shot.Burst.Radius, Patch: true}, 0.3, 0.35)
		for i := range 3 {
			s, c := math.Sincos(yaw + math.Pi/3 + 2*math.Pi*float64(i)/3)
			g.learnShot(proto.Shot{ID: id + 20 + i, Who: me, Family: f, Skill: place, Twist: look, From: from, Dir: [3]float64{c, 0, s}, Speed: 12, Range: 8, At: now - 0.3})
		}
		b := ground(2, -3)
		b[1] += 1.4
		g.learnShot(proto.Shot{ID: id + 30, Who: me, Family: f, Skill: place, Twist: look, From: b, Dir: [3]float64{cos, 0, sin}, Speed: sk.Shot.Speed, Range: 20, At: now - 0.15})
	case "fireball/snowball_effect":
		r := sk.Shot.Rolls
		tell(proto.Spot{At: ground(6, -4), Length: r.Blocks, Width: r.To, Yaw: yaw + math.Pi/2, Patch: true, Thick: 1}, 0.75*r.Blocks/r.Speed, r.Blocks/r.Speed)
	case "meteor/star_family":
		mid := ground(9, 0)
		tell(proto.Spot{At: mid, Radius: sp.Radius}, 1, sp.Seconds)
		for i := range sp.After.Count {
			p, in := sp.After.Place(i, mid, yaw)
			if in > 1 {
				tell(proto.Spot{At: p, Radius: sp.After.Radius, Patch: true}, 1, in)
			} else if in > 0.75 {
				tell(proto.Spot{At: p, Radius: sp.After.Radius, Patch: true}, 1-in, 0.35)
			}
		}
	case "ring_of_embers/walking_ring":
		tell(proto.Spot{At: g.player.Pos, Radius: sp.Radius, Heal: true, Follow: me}, 1, sp.Seconds)
		friend(2, "Bob", ground(2, 1))
	case "ring_of_embers/late_bloom":
		tell(proto.Spot{At: ground(6, -4), Radius: sp.Radius, Heal: true}, 4, sp.Seconds)
		tell(proto.Spot{At: ground(7, 4), Radius: sp.Radius, Heal: true, Patch: true}, 0.25, 0.35)
	case "warm_glow/pass_it_on":
		friend(2, "Bob", ground(7, 2))
		friend(3, "Cat", ground(5, -3))
		tell(proto.Spot{At: ground(3, 0), Radius: 1.5, Heal: true, Follow: 2}, 0.3, 1.5)
		tell(proto.Spot{At: ground(3, 0), Radius: 1.5, Heal: true, Follow: 3}, 0.8, 1.5)
	case "warm_glow/pocket_ember":
		g.hear([]proto.Event{proto.Laid{ID: id, Who: me, What: proto.LaidPickup, Type: f, Skill: place, Twist: look, Pos: ground(4, 2), Size: [3]float64{0.7, 0.7, 0.7}, From: now - 1, Until: now + 19}})
	case "ember_shield/pop", "ember_shield/keep_warm":
		friend(2, "Bob", ground(5, 2.5))
		if sp.Ward.Pop != nil {
			tell(proto.Spot{At: ground(5, 2.5), Radius: sp.Ward.Pop.Radius, Patch: true}, 0.25, 0.6)
			thing(1, proto.Sproutling, ground(6, 5))
		} else {
			tell(proto.Spot{At: ground(5, 2.5), Radius: 1, Patch: true, Heal: true, Follow: 2}, 0.2, 0.6)
		}
	case "drowsy_smoke/giggle_smoke", "drowsy_smoke/pea_soup":
		tell(proto.Spot{At: ground(7, -2.5), Radius: sp.Radius}, 1.5, sp.Seconds)
		thing(1, proto.MireNewt, ground(7, -1))
		warm = 1
	case "rekindle/good_morning":
		tell(proto.Spot{At: ground(8, 0), Radius: sp.Radius, Heal: true}, 0.3, 0.5)
		friend(2, "Bob", ground(6, 2.5))
		tell(proto.Spot{At: ground(8, 0), Radius: 1.5, Heal: true, Follow: 2}, 1, sp.Glow.Seconds)
	}
	g.warmAbilities(warm)
	return true
}
