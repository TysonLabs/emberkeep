// Package madelook is the looks keepers make for their weapons (#487,
// "Made by you"): the cubes of a weapon inside a fixed box, a name and its
// maker, and a keeper's Shelf of them, the record the server keeps in the
// saved world. A look changes nothing but the picture: reach, harm and
// speed are the item's.
//
// The rules of making, giving and hiding are #487's. This is the form of
// what it saves and sends. It does not use the graphics library.
package madelook

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/record"
)

// Box is the room a part of a look is made in, in cubes of 1/32 block: x
// across the hand, y along the weapon away from it, z its thickness.
type Box [3]int

// boxes are the parts of each type's look; a type with none has no looks. A
// later weapon adds its own from a file named after it (boxesOf, #469).
var boxes = [progress.AllTypes][]Box{
	progress.SwordShield: {{26, 40, 12}, {28, 28, 8}}, // the blade, and the shield
	progress.Bow:         {{14, 84, 6}},
	progress.FireStaff:   {{20, 28, 20}}, // the head
	progress.EmberCenser: {{18, 20, 18}}, // the pot
}

// boxesOf gives a later weapon the parts of its look, from its own file
// internal/madelook/<id>.go:
//
//	var _ = boxesOf(progress.GreatAxe, Box{30, 40, 12})
func boxesOf(t progress.Type, parts ...Box) bool {
	if boxes[t] != nil || len(parts) == 0 {
		panic("the boxes of " + t.ID() + " are given once")
	}
	boxes[t] = parts
	return true
}

// Boxes gives the box of each part of a type's look, none when it has no
// looks.
func Boxes(t progress.Type) []Box {
	if t < 0 || t >= progress.AllTypes {
		return nil
	}
	return boxes[t]
}

// Cubes gives how many cubes fill the box.
func (b Box) Cubes() int { return b[0] * b[1] * b[2] }

// At gives a cube's place in a Part.
func (b Box) At(x, y, z int) int { return x + b[0]*(z+b[2]*y) }

// Part is the cubes of one box, by Box.At: 0 for none, else its colour's
// place in myblock.Palette and 1 more.
type Part []byte

// Sounds are the sounds a swing may make, by a Look's Sound.
var Sounds = [...]string{"clang", "splat", "crunch", "boing", "squeak", "swish"}

// Limits.
const (
	MaxLooks = 20   // of one keeper
	MaxName  = 24   // characters of a look's name
	maxMaker = 64   // bytes of a maker's name
	maxMarks = 64   // boss marks
	MaxBytes = 20e3 // of one look's record: every look of every type fits
)

// Look is a look.
type Look struct {
	// ID is its number on the shelf of the keeper who has it, from 1.
	ID   uint32
	Name string
	// Maker is the name of the keeper who made it, set by the server, and
	// After whose look theirs started as a copy of, "" for none.
	Maker, After string
	// Gift says a friend gave it: it is used and not changed.
	Gift bool
	// Hidden says the host hid it: it is drawn as the plain weapon.
	Hidden bool
	Type   progress.Type
	Sound  int
	Wobbly bool // it wobbles after a swing
	Parts  []Part
}

// Shelf is a keeper's looks.
type Shelf struct {
	Looks []Look // in ID order
	Next  uint32 // the ID the next look gets
	// Worn is the ID of the look over the weapons of each type, 0 for none.
	Worn [progress.Types]uint32
	// Marks are the bosses beaten whose marks are on the hilt, by their ids.
	Marks []string
}

// ErrLook is wrapped by every error about a look or its bytes.
var ErrLook = errors.New("madelook: not a look")

// Look gives a look of the shelf by its ID.
func (s Shelf) Look(id uint32) (Look, bool) {
	i := slices.IndexFunc(s.Looks, func(l Look) bool { return l.ID == id })
	if i < 0 || id == 0 {
		return Look{}, false
	}
	return s.Looks[i], true
}

// Equal says whether two shelves hold the same.
func (s Shelf) Equal(o Shelf) bool { return bytes.Equal(s.Append(nil), o.Append(nil)) }

// Check says what is wrong with a look: its name, its boxes, its colours,
// or that it is so small that nobody could see it (under a third of a box's
// length). The server asks it of every look a game sends.
func (l Look) Check() error {
	_, _, err := ReadLook(l.Append(nil))
	return err
}

// seen says whether a part's cubes reach over a third of its box's length.
func seen(b Box, p Part) bool {
	row := b[0] * b[2]
	low, high := -1, -1
	for y := range b[1] {
		if len(bytes.Trim(p[y*row:(y+1)*row], "\x00")) > 0 {
			if low < 0 {
				low = y
			}
			high = y
		}
	}
	return low >= 0 && 3*(high-low+1) >= b[1]
}

// runs is the first of the bytes that say more of the cube before them
// follow: see appendPart.
const runs = 128

// appendPart adds a part's cubes in a row: a byte under runs is a cube, and
// one of runs or more is 1 to 128 more of the cube before it. So a part is
// never longer than its cubes, however many colours it has.
func appendPart(dst []byte, p Part) []byte {
	for i := 0; i < len(p); {
		n := i + 1
		for n < len(p) && p[n] == p[i] {
			n++
		}
		dst = append(dst, p[i]&(runs-1))
		for more := n - i - 1; more > 0; {
			k := min(more, 256-runs)
			dst = append(dst, byte(runs+k-1))
			more -= k
		}
		i = n
	}
	return dst
}

