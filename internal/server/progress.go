package server

import (
	"github.com/TysonLabs/emberkeep/internal/combat"
	"time"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Season 1 progress (#322): each keeper's levels, XP and picks are kept
// in player.char, saved with the world (save.go, form 6), and told to the
// keeper in a proto.Progress when they join, after each pick and after
// each gain. The rules are package progress's, read from
// data/progress/progress.json.

// tuning gives the progress rules the server plays by.
func (s *Server) tuning() *progress.Tuning {
	if s.progress != nil {
		return s.progress
	}
	return progress.Built()
}

// today gives the day, in days since 1 January 1970 in the server's own
// time zone, for the Sparring XP cap.
func (s *Server) today() int64 {
	if s.clock != nil {
		return s.clock()
	}
	_, off := time.Now().Zone()
	return (time.Now().Unix() + int64(off)) / 86400
}

// toldProgress queues a keeper's progress for them.
func (p *player) toldProgress(xp int, f progress.Family) {
	p.out = append(p.out, proto.Progress{Character: p.char, XP: xp, Family: f})
}

// mayPick says whether a keeper may change their weapon, perks and
// mastery now: outside a fight (#321, #322 item 5). A fight is a Sparring
// run, a dungeon run (#324: weapons are fixed inside a dungeon), being
// down, or a blow under way. Holding the weapon out is not one: the
// training grounds keep keepers in fighting mode, and the Game Guide
// picks a weapon there.
func (s *Server) mayPick(p *player) bool {
	return !p.down && len(p.blows) == 0 && !s.inRun(p)
}

// pickPerk keeps a PickPerk when it may be kept, and tells the keeper
// their progress either way.
func (s *Server) pickPerk(p *player, r proto.PickPerk) {
	before := p.char
	if s.mayPick(p) && p.char.PickPerk(s.tuning(), r.Family, r.At, r.Choice) == nil && p.char != before {
		s.dirty = true
	}
	p.toldProgress(0, p.char.Hand)
}

// pickMastery keeps a PickMastery as pickPerk keeps a PickPerk.
func (s *Server) pickMastery(p *player, r proto.PickMastery) {
	before := p.char
	if s.mayPick(p) && p.char.PickMastery(s.tuning(), r.Family, r.Choice) == nil && p.char != before {
		s.dirty = true
	}
	p.toldProgress(0, p.char.Hand)
}

// gained tells a keeper a gain and marks the world to be saved, when the
// gain changed anything.
func (s *Server) gained(p *player, g progress.Gains) {
	if !g.Changed() {
		return
	}
	s.dirty = true
	p.toldProgress(g.XP, p.char.Hand)
}

// sparXP gives every keeper in the Sparring run the XP of a creature
// defeated: each gets it in full (#322 open question 1), within their
// daily Sparring cap.
func (s *Server) sparXP(r *run) {
	t, day := s.tuning(), s.today()
	for _, p := range r.players {
		s.gained(p, p.char.SparGain(t, day))
	}
}

// bonus gives a player's perk bonuses for a weapon family (#322).
func (s *Server) bonus(p *player, f progress.Family) combat.Bonus {
	t := s.tuning()
	return func(stat string) float64 { return p.char.Bonus(t, f, stat) }
}
