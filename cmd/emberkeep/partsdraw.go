package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the shared skill parts (#480, parts.go) look: plain shapes that every
// Twist and new weapon has until it draws its own. A friend's are gold and
// cream, mending is sky, and all of it is drawn before the creatures'
// telegraphs, so danger lies on top (docs/storyboards/effects.md).

var (
	partCream = rl.NewColor(0xFF, 0xF4, 0xDC, 255)
	raisedA   = rl.NewColor(0xE4, 0xD6, 0xB4, 255) // the two tones of a raised thing's stones
	raisedB   = rl.NewColor(0xD3, 0xC2, 0x9A, 255)
)

// partsLook is what the scene draws of the shared parts besides the spots
// and the shots.
type partsLook struct {
	laid    []laidLook
	keepers []keeperLook
	minds   []mindLook
	puffs   []puffLook
	straws  []proto.Laid // #484
	right   [3]float64   // the camera's right hand, for what faces it
	now     float64      // the server time, or 0 to hold still (reduced motion)
}

type laidLook struct {
	at     [3]float64
	yaw    float64
	size   [3]float64
	pillar bool
	what   int           // proto's Laid.What
	of     progress.Type // whose it is, and the skill's place (#469)
	skill  int
	id     int
	look   string  // the Twist it is drawn as (#481)
	up     float64 // how high it stands now, in blocks
	ending bool    // it goes within endingTime
}

// keeperLook is what a keeper's states show round them.
type keeperLook struct {
	at     [3]float64
	yaw    float64
	mine   bool
	haste  bool
	slow   bool // a creature's chill (#578)
	hidden bool
	keeps  int
}

// mindLook is what shows over a creature's head.
type mindLook struct {
	over                   [3]float64
	wander, drowsy, asleep bool
	stopped                bool // it stands still for a moment (#469)
	reels                  bool // its poise is broken, and it has no look of its own for it (#635)
	alert, evades          bool // it has just noticed a keeper, or runs home (#670)
	feet                   [3]float64
	tall                   float64
}

type puffLook struct {
	pos   [3]float64
	age   float64
	back  bool
	star  bool
	faint bool
}

// endingTime is how long before it goes a raised thing blinks, in seconds:
// whoever stands on it sees that it will.
const endingTime = 0.8

// partsAt gives the shared parts' shapes at a server time.
func (g *game) partsAt(now float64) partsLook {
	sin, cos := math.Sincos(float64(g.cam.Yaw))
	out := partsLook{right: [3]float64{-sin, 0, cos}, now: now}
	if g.settings.ReducedMotion {
		out.now = 0
	}
	out.straws = g.strawsAt()
	for _, l := range g.parts.laid {
		if l.Who == 0 && l.Skill == giantSkill {
			continue // the Old Keeper's own shield (#485, giant.go)
		}
		if up := l.Size[1] * max(0, min(1, (now-l.heard)/raiseTime)); up > 0 {
			out.laid = append(out.laid, laidLook{at: l.Pos, yaw: l.Yaw, size: l.Size, pillar: l.What == proto.LaidPillar, what: l.What, of: l.Type, skill: l.Skill, id: l.ID, look: twistID(l.Type, l.Twist), up: up, ending: l.Until-now < endingTime})
		}
	}
	for who := range g.parts.keepers {
		at, yaw, ok := g.standsAt(who)
		if !ok {
			continue
		}
		k := keeperLook{at: at, yaw: yaw, mine: who == me, keeps: g.keeps(who)}
		_, _, k.haste = g.keeperIs(who, proto.StatusHaste, now)
		_, _, k.hidden = g.keeperIs(who, proto.StatusHidden, now)
		_, _, k.slow = g.keeperIs(who, proto.StatusSlow, now)
		if k.haste || k.slow || k.hidden || k.keeps > 0 {
			out.keepers = append(out.keepers, k)
		}
	}
	for id, s := range g.parts.things {
		t := g.things[id]
		if t == nil || t.beast != nil && t.beast.fading {
			continue
		}
		m := mindLook{over: t.pos, wander: now < s.until[proto.StatusWander], drowsy: now < s.until[proto.StatusDrowsy], asleep: now < s.until[proto.StatusAsleep],
			stopped: now < s.until[proto.StatusHeld]}
		// One with a look for it wears that (creatures.go).
		m.reels = g.reels(id, now) && (t.beast == nil || !t.beast.kind.HasLook(creature.StaggeredLook))
		m.alert, m.evades = g.thingIs(id, proto.StatusAlert, now), g.thingIs(id, proto.StatusEvading, now)
		if !m.alert && !m.evades && !m.reels && !m.stopped && !m.wander && !m.drowsy && !m.asleep {
			continue
		}
		tall := physics.Height
		if t.beast != nil {
			m.over, tall = t.beast.shown, t.beast.top
		}
		m.feet, m.tall = m.over, tall
		m.over[1] += tall + 1.1 // over the health bar and its words
		out.minds = append(out.minds, m)
	}
	for _, u := range g.parts.puffs {
		if age := now - u.at; age >= 0 && age < puffTime {
			out.puffs = append(out.puffs, puffLook{pos: u.pos, age: age, back: u.back, star: u.star, faint: u.faint})
		}
	}
	return out
}

// v3 is a place for the graphics library.
func v3(p [3]float64) rl.Vector3 {
	return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2]))
}

