package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Crossbow's look (#469, docs/storyboards/crossbow.md): thick bolts that
// leave a bar with ratchet teeth, a boot, a lace, crates, and all that was in
// the cupboard. Its mark is a toothed wheel. Things are wood and leather;
// what is light is gold and cream, as every keeper's.

// The places of its skills in its data.
const (
	xbowSkewer = 1 + iota
	xbowPin
	xbowBoot
	xbowWindUp
	xbowCupboard
)

const xbowRide = "crossbow_ride" // the effect of Hitch a Ride's flight

var _ = lookAs(weaponLook{
	of:    progress.Crossbow,
	tag:   "Slow & Mighty · Far Away",
	about: "One boot was lost. This is what became of the other.",
	make: func(_ figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.CrossbowItem(upload)}
	},
	skills: map[string]skillLook{
		"skewer":             {shot: "crossbow_skewer"},
		"pin_down":           {shot: "crossbow_pin"},
		"the_other_boot":     {shot: "crossbow_boot", burst: "crossbow_stomp", move: xbowRide, ride: true},
		"big_wind_up":        {shot: "crossbow_windup", burst: "crossbow_click"},
		"everything_at_once": {spot: "crossbow_cupboard"},
	},
	shot:     "crossbow_bolt",
	drawShot: drawXbowShot,
	drawSpot: drawXbowSpot,
	drawLaid: drawXbowLaid,
	hears:    xbowHears,
	show:     xbowShow,
	sounds: weaponSounds{
		onHurt: map[string]bool{"everything_at_once": true},
		spot:   xbowHeard,
		after:  "crossbow.heavy_bolt_reload",
	},
})

// xbowHeard: a pinned shadow tugs for as long as its peg holds, each turn of
// the crank clicks, one note higher, and a bolt's other ground is silent.
func xbowHeard(stem string, s spotLook, m moments) moments {
	switch s.skill {
	case xbowPin:
		m.begins = "" // the shot was heard to land
	case xbowWindUp:
		return moments{begins: stem + "_click"}
	case xbowCupboard:
		m.begins = ""
	default:
		return moments{}
	}
	return m
}

var (
	bootLeather = rl.NewColor(0x8E, 0x54, 0x32, 255)
	bootCuff    = rl.NewColor(0x5E, 0x37, 0x24, 255)
	bootPatch   = rl.NewColor(0xB4, 0x46, 0x3C, 255)
	crateWood   = rl.NewColor(0xA8, 0x74, 0x44, 255)
	crateDark   = rl.NewColor(0x6E, 0x47, 0x2A, 255)
	boltSteel   = rl.NewColor(0xC4, 0xCC, 0xD4, 255)
)

// xbowShove is how far each skill's shot shoves its own keeper back, in
// blocks, by the skill's place: the recoil is the joke. The Big Wind-Up's is
// for each click.
var xbowShove = [...]float64{0: 0.25, xbowSkewer: 0.7, xbowPin: 0.2, xbowBoot: 0.5, xbowWindUp: 0.45, xbowCupboard: 0.9}

const shoveTime = 0.16

// xbowHears feels the recoil of the player's own shots, and makes Skewer
// ready when they pick its bolt up (Back in Stock). It keeps nothing from
// anyone else.
func xbowHears(g *game, e proto.Event) bool {
	switch e := e.(type) {
	case proto.Shot:
		if e.Who == me && e.Family == progress.Crossbow && e.Mix == "" && e.Skill >= 0 && e.Skill < len(xbowShove) {
			blocks := xbowShove[e.Skill]
			if e.Skill == xbowWindUp {
				blocks *= float64(xbowClicks(e.Width, twistID(progress.Crossbow, e.Twist)))
			}
			g.recoil(blocks, math.Atan2(e.Dir[2], e.Dir[0]))
		}
	case proto.Spot:
		if e.Who == me && e.Family == progress.Crossbow && e.Skill == xbowCupboard && !e.Patch {
			g.recoil(xbowShove[xbowCupboard], e.Yaw)
		}
	case proto.LaidGone:
		if l := g.parts.laid[e.ID]; l != nil && e.By != 0 && l.Who == me && l.Type == progress.Crossbow && l.What == proto.LaidPickup {
			g.fight.Refund(xbowSkewer)
		}
	}
	return false
}

