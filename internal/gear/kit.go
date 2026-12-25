package gear

import (
	"errors"
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Piece is one piece of gear a keeper owns.
type Piece struct {
	// ID names the piece among the keeper's: never 0, never used again.
	ID     uint32
	Slot   loot.Slot
	Rarity loot.Rarity
	// Tier is what it is made of, loot.NoTier for a Spring piece.
	Tier loot.Tier
	// The piece's own numbers, before its gild. An Attack is a percent more
	// harm, a Defense is armour (Taken).
	loot.Numbers
	// Perk is the id of its one perk, "" for none, and Unique that of the
	// signature piece it is (loot.Unique), "" for any other.
	Perk, Unique string
	// Line is a Spring piece's look.
	Line Line
	// Gild is how many times it is gilded, 0 to MaxGild. Only an Epic
	// Spring piece is gilded.
	Gild int
	// Type is a main-hand piece's weapon type, a Spring one's of its Line's
	// family; 0 for other pieces. Ask WeaponType.
	Type progress.Type
	// Keepsake is the id of the keepsake the piece is (#466), or "" for an
	// ordinary piece: named, a keeper's only one, and never broken down or
	// given away. What a keepsake does is told by its id.
	Keepsake string
}

// WeaponType gives the type of a weapon, and false for other pieces. A
// Spring weapon's Type of another family than the Line's counts as the Line's
// basic type.
func (p Piece) WeaponType() (progress.Type, bool) {
	if p.Slot != loot.MainHand {
		return 0, false
	}
	if p.Tier != loot.NoTier {
		return p.Type, p.Type.Built()
	}
	f, ok := p.Line.Family()
	if !ok {
		return 0, false
	}
	return typeIn(f, p.Type), true
}

// TwoHanded says whether a piece is a weapon that leaves the off hand empty.
func (p Piece) TwoHanded() bool {
	if u, ok := loot.Built().Unique(p.Unique); ok {
		return u.TwoHanded
	}
	f, ok := p.WeaponType()
	return ok && loot.Built().Weapons[f].TwoHanded
}

// PieceOf gives one of package loot's pieces as a keeper owns it, with no ID
// yet (Kit.add).
func PieceOf(it loot.Item) Piece {
	p := Piece{Slot: it.Slot, Rarity: it.Rarity, Tier: it.Tier, Numbers: it.Numbers, Perk: it.Perk, Unique: it.Unique}
	if it.Slot == loot.MainHand {
		p.Type = it.Weapon
	}
	return p
}

// item is the piece as package loot's rules ask for it, before its gild.
func (p Piece) item() loot.Item {
	it := loot.Item{Slot: p.Slot, Rarity: p.Rarity, Tier: p.Tier, Numbers: p.Numbers, Perk: p.Perk, Unique: p.Unique,
		Weapon: progress.NoWeapon, TwoHanded: p.TwoHanded()}
	if f, ok := p.WeaponType(); ok {
		it.Weapon = f
	}
	return it
}

// Item gives the piece as the game shows and compares it (loot.Change): its
// numbers have its gild in them, rounded.
func (t *Tuning) Item(p Piece) loot.Item {
	it, more := p.item(), t.gilded(p)
	for _, n := range []*int{&it.Attack, &it.Defense, &it.Health} {
		*n = int(math.Round(float64(*n) * more))
	}
	return it
}

// gilded gives how many times its numbers a piece gives for its gild.
func (t *Tuning) gilded(p Piece) float64 {
	return 1 + float64(max(0, min(p.Gild, MaxGild)))*t.Gild.Step
}

// typeIn gives w when it is a built type of a family, else the family's
// basic type.
func typeIn(f progress.Family, w progress.Type) progress.Type {
	if of, ok := w.Family(); ok && of == f && w.Built() {
		return w
	}
	return f.Basic()
}

// MadeAs gives the weapon type a Spring piece of a slot and a line is made as when
// w is asked for, as CraftType and ForgeType make it, and false for a piece
// that is no weapon.
func MadeAs(s loot.Slot, l Line, w progress.Type) (progress.Type, bool) {
	return Piece{Slot: s, Line: l, Type: w}.WeaponType()
}

// Keepsake gives the keeper's keepsake of an id, and false when they do
// not have it.
func (k Kit) Keepsake(id string) (Piece, bool) {
	for _, p := range k.Pieces {
		if id != "" && p.Keepsake == id {
			return p, true
		}
	}
	return Piece{}, false
}

// Kit is everything a keeper owns of gear: the pieces, which of them are
// worn, and the counts of what is not a piece. The pack is the pieces neither
// worn nor on a stand. A Kit is never changed in place once made: every change gives a
// new one, so a Kit may be shared.
type Kit struct {
	// Pieces are every piece, worn or in the pack, in the order got.
	Pieces []Piece
	// Worn is the ID of the piece worn in each slot, 0 for none.
	// A weapon for both hands is never worn with an off-hand piece (Equip).
	Worn [loot.Slots]uint32
	// Materials are counts by material id, gear.json's and the tiers'; a
	// material with none is left out.
	Materials map[string]int
	Essence   int
	Fragments int
	// Embers are the tier embers brought home (#325).
	Embers int
	// Next is the ID the next piece gets.
	Next uint32
	// EndBossDry is how many end-boss defeats in a row gave no
	// Epic piece (#367 part 4): at EndBossDrop.EmberForgedPity
	// the next one gives it.
	EndBossDry int
	// Stands are the armour stands with gear on (stand.go), in the order
	// they were first dressed.
	Stands []Stand
}

// PityLeft gives how many more end-boss defeats, at most, until an
// Epic piece is sure: 1 when the next one is.
func (t *Tuning) PityLeft(k Kit) int {
	return max(1, t.Loot.EndBoss.EmberForgedPity+1-k.EndBossDry)
}

// clone gives a copy of k that may be changed.
func (k Kit) clone() Kit {
	k.Pieces, k.Stands = slices.Clone(k.Pieces), slices.Clone(k.Stands)
	k.Materials = maps.Clone(k.Materials)
	if k.Materials == nil {
		k.Materials = map[string]int{}
	}
	return k
}

// Equal says whether two kits hold the same.
func (k Kit) Equal(o Kit) bool {
	if len(k.Materials) != len(o.Materials) {
		return false
	}
	for id, n := range k.Materials {
		if o.Materials[id] != n {
			return false
		}
	}
	return slices.Equal(k.Pieces, o.Pieces) && k.Worn == o.Worn && k.Essence == o.Essence &&
		k.Fragments == o.Fragments && k.Embers == o.Embers && k.Next == o.Next && k.EndBossDry == o.EndBossDry &&
		slices.Equal(k.Stands, o.Stands)
}

// Piece gives the piece with an id, and false when the keeper has none.
func (k Kit) Piece(id uint32) (Piece, bool) {
	if id == 0 {
		return Piece{}, false
	}
	for _, p := range k.Pieces {
		if p.ID == id {
			return p, true
		}
	}
	return Piece{}, false
}

// IsWorn says whether a piece is worn.
func (k Kit) IsWorn(id uint32) bool { return id != 0 && slices.Contains(k.Worn[:], id) }

// WornIn gives the piece worn in a slot, and false for none.
func (k Kit) WornIn(s loot.Slot) (Piece, bool) {
	if s < 0 || s >= loot.Slots {
		return Piece{}, false
	}
	return k.Piece(k.Worn[s])
}

// Pack gives the pieces in the backpack: those neither worn nor on a
// stand, in the order got.
func (k Kit) Pack() []Piece {
	var out []Piece
	for _, p := range k.Pieces {
		if !k.IsWorn(p.ID) && !k.OnStand(p.ID) {
			out = append(out, p)
		}
	}
	return out
}

// packFull says whether the pack has no room for another piece. It may hold
// more than PackSize: a gift, a piece that came off and the shields of older
// Swords & Shields are kept all the same, and only new pieces wait.
func (k Kit) packFull(t *Tuning) bool { return len(k.Pieces)-k.inUse() >= t.PackSize }

// inUse gives how many pieces are worn or on a stand.
func (k Kit) inUse() int {
	n := 0
	count := func(on [loot.Slots]uint32) {
		for _, id := range on {
			if id != 0 {
				n++
			}
		}
	}
	count(k.Worn)
	for _, s := range k.Stands {
		count(s.On)
	}
	return n
}

// add gives k a new piece and its id. k must be a clone.
func (k *Kit) add(p Piece) Piece {
	if k.Next == 0 {
		k.Next = 1
	}
	p.ID = k.Next
	k.Next++
	k.Pieces = append(k.Pieces, p)
	return p
}

// Start gives a new keeper's kit: the common cloth set worn, and one
// common weapon of each of the four basic types, the one of hand held.
func Start(t *Tuning, hand progress.Type) Kit {
	k := StartBare(t)
	for f := range progress.Type(progress.Basics) {
		p := k.add(firstWeapon(t, f))
		if f == hand {
			k.Worn[loot.MainHand] = p.ID
		}
	}
	return k
}

// StartBare gives the kit of a new keeper with no weapon yet (#466): the
// common cloth set, worn.
func StartBare(t *Tuning) Kit {
	k := Kit{}.clone()
	for s := range loot.Slots {
		if Armour(s) {
			k.Worn[s] = k.add(Piece{Slot: s, Line: Cloth, Numbers: loot.Numbers{Defense: t.Cloth.Armour[0], Health: t.Cloth.Health[0]}}).ID
		}
	}
	return k
}

// firstWeapon is the plain common weapon a keeper gets with a type.
func firstWeapon(t *Tuning, f progress.Type) Piece {
	return Piece{Slot: loot.MainHand, Line: LineOf(f), Type: f, Numbers: loot.Numbers{Attack: t.stats[loot.MainHand].Damage[0][0]}}
}

// FirstWeapon gives the keeper their first weapon of a type, as a quest
// that unlocks it does, and the piece. A keeper who has one of the type to hand
// keeps the kit they have, and gets that piece. A gift is never lost to a
// full pack: it goes in all the same.
func (k Kit) FirstWeapon(t *Tuning, f progress.Type) (Kit, Piece) {
	for _, p := range k.Pieces {
		if pf, ok := p.WeaponType(); ok && pf == f && !k.OnStand(p.ID) {
			return k, p
		}
	}
	if !f.Built() {
		return k, Piece{}
	}
	n := k.clone()
	p := n.add(firstWeapon(t, f))
	return n, p
}

// Stats are what worn gear gives a keeper.
type Stats struct {
	// Damage is a percent more harm from the keeper's blows and skills.
	Damage float64
	// Armour takes harm down to 100/(100+Armour) of itself.
	Armour float64
	// Health adds to the keeper's most health.
	Health float64
}

// Add gives the sum of two Stats.
func (s Stats) Add(o Stats) Stats {
	return Stats{s.Damage + o.Damage, s.Armour + o.Armour, s.Health + o.Health}
}

// Of gives what one worn piece gives a keeper with a weapon of hand in their
// hands: its numbers and its gild. A weapon counts only when it is the one in
// hand. A lent two-handed weapon also puts the shield out of use.
func (t *Tuning) Of(p Piece, hand progress.Type) Stats {
	if !p.active(hand) {
		return Stats{}
	}
	more := t.gilded(p)
	return Stats{Damage: float64(p.Attack) * more, Armour: float64(p.Defense) * more, Health: float64(p.Health) * more}
}

// Stats gives what a kit's worn pieces give a keeper with a weapon of
// hand in their hands.
func (t *Tuning) Stats(k Kit, hand progress.Type) Stats {
	var s Stats
	// Keep the old armour order. Adding fractional gild bonuses in a
	// different order can round a half point of health down after conversion.
	for _, slot := range [loot.Slots]loot.Slot{
		loot.MainHand, loot.Helm, loot.Chest, loot.Boots, loot.Gloves, loot.Legs,
		loot.Amulet, loot.Cape, loot.Ring, loot.OffHand,
	} {
		if p, ok := k.WornIn(slot); ok {
			s = s.Add(t.Of(p, hand))
		}
	}
	return s
}

// Harm gives harm dealt with a percent more damage, rounded, never below
// 1 when harm is.
func Harm(harm int, damage float64) int {
	if harm <= 0 {
		return harm
	}
	return max(1, int(math.Round(float64(harm)*DamageTimes(damage))))
}

// DamageTimes gives how many times its harm a blow does for the worn
// weapon's damage percent.
func DamageTimes(damage float64) float64 { return 1 + damage/100 }

// Might is what a keeper's levels and worn gear make of them (#367 part
// 4), worked out here once for the server (Server.fit) and the game's
// Character screen, so the two cannot differ.
type Might struct {
	// Harm is how many times a fresh keeper's harm their blows with the
	// weapon in hand do: the weapon's damage times the levels' harm, as
	// Server.strike applies them (combat.Stronger, combat.Levelled).
	Harm float64
	// Health is the keeper's most health: progress.BaseHealth, and what
	// the keeper level and the gear add.
	Health int
	// Armour takes the harm of each hit down (Taken).
	Armour float64
}

// Might gives what a keeper with progress c, kit k and a weapon of hand
// in their hands has, by the levels' rules pt.
func (t *Tuning) Might(k Kit, c progress.Character, hand progress.Type, pt *progress.Tuning) Might {
	st := t.Stats(k, hand)
	return Might{
		Harm:   DamageTimes(st.Damage) * pt.Harm(c, hand),
		Health: progress.BaseHealth + pt.Health(c.Level) + int(st.Health+0.5),
		Armour: st.Armour,
	}
}

// Power is one number for how strong a keeper is (#367 part 4), for the
// Character screen: how much harm they do times how much harm they can
// take. A fresh keeper with no gear has 100. More harm, more health and
// more armour each raise it as much as they help in a fight: double the
// harm and it doubles.
func (m Might) Power() int {
	lasts := float64(m.Health) * (100 + max(0, m.Armour)) / 100
	return int(math.Round(m.Harm * lasts))
}

// Taken gives the harm a keeper with armour takes from a hit of harm:
// harm×100/(100+armour), rounded, never below 1 when harm is.
func Taken(harm int, armour float64) int {
	if harm <= 0 || armour <= 0 {
		return harm
	}
	return max(1, int(math.Round(float64(harm)*100/(100+armour))))
}

// Name gives a piece's name on screen: its rarity, then its plain name
// ("Uncommon Bramble Hood", "Epic Bow"). A keepsake and a signature piece have
// their own name only, as there is one of a kind.
func (t *Tuning) Name(p Piece) string {
	if _, ok := KeepsakeOf(p.Keepsake); ok || p.Unique != "" {
		return t.Plain(p)
	}
	return p.Rarity.Name() + " " + t.Plain(p)
}

// Plain gives a piece's name without its rarity: the catalogue's for a piece
// of a tier ("Copper Cap"), a Spring weapon's type's ("Bow"), or a Spring
// piece's line's word and its slot's noun ("Bramble Hood").
func (t *Tuning) Plain(p Piece) string {
	if k, ok := KeepsakeOf(p.Keepsake); ok {
		return k.Name
	}
	if p.Tier != loot.NoTier || p.Unique != "" {
		return loot.Built().Name(p.item())
	}
	if f, ok := p.WeaponType(); ok {
		return progress.Built().Weapons[f].Name
	}
	s, l := p.Slot, p.Line
	if s < 0 || s >= loot.Slots || l < 0 || l >= Lines {
		return "?"
	}
	return t.LineList[l].Word + " " + t.SlotList[s].Noun
}

// Errors a change gives. Each has its words on screen in the game.
var (
	ErrNoPiece     = errors.New("gear: no such piece")
	ErrSlot        = errors.New("gear: no such piece can be made")
	ErrPackFull    = errors.New("gear: the backpack is full")
	ErrCost        = errors.New("gear: not enough to pay for it")
	ErrQuality     = errors.New("gear: not a piece of that rarity")
	ErrFullyGilded = errors.New("gear: fully gilded")
	ErrWorn        = errors.New("gear: the piece is worn")
	ErrKeepsake    = errors.New("gear: a keepsake is kept")
)

// Equip wears a piece from the pack in its slot, by loot.Worn's rule: what was
// worn there comes off, a weapon for both hands takes the off-hand piece off,
// and an off-hand piece takes such a weapon off. What comes off goes to the
// pack, a full one too: it stays the keeper's. The server changes the weapon
// type in hand with the main hand.
func (k Kit) Equip(id uint32) (Kit, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, ErrNoPiece
	case k.Worn[p.Slot] == id:
		return k, nil
	case k.OnStand(id):
		return k, ErrOnStand
	}
	n := k.clone()
	n.Worn = k.putOn(n.Worn, p)
	return n, nil
}

