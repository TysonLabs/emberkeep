package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Warding Bell (docs/storyboards/warding-bell.md). Every ring rings
// twice, and is told by its shape: first a smooth ring, then its echo in
// separate beads. A gold ring bumps enemies. A sky one with dashes, and a
// bell of light with a plus, guard friends. Slow violet ones are the
// lullaby's.
var _ = lookAs(weaponLook{
	of:    progress.WardingBell,
	tag:   "Shield Friends · Rings Twice",
	about: "A small bell with a very big voice. Ding... ding!",
	make: func(n figure.Grown, upload bool) weaponMade {
		stage := []figure.Stage{figure.StagePlain, figure.StageBrass, figure.StageGold}[n]
		return weaponMade{main: figure.WardingBellItems(stage, upload)[0]}
	},
	shot: "bell_ding",
	skills: map[string]skillLook{
		"big_bell":     {spot: "bell_ring", burst: "bell_ring"},
		"my_own_bell":  {burst: "bell_light"},
		"ring_back":    {shot: "bell_ding", burst: "bell_back"},
		"lullaby":      {spot: "bell_lullaby", burst: "bell_lullaby"},
		"evening_song": {burst: "bell_ring"},
	},
	drawShot: drawBellShot,
	drawSpot: drawBellSpot,
	hears:    bellGift,
	show:     showBell,
	sounds: weaponSounds{
		shot:  dingHeard,
		spot:  bellHeard,
		hears: bellHearsMore,
	},
})

// dingHeard: Ding's second ring is an echo, and lands as one.
func dingHeard(stem string, s shotLook, m moments) moments {
	switch {
	case s.skill > 0:
		return moments{} // a shot sent home was heard as it turned
	case s.little:
		m.ends = stem + "_echo_hit"
	}
	return m
}

// bellHeard: the Big Bell's second ring is an echo, and My Own Bell hums as
// long as its light is over somebody.
func bellHeard(stem string, s spotLook, m moments) moments {
	switch s.skill {
	case bellBigBell:
		if s.patch && s.heal {
			return moments{begins: stem + "_echo_hit"}
		}
	case bellMyOwn:
		if s.heal && s.patch {
			return moments{"", m.goes, m.ends}
		} else if s.heal {
			return moments{}
		}
	case bellLullaby:
		return moments{begins: m.begins} // its breath and its waking are on who sleeps
	}
	return m
}

// bellHearsMore hears who sleeps after a Lullaby, and a knock on My Own Bell.
func bellHearsMore(d *director, g *game, e proto.Event) {
	now := g.sclock.server(g.now())
	switch e := e.(type) {
	case proto.Status:
		if o := g.others[e.By]; e.What == proto.StatusAsleep && e.Thing > 0 && (e.By == me && g.inHand() == progress.WardingBell || o != nil && o.weapon == progress.WardingBell) {
			d.lasts(g, e.Thing, progress.WardingBell.ID()+".lullaby", e.Until)
		} else if e.What == proto.StatusAsleep && e.Until <= now {
			d.wakes(e.Thing)
		}
	case proto.Warded:
		was, had := g.wards[e.Who]
		if !had || e.Left >= was.left || now >= was.until {
			return
		}
		for _, s := range g.spots {
			if s.Family == progress.WardingBell && s.Skill == bellMyOwn && s.Heal && s.Follow == e.Who && now >= s.From && now <= s.Until {
				if at, ok := d.of(g, e.Who); ok {
					d.later(g, progress.WardingBell.ID()+".my_own_bell_hit", up(at, 2))
				}
				return
			}
		}
	}
}

var (
	bellBronze = rl.NewColor(0xB9, 0x7A, 0x3B, 255)
	bellDark   = rl.NewColor(0x8A, 0x58, 0x2C, 255)
	bellViolet = rl.NewColor(0xB8, 0xAE, 0xDB, 255)
)

// The skills by their places.
const (
	bellBigBell = 1 + iota
	bellMyOwn
	bellRingBack
	bellLullaby
	bellEvening
)

// bellHoop draws a ring that lies at a height: whole, or as n dashes.
func bellHoop(at [3]float64, r float64, n int, dashed bool, thick float64, col rl.Color) {
	pieces := 3
	for i := range n {
		a, wide := 2*math.Pi*float64(i)/float64(n), 2*math.Pi/float64(n)
		if dashed {
			wide *= 0.62
		}
		for k := range pieces {
			from, to := a+wide*float64(k)/float64(pieces), a+wide*float64(k+1)/float64(pieces)
			rl.DrawCylinderEx(v3(round(at, from, r)), v3(round(at, to, r)), float32(thick), float32(thick), 5, col)
		}
	}
}

