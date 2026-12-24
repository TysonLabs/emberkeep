package questprop

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Every model is made of pieces that are there, belongs to a quest, and
// names only that quest's steps and spots.
func TestTheModelsAreWhole(t *testing.T) {
	t.Parallel()
	models, err := Load(data.QuestProps)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, q := range quest.Written().Quests {
		for _, p := range q.Props {
			m := models[p.Model]
			if m == nil {
				if p.Keep == "" { // the Keep draws its own things
					t.Errorf("%s: the %s has no model %q", q.ID, p.ID, p.Model)
				}
				continue
			}
			used[p.Model] = true
			for _, part := range slices.Concat(m.Here, m.Done) {
				if part.Spot > len(p.Spots) {
					t.Errorf("%s: %s has no spot %d", q.ID, p.ID, part.Spot)
				}
				from, until := q.Step(part.From), q.Step(part.Until)
				if part.From != "" && from < 0 || part.Until != "" && until < 0 || part.Until != "" && until <= from {
					t.Errorf("%s: %s: %s is there from step %q until step %q", q.ID, p.Model, part.Piece, part.From, part.Until)
				}
			}
			if m.Wearer != "" && creature.Named(m.Wearer) == nil {
				t.Errorf("%s: %s: there is no creature %q", q.ID, p.ID, m.Wearer)
			}
			if len(m.Beasts) > 0 {
				if len(m.Beasts) != len(p.Spots) {
					t.Errorf("%s: the %s are %d, on %d spots", q.ID, p.ID, len(m.Beasts), len(p.Spots))
				}
				for _, kind := range m.Beasts {
					if creature.Named(kind) == nil {
						t.Errorf("%s: %s: there is no creature %q", q.ID, p.ID, kind)
					}
				}
				continue
			}
			// Nothing is missing at any step, but for what comes and goes
			// ("sometimes"), and that is there at some step.
			for spot := range p.Spots {
				none := 0
				for n := range q.Steps {
					if all, ok := models.Looks(q, p.Model, Now{Spot: spot + 1, Step: n, Nth: 1}); !ok || len(all) == 0 && !m.Within {
						none++
						if !m.Sometimes {
							t.Errorf("%s: at step %d there is nothing of the %s, spot %d", q.ID, n+1, p.ID, spot+1)
						}
					}
				}
				if none == len(q.Steps) {
					t.Errorf("%s: there is never anything of the %s, spot %d", q.ID, p.ID, spot+1)
				}
			}
		}
	}
	for id, m := range models {
		if !used[id] {
			t.Errorf("no quest has a thing of the model %q", id)
		}
		for _, part := range slices.Concat(m.Here, m.Done) {
			for _, name := range part.Names() {
				if lib.Piece(name) == nil && !IsShape(name) {
					t.Errorf("%s: there is no piece and no model %q", id, name)
				}
			}
		}
	}
}

func TestPartsComeAndGo(t *testing.T) {
	t.Parallel()
	q := &quest.Quest{Steps: []quest.Step{{ID: "one"}, {ID: "two"}, {ID: "three"}}}
	m := Models{"pot": {Here: []Part{{Piece: "a"}, {Piece: "b", From: "two"}, {Piece: "c", Until: "two"}, {Piece: "d", Spot: 2}}, Done: []Part{}}, "jug": {Here: []Part{{Piece: "e"}}}}
	for _, c := range []struct {
		model string
		spot  int
		done  bool
		step  int
		want  string
	}{{"pot", 1, false, 0, "ac"}, {"pot", 1, false, 1, "ab"}, {"pot", 2, false, 2, "abd"}, {"pot", 1, true, 0, ""}, {"jug", 1, true, 0, "e"}} {
		parts, ok := m.Parts(q, c.model, c.spot, c.done, c.step)
		got := ""
		for _, p := range parts {
			got += p.Piece
		}
		if !ok || got != c.want {
			t.Errorf("%+v gives %q", c, got)
		}
	}
	if _, ok := m.Parts(q, "cup", 1, false, 0); ok {
		t.Error("a model that is not there is")
	}
}

// A thing that grows shows one of its looks at a time.
func TestALookIsOneOfThem(t *testing.T) {
	t.Parallel()
	q := &quest.Quest{Steps: []quest.Step{{ID: "one"}}}
	m := Models{"ball": {Here: []Part{{Piece: "small", Look: 1}, {Piece: "large", Look: 2}, {Piece: "thread"}}}}
	for look, want := range []string{"small", "large"} {
		parts, _ := m.Looks(q, "ball", Now{Spot: 1, Look: look})
		if len(parts) != 2 || parts[0].Piece != want {
			t.Errorf("look %d is %+v", look, parts)
		}
	}
}

func TestAFileThatIsWrongIsRefused(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"a word that is none": `{"$schema_version":1,"models":{"a":{"here":[{"peice":"b"}]}}}`,
		"another version":     `{"$schema_version":2,"models":{}}`,
		"no piece":            `{"$schema_version":1,"models":{"a":{"here":[]}}}`,
		"a turn too many":     `{"$schema_version":1,"models":{"a":{"here":[{"piece":"b","turn":4}]}}}`,
	} {
		if _, err := Load(fstest.MapFS{"questprops/a.json": {Data: []byte(body)}}); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
	one := &fstest.MapFile{Data: []byte(`{"$schema_version":1,"models":{"a":{"here":[{"piece":"b"}]}}}`)}
	if _, err := Load(fstest.MapFS{"questprops/a.json": one, "questprops/b.json": one}); err == nil {
		t.Error("one name in two files is taken")
	}
}
