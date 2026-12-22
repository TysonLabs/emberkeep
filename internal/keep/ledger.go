package keep

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Ledger is what of the Keep's loot and bounties is a keeper's own (part
// K10): the bounties they took on the board's day, each with its count and
// whether they claimed it, and the chests they opened, each with the day
// they last opened it. Each list is in id order, each id once. The server
// keeps it in their saved character.
type Ledger struct {
	Day      int64
	Bounties []Taken
	Chests   []Opened
}

// Taken is a bounty a keeper took.
type Taken struct {
	ID      string
	Count   int
	Claimed bool
}

// Opened is a chest a keeper opened, and the day they last opened it.
type Opened struct {
	ID  string
	Day int64
}

// Today gives the ledger on a day: the bounties taken on another day are
// gone, as the board offers new ones.
func (l Ledger) Today(day int64) Ledger {
	if l.Day != day {
		l.Day, l.Bounties = day, nil
	}
	return l
}

func byID[T any](l []T, id string, of func(T) string) (int, bool) {
	return slices.BinarySearchFunc(l, id, func(t T, id string) int { return strings.Compare(of(t), id) })
}

func takenID(t Taken) string   { return t.ID }
func openedID(o Opened) string { return o.ID }

// Taken gives a bounty the keeper took, and whether they took it.
func (l Ledger) Taken(id string) (Taken, bool) {
	if i, ok := byID(l.Bounties, id, takenID); ok {
		return l.Bounties[i], true
	}
	return Taken{}, false
}

// Take gives the ledger with a bounty taken, its count 0, and whether it
// is new.
func (l Ledger) Take(id string) (Ledger, bool) {
	i, ok := byID(l.Bounties, id, takenID)
	if ok {
		return l, false
	}
	l.Bounties = slices.Insert(slices.Clone(l.Bounties), i, Taken{ID: id})
	return l, true
}

// Count gives the ledger with n more counted on a bounty taken and not
// claimed, never past most, and the count it has now. A bounty not taken
// or claimed counts nothing.
func (l Ledger) Count(id string, n, most int) (Ledger, int) {
	i, ok := byID(l.Bounties, id, takenID)
	if !ok || l.Bounties[i].Claimed {
		return l, 0
	}
	l.Bounties = slices.Clone(l.Bounties)
	t := &l.Bounties[i]
	t.Count = min(most, t.Count+max(0, n))
	return l, t.Count
}

// Claim gives the ledger with a bounty claimed.
func (l Ledger) Claim(id string) Ledger {
	if i, ok := byID(l.Bounties, id, takenID); ok {
		l.Bounties = slices.Clone(l.Bounties)
		l.Bounties[i].Claimed = true
	}
	return l
}

// OpenedOn gives the day the keeper last opened a chest, and whether they
// ever did.
func (l Ledger) OpenedOn(id string) (int64, bool) {
	if i, ok := byID(l.Chests, id, openedID); ok {
		return l.Chests[i].Day, true
	}
	return 0, false
}

// Open gives the ledger with a chest opened on a day.
func (l Ledger) Open(id string, day int64) Ledger {
	i, ok := byID(l.Chests, id, openedID)
	l.Chests = slices.Clone(l.Chests)
	if ok {
		l.Chests[i].Day = day
	} else {
		l.Chests = slices.Insert(l.Chests, i, Opened{ID: id, Day: day})
	}
	return l
}

// Keep gives the ledger with only the chests and bounties that are still
// the data's: one the files no longer have is forgotten.
func (l Ledger) Keep(chest, bounty func(id string) bool) Ledger {
	l.Bounties = slices.DeleteFunc(slices.Clone(l.Bounties), func(t Taken) bool { return !bounty(t.ID) })
	l.Chests = slices.DeleteFunc(slices.Clone(l.Chests), func(o Opened) bool { return !chest(o.ID) })
	return l
}

// ledgerForm is the form of a record Append writes.
const ledgerForm = 1

// Append adds the ledger as a record, for the saved world and the wire:
//
//	the form, the day, then the bounties taken (how many, then each: its
//	id as its length and its bytes, its count, and 1 if claimed or 0),
//	then the chests opened (how many, then each: its id and its day)
//
// Numbers are unsigned varints; the days are zigzagged.
func (l Ledger) Append(dst []byte) []byte {
	dst = binary.AppendUvarint(dst, ledgerForm)
	dst = binary.AppendVarint(dst, l.Day)
	dst = binary.AppendUvarint(dst, uint64(len(l.Bounties)))
	for _, t := range l.Bounties {
		dst = appendID(dst, t.ID)
		dst = binary.AppendUvarint(dst, uint64(t.Count))
		c := byte(0)
		if t.Claimed {
			c = 1
		}
		dst = append(dst, c)
	}
	dst = binary.AppendUvarint(dst, uint64(len(l.Chests)))
	for _, o := range l.Chests {
		dst = binary.AppendVarint(appendID(dst, o.ID), o.Day)
	}
	return dst
}

func appendID(dst []byte, id string) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(id))), id...)
}