// bellHoopArc draws a part of a ring that lies at a height.
func bellHoopArc(at [3]float64, r, from, to, thick float64, col rl.Color) {
	const n = 20
	for i := range n {
		a, b := from+(to-from)*float64(i)/n, from+(to-from)*float64(i+1)/n
		rl.DrawCylinderEx(v3(round(at, a, r)), v3(round(at, b, r)), float32(thick), float32(thick), 5, col)
	}
}

// bellBeads draws an echo: beads round a ring that lies at a height.
func bellBeads(at [3]float64, r, size float64, col rl.Color) {
	n := max(10, min(32, int(2*math.Pi*r/0.85)))
	for i := range n {
		s := float32(size)
		if i%2 == 1 {
			s *= 0.75
		}
		rl.DrawCube(v3(round(at, 2*math.Pi*float64(i)/float64(n), r)), s, s, s, col)
	}
}

// bellUpright draws a ring that stands across a way: smooth, or in beads.
func bellUpright(at [3]float64, dir [3]float64, r, thick float64, beads bool, col rl.Color) {
	flat := math.Hypot(dir[0], dir[2])
	if flat < 1e-6 {
		dir, flat = [3]float64{1, 0, 0}, 1
	}
	side := [2]float64{-dir[2] / flat, dir[0] / flat}
	p := func(a float64) rl.Vector3 {
		sin, cos := math.Sincos(a)
		return v3([3]float64{at[0] + side[0]*cos*r, at[1] + sin*r, at[2] + side[1]*cos*r})
	}
	const n = 20
	for i := range n {
		a := 2 * math.Pi * float64(i) / n
		if !beads {
			rl.DrawCylinderEx(p(a), p(a+2*math.Pi/n), float32(thick), float32(thick), 6, col)
		} else if i%2 == 0 {
			s := float32(2.4 * thick)
			rl.DrawCube(p(a), s, s, s, col)
		}
	}
}

// bellOfLight draws a see-through bell over a place, r wide at its foot, with
// a dashed hoop at the foot, the waist and the crown, and pluses round it.
func bellOfLight(at [3]float64, r, high float64, strong, t float64) {
	// Its side, from the foot up: how high, and how wide.
	sides := [][2]float64{{0, 1}, {0.14, 0.86}, {0.45, 0.74}, {0.85, 0.66}, {1, 0.46}}
	const n = 20
	p := func(k, i int) rl.Vector3 {
		return v3(up(round(at, 2*math.Pi*float64(i)/n, r*sides[k][1]), spotLift+high*sides[k][0]))
	}
	for k := range len(sides) - 1 {
		for i := range n {
			quad(p(k, i), p(k, i+1), p(k+1, i+1), p(k+1, i), faint(healSky, uint8(strong*(34+6*float64(i%2)))))
		}
	}
	line := uint8(255 * min(1, strong))
	if eye := bellEye(); math.Hypot(eye[0]-at[0], eye[2]-at[2]) < r+0.3 && eye[1] > at[1] && eye[1] < at[1]+high+0.3 {
		solidly(func() { // seen from within: nothing across the view
			bellHoop(up(at, spotLift), r, 10, true, 0.02, faint(healSky, line))
		})
		return
	}
	solidly(func() {
		thick := 0.035 + 0.012*r
		for _, h := range []int{0, 2, 4} {
			bellHoop(up(at, spotLift+high*sides[h][0]), r*sides[h][1], 10, true, thick, faint(healSky, line))
		}
		for i := range 4 {
			a := 0.6 + math.Pi/2*float64(i) + 0.4*t
			drawPlus(up(round(at, a, r*0.98), high*(0.36+0.22*float64(i%2))+0.06*math.Sin(2*t+float64(i))), 0.26+0.05*r)
		}
	})
}

// bellEye gives where the world is seen from, while it is drawn.
func bellEye() [3]float64 {
	m := rl.MatrixInvert(rl.GetMatrixModelview())
	return [3]float64{float64(m.M12), float64(m.M13), float64(m.M14)}
}

