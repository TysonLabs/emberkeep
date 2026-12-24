package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Twin Daggers look (#469, docs/storyboards/twin-daggers.md): a small
// gold cross with a violet edge where they cut, and something soft violet
// that is always a little late: the flat copies a run leaves, an empty coat,
// and Little Boo. Violet is only ever the shy ghost's; the ground and what a
// keeper picks up are gold.

var _ = lookAs(weaponLook{
	of:    progress.TwinDaggers,
	tag:   "Cut & Slip Away · Up Close",
	about: "Two quick cuts, and a shy ghost who copies you.",
	make: func(n figure.Grown, upload bool) weaponMade {
		two := figure.TwinDaggersItems(figure.Stage(n), upload)
		return weaponMade{main: two[0], off: two[1]}
	},
	skills: map[string]skillLook{
		"behind_you":     {move: "daggers_run"},
		"slip_away":      {burst: "daggers_puff"},
		"little_boo":     {burst: "daggers_puff"},
		"button_toss":    {spot: "daggers_buttons"},
		"burglars_dance": {},
	},
	drawSpot: drawDaggers,
	drawLaid: drawLuckyButton,
	hears:    daggersHear,
	show:     showDaggers,
	sounds: weaponSounds{
		flies: map[string]float64{"burglars_dance": 0}, // it takes a bow
		spot:  daggersHeard,
		hears: daggersSlip,
	},
})

// Its skills' places, for what is heard.
const (
	daggersCoat    = 2
	daggersBoo     = 3
	daggersButtons = 4
)

// daggersHeard: a coat is heard while it stands and as a blow lands on it, Boo
// while it is there and as it shouts, and the buttons as they lie. What a run
// or a hop leaves is silent.
func daggersHeard(_ string, s spotLook, m moments) moments {
	switch {
	case s.length > 0:
		return moments{}
	case s.skill == daggersButtons && !s.patch:
		return m
	case s.skill != daggersCoat && s.skill != daggersBoo:
		return moments{}
	case s.radius < 1:
		m.begins = ""
		return m
	}
	return moments{begins: m.begins}
}

// daggersSlip hears an enemy that slips on a button, and Little Boo's late
// cut: the server tells both as harm from the ground.
func daggersSlip(d *director, g *game, e proto.Event) {
	h, ok := e.(proto.Hurt)
	if !ok || h.Cause != proto.CauseSpot || h.Harm <= 0 || g.things[h.ID] == nil {
		return
	}
	at, now := g.things[h.ID].pos, g.sclock.server(g.now())
	late := false
	for _, s := range g.spots {
		if s.Family != progress.TwinDaggers || s.Who != h.By || now < s.From-shotHitWindow || now > s.Until+shotHitWindow {
			continue
		}
		if s.Skill == daggersButtons && !s.Patch && flatDist(at, s.At) < s.Radius+spotMargin {
			d.later(g, progress.TwinDaggers.ID()+".button_slip_hit", at)
			return
		}
		late = late || s.Skill == daggersBoo && s.Radius < 1
	}
	if late {
		d.later(g, progress.TwinDaggers.ID()+".little_boo_hit", at)
	}
}

func flatDist(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }

var (
	shyViolet = rl.NewColor(0x9B, 0x83, 0xC9, 255)
	shyPaler  = rl.NewColor(0xD9, 0xCD, 0xF2, 255)
	shyLit    = rl.NewColor(0xEB, 0xE3, 0xFB, 255)
	shyNight  = rl.NewColor(0x2A, 0x21, 0x40, 255)
	shyCheek  = rl.NewColor(0xE7, 0xA3, 0xC4, 255)
	cutGold   = rl.NewColor(0xE6, 0xB8, 0x4C, 255)
)

// The looks of a cross at a hit, for spotLook.look with no skill's place.
const (
	cutCross  = "cut"  // a cut: gold with a violet edge
	booCross  = "late" // what Little Boo or a button did: violet
	cardCross = "card" // a Calling Card that pops: gold and very large
)

// daggersHear puts a cross on what a keeper's daggers hit, and lets the
// player's own body hop in Burglar's Dance. Nothing is kept from others.
func daggersHear(g *game, e proto.Event) bool {
	switch e := e.(type) {
	case proto.Hurt:
		g.daggerCross(e)
	case proto.Spot:
		if e.Who != me || e.Family != progress.TwinDaggers || !e.Patch || !(e.Length > 0) || !finite(e.Yaw, e.Length) || g.flying || g.downed() {
			break
		}
		k := combat.Of(e.Family).Pick(e.Skill)
		if k == nil {
			break
		}
		if d, ok := combat.Own[combat.Dance](k); ok {
			g.stepping = combat.MoveStep(d.Hop(min(e.Length, 2*d.Within)), e.Yaw)
		}
	}
	return false
}

// crossLasts is how long a cross at a hit is seen, in seconds.
const crossLasts = 0.28

func (g *game) daggerCross(e proto.Hurt) {
	t := g.things[e.ID]
	if t == nil || e.Harm <= 0 || e.Cause != proto.CauseBlow && e.Cause != proto.CauseSpot {
		return
	}
	var from [3]float64
	if o := g.others[e.By]; e.By == me && g.fight.Weapon().Kind == progress.TwinDaggers {
		from = g.player.Pos
	} else if o != nil && o.weapon == progress.TwinDaggers {
		from = o.pos
	} else {
		return
	}
	at := t.pos
	if t.beast != nil {
		at = t.beast.shown
	}
	look := spotLook{family: progress.TwinDaggers, look: cutCross, radius: 0.55, id: e.ID + e.Health, at: at, yaw: math.Atan2(at[2]-from[2], at[0]-from[0])}
	lasts := crossLasts
	if e.Cause == proto.CauseSpot {
		look.look = booCross
		for _, s := range g.spots {
			if s.Chase == e.ID && s.Who == e.By && twistID(s.Family, s.Twist) == "calling_card" {
				look.look, look.radius, lasts = cardCross, 1.5, 0.5
			}
		}
	}
	now := g.sclock.server(g.now())
	g.blowSpots = append(g.blowSpots, blowSpot{look: look, who: e.By, from: now, until: now + lasts})
}

// ofDaggers gives how far a look that lasts has come in and gone out: grown
// goes from 0 to 1 in the first moment, and left from 1 to 0 in the last.
func (s spotLook) ofDaggers(in, out float64) (grown, left float64) {
	if s.still {
		return 1, 1
	}
	grown, left = 1, 1
	if in > 0 {
		grown = max(0, min(1, s.age/in))
	}
	if s.life > 0 && out > 0 {
		left = max(0, min(1, (s.life-s.age)/out))
	}
	return grown, left
}

// drawDaggers draws one of the daggers' spots.
func drawDaggers(s spotLook) bool {
	if s.aimed || s.mix != "" {
		return false
	}
	if s.skill == 0 {
		drawCross(s)
		return true
	}
	k := combat.Of(progress.TwinDaggers).Pick(s.skill)
	if k == nil {
		return false
	}
	switch k.ID {
	case "behind_you":
		if s.length > 0 {
			drawRunCopies(s)
			return true
		}
		if s.look == "calling_card" && s.patch {
			drawCard(s)
			return true
		}
	case "slip_away":
		switch {
		case s.length > 0:
			drawRunCopies(s)
		case s.tw.follow:
			drawCoatOn(s)
		case s.radius < 1:
			drawCoat(s)
		case s.look == "moth_coat":
			drawMoths(s)
		default:
			drawCoatHit(s)
		}
		return true
	case "little_boo":
		if s.tw.follow {
			drawLittleBoo(s)
		} else {
			drawBigBoo(s)
		}
		return true
	case "button_toss":
		if s.patch {
			drawBundle(s)
		} else {
			drawButtons(s)
		}
		return true
	case "burglars_dance":
		if s.length > 0 {
			drawHop(s)
			return true
		}
	}
	return false
}

// crossAt draws an upright cross of two bars that faces along f, at a height:
// a pale middle, a body and an edge.
func crossAt(f stand, along, high, r, open float64, edge, body, middle rl.Color) {
	for _, side := range []float64{-1, 1} {
		// The second bar comes a little after the first: snip, snap.
		u := max(0, min(1, open*2-(side+1)/2))
		if u == 0 {
			continue
		}
		bar := func(from, to, w float64, near float64, col rl.Color) {
			for _, along := range []float64{along - near, along + near} { // the same from both sides
				a, m, b := f.p(along, side*from, high+from), f.p(along, side*(from+to)/2, high+(from+to)/2), f.p(along, side*to, high+to)
				rl.DrawCylinderEx(m, a, float32(w), 0, 4, col)
				rl.DrawCylinderEx(m, b, float32(w), 0, 4, col)
			}
		}
		to := -r + 2*r*u
		bar(-r, to, r*0.24, 0, edge)
		bar(-r*0.9, max(-r*0.9, to*0.9), r*0.17, r*0.08, body)
		bar(-r*0.75, max(-r*0.75, to*0.75), r*0.08, r*0.18, middle)
	}
}

// drawCross draws the cross at a hit, on the near side of what was hit.
func drawCross(s spotLook) {
	u := s.share(0.5)
	open, r := min(1, u/0.3), s.radius*(1-0.5*max(0, u-0.6)/0.4)
	f := bearing(s.at, s.yaw)
	solidly(func() {
		switch s.look {
		case booCross:
			crossAt(f, -0.75, 1.05, r, open, shyViolet, shyPaler, iceWhite)
		case cardCross:
			crossAt(f, -0.8, 1.7, r, open, shyViolet, cutGold, partCream)
			for i := range 8 {
				a := float64(i) * math.Pi / 4
				ball(f.p3(-0.8, r*(0.7+0.7*u)*math.Cos(a), 1.7+r*(0.7+0.7*u)*math.Sin(a)), 0.09*(1-u), []rl.Color{cutGold, shyPaler}[i%2])
			}
		default:
			crossAt(f, -0.75, 1.05, r, open, shyViolet, cutGold, partCream)
		}
	})
}

// p3 is p as a place in the world.
func (f stand) p3(along, right, up float64) [3]float64 {
	return [3]float64{f.at[0] + along*f.cos - right*f.sin, f.at[1] + up, f.at[2] + along*f.sin + right*f.cos}
}

// drawCard draws the cross that floats over the head of who has a Calling
// Card on, till a friend's hit makes it pop.
func drawCard(s spotLook) {
	turn := 1.6 * s.age
	if s.still {
		turn = 0.6
	}
	f := bearing(s.at, turn)
	bob := 0.06 * math.Sin(3*s.age)
	grown, left := s.ofDaggers(0.15, 0.2)
	drawRingBand(s.at, s.radius-0.08, s.radius+0.02, faint(cutGold, uint8(200*left)))
	solidly(func() {
		crossAt(f, 0, 2.6+bob, 0.34*grown*max(0.3, left), 1, shyViolet, cutGold, partCream)
	})
}

// box draws a box in a stand: along, right and up from the first corner to
// the second, its sides a little darker than its top.
func (f stand) box(a, b [3]float64, col rl.Color) {
	at := func(i, j, k int) rl.Vector3 {
		c := [2][3]float64{a, b}
		return f.p(c[i][0], c[j][1], c[k][2])
	}
	quad(at(0, 0, 1), at(0, 1, 1), at(1, 1, 1), at(1, 0, 1), col)
	quad(at(0, 0, 0), at(0, 1, 0), at(0, 1, 1), at(0, 0, 1), shaded(col, 0.9))
	quad(at(1, 0, 0), at(1, 1, 0), at(1, 1, 1), at(1, 0, 1), shaded(col, 0.9))
	quad(at(0, 0, 0), at(1, 0, 0), at(1, 0, 1), at(0, 0, 1), shaded(col, 0.8))
	quad(at(0, 1, 0), at(1, 1, 0), at(1, 1, 1), at(0, 1, 1), shaded(col, 0.8))
}

// The ways a copy stands.
const (
	copyRuns = iota
	copyLeaps
	copyBows
)

// drawCopy draws one copy of a keeper: one flat violet shape, that goes from
// the feet up. gone is how much of it has.
func drawCopy(at [3]float64, yaw float64, way int, strong, gone float64) {
	if gone >= 1 || strong <= 0 {
		return
	}
	f := bearing(at, yaw)
	col := faint(shyViolet, uint8(165*strong))
	cut := 2.1 * gone
	limb := func(a, b [3]float64, w float64) {
		if a[2] < b[2] {
			a, b = b, a // a is the upper end
		}
		if a[2] <= cut {
			return
		}
		if b[2] < cut {
			t := (a[2] - cut) / max(1e-6, a[2]-b[2])
			for i := range b {
				b[i] = a[i] + (b[i]-a[i])*t
			}
		}
		rl.DrawCylinderEx(f.p(b[0], b[1], b[2]), f.p(a[0], a[1], a[2]), float32(w), float32(w), 4, col)
	}
	hip, neck, up := [3]float64{0, 0, 0.75}, [3]float64{0.12, 0, 1.4}, 0.0
	switch way {
	case copyLeaps:
		up, hip, neck = 0.35, [3]float64{0, 0, 1.0}, [3]float64{0.08, 0, 1.65}
	case copyBows:
		neck = [3]float64{0.62, 0, 1.0}
	case copyRuns:
		neck = [3]float64{0.4, 0, 1.28}
	}
	head := [3]float64{neck[0] + 0.12, 0, neck[2] + 0.24}
	if way == copyBows {
		head = [3]float64{neck[0] + 0.26, 0, neck[2] - 0.05}
	}
	limb(hip, neck, 0.24)
	limb(neck, head, 0.22)
	if head[2]+0.16 > cut { // the hat stays on
		brim, crown := head, head
		brim[2] += 0.16
		crown[2] += 0.38
		rl.DrawCylinderEx(f.p(brim[0], 0, brim[2]), f.p(brim[0], 0, brim[2]+0.05), 0.42, 0.42, 8, col)
		rl.DrawCylinderEx(f.p(brim[0], 0, brim[2]+0.05), f.p(crown[0], 0, crown[2]), 0.24, 0.2, 8, col)
	}
	for _, side := range []float64{-1, 1} {
		foot, hand := [3]float64{0.45 * side, 0.13 * side, 0.02 + up}, [3]float64{neck[0] + 0.3*side, 0.42 * side, 0.95 + up}
		shoulder := [3]float64{neck[0] - 0.05, 0.27 * side, neck[2] - 0.06}
		tip := [3]float64{hand[0] + 0.45, hand[1], hand[2] + 0.12}
		switch way {
		case copyLeaps:
			foot[0], foot[2] = 0.5*side, 0.45+0.15*side
			hand = [3]float64{0.15, 0.45 * side, 2.1}
			tip = [3]float64{0.22, 0.5 * side, 2.6}
		case copyBows:
			foot[0], hand = 0.1*side, [3]float64{0.45 - 0.75*(side+1)/2, 0.35 * side, 0.7 + 0.4*(side+1)/2}
			tip = [3]float64{hand[0] - 0.1, hand[1], hand[2] + 0.4}
		}
		hipAt := [3]float64{hip[0], 0.13 * side, hip[2]}
		limb(hipAt, foot, 0.13)
		limb(shoulder, hand, 0.1)
		limb(hand, tip, 0.05)
	}
}

// drawRunCopies draws the copies a run leaves, the first where it began and
// never more than four.
func drawRunCopies(s spotLook) {
	n := max(2, min(4, int(s.length/1.4)))
	f := bearing(s.at, s.yaw)
	for i := range n {
		along := s.length * (float64(i) + 0.2) / float64(n)
		age := s.age - 0.26*along/s.length
		if s.still {
			age = 0.3
		}
		if age < 0 {
			continue
		}
		gone := max(0, (age-0.25)/0.6)
		drawCopy(f.p3(along, 0, 0), s.yaw, copyRuns, 0.6+0.4*float64(i)/float64(n), gone)
	}
}

// drawHop draws one hop of Burglar's Dance: the copy left where it began and
// the arc to where it goes. The whole gang's copies stay, leap once more
// with the last tap, and bow.
func drawHop(s spotLook) {
	at, way, gone, lift := s.at, copyLeaps, 0.0, 0.0
	t := s.age
	if s.still {
		t = 0.4
	}
	const fades = 0.45 // seconds
	left := s.life - t
	if s.look == "the_whole_gang" {
		// proto tells its end, 0.9 s after they all land.
		switch u := left - 0.9; {
		case u > 0 && u < 0.3:
			lift = 1.1 * math.Sin(math.Pi*(0.3-u)/0.3)
		case u <= 0:
			way = copyBows
		}
	}
	if !s.still && left < fades {
		gone = 1 - left/fades
	}
	drawCopy(up(at, lift), s.yaw, way, 1, gone)
	if way == copyBows || t > 0.5 {
		return
	}
	f := bearing(s.at, s.yaw)
	high := 0.8 + 0.12*s.length
	p := func(u float64) rl.Vector3 { return f.p(s.length*u, 0, 1+4*high*u*(1-u)) }
	const steps = 10
	for i := range steps {
		a, b := float64(i)/steps, float64(i+1)/steps
		if !s.still && t < 0.16*b {
			break
		}
		beam(p(a), p(b), float32(0.03+0.07*b), faint(shyPaler, uint8(200*max(0, 1-t/0.5))))
	}
}

// coatShape draws the empty coat: shoulders, two hanging sleeves, a skirt and
// a hat that stays up with nobody under it. droop takes it down, 0 to 1.
func coatShape(f stand, droop, lean float64, col rl.Color) {
	h := 1 - 0.75*droop
	box := func(a, b [3]float64, c rl.Color) {
		a[2], b[2] = a[2]*h, b[2]*h
		a[0], b[0] = a[0]+lean*a[2], b[0]+lean*b[2]
		f.box(a, b, c)
	}
	box([3]float64{-0.2, -0.34, 0.25}, [3]float64{0.2, 0.34, 0.8}, shaded(col, 0.93))
	box([3]float64{-0.17, -0.3, 0.8}, [3]float64{0.17, 0.3, 1.42}, col)
	for _, side := range []float64{-1, 1} {
		a, b := side*0.32, side*0.5
		box([3]float64{-0.12, min(a, b), 0.72}, [3]float64{0.12, max(a, b), 1.38}, shaded(col, 0.96))
		// A collar that stands up, and two buttons left on.
		box([3]float64{0.08, min(side*0.06, side*0.24), 1.42}, [3]float64{0.17, max(side*0.06, side*0.24), 1.56}, shaded(col, 0.9))
		box([3]float64{0.17, side*0.1 - 0.04, 1.1}, [3]float64{0.22, side*0.1 + 0.04, 1.18}, cutGold)
	}
	box([3]float64{-0.38, -0.38, 1.76}, [3]float64{0.38, 0.38, 1.82}, shaded(col, 0.9))
	box([3]float64{-0.22, -0.22, 1.82}, [3]float64{0.22, 0.22, 2.04}, col)
	box([3]float64{-0.23, -0.23, 1.82}, [3]float64{0.23, 0.23, 1.88}, shyViolet)
}

func drawCoat(s spotLook) {
	_, left := s.ofDaggers(0, 0.5)
	f := bearing(s.at, s.yaw)
	drawRingBand(s.at, 0.5, 0.58, faint(shyPaler, 150))
	for _, side := range []float64{-0.18, 0.18} { // the heels left two lines
		quad(f.p(-1.6, side-0.05, spotLift), f.p(-0.3, side-0.05, spotLift), f.p(-0.3, side+0.05, spotLift), f.p(-1.6, side+0.05, spotLift), faint(partCream, uint8(170*left)))
	}
	sway := 0.04 * math.Sin(4*s.age)
	if s.still {
		sway = 0
	}
	solidly(func() { coatShape(f, 1-left, sway, shyPaler) })
}

// drawCoatOn draws the coat back on its keeper: open in front, so that it
// hides neither them nor their own view.
func drawCoatOn(s spotLook) {
	_, left := s.ofDaggers(0, 0.3)
	f := bearing(s.at, s.yaw)
	drawRingBand(s.at, 0.62, 0.72, faint(shyPaler, uint8(220*left)))
	const n = 10
	for i := range n {
		a := s.yaw + 0.5 + (2*math.Pi-1)*float64(i)/n
		b := a + (2*math.Pi-1)/n
		lo, hi := 0.25+0.1*float64(i%2), 1.15
		quad(v3(up(round(f.at, a, 0.62), lo)), v3(up(round(f.at, b, 0.62), lo)), v3(up(round(f.at, b, 0.46), hi)), v3(up(round(f.at, a, 0.46), hi)), faint([]rl.Color{shyPaler, shyViolet}[i%2], uint8(120*left)))
	}
}

// drawCoatHit draws a blow on a coat: patches fly, and nobody is in it.
func drawCoatHit(s spotLook) {
	u := s.share(0.4)
	solidly(func() {
		for i := range 12 {
			a := 6.28 * emberScatter(i, float64(s.id%5))
			at := up(round(s.at, a, 0.3+1.2*u*(0.4+0.6*emberScatter(i, 2))), 1.1+0.7*emberScatter(i, 3)+0.9*u-1.4*u*u)
			w := float32(0.2 * (1 - u))
			rl.DrawCube(v3(at), w, w, w, []rl.Color{shyPaler, shyViolet, partCream}[i%3])
		}
	})
	drawRingBand(s.at, s.radius*u-0.05, s.radius*u+0.05, faint(shyPaler, uint8(220*(1-u))))
}

// drawMoths draws the moths that fly out of a coat that was hit, large and
// slow enough to see that they are moths.
func drawMoths(s spotLook) {
	grown, left := s.ofDaggers(0.25, 0.4)
	drawRingBand(s.at, s.radius-0.07, s.radius+0.05, faint(friendGold, uint8(230*left)))
	drawRingBand(s.at, 0, s.radius, faint(shyPaler, uint8(50*left)))
	t := s.age
	if s.still {
		t = 0.5
	}
	solidly(func() {
		for i := range 18 {
			way := float64(1 - 2*(i%2))
			a := 6.28*emberScatter(i, 1) + way*t*(1+emberScatter(i, 4))
			at := up(round(s.at, a, grown*s.radius*(0.25+0.7*emberScatter(i, 2))), 0.5+1.5*emberScatter(i, 3)+0.15*math.Sin(5*t+float64(i)))
			drawMoth(at, a+way*math.Pi/2, 0.27*left, math.Sin(14*t+2*float64(i)), []rl.Color{shyPaler, cutGold, shyViolet}[i%3])
		}
	})
}

func drawMoth(at [3]float64, yaw, size, flap float64, col rl.Color) {
	f := bearing(at, yaw)
	lift := size * (0.45 + 0.5*flap)
	for _, side := range []float64{-1, 1} {
		quad(f.p(size*0.5, side*0.02, 0), f.p(size*0.7, side*size, lift), f.p(-size*0.1, side*size*0.95, lift), f.p(-size*0.35, side*0.02, 0), col)
		quad(f.p(0, side*0.02, 0), f.p(-size*0.1, side*size*0.7, lift*0.7), f.p(-size*0.75, side*size*0.5, lift*0.5), f.p(-size*0.5, side*0.02, 0), shaded(col, 0.85))
	}
	beam(f.p(-size*0.6, 0, 0), f.p(size*0.6, 0, 0), float32(size*0.12), shyNight)
}

// shyGhost draws Little Boo: a dome with a wavy hem, two large eyes, a blush and
// two short arms. hands says that they are before his eyes; mouth how wide
// it is open.
func shyGhost(f stand, size, wave float64, hands bool, mouth float64) {
	p := func(a, r, u float64) rl.Vector3 { return f.p(a*size, r*size, u*size) }
	bx := func(a, b [3]float64, col rl.Color) {
		for i := range a {
			a[i], b[i] = a[i]*size, b[i]*size
		}
		f.box(a, b, col)
	}
	rl.DrawCylinderEx(p(0, 0, 0.25), p(0, 0, 0.8), float32(0.44*size), float32(0.42*size), 10, shyPaler)
	rl.DrawCylinderEx(p(0, 0, 0.8), p(0, 0, 1.0), float32(0.42*size), float32(0.32*size), 10, shyLit)
	rl.DrawCylinderEx(p(0, 0, 1.0), p(0, 0, 1.12), float32(0.32*size), float32(0.14*size), 10, shyLit)
	rl.DrawCylinderEx(p(0, 0, 1.1), p(-0.05, 0, 1.28), float32(0.05*size), float32(0.08*size), 6, shyPaler) // a wisp on top
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		c, d := 0.32*math.Cos(a), 0.32*math.Sin(a)
		rl.DrawCylinderEx(p(c, d, 0.3), p(c*0.9-0.06, d*0.9, 0.04+0.05*math.Sin(wave+2*a)), float32(0.15*size), float32(0.05*size), 6, shyViolet)
	}
	for _, side := range []float64{-1, 1} {
		if hands { // too shy to look
			bx([3]float64{0.38, side*0.17 - 0.12, 0.62}, [3]float64{0.52, side*0.17 + 0.12, 0.88}, iceWhite)
		} else {
			bx([3]float64{0.36, side*0.17 - 0.07, 0.62}, [3]float64{0.45, side*0.17 + 0.07, 0.86}, shyNight)
			bx([3]float64{0.44, side*0.17 - 0.03, 0.77}, [3]float64{0.47, side*0.17 + 0.04, 0.84}, iceWhite)
			rl.DrawCylinderEx(p(0.05, side*0.4, 0.55), p(0.25, side*0.62, 0.62+0.08*math.Sin(wave+side)), float32(0.1*size), float32(0.07*size), 6, shyPaler)
		}
		bx([3]float64{0.36, side*0.32 - 0.06, 0.5}, [3]float64{0.41, side*0.32 + 0.06, 0.58}, shyCheek)
	}
	bx([3]float64{0.37, -0.05 - 0.07*mouth, 0.5 - 0.16*mouth}, [3]float64{0.45, 0.05 + 0.07*mouth, 0.56}, shyNight)
}

