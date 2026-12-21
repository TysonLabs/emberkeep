package dungeon

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

// Deeds are what a keeper has done in the dungeons: the solo dungeons
// they have cleared at least once, which open the end dungeon, the
// challenges they have done, and their hearth's tier. Each list is
// sorted, with no ID twice. A Deeds is never changed in place: Clear,
// Finish and Upgrade give a new one, so it can be shared with snapshots.
type Deeds struct {
	Cleared []string
	Done    []string
	// Hearth is the tier of the keeper's hearth: 0 as it starts, 1 when
	// the Spring Ember is in it (#325), which completes Season 1 for them.
	Hearth int
	// Day is the day (days since 1 January 1970, in the server's time) of
	// the keeper's last dungeon clear, and Today the dungeons cleared on
	// it: each one's first clear of a day gives extra XP (#367 part 4,
	// progress.Awards.DailyFirstClear).
	Day   int64
	Today []string
}

// MaxHearth is the highest hearth tier: Spring's. The next tier is not
// built yet.
const MaxHearth = 1

// SeasonDone says whether the keeper has completed Season 1: the Spring
// Ember is in their hearth.
func (d Deeds) SeasonDone() bool { return d.Hearth >= 1 }

// Upgrade gives the deeds with the hearth one tier up, and whether it
// could go up.
func (d Deeds) Upgrade() (Deeds, bool) {
	if d.Hearth >= MaxHearth {
		return d, false
	}
	d.Hearth++
	return d, true
}

// Limits a record is checked against.
const (
	MaxID    = 40 // the most bytes of an ID
	MaxDeeds = 64 // the most IDs in one list
)

// IDOK says whether an ID is one: 1 to MaxID bytes of a to z, 0 to 9 and _.
func IDOK(id string) bool {
	if id == "" || len(id) > MaxID {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

// HasCleared says whether a dungeon is cleared.
func (d Deeds) HasCleared(id string) bool { _, ok := slices.BinarySearch(d.Cleared, id); return ok }

// HasDone says whether a challenge is done.
func (d Deeds) HasDone(id string) bool { _, ok := slices.BinarySearch(d.Done, id); return ok }

// with gives a list with an ID in it, in order, and whether it was new.
func with(list []string, id string) ([]string, bool) {
	at, ok := slices.BinarySearch(list, id)
	if ok || !IDOK(id) || len(list) >= MaxDeeds {
		return list, false
	}
	return slices.Insert(slices.Clone(list), at, id), true
}

// Clear gives the deeds with a dungeon cleared, and whether that is new.
func (d Deeds) Clear(id string) (Deeds, bool) {
	l, ok := with(d.Cleared, id)
	d.Cleared = l
	return d, ok
}

// FirstToday gives the deeds with a dungeon cleared on a day, and whether
// it is that dungeon's first clear of the day. A new day starts the list
// again.
func (d Deeds) FirstToday(id string, day int64) (Deeds, bool) {
	if d.Day != day {
		d.Day, d.Today = day, nil
	}
	l, ok := with(d.Today, id)
	d.Today = l
	return d, ok
}

// Finish gives the deeds with a challenge done, and whether that is new.
func (d Deeds) Finish(id string) (Deeds, bool) {
	l, ok := with(d.Done, id)
	d.Done = l
	return d, ok
}

// recordForm is the form of a record Append writes. Form 2 (#325) adds
// the hearth's tier; a form 1 record is read with the hearth at 0. Form 3
// (#367 part 4) adds the day and the dungeons cleared on it; an older
// record is read with none, so its next clear of each is a first.
const recordForm = 3

// maxDay is the most a record's day may be: far past any real day.
const maxDay = 1 << 40

// Append adds the deeds as a record, for the saved world and the wire:
//
//	the form, how many cleared dungeons, each ID as its length and its
//	bytes, then the same for the challenges done, then the hearth's tier,
//	then the day and the same for the dungeons cleared on it
//
// Numbers are unsigned varints.
func (d Deeds) Append(dst []byte) []byte {
	dst = binary.AppendUvarint(dst, recordForm)
	dst = appendIDs(appendIDs(dst, d.Cleared), d.Done)
	dst = binary.AppendUvarint(dst, uint64(d.Hearth))
	return appendIDs(binary.AppendUvarint(dst, uint64(max(0, d.Day))), d.Today)
}

// appendIDs adds a list of IDs: how many, then each as its length and its
// bytes.
func appendIDs(dst []byte, list []string) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(list)))
	for _, id := range list {
		dst = binary.AppendUvarint(dst, uint64(len(id)))
		dst = append(dst, id...)
	}
	return dst
}

// ErrRecord is wrapped by every error about a record's bytes.
var ErrRecord = errors.New("dungeon: not a deeds record")

// ReadDeeds reads a record that Append wrote, and gives what is after it.
// It trusts nothing in it: a list too long, an ID that is not one, IDs out
// of order or twice, and a short record are refused.
func ReadDeeds(b []byte) (Deeds, []byte, error) {
	var d Deeds
	num := func(most uint64) (uint64, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 || v > most {
			return 0, false
		}
		b = b[n:]
		return v, true
	}
	form, ok := num(1 << 20)
	if !ok || form < 1 || form > recordForm {
		return d, b, fmt.Errorf("%w: the form is missing or not 1 to %d", ErrRecord, recordForm)
	}
	ids := func() ([]string, error) {
		n, ok := num(MaxDeeds)
		if !ok {
			return nil, fmt.Errorf("%w: a list is missing or too long", ErrRecord)
		}
		var l []string
		for range n {
			size, ok := num(MaxID)
			if !ok || uint64(len(b)) < size {
				return nil, fmt.Errorf("%w: an ID is missing or too long", ErrRecord)
			}
			id := string(b[:size])
			b = b[size:]
			if !IDOK(id) || len(l) > 0 && l[len(l)-1] >= id {
				return nil, fmt.Errorf("%w: %q is not an ID, or is out of order", ErrRecord, id)
			}
			l = append(l, id)
		}
		return l, nil
	}
	var err error
	if d.Cleared, err = ids(); err != nil {
		return Deeds{}, b, err
	}
	if d.Done, err = ids(); err != nil {
		return Deeds{}, b, err
	}
	if form >= 2 {
		h, ok := num(MaxHearth)
		if !ok {
			return d, b, fmt.Errorf("%w: the hearth is missing or above %d", ErrRecord, MaxHearth)
		}
		d.Hearth = int(h)
	}
	if form >= 3 {
		day, ok := num(maxDay)
		if !ok {
			return d, b, fmt.Errorf("%w: the day is missing or too big", ErrRecord)
		}
		d.Day = int64(day)
		if d.Today, err = ids(); err != nil {
			return Deeds{}, b, err
		}
	}
	return d, b, nil
}
