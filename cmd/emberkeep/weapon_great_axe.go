package main

import (
	"math"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Great Axe looks (#469, docs/storyboards/great-axe.md). Iron and
// the ground keep their own colours, the light is gold, and only the
// mending is sky blue. The ground that jumps is a look only.

// Its skills' places.
const (
	axeChop = 1 + iota
	axeScoop
	axeHaul
	axeRound
	axeBreaker
)

// The clips that change what is held or are played for a Twist.
const (
	axeLetGoClip = "great-axe-let-go"
	axeBackClip  = "great-axe-sweep-back"
)

// From when to when the axe is out in great-axe-let-go, in seconds: from
// "there it goes" to "got it".
const axeGoneFrom, axeGoneTo = 1.311, 2.111

var _ = lookAs(weaponLook{
	of:    progress.GreatAxe,
	tag:   "Spin & Chop · Up Close",
	about: "The Smith wanted a spoon. This is better.",
	make: func(n figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.GreatAxe(n, upload).Main}
	},
	holds: func(m weaponMade, act *pose.Action, since float64) weaponMade {
		if act != nil && act.Name == axeLetGoClip && since >= axeGoneFrom && since < axeGoneTo {
			m.main = nil // it is out there
		}
		return m
	},
	skills: map[string]skillLook{
		"big_chop":        {burst: "axe_chop"},
		"second_helping":  {burst: "axe_scoop"},
		"hook_and_haul":   {burst: "axe_haul"},
		"round_and_round": {burst: "axe_round"},
		"ground_breaker":  {burst: "axe_quake"},
	},
	swings:   []string{"great-axe-second-helping", "great-axe-round-and-round", axeLetGoClip},
	drawShot: drawAxeOut,
	drawSpot: drawAxeSpot,
	aims:     axeAims,
	hears:    axeHears,
	show:     axeShow,
	sounds: weaponSounds{
		onHurt: map[string]bool{"big_chop": false},
		spot:   axeHeard,
	},
})

// axeHeard: the rope of the hook is no hit, whom it holds is; and a Round and
// Round is heard from the hands (audio_later.go).
func axeHeard(stem string, s spotLook, m moments) moments {
	if s.skill == axeRound {
		return moments{}
	}
	return m
}

// axeAims shows the outer prongs of a Fork while it is aimed.
func axeAims(g *game, s *combat.Skill, add func(combat.Area)) {
	k, ok := combat.Own[combat.AxeGround](s)
	if !ok || s.Size == nil || k.Prongs < 2 {
		return
	}
	for _, yaw := range k.Ways(g.aimYaw())[1:] {
		add(combat.Area{Form: combat.Strip, At: g.player.Pos, Length: s.Size.Length, Width: s.Size.Width, Facing: yaw})
	}
}

// axeHears takes what the server says of an axe: the way along its keeper's
// own rope, a third helping, and the bites that fly to who has them.
func axeHears(g *game, e proto.Event) bool {
	switch e := e.(type) {
	case proto.Spot:
		if e.Family != progress.GreatAxe || !finite3(e.At) || !finite(e.Yaw, e.Inner, e.Length, e.Radius) {
			return false
		}
		if e.Heal { // the game's own spoonful, below
			return false
		}
		g.axeSoil(e)
		switch {
		case e.Skill == axeHaul && e.Length > 0 && e.Inner > 0 && e.Inner <= e.Length && e.Who == me && !g.downed() && g.mode == fighting:
			g.stepping = combat.MoveStep(&combat.Move{Blocks: e.Inner, Seconds: e.Inner / combat.AxeRope}, e.Yaw)
		case e.Skill == axeScoop && e.Inner > 0:
			g.axeSwingsBack(e.Who)
		}
	case proto.Mended:
		g.axeSpoonful(e)
	}
	return false
}

// axeSwingsBack plays the second swing of a third helping on its keeper.
func (g *game) axeSwingsBack(who int) {
	back := pose.SkillClip(axeBackClip)
	if back == nil {
		return
	}
	if who == me {
		if g.mode == fighting && !g.downed() && !g.anim.Tucked() {
			g.anim.StartOver(back, 0.08)
		}
	} else if o := g.others[who]; o != nil {
		o.anim.StartOver(back, 0.08)
	}
}

// axeSpoonful shows a bite as a spoonful of sky blue that flies from before
// the keeper with the axe to who has it. It is this game's own spot.
func (g *game) axeSpoonful(e proto.Mended) {
	holds := g.inHand()
	if o := g.others[e.By]; e.By != me && o != nil {
		holds = o.weapon
	} else if e.By != me {
		return
	}
	by, yaw, ok := g.standsAt(e.By)
	to, _, there := g.standsAt(e.Who)
	now := g.sclock.server(g.now())
	if holds != progress.GreatAxe || !ok || !there || e.Heal <= 0 || !g.axeAte(e.By, now) {
		return
	}
	sin, cos := math.Sincos(yaw)
	from := [3]float64{by[0] + 2.2*cos, by[1], by[2] + 2.2*sin}
	if e.Who == e.By {
		to[0], to[2] = by[0]+0.9*cos, by[2]+0.9*sin // to the lips, and not into the eyes
	}
	g.learnSpot(proto.Spot{ID: -(1 << 20) - e.Who, Who: e.By, Family: progress.GreatAxe, Skill: axeScoop, At: from, Length: max(0.1, math.Hypot(to[0]-from[0], to[2]-from[2])),
		Width: 1, Yaw: math.Atan2(to[2]-from[2], to[0]-from[0]), From: now, Until: now + 0.6, Heal: true, Patch: true})
}

// axeAte says whether a keeper scooped just now: a keeper with an axe may
// mend in other ways too (a keepsake, a mix).
func (g *game) axeAte(who int, now float64) bool {
	for _, s := range g.spots {
		if s.Who == who && s.Family == progress.GreatAxe && s.Skill == axeScoop && !s.Heal && math.Abs(now-s.From) < 0.5 {
			return true
		}
	}
	return false
}

// axeSoilAt is how many places of a spot's ground its colours are taken from.
const axeSoilAt = 8

// axeEarth is the ground's own colours under a spot of the axe's.
type axeEarth struct {
	id  int
	col [axeSoilAt]rl.Color
}

// axeEarths are those of the last spots, by the last bits of their numbers.
var axeEarths [64]atomic.Pointer[axeEarth]

// axeSoil keeps the colours of the ground under a spot, along a strip or
// round a circle: drawing it knows no land.
func (g *game) axeSoil(e proto.Spot) {
	out := &axeEarth{id: e.ID}
	ground := g.groundNear(e.At[1])
	for i := range out.col {
		along, yaw := e.Length*(float64(i)+0.5)/axeSoilAt, e.Yaw
		if e.Length == 0 {
			along, yaw = e.Radius*0.7, 2*math.Pi*float64(i)/axeSoilAt
		}
		sin, cos := math.Sincos(yaw)
		out.col[i] = shaded(g.previewColour(ground(e.At[0]+cos*along, e.At[2]+sin*along)), 0.55+0.4*float64(g.sun))
	}
	axeEarths[uint(e.ID)%uint(len(axeEarths))].Store(out)
}

// axeSoilOf gives the ground's colour at a share of a spot.
func axeSoilOf(id int, share float64) rl.Color {
	if s := axeEarths[uint(id)%uint(len(axeEarths))].Load(); s != nil && s.id == id {
		return s.col[max(0, min(axeSoilAt-1, int(share*axeSoilAt)))]
	}
	return rl.NewColor(0x8A, 0x6A, 0x45, 255)
}

// axeSolid draws what is solid among what is see-through: it hides what is
// behind it.
func axeSolid(draw func()) {
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	draw()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
}

// axeClod draws a cube of ground whose top is up above the feet.
func axeClod(at rl.Vector3, side float64, col rl.Color, n int) {
	lit := shaded(col, 0.88+0.12*float64(n%3)/2)
	rl.DrawCubeV(at, rl.NewVector3(float32(side), float32(side), float32(side)), lit)
	at.Y += float32(side) / 2
	rl.DrawCubeV(at, rl.NewVector3(float32(side), 0.03, float32(side)), shaded(rl.NewColor(uint8(min(255, int(lit.R)+28)), uint8(min(255, int(lit.G)+28)), uint8(min(255, int(lit.B)+28)), 255), 1))
}

// drawAxeSpot draws what an axe's spot has besides its plain gold ground,
// and says whether that is all of it.
func drawAxeSpot(s spotLook) bool {
	switch {
	case s.aimed:
	case s.heal:
		drawSpoonful(s)
		return true
	case s.skill == axeChop && s.length > 0:
		drawAxeWave(s)
	case s.skill == axeScoop:
		drawAxeScoop(s)
	case s.skill == axeHaul && s.length > 0:
		drawAxeRope(s)
		return true
	case s.skill == axeHaul || s.skill == axeBreaker:
		drawAxeRing(s)
	case s.skill == axeRound:
		drawAxeRound(s)
	}
	return false
}

// drawAxeWave is the wave of ground cubes that runs down a strip. One twice
// as long as a chop's has the Biggest Spoon over it.
func drawAxeWave(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.6)
	const side = 0.42
	big := s.length > 8
	high := 0.8
	if big {
		high = 1.4
	}
	front := u * (s.length + 0.8)
	axeSolid(func() {
		n := 0
		for along := side; along < s.length; along += side * 1.12 {
			d := along - front
			if d > 0.5 || d < -2.2 {
				continue
			}
			hump := high * math.Exp(-d*d/0.9) // its crest
			for right := -s.width/2 + side/2; right <= s.width/2-side/2+1e-6; right += side * 1.12 {
				n++
				up := hump * (1 - 0.5*math.Abs(right)/(s.width/2)) * (0.8 + 0.2*float64((n*7)%5)/4)
				if up > 0.08 {
					axeClod(f.p(along, right, up-side/2), side, axeSoilOf(s.id, along/s.length), n)
				}
			}
		}
	})
	if big {
		drawBigSpoon(s, f, u)
	}
}

