package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Fighting on the server. A player says that a blow starts; the server
// tells the others, and when the blow's hit moment comes it works out
// what the blow lands on and takes the health.
//
// The server takes a player's word for when a blow may start, as it does
// for where the player is: the players on a server know each other. What
// a blow lands on is the server's to say, so that everyone sees one
// fight.

// weapon is what every player fights with, until there is more than one.
var weapon = combat.SwordAndShield

// maxBlows is the most blows of one player that can be on their way. A
// body does one at a time; this only bounds what a strange game can ask.
const maxBlows = 4

// maxTick is the most time one Tick counts, in seconds. A server that
// stood still for longer does not make up the time.
const maxTick = 1.0

// thing is something in the world that is not a player.
type thing struct {
	id, kind     int
	pos          [3]float64
	yaw          float64
	health, most int
	girth        float64 // half its width, in blocks
}

func (t *thing) said() proto.Thing {
	return proto.Thing{ID: t.id, Kind: t.kind, Pos: t.pos, Yaw: t.yaw, Health: t.health, Most: t.most}
}

// blow is a blow on its way.
type blow struct {
	skill *combat.Skill
	yaw   float64
	lands float64 // the server's time when the hit lands
}

// The target to practise on.
const (
	dummyHealth = 100
	dummyGirth  = 0.6
)

// Spawn puts a thing in the world and tells everyone here. It gives the
// thing's ID, or 0 for a kind there is none of or a place that is none.
func (s *Server) Spawn(kind int, pos [3]float64, yaw float64) int {
	if kind != proto.Dummy || !finite(pos[0], pos[1], pos[2], yaw) {
		return 0
	}
	t := &thing{id: len(s.things) + 1, kind: kind, pos: pos, yaw: yaw, health: dummyHealth, most: dummyHealth, girth: dummyGirth}
	s.things = append(s.things, t)
	s.tell(nil, t.said())
	return t.id
}

// tell queues an event for every player who is here, but for one.
func (s *Server) tell(but *player, e proto.Event) {
	for _, o := range s.players {
		if o.here && o != but {
			o.out = append(o.out, e)
		}
	}
}

// stance takes a player's weapon out, or puts it away.
func (s *Server) stance(p *player, fighting bool) {
	if p.fighting == fighting {
		return
	}
	p.fighting = fighting
	if !fighting {
		p.blows = nil // a blow that has not landed is given up
	}
	s.tell(p, proto.Stanced{Who: p.number, Fighting: fighting})
}

// strike starts a player's blow.
func (s *Server) strike(p *player, r proto.Strike) {
	skill := weapon.Pick(r.Skill)
	if !p.fighting || skill == nil || !finite(r.Yaw) || len(p.blows) >= maxBlows {
		return
	}
	p.blows = append(p.blows, blow{skill: skill, yaw: r.Yaw, lands: s.now + skill.Act.HitTime()})
	s.tell(p, proto.Blow{Who: p.number, Skill: r.Skill})
}

// Tick lets time pass on the server: dt seconds since the last Tick. The
// blows whose hit moment has come land.
func (s *Server) Tick(dt float64) {
	if !(dt > 0) {
		return
	}
	s.now += math.Min(dt, maxTick)
	for _, p := range s.players {
		if !p.here || len(p.blows) == 0 {
			continue
		}
		rest := p.blows[:0]
		for _, b := range p.blows {
			if b.lands > s.now {
				rest = append(rest, b)
				continue
			}
			s.hit(p, b)
		}
		p.blows = rest
	}
}

// hit works out what a blow lands on, from where the player stands now.
func (s *Server) hit(p *player, b blow) {
	reach := weapon.Reach(b.skill)
	for _, t := range s.things {
		if !combat.Lands(b.skill.Act, reach, p.pos, b.yaw, t.pos, t.girth) {
			continue
		}
		harm := min(b.skill.Harm, t.health)
		t.health -= harm
		s.tell(nil, proto.Hurt{ID: t.id, By: p.number, Harm: harm, Health: t.health})
		if t.health == 0 && t.kind == proto.Dummy {
			// A target to practise on is whole again at once.
			t.health = t.most
			s.tell(nil, t.said())
		}
	}
}
