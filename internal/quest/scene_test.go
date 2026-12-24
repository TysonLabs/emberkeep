package quest

import (
	"encoding/json"
	"strings"
	"testing"
)

// A set piece's file is refused with what is wrong with it.
func TestABadSceneIsRefused(t *testing.T) {
	t.Parallel()
	good := func() map[string]any {
		var m map[string]any
		if err := json.Unmarshal([]byte(`{"$schema_version": 1, "id": "yard", "copy": {"of": "keep", "from": [-4, 0, 9]}, "size": [20, 10, 20],
			"boxes": [{"block": "stone", "from": [0, 0, 0], "to": [19, 0, 19]}], "start": {"at": [10, 1, 10], "yaw": 90},
			"cast": [{"who": "pip", "at": [5, 1, 5], "yaw": 0}], "foes": [[3, 1, 3]], "seconds": 4}`), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	read := func(m map[string]any) error {
		b, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		_, err = ReadStage("quests/scenes/yard.json", b)
		return err
	}
	if err := read(good()); err != nil {
		t.Fatal(err)
	}
	box := func(b string, from, to []int) []any { return []any{map[string]any{"block": b, "from": from, "to": to}} }
	for _, c := range []struct {
		key  string
		to   any
		want string
	}{
		{"$schema_version", 9, "version"},
		{"id", "garden", "not the file's name"},
		{"size", []int{20, 10, 5000}, "size[3]"},
		{"size", []int{0, 10, 20}, "size[1]"},
		{"copy", map[string]any{"of": "moon", "from": []int{0, 0, 0}}, "copy.of"},
		{"copy", map[string]any{"of": "keep", "from": []int{1 << 40, 0, 0}}, "copy.from[1]"},
		{"boxes", box("stone", []int{0, 0, 0}, []int{20, 0, 0}), "boxes[1].to[1]"},
		{"boxes", box("stone", []int{5, 0, 0}, []int{4, 0, 0}), "boxes[1].to[1]"},
		{"boxes", box("Not A Block", []int{0, 0, 0}, []int{4, 0, 0}), "boxes[1].block"},
		{"start", map[string]any{"at": []int{10, 1, 30}, "yaw": 0}, "start.at"},
		{"start", map[string]any{"at": []int{10, 1, 10}, "yaw": 900}, "start.yaw"},
		{"cast", []any{map[string]any{"who": "pip", "at": []int{-1, 1, 1}, "yaw": 0}}, "cast[1].at"},
		{"cast", []any{map[string]any{"who": "pip", "at": []int{1, 1, 1}, "yaw": 0}, map[string]any{"who": "pip", "at": []int{2, 1, 1}, "yaw": 0}}, "twice"},
		{"foes", [][]int{{3, 11, 3}}, "foes[1]"},
		{"seconds", 1000, "seconds"},
		{"secnods", 1, "secnods"},
	} {
		m := good()
		m[c.key] = c.to
		if err := read(m); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s = %v: %v, want something of %q", c.key, c.to, err, c.want)
		}
	}
	if err := Plain("anything").check(); err != nil {
		t.Errorf("the plain one: %v", err)
	}
}

// Which scene a step is in, and that its places are all in it.
func TestTheSceneOfAStep(t *testing.T) {
	t.Parallel()
	in := func(where string) Place { return Place{In: where, At: &[3]float64{2, 1, 2}} }
	q := &Quest{ID: "q", Steps: []Step{
		{ID: "a", Go: &Go{To: in(InHearth)}},
		{ID: "b", Go: &Go{To: in(InScene)}},                                                 // the next scene there is
		{ID: "c", Scene: &Scene{ID: "yard"}},                                                //
		{ID: "d", Go: &Go{To: in(InScene)}},                                                 // the last one
		{ID: "e", In: "attic", Go: &Go{To: in(InScene)}},                                    // the one it names
		{ID: "f", In: "attic", Go: &Go{To: in(InGrounds)}},                                  // a place that is not in it
		{ID: "g", In: "cellar", Go: &Go{To: Place{In: InScene, At: &[3]float64{99, 0, 0}}}}, // a scene with no file
	}}
	for i, want := range []string{"", "yard", "yard", "yard", "attic", "attic", "cellar"} {
		if got := q.SceneOf(i); got != want {
			t.Errorf("step %d is in %q, want %q", i+1, got, want)
		}
	}
	b := &Book{Quests: []*Quest{q}, Cast: Built().Cast, Stages: []*Stage{Plain("yard"), Plain("attic")}}
	errs := b.CheckStages("quests")
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "steps[6]") || !strings.Contains(errs[1].Error(), "cellar.json") {
		t.Errorf("the faults found: %v", errs)
	}
	b.Stages[0].Cast = []StageCast{{Who: "nobody"}}
	if errs := b.CheckStages("quests"); len(errs) != 3 || !strings.Contains(errs[0].Error(), "nobody") {
		t.Errorf("the faults found: %v", errs)
	}
	for _, err := range Built().CheckStages(Dir) {
		t.Error(err)
	}
}