// drawBigSpoon is the spoon-axe of light: it tips over and lies down the
// strip, and goes out.
func drawBigSpoon(s spotLook, f stand, u float64) {
	lean := math.Pi / 2 * min(1, 0.55+u*2.2)
	if s.still {
		lean = math.Pi / 2
	}
	out := uint8(230 * (1 - 0.8*u))
	sin, cos := math.Sincos(lean)
	// at gives a place on it: so far up the handle, so far to its side.
	at := func(long, right float64) rl.Vector3 { return f.p(long*sin, right, 0.35+long*cos) }
	gold, cream := faint(friendGold, out), faint(partCream, out)
	head := s.length - 1.6
	beam(at(0.4, 0), at(head, 0), 0.13, cream)
	for i := range 3 { // the three tries of the Smith
		long := head - 1.5 - 0.35*float64(i)
		beam(at(long, -0.24), at(long, 0.24), 0.1, gold)
	}
	const parts = 10
	for i := range parts {
		a0, a1 := math.Pi*float64(i)/parts*2, math.Pi*float64(i+1)/parts*2
		s0, c0 := math.Sincos(a0)
		s1, c1 := math.Sincos(a1)
		quad(at(head, 0), at(head, 0), at(head+0.95*c0, 0.75*s0), at(head+0.95*c1, 0.75*s1), faint(friendGold, out/2)) // the bowl
		beam(at(head+0.95*c0, 0.75*s0), at(head+0.95*c1, 0.75*s1), 0.08, cream)
	}
	for _, e := range []float64{-1, 1} { // and a crescent on each side of it
		var in, edge [6]rl.Vector3
		for i := range in {
			a := (float64(i)/5 - 0.5) * 2
			in[i] = at(head+1.0*a, e*(0.85+0.15*(1-a*a)))
			edge[i] = at(head+1.45*a, e*(1.15+0.85*(1-a*a)))
		}
		for i := range 5 {
			quad(in[i], edge[i], edge[i+1], in[i+1], faint(friendGold, out/2))
			beam(edge[i], edge[i+1], 0.08, cream)
		}
	}
}

