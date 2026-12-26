package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// How a creature shows the blows it takes (#639): a white flash and a
// flinch for each, whoever struck it, another look when it is badly hurt,
// and its fall when it is defeated. The server says only that it was hurt
// and that it is gone. See "Hit feedback" and "Creature cues" in
// docs/ui.md.

// blows is what a creature shows of the blows it takes.
type blows struct {
	// struckAt is when a blow last landed, and flinchAt when the flinch
	// that shows began, on this game's clock. 0 is never.
	struckAt, flinchAt float64
	// staggered says its poise is broken (game.reels), and reel is how that
	// shows (stagger.go).
	staggered bool
	reel      reeling
	// death is the clip it falls with before it shrinks away, or nil to
	// shrink at once. puffs says its puffs are still to come, and seed
	// scatters them.
	death *creature.Clip
	puffs bool
	seed  uint32
}

// flinchPart is how long after a flinch began another blow is still part
// of it, in seconds, so that quick blows do not hold the body at its start.
const flinchPart = 0.1

// struck takes a blow of some harm at local, on this game's clock. Every
// blow flashes; one that did harm makes it flinch. With reduced motion it
// does not flinch.
func (b *beast) struck(harm int, local float64, still bool) {
	b.struckAt = local
	if harm > 0 && !still && b.kind.HurtClip() != nil && (b.flinchAt == 0 || local-b.flinchAt >= flinchPart) {
		b.flinchAt = local
	}
}

// inWindUp says whether an attack's telegraph is going, now in server
// seconds: nothing may disturb the body then.
func (b *beast) inWindUp(now float64) bool {
	w := b.wind
	return w != nil && !w.ended && now >= w.start && now < w.start+w.attack.WindUp+w.shift
}

// react lays the flinch, the stagger or the fall over how the body moves
// this frame.
func (b *beast) react(local, now float64) {
	b.anim.Slump(b.reel.slump)
	if b.fading || b.inWindUp(now) {
		b.flinchAt = 0 // lost, and not shown later
	}
	if b.flinchAt != 0 {
		b.anim.FlinchAt(local - b.flinchAt)
	} else {
		b.anim.FlinchAt(-1)
	}
	if b.fading && b.death != nil {
		b.anim.DieAt(now - b.fadeAt)
	}
}

// flash is how white the body is drawn: for a moment from the frame a blow
// is heard, which is the frame its hit-stop starts. It keeps its own time,
// as the game's stops in a menu while friends fight on.
func (b *beast) flash(local float64) float64 {
	if b.struckAt == 0 {
		return 0
	}
	return impact.HitWhite(local - b.struckAt)
}

// falls readies a defeated creature's end. seed scatters its puffs.
func (g *game) falls(b *beast, seed uint32) {
	b.death, b.puffs, b.seed = nil, true, seed
	if _, _, cast := g.foeCast(b.kind); !cast && !g.settings.ReducedMotion {
		b.death = b.kind.DeathClip()
	}
	if b.wind != nil && b.death != nil {
		b.wind.ended = true
	}
}

// shrinks gives how large a defeated creature is drawn, now in server
// seconds, and whether it is gone. It falls first, if it has a clip for
// it, and lies there; then it shrinks away (#204, marks.json
// defeat.shrink_ms), and soft puffs and sparkles rise as that starts.
func (g *game) shrinks(b *beast, now float64) (size float64, gone bool) {
	since := now - b.fadeAt
	if b.death != nil {
		since -= b.death.Length()
	}
	if b.puffs && (since >= 0 || b.death == nil) {
		b.puffs = false
		g.thrown.Defeat(b.seed, b.shown)
	}
	return impact.DefeatShrink(since)
}

// overDead says whether nothing more shows over a defeated creature that
// still lies there: the last blow's number has gone.
func (b *beast) overDead(now float64) bool {
	return b != nil && b.fading && now-b.fadeAt >= markTime
}
