package codex

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/record"
)

// Every entry of the game can be kept.
func TestEveryEntryCanBeKnown(t *testing.T) {
	b, errs := Load(data.Codex, "codex")
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(b.byID) > MaxKnown {
		t.Errorf("%d entries, and a record holds %d", len(b.byID), MaxKnown)
	}
	for id := range b.byID {
		if !record.IDOK(id) {
			t.Errorf("%q cannot be kept", id)
		}
	}
}

func TestWhatIsKnown(t *testing.T) {
	k, _ := Known{}.Find("sword")
	k, _ = k.Glimpse("golden_arrow")
	k, _ = k.Glimpse("puddle_jump")
	k, _ = k.Tried("sprout_hop", 2)
	if _, ok := k.Tried("sprout_hop", 1); ok {
		t.Error("a worse try is kept")
	}
	if _, ok := k.Glimpse("sword"); ok {
		t.Error("a found entry is half seen")
	}
	was := k
	k, ok := k.Find("golden_arrow")
	if _, again := k.Find("golden_arrow"); !ok || again || !k.Has("golden_arrow") || was.Has("golden_arrow") || !slices.Equal(k.Half, []string{"puddle_jump"}) {
		t.Errorf("found: %+v, before %+v", k, was)
	}
	if n, _ := k.Find("sprout_hop"); len(n.Tries) != 0 || len(k.Tries) != 1 {
		t.Error("a learned Echo keeps its tries")
	}
	got, rest, err := ReadKnown(append(k.Append(nil), 9))
	if err != nil || !got.Equal(k) || len(rest) != 1 {
		t.Errorf("read %+v, %v, %v", got, rest, err)
	}
	f, _ := Firsts{}.With("sprout_hop", "Ann")
	f, _ = f.With("golden_arrow", "Ben")
	if g, ok := f.With("sprout_hop", "Ben"); ok || !slices.Equal(g, f) {
		t.Error("a first is taken away")
	}
	if g, _, err := ReadFirsts(f.Append(nil)); err != nil || !slices.Equal(g, f) {
		t.Errorf("read %+v, %v", g, err)
	}
	for name, bad := range map[string]Known{
		"no leaves":  {Tries: []Try{{"a", 0}}},
		"too many":   {Tries: []Try{{"a", 4}}},
		"twice":      {Found: []string{"a", "a"}},
		"not an id":  {Half: []string{"A b"}},
		"tried back": {Tries: []Try{{"b", 1}, {"a", 1}}},
	} {
		if _, _, err := ReadKnown(bad.Append(nil)); err == nil {
			t.Errorf("%s: it is read", name)
		}
	}
	if _, _, err := ReadFirsts(Firsts{{"a", "x\ny"}}.Append(nil)); err == nil {
		t.Error("a name of two lines is read")
	}
}

// FuzzReadKnown: no bytes stop the readers, and what they read is written
// and read again the same.
func FuzzReadKnown(f *testing.F) {
	k, _ := Known{Half: []string{"b"}}.Tried("c", 2)
	f.Add(k.Append(nil))
	f.Add(Firsts{{"a", "Ann"}}.Append(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		if k, _, err := ReadKnown(b); err == nil {
			if again, _, err := ReadKnown(k.Append(nil)); err != nil || !again.Equal(k) {
				t.Fatalf("%+v was read again as %+v, %v", k, again, err)
			}
		}
		if x, _, err := ReadFirsts(b); err == nil {
			if again, _, err := ReadFirsts(x.Append(nil)); err != nil || !slices.Equal(again, x) {
				t.Fatalf("%+v was read again as %+v, %v", x, again, err)
			}
		}
	})
}