// drawLittleBoo draws him beside his keeper, or the friend whose hand he
// holds: eyes covered first, then a peep. A gold ring says whose he is.
func drawLittleBoo(s spotLook) {
	grown, left := s.ofDaggers(0.25, 0.35)
	t := s.age
	if s.still {
		t = 1
	}
	f := bearing(s.at, s.yaw)
	at := f.p3(1.3, 1.25, 0.75+0.1*math.Sin(2.6*t))
	drawRingBand([3]float64{at[0], s.at[1], at[2]}, 0, 0.35, faint(shyViolet, 110))
	size := 0.95 * grown * left
	if size <= 0.02 {
		return
	}
	solidly(func() {
		shyGhost(bearing(at, s.yaw-2.6), size, 4*t, t < 0.6, 0) // he looks round at his friend
		if s.look == "hold_my_hand" {                           // hand in hand
			g := bearing(s.at, s.yaw)
			beam(v3(up(at, 0.55*size)), g.p(0.1, 0.4, 0.95), 0.06, shyPaler)
		}
	})
}

// drawBigBoo draws his Boo!: for a moment the smallest ghost is the largest.
func drawBigBoo(s spotLook) {
	u := s.share(0.45)
	size := 2.1 * math.Min(1, u/0.18) * math.Min(1, (1-u)/0.2)
	for i := range 3 {
		if r := s.radius * (1.25*u - 0.18*float64(i)); r > 0.2 && r <= s.radius {
			drawRingBand(s.at, r-0.09, r+0.09, faint([]rl.Color{friendGold, shyPaler, shyViolet}[i], uint8(230*(1-u))))
		}
	}
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, friendGold)
	if size <= 0.05 {
		return
	}
	solidly(func() {
		f := bearing(up(s.at, 0.5), s.yaw+math.Pi*(0.25+2*u)) // once round: at everybody
		shyGhost(f, size, 12*u, false, 1)
		for i := range 10 {
			a := float64(i) * math.Pi / 5
			from, to := round(s.at, a, 1.3), round(s.at, a, 1.3+0.5+0.5*u)
			rl.DrawCylinderEx(v3(up(from, 1.6)), v3(up(to, 1.7)), 0.07, 0, 4, []rl.Color{cutGold, shyPaler}[i%2])
		}
	})
}

