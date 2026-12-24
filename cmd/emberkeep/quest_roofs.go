package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What a set piece does with who is in it (#473, quest.Stage.Bounces and
// Slides): washing on a line throws up who jumps on it, and a little who
// lands on it, and a steep roof carries them down. It is all this game's own,
// as walking is; the server hears only where its keeper is.

const (
	bounceBack = 0.55 // how much of a fall the washing gives back
	bounceFrom = 1.2  // a fall from less than this, in blocks, is only a step
)

// bounced is what the washing keeps from tick to tick.
type bounced struct {
	top float64 // the highest the body was since it last stood
	air bool
}

// overWay adds to a tick's input what the set piece does.
func (g *game) overWay(in physics.Input) physics.Input {
	b := &g.quests.bounce
	if g.at.realm != proto.Scene {
		*b = bounced{}
		return in
	}
	st := g.questBook().Stage(g.at.scene)
	if st == nil || len(st.Bounces)+len(st.Slides) == 0 {
		return in
	}
	p := &g.player
	if !p.OnGround {
		if !b.air || p.Pos[1] > b.top {
			b.top = p.Pos[1]
		}
		b.air = true
		return in
	}
	fell := 0.0
	if b.air {
		fell = b.top - p.Pos[1]
	}
	b.air = false
	at := p.Pos
	at[1] += 0.05
	if up := st.BounceAt(at); up > 0 && in.Hop == 0 {
		switch {
		case in.Jump:
			in.Hop, in.Jump = up, false
		case fell > bounceFrom && !g.settings.ReducedMotion:
			in.Hop = min(up, fell*bounceBack)
		}
	}
	if way, ok := st.SlideAt(at); ok {
		in.Push[0] += way[0] * physics.Tick
		in.Push[1] += way[1] * physics.Tick
		in.PushDrop = math.Max(in.PushDrop, 2.5)
	}
	return in
}
