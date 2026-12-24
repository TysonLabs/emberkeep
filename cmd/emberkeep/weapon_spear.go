package main

import (
	"math"
	"os"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Spear looks and how its keeper moves (#469,
// docs/storyboards/spear.md). The stone is pale, and its lines are cream and
// gold. The server tells the lines, the stares and the fences.

// Its skills' places.
const (
	spearThrough = 1 + iota
	spearVault
	spearFence
	spearWheel
	spearSky
)

// What the Inner of a strip of the spear's says that it is, as the server's
// weapon_spear.go tells it; 0 is the plain line.
const (
	spearStares = 1 // two beams from eye to eye
	spearFace   = 2 // the great face, until it blinks
	spearSlings = 3 // the bent shaft lets go
)

const spearPerchClip = "spear-perch"

// From when to when the spear is under its keeper in spear-perch and not in
// their hands, in seconds: from "up on the end" to "time is up".
const spearDownFrom, spearDownTo = 0.26, 2.06

var _ = lookAs(weaponLook{
	of:    progress.Spear,
	tag:   "Poke & Hop · Up Close",
	about: "It has never lost a staring contest.",
	make: func(_ figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.SpearItem(upload)}
	},
	holds: func(m weaponMade, act *pose.Action, since float64) weaponMade {
		if act != nil && act.Name == spearPerchClip && since >= spearDownFrom && since < spearDownTo {
			m.main = nil // its keeper stands on it
		}
		return m
	},
	skills: map[string]skillLook{
		"straight_through": {burst: "spear_through"},
		"vault_back":       {move: "spear_hop", burst: "spear_hop"},
		"hold_the_line":    {burst: "spear_line"},
		"pinwheel":         {burst: "spear_wheel"},
		"sky_drop":         {burst: "spear_drop"},
	},
	swings:   []string{"spear-through", "spear-blink"},
	drawSpot: drawSpearSpot,
	drawLaid: drawSpearLaid,
	hears:    spearHears,
	moves:    spearMoves,
	show:     spearShow,
	sounds: weaponSounds{
		flies: map[string]float64{"vault_back": 0.3, "sky_drop": 0},
		spot:  spearHeard,
		laid:  spearLaidHeard,
	},
})

// spearHeard: a fence thumps as it comes up, and the bent shaft lets go. The
// lines and the landing are heard from the body.
func spearHeard(stem string, s spotLook, m moments) moments {
	switch {
	case s.skill == spearFence:
		return moments{begins: stem + "_hit"}
	case s.skill == spearVault && s.inner == spearSlings:
		return moments{begins: stem + "_start"}
	}
	return moments{}
}

// spearLaidHeard: a fence hums while it stands. The spear a keeper stands on
// is heard from their clip.
func spearLaidHeard(stem string, e proto.Laid) moments {
	if e.Skill == spearFence {
		return moments{goes: stem + "_loop", ends: stem + "_end"}
	}
	return moments{}
}

// spearHears takes what the server says of a spear: the shaft that throws its
// own keeper back, a pole that is gone, and the wheel, which turns with its
// keeper.
func spearHears(g *game, e proto.Event) bool {
	switch e := e.(type) {
	case proto.Spot:
		if e.Family != progress.Spear || !finite3(e.At) || !finite(e.Yaw, e.Inner, e.Length, e.Radius) {
			return false
		}
		if e.Skill == spearVault && e.Inner == spearSlings && e.Length > 0 && e.Length <= 16 && e.Who == me && !g.downed() && g.mode == fighting {
			g.stepping = combat.MoveStep(combat.SpearSlings{}.Flight(e.Length), e.Yaw)
		}
	case proto.LaidGone:
		l := g.parts.laid[e.ID]
		if l == nil || l.Type != progress.Spear || l.Skill != spearVault {
			return false
		}
		a := &g.anim // hopped off: the spear is in the hands again
		if o := g.others[l.Who]; l.Who != me && o != nil {
			a = &o.anim
		} else if l.Who != me {
			return false
		}
		if act, _, _, _ := a.Acting(); act != nil && act.Name == spearPerchClip {
			a.StopOver(0.15)
		}
	}
	return false
}

// spearMoves lets the player's body stand still like a gate before it goes,
// and float under a wheel over its head.
func spearMoves(g *game, in physics.Input) physics.Input {
	if g.mode != fighting || g.inHand() != progress.Spear || g.downed() {
		return in
	}
	if g.stepping.On() {
		if act, _, _, since := g.anim.Acting(); act != nil && g.ofBlow(act) && since < act.HitTime() {
			s := g.fight.Weapon().Pick(g.blow)
			if s != nil && g.second && s.Again != nil {
				s = s.Again.Skill
			}
			if s != nil && s.Move != nil {
				if w, ok := combat.Own[combat.SpearWaits](s); ok {
					g.stepping = g.stepping.After(w.Seconds)
					if g.stepping.Waits() && !w.Walks {
						in.Forward, in.Right, in.Jump = 0, 0, false
					}
				}
			}
		}
	}
	if g.held1.on(&g.anim) {
		if v, ok := combat.Own[combat.SpearFloats](g.held1.s); ok {
			spearFloats(g, v)
		}
	}
	return in
}

// spearOff is when the wheel overhead lifts its keeper, in seconds from the
// press, and for how long it may.
const spearOff, spearOffFor = 0.2, 0.15

func spearFloats(g *game, v combat.SpearFloats) {
	if g.held1.at >= spearOff && g.held1.at < spearOff+spearOffFor && g.player.OnGround && !g.stepping.On() {
		g.stepping = combat.MoveStep(&combat.Move{Up: v.Up, Seconds: physics.Tick}, 0)
	}
	// Not faster down than it sinks: a tick of its fall is taken off first.
	const fall = 64 * physics.Tick
	if least := fall - v.Sink; !g.player.OnGround && g.player.Vel[1] < least && g.held1.at > spearOff {
		g.player.Vel[1] = least
	}
}

// drawSpearSpot draws what a spear's spot has besides plain gold ground, and
// says whether that is all of it.
func drawSpearSpot(s spotLook) bool {
	switch {
	case s.aimed || s.fxOnly:
	case s.thick > 0:
		drawSpearWind(s)
		return true
	case s.skill == spearThrough && s.length > 0:
		switch s.inner {
		case spearStares:
			drawSpearStare(s)
		case spearFace:
			drawSpearFace(s)
		default:
			drawSpearLine(s)
		}
		return true
	case s.skill == spearVault && s.length > 0:
		drawSpearSling(s)
		return true
	case s.skill == spearWheel && s.parry:
		drawSpearWheel(s, true)
		return true
	case s.skill == spearWheel:
		return drawSpearWheel(s, false)
	case s.skill == spearSky:
		drawSpearRing(s)
	}
	return false
}

// drawSpearLine is the line of a Straight Through: a long thin point of light
// that is there at once and thins out, over the edges of the ground it hit.
func drawSpearLine(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.3)
	a := 1 - u*u
	const up = 1.25
	for _, e := range []float64{-1, 1} {
		beam(f.p(0, e*s.width/2, 0.07), f.p(s.length, e*s.width/2, 0.07), 0.045, faint(friendGold, uint8(200*a)))
	}
	half := 0.42 * s.width / 1.5 * (1 - 0.8*u)
	near := s.length * u * 0.7
	tip, neck := f.p(s.length, 0, up), s.length-2.2
	for _, d := range [][2]float64{{half, 0}, {-half, 0}, {0, half * 0.7}, {0, -half * 0.7}} {
		side := f.p(neck, d[0], up+d[1])
		quad(f.p(near, 0, up), side, tip, tip, faint(friendGold, uint8(210*a)))
	}
	beam(f.p(near, 0, up), tip, 0.06, faint(partCream, uint8(250*a)))
	for i := range 4 { // the line of those it went by
		x := s.length * (0.2 + 0.2*float64(i))
		drawSpearChevron(f, x, 0.9, 0.12, faint(partCream, uint8(220*a)))
	}
}