// recoil shoves the player's body back from the way a shot went. It is a
// step as a blow's own: it stops at a wall and at a drop.
func (g *game) recoil(blocks, yaw float64) {
	if g.stepping.On() || !g.player.OnGround || g.flying || g.downed() || !(blocks > 0) || !finite(yaw) {
		return
	}
	g.stepping = combat.MoveStep(&combat.Move{Blocks: blocks, Seconds: shoveTime, Back: true}, yaw)
}

// xbowWith gives a skill of the Crossbow, by its place, as a Twist makes it: as
// it is for no Twist.
func xbowWith(place int, twist string) *combat.Skill {
	w := combat.Of(progress.Crossbow)
	var tw progress.Twists
	for at := range w.Twists {
		for i, c := range w.Twists[at] {
			if c.ID == twist && twist != "" {
				tw.Picks[at] = uint8(i + 1)
			}
		}
	}
	return w.Twisted(tw).Pick(place)
}

// xbowClicks gives how many clicks a Big Wind-Up's bolt had, by its width.
func xbowClicks(width float64, twist string) int {
	w, ok := combat.Own[combat.WindUp](xbowWith(xbowWindUp, twist))
	if !ok || !(w.Wider > 0) {
		return 1
	}
	return max(1, min(len(w.Harms), 1+int(math.Round((width-w.Width)/w.Wider))))
}

// toy is a place, a way and a size to build a thing of boxes at.
type toy struct {
	stand
	k float64
}

// box draws a box from corner to corner, in the thing's own measure: along
// its way, to its right and up. Its faces are shaded, so it is a thing and
// not a light.
func (t toy) box(a0, a1, r0, r1, u0, u1 float64, col rl.Color) {
	c := func(a, r, u float64) rl.Vector3 { return t.p(a*t.k, r*t.k, u*t.k) }
	quad(c(a0, r0, u1), c(a1, r0, u1), c(a1, r1, u1), c(a0, r1, u1), col)
	quad(c(a0, r0, u0), c(a1, r0, u0), c(a1, r1, u0), c(a0, r1, u0), shaded(col, 0.6))
	quad(c(a0, r0, u0), c(a1, r0, u0), c(a1, r0, u1), c(a0, r0, u1), shaded(col, 0.86))
	quad(c(a0, r1, u0), c(a1, r1, u0), c(a1, r1, u1), c(a0, r1, u1), shaded(col, 0.8))
	quad(c(a0, r0, u0), c(a0, r1, u0), c(a0, r1, u1), c(a0, r0, u1), shaded(col, 0.72))
	quad(c(a1, r0, u0), c(a1, r1, u0), c(a1, r1, u1), c(a1, r0, u1), shaded(col, 0.9))
}

// boot draws a boot that stands at the toy's place: 1 long, its toe ahead.
// Its sole and its laces are light.
func (t toy) boot() {
	t.box(-0.52, 0.56, -0.24, 0.24, 0, 0.1, friendGold)
	t.box(-0.5, 0.36, -0.2, 0.2, 0.1, 0.46, bootLeather)
	t.box(0.3, 0.54, -0.22, 0.22, 0.1, 0.38, shaded(bootLeather, 0.85))
	t.box(-0.5, -0.02, -0.2, 0.2, 0.46, 1.02, bootLeather)
	t.box(-0.55, 0.03, -0.25, 0.25, 0.98, 1.16, bootCuff)
	t.box(-0.38, -0.14, -0.22, 0.22, 0.56, 0.8, bootPatch) // it was mended once
	for i := range 3 {
		u := 0.52 + 0.15*float64(i)
		t.box(-0.02, 0.04, -0.15, 0.15, u, u+0.06, partCream)
	}
	t.bow(0.1, 0.5)
}

// bow draws a lace tied in a bow, so far ahead and so high.
func (t toy) bow(along, up float64) {
	c := func(r, u float64) rl.Vector3 { return t.p(along*t.k, r*t.k, (up+u)*t.k) }
	thick := float32(0.035 * t.k)
	for _, e := range []float64{-1, 1} {
		beam(c(0, 0), c(0.26*e, 0.14), thick, partCream)
		beam(c(0.26*e, 0.14), c(0.26*e, -0.08), thick, partCream)
		beam(c(0.26*e, -0.08), c(0, 0), thick, partCream)
		beam(c(0, 0), c(0.12*e, -0.24), thick, partCream)
	}
}