// putOn gives what is on, by slot, with a piece put on by loot.Worn's rule.
func (k Kit) putOn(on [loot.Slots]uint32, p Piece) [loot.Slots]uint32 {
	var worn loot.Worn
	for s, id := range on {
		if w, ok := k.Piece(id); ok {
			it := w.item()
			worn[s] = &it
		}
	}
	for _, off := range worn.ComesOff(p.item()) {
		on[off.Slot] = 0
	}
	on[p.Slot] = p.ID
	return on
}

// TakeOff takes a worn piece off, into the pack: with no room there it stays
// on (ErrPackFull). A piece that is in the pack already stays there, so asking
// twice is the same as once. One on a stand is taken off there (Unshow).
func (k Kit) TakeOff(t *Tuning, id uint32) (Kit, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, ErrNoPiece
	case k.OnStand(id):
		return k, ErrOnStand
	case !k.IsWorn(id):
		return k, nil
	case k.packFull(t):
		return k, ErrPackFull
	}
	n := k.clone()
	n.Worn[p.Slot] = 0
	return n, nil
}

// HoldType wears the best weapon of a type from the pack: the one with the
// most damage, then the rarest, the first got of equals. A kit with no weapon
// of the type is given back as it is. A keeper whose weapon leaves the off hand
// free, and who has nothing there, takes the best off-hand piece of the pack
// with it: a weapon for both hands put it there, and going back to the sword
// must not leave them weaker.
func (k Kit) HoldType(t *Tuning, f progress.Type) Kit {
	if w, ok := k.WornIn(loot.MainHand); ok {
		if wf, _ := w.WeaponType(); wf == f {
			return k
		}
	}
	weapon, ok := k.best(func(p Piece) bool { pf, ok := p.WeaponType(); return ok && pf == f },
		func(p Piece) float64 { return t.Of(p, f).Damage })
	if !ok {
		return k
	}
	n, _ := k.Equip(weapon.ID)
	if weapon.TwoHanded() || n.Worn[loot.OffHand] != 0 {
		return n
	}
	off, ok := n.best(func(p Piece) bool { return p.Slot == loot.OffHand }, func(p Piece) float64 {
		st := t.Of(p, f)
		return st.Damage + st.Armour + st.Health
	})
	if ok {
		n, _ = n.Equip(off.ID)
	}
	return n
}