func readPart(r *record.Reader, b Box) Part {
	p := make(Part, 0, b.Cubes())
	for len(p) < b.Cubes() && r.Err == nil {
		c := r.Bytes(1)
		switch {
		case r.Err != nil:
		case c[0] < runs:
			if int(c[0]) > len(myblock.Palette) {
				r.Fail("colour %d is not one", c[0])
			}
			p = append(p, c[0])
		case len(p) == 0 || len(p)+int(c[0])-runs+1 > b.Cubes():
			r.Fail("its cubes do not fit the box")
		default:
			p = append(p, bytes.Repeat(p[len(p)-1:], int(c[0])-runs+1)...)
		}
	}
	return p
}

// lookForm is the form of a look's record, and shelfForm of a shelf's.
const (
	lookForm  = 1
	shelfForm = 1
)

// Append adds the look as a record (package record): the form, ID, name,
// maker, whose it was after, gift, hidden, type, sound, wobbly, and the
// cubes of each part of its type.
func (l Look) Append(dst []byte) []byte {
	dst = record.Text(record.Text(record.Text(record.Num(dst, lookForm, uint64(l.ID)), l.Name), l.Maker), l.After)
	dst = record.Num(record.Flag(record.Flag(dst, l.Gift), l.Hidden), uint64(l.Type), uint64(l.Sound))
	dst = record.Num(record.Flag(dst, l.Wobbly), uint64(len(l.Parts)))
	for _, p := range l.Parts {
		dst = appendPart(record.Num(dst, uint64(len(p))), p)
	}
	return dst
}

// ReadLook reads a record Append wrote, and gives what is after it. It
// trusts nothing: the cubes fill the type's boxes and are of the palette.
func ReadLook(b []byte) (Look, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrLook}
	l := readLook(r)
	if r.Err != nil {
		return Look{}, b, r.Err
	}
	return l, r.B, nil
}

func readLook(r *record.Reader) Look {
	r.Form(lookForm)
	l := Look{ID: uint32(r.Num(1<<32 - 1)), Name: r.Text(4 * MaxName), Maker: r.Text(maxMaker), After: r.Text(maxMaker)}
	l.Gift, l.Hidden = r.Flag(), r.Flag()
	l.Type, l.Sound = progress.Type(r.Num(uint64(progress.AllTypes-1))), int(r.Num(uint64(len(Sounds)-1)))
	l.Wobbly = r.Flag()
	if r.Err == nil && (strings.TrimSpace(l.Name) != l.Name || l.Name == "" || utf8.RuneCountInString(l.Name) > MaxName) {
		r.Fail("a name is 1 to %d characters, with no space at an end", MaxName)
	}
	in := Boxes(l.Type)
	if n := r.Num(8); r.Err == nil && (int(n) != len(in) || n == 0) {
		r.Fail("a look of a %s has %d parts, not %d", l.Type.ID(), len(in), n)
	}
	for _, b := range in {
		if n := r.Num(1 << 20); r.Err == nil && int(n) != b.Cubes() {
			r.Fail("%d cubes do not fill the box of %d", n, b.Cubes())
		}
		if r.Err != nil {
			break
		}
		p := readPart(r, b)
		if r.Err == nil && !seen(b, p) {
			r.Fail("a part is too small to see")
		}
		l.Parts = append(l.Parts, p)
	}
	return l
}

// Append adds the shelf as a record: the form, the next ID, how many looks
// and each, how many types and the look worn over each, and the marks.
func (s Shelf) Append(dst []byte) []byte {
	dst = record.Num(dst, shelfForm, uint64(s.Next), uint64(len(s.Looks)))
	for _, l := range s.Looks {
		dst = l.Append(dst)
	}
	dst = record.Num(dst, uint64(len(s.Worn)))
	for _, id := range s.Worn {
		dst = record.Num(dst, uint64(id))
	}
	return record.Texts(dst, s.Marks)
}

// ReadShelf reads a record Append wrote, and gives what is after it. One
// written when there were fewer types is read with nothing worn over the
// others.
func ReadShelf(b []byte) (Shelf, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrLook}
	r.Form(shelfForm)
	s := Shelf{Next: uint32(r.Num(1<<32 - 1))}
	for i, n := uint64(0), r.Num(MaxLooks); i < n && r.Err == nil; i++ {
		l := readLook(r)
		if r.Err == nil && (l.ID == 0 || l.ID >= s.Next || i > 0 && s.Looks[i-1].ID >= l.ID) {
			r.Fail("look %d is out of order, there twice or past the next", l.ID)
		}
		s.Looks = append(s.Looks, l)
	}
	for t, n := 0, int(r.Num(uint64(progress.Types))); t < n && r.Err == nil; t++ {
		s.Worn[t] = uint32(r.Num(1<<32 - 1))
		if l, ok := s.Look(s.Worn[t]); r.Err == nil && s.Worn[t] != 0 && (!ok || l.Type != progress.Type(t)) {
			r.Fail("look %d is worn over a %s and is not one", s.Worn[t], progress.Type(t).ID())
		}
	}
	s.Marks = r.IDs(maxMarks, record.MaxID, true)
	if r.Err != nil {
		return Shelf{}, b, r.Err
	}
	return s, r.B, nil
}
