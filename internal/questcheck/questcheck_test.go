package questcheck

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questcheck/ground"
)

var theGround = sync.OnceValues(ground.New)

func walked(t *testing.T) Ground {
	t.Helper()
	g, err := theGround()
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func game(t *testing.T) Known {
	t.Helper()
	k, err := Game()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// Every quest of the game passes the whole check: this is what stops a
// broken quest in a pull request.
func TestTheGamesQuests(t *testing.T) {
	k := game(t)
	k.Ground = walked(t)
	for _, f := range Check(quest.Built(), k) {
		if f.Advice {
			t.Log("look at:", f)
		} else {
			t.Error(f)
		}
	}
}

// The writer's guide's example has nothing wrong and nothing to look at,
// and the guide shows the file as it is.
func TestTheGuidesExample(t *testing.T) {
	b, errs := quest.Load(os.DirFS("testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	k := game(t)
	k.Ground = walked(t)
	for _, f := range Check(b, k) {
		t.Error(f)
	}
	file, err := os.ReadFile("testdata/quests/big_spoon.json")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("../../docs/quests.md")
	if err != nil {
		t.Fatal(err)
	}
	unix := func(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }
	if !strings.Contains(unix(guide), "```json\n"+unix(file)+"```\n") {
		t.Error("docs/quests.md does not show testdata/quests/big_spoon.json as it is")
	}
}

type m = map[string]any

func at(doc any, path ...any) any {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			doc = doc.(m)[p]
		case int:
			doc = doc.([]any)[p]
		}
	}
	return doc
}

// changed gives the example's book with a change to its quest and cast.
func changed(t *testing.T, change func(q, cast m)) *quest.Book {
	t.Helper()
	files := fstest.MapFS{}
	docs := map[string]m{}
	for _, name := range []string{"big_spoon", "cast"} {
		b, err := os.ReadFile("testdata/quests/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		d := m{}
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatal(err)
		}
		docs[name] = d
	}
	change(docs["big_spoon"], docs["cast"])
	put := func(name string, d m) {
		b, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		files["quests/"+name+".json"] = &fstest.MapFile{Data: b}
	}
	if two, ok := docs["big_spoon"]["second"]; ok {
		delete(docs["big_spoon"], "second")
		put(two.(m)["id"].(string), two.(m))
	}
	put("big_spoon", docs["big_spoon"])
	put("cast", docs["cast"])
	b, errs := quest.Load(files, quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return b
}

// second gives a copy of the quest with other ids, to stand beside it.
func second(t *testing.T, q m) m {
	t.Helper()
	b, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	c := m{}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	c["id"], c["order"] = "other", 2
	at(c, "memories", 0).(m)["id"] = "other_memory"
	c["rewards"] = m{"xp": 1}
	return c
}

// Each kind of fault is found, at its field, and each piece of advice.
func TestWhatIsFound(t *testing.T) {
	step := func(q m, n int) m { return at(q, "steps", n).(m) }
	as := func(q m, n int, kind string, data m) {
		s := step(q, n)
		delete(s, s["kind"].(string))
		s["kind"], s[kind] = kind, data
	}
	foes := []any{m{"kind": "sproutling", "count": 2}}
	garden := m{"in": "keep", "at": []any{-120, 0, 84}}
	type wrong struct {
		name   string
		change func(q, cast m)
		at     string
		want   string
		advice bool
	}
	all := []wrong{
		{"no seat", func(q, _ m) { at(q, "rewards").(m)["seats"] = []any{"pip"} }, "rewards.seats[1]", "no seat", false},
		{"a level nobody has", func(q, _ m) { q["needs"] = m{"level": 11} }, "needs.level", "highest", false},
		{"a weapon no quest gives", func(q, _ m) { q["needs"] = m{"weapon": "spear"} }, "needs.weapon", "never be taken", false},
		{"a foe with a wrong name", func(q, _ m) {
			as(q, 2, "defeat", m{"foes": []any{m{"kind": "sproutlin", "count": 1}}, "at": garden})
		}, "steps[3].defeat.foes[1].kind", `is it "sproutling"?`, false},
		{"a fight with empty hands", func(q, _ m) { as(q, 2, "defeat", m{"foes": foes, "at": garden}) }, "steps[3]", "no weapon", false},
		{"a wave with empty hands", func(q, _ m) {
			as(q, 2, "protect", m{"who": "pip", "at": garden, "waves": []any{foes}})
		}, "steps[3]", "no weapon", false},
		{"a weapon they may not have", func(q, _ m) { as(q, 2, "wear_or_hold", m{"weapon": "bow"}) }, "steps[3].wear_or_hold.weapon", "lend it", false},
		{"a keepsake they may not have", func(q, _ m) { as(q, 2, "wear_or_hold", m{"keepsake": "hat"}) }, "steps[3].wear_or_hold.keepsake", "need the quest", false},
		{"a block that is not one", func(q, _ m) {
			as(q, 2, "build", m{"checks": []any{m{"what": "blocks", "count": 1, "of": []any{"plank"}}}})
		}, "steps[3].build.checks[1].of[1]", `is it "planks"?`, false},
		{"a fitting that is not one", func(q, _ m) {
			as(q, 2, "build", m{"checks": []any{m{"what": "fittings", "count": 1, "of": []any{"home_chairs"}}}})
		}, "steps[3].build.checks[1].of[1]", `is it "home_chair"?`, false},
		{"a dungeon that is not one", func(q, _ m) { as(q, 2, "go", m{"to": m{"in": "dungeon", "id": "root_cellars"}}) }, "steps[3].go.to.id", "root_cellar", false},
		{"a prop nobody needs", func(q, _ m) { as(q, 2, "go", m{"to": garden}) }, "props[2]", `no step has the prop "bell"`, true},
		{"a talk nobody opens", func(q, _ m) { delete(step(q, 2), "after") }, "talks[5]", `nothing opens the talk "lunch"`, false},
		{"answers in a circle", func(q, _ m) {
			for _, a := range at(q, "talks", 1, "choices").([]any) {
				a.(m)["then"] = "thanks"
			}
		}, "talks[2].choices", "never ends", false},
		{"someone with no place", func(_, cast m) { delete(at(cast, "cast", 1).(m), "place") }, "steps[1].talk.who", "no place", false},
		{"someone in a wall", func(_, cast m) { at(cast, "cast", 1, "place").(m)["at"] = []any{0, 64, -65} }, "cast[2].place", "inside a block", false},
		{"a prop in the sky", func(q, _ m) { at(q, "props", 0, "spots", 0, "place").(m)["at"] = []any{-120, 50, 84} }, "props[1].spots[1].place", "no keeper can walk", false},
		{"two things in one place", func(q, _ m) {
			p := at(q, "props", 0).(m)
			p["spots"] = append(p["spots"].([]any), p["spots"].([]any)[0])
		}, "props[1].spots[2]", "same place as spot 1", false},
		{"a scene with no scene step", func(q, _ m) { as(q, 2, "go", m{"to": m{"in": "scene", "at": []any{1, 1, 1}}}) }, "steps[3].go.to", "no step of the quest is in one", false},
		{"a path between worlds", func(q, _ m) {
			as(q, 2, "follow", m{"who": "pip", "path": []any{garden, m{"in": "grounds", "at": []any{96.5, 8, 88.5}}}})
		}, "steps[3].follow.path[2]", "nobody walks between", false},
		{"someone with no body", func(_, cast m) { at(cast, "cast", 1).(m)["model"] = "cooked" }, "cast[2].model", "no figure", false},
		{"a movement they cannot make", func(q, _ m) { at(q, "talks", 0, "lines", 0).(m)["clip"] = "hop" }, "talks[1].lines[1].clip", "movement of The Cook", false},
		{"three sentences", func(q, _ m) { at(q, "talks", 0, "lines", 0).(m)["text"] = "One. Two! Three?" }, "talks[1].lines[1].text", "3 sentences", false},
		{"two objectives", func(q, _ m) { step(q, 0)["objective"] = "Go in. Talk to him." }, "steps[1].objective", "one thing", false},
		{"nothing but more", func(q, _ m) { at(q, "talks", 4, "lines", 0).(m)["more"] = true }, "talks[5].lines", "shows nothing", false},
		{"a long word", func(q, _ m) { step(q, 0)["objective"] = "Investigate the soup." }, "steps[1].objective", "long word", true},
		{"a hard word", func(q, _ m) { step(q, 0)["objective"] = "Locate the spoon." }, "steps[1].objective", "hard word: find", true},
		{"a long sentence", func(q, _ m) {
			step(q, 0)["hints"].(m)["show"] = "Go up and up and up and up and then go down and down again."
		}, "steps[1].hints.show", "15 words", true},
		{"a dark word", func(q, _ m) { at(q, "talks", 4, "lines", 0).(m)["text"] = "You failed. Everybody is dead." }, "talks[5].lines[1].text", "frightening", true},
		{"a bounty", func(q, _ m) {
			as(q, 2, "defeat", m{"foes": []any{m{"kind": "sproutling", "count": 10}}, "at": garden})
			step(q, 2)["lend"] = "bow"
		}, "steps[3].defeat.foes[1].count", "quest board", true},
		{"the answer twice", func(q, _ m) { h := step(q, 0)["hints"].(m); h["show"] = h["nudge"] }, "steps[1].hints", "answer", true},
		{"three sentences for a Home world", func(q, _ m) { at(q, "talks", 0, "lines", 0).(m)["home"] = "One. Two! Three?" }, "talks[1].lines[1].home", "3 sentences", false},
		{"two objectives for a Home world", func(q, _ m) { step(q, 0)["home"] = m{"objective": "Go in. Talk to him."} }, "steps[1].home.objective", "one thing", false},
		{"a hint for a Home world that says no more", func(q, _ m) { s := step(q, 0); s["home"] = m{"nudge": s["hints"].(m)["show"]} }, "steps[1].home", "answer", true},
	}
	for f := range progress.Types {
		if !f.Built() { // the first weapon still to be built, while there is one
			all = append(all, wrong{"a planned weapon", func(q, _ m) { at(q, "rewards").(m)["weapon"] = f.ID() }, "rewards.weapon", "not built", false})
			break
		}
	}
	for _, c := range all {
		k := game(t)
		k.Ground = walked(t)
		found := Check(changed(t, c.change), k)
		if !slices.ContainsFunc(found, func(f Finding) bool {
			return f.At == c.at && strings.Contains(f.Text, c.want) && f.Advice == c.advice
		}) {
			t.Errorf("%s: want %s: %q, and found %v", c.name, c.at, c.want, found)
		}
		if n := len(Faults(found)); c.advice && c.name != "a bounty" && n > 0 {
			t.Errorf("%s: it is advice, and %d faults were found: %v", c.name, n, found)
		}
	}
}

// What a needed quest gives is had: its weapon in a fight, and its keepsake.
func TestWhatAQuestBeforeGives(t *testing.T) {
	fight := func(q m, needs m) m {
		o := second(t, q)
		o["needs"] = needs
		s := at(o, "steps", 2).(m)
		delete(s, "use")
		s["kind"], s["defeat"] = "defeat", m{"foes": []any{m{"kind": "sproutling", "count": 1}}, "at": m{"in": "keep", "at": []any{-120, 0, 84}}}
		o["props"] = o["props"].([]any)[:1]
		return o
	}
	k := game(t)
	good := changed(t, func(q, _ m) {
		q["second"] = fight(q, m{"quests": []any{"big_spoon"}})
		at(q, "rewards").(m)["weapon"] = "bow"
	})
	if l := Check(good, k); len(l) > 0 {
		t.Error("a fight with the weapon of the quest before:", l)
	}
	twice := changed(t, func(q, _ m) {
		o := fight(q, m{"quests": []any{"big_spoon"}})
		o["rewards"] = m{"xp": 1, "weapon": "bow"}
		q["second"] = o
		at(q, "rewards").(m)["weapon"] = "bow"
	})
	if l := Check(twice, k); len(l) != 1 || l[0].Quest != "other" || !strings.Contains(l[0].Text, "big_spoon gives") {
		t.Error("a weapon given twice:", l)
	}
}

// The lists that are not in the code yet are named, and are checked once
// they are.
func TestTheListsToCome(t *testing.T) {
	k := game(t)
	if len(k.Unchecked()) == 0 {
		t.Skip("the game has every list")
	}
	k.Icons, k.Models, k.Opens = []string{"talk"}, []string{"small_bell"}, []string{}
	var ats []string
	for _, f := range Check(changed(t, func(_, _ m) {}), k) {
		ats = append(ats, f.At)
	}
	want := []string{"icon", "rewards.opens[1]", "props[1].model", "steps[2].icon", "steps[3].icon"}
	if !slices.Equal(ats, want) {
		t.Errorf("found %v, want %v", ats, want)
	}
}

func TestSentences(t *testing.T) {
	for s, want := range map[string]int{
		"Hello": 1, "One. Two.": 2, "Wait... what?": 2, "Oh! \"No.\" Yes.": 3, "It is 3.5 blocks.": 1, "Hm…": 1, "What?!": 1,
	} {
		if got := sentences(s); len(got) != want {
			t.Errorf("%q has %d sentences %q, want %d", s, len(got), got, want)
		}
	}
}

// The map is a picture that reads, with every quest and an arrow for each
// quest needed, and a name with < in it breaks nothing.
func TestTheMap(t *testing.T) {
	b := changed(t, func(q, _ m) {
		o := second(t, q)
		o["needs"], o["name"] = m{"quests": []any{"big_spoon"}, "level": 3}, "Soup & <Spoons>"
		q["second"] = o
	})
	pic := Map(b)
	d := xml.NewDecoder(strings.NewReader(string(pic)))
	text := ""
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if c, ok := tok.(xml.CharData); ok {
			text += string(c) + "\n"
		}
	}
	for _, want := range []string{"A Spoon for Someone Large", "Soup & <Spoons>", "Odd Jobs", "+ opens: party banner", "needs keeper level 3"} {
		if !strings.Contains(text, want) {
			t.Errorf("the map does not say %q:\n%s", want, text)
		}
	}
	if n := strings.Count(string(pic), "marker-end"); n != 1 {
		t.Errorf("%d arrows, want 1", n)
	}
	if !slices.Equal(pic, Map(b)) {
		t.Error("the same quests give another map")
	}
}

// A quest that needs one of several names them in its box.
func TestTheMapSaysOneOf(t *testing.T) {
	b := changed(t, func(_, _ m) {})
	q := b.Quests[0]
	if strings.Contains(string(Map(b)), "needs one of") {
		t.Error("a quest that needs none says so")
	}
	q.Needs.Any = []string{q.ID, "hat_day"}
	if pic := string(Map(b)); !strings.Contains(pic, "needs one of:") || !strings.Contains(pic, "- hat day") {
		t.Error("the map does not name the quests of needs.any")
	}
}

// A thing whose model is scenery is not wondered at (#467); the game's own
// quests give no advice at all.
func TestSceneryIsNoAdvice(t *testing.T) {
	t.Parallel()
	known, err := Game()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range Check(quest.Built(), known) {
		t.Errorf("%s", f)
	}
	known.Scenery = nil
	n := 0
	for _, f := range Check(quest.Built(), known) {
		if q := quest.Built().Quest(f.Quest); q != nil && q.Chapter == quest.Chapters[0].ID {
			n++
		}
	}
	if n != 5 {
		t.Errorf("with no scenery there are %d things to say of the lessons, want 5: one for each", n)
	}
}

// Someone with no place of their own can be found where the step puts them.
func TestSomeoneAStepPlaces(t *testing.T) {
	k := game(t)
	k.Ground = walked(t)
	b := changed(t, func(q, cast m) {
		delete(at(cast, "cast", 1).(m), "place")
		for i := range q["steps"].([]any) {
			at(q, "steps", i).(m)["people"] = []any{m{"who": "cook", "at": m{"in": "keep", "at": []any{-120, 0, 84}}}}
		}
	})
	for _, f := range Check(b, k) {
		if strings.Contains(f.At, "talk.who") {
			t.Error(f)
		}
	}
}
