package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Those who drop in at what a keeper built for them, once its quest is done
// (#472): a lasting thing of the quest (quest.Lasting). Who it is, how large
// they are and where they go is what the quest's last step says of them. They
// are there for the keeper alone, on their own land, and want nothing.

const (
	visitEvery = 480.0 // seconds from one visit to the next
	visitFor   = 75.0
	visitLooks = 15.0 // how often what they come to is looked at again
	eveningAt  = 17.5 // hours: from when an evening guest is there, and until
	eveningTo  = 22.5
)

// questCall is a visit.
type questCall struct {
	who  string
	on   bool
	at   castPlace
	home questHome
}

// calls are the lasting things that are visits, the first that can be comes.
var calls = []struct {
	opens   string
	evening bool // they sit there on evenings, and not for a minute
}{{quest.CaptainVisits, true}, {quest.ChildVisits, false}}

// dropIn has a visitor come to a keeper's land and go again.
func (s *Server) dropIn(p *player) {
	c := &p.q.call
	c.on = false
	if p.in != proto.Land || len(p.journal.Opens) == 0 {
		return
	}
	at := cellOf(p.pos)
	if s.land.Owner(s.land.HexAt(at[0], at[2])) != p.number {
		return
	}
	hour := daytime.Built().Hour(s.day)
	for _, l := range calls {
		if !slices.Contains(p.journal.Opens, l.opens) {
			continue
		}
		// Each keeper's own time, so that a party has a visitor in turn.
		part := math.Mod(s.now+float64(p.number)*131, visitEvery)
		if l.evening && (hour < eveningAt || hour > eveningTo) || !l.evening && part > visitFor {
			continue
		}
		q, who := s.visitor(l.opens)
		if q == nil {
			continue
		}
		e, _ := p.journal.Quest(q.ID)
		if e.At == ([3]int{}) || !s.keepHome(p, &c.home, q.ID, e.At, visitLooks) {
			continue
		}
		if c.at, c.on = s.visitAt(&c.home, q, who); c.on {
			c.who = who.Who
			return
		}
	}
}

// visitor gives the quest a visit is of, and who comes: the one its last step
// has in what was built.
func (s *Server) visitor(opens string) (*quest.Quest, quest.Person) {
	for _, q := range s.questBook().Quests {
		if !slices.Contains(q.Rewards.Opens, opens) {
			continue
		}
		for _, o := range q.Steps[len(q.Steps)-1].People {
			if o.At != nil && o.At.In == quest.InBuild {
				return q, o
			}
		}
	}
	return nil, quest.Person{}
}

// visitAt gives where a visitor is: on the seat, or trying the bed. What was
// taken down has no visitor.
func (s *Server) visitAt(h *questHome, q *quest.Quest, o quest.Person) (castPlace, bool) {
	if o.At.ID == "seat" {
		part, there, _ := s.homePart(h, q, "seat")
		return s.onSeat(h, o.Size, part, 1), there
	}
	part, there, _ := s.homePart(h, q, "bed")
	if !there {
		return castPlace{}, false
	}
	return castPlace{in: proto.Land, pos: s.onBed(cellMid(part.At)), yaw: homeYaw(part) + math.Pi/2, size: o.Size, clip: castmodel.Sit}, true
}

// onBed gives the top of a bed: one of the Library stands on the floor, and one
// of blocks is the floor.
func (s *Server) onBed(at [3]float64) [3]float64 {
	c := cellOf(at)
	for _, f := range s.world.Fittings(c[0], c[1], c[2]) {
		if f.ID > 0 {
			at[1] += bedHigh
			break
		}
	}
	return at
}

const bedHigh = 0.75 // blocks
