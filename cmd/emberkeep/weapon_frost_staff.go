package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/footing"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Frost Staff looks (#469, docs/storyboards/frost-staff.md): ice in
// six-sided plates that grows from the staff outwards and melts from the
// edges in, white and pale mint and never sky blue, which mends. The gold
// edge on the ground says it is the keepers'. Pages fall last.

var _ = lookAs(weaponLook{
	of:    progress.FrostStaff,
	tag:   "Freeze & Slide · Far Away",
	about: "Friends slide on its ice, and enemies slip. Shh!",
	make: func(n figure.Grown, upload bool) weaponMade {
		return weaponMade{main: figure.FrostStaff(n, upload).Main}
	},
	shot: "frost_shard",
	skills: map[string]skillLook{
		"frost_path": {spot: "frost_path_ice"},
		"cold_snap":  {around: "frost_snap"},
		"shush":      {spot: "frost_hush"},
		"snow_globe": {spot: "frost_globe"},
		"overdue":    {burst: "frost_shatter"},
	},
	drawShot: drawIceShard,
	drawSpot: drawFrost,
	drawLaid: drawIceShelf,
	hears:    skiJump,
	show:     showFrost,
	sounds: weaponSounds{
		spot:  frostHeard,
		hears: frostSlips,
	},
})

// The skills by their places.
const (
	frostPath    = 1
	frostSnap    = 2
	frostOverdue = 5
)

// frostHeard: ice round a creature is heard to let go, and the stamp of
// Overdue ticks until its time is up.
func frostHeard(stem string, s spotLook, m moments) moments {
	switch {
	case s.skill == frostPath && !(s.length > 0), s.skill == frostSnap:
		return moments{ends: progress.FrostStaff.ID() + ".cold_snap_end"}
	case s.skill == frostOverdue && s.patch:
		return moments{} // the burst was heard as the count ended
	case s.skill == frostOverdue:
		return moments{m.begins, stem + "_travel", stem + "_burst_hit"}
	}
	return m
}

// frostSlips hears an enemy that a Frost Path sits down.
func frostSlips(d *director, g *game, e proto.Event) {
	st, ok := e.(proto.Status)
	if !ok || st.What != proto.StatusHeld || st.Thing == 0 || g.things[st.Thing] == nil {
		return
	}
	at, now := g.things[st.Thing].pos, g.sclock.server(g.now())
	for _, s := range g.spots {
		if s.Family != progress.FrostStaff || s.Skill != frostPath || s.Who != st.By || now > s.Until {
			continue
		}
		area := combat.Area{Form: combat.Strip, At: s.At, Length: s.Length, Width: s.Width, Facing: s.Yaw}
		if footing.Inside(g.valley, area, at, spotMargin) {
			d.later(g, progress.FrostStaff.ID()+".frost_slip_hit", at)
			return
		}
	}
}

var (
	iceWhite  = rl.NewColor(0xF7, 0xFC, 0xFA, 255)
	icePale   = rl.NewColor(0xCD, 0xEF, 0xE0, 255)
	iceShade  = rl.NewColor(0x9A, 0xD2, 0xBE, 255)
	pagePaper = rl.NewColor(0xF8, 0xEE, 0xD6, 255)
	bookGreen = rl.NewColor(0x2F, 0x60, 0x52, 255)
	snowCoal  = rl.NewColor(0x2B, 0x25, 0x23, 255)
)

// skiJump throws the player's own body when the server says that they ran up
// the ramp of a Ski Jump. The spot itself is drawn as any other.
func skiJump(g *game, e proto.Event) bool {
	s, ok := e.(proto.Spot)
	if !ok || s.Follow != me || s.Family != progress.FrostStaff || twistID(s.Family, s.Twist) != "ski_jump" || !finite(s.Yaw) || g.flying || g.downed() {
		return false
	}
	if r, ok := combat.Own[combat.SkiRamp](twistSkill("ski_jump")); ok {
		g.stepping = combat.MoveStep(r.Jump(), s.Yaw)
	}
	return false
}

