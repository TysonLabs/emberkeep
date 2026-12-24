package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Storm Rod looks (#469, docs/storyboards/storm-rod.md): lightning
// never fills a place. It is a bold zigzag from star to star, lilac white
// with a violet edge so that it reads at noon, there for a moment and gone.
// The gold edge on the ground says it is the keepers'.

// Its skills' places.
const (
	stormLeap = 1 + iota
	stormBlink
	stormSocks
	stormVane
	stormJoin
)

var _ = lookAs(weaponLook{
	of:    progress.StormRod,
	tag:   "Zap & Blink · Far Away",
	about: "A star is stuck in it. Its lightning hops to everybody!",
	make: func(_ figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.StormRodItem(upload)}
	},
	shot: "storm_spark",
	skills: map[string]skillLook{
		"leapfrog":       {shot: "storm_hop", burst: "storm_zap"},
		"blink":          {move: "storm_blink"},
		"static_socks":   {burst: "storm_pop"},
		"weather_vane":   {burst: "storm_strike"},
		"join_the_stars": {burst: "storm_zap"}, // where each star sticks
	},
	drawShot: drawStormShot,
	drawSpot: drawStorm,
	drawLaid: drawForgotten,
	hears:    takesHand,
	moves:    seesPlanted,
	away:     func(a *pose.Animator) bool { return rodPlanted[a] },
	uses:     handHeldOut,
	show:     showStorm,
	sounds: weaponSounds{
		onHurt: map[string]bool{"static_socks": false, "join_the_stars": false},
		spot:   stormHeard,
		flies:  map[string]float64{"blink": 0.04},
	},
})

// stormHeard: lightning is heard where it strikes, the stars as they are
// gathered or put up, and the rod as long as it stands.
func stormHeard(stem string, s spotLook, m moments) moments {
	strikes := moments{begins: stem + "_hit"}
	switch s.skill {
	case stormLeap:
		if s.patch {
			return strikes
		}
	case stormSocks:
		if s.patch {
			return strikes
		}
		m = moments{begins: stem + "_star"}
		if s.inner < 0.5 {
			m.goes = stem + "_loop" // the first hums for all of them
		}
		return m
	case stormVane:
		if s.patch {
			return strikes
		}
		if s.radius >= 2 {
			return moments{goes: stem + "_loop", ends: stem + "_end"}
		}
	case stormJoin:
		switch {
		case s.form != proto.Triangle:
			return moments{begins: stem + "_start"}
		case s.life > 0.32: // the server's burstShown, as drawJoin knows it
			return strikes
		}
		return moments{goes: stem + "_travel"}
	}
	return moments{}
}

var (
	boltCore  = rl.NewColor(0xFB, 0xF6, 0xFF, 255)
	boltRim   = rl.NewColor(0x7A, 0x5A, 0xC8, 255)
	nightTube = rl.NewColor(0x3E, 0x3A, 0x6C, 255)
	nightSoft = rl.NewColor(0x58, 0x52, 0x8C, 255)
	rodBrass  = rl.NewColor(0xCE, 0xA6, 0x4E, 255)
)

// rodPlanted are the bodies whose rod stands in the ground: the basic attack
// is a snap of the fingers then.
var rodPlanted = map[*pose.Animator]bool{}

// seesPlanted works out whose rod is planted. It changes nothing of the body.
func seesPlanted(g *game, in physics.Input) physics.Input {
	rodPlanted = map[*pose.Animator]bool{}
	now := g.sclock.server(g.now())
	for _, s := range g.spots {
		if s.Family != progress.StormRod || s.Skill != stormVane || s.Patch || s.Radius < 2 || now < s.From || now > s.Until {
			continue
		}
		if s.Who == me {
			rodPlanted[&g.anim] = true
		} else if o := g.others[s.Who]; o != nil {
			rodPlanted[&o.anim] = true
		}
	}
	return in
}

