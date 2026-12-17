package main

import (
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// posingSlash gives a window posing the slash at a time into it, and puts
// every clip back when the test ends.
func posingSlash(t *testing.T, at float64) *viewer { return posingIn(t, "slash", at) }

// posingIn starts the window on a movement, stopped at a time and posing,
// and puts every clip back when the test ends.
func posingIn(t *testing.T, motion string, at float64) *viewer {
	t.Helper()
	was := map[*pose.Action]pose.ClipState{}
	for _, a := range pose.Clips() {
		was[a] = a.State()
	}
	t.Cleanup(func() {
		for a, s := range was {
			a.SetState(s)
		}
	})
	v := &viewer{
		models:  []figure.Model{{Name: "Wayfarer", Body: pose.Standard}},
		motions: []string{motion},
	}
	v.start()
	v.jump(at)
	v.togglePose()
	if _, _, ok := v.editing(); !ok {
		t.Fatalf("not editing the %s", motion)
	}
	return v
}

// arm is the right arm's joint.
var arm = pose.JointNamed("ArmR")

func TestKeyingAPoseKeepsIt(t *testing.T) {
	v := posingSlash(t, 0.3)
	keys := len(pose.Slash.Keys)
	joints[arm].set(&v.posed.pose, 100)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	if len(pose.Slash.Keys) != keys+1 {
		t.Fatalf("%d keys, want %d", len(pose.Slash.Keys), keys+1)
	}
	// The window shows the keyed pose, with nothing left unkeyed.
	if got := joints[arm].value(&v.posed.pose); math.Abs(got-100) > 1e-9 {
		t.Errorf("the arm shows %v after keying, want 100", got)
	}
	if v.posed.pose != v.posed.from {
		t.Error("the keyed pose still shows as set by hand")
	}
	if got := v.anim.Pose(); math.Abs(joints[arm].value(&got)-100) > 1e-9 {
		t.Errorf("the movement plays the arm at %v, want 100", joints[arm].value(&got))
	}
	if !v.ed.dirty[pose.Slash] {
		t.Error("the slash is not marked unsaved")
	}
	// Undo takes the key away, and the arm set by hand comes back.
	v.undoOrRedo(false)
	if len(pose.Slash.Keys) != keys {
		t.Errorf("%d keys after undo, want %d", len(pose.Slash.Keys), keys)
	}
	if got := joints[arm].value(&v.posed.pose); math.Abs(got-100) > 1e-9 {
		t.Errorf("the arm set by hand did not come back on undo: %v", got)
	}
	v.posed.putBack(true)
	v.undoOrRedo(true)
	if len(pose.Slash.Keys) != keys+1 {
		t.Errorf("%d keys after redo, want %d", len(pose.Slash.Keys), keys+1)
	}
}

func TestARefusedChangeChangesNothing(t *testing.T) {
	v := posingSlash(t, 0.3)
	before := string(pose.WriteClip(pose.Slash))
	// Delete where there is no key.
	v.change("key deleted", func(a pose.Track, t float64, _ beneath) error {
		i, err := keyHere(a, t)
		if err != nil {
			return err
		}
		return a.DeleteKey(i)
	})
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "no key here") {
		t.Errorf("note %q", v.ed.note)
	}
	if string(pose.WriteClip(pose.Slash)) != before || len(v.ed.undo) != 0 || v.ed.dirty[pose.Slash] {
		t.Error("a refused change changed the clip or was kept to undo")
	}
}

func TestTheTimeHoldsWhileAPoseIsNotKeyed(t *testing.T) {
	v := posingSlash(t, 0.3)
	joints[arm].set(&v.posed.pose, 100)
	v.jump(0.4)
	v.followClock()
	if math.Abs(v.clock-0.3) > 1e-9 || joints[arm].value(&v.posed.pose) != 100 {
		t.Errorf("the time moved to %v and the arm is %v: the pose set by hand was lost", v.clock, joints[arm].value(&v.posed.pose))
	}
	// Once dropped, the time moves and the pose follows it.
	v.posed.putBack(true)
	v.jump(0.4)
	v.followClock()
	if math.Abs(v.clock-0.4) > 1e-9 || v.posed.pose != v.anim.Pose() {
		t.Errorf("the pose did not follow the time to %v", v.clock)
	}
}

