package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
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
	in           int // the world it is in
	id, kind     int
	pos          [3]float64
	yaw          float64
	health, most int
	girth        float64 // half its width, in blocks
	// since is when a creature's spawn cue started; 0 for the dummy.
	since float64
	// hidden is the dummy, out of the way during a sparring run: nobody
	// sees it or can hit it.
	hidden bool
	// brain is what a creature of a sparring run has in mind; nil for the
	// dummy.
	brain *brain
}

func (t *thing) said() proto.Thing {
	return proto.Thing{ID: t.id, Kind: t.kind, Pos: t.pos, Yaw: t.yaw, Health: t.health, Most: t.most, Since: t.since}
}

// blow is a blow on its way.
type blow struct {
	skill *combat.Skill
	yaw   float64
	lands float64 // the server's time when the hit lands
	seed  uint32  // the striker's, for the pieces it throws up
}

// The target to practise on.
const (
	dummyHealth = 100
)

// Spawn puts a thing on the land and tells everyone there. It gives the
// thing's ID, or 0 for a kind there is none of or a place that is none.
func (s *Server) Spawn(kind int, pos [3]float64, yaw float64) int {
	return s.spawn(proto.Land, kind, pos, yaw)
}

func (s *Server) spawn(in, kind int, pos [3]float64, yaw float64) int {
	if kind != proto.Dummy || !finite(pos[0], pos[1], pos[2], yaw) {
		return 0
	}
	s.lastID++
	t := &thing{in: in, id: s.lastID, kind: kind, pos: pos, yaw: yaw, health: dummyHealth, most: dummyHealth, girth: combat.DummyGirth}
	s.things = append(s.things, t)
	s.tellIn(in, nil, t.said())
	return t.id
}

// tell queues an event for every player who is here in the same world as
// a player, but for that player.
func (s *Server) tell(p *player, e proto.Event) { s.tellIn(p.in, p, e) }

// tellIn queues an event for every player who is here in a world, but for
// one.
func (s *Server) tellIn(in int, but *player, e proto.Event) {
	for _, o := range s.players {
		if o.here && o.in == in && o != but {
			o.out = append(o.out, e)
		}
	}
}

// meet tells a player who has come into a world of who and what is there,
// and tells those who are there of the player.
func (s *Server) meet(p *player) {
	for _, o := range s.players {
		if o.here && o.in == p.in && o != p {
			p.out = append(p.out, o.shown())
			if o.fighting {
				p.out = append(p.out, proto.Stanced{Who: o.number, Fighting: true})
			}
			o.out = append(o.out, p.shown())
			if p.fighting {
				o.out = append(o.out, proto.Stanced{Who: p.number, Fighting: true})
			}
		}
	}
	for _, t := range s.things {
		if t.in == p.in && !t.hidden {
			p.out = append(p.out, t.said())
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
		s.dropBlows(p) // a blow that has not landed is given up (#246)
	}
	s.tell(p, proto.Stanced{Who: p.number, Fighting: fighting})
}

// strike starts a player's blow.
func (s *Server) strike(p *player, r proto.Strike) {
	// The combo step (#235, #243) picks the blow: slash up has the basic
	// attack's harm, reach and shape, and the finisher the finisher
	// block's (fluidity.json).
	f := fluidity.Tuned()
	skill := weapon.Blow(r.Skill, r.Combo, f)
	if !p.fighting || p.down || skill == nil || !finite(r.Yaw) || len(p.blows) >= maxBlows {
		return
	}
	p.blows = append(p.blows, blow{skill: skill, yaw: r.Yaw, lands: s.now + hitIn(r, skill, f), seed: r.Seed})
	s.tell(p, proto.Blow{Who: p.number, Skill: r.Skill, Combo: r.Combo, At: r.At, Seed: r.Seed})
}

// hitIn gives how long after its Strike a blow's hit lands, in seconds. A
// skill's hit is at its clip's moment. A step of the combo hits at its
// moment in the combo (#243), counted from where the combo's clock was as
// the step started (Strike.At), which is held inside the clip: from its
// start to the hit.
func hitIn(r proto.Strike, skill *combat.Skill, f *fluidity.Fluidity) float64 {
	if r.Skill != 0 {
		return skill.Act.HitTime()
	}
	hit := f.StepHitMS(r.Combo)
	return (hit - math.Max(0, math.Min(hit, float64(r.At)))) / 1000
}

// roll is a player's dodge roll starting (#202). It cancels every blow of
// the player whose hit has not landed. A blow that has landed is not
// undone.
func (s *Server) roll(p *player) { s.dropBlows(p) }

// dropBlows gives up every blow of a player whose hit has not landed: a
// dodge roll (#202), putting the weapon away, or going down in Sparring
// (#246). The blow lands nothing and carves nothing, and the others in
// the player's world are told with BlowCancelled, so no game shows its
// hit. The player's own game ends the blow itself.
func (s *Server) dropBlows(p *player) {
	for _, b := range p.blows {
		s.tell(p, proto.BlowCancelled{Who: p.number, Seed: b.seed})
	}
	p.blows = nil
}

// Tick lets time pass on the server: dt seconds since the last Tick. The
// blows whose hit moment has come land.
func (s *Server) Tick(dt float64) {
	if !(dt > 0) {
		return
	}
	s.now += math.Min(dt, maxTick)
	// Move timed phases on before resolving blows. A blow is judged at its
	// planned landing time, so one due after a spawn cue must land in the
	// fight even when this Tick is the first to notice both boundaries.
	s.sparTick()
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
	// The creatures move and attack after the blows of this tick, so a
	// creature a blow defeated does nothing more.
	s.think()
	s.tellCarving(s.carving.Tick(s.now))
}

// hit works out what a blow lands on, from where the player stands now.
// A creature of a sparring run is hurt only by a player in the run, and
// not during its spawn cue. One whose health is gone is defeated, at the
// moment the blow lands.
func (s *Server) hit(p *player, b blow) {
	// The blade or the shield meets the ground whether or not it meets
	// anything else.
	s.carveBlow(p, b)
	reach := weapon.Reach(b.skill)
	var beaten []*thing
	for _, t := range s.things {
		if t.in != p.in || t.hidden || !combat.Lands(b.skill.Act, reach, p.pos, b.yaw, t.pos, t.girth) {
			continue
		}
		foe := t.kind != proto.Dummy
		if foe && (!s.sparring(p) || !t.active(b.lands)) {
			continue
		}
		harm := min(b.skill.Harm, t.health)
		if foe && t.brain.shelled(b.lands) {
			harm = 0 // the blow bounces off the shell
		}
		t.health -= harm
		s.tellIn(t.in, nil, proto.Hurt{ID: t.id, By: p.number, Harm: harm, Health: t.health})
		switch {
		case t.health > 0:
		case foe:
			beaten = append(beaten, t)
		default:
			// A target to practise on is whole again at once.
			t.health = t.most
			s.tellIn(t.in, nil, t.said())
		}
	}
	for _, t := range beaten {
		s.defeat(t, b.lands)
	}
}