// crate draws a crate 1 wide that stands at the toy's place.
func (t toy) crate() {
	t.box(-0.46, 0.46, -0.46, 0.46, 0.02, 0.94, crateWood)
	for _, a := range []float64{-1, 1} {
		for _, r := range []float64{-1, 1} {
			lo, hi := func(e float64) float64 { return min(0.38*e, 0.5*e) }, func(e float64) float64 { return max(0.38*e, 0.5*e) }
			t.box(lo(a), hi(a), lo(r), hi(r), 0, 0.98, crateDark)
		}
		for _, u := range []float64{0, 0.86} {
			t.box(min(0.4*a, 0.49*a), max(0.4*a, 0.49*a), -0.4, 0.4, u, u+0.12, crateDark)
			t.box(-0.4, 0.4, min(0.4*a, 0.49*a), max(0.4*a, 0.49*a), u, u+0.12, crateDark)
		}
	}
}

// toothed draws the Crossbow's mark, a toothed wheel, flat across a way: the
// two directions are its plane.
func toothed(at rl.Vector3, x, y [3]float64, r, spin float64, thick float32, rim, tooth rl.Color) {
	const teeth = 8
	p := func(r, a float64) rl.Vector3 {
		sin, cos := math.Sincos(a)
		return alongV(alongV(at, x, r*cos), y, r*sin)
	}
	for i := range 2 * teeth {
		a, b := spin+math.Pi*float64(i)/teeth, spin+math.Pi*float64(i+1)/teeth
		beam(p(r, a), p(r, b), thick, rim)
		if i%2 == 0 {
			m := (a + b) / 2
			beam(p(r, m), p(r*1.28, m), thick*1.5, tooth)
		}
	}
}

// solidThings draws things, not lights, among the shapes on the ground: what
// they are in front of is hidden.
func solidThings(draw func()) {
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	draw()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
}

// ratchet draws the bar a bolt leaves behind it, with teeth along the top.
func ratchet(tip rl.Vector3, dir [3]float64, long, half float64) {
	if long < 0.3 {
		return
	}
	side := [3]float64{-dir[2], 0, dir[0]}
	at := func(d, r, u float64) rl.Vector3 {
		p := alongV(alongV(tip, dir, -d), side, r)
		p.Y += float32(u)
		return p
	}
	const tooth = 0.55
	low, high := -half*0.35, half*0.35
	for d := 0.0; d < long; d += tooth {
		end := min(long, d+tooth)
		a := uint8(210 * (1 - d/long))
		quad(at(d, 0, low), at(end, 0, low), at(end, 0, high), at(d, 0, high), faint(friendGold, a))
		quad(at(d, -half*0.5, 0), at(end, -half*0.5, 0), at(end, half*0.5, 0), at(d, half*0.5, 0), faint(friendGold, a/2))
		// A tooth leans back, as a ratchet's do.
		quad(at(d, 0, high), at(end, 0, high), at(d+tooth*0.15, 0, high+half*0.75), at(d+tooth*0.1, 0, high+half*0.75), faint(partCream, a))
	}
}

