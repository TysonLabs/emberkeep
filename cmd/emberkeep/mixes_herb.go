package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the three mixes with the Herb Satchel look (#469): The Garden Fence,
// Room Service and Tucked In. The server's side is its mixes_herb.go.

// petals are the fence's flowers: cream, blossom and violet, each with a gold
// heart. Never red, which is an enemy's.
var petals = [3]rl.Color{partCream, rl.NewColor(0xEE, 0xB4, 0xD2, 255), smokeViolet}

// spearGap is about how far apart the spears of a fence stand, in blocks
// (drawSpearLaid).
const spearGap = 0.78

// drawMixHerb draws one of these mixes' Spot, at an age, and fading from 1 to
// 0 at its end.
func drawMixHerb(s spotLook, age, fade float64) {
	switch s.mix {
	case "the_garden_fence":
		solidly(func() { drawFlowerFence(s, age, fade) })
	case "tucked_in":
		solidly(func() { drawBlanket(s, age, fade) })
	}
}

// drawFlowerFence draws a vine that winds up each spear of a fence, one after
// the other, and opens its flowers. A ring's are the circle's edge.
func drawFlowerFence(s spotLook, age, fade float64) {
	long := s.width
	if s.length == 0 {
		long = 2 * math.Pi * s.radius
	}
	n := max(2, int(math.Round(long/spearGap)))
	f := bearing(s.at, s.yaw)
	for i := range n {
		foot := s.at
		if s.length > 0 {
			foot = f.p3(s.length/2, long*((float64(i)+0.5)/float64(n)-0.5), 0)
		} else {
			foot = round(s.at, s.yaw+2*math.Pi*float64(i)/float64(n), s.radius)
		}
		grown := smoothly((age-0.03*float64(i%8))/0.4) * fade
		if grown <= 0.02 {
			continue
		}
		sway := 0.0
		if !s.still {
			sway = 0.05 * math.Sin(2.6*age+float64(i))
		}
		const turns, tall, bits = 2.2, 1.75, 11
		at := func(u float64) [3]float64 {
			p := round(foot, 2*math.Pi*turns*u+float64(i), 0.17)
			p[0], p[1] = p[0]+sway*u, p[1]+tall*u
			return p
		}
		for k := range bits {
			u, v := float64(k)/bits, float64(k+1)/bits
			if u > grown {
				break
			}
			beam(v3(at(u)), v3(at(min(v, grown))), 0.055, hedgeGreens[(i+k/3)%3])
			if k%3 == 1 {
				slingCube(at(u), 0.26, i+k, hedgeGreens[2])
			}
		}
		for k, u := range []float64{0.45, 0.72, 1} {
			if open := smoothly((grown - u + 0.25) / 0.25); grown >= u-0.25 && (i+k)%4 != 3 {
				p := round(at(u), 2.4*float64(i+k), 0.13)
				drawPetals(p, (0.19+0.05*float64((i+2*k)%3))*open, 2.4*float64(i+k), petals[(i+k)%3])
			}
		}
		slingCube([3]float64{foot[0], foot[1] + 0.08, foot[2]}, 0.3*grown, i, hedgeGreens[0]) // a tuft
	}
}

// drawPetals draws a flower of five that looks out to a side and a little up.
func drawPetals(at [3]float64, r, yaw float64, col rl.Color) {
	f := bearing(at, yaw)
	for i := range 5 {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / 5)
		rl.DrawSphereEx(f.p(0.05*sin, r*cos, r*sin), float32(r*0.62), 4, 6, col)
	}
	rl.DrawSphereEx(f.p(0.09, 0, 0), float32(r*0.55), 5, 6, friendGold)
}

// drawBlanket draws a quilt of leaves over a sleeper: it lies on the ground
// in folds, comes up to under its eyes, and has a cream hem and the weed's own
// bow. It comes up as the vine tucks it in, and slides down at its end.
func drawBlanket(s spotLook, age, fade float64) {
	up := smoothly(age/0.45) * fade
	if up <= 0.02 {
		return
	}
	breath := 0.0
	if !s.still {
		breath = 0.025 * math.Sin(2*age)
	}
	tall := s.tall
	if tall <= 0 {
		tall = 1.6 // a dummy
	}
	const rows, sides = 4, 24
	high := min(1.5, 0.29*tall) * up
	// Out in folds at the ground, and up and in to the body.
	at := func(row, i int) rl.Vector3 {
		u, a := float64(row)/rows, 2*math.Pi*float64(i)/sides
		r := s.radius * (1 + breath) * (1.42 - 0.34*u - 0.12*u*u)
		if row == 0 {
			r += 0.07 * float64(1-2*(i%2))
		}
		sin, cos := math.Sincos(s.yaw + a)
		return v3([3]float64{s.at[0] + r*cos, s.at[1] + 0.04 + high*math.Sin(u*math.Pi/2), s.at[2] + r*sin})
	}
	for row := range rows {
		for i := range sides {
			col := hedgeGreens[(i/2+row)%3]
			if n := i/2 + 5*(row/2); row%2 == 0 && n%4 == 1 {
				col = petals[1+n%2] // a flower on it
			}
			quad(at(row, i), at(row, i+1), at(row+1, i+1), at(row+1, i), shaded(col, 0.82+0.18*float64(row+1)/rows))
		}
	}
	for i := range sides {
		beam(at(rows, i), at(rows, i+1), float32(0.08*up), partCream) // the hem that is folded over
	}
	bow := at(rows, 0)
	f := bearing([3]float64{float64(bow.X), float64(bow.Y), float64(bow.Z)}, s.yaw)
	for _, e := range []float64{-1, 1} {
		rod(f.p(0.05, 0, 0), f.p(0.1, 0.28*e, 0.05), 0.03, 0.12, 5, friendGold)
	}
	rl.DrawSphereEx(f.p(0.07, 0, 0), 0.075, 5, 6, partCream)
}