// shaded gives a colour at a share of its brightness.
func shaded(c rl.Color, share float64) rl.Color {
	return rl.NewColor(uint8(float64(c.R)*share), uint8(float64(c.G)*share), uint8(float64(c.B)*share), c.A)
}

// faint gives a colour at a strength from 0 to 255.
func faint(c rl.Color, alpha uint8) rl.Color { c.A = alpha; return c }

// drawRaised draws the raised things.
func drawRaised(p partsLook) {
	for _, l := range p.laid {
		if w := lookAt(l.of); w != nil && w.drawLaid != nil && w.drawLaid(l, p.now) {
			continue // a later weapon's own (#469)
		}
		if l.what == proto.LaidPickup {
			drawPickup(l, p.now)
			continue
		}
		if drawTwistLaid(l, p.now) {
			continue // #481
		}
		drawLaid(l, p.now)
	}
}

// drawAuras draws what shows round the keepers, and the puffs of the shots
// that were stopped: all see-through.
func drawAuras(p partsLook) {
	for _, k := range p.keepers {
		asWhose(!k.mine, func() { drawKeeperStates(k, p.now) })
	}
	for _, u := range p.puffs {
		if u.star {
			drawCornerStar(u, p.right)
			continue
		}
		share := u.age / puffTime
		col, a := partCream, uint8(170*(1-share))
		if u.back {
			col = friendGold
		}
		asWhose(u.faint, func() {
			for i := range 5 {
				sin, cos := math.Sincos(float64(i) * 2 * math.Pi / 5)
				at := [3]float64{u.pos[0] + p.right[0]*cos*share*0.9, u.pos[1] + sin*share*0.9, u.pos[2] + p.right[2]*cos*share*0.9}
				orb(v3(at), float32(0.3-0.15*share), 5, 6, faint(col, a))
			}
		})
	}
}

// drawLaid draws a raised thing as courses of cream stones with a gold rim
// on top. It is plain stone and no block of the land.
func drawLaid(l laidLook, now float64) {
	rim := friendGold
	if l.ending && (now == 0 || math.Mod(now, 0.25) < 0.125) {
		rim = partCream
	}
	const course = 0.5
	base := l.at[1] + l.up - l.size[1] // it slides up out of the ground
	for i := 0; float64(i)*course < l.size[1]-1e-9; i++ {
		lo, hi := base+float64(i)*course, base+math.Min(l.size[1], float64(i+1)*course)
		if hi <= l.at[1] {
			continue
		}
		lo = math.Max(lo, l.at[1])
		if l.pillar {
			drawDrum(l.at, l.size[0]/2, lo, hi, [2]rl.Color{raisedA, raisedB}, i)
			continue
		}
		// Stones a block long, each course half a stone on from the last.
		for from, k := -l.size[0]/2-float64(i%2)*0.5, i; from < l.size[0]/2-1e-9; from, k = from+1, k+1 {
			a, b := math.Max(from, -l.size[0]/2), math.Min(from+1, l.size[0]/2)
			drawSlab(l, a, b, 0, lo, hi, [2]rl.Color{raisedA, raisedB}[k&1])
		}
	}
	top := l.at[1] + l.up
	if l.pillar {
		drawDrum(l.at, l.size[0]/2+0.05, math.Max(l.at[1], top-0.12), top+0.01, [2]rl.Color{rim, rim}, 0)
		return
	}
	drawSlab(l, -l.size[0]/2-0.05, l.size[0]/2+0.05, 0.05, math.Max(l.at[1], top-0.12), top+0.01, rim)
}