// ErrLedger is wrapped by every error about a ledger record's bytes.
var ErrLedger = errors.New("keep: not a record of a ledger")

// ledgerReader reads a ledger record and keeps the first fault.
type ledgerReader struct {
	b   []byte
	err error
}

func (r *ledgerReader) fail(format string, a ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: "+format, append([]any{ErrLedger}, a...)...)
	}
}

func (r *ledgerReader) num(most uint64) uint64 {
	n, k := binary.Uvarint(r.b)
	if k <= 0 || n > most {
		r.fail("a number is missing or over %d", most)
		return 0
	}
	r.b = r.b[k:]
	return n
}

// maxDay is the furthest a day may be from 1 January 1970, either way:
// far past any clock.
const maxDay = 1 << 24

func (r *ledgerReader) day() int64 {
	n, k := binary.Varint(r.b)
	if k <= 0 || n > maxDay || n < -maxDay {
		r.fail("a day is missing or out of range")
		return 0
	}
	r.b = r.b[k:]
	return n
}

// id reads an id after the one before it: ids come in order, once each.
func (r *ledgerReader) id(before string) string {
	n := r.num(MaxSecretID)
	if r.err != nil || uint64(len(r.b)) < n {
		r.fail("an id is missing or too long")
		return ""
	}
	id := string(r.b[:n])
	r.b = r.b[n:]
	if !SecretIDOK(id) || before != "" && before >= id {
		r.fail("%q is not an id, or is out of order", id)
	}
	return id
}

// ReadLedger reads a record Append wrote, and gives what is after it. It
// trusts nothing: lists over MaxBounties or MaxChests, ids that are not
// ids or are out of order, counts over a goal's most and a short record
// are refused.
func ReadLedger(b []byte) (Ledger, []byte, error) {
	r := &ledgerReader{b: b}
	if r.num(ledgerForm) != ledgerForm {
		r.fail("the form is not %d", ledgerForm)
	}
	var l Ledger
	l.Day = r.day()
	n := r.num(MaxBounties)
	for i := uint64(0); i < n && r.err == nil; i++ {
		before := ""
		if i > 0 {
			before = l.Bounties[i-1].ID
		}
		t := Taken{ID: r.id(before), Count: int(r.num(maxGoal))}
		if r.err == nil && (len(r.b) < 1 || r.b[0] > 1) {
			r.fail("a bounty's claim is missing or not 0 or 1")
		}
		if r.err == nil {
			t.Claimed = r.b[0] == 1
			r.b = r.b[1:]
		}
		l.Bounties = append(l.Bounties, t)
	}
	n = r.num(MaxChests)
	for i := uint64(0); i < n && r.err == nil; i++ {
		before := ""
		if i > 0 {
			before = l.Chests[i-1].ID
		}
		l.Chests = append(l.Chests, Opened{ID: r.id(before), Day: r.day()})
	}
	if r.err != nil {
		return Ledger{}, b, r.err
	}
	return l, r.b, nil
}
