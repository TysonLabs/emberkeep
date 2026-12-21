package server

import (
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Workshops (see package workshop): each player has their own, made the
// first time they go there. A player goes there from beside their own
// hearth and comes back to where they stood.
//
// Inside the server a player in a workshop is in a world of its own, a
// number made from the player's number, so that the rules that tell the
// players of one world about each other keep each workshop to its owner.
// The game is told proto.Workshop.

// workshopBase is above every world a game can name.
const workshopBase = 1 << 16

// workshopIn is the server's number for a player's workshop.
func workshopIn(number int) int { return workshopBase + number }

// workshopOwner gives the number of the player whose workshop a world is,
// or -1 for a world that is no workshop.
func workshopOwner(in int) int {
	if in > workshopBase && in < dungeonBase {
		return in - workshopBase
	}
	return -1
}

// workshop gives a player's workshop, made new if they have none yet.
func (s *Server) workshop(number int) *world.World {
	if s.workshops == nil {
		s.workshops = map[int]*world.World{}
	}
	w := s.workshops[number]
	if w == nil {
		w = workshop.Build()
		s.workshops[number] = w
	}
	return w
}

// Workshop returns a player's workshop, to read, or nil if they have not
// been there.
func (s *Server) Workshop(number int) *world.World { return s.workshops[number] }

// KeeperNumber gives the number of the keeper of a name in this world, for
// tools that read a saved world (keeptool export), or 0 if none has it.
func (s *Server) KeeperNumber(name string) int {
	for _, p := range s.players {
		if p != nil && p.name == name {
			return p.number
		}
	}
	return 0
}
