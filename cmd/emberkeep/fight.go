package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// mode is what the player's hands are for. One action bar shows at a
// time: see "Action bar" in docs/ui.md.
type mode uint8

const (
	building mode = iota // blocks, on the player's own land
	fighting             // the weapon and its skills
)

// The first weapon's items, by the names the built-in models give them.
const (
	swordName  = "Arming sword"
	shieldName = "Keep shield"
)

// sayTime is how long a line said to the player stays on the screen.
const sayTime = 3.0

// say shows the player a short line for a few seconds.
func (g *game) say(line string) { g.said, g.saidFor = line, sayTime }

// ownLand says whether the player stands on their own land.
func (g *game) ownLand() bool {
	if g.at.realm != proto.Land {
		return false
	}
	h := g.land.Grid().At(g.player.Pos[0], g.player.Pos[2])
	return g.land.Kind(h) == worldgen.Plot && g.land.Owner(h) == me
}

// changeMode goes from building to fighting, or back. Build mode is
// refused away from the player's own land, and the player is told why.
func (g *game) changeMode() {
	if g.mode == fighting {
		if !g.ownLand() {
			g.say("Build mode is for your own land")
			return
		}
		g.mode = building
		g.fight.PutAway()
	} else {
		g.mode = fighting
		g.target = target{} // nothing is aimed at to build on
	}
	g.taps = [2]view.Tap{}
	g.repeat = 0
	g.changingMode = true
	g.tell(proto.Stance{Fighting: g.mode == fighting})
}

// modeButtons suppresses a mouse press that was already held when the mode
// changed. It is accepted only after both buttons have first been released.
func (g *game) modeButtons(left, right bool) (bool, bool) {
	if !g.changingMode {
		return left, right
	}
	g.taps = [2]view.Tap{}
	g.repeat = 0
	if !left && !right {
		g.changingMode = false
	}
	return false, false
}

// free says whether the body can start a blow: it is on its feet, or in
// the air, and in the middle of nothing else.
func (g *game) free() bool {
	act, _, _, _ := g.anim.Acting()
	return !g.flying && !g.player.Swimming && g.player.Rolling() == 0 && act == nil
}

// attack is a click of the attack button: the skill that is aimed, or the
// basic attack. It reports whether a blow started.
//
// The server is told that the blow starts, and with which skill. It works
// out what the blow lands on.
func (g *game) attack() bool {
	s, n := g.fight.Use(g.free())
	if s == nil || !g.anim.Start(s.Act) {
		return false
	}
	g.tell(proto.Strike{Skill: n, Yaw: g.turned})
	g.blow = n
	return true
}

// seen is a thing in the world that is not a player, as this game shows
// it.
type seen struct {
	kind         int
	pos          [3]float64
	yaw          float64
	health, most int
	struck       float64   // seconds since a blow last landed on it
	marks        []mark    // the harm of the last blows, on their way up
	loss         lossTrail // the health bar's trail of what was just lost
}

// mark is the harm of one blow, shown over a thing for a moment.
type mark struct {
	harm int
	mine bool    // the blow was this player's
	age  float64 // seconds
	side float32 // how far to the side of the middle it shows, in design units
}

// How a blow on a thing is shown. See issue #78 and "Hit feedback" in
// docs/ui.md.
const (
	markTime  = 0.9  // seconds a blow's harm shows
	markPop   = 0.12 // seconds it takes to shrink from popScale to its size
	popScale  = 1.4  // how large it starts
	markRise  = 48   // how far it rises, in design units
	markFade  = 0.65 // seconds after which it fades out
	markSide  = 24   // how far a blow's harm stands from the last one's
	hitFlash  = 0.08 // seconds a thing is drawn white when a blow lands
	trailHold = 0.6  // seconds the health bar's trail stays
	trailEase = 0.25 // seconds it takes to ease out after that
	maxMarks  = 8    // the most that show over one thing
	maxThings = 256  // the most things a game keeps: a server has far fewer
	neverHit  = 1e9  // the time since a blow, for a thing no blow has landed on
)

// markLook gives how a blow's harm is drawn at an age, in seconds: its
// size against its own, how far it has risen, and its opacity, 0 to 1.
func markLook(age float64) (scale, rise, alpha float32) {
	age = max(0, min(age, markTime))
	scale = 1
	if age < markPop {
		scale = float32(1 + (popScale-1)*(1-easeOut(age/markPop)))
	}
	if age > markPop {
		rise = float32(markRise * easeOut((age-markPop)/(markTime-markPop)))
	}
	alpha = 1
	if age > markFade {
		alpha = float32(1 - (age-markFade)/(markTime-markFade))
	}
	return scale, rise, alpha
}

