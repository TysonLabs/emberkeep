package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// fileLeaves gives the place of every number, colour and on/off in a
// JSON file, named as the panel's rows name them, found in the file's
// text rather than in its type.
func fileLeaves(t *testing.T, b []byte) []string {
	t.Helper()
	var tree any
	if err := json.Unmarshal(b, &tree); err != nil {
		t.Fatal(err)
	}
	var out []string
	var walk func(v any, path, key string)
	walk = func(v any, path, key string) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				if !strings.HasPrefix(k, "$") {
					walk(x, joinPath(path, k), k)
				}
			}
		case []any:
			for i, x := range v {
				walk(x, fmt.Sprintf("%s[%d]", path, i+1), key)
			}
		case float64, bool:
			out = append(out, path)
		case string:
			if isColourKey(key) {
				out = append(out, path)
			}
		}
	}
	walk(tree, "", "")
	sort.Strings(out)
	return out
}

// Design's acceptance: every number and colour in emitters.json and
// marks.json is in the panel, grouped by file and by move.
func TestEveryNumberAndColourOfTheEmittersAndMarksIsAPanelRow(t *testing.T) {
	rows := tuneRows(ptr(tunedNow()))
	byPath := map[string]setting{}
	for _, r := range rows {
		if r.path != "" {
			byPath[strings.SplitN(r.group, ":", 2)[0]+"/"+r.path] = r
		}
	}
	for _, f := range []string{"emitters", "marks"} {
		b, err := data.Effects.ReadFile("effects/" + f + ".json")
		if err != nil {
			t.Fatal(err)
		}
		leaves := fileLeaves(t, b)
		if len(leaves) < 50 {
			t.Fatalf("%s: %d values found in the file", f, len(leaves))
		}
		for _, p := range leaves {
			if _, ok := byPath[f+"/"+p]; !ok {
				t.Errorf("%s.json %s has no row", f, p)
			}
		}
	}
	for _, want := range []struct{ group, name string }{
		{"emitters: moves.slam.emitters[1] (debris)", "count"},
		{"emitters: materials.stone.slam[1] (spark)", "tail colour"},
		{"emitters: quality.high", "debris per hit"},
		{"emitters", "cap shrink ms"},
		{"marks: crack_ring.rings[2]", "radius blocks"},
		{"marks: scorch", "colour"},
		{"marks: embers.emitter (ember)", "life ms [2]"},
		{"marks: quality.low", "ripple"},
	} {
		rowNamed(t, want.group, want.name)
	}
	// A puff has no tail: the colour it leaves out of the file is no row.
	for _, r := range rows {
		if strings.HasPrefix(r.group, "emitters: moves.dodge_end") && r.name == "tail colour" {
			t.Error("a puff's tail colour is a row")
		}
	}
}

// tuneTo types a value into a row of the panel.
func tuneTo(t *testing.T, v *viewer, group, name, text string) {
	t.Helper()
	v.tune.row = rowNamed(t, group, name)
	v.typedSetting(text)
}

// keepData points the playground's -data at an empty folder for a test.
func keepData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	return dir
}

// changedLines gives how many lines of two texts differ, and whether they
// have as many lines.
func changedLines(a, b []byte) (int, bool) {
	al, bl := bytes.Split(a, []byte("\n")), bytes.Split(b, []byte("\n"))
	if len(al) != len(bl) {
		return 0, false
	}
	n := 0
	for i := range al {
		if !bytes.Equal(al[i], bl[i]) {
			n++
		}
	}
	return n, true
}

