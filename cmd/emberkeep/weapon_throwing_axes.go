package main

import (
	"math"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Throwing Axes look (#469, docs/storyboards/throwing-axes.md).
// Steel and copper are what things are made of; all the light is gold and
// cream. A cleaver turns slowly enough to read its square blade.

// Its skills' places.
const (
	cleaverBack = 1 + iota
	cleaverSide
	cleaverChops
	cleaverPans
	cleaverStorm
)

var _ = lookAs(weaponLook{
	of:    progress.ThrowingAxes,
	tag:   "Throw & Whistle · Far Away",
	about: "The Cook has stopped asking for them back.",
	make: func(n figure.Grown, upload bool) weaponMade {
		stage := figure.StagePlain
		switch n {
		case figure.GrownFine:
			stage = figure.StageBrass
		case figure.GrownGrand:
			stage = figure.StageGold
		}
		items := figure.ThrowingAxesItems(stage, upload)
		return weaponMade{main: items[0], off: items[1]}
	},
	shot: "cleaver_spin",
	skills: map[string]skillLook{
		"come_back":     {},
		"sidestep_toss": {burst: "cleaver_drop"},
		"chop_chop":     {pin: "cleaver_glint"},
		"bouncer":       {shot: "cleaver_pan", burst: "cleaver_bong"},
		"kitchen_storm": {spot: "cleaver_storm", burst: "cleaver_bonk"},
	},
	drawShot: drawCleaver,
	drawSpot: drawKitchen,
	steps:    cleaverSteps,
	hears:    cleaverHears,
	show:     cleaverShow,
	sounds: weaponSounds{
		onHurt: map[string]bool{"chop_chop": true},
		shot:   cleaverHeard,
		turned: map[int]string{proto.ShotSticks: "throwing_axes.toss_end", proto.ShotCaught: "throwing_axes.come_back_end"},
	},
})

// cleaverHeard: every cleaver whirrs as a tossed one does.
func cleaverHeard(_ string, s shotLook, m moments) moments {
	if s.skill > 0 && s.skill != cleaverPans {
		m.goes = progress.ThrowingAxes.ID() + ".toss_travel"
	}
	return m
}

// cleaverSteps slides the player to the side they walk, as the server knows
// that they will be.
func cleaverSteps(g *game, s *combat.Skill) {
	if c, ok := combat.Own[combat.CleaverSlide](s); ok {
		g.stepping = c.Step(g.blowYaw, g.moveWas[1])
	}
}

// eggHat is how high the head is that an egg sits on, by its spot's number.
type eggHat struct {
	id   int
	high float64
}

// eggHats are those of the last eggs: drawing them knows no creature.
var eggHats [64]atomic.Pointer[eggHat]

// cleaverHears measures the head each egg lands on.
func cleaverHears(g *game, e proto.Event) bool {
	s, ok := e.(proto.Spot)
	if !ok || s.Family != progress.ThrowingAxes || s.Skill != cleaverPans || s.Chase <= 0 {
		return false
	}
	if t := g.things[s.Chase]; t != nil && t.beast != nil {
		high := t.beast.top
		if high <= 0 && t.beast.kind != nil { // not posed yet
			high = t.beast.kind.Tall - t.beast.kind.Stand
		}
		eggHats[uint(s.ID)%uint(len(eggHats))].Store(&eggHat{s.ID, high})
	}
	return false
}

// eggHigh gives how high over the feet an egg sits.
func eggHigh(id int) float64 {
	if h := eggHats[uint(id)%uint(len(eggHats))].Load(); h != nil && h.id == id {
		return h.high
	}
	return 1.6
}

// kitchenMade are the things of the kitchen made so far, on the drawing
// thread as weaponsMade are.
var kitchenMade [figure.KitchenThings]*figure.Item

// turnedBy is how a thing in the air is turned, in degrees: its heading,
// how far it leans to a side, and its spin about its own flat side.
type turnedBy struct{ head, lean, spin float64 }

// drawThing draws a held thing about its middle.
func drawThing(it *figure.Item, at rl.Vector3, by turnedBy, size float32) {
	if !withGPU || it == nil {
		return
	}
	rl.DrawRenderBatchActive()
	rl.PushMatrix()
	rl.Translatef(at.X, at.Y, at.Z)
	rl.Rotatef(float32(-by.head), 0, 1, 0)
	rl.Rotatef(float32(by.lean), 1, 0, 0)
	rl.Rotatef(float32(-by.spin), 0, 0, 1)
	rl.Scalef(size, size, size)
	mid := func(i int) float32 { return float32(it.Lo[i]+it.Hi[i]) / 2 }
	(&figure.Display{Item: it, X: -mid(0), Y: float32(it.Lo[1]-it.Hi[1]) / 2, Z: -mid(2), Sun: 1}).Draw()
	rl.PopMatrix()
}

// drawKitchenThing draws one thing of the kitchen about its middle.
func drawKitchenThing(k figure.Kitchen, at rl.Vector3, by turnedBy, size float32) {
	if !withGPU {
		return
	}
	if kitchenMade[k] == nil {
		kitchenMade[k] = figure.KitchenItem(k, true)
	}
	drawThing(kitchenMade[k], at, by, size)
}

// cleaverItem gives the cleaver that flies.
func cleaverItem() *figure.Item {
	m, _ := madeFor(progress.ThrowingAxes, 1)
	return m.main
}

// discLean and discTurn are how far the plane a cleaver turns in leans, and
// how far it is turned from the way it goes, in degrees: who threw it sees a
// disc and not its edge.
const discLean, discTurn = 25.0, 50.0

// drawCleaver draws a cleaver or the pan in flight, and a cleaver that stays
// where it landed until it is whistled home.
func drawCleaver(s shotLook) bool {
	if s.mix == "room_service" {
		drawLidCup(s) // mixes_herb.go
		return true
	}
	head := math.Atan2(s.dir[2], s.dir[0]) + discTurn*math.Pi/180
	at := v3(s.at)
	if s.stuck {
		tilt := 200 + 30*emberScatter(s.id, 1)
		at.Y += 0.16
		drawThing(cleaverItem(), at, turnedBy{head * 180 / math.Pi, 12, tilt}, 1)
		feet := up(s.at, -0.33)
		for _, r := range []float64{0.5, 0.72} {
			drawRingBand(feet, r-0.035, r+0.035, friendGold)
		}
		if s.look == "toss_the_salad" {
			drawLeaves(s, 5, 0.9)
		}
		return true
	}
	if s.stopped >= 0 {
		return true
	}
	// About three turns a second at its own speed, worked out from the way
	// it came, as every game sees it.
	spin := s.gone / 24 * 3 * 360
	big := 0.62
	if s.skill == cleaverPans {
		big = 0.8
		spin = s.gone / 20 * 2.5 * 360
		drawKitchenThing(figure.KitchenPan, at, turnedBy{head * 180 / math.Pi, discLean, spin}, 1.15)
	} else {
		drawThing(cleaverItem(), at, turnedBy{head * 180 / math.Pi, discLean, spin}, 1)
	}
	drawDisc(at, head, big, spin*math.Pi/180)
	if s.look == "toss_the_salad" {
		drawLeaves(s, 7, 1.2)
	}
	return true
}

// drawDisc is the light a thing that turns leaves in the air: two curls of
// gold round it and a faint pane.
func drawDisc(at rl.Vector3, head, r, turn float64) {
	sh, ch := math.Sincos(head)
	sl, cl := math.Sincos(discLean * math.Pi / 180)
	p := func(a, r float64) rl.Vector3 {
		s, c := math.Sincos(a)
		// Along the way, and up it leans to the right.
		along, high := r*c, r*s
		right := high * sl
		return rl.NewVector3(at.X+float32(along*ch-right*sh), at.Y+float32(high*cl), at.Z+float32(along*sh+right*ch))
	}
	const parts = 20
	for i := range parts {
		a0, a1 := -turn+2*math.Pi*float64(i)/parts, -turn+2*math.Pi*float64(i+1)/parts
		if i%10 > 6 {
			continue
		}
		col := friendGold
		if i%10 == 0 {
			col = partCream
		}
		beam(p(a0, r), p(a1, r), 0.035, col)
	}
}

// drawLeaves are some leaves of salad that tumble round a cleaver.
func drawLeaves(s shotLook, n int, wide float64) {
	for i := range n {
		a := 2*math.Pi*emberScatter(s.id*7+i, 1) + s.gone*0.8
		r := wide * (0.35 + 0.65*emberScatter(s.id*7+i, 2))
		sin, cos := math.Sincos(a)
		p := rl.NewVector3(float32(s.at[0]+r*cos), float32(s.at[1]+1.1*emberScatter(s.id*7+i, 3)-0.1), float32(s.at[2]+r*sin))
		col := rl.NewColor(127, 172, 80, 255)
		if i%2 == 0 {
			col = rl.NewColor(207, 227, 164, 255)
		}
		rl.DrawCubeV(p, rl.NewVector3(0.17, 0.05, 0.12), col)
		p.Y += 0.03
		rl.DrawCubeV(p, rl.NewVector3(0.17, 0.02, 0.03), shaded(col, 0.75))
	}
}

// sinkStays is how long a sink that has landed is still seen, in seconds: the
// server's gongRings.
const sinkStays = 0.6

// drawKitchen draws what a spot of the axes has besides its plain gold
// ground, and says whether that is all of it.
func drawKitchen(s spotLook) bool {
	switch {
	case s.aimed || s.heal:
	case s.thick > 0:
		drawKitchenOut(s)
	case s.parry && s.radius < 1.5: // under the feet
		axeSolid(func() {
			drawKitchenThing(figure.KitchenTray, v3(up(s.at, 0.1)), turnedBy{s.yaw * 180 / math.Pi, 90, 0}, 1.1)
		})
		return true
	case s.parry:
		drawParry(s)
		axeSolid(func() {
			drawKitchenThing(figure.KitchenTray, v3(up(s.at, physics.Height+0.75)), turnedBy{s.yaw * 180 / math.Pi, 72, 0}, 1.2)
		})
		return true
	case s.skill == cleaverPans && s.look == "sunny_side_up":
		axeSolid(func() {
			drawKitchenThing(figure.KitchenEgg, v3(up(s.at, eggHigh(s.id)-0.08)), turnedBy{}, 0.8)
		})
		return true
	case s.skill == cleaverPans:
		drawGong(s)
	case s.skill == cleaverStorm && s.patch:
		drawSink(s)
	case s.skill == cleaverStorm:
		drawKitchenStorm(s)
	}
	return false
}

// stormThings are what flies in a storm, in its order.
var stormThings = []figure.Kitchen{figure.KitchenPan, figure.KitchenLid, figure.KitchenLadle, figure.KitchenThings}

// drawStormThing draws the ith thing of a storm; KitchenThings is a cleaver.
func drawStormThing(i int, at rl.Vector3, by turnedBy) {
	if k := stormThings[i%len(stormThings)]; k != figure.KitchenThings {
		drawKitchenThing(k, at, by, 1)
		return
	}
	drawThing(cleaverItem(), at, by, 1)
}

// stormTurn is how long the kitchen takes to go once round, in seconds.
const stormTurn = 1.7

// drawKitchenStorm is the kitchen that flies round its keeper: one ring of it, and
// a second, closer and the other way, in the wide one of the mastery.
func drawKitchenStorm(s spotLook) {
	rings := []float64{s.radius - 0.6}
	if s.radius > 5 {
		rings = append(rings, s.radius-2.7)
	}
	age := s.age
	if s.still {
		age = 0.3
	}
	for n, r := range rings {
		way := float64(1 - 2*n)
		count := 8
		if r < 4 && n > 0 {
			count = 6
		}
		place := func(i int, back float64) rl.Vector3 {
			a := way * (2*math.Pi*(float64(i)/float64(count)+age/stormTurn) - back)
			high := 0.6*physics.Height + 0.55*math.Sin(3*a+float64(i))
			if s.own {
				high += 0.45 // where its keeper sees it pass
			}
			sin, cos := math.Sincos(a)
			return v3([3]float64{s.at[0] + r*cos, s.at[1] + high, s.at[2] + r*sin})
		}
		axeSolid(func() {
			for i := range count {
				a := way * 2 * math.Pi * (float64(i)/float64(count) + age/stormTurn)
				drawStormThing(i+n, place(i, 0), turnedBy{(a + way*math.Pi/2) * 180 / math.Pi, 20, 360*age*1.2 + 70*float64(i)})
			}
		})
		for i := range count {
			const parts = 5
			for j := range parts { // the light behind it
				b0, b1 := 0.16+0.1*float64(j), 0.16+0.1*float64(j+1)
				col := friendGold
				if j == 0 {
					col = partCream
				}
				beam(place(i, b0), place(i, b1), float32(0.055-0.008*float64(j)), faint(col, uint8(230-40*j)))
			}
		}
	}
}

// drawKitchenOut is the end of a storm: everything flies outwards on the
// front of the ring.
func drawKitchenOut(s spotLook) {
	_, front := waveFront(s)
	u := s.share(0.5)
	const count = 10
	axeSolid(func() {
		for i := range count {
			a := 2 * math.Pi * (float64(i) + 0.3) / count
			sin, cos := math.Sincos(a)
			at := v3([3]float64{s.at[0] + front*cos, s.at[1] + 0.5 + 1.1*math.Sin(math.Pi*min(1, 0.25+u*0.75)), s.at[2] + front*sin})
			drawStormThing(i, at, turnedBy{a * 180 / math.Pi, 25, 360*u + 40*float64(i)})
		}
	})
}

// drawGong is the last bounce of a Dinner Gong: a pan as tall as a keeper,
// and rings of gold that go out from it.
func drawGong(s spotLook) {
	u := s.share(0.4)
	grow := min(1, 0.5+u*2)
	shake := 0.0
	if !s.still {
		shake = 8 * math.Sin(u*40) * (1 - u)
	}
	axeSolid(func() {
		drawKitchenThing(figure.KitchenPan, v3(up(s.at, 1.5)), turnedBy{(s.yaw + math.Pi/2) * 180 / math.Pi, shake, 180}, float32(2.2*grow))
	})
	for i := range 3 {
		r := s.radius * (u*1.5 - 0.25*float64(i))
		if r <= 0.3 || r > s.radius {
			continue
		}
		col := friendGold
		if i == 1 {
			col = partCream
		}
		drawRingBand(up(s.at, 0.02), r-0.09, r+0.09, col)
		drawRingBand(up(s.at, 1.2), r-0.05, r+0.05, faint(col, uint8(220*(1-u))))
	}
}

// sinkHigh gives how high over the ground a sink is, and how long ago it
// landed, below 0 while it falls. It falls faster and faster.
func sinkHigh(s spotLook) (high, landed float64) {
	falls := s.life - sinkStays
	if s.still {
		return 0, 0.1
	}
	if falls <= 0 || s.age >= falls {
		return 0, s.age - max(0, falls)
	}
	u := s.age / falls
	return 9 * (1 - u*u), s.age - falls
}

// drawSink is the kitchen sink: it comes down in a column of gold, squashes
// nobody who is a friend, and stands there for a moment.
func drawSink(s spotLook) {
	high, landed := sinkHigh(s)
	axeSolid(func() {
		drawKitchenThing(figure.KitchenSink, v3(up(s.at, high+1.0)), turnedBy{(s.yaw + math.Pi/2) * 180 / math.Pi, 0, 8}, 1.35)
	})
	if landed < 0 {
		for i := range 8 {
			a := 2 * math.Pi * float64(i) / 8
			foot, top := round(s.at, a, 1.6), round(up(s.at, high+3.5), a, 1.1)
			beam(v3(up(foot, high+0.4)), v3(top), 0.04, faint(friendGold, 190))
		}
		r := s.radius * (1 - s.share(0.5)*0.4)
		drawRingBand(s.at, r-0.08, r+0.08, partCream)
		return
	}
	for i := range 2 {
		if r := s.radius * (landed/sinkStays*1.4 + 0.35 - 0.3*float64(i)); r > 0.5 && r <= s.radius {
			drawRingBand(up(s.at, 0.03), r-0.12, r+0.12, partCream)
		}
	}
}

// cleaverShow stages a skill for a picture: its clip to just after its hit,
// and what a server tells of it.
func cleaverShow(g *game, s *combat.Skill, place int) bool {
	after := 0.15
	if s.ID == "kitchen_storm" {
		after = 0.5
	}
	g.showClip(s, place, s.Act.HitTime()+after)
	now := g.sclock.server(g.now())
	yaw, feet := g.turned, g.player.Pos
	look := 0
	if s.Twist.Choice > 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	twist := twistID(progress.ThrowingAxes, look)
	at := func(along, right, high float64) [3]float64 {
		p := bearing(feet, yaw).p(along, right, 0)
		out := [3]float64{float64(p.X), feet[1], float64(p.Z)}
		if y, ok := floorNear(g.valley, int(math.Floor(out[0])), int(math.Floor(out[2])), feet[1]); ok && math.Abs(float64(y)-feet[1]) < 1.5 {
			out[1] = float64(y)
		}
		out[1] += high
		return out
	}
	id := 1<<30 + 60
	throw := func(from [3]float64, way, ago float64) int {
		id++
		sin, cos := math.Sincos(yaw + way)
		sp, rg := 24.0, 14.0
		g.learnShot(proto.Shot{ID: id, Who: me, Family: progress.ThrowingAxes, Skill: place, Twist: look, From: from, Dir: [3]float64{cos, 0, sin}, Speed: sp, Range: rg, At: now - ago})
		return id
	}
	lies := func(along, right float64) {
		n := throw(at(along, right, 1), right*0.2, 0.1)
		g.learnShotTurned(proto.ShotTurned{ID: n, How: proto.ShotSticks, Pos: at(along, right, 0.35), At: now - 0.05})
	}
	flies := func(along, right float64, how int) {
		n := throw(at(along, right, 1.3), math.Pi, 0.1)
		p := at(along, right, 1.3)
		dx, dz := feet[0]-p[0], feet[2]-p[2]
		d := max(0.1, math.Hypot(dx, dz))
		g.learnShotTurned(proto.ShotTurned{ID: n, How: how, Pos: p, Dir: [3]float64{dx / d, 0, dz / d}, Speed: 30, Range: d, At: now})
	}
	tell := func(e proto.Spot, ago, lasts float64) {
		id++
		e.ID, e.Who, e.Family, e.Skill, e.Twist, e.Yaw, e.From, e.Until = id, me, progress.ThrowingAxes, place, look, yaw, now-ago, now-ago+lasts
		cleaverHears(g, e)
		g.learnSpot(e)
	}
	foe := func(along, right float64) int {
		id++
		g.sees(proto.Thing{ID: id, Kind: proto.Sproutling, Pos: at(along, right, 0), Yaw: yaw + math.Pi, Health: 60, Most: 60})
		return id
	}
	switch s.ID {
	case "come_back":
		switch twist {
		case "long_way_home":
			foe(7, 2)
			for _, p := range [][2]float64{{8, -4}, {5, -3.8}, {8, 4}, {5, 3.8}} {
				flies(p[0], p[1], proto.ShotReturns)
			}
		case "out_again":
			foe(9, 0)
			flies(-1.3, 0.4, proto.ShotHops)
			for i := range 3 {
				throw(at(1, 1.6, 1.4), 0.21*float64(i-1), 0.12+0.03*float64(i))
			}
		default:
			foe(5, 0.2)
			flies(8, 1.6, proto.ShotReturns)
			flies(6, -1.4, proto.ShotReturns)
			flies(4, 1, proto.ShotReturns)
			lies(9, -2)
		}
	case "sidestep_toss":
		foe(8, 0)
		switch twist {
		case "tea_tray":
			tell(proto.Spot{At: feet, Radius: combat.TrayReach, Patch: true, Follow: me}, 0.3, 1)
		case "butterfingers":
			for i := range 3 {
				p := [2]float64{2.4, 2.4 * float64(i-1)}
				lies(p[0], p[1])
				tell(proto.Spot{At: at(p[0], p[1], 0), Radius: 2.5, Patch: true}, 0.12, 0.35)
			}
		default:
			throw(at(1, 1.6, 1.4), 0, 0.12)
			lies(5, 3)
		}
	case "chop_chop":
		n := foe(7, 3)
		for i := range 3 {
			way := 0.26 * float64(i-1)
			if twist == "coat_hooks" {
				lies(6+0.3*float64(i%2), 3+0.6*float64(i-1))
				continue
			}
			throw(at(1, 1.6, 1.4), way, 0.2-0.04*float64((i+1)%3))
		}
		if twist == "coat_hooks" {
			g.learnPinned(proto.Pinned{Thing: n, Until: now + 2})
		}
	case "bouncer":
		a, b := foe(5, -2.4), foe(6, 2.6)
		switch twist {
		case "sunny_side_up":
			for _, n := range []int{a, b} {
				tell(proto.Spot{At: g.things[n].pos, Radius: 1.4, Patch: true, Chase: n}, 0.3, 2)
			}
			throw(at(5, 0, 1.4), 0.4, 0.1)
		case "dinner_gong":
			tell(proto.Spot{At: at(6, 3, 0), Radius: 4, Patch: true}, 0.24, 0.6)
		default:
			throw(at(1, 1.6, 1.4), 0.1, 0.12)
		}
	case "kitchen_storm":
		foe(4, 1.5)
		tell(proto.Spot{At: feet, Radius: s.Spot.Radius, Follow: me}, 0.8, s.Spot.Seconds)
		if c, ok := combat.Own[combat.CleaverSink](s); ok {
			tell(proto.Spot{At: at(c.Ahead+1, 0, 0), Radius: c.Radius, Patch: true}, c.Falls*0.8, c.Falls+sinkStays)
		}
	default: // the basic attack
		return false
	}
	g.warmAbilities(0.25)
	return true
}