func TestMovingAKeyTakesTheTimeWithIt(t *testing.T) {
	v := posingSlash(t, pose.Slash.Keys[1].At)
	from := pose.Slash.Keys[1].At
	v.moveKey(keyStep)
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if got := pose.Slash.Keys[1].At; math.Abs(got-(from+keyStep)) > 1e-9 {
		t.Errorf("the key is at %v, want %v", got, from+keyStep)
	}
	if _, at, _ := v.editing(); math.Abs(at-(from+keyStep)) > 1e-9 {
		t.Errorf("the time is at %v, not on the key", at)
	}
}

func TestSavingWritesTheClipForTheGame(t *testing.T) {
	v := posingSlash(t, 0.3)
	dir := t.TempDir()
	// A folder with only the effect settings: saving gives it every clip.
	b, _ := fs.ReadFile(data.Effects, "effects/impact.json")
	if err := os.MkdirAll(filepath.Join(dir, "effects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "effects", "impact.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })

	joints[arm].set(&v.posed.pose, 100)
	v.keyPose()
	v.save()
	if v.ed.noteBad || len(v.ed.dirty) != 0 {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	clips, err := pose.LoadClips(os.DirFS(filepath.Join(dir, "animation")))
	if err != nil {
		t.Fatalf("the saved folder does not load: %v", err)
	}
	got, want := string(pose.WriteClip(clips["slash"])), string(pose.WriteClip(pose.Slash))
	if got != want {
		t.Errorf("the saved slash differs from the one edited:\n%s", got)
	}
	// Leftovers of the safe write are gone.
	left, _ := filepath.Glob(filepath.Join(dir, "animation", ".saving-*"))
	if len(left) > 0 {
		t.Errorf("left %v", left)
	}
}

func TestSavingNeedsADataFolder(t *testing.T) {
	v := posingSlash(t, 0.3)
	devData = nil
	v.save()
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "-data") {
		t.Errorf("note %q", v.ed.note)
	}
}

func TestWholeFileSaveKeepsASymbolicLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	link := filepath.Join(dir, "clip.json")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := writeFileWhole(link, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("the clip link was replaced: %v, %v", info, err)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "new" {
		t.Fatalf("the linked clip contains %q, %v; want new", got, err)
	}
}

func TestTheMarksStopOnEachKey(t *testing.T) {
	v := posingSlash(t, 0.39)
	v.keyPose() // a key of the pose as it is, at 390 ms, between the slash's own
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if got := v.clip.nextMark(0.37, false); math.Abs(got-0.39) > 1e-9 {
		t.Errorf("] from 370 ms stops at %v, want the key at 0.39", got)
	}
	if got := v.clip.nextMark(0.40, true); math.Abs(got-0.39) > 1e-9 {
		t.Errorf("[ from 400 ms stops at %v, want the key at 0.39", got)
	}
}