// button draws a coat button: a thick disc with a rim and four holes. It
// lies flat, or stands on its edge along f.
func button(f stand, r float64, stands bool, face, rim rl.Color) {
	p := func(a, b, thick float64) rl.Vector3 { // a and b on its face
		if stands {
			return f.p(a, thick, b)
		}
		return f.p(a, b, thick)
	}
	const half = 0.07
	rl.DrawCylinderEx(p(0, 0, -half), p(0, 0, half), float32(r), float32(r), 12, rim)
	rl.DrawCylinderEx(p(0, 0, -half-0.015), p(0, 0, half+0.015), float32(r*0.76), float32(r*0.76), 12, face)
	for i := range 4 {
		sin, cos := math.Sincos(float64(i)*math.Pi/2 + math.Pi/4)
		a, b := cos*r*0.32, sin*r*0.32
		rl.DrawCylinderEx(p(a, b, -half-0.03), p(a, b, half+0.03), float32(r*0.13), float32(r*0.13), 6, shyNight)
	}
}

// drawButtons draws the buttons on the ground in their gold circle. They
// come down with a bounce and roll away at the end. With Needle and Thread a
// thread goes from one to the next, and then pulls tight.
func drawButtons(s spotLook) {
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 45))
	drawRingBand(s.at, s.radius-0.07, s.radius+0.07, friendGold)
	grown, left := s.ofDaggers(0.22, 0.4)
	const n = 22
	place := func(i int) [3]float64 {
		// Evenly over the circle, as seeds in a flower.
		a := 2.39996*float64(i) + float64(s.id%7)
		return round(s.at, a, s.radius*0.93*math.Sqrt((float64(i)+0.6)/n))
	}
	solidly(func() {
		for i := range n {
			at := place(i)
			drop := 0.0
			if !s.still {
				late := max(0, min(1, s.age/0.22-0.4*emberScatter(i, 1)))
				drop = 1.6*(1-late) + 0.25*math.Abs(math.Sin(9*s.age+float64(i)))*max(0, 1-s.age/0.6)
			}
			r := (0.27 + 0.1*emberScatter(i, 2)) * grown * left
			stands := i%3 == 0 // on their edge, to be seen in high grass
			lift := 0.14
			if stands {
				lift = r + 0.04
			}
			if r > 0.02 {
				button(bearing(up(at, lift+drop), 6.28*emberScatter(i, 3)), r, stands, []rl.Color{shyPaler, iceWhite, shyViolet}[i%3], shyViolet)
			}
		}
		if s.look != "needle_and_thread" {
			return
		}
		d, ok := daggerPart[combat.Needle]("needle_and_thread")
		if !ok || s.age > d.After && !s.still {
			return
		}
		sewn := s.age / d.After
		if s.still {
			sewn = 1
		}
		for i := range n - 1 { // a gold zigzag
			if float64(i)/float64(n-1) > sewn {
				break
			}
			a, b := place((i*5)%n), place((i*5+5)%n)
			beam(v3(up(a, 0.22)), v3(up(b, 0.22)), 0.035, cutGold)
		}
	})
}

