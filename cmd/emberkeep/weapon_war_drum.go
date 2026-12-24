package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The War Drum (docs/storyboards/war-drum.md). The drum is square, so every
// beat goes out as a square with its corners cut: gold outside, cream
// inside. No other weapon has squares. A thin one closes in on the drummer's
// feet, and as it meets them a Boom is bigger.
var _ = lookAs(weaponLook{
	of:    progress.WarDrum,
	tag:   "Drum & March · With Friends",
	about: "A square drum. Boom! Everyone wants to march along.",
	make: func(n figure.Grown, upload bool) weaponMade {
		o := figure.WarDrum(n, upload)
		return weaponMade{main: o.Main, worn: o}
	},
	holds: func(m weaponMade, act *pose.Action, since float64) weaponMade {
		if act != nil && act.Name == "war-drum-drum-roll" && since >= 0.1 {
			if drumBeater == nil {
				drumBeater = figure.NewProp(figure.BeaterProp, withGPU)
			}
			m.prop = drumBeater
		}
		return m
	},
	skills: map[string]skillLook{
		"march":        {spot: "drum_march"},
		"back_off":     {around: "drum_bang", rounds: true},
		"drum_roll":    {burst: "drum_roll"},
		"stomp":        {around: "drum_stomp", burst: "drum_stomp", rounds: true},
		"grand_parade": {burst: "drum_paper"},
	},
	drawSpot: drawDrumSpot,
	hears:    drumHears,
	moves:    drumJump,
	show:     showDrum,
	sounds:   weaponSounds{spot: drumHeard},
})

// drumHeard: a Boom is heard whether it hits anybody or not, and bigger on the
// beat; a beat of a Drum Roll on each whom it hurries; and what the Twists of
// March leave on the ground is silent.
func drumHeard(stem string, s spotLook, m moments) moments {
	switch s.skill {
	case 0:
		switch w := combat.Of(progress.WarDrum).Basic.Fan; {
		case !(s.arc > 0):
			return moments{} // the square that shows the beat
		case w != nil && s.radius > w.Reach+0.1:
			return moments{begins: stem + "_beat_hit"}
		}
		return moments{begins: stem + "_hit"}
	case drumMarch:
		if sp := combat.Of(progress.WarDrum).Pick(drumMarch).Spot; s.radius < sp.Radius-0.01 {
			return moments{}
		}
	case drumRoll:
		if s.radius <= combat.DrumMark {
			return moments{begins: stem + "_hit"}
		}
		return moments{}
	}
	return m
}

var drumBeater *figure.Prop

// The skills by their places.
const (
	drumMarch = 1 + iota
	drumBackOff
	drumRoll
	drumStomp
	drumParade
)

var (
	drumSkin  = rl.NewColor(0x8F, 0x46, 0x31, 255)
	drumEarth = rl.NewColor(0x6B, 0x44, 0x2C, 255)
	drumGrass = rl.NewColor(0x55, 0x93, 0x3C, 255)
)

// drumHears takes a beat of a drum roll off the waits of the player it is on.
func drumHears(g *game, e proto.Event) bool {
	if e, ok := e.(proto.Spot); ok && e.Family == progress.WarDrum && e.Skill == drumRoll && e.Follow == me && e.Radius == combat.DrumMark {
		g.fight.Hurry(combat.DrumGives(e.Twist/16, e.Twist%16))
	}
	return false
}

// drumJump makes a jump from Bouncy Ground a high one.
func drumJump(g *game, in physics.Input) physics.Input {
	if !in.Jump || !g.player.OnGround {
		return in
	}
	now := g.sclock.server(g.now())
	for _, s := range g.spots {
		area := combat.Area{Form: combat.Circle, At: s.At, Radius: s.Radius}
		if s.Family != progress.WarDrum || s.Skill != drumStomp || now < s.From || now > s.Until || spotTwist(s) != "bouncy_ground" ||
			!footing.Inside(g.valley, area, g.player.Pos, physics.HalfWidth) {
			continue
		}
		k := combat.Of(progress.WarDrum).Twisted(progress.Twists{Picks: [progress.Perks]uint8{3: 2}}).Pick(drumStomp)
		if o, ok := combat.Own[combat.SoftGround](k); ok {
			in.Hop, in.Jump = o.Jump, false
		}
	}
	return in
}