// twistSkill gives the skill a Twist of the Frost Staff makes, or nil.
func twistSkill(id string) *combat.Skill {
	w := combat.Of(progress.FrostStaff)
	for at := range progress.Perks {
		for c, t := range w.Choices(at) {
			if t.ID == id {
				var tw progress.Twists
				tw.Picks[at] = uint8(c + 1)
				return w.Twisted(tw).Pick(t.Skill)
			}
		}
	}
	return nil
}

// slideMove makes a dash that starts on ice, or reaches it, longer (The Long
// Slide), as the server does.
func (g *game) slideMove(s *combat.Skill) *combat.Skill {
	if s.Move == nil || s.Move.Back || s.Harm <= 0 {
		return s
	}
	now := g.sclock.server(g.now())
	dash := combat.Area{Form: combat.Strip, At: g.player.Pos, Length: s.Move.Blocks, Width: s.Across(), Facing: g.blowYaw}
	for _, m := range combat.BuiltMixes().With(g.fight.Weapon().Kind, s) {
		if m.Longer == 0 {
			continue
		}
		for _, o := range g.spots {
			w := combat.Of(o.Family)
			if w == nil || o.Patch || o.Length <= 0 || now < o.From || now > o.Until || o.Skill < 1 || !m.First.Is(o.Family, w.Pick(o.Skill)) {
				continue
			}
			if dash.Meets(combat.Area{Form: combat.Strip, At: o.At, Length: o.Length, Width: o.Width, Facing: o.Yaw}) {
				return m.Slid(s)
			}
		}
	}
	return s
}

// drawIceShard draws the basic attack: a six-sided spike.
func drawIceShard(s shotLook) bool {
	if s.stopped >= 0 {
		return true // its effect has the splinters
	}
	tip := v3(s.at)
	waist, back := alongV(tip, s.dir, -0.55), alongV(tip, s.dir, -0.95)
	cutSpike(waist, tip, 0.13, 0, iceWhite, iceShade)
	rl.DrawCylinderEx(back, waist, 0.02, 0.13, 6, icePale)
	return true
}

// frostGrow is how long ice takes to come, and frostMelt to go, in seconds.
const (
	frostGrow = 0.22
	frostMelt = 0.6
)

// here gives how big a plate of ice is now, 0 to 1: far is how far from the
// staff it is, and rim how near the edge, both 0 to 1. It comes in one snap,
// the near ones first, and goes from the edges in.
func (s spotLook) here(far, rim float64) float64 {
	if s.still {
		return 1
	}
	in := (s.age - far*frostGrow) / 0.07
	out := 1.0
	if s.life > 0 {
		out = (s.life - s.age - (rim)*frostMelt*0.6) / (frostMelt * 0.4)
	}
	return max(0, min(1, in, out))
}

// drawPlate draws a six-sided plate of ice on the ground.
func drawPlate(at [3]float64, r, a float64, col rl.Color) {
	at[1] += spotLift
	for i := range 6 {
		p, q := round(at, a+float64(i)*math.Pi/3, r), round(at, a+float64(i+1)*math.Pi/3, r)
		tri(v3(at), v3(q), v3(p), col)
		in, on := midway(at, p, 0.84), midway(at, q, 0.84)
		lift := func(v [3]float64) rl.Vector3 { return v3(up(v, 0.004)) }
		quad(lift(in), lift(on), lift(q), lift(p), faint(iceWhite, 245))
	}
}

// iceTone gives a plate's colour: they are not all the same.
func iceTone(i int) rl.Color {
	return faint([]rl.Color{icePale, iceWhite, iceShade, icePale}[int(4*emberScatter(i, 5))%4], 225)
}

const plateSize = 0.62 // from a plate's middle to its corner, in blocks