// drawLidCup draws a lid of Room Service on its way: flat as a tray, with a
// cup on it, and the cup's plus over that.
func drawLidCup(s shotLook) {
	if s.stopped >= 0 {
		return // the cup is drunk: the mending shows itself
	}
	at := v3(s.at)
	at.Y -= 0.2
	rl.DrawRenderBatchActive()
	drawKitchenThing(figure.KitchenLid, at, turnedBy{math.Atan2(s.dir[2], s.dir[0]) * 180 / math.Pi, 90, s.gone * 60}, 1.1)
	drawCup([3]float64{s.at[0], s.at[1] - 0.12, s.at[2]}, s.gone/8)
	for i := range 4 { // the air behind it
		a, b := 0.5+0.45*float64(i), 0.5+0.45*float64(i+1)
		for _, e := range []float64{-0.28, 0.28} {
			side := func(d float64) rl.Vector3 {
				p := alongV(at, s.dir, -d)
				return rl.NewVector3(p.X-float32(s.dir[2]*e), p.Y, p.Z+float32(s.dir[0]*e))
			}
			beam(side(a), side(b), 0.035, faint(healSky, uint8(220-45*i)))
		}
	}
}

// stageHerb puts one of these mixes before the player for a picture
// (mixesdemo.go).
func stageHerb(g *game, spot proto.Spot, now, yaw float64, at func(d, right float64) [3]float64) {
	switch spot.Mix {
	case "the_garden_fence":
		mid := at(6, -1.5)
		l := proto.Laid{ID: spot.ID + 70, Who: me, What: proto.LaidWall, Type: progress.Spear, Skill: 3, Pos: mid, Yaw: yaw + 0.5, Size: [3]float64{7, 2.4, 1.5}, From: now - 2, Until: now + 3}
		g.learnLaid(l)
		for _, o := range g.parts.laid {
			o.heard = now - 1
		}
		spot.Family, spot.Skill, spot.Radius = progress.HerbSatchel, 4, 0
		spot.Yaw, spot.Length, spot.Width = l.Yaw, 1.5, 7
		sin, cos := math.Sincos(l.Yaw)
		spot.At = [3]float64{mid[0] - cos*0.75, mid[1], mid[2] - sin*0.75}
		spot.From, spot.Until = now-1.2, now+3
		g.learnSpot(spot)
		foe := [3]float64{mid[0] + cos*1.9, mid[1], mid[2] + sin*1.9}
		g.sees(proto.Thing{ID: spot.ID + 71, Kind: proto.Sproutling, Pos: foe, Yaw: l.Yaw + math.Pi, Health: 60, Most: 60})
		g.learnPinned(proto.Pinned{Thing: spot.ID + 71, Until: now + 1.8})
	case "tucked_in":
		id := spot.ID + 72
		spot.Family, spot.Skill, spot.Chase = progress.HerbSatchel, 4, id
		spot.At, spot.Radius, spot.Yaw = at(4.5, -2.4), 0.8, yaw+math.Pi-0.4
		spot.From, spot.Until = now-1.2, now+4
		g.sees(proto.Thing{ID: id, Kind: proto.Sproutling, Pos: spot.At, Yaw: spot.Yaw, Health: 60, Most: 60})
		g.learnSpot(spot)
		g.hear([]proto.Event{proto.Status{Thing: id, What: proto.StatusAsleep, Until: now + 4, At: now}})
	case "room_service":
		mid := at(6, -3.2)
		g.learnSpot(proto.Spot{ID: spot.ID + 73, Who: me + 1, Family: progress.HerbSatchel, Skill: 1, At: mid, Radius: 3, From: now - 1.5, Until: now + 4, Heal: true})
		m := combat.BuiltMixes().Of(spot.Mix)
		for i := range m.Lids.Most {
			sin, cos := math.Sincos(yaw + math.Pi*(0.2+0.5*float64(i)))
			g.learnShot(proto.Shot{ID: spot.ID + 80 + i, Who: me, Family: progress.ThrowingAxes, Skill: 5, From: chestOf(mid), Dir: [3]float64{cos, 0, sin}, Speed: m.Lids.Speed, Range: 12,
				At: now - 0.2 - 0.03*float64(i), Mends: true, Width: 1.2, Mix: spot.Mix})
		}
	}
}

// chestOf gives where a shot flies over a place on the ground.
func chestOf(at [3]float64) [3]float64 { return up(at, 1.6) }