// drawSpearChevron draws an arrowhead that points along.
func drawSpearChevron(f stand, along, up, thick float64, col rl.Color) {
	for _, e := range []float64{-1, 1} {
		beam(f.p(along, 0, up), f.p(along-0.45, 0.45*e, up), float32(thick/2), col)
	}
}

// spearEye is where the spear's eyes are over the ground, and how far apart.
const spearEye, spearEyes = 1.7, 0.18

// drawSpearStare is a staring contest: two beams from eye to eye, with a big
// round eye at each end, until the enemy blinks at last.
func drawSpearStare(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.5)
	pulse := 1.0
	if !s.still {
		pulse = 0.8 + 0.2*math.Sin(s.age*14)
	}
	if u > 0.94 {
		pulse *= max(0, (1-u)/0.06) // it blinks
	}
	a := uint8(220 * pulse)
	from, to := 0.6, max(0.8, s.length-0.4)
	for _, e := range []float64{-1, 1} {
		p, q := f.p(from, e*spearEyes, spearEye), f.p(to, e*spearEyes, spearEye)
		beam(p, q, 0.05, faint(partCream, a))
		beam(p, q, 0.1, faint(friendGold, a/2))
		for _, at := range []rl.Vector3{p, q} {
			rl.DrawSphereEx(at, float32(0.17*pulse), 6, 8, faint(partCream, a))
			rl.DrawSphereEx(at, float32(0.24*pulse), 6, 8, faint(friendGold, a/2))
		}
	}
}

