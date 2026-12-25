package gear

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/record"
)

// Record form. A Kit is saved and sent as these bytes, after the form. Form
// 4 (#604) has the ten slots, the rarities and the tiers of package loot. An
// earlier form had seven slots: it is read as it was and then converted
// (older.go).
const recordForm = 4

// maxKeepsake is the most bytes of a keepsake's id.
const maxKeepsake = record.MaxID

// KeepsakeOK says whether id may be a keepsake's (record.IDOK).
func KeepsakeOK(id string) bool { return record.Fits(id, maxKeepsake) }

// maxPieces is the limit for taking ground loot intact. It is
// twice what an earlier form may, as each of its Swords & Shields becomes two.
const maxPieces = 2 * olderPieces

// Quest gifts bypass the pack and ground-loot limits. Leave room for all
// sixteen first weapons and the keepsakes, even after a keeper swept up
// maxPieces. Keep this bound independent of the current catalogue.
const maxRecordedPieces = 2048

// Append adds the kit's record to dst:
//
//	the form, the next id, the essence, fragments and embers, how many
//	materials, then each: its id's length, its id and its count (sorted
//	by id); how many pieces, then each (piece below); how many slots,
//	then the id worn in each, 0 for none; then EndBossDry; then the
//	stands (appendStands)
//
// A piece is its id, slot, rarity and tier; its line if the tier is NoTier;
// its attack, defense, health and gild; its weapon type if it is a main-hand
// piece; then its perk, its unique and its keepsake, each as its id's length,
// 0 for none, and the id. Numbers are unsigned varints.
func (k Kit) Append(dst []byte) []byte {
	u := binary.AppendUvarint
	dst = u(dst, recordForm)
	dst = u(u(u(u(dst, uint64(k.Next)), uint64(k.Essence)), uint64(k.Fragments)), uint64(k.Embers))
	dst = appendMaterials(dst, k.Materials)
	dst = appendPieces(dst, k.Pieces)
	dst = u(dst, uint64(loot.Slots))
	for _, id := range k.Worn {
		dst = u(dst, uint64(id))
	}
	return appendStands(u(dst, uint64(k.EndBossDry)), k.Stands)
}

