package gear

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

// Record form. A Kit is saved and sent as these bytes, after the form. A
// later form reads the earlier ones as it reads its own. Form 2 (#367
// part 4) adds EndBossDry at the end; a form 1 record is read with it 0.
const recordForm = 2

// maxPieces is the most pieces a record may hold: far more than a pack.
const maxPieces = 1000

// Append adds the kit's record to dst:
//
//	the form, the next id, the essence, fragments and embers, how many
//	materials, then each: its id's length, its id and its count (sorted
//	by id); how many pieces, then each (piece below); how many slots,
//	then the id worn in each, 0 for none; then (form 2) EndBossDry
//
// A piece is its id, slot, quality, line, damage, armour, health,
// essence and gild. Numbers are unsigned varints.
func (k Kit) Append(dst []byte) []byte {
	u := binary.AppendUvarint
	dst = u(dst, recordForm)
	dst = u(u(u(u(dst, uint64(k.Next)), uint64(k.Essence)), uint64(k.Fragments)), uint64(k.Embers))
	dst = appendMaterials(dst, k.Materials)
	dst = appendPieces(dst, k.Pieces)
	dst = u(dst, uint64(Slots))
	for _, id := range k.Worn {
		dst = u(dst, uint64(id))
	}
	return u(dst, uint64(k.EndBossDry))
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
		dst = u(u(u(u(dst, uint64(p.ID)), uint64(p.Slot)), uint64(p.Quality)), uint64(p.Line))
		dst = u(u(u(u(u(dst, uint64(p.Damage)), uint64(p.Armour)), uint64(p.Health)), uint64(p.Essence)), uint64(p.Gild))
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

// materials reads materials: each must be a material of t, once, in
// order, with a count above 0.
func (r *reader) materials(t *Tuning) map[string]int {
	m := map[string]int{}
	n := int(r.num(uint64(len(t.Materials))))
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
		case t.Material(id) < 0:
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

// pieces reads pieces, each one that can be: a known slot, quality and
// line; a weapon or a charm of a family's line, cloth common armour; a
// gild only on an ember-forged piece; ids not 0, once and below next.
func (r *reader) pieces(next uint32) []Piece {
	n := int(r.num(maxPieces))
	var ps []Piece
	seen := map[uint32]bool{}
	for i := 0; i < n && r.failed == nil; i++ {
		p := Piece{ID: uint32(r.num(uint64(next)))}
		p.Slot, p.Quality, p.Line = Slot(r.num(uint64(Slots-1))), Quality(r.num(uint64(Qualities-1))), Line(r.num(uint64(Lines-1)))
		p.Damage, p.Armour, p.Health, p.Essence = int(r.num(maxStat)), int(r.num(maxStat)), int(r.num(maxStat)), int(r.num(maxStat))
		p.Gild = int(r.num(MaxGild))
		switch {
		case r.failed != nil:
		case p.ID == 0 || p.ID >= next || seen[p.ID]:
			r.fail("piece %d has id %d: 0, twice or not below %d", i+1, p.ID, next)
		case p.Line == Cloth && (!p.Slot.Armour() || p.Quality != Common):
			r.fail("piece %d is cloth but not common armour", i+1)
		case p.Gild > 0 && p.Quality != EmberForged:
			r.fail("piece %d is gilded but not ember-forged", i+1)
		}
		seen[p.ID] = true
		ps = append(ps, p)
	}
	return ps
}

// ReadRecord reads a record that Append wrote, against the materials of
// t. It trusts nothing in it: numbers out of range, a material t does not
// have, a piece that cannot be, a worn id it does not hold or in the wrong
// slot, a short record and bytes after it are refused.
func ReadRecord(b []byte, t *Tuning) (Kit, error) {
	r := &reader{b: b}
	form := r.num(1 << 20)
	if r.failed == nil && (form < 1 || form > recordForm) {
		return Kit{}, fmt.Errorf("%w: it is form %d, and this reads forms 1 to %d", ErrRecord, form, recordForm)
	}
	var k Kit
	k.Next = uint32(r.num(1 << 31))
	k.Essence, k.Fragments, k.Embers = int(r.num(maxCount)), int(r.num(maxCount)), int(r.num(maxCount))
	k.Materials = r.materials(t)
	k.Pieces = r.pieces(k.Next)
	if n := r.num(1 << 10); r.failed == nil && n != uint64(Slots) {
		r.fail("it has %d slots, want %d", n, Slots)
	}
	for s := range k.Worn {
		id := uint32(r.num(1 << 31))
		if id == 0 || r.failed != nil {
			continue
		}
		p, ok := k.Piece(id)
		switch {
		case !ok:
			r.fail("slot %s wears piece %d, which it does not have", slotIDs[s], id)
		case p.Slot != Slot(s):
			r.fail("slot %s wears piece %d, a %s piece", slotIDs[s], id, slotIDs[p.Slot])
		}
		k.Worn[s] = id
	}
	if form >= 2 {
		k.EndBossDry = int(r.num(maxCount))
	}
	if r.failed == nil && len(r.b) != 0 {
		r.fail("it has %d bytes after its end", len(r.b))
	}
	if r.failed != nil {
		return Kit{}, fmt.Errorf("%w: %v", ErrRecord, r.failed)
	}
	return k, nil
}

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
	f.Materials = r.materials(t)
	if len(f.Materials) == 0 {
		f.Materials = nil
	}
	f.Pieces = r.pieces(1 << 31)
	if r.failed != nil {
		return Found{}, nil, fmt.Errorf("%w: %v", ErrRecord, r.failed)
	}
	return f, r.b, nil
}