// drawSlab draws a piece of a wall from a to b across it, as deep as the
// wall and more on both sides, from height lo to hi.
func drawSlab(l laidLook, a, b, more, lo, hi float64, col rl.Color) {
	sin, cos := math.Sincos(l.yaw)
	d := l.size[2]/2 + more
	at := func(along, across, y float64) rl.Vector3 {
		return v3([3]float64{l.at[0] + along*cos - across*sin, y, l.at[2] + along*sin + across*cos})
	}
	near, far, side := shaded(col, 0.86), shaded(col, 0.78), shaded(col, 0.7)
	quad(at(-d, a, hi), at(-d, b, hi), at(d, b, hi), at(d, a, hi), col)
	quad(at(-d, a, lo), at(-d, b, lo), at(-d, b, hi), at(-d, a, hi), near)
	quad(at(d, a, lo), at(d, b, lo), at(d, b, hi), at(d, a, hi), far)
	quad(at(-d, a, lo), at(d, a, lo), at(d, a, hi), at(-d, a, hi), side)
	quad(at(-d, b, lo), at(d, b, lo), at(d, b, hi), at(-d, b, hi), side)
}

// drawDrum draws a piece of a pillar, twelve-sided, with stones of two
// tones that go round by one from drum to drum.
func drawDrum(at [3]float64, r, lo, hi float64, tones [2]rl.Color, n int) {
	const sides = 12
	p := func(i int, y float64) rl.Vector3 {
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / sides)
		return v3([3]float64{at[0] + r*cos, y, at[2] + r*sin})
	}
	middle := v3([3]float64{at[0], hi, at[2]})
	for i := range sides {
		col := tones[((i/2)+n)&1]
		light := 0.78 + 0.1*math.Cos(float64(i)*2*math.Pi/sides-0.8)
		quad(p(i, lo), p(i+1, lo), p(i+1, hi), p(i, hi), shaded(col, light))
		rl.DrawTriangle3D(middle, p(i, hi), p(i+1, hi), tones[0])
		rl.DrawTriangle3D(middle, p(i+1, hi), p(i, hi), tones[0])
	}
}

// drawKeeperStates draws a keeper's haste as gold arrowheads on the ground
// at their heels, their hiding as cream smoke round them, and the shots
// they keep as gold sparks round their waist.
func drawKeeperStates(k keeperLook, now float64) {
	sin, cos := math.Sincos(k.yaw)
	if k.haste {
		slide := math.Mod(now*1.6, 0.5)
		for i := range 3 {
			back := 0.7 + 0.5*float64(i) + slide
			a := uint8(235 * max(0, min(1, (2.3-back)/0.9)))
			at := func(along, side float64) rl.Vector3 {
				return v3([3]float64{k.at[0] + cos*along - sin*side, k.at[1] + spotLift + 0.02, k.at[2] + sin*along + cos*side})
			}
			for _, s := range []float64{-1, 1} {
				quad(at(-back, 0), at(-back-0.2, 0), at(-back-0.55, 0.45*s), at(-back-0.35, 0.45*s), faint(friendGold, a))
				quad(at(-back, 0), at(-back-0.07, 0), at(-back-0.42, 0.45*s), at(-back-0.35, 0.45*s), faint(partCream, a))
			}
		}
	}
	smoke := func(n int, tall float64, colour rl.Color, alpha uint8) {
		for i := range n {
			s, c := math.Sincos(float64(i)*2.4 + now*0.7)
			at := [3]float64{k.at[0] + c*0.8, k.at[1] + 0.25 + tall*float64(i)/float64(n) + 0.08*math.Sin(now*2+float64(i)), k.at[2] + s*0.8}
			orb(v3(at), float32(0.34+0.08*float64(i%3)), 6, 8, faint(colour, alpha))
		}
	}
	const shins = 0.7 // smoke this high does not hide the view
	switch {
	case k.hidden && k.mine:
		smoke(6, shins, partCream, 80)
	case k.hidden:
		smoke(10, physics.Height, partCream, 80)
	}
	if k.slow {
		smoke(8, shins, iceShade, 170) // the chill clings to the feet it slows (#578)
	}
	for i := range k.keeps {
		s, c := math.Sincos(float64(i)*2*math.Pi/float64(k.keeps) + now*2.5)
		at := v3([3]float64{k.at[0] + c*0.95, k.at[1] + 1.3, k.at[2] + s*0.95})
		orb(at, 0.12, 6, 8, partCream)
		orb(at, 0.2, 6, 8, faint(friendGold, 130))
	}
}