// Design's acceptance: a change plays at once in the hit preview, and
// Ctrl S saves only the files that changed, in the files' own format.
func TestAnEmitterChangePlaysAndSavesOnlyItsFile(t *testing.T) {
	v := tuningSlam(t)
	fx := v.fx
	fx.block = world.Stone
	v.preview(fx)
	hit := pose.Slam.HitTime() + tick
	if n := count(v.clip.at(hit), "spark"); n != 14 {
		t.Fatalf("%d sparks on stone before the change, want the file's 14", n)
	}
	dir := keepData(t)

	tuneTo(t, v, "emitters: materials.stone.slam[1] (spark)", "count", "5")
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if n := count(v.clip.at(hit), "spark"); n != 5 {
		t.Errorf("%d sparks on stone after the change, want 5", n)
	}
	v.jump(hit)
	if n := count(v.mo, "spark"); n != 5 {
		t.Errorf("the moment shown has %d sparks, want 5", n)
	}

	v.save()
	if v.ed.noteBad || v.ed.tuned {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	got, err := os.ReadFile(filepath.Join(dir, "effects", "emitters.json"))
	if err != nil {
		t.Fatal(err)
	}
	built, _ := data.Effects.ReadFile("effects/emitters.json")
	if n, same := changedLines(built, got); !same || n != 1 {
		t.Errorf("the saved emitters.json differs from the built-in file in %d lines (same length %v), want the one changed", n, same)
	}
	for _, f := range []string{"impact.json", "vfx.json", "marks.json"} {
		if _, err := os.Stat(filepath.Join(dir, "effects", f)); err == nil {
			t.Errorf("saving an emitter change wrote %s too", f)
		}
	}

	// Then a mark: only marks.json is written; emitters.json stays as saved.
	before, _ := os.ReadFile(filepath.Join(dir, "effects", "emitters.json"))
	info, _ := os.Stat(filepath.Join(dir, "effects", "emitters.json"))
	tuneTo(t, v, "marks: scorch", "colour", "#402010")
	tuneTo(t, v, "marks: quality.low", "ripple", "0")
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if impact.TunedMarks().Scorch.Colour != "#402010" || impact.TunedMarks().Quality.Low.Ripple {
		t.Fatalf("marks in use: scorch %q, low ripple %v", impact.TunedMarks().Scorch.Colour, impact.TunedMarks().Quality.Low.Ripple)
	}
	saved, err := saveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || filepath.Base(saved[0]) != "marks.json" {
		t.Errorf("saved %v, want marks.json alone", saved)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "effects", "emitters.json"))
	info2, _ := os.Stat(filepath.Join(dir, "effects", "emitters.json"))
	if !bytes.Equal(before, after) || !info.ModTime().Equal(info2.ModTime()) {
		t.Error("emitters.json was written again with nothing changed in it")
	}
	m, _ := os.ReadFile(filepath.Join(dir, "effects", "marks.json"))
	builtMarks, _ := data.Effects.ReadFile("effects/marks.json")
	if n, same := changedLines(builtMarks, m); !same || n != 2 {
		t.Errorf("the saved marks.json differs in %d lines (same length %v), want the two changed", n, same)
	}
	if f, err := impact.ReadMarks("marks.json", m); err != nil || f.Scorch.Colour != "#402010" {
		t.Errorf("the saved marks.json: %v, scorch %q", err, f.Scorch.Colour)
	}

	// Undo takes the mark back.
	v.undoOrRedo(false)
	v.undoOrRedo(false)
	if impact.TunedMarks().Scorch.Colour == "#402010" {
		t.Error("undo did not take the scorch colour back")
	}
}

// Design's acceptance: a value the game cannot use is refused with the
// reader's reason, and nothing changes.
func TestABadEmitterOrMarkValueIsRefusedWithTheReadersReason(t *testing.T) {
	v := tuningSlam(t)
	was := cloneTunables(tunedNow())
	for _, c := range []struct{ group, name, text, reason string }{
		{"emitters: moves.slam.emitters[1] (debris)", "count", "5000", "moves.slam.emitters[1].count is 5000: from 0 to 1000"},
		{"emitters: moves.slam.emitters[1] (debris)", "life ms [1]", "59000", "moves.slam.emitters[1].life_ms: the least is above the most"},
		{"emitters: quality.low", "debris per hit", "999", "quality.low.debris_per_hit is above quality.high.debris_per_hit"},
		{"marks: trail", "inner opacity", "1.5", "trail.inner_opacity is 1.5: from 0 to 1"},
		{"marks: scorch", "colour", "blue", `"blue" is not a colour written as #RRGGBB`},
		{"marks: quality.high", "ripple", "0", "quality: low keeps more than high"},
	} {
		tuneTo(t, v, c.group, c.name, c.text)
		if !v.ed.noteBad || !strings.Contains(v.ed.note, c.reason) {
			t.Errorf("%s %s = %s: note %q, want %q", c.group, c.name, c.text, v.ed.note, c.reason)
		}
	}
	now := tunedNow()
	if !bytes.Equal(impact.WriteEmitters(now.Emit), impact.WriteEmitters(was.Emit)) ||
		!bytes.Equal(impact.WriteMarks(now.Marks), impact.WriteMarks(was.Marks)) {
		t.Error("a refused value changed the files in use")
	}
	if len(v.ed.undo) != 0 || v.ed.tuned {
		t.Error("a refused value left an undo or marked the settings unsaved")
	}
	// An emitter's colour may be the ground's.
	tuneTo(t, v, "emitters: materials.stone.slam[1] (spark)", "colour", "GROUND")
	if v.ed.noteBad || impact.TunedEmitters().Materials["stone"].Slam[0].Colour != "ground" {
		t.Errorf("ground was not taken: %s", v.ed.note)
	}
}