// spearBlinks is how long before the hit the great face shuts its eyes.
const spearBlinks = 0.1

// drawSpearFace is the guardian's face as tall as a house, over the line it
// looks down. It is the same from both sides. As it blinks, a star says so.
func drawSpearFace(s spotLook) {
	f := bearing(s.at, s.yaw)
	in, blinks := 1.0, false
	if !s.still && s.life > 0 {
		in = min(1, s.age/0.2)
		blinks = s.life-s.age < spearBlinks
	}
	glow := func(col rl.Color, a float64) rl.Color { return faint(col, uint8(a*in)) }
	for _, e := range []float64{-1, 1} { // the ground everyone has to look out for
		beam(f.p(0.5, e*s.width/2, 0.08), f.p(s.length, e*s.width/2, 0.08), 0.06, glow(friendGold, 230))
	}
	quad(f.p(0.5, -s.width/2, 0.06), f.p(s.length, -s.width/2, 0.06), f.p(s.length, s.width/2, 0.06), f.p(0.5, s.width/2, 0.06), glow(friendGold, 46))
	const along, low = 7.0, 3.4 // over the heads, and so far on that its keeper sees all of it
	x := along
	box := func(r0, r1, u0, u1 float64, col rl.Color) {
		quad(f.p(x, r0, low+u0), f.p(x, r1, low+u0), f.p(x, r1, low+u1), f.p(x, r0, low+u1), col)
	}
	box(-1.35, 1.35, 0, 2.6, glow(partCream, 84))
	for _, e := range []float64{-1, 1} { // its edges
		beam(f.p(x, 1.35*e, low), f.p(x, 1.35*e, low+2.6), 0.05, glow(friendGold, 230))
	}
	beam(f.p(x, -1.35, low), f.p(x, 1.35, low), 0.05, glow(friendGold, 230))
	quad(f.p(x, -1.35, low+2.6), f.p(x, 1.35, low+2.6), f.p(x, 0, low+5), f.p(x, 0, low+5), glow(partCream, 84)) // the point
	for _, e := range []float64{-1, 1} {
		beam(f.p(x, 1.35*e, low+2.6), f.p(x, 0, low+5), 0.05, glow(friendGold, 230))
	}
	for _, side := range []float64{-0.03, 0.03} {
		x = along + side
		box(-1.5, 1.5, 2.15, 2.6, glow(friendGold, 235)) // the brow
		box(-0.16, 0.16, 0.95, 2.15, glow(friendGold, 200))
		box(-0.62, 0.62, 0.35, 0.58, glow(friendGold, 235)) // the mouth: a straight one
		for _, e := range []float64{-1, 1} {
			mid := 0.72 * e
			if blinks {
				box(mid-0.42, mid+0.42, 1.42, 1.54, glow(friendGold, 255))
				continue
			}
			box(mid-0.42, mid+0.42, 1.1, 1.95, glow(partCream, 250))
			x += side
			box(mid-0.16, mid+0.16, 1.32, 1.72, glow(rl.NewColor(52, 46, 40, 255), 255))
			x -= side
		}
	}
	if blinks {
		x = along
		for i := range 4 {
			s0, c0 := math.Sincos(float64(i) * math.Pi / 4)
			beam(f.p(x, 1.7-0.5*c0, low+2.3-0.5*s0), f.p(x, 1.7+0.5*c0, low+2.3+0.5*s0), 0.06, partCream)
		}
	}
}