// drawAxeScoop is the bowl's way through the air: a broad curl of cream and
// gold, from one side to the other. The one that swings back goes the other
// way.
func drawAxeScoop(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(1)
	way := 1.0
	if s.inner > 0 {
		way = -1
	}
	head := -s.arc + 2*s.arc*min(1, u*1.6)
	const parts = 16
	alpha := 1 - 0.7*u
	for i := range parts {
		a0, a1 := head-1.5*float64(i)/parts, head-1.5*float64(i+1)/parts
		if a1 < -s.arc {
			break
		}
		fade := alpha * (1 - float64(i)/parts)
		p := func(a, r, up float64) rl.Vector3 { return f.p(r*math.Cos(a), way*r*math.Sin(a), up) }
		quad(p(a0, s.radius*0.72, 0.55), p(a0, s.radius, 0.95), p(a1, s.radius, 0.95), p(a1, s.radius*0.72, 0.55), faint(friendGold, uint8(170*fade)))
		beam(p(a0, s.radius, 0.95), p(a1, s.radius, 0.95), 0.05, faint(partCream, uint8(240*fade)))
	}
}

// drawSpoonful is a bite on its way to who has it: a drop of sky blue in a
// spoon, over the ground in an arc, with a plus.
func drawSpoonful(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.5)
	at := func(u float64) rl.Vector3 { return f.p(s.length*u, 0, 0.8+0.9*math.Sin(math.Pi*u)+0.4*u) }
	size := 1 - 0.75*u*u      // it is eaten as it comes
	for i := 1; i <= 4; i++ { // drops behind it
		if v := u - 0.07*float64(i); v > 0 {
			rl.DrawSphereEx(at(v), float32(size*(0.13-0.025*float64(i))), 4, 6, faint(healSky, uint8(200-35*i)))
		}
	}
	c := at(u)
	rl.DrawSphereEx(c, float32(0.16*size), 6, 8, healSky)
	c.Y += float32(0.34 * size)
	arm := float32(0.13 * size)
	for _, d := range []rl.Vector3{{X: arm}, {Y: arm}, {Z: arm}} {
		beam(rl.Vector3Subtract(c, d), rl.Vector3Add(c, d), float32(0.04*size), healSky)
	}
}