// drawMind draws over a creature's head what a skill does to its mind: a
// curl that turns while it wanders, one z while it is drowsy, and three
// that rise while it sleeps.
func drawMind(m mindLook, right [3]float64, now float64) {
	at := func(x, y float64) rl.Vector3 {
		return v3([3]float64{m.over[0] + right[0]*x, m.over[1] + y, m.over[2] + right[2]*x})
	}
	line := func(a, b rl.Vector3, thick float32) {
		// The heart first: the glow round it would hide it.
		rod(a, b, thick, thick, 5, partCream)
		rod(a, b, thick*1.9, thick*1.9, 5, faint(friendGold, 120))
	}
	if m.evades {
		drawShimmer(m, now)
		return // nothing else holds it
	}
	if m.alert {
		drawAlert(at, v3([3]float64{-right[2], 0, right[0]}))
		return
	}
	if m.asleep || m.drowsy {
		n := 1
		if m.asleep {
			n = 3
		}
		for i := range n {
			up := math.Mod(float64(i)/3+now*0.35, 1)
			size := 0.2 + 0.2*up
			x, y := 0.1+0.75*up, 0.2+1.6*up
			line(at(x-size, y+size), at(x+size, y+size), 0.05)
			line(at(x+size, y+size), at(x-size, y-size), 0.05)
			line(at(x-size, y-size), at(x+size, y-size), 0.05)
		}
		return
	}
	if m.reels {
		drawReels(at, now)
		return // it is stopped too
	}
	if m.stopped {
		// Three little stars that go round over its head.
		for i := range 3 {
			s, c := math.Sincos(now*2.5 + float64(i)*2*math.Pi/3)
			x, y := 0.55*c, 0.3+0.14*s
			line(at(x-0.12, y), at(x+0.12, y), 0.045)
			line(at(x, y-0.12), at(x, y+0.12), 0.045)
		}
		return
	}
	if m.wander {
		const steps = 22
		was := rl.Vector3{}
		for i := range steps + 1 {
			u := float64(i) / steps
			s, c := math.Sincos(u*2*2*math.Pi - now*3)
			p := at(0.5*u*c, 0.45+0.5*u*s)
			if i > 0 {
				line(was, p, 0.05)
			}
			was = p
		}
	}
}

// drawReels draws the mark of a broken poise (#635): a gold shield with a
// cream crack, that rocks from side to side. at gives a place over the head.
func drawReels(at func(x, y float64) rl.Vector3, now float64) {
	sin, cos := math.Sincos(0.16 * math.Sin(now*7))
	line := func(col rl.Color, thick float32, pts [][2]float64) {
		for i := 1; i < len(pts); i++ {
			p := [2]rl.Vector3{}
			for j, q := range pts[i-1 : i+1] {
				p[j] = at(q[0]*cos-q[1]*sin, 0.8+q[0]*sin+q[1]*cos)
			}
			rod(p[0], p[1], thick, thick, 6, col)
			orb(p[1], thick, 5, 6, col)
		}
	}
	line(critInk, 0.075, [][2]float64{{0, 0.5}, {0.45, 0.38}, {0.42, -0.1}, {0, -0.55}, {-0.42, -0.1}, {-0.45, 0.38}, {0, 0.5}})
	line(partCream, 0.06, [][2]float64{{0.08, 0.5}, {-0.12, 0.2}, {0.13, 0.02}, {-0.08, -0.2}, {0, -0.55}})
}