// drumFrame is a place with three ways from it: right and up in the plane of
// a square, and out of it.
type drumFrame struct{ at, x, y, z [3]float64 }

func (f drumFrame) p(x, y, z float64) rl.Vector3 {
	o := f.at
	for i := range o {
		o[i] += f.x[i]*x + f.y[i]*y + f.z[i]*z
	}
	return v3(o)
}

// drumLying is a square that lies on the ground, and drumStanding one that stands
// across a way.
func drumLying(at [3]float64) drumFrame {
	return drumFrame{up(at, spotLift+0.02), [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, [3]float64{0, 1, 0}}
}

func drumStanding(at [3]float64, yaw float64) drumFrame {
	sin, cos := math.Sincos(yaw)
	return drumFrame{at, [3]float64{-sin, 0, cos}, [3]float64{0, 1, 0}, [3]float64{cos, 0, sin}}
}

// drumCut is where a square's corners are cut, for a half side of 1: so
// little that it still reads as a square, as the words call it.
const drumCut = 0.85

// drumCorners are a square's corners, cut, for a half side of 1.
var drumCorners = [8][2]float64{{1, -drumCut}, {1, drumCut}, {drumCut, 1}, {-drumCut, 1}, {-1, drumCut}, {-1, -drumCut}, {-drumCut, -1}, {drumCut, -1}}

// drumLoop draws a square of light: its half side r, its line w wide, half
// of it gold and the inner half cream, and deep out of its plane.
func drumLoop(f drumFrame, r, w, deep float64, a uint8) {
	if r <= w {
		return
	}
	gold, cream, side := faint(friendGold, a), faint(partCream, a), faint(shaded(friendGold, 1.08), a)
	at := func(i int, r, z float64) rl.Vector3 {
		c := drumCorners[i%8]
		return f.p(c[0]*r, c[1]*r, z)
	}
	for i := range 8 {
		quad(at(i, r-w*0.45, deep), at(i+1, r-w*0.45, deep), at(i+1, r, deep), at(i, r, deep), gold)
		quad(at(i, r-w, deep), at(i+1, r-w, deep), at(i+1, r-w*0.45, deep), at(i, r-w*0.45, deep), cream)
		if deep > 0.02 {
			quad(at(i, r, 0), at(i+1, r, 0), at(i+1, r, deep), at(i, r, deep), side)
			quad(at(i, r-w, 0), at(i+1, r-w, 0), at(i+1, r-w, deep), at(i, r-w, deep), cream)
		}
	}
}

// drumGround draws the edge of the ground a skill covers, thin and gold.
func drumGround(s spotLook, strong float64) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, uint8(26*strong)))
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(friendGold, uint8(230*strong)))
}

// drawDrumSpot draws what the drum puts down.
func drawDrumSpot(s spotLook) bool {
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
	case 0:
		if s.arc > 0 {
			drawDrumBoom(s, u)
		} else {
			drawDrumBeat(s)
		}
	case drumMarch:
		switch {
		case !s.patch:
			drawDrumMarch(s, t)
		case s.look == "lay_a_trail":
			drawDrumPrint(up(s.at, 0), s.yaw, 0.62, 0.45, uint8(255*min(1, 1.5*(s.life-s.age))))
		default:
			drawDrumBoot(s)
		}
	case drumBackOff:
		if s.length > 0 {
			drawDrumWay(s)
		} else {
			drawDrumWall(s, u)
		}
	case drumRoll:
		switch {
		case s.radius <= combat.DrumMark:
			drawDrumClock(s, u)
		case s.life > 1:
			drawDrumOfLight(s, t)
		default:
			drawDrumRoll(s, u)
		}
	case drumStomp:
		if s.life > 1 {
			drawDrumBouncy(s, t)
		} else {
			drawDrumStomp(s, u)
		}
	case drumParade:
		if s.length <= 0 {
			return false
		}
		drawDrumParade(s)
	default:
		return false
	}
	return true
}

