package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Echoes (#486): a keeper who dodges a creature's move cleanly three
// times, and then wins, learns a funny copy of it (package echo). The leaves
// of a run are the keeper's own and are never saved; the Echoes learned and
// the best tries at the others are (codex.Known, form 19).
//
// An Echo is flavour. Nothing here changes anybody's health, place or
// harm, and nothing may: it only tells the others who does which.

// echoes are a keeper's Echoes now: the leaves lit in this run, by the
// Echo's id, and the Echo they do.
type echoes struct {
	leaves map[string]int
	told   []string // whose leaves their game shows

	doing string // "" for none
	with  int    // whom they do it with, as proto.Emoted has it
	in    int    // the world they do it in, and where they stood
	pos   [3]float64
	at    float64 // when it starts, and since when its friends may join
	until float64
	again float64 // when they may start another
}

// echoStray is how far a keeper may be from where they started and still be
// standing still.
const echoStray = 0.1

// echoDodged lights a leaf for a clean dodge of a creature's attack. An
// attack is one leaf, however many places it hits. The Nature Elemental's
// lights one for the seedling's Echo as well while a seedling stands near.
func (s *Server) echoDodged(p *player, t *thing, at float64) {
	s.echoLeaf(p, echo.Built().From(echoCreature(t)), at)
	if t.kind != proto.NatureElemental || t.run.delve == nil || t.run.delve.boss == nil {
		return
	}
	for _, sd := range t.run.delve.boss.seedlings {
		if flat(sd.pos, p.pos) <= echo.Built().Seedling {
			s.echoLeaf(p, echo.Built().From(echo.Seedling), at)
			return
		}
	}
}

// echoLeaf lights one leaf of an Echo the keeper has not learned, and keeps
// their best try.
func (s *Server) echoLeaf(p *player, e *echo.Echo, at float64) {
	if e == nil || p.known.Has(e.ID) || p.echo.leaves[e.ID] >= codex.EchoLeaves {
		return
	}
	if p.echo.leaves == nil {
		p.echo.leaves = map[string]int{}
	}
	p.echo.leaves[e.ID]++
	n := p.echo.leaves[e.ID]
	if !slices.Contains(p.echo.told, e.ID) {
		p.echo.told = append(p.echo.told, e.ID)
	}
	p.out = append(p.out, proto.CodexNote{What: proto.CodexLeaf, Entry: e.ID, Leaves: n, At: at})
	if k, best := p.known.Tried(e.ID, n); best {
		p.known, s.dirty = k, true
		p.out = append(p.out, proto.CodexNote{What: proto.CodexTry, Entry: e.ID, Leaves: n, At: at})
	}
}

// echoWon is a fight won: a wave, a room, or in a ward of the Keep one
// creature, whose kind is then given. Each keeper of the run who has three
// leaves of an Echo learns it, those who are down too.
func (s *Server) echoWon(r *run, kind string, at float64) {
	for _, p := range r.players {
		for i := range echo.Built().Echoes {
			e := &echo.Built().Echoes[i]
			if p.echo.leaves[e.ID] >= codex.EchoLeaves && (kind == "" || kind == e.Creature) {
				s.echoLearned(p, e, at)
			}
		}
	}
}

// echoLearned gives a keeper an Echo for good, and says who in this world
// learned it first.
func (s *Server) echoLearned(p *player, e *echo.Echo, at float64) {
	k, fresh := p.known.Find(e.ID)
	if !fresh {
		return
	}
	delete(p.echo.leaves, e.ID)
	p.known, s.dirty = k, true
	firsts, first := s.firsts.With(e.ID, p.name)
	p.out = append(p.out, proto.CodexNote{What: proto.CodexFound, Entry: e.ID, First: first, At: at})
	if !first {
		return
	}
	s.firsts = firsts
	for _, o := range s.players {
		if o.here {
			o.out = append(o.out, proto.Firsts{Firsts: s.firsts})
		}
	}
}

// emote does an Echo, joins in with a friend's, or stops.
func (s *Server) emote(p *player, r proto.Emote) {
	if r.Echo == "" {
		s.echoStop(p)
		return
	}
	book := echo.Built()
	e := book.Of(r.Echo)
	if e == nil || p.down || s.now < p.echo.again || s.embattled(p) {
		return
	}
	if r.With == 0 {
		if p.known.Has(e.ID) {
			s.echoStart(p, e, 0, s.now)
		}
		return
	}
	// Joining in: anybody near may, for the first seconds, learned or not.
	o := s.at(r.With)
	if o == nil || o == p || !s.echoing(o) || o.echo.doing != e.ID || o.in != p.in ||
		s.now > o.echo.at+book.Join || flat(o.pos, p.pos) > book.Reach || math.Abs(o.pos[1]-p.pos[1]) > book.Reach {
		return
	}
	lead := o.echo.with
	if lead == 0 {
		lead = o.number
	}
	if s.echoing(p) && p.echo.with == lead {
		return // they are in it
	}
	// All of them start together on the next beat.
	beat := e.Beat()
	at := o.echo.at + math.Max(1, math.Ceil((s.now-o.echo.at)/beat))*beat
	group := []*player{}
	for _, q := range s.players {
		if q == p || s.echoing(q) && q.in == p.in && q.echo.doing == e.ID && (q.echo.with == lead || q.number == lead) {
			group = append(group, q)
		}
	}
	for i, q := range group {
		s.echoStart(q, e, lead, at+float64(i)*e.Wave())
	}
}

// echoStart has a keeper do an Echo from at, and tells all who are there,
// the keeper too.
func (s *Server) echoStart(p *player, e *echo.Echo, with int, at float64) {
	p.echo.doing, p.echo.with, p.echo.in, p.echo.pos = e.ID, with, p.in, p.pos
	p.echo.at, p.echo.until, p.echo.again = at, at+e.Seconds, s.now+echo.Built().Again
	s.tellIn(p.in, nil, proto.Emoted{Who: p.number, Echo: e.ID, With: with, At: at})
}

// echoing says whether a keeper does an Echo now, or waits for its beat.
func (s *Server) echoing(p *player) bool {
	return p.here && p.echo.doing != "" && s.now < p.echo.until && p.in == p.echo.in
}

// echoStop ends a keeper's Echo before its time, and tells those who see
// it. In a world they left nobody sees them.
func (s *Server) echoStop(p *player) {
	if s.echoing(p) {
		s.tellIn(p.in, nil, proto.Emoted{Who: p.number, At: s.now})
	}
	p.echo.doing = ""
}

// tickEchoes stops the Echo of each keeper who moved, struck, went down or
// is in a fight, and tells each whose leaves went out: they lost, or the run
// is over.
func (s *Server) tickEchoes() {
	for _, p := range s.players {
		if !p.here {
			p.echo = echoes{}
			continue
		}
		if p.echo.doing != "" && (!s.echoing(p) || p.down || len(p.blows) > 0 || s.now < p.guardUntil || s.embattled(p) ||
			flat(p.pos, p.echo.pos) > echoStray || math.Abs(p.pos[1]-p.echo.pos[1]) > 3*echoStray) {
			s.echoStop(p)
		}
		p.echo.told = slices.DeleteFunc(p.echo.told, func(id string) bool {
			if p.echo.leaves[id] > 0 {
				return false
			}
			p.out = append(p.out, proto.CodexNote{What: proto.CodexLeaf, Entry: id, At: s.now})
			return true
		})
	}
}

// echoCreature gives the kind a thing is, as the Echoes name it.
func echoCreature(t *thing) string {
	for id, n := range kindNumbers {
		if n == t.kind {
			return id
		}
	}
	return ""
}
