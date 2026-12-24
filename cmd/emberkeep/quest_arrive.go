package main

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Those who arrive in a set piece. The Gardener comes to the table of the
// Great Hall at the end of her quest (#468), and sits down.
//
// The Old Keeper arrives at the end of Pip's Lessons (#467): in the quest's
// set piece he is not there until the lantern is full, and then warm light
// comes up out of the ground and he with it, to stand before the keeper. It
// is a short scene that stands in for his own way to come (#485).

// arriveAfter is how long a keeper must have been in a set piece for one who
// first shows there to be arriving, in seconds. Before that they were there
// already: the keeper came back in the middle of the talk.
const arriveAfter = 1.0

// arriveBack is how far behind the place a keeper talks to him at he stands,
// in blocks: he is as tall as a tower, so he looks over the wall.
const arriveBack = 34.0

// arriveSits is how long one who comes to the hall's table is on their feet
// before they sit down, in seconds.
const arriveSits = quest.ComeStandFor

// castComes sets how one of the cast is in a set piece: if they were not
// there a moment ago they are just coming, in rising light; in the Great Hall
// the giants sit; and on the lessons' ground the Old Keeper is on his feet,
// facing the keeper he came to.
func (g *game) castComes(s *castSpot, first bool) {
	if g.at.realm != proto.Scene {
		return
	}
	if first {
		s.Comes = g.quests.entered == g.entered && g.quests.age-g.quests.came > arriveAfter
		s.Faces = s.Yaw
	}
	switch g.at.scene {
	case "bramble_ground":
		if s.Key != "old_keeper" {
			return
		}
		if first {
			s.Rest = castmodel.Stand
			s.Faces = math.Atan2(g.player.Pos[2]-s.At[2], g.player.Pos[0]-s.At[0])
		}
		s.Yaw, s.Back = s.Faces, arriveBack
	case "hall_supper", "hall_seat":
		if !first {
			return
		}
		if m, ok := quest.Built().Cast.Member(s.Key); ok && m.Seat > 0 {
			s.Rest = castmodel.Sit
			if s.Comes {
				s.Rest, s.sits = castmodel.Stand, g.quests.age+arriveSits
			}
		}
	}
}

// castSits has those who came to a table sit down when it is time.
func (g *game) castSits() {
	for i := range g.folk {
		if s := &g.folk[i]; s.sits > 0 && g.quests.age >= s.sits {
			s.Rest, s.sits = castmodel.Sit, 0
		}
	}
}

// stoodBack gives the spots with each at where it is drawn.
func stoodBack(spots []castSpot) []castSpot {
	if !slices.ContainsFunc(spots, func(s castSpot) bool { return s.Back > 0 }) {
		return spots
	}
	out := slices.Clone(spots)
	for i := range out {
		s := &out[i]
		sin, cos := math.Sincos(s.Yaw)
		s.At[0], s.At[2] = s.At[0]-cos*s.Back, s.At[2]-sin*s.Back
	}
	return out
}