// drawDrumBeat draws the beat at a drummer's feet, for a game with no sound: a
// square that closes in and meets the feet on the fourth beat, and one stud
// more lit on its front side with each. With reduced motion it goes in by
// steps.
func drawDrumBeat(s spotLook) {
	const feet = 0.62
	beat := int(s.age / combat.DrumBeat)
	k := min(1, s.age/combat.DrumBig)
	if s.still {
		k = min(1, float64(beat)/3)
	}
	r := s.radius + (feet-s.radius)*k
	f := drumLying(s.at)
	if s.age < combat.DrumBig {
		drumLoop(f, r, 0.1, 0.01, uint8(90+110*k))
	} else {
		over := (s.age - combat.DrumBig) / combat.DrumBeat
		drumLoop(f, feet+0.06, 0.2, 0.05, uint8(255*(1-over)))
		if !s.still {
			drumLoop(f, feet+0.9*over, 0.08, 0.01, uint8(160*(1-over)))
		}
	}
	// The studs, one on each corner of the square: they light one by one.
	for i := range 4 {
		c := [2]float64{float64(1 - 2*(i&1)), float64(1 - (i & 2))}
		at := f.p(c[0]*r*0.8, c[1]*r*0.8, 0.06)
		col, size := faint(shaded(friendGold, 0.55), 170), float32(0.1)
		if i <= beat {
			col, size = partCream, 0.17
		}
		rl.DrawCube(standsLow(at), size, 0.07, size, col)
	}
}

// drawDrumBoom draws the basic attack: squares that fly ahead and grow. A big one
// has three, thicker, and its ground is lit.
func drawDrumBoom(s spotLook, u float64) {
	big := s.radius > combat.Of(progress.WarDrum).Basic.Fan.Reach+0.1
	n, wide, w := 2, 0.75, 0.1
	if big {
		n, wide, w = 3, 1.2, 0.2
		const parts = 12
		for i := range parts {
			a := s.yaw - s.arc/2 + s.arc*float64(i)/parts
			drawBand(v3(up(s.at, spotLift)), 0.4, float32(s.radius), a, a+s.arc/parts, faint(friendGold, uint8(70*(1-u))))
		}
	}
	sin, cos := math.Sincos(s.yaw)
	for i := range n {
		k := min(1, 0.25+u*0.9) - 0.2*float64(i)
		if s.still {
			k = 0.9 - 0.25*float64(i)
		}
		if k <= 0.05 {
			continue
		}
		d := k * s.radius
		r := wide * (0.45 + 0.75*k)
		at := [3]float64{s.at[0] + cos*d, s.at[1] + 0.25 + max(1.1, r), s.at[2] + sin*d}
		solidly(func() {
			drumLoop(drumStanding(at, s.yaw), r, w, 0.08, uint8(255*(1-0.75*u*u)*(1-0.2*float64(i))))
		})
	}
}

// drawDrumMarch draws the march: the ground it covers, a square that leaves the
// feet with each beat, one that stands, and footprints that march round.
func drawDrumMarch(s spotLook, t float64) {
	strong := min(1, 4*s.age, 2*(s.life-s.age))
	drumGround(s, max(0.05, strong))
	f := drumLying(s.at)
	for i := range 2 {
		k := math.Mod(t/combat.DrumBeat/2+0.5*float64(i), 1)
		if s.still {
			k = 0.35 + 0.35*float64(i)
		}
		drumLoop(f, 0.7+(s.radius*0.78-0.7)*k, 0.17, 0.05+0.35*math.Sin(math.Pi*k), uint8(255*strong*(1-0.7*k)))
	}
	// Everyone's feet go down on the beat.
	step := int(t / combat.DrumBeat)
	for i := range 6 {
		a := math.Pi/3*float64(i) + 0.22*float64(step)
		at := round(s.at, a, s.radius*0.84)
		glow := 0.9
		if (i+step)%2 == 0 {
			glow = 0.45
		}
		drawDrumPrint(at, a+math.Pi/2, 0.34, 0.26, uint8(255*strong*glow))
	}
}