// drawSpearSling is the shaft that bent like a bow and lets go: its curve
// behind, and the way of two boots ahead.
func drawSpearSling(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.35)
	a := 1 - 0.8*u
	bend := 1.1 * (1 - u) * math.Cos(9*u) // boing
	if s.still {
		bend = 1.1
	}
	var was rl.Vector3
	for i := range 9 {
		k := float64(i) / 8
		at := f.p(-0.4-bend*math.Sin(math.Pi*k), 0, 0.1+3*k)
		if i > 0 {
			beam(was, at, 0.08, faint(friendGold, uint8(240*a)))
		}
		was = at
	}
	for _, e := range []float64{-1, 1} {
		beam(f.p(0.3, 0.3*e, 0.9), f.p(s.length*min(1, 0.4+1.6*u), 0.3*e, 0.7), 0.07, faint(partCream, uint8(230*a)))
		beam(f.p(0, e*s.width/2, 0.07), f.p(s.length, e*s.width/2, 0.07), 0.045, faint(friendGold, uint8(210*a)))
	}
	for i := range 3 {
		drawSpearChevron(f, s.length*(0.35+0.25*float64(i)), 0.1, 0.14, faint(friendGold, uint8(230*a)))
	}
}

// drawSpearWheel is the twirl. While it goes a ring round the feet says that
// shots stop here; each of its hits has the wheel itself, of light, before
// the keeper, or over them in a Propeller. It says whether it drew the wheel.
func drawSpearWheel(s spotLook, parry bool) bool {
	f := bearing(s.at, s.yaw)
	over := s.look == "propeller"
	if parry {
		const parts = 40
		for i := range parts {
			if i%5 == 4 {
				continue
			}
			s0, c0 := math.Sincos(float64(i) * 2 * math.Pi / parts)
			s1, c1 := math.Sincos(float64(i+1) * 2 * math.Pi / parts)
			beam(f.p(s.radius*c0, s.radius*s0, 0.08), f.p(s.radius*c1, s.radius*s1, 0.08), 0.04, faint(friendGold, 200))
		}
		if !over {
			return true
		}
	}
	turn, r, a := s.age*17, 2.0, 1.0
	if !parry {
		if over {
			return true // the ring's own wheel goes on and on
		}
		a = 1 - 0.55*s.share(0.2)
	}
	if s.still {
		turn = 0.6
	}
	// at gives a place on the wheel: at an angle, so far out, a little up its
	// axle.
	at := func(ang, out, axle float64) rl.Vector3 {
		sn, cs := math.Sincos(ang)
		if over {
			return f.p(out*cs, out*sn, 3.25+axle)
		}
		return f.p(1.15+axle, out*sn, 1.75+out*cs)
	}
	if over {
		r = s.radius * 0.8
	}
	const parts = 30
	for i := range parts {
		a0, a1 := float64(i)*2*math.Pi/parts, float64(i+1)*2*math.Pi/parts
		beam(at(a0, r, 0), at(a1, r, 0), 0.05, faint(friendGold, uint8(230*a)))
		quad(at(a0, r*0.2, 0), at(a0, r, 0), at(a1, r, 0), at(a1, r*0.2, 0), faint(partCream, uint8(56*a)))
	}
	for blade := range 4 { // each with its streak behind it
		ang := turn + float64(blade)*math.Pi/2
		for i := range 5 {
			b0, b1 := ang-0.17*float64(i), ang-0.17*float64(i+1)
			quad(at(b0, 0.25, 0), at(b0, r, 0), at(b1, r, 0), at(b1, 0.25, 0), faint(friendGold, uint8((200-34*float64(i))*a)))
		}
		beam(at(ang, 0.1, 0), at(ang, r, 0), 0.05, faint(partCream, uint8(245*a)))
	}
	return true
}

