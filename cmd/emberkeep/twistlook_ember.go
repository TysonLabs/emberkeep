package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Twists and masteries of the Fire Staff and the Ember Censer look
// (#482, docs/skills.md): each has a shape of its own, so that a friend
// across the room can tell which one it is, on top of its skill's effect.
// Harm is gold and cream and mending is sky with a plus, as everywhere.

// twistSeen is what the server told of a spot or a shot for its Twist's
// look.
type twistSeen struct {
	id     string     // the Twist's (weapons.json); "" for none
	from   [3]float64 // where it was put
	vel    [3]float64
	follow bool
	still  bool // reduced motion: nothing swings, hops or turns
	pickup bool // an ember on the ground, not a spot
}

// emberTwistID gives the id of the Twist a Shot, a Spot or a Laid was told with
// (proto.TwistLook), or "" for none.
func emberTwistID(f progress.Type, look int) string {
	at, choice := look/16, look%16
	if look <= 0 || at > progress.TwistMastery || combat.Of(f) == nil {
		return ""
	}
	if c := combat.Of(f).Choices(at); choice >= 1 && choice <= len(c) {
		return c[choice-1].ID
	}
	return ""
}

// twistOf gives what a spot's look keeps of its Twist.
func (g *game) twistOf(s proto.Spot) twistSeen {
	if s.Mix != "" {
		return twistSeen{} // a mix's look is its own (#484)
	}
	return twistSeen{id: emberTwistID(s.Family, s.Twist), from: s.At, vel: s.Vel, follow: s.Follow > 0, still: g.settings.ReducedMotion}
}

// learnEmber keeps an ember that lies on the ground for a friend (Pocket
// Ember), and says whether it was one. It is not solid: no body meets it.
func (g *game) learnEmber(e proto.Laid) bool {
	if e.What != proto.LaidPickup || emberTwistID(e.Type, e.Twist) != "pocket_ember" {
		return false
	}
	if finite3(e.Pos) && finite(e.From, e.Until) && e.Until > e.From && len(g.parts.embers) < maxLaid {
		if g.parts.embers == nil {
			g.parts.embers = map[int]proto.Laid{}
		}
		g.parts.embers[e.ID] = e
	}
	return true
}

// embersAt gives the embers that lie at a server time, and forgets those
// whose time is over.
func (g *game) embersAt(now float64) (out []spotLook) {
	for id, e := range g.parts.embers {
		if now >= e.Until {
			delete(g.parts.embers, id)
			continue
		}
		if now >= e.From {
			out = append(out, spotLook{at: e.Pos, radius: 0.6, heal: true, age: now - e.From, life: e.Until - e.From, family: e.Type, skill: e.Skill, id: id,
				tw: twistSeen{id: "pocket_ember", pickup: true, still: g.settings.ReducedMotion}})
		}
	}
	return out
}

// aimedEnd gives the circle at the far end of an aimed strip that bursts
// there (Fuse).
func aimedEnd(s *combat.Skill, at [3]float64, yaw float64) []spotLook {
	if s.Spot.End == nil || !s.Spot.End.Far {
		return nil
	}
	sin, cos := math.Sincos(yaw)
	at[0] += cos * s.Spot.Strip.Length
	at[2] += sin * s.Spot.Strip.Length
	return []spotLook{{at: at, radius: s.Spot.End.Radius, aimed: true}}
}

// rocketLook puts Rocket's flame under a keeper who is shot up, until they
// are down again.
func (g *game) rocketLook(who int, seed uint32, at [3]float64, s *combat.Skill) {
	if s == nil || s.Move == nil || s.Move.Up <= 0 || s.ID != "fire_ring" {
		return
	}
	from := g.sclock.server(g.now())
	g.blowSpots = append(g.blowSpots, blowSpot{look: spotLook{at: at, radius: 1, id: int(seed), family: progress.FireStaff, tw: twistSeen{id: "rocket", from: at, still: g.settings.ReducedMotion}},
		who: who, seed: seed, from: from, until: from + max(s.Move.Seconds, rocketTime), follow: true, ride: true})
}

// rocketTime is how long the flame shows, in seconds: up and down again.
const rocketTime = 0.9

// falling says whether a spot is one of Star Family's little stars that has
// not landed yet.
func (s spotLook) falling() bool {
	return s.tw.id == "star_family" && s.patch && s.life > 0.5
}