// platesIn calls do for the middle of each plate of a honeycomb that lies in
// a box round a place, forward and right of it.
func platesIn(from, to, half float64, do func(i int, along, right float64)) {
	stepA, stepR := plateSize*math.Sqrt(3), plateSize*1.5
	i, n := 0, int(math.Floor((half-plateSize*0.7)/stepR))
	for row := -n; row <= n; row++ {
		shift := 0.0
		if row&1 != 0 {
			shift = stepA / 2
		}
		for along := from + stepA/2 + shift; along <= to-stepA/2+0.01; along += stepA {
			do(i, along, float64(row)*stepR)
			i++
		}
	}
}

// drawFrost draws one of the staff's spots.
func drawFrost(s spotLook) bool {
	if s.aimed || s.mix != "" {
		return false
	}
	k := combat.Of(progress.FrostStaff).Pick(s.skill)
	if k == nil {
		return false
	}
	switch k.ID {
	case "frost_path":
		return drawFrostPath(s)
	case "cold_snap":
		return drawFrozen(s)
	case "shush":
		return drawShush(s)
	case "snow_globe":
		return drawGlobe(s)
	case "overdue":
		return drawOverdue(s)
	}
	return false
}

func drawFrostPath(s spotLook) bool {
	if s.patch {
		if s.look == "ski_jump" {
			drawSkier(s)
		} else {
			drawStuck(s)
		}
		return true
	}
	drawStrip(s)
	f := bearing(s.at, s.yaw)
	flat := s.length
	if s.look == "ski_jump" {
		flat -= rampLong
	}
	platesIn(0, flat, s.width/2, func(i int, along, right float64) {
		if big := s.here(along/s.length, 2*math.Abs(right)/s.width); big > 0 {
			at := [3]float64{f.at[0] + along*f.cos - right*f.sin, f.at[1], f.at[2] + along*f.sin + right*f.cos}
			drawPlate(at, plateSize*0.95*big, s.yaw+math.Pi/6, iceTone(i))
			if s.look == "thin_ice" { // cracks: it will not hold
				for j := range 3 {
					a := 6.28*emberScatter(i, 7) + 2.1*float64(j)
					beam(v3(up(at, spotLift+0.012)), v3(up(round(at, a, plateSize*0.8*big), spotLift+0.012)), 0.018, faint(bookGreen, 200))
				}
			}
		}
	})
	solidly(func() {
		// Little spikes stand along both edges: they keep the shape in grass.
		for i := 0; float64(i)*0.8 < flat-0.3; i++ {
			for _, side := range []float64{-1, 1} {
				along := 0.4 + float64(i)*0.8
				if big := s.here(along/s.length, 1); big > 0 {
					high := (0.22 + 0.2*emberScatter(i, side)) * big
					cutSpike(f.p(along, side*s.width/2, 0), f.p(along+0.05, side*(s.width/2+0.06), high), 0.09, 0, iceWhite, iceShade)
				}
			}
		}
		if s.look == "ski_jump" {
			drawRamp(s, f)
		}
	})
	return true
}

// rampLong is how long the ramp of a Ski Jump is, in blocks, as the server's.
const rampLong = 1.6

// drawRamp draws the white curl at the end of the road.
func drawRamp(s spotLook, f stand) {
	big := s.here(1, 0)
	const n = 7
	at := func(i int, right float64) rl.Vector3 {
		u := float64(i) / n
		return f.p(s.length-rampLong*(1-u), right, (0.06+1.05*u*u)*big)
	}
	half := s.width / 2
	for i := range n {
		quad(at(i, -half), at(i+1, -half), at(i+1, half), at(i, half), []rl.Color{iceWhite, icePale}[i%2])
		for _, side := range []float64{-half, half} {
			low0, low1 := f.p(s.length-rampLong*(1-float64(i)/n), side, 0), f.p(s.length-rampLong*(1-float64(i+1)/n), side, 0)
			quad(low0, low1, at(i+1, side), at(i, side), iceShade)
		}
	}
	quad(f.p(s.length, -half, 0), f.p(s.length, half, 0), at(n, half), at(n, -half), iceShade)
	beam(at(n, -half), at(n, half), 0.09, friendGold)
}