// drawDrumPrint draws a pair of boots' prints that go a way: a sole and a
// heel each, gold with a cream middle.
func drawDrumPrint(at [3]float64, yaw, long, apart float64, a uint8) {
	f := drumStanding(up(at, spotLift+0.015), yaw)
	flat := func(x0, x1, z0, z1, y float64, c rl.Color) {
		quad(f.p(x0, y, z0), f.p(x1, y, z0), f.p(x1, y, z1), f.p(x0, y, z1), faint(c, a))
	}
	for i, x := range []float64{-apart, apart} {
		ahead := long * (0.5 - float64(i))
		w := long * 0.36
		flat(x-w, x+w, ahead-0.1*long, ahead+0.75*long, 0, friendGold)
		flat(x-w*0.6, x+w*0.6, ahead+0.03*long, ahead+0.62*long, 0.01, partCream)
		flat(x-w*0.85, x+w*0.85, ahead-0.65*long, ahead-0.22*long, 0, friendGold)
	}
}

// drawDrumBoot draws a boot of light as it comes down on the ground it will
// stamp, and the print it leaves.
func drawDrumBoot(s spotLook) {
	falls := s.life - aroundFlash // the server shows it for as long after the stamp
	if s.age > falls {
		k := (s.age - falls) / aroundFlash
		drumLoop(drumLying(s.at), s.radius*(0.5+0.5*k), 0.2, 0.05, uint8(255*(1-k)))
		drawDrumPrint(s.at, 0, 1.5, 0, uint8(255*(1-k)))
		return
	}
	drumGround(s, 1)
	k := 0.0
	if falls > 0 {
		k = s.age / falls
	}
	high := 4.5 * (1 - k*k)
	if s.still {
		high = 1.5
	}
	f := drumStanding(up(s.at, spotLift+high), 0)
	solidly(func() {
		drumBox(f, -0.62, 0, -1, 0.62, 0.25, 1.35, friendGold, 255)
		drumBox(f, -0.55, 0.25, -0.95, 0.55, 0.95, 1.25, partCream, 255)
		drumBox(f, -0.55, 0.95, -0.95, 0.55, 2.5, 0.35, partCream, 255)
		drumBox(f, -0.68, 2.5, -1.08, 0.68, 2.95, 0.48, friendGold, 255)
		for i := range 3 {
			y := 1.2 + 0.42*float64(i)
			drumBox(f, -0.3, y, 0.35, 0.3, y+0.16, 0.42, friendGold, 255)
		}
	})
}

// drumBox draws a box in a frame: x across, y up and z ahead. Its sides are
// a little darker than its top.
func drumBox(f drumFrame, x0, y0, z0, x1, y1, z1 float64, c rl.Color, a uint8) {
	face := func(share float64, p [4][3]float64) {
		quad(f.p(p[0][0], p[0][1], p[0][2]), f.p(p[1][0], p[1][1], p[1][2]), f.p(p[2][0], p[2][1], p[2][2]), f.p(p[3][0], p[3][1], p[3][2]), faint(shaded(c, share), a))
	}
	face(1, [4][3]float64{{x0, y1, z0}, {x1, y1, z0}, {x1, y1, z1}, {x0, y1, z1}})
	face(0.6, [4][3]float64{{x0, y0, z0}, {x1, y0, z0}, {x1, y0, z1}, {x0, y0, z1}})
	face(0.93, [4][3]float64{{x0, y0, z1}, {x1, y0, z1}, {x1, y1, z1}, {x0, y1, z1}})
	face(0.75, [4][3]float64{{x0, y0, z0}, {x1, y0, z0}, {x1, y1, z0}, {x0, y1, z0}})
	face(0.84, [4][3]float64{{x0, y0, z0}, {x0, y0, z1}, {x0, y1, z1}, {x0, y1, z0}})
	face(0.84, [4][3]float64{{x1, y0, z0}, {x1, y0, z1}, {x1, y1, z1}, {x1, y1, z0}})
}

