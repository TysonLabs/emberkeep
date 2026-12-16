package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// tuningSlam gives a window tuning the effects of the slam, and puts the
// settings back when the test ends.
func tuningSlam(t *testing.T) *viewer {
	t.Helper()
	was := cloneTunables(tunedNow())
	t.Cleanup(was.use)
	v := &viewer{
		models:  []figure.Model{{Name: "Wayfarer", Body: pose.Standard}},
		motions: []string{"slam"},
	}
	v.start()
	v.toggleTune()
	return v
}

func TestEverySettingCanBeTuned(t *testing.T) {
	s := cloneTunables(tunedNow())
	rows := tuneRows(&s)
	if len(rows) < 40 {
		t.Fatalf("%d settings, want every one in the file", len(rows))
	}
	seen := map[string]bool{}
	for _, r := range rows {
		key := r.group + "/" + r.name
		if seen[key] {
			t.Errorf("%s twice", key)
		}
		seen[key] = true
		if r.colour {
			continue
		}
		if !(r.hi > r.lo) {
			t.Errorf("%s: the slider runs from %v to %v", key, r.lo, r.hi)
		}
		// The slider reaches the value in the file.
		if v := r.value(&s); v < r.lo || v > r.hi {
			t.Errorf("%s: %v is off its slider, %v to %v", key, v, r.lo, r.hi)
		}
	}
}

func TestTuningShowsTheHitAndStopsPosing(t *testing.T) {
	v := tuningSlam(t)
	if !v.tune.on || !v.fx.on {
		t.Fatalf("tune %v, preview %v", v.tune.on, v.fx.on)
	}
	v.toggleTune()
	v.togglePose()
	v.toggleTune()
	if v.posed.on {
		t.Error("tuning left the pose panel open")
	}
}

func TestATunedValuePlaysAndCanBeUndone(t *testing.T) {
	v := tuningSlam(t)
	hold := v.fx.hold(pose.Slam)
	v.retune("hold", func(s *tunables) { s.FX.Kinds.Heavy.HoldMS = 200; s.FX.Kinds.Ground.HoldMS = 200 })
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if got := v.fx.hold(pose.Slam); got != 0.2 {
		t.Errorf("the slam holds %v s, want 0.2 (was %v)", got, hold)
	}
	if v.clip.phaseEnds()[1] != pose.Slam.WindUp+pose.Slam.Strike+0.2 {
		t.Error("the time line was not laid out again with the new hold")
	}
	if !v.ed.tuned || !strings.Contains(strings.Join(v.ed.unsaved(), ","), "effect settings") {
		t.Error("the settings are not marked unsaved")
	}
	v.undoOrRedo(false)
	if got := v.fx.hold(pose.Slam); got != hold {
		t.Errorf("after undo the slam holds %v, want %v", got, hold)
	}
	v.undoOrRedo(true)
	if got := v.fx.hold(pose.Slam); got != 0.2 {
		t.Errorf("after redo the slam holds %v, want 0.2", got)
	}
}

func TestABadTunedValueIsRefused(t *testing.T) {
	v := tuningSlam(t)
	was := impact.Tuned().Debris.BounceShare
	v.retune("bounce", func(s *tunables) { s.FX.Debris.BounceShare = 2 })
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "bounce_share") {
		t.Errorf("note %q", v.ed.note)
	}
	if impact.Tuned().Debris.BounceShare != was || len(v.ed.undo) != 0 || v.ed.tuned {
		t.Error("a refused value changed the settings")
	}
	v.tune.row = rowNamed(t, "flash", "colour")
	v.typedSetting("gold")
	if !v.ed.noteBad {
		t.Error("a colour that is not #RRGGBB was taken")
	}
	v.typedSetting("ff8800")
	if got := impact.Tuned().Flash.Colour; got != "#FF8800" {
		t.Errorf("the flash colour is %q, want #FF8800", got)
	}
}

func TestARefusedSliderDragChangesNothingAndKeepsHistory(t *testing.T) {
	v := tuningSlam(t)
	r := tuneRows(ptr(tunedNow()))[rowNamed(t, "debris", "life ms")]
	v.tune.dragFrom = cloneTunables(tunedNow())
	v.ed.redo = []snapshot{{settings: ptr(cloneTunables(tunedNow()))}}
	was := impact.Tuned().Debris.LifeMS

	// Life must be longer than whole_ms, so this point on the slider is
	// refused just like the same mouse drag in the window.
	v.dragSetting(r, 0)
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "life_ms") {
		t.Errorf("note %q", v.ed.note)
	}
	if got := impact.Tuned().Debris.LifeMS; got != was {
		t.Errorf("a refused drag changed life_ms from %v to %v", was, got)
	}
	if len(v.ed.undo) != 0 || len(v.ed.redo) != 1 || v.ed.tuned {
		t.Error("a refused drag changed undo history or marked the settings unsaved")
	}

	// Several valid positions in the same press are one undoable change.
	v.dragSetting(r, 800)
	v.dragSetting(r, 900)
	if len(v.ed.undo) != 1 || len(v.ed.redo) != 0 {
		t.Fatalf("a valid drag left %d undo and %d redo snapshots", len(v.ed.undo), len(v.ed.redo))
	}
	v.undoOrRedo(false)
	if got := impact.Tuned().Debris.LifeMS; got != was {
		t.Errorf("undo after the drag restored life_ms to %v, want %v", got, was)
	}
}

