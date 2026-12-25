package quest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// The built-in files read, and so do the samples, which between them have
// every kind of step.
func TestTheFilesRead(t *testing.T) {
	if b := Built(); b.Cast == nil {
		t.Fatal("no cast")
	}
	b, errs := Load(os.DirFS("testdata"), Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	q := b.Quest("every_kind")
	if len(b.Quests) != 2 || q == nil || b.Quests[0] != q || b.Quest("nothing") != nil {
		t.Fatalf("the quests are %v", b.Quests)
	}
	var kinds []string
	for i, s := range q.Steps {
		kinds = append(kinds, s.Kind)
		if q.Step(s.ID) != i {
			t.Errorf("step %s is at %d", s.ID, q.Step(s.ID))
		}
	}
	if !slices.Equal(kinds, Kinds) {
		t.Errorf("the sample has the kinds %v, want each once: %v", kinds, Kinds)
	}
	if p, ok := q.Prop("lantern"); !ok || p.Mark(2) != "lantern_2" || p.Spots[1].Place.Reach() != 3 || p.Spots[0].Place.Reach() != DefaultWithin {
		t.Errorf("the lantern is %+v", p)
	}
	if n := reflect.TypeFor[Step]().NumField(); n != 21+len(Kinds) {
		t.Errorf("a step has %d fields: a kind has no field of its own, or no kind", n)
	}
}

func sample(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile("testdata/quests/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// at walks into a document: a string is a field, a number a place in a list.
func at(doc any, path ...any) any {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			doc = doc.(map[string]any)[p]
		case int:
			doc = doc.([]any)[p]
		}
	}
	return doc
}

// A bad file is refused with a message that says where the mistake is.
func TestABadQuestFileIsRefused(t *testing.T) {
	type m = map[string]any
	step := func(n int) func(m) m { return func(q m) m { return at(q, "steps", n).(m) } }
	prop := func(q m) m { return at(q, "props", 0).(m) }
	talk := func(q m) m { return at(q, "talks", 1).(m) }
	for _, c := range []struct {
		name   string
		change func(q m)
		want   string // in the message
	}{
		{"another version", func(q m) { q["$schema_version"] = 2 }, "version"},
		{"an unknown field", func(q m) { q["colour"] = "red" }, "colour"},
		{"a field left out", func(q m) { delete(q, "giver") }, "giver"},
		{"the id is not the file's", func(q m) { q["id"] = "other" }, "file's name"},
		{"an id with a capital", func(q m) { q["icon"] = "Ember" }, "icon"},
		{"no such chapter", func(q m) { q["chapter"] = "ten" }, "chapter"},
		{"a weapon that is not one", func(q m) { q["needs"] = m{"weapon": "spoon"} }, "needs.weapon"},
		{"nine words", func(q m) { step(0)(q)["objective"] = "one two three four five six seven eight nine" }, "steps[1].objective: 9 words"},
		{"no hint", func(q m) { delete(at(q, "steps", 0, "hints").(m), "show") }, "show"},
		{"an empty hint", func(q m) { at(q, "steps", 0, "hints").(m)["nudge"] = "" }, "steps[1].hints.nudge"},
		{"a long bubble", func(q m) { at(q, "talks", 0, "lines", 0).(m)["text"] = strings.Repeat("a", MaxText+1) }, "talks[1].lines[1].text"},
		{"two lines in a bubble", func(q m) { at(q, "talks", 0, "lines", 0).(m)["text"] = "a\nb" }, "one line"},
		{"one answer", func(q m) { talk(q)["choices"] = talk(q)["choices"].([]any)[:1] }, "talks[2].choices"},
		{"an answer to nowhere", func(q m) { at(talk(q), "choices", 0).(m)["then"] = "none" }, `no talk "none"`},
		{"an answer twice", func(q m) { at(talk(q), "choices", 0).(m)["id"] = "nap" }, "twice"},
		{"no such kind", func(q m) { step(0)(q)["kind"] = "dance" }, `"dance"`},
		{"a kind without its data", func(q m) { delete(step(1)(q), "go") }, `needs its "go"`},
		{"another kind's data", func(q m) { step(0)(q)["go"] = step(1)(q)["go"] }, `a talk step has a "go"`},
		{"a step twice", func(q m) { step(1)(q)["id"] = "s_talk" }, "steps[2]"},
		{"no steps", func(q m) { q["steps"] = []any{} }, "steps"},
		{"a talk that is not there", func(q m) { step(0)(q)["before"] = "none" }, "steps[1].before"},
		{"a prop that is not there", func(q m) { at(step(2)(q), "find").(m)["prop"] = "none" }, `no prop "none"`},
		{"more than there are", func(q m) { at(step(2)(q), "find").(m)["count"] = 4 }, "steps[3].find.count"},
		{"a spot past the last", func(q m) { at(step(5)(q), "order").(m)["spots"] = []any{1, 4} }, "steps[6].order.spots[2]"},
		{"a spot twice", func(q m) { at(step(5)(q), "order").(m)["spots"] = []any{1, 1} }, "twice"},
		{"one pair", func(q m) { x := at(step(6)(q), "match").(m); x["pairs"] = x["pairs"].([]any)[:1] }, "steps[7].match.pairs"},
		{"no foes", func(q m) { at(step(7)(q), "defeat").(m)["foes"] = []any{} }, "steps[8].defeat.foes"},
		{"a weapon and a keepsake", func(q m) { at(step(11)(q), "wear_or_hold").(m)["keepsake"] = "hat" }, "one of them"},
		{"blocks of nothing", func(q m) { delete(at(step(12)(q), "build", "checks", 1).(m), "of") }, "steps[13].build.checks[2].of"},
		{"a choice with no answers", func(q m) { at(step(13)(q), "choose").(m)["talk"] = "hello" }, "no choices"},
		{"a place in two ways", func(q m) { at(prop(q), "spots", 1, "place").(m)["id"] = "herb_nook" }, "props[1].spots[2].place"},
		{"a place nowhere", func(q m) { at(prop(q), "spots", 1).(m)["place"] = m{} }, "props[1].spots[2].place.in"},
		{"near someone and in", func(q m) { at(prop(q), "spots", 1, "place").(m)["near"] = "pip" }, "near someone"},
		{"a place of two numbers", func(q m) { at(prop(q), "spots", 1, "place").(m)["at"] = []any{1, 2} }, "at"},
		{"a prop named like its things", func(q m) { prop(q)["id"] = "lantern_2" }, "ends in a number"},
		{"a prop that dances", func(q m) { at(prop(q), "spots", 0).(m)["does"] = "dances" }, "does"},
		{"no Memory", func(q m) { q["memories"] = []any{} }, "memories"},
		{"XP under none", func(q m) { at(q, "rewards").(m)["xp"] = -1 }, "rewards.xp"},
	} {
		q := sample(t, "every_kind")
		c.change(q)
		b, err := json.Marshal(q)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Read("quests/every_kind.json", b)
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "quests/every_kind.json") {
			t.Errorf("%s: %v, want it to say %q", c.name, err, c.want)
		}
	}
}

