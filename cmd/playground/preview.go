package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The preview of a hit as the game plays it: the training dummy in front
// of the character, the ground of a chosen block, the gold shape of the
// blow, and on the hit's frame the hit-stop, the shake, the debris, the
// dust, the flash, the flash of light, the marks and the dummy's flash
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
	// blade gives the two ends of what the right hand holds in a pose, the
	// character at the middle of the stage facing +X, or false with
	// nothing held. The swing's tip and trail are read from it (#204);
	// nil leaves the tip to the data's place and draws no trail.
	blade func(p pose.Pose) (low, tip [3]float64, ok bool)
	// dangerNow is the time on the danger telegraph's clock at a hit.
	dangerNow float64
	// danger lays a Cinderhound's Ember Lunge telegraph across the hit
	// (-telegraph with a player's effect), to check that what the hit
	// throws up keeps out of its way.
	danger bool
	// defeat shows a creature's defeat (-vfx defeat), played again every
	// defeatLoop seconds.
	defeat bool
	// build shows a place or a break in Build Mode (-vfx build-place,
	// build-break, #280): no dummy, and what the edit shows as the swing
	// starts (buildfx.go).
	build buildShown
	// carved is the carved ground the stage shows (carved.go).
	carved carvedSpec
	// aim is the aim of the upper body's twist (#235, -aim and the keys A
	// and D), in radians to the right of the way the body starts facing.
	aim   float64
	aimOn bool
	// ability is the ability effect of abilities.json the stage plays
	// (-vfx arrow and the others, #355, abilityfx.go), or "".
	ability string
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
	if p.danger {
		s += ", under a Cinderhound's telegraph"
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

// heavy reports whether an action is one of the sword and shield's
// skills (the slam, and Shield Charge's own clip since #371 S5), whose
// hits land heavy, as the game lands every skill's. The basic attack and
// every other action land light.
func heavy(act *pose.Action) bool {
	if act == nil || act == combat.SwordAndShield.Basic.Act {
		return false
	}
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

// hit gives what every game knows of a hit of a move in the preview: the
// character at the middle of the stage facing +X, on the chosen ground,
// seeded from -seed and the move.
func (p preview) hit(m impact.Move, at [3]float64) impact.Hit {
	b := p.block
	h := impact.Hit{Move: m, Seed: impact.HitSeed(int64(p.seed), int64(m)), At: at,
		Ground: func(float64, float64) world.BlockID { return b }}
	if p.danger {
		tg := dangerTelegraph()
		h.Danger = func(x, z float64) bool { return tg.Covers(p.dangerNow, x, z) }
	}
	return h
}

// land shows a blow landing, in the moment it lands, as the game does: a
// slam in the ground, a swing's blade tip chipping it, and the hit on the
// dummy if the blow reaches it.
func (p preview) land(mo *moment, act *pose.Action) {
	p.dangerNow = act.HitTime()
	if mo.anim.Tucked() {
		return // a dodge roll cancelled the blow before its hit: it lands nothing (#202)
	}
	if !heavy(act) {
		h := p.hit(impact.MoveSwing, [3]float64{})
		if p.blade != nil {
			if _, tip, ok := p.blade(mo.anim.Pose()); ok {
				h.At, h.Placed = [3]float64{tip[0], 0, tip[2]}, true
			}
		}
		mo.thrown.Emit(h)
	}
	for _, k := range p.kicks(act) {
		if !p.reduced {
			mo.felt.Kick(k)
		}
		if k == impact.Ground {
			shape := p.shape(act, act.HitTime())
			h := p.hit(impact.MoveSlam, shapeMiddle(shape))
			h.Shape = shape
			mo.thrown.Slam(h)
			mo.glows.Light(k, shapeMiddle(shape))
			continue
		}
		mo.glows.Light(k, dummyAt)
		m := impact.MoveSwingTarget
		if k == impact.Heavy {
			m = impact.MoveSlamTarget
		}
		mo.thrown.Emit(p.hit(m, dummyAt))
		mo.struck = 0
	}
}

// dodge shows the puffs of a dodge roll: at its start behind the feet, at
// its end at them. The roll goes along +X.
func (p preview) dodge(mo *moment, start bool) {
	m := impact.MoveDodgeEnd
	if start {
		m = impact.MoveDodgeStart
	}
	mo.thrown.Emit(p.hit(m, [3]float64{}))
}

// dangerTelegraph is the enemy telegraph -telegraph lays across a
// player's hit: the Cinderhound's Ember Lunge strip, crossing the middle
// of the slam's shape, its wind-up starting with the blow.
func dangerTelegraph() telegraph.Telegraph {
	a := creature.AttackNumbered(proto.EmberLunge)
	return telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Rect, At: [3]float32{3, 0, -float32(a.Length) / 2},
		Length: float32(a.Length), Width: float32(a.Width), Facing: math.Pi / 2}, WindUp: a.WindUp}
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
	if p.build == buildNone {
		impact.DrawDummy(dummyAt, dummyYaw, mo.struck)
	}
	drawPreviewLayers(func() { mo.thrown.DrawDecals(frames) }, mo.thrown.DrawFlashes, func() {
		if act != nil && act.Reach > 0 && !mo.anim.Tucked() { // a cancelled blow shows no shape (#202)
			p.shape(act, since).Draw()
		}
	}, func() {
		mo.thrown.DrawThrown(lens, frames)
		drawArrow(mo.shot)
		mo.thrown.DrawAbilities(lens, frames)
		mo.trail.Draw()
	}, func() {
		if p.danger && act != nil {
			telegraph.Draw([]telegraph.Telegraph{dangerTelegraph()}, since)
		}
		mo.thrown.DrawCreatureEffects(lens)
	})
}

// drawPreviewLayers keeps the layers in the game's order (spec
// vfx_destruction_v1.md, section 4): the marks, the flash, the gold
// shape of the blow, what is thrown up (which writes no depth), and an
// enemy's telegraph over all of it.
func drawPreviewLayers(decals, flash, shape, thrown, telegraphs func()) {
	decals()
	flash()
	shape()
	thrown()
	telegraphs()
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
