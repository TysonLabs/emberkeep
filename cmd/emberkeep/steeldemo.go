package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The pictures of the Twists of the Sword & Shield and the Bow (#481) for
// -skill-fx: twist- and a Twist's id with dashes. Each picks the Twist,
// plays its skill as its key does, and tells the game what the server
// would.

// steelFXOf gives the weapons whose Twists these are: the two, and every
// later one (#469), which showLater stages.
func steelFXOf() []progress.Type {
	out := []progress.Type{progress.SwordShield, progress.Bow}
	for _, f := range progress.AllBuilt() {
		if f >= progress.Basics {
			out = append(out, f)
		}
	}
	return out
}

// steelFXNames are their names.
var steelFXNames = func() (out []string) {
	for _, f := range steelFXOf() {
		for at := range progress.TwistMastery + 1 {
			for _, c := range combat.Of(f).Choices(at) {
				out = append(out, "twist-"+strings.ReplaceAll(c.ID, "_", "-"))
			}
		}
	}
	return out
}()

// steelFX gives the family and the pick a name shows.
func steelFX(name string) (progress.Type, combat.Pick, bool) {
	id, ok := strings.CutPrefix(name, "twist-")
	if !ok {
		return 0, combat.Pick{}, false
	}
	id = strings.ReplaceAll(id, "-", "_")
	for _, f := range steelFXOf() {
		for at := range progress.TwistMastery + 1 {
			for i, c := range combat.Of(f).Choices(at) {
				if c.ID == id {
					return f, combat.Pick{At: at, Choice: i + 1}, true
				}
			}
		}
	}
	return 0, combat.Pick{}, false
}

// showTwistFX stages a Twist's picture, and says whether the name is one.
func showTwistFX(g *game, name string, now float64, ahead func(float64) [3]float64) bool {
	f, pick, ok := steelFX(name)
	if !ok {
		return false
	}
	c := &g.progress.Character
	c.Weapons[f].Level = progress.MaxLevel
	if pick.At == progress.TwistMastery {
		c.Weapons[f].Twists.Mastery = uint8(pick.Choice)
	} else {
		c.Weapons[f].Twists.Picks[pick.At] = uint8(pick.Choice)
	}
	choice := combat.Of(f).Choice(pick)
	place, look := choice.Skill, proto.TwistLook(pick.At, pick.Choice)
	if f >= progress.Basics {
		showLater(g, f, place, now)
		return true
	}
	c.Loadout[f] = [progress.BarSlots]uint8{uint8(place)}
	g.wield(f)
	sk := combat.Of(f).Twisted(c.Weapons[f].Twists).Pick(place)
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	at := func(d, right float64) [3]float64 {
		p := ahead(d)
		p[0], p[2] = p[0]-sin*right, p[2]+cos*right
		if top, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(top)-p[1]) < 1.5 {
			p[1] = float64(top)
		}
		return p
	}
	chest := func(d, right float64) [3]float64 {
		p := at(d, right)
		p[1] = g.player.Pos[1] + 1.4
		return p
	}
	play := func(seconds float64) {
		if sk.Self {
			g.tryAim(place)
		} else if !g.fight.Aim(place) || !g.attack() {
			return
		}
		for t := 0.0; t < seconds; t += 1.0 / 60 {
			g.animate(1.0 / 60)
		}
		g.passShapes(seconds)
	}
	const id = 1<<30 + 200
	friend := func(who int, d, right float64) {
		g.hear([]proto.Event{proto.Player{Who: who, Name: "Bob", Pos: at(d, right), Yaw: yaw}})
	}
	foe := func(n int, d, right float64) int {
		g.sees(proto.Thing{ID: id + n, Kind: proto.Sproutling, Pos: at(d, right), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return id + n
	}
	spot := func(e proto.Spot) proto.Spot {
		e.ID, e.Who, e.Family, e.Skill, e.Twist = id+50, me, f, place, look
		return e
	}
	laid := func(n, what int, p, size [3]float64, turn, seconds float64) {
		g.hear([]proto.Event{proto.Laid{ID: id + 60 + n, Who: me, What: what, Type: f, Skill: place, Twist: look, Pos: p, Yaw: yaw + turn, Size: size, Count: 1, From: now, Until: now + seconds}})
		g.parts.laid[id+60+n].heard = now - 1
	}
	shot := func(n int, off, right float64) proto.Shot {
		s, c := math.Sincos(yaw + off)
		return proto.Shot{ID: id + 80 + n, Who: me, Family: f, Skill: place, Twist: look, From: chest(1, right), Dir: [3]float64{c, 0, s},
			Speed: sk.Shot.Speed, Range: sk.Shot.Range, At: now - 0.2}
	}
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: now}}) // the server's time first
	hit := sk.Act.HitTime()
	switch choice.ID {
	case "aftershock":
		play(hit + 0.1)
		foe(0, 8, 0)
		a := sk.After
		g.hear([]proto.Event{spot(proto.Spot{At: at(6, 0), Length: a.Length, Width: a.Width, Yaw: yaw, Patch: true, From: now - a.Delay*0.75, Until: now + a.Delay*0.25 + 0.35})})
	case "low_wall", "the_whole_keep":
		e := sk.Edge
		reach := combat.Of(f).Reach(sk)
		play(hit + 0.1)
		foe(0, reach+2, 0)
		laid(0, proto.LaidWall, at(reach-e.Depth/2, 0), [3]float64{e.Width, e.Height, e.Depth}, 0, e.Seconds)
		if e.Sides > 0 {
			friend(2, reach-3, 1)
			for i, side := range []float64{-1, 1} {
				laid(1+i, proto.LaidWall, at(reach-e.Depth-e.Sides/2, side*(e.Width-e.Depth)/2), [3]float64{e.Sides, e.Height, e.Depth}, side*math.Pi/2, e.Seconds)
			}
		}
	case "umbrella", "boing":
		if choice.ID == "umbrella" {
			friend(2, -2, -0.5)
			friend(3, -2.4, 0.8)
		}
		play(hit + 0.4)
	case "come_here", "hurrah":
		foe(0, 3, -1)
		if choice.ID == "hurrah" {
			friend(2, 2.5, 2.5)
		}
		play(hit + 0.13)
	case "spinning_top", "giant_swing":
		foe(0, 3, 1)
		play(hit + 0.2)
	case "following_cloud", "downpour", "encore":
		foe(0, 8, 1)
		s := sk.Spot
		past := s.Seconds * 0.6
		if choice.ID == "encore" {
			past = s.Seconds - 0.12
		}
		g.hear([]proto.Event{spot(proto.Spot{At: at(8, 0), Radius: s.Radius, From: now - past, Until: now + s.Seconds - past})})
		g.warmAbilities(0.8)
	case "parting_gift":
		foe(0, 7, -1)
		t := sk.Move.Trap
		laid(0, proto.LaidTrap, at(5, -2.5), [3]float64{1, 1, 1}, 0, t.Seconds)
	case "eagle_hop":
		play(0.3)
	case "boomerangs", "fan_of_five":
		n := sk.Shot.Count
		for i := range n {
			g.hear([]proto.Event{shot(i, sk.Shot.Spread*(float64(i)-float64(n-1)/2), 0)})
		}
		g.warmAbilities(0.2)
	case "ricochet":
		foe(0, 7, -4)
		g.hear([]proto.Event{shot(0, 0, 0)})
		s, c := math.Sincos(yaw - 2.2)
		g.hear([]proto.Event{proto.ShotTurned{ID: id + 80, How: proto.ShotBounces, Pos: chest(8, 0), Dir: [3]float64{c, 0, s}, Speed: 30, Range: 12, At: now - 0.08}})
	case "light_path":
		friend(2, 6, 3)
		t := sk.Shot.Trail
		g.hear([]proto.Event{proto.Status{Who: 2, What: proto.StatusHaste, Amount: 1.3, Until: now + 1, At: now},
			spot(proto.Spot{At: at(1, 3), Length: 14, Width: t.Width, Yaw: yaw, From: now - 0.8, Until: now + t.Seconds - 0.8})})
	}
	return true
}
