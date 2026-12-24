package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the mixes of two later weapons look (#469): Bowling, The Giant Snowball,
// The Ghost Parade, Ding-a-Zap and Little Thundercloud. The server's side is
// its mixes_later.go.

// ringsOn is the look of a bell's ring that still counts for a mix after it
// is over (combat.Mix.Still): faint, so that a player sees what to aim at.
const ringsOn = "rings_on"

// hearsRing keeps the ring of a skill that a later one may still go through.
func (g *game) hearsRing(e proto.Spot) {
	w := combat.Of(e.Family)
	if w == nil || e.Patch || e.Mix != "" || e.Skill < 1 || e.Skill > len(w.Skills) || len(g.blowSpots) >= maxPuffs {
		return
	}
	for _, m := range combat.BuiltMixes() {
		if m.Still > 0 && m.First.Is(e.Family, &w.Skills[e.Skill-1]) {
			g.blowSpots = append(g.blowSpots, blowSpot{look: spotLook{at: e.At, radius: e.Radius, mix: ringsOn, fxOnly: true}, who: e.Who, from: e.Until, until: e.Until + m.Still})
			return
		}
	}
}

// ringUsed takes away the ring that a mix has just used.
func (g *game) ringUsed(e proto.Mixed) {
	if m := combat.BuiltMixes().Of(e.Mix); m != nil && m.Still > 0 {
		g.blowSpots = slices.DeleteFunc(g.blowSpots, func(b blowSpot) bool { return b.look.mix == ringsOn && b.who == e.With })
	}
}

// drawRingsOn draws such a ring: sky beads that shiver on its edge.
func drawRingsOn(s spotLook) {
	left := max(0, min(1, (s.life-s.age)/0.6))
	const n = 24
	for i := range n {
		y := 0.16
		if !s.still {
			y += 0.09 * math.Sin(22*s.age+2.4*float64(i))
		}
		rl.DrawSphereEx(standsLow(v3(up(round(s.at, 2*math.Pi*float64(i)/n, s.radius), y))), 0.09, 5, 6, faint([]rl.Color{healSky, friendGold}[i%2], uint8(190*left)))
	}
}

// snowModel is a snowball in little blocks, with hollows of blue.
var snowModel = slingRound(marbleCells, func(x, y, z float64) rl.Color {
	switch n := int(math.Floor(5*x))*7 + int(math.Floor(5*y))*13 + int(math.Floor(5*z))*29; {
	case n%7 == 0:
		return rl.NewColor(0xB9, 0xDC, 0xEE, 255)
	case n%3 == 0:
		return rl.NewColor(0xE2, 0xF1, 0xF7, 255)
	}
	return iceWhite
})

// underMix gives what lies under a mix's look. A later mix lies on its plain
// shape: a skill's own drawing would stand inside it, a marble in its snow.
func underMix(s spotLook) spotLook {
	switch s.mix {
	case "bowling", "the_giant_snowball", "the_ghost_parade", "ding_a_zap", "little_thundercloud", "the_garden_fence", "tucked_in":
		s.family, s.skill, s.look = progress.SwordShield, 0, ""
	}
	return s
}

// drawMixLater draws a later mix's Spot over its plain shape, at an age, and
// fading from 1 to 0 at its end.
func drawMixLater(s spotLook, age, fade float64) {
	switch s.mix {
	case "bowling":
		drawBowling(s, age)
	case "the_giant_snowball":
		drawGiantSnowball(s, age)
	case "the_ghost_parade":
		grown := min(1, age/0.4) * fade
		if grown <= 0.02 {
			return
		}
		solidly(func() { // left, right, left, right, the smallest last
			f := bearing(s.at, s.yaw)
			for i := range 4 {
				step := 5*age - 0.9*float64(i)
				hop := 0.16 * math.Abs(math.Sin(step))
				at := f.p3(-1.5-1.25*float64(i), 0.22*math.Sin(step), 0.05+hop)
				shyGhost(bearing(at, s.yaw+0.14*math.Sin(step)), (1.12-0.1*float64(i))*grown, 3*step, i == 3, 0.4*max(0, math.Sin(step)))
			}
		})
	case "ding_a_zap":
		drawRound(s, age, fade)
	case "little_thundercloud":
		drawThundercloud(s, age, fade)
	default:
		drawMixHerb(s, age, fade)
	}
}

// drawBowling draws the pillar on its side: it goes over, and rolls, and its
// bricks shake loose as it stops.
func drawBowling(s spotLook, age float64) {
	const tip, thick = 0.22, 2.1 // seconds till it lies, and blocks through it
	_, front := waveFront(s)
	if s.still {
		front = s.length * 0.55
	}
	f := bearing(s.at, s.yaw)
	mid := f.p3(max(0, front-thick/2), 0, thick/2)
	n := int(math.Round(s.width / 0.6))
	long := s.width / float64(n)
	solidly(func() {
		c := courseAt(mid, s.yaw)
		if lies := smoothly(age / tip); lies < 1 { // it stood: over it goes, to its side
			c = c.turns(math.Pi / 2).leans(-(1 - lies) * math.Pi / 2).turns(-math.Pi / 2)
		}
		c = c.leans(max(0, front) / (thick / 2))
		for i := range n {
			row := c.moved(0, (float64(i)+0.5)*long-s.width/2, 0)
			side := thick * 0.76
			if i == 0 || i == n-1 {
				side = thick * 0.82 // its foot and its crown
			}
			row.stone(side, long*1.01, side, friendGold)
			for k := range 2 {
				r := row.leans(float64(k) * math.Pi / 4)
				r.stone(side+0.14, long-0.07, side*0.62, brickHue(7*i+k))
				r.stone(side*0.62, long-0.07, side+0.14, brickHue(7*i+k+3))
			}
		}
		for i := range 9 { // crumbs that hop behind it
			u := math.Mod(2.2*age+emberScatter(i, 1), 1)
			at := f.p3(front-thick-1.6*u, s.width*(emberScatter(i, 2)-0.5), 0.12+1.1*u*(1-u))
			courseAt(at, s.yaw+float64(i)).leans(4*u).stone(0.26, 0.2, 0.18, brickHue(i))
		}
	})
}

// drawGiantSnowball draws the marble as it takes on snow, and the white road it
// leaves.
func drawGiantSnowball(s spotLook, age float64) {
	_, front := waveFront(s)
	if s.still {
		front = s.length * 0.5
	}
	r := s.width / 2 * (0.5 + 0.5*smoothly(age/0.35))
	if end := s.length - front; end < 0.8 && !s.still {
		r *= max(0.05, end/0.8) // it falls to powder
	}
	f := bearing(s.at, s.yaw)
	mid := max(0, front-r*0.6)
	quad(f.p(0, -0.4*s.width, spotLift+0.03), f.p(mid, -0.4*s.width, spotLift+0.03), f.p(mid, 0.4*s.width, spotLift+0.03), f.p(0, 0.4*s.width, spotLift+0.03), faint(iceWhite, 150))
	solidly(func() {
		drawSlingShaded(snowModel, f.p3(mid, 0, r), 2*r/marbleCells, slingRoll(s.yaw, mid/r), 255, 0.8)
		for i := range 16 { // powder at its foot
			side := s.width * (emberScatter(i, 1) - 0.5)
			u := math.Mod(3*age+emberScatter(i, 2), 1)
			slingCube(f.p3(mid-r*0.4-1.4*u, side, 0.15+1.6*u*(1-u)), 0.34*(1-0.6*u), i, []rl.Color{iceWhite, healSky}[min(1, i%4/3)])
		}
	})
}

// drawRound draws the spark that runs round the ring, from where the shot met
// it: a bright head, a long tail, and the ring lit where it was.
func drawRound(s spotLook, age, fade float64) {
	u := s.share(0.6)
	went := 2 * math.Pi * u
	drawRingBand(s.at, s.radius-0.09, s.radius+0.09, faint(friendGold, uint8(230*fade)))
	at := func(a, y float64) [3]float64 { return up(round(s.at, s.yaw+a, s.radius), y) }
	const step = 0.13
	n := int(min(went, 1.9) / step)
	for i := range n {
		a, b := went-step*float64(i), went-step*float64(i+1)
		jag := func(k float64) float64 { return 0.7 + 0.34*math.Sin(37*k+30*age) }
		zig(0.13, 1-float64(i)/float64(n), at(a, jag(a)), at(b, jag(b)))
	}
	head := at(went, 0.7+0.34*math.Sin(37*went+30*age))
	rl.DrawSphereEx(v3(head), 0.42, 7, 8, faint(boltRim, uint8(150*fade)))
	rl.DrawSphereEx(v3(head), 0.25, 7, 8, boltCore)
	for i := range 5 {
		a := float64(i)*2*math.Pi/5 + 9*age
		zig(0.05, 1, head, [3]float64{head[0] + 0.8*math.Cos(a), head[1] + 0.5*math.Sin(2*a), head[2] + 0.8*math.Sin(a)})
	}
}

// drawThundercloud draws the small cloud over an enemy's head: it drizzles, and
// each second it zaps.
func drawThundercloud(s spotLook, age, fade float64) {
	grown := smoothly(age/0.5) * fade
	if grown <= 0.02 {
		return
	}
	base := up(s.at, 2.9+0.08*math.Sin(3*age))
	size := s.radius * 0.62 * grown
	night, lilac := rl.NewColor(0x6E, 0x66, 0x9E, 255), rl.NewColor(0xA9, 0xA0, 0xD2, 255)
	solidly(func() {
		for i, p := range [][4]float64{{0, 0, 0, 0.95}, {0.85, -0.1, 0.1, 0.72}, {-0.85, -0.08, -0.1, 0.74}, {0.2, -0.05, 0.75, 0.7}, {-0.15, -0.06, -0.75, 0.7}, {0.35, 0.5, -0.1, 0.62}, {-0.3, 0.42, 0.2, 0.6}} {
			rl.DrawSphereEx(v3([3]float64{base[0] + p[0]*size, base[1] + p[1]*size, base[2] + p[2]*size}), float32(p[3]*size), 8, 10, []rl.Color{lilac, night}[i%2])
		}
		rl.DrawSphereEx(v3(up(base, size*0.55)), float32(size*0.55), 8, 10, partCream)
	})
	for i := range 12 {
		u := math.Mod(1.7*age+emberScatter(i, 1), 1)
		p := round(base, 2.4*float64(i), size*1.2*math.Sqrt(emberScatter(i, 2)))
		p[1] -= size*0.6 + u*(p[1]-s.at[1]-size*0.6)
		beam(v3(p), v3(up(p, 0.28)), 0.035, faint(healSky, uint8(230*fade)))
	}
	if beat := math.Mod(age, 1); age >= 1 && beat < 0.3 || s.still { // as the server zaps
		lit := 1 - beat/0.3
		if s.still {
			lit = 1
		}
		zig(0.11, lit, up(base, -size*0.5), [3]float64{base[0] + 0.35, s.at[1] + 1.9, base[2] - 0.2}, [3]float64{base[0] - 0.25, s.at[1] + 1.4, base[2] + 0.2}, up(s.at, 0.5))
		drawRingBand(s.at, 0, s.radius, faint(boltCore, uint8(110*lit)))
	}
}

// stageLater puts a later mix before the player for a picture (mixesdemo.go).
func stageLater(g *game, spot proto.Spot, now, yaw float64, at func(d, right float64) [3]float64) {
	tell := func(age, life float64, change func(*proto.Spot)) {
		change(&spot)
		spot.From, spot.Until = now-age, now-age+life
		g.learnSpot(spot)
	}
	switch spot.Mix {
	case "bowling":
		tell(0.42, 0.8, func(e *proto.Spot) {
			e.Family, e.Skill = progress.StoneWand, 2
			e.At, e.Yaw, e.Radius, e.Length, e.Width, e.Thick = at(6, -5.5), yaw+0.5, 0, 8, 3.6, 2
		})
	case "the_giant_snowball":
		tell(0.6, 1.2, func(e *proto.Spot) {
			e.Family, e.Skill = progress.Sling, 5
			e.At, e.Yaw, e.Radius, e.Length, e.Width, e.Thick = at(17, -13), yaw+math.Pi/2, 0, 14, 8, 8
		})
	case "the_ghost_parade":
		tell(1.4, 6, func(e *proto.Spot) {
			e.Family, e.Skill = progress.TwinDaggers, 3
			e.At, e.Yaw, e.Radius = at(5, -0.8), yaw+math.Pi/2-0.3, 0.8
		})
	case "ding_a_zap":
		tell(0.75, 1.2, func(e *proto.Spot) {
			e.Family, e.Skill = progress.StormRod, 0
			e.At, e.Yaw, e.Radius = at(8, 0), yaw+math.Pi*0.75, 5
		})
	case "little_thundercloud":
		tell(2.08, 5.4, func(e *proto.Spot) {
			e.Family, e.Skill = progress.StormRod, stormVane
			e.At, e.Radius, e.Chase = at(5, -3.6), 1.2, spot.ID+60
			g.sees(proto.Thing{ID: spot.ID + 60, Kind: proto.Sproutling, Pos: e.At, Yaw: yaw + math.Pi, Health: 60, Most: 60})
		})
	}
}