// drawDrumWall draws a square wall that rushes out.
func drawDrumWall(s spotLook, u float64) {
	drumGround(s, 1-0.6*u)
	k := math.Sqrt(u)
	if s.still {
		k = 0.9
	}
	high := 1.25 * (1 - 0.7*u)
	if s.look == "i_said_back_off" {
		high *= 1.35
	}
	f := drumLying(s.at)
	solid := uint8(235 * (1 - 0.6*u))
	solidly(func() { drumLoop(f, 0.7+(s.radius*0.95-0.7)*k, 0.3, high, solid) })
	drumLoop(f, 0.5+(s.radius*0.6-0.5)*k, 0.14, 0.04, uint8(200*(1-u)))
}

// drawDrumWay draws the way that opens: two rows of standing squares that
// slide apart behind the wave's front.
func drawDrumWay(s spotLook) {
	drumStrip(s)
	_, front := waveFront(s)
	sin, cos := math.Sincos(s.yaw)
	const n = 5
	for i := range n {
		d := s.length * (float64(i) + 0.6) / n
		if d > front {
			continue
		}
		open := min(1, 0.35+(front-d)/2.5) * s.width / 2
		for _, side := range []float64{-1, 1} {
			at := [3]float64{s.at[0] + cos*d - sin*open*side, s.at[1] + 1.15, s.at[2] + sin*d + cos*open*side}
			solidly(func() { drumLoop(drumStanding(at, s.yaw+side*(math.Pi/2-0.5)), 1, 0.17, 0.1, 255) })
		}
	}
}

// drumStrip draws the edge of the ground a parade goes over.
func drumStrip(s spotLook) {
	f := drumStanding(up(s.at, spotLift), s.yaw)
	h, l, w := s.width/2, s.length, 0.06
	quad(f.p(-h, 0, 0), f.p(h, 0, 0), f.p(h, 0, l), f.p(-h, 0, l), faint(friendGold, 26))
	for _, q := range [][4]float64{{-h, -h + w, 0, l}, {h - w, h, 0, l}, {-h, h, 0, w}, {-h, h, l - w, l}} {
		quad(f.p(q[0], 0.01, q[2]), f.p(q[1], 0.01, q[2]), f.p(q[1], 0.01, q[3]), f.p(q[0], 0.01, q[3]), faint(friendGold, 230))
	}
}

// drawDrumRoll draws one beat of a drum roll: many thin squares that shiver.
func drawDrumRoll(s spotLook, u float64) {
	drumGround(s, 1)
	f := drumLying(s.at)
	n := int(math.Round(s.radius * 1.1))
	for i := range n {
		r := (float64(i) + 1.2) / float64(n+1) * s.radius
		if !s.still {
			r += 0.09 * math.Sin(40*s.age+2.4*float64(i))
		}
		drumLoop(f, r, 0.1, 0.03, uint8(230-90*u))
	}
}

// drawDrumClock draws a small square clock over a keeper whose waits a drum roll
// hurries: a quarter more of it is lit with each part of the beat.
func drawDrumClock(s spotLook, u float64) {
	at := up(s.at, overHead+0.25)
	lit := int(8*u) + 1
	if s.still {
		lit = 8
	}
	for side := range 2 { // seen from every side
		f := drumStanding(at, math.Pi/2*float64(side))
		for i := range 8 {
			a, b := drumCorners[(i+1)%8], drumCorners[(i+2)%8]
			col := faint(shaded(friendGold, 0.4), 150)
			if i < lit {
				col = friendGold
			}
			const r, in = 0.34, 0.24
			quad(f.p(a[0]*in, a[1]*in, 0), f.p(b[0]*in, b[1]*in, 0), f.p(b[0]*r, b[1]*r, 0), f.p(a[0]*r, a[1]*r, 0), col)
		}
		quad(f.p(-0.03, 0, 0), f.p(0.03, 0, 0), f.p(0.03, 0.2, 0), f.p(-0.03, 0.2, 0), partCream) // its hand
	}
}

