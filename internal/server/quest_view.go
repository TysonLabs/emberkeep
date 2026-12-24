package server

import (
	"cmp"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// What each keeper is told of their quests' things, of the cast and of the
// gold marks. Each keeper's is worked out anew and compared with what they
// were told: so it is right after any order of things, and two keepers on
// different steps never see each other's.

// castSees is how near a keeper must be for one of the cast to look at them.
const castSees = 10.0

// firstAwake is awake from the start: there would be nobody to talk to.
const firstAwake = "pip"

// tellQuests tells a keeper what changed.
func (s *Server) tellQuests(p *player) {
	if p.q.toldIn != p.in {
		// Another world: their game forgot all of the last one.
		p.q.toldIn = p.in
		p.q.props, p.q.cast, p.q.marker = map[questThing]proto.QuestProp{}, map[string]proto.CastAt{}, proto.QuestMarker{}
	}
	s.tellThings(p)
	s.tellCast(p)
	m := s.marker(p)
	if o := p.q.marker; o.Quest != m.Quest || o.Step != m.Step || o.Within != m.Within || !slices.Equal(o.Marks, m.Marks) {
		p.q.marker = m
		p.out = append(p.out, m)
	}
}

func (s *Server) tellThings(p *player) {
	now := map[questThing]proto.QuestProp{}
	tell := func(e proto.QuestProp) {
		t := questThing{e.Quest, e.Prop, e.Spot}
		now[t] = e
		if was, ok := p.q.props[t]; !ok || was != e {
			p.out = append(p.out, e)
		}
	}
	for _, e := range s.ownSeats(p) { // quest_feast.go
		tell(e)
	}
	said := ""
	for _, v := range s.views(p) {
		if v.q.ID == said {
			continue // another open step of the same quest (quest_order.go)
		}
		said = v.q.ID
		for _, e := range s.questProps(p, v) {
			t := questThing{e.Quest, e.Prop, e.Spot}
			if e.State == proto.PropCarried {
				// It goes with its carrier, whose place the game knows.
				if o, ok := p.q.props[t]; ok && o.State == e.State && o.Who == e.Who {
					e.Pos = o.Pos
				}
			}
			tell(e)
		}
	}
	var gone []questThing
	for t := range p.q.props {
		if _, ok := now[t]; !ok {
			gone = append(gone, t)
		}
	}
	slices.SortFunc(gone, func(a, b questThing) int {
		return cmp.Or(cmp.Compare(a.quest, b.quest), cmp.Compare(a.prop, b.prop), a.spot-b.spot)
	})
	for _, t := range gone {
		p.out = append(p.out, proto.QuestProp{Quest: t.quest, Prop: t.prop, Spot: t.spot, State: proto.PropAway})
	}
	p.q.props = now
}

func (s *Server) tellCast(p *player) {
	for _, m := range s.questBook().Cast.Members {
		c, ok := s.castAt(p, m.ID)
		e := proto.CastAt{Who: m.ID}
		if ok && c.in == p.in && !s.fightsHere(p, m) {
			e.Shown, e.Pos, e.Yaw, e.Size, e.Clip = true, c.pos, c.yaw, c.size, c.clip
			if scene := p.q.scene; scene != nil && scene.stage.Seats {
				e.Clip = s.atSupper(p, m) // quest_seats.go
			} else if scene != nil && m.Seat > 0 {
				for _, guest := range scene.stage.Cast {
					if guest.Who != m.ID || guest.After <= 0 {
						continue
					}
					e.Clip = castmodel.Stand
					if s.now >= scene.started+guest.After+quest.ComeStandFor {
						e.Clip = castmodel.Sit
					}
					break
				}
			}
			// Only the giants wait as a cold brazier until somebody lights it.
			e.Awake = m.ID == firstAwake || m.Seat == 0 || slices.Contains(p.journal.Met, m.ID)
			if !e.Awake {
				// They are asleep in the brazier that wakes them.
				q, pr, ok := s.questBook().ColdOf(m.ID)
				if ok && len(pr.Spots) > 0 && p.in == proto.Land {
					if at, ok := s.questPlace(p, q, "", pr.Spots[0].Place); ok && at.in == p.in {
						e.Pos = at.at
					}
				} else if !ok && p.in == proto.Land && m.Place != nil && !s.wanted(p, m.ID) {
					e = proto.CastAt{Who: m.ID} // no quest that wakes them is there yet
				}
			}
			if e.Awake && isNear(p.pos, c.pos, castSees) {
				e.Sees = p.number
			}
			if e.Clip == "" && m.Rest != "" && m.Place != nil && p.in == proto.Land {
				if at, ok := s.questPlace(p, nil, "", *m.Place); ok && at.at == c.pos {
					e.Clip = m.Rest // the room is low
				}
			}
			if clip := s.clipOf(p, m.ID); clip != "" && e.Awake && e.Clip == "" {
				e.Clip = clip
			}
		}
		was, told := p.q.cast[m.ID]
		was.At = 0
		if was == e || !told && !e.Shown {
			continue
		}
		p.q.cast[m.ID] = e
		e.At = s.now
		p.out = append(p.out, e)
	}
}

// markerOf gives where the gold marks of a step are, in the world its keeper
// is in.
func (s *Server) markerOf(p *player, v questView) proto.QuestMarker {
	m := proto.QuestMarker{Quest: v.q.ID, Step: v.e.Step}
	put := func(at questSpot, ok bool) {
		if ok && at.in == p.in && len(m.Marks) < proto.MaxMarkers && !slices.Contains(m.Marks, at.at) {
			m.Marks = append(m.Marks, at.at)
			m.Within = max(m.Within, at.reach)
		}
	}
	if p.q.scene != nil && p.q.scene.supper {
		return m
	}
	scene := v.q.SceneOf(v.i)
	inIt := p.q.scene != nil && p.q.scene.quest == v.q.ID && p.q.scene.id == scene
	place := func(pl quest.Place) {
		if pl.In == quest.InOwnLand {
			// Anywhere on their land: the hearth is the middle of it.
			at, ok := s.questPlace(p, v.q, scene, quest.Place{In: quest.InHearth})
			at.reach = s.land.Grid().Across() / 2
			put(at, ok)
			return
		}
		put(s.questPlace(p, v.q, scene, pl))
	}
	if scene != "" && !inIt {
		put(s.wayIn(p, v), true)
		return m
	}
	if s.moreMarks(p, v, put, place) {
		return m // quest_more.go
	}
	// The mark of an order is on what tells the answer, and after the Show
	// hint on the answer itself.
	if shown := v.s.Order != nil && p.q.helped && p.q.key == v.key(); v.s.Marker != nil && !shown {
		if at, ok := s.questPlace(p, v.q, scene, *v.s.Marker); ok && at.in == p.in {
			place(*v.s.Marker)
			return m
		}
	}
	who := func(id string) {
		if c, ok := s.castAt(p, id); ok {
			put(questSpot{in: c.in, at: c.pos, reach: quest.DefaultWithin}, true)
		}
	}
	// things marks what is still to fetch or use, or where to bring what is
	// in hand.
	things := func(prop string) {
		if h := p.q.hand; h != nil && h.quest == v.q.ID {
			if use, to := s.bringTo(v, h.prop); use == propBrought {
				if len(m.Marks) == 0 {
					place(to)
				}
				return
			}
		}
		for _, e := range s.questProps(p, v) {
			if e.Prop != prop || e.State != proto.PropHere {
				continue
			}
			// The answer: the next one only. One that keeps what was right shows
			// it from the start, as its card does (quest 11).
			if o := v.s.Order; o != nil && (o.Keeps || p.q.helped && p.q.key == v.key()) && o.Spots[min(len(v.e.Marks), len(o.Spots)-1)] != e.Spot {
				continue
			}
			put(questSpot{in: p.in, at: e.Pos, reach: quest.DefaultWithin}, true)
		}
	}
	switch {
	case s.fightMarks(p, v, put):
		// Where the creatures are, or come (quest_fight.go).
	case v.s.Go != nil:
		place(v.s.Go.To)
	case v.s.Find != nil:
		things(v.s.Find.Prop)
	case v.s.Carry != nil:
		things(v.s.Carry.Prop)
	case v.s.Use != nil:
		things(v.s.Use.Prop)
	case v.s.Order != nil:
		things(v.s.Order.Prop)
	case v.s.Match != nil:
		for _, pair := range v.s.Match.Pairs {
			things(pair.Prop)
		}
	case v.s.Defeat != nil:
		place(v.s.Defeat.At)
	case v.s.Protect != nil:
		place(v.s.Protect.At)
	case v.s.Scene != nil && len(v.s.Scene.Foes) > 0:
		if m := v.s.Scene.Mends; m != nil {
			things(m.Prop) // the thirsty flowers, while there are any (#468)
		}
		if len(m.Marks) == 0 {
			put(s.fightPlace(p, v))
		}
	case v.s.Scene != nil && v.s.Scene.At != nil:
		place(*v.s.Scene.At)
	case v.s.Scene != nil && inIt:
		if at, ok := s.supperMark(p); ok {
			put(at, true)
			break
		}
		// Where the one who comes will be, also before they are there.
		if c, ok := p.q.scene.stage.Comes(); ok {
			put(questSpot{in: p.in, at: c.At, reach: quest.DefaultWithin}, true)
			break
		}
		// Else what there is to look at.
		for _, l := range v.s.Look {
			if at, ok := s.questPlace(p, v.q, scene, l); ok {
				at.at = s.onFloor(at.in, at.at, 6) // the camera looks over it
				put(at, true)
			}
		}
	case v.s.Build != nil:
		place(quest.Place{In: quest.InOwnLand})
	case v.s.Follow != nil, v.s.Chase != nil:
		if w := p.q.walk; w != nil && w.key == v.key() {
			put(questSpot{in: w.in, at: w.pos, reach: quest.DefaultWithin}, true)
		}
	default:
		who(stepWho(v.s))
	}
	return m
}