// drawBellShot draws Ding as a ring that stands across its way, and its echo as
// a bigger ring of beads. The shots that Ring Back sends home have the plain
// look, in a ring.
func drawBellShot(s shotLook) bool {
	grow, a := 1.0, uint8(255)
	if s.stopped >= 0 { // it opens and fades where it hit
		k := min(1, s.stopped/boltLinger)
		grow, a = 1+0.8*k, uint8(255*(1-k))
	}
	switch {
	case s.skill != 0:
		if s.stopped < 0 {
			drawPlainShot(s)
		}
		bellUpright(s.at, s.dir, 0.42*grow, 0.05, false, faint(friendGold, a))
	case s.little:
		bellUpright(s.at, s.dir, 0.95*grow, 0.09, true, faint(partCream, a))
	default:
		bellUpright(s.at, s.dir, 0.62*grow, 0.09, false, faint(friendGold, a))
		bellUpright(alongV3(s.at, s.dir, -0.12), s.dir, 0.55*grow, 0.045, false, faint(partCream, a))
	}
	return true
}

// alongV3 gives a point d blocks along a direction from a place.
func alongV3(from, dir [3]float64, d float64) [3]float64 {
	for i := range from {
		from[i] += dir[i] * d
	}
	return from
}

// drawBellSpot draws what the bell's skills put down.
func drawBellSpot(s spotLook) bool {
	if s.aimed || s.mix != "" || s.ward {
		return false
	}
	u, t := 1.0, s.age
	if s.life > 0 {
		u = max(0, min(1, s.age/s.life))
	}
	if s.still {
		t = 0
	}
	switch s.skill {
	case bellBigBell:
		switch {
		case !s.heal && s.radius < 1.5:
			drawBellBump(s, u)
		case !s.heal:
			drawDoorbell(s, t)
		case s.patch:
			drawBellEcho(s, u)
			if s.look == "sing_along" {
				bellOfLight(s.at, 0.95, 2.3, 1-u, t)
			}
		default:
			drawBellRing(s, u)
			bellOfLight(s.at, 1.3, 2.8, 1, t)
		}
	case bellMyOwn:
		switch {
		case s.heal && s.patch:
			strong := min(1, 4*(s.life-s.age)) // it fades as it ends
			bellOfLight(s.at, s.radius, 2.45, max(0.1, strong), t)
		case s.heal:
			drawBellRing(s, u)
		default: // a hop's landing: its beads fly out over the ground
			solidly(func() {
				bellHoop(up(s.at, 0.08), s.radius, 16, false, 0.06, friendGold)
				bellBeads(up(s.at, 0.15+0.5*math.Sin(math.Pi*u)), s.radius*(0.5+0.6*u), 0.2, partCream)
			})
		}
	case bellRingBack:
		if s.heal {
			drawPresent(s, u)
		} else {
			drawRingBack(s, t)
		}
	case bellLullaby:
		drawLullaby(s, t, u)
	case bellEvening:
		if s.life > 1.3 && s.look == "the_whole_spire_sings" {
			drawSpireBell(s, t, u)
		}
		k := min(1, s.age/0.9)
		if k < 1 {
			drawBellRing(s, min(1, 3*k))
			drawBellEcho(s, k)
		}
	default:
		return false
	}
	return true
}

// drawBellRing draws a ring for friends as it opens, u of the way: smooth, in
// long sky dashes, over the ground it reaches.
func drawBellRing(s spotLook, u float64) {
	if s.still {
		u = 1
	}
	r := s.radius * (0.25 + 0.75*math.Sqrt(u))
	drawRingBand(s.at, 0, s.radius, faint(healSky, 34))
	solidly(func() {
		bellHoop(up(s.at, 0.1), s.radius, 24, true, 0.05, healSky)
		bellHoop(up(s.at, 0.35), r, 18, false, 0.09, healSky)
	})
}

// drawBellEcho draws a ring's echo: beads of cream and sky that open a little
// behind it, with a plus on four sides.
func drawBellEcho(s spotLook, u float64) {
	if s.still {
		u = 0.6
	}
	r := s.radius * (0.35 + 0.65*math.Sqrt(u))
	size := 0.24 * (1 - 0.5*u)
	drawRingBand(s.at, 0, s.radius, faint(healSky, uint8(30*(1-u))))
	solidly(func() {
		bellBeads(up(s.at, 0.3+0.35*math.Sin(math.Pi*u)), r, size, partCream)
		bellBeads(up(s.at, 0.12), s.radius, 0.15, healSky)
		for i := range 4 {
			drawPlus(up(round(s.at, math.Pi/4+math.Pi/2*float64(i), r*0.8), 0.9+0.8*u), 0.5*(1-0.5*u))
		}
	})
}