// twistAbility gives the effect of abilities.json a Twist's spot plays in
// place of its skill's, and whether it has its own answer.
func twistAbility(s spotLook) (name string, own bool) {
	switch s.tw.id {
	case "snowball_effect":
		return "", s.length > 0 // the ball itself
	case "star_family":
		if s.falling() {
			return "", true
		}
		return fireballBurst, s.patch
	case "fuse", "popcorn":
		if s.patch {
			return fireballBurst, true
		}
		return "", s.tw.id == "fuse"
	case "good_morning":
		return "", s.tw.follow
	case "keep_warm", "pop":
		return "", s.patch
	case "pocket_ember":
		return "", s.tw.pickup
	case "rocket", "pea_soup":
		return "", true // the fog itself
	}
	return "", false
}

var (
	peaSoup  = rl.NewColor(0xB9, 0xD6, 0x8C, 255) // pale vine green
	fuseCord = rl.NewColor(0x8A, 0x6B, 0x45, 255)
)

// solidly draws what is not see-through in the middle of the ground's
// shapes, which write no depth.
func solidly(draw func()) {
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	draw()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
}

func up(p [3]float64, y float64) [3]float64 { p[1] += y; return p }

// round gives a point at an angle and a distance across the ground.
func round(p [3]float64, a, r float64) [3]float64 {
	sin, cos := math.Sincos(a)
	return [3]float64{p[0] + r*cos, p[1], p[2] + r*sin}
}

func midway(a, b [3]float64, k float64) [3]float64 {
	for i := range a {
		a[i] += (b[i] - a[i]) * k
	}
	return a
}

// emberScatter gives a number from 0 to 1 that is always the same for i.
func emberScatter(i int, salt float64) float64 {
	_, f := math.Modf(math.Abs(math.Sin(float64(i)*12.9898+salt*78.233)) * 43758.5453)
	return f
}

// drawFlame draws a tongue of gold with a cream heart.
func drawFlame(at [3]float64, high, wide float64) {
	rl.DrawCylinderEx(v3(at), v3(up(at, high)), float32(wide), 0, 6, friendGold)
	rl.DrawCylinderEx(v3(up(at, 0.02)), v3(up(at, high*0.6)), float32(wide*0.55), 0, 6, partCream)
}

func ball(at [3]float64, r float64, col rl.Color) { rl.DrawSphereEx(v3(at), float32(r), 7, 9, col) }

// drawPlus draws a standing sky plus, thick enough to be read from any side.
func drawPlus(at [3]float64, size float64) {
	l, w := float32(size), float32(size/3)
	rl.DrawCube(v3(at), l, w, w, healSky)
	rl.DrawCube(v3(at), w, l, w, healSky)
	rl.DrawCube(v3(at), w, w, l, healSky)
}

// drawRays draws cones out of a ball all round it, in the upright plane that
// turns with a and in the flat one.
func drawRays(at [3]float64, n int, from, to, wide, a float64, col rl.Color) {
	for i := range n {
		t := a + 2*math.Pi*float64(i)/float64(n)
		sin, cos := math.Sincos(t)
		rl.DrawCylinderEx(v3(round(at, t, from)), v3(round(at, t, to)), float32(wide), 0, 5, col)
		rl.DrawCylinderEx(v3([3]float64{at[0] + from*cos, at[1] + from*sin, at[2]}), v3([3]float64{at[0] + to*cos, at[1] + to*sin, at[2]}), float32(wide), 0, 5, col)
		rl.DrawCylinderEx(v3([3]float64{at[0], at[1] + from*sin, at[2] + from*cos}), v3([3]float64{at[0], at[1] + to*sin, at[2] + to*cos}), float32(wide), 0, 5, col)
	}
}