func drawXbowShot(s shotLook) bool {
	if s.stopped >= 0 {
		return true
	}
	at, half := v3(s.at), s.width/2
	f := toy{bearing(s.at, math.Atan2(s.dir[2], s.dir[0])), 1}
	switch s.skill {
	case xbowBoot:
		size := 2.0
		ratchet(alongV(at, s.dir, -0.9), s.dir, min(2.5, s.gone), 0.6)
		b := toy{stand{[3]float64{s.at[0], s.at[1] - 0.95, s.at[2]}, f.sin, f.cos}, size}
		b.boot()
		if s.mix == "rocket_boot" {
			// Fire at its heel, gold as the keepers' is.
			for i := range 7 {
				p := alongV(at, s.dir, -1.2-0.42*float64(i))
				p.Y -= 0.4
				rl.DrawSphereEx(p, float32(0.5-0.055*float64(i)), 6, 8, faint([]rl.Color{partCream, friendGold}[min(1, i)], uint8(225-26*i)))
			}
		}
		return true
	case xbowWindUp:
		if s.look == "jack_in_the_box" {
			ratchet(at, s.dir, min(2, s.gone), 0.4)
			toy{stand{[3]float64{s.at[0], s.at[1] - 0.5, s.at[2]}, f.sin, f.cos}, 1}.crate()
			return true
		}
		// One wheel for each click it had, turning round the bolt.
		long := 1.2 + half
		drawBolt(at, s.dir, long, 0.09+0.05*half, 0.34*s.width*0.6)
		ratchet(alongV(at, s.dir, -long*0.5), s.dir, min(3+2*half, s.gone), half)
		side := [3]float64{-s.dir[2], 0, s.dir[0]}
		for i := range xbowClicks(s.width, s.look) {
			toothed(alongV(at, s.dir, -0.25-0.45*float64(i)), side, [3]float64{0, 1, 0}, half*(0.85-0.1*float64(i)), s.gone*(1-2*float64(i%2)), 0.05, friendGold, partCream)
		}
	case xbowSkewer:
		drawBolt(at, s.dir, 2.4, 0.11, 0.32)
		ratchet(alongV(at, s.dir, -1.2), s.dir, min(5, s.gone), half*0.8)
		if s.look == "washing_line" {
			// The lace runs out behind it to where it was fired.
			beam(alongV(at, s.dir, -2.4), alongV(at, s.dir, -max(2.4, s.gone)), 0.035, partCream)
		}
	case xbowPin:
		drawBolt(at, s.dir, 1.2, 0.07, 0.2)
		ratchet(alongV(at, s.dir, -0.6), s.dir, min(1.6, s.gone), 0.26)
		f.k = 0.8
		f.at[0] -= s.dir[0] * 1.1
		f.at[1] -= s.dir[1] * 1.1
		f.at[2] -= s.dir[2] * 1.1
		f.bow(0, 0) // a lace with its loops
	default:
		drawBolt(at, s.dir, 1.3, 0.085, 0.22)
		ratchet(alongV(at, s.dir, -0.7), s.dir, min(2.2, s.gone), 0.34)
	}
	return true
}

// drawBolt draws a bolt: a thick shaft, a broad steel head and two flights.
func drawBolt(tip rl.Vector3, dir [3]float64, long, thick, head float64) {
	neck := alongV(tip, dir, -head*1.8)
	beam(alongV(tip, dir, -long), neck, float32(thick), arrowWood)
	rl.DrawCylinderEx(neck, tip, float32(head), 0.01, 4, boltSteel)
	rl.DrawCylinderEx(alongV(neck, dir, -0.12), neck, float32(thick*1.7), float32(thick*1.7), 6, friendGold)
	back := alongV(tip, dir, -long)
	for _, d := range [][3]float64{{-dir[2], 0, dir[0]}, {0, 1, 0}} {
		for _, e := range []float64{-1, 1} {
			quad(back, alongV(back, dir, long*0.3), alongV(alongV(back, dir, long*0.18), d, head*1.1*e), alongV(alongV(back, dir, -0.08), d, head*1.1*e), partCream)
		}
	}
}

func drawXbowSpot(s spotLook) bool {
	if s.aimed || s.mix != "" {
		return false
	}
	if s.ability == xbowRide {
		solidThings(func() {
			at := s.at
			at[1] -= 0.95
			toy{bearing(at, s.yaw), 2.1}.boot()
		})
		return true
	}
	switch s.skill {
	case xbowSkewer:
		if s.length > 0 && s.patch {
			drawWashing(s)
			return true
		}
	case xbowPin:
		if s.patch {
			drawPegged(s)
			if s.look == "lost_property" {
				drawLostCrate(s)
			}
			return true
		}
	case xbowBoot:
		if s.patch {
			solidThings(func() {
				at := s.at
				if !s.still {
					at[1] += 2.2 * max(0, s.age/0.35-0.3) // stomp, and up again
				}
				toy{bearing(at, s.yaw), 1.7}.boot()
			})
		}
	case xbowWindUp:
		if !s.patch {
			return false
		}
		if s.look == "jack_in_the_box" {
			drawJack(s)
			return false
		}
		drawCrank(s)
		return true
	case xbowCupboard:
		if s.patch {
			drawLostBoots(s)
		} else if s.arc > 0 {
			drawCupboard(s)
		}
	}
	return false
}

// lineHigh is how high a washing line hangs, in blocks.
const lineHigh = 2.1