// takesHand moves the player's own body when the server says that they took a
// friend's hand. The spot itself is drawn as any other.
func takesHand(g *game, e proto.Event) bool {
	s, ok := e.(proto.Spot)
	if !ok || s.Follow != me || s.Patch || s.Family != progress.StormRod || s.Skill != stormBlink || !finite(s.Yaw, s.Inner) || !(s.Inner > 0 && s.Inner <= 16) || g.flying || g.downed() {
		return false
	}
	sin, cos := math.Sincos(s.Yaw)
	m, yaw := combat.HandMove([3]float64{}, [3]float64{s.Inner * cos, 0, s.Inner * sin})
	g.stepping = combat.MoveStep(m, yaw)
	return false
}

// handHeldOut gives a friend's hand the player may take: Take My Hand. They
// say yes with the key, never by standing near.
func handHeldOut(g *game) (string, func()) {
	if g.downed() || g.flying {
		return "", nil
	}
	now := g.sclock.server(g.now())
	for _, s := range g.spots {
		near := math.Hypot(s.At[0]-g.player.Pos[0], s.At[2]-g.player.Pos[2]) <= s.Radius+physics.HalfWidth && math.Abs(s.At[1]-g.player.Pos[1]) <= physics.Height
		if s.Family == progress.StormRod && s.Skill == stormBlink && !s.Patch && s.Follow == 0 && s.Who != me && now >= s.From && now < s.Until && near {
			return "Take my hand!", func() {
				g.tell(proto.Touch{ID: s.ID})
				for i := range g.spots {
					if g.spots[i].ID == s.ID {
						g.spots[i].Until = now // once is enough
					}
				}
			}
		}
	}
	return "", nil
}

// stormLit gives how bright lightning is, 0 to 1, so long after it struck: it
// is there, dims once, and is gone. It never goes dark between, so that a
// screen full of it does not flash. With reduced motion it only fades.
func stormLit(age float64, still bool) float64 {
	const dim, back, fades, over = 0.08, 0.13, 0.2, 0.33
	switch {
	case !still && age >= dim && age < back:
		return 0.6
	case age < fades:
		return 1
	}
	return max(0, (over-age)/(over-fades))
}