// drawEmberSpot draws a spot's Twist, and says whether that is all of it:
// if not, its circle or strip is drawn as its skill's is.
func drawEmberSpot(s spotLook) bool {
	if s.tw.id == "" || s.aimed {
		return false
	}
	t := s.age
	if s.tw.still {
		t = 0
	}
	u := 1.0
	if s.life > 0 {
		u = max(0, min(1, s.age/s.life))
	}
	edge, fill := spotColours(s)
	ring := func(r float64) {
		drawRingBand(s.at, r-0.06, r+0.06, edge)
	}
	switch s.tw.id {
	case "creeping_fire":
		drawCreeping(s, t)
	case "popcorn":
		if s.patch {
			drawPopped(s, u)
			return true
		}
		solidly(func() {
			for i := range 14 {
				at := round(s.at, 2*math.Pi*emberScatter(i, 1), s.radius*math.Sqrt(emberScatter(i, 2))*0.9)
				hop := math.Abs(math.Sin(t*(4+2*emberScatter(i, 3))+6*emberScatter(i, 4))) * (0.4 + 0.9*u)
				ball(up(at, 0.15+hop), 0.13+0.1*u, partCream)
			}
		})
	case "hoop":
		drawHoop(s, t)
		ring(s.radius)
		return true
	case "rocket":
		drawRocket(s, t, u)
		return true
	case "fire_curtain":
		drawCurtain(s, t)
	case "fuse":
		if s.patch {
			drawBang(s, u)
			ring(s.radius)
			return true
		}
		drawFuse(s, u)
		return true
	case "snowball_effect":
		if s.length > 0 {
			drawSnowball(s, u)
			return true
		}
	case "star_family":
		if s.falling() {
			drawRingBand(s.at, 0, s.radius, fill)
			ring(s.radius)
			at := midway([3]float64{s.at[0] + fallFrom[0]*0.6, s.at[1] + fallFrom[1]*0.6, s.at[2] + fallFrom[2]*0.6}, up(s.at, 0.3), u)
			solidly(func() { drawLittleStar(at, t) })
			return true
		}
	case "walking_ring":
		// Lights that trot round the rim: up, down, up, down.
		solidly(func() {
			for i := range 10 {
				step := math.Abs(math.Sin(t*5 + float64(i%2)*math.Pi/2))
				at := up(round(s.at, 2*math.Pi*float64(i)/10+t*0.5, s.radius), 0.25+0.35*step)
				ball(at, 0.2, healSky)
				ball(up(at, 0.12), 0.12, partCream)
			}
		})
	case "late_bloom":
		drawBloom(s, u)
	case "pass_it_on":
		if s.tw.follow {
			drawPassed(s, t)
			return true
		}
	case "pocket_ember":
		if s.tw.pickup {
			drawPocketEmber(s, t)
			return true
		}
	case "pop":
		if s.patch {
			drawPuff(s, u)
			return true
		}
	case "keep_warm":
		if s.patch {
			drawSoak(s, u)
			return true
		}
	case "giggle_smoke":
		drawGiggles(s, t)
	case "pea_soup":
		// Fog in heaps, higher than a head, over all of the ground.
		for i := range 36 {
			at := round(s.at, 2*math.Pi*emberScatter(i, 1)+t*0.08, (s.radius-0.4)*math.Sqrt(emberScatter(i, 2)))
			ball(up(at, 0.3+1.9*emberScatter(i, 3)), 0.65+0.35*emberScatter(i, 4), faint(peaSoup, 100))
		}
	case "good_morning":
		if s.tw.follow {
			drawRingBand(s.at, 0.75, 0.85, healSky)
			solidly(func() { drawSun(up(s.at, overHead+0.6), 0.28, t) })
			return true
		}
		solidly(func() { drawSun(up(s.at, 0.4+2.6*min(1, 2*u)), 0.8, t) })
	}
	return false
}

// drawCreeping draws the way the fire crawls: arrowheads before it, and
// little flames that die down where it has been.
func drawCreeping(s spotLook, t float64) {
	speed := math.Hypot(s.tw.vel[0], s.tw.vel[2])
	if speed < 1e-6 {
		return
	}
	way := math.Atan2(s.tw.vel[2], s.tw.vel[0])
	for i := range 2 {
		tip := up(round(s.at, way, s.radius+0.9+0.7*float64(i)), spotLift)
		for _, side := range []float64{-1, 1} {
			rl.DrawCylinderEx(v3(tip), v3(round(tip, way+side*2.4, 0.9)), 0.09, 0.09, 4, friendGold)
		}
	}
	gone := dist(s.tw.from, s.at)
	solidly(func() {
		for i := 0; float64(i)*0.7 < gone; i++ {
			old := (gone - float64(i)*0.7) / speed // seconds since it was there
			left := 1 - old/4
			if left <= 0 {
				continue
			}
			for side := -1; side <= 1; side += 2 {
				at := round(round(s.tw.from, way, float64(i)*0.7-s.radius*0.6), way+math.Pi/2, float64(side)*(0.5+0.8*emberScatter(i, float64(side))))
				drawFlame(at, 0.7*left*(1+0.15*math.Sin(9*t+float64(i))), 0.16*left)
			}
		}
	})
}