func appendMaterials(dst []byte, m map[string]int) []byte {
	ids := make([]string, 0, len(m))
	for id, n := range m {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	dst = binary.AppendUvarint(dst, uint64(len(ids)))
	for _, id := range ids {
		dst = binary.AppendUvarint(dst, uint64(len(id)))
		dst = append(dst, id...)
		dst = binary.AppendUvarint(dst, uint64(m[id]))
	}
	return dst
}

func appendPieces(dst []byte, ps []Piece) []byte {
	u := binary.AppendUvarint
	dst = u(dst, uint64(len(ps)))
	for _, p := range ps {
		dst = u(u(u(u(dst, uint64(p.ID)), uint64(p.Slot)), uint64(p.Rarity)), uint64(p.Tier))
		if p.Tier == loot.NoTier {
			dst = u(dst, uint64(p.Line))
		}
		dst = u(u(u(u(dst, uint64(p.Attack)), uint64(p.Defense)), uint64(p.Health)), uint64(p.Gild))
		if p.Slot == loot.MainHand {
			w, _ := p.WeaponType()
			dst = u(dst, uint64(w))
		}
		for _, id := range []string{p.Perk, p.Unique, p.Keepsake} {
			dst = append(u(dst, uint64(len(id))), id...)
		}
	}
	return dst
}

// ErrRecord is wrapped by every error about a record's bytes.
var ErrRecord = errors.New("gear: not a gear record")

// reader reads a record's numbers; the first fault is kept.
type reader struct {
	b      []byte
	failed error
}

func (r *reader) fail(format string, a ...any) {
	if r.failed == nil {
		r.failed = fmt.Errorf(format, a...)
	}
}

func (r *reader) num(most uint64) uint64 {
	v, n := binary.Uvarint(r.b)
	if n <= 0 || v > most {
		r.fail("a number is missing or too big")
		return 0
	}
	r.b = r.b[n:]
	return v
}

// materials reads materials: each must be a material of t, or of a tier when
// tiers is set, once, in order, with a count above 0.
func (r *reader) materials(t *Tuning, tiers bool) map[string]int {
	m := map[string]int{}
	most := len(t.Materials)
	if tiers {
		most += len(loot.Built().TierList)
	}
	n := int(r.num(uint64(most)))
	last := ""
	for i := 0; i < n && r.failed == nil; i++ {
		size := int(r.num(32))
		if r.failed != nil || len(r.b) < size {
			r.fail("a material's id is cut short")
			break
		}
		id := string(r.b[:size])
		r.b = r.b[size:]
		count := int(r.num(maxCount))
		switch {
		case r.failed != nil:
		case t.Material(id) < 0 && !(tiers && zoneMaterial(id) != ""):
			r.fail("material %q is not one", id)
		case id <= last:
			r.fail("material %q is out of order or twice", id)
		case count < 1:
			r.fail("material %q has none", id)
		}
		m[id], last = count, id
	}
	return m
}

// pieces reads pieces, each one that can be (Piece.fault): ids not 0, once and
// below next, and a keepsake once.
func (r *reader) pieces(next uint32) []Piece {
	n := int(r.num(maxRecordedPieces))
	var ps []Piece
	seen, kept := map[uint32]bool{}, map[string]bool{}
	for i := 0; i < n && r.failed == nil; i++ {
		p := Piece{ID: uint32(r.num(uint64(next)))}
		p.Slot, p.Rarity, p.Tier = loot.Slot(r.num(uint64(loot.Slots-1))), loot.Rarity(r.num(uint64(loot.Rarities-1))), loot.Tier(r.num(uint64(loot.Tiers-1)))
		if p.Tier == loot.NoTier {
			p.Line = Line(r.num(uint64(Lines - 1)))
		}
		p.Attack, p.Defense, p.Health = int(r.num(maxStat)), int(r.num(maxStat)), int(r.num(maxStat))
		p.Gild = int(r.num(MaxGild))
		if p.Slot == loot.MainHand {
			p.Type = progress.Type(r.num(uint64(progress.Types - 1)))
		}
		p.Perk, p.Unique, p.Keepsake = r.id("a perk"), r.id("a signature piece"), r.id("a keepsake")
		if r.failed != nil {
			break
		}
		switch why := p.fault(); {
		case why != "":
			r.fail("piece %d %s", i+1, why)
		case p.Keepsake != "" && kept[p.Keepsake]:
			r.fail("keepsake %q is there twice", p.Keepsake)
		case p.ID == 0 || p.ID >= next || seen[p.ID]:
			r.fail("piece %d has id %d: 0, twice or not below %d", i+1, p.ID, next)
		}
		seen[p.ID], kept[p.Keepsake] = true, true
		ps = append(ps, p)
	}
	return ps
}

// fault says why there can be no such piece, "" when there can. The numbers of
// a tier's piece are not held to the catalogue's: Design tunes those, and a
// saved world must load after it. So the ids of perks and signature pieces are
// for good, as the numbers of slots, rarities and tiers are.
func (p Piece) fault() string {
	_, isPerk := loot.Built().Perk(p.Perk)
	unique, isUnique := loot.Built().Unique(p.Unique)
	f, weapon := p.WeaponType()
	switch {
	case p.Slot == loot.MainHand && !weapon:
		return "is a weapon of no type"
	case weapon && f != p.Type:
		return "is a " + p.Type.ID() + ", which is not of its line"
	case p.Gild > 0 && !Gildable(p):
		return "is gilded, and only an Epic Spring piece can be"
	case p.Perk != "" && (!isPerk || !p.Rarity.HasPerk()):
		return fmt.Sprintf("has the perk %q, which a %s piece cannot have", p.Perk, p.Rarity.ID())
	case (p.Unique != "") != (p.Rarity == loot.Legendary) || p.Unique != "" && (!isUnique || unique.Slot != p.Slot):
		return fmt.Sprintf("is the signature piece %q, a %s %s, which there is not", p.Unique, p.Rarity.ID(), p.Slot.ID())
	case p.Tier != loot.NoTier && p.Keepsake != "":
		return "is a keepsake of a tier"
	case p.Tier != loot.NoTier:
		return ""
	// A Spring piece.
	case p.Rarity == loot.Rare || p.Rarity == loot.Legendary || p.Perk != "":
		return "is a Spring piece, " + p.Rarity.ID() + " or with a perk"
	case p.Slot == loot.Cape || p.Slot == loot.Ring:
		return "is a Spring " + p.Slot.ID()
	case p.Line == Cloth && (!Armour(p.Slot) || p.Rarity != loot.Common):
		return "is cloth but not common armour"
	case p.Attack > 0 && !weapon, p.Defense > 0 && !Armour(p.Slot), p.Health > 0 && !Armour(p.Slot) && p.Slot != loot.Amulet:
		return "has a number that a Spring " + p.Slot.ID() + " piece does not"
	}
	return ""
}

// id reads an id, "" for none.
func (r *reader) id(what string) string {
	n := int(r.num(maxKeepsake))
	if r.failed != nil || n == 0 {
		return ""
	}
	if len(r.b) < n || !KeepsakeOK(string(r.b[:n])) {
		r.fail("%s's id is cut short or not one", what)
		return ""
	}
	id := string(r.b[:n])
	r.b = r.b[n:]
	return id
}

// ReadRecord reads a record that Append wrote, against the materials of
// t, or one of an earlier form, which it converts (older.go). It trusts nothing
// in it: numbers out of range, a material t does not have, a piece that cannot
// be, an id worn or on a stand that it does not hold or in the wrong slot, a
// short record and bytes after it are refused.
func ReadRecord(b []byte, t *Tuning) (Kit, error) {
	r := &reader{b: b}
	form := r.num(1 << 20)
	if r.failed == nil && (form < 1 || form > recordForm) {
		return Kit{}, fmt.Errorf("%w: it is form %d, and this reads forms 1 to %d", ErrRecord, form, recordForm)
	}
	var k Kit
	if form < 4 {
		k = r.older(t, form)
	} else {
		k = r.kit(t)
	}
	if r.failed == nil && len(r.b) != 0 {
		r.fail("it has %d bytes after its end", len(r.b))
	}
	if r.failed != nil {
		return Kit{}, fmt.Errorf("%w: %v", ErrRecord, r.failed)
	}
	return k, nil
}

// kit reads what follows the form in a record of the form written now.
func (r *reader) kit(t *Tuning) Kit {
	k := r.counts(t, true)
	k.Pieces = r.pieces(k.Next)
	if n := r.num(1 << 10); r.failed == nil && n != uint64(loot.Slots) {
		r.fail("it has %d slots, want %d", n, loot.Slots)
	}
	for s := range k.Worn {
		id := uint32(r.num(1 << 31))
		if id == 0 || r.failed != nil {
			continue
		}
		p, ok := k.Piece(id)
		switch {
		case !ok:
			r.fail("slot %s wears piece %d, which it does not have", loot.Slot(s).ID(), id)
		case p.Slot != loot.Slot(s):
			r.fail("slot %s wears piece %d, a %s piece", loot.Slot(s).ID(), id, p.Slot.ID())
		}
		k.Worn[s] = id
	}
	// Which weapons take both hands is the catalogue's, and may change after a
	// world was saved: the off-hand piece is then in the pack.
	if w, ok := k.WornIn(loot.MainHand); ok && w.TwoHanded() {
		k.Worn[loot.OffHand] = 0
	}
	k.EndBossDry = int(r.num(maxCount))
	r.stands(&k)
	return k
}

// counts reads what every form begins with.
func (r *reader) counts(t *Tuning, tiers bool) (k Kit) {
	k.Next = uint32(r.num(maxNext))
	k.Essence, k.Fragments, k.Embers = int(r.num(maxCount)), int(r.num(maxCount)), int(r.num(maxCount))
	k.Materials = r.materials(t, tiers)
	return k
}

// maxNext is the most a kit's Next may be.
const maxNext = 1 << 31

// Append adds what a win gave to dst, for a message: the essence,
// fragments and embers, the materials and the pieces, as a record has
// them.
func (f Found) Append(dst []byte) []byte {
	u := binary.AppendUvarint
	dst = u(u(u(dst, uint64(f.Essence)), uint64(f.Fragments)), uint64(f.Embers))
	return appendPieces(appendMaterials(dst, f.Materials), f.Pieces)
}

// ReadFound reads what Found.Append wrote, as ReadRecord reads, and gives
// what is after it.
func ReadFound(b []byte, t *Tuning) (Found, []byte, error) {
	r := &reader{b: b}
	var f Found
	f.Essence, f.Fragments, f.Embers = int(r.num(maxCount)), int(r.num(maxCount)), int(r.num(maxCount))
	f.Materials = r.materials(t, true)
	if len(f.Materials) == 0 {
		f.Materials = nil
	}
	f.Pieces = r.pieces(maxNext)
	if r.failed != nil {
		return Found{}, nil, fmt.Errorf("%w: %v", ErrRecord, r.failed)
	}
	return f, r.b, nil
}