// drawAxeRope is the light between the axe and what it hooks: a rope that
// goes out with a crescent at its end, and comes home. One that takes its
// keeper along stays where it caught, and grows shorter behind them.
func drawAxeRope(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.45)
	near, far := 0.6, 0.0
	if s.inner > 0 {
		near, far = min(s.inner, s.age*combat.AxeRope)+0.6, s.inner+physics.HalfWidth+combat.AxeRopeStop
		if s.still {
			near = 0.6
		}
	} else if out := 0.4; u < out {
		far = s.length * u / out
	} else {
		far = s.length - (s.length-1.6)*(u-out)/(1-out)
	}
	if far <= near {
		return
	}
	// The ground it goes over, faint: its edges only.
	for _, e := range []float64{-1, 1} {
		beam(f.p(0, e*s.width/2, 0.07), f.p(s.length, e*s.width/2, 0.07), 0.04, faint(friendGold, 150))
	}
	const up = 1.1
	n := max(2, int((far-near)/0.4))
	wave := func(i int) rl.Vector3 {
		k := float64(i) / float64(n)
		return f.p(near+(far-near)*k, 0.13*math.Sin(9*k)*math.Sin(math.Pi*k), up)
	}
	for i := range n {
		col := friendGold
		if i%2 == 0 {
			col = partCream
		}
		beam(wave(i), wave(i+1), 0.07, col)
	}
	// The hook: the axe's own crescent, turned back.
	var in, edge [7]rl.Vector3
	for i := range in {
		a := (float64(i)/6 - 0.5) * 2
		in[i] = f.p(far-0.35*a*a, 0.55*a, up)
		edge[i] = f.p(far+0.42-0.95*a*a, 0.85*a, up)
	}
	for i := range 6 {
		quad(in[i], edge[i], edge[i+1], in[i+1], faint(friendGold, 200))
		beam(edge[i], edge[i+1], 0.06, partCream)
	}
}

// drawAxeRing is the ground that jumps round a landing: a ring of cubes that
// runs out, its corners up.
func drawAxeRing(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.6)
	high := 0.25 * s.radius
	front := 0.8 + u*(s.radius-0.4)
	axeSolid(func() {
		n := 0
		for r := 0.8; r < s.radius; r += 0.55 {
			d := r - front
			hump := high * (1 - 0.5*u) * math.Exp(-d*d/0.7)
			if hump < 0.12 {
				continue
			}
			round := int(2 * math.Pi * r / 0.62)
			for i := range round {
				a := 2 * math.Pi * (float64(i) + 0.5*float64(int(r/0.55)%2)) / float64(round)
				n++
				side := 0.36 + 0.14*float64((n*5)%4)/3
				up := hump * (0.65 + 0.35*float64((n*7)%5)/4)
				axeClod(f.p(r*math.Cos(a), r*math.Sin(a), up-side/2), side, axeSoilOf(s.id, a/(2*math.Pi)), n)
			}
		}
	})
}