// The cast's own mistakes are refused.
func TestABadCastIsRefused(t *testing.T) {
	type m = map[string]any
	for name, change := range map[string]func(c m){
		"twice":           func(c m) { at(c, "cast", 1).(m)["id"] = "pip" },
		"the keeper":      func(c m) { at(c, "cast", 1).(m)["id"] = You },
		"a seat taken":    func(c m) { at(c, "cast", 2).(m)["seat"] = 1 },
		"near themself":   func(c m) { at(c, "cast", 0).(m)["place"] = m{"near": "pip"} },
		"no name":         func(c m) { at(c, "cast", 0).(m)["name"] = "" },
		"nobody":          func(c m) { c["cast"] = []any{} },
		"a voice with /":  func(c m) { at(c, "cast", 0).(m)["voice"] = "a/b" },
		"a field unknown": func(c m) { at(c, "cast", 0).(m)["age"] = 300 },
	} {
		c := sample(t, "cast")
		change(c)
		b, _ := json.Marshal(c)
		if _, err := ReadCast("cast.json", b); err == nil {
			t.Errorf("%s: it is read", name)
		}
	}
}

// Load checks the files against each other, and gives every fault.
func TestTheFilesAreCheckedAgainstEachOther(t *testing.T) {
	load := func(change func(files map[string]map[string]any)) string {
		docs := map[string]map[string]any{"cast": sample(t, "cast"), "late_book": sample(t, "late_book"), "every_kind": sample(t, "every_kind")}
		change(docs)
		files := fstest.MapFS{}
		for name, d := range docs {
			b, _ := json.Marshal(d)
			files["quests/"+name+".json"] = &fstest.MapFile{Data: b}
		}
		_, errs := Load(fs.FS(files), Dir)
		return fmt.Sprint(errs)
	}
	if got := load(func(map[string]map[string]any) {}); got != "[]" {
		t.Fatalf("as they are: %s", got)
	}
	for name, c := range map[string]struct {
		change func(d map[string]map[string]any)
		want   string
	}{
		"no cast":        {func(d map[string]map[string]any) { delete(d, "cast") }, "no cast.json"},
		"nobody we know": {func(d map[string]map[string]any) { d["late_book"]["giver"] = "baker" }, `"baker" is not in the cast`},
		"near nobody": {func(d map[string]map[string]any) {
			at(d["late_book"], "steps", 1, "carry", "to").(map[string]any)["near"] = "baker"
		}, `"baker" is not in the cast`},
		"a quest not here": {func(d map[string]map[string]any) { delete(d, "late_book") }, `no quest "late_book"`},
		"a circle": {func(d map[string]map[string]any) {
			d["late_book"]["needs"] = map[string]any{"quests": []any{"every_kind"}}
		}, "never be taken"},
		"a Memory twice":         {func(d map[string]map[string]any) { at(d["late_book"], "memories", 0).(map[string]any)["id"] = "warm" }, "gives \"warm\" too"},
		"one place in a chapter": {func(d map[string]map[string]any) { d["late_book"]["chapter"] = "lessons" }, "order"},
	} {
		if got := load(c.change); !strings.Contains(got, c.want) {
			t.Errorf("%s: %s, want %q", name, got, c.want)
		}
	}
	two := load(func(d map[string]map[string]any) { d["late_book"]["name"], d["every_kind"]["name"] = "", "" })
	if !strings.Contains(two, "late_book") || !strings.Contains(two, "every_kind") {
		t.Errorf("two faults: %s", two)
	}
}

