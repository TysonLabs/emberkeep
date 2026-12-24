package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Old Keeper's pictures (#485) for -skill-fx: each puts a moment of his
// visit on the screen, as the server's events would, with the clock held.
var giantFXNames = []string{"keeper-lantern", "keeper-key", "keeper-comes", "keeper-faint", "keeper-aims", "keeper-hits", "keeper-bye",
	"keeper-bang", "keeper-shield", "keeper-twang", "keeper-thump", "keeper-light", "keeper-low", "keeper-danger"}

// giantDemoVeil has a picture show him as he is seen through once that has
// settled.
func (g *game) giantDemoVeil() {
	g.giant.veil = map[string]float64{}
	danger, foes := g.giantMustShow()
	for _, s := range g.giantFolk(g.sclock.server(g.now())) {
		g.giant.veil[s.Key] = g.giantVeils(&s, danger, foes)
	}
}

// showGiant stages one of them, and says whether the name is one.
func showGiant(g *game, name string, now float64) bool {
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	at := func(d, right float64) [3]float64 {
		p := [3]float64{g.player.Pos[0] + cos*d - sin*right, g.player.Pos[1], g.player.Pos[2] + sin*d + cos*right}
		if top, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(top)-p[1]) < 3 {
			p[1] = float64(top)
		}
		return p
	}
	if g.dungeon != nil { // in from the way in, for the camera's sake
		g.player.Pos = at(6, 0)
	}
	// The clock holds still, so that the picture is of one moment.
	local := g.now()
	g.wall = func() float64 { return local }
	const id = 1<<30 + 300
	g.hear([]proto.Event{proto.Lantern{Full: 0.6, At: now}})
	friends := func() {
		g.party = proto.Party{Members: []proto.PartyKeeper{{Who: me, Name: "Ann"}, {Who: 2, Name: "Bob", Weapon: progress.Bow}, {Who: 3, Name: "Cy", Weapon: progress.FireStaff}, {Who: 4, Name: "Di", Weapon: progress.EmberCenser}}}
		for i, p := range [][2]float64{{1.5, -2.5}, {2.5, 2}, {0.5, 3.5}} {
			g.hear([]proto.Event{proto.Player{Who: 2 + i, Name: []string{"Bob", "Cy", "Di"}[i], Pos: at(p[0], p[1]), Yaw: yaw}})
		}
	}
	e := proto.OldKeeper{Parts: [progress.Families]int{1, 1, 1, 1}, Pos: at(8, 9), Yaw: yaw - 0.25, Aim: at(15, 0), Radius: 8}
	phase := func(phase int, ago, secs float64) {
		e.Phase, e.From, e.Until = phase, now-ago, now-ago+secs
		g.hear([]proto.Event{e})
		g.giant.demo = ago + 0.05
	}
	spot := func(n int, p proto.Spot) proto.Event {
		p.ID, p.Patch, p.Skill = id+n, true, giantSkill
		return p
	}
	shield := func(d, ago float64) proto.Event {
		return proto.Laid{ID: id + 9, What: proto.LaidWall, Skill: giantSkill, Pos: at(d, 0), Yaw: yaw, Size: [3]float64{8, 8, 1}, From: now - ago, Until: now + 4}
	}
	light := func(p [3]float64) proto.Event {
		return spot(1, proto.Spot{At: p, Radius: 6, Heal: true, From: now - 1, Until: now + 4})
	}
	alone := func(f progress.Family) {
		e.Alone, e.Parts = true, [progress.Families]int{}
		e.Parts[f] = 1
		e.Pos, e.Yaw = g.player.Pos, yaw
		g.giant.came = now - 5
	}
	switch name {
	case "keeper-lantern":
		g.hear([]proto.Event{proto.Lantern{Full: 1, At: now}})
	case "keeper-key":
		friends()
		g.hear([]proto.Event{proto.Lantern{Full: 1, At: now},
			proto.KeyHeld{Who: 2, On: true, From: now - 2, Until: now + 6, At: now - 2}, proto.KeyHeld{Who: 4, On: true, From: now - 2, Until: now + 6, At: now}})
		for who := range g.giant.held {
			g.giant.held[who] = local - 1
		}
	case "keeper-comes":
		friends()
		phase(proto.OldKeeperComes, 1.5, 2.4)
	case "keeper-faint":
		friends()
		e.Parts = [progress.Families]int{1, 2, 0, 0}
		phase(proto.OldKeeperComes, 2.39, 2.4)
	case "keeper-aims", "keeper-danger":
		friends()
		g.giant.came = now - 5
		if name == "keeper-danger" {
			e.Pos = at(9, 1)
			// Danger right behind him and his shield, from a creature here.
			for id := range g.things {
				p := at(13, 1)
				g.warn(warning{id: id, t: telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{float32(p[0]), float32(p[1]), float32(p[2])}, Radius: 5}, Start: now - 0.8, WindUp: 1.2}})
				break
			}
		}
		phase(proto.OldKeeperMove, 1.3, 2.2)
		g.giant.came = now - 5
		g.hear([]proto.Event{shield(5, 1.3), light(g.player.Pos), spot(0, proto.Spot{At: e.Aim, Radius: 8, From: now - 1.3, Until: now + 0.9})})
	case "keeper-hits":
		friends()
		phase(proto.OldKeeperStays, 0.25, 3.4)
		g.giant.came, g.giant.demo = now-5, 2.4
		g.hear([]proto.Event{shield(5, 2.4), light(g.player.Pos)})
	case "keeper-bye":
		friends()
		phase(proto.OldKeeperLeaves, 2.2, 4)
		g.giant.came = now - 9
	case "keeper-bang":
		alone(progress.Melee)
		phase(proto.OldKeeperMove, 0.6, 1.2)
		g.giant.came = now - 5
		g.hear([]proto.Event{spot(0, proto.Spot{Form: proto.Strip, At: at(1, 0), Length: 4, Width: 8, Yaw: yaw, From: now - 0.6, Until: now + 0.6})})
	case "keeper-shield":
		alone(progress.Melee)
		phase(proto.OldKeeperStays, 0.6, 4)
		g.giant.came = now - 5
		g.hear([]proto.Event{shield(2, 0.6)})
	case "keeper-twang":
		alone(progress.Ranged)
		phase(proto.OldKeeperMove, 1.0, 1.2)
		g.giant.came = now - 5
		g.hear([]proto.Event{spot(0, proto.Spot{Form: proto.Strip, At: g.player.Pos, Length: 24, Width: 3, Yaw: yaw, From: now - 1, Until: now + 0.2})})
	case "keeper-thump":
		alone(progress.Magic)
		phase(proto.OldKeeperStays, 0.25, 1.4)
		g.giant.came = now - 5
	case "keeper-light":
		alone(progress.Support)
		phase(proto.OldKeeperStays, 1, 6)
		g.giant.came = now - 5
		g.hear([]proto.Event{light(g.player.Pos)})
	case "keeper-low":
		friends()
		e.Low, e.Pos = true, at(4, 5)
		phase(proto.OldKeeperMove, 1.0, 2.2)
		g.giant.came = now - 5
		g.hear([]proto.Event{shield(5, 1), light(g.player.Pos)})
	default:
		return false
	}
	g.giantDemoVeil()
	return true
}