// drawSpearRing is a Sky Drop's landing: a ring of light spears that jumps
// up out of the ground, leaning out, and a post in the middle.
func drawSpearRing(s spotLook) {
	f, u := bearing(s.at, s.yaw), s.share(0.35)
	up, a := math.Sin(math.Pi*min(1, 0.15+u)), 1-0.25*u*u // solid to the end: thin cream over water is blue
	const n = 12
	for i := range n {
		sn, cs := math.Sincos(float64(i) * 2 * math.Pi / n)
		lean := s.radius * (0.75 + 0.3*up)
		drawLightSpear(f.p(s.radius*0.7*cs, s.radius*0.7*sn, 0), f.p(lean*cs, lean*sn, 1.7*up), a)
	}
	beam(f.p(0, 0, 0), f.p(0, 0, 4*(1-u)), 0.12, faint(partCream, uint8(200*a)))
}

// drawLightSpear draws a spear of light from its foot to its tip.
func drawLightSpear(foot, tip rl.Vector3, a float64) {
	neck := rl.Vector3Lerp(foot, tip, 0.68)
	beam(foot, neck, 0.055, faint(friendGold, uint8(240*a)))
	light := faint(partCream, uint8(245*a))
	dark := faint(toneBetween(partCream, friendGold, 0.45), light.A) // warm, not gray
	cutSpike(neck, tip, 0.17, 0, light, dark)
	cutSpike(rl.Vector3Lerp(foot, tip, 0.6), neck, 0.05, 0.17, light, dark)
}

// drawSpearWind is a Big Breeze on its way: long curls of cream air over its
// ground, that run with its front.
func drawSpearWind(s spotLook) {
	f := bearing(s.at, s.yaw)
	front := s.length
	if s.life > 0 && !s.still {
		front = s.length * min(1, s.age/s.life)
	}
	for _, e := range []float64{-1, 1} {
		beam(f.p(0, e*s.width/2, 0.07), f.p(s.length, e*s.width/2, 0.07), 0.035, faint(friendGold, 150))
	}
	for line := range 6 {
		k := float64(line)
		right, up := s.width*(k/5-0.5)*0.85, 0.45+0.42*float64((line*2)%5)
		long, phase := 2.2+0.3*float64(line%3), k*1.7
		var was rl.Vector3
		for i := range 11 {
			q := float64(i) / 10
			along := front - long*q - 0.25*float64(line%2)
			at := f.p(along, right+0.16*math.Sin(along*2.2+phase), up+0.1*math.Cos(along*2.2+phase))
			if i > 0 && along > 0.2 {
				beam(was, at, float32(0.05*(1-0.6*q)), faint(partCream, uint8(230*(1-q))))
			}
			was = at
		}
	}
	drawSpearChevron(f, max(0.6, front), 0.12, 0.14, faint(friendGold, 230))
}