// best gives the piece of those, worn or in the pack, that has the most of what
// worth gives, then the rarest, then the first got; false for none.
func (k Kit) best(is func(Piece) bool, worth func(Piece) float64) (best Piece, found bool) {
	most := 0.0
	for _, p := range k.Pieces {
		if !is(p) || k.OnStand(p.ID) {
			continue
		}
		if w := worth(p); !found || w > most || w == most && p.Rarity > best.Rarity {
			best, most, found = p, w, true
		}
	}
	return best, found
}

// craftable says whether a Spring piece of a slot and a line may be made at
// the hearth: of a family's line (cloth is the start only).
func craftable(s loot.Slot, l Line) bool {
	return Spring(s) && l >= Melee && l <= Support
}

// Payable says whether a kit has enough to pay a cost.
func (k Kit) Payable(c Cost) bool {
	if k.Essence < c.Essence {
		return false
	}
	for id, n := range c.Materials {
		if k.Materials[id] < n {
			return false
		}
	}
	return true
}

// pay takes a cost from k, a clone that can pay it.
func (k *Kit) pay(c Cost) {
	k.Essence -= c.Essence
	for id, n := range c.Materials {
		if k.Materials[id] -= n; k.Materials[id] <= 0 {
			delete(k.Materials, id)
		}
	}
}