// drawDrumOfLight draws Everybody Drum's: a drum of light that beats by itself
// over a keeper, and the ground it helps on.
func drawDrumOfLight(s spotLook, t float64) {
	drumGround(s, min(1, 2*(s.life-s.age)))
	beat := math.Mod(t, combat.DrumBeat) / combat.DrumBeat
	drumLoop(drumLying(s.at), 0.5+(s.radius*0.75-0.5)*beat, 0.13, 0.03, uint8(255*(1-0.7*beat)))
	hop := 0.12 * math.Abs(math.Sin(math.Pi*beat))
	f := drumLying(up(s.at, overHead+0.35+hop))
	solidly(func() {
		drumLoop(f, 0.42, 0.4, 0.42, 255) // its shell
		for i := range 8 {
			a, b := drumCorners[i], drumCorners[(i+1)%8]
			quad(f.p(0, 0, 0.44), f.p(a[0]*0.36, a[1]*0.36, 0.44), f.p(b[0]*0.36, b[1]*0.36, 0.44), f.p(0, 0, 0.44), partCream)
		}
		drumLoop(f, 0.46, 0.08, 0.08, 255)
	})
}

// drawDrumStomp draws the ground as it jumps in square steps, green over earth,
// and falls back. No land changes.
func drawDrumStomp(s spotLook, u float64) {
	drumGround(s, 1-0.6*u)
	f := drumLying(s.at)
	rows := max(1, int(s.radius/1.15))
	solidly(func() {
		for row := range rows {
			r := s.radius * (float64(row) + 0.75) / (float64(rows) + 0.1)
			k := max(0, min(1, 1.5*u-0.35*float64(row)/float64(rows)))
			high := (0.35 + 0.3*float64(row)) * math.Sin(math.Pi*k)
			if s.still {
				high = 0.3
			}
			if high < 0.03 {
				continue
			}
			for i := range 8 {
				a, b := drumCorners[i], drumCorners[(i+1)%8]
				n := max(1, int(math.Hypot(b[0]-a[0], b[1]-a[1])*r/0.7))
				for j := range n {
					m := (float64(j) + 0.5) / float64(n)
					x, z := (a[0]+(b[0]-a[0])*m)*r, (a[1]+(b[1]-a[1])*m)*r
					h := high * (0.65 + 0.7*emberScatter(i*8+j+row*64, 3))
					p := standsLow(f.p(x, z, 0)) // #506
					p.Y += float32(h)/2 - 0.05
					rl.DrawCube(p, 0.52, float32(h), 0.52, drumEarth)
					p.Y += float32(h) / 2
					rl.DrawCube(p, 0.54, 0.13, 0.54, drumGrass)
				}
			}
		}
	})
	drumLoop(f, 0.8+u*0.5, 0.16, 0.05, uint8(255*(1-u)))
}

// drawDrumBouncy draws the soft ground of Bouncy Ground: small squares that go
// up and down where a foot may land.
func drawDrumBouncy(s spotLook, t float64) {
	strong := min(1, 3*(s.life-s.age))
	drumGround(s, strong)
	f := drumLying(s.at)
	drumLoop(f, s.radius*0.72, 0.14, 0.03, uint8(200*strong))
	for i := range 6 {
		at := round(s.at, math.Pi/3*float64(i)+0.3, s.radius*(0.4+0.3*float64(i%2)))
		k := math.Abs(math.Sin(math.Pi*t/1.2 + 0.7*float64(i)))
		for j := range 3 {
			o := drumLying(up(at, k*0.42*float64(j)))
			drumLoop(o, 0.5-0.1*float64(j), 0.1, 0.03, uint8(strong*(230-50*float64(j))))
		}
	}
}

// drumGiant is where each of a parade marches: ahead of or behind its front,
// to the side, how tall, and what they play.
type drumGiant struct {
	back, side, tall float64
	plays            int
}

const (
	drumStick = iota
	drumCymbals
	drumHorn
	drumDrum
)

var (
	drumLittleGiants = []drumGiant{{0.2, 1, 4.4, drumStick}, {0.2, -1, 4.2, drumCymbals}, {2, 1, 4.2, drumHorn}, {2, -1, 4.2, drumDrum}}
	drumWholeBand    = []drumGiant{{0, 0, 8, drumStick}, {3.2, 1.9, 4.8, drumCymbals}, {3.2, -1.9, 4.8, drumHorn}, {5, 0, 4.8, drumDrum},
		{6.6, 1.9, 4.8, drumHorn}, {6.6, -1.9, 4.8, drumCymbals}}
)