// drawPlainShot draws a shot with no look of its own: a gold ball with a
// cream heart and a short tail, one that mends in sky with a plus, or a
// spike where one stuck.
func drawPlainShot(s shotLook) {
	at := v3(s.at)
	if s.stuck {
		// Long enough to stand out of the middle of a body.
		back := alongV(at, s.dir, -1.5)
		rod(at, back, 0.03, 0.07, 6, friendGold)
		orb(back, 0.17, 8, 10, partCream)
		orb(back, 0.27, 8, 10, faint(friendGold, 110))
		return
	}
	col := friendGold
	if s.mends {
		col = healSky
	}
	for i := 1; i <= 4; i++ {
		if d := 0.35 * float64(i); d <= s.gone || s.gone == 0 {
			orb(alongV(at, s.dir, -d), 0.24-0.045*float32(i), 5, 6, faint(col, uint8(130-25*i)))
		}
	}
	orb(at, 0.17, 8, 10, partCream)
	if s.mends {
		box(at, 0.7, 0.13, 0.13, col)
		box(at, 0.13, 0.7, 0.13, col)
		box(at, 0.13, 0.13, 0.7, col)
	}
	orb(at, 0.3, 8, 10, faint(col, 110))
}

// drawPartSpot draws a spot of a form only the shared parts have, and says
// whether it was one: a wave (its ground faint, and its front as a bright
// band), a ring, a triangle, or a parry's fan with its curtain of light.
func drawPartSpot(s spotLook) bool {
	edge, fill := spotColours(s)
	switch {
	case s.thick > 0:
		drawWave(s, edge)
	case s.length > 0:
		return false
	case s.parry:
		drawParry(s)
	case s.form == proto.Ring:
		drawRingBand(s.at, s.inner, s.radius, fill)
		drawRingBand(s.at, s.radius-0.06, s.radius+0.06, edge)
		if s.inner > 0.1 {
			drawRingBand(s.at, s.inner-0.06, s.inner+0.06, edge)
		}
	case s.form == proto.Triangle:
		if s.life > 0 && !s.aimed {
			fill.A = uint8(46 + 90*min(1, s.age/s.life)) // it charges up to its strike
		}
		var c [3]rl.Vector3
		for i, p := range [3][3]float64{s.at, s.points[0], s.points[1]} {
			p[1] += spotLift
			c[i] = v3(p)
		}
		tri(c[0], c[1], c[2], fill)
		for i := range c {
			bar(c[i], c[(i+1)%3], 0.07, 0.07, 4, edge) // its reach: whole, a friend's too
			orb(c[i], 0.16, 6, 8, partCream)
		}
	default:
		return false
	}
	return true
}

// drawRingBand draws a flat ring on the ground.
func drawRingBand(at [3]float64, in, out float64, col rl.Color) {
	at[1] += spotLift
	const sides = 48
	if col.A < 255 {
		col = dimmed(col) // a line of a shape's reach stays whole
	}
	for i := range sides {
		drawBand(v3(at), float32(max(0, in)), float32(out), 2*math.Pi*float64(i)/sides, 2*math.Pi*float64(i+1)/sides, col)
	}
}

// waveFront gives where a wave's band is as far as its age: from its back
// to its front, along a strip or out from a ring's middle.
func waveFront(s spotLook) (back, front float64) {
	from, far := s.inner, s.radius
	if s.length > 0 {
		from, far = 0, s.length
	}
	u := 1.0
	if s.life > 0 {
		u = max(0, min(1, s.age/s.life))
	}
	front = from + (far-from)*u
	return max(from, front-s.thick), front
}

