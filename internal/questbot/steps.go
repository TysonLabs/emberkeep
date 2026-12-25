package questbot

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// How the robot plays the steps of 2.4: it goes by what a game shows, which
// are the marks, the things, their rings and the way they are turned.

// serverNow is the server's time, as a game knows it.
func (k *keeper) serverNow() float64 { return k.p.now + k.clock }

// goes goes to the mark, and jumps there if that is asked. Standing still it
// is good at.
func (k *keeper) goes(g *quest.Go) {
	if at, ok := k.at(g.To); ok && len(k.marks()) > 0 && (g.To.In != quest.InScene || k.realm == proto.Scene) {
		k.reached("", 0, true, at)
	}
	if !k.toMark(near) || g.Jumps == 0 {
		return
	}
	k.ask(proto.Motion{What: proto.MotionJump})
}

// prop gives a prop of the quest.
func (k *keeper) prop(id string) quest.Prop {
	p, _ := k.p.q.Prop(id)
	return p
}

// opens uses the key, the lock or the lever of the Keep that a mark is on:
// the thing of the step itself, or the way in to it. False when there is
// nothing to open.
func (k *keeper) opens(prop string) bool {
	if !k.land.HasKeep() {
		return false // its keys and locks are things like any other
	}
	pr, own := k.prop(prop), false
	for _, sp := range pr.Spots {
		own = own || sp.Behind != nil
	}
	if own = own || pr.Keep != ""; !own {
		return false
	}
	for _, m := range k.marks() {
		thing := false
		for t, p := range k.props {
			thing = thing || t.prop == prop && apart(p.Pos, m) < 1
		}
		if thing {
			continue
		}
		id, at, ok := k.secret(m, pr.Keep == "key")
		if !ok {
			k.wrong("there is no lock, lever or key by the mark at %.0f", m)
			return true
		}
		if k.walk(at, near) {
			k.ask(proto.UseSecret{ID: id})
		}
		return true
	}
	return pr.Keep != ""
}

// secret finds what of the Keep's own is nearest to a mark.
func (k *keeper) secret(m [3]float64, key bool) (id string, at [3]float64, ok bool) {
	sec, best := k.land.KeepSecrets(), 14.0
	try := func(name string, c [3]int) {
		p := [3]float64{float64(c[0]) + 0.5, float64(c[1]), float64(c[2]) + 0.5}
		if d := apart(p, m); d < best {
			id, at, best, ok = name, p, d, true
		}
	}
	if key {
		for _, r := range sec.Rests {
			try(r.Key, r.At)
		}
		return id, at, ok
	}
	for _, l := range sec.Levers {
		try(l.ID, l.At)
	}
	for _, r := range sec.Rooms {
		if r.Key != "" {
			try(r.ID, r.Front)
		}
	}
	return id, at, ok
}

// thing gives the nearest of a prop's things that is still to do.
func (k *keeper) thing(prop string) (best proto.QuestProp, ok bool) {
	far := math.Inf(1)
	for t, p := range k.props {
		if t.prop != prop || p.State != proto.PropHere {
			continue
		}
		if d := apart(k.pos, p.Pos); d < far || d == far && t.spot < best.Spot {
			best, far, ok = p, d, true
		}
	}
	return best, ok
}

// inTime presses as the ring closes, or keeps the key down. False for a use
// that is neither.
func (k *keeper) inTime(u *quest.Use) bool {
	if u.Beat == 0 && u.Hold == 0 {
		return false
	}
	p, ok := k.thing(u.Prop)
	if !ok {
		k.toMark(near)
		return true
	}
	press := proto.PropAct{Act: proto.PropUse, Quest: k.p.q.ID, Prop: u.Prop, Spot: p.Spot, At: p.Pos}
	if !k.walk(p.Pos, near) {
		return true
	}
	k.reached(u.Prop, p.Spot, false, p.Pos)
	if u.Hold > 0 {
		if k.p.now-k.acted >= 0.2 {
			k.acted = k.p.now
			k.handle(press)
		}
		return true
	}
	if now := k.serverNow(); p.Until == 0 || now >= p.Until-0.25 && now <= p.Until+0.2 {
		k.ask(press)
	}
	return true
}

// turnMirrors turns the first mirror that does not pass the ray on, round and
// round.
func (k *keeper) turnMirrors(u *quest.Use) {
	for n := 1; n <= u.Mirrors; n++ {
		m, ok := k.props[thingOf{u.Aim, n}]
		if !ok {
			k.toMark(near)
			return
		}
		if m.State == proto.PropDone {
			continue
		}
		if k.walk(m.Pos, near) {
			k.reached(u.Aim, n, false, m.Pos)
			k.handle(proto.PropAct{Act: proto.PropTurn, Quest: k.p.q.ID, Prop: u.Aim, Spot: n, At: m.Pos, Turn: m.Yaw + 0.1})
		}
		return
	}
}

// leads walks in front of what creeps after it, without a look back.
func (k *keeper) leads(c *quest.Carry) bool {
	for _, sp := range k.prop(c.Prop).Spots {
		if sp.Does == quest.DoesCreeps {
			if p, ok := k.thing(c.Prop); ok && len(k.marks()) > 0 {
				k.reached(c.Prop, p.Spot, false, p.Pos) // before it creeps
			}
			k.toMark(near)
			return true
		}
	}
	return false
}

// turns turns what it carries at its place, until it fits.
func (k *keeper) turns(c *quest.Carry) bool {
	if !c.Fitted() {
		return false
	}
	for t, p := range k.props {
		if t.prop != c.Prop || p.State != proto.PropCarried || p.Who != k.who {
			continue
		}
		turn := int(math.Round(p.Yaw / (math.Pi / 2)))
		if c.Fits(turn, p.Flip) {
			return false
		}
		if k.toMark(near) {
			turn, flip := c.Turned(turn, p.Flip)
			k.ask(proto.PropAct{Act: proto.PropTurn, Quest: k.p.q.ID, Prop: t.prop, Spot: t.spot, Turn: float64(turn) * math.Pi / 2, Flip: flip})
		}
		return true
	}
	return false
}

// runsAfter catches things that each run their own way: it looks away from
// the shy one, and waits for the sneeze.
func (k *keeper) runsAfter(c *quest.Chase) bool {
	pr, does := k.prop(c.Prop), false
	for _, sp := range pr.Spots {
		does = does || sp.Does != ""
	}
	if !does {
		return false
	}
	p, ok := k.thing(c.Prop)
	if !ok {
		k.toMark(near)
		return true
	}
	at := p.Pos
	switch pr.Spots[p.Spot-1].Does {
	case quest.DoesUnseen:
		if home, ok := k.at(pr.Spots[p.Spot-1].Place); ok {
			at = home
		}
		if k.walk(at, near) {
			away := math.Atan2(at[2]-k.pos[2], at[0]-k.pos[0]) + math.Pi
			k.handle(proto.Moved{Pos: k.pos, Yaw: away, Aim: away})
			k.take(p)
		}
		return true
	case quest.DoesSneezes:
		if !p.Flip {
			k.walk(at, 6)
			return true
		}
	}
	if k.walk(at, near) {
		k.take(p)
	}
	return true
}

func (k *keeper) take(p proto.QuestProp) {
	k.reached(p.Prop, p.Spot, false, p.Pos)
	k.ask(proto.PropAct{Act: proto.PropTake, Quest: p.Quest, Prop: p.Prop, Spot: p.Spot, At: p.Pos})
}