// drawAxeRound is a turn of the spin: the crescent's light at the axe's
// height, most of the way round. Stir the Pot has spirals that run in.
func drawAxeRound(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.5)
	const parts = 28
	head := 2 * math.Pi * u * 0.7
	for i := range parts {
		a0, a1 := head-4.6*float64(i)/parts, head-4.6*float64(i+1)/parts
		fade := (1 - 0.6*u) * (1 - float64(i)/parts)
		p := func(a, r, up float64) rl.Vector3 { return f.p(r*math.Cos(a), r*math.Sin(a), up) }
		r := s.radius
		quad(p(a0, r-0.7, 0.95), p(a0, r-0.05, 1.05), p(a1, r-0.05, 1.05), p(a1, r-0.7, 0.95), faint(friendGold, uint8(150*fade)))
		beam(p(a0, r-0.05, 1.05), p(a1, r-0.05, 1.05), 0.05, faint(partCream, uint8(235*fade)))
	}
	if s.look != "stir_the_pot" {
		return
	}
	for arm := range 3 {
		var was rl.Vector3
		for i := range 13 {
			k := float64(i) / 12
			r := s.radius - (s.radius-1)*k
			a := 2*math.Pi*float64(arm)/3 + 2.4*k + 2.5*u
			at := f.p(r*math.Cos(a), r*math.Sin(a), 0.14)
			if i > 0 {
				beam(was, at, float32(0.05+0.07*k), faint(friendGold, 220))
			}
			was = at
		}
	}
}

// drawAxeOut draws the axe that was let go of: it goes round on its own,
// lying flat, with a ring of light where its crescents pass.
func drawAxeOut(s shotLook) bool {
	m, ok := madeFor(progress.GreatAxe, 1)
	if !ok || m.main == nil || s.skill != axeRound {
		return false
	}
	turn := 0.0
	if !s.stuck {
		turn = s.at[0]*70 + s.at[2]*70 // it turns as it goes
	}
	at := s.at
	if withGPU {
		rl.DrawRenderBatchActive()
		rl.PushMatrix()
		rl.Translatef(float32(at[0]), float32(at[1]), float32(at[2]))
		rl.Rotatef(float32(turn), 0, 1, 0)
		rl.Rotatef(90, 0, 0, 1)
		(&figure.Display{Item: m.main, Y: float32(-(m.main.Hi[1] - m.main.Lo[1]) / 2), Sun: 1}).Draw()
		rl.PopMatrix()
	}
	f := bearing(at, -turn*math.Pi/180)
	const parts, r = 24, 1.35
	for i := range parts {
		a0, a1 := 2*math.Pi*float64(i)/parts, 2*math.Pi*float64(i+1)/parts
		if (i/4)%3 == 2 {
			continue // two curls of light, not a hoop
		}
		beam(f.p(r*math.Cos(a0), r*math.Sin(a0), 0), f.p(r*math.Cos(a1), r*math.Sin(a1), 0), 0.05, friendGold)
	}
	return true
}

// axeShow stages a skill for a picture: its clip to just after its hit, and
// what a server tells of it.
func axeShow(g *game, s *combat.Skill, place int) bool {
	g.showClip(s, place, s.Act.HitTime()+0.12)
	now := g.sclock.server(g.now())
	at, yaw := g.player.Pos, g.turned
	id := 1<<30 + 40
	tell := func(a combat.Area, seconds, inner float64) {
		id++
		look := 0
		if s.Twist.Choice > 0 {
			look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
		}
		e := proto.Spot{ID: id, Who: me, Family: progress.GreatAxe, Skill: place, At: a.At, Form: a.Form, Radius: a.Radius, Arc: a.Arc, Inner: inner,
			Length: a.Length, Width: a.Width, Yaw: a.Facing, From: now - seconds*0.45, Until: now + seconds*0.55, Patch: true, Twist: look}
		axeHears(g, e)
		g.learnSpot(e)
	}
	switch {
	case s.Size != nil:
		ways := []float64{yaw}
		if k, ok := combat.Own[combat.AxeGround](s); ok {
			ways = k.Ways(yaw)
		}
		for _, way := range ways {
			tell(combat.Area{Form: combat.Strip, At: at, Length: s.Size.Length, Width: s.Size.Width, Facing: way}, max(0.35, 0.07*s.Size.Length), 0)
		}
	case s.Fan != nil:
		tell(combat.Area{Form: combat.Sector, At: at, Radius: s.Fan.Reach, Arc: s.Fan.Arc, Facing: yaw}, 0.35, 0)
		g.axeSpoonful(proto.Mended{Who: me, By: me, Heal: 8})
		for i := range g.spots {
			if g.spots[i].Heal {
				g.spots[i].From, g.spots[i].Until = now-0.25, now+0.35
			}
		}
	case s.Around > 0:
		tell(combat.Area{Form: combat.Circle, At: at, Radius: s.Around}, 0.35, 0)
	}
	g.warmAbilities(0.2)
	return true
}