// drawSkier draws the snow a keeper throws up as they fly off the ramp.
func drawSkier(s spotLook) {
	u := s.share(0.4)
	solidly(func() {
		for i := range 8 {
			at := round(s.at, s.yaw+math.Pi+1.6*(emberScatter(i, 1)-0.5), 0.3+1.3*u*(0.5+emberScatter(i, 2)))
			ball(up(at, 0.1-0.5*u+0.5*emberScatter(i, 3)), 0.13*(1-u), iceWhite)
		}
	})
}

// drawStuck draws the broken plates round an enemy knee-deep in Thin Ice.
func drawStuck(s spotLook) {
	big := s.here(0, 0)
	drawRingBand(s.at, 0, s.radius*0.8, faint(bookGreen, uint8(120*big)))
	solidly(func() {
		for i := range 6 {
			a := float64(i)*math.Pi/3 + 0.4*emberScatter(i, float64(s.id%7))
			in, out := round(s.at, a, s.radius*0.7), round(s.at, a, s.radius*1.1)
			side := func(p [3]float64, w float64) [3]float64 { return round(p, a+math.Pi/2, w) }
			high := (0.3 + 0.35*emberScatter(i, 2)) * big
			quad(v3(up(side(in, -0.34), high)), v3(up(side(in, 0.34), high)), v3(up(side(out, 0.4), 0.03)), v3(up(side(out, -0.4), 0.03)), []rl.Color{iceWhite, icePale}[i%2])
		}
	})
}

// drawFrozen draws the Cold Snap: ice on the ground, an ice block round each
// enemy it froze, and the keeper who is a snowman.
func drawFrozen(s spotLook) bool {
	switch {
	case s.tw.follow:
		if s.look == "snowman" {
			drawSnowman(s)
		}
		return true
	case !s.patch:
		return false
	case s.radius < 2:
		drawIceBlock(s)
		return true
	}
	platesIn(-s.radius, s.radius, s.radius+plateSize*0.7, func(i int, along, right float64) {
		far := math.Hypot(along, right) / s.radius
		if far > 1-0.5*plateSize/s.radius {
			return
		}
		if big := s.here(far, far); big > 0 {
			drawPlate([3]float64{s.at[0] + along, s.at[1], s.at[2] + right}, plateSize*0.95*big, math.Pi/6, iceTone(i))
		}
	})
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, friendGold)
	solidly(func() {
		for i := range 20 {
			a := float64(i) * math.Pi / 10
			if big := s.here(1, 1); big > 0 {
				at := round(s.at, a, s.radius)
				cutSpike(v3(at), v3(up(round(at, a, 0.15), (0.35+0.4*emberScatter(i, 1))*big)), 0.13, 0, iceWhite, iceShade)
			}
		}
	})
	return true
}

func drawIceBlock(s spotLook) {
	big := s.here(0, 0)
	if big == 0 {
		return
	}
	r, high := float32(s.radius), 1.75*big
	drawRingBand(s.at, s.radius, s.radius+0.08, friendGold)
	rl.DrawCylinderEx(v3(s.at), v3(up(s.at, high)), r, r*0.8, 6, faint(icePale, 120))
	for i := range 6 {
		// The corners shine, so that it reads as a block.
		a := float64(i) * math.Pi / 3
		b := a + math.Pi/3
		low, top := round(s.at, a, float64(r)), up(round(s.at, a, float64(r)*0.8), high)
		beam(v3(low), v3(top), 0.035, iceWhite)
		beam(v3(top), v3(up(round(s.at, b, float64(r)*0.8), high)), 0.035, iceWhite)
	}
}