// drawWashing is a Washing Line: a lace pulled tight between two posts, with
// pegs on it, and the wash still swings.
func drawWashing(s spotLook) {
	f := bearing(s.at, s.yaw)
	swing := 0.0
	if !s.still {
		swing = 0.3 * math.Exp(-2.5*s.age) * math.Sin(22*s.age)
	}
	n := max(4, int(s.length/1.2))
	at := func(i int) rl.Vector3 {
		u := float64(i) / float64(n)
		return f.p(s.length*u, 0, lineHigh-(0.25+swing)*math.Sin(math.Pi*u))
	}
	quad(f.p(0, -0.12, spotLift), f.p(s.length, -0.12, spotLift), f.p(s.length, 0.12, spotLift), f.p(0, 0.12, spotLift), faint(friendGold, 150))
	solidThings(func() {
		for i := range n {
			beam(at(i), at(i+1), 0.06, partCream)
			if i > 0 {
				p := at(i)
				rl.DrawCubeV(rl.NewVector3(p.X, p.Y-0.08, p.Z), rl.NewVector3(0.14, 0.4, 0.14), friendGold) // a peg
			}
		}
		for _, d := range []float64{0, s.length} {
			t := toy{stand{[3]float64{s.at[0] + d*f.cos, s.at[1], s.at[2] + d*f.sin}, f.sin, f.cos}, 1}
			t.box(-0.09, 0.09, -0.09, 0.09, 0, lineHigh+0.3, crateWood)
			t.box(-0.13, 0.13, -0.13, 0.13, lineHigh+0.1, lineHigh+0.25, friendGold)
		}
	})
}

// drawPegged is a shadow pegged to the floor: a square of lace with a cream
// post at each corner.
func drawPegged(s spotLook) {
	r := s.radius * 1.05
	f := bearing(s.at, math.Pi/4)
	corner := func(i int, up float64) rl.Vector3 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 2)
		return f.p(r*1.3*cos, r*1.3*sin, up)
	}
	quad(corner(0, spotLift), corner(1, spotLift), corner(2, spotLift), corner(3, spotLift), faint(friendGold, 60))
	solidThings(func() {
		for i := range 4 {
			beam(corner(i, spotLift+0.05), corner(i+1, spotLift+0.05), 0.09, friendGold)
			rl.DrawCubeV(standsLow(corner(i, 0.2)), rl.NewVector3(0.4, 0.4, 0.4), partCream)
		}
	})
}

// crateFalls gives how long Lost Property's crate falls, in seconds.
func crateFalls() float64 {
	l, _ := combat.Own[combat.LostProperty](xbowWith(xbowPin, "lost_property"))
	return max(0.05, l.After)
}

// drawLostCrate is Lost Property: a crate that drops over the enemy, and two
// eyes that look out of it.
func drawLostCrate(s spotLook) {
	up := 0.0
	if falls := crateFalls(); !s.still && s.age < falls {
		up = 5 * (1 - (s.age/falls)*(s.age/falls))
	}
	size := max(1.7, 2.1*s.radius)
	at := s.at
	at[1] += up
	solidThings(func() {
		for _, yaw := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
			t := toy{bearing(at, yaw), size}
			if yaw == 0 {
				t.crate()
			}
			if up > 0 {
				continue
			}
			// It blinks now and then. On each side, so that everyone sees them.
			t.box(0.46, 0.475, -0.3, 0.3, 0.46, 0.72, rl.NewColor(0x2A, 0x1C, 0x14, 255))
			if s.still || math.Mod(s.age, 1.1) > 0.12 {
				t.box(0.475, 0.49, -0.21, -0.07, 0.52, 0.66, partCream)
				t.box(0.475, 0.49, 0.07, 0.21, 0.52, 0.66, partCream)
			}
		}
	})
}

// drawCrank is one click of the Big Wind-Up: a toothed wheel round the
// keeper's feet, one turn wider for each click, with a light for each.
func drawCrank(s spotLook) {
	k := combat.Of(progress.Crossbow).Pick(xbowWindUp)
	clicks := 1
	if k != nil && k.Held != nil && k.Held.Grow > 0 {
		clicks = 1 + int(math.Round((s.radius-k.Around)/k.Held.Grow))
	}
	at := v3(s.at)
	at.Y += spotLift + 0.03
	spin := 0.0
	if !s.still {
		spin = math.Pi / 8 * easeOut(s.age/0.12) // it jumps one tooth
	}
	fade := uint8(255 * (1 - 0.5*s.share(0.3)))
	toothed(at, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, s.radius*0.8, spin, 0.07, faint(friendGold, fade), faint(partCream, fade))
	for i := range max(1, min(6, clicks)) {
		a := float64(i)*math.Pi/8 - math.Pi/2
		sin, cos := math.Sincos(a)
		rl.DrawSphereEx(rl.NewVector3(at.X+float32(s.radius*0.5*cos), at.Y+0.12, at.Z+float32(s.radius*0.5*sin)), 0.16, 6, 8, partCream)
	}
}