// overlaid draws lightning among things that hide what is behind them: its
// core over its edge.
func overlaid(draw func()) {
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	draw()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// zig draws lightning through some points: the edge first and the core on it.
// Nothing here writes a depth (drawVolley), so the core is seen.
func zig(thick, lit float64, pts ...[3]float64) {
	if lit <= 0 {
		return
	}
	for _, l := range []struct {
		wide float64
		col  rl.Color
	}{{1.9, faint(boltRim, uint8(235*lit))}, {1, faint(boltCore, uint8(255*min(1, lit*1.3)))}} {
		for i := range len(pts) - 1 {
			beam(v3(pts[i]), v3(pts[i+1]), float32(thick*l.wide), l.col)
		}
	}
}

// zigzag gives the kinks of lightning from one place to another, high blocks
// up in its middle: big ones, never two the same size, the same each frame.
func zigzag(from, to [3]float64, high, wide float64, seed int) [][3]float64 {
	d := dist(from, to)
	n := max(3, min(9, int(d/0.8)))
	side := [3]float64{-(to[2] - from[2]), 0, to[0] - from[0]}
	if l := math.Hypot(side[0], side[2]); l > 1e-6 {
		side[0], side[2] = side[0]/l, side[2]/l
	} else {
		side = [3]float64{1, 0, 0}
	}
	out := [][3]float64{from}
	for i := 1; i < n; i++ {
		u := float64(i) / float64(n)
		p := midway(from, to, u)
		k := wide * (0.6 + 0.6*emberScatter(seed+i, 3)) * float64(1-2*(i%2))
		p[0] += side[0] * k * 0.8
		p[2] += side[2] * k * 0.8
		p[1] += 4*high*u*(1-u) + k*0.8
		out = append(out, p)
	}
	return append(out, to)
}

// starOf draws a five-pointed star that stands: two crossed, so that it is
// one from every side.
func starOf(at [3]float64, r, yaw, lit float64) {
	if r <= 0 || lit <= 0 {
		return
	}
	for _, l := range []struct {
		r   float64
		col rl.Color
	}{{r * 1.28, faint(boltRim, uint8(255*lit))}, {r, faint(boltCore, uint8(255*lit))}} {
		for _, turn := range []float64{0, math.Pi / 2} {
			f := bearing(at, yaw+turn)
			p := func(i int) rl.Vector3 {
				d := l.r
				if i%2 != 0 {
					d *= 0.48
				}
				sin, cos := math.Sincos(float64(i) * math.Pi / 5)
				return f.p(0, d*sin, d*cos)
			}
			for i := range 10 {
				rl.DrawTriangle3D(v3(at), p(i), p(i+1), l.col)
				rl.DrawTriangle3D(v3(at), p(i+1), p(i), l.col)
			}
		}
	}
}

// drawStormShot draws a Spark and Leapfrog's lightning in flight: a star with
// a short zigzag behind it, or a frog made of stars.
func drawStormShot(s shotLook) bool {
	if s.stopped >= 0 {
		return true // its effect has the zap
	}
	overlaid(func() {
		yaw := math.Atan2(s.dir[2], s.dir[0])
		if s.look == "the_frog_star" {
			drawFrogStar(s.at, yaw)
			return
		}
		long, thick, r := 1.1, 0.035, 0.2
		if s.skill == stormLeap {
			long, thick, r = 2, 0.06, 0.32
		}
		zig(thick, 1, zigzag(alongV3(s.at, s.dir, -long), s.at, 0, 0.16, s.id)...)
		starOf(s.at, r, yaw, 1)
	})
	return true
}

// The Frog Star's stars, and the lines between them: how far on, how high,
// and how far to each side, so that it is a frog from behind too, where its
// keeper stands.
var (
	frogStars = [][3]float64{{-1.9, 0.1, 0.75}, {-1.5, 0.55, 0.85}, {-0.9, 0.25, 0.65}, {-0.5, 0.75, 0.4}, {0.1, 1.15, 0.3}, {0.75, 1.3, 0.3}, {1.2, 0.85, 0.12}, {0.8, 0.45, 0.25}, {0.1, 0.2, 0.4}, {0.9, -0.15, 0.6}, {1.3, -0.35, 0.7}}
	frogLines = [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 7}, {7, 8}, {8, 3}, {7, 9}, {9, 10}}
)

func drawFrogStar(at [3]float64, yaw float64) {
	f := bearing(up(at, 0.3), yaw)
	p := func(i int, side float64) [3]float64 {
		v := f.p(frogStars[i][0], side*frogStars[i][2], frogStars[i][1])
		return [3]float64{float64(v.X), float64(v.Y), float64(v.Z)}
	}
	for i := 3; i < 8; i++ { // its body, from side to side
		quad(v3(p(i, -1)), v3(p(i, 1)), v3(p(i+1, 1)), v3(p(i+1, -1)), faint(nightSoft, 150))
	}
	for _, i := range []int{3, 4, 8} {
		zig(0.04, 1, p(i, -1), p(i, 1))
	}
	for _, side := range []float64{-1, 1} {
		for _, l := range frogLines {
			zig(0.045, 1, p(l[0], side), p(l[1], side))
		}
		for _, i := range []int{0, 1, 3, 10} {
			starOf(p(i, side), 0.14, yaw+math.Pi/2, 1)
		}
		eye := up(p(5, side), 0.15)
		starOf(eye, 0.3, yaw+math.Pi/2, 1)
		ball(eye, 0.1, snowCoal)
	}
}

// drawStorm draws one of the rod's spots.
func drawStorm(s spotLook) bool {
	if s.aimed || s.mix != "" {
		return false
	}
	switch s.skill {
	case stormLeap:
		switch {
		case s.patch && s.inner > 0:
			drawLeapHop(s)
		case s.patch:
			drawBurst(s, 6)
		default:
			drawIt(s)
		}
	case stormBlink:
		if s.tw.follow {
			zig(0.05, 0.8*stormLit(s.age, s.still), zigzag(up(round(s.at, s.yaw, -1.6), 1), up(s.at, 1), 0, 0.2, s.id)...)
		} else {
			drawHand(s)
		}
	case stormSocks:
		if s.patch {
			drawBurst(s, 5)
			if s.look == "hair_raising" {
				drawHair(s)
			}
		} else {
			drawSockStar(s)
		}
	case stormVane:
		switch {
		case s.patch:
			drawStrike(s)
		case s.radius < 2:
			drawGulp(s)
		default:
			drawVane(s)
		}
	case stormJoin:
		drawJoin(s)
	default:
		return false
	}
	return true
}

