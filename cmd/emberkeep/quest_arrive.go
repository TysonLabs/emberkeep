package main

import (
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Those who arrive in a set piece. The Gardener comes to the table of the
// Great Hall at the end of her quest (#468), and sits down. The Old Keeper
// comes to the lessons' ground as he does to a fight (giant.go, #485).

// arriveAfter is how long a keeper must have been in a set piece for one who
// first shows there to be arriving, in seconds. Before that they were there
// already: the keeper came back in the middle of the talk.
const arriveAfter = 1.0

// arriveSits is how long one who comes to the hall's table is on their feet
// before they sit down, in seconds.
const arriveSits = quest.ComeStandFor

// castComes sets how one of the cast is as they first show in a set piece: if
// they were not there a moment ago they are just coming, in rising light; and
// in the Great Hall the giants sit.
func (g *game) castComes(s *castSpot) {
	if g.at.realm != proto.Scene {
		return
	}
	s.Comes = g.quests.entered == g.entered && g.quests.age-g.quests.came > arriveAfter
	if !g.atTable() {
		return
	}
	if m, ok := quest.Built().Cast.Member(s.Key); ok && m.Seat > 0 {
		s.Rest = castmodel.Sit
		if s.Comes {
			s.Rest, s.sits = castmodel.Stand, g.quests.age+arriveSits
		}
	}
}

// atTable says whether the set piece the keeper is in is the hall at supper
// (quest.Stage.Seats), or one that somebody comes to a table of it in.
func (g *game) atTable() bool {
	st := g.questBook().Stage(g.at.scene)
	if st == nil {
		return false
	}
	_, comes := st.Comes()
	return st.Seats || comes
}

// castSits has those who came to a table sit down when it is time.
func (g *game) castSits() {
	for i := range g.folk {
		if s := &g.folk[i]; s.sits > 0 && g.quests.age >= s.sits {
			s.Rest, s.sits = castmodel.Sit, 0
		}
	}
}