// drawSnowman draws the snowman a keeper is, in a hat of book green.
func drawSnowman(s spotLook) {
	big := s.here(0, 0)
	if big == 0 {
		return
	}
	f := bearing(s.at, s.yaw)
	solidly(func() {
		for _, b := range [][2]float64{{0.45, 0.68}, {1.25, 0.52}, {1.9, 0.4}} {
			paleBall(f.p(0, 0, b[0]*big), float32(b[1]*big), iceWhite, iceShade)
		}
		for _, side := range []float64{-0.15, 0.15} {
			rl.DrawSphereEx(f.p(0.34, side, 2.02*big), 0.055, 6, 8, snowCoal)
		}
		for i := range 3 {
			rl.DrawSphereEx(f.p(0.5-0.02*float64(i), 0, (1.05+0.2*float64(i))*big), 0.05, 6, 8, bookGreen)
		}
		rl.DrawCylinderEx(f.p(0.36, 0, 1.9*big), f.p(0.72, 0, 1.86*big), 0.07, 0, 6, friendGold)
		rl.DrawCylinderEx(f.p(0, 0, 2.2*big), f.p(0, 0, 2.26*big), 0.46, 0.46, 12, bookGreen)
		rl.DrawCylinderEx(f.p(0, 0, 2.26*big), f.p(0, 0, 2.6*big), 0.3, 0.27, 12, bookGreen)
	})
}

// drawShush draws the hush: rings of cold that stop, and flakes that hang in
// the air where they were.
func drawShush(s spotLook) bool {
	if s.patch { // an enemy with its Indoor Voices
		big := s.here(0, 0)
		at := up(s.at, 2.25)
		solidly(func() { drawFlake(at, 0.26*big, s.yaw) })
		return true
	}
	if s.arc <= 0 {
		return false
	}
	c := v3(up(s.at, spotLift))
	for i := range 5 {
		r := s.radius * (float64(i) + 0.7) / 5
		if big := s.here(r/s.radius, r/s.radius); big > 0 {
			w := 0.22 * big
			for j := range 12 {
				a0 := s.yaw - s.arc + 2*s.arc*float64(j)/12
				drawBand(c, float32(r-w), float32(r+w), a0, a0+2*s.arc/12, faint([]rl.Color{iceWhite, icePale}[i%2], 200))
			}
		}
	}
	solidly(func() {
		for i := range 16 {
			d := s.radius * math.Sqrt(0.06+0.9*emberScatter(i, 1))
			at := up(round(s.at, s.yaw+s.arc*0.9*(2*emberScatter(i, 2)-1), d), 0.6+1.4*emberScatter(i, 3))
			if big := s.here(d/s.radius, 0.5); big > 0 {
				drawFlake(at, (0.12+0.1*emberScatter(i, 4))*big, s.yaw)
			}
		}
	})
	return false // and the gold cone
}

// drawFlake draws a standing six-armed flake, thick enough to read.
func drawFlake(at [3]float64, r, yaw float64) {
	f := bearing(at, yaw)
	for i := range 3 {
		sin, cos := math.Sincos(float64(i) * math.Pi / 3)
		beam(f.p(0, -r*cos, -r*sin), f.p(0, r*cos, r*sin), float32(r*0.13), iceWhite)
		beam(f.p(-r*cos, 0, -r*sin), f.p(r*cos, 0, r*sin), float32(r*0.13), iceWhite)
	}
}

