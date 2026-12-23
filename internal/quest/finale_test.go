package quest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/fitting"
)

// finale are quests 18 to 25 (#472, #473), in the order they are told.
var finale = []string{"playhouse_please", "window_box_wars", "large_chair",
	"who_took_blankets", "careful_scratches", "the_lullaby", "the_warm_thing", "seat_at_the_table"}

// withFinale loads the game's quests with the finale's. Until quests 1 to 17
// are in the game too, the finale waits in testdata/finale: its files only
// have to move to data/quests, and this test goes on as it is. A quest it needs that is not there yet has a
// stand-in, and so has the Polite Weed in the cast.
func withFinale(t *testing.T) *Book {
	t.Helper()
	files := fstest.MapFS{}
	for _, dir := range []string{"../../data/quests", "testdata/finale"} {
		names, err := filepath.Glob(dir + "/*.json")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range names {
			b, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			files["quests/"+filepath.Base(name)] = &fstest.MapFile{Data: b}
		}
	}
	put := func(id string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		files["quests/"+id+".json"] = &fstest.MapFile{Data: b}
	}
	cast, err := ReadCast(CastFile, files["quests/"+CastFile].Data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cast.Member("polite_weed"); !ok {
		cast.Members = append(cast.Members, Member{ID: "polite_weed", Name: "The Polite Weed", Line: "A stand-in.", Model: "polite_weed"})
		put("cast", cast)
	}
	n := 0
	for _, id := range finale {
		f := files["quests/"+id+".json"]
		if f == nil {
			t.Fatalf("there is no %s.json", id)
		}
		q, err := Read(id+".json", f.Data)
		if err != nil {
			t.Fatal(err)
		}
		for _, need := range q.Needs.Quests {
			if files["quests/"+need+".json"] != nil {
				continue
			}
			n++
			s := sample(t, "late_book")
			s["id"], s["chapter"], s["order"] = need, "odd_jobs", 80+n
			s["memories"].([]any)[0].(map[string]any)["id"] = "stand_in_" + need
			put(need, s)
		}
	}
	book, errs := Load(files, Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return book
}

func TestTheFinaleReads(t *testing.T) {
	book := withFinale(t)
	var got []string
	for _, q := range book.Quests {
		if q.Chapter == "room" || q.Chapter == "warm_thing" {
			got = append(got, q.ID)
		}
	}
	if !slices.Equal(got, finale) {
		t.Errorf("the last two chapters are %v, want %v", got, finale)
	}
}

// A talk that no step and no answer leads to is one the format has no place
// for yet, such as what is said as the first of three things is found. The
// quest's note says when it is said, so that none is forgotten.
func TestEveryTalkOfTheFinaleHasItsMoment(t *testing.T) {
	book := withFinale(t)
	for _, id := range finale {
		q, used := book.Quest(id), map[string]bool{}
		for _, s := range q.Steps {
			used[s.Before], used[s.After] = true, true
			if s.Talk != nil {
				used[s.Talk.Talk] = true
			}
			if s.Choose != nil {
				used[s.Choose.Talk] = true
			}
		}
		for _, k := range q.Talks {
			for _, c := range k.Choices {
				used[c.Then] = true
			}
		}
		words := strings.FieldsFunc(q.Note, func(r rune) bool { return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyz0123456789_", r) })
		for _, k := range q.Talks {
			if !used[k.ID] && !slices.Contains(words, k.ID) {
				t.Errorf("%s: no step has the talk %q, and the note does not say when it is said", id, k.ID)
			}
		}
	}
}

// What a build of the finale asks for by name is in the Library.
func TestTheFinaleAsksForThingsThatAreThere(t *testing.T) {
	book, pieces := withFinale(t), map[string]bool{}
	library, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range library.All() {
		pieces[k.Piece] = true
	}
	asked := 0
	for _, id := range finale {
		for i, s := range book.Quest(id).Steps {
			if s.Build == nil {
				continue
			}
			for _, c := range s.Build.Checks {
				for _, of := range c.Of {
					asked++
					if c.What == "fittings" && !pieces[of] {
						t.Errorf("%s: steps[%d]: there is no fitting %q", id, i+1, of)
					}
				}
			}
		}
	}
	if asked == 0 {
		t.Error("no build asks for anything by name")
	}
}