// easeOut goes from 0 to 1 as t does, fast at first and slow at the end.
func easeOut(t float64) float64 {
	t = max(0, min(t, 1))
	return 1 - (1-t)*(1-t)*(1-t)
}

// nextSide gives where a new blow's harm shows: in the middle when none
// is showing, and otherwise beside the last one, on the other side of the
// middle from it.
func nextSide(marks []mark) float32 {
	if len(marks) == 0 {
		return 0
	}
	if marks[len(marks)-1].side > 0 {
		return -markSide
	}
	return markSide
}

// trail gives the health the bar's pale trail reaches to.
func (t *seen) trail() float64 { return t.loss.reach(t.health) }

// lossTrail is the pale part of a health bar that shows what was just
// lost. The bar over a thing and the player's own bar use it alike.
type lossTrail struct {
	from float64 // the health it reaches to while it holds
	age  float64 // seconds since the last loss
}

// reach gives the health the trail reaches to, for a bar now at health:
// the health before the last losses while it holds, then easing down.
func (l *lossTrail) reach(health int) float64 {
	h := float64(health)
	switch {
	case l.from <= h || l.age >= trailHold+trailEase:
		return h
	case l.age <= trailHold:
		return l.from
	}
	return l.from + (h-l.from)*easeOut((l.age-trailHold)/trailEase)
}

// lose starts a trail for a loss from health before. It keeps what is
// drawn, so losses close together make one trail, and a loss while the
// trail eases out does not make it grow back.
func (l *lossTrail) lose(before int) {
	l.from, l.age = max(l.reach(before), float64(before)), 0
}

// mend ends the trail below health: what is healed was not lost.
func (l *lossTrail) mend(health int) {
	if l.from < float64(health) {
		l.from = float64(health)
	}
}

// pass lets time pass for the trail.
func (l *lossTrail) pass(dt float64) { l.age = math.Min(neverHit, l.age+dt) }

// sees takes what the server says of a thing: a new one, or one that has
// changed.
func (g *game) sees(e proto.Thing) {
	if e.Kind != proto.Dummy || !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) || e.Most < 1 || e.Health < 0 || e.Health > e.Most {
		return
	}
	t := g.things[e.ID]
	if t == nil {
		if len(g.things) >= maxThings {
			return
		}
		if g.things == nil {
			g.things = map[int]*seen{}
		}
		t = &seen{struck: neverHit}
		g.things[e.ID] = t
	}
	t.kind, t.pos, t.yaw, t.health, t.most = e.Kind, e.Pos, e.Yaw, e.Health, e.Most
	t.loss.mend(t.health) // healed or made whole: nothing was lost
}

// hurts takes a blow that landed on a thing.
func (g *game) hurts(e proto.Hurt) {
	t := g.things[e.ID]
	if t == nil || e.Harm < 0 || e.Health < 0 || e.Health > t.most {
		return
	}
	t.loss.lose(t.health)
	t.health, t.struck = e.Health, 0
	if len(t.marks) == maxMarks {
		t.marks = t.marks[1:]
	}
	t.marks = append(t.marks, mark{harm: e.Harm, mine: e.By == me, side: nextSide(t.marks)})
	if e.By == me && t.kind == proto.Dummy {
		g.meet(codex.HitEnemy, "dummy")
		g.stats.hits++
	}
	if e.By == me {
		k := lightHit
		if g.blow > 0 {
			k = heavyHit
		}
		g.impact.kick(k)
		g.thrown.dust(t.pos, hitThrow[k].puffs)
	}
}

// ageThings lets time pass for what is shown of blows on things.
func (g *game) ageThings(dt float64) {
	for _, t := range g.things {
		t.struck = math.Min(neverHit, t.struck+dt)
		t.loss.pass(dt)
		keep := t.marks[:0]
		for _, m := range t.marks {
			if m.age += dt; m.age < markTime {
				keep = append(keep, m)
			}
		}
		t.marks = keep
	}
}