// boltFrom gives where a spot's lightning came from.
func boltFrom(s spotLook) [3]float64 {
	if s.points[0] != [3]float64{} {
		return s.points[0] // higher or lower than where it hit (#505)
	}
	return round(s.at, s.yaw, -s.inner)
}

// drawLeapHop draws a hop: a leap of lightning from one enemy to the next.
func drawLeapHop(s spotLook) {
	lit := stormLit(s.age, s.still)
	zig(0.075, lit, zigzag(up(boltFrom(s), 1), up(s.at, 1), 0.14*s.inner, 0.26, s.id)...)
	starOf(up(s.at, 1), 0.42, s.yaw+math.Pi/2, lit)
}

// drawBurst draws stars that go off: the gold circle, and lightning from its
// middle out to its edge.
func drawBurst(s spotLook, arms int) {
	lit := stormLit(s.age, s.still)
	drawRingBand(s.at, s.radius-0.07, s.radius+0.07, faint(friendGold, uint8(255*max(lit, 0.4))))
	drawRingBand(s.at, 0, s.radius, faint(boltRim, uint8(34*lit)))
	mid := up(s.at, 1.3)
	for i := range arms {
		a := 2*math.Pi*float64(i)/float64(arms) + 0.5*emberScatter(s.id, float64(i))
		zig(0.06, lit, zigzag(mid, up(round(s.at, a, s.radius*0.92), 0.1), 0.2, 0.24, s.id+7*i)...)
	}
	starOf(mid, 0.62, s.yaw, lit)
}

// drawHair draws what makes the enemies float: zigzags that rise under them.
func drawHair(s spotLook) {
	for i := range 9 {
		at := up(round(s.at, 6.28*emberScatter(i, 1), s.radius*0.85*math.Sqrt(emberScatter(i, 2))), 0.1+1.2*s.share(0.4))
		zig(0.03, stormLit(s.age, s.still), zigzag(at, up(at, 0.7), 0, 0.12, i)...)
	}
}

// drawIt draws You're It: the star over the last enemy's head, and a light
// for each half second that is left.
func drawIt(s spotLook) {
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(friendGold, 170))
	at := up(s.at, 2.5)
	left := s.life - s.age
	big := 0.42
	if !s.still {
		big += 0.12 * s.share(0)
	}
	starOf(at, big, s.yaw+0.4, 1)
	for i := range 3 {
		if left > float64(i)*s.life/3 {
			starOf(up(round(at, s.yaw+0.4+math.Pi/2, 0.45*float64(i-1)), 0.75), 0.13, s.yaw+0.4, 1)
		}
	}
}

// drawHand draws a hand held out where a Blink began: a friend may take it.
func drawHand(s spotLook) {
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		c := s.at
		c[1] += spotLift
		drawBand(v3(c), float32(s.radius-0.08), float32(s.radius+0.08), a, a+math.Pi/9, friendGold)
	}
	bob := 0.0
	if !s.still {
		bob = 0.08 * math.Sin(3*s.age)
	}
	f := bearing(up(s.at, 1.1+bob), s.yaw)
	solidly(func() { // a glove of light, its palm up
		rl.DrawSphereEx(f.p(0, 0, 0), 0.24, 8, 10, boltCore)
		for i := range 4 {
			right := 0.15 * (float64(i) - 1.5)
			rl.DrawCylinderEx(f.p(0.05, right, 0.14), f.p(0.08, right*1.35, 0.5), 0.07, 0.06, 6, boltCore)
		}
		rl.DrawCylinderEx(f.p(0.05, -0.2, 0), f.p(0.08, -0.42, 0.22), 0.075, 0.06, 6, boltCore)
		rl.DrawCylinderEx(f.p(0, 0, -0.42), f.p(0, 0, -0.18), 0.21, 0.21, 10, nightSoft)
		rl.DrawCylinderEx(f.p(0, 0, -0.24), f.p(0, 0, -0.16), 0.24, 0.24, 10, friendGold)
	})
}