// drawSpring draws a zigzag of a spring between two heights.
func drawSpring(f stand, from, to, half float64) {
	const n = 6
	for i := range n {
		e := float64(1 - 2*(i%2))
		a, b := from+(to-from)*float64(i)/n, from+(to-from)*float64(i+1)/n
		beam(f.p(0, half*e, a), f.p(0, -half*e, b), 0.06, boltSteel)
	}
}

// drawJack is a Jack-in-the-Box going off: a boot on a spring.
func drawJack(s spotLook) {
	u := s.share(0.6)
	high := 0.4 + 2.4*math.Sin(math.Pi*min(1, 0.15+0.8*u))
	f := bearing(s.at, s.yaw)
	solidThings(func() {
		drawSpring(f, 0.2, high, 0.35)
		t := toy{f, 1.1}
		t.box(-0.5, 0.5, -0.5, 0.5, 0, 0.3, crateWood)
		b := toy{f, 1.5}
		b.at[1] += high
		b.boot()
	})
}

// drawLostBoots ends the mastery: two giant boots come down, and stand there
// together at last with their laces tied in a bow.
func drawLostBoots(s spotLook) {
	const falls, high, size = 0.7, 14.0, 4.2 // the server shows them that long before they land
	up := 0.0
	if u := s.age / falls; u < 1 && !s.still {
		up = high * (1 - u*u)
	}
	f := bearing(s.at, s.yaw+math.Pi/2) // beside each other as their keeper sees them
	solidThings(func() {
		for _, e := range []float64{-1, 1} {
			at := s.at
			at[0] += 1.35 * e * f.cos
			at[2] += 1.35 * e * f.sin
			at[1] += up
			toy{bearing(at, s.yaw+math.Pi), size}.boot()
		}
	})
	if up > 0 {
		return
	}
	// The bow between them, and a ring of dust that runs out.
	b := toy{bearing(s.at, s.yaw+math.Pi), size * 1.3}
	solidThings(func() { b.bow(0.38, 0.42) })
	out := s.radius
	if !s.still {
		out *= 0.4 + 0.6*easeOut((s.age-falls)/0.4)
	}
	ground := v3(s.at)
	ground.Y += spotLift + 0.05
	toothed(ground, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, out/1.28, 0, 0.1, friendGold, partCream)
}

// cupboardThings is how many things fall from the cupboard: one for each of
// the skill's hits.
const cupboardThings = 11

// drawCupboard is Everything at Once: spoons, buckets, cushions and one boot
// rain down on the sector. Spoons fall fast, buckets heavy, cushions late
// and soft.
func drawCupboard(s spotLook) {
	part := func(v float64) float64 { return v - math.Floor(v) }
	solidThings(func() {
		for i := range cupboardThings {
			kind := i % 3 // a spoon, a bucket, a cushion
			lands := s.life * float64(i+1) / cupboardThings
			falls := []float64{0.28, 0.42, 0.75}[kind]
			age := s.age
			if s.still {
				age = lands
			}
			since := age - lands // below 0 while it falls
			if since < -falls || since > 0.7 {
				continue
			}
			r := s.radius * (0.25 + 0.68*part(0.618*float64(i)+0.3))
			a := s.yaw + s.arc*0.85*(2*part(0.382*float64(i)+0.11)-1)
			sin, cos := math.Sincos(a)
			at := [3]float64{s.at[0] + r*cos, s.at[1], s.at[2] + r*sin}
			if since < 0 {
				u := 1 + since/falls
				at[1] += 7 * (1 - u*u)
			} else {
				at[1] += []float64{0.5, 0.15, 0.3}[kind] * math.Abs(math.Sin(since*9)) * math.Exp(-4*since) // it bounces
			}
			t := toy{bearing(at, a+float64(i)), 1}
			switch {
			case i == cupboardThings-1:
				t.k = 1.5
				t.boot()
			case kind == 0:
				beam(t.p(0, 0, 0.45), t.p(0, 0.12, 1.5), 0.07, friendGold)
				paleBall(t.p(0, 0, 0.28), 0.26, partCream, toneBetween(partCream, friendGold, 0.35))
			case kind == 1:
				rl.DrawCylinderEx(t.p(0, 0, 0), t.p(0, 0, 0.8), 0.34, 0.48, 10, boltSteel)
				rl.DrawCylinderEx(t.p(0, 0, 0.72), t.p(0, 0, 0.84), 0.52, 0.52, 10, friendGold)
				beam(t.p(0, -0.48, 0.8), t.p(0, 0, 1.25), 0.035, crateDark)
				beam(t.p(0, 0, 1.25), t.p(0, 0.48, 0.8), 0.035, crateDark)
			default:
				t.box(-0.5, 0.5, -0.5, 0.5, 0.05, 0.4, partCream)
				t.box(-0.56, 0.56, -0.56, 0.56, 0.18, 0.27, friendGold)
			}
		}
	})
}

