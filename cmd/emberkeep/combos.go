package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How a boss shows its combos (#635). A delayed blow waits raised, and the
// ground fills to its true hit. After the last one the body stands spent
// until the server says it is open no more; it rises just before, and a glint
// at its weak spot says so slumpEnds before the next wind-up may come. At half
// its health it roars. See "Creature cues" in docs/ui.md.

// bossShows is what is still to show of a boss's rest and roar, in server
// seconds, or 0.
type bossShows struct {
	glintAt          float64
	roarAt, roarEnds float64
	burst            bool // the roar's burst is still to come
}

// hasMoves says whether a creature is a boss that makes combos.
func (b *beast) hasMoves() bool { return b.kind != nil && combos.Built().Of(b.kind.Folder) != nil }

// waits says whether the blow waits raised for a later hit.
func (w *attacking) waits() bool { return w.attack.Hold > 0 && w.shift > 0 && w.attack.Lob == 0 }

// risen takes out of a time since the start of an attack what the creature
// has stood spent of it.
func (w *attacking) risen(since float64) float64 {
	spent := w.attack.OpenEnd + w.shift
	return min(since, max(spent, since-w.rest))
}

// playedPart gives the part of the clip an attack plays up to its hit.
func playedPart(a, played *creature.Attack) (from, hit float64) {
	if a.ClipHit > 0 {
		return a.ClipFrom, a.ClipHit
	}
	return 0, played.WindUp
}

// rests has a boss stand spent as long as it is open.
func (b *beast) rests(e proto.Opened) {
	w := b.wind
	if w == nil || w.ended || !b.hasMoves() || e.At < w.start {
		return
	}
	w.rest = max(0, e.Until-w.start-w.attack.RecoverEnd-w.shift)
	b.boss.glintAt = 0
	if w.rest > 0 {
		b.boss.glintAt = e.Until - slumpEnds
	}
}

// roars takes a roar the server tells of. Its burst is only for one heard as
// it starts.
func (b *beast) roars(e proto.Status) {
	b.boss.roarAt, b.boss.roarEnds = e.At, e.Until
	b.boss.burst = math.Abs(e.Until-e.At-combos.Built().Roar) < 1e-3
}

// roarClip gives the clip a boss roars with, and where in it: it rises as for
// its special, and stays up. No blow follows.
func (b *beast) roarClip(now float64) (*creature.Clip, float64) {
	r := &b.boss
	if b.kind == nil || now < r.roarAt || now >= r.roarEnds {
		return nil, 0
	}
	a, c := b.kind.Special, b.kind.SpecialClip
	if a == nil || c == nil {
		a, c = b.kind.Attack, b.kind.AttackClip
	}
	if a == nil || c == nil {
		return nil, 0
	}
	up := a.Hold
	if up == 0 {
		up = 0.7 * a.WindUp
	}
	return c, min(now-r.roarAt, up)
}

// showBoss shows the glint before a boss's rest ends, and the burst of its
// roar: the effect of its own special.
func (g *game) showBoss(id int, b *beast, f *figure.Figure, now float64) {
	r := &b.boss
	if b.fading {
		return
	}
	high := b.kind.Tall * float64(f.Scale)
	show := func(field, name string, due float64) {
		if now-due < breakFresh {
			g.thrown.BurstFor(id, field, name, impact.HitSeed(int64(id), int64(math.Round(due*1000))), weakSpot(f), [3]float64{0, 1, 0}, impact.ClearOf(high))
		}
	}
	if r.glintAt > 0 && now >= r.glintAt {
		if b.open && r.glintAt < b.closeAt {
			show("cue", "glint", r.glintAt)
		}
		r.glintAt = 0
	}
	if r.burst && now >= r.roarAt+b.roarUp() {
		r.burst = false
		field, name := "vfx", "poise_break"
		if c := b.kind.SpecialClip; c != nil {
			for _, m := range c.Marks {
				if f, n := m.Name(); f == "vfx" {
					field, name = f, n
					break
				}
			}
		}
		show(field, name, r.roarAt+b.roarUp())
	}
}

// roarUp is how long a boss takes to rise for its roar.
func (b *beast) roarUp() float64 {
	if a := b.kind.Special; a != nil && a.Hold > 0 {
		return min(a.Hold, combos.LeastRoar)
	}
	return 0.7
}