// drawSockStar draws one of the stars that crackle round a keeper's socks:
// its Inner is its place of five.
func drawSockStar(s spotLook) {
	a := s.inner * 2 * math.Pi / 5
	high := 0.3
	if !s.still {
		a += 1.6 * s.age
		high += 0.12 * math.Sin(5*s.age+s.inner)
	}
	at := up(round(s.at, a, 0.75), high)
	starOf(at, 0.2, a+math.Pi/2, 1)
	zig(0.022, 0.9, zigzag(at, up(round(s.at, a+0.7, 0.55), 0.06), 0, 0.1, s.id)...)
}

// How high the planted rod's star is, in blocks.
const vaneHigh = 2.55

// drawVane draws the planted rod: the telescope on end, its moon and star,
// and the arrow that points where the lightning goes.
func drawVane(s spotLook) {
	drawRingBand(s.at, s.radius-0.07, s.radius+0.07, friendGold)
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 22))
	f := bearing(s.at, s.yaw)
	hop := 0.0
	if !s.still {
		hop = 0.5 * max(0, 1-s.age/0.12) // it is rammed in
	}
	star := up(s.at, vaneHigh+hop)
	solidly(func() {
		for _, t := range []struct {
			from, to, r float64
			col         rl.Color
		}{{0, 0.9, 0.09, nightTube}, {0.9, 1, 0.16, rodBrass}, {1, 1.5, 0.13, nightTube}, {1.5, 1.6, 0.2, rodBrass}, {1.6, 2, 0.17, nightTube}, {2, 2.12, 0.24, rodBrass}} {
			rl.DrawCylinderEx(f.p(0, 0, t.from+hop), f.p(0, 0, t.to+hop), float32(t.r), float32(t.r), 10, t.col)
		}
		for i := range 14 { // the moon, open at the top
			a0, a1 := 0.65+float64(i)*(2*math.Pi-1.3)/14, 0.65+float64(i+1)*(2*math.Pi-1.3)/14
			p := func(a float64) rl.Vector3 { return f.p(0.46*math.Sin(a), 0, vaneHigh+hop+0.46*math.Cos(a)) }
			beam(p(a0), p(a1), 0.07, rodBrass)
		}
		beam(f.p(-0.9, 0, 1.75+hop), f.p(1.1, 0, 1.75+hop), 0.045, friendGold)
		rl.DrawCylinderEx(f.p(1.05, 0, 1.75+hop), f.p(1.55, 0, 1.75+hop), 0.2, 0, 8, friendGold)
		for _, side := range []float64{-0.2, 0.2} {
			beam(f.p(-0.85, 0, 1.75+hop), f.p(-1.1, 0, 1.75+hop+side), 0.045, friendGold)
		}
	})
	starOf(star, 0.34, s.yaw+math.Pi/2, 1)
}

// drawStrike draws a strike of the rod: from its star down to one enemy, as
// thick as the shots it caught made it, with a gust on a Windy Day.
func drawStrike(s spotLook) {
	lit := stormLit(s.age, s.still)
	big := max(1, s.radius)
	zig(0.07*(0.6+0.4*big), lit, zigzag(up(boltFrom(s), vaneHigh), up(s.at, 0.7), 0.4, 0.28, s.id)...)
	starOf(up(s.at, 0.7), 0.34*big, s.yaw+math.Pi/2, lit)
	if s.radius > 0.7 {
		drawRingBand(s.at, s.radius-0.06, s.radius+0.06, faint(friendGold, uint8(255*lit)))
	}
	if s.look == "windy_day" {
		f := bearing(s.at, s.yaw)
		goes := 2.4 * s.share(0.5)
		for i := range 4 {
			right, high := 0.5*(float64(i)-1.5), 0.5+0.35*float64(i%3)
			quad(f.p(goes-1.3, right, high), f.p(goes, right, high+0.05), f.p(goes, right, high+0.19), f.p(goes-1.3, right, high+0.1), faint(boltCore, uint8(200*(1-s.share(0.5)))))
		}
	}
}