// roll gives a new Spring piece of a slot, rarity and line with its numbers
// rolled within the tuning's ranges. A weapon is of type w, or the line's
// basic type when w is of another family.
func (t *Tuning) roll(s loot.Slot, q loot.Rarity, l Line, w progress.Type, r Rand) Piece {
	p := Piece{Slot: s, Rarity: q, Line: l, Type: w}
	p.Type, _ = p.WeaponType()
	st := t.stats[s]
	in := func(b *ByQuality) int {
		if b == nil {
			return 0
		}
		return between(r, b[quality(q)])
	}
	p.Attack, p.Defense, p.Health = in(st.Damage), in(st.Armour), in(st.Health)
	return p
}

// Rand is where rolls come from: math/rand/v2's *Rand is one.
type Rand interface {
	IntN(n int) int
	Float64() float64
}

// between gives a whole number in a range, both ends kept.
func between(r Rand, rr Range) int {
	if rr[1] <= rr[0] {
		return rr[0]
	}
	return rr[0] + r.IntN(rr[1]-rr[0]+1)
}

// Craft makes a common Spring piece of a slot and a line, for the common craft
// cost. It gives the piece made. A weapon is of the line's basic type.
func (k Kit) Craft(t *Tuning, s loot.Slot, l Line, r Rand) (Kit, Piece, error) {
	return k.CraftType(t, s, l, 0, r)
}

