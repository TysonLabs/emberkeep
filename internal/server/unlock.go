package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Weapon types are unlocked by quests (#466). The server refuses a type the
// keeper has not unlocked: holding it and making one, but for a piece of it
// that they own (mayWear). A keeper
// may have bare hands (progress.NoWeapon): they walk, build and quest, but
// strike nothing, and a dungeon or Sparring sends them to Pip first.

// newKeeper gives a new keeper their progress and their gear: bare hands and
// no weapon type unlocked, to get their first from the Starter Weapon Rack
// (rack.go) or from Pip's Lessons (#467), or
// with Config.Armed the four basic types. A keeper that a world has
// already is never changed by it.
func (s *Server) newKeeper(p *player) {
	defer s.armAll(p)
	p.arrival = feats.ArrivalDone // there is nothing to see yet: #609 starts them at ArrivalNew
	if !s.armed {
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
	case p.mayHold(f):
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
	// A loan overlays the worn gear, even if the keeper owns a matching piece.
	if !p.lent && f.Built() {
		p.kit = p.kit.HoldType(s.gearTuning(), f)
	}
	s.refit(p)
	p.health = min(p.health, p.most())
}

// mayWear says whether a keeper may wear a weapon they own of a type. #604's
// working assumption is that they may, also one no quest has unlocked for
// them; it gives such a weapon its harm and first skills, but no XP and no
// levels (progress). To turn that back, return p.char.Has(f).
func (p *player) mayWear(f progress.Type) bool { return f.Built() }

// mayHold says whether a keeper may take a weapon type in hand: one they have
// unlocked, or have a piece of that they may wear.
func (p *player) mayHold(f progress.Type) bool {
	return p.char.Has(f) || p.mayWear(f) && slices.ContainsFunc(p.kit.Pieces, func(g gear.Piece) bool {
		w, ok := g.WeaponType()
		return ok && w == f && !p.kit.OnStand(g.ID)
	})
}

// ownHands puts right what a keeper holds as they join: a weapon lent when
// the world was saved, or when they left, was not theirs. They hold the one
// they wear, or nothing.
func (p *player) ownHands() {
	if p.lent {
		p.lent, p.char.Hand = false, p.lentOver
	}
	if p.char.Hand == progress.NoWeapon || p.mayHold(p.char.Hand) {
		return
	}
	p.char.Hand = progress.NoWeapon
	if g, ok := p.kit.WornIn(loot.MainHand); ok {
		if f, _ := g.WeaponType(); p.mayHold(f) {
			p.char.Hand = f
		}
	}
}

// locked says whether a gear request is for a weapon the keeper may not
// have: making one of a type they have not unlocked, wearing one they may not
// (mayWear), or while one is lent wearing or taking off any, or a piece for
// the off-hand.
func (p *player) locked(r proto.Request) bool {
	var f progress.Type
	var weapon bool
	switch r := r.(type) {
	case proto.Equip:
		g, _ := p.kit.Piece(r.Piece)
		f, weapon = g.WeaponType()
		return p.lent && (weapon || g.Slot == loot.OffHand) || weapon && !p.mayWear(f)
	case proto.TakeOff:
		g, _ := p.kit.Piece(r.Piece)
		return p.lent && (g.Slot == loot.MainHand || g.Slot == loot.OffHand)
	case proto.Craft:
		if r.Tier != loot.NoTier {
			f, weapon = r.Weapon, r.Slot == loot.MainHand
			break
		}
		f, weapon = gear.MadeAs(r.Slot, r.Line, r.Weapon)
	case proto.Forge:
		f, weapon = gear.MadeAs(r.Slot, r.Line, r.Weapon)
	}
	return weapon && !p.char.Has(f)
}

// ownHand gives the weapon type a keeper has of their own: what they hold, or
// what they held before a quest lent them one. A dungeon and Sparring are
// played with it.
func (p *player) ownHand() progress.Type {
	if p.lent {
		return p.lentOver
	}
	return p.char.Hand
}

// unarmed gives the first of some keepers with no weapon of their own in
// hand, or nil.
func unarmed(keepers []*player) *player {
	for _, o := range keepers {
		if !o.ownHand().Built() {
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
