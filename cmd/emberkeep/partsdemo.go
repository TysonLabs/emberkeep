package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shared skill parts' pictures (#480) for -skill-fx: each puts some of
// them round the player as a server would tell of them.
var partsFXNames = []string{"parts-raised", "parts-waves", "parts-ground", "parts-states", "parts-stagger", "parts-alert", "parts-shots", "parts-danger", "parts-block", "parts-parry"}

// showParts stages a picture of the shared parts, and says whether the name
// is one.
func showParts(g *game, name string, now float64) bool {
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	at := func(d, right float64) [3]float64 {
		p := [3]float64{g.player.Pos[0] + cos*d - sin*right, g.player.Pos[1], g.player.Pos[2] + sin*d + cos*right}
		if top, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(top)-p[1]) < 3 {
			p[1] = float64(top)
		}
		return p
	}
	chest := func(d, right float64) [3]float64 { p := at(d, right); p[1] = g.player.Pos[1] + 1.4; return p }
	const id = 1<<30 + 100
	friend := func(who int, d, right float64) {
		g.hear([]proto.Event{proto.Player{Who: who, Name: "Bob", Pos: at(d, right), Yaw: yaw}})
	}
	thing := func(n int, d, right float64) int {
		kind := []int{proto.Sproutling, proto.Cinderhound, proto.MireNewt}[n%3]
		g.sees(proto.Thing{ID: id + n, Kind: kind, Pos: at(d, right), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return id + n
	}
	spot := func(n int, e proto.Spot) proto.Spot {
		e.ID, e.Who, e.Patch, e.Skill = id+n, me, true, 99
		return e
	}
	way := [3]float64{cos, 0, sin}
	// The server's time first: a world with nothing in it has told none.
	g.hear([]proto.Event{proto.Status{Who: me, What: proto.StatusHaste, At: now}})
	switch name {
	case "parts-raised":
		friend(2, 7, 3)
		g.hear([]proto.Event{
			proto.Laid{ID: id, Who: me, What: proto.LaidWall, Pos: at(6, -3), Yaw: yaw, Size: [3]float64{4, 2, 1}, From: now, Until: now + 3},
			proto.Laid{ID: id + 1, Who: me, What: proto.LaidPillar, Pos: at(7, 3), Size: [3]float64{3, 2.5, 3}, From: now, Until: now + 4},
			proto.Laid{ID: id + 2, Who: me, What: proto.LaidWall, Pos: at(11, 0), Yaw: yaw, Size: [3]float64{5, 0.75, 1}, From: now, Until: now + 3},
		})
		for _, l := range g.parts.laid {
			l.heard = now - 1
		}
		g.others[2].pos[1] += 2.5
		g.others[2].shown = g.others[2].pos
	case "parts-waves":
		g.hear([]proto.Event{
			spot(0, proto.Spot{Form: proto.Strip, At: at(3, -4), Length: 12, Width: 4, Yaw: yaw, Thick: 2, From: now - 0.6, Until: now + 0.6}),
			spot(1, proto.Spot{Form: proto.Ring, At: at(8, 5), Inner: 1, Radius: 5, Thick: 1, From: now - 0.5, Until: now + 0.4}),
		})
	case "parts-ground":
		g.hear([]proto.Event{
			spot(0, proto.Spot{Form: proto.Triangle, At: at(5, -7), Points: [2][3]float64{at(11, -4), at(5, -1)}, From: now - 0.2, Until: now + 0.1}),
			spot(1, proto.Spot{Form: proto.Sector, At: g.player.Pos, Radius: 5, Arc: 2 * math.Pi / 3, Yaw: yaw, Follow: me, From: now - 0.5, Until: now + 3}),
			spot(2, proto.Spot{At: at(6, 3), Radius: 2.5, Vel: [3]float64{cos * 2, 0, sin * 2}, From: now - 2, Until: now + 2}),
		})
	case "parts-states":
		friend(2, 5, 3)
		friend(3, 5, -4)
		friend(4, 3, -2)
		wanders, sleeps, drowses := thing(0, 8, -8), thing(1, 9, -1.5), thing(2, 8, 7)
		reels := thing(3, 6, 1)
		g.hear([]proto.Event{
			proto.Status{Who: me, What: proto.StatusHaste, Amount: 1.3, Until: now + 4, At: now},
			proto.Status{Who: me, What: proto.StatusKeeps, Amount: 2, At: now},
			proto.Status{Who: 2, What: proto.StatusHidden, Until: now + 2, At: now},
			proto.Status{Who: 3, What: proto.StatusHaste, Amount: 1.3, Until: now + 4, At: now},
			proto.Status{Who: 4, What: proto.StatusSlow, Amount: 0.75, Until: now + 1.5, At: now},
			proto.Status{Thing: wanders, What: proto.StatusWander, Until: now + 2, At: now},
			proto.Status{Thing: sleeps, What: proto.StatusAsleep, Until: now + 2, At: now},
			proto.Status{Thing: drowses, What: proto.StatusDrowsy, Amount: 0.5, Until: now + 2, At: now},
			proto.Status{Thing: reels, What: proto.StatusHeld, Until: now + 2, At: now},
			proto.Status{Thing: reels, What: proto.StatusStaggered, Until: now + 2, At: now},
		})
	case "parts-alert": // a pack that has just seen the player, and one that runs home (#670)
		g.hear([]proto.Event{
			proto.Status{Thing: thing(0, 6, -2), What: proto.StatusAlert, Amount: 1, Until: now + 2, At: now},
			proto.Status{Thing: thing(1, 9, 1), What: proto.StatusAlert, Until: now + 2, At: now},
			proto.Status{Thing: thing(2, 13, -5), What: proto.StatusAlert, Until: now + 2, At: now},
			proto.Status{Thing: thing(3, 6, 4), What: proto.StatusEvading, Until: now + 2, At: now},
			proto.Status{Thing: thing(4, 10, 6), What: proto.StatusEvading, Until: now + 2, At: now},
		})
	case "parts-stagger":
		// Two strong creatures whose poise just broke, one with a hurt clip and
		// one without (#639).
		for n, kind := range []int{proto.CrystalTrollBoss, proto.MossyRuinGolem} {
			g.sees(proto.Thing{ID: id + n, Kind: kind, Pos: at(11, -5+10*float64(n)), Yaw: yaw + math.Pi, Health: 300, Most: 400})
			g.hear([]proto.Event{proto.Status{Thing: id + n, What: proto.StatusStaggered, Until: now + knockback.Built().Poise.Window, At: now}})
			g.things[id+n].beast.reel.slump = 1
		}
		g.herd(g.now(), 0) // the burst starts here,
		g.thrown.Pass(0.1) // and is a moment old in the picture
	case "parts-shots":
		t := thing(1, 8, 2)
		shot := func(n int, f progress.Type, right float64, mends bool) proto.Shot {
			return proto.Shot{ID: id + 10 + n, Who: me, Family: f, Skill: 99, From: chest(1, right), Dir: way, Speed: 30, Range: 20, At: now - 0.15, Mends: mends}
		}
		g.hear([]proto.Event{
			shot(0, progress.SwordShield, -3, false), shot(1, progress.EmberCenser, -1, true),
			shot(2, progress.Bow, 2, false), proto.ShotTurned{ID: id + 12, How: proto.ShotSticks, Thing: t, Pos: chest(8, 2), At: now},
			shot(3, progress.SwordShield, 4, false), proto.ShotTurned{ID: id + 13, How: proto.ShotSticks, Pos: at(6, 4), At: now},
			proto.LobStopped{Thing: t, By: me, Pos: chest(5, -5), Ground: at(3, -5), At: now - 0.15},
			proto.LobStopped{Thing: t, By: me, Back: true, Pos: chest(5, 6), Ground: at(3, 6), At: now - 0.15},
		})
	case "parts-danger":
		// A creature's three splashes over a friend's wave and a wall, one of
		// them stopped: danger lies on top.
		t := thing(2, 12, 0)
		g.things[t].kind = proto.DrownedGardener
		splash := func(d, right float64) proto.WindUp {
			return proto.WindUp{ID: t, Attack: proto.Splash, Form: proto.Circle, At: at(d, right), Radius: 2.5, Start: now - 1, WindUp: 1.6, Lob: 14}
		}
		g.hear([]proto.Event{
			splash(6, -5), splash(7, 0), splash(6, 5),
			spot(0, proto.Spot{Form: proto.Strip, At: at(2, 0), Length: 10, Width: 4, Yaw: yaw, Thick: 2, From: now - 0.6, Until: now + 0.6}),
			proto.LobStopped{Thing: t, By: me, Pos: chest(7, 4), Ground: at(6, 5), At: now - 0.4},
		})
	case "parts-block", "parts-parry":
		// The player and a friend behind their shields (#635); in the second
		// one the player just parried.
		friend(2, 3, 3)
		thing(1, 2.4, 0)
		o := g.others[2]
		o.weapon, o.fighting = progress.SwordShield, true
		g.shield = blocking{want: true, up: true, told: true, from: g.now()}
		g.anim.Start(guardClip())
		g.hear([]proto.Event{proto.Guarded{Who: 2, From: now - 1, Until: now + 1e6}})
		for range 33 {
			g.animate(1.0 / 60)
			o.anim.Advance(pose.Input{Forward: 2, Ground: true, Ready: true}, 1.0/60) // the friend walks
			g.holdGuard(2, &o.anim, true)
		}
		if name == "parts-parry" {
			g.hear([]proto.Event{
				proto.Parried{Who: me, Thing: id + 1, At: now},
				proto.Status{Who: me, What: proto.StatusCounter, Until: now + 4, At: now},
				proto.Status{Thing: id + 1, What: proto.StatusStaggered, Until: now + 1, At: now},
			})
			g.thrown.Pass(0.08)
		}
	default:
		return showMix(g, name, now, at, chest) // #484
	}
	return true
}