// CraftType is Craft, with the type a weapon is made as: the line's basic
// type when w is of another family.
func (k Kit) CraftType(t *Tuning, s loot.Slot, l Line, w progress.Type, r Rand) (Kit, Piece, error) {
	switch {
	case !craftable(s, l):
		return k, Piece{}, ErrSlot
	case k.packFull(t):
		return k, Piece{}, ErrPackFull
	case !k.Payable(t.Craft.Common):
		return k, Piece{}, ErrCost
	}
	n := k.clone()
	n.pay(t.Craft.Common)
	p := n.add(t.roll(s, loot.Common, l, w, r))
	return n, p, nil
}

// TierCost gives the piece crafting makes in a slot and a tier, a main-hand
// one of weapon type w, and what it costs (loot.Catalogue.Recipe). It gives
// false for a piece that cannot be crafted.
func TierCost(s loot.Slot, tier loot.Tier, w progress.Type) (loot.Item, Cost, bool) {
	it, stuff, ok := loot.Built().Recipe(s, tier, w)
	if !ok {
		return loot.Item{}, Cost{}, false
	}
	return it, Cost{Materials: map[string]int{stuff.Material: stuff.Count}}, true
}

// CraftTier makes the piece of a slot and a tier that crafting makes, for its
// tier's material. Nothing is rolled: what it costs and gives is known before.
func (k Kit) CraftTier(t *Tuning, s loot.Slot, tier loot.Tier, w progress.Type) (Kit, Piece, error) {
	it, cost, ok := TierCost(s, tier, w)
	switch {
	case !ok:
		return k, Piece{}, ErrSlot
	case k.packFull(t):
		return k, Piece{}, ErrPackFull
	case !k.Payable(cost):
		return k, Piece{}, ErrCost
	}
	n := k.clone()
	n.pay(cost)
	return n, n.add(PieceOf(it)), nil
}

