package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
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
func (g *game) attack() bool {
	s := g.fight.Click(g.free())
	return s != nil && g.anim.Start(s.Act)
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

// length gives how far an item reaches past the hand.
func length(it *figure.Item) float64 {
	if it == nil {
		return 0
	}
	return it.Hi[1]
}

// groundShape is a shape on the ground: the squares a blow covers.
type groundShape struct {
	squares [][3]float32 // the lowest corner of each, at the height of the ground
	side    float32
	colour  rl.Color
}

// The shape of a blow on the ground.
const (
	coverStep = 0.5  // the side of a square, in blocks
	coverUp   = 1.5  // how far above the feet ground still counts
	coverDown = 3.0  // and how far below
	coverLift = 0.04 // above the ground, so that it shows
	hitGlow   = 0.10 // seconds the shape is bright when the hit lands
)

var (
	aimColour  = rl.NewColor(0xD9, 0xA4, 0x41, 110) // the skill that is aimed: the kit's gold
	blowColour = rl.NewColor(214, 64, 40, 80)       // a blow on its way
	hitColour  = rl.NewColor(240, 60, 30, 210)      // the moment it lands
)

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
	var main *figure.Item // with no models, as in a test, the hand is empty
	if g.model < len(models) {
		main, _ = arms(&models[g.model])
	}
	var reach, arc float64
	var colour rl.Color
	if act, _, _, since := g.anim.Acting(); act != nil && act.Reach > 0 {
		reach, arc, colour = act.ReachWith(length(main)), act.Arc, blowColour
		if since >= act.HitTime() && since < act.HitTime()+hitGlow {
			colour = hitColour
		}
	} else if s, _ := g.fight.Aimed(); s != nil {
		reach, arc, colour = s.Act.ReachWith(length(main)), s.Act.Arc, aimColour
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

// draw draws the shape, seen from above and from below.
func (s *groundShape) draw() {
	for _, q := range s.squares {
		y := q[1] + coverLift
		a := rl.NewVector3(q[0], y, q[2])
		b := rl.NewVector3(q[0]+s.side, y, q[2])
		c := rl.NewVector3(q[0]+s.side, y, q[2]+s.side)
		d := rl.NewVector3(q[0], y, q[2]+s.side)
		rl.DrawTriangle3D(a, c, b, s.colour)
		rl.DrawTriangle3D(a, d, c, s.colour)
		rl.DrawTriangle3D(a, b, c, s.colour)
		rl.DrawTriangle3D(a, c, d, s.colour)
	}
}
