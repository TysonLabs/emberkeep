package madelook

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// made gives a look of a type whose cubes are colour's.
func made(id uint32, t progress.Type, colour func(i int) byte) Look {
	l := Look{ID: id, Name: "Sir Splash", Maker: "Maya", After: "Ben", Type: t, Sound: 5, Wobbly: true}
	for _, b := range Boxes(t) {
		p := make(Part, b.Cubes())
		for i := range p {
			p[i] = colour(i)
		}
		l.Parts = append(l.Parts, p)
	}
	return l
}

func plain(int) byte { return 1 }

// colourful is the longest a look can be: no two cubes in a row alike.
func colourful(i int) byte { return byte(1 + i%len(myblock.Palette)) }

func shelf() Shelf {
	s := Shelf{Next: 9, Marks: []string{"bloomwarden", "old_rootmother"}}
	s.Looks = []Look{made(2, progress.SwordShield, plain), made(3, progress.Bow, colourful), made(8, progress.EmberCenser, func(i int) byte { return byte(i / 700) })}
	s.Worn[progress.Bow] = 3
	return s
}

// Every built type has boxes, and the most colourful look of each fits.
func TestEveryLookFits(t *testing.T) {
	if len(myblock.Palette) >= runs {
		t.Fatal("a colour is taken for a run")
	}
	for _, f := range progress.AllBuilt() {
		if len(Boxes(f)) == 0 {
			t.Errorf("a %s has no box", f.ID())
		}
		l := made(1, f, colourful)
		b := l.Append(nil)
		if len(b) > MaxBytes {
			t.Errorf("a look of a %s is %d bytes", f.ID(), len(b))
		}
		if err := l.Check(); err != nil {
			t.Errorf("%s: %v", f.ID(), err)
		}
	}
	if Boxes(progress.NoWeapon) != nil || Boxes(progress.AllTypes) != nil {
		t.Error("no weapon has a box")
	}
}

func TestTheShelfIsReadBack(t *testing.T) {
	s := shelf()
	b := s.Append(nil)
	got, rest, err := ReadShelf(append(b, 1))
	if err != nil || !got.Equal(s) || len(rest) != 1 {
		t.Fatalf("read %v, %v", rest, err)
	}
	if l, ok := got.Look(3); !ok || l.Name != "Sir Splash" || l.Parts[0][5] != colourful(5) {
		t.Errorf("the bow's look is %+v", l.Name)
	}
	if _, ok := got.Look(0); ok {
		t.Error("no look is one")
	}
	if n := len(shelf().Looks[0].Append(nil)); n > 300 {
		t.Errorf("a plain sword is %d bytes", n)
	}
	for name, change := range map[string]func(s *Shelf){
		"worn over another type": func(s *Shelf) { s.Worn[0] = 3 },
		"worn and not there":     func(s *Shelf) { s.Worn[0] = 4 },
		"past the next":          func(s *Shelf) { s.Next = 8 },
		"an ID twice":            func(s *Shelf) { s.Looks[1].ID = 2 },
		"no name":                func(s *Shelf) { s.Looks[0].Name = "" },
		"a space at the end":     func(s *Shelf) { s.Looks[0].Name = "a " },
		"a long name":            func(s *Shelf) { s.Looks[0].Name = "aaaaaaaaaaaaaaaaaaaaaaaaa" },
		"a sound not one":        func(s *Shelf) { s.Looks[0].Sound = 6 },
		"a part less":            func(s *Shelf) { s.Looks[0].Parts = s.Looks[0].Parts[:1] },
		"a cube less":            func(s *Shelf) { s.Looks[1].Parts[0] = s.Looks[1].Parts[0][1:] },
		"no such colour":         func(s *Shelf) { s.Looks[1].Parts[0][0] = byte(len(myblock.Palette) + 1) },
		"nothing to see":         func(s *Shelf) { clear(s.Looks[1].Parts[0]) },
		"a type with no looks":   func(s *Shelf) { s.Looks[2].Type = progress.Spear },
	} {
		s := shelf()
		change(&s)
		if _, _, err := ReadShelf(s.Append(nil)); !errors.Is(err, ErrLook) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A look under a third of its box's length is refused, wherever it is.
func TestALookCanBeSeen(t *testing.T) {
	box := Boxes(progress.Bow)[0]
	for rows, ok := range map[int]bool{27: false, 28: true} {
		l := made(1, progress.Bow, func(int) byte { return 0 })
		for y := range rows {
			l.Parts[0][box.At(3, y+20, 2)] = 1
		}
		if err := l.Check(); (err == nil) != ok {
			t.Errorf("%d rows of %d: %v", rows, box[1], err)
		}
	}
}

// FuzzReadShelf: no bytes stop the reader, and what it reads is written
// and read again the same.
func FuzzReadShelf(f *testing.F) {
	f.Add(Shelf{}.Append(nil))
	s := shelf()
	s.Looks = s.Looks[:1]
	s.Worn = [progress.Types]uint32{2}
	f.Add(s.Append(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		s, _, err := ReadShelf(b)
		if err != nil {
			return
		}
		if again, rest, err := ReadShelf(s.Append(nil)); err != nil || len(rest) != 0 || !again.Equal(s) {
			t.Fatalf("not read again the same: %v", err)
		}
	})
}
