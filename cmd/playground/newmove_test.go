package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// withNewMove makes a data folder with a new movement, wave, made by -new,
// reads it as -data does, and puts the built-in clips back when the test
// ends.
func withNewMove(t *testing.T) string {
	t.Helper()
	t.Cleanup(func() {
		devData = nil
		builtIn, err := pose.BuiltInClips()
		if err != nil {
			t.Fatal(err)
		}
		pose.UseClips(builtIn)
	})
	dir := t.TempDir()
	path, err := newMoveFile(dir, "wave")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "animation", "wave.json") {
		t.Errorf("made %s", path)
	}
	d, err := datadir.Open(dir)
	if err != nil {
		t.Fatalf("the folder -new made does not read: %v", err)
	}
	devData = d
	return dir
}

func TestNewMakesAMovementToKey(t *testing.T) {
	dir := withNewMove(t)
	wave := pose.Moves["wave"]
	if wave == nil || !wave.NoHit || wave.Length() != newMoveLength {
		t.Fatalf("the new movement: %+v", wave)
	}
	if _, listed := pose.Motions["wave"]; !listed {
		t.Error("the new movement is not listed")
	}
	// Every built-in clip came with it, as the folder is read whole.
	for name := range pose.Clips() {
		if _, err := os.Stat(filepath.Join(dir, "animation", name+".json")); err != nil {
			t.Errorf("no %s.json: %v", name, err)
		}
	}
	if _, err := newMoveFile(dir, "wave"); err == nil || !strings.Contains(err.Error(), "there already") {
		t.Errorf("made again: %v", err)
	}
	for _, name := range []string{"slash", "walk", "Wave", ""} {
		if _, err := newMoveFile(dir, name); err == nil {
			t.Errorf("made a movement called %q", name)
		}
	}
}

func TestANewMovementIsPlayedSteppedAndEdited(t *testing.T) {
	withNewMove(t)
	wave := pose.Moves["wave"]
	v := posingIn(t, "wave", 0.5)
	if a, at, _ := v.editing(); a != wave || math.Abs(at-0.5) > 1e-9 {
		t.Fatalf("editing %v at %v, want the wave at 0.5", a, at)
	}
	if phase, hit := v.clip.phaseAt(0.5); phase != "move" || hit {
		t.Errorf("at 500 ms: %q, hit %v; want move", phase, hit)
	}
	// Its marks are its start and end: it has no phases or hit.
	if got := v.clip.marks(); len(got) != 2 || got[0] != 0 || got[1] != newMoveLength {
		t.Errorf("marks %v, want the start and the end", got)
	}
	if _, _, err := v.clip.timeNamed("windup"); err == nil || !strings.Contains(err.Error(), "does not hit") {
		t.Errorf("-at windup: %v", err)
	}
	if at, _, err := v.clip.timeNamed("end"); err != nil || at != newMoveLength {
		t.Errorf("-at end: %v, %v", at, err)
	}
	// Key the arm up in the middle.
	joints[arm].set(&v.posed.pose, 120)
	v.keyPose()
	if v.ed.noteBad || len(wave.Keys) != 3 {
		t.Fatalf("keyed: %q, %d keys", v.ed.note, len(wave.Keys))
	}
	if got := joints[arm].value(posePtr(v.anim.Pose())); math.Abs(got-120) > 1e-6 {
		t.Errorf("the body shows ArmR %v, want the key's 120", got)
	}
	// Stepping on from the key reaches the end exactly.
	at := 0.5
	for i := 0; i < 200 && at < newMoveLength-nearly; i++ {
		at = v.clip.stepFrom(at, false)
	}
	if math.Abs(at-newMoveLength) > 1e-9 {
		t.Errorf("stepping stops at %v, want the end", at)
	}
	// The phases cannot be moved; the end can, into the rest after it.
	v.change("hit", func(a *pose.Action, t float64, _ pose.Pose) error { return a.SetHit(t) })
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "does not hit") {
		t.Errorf("moving the hit: %q", v.ed.note)
	}
	v.jump(newMoveLength + 0.3)
	v.repose()
	v.changeIn(true, "the action ends here", func(a *pose.Action, t float64, _ pose.Pose) error { return a.EndAt(t) })
	if v.ed.noteBad || math.Abs(wave.Length()-1.3) > 1e-9 {
		t.Fatalf("made longer: %q, length %v", v.ed.note, wave.Length())
	}
	// Hold: the last pose stays through the rest.
	v.changeIn(true, "hold changed", func(a *pose.Action, _ float64, _ pose.Pose) error { return a.SetHold(!a.Hold) })
	if v.ed.noteBad || !wave.Hold {
		t.Fatalf("hold: %q", v.ed.note)
	}
	v.jump(wave.Length() + 0.2)
	if phase, _ := v.clip.phaseAt(v.clock); phase != "held" {
		t.Errorf("after the end: %q, want held", phase)
	}
	held := v.anim.Pose()
	v.jump(wave.Length() - 0.0001)
	if got, want := joints[arm].value(&held), joints[arm].value(posePtr(v.anim.Pose())); math.Abs(got-want) > 0.01 {
		t.Errorf("held ArmR %v, want the end's %v", got, want)
	}
	// The next playing starts afresh, from standing.
	start, _ := v.clip.cycle(v.clock)
	v.jump(start + v.clip.length() + 0.01)
	if phase, _ := v.clip.phaseAt(v.clock); phase != "move" {
		t.Errorf("the next playing: %q, want move", phase)
	}
	// Undo takes the hold back, and Ctrl S saves the clip for the game.
	v.undoOrRedo(false)
	if wave.Hold {
		t.Error("undo leaves the hold")
	}
	v.save()
	if v.ed.noteBad {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	clips, err := pose.LoadClips(os.DirFS(filepath.Join(devData.Path(), "animation")))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(pose.WriteClip(clips["wave"])), string(pose.WriteClip(wave)); got != want {
		t.Errorf("saved:\n%s\nwant:\n%s", got, want)
	}
}

func posePtr(p pose.Pose) *pose.Pose { return &p }

func TestATakenAwayMovementGoesFromTheList(t *testing.T) {
	withNewMove(t)
	v := posingIn(t, "wave", 0.5)
	builtIn, err := pose.BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	pose.UseClips(builtIn) // as when wave.json is taken away and the folder read again
	v.personReloaded()
	if got := v.motions[v.motion]; got != "stand" || v.posed.on {
		t.Errorf("showing %q, posing %v; want stand", got, v.posed.on)
	}
}
