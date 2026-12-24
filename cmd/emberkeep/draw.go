package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
)

// The Bow's draw (#341): holding the attack button draws the string, and
// letting go looses the arrow. The body plays the shot's clip and holds it
// in its wind-up, the draw, as far as the hold has come
// (pose.Animator.Hold). The server is told of the shot only as it is let
// go, with how long it was drawn (Strike.Draw), and gives the arrow its
// power from that (combat.Drawn). Letting go always shoots, a quick tap
// too. A dodge roll, putting the weapon away and going down give the draw
// up: nothing is shot, and the server was told nothing.

// glintTime is how long the full draw's glint shows, in seconds.
const glintTime = 0.35

// drawing is the draw under way.
type drawing struct {
	on    bool
	held  float64 // seconds the button has been held
	skill *combat.Skill
	glint float64 // seconds left of the full draw's glint
}

// share gives how far the string is drawn, 0 to 1.
func (d *drawing) share() float64 {
	if !d.on || d.skill == nil {
		return 0
	}
	return d.skill.Draw.Share(d.held * 1000)
}

// startDraw begins a drawn shot's draw: the clip starts and holds at its
// start.
func (g *game) startDraw(s *combat.Skill) {
	g.draw = drawing{on: true, skill: s}
	g.readyDraw() // #481: Eagle Hop
	g.anim.Hold(0)
}

// drawWork is one frame of the draw: down says the attack button is down.
// While it is down the string comes back, and the body's clip follows it
// to the full draw, the end of its wind-up. Let go, the arrow is loosed.
func (g *game) drawWork(down bool, dt float64) {
	if !g.draw.on {
		g.draw.glint = math.Max(0, g.draw.glint-dt)
		return
	}
	act, _, _, _ := g.anim.Acting()
	if act == nil || act != g.draw.skill.Act || !g.anim.Holding() || g.anim.Tucked() {
		g.draw = drawing{} // the clip was stopped: the draw is given up
		return
	}
	if !down {
		g.loose()
		return
	}
	was := g.draw.share()
	if dt > 0 {
		g.draw.held += dt
	}
	share := g.draw.share()
	if was < 1 && share >= 1 {
		g.draw.glint = glintTime // full: a soft cream and gold glint
		g.fulls++                // and its sparkle at the nock (bow_draw)
	}
	g.draw.glint = math.Max(0, g.draw.glint-dt)
	g.anim.Hold(share * act.WindUp)
}

// loose lets the draw go: the body goes on from the full draw into the
// release, and the server is told of the shot and how long it was drawn.
func (g *game) loose() {
	d := g.draw
	g.draw = drawing{glint: d.glint}
	act := d.skill.Act
	g.anim.Let()
	if !g.anim.Continue(act, act.WindUp, looseFade) {
		g.anim.Stop()
		return
	}
	g.drawnMS = int(math.Round(d.held * 1000))
	g.beginStep(combat.StepSlash, 0, d.skill)
	g.drawnMS, g.bowReady = 0, 0 // the arrow an Eagle Hop made ready is shot (#481)
}

// looseForMenu lets a drawn arrow or a held skill go when a menu takes
// play away. The main loop calls it after both input and server events have
// had a chance to open a menu: while a menu is open it deliberately does not
// call animate or fightWork.
func (g *game) looseForMenu() {
	if !g.inMenu() {
		return
	}
	if g.draw.on {
		g.loose()
	}
	g.holdWork(false)
}

// looseFade is how long the body takes from where the draw was to the
// full draw as it lets go, in seconds: a tap snaps the string back.
const looseFade = 0.06

// dropDraw gives the draw up with nothing shot: a dodge roll, the weapon
// put away, or going down.
func (g *game) dropDraw() {
	if !g.draw.on {
		return
	}
	g.draw = drawing{}
	g.anim.Let()
	g.anim.StopOver(fluidity.Tuned().Cancel.BlendMS / 1000)
}

// drawRuns gives the full draw's glint at the nock to show (bow_draw in
// abilities.json, #355): from the first-person arms when they are drawn,
// else from the body.
func (g *game) drawRuns(arms *figure.FirstPerson, who *figure.Figure) []tracked {
	if g.draw.glint <= 0 || !g.draw.on {
		return nil
	}
	var hand [3]float64
	ok := false
	switch {
	case arms != nil:
		_, _, hand, ok = arms.BowString()
	case who != nil:
		_, _, hand, ok = who.BowString()
	}
	if !ok {
		return nil
	}
	return []tracked{{key: impact.AbilityKey{Ability: bowDraw, ID: g.fulls},
		at: impact.Anchor{At: hand, Tip: hand, Hand: hand, Sockets: true}}}
}

// The bow string's width, in blocks: in third person, and in first
// person, where it is close to the eye.
const (
	stringThird = 0.025
	stringFirst = 0.008
)

// stringInk is the string's colour: cream, #FFF4DC.
var stringInk = rl.NewColor(0xFF, 0xF4, 0xDC, 255)

// drawString draws the bow's string from its two tips to the hand while
// it is drawn (#341): the string is the bow's, not an effect.
func drawString(width float32, top, bottom, hand [3]float64, ok bool) {
	if !ok {
		return
	}
	r := width / 2
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	rl.DrawCylinderEx(v(top), v(hand), r, r, 4, stringInk)
	rl.DrawCylinderEx(v(bottom), v(hand), r, r, 4, stringInk)
}
