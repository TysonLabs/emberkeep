// Package feats is what a world remembers of what its keepers did together:
// which waystones they lit and their best times against the bosses; and how
// far each keeper's arrival is. It is only the records: the server has the
// rules. They are in the saved world and in the messages of package wire, so
// what reads them trusts nothing.
package feats

import (
	"cmp"
	"errors"

	"github.com/TysonLabs/emberkeep/internal/record"
)

// Limits a record is checked against.
const (
	MaxWaystones = 16
	MaxBests     = 64
	// MaxTeam is the most keepers one best time names.
	MaxTeam = 4
	// MaxMS is the longest a best time may be, in milliseconds: a day.
	MaxMS = 24 * 60 * 60 * 1000
	// MaxName is the most bytes of a keeper's name, as proto.MaxNameBytes.
	MaxName = 96
)

// ErrRecord is wrapped by every error about the bytes of these records.
var ErrRecord = errors.New("feats: not a record of feats")

// Waystones are the zones whose waystones are lit, by their ids, in order
// (#633). The one at home is always lit, and is never in it. record.With
// adds one.
type Waystones []string

// Append adds the waystones: how many, then each one's id (package record).
func (w Waystones) Append(dst []byte) []byte { return record.Texts(dst, w) }

// ReadWaystones reads what Append wrote, and gives what is after it.
func ReadWaystones(b []byte) (Waystones, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrRecord}
	w := r.IDs(MaxWaystones, record.MaxID, true)
	if r.Err != nil {
		return nil, b, r.Err
	}
	return w, r.B, nil
}

// Bests are the best times against the bosses, each boss and way once, in
// the order of Compare (#635). The world keeps them, not a keeper.
type Bests []Best

// Best is the fastest a boss was beaten in one way.
type Best struct {
	Boss   string // its id
	Heroic bool
	Party  bool     // more than one keeper
	MS     int      // milliseconds, from 1
	Names  []string // of the keepers then, 1 to MaxTeam
}

// Compare orders bests by their boss, then by their way.
func Compare(a, b Best) int {
	return cmp.Or(cmp.Compare(a.Boss, b.Boss), cmp.Compare(a.way(), b.way()))
}

// way packs how the boss was beaten: bit 0 is Heroic, bit 1 is Party.
func (b Best) way() uint64 {
	v := uint64(0)
	if b.Heroic {
		v |= 1
	}
	if b.Party {
		v |= 2
	}
	return v
}

// bestsForm is the form of the record of the best times.
const bestsForm = 1

// Append adds the best times as a record: the form, how many, then each
// one's boss, way, time and names (package record).
func (l Bests) Append(dst []byte) []byte {
	dst = record.Num(dst, bestsForm, uint64(len(l)))
	for _, b := range l {
		dst = record.Texts(record.Num(record.Text(dst, b.Boss), b.way(), uint64(b.MS)), b.Names)
	}
	return dst
}

// ReadBests reads a record Append wrote, and gives what is after it.
func ReadBests(b []byte) (Bests, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrRecord}
	r.Form(bestsForm)
	var l Bests
	for i, n := uint64(0), r.Num(MaxBests); i < n && r.Err == nil; i++ {
		x := Best{Boss: r.ID(record.MaxID, false)}
		way := r.Num(3)
		x.Heroic, x.Party = way&1 != 0, way&2 != 0
		x.MS = int(r.Num(MaxMS))
		names := r.Num(MaxTeam)
		if x.MS == 0 || names == 0 {
			r.Fail("a best time has no time or no names")
		}
		for j := uint64(0); j < names && r.Err == nil; j++ {
			name := r.Text(MaxName)
			if name == "" {
				r.Fail("a best time has an empty name")
			}
			x.Names = append(x.Names, name)
		}
		if r.Err == nil && i > 0 && Compare(l[i-1], x) >= 0 {
			r.Fail("the best times of %q are out of order or there twice", x.Boss)
		}
		l = append(l, x)
	}
	if r.Err != nil {
		return nil, b, r.Err
	}
	return l, r.B, nil
}

// Arrival is how far a keeper's first minutes in the world are (#609).
type Arrival uint8

// The steps of an Arrival. New ones go at the end.
const (
	ArrivalNew  Arrival = iota // nothing yet
	ArrivalSeen                // the flyover was seen
	ArrivalDone                // all of it; the hearth is lit once any keeper is here
	Arrivals
)
