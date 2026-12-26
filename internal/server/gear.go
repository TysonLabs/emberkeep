package server

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Gear (#323, #604): each keeper's worn pieces, backpack, materials, ember
// essence, fragments and embers are kept in player.kit, saved with
// the world (save.go, form 7), and told to the keeper in a proto.Gear when
// they join, after each gear request and after loot. The rules are
// package gear's, read from data/gear/gear.json, and for a tier's pieces
// package loot's, read from data/gear/catalogue.json. Going down takes no gear.
//
// The hearth (Craft, UpgradePiece, Forge, BreakDown, Gild) works from
// anywhere, as the Game Guide that opens it does, outside a fight. Equip
// is refused in a fight too, and every gear request inside a dungeon
// (#324), with NotDungeon.

// gearTuning gives the gear rules the server plays by.
func (s *Server) gearTuning() *gear.Tuning {
	if s.gearRules != nil {
		return s.gearRules
	}
	return gear.Built()
}

// rand gives where gear's rolls come from.
func (s *Server) rand() gear.Rand {
	if s.rolls == nil {
		now := uint64(time.Now().UnixNano())
		s.rolls = rand.New(rand.NewPCG(now, now>>1|1))
	}
	return s.rolls
}

// toldGear queues a keeper's gear for them, with what it answers.
func (p *player) toldGear(act proto.GearAct, piece uint32, why proto.Refusal) {
	p.out = append(p.out, proto.Gear{Kit: p.kit, Act: act, Piece: piece, Refused: why})
}

// gearStats gives what a keeper's worn gear gives them now.
func (s *Server) gearStats(p *player) gear.Stats {
	if p.equal {
		return gear.Stats{} // #635
	}
	return s.gearTuning().Stats(p.kit, p.char.Hand)
}

// fit works out what a keeper's gear and keeper level add to their most
// health, after a change of gear, of the weapon in hand or of the keeper
// level (#367 part 1).
func (s *Server) fit(p *player) {
	p.extra = s.might(p).Health - playerMost
}

// might gives what a keeper's levels and worn gear make of them, by the
// one sum the game's Character screen uses too (gear.Tuning.Might).
func (s *Server) might(p *player) gear.Might {
	return s.gearTuning().Might(p.kit, p.char, p.char.Hand, s.tuning())
}

// most gives a keeper's most health: playerMost, and what their keeper
// level and their gear add.
func (p *player) most() int {
	if p.equal {
		return playerMost // #635
	}
	return playerMost + p.extra
}

// refusal gives the Refusal for a gear error.
func refusal(err error) proto.Refusal {
	switch {
	case err == nil:
		return proto.Kept
	case errors.Is(err, gear.ErrCost):
		return proto.NotEnough
	case errors.Is(err, gear.ErrPackFull):
		return proto.PackFull
	case errors.Is(err, gear.ErrStands):
		return proto.StandsFull
	}
	return proto.NotThat
}

// gearRequest keeps a gear request when it may be kept, and answers it
// with the keeper's gear either way. Nothing the game says is trusted:
// the piece must be the keeper's, the slot and line ones that can be
// made, and the cost theirs to pay; package gear checks each.
func (s *Server) gearRequest(p *player, r proto.Request) {
	t, roll := s.gearTuning(), s.rand()
	var (
		act  proto.GearAct
		kit  gear.Kit
		made gear.Piece
		id   uint32
		err  error
	)
	switch r := r.(type) {
	case proto.Equip:
		act, id = proto.ActEquip, r.Piece
		kit, err = p.kit.Equip(r.Piece)
	case proto.TakeOff:
		act, id = proto.ActTakeOff, r.Piece
		kit, err = p.kit.TakeOff(t, r.Piece)
	case proto.Craft:
		act = proto.ActCraft
		kit, made, err = craft(p.kit, t, r, roll)
		id = made.ID
	case proto.UpgradePiece:
		act, id = proto.ActUpgrade, r.Piece
		kit, _, err = p.kit.Upgrade(t, r.Piece, roll)
	case proto.Forge:
		act = proto.ActForge
		kit, made, err = p.kit.ForgeType(t, r.Slot, r.Line, r.Weapon, roll)
		id = made.ID
	case proto.BreakDown:
		act, id = proto.ActBreakDown, r.Piece
		kit, _, err = p.kit.BreakDown(t, r.Piece)
	case proto.Gild:
		act, id = proto.ActGild, r.Piece
		kit, _, err = p.kit.Gild(t, r.Piece)
	default:
		return
	}
	switch {
	case inDungeon(p.in):
		p.toldGear(act, id, proto.NotDungeon) // #324
		return
	case !s.mayPick(p):
		p.toldGear(act, id, proto.NotFighting)
		return
	}
	if p.locked(r) {
		p.toldGear(act, 0, proto.NotThat) // not unlocked yet (#466)
		return
	}
	if err != nil {
		p.toldGear(act, id, refusal(err))
		return
	}
	if !kit.Equal(p.kit) { // wearing what is worn changes nothing to save
		s.keepKit(p, kit)
	}
	p.toldGear(act, id, proto.Kept)
}

// craft makes what a Craft asks for: a tier's piece by its recipe, whose
// rarity the asker must have right, or a common Spring piece.
func craft(k gear.Kit, t *gear.Tuning, r proto.Craft, roll gear.Rand) (gear.Kit, gear.Piece, error) {
	if r.Tier == loot.NoTier {
		if r.Rarity != loot.Common {
			return k, gear.Piece{}, gear.ErrQuality
		}
		return k.CraftType(t, r.Slot, r.Line, r.Weapon, roll)
	}
	n, made, err := k.CraftTier(t, r.Slot, r.Tier, r.Weapon)
	if err == nil && made.Rarity != r.Rarity {
		return k, gear.Piece{}, gear.ErrQuality
	}
	return n, made, err
}

// keepKit gives a keeper a new kit. A weapon put on is held, so the type in
// hand follows it, and so it does when a piece for the off-hand takes a weapon
// for both hands off: the hands are bare. Their most health follows their gear.
func (s *Server) keepKit(p *player, kit gear.Kit) {
	was := p.kit.Worn[loot.MainHand]
	// An unlocked two-handed type can still be held after its last piece
	// was broken down. A shield displaces that weapon too.
	offChanged := kit.Worn[loot.OffHand] != p.kit.Worn[loot.OffHand]
	displaced := offChanged && p.char.Hand.Built() && loot.Built().Weapons[p.char.Hand].TwoHanded
	p.kit, s.dirty = kit, true
	if id := kit.Worn[loot.MainHand]; id != was || displaced {
		f := progress.NoWeapon
		if w, ok := kit.WornIn(loot.MainHand); ok {
			f, _ = w.WeaponType()
		}
		if f != p.char.Hand {
			s.unblock(p)
			p.char.Hand = f
			s.tell(p, proto.Wielded{Who: p.number, Family: f})
			s.partyNews = true // the party screen shows each weapon (#326)
			p.toldProgress(0, f)
		}
	}
	s.refit(p)
}

// refit works out a keeper's most health again after a change of gear or
// of the weapon in hand. Outside a Sparring or dungeon run a keeper is
// whole, so they are whole at the new most, and told.
func (s *Server) refit(p *player) {
	most := p.most()
	s.fit(p)
	if p.most() != most && !s.inRun(p) {
		p.health = p.most()
		p.out = append(p.out, p.vitals())
	}
}

// holdFamily wears the best weapon of the family in hand from the pack,
// after a SetWeapon, and tells the keeper their gear when it changed.
func (s *Server) holdFamily(p *player) {
	hand := p.char.Hand
	kit := p.kit.HoldType(s.gearTuning(), hand)
	// HoldType leaves the old gear alone if no piece of this type remains.
	// SetWeapon still selects the unlocked type and frees the hands it needs.
	w, _ := kit.WornIn(loot.MainHand)
	if f, ok := w.WeaponType(); !ok || f != hand {
		kit.Worn[loot.MainHand] = 0
		if loot.Built().Weapons[hand].TwoHanded {
			kit.Worn[loot.OffHand] = 0
		}
	}
	if kit.Equal(p.kit) {
		return
	}
	p.kit = kit // setWeapon already changed the hand and will refit
	p.toldGear(proto.ActNone, 0, proto.Kept)
}

// loot gives one keeper the loot of a win of a source, for the weapon in
// their hands, and tells them what they found and their gear. Loot is
// personal: a win with several keepers calls it for each. Dungeon enemies
// and chests (dungeon.go, #324) and the end boss (#325) call it; Sparring
// does not drop loot.
func (s *Server) loot(p *player, from gear.Source) gear.Found {
	kit, found := p.kit.Loot(s.gearTuning(), from, p.char.Hand, s.rand())
	if found.Empty() {
		return found
	}
	s.keepKit(p, kit)
	s.diaryLoot(p, found) // #622
	p.out = append(p.out, proto.Found{Found: found})
	p.toldGear(proto.ActNone, 0, proto.Kept)
	return found
}

// armoured gives the harm a keeper takes from a hit, after their armour.
func (s *Server) armoured(p *player, harm int) int {
	return gear.Taken(harm, s.gearStats(p).Armour)
}

// startKit gives the kit of a keeper read from a world saved before gear
// (form 6 and older): the starting kit, holding the family in hand.
func (s *Server) startKit(hand progress.Type) gear.Kit {
	return gear.Start(s.gearTuning(), hand)
}

// upgradeHearth places a Spring Ember from a keeper's kit in their hearth
// (#325): one ember is spent, and the hearth burns a tier brighter, once.
// It is kept with the keeper's deeds and saved. Not inside a dungeon or
// while fighting, as for gear.
func (s *Server) upgradeHearth(p *player) {
	deeds, up := p.deeds.Upgrade()
	switch {
	case inDungeon(p.in):
		p.toldGear(proto.ActHearth, 0, proto.NotDungeon)
	case !s.mayPick(p):
		p.toldGear(proto.ActHearth, 0, proto.NotFighting)
	case !up:
		p.toldGear(proto.ActHearth, 0, proto.NotAgain)
	case p.kit.Embers < 1:
		p.toldGear(proto.ActHearth, 0, proto.NotEnough)
	default:
		kit := p.kit
		kit.Embers--
		p.kit, p.deeds, s.dirty = kit, deeds, true
		p.toldGear(proto.ActHearth, 0, proto.Kept)
		p.out = append(p.out, proto.Deeds{Deeds: p.deeds})
		s.raiseHome() // #549
	}
}