// drawDrumParade draws the giants as they tramp down the strip behind the front
// of its wave, out of a square door of light.
func drawDrumParade(s spotLook) {
	drumStrip(s)
	_, front := waveFront(s)
	sin, cos := math.Sincos(s.yaw)
	along := func(d, side float64) [3]float64 {
		return [3]float64{s.at[0] + cos*d - sin*side, s.at[1], s.at[2] + sin*d + cos*side}
	}
	whole := s.look == "the_whole_parade" || s.width > 5
	who, door := drumLittleGiants, 2.3
	if whole {
		who, door = drumWholeBand, 3.4
	}
	left := (s.life - s.age) / 0.3 // they march away into light
	a := uint8(255 * max(0, min(1, left)))
	if open := min(1, 2.5*(1-front/s.length)); open > 0 {
		solidly(func() {
			drumLoop(drumStanding(up(along(0.1, 0), door), s.yaw), door*open, 0.22, 0.12, uint8(255*min(1, open*1.5)))
		})
	}
	step := front / 1.7 // a step for so many blocks
	if s.still {
		step = 0.25
	}
	draw := func() {
		for _, o := range who {
			if d := front - o.back - 0.4; d > 0 {
				drawDrumGiant(drumStanding(along(d, o.side), s.yaw), o, step, a)
			}
		}
	}
	if a == 255 {
		solidly(draw)
	} else {
		draw()
	}
	for d := 1.2; d < front-1; d += 2.4 {
		drawDrumPrint(along(d, 0), s.yaw, 0.9, s.width/4, uint8(220*min(1, left+0.3)))
	}
	// Paper squares.
	n := 26
	if whole {
		n = 70
	}
	for i := range n {
		d, side := emberScatter(i, 1)*s.length, (emberScatter(i, 2)-0.5)*(s.width+3)
		if d > front {
			continue
		}
		fall := 1.6 * s.age
		if s.still {
			fall = 0
		}
		at := v3(up(along(d, side), 1+math.Mod(emberScatter(i, 3)*7+10-fall, 7)))
		col := friendGold
		if i%2 == 0 {
			col = partCream
		}
		rl.DrawCubeV(at, rl.NewVector3(0.16, 0.05+0.1*float32(i%3)/2, 0.13), faint(col, a))
	}
}