// drawDoorbell draws the bell that stays: a gold ring on the ground, that
// enemies bounce off, under a tall faint bell.
func drawDoorbell(s spotLook, t float64) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 30))
	const n = 24
	for i := range n {
		a, b := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		quad(v3(up(round(s.at, a, s.radius), spotLift)), v3(up(round(s.at, b, s.radius), spotLift)),
			v3(up(round(s.at, b, s.radius*0.9), 1.1)), v3(up(round(s.at, a, s.radius*0.9), 1.1)), faint(friendGold, 46))
	}
	solidly(func() {
		bellHoop(up(s.at, 0.1), s.radius, 24, false, 0.09, friendGold)
		bellHoop(up(s.at, 1.1), s.radius*0.9, 20, false, 0.045, partCream)
		// The bell itself swings over the middle.
		bronzeBell(up(s.at, 4), 0.42, 0.35*math.Sin(5*t))
	})
}

// drawBellBump draws where somebody bounced off: a ring and an echo.
func drawBellBump(s spotLook, u float64) {
	for i := range 2 { // seen from every side
		dir := [3]float64{float64(i), 0, float64(1 - i)}
		bellUpright(up(s.at, 1.1), dir, 0.5+0.7*u, 0.08*(1-0.6*u), false, friendGold)
		bellUpright(up(s.at, 1.1), dir, 0.75+1.1*u, 0.09*(1-0.6*u), true, partCream)
	}
}

// drawRingBack draws the bell held out: rings that stand before its keeper,
// gold to send a shot home, sky dashes to wrap it up, and the ground they
// cover.
func drawRingBack(s spotLook, t float64) {
	col := friendGold
	if s.look == "gift_wrap" {
		col = healSky
	}
	half := s.arc
	if half <= 0 {
		half = math.Pi
	}
	const n = 16
	for i := range n {
		a, b := s.yaw-half+2*half*float64(i)/n, s.yaw-half+2*half*float64(i+1)/n
		drawBand(v3(up(s.at, spotLift)), 0.8, float32(s.radius), a, b, faint(col, 30))
	}
	sin, cos := math.Sincos(s.yaw)
	dir := [3]float64{cos, 0, sin}
	at := func(d float64) [3]float64 { return alongV3(up(s.at, 1.35), dir, d) }
	solidly(func() {
		bellHoopArc(up(s.at, 0.1), s.radius, s.yaw-half, s.yaw+half, 0.06, col)
		bellUpright(at(1.9), dir, 1.15, 0.07, false, col)
		for i := range 2 { // two echoes on their way out
			k := math.Mod(1.4*t+0.5*float64(i), 1)
			bellUpright(at(2.2+2.4*k), dir, 1.3+0.7*k, 0.07*(1-0.5*k), true, partCream)
		}
	})
}

// drawPresent draws a caught shot, wrapped, on its way over a friend's head.
func drawPresent(s spotLook, u float64) {
	k := min(1, u/0.6)
	at := midway(s.tw.from, up(s.at, overHead-0.3), k)
	at[1] += 0.9 * math.Sin(math.Pi*k)
	solidly(func() {
		rl.DrawCube(v3(at), 0.5, 0.45, 0.5, healSky)
		rl.DrawCube(v3(at), 0.53, 0.47, 0.13, partCream)
		rl.DrawCube(v3(at), 0.13, 0.47, 0.53, partCream)
		for _, side := range []float64{-1, 1} { // the bow
			p := up(at, 0.34)
			p[0] += side * 0.14
			rl.DrawCube(v3(p), 0.2, 0.16, 0.12, partCream)
		}
		if k == 1 {
			drawPlus(up(at, 0.75), 0.4)
		}
	})
}