// fightWork is one frame of fighting: the keys that aim a skill, then the
// mouse. Left attacks and right puts an aimed skill away.
//
// In first person a press acts. In third person a click acts: a hold
// turns the view, as it does when building.
func (g *game) fightWork(captured bool, dt float32) {
	if w := g.fight.Weapon(); w != nil {
		for i := range w.Skills {
			if rl.IsKeyPressed(int32(rl.KeyOne + i)) {
				g.fight.Aim(i + 1)
			}
		}
	}
	left, right := rl.IsMouseButtonDown(rl.MouseButtonLeft), rl.IsMouseButtonDown(rl.MouseButtonRight)
	left, right = g.modeButtons(left, right)
	var hit, away bool
	if g.third && !g.flying {
		hit = g.taps[0].Update(left, right, g.mouse[0], g.mouse[1], float64(dt))
		away = g.taps[1].Update(right, left, g.mouse[0], g.mouse[1], float64(dt))
		hit, away = g.fightBarClick(hit, away)
	} else {
		g.taps = [2]view.Tap{}
		hit = captured && left && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
		away = captured && right && rl.IsMouseButtonPressed(rl.MouseButtonRight)
	}
	g.target = target{}
	if away {
		g.fight.PutAway()
	}
	if hit {
		g.attack()
	}
}

// arms gives the sword and the shield a fighting character holds. A
// folder of models without them leaves the character its own items.
func arms(own *figure.Model) (main, off *figure.Item) {
	main, off = own.Weapon, own.Shield
	for _, it := range figure.Items(models) {
		switch it.Name {
		case swordName:
			main = it
		case shieldName:
			off = it
		}
	}
	return main, off
}

// groundShape is a shape on the ground: the squares a blow covers, with
// a double edge round them so the shape reads on any ground. See "Ground
// shapes" in docs/ui.md and issue #80.
type groundShape struct {
	squares [][3]float32 // the lowest corner of each, at the height of the ground
	side    float32
	colour  rl.Color // the fill
}

// The shape of a blow on the ground.
const (
	coverStep = 0.5  // the side of a square, in blocks
	coverUp   = 1.5  // how far above the feet ground still counts
	coverDown = 3.0  // and how far below
	coverLift = 0.04 // above the ground, so that it shows
	edgeLift  = 0.05 // the edge, a little above the fill
	edgeWidth = 0.03 // each of the two lines of the edge, in blocks
	hitGlow   = 0.10 // seconds the fill is bright when the hit lands
	hitFade   = 0.15 // seconds it takes to fade back after that
)

// The fill of a friendly shape: the player's aim and the player's own
// blows. Enemy and healing shapes are designed but not built: nothing
// makes them yet.
var (
	friendly = rl.NewColor(0xD9, 0xA4, 0x41, 255) // the kit's gold
	edgeDark = rl.NewColor(0x14, 0x11, 0x0F, 255) // the outer line of the edge
	edgePale = rl.NewColor(0xFF, 0xF4, 0xDC, 255) // the inner line
	aimFill  = 0.35                               // the share of opacity while a skill is aimed
	blowFill = 0.50                               // while a blow is under way
	hitFill  = 0.80                               // in the moment it lands
)

// fillShare gives how opaque the fill of a blow is, at a time since the
// blow started, for a blow that lands at hitAt: bright at the hit, then
// easing back.
func fillShare(since, hitAt float64) float64 {
	switch d := since - hitAt; {
	case d < 0:
		return blowFill
	case d < hitGlow:
		return hitFill
	case d < hitGlow+hitFade:
		return hitFill + (blowFill-hitFill)*(d-hitGlow)/hitFade
	}
	return blowFill
}

// withShare gives a colour at a share of full opacity.
func withShare(c rl.Color, share float64) rl.Color {
	c.A = uint8(math.Round(255 * max(0, min(share, 1))))
	return c
}

// floorNear gives the height of the top of the ground in a column, near
// the height of the feet: what a blow at that height would sweep over. A
// roof overhead and a pit far below do not count.
func floorNear(w *world.World, x, z int, feet float64) (float32, bool) {
	for y := int(math.Floor(feet + coverUp)); float64(y) >= feet-coverDown-1 && y >= 0; y-- {
		switch w.At(x, y, z) {
		case world.Air, world.Leaves:
		default:
			return float32(y + 1), true
		}
	}
	return 0, false
}