// drawPopped draws the fire going pop: popped corn thrown up and out.
func drawPopped(s spotLook, u float64) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, uint8(110*(1-u))))
	drawRingBand(s.at, s.radius-0.08, s.radius+0.08, friendGold)
	solidly(func() {
		for i := range 22 {
			at := up(round(s.at, 2*math.Pi*emberScatter(i, 1), s.radius*(0.25+0.75*u)*(0.35+0.65*emberScatter(i, 2))), 0.3+(1.2+2*emberScatter(i, 3))*math.Sin(math.Pi*(0.2+0.7*u)))
			r := 0.2 * (1 - 0.3*u)
			ball(at, r, partCream)
			ball(round(at, float64(i), r), r*0.8, partCream)
			ball(up(round(at, float64(i)+2.1, r*0.8), r*0.4), r*0.8, partCream)
			ball(up(at, -r*0.5), r*0.6, friendGold)
		}
	})
}

// drawHoop draws the hoop a keeper wears: a thick ring at the waist with
// flames that run round it.
func drawHoop(s spotLook, t float64) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 30))
	const n = 28
	solidly(func() {
		at := func(i int) [3]float64 {
			a := 2 * math.Pi * float64(i) / n
			return up(round(s.at, a, s.radius*0.92), 1+0.16*math.Sin(a+4*t))
		}
		for i := range n {
			rl.DrawCylinderEx(v3(at(i)), v3(at(i+1)), 0.13, 0.13, 6, friendGold)
			if i%2 == 0 {
				drawFlame(at(i), 0.55+0.2*math.Sin(7*t+float64(i)*1.7), 0.17)
			}
		}
	})
}

// drawRocket draws the flame under a keeper who is shot up, and its puffs on
// the ground they left.
func drawRocket(s spotLook, t, u float64) {
	ground := [3]float64{s.at[0], min(s.tw.from[1], s.at[1]), s.at[2]}
	for i := range 8 {
		ball(up(round(ground, float64(i)*math.Pi/4, 0.5+1.6*u), 0.25), 0.4*(1-0.5*u), faint(partCream, uint8(150*(1-u))))
	}
	long := min(1.6, 0.5+s.at[1]-ground[1]) * (1 - 0.6*u)
	flick := 1 + 0.12*math.Sin(40*t)
	solidly(func() {
		rl.DrawCylinderEx(v3(up(s.at, 0.1)), v3(up(s.at, -long*flick)), 0.38, 0, 8, friendGold)
		rl.DrawCylinderEx(v3(up(s.at, 0.12)), v3(up(s.at, -long*0.6)), 0.2, 0, 8, partCream)
	})
}

// curtainHigh is how high the Fire Curtain stands, in blocks.
const curtainHigh = 3.0

// drawCurtain draws a wall of fire along the middle of a strip: hanging
// folds of see-through gold with bright tongues on top.
func drawCurtain(s spotLook, t float64) {
	sin, cos := math.Sincos(s.yaw)
	n := max(1, int(s.length/0.5))
	at := func(i int, y float64) [3]float64 {
		along, fold := s.length*float64(i)/float64(n), 0.22*math.Sin(float64(i)*1.6+3*t)
		return [3]float64{s.at[0] + along*cos - fold*sin, s.at[1] + y, s.at[2] + along*sin + fold*cos}
	}
	grow := min(1, s.age/0.25)
	top := func(i int) float64 { return grow * (curtainHigh - 0.5 + 0.3*math.Sin(float64(i)*2.3+6*t)) }
	for i := range n {
		quad(v3(at(i, spotLift)), v3(at(i+1, spotLift)), v3(at(i+1, top(i+1))), v3(at(i, top(i))), faint(friendGold, uint8(120+30*(i%2))))
	}
	solidly(func() {
		for i := range n + 1 {
			drawFlame(at(i, top(i)-0.15), 0.65*grow, 0.2)
			if i%4 == 0 {
				rl.DrawCylinderEx(v3(at(i, 0)), v3(at(i, top(i))), 0.05, 0.05, 5, partCream)
			}
		}
	})
}

