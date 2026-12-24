package server

import (
	"encoding/binary"
	"hash/fnv"
	"math"

	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Carving in the training grounds (#203): the hits of players' blows and
// of creatures' attacks take layers off the top of the floor. The rules are
// in internal/carve and data/effects/carve.json; this is where the server
// does them. Every player in the grounds is told with Carved and Healed.
// A player who arrives later gets the carved floor in the grounds' chunks.
//
// Carving changes no block the bodies stand on: a carved block is still a
// whole block to movement and collision, and creatures move on the flat at
// groundsFloor.

// carveMoves names the move each creature attack carves with.
var carveMoves = map[int]string{
	proto.SeedlingHop: carve.SproutlingLand,
	proto.EmberLunge:  carve.CinderhoundSkid,
	proto.BrambleRoll: carve.BramblebackRoll,
}

// openCarving starts the carving of the grounds, with the rules in use
// (carve.Tuned): the built-in ones, or design's -data in the game's own
// server.
// The ground round where players arrive and round the target is never
// carved, and nor is the wall's ring.
func (s *Server) openCarving() {
	r := carve.Tuned()
	s.carving = carve.NewGround(r, r.Grounds, proto.Grounds, s.grounds,
		carve.Spots{
			Arrival: [2]float64{GroundsStart[0], GroundsStart[2]},
			Target:  [2]float64{groundsDummy[0], groundsDummy[2]},
		},
		func(x, y, z int) bool {
			// The block's nearest point to the middle is on the wall's ring.
			nx := max(float64(x), min(groundsX, float64(x+1)))
			nz := max(float64(z), min(groundsZ, float64(z+1)))
			return math.Hypot(nx-groundsX, nz-groundsZ) > groundsRadius-2
		})
}

// tellCarving tells every player in the grounds what carving did.
func (s *Server) tellCarving(evs []proto.Event) {
	for _, e := range evs {
		s.tellIn(proto.Grounds, nil, e)
	}
}

// carveBlow carves the ground a player's blow meets, at its hit moment,
// from where the player stands now. A player whose feet are well above the
// floor, in a jump, does not reach it.
func (s *Server) carveBlow(p *player, b blow) {
	if p.in != proto.Grounds {
		return
	}
	r := s.carving.Rules()
	if h := p.pos[1] - groundsFloor; !(h >= -0.5 && h <= r.FeetAboveFloorMost) {
		return
	}
	move := carve.Swing
	switch {
	case b.skill.Act == pose.Slam:
		move = carve.Slam
	case b.skill.Act.Name == "finisher":
		return // the shield finisher carves nothing yet (#243)
	}
	s.tellCarving(s.carving.Carve(s.now, carve.Hit{
		Move:       move,
		Origin:     [3]float64{p.pos[0], groundsFloor, p.pos[2]},
		Facing:     b.yaw,
		BlowLength: b.reach,
		BlowWidth:  b.skill.Shape().Wide,
	}, b.seed))
}

// carveAt gives when an attack carves at once, in seconds from the start of
// its wind-up: a leap at its hit, as it lands; an attack that travels down
// a strip when its travel ends, as the roll comes to rest. A move that
// grows starts at its hit instead (carveTimes).
func carveAt(a *creature.Attack) float64 {
	if a.Form == combat.Circle || len(a.Path) == 0 {
		return a.WindUp
	}
	return max(a.WindUp, a.Path[len(a.Path)-1].At)
}

// carveTimes gives when an attack carves, in seconds from the start of its
// wind-up: once at carveAt, or for a move that grows (the Cinderhound's
// furrow) in steps from its hit (carve.Rules.Times). None for an attack
// that does not carve.
func (s *Server) carveTimes(a *creature.Attack) []float64 {
	move, ok := carveMoves[a.ID]
	if !ok {
		return nil
	}
	return s.carving.Rules().Times(move, a.WindUp, carveAt(a))
}

// carveAttack does step (from 1) of the steps of a creature's attack's
// carve, at a moment, whether or not it hit a player. Each step is a
// Carved event of its own.
func (s *Server) carveAttack(t *thing, step, steps int, at float64) {
	b := t.brain
	move, ok := carveMoves[b.attack.ID]
	if !ok {
		return
	}
	h := carve.Hit{Move: move, Facing: math.Atan2(b.way[1], b.way[0])}
	if steps >= 2 {
		h.Step, h.Steps = step, steps
	}
	if b.attack.Form == combat.Circle {
		h.Origin = [3]float64{b.area.At[0], groundsFloor, b.area.At[2]}
	} else {
		h.Origin = [3]float64{b.from[0], groundsFloor, b.from[2]}
		h.Travel = b.attack.Forward(carveAt(b.attack), b.toArea)
	}
	s.tellCarving(s.carving.Carve(s.now, h, creatureSeed(proto.Grounds, t.id, b.attack.ID, at)))
}

// creatureSeed is the seed the pieces of a creature's carve fly by: made
// from the world, the creature, its attack and the time of the hit, so it
// is the same on every game and different for each hit.
func creatureSeed(world, id, attack int, at float64) uint32 {
	h := fnv.New32a()
	var b [8]byte
	for _, v := range []uint64{uint64(world), uint64(id), uint64(attack), uint64(math.Round(at * 1000))} {
		binary.LittleEndian.PutUint64(b[:], v)
		h.Write(b[:])
	}
	return h.Sum32()
}

// telegraphed says that a creature's telegraph shows on the ground from
// now until its hit, then its flash and fade: carved ground under it does
// not grow back until then.
func (s *Server) telegraphed(t *thing, area combat.Area, hit float64) {
	if t.in != proto.Grounds {
		return // only the grounds carve (#324: later polish for dungeons)
	}
	s.carving.Telegraph(t.id, area, hit+s.carving.Rules().Regrow.TelegraphAfterHitMs/1000)
}

// telegraphCancelled says that a creature's telegraph fades out from a
// moment, as its attack stopped in the wind-up.
func (s *Server) telegraphCancelled(t *thing, at float64) {
	if t.brain == nil || t.in != proto.Grounds {
		return
	}
	s.carving.Telegraph(t.id, t.brain.area, at+s.carving.Rules().Regrow.TelegraphCancelMs/1000)
}

// groundsLeft is called after a player leaves the grounds: when nobody is
// left there, the carved ground grows back.
func (s *Server) groundsLeft() {
	for _, o := range s.players {
		if o.here && o.in == proto.Grounds {
			return
		}
	}
	s.tellCarving(s.carving.HealAll(s.now))
}
