package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The held block and the Perfect Parry (#635, docs/skills.md). Holding the
// right mouse button raises the shield. This game shows its own shield, its
// slow walk and its turn to the aim at once; what the shield is worth, and
// whether a blow was parried, only the server says (Guarded, Parried).

// blocking is the player's own held block.
type blocking struct {
	want bool    // the button is down since a press that put no skill away
	up   bool    // the shield is up
	told bool    // the server heard of the press, and of no release yet
	from float64 // since when it is up, on the game's clock
}

// blockLower is how long the body takes to come out of a block, in seconds.
const blockLower = 0.12

// heldGuard says whether a Guarded is of a held block: its Until is far
// away, and it is told again as it is lowered.
func heldGuard(from, until float64) bool { return until-from > 1e5 }

// mayBlock says whether the player's hands and place let them block at all.
func (g *game) mayBlock() bool {
	return g.mode == fighting && g.inHand() == progress.SwordShield && !g.flying && !g.player.Swimming &&
		!g.downed() && !g.duelBars() && !g.quests.tiptoe.on
}

// blockPress is a press of the right button that put no aimed skill away.
func (g *game) blockPress() {
	if g.mayBlock() {
		g.shield.want = true
		g.raiseBlock()
	}
}

// passBlock is one frame of the block: live says that the game hears the
// mouse (no menu, no journey, the window in front), and down that the right
// button is down. Anything else lowers the shield, so it is never stuck. A
// short tap holds it for as long as a press may parry, so that a tap parries
// as well as a held button.
func (g *game) passBlock(live, down bool) {
	b := &g.shield
	live = live && g.mayBlock()
	b.want = b.want && live && down
	switch {
	case b.want:
		g.raiseBlock() // also again after a blow or a roll
	case b.up && (!live || g.now()-b.from >= fluidity.Tuned().Block.ParryMS/1000 || g.now() < b.from):
		g.dropBlock()
	}
	if b.told && !b.want && !b.up {
		b.told = false
		g.tell(proto.Block{})
	}
}

// raiseBlock raises the shield if the body is free. A new press may also end
// a blow that has landed, as a step does (moveCancel).
func (g *game) raiseBlock() {
	b := &g.shield
	if b.up || g.player.Rolling() > 0 {
		return
	}
	act, _, _, _ := g.anim.Acting()
	if act != nil && !g.guardRested() {
		if b.told || g.anim.Tucked() || !combat.CancelOpen(g.going(), fluidity.Tuned()) {
			return
		}
		g.chain.Clear()
		g.stepping.Stop()
		g.anim.StopOver(fluidity.Tuned().Cancel.BlendMS / 1000)
	}
	b.up, b.told, b.from = true, true, g.now()
	if act, _, _, _ := g.anim.Acting(); act == nil && g.anim.Start(guardClip()) {
		g.blow, g.second, g.cast = 0, false, nil // it is no blow
	}
	// The server judges the front from the way it last heard the body looks.
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.shownYaw(), Aim: g.aimYaw(), Rise: g.riseNow()})
	g.tell(proto.Block{On: true})
}

// dropBlock takes the held block down in this game, and says whether it was
// up. The server lowers it by itself for a blow and a roll, and hears of the
// button from passBlock. The button may still be down: then it comes up again.
func (g *game) dropBlock() bool {
	if !g.shield.up {
		return false
	}
	g.shield.up = false
	if act, _, _, _ := g.anim.Acting(); act != nil && act == guardClip() && !g.guarding() && !g.anim.Tucked() {
		g.anim.StopOver(blockLower)
	}
	return true
}

// shownYaw is the way the body looks, for the server: behind a held block it
// is the aim, while the body still turns to it.
func (g *game) shownYaw() float64 {
	if g.shield.up {
		return g.aimYaw()
	}
	return g.turned
}

// shielded says whether a keeper's shield was up at a server moment.
func (g *game) shielded(who int, at float64) bool {
	gs, ok := g.guards[who]
	return ok && at >= gs.from && at < gs.until || who == me && g.shield.up
}

// raiseOther raises another keeper's shield for a held block, as no Blow
// tells of it, once their body is free.
func raiseOther(gs guardSeen, a *pose.Animator, now float64) {
	if act, _, _, _ := a.Acting(); act == nil && heldGuard(gs.from, gs.until) && now >= gs.from {
		a.Start(guardClip())
	}
}

// learnParried shows a Perfect Parry: gold sparks before the shield, and for
// the keeper who did it a moment's stop.
func (g *game) learnParried(e proto.Parried) {
	at, yaw := g.player.Pos, g.shownYaw()
	if e.Who != me {
		o := g.others[e.Who]
		if o == nil {
			return
		}
		at, yaw = o.shown, o.turned
	}
	if !finite(e.At) || !finite3(at) {
		return
	}
	sin, cos := math.Sincos(yaw)
	at = [3]float64{at[0] + cos*shieldAhead + sin*shieldLeft, at[1] + shieldHigh, at[2] + sin*shieldAhead - cos*shieldLeft}
	g.thrown.BurstFor(0, "vfx", "perfect_parry", impact.HitSeed(int64(e.Who), int64(math.Round(e.At*1000))), at, [3]float64{cos, 0, sin}, impact.GroundClear)
	if e.Who == me {
		g.feel(impact.Heavy)
	}
}

// Where a parry's sparks are: so far before the middle of the keeper, to
// their left and over their feet, in blocks.
const (
	shieldAhead = 0.7
	shieldLeft  = 0.4
	shieldHigh  = 1.6
)