// drawGulp draws a shot the rod caught: a little star over its moon.
func drawGulp(s spotLook) {
	starOf(up(round(s.at, s.yaw+math.Pi/2, 0.42*(s.inner-2)), vaneHigh+0.85), 0.17, s.yaw+math.Pi/2, 1)
}

// drawJoin draws a star of Join the Stars, the gold lines that show what is
// between them, and the light when they meet.
func drawJoin(s spotLook) {
	if s.form != proto.Triangle {
		at := up(s.at, 1.7)
		zig(0.02, 0.8, s.at, at)
		starOf(at, 0.42, s.yaw+0.6, 1)
		drawRingBand(s.at, 0.32, 0.42, friendGold)
		return
	}
	pts := [3][3]float64{s.at, s.points[0], s.points[1]}
	c := s.at
	for i := range c {
		c[i] = (pts[0][i] + pts[1][i] + pts[2][i]) / 3
	}
	burst := s.life > 0.32
	lit := 1.0
	if burst {
		lit = stormLit(s.age, s.still)
	}
	a, b, d := v3(up(pts[0], spotLift)), v3(up(pts[1], spotLift)), v3(up(pts[2], spotLift))
	fill := faint(friendGold, 40)
	if burst {
		fill = faint(boltRim, uint8(120*lit))
	}
	rl.DrawTriangle3D(a, b, d, fill)
	rl.DrawTriangle3D(a, d, b, fill)
	for i, p := range pts {
		q := pts[(i+1)%3]
		beam(v3(up(p, spotLift)), v3(up(q, spotLift)), 0.06, faint(friendGold, uint8(255*max(lit, 0.3))))
		if burst {
			zig(0.08, lit, zigzag(up(p, 1.7), up(q, 1.7), 0, 0.3, s.id+i)...)
			zig(0.05, lit, zigzag(up(p, 1.7), up(c, 0.4), 0, 0.25, s.id+5+i)...)
		} else { // the lines go to meet each other
			zig(0.04, 0.9, zigzag(up(p, 1.7), midway(up(p, 1.7), up(q, 1.7), s.share(1)), 0, 0.12, s.id+i)...)
		}
		starOf(up(p, 1.7), 0.46, s.yaw+0.6, max(lit, 0.2))
	}
}

// drawForgotten draws the star a Blink leaves: it looks good enough to eat.
func drawForgotten(l laidLook, now float64) bool {
	if l.what != proto.LaidTrap || l.skill != stormBlink {
		return false
	}
	at := up(l.at, 0.75)
	if now != 0 {
		at = up(at, 0.09*math.Sin(3*now))
	}
	overlaid(func() {
		drawRingBand(l.at, 0.72, 0.82, friendGold)
		starOf(at, 0.42, l.yaw+0.7, 1)
		for i := range 3 {
			a := l.yaw + 2.1*float64(i)
			zig(0.025, 1, zigzag(up(round(at, a, 0.5), 0.1), up(round(at, a, 0.9), 0.25), 0, 0.1, i)...)
		}
	})
	return true
}