// drawSpearLaid draws what a spear puts up: the fence, and the spear itself
// that its keeper stands on, point down.
func drawSpearLaid(l laidLook, now float64) bool {
	a := 1.0
	if l.ending {
		a = 0.6
		if now != 0 {
			a = 0.55 + 0.35*math.Sin(now*20)
		}
	}
	f := bearing(l.at, l.yaw)
	if l.pillar {
		m, ok := madeFor(progress.Spear, 1)
		if !ok || m.main == nil {
			return false
		}
		if withGPU {
			rl.DrawRenderBatchActive()
			rl.PushMatrix()
			rl.Translatef(float32(l.at[0]), float32(l.at[1]+l.up), float32(l.at[2]))
			rl.Rotatef(float32(-l.yaw*180/math.Pi), 0, 1, 0)
			rl.Rotatef(180, 1, 0, 0)
			(&figure.Display{Item: m.main, Sun: 1}).Draw()
			rl.PopMatrix()
		}
		return true
	}
	// Light spears side by side, two rails, and an arch from each to the next.
	wide := l.size[0]
	n := max(2, int(math.Round(wide/0.78)))
	gap := wide / float64(n)
	for i := range n {
		at := -wide/2 + gap*(float64(i)+0.5)
		high := l.up
		if i%2 == 1 {
			high *= 0.86
		}
		if l.look == "walking_fence" && now != 0 { // it lifts its feet
			high += 0.14 * math.Max(0, math.Sin(now*9+math.Pi*float64(i)))
		}
		drawLightSpear(f.p(0, at, 0), f.p(0, at, high), a)
	}
	for i, share := range []float64{0.28, 0.58} {
		col := friendGold
		if i == 1 {
			col = partCream
		}
		beam(f.p(0, -wide/2, l.up*share), f.p(0, wide/2, l.up*share), 0.05, faint(col, uint8(230*a)))
	}
	for _, e := range []float64{-1, 1} { // the ground it keeps
		beam(f.p(e*l.size[2]/2, -wide/2, 0.06), f.p(e*l.size[2]/2, wide/2, 0.06), 0.035, faint(friendGold, uint8(170*a)))
	}
	quad(f.p(0, -wide/2, 0.1), f.p(0, wide/2, 0.1), f.p(0, wide/2, l.up*0.8), f.p(0, -wide/2, l.up*0.8), faint(partCream, uint8(36*a)))
	return true
}

// spearPicks is what -skill-fx shows the Spear's skills with, for pictures:
// EMBERKEEP_SPEAR_PICKS=1,0,2,0,1 are the picks of its four places and its
// mastery.
const spearPicks = "EMBERKEEP_SPEAR_PICKS"