// drawGlobe draws the Snow Globe: a bubble of glass with a snowstorm in it,
// on a brass foot. One that is shaken jumps from side to side.
func drawGlobe(s spotLook) bool {
	at, t := s.at, s.age
	if s.still {
		t = 0
	}
	if s.patch { // Shake It: the storm flies up
		u := s.share(0.4)
		drawRingBand(s.at, 0, s.radius, faint(iceWhite, uint8(150*(1-u))))
		drawRingBand(s.at, s.radius-0.12, s.radius+0.12, friendGold)
		solidly(func() {
			for i := range 30 {
				p := round(s.at, 6.28*emberScatter(i, 1), s.radius*0.95*math.Sqrt(emberScatter(i, 2)))
				ball(up(p, 0.2+4*math.Sin(math.Pi*(0.1+0.8*u))*(0.4+0.6*emberScatter(i, 3))), 0.14*(1-0.4*u), iceWhite)
			}
		})
		return true
	}
	big := s.here(0, 0)
	r := s.radius * big
	drawRingBand(s.at, 0, r, faint(iceWhite, 90))
	drawRingBand(s.at, s.radius-0.09, s.radius+0.09, friendGold)
	rolls := s.look == "roll_away"
	middle := 0.0
	turn := 0.35 * t
	if rolls {
		middle, turn = r*0.8, 0
	}
	// The glass: a net of white lines, and a very thin skin.
	rings := func(a float64, steps int) {
		for i := range steps {
			b0, b1 := math.Pi*float64(i)/float64(steps), math.Pi*float64(i+1)/float64(steps)
			p := func(b float64) rl.Vector3 {
				return v3(up(round(at, a, r*math.Cos(b)), middle+r*math.Sin(b)))
			}
			beam(p(b0), p(b1), 0.035, faint(iceWhite, 210))
		}
	}
	for i := range 4 {
		rings(turn+float64(i)*math.Pi/4, 14)
	}
	if rolls {
		// Hoops that roll the way it goes: the ball is seen to turn.
		way := math.Atan2(s.tw.vel[2], s.tw.vel[0])
		f := bearing(up(at, middle), way)
		spin := 2 * t / max(0.5, s.radius)
		for i := range 3 {
			a := -spin + float64(i)*2*math.Pi/3
			sin, cos := math.Sincos(a)
			for _, side := range []float64{-0.6, 0, 0.6} {
				rl.DrawSphereEx(f.p(r*0.9*cos, side*r, r*0.9*sin), 0.2, 6, 8, iceWhite)
			}
		}
	}
	rl.DrawSphereEx(v3(up(at, middle)), float32(r), 12, 20, faint(icePale, 46))
	solidly(func() {
		for i := range 34 {
			// It snows round and round, and settles.
			fall := math.Mod(emberScatter(i, 3)+t*(0.12+0.1*emberScatter(i, 4)), 1)
			high := (1 - fall) * r * 0.85
			out := math.Sqrt(max(0, 1-(high/max(r, 1e-6))*(high/max(r, 1e-6)))) * r * 0.9 * math.Sqrt(emberScatter(i, 2))
			ball(up(round(at, 6.28*emberScatter(i, 1)+t*1.4, out), high+0.1), 0.05+0.05*emberScatter(i, 6), iceWhite)
		}
		for i := range 5 {
			a := t*1.1 + float64(i)*1.257
			drawPage(up(round(at, a, r*0.55), r*(0.25+0.1*float64(i%3))), a, 0.5*math.Sin(3*t+float64(i)), 0.2*big)
		}
	})
	return true
}

// drawPage draws a lost page of the library, tipped to one side.
func drawPage(at [3]float64, yaw, tip, size float64) {
	f := bearing(at, yaw)
	sin, cos := math.Sincos(tip)
	p := func(a, b float64) rl.Vector3 { return f.p(a*size*1.3, b*size*cos, b*size*sin) }
	quad(p(-1, -1), p(1, -1), p(1, 1), p(-1, 1), pagePaper)
	for _, a := range []float64{-0.5, 0, 0.5} {
		beam(p(a, -0.7), p(a, 0.7), float32(size*0.05), faint(bookGreen, 220))
	}
}

// drawOverdue draws a stamp that counts, three, two, one, and its burst,
// which is a Patch.
func drawOverdue(s spotLook) bool {
	final := s.look == "final_notice"
	if s.patch {
		drawShatter(s, final)
		return true
	}
	// The print of the stamp on the ground, turned to its keeper's date.
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, faint(friendGold, 150))
	drawRingBand(s.at, 0.95, 1.1, friendGold)
	// Another ring closes in on it: when they meet, it goes.
	if u := s.share(0.5); u < 1 {
		r := 1.1 + (s.radius-1.1)*(1-u)
		drawRingBand(s.at, r-0.09, r+0.09, iceWhite)
	}
	left := 3
	if s.life > 0 {
		left = int(math.Ceil(3 * (1 - s.age/s.life)))
	}
	drop := 0.0
	if !s.still {
		drop = 5 * max(0, 1-s.age/0.12) // the stamp comes down
	}
	solidly(func() {
		// Three plates of ice over it: one goes each second.
		for i := range 3 {
			if i >= left {
				continue
			}
			at := up(round(s.at, s.yaw+math.Pi/2, (float64(i)-1)*0.62), 2.5+drop)
			rl.DrawCylinderEx(v3(up(at, -0.09)), v3(up(at, 0.09)), 0.27, 0.27, 6, iceWhite)
			rl.DrawCylinderEx(v3(up(at, -0.13)), v3(up(at, 0.05)), 0.33, 0.33, 6, friendGold)
		}
	})
	return true
}