// drawFuse draws a cord on the ground, a spark that runs along it, and the
// circle where it will go off.
func drawFuse(s spotLook, u float64) {
	sin, cos := math.Sincos(s.yaw)
	at := func(along float64) [3]float64 {
		side := 0.12 * math.Sin(along*2.6)
		return [3]float64{s.at[0] + along*cos - side*sin, s.at[1] + 0.12, s.at[2] + along*sin + side*cos}
	}
	end := up(at(s.length), -0.12)
	drawRingBand(end, 0, fuseRadius*u, faint(friendGold, 70))
	drawRingBand(end, fuseRadius-0.06, fuseRadius+0.06, friendGold)
	solidly(func() {
		for d := s.length * u; d < s.length; d += 0.25 {
			rl.DrawCylinderEx(v3(at(d)), v3(at(min(s.length, d+0.25))), 0.11, 0.11, 5, fuseCord)
		}
		spark := up(at(s.length*u), 0.12)
		ball(spark, 0.3, partCream)
		drawRays(spark, 6, 0.2, 0.9, 0.12, 9*u, friendGold)
	})
}

// fuseRadius is how wide the Fuse's burst is, as weapons.json has it.
var fuseRadius = func() float64 {
	if s := twistedSkill(progress.FireStaff, 2, 2); s != nil && s.Spot != nil && s.Spot.End != nil && s.Spot.End.Radius > 0 {
		return s.Spot.End.Radius
	}
	return 3
}()

// twistedSkill gives the skill a choice changes, as it changes it.
func twistedSkill(f progress.Type, at, choice int) *combat.Skill {
	w := combat.Of(f)
	c := w.Choice(combat.Pick{At: at, Choice: choice})
	if c == nil {
		return nil
	}
	var t progress.Twists
	if at == progress.TwistMastery {
		t.Mastery = uint8(choice)
	} else {
		t.Picks[at] = uint8(choice)
	}
	return w.Twisted(t).Pick(c.Skill)
}

// drawBang draws the Fuse going off: a star of gold with a cream heart.
func drawBang(s spotLook, u float64) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, uint8(120*(1-u))))
	at := up(s.at, 0.8)
	ball(at, s.radius*(0.35+0.5*u), faint(friendGold, uint8(120*(1-u))))
	solidly(func() {
		drawRays(at, 9, 0.3, s.radius*(0.5+0.5*u), 0.28*(1-0.7*u), 0.2, friendGold)
		ball(at, 0.7*(1-0.8*u), partCream)
	})
}

// snowballRolls is how the Snowball Effect's ball goes, as weapons.json has
// it.
var snowballRolls = func() combat.Rolls {
	if s := twistedSkill(progress.FireStaff, 3, 2); s != nil && s.Shot != nil && s.Shot.Rolls != nil {
		return *s.Shot.Rolls
	}
	return combat.Rolls{Blocks: 8, Speed: 8, From: 1, To: 3}
}()

// drawSnowball draws the ball of fire that rolls along its strip and grows:
// gold, with cream bands that go round as it rolls, and the way it will go.
func drawSnowball(s spotLook, u float64) {
	lane := s
	lane.aimed, lane.tw = true, twistSeen{} // faint
	drawStrip(lane)
	sin, cos := math.Sincos(s.yaw)
	goes := s.length * u
	r := snowballRolls.Wide(goes/snowballRolls.Blocks) / 2
	at := [3]float64{s.at[0] + goes*cos, s.at[1] + r, s.at[2] + goes*sin}
	solidly(func() {
		rl.DrawSphereEx(v3(at), float32(r), 12, 16, friendGold)
		for band := range 3 {
			across := (float64(band) - 1) * 0.55 * r
			wide := math.Sqrt(r*r-across*across) * 1.01
			for i := range 9 { // a band with a gap in it: its turning is seen
				p := func(i int) rl.Vector3 {
					a := float64(i)*math.Pi/6 - goes/r + float64(band)*0.9
					return v3([3]float64{at[0] + wide*math.Cos(a)*cos - across*sin, at[1] + wide*math.Sin(a), at[2] + wide*math.Cos(a)*sin + across*cos})
				}
				rl.DrawCylinderEx(p(i), p(i+1), float32(0.07+0.05*r), float32(0.07+0.05*r), 5, partCream)
			}
		}
		// A curl on each side, that turns too.
		for _, side := range []float64{-1, 1} {
			p := func(i int) rl.Vector3 {
				a, out := float64(i)*0.6-goes/r, 0.72*r*float64(i)/14
				across := side * math.Sqrt(r*r-out*out) * 1.01
				return v3([3]float64{at[0] + out*math.Cos(a)*cos - across*sin, at[1] + out*math.Sin(a), at[2] + out*math.Cos(a)*sin + across*cos})
			}
			for i := range 14 {
				rl.DrawCylinderEx(p(i), p(i+1), float32(0.05+0.05*r), float32(0.05+0.05*r), 5, partCream)
			}
		}
		for i := range 5 {
			back := float64(i+1) * 0.55
			if back < goes {
				drawFlame([3]float64{at[0] - back*cos, s.at[1], at[2] - back*sin}, 0.7-0.1*float64(i), 0.2)
			}
		}
	})
}