// spearShow stages a skill for a picture: its clip to just after its hit, and
// what a server tells of it.
func spearShow(g *game, s *combat.Skill, place int) bool {
	c := &g.progress.Character
	for i, pick := range strings.Split(os.Getenv(spearPicks), ",") {
		switch {
		case pick != "1" && pick != "2":
		case i == progress.TwistMastery:
			c.Weapons[progress.Spear].Twists.Mastery = pick[0] - '0'
		case i < len(c.Weapons[progress.Spear].Twists.Picks):
			c.Weapons[progress.Spear].Twists.Picks[i] = pick[0] - '0'
		}
	}
	g.wield(progress.Spear)
	s = g.fight.Weapon().Pick(place)
	_, face := combat.SpearFaceOf(s)
	perch, stands := combat.Own[combat.SpearPerch](s)
	after := s.Act.HitTime() + 0.12
	if face {
		after = s.Act.HitTime() - 0.25
	}
	if stands {
		after = 1.0
	}
	g.showClip(s, place, after)
	now := g.sclock.server(g.now())
	at, yaw := g.player.Pos, g.turned
	sin, cos := math.Sincos(yaw)
	ahead := func(d float64) [3]float64 { return [3]float64{at[0] + cos*d, at[1], at[2] + sin*d} }
	id := 1<<30 + 60
	look := 0
	if s.Twist.Choice > 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	spot := func(a combat.Area, age, seconds, inner, thick float64, follow bool) {
		id++
		e := proto.Spot{ID: id, Who: me, Family: progress.Spear, Skill: place, At: a.At, Form: a.Form, Radius: a.Radius, Arc: a.Arc, Inner: inner,
			Length: a.Length, Width: a.Width, Yaw: a.Facing, From: now - age, Until: now - age + seconds, Patch: true, Twist: look, Thick: thick}
		if follow {
			e.Follow = me
		}
		g.learnSpot(e)
	}
	strip := func(from [3]float64, way, length, width float64) combat.Area {
		return combat.Area{Form: combat.Strip, At: from, Length: length, Width: width, Facing: way}
	}
	laid := func(a combat.Area, high float64) {
		id++
		e := proto.Laid{ID: id, Who: me, What: proto.LaidPillar, Type: progress.Spear, Skill: place, Twist: look, Pos: a.At, Size: [3]float64{2 * a.Radius, high, 2 * a.Radius},
			From: now - 0.5, Until: now + 4}
		if a.Form == combat.Strip {
			sn, cs := math.Sincos(a.Facing)
			e.What, e.Yaw, e.Size = proto.LaidWall, a.Facing, [3]float64{a.Width, high, a.Length}
			e.Pos[0] += cs * a.Length / 2
			e.Pos[2] += sn * a.Length / 2
		}
		g.learnLaid(e)
		if l := g.parts.laid[id]; l != nil {
			l.heard = now - 0.5
		}
	}
	switch place {
	case spearThrough:
		switch _, stare := combat.Own[combat.SpearStare](s); {
		case face:
			spot(strip(at, yaw, s.Move.Blocks, s.Across()), 0.8, 1.08, spearFace, 0, true)
		case stare:
			spot(strip(ahead(s.Move.Blocks), yaw+math.Pi, s.Move.Blocks-3, 0.5), 0.5, 2, spearStares, 0, false)
			fallthrough
		default:
			spot(strip(at, yaw, s.Move.Blocks, s.Across()), 0.1, 0.35, 0, 0, false)
		}
	case spearVault:
		if stands {
			laid(combat.Area{Form: combat.Circle, At: at, Radius: combat.SpearPole}, perch.Height)
			g.player.Pos[1] += perch.Height
			g.from, g.to = eye(&g.player), eye(&g.player)
			g.eye = g.to
		} else if v, ok := combat.Own[combat.SpearSlings](s); ok {
			spot(strip(at, yaw, v.Blocks, v.Width), 0.06, 0.35, spearSlings, 0, false)
		} else {
			g.dashLook(me, 1, at, yaw, s)
		}
	case spearFence:
		r := s.Raise
		if r.Ring {
			const n = 14
			for i := range n {
				way := yaw + float64(i)*2*math.Pi/n
				sn, cs := math.Sincos(way)
				laid(strip([3]float64{at[0] + cs*(r.Radius-r.Depth/2), at[1], at[2] + sn*(r.Radius-r.Depth/2)}, way, r.Depth, 2*math.Pi*r.Radius/n+0.2), r.Height)
			}
			break
		}
		laid(r.Ground(ahead(r.Ahead), yaw), r.Height)
	case spearWheel:
		reach, arc, form := s.Around, 0.0, combat.Circle
		if s.Fan != nil {
			reach, arc, form = s.Fan.Reach, s.Fan.Arc, combat.Sector
		}
		spot(combat.Area{Form: form, At: at, Radius: reach, Arc: arc, Facing: yaw}, 0.12, 0.35, 0, 0, false)
		spot(combat.Area{Form: combat.Circle, At: at, Radius: reach, Facing: yaw}, 0.12, 2.5, 0, 0, true)
		if v, ok := combat.Own[combat.SpearBreeze](s); ok {
			spot(strip(at, yaw, v.Length, v.Width), 0.35, v.Length/v.Speed, 0, v.Thick, false)
		}
	case spearSky:
		spot(combat.Area{Form: combat.Circle, At: at, Radius: s.Around}, 0.1, 0.35, 0, 0, false)
	}
	g.warmAbilities(0.12)
	return true
}