// drawLullaby draws the slow rings of a lullaby over whom it reaches, and a
// yawn that drifts from one sleeper to the next.
func drawLullaby(s spotLook, t, u float64) {
	if s.patch { // a yawn
		at := up(s.at, 1.7+0.25*math.Sin(3*t))
		for i := range 2 {
			dir := [3]float64{float64(i), 0, float64(1 - i)}
			bellUpright(at, dir, 0.42, 0.07, false, bellViolet)
			bellUpright(at, dir, 0.75, 0.07, true, partCream)
		}
		return
	}
	drawRingBand(s.at, 0, s.radius, faint(bellViolet, uint8(80*(1-0.6*u))))
	drawRingBand(s.at, s.radius-0.07, s.radius+0.07, friendGold) // for enemies
	solidly(func() {
		for i := range 3 {
			k := (float64(i) + u) / 3
			bellHoop(up(s.at, 0.25+0.5*k), s.radius*(0.95-0.55*k), 14, false, 0.055, bellViolet)
		}
		bellBeads(up(s.at, 1.1+0.4*u), s.radius*0.75, 0.15, partCream)
	})
}

// bronzeBell draws a bell of bronze that hangs from a place, size blocks round
// its shoulder, swung a from straight down.
func bronzeBell(at [3]float64, size, a float64) {
	sin, cos := math.Sincos(a)
	p := func(d float64) rl.Vector3 { return v3([3]float64{at[0] + sin*d*size, at[1] - cos*d*size, at[2]}) }
	r := func(v float64) float32 { return float32(v * size) }
	rl.DrawCylinderEx(p(-0.5), p(0), r(0.16), r(0.16), 8, bellDark)
	rl.DrawCylinderEx(p(0), p(0.5), r(0.5), r(0.95), 16, bellBronze)
	rl.DrawCylinderEx(p(0.5), p(1.7), r(0.95), r(1.15), 16, bellBronze)
	rl.DrawCylinderEx(p(1.7), p(2.3), r(1.15), r(1.65), 16, bellBronze)
	rl.DrawCylinderEx(p(2.3), p(2.5), r(1.72), r(1.72), 16, friendGold)
	rl.DrawCylinderEx(p(0.62), p(0.78), r(1.03), r(1.05), 16, friendGold)
	// The clapper wears its sock.
	rl.DrawSphereEx(p(2.75), r(0.42), 8, 10, partCream)
	rl.DrawSphereEx(p(3.05), r(0.24), 6, 8, bellViolet)
}

// drawSpireBell swings the Spire's own bell over its keeper.
func drawSpireBell(s spotLook, t, u float64) {
	at := up(s.at, 9.6)
	in := min(1, 6*u) * min(1, 6*(1-u)) // it comes and goes
	solidly(func() { bronzeBell(at, 0.2+1.4*in, 0.5*math.Sin(3.5*t)) })
	ball(up(at, -2.4), 3*in, faint(friendGold, 26))
}

// presentTime is how long a present is seen, in seconds.
const presentTime = 1.1

// bellGift shows a shot that Gift Wrap caught on its way to the friend the
// server gives its ward to: the nearest one, or the keeper themself.
func bellGift(g *game, e proto.Event) bool {
	l, ok := e.(proto.LobStopped)
	if !ok || l.Back || !finite3(l.Pos) {
		return false
	}
	from, _, there := g.standsAt(l.By)
	if !there {
		return false
	}
	f := g.inHand()
	if l.By != me {
		f = g.others[l.By].weapon
	}
	if f != progress.WardingBell {
		return false
	}
	if s := combat.Of(f).Twisted(g.twistsOf(l.By, f)).Pick(bellRingBack); s == nil || s.Parry == nil || s.Parry.Ward == nil {
		return false
	}
	to, best := l.By, math.Inf(1)
	all := []int{me}
	for who := range g.others {
		all = append(all, who)
	}
	slices.Sort(all)
	for _, who := range all {
		fallen := g.spar.fallenOf(who)
		if at, _, ok := g.standsAt(who); ok && who != l.By && (fallen == nil || fallen.rising) && dist(at, from) < best {
			to, best = who, dist(at, from)
		}
	}
	at, yaw, _ := g.standsAt(to)
	now := g.sclock.server(g.now())
	g.blowSpots = append(g.blowSpots, blowSpot{who: to, from: now, until: now + presentTime, follow: true, ride: true,
		look: spotLook{at: at, yaw: yaw, radius: 1, heal: true, patch: true, family: f, skill: bellRingBack, id: l.Thing, look: "gift_wrap", tw: twistSeen{from: l.Pos}}})
	return false // the shared parts hear it too
}

