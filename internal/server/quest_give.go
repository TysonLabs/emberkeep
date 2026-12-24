package server

import (
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// What a quest gives, and what it lends. The weapon types and the keepsakes
// themselves are #466's (unlock.go).

// questGive gives a keeper a quest's rewards, once: questDone calls it as the
// quest becomes done.
func (s *Server) questGive(p *player, q *quest.Quest) proto.QuestReward {
	r := q.Rewards
	got := proto.QuestReward{Quest: q.ID, XP: r.XP, Essence: r.Essence, Type: progress.NoWeapon}
	if f, ok := progress.TypeByID(r.Weapon); ok {
		got.Type = f
		got.Piece, _ = s.giveWeapon(p, f)
	}
	if r.Keepsake != "" {
		if id, _ := s.giveKeepsake(p, r.Keepsake); id != 0 {
			got.Piece = id
		}
	}
	if r.Essence > 0 {
		p.kit.Essence += r.Essence
		p.toldGear(proto.ActNone, 0, proto.Kept)
	}
	if r.XP > 0 {
		s.gained(p, p.char.Gain(s.tuning(), r.XP), xpFrom{proto.XPQuest, p.pos})
	}
	s.dirty = true
	return got
}

// questOwed gives what a quest that is done could not give then: a weapon
// type or a keepsake that came into the game since.
func (s *Server) questOwed(p *player) {
	for _, q := range s.questBook().Quests {
		if !p.journal.Done(q.ID) {
			continue
		}
		if f, ok := progress.TypeByID(q.Rewards.Weapon); ok {
			s.giveWeapon(p, f)
		}
		if q.Rewards.Keepsake != "" {
			s.giveKeepsake(p, q.Rewards.Keepsake)
		}
	}
}

// lending gives the weapon type a keeper is to hold for a step, if that is
// not one of theirs to choose: the one the step lends, or, for a keeper who
// has none that would do, one a fight or a blow of the step needs. So nobody
// is stuck with bare hands before a thing that wants a blow.
func lending(p *player, st *quest.Step) (progress.Type, bool) {
	if f, ok := progress.TypeByID(st.Lend); ok && f.Built() {
		return f, true
	}
	var h *quest.Hit
	switch {
	case st.Use != nil:
		h = st.Use.Hit
	case st.Scene != nil:
		h = st.Scene.Hit
	}
	if h != nil {
		if f, ok := progress.TypeByID(h.Weapon); ok && f.Built() && !p.char.Has(f) {
			return f, true
		}
	}
	fight := st.Defeat != nil || st.Protect != nil || st.Scene != nil && len(st.Scene.Foes) > 0 || st.Order != nil && len(st.Order.Foes) > 0 || h != nil
	if fight && (p.lent && !p.lentOver.Built() || !p.char.Hand.Built()) {
		return progress.SwordShield, true
	}
	return progress.NoWeapon, false
}

// questLending puts the weapon a step lends in a keeper's hands while they
// look at that step, and takes it back after. The weapon of a step in a set
// piece is lent in there only: outside, in a dungeon and in Sparring a keeper
// plays with their own.
func (s *Server) questLending(p *player) {
	want, ok := progress.NoWeapon, false
	if v, is := s.current(p); is && p.isWhere(v) && !inDungeon(p.in) && !s.sparring(p) {
		want, ok = lending(p, v.s)
	}
	switch {
	case p.down:
	case ok && !(p.lent && p.char.Hand == want):
		s.lend(p, want)
	case !ok && p.lent && !p.trying: // #469: tried in the training grounds
		s.takeBack(p)
	}
}