// drawXbowLaid draws Back in Stock's bolt, standing in the ground in a ring
// of light, and the Jack-in-the-Box that waits.
func drawXbowLaid(l laidLook, now float64) bool {
	switch l.what {
	case proto.LaidPickup:
		bob := 0.0
		if now != 0 {
			bob = 0.06 * math.Sin(now*4)
		}
		at := l.at
		at[1] += 0.05 + bob
		tip := v3(at)
		drawBolt(tip, [3]float64{0, -1, 0}, 2.1, 0.11, 0.32)
		ring := v3(l.at)
		ring.Y += spotLift
		toothed(ring, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, 0.75, now, 0.06, friendGold, partCream)
		top := rl.NewVector3(tip.X, tip.Y+2.5, tip.Z)
		for i := range 4 { // a star that says: pick me up
			sin, cos := math.Sincos(float64(i)*math.Pi/4 + now)
			beam(rl.NewVector3(top.X-float32(0.3*cos), top.Y-float32(0.3*sin), top.Z), rl.NewVector3(top.X+float32(0.3*cos), top.Y+float32(0.3*sin), top.Z), 0.045, partCream)
		}
		return true
	case proto.LaidTrap:
		at := l.at
		if now != 0 && math.Mod(now, 1.4) < 0.3 {
			at[1] += 0.08 * math.Abs(math.Sin(now*22)) // it cannot wait
		}
		t := toy{bearing(at, l.yaw), 1.1}
		t.crate()
		side := [3]float64{-t.sin, 0, t.cos}
		toothed(t.p(-0.56, 0, 0.55), side, [3]float64{0, 1, 0}, 0.24, now*2, 0.045, friendGold, partCream)
		toothed(t.p(0.56, 0, 0.55), side, [3]float64{0, 1, 0}, 0.24, now*2, 0.045, friendGold, partCream)
		t.bow(0, 1.1)
		return true
	}
	return false
}

// xbowShow stages the Big Wind-Up for a picture: let go after three clicks.
// The other skills' data shows them well.
func xbowShow(g *game, s *combat.Skill, place int) bool {
	w, ok := combat.Own[combat.WindUp](s)
	if !ok {
		return false
	}
	now := g.sclock.server(g.now())
	g.showClip(s, place, s.Act.HitTime()+s.Held.Most+0.12)
	fxHold = false
	const ago = 0.13
	k := w.Shoots(s, len(w.Harms))
	yaw := g.turned
	sin, cos := math.Sincos(yaw)
	at := g.player.Pos
	g.learnSpot(proto.Spot{ID: 1<<30 + 20, Who: me, Family: progress.Crossbow, Skill: place, At: at, Radius: s.Grown(len(w.Harms) - 1).Around, From: now - ago, Until: now + 0.4, Patch: true})
	at[0], at[1], at[2] = at[0]+cos, at[1]+1.4, at[2]+sin
	g.learnShot(proto.Shot{ID: 1<<30 + 21, Who: me, Family: progress.Crossbow, Skill: place, From: at, Dir: [3]float64{cos, 0, sin}, Speed: k.Shot.Speed, Range: k.Shot.Range, Width: k.Shot.Width, At: now - ago})
	g.warmAbilities(0.4)
	return true
}
