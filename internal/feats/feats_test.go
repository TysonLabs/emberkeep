package feats

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/record"
)

func bests() Bests {
	return Bests{
		{Boss: "crystal_troll", MS: 61_250, Names: []string{"Ann"}},
		{Boss: "crystal_troll", Heroic: true, MS: MaxMS, Names: []string{"Ann"}},
		{Boss: "crystal_troll", Party: true, MS: 1, Names: []string{"Ann", "Ben Ben", "Åse", strings.Repeat("x", MaxName)}},
		{Boss: "swamp_bear", Heroic: true, Party: true, MS: 90_000, Names: []string{"Ann", "Ben Ben"}},
	}
}

func many(n int) (w Waystones, l Bests) {
	for i := range n {
		id := fmt.Sprintf("zone_%03d", i)
		w, l = append(w, id), append(l, Best{Boss: id, MS: 1, Names: []string{"Ann"}})
	}
	return w, l
}

func TestTheRecordsGoToBytesAndBack(t *testing.T) {
	fullWaystones, _ := many(MaxWaystones)
	for _, w := range []Waystones{nil, {"bog", "meadow"}, fullWaystones} {
		b := append(w.Append(nil), 7)
		if got, rest, err := ReadWaystones(b); err != nil || len(rest) != 1 || !reflect.DeepEqual(got, w) {
			t.Errorf("%v was read as %v, %v, %v", w, got, rest, err)
		}
	}
	_, fullBests := many(MaxBests)
	for _, l := range []Bests{nil, bests(), fullBests} {
		b := append(l.Append(nil), 7)
		if got, rest, err := ReadBests(b); err != nil || len(rest) != 1 || !reflect.DeepEqual(got, l) {
			t.Errorf("%v was read as %v, %v, %v", l, got, rest, err)
		}
	}
}

func TestARecordThatIsNotOne(t *testing.T) {
	tooManyWaystones, _ := many(MaxWaystones + 1)
	for _, w := range []Waystones{{""}, {"Bog"}, {"bog", "bog"}, {"meadow", "bog"}, {strings.Repeat("a", record.MaxID+1)}, tooManyWaystones} {
		if got, _, err := ReadWaystones(w.Append(nil)); !errors.Is(err, ErrRecord) || got != nil {
			t.Errorf("%q was read as %v, %v", w, got, err)
		}
	}
	good := func(change func(*Best)) Bests {
		b := bests()[0]
		change(&b)
		return Bests{b}
	}
	_, tooMany := many(MaxBests + 1)
	for name, l := range map[string]Bests{
		"no boss":        good(func(b *Best) { b.Boss = "" }),
		"no time":        good(func(b *Best) { b.MS = 0 }),
		"over a day":     good(func(b *Best) { b.MS = MaxMS + 1 }),
		"no names":       good(func(b *Best) { b.Names = nil }),
		"an empty name":  good(func(b *Best) { b.Names = []string{""} }),
		"two lines":      good(func(b *Best) { b.Names = []string{"A\nB"} }),
		"a long name":    good(func(b *Best) { b.Names = []string{strings.Repeat("x", MaxName+1)} }),
		"five names":     good(func(b *Best) { b.Names = make([]string, MaxTeam+1) }),
		"there twice":    {bests()[0], bests()[0]},
		"out of order":   {bests()[1], bests()[0]},
		"too many bests": tooMany,
	} {
		if got, _, err := ReadBests(l.Append(nil)); !errors.Is(err, ErrRecord) || got != nil {
			t.Errorf("%s was read as %v, %v", name, got, err)
		}
	}
	if _, _, err := ReadBests([]byte{bestsForm + 1, 0}); !errors.Is(err, ErrRecord) {
		t.Errorf("a later form: %v", err)
	}
	if _, _, err := ReadBests([]byte{bestsForm, 1, 1, 'a', 4, 1, 1, 1, 'A'}); !errors.Is(err, ErrRecord) {
		t.Errorf("a way that is not one: %v", err)
	}
	whole := bests().Append(nil)
	for n := range whole {
		if _, _, err := ReadBests(whole[:n]); !errors.Is(err, ErrRecord) {
			t.Fatalf("the first %d of %d bytes were read: %v", n, len(whole), err)
		}
	}
}
