package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The creatures that have a quest's things on (questprop.Model.Wearer): the
// tangled newts of quest 21. One looks at its keeper, spins round and round
// while the key is held on it, faster as it goes, and is a little dizzy
// after. They are no foes: nobody can hit them.

const (
	newtSpin  = 15.0 // as fast as one spins, in radians a second
	newtDizzy = 1.6  // seconds it takes to stand still again
)

// questNewts are those who are near, from frame to frame.
type questNewts struct{ them map[questThing]*wearer }

type wearer struct {
	anim   creature.Animator
	stance rig.Stance
	yaw    float64
	spin   float64 // radians a second
	hop    float64
}

// turn gives how the thing a wearer has on is turned.
func (n *questNewts) turn(key questThing) (float64, bool) {
	if w := n.them[key]; w != nil {
		return -w.yaw, true
	}
	return 0, false
}

// wearers gives the bodies of those who are near, dt seconds on.
func (g *game) wearers(dt float64) (out []*figure.Figure) {
	n := &g.quests.newts
	now := map[questThing]*wearer{}
	server := g.sclock.server(g.now())
	for key, p := range g.quests.props {
		if g.busy() || !(dt >= 0) || math.Hypot(p.Pos[0]-float64(g.cam.X), p.Pos[2]-float64(g.cam.Z)) > questThingSeen {
			continue
		}
		q := g.questBook().Quest(p.Quest)
		if q == nil {
			continue
		}
		look := propLook(q, p.Prop)
		if look == nil || look.Wearer == "" {
			continue
		}
		kind := creature.Named(look.Wearer)
		if kind == nil {
			continue
		}
		w := n.them[key]
		if w == nil {
			w = &wearer{anim: creature.Animator{Kind: kind}, yaw: toKeeper(g, p)}
		}
		now[key] = w
		w.spun(g, p, server, dt)
		if body := modelOf(kind); body != nil {
			stance, lift := w.anim.Stance(w.stance)
			w.stance = stance
			out = append(out, &figure.Figure{
				Model: body, X: float32(p.Pos[0]), Y: float32(p.Pos[1] + w.hop), Z: float32(p.Pos[2]),
				Yaw: float32(w.yaw), Stance: stance, Lift: lift, Squash: float32(w.anim.Squash()), Sun: 1,
			})
		}
	}
	n.them = now
	return out
}

func toKeeper(g *game, p proto.QuestProp) float64 {
	return math.Atan2(g.player.Pos[2]-p.Pos[2], g.player.Pos[0]-p.Pos[0])
}

// spun turns one, dt seconds on.
func (w *wearer) spun(g *game, p proto.QuestProp, server, dt float64) {
	want := 0.0
	if p.State == proto.PropHere && p.Until > p.From && server < p.Until {
		want = newtSpin * math.Max(0.35, math.Min(1, (server-p.From)/(p.Until-p.From)))
	}
	if g.settings.ReducedMotion {
		want *= 0.25
	}
	rate := 1 / newtDizzy
	if want > w.spin {
		rate = 5
	}
	w.spin += (want - w.spin) * (1 - math.Exp(-3*rate*dt))
	if w.spin < 0.6 {
		w.spin = 0
		w.yaw += math.Remainder(toKeeper(g, p)-w.yaw, 2*math.Pi) * (1 - math.Exp(-4*dt))
	}
	w.yaw = math.Remainder(w.yaw+w.spin*dt, 2*math.Pi)
	w.hop = 0
	if w.spin > 0 && want > 0 {
		w.hop = 0.12 * math.Abs(math.Sin(g.quests.age*7))
	}
	w.anim.Advance(creature.Input{}, dt)
}