// Upgrade makes a common Spring piece of a family's line uncommon, for the
// uncommon craft cost: an upgrade of the same slot and line, rolled
// again, in its place (worn if it was). A keepsake is made as strong as the
// best uncommon piece of its slot for the same cost, whenever it is weaker:
// so a new tier's stronger gear never leaves it behind (#466).
func (k Kit) Upgrade(t *Tuning, id uint32, r Rand) (Kit, Piece, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Piece{}, ErrNoPiece
	case p.Keepsake != "" && !t.Renewable(p), p.Keepsake == "" && (p.Rarity != loot.Common || p.Tier != loot.NoTier || !craftable(p.Slot, p.Line)):
		return k, Piece{}, ErrQuality
	case !k.Payable(t.Craft.Uncommon):
		return k, Piece{}, ErrCost
	}
	n := k.clone()
	n.pay(t.Craft.Uncommon)
	var up Piece
	if p.Keepsake != "" {
		up = t.renewed(p) // never a roll: it is theirs for good
	} else {
		up = t.roll(p.Slot, loot.Uncommon, p.Line, p.Type, r)
	}
	up.ID = id
	n.Pieces[slices.IndexFunc(n.Pieces, func(q Piece) bool { return q.ID == id })] = up
	return n, up, nil
}

// Forge makes an Epic Spring piece of a slot and a line from
// ForgeFragments fragments. Its stats are rolled. A weapon is of the
// line's basic type.
func (k Kit) Forge(t *Tuning, s loot.Slot, l Line, r Rand) (Kit, Piece, error) {
	return k.ForgeType(t, s, l, 0, r)
}

// ForgeType is Forge, with the type a weapon is made as, as CraftType's.
func (k Kit) ForgeType(t *Tuning, s loot.Slot, l Line, w progress.Type, r Rand) (Kit, Piece, error) {
	switch {
	case !craftable(s, l):
		return k, Piece{}, ErrSlot
	case k.packFull(t):
		return k, Piece{}, ErrPackFull
	case k.Fragments < t.ForgeFragments:
		return k, Piece{}, ErrCost
	}
	n := k.clone()
	n.Fragments -= t.ForgeFragments
	p := n.add(t.roll(s, loot.Epic, l, w, r))
	return n, p, nil
}

