package server

import "github.com/TysonLabs/emberkeep/internal/proto"

// Peace for a keeper who reads (#501): while a talk or the pages of a reward
// have the screen, their body stands still and they cannot fight. So:
//
//   - The creatures of a quest wait. With everybody of the fight reading
//     nobody comes out, nobody comes nearer and nobody strikes, and an attack
//     that was winding up is called off. It goes on a breath after the talk.
//   - With friends who are not reading the fight goes on for them. The one
//     who reads is not gone for, and nothing hurts them.
//   - In the wards of the Keep it is the same but that the creatures never
//     wait: the ward is everybody's.
//
// It cannot be a shield for ever. A keeper has so many seconds of it in a
// fight, more when nobody else has to fight on, and they come back slowly.
// Sparring and the dungeons know nothing of it: their rules are their own.

const (
	peaceBreath = 1.5   // seconds between a talk and the fight, to look up
	peaceAlone  = 300.0 // the longest a fight waits, with everybody in it reading
	peaceParty  = 60.0  // the longest one is spared while others fight
	peaceBack   = 0.2   // the seconds that come back for each without a talk
	prizeFor    = 60.0  // the longest the pages of a reward are taken to be read
)

// peaceful is what a run knows of those who read in it.
type peaceful struct {
	all  float64             // how long everybody read at once
	each map[*player]float64 // how long each did while others fought
}

// reading says whether a talk or the end of a quest has a keeper's screen, or
// had it a breath ago.
func (s *Server) reading(p *player) bool {
	return len(p.q.talks) > 0 || p.q.prize != "" && s.now < p.q.prizeTo || s.now < p.q.breathTo
}

// allRead says whether everybody in a run is reading.
func (s *Server) allRead(r *run) bool {
	for _, p := range r.players {
		if !s.reading(p) {
			return false
		}
	}
	return len(r.players) > 0
}

// inPeace says whether the creatures of a run let a keeper be: they read, and
// have not read for too long.
func (s *Server) inPeace(r *run, p *player) bool {
	switch {
	case r == nil || r.quest == nil && r.kw == nil || !s.reading(p):
		return false
	case s.allRead(r):
		return r.peace.all < peaceAlone
	}
	return r.peace.each[p] < peaceParty
}

// waits says whether the creatures of a quest's fight wait for everybody in
// it to have read.
func (s *Server) waits(r *run) bool {
	return r.quest != nil && s.allRead(r) && r.peace.all < peaceAlone
}

// passPeace counts dt seconds more of reading in every fight.
func (s *Server) passPeace(dt float64) {
	count := func(r *run) {
		all := s.allRead(r)
		add := func(n float64, reads bool, most float64) float64 {
			if reads {
				return min(n+dt, most)
			}
			return max(0, n-dt*peaceBack)
		}
		r.peace.all = add(r.peace.all, all, peaceAlone)
		for _, p := range r.players {
			reads := !all && s.reading(p)
			if n := r.peace.each[p]; n > 0 || reads {
				if r.peace.each == nil {
					r.peace.each = map[*player]float64{}
				}
				r.peace.each[p] = add(n, reads, peaceParty)
			}
		}
	}
	for _, r := range s.questFights {
		count(r)
	}
	for _, kw := range s.wardsOnLand() {
		if kw.run != nil {
			count(kw.run)
		}
	}
}

// waitOn is a creature of a quest while its fight waits: it takes back what
// it was about to do, and stands. What it threw already flies on and hurts
// nobody who reads.
func (s *Server) waitOn(t *thing) {
	b := t.brain
	s.interrupt(t, s.now)
	if b.attack != nil {
		s.follow(t)
	}
	if b.barks > 0 {
		b.barkTo = s.now + b.barks // it barks for as long as it would have
	}
}

// talkOver gives a keeper their breath as a talk ends.
func (s *Server) talkOver(p *player) { p.q.breathTo = s.now + peaceBreath }

// prizeShown notes that the end of a quest comes on a keeper's screen, and
// prizeRead that its game says it was read (proto.TalkEnd with no talk).
func (s *Server) prizeShown(p *player, quest string) { p.q.prize, p.q.prizeTo = quest, s.now+prizeFor }

func (s *Server) prizeRead(p *player, r proto.TalkAct) bool {
	if r.Act != proto.TalkEnd || r.Talk != "" || r.Quest == "" {
		return false
	}
	if p.q.prize == r.Quest {
		p.q.prize = ""
		s.talkOver(p)
	}
	return true
}