// drawBundle draws the thread round who is sewn up, and the needle.
func drawBundle(s spotLook) {
	grown, left := s.ofDaggers(0.15, 0.25)
	r := s.radius * (1.6 - 0.6*grown)
	solidly(func() {
		const n = 40
		p := func(i int) [3]float64 {
			return up(round(s.at, float64(i)*0.5, r), 0.25+1.2*float64(i)/n)
		}
		for i := range int(n * left) {
			beam(v3(p(i)), v3(p(i+1)), 0.045, cutGold)
		}
		if left == 1 {
			end := p(n)
			tip := up(round(end, 1.8, 0.7), 0.5)
			rl.DrawCylinderEx(v3(end), v3(tip), 0.06, 0.01, 6, iceWhite)
		}
	})
}

// daggerPart gives an own part of the skill a Twist of the daggers makes.
func daggerPart[T combat.Part](id string) (T, bool) {
	w := combat.Of(progress.TwinDaggers)
	for at := range progress.TwistMastery + 1 {
		for c, t := range w.Choices(at) {
			if t.ID == id {
				return combat.Own[T](w.Twisted(daggerPick(at, c+1)).Pick(t.Skill))
			}
		}
	}
	var none T
	return none, false
}

func daggerPick(at, choice int) (tw progress.Twists) {
	if at < len(tw.Picks) {
		tw.Picks[at] = uint8(choice)
	} else {
		tw.Mastery = uint8(choice)
	}
	return tw
}