// showBell stages a skill for a picture (-skill-fx): what the server tells of
// its own parts, a moment after the hit.
func showBell(g *game, s *combat.Skill, place int) bool {
	s = combat.Of(progress.WardingBell).Twisted(g.twistsOf(me, progress.WardingBell)).Pick(place)
	g.showClip(s, place, s.Act.HitTime()+0.1)
	now, look := g.sclock.server(g.now()), 0
	if s.Twist.Choice > 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	sin, cos := math.Sincos(g.turned)
	ahead := func(d, right float64) [3]float64 {
		at := [3]float64{g.player.Pos[0] + cos*d - sin*right, g.player.Pos[1], g.player.Pos[2] + sin*d + cos*right}
		if y, ok := floorNear(g.valley, int(math.Floor(at[0])), int(math.Floor(at[2])), at[1]); ok && math.Abs(float64(y)-at[1]) < 1.5 {
			at[1] = float64(y)
		}
		return at
	}
	id := 1<<30 + 300
	spot := func(at [3]float64, r, ago, lasts float64, heal, patch bool) *proto.Spot {
		id++
		e := proto.Spot{ID: id, Who: me, Family: progress.WardingBell, Skill: place, Twist: look, At: at, Radius: r, From: now - ago, Until: now - ago + lasts, Heal: heal, Patch: patch}
		return &e
	}
	feet := g.player.Pos
	switch s.ID {
	case "big_bell":
		if d, ok := combat.Own[combat.BellDoor](s); ok {
			g.learnSpot(*spot(feet, d.Radius, 0.3, d.Seconds, false, true))
			g.learnSpot(*spot(ahead(d.Radius, 0), 1, 0.2, 0.5, false, true))
			break
		}
		g.learnSpot(*spot(feet, s.Spot.Radius, 0.2, s.Spot.Seconds, true, false))
		if e, _ := combat.Own[combat.BellSwell](s); e.Sing > 0 {
			g.learnSpot(*spot(ahead(3, 3), e.Sing, 0.35, 0.9, true, true))
			g.learnSpot(*spot(ahead(3, -3), e.Sing, 0.35, 0.9, true, true))
		} else {
			g.learnSpot(*spot(feet, s.Spot.Radius, 0.4, 0.9, true, true))
		}
	case "my_own_bell":
		c, _ := combat.Own[combat.BellCover](s)
		e := spot(feet, 1.1, 0.4, c.Seconds, true, true)
		e.Follow = me
		g.learnSpot(*e)
		g.learnWarded(proto.Warded{Who: me, By: me, Left: c.Absorb, Until: now + c.Seconds})
		if k := s.Skips; k != nil {
			for i := range 2 {
				g.learnSpot(*spot(ahead(-k.Apart*float64(i), 0), k.Radius, 0.1+0.1*float64(i), 0.35, false, true))
			}
		}
	case "ring_back":
		e := spot(feet, s.Parry.Radius, 0.4, s.Parry.Seconds, false, true)
		e.Form, e.Arc, e.Yaw, e.Follow = proto.Sector, s.Parry.Arc, g.turned, me
		g.learnSpot(*e)
		stop := up(ahead(4.6, 0), 1.4)
		g.hear([]proto.Event{proto.LobStopped{By: me, Back: s.Parry.Does == combat.ShotTurn, Pos: stop, Ground: feet, At: now}})
		if s.Parry.Does == combat.ShotTurn {
			g.learnShot(proto.Shot{ID: id + 50, Who: me, Family: progress.WardingBell, Skill: place, From: stop, Dir: [3]float64{cos, 0, sin}, Speed: 30, Range: 24, At: now - 0.06})
		}
	case "lullaby":
		g.learnSpot(*spot(ahead(6, 0), s.Spot.Radius, 0.25, s.Spot.Seconds, false, false))
		if _, ok := combat.Own[combat.BellYawn](s); ok {
			g.learnSpot(*spot(ahead(6, 2.5), 1.2, 0.3, 0.8, false, true))
		}
	case "evening_song":
		song, _ := combat.Own[combat.BellSong](s)
		for i, r := range song.Rings {
			lasts := 0.9
			if i == 0 && song.Again {
				lasts = 1.8
			}
			g.learnSpot(*spot(feet, r.Radius, 0.75-0.25*float64(i), lasts, true, true))
		}
		g.learnWarded(proto.Warded{Who: me, By: me, Left: 40, Until: now + song.Seconds})
	default:
		return false
	}
	g.warmAbilities(0.4)
	return true
}