func TestTheTuneWheelChoosesRowsAndIsNotAlsoForTheCamera(t *testing.T) {
	row, used := tuneWheel(0, -1, true, 50)
	if row != 1 || !used {
		t.Errorf("wheel down from row 0 chose %d, used %v", row, used)
	}
	row, used = tuneWheel(row, 1, true, 50)
	if row != 0 || !used {
		t.Errorf("wheel up from row 1 chose %d, used %v", row, used)
	}
	row, used = tuneWheel(row, -1, false, 50)
	if row != 0 || used {
		t.Errorf("wheel outside the panel chose %d, used %v", row, used)
	}
}

// rowNamed gives the place of a setting in the panel.
func rowNamed(t *testing.T, group, name string) int {
	t.Helper()
	for i, r := range tuneRows(ptr(tunedNow())) {
		if r.group == group && r.name == name {
			return i
		}
	}
	t.Fatalf("no setting %s %s", group, name)
	return -1
}

func TestSavingWritesTheSettingsForTheGame(t *testing.T) {
	v := tuningSlam(t)
	dir := t.TempDir()
	d, err := datadir.Open(dir) // an empty folder: everything built in
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	v.retune("shake", func(s *tunables) { s.FX.Kinds.Light.ShakePX = 4 })
	v.save()
	if v.ed.noteBad || v.ed.tuned {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	b, err := os.ReadFile(filepath.Join(dir, "effects", "impact.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := impact.ReadSettings("impact.json", b)
	if err != nil || s.Kinds.Light.ShakePX != 4 {
		t.Errorf("the saved file: %v, light shake %v", err, s.Kinds.Light.ShakePX)
	}
	if _, err := os.Stat(filepath.Join(dir, "animation")); err == nil {
		t.Error("saving the settings alone wrote the clips too")
	}
}

func TestTheFirstPersonPlacementIsTunedAndSavedAlone(t *testing.T) {
	v := tuningSlam(t)
	for _, side := range []string{"right", "left"} {
		for _, f := range viewmodel.Fields {
			rowNamed(t, "first person: "+side, f.Name)
		}
	}
	dir := t.TempDir()
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	v.tune.row = rowNamed(t, "first person: left", "out")
	v.typedSetting("0.9")
	if v.ed.noteBad || viewmodel.Tuned().Left.Out != 0.9 {
		t.Fatalf("not tuned: %s", v.ed.note)
	}
	v.typedSetting("9")
	if !v.ed.noteBad || viewmodel.Tuned().Left.Out != 0.9 {
		t.Errorf("out 9 was not refused: %s", v.ed.note)
	}
	v.save()
	if v.ed.noteBad {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	b, err := os.ReadFile(filepath.Join(dir, "viewmodel", "viewmodel.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s, err := viewmodel.Read("viewmodel.json", b); err != nil || s.Left.Out != 0.9 {
		t.Errorf("the saved file: %v, left out %v", err, s.Left.Out)
	}
	if _, err := os.Stat(filepath.Join(dir, "effects")); err == nil {
		t.Error("saving the placement alone wrote the effect settings too")
	}
}

func TestSavingDoesNotRewriteUnchangedSettingsWithDifferentFormatting(t *testing.T) {
	was := cloneTunables(tunedNow())
	t.Cleanup(was.use)
	dir := t.TempDir()
	path := filepath.Join(dir, "viewmodel", "viewmodel.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := viewmodel.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	compact, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, compact, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })

	saved, err := saveSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 0 {
		t.Fatalf("saved unchanged settings: %v", saved)
	}
	again, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(compact) {
		t.Error("saving rewrote an unchanged viewmodel file")
	}
}

func TestSavingWritesOverABrokenSettingsFile(t *testing.T) {
	v := tuningSlam(t)
	dir := t.TempDir()
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	path := filepath.Join(dir, "effects", "impact.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{ half a file"), 0o644); err != nil {
		t.Fatal(err)
	}
	v.retune("shake", func(s *tunables) { s.FX.Kinds.Light.ShakePX = 4 })
	v.save()
	if v.ed.noteBad {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	b, _ := os.ReadFile(path)
	if s, err := impact.ReadSettings(path, b); err != nil || s.Kinds.Light.ShakePX != 4 {
		t.Errorf("the file after saving: %v, shake %v", err, s.Kinds.Light.ShakePX)
	}
}