// drawLuckyButton draws a gold button of a Lucky Button, large, on its edge
// and turning, for whoever wants it.
func drawLuckyButton(l laidLook, now float64) bool {
	if l.what != proto.LaidPickup {
		return false
	}
	const r = 0.5
	drawRingBand(l.at, 0.42, 0.52, friendGold)
	f := bearing(up(l.at, r+0.18+0.07*math.Sin(3*now)), 0.8+1.5*now)
	solidly(func() { button(f, r, true, partCream, cutGold) })
	return true
}

// showDaggers stages what the server tells of the daggers' own parts for a
// picture: -skill-fx slip-away, or twist-boo.
func showDaggers(g *game, s *combat.Skill, place int) bool {
	yaw := g.turned
	at := func(d, right float64) [3]float64 {
		p := bearing(g.player.Pos, yaw).p3(d, right, 0)
		if y, ok := floorNear(g.valley, int(math.Floor(p[0])), int(math.Floor(p[2])), p[1]); ok && math.Abs(float64(y)-p[1]) < 1.5 {
			p[1] = float64(y)
		}
		return p
	}
	look, id := 0, ""
	if s.Twist.Choice != 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
		id = twistID(progress.TwinDaggers, look)
	}
	n := 1<<30 + 900
	now := func() float64 { return g.sclock.server(g.now()) }
	tell := func(e proto.Spot, ago, lasts float64) {
		n++
		e.ID, e.Who, e.Family, e.Skill, e.Twist, e.From, e.Until = n, me, progress.TwinDaggers, place, look, now()-ago, now()-ago+lasts
		g.learnSpot(e)
	}
	foe := func(d, right float64) int {
		n++
		g.sees(proto.Thing{ID: n, Kind: proto.Sproutling, Pos: at(d, right), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return n
	}
	hit := func(id, cause int) {
		g.daggerCross(proto.Hurt{ID: id, By: me, Harm: 10, Health: 50, Cause: cause})
		if i := len(g.blowSpots) - 1; i >= 0 {
			b := &g.blowSpots[i]
			b.from -= 0.7 * (b.until - b.from) // wide open
		}
	}
	circle := func(d, right, r float64) proto.Spot {
		return proto.Spot{At: at(d, right), Radius: r, Yaw: yaw, Patch: true}
	}
	seconds := s.Act.HitTime() + 0.1
	if s.ID == "burglars_dance" && id == "the_whole_gang" {
		seconds += 0.12
	}
	g.showClip(s, place, seconds)
	switch s.ID {
	case "behind_you":
		tell(proto.Spot{At: at(-5.4, 0.3), Length: 5.4, Width: 1, Yaw: yaw, Patch: true}, 0.3, 1.2)
		o := foe(2, 0.4)
		switch id {
		case "calling_card":
			e := circle(2, 0.4, 0.8)
			e.Chase = o
			tell(e, 1, 4)
			hit(foe(2.8, -2.2), proto.CauseBlow)
			p := foe(4.4, 2.4)
			e.Chase, e.At = p, at(4.4, 2.4)
			tell(e, 1, 4)
			hit(p, proto.CauseSpot)
		default:
			hit(o, proto.CauseBlow)
		}
	case "slip_away":
		foe(4.6, 0.3)
		c, _ := combat.Own[combat.EmptyCoat](s)
		if id == "moth_coat" {
			tell(circle(3, 0, c.Moths.Radius), 0.7, c.Moths.Wander)
			break
		}
		tell(circle(3, 0, 0.8), 0.6, c.Seconds)
		if id == "forgot_my_hat" {
			e := circle(0, 0, 0.8)
			e.Follow = me
			tell(e, 0.3, 3)
			tell(proto.Spot{At: at(-4, 0), Length: 4, Width: 1, Yaw: yaw, Patch: true}, 0.3, 1.2)
		} else {
			tell(circle(3, 0, 1.5), 0.12, 0.4)
		}
	case "little_boo":
		o := foe(2.1, -0.3)
		if id == "boo" {
			tell(circle(2.6, 1.6, 3), 0.35, 0.8)
			break
		}
		e := circle(0, 0, 0.8)
		if id == "hold_my_hand" {
			e = circle(3, 1.4, 0.8) // where a friend stands
		} else {
			e.Follow = me
			tell(e, 1, 6)
			hit(o, proto.CauseSpot)
			break
		}
		tell(e, 1, 6)
		if i := len(g.spots) - 1; i >= 0 {
			g.spots[i].Follow = 1 << 20 // nobody: it stays where it was told
		}
	case "button_toss":
		foe(5, 0.6)
		foe(5.6, -0.8)
		ago := 1.0
		if id == "needle_and_thread" {
			ago = 0.55
		}
		tell(proto.Spot{At: at(5, 0), Radius: s.Spot.Radius, Yaw: yaw}, ago, s.Spot.Seconds)
		if id == "needle_and_thread" {
			tell(circle(5.2, 0, 1.2), 0.5, 2)
		}
		if d, ok := combat.Own[combat.GoldButtons](s); ok {
			for i := range d.Count {
				p := round(at(5, 0), yaw+math.Pi/4+math.Pi/2*float64(i), 1.8)
				n++
				g.learnLaid(proto.Laid{ID: n, Who: me, What: proto.LaidPickup, Type: progress.TwinDaggers, Skill: place, Twist: look, Pos: p, Size: [3]float64{0.6, 0.6, 0.6}, Count: 1, From: now() - 1, Until: now() + 9})
				if l := g.parts.laid[n]; l != nil {
					l.heard = now() - 1
				}
			}
		}
	case "burglars_dance":
		d, ok := combat.Own[combat.Dance](s)
		if !ok {
			return false
		}
		from := [2]float64{-0.6, -2.6}
		for i, p := range [][2]float64{{2.6, -3.2}, {5.4, -1.2}, {4.6, 2.4}, {1.8, 1.8}} {
			hit(foe(p[0]+0.5, p[1]), proto.CauseBlow)
			a, b := at(from[0], from[1]), at(p[0], p[1])
			lasts, ago := shadeSeen, 0.12+0.13*float64(3-i)
			if d.Encore > 0 {
				lasts, ago = shadeSeen+0.15, 0.15
			}
			tell(proto.Spot{At: a, Length: math.Hypot(b[0]-a[0], b[2]-a[2]), Width: 1, Yaw: math.Atan2(b[2]-a[2], b[0]-a[0]), Patch: true}, ago, lasts)
			from = p
		}
	default:
		return false
	}
	g.warmAbilities(0.4)
	return true
}

// shadeSeen is how long a copy stays, in seconds, as the server tells it.
const shadeSeen = 0.9
