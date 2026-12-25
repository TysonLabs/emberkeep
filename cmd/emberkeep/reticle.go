package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
)

// What a shot is aimed at (#505): the place under the reticle. The reticle's
// line starts at the camera, and a shot at the middle of the body, so the
// server is told the place where the two must meet, and not an angle.

const (
	// reticleFar is how far the reticle looks for a blow that has no range of
	// its own when it starts, in blocks: one that is held first.
	reticleFar = 32.0
	// reticleNear is how far before the body a creature or a thing must be to
	// aim at it, in blocks. A nearer one would turn the shot straight up, down
	// or back.
	reticleNear = 1.0
	// thingWide and thingHigh are how wide and high the reticle takes a quest's
	// thing to be, in blocks, and hangWide the panes and lanterns of a dungeon:
	// near what the server takes for a hit.
	thingWide, thingHigh = 1.0, 3.0
	hangWide             = 0.6
)

// chestNow is where the player's shots leave: the middle of the body.
func (g *game) chestNow() [3]float64 {
	return [3]float64{g.player.Pos[0], g.player.Pos[1] + physics.Height/2, g.player.Pos[2]}
}

// reticle gives the place under the reticle, at most far from the player:
// where the line of sight first meets a block, a creature or another thing to
// hit (and a friend, for a shot that mends), or the end of the line when it
// meets nothing. What is between the camera and the body does not count. A
// block close before the body is aimed at, for a shot along the line of sight
// could pass under it. For a creature that near it is a place far off along
// the line of sight.
func (g *game) reticle(far float64, friends bool) [3]float64 {
	fx, fy, fz := g.cam.Forward()
	dir := [3]float64{float64(fx), float64(fy), float64(fz)}
	from := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	chest := g.chestNow()
	if !finite3(from) || !finite3(dir) || !(far > 0) {
		return [3]float64{}
	}
	on := func(at [3]float64, d float64) [3]float64 {
		return [3]float64{at[0] + dir[0]*d, at[1] + dir[1]*d, at[2] + dir[2]*d}
	}
	// The line starts beside the body, or in first person at the eyes.
	if past := dot3(minus(chest, from), dir); past > 0 && (g.third || g.flying) {
		from = on(from, past)
	}
	end := on(from, far)
	reach := view.Sight(g.valley, from, dir, far)
	block := reach > 0 && reach < far
	body := func(foot [3]float64, girth, tall float64) {
		if enter, leave, ok := combat.MeetsBody(from, end, foot, girth, tall, 0); ok && enter*far < reach {
			reach, block = (enter+leave)/2*far, false
		}
	}
	for _, t := range g.things {
		if t.beast != nil {
			if t.beast.fading {
				continue // shots go through what is defeated
			}
			if k := kindOf(t.kind); k != nil {
				body(t.beast.shown, (k.Long+k.Wide)/4, max(physics.Height, k.Tall))
			}
			continue
		}
		body(t.pos, combat.DummyGirth, physics.Height)
	}
	for _, p := range g.props {
		body([3]float64{p.Pos[0], p.Pos[1] - physics.Height/2, p.Pos[2]}, hangWide, physics.Height)
	}
	for _, p := range g.quests.props {
		if p.State == proto.PropHere {
			body([3]float64{p.Pos[0], p.Pos[1] - thingHigh/2, p.Pos[2]}, thingWide, thingHigh)
		}
	}
	if friends {
		for _, o := range g.others {
			body(o.pos, physics.HalfWidth, physics.Height)
		}
	}
	at := on(from, reach)
	if !block && dot3(minus(at, chest), dir) < reticleNear {
		return on(chest, far)
	}
	return at
}

// aimsAt gives where a blow that shoots is aimed, for the server, or nothing
// for any other blow.
func (g *game) aimsAt(s *combat.Skill) [3]float64 {
	switch {
	case s.Shot != nil:
		return g.reticle(s.Shot.Range, s.Shot.Mend > 0)
	case s.Held != nil:
		return g.reticle(reticleFar, false)
	}
	return [3]float64{}
}

// riseNow is how far up the reticle is aimed from the middle of the body, in
// radians, in fighting mode: for a shot that leaves long after its key.
func (g *game) riseNow() float64 {
	if g.mode != fighting || g.flying {
		return 0
	}
	way := minus(g.reticle(reticleFar, false), g.chestNow())
	return math.Atan2(way[1], math.Hypot(way[0], way[2]))
}

func minus(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func dot3(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
