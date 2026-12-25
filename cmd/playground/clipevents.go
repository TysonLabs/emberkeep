package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The timed events of a creature's clip (#557, docs/animation.md, "Effects
// and cues at a bone"): a small mark at the bone as an effect or a cue
// starts, what it shows, and the list of the clip's events with their
// times.

const (
	eventMarkLast = 0.25 // how long an event's mark takes to fade, in seconds
	eventMarkSize = 0.14 // half of a mark's arms, in blocks
)

var eventInk = rl.NewColor(255, 60, 220, 255)

// eventPlay is a creature's clip played over and over from 0.
type eventPlay struct {
	kind   *creature.Kind
	motion creature.Motion // the gait under it
	clip   *creature.Clip
	// pose, if set, gives the creature at a time on the play's clock, in
	// place of the clip shown afresh each time round.
	pose func(at float64) *creature.Animator
}

// firedMark is a bone mark that started: when, on the play's clock, and
// where.
type firedMark struct {
	at        float64
	mark      creature.BoneMark
	seed      uint32
	where, to [3]float64 // the bone's place, and the way it points
	clear     float64
}

// lasting is how long after its start a mark of the clip can still affect
// the picture, in seconds.
func (p eventPlay) lasting() float64 {
	last := 3.0 // keep recent history for shared caps
	for _, m := range p.clip.Marks {
		last = max(last, impact.BurstLife(m.Name()))
	}
	return last
}

// fired gives the recent marks that can still affect the picture, oldest first.
func (p eventPlay) fired(now float64, seed uint32) []firedMark {
	if p.clip == nil || len(p.clip.Marks) == 0 {
		return nil
	}
	eventsLast := p.lasting()
	var out []firedMark
	last, _ := beastCycle(p.clip, now)
	for start := last; start >= 0 && start+p.clip.Length() >= now-eventsLast; start -= beastPeriod(p.clip) {
		for i, m := range p.clip.Marks {
			at := start + m.At
			if at > now+nearly || at < now-eventsLast {
				continue
			}
			if m.Ground {
				middle := [3]float64{circleAt(p), creature.GroundRise, 0}
				out = append(out, firedMark{at: at, mark: m, seed: impact.HitSeed(int64(seed), int64(i)), where: middle, to: [3]float64{1, 0, 0}, clear: impact.GroundClear})
				continue
			}
			where, to, ok := p.boneAt(m, at)
			if !ok {
				continue
			}
			out = append(out, firedMark{at: at, mark: m, seed: impact.HitSeed(int64(seed), int64(i)), where: where, to: to, clear: impact.ClearOf(p.kind.Over[1])})
		}
		if start < nearly {
			break
		}
	}
	slices.SortStableFunc(out, func(a, b firedMark) int { return cmp.Compare(a.at, b.at) })
	return out
}

// circleAt gives how far ahead the middle of the hit's circle is drawn, for
// the events on the ground there: where the telegraph draws it.
func circleAt(p eventPlay) float64 {
	switch p.clip {
	case p.kind.AttackClip:
		return circleOf(p.kind, p.kind.Attack)
	case p.kind.SpecialClip:
		return circleOf(p.kind, p.kind.Special)
	}
	// A clip that no attack is played from yet.
	if p.clip.Leap {
		a := &creature.Animator{Kind: p.kind}
		a.Show(p.motion, p.clip, math.Nextafter(p.clip.Length(), 0))
		return a.Shift()
	}
	return circleOf(p.kind, &creature.Attack{Radius: p.clip.Area.Radius})
}

// boneAt gives where a mark's bone is as the mark starts, and the way it
// points: the creature in the middle of the stage, facing +X. now is when
// it starts on the play's clock.
func (p eventPlay) boneAt(m creature.BoneMark, now float64) (at, to [3]float64, ok bool) {
	a := &creature.Animator{Kind: p.kind}
	if p.pose != nil {
		a = p.pose(now)
	} else {
		a.Show(p.motion, p.clip, m.At)
	}
	stance, lift := a.Stance(nil)
	bone, ok := beastFigure(p.kind, stance, lift, a.Shift(), a.Side(), a.Squash()).Bone(m.Bone)
	at, to = bone.Origin(), bone.Apply([3]float64{1, 0, 0})
	return at, [3]float64{to[0] - at[0], to[1] - at[1], to[2] - at[2]}, ok
}

