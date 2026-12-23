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
func (p *player) toldProgress(xp int, f progress.Type) {
	p.out = append(p.out, proto.Progress{Character: p.char, XP: xp, Family: f})
}

// xpFrom is what gave a keeper XP and where, for the game's "+XP" (#367
// part 4).
type xpFrom struct {
	what proto.XPFor
	at   [3]float64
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

// pickLoadout keeps a PickLoadout as pickPerk keeps a PickPerk (#371): a
// loadout of skills the weapon has and has unlocked, none twice.
func (s *Server) pickLoadout(p *player, r proto.PickLoadout) {
	if s.mayPick(p) && r.Family >= 0 && r.Family < progress.Types &&
		s.weaponOf(r.Family).CheckLoadout(p.char.Weapons[r.Family].Level, r.Slots) == nil && p.char.Loadout[r.Family] != r.Slots {
		p.char.Loadout[r.Family] = r.Slots
		s.dirty = true
	}
	p.toldProgress(0, p.char.Hand)
}

// weaponOf gives the weapon of a family the server plays by.
func (s *Server) weaponOf(f progress.Type) *combat.Weapon {
	if w := s.weapons[f]; w != nil {
		return w
	}
	return combat.Of(f)
}

// onBar says whether a keeper may use skill n (its place from 1) of the
// weapon in hand: it is unlocked at their weapon level and on their
// fighting bar (#371). The basic attack, 0, always is.
func (s *Server) onBar(p *player, n int) bool {
	if n == 0 {
		return true
	}
	f := p.char.Hand
	if !f.Built() {
		return false // bare hands (#466)
	}
	return s.weaponOf(f).OnBar(n, p.char.Weapons[f].Level, p.char.Loadout[f])
}

// gained tells a keeper a gain, with what gave it and where, and marks
// the world to be saved, when the gain changed anything. A keeper level
// gained adds to their most health (#367 part 1) at once.
func (s *Server) gained(p *player, g progress.Gains, from xpFrom) {
	if !g.Changed() {
		return
	}
	s.dirty = true
	p.out = append(p.out, proto.Progress{Character: p.char, XP: g.XP, Family: p.char.Hand, For: from.what, At: from.at})
	if p.char.Level != g.KeeperFrom {
		s.levelHealth(p)
	}
}

// levelHealth works out a keeper's most health again after a keeper level
// gained. Outside a run they are whole at the new most, as after a change
// of gear (refit). In a Sparring or dungeon run the health the level adds
// is added to their health too, unless they are down, and everyone in the
// run's world is told, for the party's health bars.
func (s *Server) levelHealth(p *player) {
	most := p.most()
	s.fit(p)
	gain := p.most() - most
	switch {
	case gain == 0:
	case !s.inRun(p):
		p.health = p.most()
		p.out = append(p.out, p.vitals())
	default:
		if !p.down {
			p.health = min(p.most(), max(0, p.health+gain))
		}
		s.tellIn(p.in, nil, p.vitals())
	}
}

// sparXP gives every keeper in the Sparring run the XP of a creature
// defeated at a place: each gets it in full (#322 open question 1),
// within their daily Sparring cap.
func (s *Server) sparXP(r *run, at [3]float64) {
	t, day := s.tuning(), s.today()
	for _, p := range r.players {
		s.gained(p, p.char.SparGain(t, day), xpFrom{proto.XPEnemy, at})
	}
}

// bonus gives a player's perk bonuses for a weapon family (#322).
func (s *Server) bonus(p *player, f progress.Type) combat.Bonus {
	t := s.tuning()
	return func(stat string) float64 { return p.char.Bonus(t, f, stat) }
}

// levelled gives a blow's skill with what the keeper's levels give it
// (#367 part 1): the weapon family's level and the keeper level add harm,
// and the weapon family's level alone adds heal and ward (#371, S3).
// Every harm, heal and ward a blow gives comes from its skill (a hit, a
// shot and its burn, a spot), so this one place serves them all, once.
func (s *Server) levelled(p *player, skill *combat.Skill, f progress.Type) *combat.Skill {
	t := s.tuning()
	return combat.Levelled(skill, t.Harm(p.char, f), t.Heal(p.char, f))
}
