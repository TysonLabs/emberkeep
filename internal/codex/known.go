package codex

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/record"
)

// Known is what a keeper has found of the Codex, as the server keeps it in
// the saved world (#483). The mixes (#484) and Echoes (#486) are entries as
// any other: a found one is known. Ids are entries' ids, in order, each
// once. A Known is never changed in place, so it can be shared.
type Known struct {
	Found []string
	// Half are the skills seen that go into a mix, by hints.SkillID: a mix
	// that is not found yet shows the half that is seen in its colours. One
	// skill can be half of many mixes. (Until #483 was built, this was to be
	// the entries seen in part.)
	Half []string
	// Tries are the best tries at the Echoes not learned yet.
	Tries []Try
}

// Try is the most leaves a keeper lit in one fight for an Echo (#486).
type Try struct {
	ID     string
	Leaves int // 1 to EchoLeaves
}

// EchoLeaves is how many leaves teach an Echo.
const EchoLeaves = 3

// Firsts are who in this world found each mix and Echo first, by the
// entries' ids, in order. The world keeps it, not a keeper.
type Firsts []First

// First is who found an entry first: the keeper's name then.
type First struct{ ID, Who string }

// Limits a record is checked against.
const (
	MaxKnown  = 1024
	maxTries  = 64
	MaxFirsts = 256
	maxWho    = 64 // bytes of a keeper's name
)

// Has says whether an entry is found.
func (k Known) Has(id string) bool { _, ok := slices.BinarySearch(k.Found, id); return ok }

// Find gives what is known with an entry found, and whether it is new. A
// found entry is no longer half seen, and its tries are forgotten.
func (k Known) Find(id string) (Known, bool) {
	l, ok := record.With(k.Found, id)
	if !ok {
		return k, false
	}
	k.Found = l
	k.Half = slices.DeleteFunc(slices.Clone(k.Half), func(h string) bool { return h == id })
	k.Tries = slices.DeleteFunc(slices.Clone(k.Tries), func(t Try) bool { return t.ID == id })
	return k, true
}

// Glimpse gives what is known with a skill seen, and whether it is new.
func (k Known) Glimpse(id string) (Known, bool) {
	if k.Has(id) {
		return k, false
	}
	l, ok := record.With(k.Half, id)
	k.Half = l
	return k, ok
}

// Tried gives what is known with a try at an Echo, and whether it is the
// best yet.
func (k Known) Tried(id string, leaves int) (Known, bool) {
	leaves = min(leaves, EchoLeaves)
	i, ok := slices.BinarySearchFunc(k.Tries, id, func(t Try, id string) int { return strings.Compare(t.ID, id) })
	if leaves < 1 || k.Has(id) || ok && k.Tries[i].Leaves >= leaves {
		return k, false
	}
	k.Tries = slices.Clone(k.Tries)
	if !ok {
		k.Tries = slices.Insert(k.Tries, i, Try{ID: id})
	}
	k.Tries[i].Leaves = leaves
	return k, true
}

// Equal says whether two hold the same.
func (k Known) Equal(o Known) bool {
	return slices.Equal(k.Found, o.Found) && slices.Equal(k.Half, o.Half) && slices.Equal(k.Tries, o.Tries)
}

// With gives the firsts with an entry found by who, unless somebody found
// it before, and whether it was the first. A name too long for the record
// is cut: a record that does not read would stop the world from loading.
func (f Firsts) With(id, who string) (Firsts, bool) {
	i, ok := slices.BinarySearchFunc(f, id, func(x First, id string) int { return strings.Compare(x.ID, id) })
	if ok {
		return f, false
	}
	for len(who) > maxWho {
		_, n := utf8.DecodeLastRuneInString(who)
		who = who[:len(who)-n]
	}
	return slices.Insert(slices.Clone(f), i, First{id, who}), true
}

// The forms of the records.
const (
	knownForm  = 1
	firstsForm = 1
)

// ErrKnown is wrapped by every error about the bytes of these records.
var ErrKnown = errors.New("codex: not a record of what is known")

// Append adds what is known as a record: the form, the found, the half
// seen, then how many tries and each one's id and leaves (package record).
func (k Known) Append(dst []byte) []byte {
	dst = record.Texts(record.Texts(record.Num(dst, knownForm), k.Found), k.Half)
	dst = record.Num(dst, uint64(len(k.Tries)))
	for _, t := range k.Tries {
		dst = record.Num(record.Text(dst, t.ID), uint64(t.Leaves))
	}
	return dst
}

// ReadKnown reads a record Append wrote, and gives what is after it. An
// entry this game does not have is kept: it is there again when its file is.
func ReadKnown(b []byte) (Known, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrKnown}
	r.Form(knownForm)
	k := Known{Found: r.IDs(MaxKnown, record.MaxID, true), Half: r.IDs(MaxKnown, record.MaxID, true)}
	for i, n := uint64(0), r.Num(maxTries); i < n && r.Err == nil; i++ {
		t := Try{ID: r.ID(record.MaxID, false), Leaves: int(r.Num(EchoLeaves))}
		if r.Err == nil && (t.Leaves == 0 || i > 0 && k.Tries[i-1].ID >= t.ID) {
			r.Fail("the try at %q is out of order or empty", t.ID)
		}
		k.Tries = append(k.Tries, t)
	}
	if r.Err != nil {
		return Known{}, b, r.Err
	}
	return k, r.B, nil
}

// Append adds the firsts as a record: the form, how many, and each one's id
// and name.
func (f Firsts) Append(dst []byte) []byte {
	dst = record.Num(dst, firstsForm, uint64(len(f)))
	for _, x := range f {
		dst = record.Text(record.Text(dst, x.ID), x.Who)
	}
	return dst
}

// ReadFirsts reads a record Append wrote, and gives what is after it.
func ReadFirsts(b []byte) (Firsts, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrKnown}
	r.Form(firstsForm)
	var f Firsts
	for i, n := uint64(0), r.Num(MaxFirsts); i < n && r.Err == nil; i++ {
		x := First{r.ID(record.MaxID, false), r.Text(maxWho)}
		if r.Err == nil && i > 0 && f[i-1].ID >= x.ID {
			r.Fail("%q is out of order or there twice", x.ID)
		}
		f = append(f, x)
	}
	if r.Err != nil {
		return nil, b, r.Err
	}
	return f, r.B, nil
}