// beastFigure gives a creature on the stage, for the places of its bones.
func beastFigure(k *creature.Kind, stance rig.Stance, lift, shift, side, squash float64) *figure.Figure {
	return &figure.Figure{Model: &figure.Model{Kind: k, Rig: k.Rig}, Stance: stance, Lift: lift,
		X: float32(shift), Z: float32(side), Squash: float32(squash)}
}

// eventEffects gives what marks that started show at a time. It is worked
// out from their starts each time, so a moment shows the same however the
// clock came to it.
func eventEffects(marks []firedMark, now float64) *impact.Effects {
	var e impact.Effects
	if len(marks) == 0 {
		return &e
	}
	pass := func(from, to float64) {
		for t := from; t < to-nearly; t += tick {
			e.Pass(math.Min(tick, to-t))
		}
	}
	t := marks[0].at
	for _, m := range marks {
		pass(t, m.at)
		t = m.at
		field, name := m.mark.Name()
		e.Burst(field, name, m.seed, m.where, m.to, m.clear)
	}
	pass(t, now)
	return &e
}

// with adds the events of the play at a time to what is drawn with the
// creature.
func (p eventPlay) with(extra func(rl.Camera3D), now float64, seed uint32, frames *impact.Frames) func(rl.Camera3D) {
	marks := p.fired(now, seed)
	if len(marks) == 0 {
		return extra
	}
	e := eventEffects(marks, now)
	return func(l rl.Camera3D) {
		if extra != nil {
			extra(l)
		}
		e.DrawAbilities(l, frames)
		drawEventMarks(marks, now)
	}
}

// drawEventMarks draws a small cross at the bone of each mark that has
// just started, through the body, fading.
func drawEventMarks(marks []firedMark, now float64) {
	rl.DrawRenderBatchActive()
	rl.DisableDepthTest()
	for _, m := range marks {
		left := 1 - (now-m.at)/eventMarkLast
		if left <= 0 {
			continue
		}
		c := rl.Fade(eventInk, float32(math.Min(1, left)))
		at := rl.NewVector3(float32(m.where[0]), float32(m.where[1]), float32(m.where[2]))
		const long, thin = 2 * eventMarkSize, 0.04
		rl.DrawCube(at, long, thin, thin, c)
		rl.DrawCube(at, thin, long, thin, c)
		rl.DrawCube(at, thin, thin, long, c)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthTest()
}

// clipPlaying gives the creature's clip that the window plays, or false
// for none, and while the creature is posed by hand or defeated.
func (v *viewer) clipPlaying() (eventPlay, bool) {
	c := v.beastClip()
	if c == nil || v.posed.on || v.fx.defeat {
		return eventPlay{}, false
	}
	return eventPlay{kind: v.beast.Kind, motion: v.beastMotion(), clip: c}, true
}

// eventWords lists the clip's events with their times, in time order, and
// tells which have just started into seconds into the clip.
func eventWords(c *creature.Clip, into float64) (lines []string, lit []bool) {
	type event struct {
		at   float64
		line string
	}
	var all []event
	for _, s := range c.Sounds {
		all = append(all, event{s.At, "sound " + s.Sound})
	}
	for _, m := range c.Marks {
		field, name := m.Name()
		all = append(all, event{m.At, fmt.Sprintf("%s %s at %s", field, name, m.Place())})
	}
	slices.SortStableFunc(all, func(a, b event) int { return cmp.Compare(a.at, b.at) })
	for _, e := range all {
		lines = append(lines, fmt.Sprintf("%d ms  %s", int(math.Round(e.at*1000)), e.line))
		lit = append(lit, into >= e.at-nearly && into < e.at+eventMarkLast)
	}
	return lines, lit
}

// drawEventList draws the clip's events under the readout's own lines and
// the editor's notes.
func (v *viewer) drawEventList() {
	p, ok := v.clipPlaying()
	if !ok || v.tune.on {
		return
	}
	_, into := beastCycle(p.clip, v.clock)
	lines, lit := eventWords(p.clip, into)
	for i, l := range lines {
		c := ink
		if lit[i] {
			c = rl.White
		}
		rl.DrawText(l, int32(rl.GetScreenWidth())-16-rl.MeasureText(l, 18), int32(190+i*22), 18, c)
	}
}