// drawShatter draws the ice going to pieces, and the pages it held.
func drawShatter(s spotLook, final bool) {
	u := s.share(0.5)
	drawRingBand(s.at, 0, s.radius, faint(iceWhite, uint8(130*(1-u))))
	drawRingBand(s.at, s.radius-0.09, s.radius+0.09, friendGold)
	pages := 7
	if final {
		pages = 16
	}
	solidly(func() {
		for i := range 18 {
			a, out := float64(i)*math.Pi/9, s.radius*(0.25+0.6*emberScatter(i, 1))
			high := (0.9 + 1.5*emberScatter(i, 2)) * math.Sin(math.Pi*min(1, 0.25+0.75*u))
			from := round(s.at, a, out)
			cutSpike(v3(from), v3(up(round(from, a, 0.5), high)), 0.2, 0, []rl.Color{iceWhite, icePale}[i%2], iceShade)
		}
		for i := range pages {
			a := 6.28 * emberScatter(i, 3)
			drawPage(up(round(s.at, a, s.radius*u*(0.4+0.6*emberScatter(i, 4))), 1+2.2*emberScatter(i, 5)*(0.4+u)), a, 6*u+float64(i), 0.26)
		}
	})
}

// drawIceShelf draws the shelf of the Bookshelf: three boards of ice with
// books of ice and paper on them.
func drawIceShelf(l laidLook, now float64) bool {
	if l.what != proto.LaidWall {
		return false
	}
	base := l.at[1] + l.up - l.size[1]
	from := func(y float64) float64 { return max(l.at[1], base+y) }
	box := func(a, b, lo, hi, more float64, col rl.Color) {
		if from(hi) > from(lo) {
			drawSlab(l, a, b, more, from(lo), from(hi), col)
		}
	}
	half, high := l.size[0]/2, l.size[1]
	const board = 0.12
	rows := 3
	row := (high - board) / float64(rows)
	for i := range rows + 1 {
		box(-half, half, float64(i)*row, float64(i)*row+board, 0.03, iceWhite)
	}
	box(-half, -half+board, 0, high, 0.02, iceWhite)
	box(half-board, half, 0, high, 0.02, iceWhite)
	for i := range rows {
		n := 0
		for x := -half + board; x < half-board-0.05; n++ {
			w := min(0.16+0.16*emberScatter(n+20*i, 1), half-board-x)
			tall := row * (0.6 + 0.28*emberScatter(n+20*i, 2))
			col := []rl.Color{bookGreen, pagePaper, iceShade, icePale}[int(4*emberScatter(n+20*i, 3))%4]
			box(x, x+w-0.015, float64(i)*row+board, float64(i)*row+board+tall, -0.12, col)
			x += w
		}
	}
	rim := friendGold
	if l.ending && (now == 0 || math.Mod(now, 0.25) < 0.125) {
		rim = partCream
	}
	box(-half-0.04, half+0.04, high, high+0.07, 0.05, rim)
	return true
}

