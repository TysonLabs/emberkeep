package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Talks. A keeper has one talk open at a time and the others wait. Only the
// talk of a talk step or a choose step is part of what is to be done, and it
// can always be asked for again: so a talk that is lost loses nothing.

// questTalkReach is how near one of the cast must be to talk, in blocks: the
// giants are wide.
const questTalkReach = 9.0

// maxTalks is the most talks that wait for one keeper.
const maxTalks = 8

type questTalk struct{ quest, talk, who string }

// speaker gives who says a talk: the first of the cast to speak, else the
// quest's giver.
func speaker(q *quest.Quest, id string) string {
	t, _ := q.Talk(id)
	for _, l := range t.Lines {
		if l.Who != quest.You {
			return l.Who
		}
	}
	return q.Giver
}

// say opens a talk for a keeper, or lets it wait for the one that is open. No
// talk is "", and who is "" for whoever speaks first.
func (s *Server) say(p *player, q *quest.Quest, id, who string) {
	if _, ok := q.Talk(id); !ok || len(p.q.talks) >= maxTalks {
		return
	}
	if who == "" {
		who = speaker(q, id)
	}
	t := questTalk{q.ID, id, who}
	if slices.Contains(p.q.talks, t) {
		return
	}
	p.q.talks = append(p.q.talks, t)
	if len(p.q.talks) == 1 {
		s.openTalk(p)
	}
}

// openTalk tells a keeper of the talk that is first now.
func (s *Server) openTalk(p *player) {
	if len(p.q.talks) == 0 {
		return
	}
	t := p.q.talks[0]
	p.q.talkAt = s.now
	p.out = append(p.out, proto.TalkOpened{Quest: t.quest, Talk: t.talk, Who: t.who})
}

// staleTalk ends a talk a game never ended.
func (s *Server) staleTalk(p *player) {
	if len(p.q.talks) > 0 && s.now >= p.q.talkAt+questAnswer {
		p.q.talks = p.q.talks[1:]
		s.talkOver(p)
		s.openTalk(p)
	}
}

// stepTalk gives the talk a step is, and who it is with.
func stepTalk(st *quest.Step) (talk, who string) {
	switch {
	case st.Talk != nil:
		return st.Talk.Talk, st.Talk.Who
	case st.Choose != nil:
		return st.Choose.Talk, st.Choose.Who
	}
	return "", ""
}

// talkRequest does a keeper's part in a talk.
func (s *Server) talkRequest(p *player, r proto.TalkAct) {
	switch r.Act {
	case proto.TalkStart:
		if quest.IDOK(r.Who) && !s.startTalk(p, r.Who) {
			s.refuseQuest(p, "")
		}
	case proto.TalkEnd, proto.TalkAnswer:
		s.endTalk(p, r)
	}
}

// startTalk talks to one of the cast: the talk a step wants of them, or what
// they said as the step began, once more.
func (s *Server) startTalk(p *player, who string) bool {
	if _, ok := s.questBook().Cast.Member(who); !ok || p.down {
		return false
	}
	at, ok := s.castAt(p, who)
	if !ok || !isNear(p.pos, at.pos, questTalkReach) && !s.atTalk(p, who) {
		return false
	}
	open := func(q *quest.Quest, id string) bool {
		t := questTalk{q.ID, id, who}
		if len(p.q.talks) == 0 || p.q.talks[0] != t {
			// It goes before what waits, and what was open is over.
			rest := slices.DeleteFunc(slices.Clone(p.q.talks[min(1, len(p.q.talks)):]), func(o questTalk) bool { return o == t })
			p.q.talks = append([]questTalk{t}, rest...)
		}
		s.openTalk(p)
		return true
	}
	// The talk of a step in a set piece is had in there, and not with the same
	// one at home.
	all := slices.DeleteFunc(s.views(p), func(v questView) bool { return !p.isWhere(v) })
	for _, v := range all {
		if id, w := stepTalk(v.s); w == who && v.of == p {
			return open(v.q, id)
		}
	}
	for _, v := range all {
		if v.s.Before != "" && speaker(v.q, v.s.Before) == who {
			return open(v.q, v.s.Before)
		}
	}
	return false
}

// atTalk says whether a keeper is at the gold mark of a talk step with one who
// is too large to stand there: a hat on the grass, and its giant behind a hill.
func (s *Server) atTalk(p *player, who string) bool {
	v, ok := s.current(p)
	if !ok {
		return false
	}
	if _, w := stepTalk(v.s); w != who || v.s.Marker == nil || !p.isWhere(v) {
		return false
	}
	at, ok := s.questPlace(p, v.q, v.q.SceneOf(v.i), *v.s.Marker)
	return ok && at.in == p.in && isNear(p.pos, at.at, questTalkReach)
}

// endTalk ends the talk that is open, with an answer or without. Anything
// else said of a talk is from a game that is behind, or a strange one.
func (s *Server) endTalk(p *player, r proto.TalkAct) {
	if s.prizeRead(p, r) {
		return // quest_peace.go
	}
	if len(p.q.talks) == 0 || p.q.talks[0].quest != r.Quest || p.q.talks[0].talk != r.Talk {
		return
	}
	t := p.q.talks[0]
	q := s.questBook().Quest(t.quest)
	if q == nil {
		p.q.talks = p.q.talks[1:]
		s.openTalk(p)
		return
	}
	talk, _ := q.Talk(t.talk)
	did := quest.Did{What: quest.DidTalk, Talk: t.talk}
	then := ""
	if r.Act == proto.TalkAnswer {
		choices := talk.Offered(p.journal)
		i := slices.IndexFunc(choices, func(c quest.Choice) bool { return c.ID == r.Choice })
		if i < 0 {
			return // no such answer, or not for them: the talk stays open
		}
		did.Choice, then = r.Choice, choices[i].Then
		s.tellAnswer(p, q.ID, t.talk, r.Choice)
	}
	p.q.talks = p.q.talks[1:]
	s.talkOver(p)
	if _, ok := q.Talk(then); ok {
		p.q.talks = slices.Insert(slices.Clone(p.q.talks), 0, questTalk{q.ID, then, speaker(q, then)})
	}
	s.openTalk(p)
	if e, ok := p.journal.Quest(q.ID); ok && did.Choice != "" {
		if n := e.Answered(did.Choice); len(n.Choices) != len(e.Choices) {
			s.setJournal(p, p.journal.With(n))
		}
	}
	if v, ok := s.ownView(p, q.ID); ok {
		// Of steps in any order it is the one this talk is of (#473).
		for _, o := range v.open() {
			if id, _ := stepTalk(o.s); id == t.talk {
				v = o
				break
			}
		}
		s.apply(p, p, v, did)
	}
}
