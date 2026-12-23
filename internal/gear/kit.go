package gear

import (
	"errors"
	"maps"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Piece is one piece of gear a keeper owns.
type Piece struct {
	// ID names the piece among the keeper's: never 0, never used again.
	ID      uint32
	Slot    Slot
	Quality Quality
	Line    Line
	// The rolled stats, whole numbers: Damage for a weapon (a percent
	// more harm), Armour and Health for armour, Essence for a charm (a
	// percent more ember essence from drops).
	Damage, Armour, Health, Essence int
	// Gild is how many times it is gilded, 0 to MaxGild. Only an
	// ember-forged piece is gilded.
	Gild int
	// Type is a weapon's type, of its Line's family; 0 for other pieces.
	// Ask WeaponType, which sets right a Type of another family.
	Type progress.Type
	// Keepsake is the id of the keepsake the piece is (#466), or "" for an
	// ordinary piece: named, a keeper's only one, and never broken down or
	// given away. What a keepsake does is told by its id.
	Keepsake string
}

// WeaponType gives the type of a weapon, and false for other pieces. A
// Type of another family than the Line's counts as the Line's basic type.
func (p Piece) WeaponType() (progress.Type, bool) {
	if p.Slot != Weapon {
		return 0, false
	}
	f, ok := p.Line.Family()
	if !ok {
		return 0, false
	}
	return typeIn(f, p.Type), true
}

// typeIn gives w when it is a built type of a family, else the family's
// basic type.
func typeIn(f progress.Family, w progress.Type) progress.Type {
	if of, ok := w.Family(); ok && of == f && w.Built() {
		return w
	}
	return f.Basic()
}

// MadeAs gives the weapon type a piece of a slot and a line is made as when
// w is asked for, as CraftType and ForgeType make it, and false for a piece
// that is no weapon.
func MadeAs(s Slot, l Line, w progress.Type) (progress.Type, bool) {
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
// worn, and the counts of what is not a piece. The pack is the pieces not
// worn. A Kit is never changed in place once made: every change gives a
// new one, so a Kit may be shared.
type Kit struct {
	// Pieces are every piece, worn or in the pack, in the order got.
	Pieces []Piece
	// Worn is the ID of the piece worn in each slot, 0 for none.
	Worn [Slots]uint32
	// Materials are counts by material id; a material with none is left
	// out.
	Materials map[string]int
	Essence   int
	Fragments int
	// Embers are the tier embers brought home (#325).
	Embers int
	// Next is the ID the next piece gets.
	Next uint32
	// EndBossDry is how many end-boss defeats in a row gave no
	// ember-forged piece (#367 part 4): at EndBossDrop.EmberForgedPity
	// the next one gives it.
	EndBossDry int
}

// PityLeft gives how many more end-boss defeats, at most, until an
// ember-forged piece is sure: 1 when the next one is.
func (t *Tuning) PityLeft(k Kit) int {
	return max(1, t.Loot.EndBoss.EmberForgedPity+1-k.EndBossDry)
}

// clone gives a copy of k that may be changed.
func (k Kit) clone() Kit {
	k.Pieces = slices.Clone(k.Pieces)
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
		k.Fragments == o.Fragments && k.Embers == o.Embers && k.Next == o.Next && k.EndBossDry == o.EndBossDry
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
func (k Kit) WornIn(s Slot) (Piece, bool) {
	if s < 0 || s >= Slots {
		return Piece{}, false
	}
	return k.Piece(k.Worn[s])
}

// Pack gives the pieces in the backpack: those not worn, in the order got.
func (k Kit) Pack() []Piece {
	var out []Piece
	for _, p := range k.Pieces {
		if !k.IsWorn(p.ID) {
			out = append(out, p)
		}
	}
	return out
}

// packFull says whether the pack has no room for another piece.
func (k Kit) packFull(t *Tuning) bool { return len(k.Pieces)-k.wornCount() >= t.PackSize }

func (k Kit) wornCount() int {
	n := 0
	for _, id := range k.Worn {
		if id != 0 {
			n++
		}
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
			k.Worn[Weapon] = p.ID
		}
	}
	return k
}

// StartBare gives the kit of a new keeper with no weapon yet (#466): the
// common cloth set, worn.
func StartBare(t *Tuning) Kit {
	k := Kit{}.clone()
	for s := Head; s <= Legs; s++ {
		p := k.add(Piece{Slot: s, Quality: Common, Line: Cloth, Armour: t.Cloth.Armour[0], Health: t.Cloth.Health[0]})
		k.Worn[s] = p.ID
	}
	return k
}

// firstWeapon is the plain common weapon a keeper gets with a type.
func firstWeapon(t *Tuning, f progress.Type) Piece {
	return Piece{Slot: Weapon, Quality: Common, Line: LineOf(f), Type: f, Damage: t.stats[Weapon].Damage[Common][0]}
}

// FirstWeapon gives the keeper their first weapon of a type, as a quest
// that unlocks it does, and the piece. A keeper who has one of the type
// keeps the kit they have, and gets that piece. A gift is never lost to a
// full pack: it goes in all the same.
func (k Kit) FirstWeapon(t *Tuning, f progress.Type) (Kit, Piece) {
	for _, p := range k.Pieces {
		if pf, ok := p.WeaponType(); ok && pf == f {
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
	// Essence is a percent more ember essence from drops.
	Essence float64
}

// Add gives the sum of two Stats.
func (s Stats) Add(o Stats) Stats {
	return Stats{s.Damage + o.Damage, s.Armour + o.Armour, s.Health + o.Health, s.Essence + o.Essence}
}

// Of gives what one piece gives a keeper with a weapon of hand in their
// hands: its rolls and gild. A weapon gives damage only when it is the
// one in hand. Armour of another family's line gives OffFamily of its
// armour and health; cloth and charms belong to no family.
func (t *Tuning) Of(p Piece, hand progress.Type) Stats {
	more := 1 + float64(max(0, min(p.Gild, MaxGild)))*t.Gild.Step
	switch {
	case p.Slot == Weapon:
		if f, ok := p.WeaponType(); !ok || f != hand {
			return Stats{}
		}
		return Stats{Damage: float64(p.Damage) * more}
	case p.Slot.Armour():
		if OffFamily(p, hand) {
			more *= t.OffFamily
		}
		return Stats{Armour: float64(p.Armour) * more, Health: float64(p.Health) * more}
	case p.Slot == Charm:
		return Stats{Essence: float64(p.Essence) * more}
	}
	return Stats{}
}

// OffFamily says whether a piece is armour of another family than the
// weapon in hand: it fits, but is a bit weaker. A keepsake is at home with
// every weapon.
func OffFamily(p Piece, hand progress.Type) bool {
	return p.Slot.Armour() && p.Keepsake == "" && p.Line != Cloth && p.Line != LineOf(hand)
}

// Stats gives what a kit's worn pieces give a keeper with a weapon of
// hand in their hands.
func (t *Tuning) Stats(k Kit, hand progress.Type) Stats {
	var s Stats
	for slot := Slot(0); slot < Slots; slot++ {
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
	// Essence is the percent more ember essence from drops.
	Essence float64
}

// Might gives what a keeper with progress c, kit k and a weapon of hand
// in their hands has, by the levels' rules pt.
func (t *Tuning) Might(k Kit, c progress.Character, hand progress.Type, pt *progress.Tuning) Might {
	st := t.Stats(k, hand)
	return Might{
		Harm:    DamageTimes(st.Damage) * pt.Harm(c, hand),
		Health:  progress.BaseHealth + pt.Health(c.Level) + int(st.Health+0.5),
		Armour:  st.Armour,
		Essence: st.Essence,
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

// Name gives a piece's name on screen: its quality, then its line's word
// and its slot's noun ("Uncommon Bramble Hood"), or for a weapon its
// type's name ("Ember-Forged Bow").
func (t *Tuning) Name(p Piece) string {
	if k, ok := KeepsakeOf(p.Keepsake); ok {
		return k.Name // there is only one
	}
	return t.Qualities[clampQ(p.Quality)].Name + " " + t.Plain(p)
}

// Plain gives a piece's name without its quality ("Bramble Hood").
func (t *Tuning) Plain(p Piece) string {
	if f, ok := p.WeaponType(); ok {
		return progress.Built().Weapons[f].Name
	}
	if k, ok := KeepsakeOf(p.Keepsake); ok {
		return k.Name
	}
	s, l := p.Slot, p.Line
	if s < 0 || s >= Slots || l < 0 || l >= Lines {
		return "?"
	}
	return t.LineList[l].Word + " " + t.SlotList[s].Noun
}

func clampQ(q Quality) Quality { return max(0, min(q, Qualities-1)) }

// Errors a change gives. Each has its words on screen in the game.
var (
	ErrNoPiece     = errors.New("gear: no such piece")
	ErrSlot        = errors.New("gear: no such slot or line")
	ErrPackFull    = errors.New("gear: the backpack is full")
	ErrCost        = errors.New("gear: not enough to pay for it")
	ErrQuality     = errors.New("gear: not a piece of that quality")
	ErrFullyGilded = errors.New("gear: fully gilded")
	ErrWorn        = errors.New("gear: the piece is worn")
	ErrKeepsake    = errors.New("gear: a keepsake is kept")
)

// Equip wears a piece from the pack in its slot; what was worn there goes
// to the pack. A weapon goes in the hands: the server changes the family
// in hand with it.
func (k Kit) Equip(id uint32) (Kit, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, ErrNoPiece
	case k.Worn[p.Slot] == id:
		return k, nil
	}
	n := k.clone()
	n.Worn[p.Slot] = id
	return n, nil
}

// HoldType wears the best weapon of a type from the pack: the one of
// the highest quality, then damage, then gild, the first got of equals.
// A kit with no weapon of the type is given back as it is.
func (k Kit) HoldType(t *Tuning, f progress.Type) Kit {
	if w, ok := k.WornIn(Weapon); ok {
		if wf, _ := w.WeaponType(); wf == f {
			return k
		}
	}
	best, found := Piece{}, false
	for _, p := range k.Pieces {
		if pf, ok := p.WeaponType(); !ok || pf != f {
			continue
		}
		if !found || better(t, p, best, f) {
			best, found = p, true
		}
	}
	if !found {
		return k
	}
	n, _ := k.Equip(best.ID)
	return n
}

func better(t *Tuning, a, b Piece, hand progress.Type) bool {
	if a.Quality != b.Quality {
		return a.Quality > b.Quality
	}
	return t.Of(a, hand).Damage > t.Of(b, hand).Damage
}

// craftable says whether a slot and a line may be made at the hearth:
// any slot, of a family's line (cloth is the start only).
func craftable(s Slot, l Line) bool {
	return s >= 0 && s < Slots && l >= Melee && l <= Support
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

// roll gives a new piece of a slot, quality and line with its stats
// rolled within the tuning's ranges. A weapon is of type w, or the line's
// basic type when w is of another family.
func (t *Tuning) roll(s Slot, q Quality, l Line, w progress.Type, r Rand) Piece {
	p := Piece{Slot: s, Quality: q, Line: l, Type: w}
	p.Type, _ = p.WeaponType()
	st := t.stats[s]
	in := func(b *ByQuality) int {
		if b == nil {
			return 0
		}
		return between(r, b[q])
	}
	p.Damage, p.Armour, p.Health, p.Essence = in(st.Damage), in(st.Armour), in(st.Health), in(st.Essence)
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

// Craft makes a common piece of a slot and a line, for the common craft
// cost. It gives the piece made. A weapon is of the line's basic type.
func (k Kit) Craft(t *Tuning, s Slot, l Line, r Rand) (Kit, Piece, error) {
	return k.CraftType(t, s, l, 0, r)
}

// CraftType is Craft, with the type a weapon is made as: the line's basic
// type when w is of another family.
func (k Kit) CraftType(t *Tuning, s Slot, l Line, w progress.Type, r Rand) (Kit, Piece, error) {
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
	p := n.add(t.roll(s, Common, l, w, r))
	return n, p, nil
}

// Upgrade makes a common piece of a family's line uncommon, for the
// uncommon craft cost: an upgrade of the same slot and line, rolled
// again, in its place (worn if it was). A keepsake is made as strong as the
// best uncommon piece of its slot for the same cost, whenever it is weaker:
// so a new tier's stronger gear never leaves it behind (#466).
func (k Kit) Upgrade(t *Tuning, id uint32, r Rand) (Kit, Piece, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Piece{}, ErrNoPiece
	case p.Keepsake != "" && !t.Renewable(p), p.Keepsake == "" && (p.Quality != Common || !craftable(p.Slot, p.Line)):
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
		up = t.roll(p.Slot, Uncommon, p.Line, p.Type, r)
	}
	up.ID = id
	n.Pieces[slices.IndexFunc(n.Pieces, func(q Piece) bool { return q.ID == id })] = up
	return n, up, nil
}

// Forge makes an ember-forged piece of a slot and a line from
// ForgeFragments fragments. Its stats are rolled. A weapon is of the
// line's basic type.
func (k Kit) Forge(t *Tuning, s Slot, l Line, r Rand) (Kit, Piece, error) {
	return k.ForgeType(t, s, l, 0, r)
}

// ForgeType is Forge, with the type a weapon is made as, as CraftType's.
func (k Kit) ForgeType(t *Tuning, s Slot, l Line, w progress.Type, r Rand) (Kit, Piece, error) {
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
	p := n.add(t.roll(s, EmberForged, l, w, r))
	return n, p, nil
}

// Broken says what breaking a piece down gave.
type Broken struct {
	Essence, Fragments int
}

// Duplicate says whether a kit has another ember-forged piece of the same
// slot and line as p, and for a weapon the same type. A keepsake is never
// one, nor makes another piece one.
func (k Kit) Duplicate(p Piece) bool {
	if p.Quality != EmberForged || p.Keepsake != "" {
		return false
	}
	pw, _ := p.WeaponType()
	for _, o := range k.Pieces {
		if ow, _ := o.WeaponType(); o.ID != p.ID && o.Keepsake == "" && o.Quality == EmberForged && o.Slot == p.Slot && o.Line == p.Line && ow == pw {
			return true
		}
	}
	return false
}

// BreakDownGives says what breaking a piece down would give: a second
// ember-forged piece of the same slot and line gives fragments, any other
// piece ember essence by its quality.
func (t *Tuning) BreakDownGives(k Kit, p Piece) Broken {
	if k.Duplicate(p) {
		return Broken{Fragments: t.BreakDown.Fragments}
	}
	return Broken{Essence: t.BreakDown.Essence[clampQ(p.Quality)]}
}

// BreakDown breaks a piece in the pack down. A worn piece is not broken
// down: it is taken off first. A keepsake never is.
func (k Kit) BreakDown(t *Tuning, id uint32) (Kit, Broken, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Broken{}, ErrNoPiece
	case k.IsWorn(id):
		return k, Broken{}, ErrWorn
	case p.Keepsake != "":
		return k, Broken{}, ErrKeepsake
	}
	b := t.BreakDownGives(k, p)
	n := k.clone()
	n.Pieces = slices.DeleteFunc(n.Pieces, func(q Piece) bool { return q.ID == id })
	n.Essence = min(maxCount, n.Essence+b.Essence)
	n.Fragments = min(maxCount, n.Fragments+b.Fragments)
	return n, b, nil
}

// Gild gilds an ember-forged piece one level more, for GildCost essence.
func (k Kit) Gild(t *Tuning, id uint32) (Kit, Piece, error) {
	p, ok := k.Piece(id)
	switch {
	case !ok:
		return k, Piece{}, ErrNoPiece
	case p.Quality != EmberForged:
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

// Giftable says whether a piece may be given to a friend: ember-forged
// gear stays with the keeper who earned it, and so does a keepsake.
// Giving is not built yet.
func Giftable(p Piece) bool { return p.Quality != EmberForged && p.Keepsake == "" }