// showFrost stages what the server tells of the staff's own parts for a
// picture: -skill-fx cold-snap, or twist-snowman.
func showFrost(g *game, s *combat.Skill, place int) bool {
	yaw := g.turned
	at := func(d, right float64) [3]float64 {
		sin, cos := math.Sincos(yaw)
		p := [3]float64{g.player.Pos[0] + d*cos - right*sin, g.player.Pos[1], g.player.Pos[2] + d*sin + right*cos}
		if y, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(y)-p[1]) < 1.5 {
			p[1] = float64(y)
		}
		return p
	}
	look, twist := proto.TwistLook(s.Twist.At, s.Twist.Choice), s.Twist.Choice != 0
	id := twistID(progress.FrostStaff, look)
	if !twist {
		look, id = 0, ""
	}
	const base = 1<<30 + 400
	n := base
	tell := func(e proto.Spot, ago, lasts float64) {
		now := g.sclock.server(g.now())
		n++
		e.ID, e.Who, e.Family, e.Skill, e.Twist, e.From, e.Until = n, me, progress.FrostStaff, place, look, now-ago, now-ago+lasts
		g.learnSpot(e)
	}
	foe := func(d, right float64) proto.Spot {
		n++
		g.sees(proto.Thing{ID: n, Kind: proto.Sproutling, Pos: at(d, right), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return proto.Spot{At: at(d, right), Radius: 0.8, Patch: true, Chase: n}
	}
	g.showClip(s, place, s.Act.HitTime()+0.15)
	switch s.ID {
	case "frost_path":
		st := s.Spot.Strip
		tell(proto.Spot{At: at(1, 0), Length: st.Length, Width: st.Width, Yaw: yaw}, 1, s.Spot.Seconds)
		if e := foe(5, 0.4); id == "thin_ice" {
			tell(e, 0.5, s.Stop)
		}
	case "cold_snap":
		tell(proto.Spot{At: g.player.Pos, Radius: s.Around, Patch: true}, 0.3, s.Stop)
		tell(foe(2.6, -1), 0.3, s.Stop)
		tell(foe(2.4, 1.2), 0.3, s.Stop)
		if id == "catching_cold" {
			tell(foe(3.9, 1.6), 0.3, s.Stop)
		}
		if id == "snowman" {
			tell(proto.Spot{At: g.player.Pos, Radius: 0.8, Patch: true, Follow: me}, 0.3, 2)
		}
	case "shush":
		foe(4.5, 0.5)
		tell(proto.Spot{At: at(0, 0), Form: proto.Sector, Radius: s.Spot.Fan.Reach, Arc: s.Spot.Fan.Arc, Yaw: yaw}, 0.4, s.Spot.Seconds)
		if id == "indoor_voices" {
			tell(foe(5, -1.2), 0.4, 3)
		}
		if d, ok := combat.Own[combat.IceShelf](s); ok {
			n++
			now := g.sclock.server(g.now())
			g.learnLaid(proto.Laid{ID: n, Who: me, What: proto.LaidWall, Type: progress.FrostStaff, Skill: place, Twist: look, Pos: at(d.Ahead, 0), Yaw: yaw, Size: [3]float64{d.Width, d.Height, 0.6}, From: now - 1, Until: now + 9})
			if l := g.parts.laid[n]; l != nil {
				l.heard = now - 1
			}
		}
	case "snow_globe":
		foe(8, 0.8)
		foe(8.6, -1)
		e := proto.Spot{At: at(8, 0), Radius: s.Spot.Radius}
		if id == "roll_away" {
			sin, cos := math.Sincos(yaw + 1)
			e.Vel = [3]float64{2 * cos, 0, 2 * sin}
		}
		tell(e, 1.2, s.Spot.Seconds)
		if id == "shake_it" {
			e.Patch = true
			tell(e, 0.25, 0.6)
		}
	case "overdue":
		if id != "final_notice" {
			e := foe(8, 0)
			e.Radius, e.Patch = 4, false
			tell(e, 1.2, 3)
			break
		}
		for _, p := range [][2]float64{{8, 0}, {10, 2.6}, {10.4, -2.4}} {
			e := foe(p[0], p[1])
			e.Radius, e.Chase = 4, 0
			tell(e, 0.15, 0.35)
		}
	default:
		return false
	}
	g.warmAbilities(0.8)
	return true
}