// drawLittleStar draws a star with points all round and a tail.
func drawLittleStar(at [3]float64, t float64) {
	ball(at, 0.3, partCream)
	drawRays(at, 5, 0.2, 0.75, 0.16, 5*t, friendGold)
	tail := [3]float64{at[0] + fallFrom[0]*0.12, at[1] + fallFrom[1]*0.12, at[2] + fallFrom[2]*0.12}
	rl.DrawCylinderEx(v3(at), v3(tail), 0.2, 0, 6, partCream)
}

// drawBloom draws Late Bloom: buds round the ring that fatten, and at the
// end great open flowers.
func drawBloom(s spotLook, u float64) {
	const n = 9
	solidly(func() {
		for i := range n {
			foot := round(s.at, 2*math.Pi*float64(i)/n, s.radius*0.85)
			if !s.patch {
				top := up(foot, 0.25+0.6*u)
				rl.DrawCylinderEx(v3(foot), v3(top), 0.05, 0.05, 5, peaSoup)
				ball(top, 0.1+0.16*u, healSky)
				ball(up(top, 0.1+0.14*u), 0.05+0.07*u, partCream)
				continue
			}
			top := up(foot, 1.1)
			rl.DrawCylinderEx(v3(foot), v3(top), 0.06, 0.06, 5, peaSoup)
			open := 0.3 + 0.7*min(1, 2*u)
			for p := range 6 {
				ball(up(round(top, float64(p)*math.Pi/3, 0.42*open), 0.1), 0.24*open, healSky)
			}
			ball(up(top, 0.12), 0.24*open, partCream)
		}
	})
}

// overHead is how high over a keeper's feet a light clears their hat, in
// blocks.
const overHead = 3.3

// drawPassed draws Pass It On's glow: it hops over in an arc with a ribbon
// behind it, and then rides over its friend's head.
func drawPassed(s spotLook, t float64) {
	const hop = 0.45
	over := up(s.at, overHead)
	drawRingBand(s.at, 0.75, 0.85, healSky)
	if k := s.age / hop; k < 1 {
		arc := func(k float64) [3]float64 {
			return up(midway(up(s.tw.from, 0.5), over, k), 1.6*math.Sin(math.Pi*k))
		}
		solidly(func() {
			for i := range 8 {
				a, b := max(0, k-0.6)+min(0.6, k)*float64(i)/8, max(0, k-0.6)+min(0.6, k)*float64(i+1)/8
				rl.DrawCylinderEx(v3(arc(a)), v3(arc(b)), float32(0.02+0.015*float64(i)), float32(0.035+0.015*float64(i)), 6, healSky)
			}
			ball(arc(k), 0.3, partCream)
		})
		return
	}
	solidly(func() {
		ball(up(over, 0.08*math.Sin(5*t)), 0.2, partCream)
		for i := range 10 { // a loop of ribbon round it
			a := 2*t + 2*math.Pi*float64(i)/10
			rl.DrawCylinderEx(v3(up(round(over, a, 0.5), 0.12*math.Sin(2*a))), v3(up(round(over, a+0.63, 0.5), 0.12*math.Sin(2*a+1.26))), 0.07, 0.07, 5, healSky)
		}
	})
}

