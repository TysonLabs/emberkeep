package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// tuningSlam gives a window tuning the effects of the slam, and puts the
// settings back when the test ends.
func tuningSlam(t *testing.T) *viewer {
	t.Helper()
	was := cloneSettings(impact.Tuned())
	t.Cleanup(func() { impact.Use(was) })
	v := &viewer{
		models:  []figure.Model{{Name: "Wayfarer", Body: pose.Standard}},
		motions: []string{"slam"},
	}
	v.start()
	v.toggleTune()
	return v
}

func TestEverySettingCanBeTuned(t *testing.T) {
	s := cloneSettings(impact.Tuned())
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
	v.retune("hold", func(s *impact.Settings) { s.Kinds.Heavy.HoldMS = 200; s.Kinds.Ground.HoldMS = 200 })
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
	v.retune("bounce", func(s *impact.Settings) { s.Debris.BounceShare = 2 })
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

// rowNamed gives the place of a setting in the panel.
func rowNamed(t *testing.T, group, name string) int {
	t.Helper()
	for i, r := range tuneRows(ptr(impact.Tuned())) {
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
	v.retune("shake", func(s *impact.Settings) { s.Kinds.Light.ShakePX = 4 })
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