func journal() Journal {
	j := Journal{Following: "every_kind", KnowsAll: true}
	j = j.With(Entry{ID: "late_book", Done: true, Choices: []string{"which"}})
	j = j.With(Entry{ID: "every_kind", Step: "s_find", Count: 2, Marks: []string{"lantern_3", "lantern_1"}})
	j, _ = j.Remember("warm")
	j, _ = j.Remember("the_fine")
	j, _ = j.Open("reading_lamp")
	j, _ = j.Meet("pip")
	return j
}

// A journal changes only into a new one, and is written and read the same.
func TestTheJournal(t *testing.T) {
	j := journal()
	if !j.Done("late_book") || j.Done("every_kind") || j.Done("other") || !slices.Equal(j.Memories, []string{"the_fine", "warm"}) {
		t.Errorf("the journal is %+v", j)
	}
	was := j.With(Entry{ID: "every_kind", Done: true})
	if e, _ := j.Quest("every_kind"); e.Done || !was.Done("every_kind") || was.Equal(j) {
		t.Error("With changed the journal it was given")
	}
	if _, ok := j.Remember("warm"); ok {
		t.Error("a Memory is found twice")
	}
	b := j.Append(nil)
	got, rest, err := ReadJournal(append(b, 7, 8))
	if err != nil || !got.Equal(j) || !slices.Equal(rest, []byte{7, 8}) {
		t.Fatalf("read %+v, %v, %v", got, rest, err)
	}
	for n := range b {
		if _, _, err := ReadJournal(b[:n]); err == nil {
			t.Errorf("cut at %d it is read", n)
		}
	}
	for name, bad := range map[string]Journal{
		"done and on a step": {Quests: []Entry{{ID: "a", Done: true, Step: "b"}}},
		"on no step":         {Quests: []Entry{{ID: "a"}}},
		"a quest twice":      {Quests: []Entry{{ID: "a", Done: true}, {ID: "a", Done: true}}},
		"a mark twice":       {Quests: []Entry{{ID: "a", Step: "b", Marks: []string{"c", "c"}}}},
		"out of order":       {Memories: []string{"b", "a"}},
		"not an id":          {Opens: []string{"../x"}},
		"too long":           {Following: strings.Repeat("a", MaxID+1)},
		"too many":           {Met: make([]string, MaxMet+1)},
	} {
		if _, _, err := ReadJournal(bad.Append(nil)); err == nil {
			t.Errorf("%s: it is read", name)
		}
	}
	if _, _, err := ReadJournal(append([]byte{journalForm + 1}, b[1:]...)); err == nil {
		t.Error("a later form is read")
	}
}

// FuzzReadJournal: no bytes stop the reader, and what it reads is written
// and read again the same.
func FuzzReadJournal(f *testing.F) {
	f.Add(Journal{}.Append(nil))
	f.Add(journal().Append(nil))
	f.Fuzz(func(t *testing.T, b []byte) {
		j, _, err := ReadJournal(b)
		if err != nil {
			return
		}
		if again, rest, err := ReadJournal(j.Append(nil)); err != nil || len(rest) != 0 || !again.Equal(j) {
			t.Fatalf("%+v was read again as %+v, %v", j, again, err)
		}
	})
}

// FuzzRead: no file stops the reader.
func FuzzRead(f *testing.F) {
	for _, n := range []string{"late_book", "every_kind", "cast"} {
		b, err := os.ReadFile("testdata/quests/" + n + ".json")
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if q, err := Read("late_book.json", b); err == nil {
			q.speakers()
		}
		ReadCast("cast.json", b)
	})
}