// drawDrumGiant draws one of the parade: gold boots and coat, cream legs, a tall
// hat with a plume, and a moustache. They are very pleased with themselves.
func drawDrumGiant(f drumFrame, o drumGiant, step float64, a uint8) {
	k := o.tall / 5
	swing := math.Sin(math.Pi * step)
	bob := 0.12 * math.Abs(swing) * k
	b := func(x0, y0, z0, x1, y1, z1 float64, c rl.Color) {
		drumBox(f, x0*k, y0*k+bob, z0*k, x1*k, y1*k+bob, z1*k, c, a)
	}
	gold, cream := friendGold, partCream
	dark := rl.NewColor(0x4A, 0x32, 0x1C, 255)
	for _, side := range []float64{-1, 1} { // the legs: one knee up at a time
		lift := max(0, swing*side) * 0.55
		x := 0.27 * side
		b(x-0.2, lift, -0.25, x+0.2, lift+0.3, 0.42, gold)
		b(x-0.17, lift+0.3, -0.18+0.3*lift, x+0.17, 1.55, 0.18+0.5*lift, cream)
	}
	b(-0.6, 1.5, -0.34, 0.6, 2.75, 0.36, gold) // the coat
	b(-0.13, 1.6, 0.36, 0.13, 2.7, 0.41, cream)
	for i := range 3 {
		y := 1.75 + 0.33*float64(i)
		b(-0.4, y, 0.36, -0.25, y+0.13, 0.42, cream)
		b(0.25, y, 0.36, 0.4, y+0.13, 0.42, cream)
	}
	b(-0.78, 2.55, -0.36, -0.45, 2.85, 0.36, cream) // the shoulders
	b(0.45, 2.55, -0.36, 0.78, 2.85, 0.36, cream)
	b(-0.42, 2.8, -0.38, 0.42, 3.5, 0.4, cream) // the head
	b(-0.25, 3.2, 0.4, -0.12, 3.35, 0.43, dark)
	b(0.12, 3.2, 0.4, 0.25, 3.35, 0.43, dark)
	b(-0.34, 2.98, 0.4, 0.34, 3.12, 0.48, gold) // the moustache
	b(-0.55, 3.5, -0.5, 0.55, 3.62, 0.56, cream)
	b(-0.43, 3.62, -0.38, 0.43, 4.35, 0.4, gold) // the hat
	b(-0.12, 3.75, 0.4, 0.12, 4.05, 0.46, cream)
	b(-0.5, 4.35, -0.45, 0.5, 4.45, 0.46, cream)
	b(-0.13, 4.45, -0.13, 0.13, 5, 0.13, cream)
	arm := 0.18 * swing
	switch o.plays {
	case drumStick: // straight up, with a ball on it
		b(-1, 1.75, -0.2, -0.65, 2.6, 0.16, gold)
		b(0.66, 2.5+arm, -0.05, 0.98, 3.5+arm, 0.25, cream)
		b(0.74, 2.3+arm, 0.02, 0.9, 4.6+arm, 0.18, gold)
		b(0.6, 4.5+arm, -0.13, 1.04, 4.95+arm, 0.31, gold)
	case drumCymbals:
		open := 0.16 + 0.22*math.Abs(swing)
		for _, side := range []float64{-1, 1} {
			x := side * 0.72
			b(min(x-0.14, x+0.14), 2.1, 0, max(x-0.14, x+0.14), 2.45, 0.95, gold)
			b(min(side*open, side*(open+0.12)), 1.85, 0.7, max(side*open, side*(open+0.12)), 2.7, 1.5, cream)
		}
	case drumHorn:
		b(-0.95, 2.1, 0, -0.6, 2.4, 0.85, gold)
		b(0.6, 2.1, 0, 0.95, 2.4, 0.85, gold)
		b(-0.12, 2.75, 0.5, 0.12, 2.98, 1.3, gold)
		b(-0.4, 2.5, 1.3, 0.4, 3.25, 1.5, cream)
	case drumDrum:
		b(-0.62, 1.5, 0.42, 0.62, 2.15, 1.45, drumSkin)
		b(-0.68, 2.15, 0.36, 0.68, 2.28, 1.51, cream)
		b(-0.68, 1.42, 0.36, 0.68, 1.54, 1.51, gold)
		b(-0.92, 2.2+arm, 0.1, -0.6, 2.55+arm, 0.95, gold)
		b(0.6, 2.2-arm, 0.1, 0.92, 2.55-arm, 0.95, gold)
	}
}

// showDrum stages a skill for a picture, with what the server would tell of
// it.
func showDrum(g *game, s *combat.Skill, place int) bool {
	now := g.sclock.server(g.now())
	const id = 1<<30 + 10
	spot := func(n int, e proto.Spot, ago, life float64) {
		e.ID, e.Who, e.Family, e.From, e.Until = id+n, me, progress.WarDrum, now-ago, now-ago+life
		if e.At == [3]float64{} {
			e.At = g.player.Pos
		}
		g.learnSpot(e)
	}
	switch place {
	case drumMarch:
		g.showClip(s, place, s.Act.HitTime()+0.12)
		spot(0, proto.Spot{Skill: place, Radius: s.Spot.Radius, Follow: me}, 1, s.Spot.Seconds)
	case drumRoll:
		g.showClip(s, place, s.Act.HitTime()+0.12)
		spot(0, proto.Spot{Skill: place, Radius: s.Around, Patch: true}, 0.12, aroundFlash)
		spot(1, proto.Spot{Skill: place, Radius: combat.DrumMark, Patch: true, Follow: me}, 0.3, combat.DrumBeat)
	case drumParade:
		g.showClip(s, place, s.Act.HitTime()+0.12)
		life := s.Wave.Length / s.Wave.Speed
		spot(0, proto.Spot{Skill: place, Length: s.Wave.Length, Width: s.Wave.Width, Yaw: g.turned, Thick: s.Wave.Thick, Patch: true}, 0.7*life, life)
	default:
		return false
	}
	g.warmAbilities(0.4)
	return true
}
