package main

import (
	"cmp"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// The effects and cues that the clip of a creature's attack starts at its bones
// (#557, docs/animation.md, "Effects and cues at a bone"). They follow the
// server's times, as the body does, and are only shown.

// marksLate is how late a bone mark may start, in seconds. One later than
// this is left out: the player came late, or the game stood still, and the
// bone is somewhere else now.
const marksLate = 0.25

// boneBurst is one bone mark that starts now.
type boneBurst struct {
	id      int // the creature
	mark    creature.BoneMark
	seed    uint32
	at, dir [3]float64
	clear   float64
}

// sinceAt gives how many seconds into an attack a moment of the clip it
// plays comes: clipAt the other way round.
func sinceAt(k *creature.Kind, w *attacking, at float64) float64 {
	ka, _ := k.Played(w.attack)
	a, shift := w.attack, w.shift
	if w.waits() {
		shift = 0
	}
	if a != ka || shift != 0 && a.Lob == 0 {
		from, hit := playedPart(a, ka)
		wu := a.WindUp + shift
		if at <= hit {
			at = (at - from) * wu / (hit - from)
		} else {
			at = wu + (at-hit)*(a.RecoverEnd-a.WindUp)/(ka.RecoverEnd-hit)
		}
	}
	if w.waits() && at > a.Hold {
		at += w.shift
	}
	if at > a.OpenEnd+w.shift {
		at += w.rest
	}
	return at
}

// marksNow gives the marks of the creature's attack that came since the
// last frame, each once, now in server seconds.
// Sample before move so a late frame only turns and advances to the mark.
func (b *beast) marksNow(id int, now, dt float64) []boneBurst {
	w := b.wind
	if b.kind == nil || w == nil || w.ended || b.fading {
		return nil
	}
	played, clip := b.kind.Played(w.attack)
	if played == nil || clip == nil || len(clip.Marks) == 0 {
		return nil
	}
	var out []boneBurst
	from := w.shown
	w.shown = math.Max(from, now) // the clock's offset can improve, and time go back
	for i, m := range clip.Marks {
		if m.Ground && w.attack.Form != combat.Circle {
			continue // the boss also plays its slam clip for a sweep and walls
		}
		due := sinceAt(b.kind, w, m.At)
		if m.Ground && w.attack.Lob > 0 {
			due += w.shift // the seed is still in the air
		}
		due = math.Min(due, w.end())
		stamp := w.start + due
		if stamp <= from || stamp > now || now > stamp+marksLate {
			continue
		}
		size := 1.0
		if b.since > 0 {
			size = spawnSize(stamp - b.since)
		}
		seed := impact.HitSeed(int64(id), int64(w.attack.ID), int64(math.Round(w.start*1000)), int64(i))
		if m.Ground {
			at := w.ground
			at[1] += creature.GroundRise
			sin, cos := math.Sincos(w.facing)
			out = append(out, boneBurst{id: id, mark: m, seed: seed, at: at, dir: [3]float64{cos, 0, sin}, clear: impact.GroundClear})
			continue
		}
		at, dir, ok := b.boneAt(w, m, due, size, math.Max(0, dt-(now-stamp)))
		if !ok {
			continue
		}
		out = append(out, boneBurst{id: id, mark: m, seed: seed, at: at, dir: dir, clear: impact.ClearOf(b.kind.Over[1] * size)})
	}
	return out
}

// boneAt gives where a mark's bone is in the world and the way it points,
// due seconds into the attack: the body as it is drawn, at that moment.
func (b *beast) boneAt(w *attacking, m creature.BoneMark, due, size, dt float64) (at, dir [3]float64, ok bool) {
	anim := b.anim
	anim.Advance(creature.Input{}, dt)
	// An attack is over at its very end: its last pose is just before.
	played, _ := b.kind.Played(w.attack)
	anim.PlayAttackAt(w.attack, math.Min(m.At, math.Nextafter(played.RecoverEnd, 0)), w.toArea)
	stance, lift := anim.Stance(nil)
	f := w.attack.Forward(w.attack.Clock(due, w.shift), w.toArea)
	sin, cos := math.Sincos(w.facing)
	who := figure.Figure{
		Model: &figure.Model{Kind: b.kind, Rig: b.kind.Rig},
		X:     float32(w.from[0] + cos*f), Y: float32(b.shown[1]), Z: float32(w.from[2] + sin*f),
		Yaw:    float32(pose.Turn(b.turned, w.facing, attackTurn, dt)),
		Stance: stance, Lift: lift,
		Scale: float32(size), Squash: float32(anim.Squash()),
	}
	bone, ok := who.Bone(m.Bone)
	at = bone.Origin()
	tip := bone.Apply([3]float64{1, 0, 0})
	return at, [3]float64{tip[0] - at[0], tip[1] - at[1], tip[2] - at[2]}, ok
}

// startMarks starts bone marks, in the same order in every game, so a shared
// cap keeps the same motes.
func (g *game) startMarks(bursts []boneBurst) {
	slices.SortStableFunc(bursts, func(a, b boneBurst) int { return cmp.Compare(a.id, b.id) })
	for _, b := range bursts {
		field, name := b.mark.Name()
		g.thrown.Burst(field, name, b.seed, b.at, b.dir, b.clear)
	}
}
