// Package record is the parts the smaller saved records share: numbers and
// ids written one after another, and a reader that trusts nothing. A record
// is a part of the saved world and of the messages of package wire, with a
// form number of its own as its first number.
//
// Numbers are unsigned varints. An id is its length and its bytes, and a
// list how many and then each.
package record

import (
	"encoding/binary"
	"fmt"
	"slices"
	"unicode/utf8"
)

// MaxID is the most bytes of an id.
const MaxID = 40

// IDOK says whether id is one: 1 to MaxID of a to z, 0 to 9 and _, starting
// with a letter.
func IDOK(id string) bool { return Fits(id, MaxID) }

// Fits is IDOK with another most length.
func Fits(id string, most int) bool {
	if len(id) == 0 || len(id) > most || id[0] < 'a' || id[0] > 'z' {
		return false
	}
	for _, c := range []byte(id) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// Num adds numbers.
func Num(dst []byte, vs ...uint64) []byte {
	for _, v := range vs {
		dst = binary.AppendUvarint(dst, v)
	}
	return dst
}

// Flag adds 1 for true and 0 for false.
func Flag(dst []byte, b bool) []byte {
	if b {
		return append(dst, 1)
	}
	return append(dst, 0)
}

// Text adds an id or a text; "" is one byte.
func Text(dst []byte, s string) []byte { return append(Num(dst, uint64(len(s))), s...) }

// Texts adds a list.
func Texts(dst []byte, l []string) []byte {
	dst = Num(dst, uint64(len(l)))
	for _, s := range l {
		dst = Text(dst, s)
	}
	return dst
}

// Reader reads what the functions here wrote, and keeps the first fault.
// After a fault every read gives nothing.
type Reader struct {
	B   []byte // what is left
	Err error
	// Kind is the error every fault wraps.
	Kind error
}

// Fail keeps a fault, if there is none yet.
func (r *Reader) Fail(format string, a ...any) {
	if r.Err == nil {
		r.Err = fmt.Errorf("%w: "+format, append([]any{r.Kind}, a...)...)
	}
}

// Num reads a number of at most most.
func (r *Reader) Num(most uint64) uint64 {
	if r.Err != nil {
		return 0
	}
	n, k := binary.Uvarint(r.B)
	if k <= 0 || n > most {
		r.Fail("a number is missing or over %d", most)
		return 0
	}
	r.B = r.B[k:]
	return n
}

// Flag reads a 0 or a 1.
func (r *Reader) Flag() bool { return r.Num(1) == 1 }

// Form reads a record's form number, and refuses one over newest, or 0.
func (r *Reader) Form(newest uint64) uint64 {
	form := r.Num(1 << 32)
	if r.Err == nil && (form == 0 || form > newest) {
		r.Fail("it is form %d, and this reads up to form %d", form, newest)
	}
	return form
}

// Bytes reads n bytes. They are not a copy.
func (r *Reader) Bytes(n int) []byte {
	if r.Err != nil {
		return nil
	}
	if len(r.B) < n {
		r.Fail("it is cut short")
		return nil
	}
	b := r.B[:n:n]
	r.B = r.B[n:]
	return b
}

// ID reads an id of at most most bytes. "" is one only when none is true.
func (r *Reader) ID(most int, none bool) string {
	id := string(r.Bytes(int(r.Num(uint64(most)))))
	if r.Err != nil || id == "" && none {
		return ""
	}
	if !Fits(id, most) {
		r.Fail("%q is not an id", id)
		return ""
	}
	return id
}

// Text reads a text of at most most bytes, one line of it; "" is one.
func (r *Reader) Text(most int) string {
	s := string(r.Bytes(int(r.Num(uint64(most)))))
	if !utf8.ValidString(s) {
		r.Fail("a text is not UTF-8")
		return ""
	}
	for _, c := range s {
		if c < ' ' || c == 0x7F {
			r.Fail("a text is not one line")
			return ""
		}
	}
	return s
}

// IDs reads a list of at most most ids of at most long bytes, each once,
// and in order when sorted.
func (r *Reader) IDs(most uint64, long int, sorted bool) []string {
	var l []string
	for i, n := uint64(0), r.Num(most); i < n && r.Err == nil; i++ {
		id := r.ID(long, false)
		if r.Err == nil && (sorted && i > 0 && l[i-1] >= id || !sorted && slices.Contains(l, id)) {
			r.Fail("%q is out of order or there twice", id)
		}
		l = append(l, id)
	}
	return l
}

// With gives a sorted list with an id in it, and whether it is new. The
// list given is not changed.
func With(l []string, id string) ([]string, bool) {
	i, ok := slices.BinarySearch(l, id)
	if ok {
		return l, false
	}
	return slices.Insert(slices.Clone(l), i, id), true
}
