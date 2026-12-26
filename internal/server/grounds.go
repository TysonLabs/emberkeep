package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The training grounds: a small arena beside the land, with a target to
// practise on. It is the first world of a server that is not the land.
// It is made new each time the server starts and is never saved; nothing
// in it can be built on or broken. Hits carve the top of its floor, and
// the floor grows back (carving.go).
//
// A player goes there from beside their own hearth, and comes back to
// where they stood. travel also takes a player to their workshop
// (workshop.go) and home again.

// The shape of the grounds, in blocks.
const (
	groundsX, groundsZ = 96, 96 // the middle
	groundsFloor       = 8      // the height of the floor's top: feet stand here
	groundsRadius      = 20     // to the outside of the wall
	groundsRing        = 13     // the sand in the middle
	groundsWall        = 4      // how high the wall stands
)

// HearthReach is how far from the middle of their own hearth a player may
// stand and still travel from it, in blocks. Where a player first stands
// on their land is in reach.
const HearthReach = 12.0

// GroundsStart is where a player arrives in the training grounds, and the
// way they face: towards the target.
var (
	GroundsStart    = [3]float64{groundsX + 0.5, groundsFloor, groundsZ - 7.5}
	GroundsStartYaw = math.Pi / 2
	groundsDummy    = [3]float64{groundsX + 0.5, groundsFloor, groundsZ + 0.5}
)

// buildGrounds makes the arena: a round floor of stone with sand in the
// middle, and a wall of brick around it.
func buildGrounds() *world.World {
	w := new(world.World)
	for dx := -groundsRadius; dx <= groundsRadius; dx++ {
		for dz := -groundsRadius; dz <= groundsRadius; dz++ {
			far := math.Hypot(float64(dx), float64(dz))
			if far > groundsRadius {
				continue
			}
			x, z := groundsX+dx, groundsZ+dz
			for y := 0; y < groundsFloor; y++ {
				b := world.Stone
				if y == groundsFloor-1 && far <= groundsRing {
					b = world.Sand
				}
				w.Set(x, y, z, b)
			}
			if far > groundsRadius-2 {
				for y := groundsFloor; y < groundsFloor+groundsWall; y++ {
					w.Set(x, y, z, world.Brick)
				}
			}
		}
	}
	return w
}

// openGrounds makes the training grounds and stands the target in them.
func (s *Server) openGrounds() {
	s.grounds = buildGrounds()
	s.spawn(proto.Grounds, proto.Dummy, groundsDummy, -math.Pi/2)
	s.dummy = s.things[len(s.things)-1]
	s.openCarving()
	s.openStraws() // #484
}

// Grounds returns the training grounds, to read.
func (s *Server) Grounds() *world.World { return s.grounds }

// travel takes a player to another world of the server. From a dungeon
// the only way is home, and it leaves the run (#324); so from a
// quest's scene (#462).
func (s *Server) travel(p *player, to int) {
	var w *world.World
	in, start, yaw := to, GroundsStart, GroundsStartYaw
	switch to {
	case proto.Grounds, proto.Workshop:
		// From anywhere: the land, or the other of the two (protocol 9).
		if to == proto.Grounds && p.in == proto.Grounds || to == proto.Workshop && p.in == workshopIn(p.number) || inDungeon(p.in) || inScene(p.in) {
			return
		}
		w = s.grounds
		if to == proto.Workshop {
			w, in = s.workshop(p.number), workshopIn(p.number)
			start, yaw = workshop.Start, workshop.StartYaw
		}
	case proto.Land:
		if p.in == proto.Land {
			return
		}
		// A lever door may have been closed while the keeper was away.
		// Open it before sending the land they return to, if they left
		// from inside its room.
		s.reopenLeverRoom(p.left, physics.HalfWidth)
		w = s.world
	default:
		return
	}
	s.quitDungeon(p)
	s.move(p, to, in, w, start, yaw)
}

// move puts a player in another world: to is what their game is told (a
// proto world), in the server's number for it, w its blocks, and start
// and yaw where they arrive, unless it is the land: then they are back
// where they left it.
func (s *Server) move(p *player, to, in int, w *world.World, start [3]float64, yaw float64) {
	// A player who leaves the grounds leaves the run. Those in the world
	// the player leaves see them go.
	s.sweepLoot(p) // #604
	s.leaveRun(p)
	s.tryOver(p)    // #469
	s.questMoves(p) // #462
	s.dropOwn(p)    // every placed or standing thing ends in the world left
	if p.in == proto.Land {
		s.leaveWard(p) // #443
		s.unwatch(p)
	}
	s.unblock(p)
	s.endCounter(p)
	s.tell(p, proto.Gone{Who: p.number})
	p.blows = nil
	left := p.in
	if to == proto.Land {
		p.pos, p.yaw = p.left, p.leftYaw
		p.loadsUntil = s.now + loadTime // they may have left it inside a ward
		p.aim = p.yaw
	} else {
		if p.in == proto.Land {
			// Home is where they left the land, even after a second world.
			p.left, p.leftYaw = p.pos, p.yaw
		}
		p.pos, p.yaw = start, yaw
		p.aim = p.yaw
	}
	p.in, p.prev = in, p.pos
	if left == proto.Grounds {
		s.groundsLeft()
	}
	stored := w.StoredChunks()
	p.out = append(p.out, proto.Entered{World: to, At: p.pos, Yaw: p.yaw, Chunks: len(stored)})
	for _, c := range stored {
		p.out = append(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
	}
	s.meet(p)
	if to == proto.Grounds {
		s.joinDuel(p) // #635
		s.joinGrounds(p)
	}
}
