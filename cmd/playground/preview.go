package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The preview of a hit as the game plays it: the training dummy in front
// of the character, the ground of a chosen block, the gold shape of the
// blow, and on the hit's frame the hit-stop, the shake, the debris, the
// dust, the flash, the flash of light, the cracks and the dummy's flash
// and rock. Everything
// is drawn and timed by cmd/internal/impact, the game's own code, with the
// game's numbers. See issue #131 and "Previewing a hit" in
// docs/playground.md.

// preview is how the clip shows a hit. The zero value shows none.
type preview struct {
	on      bool
	reduced bool          // Reduced motion: no hit-stop and no shake, as in the game's Settings
	noshake bool          // no shake, but the hit-stop still holds (-noshake)
	block   world.BlockID // the ground
	seed    uint32        // scatters the debris: the same seed throws the same pieces (-seed)
}

// shakes says whether the view shakes when a blow lands.
func (p preview) shakes() bool { return !p.reduced && !p.noshake }

// describe says how the hit is shown, for the window's readout and a
// sheet's title: the ground, then whatever is not as the game plays it.
func (p preview) describe() string {
	s := "the hit as the game shows it, on " + strings.ToLower(p.block.String())
	if q := impact.CurrentQuality(); q != impact.High {
		s += ", effects " + q.String()
	}
	if p.seed != 0 {
		s += fmt.Sprintf(", seed %d", p.seed)
	}
	if p.reduced {
		s += ", reduced motion"
	} else if p.noshake {
		s += ", no shake"
	}
	return s
}

// reachOf is how far a blow reaches, as the server works it out: with the
// sword and shield, whatever the character holds in the playground.
func reachOf(act *pose.Action) float64 { return combat.SwordAndShield.Reach(&combat.Skill{Act: act}) }

// dummyAt is where the training dummy stands: in front of the character,
// within the reach of every blow the sword and shield have.
var dummyAt = [3]float64{3, 0, 0}

// previewRoom is how much wider the window frames the body with the
// preview on, so that the dummy and the ground before it show.
const previewRoom = 2.2

// dummyYaw turns the dummy to face the character.
const dummyYaw = math.Pi

// neverStruck is the time since a blow, for a dummy no blow has landed on.
const neverStruck = 1e9

// grounds are the blocks the ground can be, in the order G steps through
// them.
var grounds = []world.BlockID{world.Grass, world.Dirt, world.Stone, world.Sand, world.Planks, world.Brick}

// heavy reports whether an action is a skill of the sword and shield,
// whose hits land heavy, as the game's slam does. The basic attack and
// every other action land light.
func heavy(act *pose.Action) bool {
	for _, s := range combat.SwordAndShield.Skills {
		if s.Act == act {
			return true
		}
	}
	return false
}

// reaches reports whether a blow reaches the dummy, as the server judges
// it.
func (p preview) reaches(act *pose.Action) bool {
	return combat.Lands(act, reachOf(act), [3]float64{}, 0, dummyAt, combat.DummyGirth)
}

// kicks gives the kinds of hit a blow lands as, in the order the game
// feels them: a skill is felt in the ground whether or not it meets
// anything, and then on the dummy if it reaches it.
func (p preview) kicks(act *pose.Action) []impact.Kind {
	var out []impact.Kind
	if heavy(act) {
		out = append(out, impact.Ground)
	}
	if p.reaches(act) {
		if heavy(act) {
			out = append(out, impact.Heavy)
		} else {
			out = append(out, impact.Light)
		}
	}
	return out
}

// hold is how long the body holds when a blow lands: the longest hold of
// the kinds it lands as, or none with Reduced motion.
func (p preview) hold(act *pose.Action) float64 {
	if !p.on || p.reduced || act == nil || act.Reach <= 0 {
		return 0
	}
	h := 0.0
	for _, k := range p.kicks(act) {
		h = math.Max(h, impact.Feels[k].Hold)
	}
	return h
}