// cover gives the shape to show on the ground: what the skill that is
// aimed would reach, or what the blow under way reaches. Nil is none.
func (g *game) cover() *groundShape {
	if g.mode != fighting || g.flying {
		return nil
	}
	// The reach is the rules', as the server judges it.
	long := 0.0
	if w := g.fight.Weapon(); w != nil {
		long = w.Length
	}
	var reach, arc float64
	var colour rl.Color
	if act, _, _, since := g.anim.Acting(); act != nil && act.Reach > 0 {
		reach, arc, colour = act.ReachWith(long), act.Arc, withShare(friendly, fillShare(since, act.HitTime()))
	} else if s, _ := g.fight.Aimed(); s != nil {
		reach, arc, colour = s.Act.ReachWith(long), s.Act.Arc, withShare(friendly, aimFill)
	} else {
		return nil
	}
	feet := g.eye[1] - physics.EyeHeight
	out := &groundShape{side: coverStep, colour: colour}
	for _, c := range combat.Cover(g.eye[0], g.eye[2], g.turned, reach, arc, coverStep) {
		x, z := int(math.Floor(c[0]+coverStep/2)), int(math.Floor(c[1]+coverStep/2))
		if y, ok := floorNear(g.valley, x, z, feet); ok {
			out.squares = append(out.squares, [3]float32{float32(c[0]), y, float32(c[1])})
		}
	}
	return out
}

// draw draws the shape, seen from above and from below: the fill, then
// its edge.
func (s *groundShape) draw() {
	for _, q := range s.squares {
		flat(q[0], q[2], q[0]+s.side, q[2]+s.side, q[1]+coverLift, s.colour)
	}
	for _, e := range s.edges() {
		flat(e.inner[0], e.inner[1], e.inner[2], e.inner[3], e.y+edgeLift, edgePale)
		flat(e.outer[0], e.outer[1], e.outer[2], e.outer[3], e.y+edgeLift, edgeDark)
	}
}

// flat draws a flat rectangle on the ground from (x0, z0) to (x1, z1) at
// height y, seen from above and from below.
func flat(x0, z0, x1, z1, y float32, c rl.Color) {
	a := rl.NewVector3(x0, y, z0)
	b := rl.NewVector3(x1, y, z0)
	cc := rl.NewVector3(x1, y, z1)
	d := rl.NewVector3(x0, y, z1)
	rl.DrawTriangle3D(a, cc, b, c)
	rl.DrawTriangle3D(a, d, cc, c)
	rl.DrawTriangle3D(a, b, cc, c)
	rl.DrawTriangle3D(a, cc, d, c)
}

// edge is one side of a square that is on the shape's border: a pale
// line inside it and a dark line outside it, as rectangles x0, z0, x1, z1.
type edge struct {
	y            float32
	inner, outer [4]float32
}

// edges gives the border of the shape: each side of a square with no
// square of the shape beside it. The dark line runs on past a corner
// that points out, so the edge has no gap there.
func (s *groundShape) edges() []edge {
	at := func(q [3]float32) [2]int {
		return [2]int{int(math.Round(float64(q[0] / s.side))), int(math.Round(float64(q[2] / s.side)))}
	}
	in := make(map[[2]int]bool, len(s.squares))
	for _, q := range s.squares {
		in[at(q)] = true
	}
	const w = edgeWidth
	var out []edge
	for _, q := range s.squares {
		k := at(q)
		x0, z0, x1, z1 := q[0], q[2], q[0]+s.side, q[2]+s.side
		// Each side: the way out of the square, then the way along it.
		for _, d := range [4]struct{ out, along [2]int }{
			{[2]int{0, -1}, [2]int{1, 0}}, {[2]int{0, 1}, [2]int{1, 0}},
			{[2]int{-1, 0}, [2]int{0, 1}}, {[2]int{1, 0}, [2]int{0, 1}},
		} {
			if in[[2]int{k[0] + d.out[0], k[1] + d.out[1]}] {
				continue
			}
			// Run on past an end where the border turns away: a corner
			// that points out.
			var lo, hi float32
			if !in[[2]int{k[0] - d.along[0], k[1] - d.along[1]}] {
				lo = w
			}
			if !in[[2]int{k[0] + d.along[0], k[1] + d.along[1]}] {
				hi = w
			}
			e := edge{y: q[1]}
			switch d.out {
			case [2]int{0, -1}:
				e.inner = [4]float32{x0, z0, x1, z0 + w}
				e.outer = [4]float32{x0 - lo, z0 - w, x1 + hi, z0}
			case [2]int{0, 1}:
				e.inner = [4]float32{x0, z1 - w, x1, z1}
				e.outer = [4]float32{x0 - lo, z1, x1 + hi, z1 + w}
			case [2]int{-1, 0}:
				e.inner = [4]float32{x0, z0, x0 + w, z1}
				e.outer = [4]float32{x0 - w, z0 - lo, x0, z1 + hi}
			default:
				e.inner = [4]float32{x1 - w, z0, x1, z1}
				e.outer = [4]float32{x1, z0 - lo, x1 + w, z1 + hi}
			}
			out = append(out, e)
		}
	}
	return out
}
