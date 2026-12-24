package server

import (
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Weapon types are unlocked by quests (#466). The server refuses a type the
// keeper has not unlocked: holding it, wearing one and making one. A keeper
// may have bare hands (progress.NoWeapon): they walk, build and quest, but
// strike nothing, and a dungeon or Sparring sends them to Pip first.

// LessonsFirst is the switch of #467: true starts every new keeper with bare
// hands and no weapon type unlocked, to get their first from Pip's Lessons.
// While it is false they start with the four basic weapons, as before. It
// changes no keeper a world has already. Turn it on when the lessons are in
// data/quests; Config.Lessons does it for one server.
const LessonsFirst = false

// lessonsFirst says whether a new keeper starts with bare hands here.
func (s *Server) lessonsFirst() bool { return LessonsFirst || s.lessons }

// newKeeper gives a new keeper their progress and their gear.
func (s *Server) newKeeper(p *player) {
	defer s.armAll(p)
	if s.lessonsFirst() {
		p.char, p.kit = progress.Newcomer(), gear.StartBare(s.gearTuning())
		return
	}
	p.char = progress.New()
	p.kit = gear.Start(s.gearTuning(), p.char.Hand)
}

// giveWeapon unlocks a weapon type for a keeper, as a quest does, with a
// first weapon of it (at half their keeper level, progress.Unlock), and
// gives that weapon's piece. Bare hands take it up at once; other hands keep
// what they hold. It is not told as an answer to a request. A type that is
// not built, or that they had, changes nothing: ok is false. It may be
// called at any time, in a fight or a dungeon too.
func (s *Server) giveWeapon(p *player, f progress.Type) (piece uint32, ok bool) {
	if !p.char.Unlock(f) {
		return 0, false
	}
	s.dirty = true
	kit, first := p.kit.FirstWeapon(s.gearTuning(), f)
	p.kit = kit
	switch {
	case p.lent && p.char.Hand == f:
		p.lent, p.trying = false, false // it is theirs now
		s.takeUp(p, f)
	case p.lent && !p.lentOver.Built():
		p.lentOver = f
	case !p.char.Hand.Built():
		s.takeUp(p, f)
	}
	p.toldGear(proto.ActNone, 0, proto.Kept)
	p.toldProgress(0, p.char.Hand)
	return first.ID, true
}

// giveKeepsake gives a keeper a keepsake, as a quest does, and its piece. It
// goes in the pack, however full. ok is false for one they had, and for an
// id that is none.
func (s *Server) giveKeepsake(p *player, id string) (piece uint32, ok bool) {
	kit, g, is := p.kit.GiveKeepsake(s.gearTuning(), id)
	if !is || kit.Equal(p.kit) {
		return g.ID, false
	}
	p.kit, s.dirty = kit, true
	p.toldGear(proto.ActNone, 0, proto.Kept)
	return g.ID, true
}

// knowAll keeps "I know all this!" (proto.QuestKnowAll): the four basic
// weapons at once, without the lessons. A keeper who has some already gets
// the rest. The keeper hears their Gear and Progress, and their Journal.
func (s *Server) knowAll(p *player) {
	if s.inRun(p) || inDungeon(p.in) || p.down {
		p.out = append(p.out, proto.QuestNote{Note: proto.NoteQuestRefused, At: s.now})
		return
	}
	for f := range progress.Type(progress.Basics) {
		s.giveWeapon(p, f)
	}
	if !p.journal.KnowsAll {
		p.journal.KnowsAll, s.dirty = true, true
	}
	p.out = append(p.out, proto.Journal{Journal: p.journal})
}

// lend puts a weapon of a type in a keeper's hands for a step of a quest
// (quest.Step.Lend), unlocked or not. Only its first skills work, it gains
// nothing, and the keeper cannot change weapons until takeBack.
func (s *Server) lend(p *player, f progress.Type) {
	if !f.Built() || p.lent && p.char.Hand == f {
		return
	}
	p.trying = false
	if !p.lent {
		p.lent, p.lentOver = true, p.char.Hand
	}
	s.dropBlows(p)
	s.takeUp(p, f)
	p.toldProgress(0, f)
}

// takeBack takes a lent weapon back: the keeper holds what they held before.
func (s *Server) takeBack(p *player) {
	if !p.lent {
		return
	}
	p.lent, p.trying = false, false
	s.dropBlows(p)
	s.takeUp(p, p.lentOver)
	p.toldProgress(0, p.char.Hand)
}

// tryOut lets a keeper in the training grounds try a weapon type they have not
// unlocked (#469): it is lent, as for a quest's step, with its first skills
// and nothing gained, until they pick another, start Sparring or leave the
// grounds. It says whether that is what a SetWeapon was.
func (s *Server) tryOut(p *player, f progress.Type) bool {
	switch {
	case p.in != proto.Grounds || p.lent && !p.trying:
		return false // a weapon a quest lent stays
	case p.char.Has(f):
		if p.trying {
			s.takeBack(p)
		}
		return false // their own: they take it up as anywhere
	case !f.Built():
		return false
	}
	s.lend(p, f)
	p.trying = true
	return true
}

// tryOver takes back a weapon a keeper was trying.
func (s *Server) tryOver(p *player) {
	if p.trying {
		s.takeBack(p)
	}
}

// armAll gives a keeper every weapon type there is, each at the level of
// Config.AllWeapons.
func (s *Server) armAll(p *player) {
	if s.allWeapons <= 0 {
		return
	}
	for f := range progress.Types {
		s.giveWeapon(p, f)
		if f.Built() {
			p.char.Weapons[f].Level = min(s.allWeapons, progress.MaxLevel)
		}
	}
	p.out = nil // they are told as they join
}

// takeUp changes the weapon type in a keeper's hands: the others see it, the
// best piece of the type is worn, and their health follows it.
func (s *Server) takeUp(p *player, f progress.Type) {
	if p.char.Hand != f {
		p.char.Hand, s.dirty = f, true
		s.tell(p, proto.Wielded{Who: p.number, Family: f})
		s.partyNews = true // the party screen shows each weapon (#326)
	}
	if f.Built() {
		p.kit = p.kit.HoldType(s.gearTuning(), f)
	}
	s.refit(p)
	p.health = min(p.health, p.most())
}

// ownHands puts right what a keeper holds as they join: a weapon lent when
// the world was saved, or when they left, was not theirs. They hold the one
// they wear, or nothing.
func (p *player) ownHands() {
	if p.lent {
		p.lent, p.char.Hand = false, p.lentOver
	}
	if p.char.Hand == progress.NoWeapon || p.char.Has(p.char.Hand) {
		return
	}
	p.char.Hand = progress.NoWeapon
	if g, ok := p.kit.WornIn(gear.Weapon); ok {
		if f, _ := g.WeaponType(); p.char.Has(f) {
			p.char.Hand = f
		}
	}
}

// locked says whether a gear request is for a weapon the keeper may not
// hold: one of a type they have not unlocked, or any while one is lent.
func (p *player) locked(r proto.Request) bool {
	var f progress.Type
	var weapon bool
	switch r := r.(type) {
	case proto.Equip:
		g, _ := p.kit.Piece(r.Piece)
		if f, weapon = g.WeaponType(); weapon && p.lent {
			return true
		}
	case proto.Craft:
		f, weapon = gear.MadeAs(r.Slot, r.Line, r.Weapon)
	case proto.Forge:
		f, weapon = gear.MadeAs(r.Slot, r.Line, r.Weapon)
	}
	return weapon && !p.char.Has(f)
}

// unarmed gives the first of some keepers with bare hands, or nil.
func unarmed(keepers []*player) *player {
	for _, o := range keepers {
		if !o.char.Hand.Built() {
			return o
		}
	}
	return nil
}

// offerLesson answers a fight asked for by keeper p that keeper bare cannot
// join, having no weapon: a QuestNote NoteQuestRefused, of the quest that
// gives the first weapon ("" while there is none), with Who the friend, or 0
// for p. The game offers the lesson, or "I know all this!".
func (s *Server) offerLesson(p, bare *player) {
	n := proto.QuestNote{Note: proto.NoteQuestRefused, At: s.now}
	if q := quest.Built().FirstWeapon(); q != nil {
		n.Quest = q.ID
	}
	if bare != p {
		n.Who = bare.number
	}
	p.out = append(p.out, n)
}