// drawWave draws the ground a wave will pass, faint, and its front: a band
// of gold with a cream crest.
func drawWave(s spotLook, edge rl.Color) {
	back, front := waveFront(s)
	if s.length > 0 {
		ground := s
		ground.aimed = true // fainter
		drawStrip(ground)
		sin, cos := math.Sincos(s.yaw)
		corner := func(along, side, up float64) rl.Vector3 {
			return v3([3]float64{s.at[0] + along*cos - side*sin, s.at[1] + spotLift + 0.02 + up, s.at[2] + along*sin + side*cos})
		}
		h := s.width / 2
		quad(corner(back, -h, 0), corner(front, -h, 0.3), corner(front, h, 0.3), corner(back, h, 0), faint(edge, 130))
		quad(corner(front, -h, 0), corner(front, -h, 0.3), corner(front, h, 0.3), corner(front, h, 0), faint(edge, 210))
		rod(corner(front, -h, 0.3), corner(front, h, 0.3), 0.08, 0.08, 5, partCream)
		return
	}
	drawRingBand(s.at, s.inner, s.radius, faint(edge, 24))
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(edge, 150))
	drawRingBand(s.at, back, front, faint(edge, 130))
	up := s.at
	up[1] += 0.25
	drawRingBand(up, front-0.12, front+0.08, partCream)
	const sides = 48
	for i := range sides {
		p := func(i int, y float64) rl.Vector3 {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / sides)
			return v3([3]float64{s.at[0] + front*cos, y, s.at[2] + front*sin})
		}
		quad(p(i, s.at[1]), p(i+1, s.at[1]), p(i+1, up[1]+spotLift), p(i, up[1]+spotLift), faint(edge, 190))
	}
}

// parryHigh is how high a parry's curtain of light stands, in blocks: as
// high as thrown shots fly.
const parryHigh = 2.0

// drawParry draws where no thrown shot passes: a thin line of gold on the
// ground and a see-through curtain over it, that it is not taken for
// ground that harms.
func drawParry(s spotLook) {
	arc := s.arc
	if arc <= 0 {
		arc = math.Pi
	}
	const sides = 24
	p := func(i int, y float64) rl.Vector3 {
		sin, cos := math.Sincos(s.yaw - arc + 2*arc*float64(i)/sides)
		return v3([3]float64{s.at[0] + s.radius*cos, s.at[1] + y, s.at[2] + s.radius*sin})
	}
	for i := range sides {
		quad(p(i, spotLift), p(i+1, spotLift), p(i+1, parryHigh), p(i, parryHigh), faint(partCream, 46))
		rod(p(i, parryHigh), p(i+1, parryHigh), 0.05, 0.05, 4, friendGold)
		bar(p(i, spotLift), p(i+1, spotLift), 0.05, 0.05, 4, friendGold)
		if i%4 == 0 || i == sides-1 {
			rod(p(i, spotLift), p(i, parryHigh), 0.03, 0.03, 4, faint(friendGold, 170))
		}
	}
}

// stateWords gives the words by the player's health for the states a
// shared part gave them, with the whole seconds they still last: a player
// who sees no body of their own reads them there.
func (g *game) stateWords() (out []string) {
	now := g.sclock.server(g.now())
	say := func(word string, left float64) { out = append(out, fmt.Sprintf("%s %d", word, int(math.Ceil(left)))) }
	if _, left, on := g.keeperIs(me, proto.StatusHaste, now); on {
		say("Fast", left)
	}
	if _, left, on := g.keeperIs(me, proto.StatusSlow, now); on {
		say("Slow", left)
	}
	if _, left, on := g.keeperIs(me, proto.StatusHidden, now); on {
		say("Hidden", left)
	}
	if _, left, on := g.keeperIs(me, proto.StatusCounter, now); on {
		say("Counter", left) // #635
	}
	if n := g.keeps(me); n > 0 {
		out = append(out, fmt.Sprintf("Caught %d", n))
	}
	return out
}

// drawPickup draws what a friend may pick up and that has no look of its own:
// a gold ball that bobs over the ground (#469).
func drawPickup(l laidLook, now float64) {
	size := l.size[0] / 2
	at := l.at
	at[1] += size + 0.12 + 0.08*math.Sin(now*3)
	rl.DrawSphereEx(v3(at), float32(size), 6, 8, friendGold)
	rl.DrawSphereEx(v3([3]float64{at[0], at[1] + size*0.4, at[2]}), float32(size*0.7), 6, 8, partCream)
}