// Putting an on/off where it already is is not a settings change. This is
// especially easy to do with Right on an "on" row or Left on an "off" row.
func TestPuttingAToggleWhereItAlreadyIsDoesNotLeaveAnUndoOrUnsavedSettings(t *testing.T) {
	v := tuningSlam(t)
	if !impact.TunedMarks().Quality.High.Ripple {
		t.Fatal("the built-in high-quality ripple is off")
	}

	tuneTo(t, v, "marks: quality.high", "ripple", "1")
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if len(v.ed.undo) != 0 || v.ed.tuned {
		t.Error("putting an on toggle on again left an undo or marked the settings unsaved")
	}
}

// A change is made on a copy: the file in use is not touched until the
// change passes the reader.
func TestTuningCopiesTheMapsAndListsOfTheFiles(t *testing.T) {
	was := cloneTunables(tunedNow())
	t.Cleanup(was.use)
	s := cloneTunables(tunedNow())
	r := tuneRows(&s)[rowNamed(t, "emitters: moves.slam.emitters[1] (debris)", "count")]
	in := r.value(ptr(tunedNow()))
	r.set(&s, in+1)
	if r.value(&s) != in+1 {
		t.Fatalf("the copy holds %v, want %v", r.value(&s), in+1)
	}
	if r.value(ptr(tunedNow())) != in {
		t.Error("changing a copy changed the emitters in use")
	}
	m := tuneRows(&s)[rowNamed(t, "marks: crack_ring.rings[1]", "count")]
	m.set(&s, 9)
	if impact.TunedMarks().CrackRing.Rings[0].Count == 9 {
		t.Error("changing a copy changed the marks in use")
	}
}

func TestPageDownAndUpJumpByGroup(t *testing.T) {
	rows := []setting{{group: "a"}, {group: "a"}, {group: "b"}, {group: "b"}, {group: "c"}}
	for _, c := range []struct{ row, by, want int }{
		{0, 1, 2}, {1, 1, 2}, {2, 1, 4}, {4, 1, 4},
		{3, -1, 2}, {2, -1, 0}, {1, -1, 0}, {0, -1, 0}, {4, -1, 2},
	} {
		if got := groupStart(rows, c.row, c.by); got != c.want {
			t.Errorf("from row %d by %d: %d, want %d", c.row, c.by, got, c.want)
		}
	}
}

func TestTypedColoursAreWrittenAsTheFilesWriteThem(t *testing.T) {
	for in, want := range map[string]string{"ff8800": "#FF8800", "#a0b0c0": "#A0B0C0", " Ground ": "ground", "gold": "gold", "#gold": "#GOLD"} {
		if got := typedColour(in); got != want {
			t.Errorf("%q gives %q, want %q", in, got, want)
		}
	}
}

func TestSliderEndsComeFromTheUnit(t *testing.T) {
	for _, c := range []struct {
		key    string
		whole  bool
		b      float64
		lo, hi float64
	}{
		{"opacity", false, 0.4, 0, 1},
		{"bounce_shares[1]", false, 0.3, 0, 1},
		{"spread_degrees", false, 40, 0, 180},
		{"stay_ms", false, 20000, 0, 50000},
		{"life_ms[2]", false, 300, 0, 1000},
		{"up_blocks_s[1]", false, 2, -10, 10},
		{"count", true, 18, 0, 50},
	} {
		lo, hi := sliderEnds(c.key, c.whole, c.b)
		if lo != c.lo || hi != c.hi {
			t.Errorf("%s at %v: %v to %v, want %v to %v", c.key, c.b, lo, hi, c.lo, c.hi)
		}
	}
}

func TestTheListNamesAGroupShortly(t *testing.T) {
	for group, want := range map[string]string{
		"emitters: moves.slam.emitters[1] (debris)": "debris 1",
		"emitters: moves.slam":                      "slam",
		"marks: crack_ring.rings[2]":                "rings 2",
		"marks: embers.emitter (ember)":             "ember",
		"emitters":                                  "emitters",
	} {
		if got := shortGroup(setting{group: group, path: "x"}); got != want {
			t.Errorf("%q is shown as %q, want %q", group, got, want)
		}
	}
	if got := shortGroup(setting{group: "hit: light"}); got != "Hit: light" {
		t.Errorf("a listed group is shown as %q", got)
	}
}
