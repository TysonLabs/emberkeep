package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Winning a fight by being kind (#468): in a scene with thirsty things
// (quest.Mends) a healing circle over one of them mends it, and that takes a
// share of a creature's bad mood away. Blows work as well. What is mended is
// of the fight, as its creatures' health is: a fight that starts again has
// everybody thirsty again.

// mendsOf gives what can be mended in a run of a quest, or nil.
func (r *run) mendsOf() *quest.Mends {
	if r.quest == nil || r.quest.step.Scene == nil {
		return nil
	}
	return r.quest.step.Scene.Mends
}

// mendThings mends the thirsty things a friend's circle is over, at one of
// its ticks.
func (s *Server) mendThings(g *spot, at float64) {
	r := s.questFightOf(g.by)
	if r == nil || r.in != g.in || g.skill.Spot.Heal <= 0 {
		return
	}
	m, f := r.mendsOf(), r.quest
	if m == nil {
		return
	}
	pr, _ := f.q.Prop(m.Prop)
	area := g.area()
	for n, sp := range pr.Spots {
		if f.mended[n+1] || len(r.foes) == 0 {
			continue
		}
		to, ok := s.questPlace(g.by, f.q, f.q.SceneOf(f.i), sp.Place)
		if !ok || to.in != g.in || !area.Inside(to.at, 0) {
			continue
		}
		if f.mended == nil {
			f.mended = map[int]bool{}
		}
		f.mended[n+1] = true
		t := r.foes[0]
		for _, o := range r.foes {
			if o.health > t.health {
				t = o // the crossest first
			}
		}
		t.health -= min(t.health, max(1, int(math.Ceil(float64(t.most)*m.Share))))
		s.tellThing(t, proto.Hurt{ID: t.id, By: g.by.number, Harm: 0, Health: t.health, Cause: proto.CauseSpot})
		if t.health <= 0 {
			s.defeat(t, at)
			continue
		}
	}
}

// questHalf says the talk of a fight whose creatures have lost half of their
// bad mood, once, in small bubbles nobody has to answer.
func (s *Server) questHalf(r *run) {
	m, f := r.mendsOf(), r.quest
	if m == nil || m.Half == "" || f.halfTo || len(r.foes) == 0 || f.next < len(f.list) {
		return
	}
	left, most := 0, 0
	for _, t := range r.foes {
		left, most = left+t.health, most+t.most
	}
	if left*2 > most {
		return
	}
	f.halfTo = true
	for _, p := range r.players {
		p.out = append(p.out, proto.TalkOpened{Quest: f.q.ID, Talk: m.Half, Who: speaker(f.q, m.Half), Small: true})
	}
}

// isMended says whether a thing a fight can mend is glad, for a keeper in it.
func (s *Server) isMended(p *player, v questView, prop string, spot int) bool {
	if v.s.Scene == nil || v.s.Scene.Mends == nil || v.s.Scene.Mends.Prop != prop {
		return false
	}
	r := s.questFightOf(p)
	return r != nil && r.quest.q == v.q && r.quest.mended[spot]
}

// fightsHere says whether one of the cast is a creature of the fight a keeper
// is on their way to or in: they are not standing about as well.
func (s *Server) fightsHere(p *player, m quest.Member) bool {
	v, ok := s.current(p)
	if !ok || p.q.scene == nil || v.q.SceneOf(v.i) != p.q.scene.id {
		return false
	}
	for _, wave := range foesOf(v.s) {
		for _, f := range wave {
			if f.Name == m.Name {
				return true
			}
		}
	}
	return false
}
