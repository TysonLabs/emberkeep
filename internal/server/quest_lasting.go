package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The lasting things of a quest (quest.Rewards.Opens) that a keeper uses, by
// proto.UseLasting (#473). Each is in the file of the group that built it.

// useLasting does what a lasting thing of the keeper's does. One who has not
// earned it, or is not where it works, is told so.
func (s *Server) useLasting(p *player, id string) {
	ok := quest.IDOK(id) && !p.down && slices.Contains(p.journal.Opens, id)
	if ok {
		switch id {
		case "high_lantern":
			ok = s.useHighLantern(p) // quest_trail.go
		case "supper_any_time":
			ok = s.goToSupper(p) // quest_feast.go
		default:
			ok = false // it is only to be seen
		}
	}
	if !ok {
		s.refuseQuest(p, "")
	}
}