// Broken says what breaking a piece down gave.
type Broken struct {
	Essence, Fragments int
	// Stuff is some of its tier's material, for a piece of a tier.
	Stuff loot.Stuff
}

// Duplicate says whether a kit has another Epic Spring piece of the same slot
// and line as p, and for a weapon the same type. A keepsake is never one, nor
// makes another piece one; nor is the shield of an older Sword & Shield, which
// nobody forged.
func (k Kit) Duplicate(p Piece) bool {
	forged := func(p Piece) bool {
		return p.Tier == loot.NoTier && p.Rarity == loot.Epic && p.Keepsake == "" && Spring(p.Slot)
	}
	if !forged(p) {
		return false
	}
	pw, _ := p.WeaponType()
	for _, o := range k.Pieces {
		if ow, _ := o.WeaponType(); o.ID != p.ID && forged(o) && o.Slot == p.Slot && o.Line == p.Line && ow == pw {
			return true
		}
	}
	return false
}

// BreakDownGives says what breaking a piece down would give: a piece of a tier
// some of its tier's material (loot.Catalogue.Salvage), a second Epic Spring
// piece of the same slot and line fragments, and any other piece ember essence
// by its rarity. The shield of an older Sword & Shield gives what a common
// piece does, as nobody paid for it.
func (t *Tuning) BreakDownGives(k Kit, p Piece) Broken {
	if stuff, ok := loot.Built().Salvage(p.item()); ok {
		return Broken{Stuff: stuff}
	}
	switch {
	case k.Duplicate(p):
		return Broken{Fragments: t.BreakDown.Fragments}
	case !Spring(p.Slot):
		return Broken{Essence: t.BreakDown.Essence[0]}
	}
	return Broken{Essence: t.BreakDown.Essence[quality(p.Rarity)]}
}

// BreakDown breaks a piece in the pack down. A worn piece and one on a stand are
// not broken down: they are taken off first. A keepsake never is.
func (k Kit) BreakDown(t *Tuning, id uint32) (Kit, Broken, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Broken{}, ErrNoPiece
	case k.IsWorn(id):
		return k, Broken{}, ErrWorn
	case k.OnStand(id):
		return k, Broken{}, ErrOnStand
	case p.Keepsake != "":
		return k, Broken{}, ErrKeepsake
	}
	b := t.BreakDownGives(k, p)
	n := k.clone()
	n.Pieces = slices.DeleteFunc(n.Pieces, func(q Piece) bool { return q.ID == id })
	n.gain(b.Essence, b.Fragments, 0, b.Stuff)
	return n, b, nil
}

// gain adds counts to k, a clone, up to the most a record holds.
func (k *Kit) gain(essence, fragments, embers int, stuff ...loot.Stuff) {
	k.Essence = min(maxCount, k.Essence+essence)
	k.Fragments = min(maxCount, k.Fragments+fragments)
	k.Embers = min(maxCount, k.Embers+embers)
	for _, s := range stuff {
		if s.Count > 0 {
			k.Materials[s.Material] = min(maxCount, k.Materials[s.Material]+s.Count)
		}
	}
}

// Gildable says whether a piece may be gilded at all: an Epic Spring piece that
// has numbers to raise.
func Gildable(p Piece) bool {
	return p.Tier == loot.NoTier && p.Rarity == loot.Epic && Spring(p.Slot)
}

// Gild gilds an Epic Spring piece one level more, for GildCost essence.
func (k Kit) Gild(t *Tuning, id uint32) (Kit, Piece, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Piece{}, ErrNoPiece
	case !Gildable(p):
		return k, Piece{}, ErrQuality
	case p.Gild >= MaxGild:
		return k, Piece{}, ErrFullyGilded
	case k.Essence < t.GildCost(p.Gild):
		return k, Piece{}, ErrCost
	}
	n := k.clone()
	n.Essence -= t.GildCost(p.Gild)
	i := slices.IndexFunc(n.Pieces, func(q Piece) bool { return q.ID == id })
	n.Pieces[i].Gild++
	return n, n.Pieces[i], nil
}

// Giftable says whether a piece may be given to a friend: Epic and Legendary
// gear stays with the keeper who earned it, and so does a keepsake.
// Giving is not built yet.
func Giftable(p Piece) bool { return p.Rarity < loot.Epic && p.Keepsake == "" }