// drawPocketEmber draws an ember that waits on the ground: a cream light in
// a sky bowl, with a plus over it. It blinks before it goes.
func drawPocketEmber(s spotLook, t float64) {
	drawRingBand(s.at, 0, 0.7, faint(healSky, 70))
	drawRingBand(s.at, 0.66, 0.74, healSky)
	if left := s.life - s.age; left < 3 && math.Mod(left, 0.5) < 0.25 && !s.tw.still {
		return
	}
	at := up(s.at, 0.5+0.1*math.Sin(3*t))
	solidly(func() {
		rl.DrawCylinderEx(v3(up(s.at, 0.05)), v3(up(s.at, 0.3)), 0.2, 0.36, 8, healSky)
		ball(at, 0.27, partCream)
		drawPlus(up(at, 0.75), 0.5)
	})
}

// drawPuff draws a shield that pops: a ring of cream puffs thrown out.
func drawPuff(s spotLook, u float64) {
	out := s.radius * (0.3 + 0.7*math.Sqrt(u))
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, friendGold)
	drawRingBand(up(s.at, 0.9), out-0.12, out+0.12, faint(friendGold, uint8(230*(1-u))))
	for i := range 12 {
		ball(up(round(s.at, 2*math.Pi*float64(i)/12, out), 0.9), 0.42*(1-0.5*u), faint(partCream, uint8(220*(1-0.8*u))))
	}
}

// drawSoak draws what is left of a shield soaking into its wearer: sky
// rings that close in on them, and a plus that rises.
func drawSoak(s spotLook, u float64) {
	for i := range 3 {
		r := (0.5 + 0.35*float64(i)) * (1 - 0.75*u)
		drawRingBand(up(s.at, 0.5+0.5*float64(i)), r, r+0.12, healSky)
	}
	solidly(func() { drawPlus(up(s.at, overHead-0.2+0.7*u), 0.6) })
}

// drawGiggles draws laughing mouths of cream that bounce over the smoke.
func drawGiggles(s spotLook, t float64) {
	solidly(func() {
		for i := range 7 {
			a := 2*math.Pi*float64(i)/7 + 0.3
			at := up(round(s.at, a, s.radius*(0.35+0.5*emberScatter(i, 2))), 1.3+0.35*math.Abs(math.Sin(6*t+float64(i))))
			// A grin with two round eyes, that looks out from the middle.
			side := a + math.Pi/2
			for k := range 6 {
				p := func(k int) [3]float64 {
					b := math.Pi * float64(k) / 6
					return up(round(at, side, 0.42*math.Cos(b)), -0.34*math.Sin(b))
				}
				rl.DrawCylinderEx(v3(p(k)), v3(p(k+1)), 0.075, 0.075, 5, partCream)
			}
			for _, e := range []float64{-0.2, 0.2} {
				ball(up(round(at, side, e), 0.24), 0.1, partCream)
			}
		}
	})
}

// drawSun draws Good Morning's sun, with the plus of mending under it.
func drawSun(at [3]float64, r, t float64) {
	ball(at, r, partCream)
	drawRays(at, 8, r*1.15, r*1.9, r*0.22, 0.6*t, friendGold)
	drawPlus(up(at, -r*2.6), r*1.5)
}

// drawEmberShot draws what a Twist puts on a shot, over its skill's effect.
func drawEmberShot(s shotLook) {
	if s.stopped >= 0 {
		return
	}
	switch s.twist {
	case "three_little_fires":
		if s.little {
			solidlyShot(s, 0.3)
			return
		}
		// Three lights that circle the big ball: they will part from it.
		for i := range 3 {
			sin, cos := math.Sincos(s.gone*0.9 + 2*math.Pi*float64(i)/3)
			ball([3]float64{s.at[0] - s.dir[2]*cos*0.9, s.at[1] + sin*0.9, s.at[2] + s.dir[0]*cos*0.9}, 0.24, partCream)
		}
	case "snowball_effect":
		solidlyShot(s, 0.5)
	}
}

// solidlyShot draws a round ball of gold with a cream heart in front, and a
// tail of flame.
func solidlyShot(s shotLook, r float64) {
	at := v3(s.at)
	rl.DrawSphereEx(at, float32(r), 8, 10, friendGold)
	rl.DrawSphereEx(alongV(at, s.dir, r*0.5), float32(r*0.75), 8, 10, partCream)
	rl.DrawCylinderEx(at, alongV(at, s.dir, -4*r), float32(r*0.85), 0, 7, friendGold)
}

// littleSpeed is what a small ball flies slower than, in blocks a second:
// the server's splitSpeed is 12, and no whole shot is so slow.
const littleSpeed = 15.0