// showStorm stages a skill for a picture: its clip to just after its hit, and
// what a server tells of it.
func showStorm(g *game, s *combat.Skill, place int) bool {
	g.showClip(s, place, s.Act.HitTime()+0.1)
	yaw := g.turned
	at := func(d, right float64) [3]float64 {
		sin, cos := math.Sincos(yaw)
		p := [3]float64{g.player.Pos[0] + d*cos - right*sin, g.player.Pos[1], g.player.Pos[2] + d*sin + right*cos}
		if y, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(y)-p[1]) < 1.5 {
			p[1] = float64(y)
		}
		return p
	}
	look := 0
	if s.Twist.Choice != 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	id := twistID(progress.StormRod, look)
	now := g.sclock.server(g.now())
	n := 1<<30 + 500
	tell := func(e proto.Spot, ago, lasts float64) {
		n++
		e.ID, e.Who, e.Family, e.Skill, e.Twist, e.From, e.Until = n, me, progress.StormRod, place, look, now-ago, now-ago+lasts
		g.learnSpot(e)
	}
	foe := func(d, right, lift float64) [3]float64 {
		n++
		p := at(d, right)
		g.sees(proto.Thing{ID: n, Kind: proto.Sproutling, Pos: up(p, lift), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return p
	}
	bolt := func(from, to [3]float64, r float64) proto.Spot {
		return proto.Spot{At: to, Radius: r, Patch: true, Inner: math.Hypot(to[0]-from[0], to[2]-from[2]), Yaw: math.Atan2(to[2]-from[2], to[0]-from[0])}
	}
	const flash = 0.35
	switch s.ID {
	case "leapfrog":
		was := at(1, 0)
		for _, p := range [][2]float64{{4.5, -1}, {7, 1.4}, {9.5, -0.6}} {
			p := foe(p[0], p[1], 0)
			tell(bolt(was, p, 0.6), 0.04, flash)
			was = p
		}
		next := foe(12, 1, 0)
		if id == "youre_it" {
			tell(proto.Spot{At: was, Radius: 3}, 0.6, 2)
			break
		}
		to := next
		if id == "round_trip" {
			to = g.player.Pos
		}
		d := dist(was, to)
		mid := up(midway(was, to, 0.55), 1.4)
		n++
		g.learnShot(proto.Shot{ID: n, Who: me, Family: progress.StormRod, Skill: place, Twist: look, From: mid, Dir: [3]float64{(to[0] - was[0]) / d, 0, (to[2] - was[2]) / d}, Speed: 10, Range: 5, At: now})
	case "blink":
		switch id {
		case "forgot_something":
			p := at(3.5, -1)
			foe(5, -1.4, 0)
			n++
			g.learnLaid(proto.Laid{ID: n, Who: me, What: proto.LaidTrap, Type: progress.StormRod, Skill: place, Twist: look, Pos: p, Yaw: yaw, Size: [3]float64{1.6, 0.3, 1.6}, From: now - 1, Until: now + 7})
			if l := g.parts.laid[n]; l != nil {
				l.heard = now - 1
			}
		case "take_my_hand":
			tell(proto.Spot{At: at(4, 0), Radius: 2, Yaw: yaw + math.Pi}, 0.5, 3)
		default:
			e := bolt(at(-3, 0), g.player.Pos, 0.6)
			e.Patch, e.Follow = false, me
			tell(e, 0.04, flash)
		}
	case "static_socks":
		if id == "" || id == "pass_the_spark" {
			for i := range 5 {
				tell(proto.Spot{At: g.player.Pos, Radius: 0.6, Follow: me, Inner: float64(i)}, 0.4, 6)
			}
		}
		if id != "pass_the_spark" {
			lift := 0.0
			if id == "hair_raising" {
				lift = 1.5
			}
			p := foe(5.5, 0, lift)
			foe(7, 1.5, lift)
			foe(6.6, -1.6, lift)
			tell(proto.Spot{At: p, Radius: 3, Patch: true}, 0.04, flash)
		}
	case "weather_vane":
		p := foe(7, 1.4, 0)
		foe(8, -2, 0)
		rod := at(4, -0.6)
		e := bolt(rod, p, 0.6)
		tell(proto.Spot{At: rod, Radius: 5, Yaw: e.Yaw}, 1, 6)
		if id == "catch_it" {
			for i := range 3 {
				tell(proto.Spot{At: rod, Radius: 0.3, Inner: float64(i + 1), Yaw: e.Yaw}, 0.3, 3)
			}
			e.Radius = 2
		}
		tell(e, 0.04, flash)
	case "join_the_stars":
		foe(7, 0.4, 0)
		foe(8.4, -1, 0)
		tell(proto.Spot{At: at(5, -0.5), Form: proto.Triangle, Points: [2][3]float64{at(9.5, -3.2), at(9.5, 3)}, Radius: 1, Patch: true}, 0.04, flash)
	default:
		return false
	}
	seesPlanted(g, physics.Input{})
	g.warmAbilities(0.1)
	return true
}