func TestTheReadyStanceIsEditedAndSaved(t *testing.T) {
	v := posingIn(t, "ready", 0.5)
	if a, at, _ := v.editing(); a != pose.Ready || math.Abs(at-0.5) > 1e-9 {
		t.Fatalf("editing %v at %v, want Ready at 0.5", a.Name, at)
	}
	dir := t.TempDir()
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}

	// A breath in the middle of the loop: the arm a little lower.
	keys := len(pose.Ready.Keys)
	joints[arm].set(&v.posed.pose, 24)
	v.keyPose()
	if v.ed.noteBad || len(pose.Ready.Keys) != keys+1 {
		t.Fatalf("keying Ready: %s (%d keys)", v.ed.note, len(pose.Ready.Keys))
	}
	if got := joints[arm].value(&v.posed.pose); math.Abs(got-24) > 1e-9 {
		t.Errorf("the arm shows %v after keying, want 24", got)
	}
	// A stance has no hit and no phases to move.
	v.change("hit", func(a pose.Track, t float64, _ beneath) error { return a.A.SetHit(t) })
	if !v.ed.noteBad {
		t.Error("a hit was set on Ready")
	}
	v.save()
	if v.ed.noteBad || len(v.ed.dirty) != 0 {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	clips, err := pose.LoadClips(os.DirFS(filepath.Join(dir, "animation")))
	if err != nil {
		t.Fatalf("the saved folder does not load: %v", err)
	}
	if got, want := string(pose.WriteClip(clips["ready"])), string(pose.WriteClip(pose.Ready)); got != want {
		t.Errorf("the saved Ready differs from the one edited:\n%s", got)
	}
}

func TestTheReadyReadoutHasLoopTiming(t *testing.T) {
	v := posingIn(t, "ready", 0.5)
	words := v.clipWords()
	if len(words) != 2 || !strings.Contains(words[1], "loop 2400 ms; blend 150 ms; upper layer") {
		t.Fatalf("Ready readout: %q", words)
	}
	if strings.Contains(words[1], "hit") || strings.Contains(words[1], "strike") {
		t.Errorf("Ready readout gives action timing: %q", words[1])
	}
}

// The joints of rig v2 are keyed in the clip editor, in the clip's own
// keys and in its first-person block, and saved to the clip file.
func TestRigV2JointsAreKeyedAndSaved(t *testing.T) {
	v := posingSlash(t, 0.3)
	dir := t.TempDir()
	b, _ := fs.ReadFile(data.Effects, "effects/impact.json")
	if err := os.MkdirAll(filepath.Join(dir, "effects"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "effects", "impact.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })

	set := map[string]float64{"WristRoll": -65, "WristBend": 30, "ChestTwist": -20, "ShoulderFwdR": 15, "ForearmRoll": -40, "AutoBendOff": 1, "BladeEdgeR": 150}
	for name, val := range set {
		joints[pose.JointNamed(name)].set(&v.posed.pose, val)
	}
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	v.toggleTrack() // the first-person block
	joints[pose.JointNamed("WristRoll")].set(&v.posed.pose, 25)
	joints[pose.JointNamed("BladeEdgeR")].set(&v.posed.pose, -120)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused in first person: %s", v.ed.note)
	}
	v.save()
	if v.ed.noteBad {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	file, err := os.ReadFile(filepath.Join(dir, "animation", "slash.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := pose.ReadClip("slash.json", file)
	if err != nil {
		t.Fatal(err)
	}
	at := -1
	for i, k := range a.Keys {
		if math.Abs(k.At-0.3) < 1e-9 {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("no key at 300 ms in the saved file")
	}
	for name, want := range set {
		if got, ok := a.Keys[at].Value(pose.JointNamed(name)); !ok || math.Abs(got-want) > 1e-9 {
			t.Errorf("%s saved as %v, %v; want %v", name, got, ok, want)
		}
	}
	found, edge := false, false
	for _, k := range a.FP {
		if got, ok := k.Value(pose.JointNamed("WristRoll")); ok && got == 25 {
			found = true
		}
		if got, ok := k.Value(pose.JointNamed("BladeEdgeR")); ok && math.Abs(got+120) < 1e-9 {
			edge = true
		}
	}
	if !found || !edge {
		t.Errorf("the first-person WristRoll (%v) or BladeEdgeR (%v) was not saved", found, edge)
	}
	if !strings.Contains(string(file), `"WristRoll": -65`) {
		t.Errorf("the file does not name WristRoll:\n%s", file)
	}
}