// shape gives the ground a blow covers, as the game shows it: gold, its
// pale line wide at the release, bright at the hit and easing back. The stage is flat, so every square is at the
// height of the ground.
func (p preview) shape(act *pose.Action, since float64) *impact.Shape {
	s := &impact.Shape{Side: impact.Step, Colour: impact.WithShare(impact.Friendly, impact.FillShare(since, act.HitTime())),
		Pale: impact.PaleWidth(since)}
	for _, q := range combat.Cover(0, 0, 0, act, reachOf(act), impact.Step) {
		s.Squares = append(s.Squares, [3]float32{float32(q[0]), 0, float32(q[1])})
	}
	return s
}

// colour gives the colour of the chosen ground, as debris shows it.
func (p preview) colour() rl.Color {
	return atlas.Average(p.block.Tile(world.FaceTop))
}

// land shows a blow landing, in the moment it lands, as the game does.
func (p preview) land(mo *moment, act *pose.Action) {
	for _, k := range p.kicks(act) {
		if !p.reduced {
			mo.felt.Kick(k)
		}
		if k == impact.Ground {
			c := p.colour()
			shape := p.shape(act, act.HitTime())
			mo.thrown.Throw(k, shape, [3]float64{}, func([3]float32) rl.Color { return c })
			mo.glows.Light(k, shapeMiddle(shape))
			continue
		}
		mo.glows.Light(k, dummyAt)
		mo.thrown.Dust(dummyAt, impact.Throws[k].Puffs)
		mo.struck = 0
	}
}

// shapeMiddle gives the middle of a shape on the ground, at its height,
// where the game lights a slam from.
func shapeMiddle(s *impact.Shape) [3]float64 {
	var m [3]float64
	if len(s.Squares) == 0 {
		return m
	}
	for _, q := range s.Squares {
		for i := range m {
			m[i] += float64(q[i])
		}
	}
	n, half := float64(len(s.Squares)), float64(s.Side)/2
	return [3]float64{m[0]/n + half, m[1] / n, m[2]/n + half}
}

// shook gives where the camera looks when the view is shaken: turned a
// little to the side and up or down, by angles in radians.
func shook(from, at [3]float32, side, up float32) [3]float32 {
	if side == 0 && up == 0 {
		return at
	}
	d := [3]float64{float64(at[0] - from[0]), float64(at[1] - from[1]), float64(at[2] - from[2])}
	far := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	if far < 1e-9 {
		return at
	}
	// To the side is across the way the camera looks, level with the ground.
	right := [3]float64{-d[2], 0, d[0]}
	if l := math.Hypot(right[0], right[2]); l > 1e-9 {
		right = [3]float64{right[0] / l, 0, right[2] / l}
	}
	a := math.Tan(float64(side)) * far
	b := math.Tan(float64(up)) * far
	return [3]float32{at[0] + float32(right[0]*a), at[1] + float32(b), at[2] + float32(right[2]*a)}
}

// draw draws the preview at a moment, inside the 3D view: the gold shape
// of the blow under way, the dummy, and what is thrown up. act is the
// action under way, if any, and since how long since it started.
func (p preview) draw(mo *moment, act *pose.Action, since float64, lens rl.Camera3D, frames *impact.Frames) {
	impact.DrawDummy(dummyAt, dummyYaw, mo.struck)
	drawPreviewLayers(func() {
		mo.thrown.Draw(lens, frames)
	}, func() {
		if act != nil && act.Reach > 0 {
			p.shape(act, since).Draw()
		}
	})
}

// drawPreviewLayers keeps the ground effects in the same order as the
// game: cracks and the flash first, then the translucent blow shape over
// them. Effects.Draw documents this ordering because both sit below the
// shape in the depth buffer.
func drawPreviewLayers(effects, shape func()) {
	effects()
	shape()
}

// groundColour gives the colour the stage's floor is drawn in for a block,
// as a share of full brightness for each of red, green and blue.
func groundColour(b world.BlockID) [3]float32 {
	c := atlas.Average(b.Tile(world.FaceTop))
	return [3]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// groundNamed gives a ground block by its name, as -ground takes it.
func groundNamed(name string) (world.BlockID, bool) {
	for _, b := range grounds {
		if strings.EqualFold(b.String(), name) {
			return b, true
		}
	}
	return 0, false
}

// groundNames lists the grounds by name, for a message.
func groundNames() string {
	n := make([]string, len(grounds))
	for i, b := range grounds {
		n[i] = strings.ToLower(b.String())
	}
	return strings.Join(n, ", ")
}
