package datadir

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// copyData writes the built-in data files to a new folder, as design would
// copy the source's data folder.
func copyData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, src := range []fs.FS{data.Animation, data.Effects, data.Blending, data.Movement} {
		err := fs.WalkDir(src, ".", func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			b, err := fs.ReadFile(src, p)
			if err != nil {
				return err
			}
			to := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return err
			}
			return os.WriteFile(to, b, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// builtIn puts the built-in data back in use when a test ends.
func builtIn(t *testing.T) {
	t.Cleanup(func() {
		clips, err := pose.BuiltInClips()
		if err != nil {
			t.Fatal(err)
		}
		pose.UseClips(clips)
		if err := impact.UseBuiltIn(); err != nil {
			t.Fatal(err)
		}
		beasts, err := creature.ReadClips(nil, "")
		if err != nil {
			t.Fatal(err)
		}
		creature.UseClips(beasts)
		blend, err := pose.BuiltInBlending()
		if err != nil {
			t.Fatal(err)
		}
		pose.UseBlending(blend)
		fluidity.Use(nil)
	})
}

// change replaces text in a file of the folder.
// changeTrack makes the same change in the three clips of the combo
// (#243): the slash, the combo and the combo broken share their start,
// and a folder whose clips part before the split is refused.
func changeTrack(t *testing.T, dir, from, to string) {
	t.Helper()
	for _, f := range []string{"slash", "combo", "combo-broken"} {
		change(t, dir, "animation/"+f+".json", from, to)
	}
}

func change(t *testing.T, dir, file, from, to string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(file))
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), from, to, 1)
	if s == string(b) {
		t.Fatalf("%s: %q is not in it", file, from)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// settle looks at the folder twice, as two looks a moment apart: once to
// see the change, once to see it has stayed.
func settle(t *testing.T, d *Dir) (bool, error) {
	t.Helper()
	if read, err := d.Poll(Every); read || err != nil {
		t.Fatalf("read on the first look at a change: %v %v", read, err)
	}
	return d.Poll(Every)
}

func TestAChangedFileIsPlayedOnceItSettles(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if read, err := d.Poll(Every); read || err != nil {
		t.Fatalf("read with nothing changed: %v %v", read, err)
	}
	changeTrack(t, dir, `"hit_ms": 332`, `"hit_ms": 300`)
	change(t, dir, "effects/impact.json", `"shake_px": 2,`, `"shake_px": 3.5,`)
	read, err := settle(t, d)
	if !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if pose.Slash.Hit != 0.3 {
		t.Errorf("the slash's hit is at %v s, want 0.3", pose.Slash.Hit)
	}
	if impact.Feels[impact.Light].Shake != 3.5 {
		t.Errorf("the light shake is %v, want 3.5", impact.Feels[impact.Light].Shake)
	}
	if read, _ := d.Poll(Every); read {
		t.Error("read again with nothing changed")
	}
}

// checks/checks.json belongs to the playground. The game opens its -data
// folder with Open, so a mistake in that playground-only file must not stop
// the game or become a watched game-data error.
func TestTheGameIgnoresThePlaygroundChecksFile(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	path := filepath.Join(dir, "checks", "checks.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"not": "a checks file"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err != nil {
		t.Fatalf("the game's -data reader used the playground checks: %v", err)
	}
	if _, err := OpenPlayground(dir, nil); err == nil {
		t.Fatal("the playground accepted a malformed checks file")
	}
}

func TestAChangedFileIsFoundAmongManyEntries(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	// Put slash.json after the old 256-entry watcher limit. These files
	// are not clips, so they are valid neighbours of the clip files.
	for i := range 252 {
		name := filepath.Join(dir, "animation", fmt.Sprintf("%03d.note", i))
		if err := os.WriteFile(name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	changeTrack(t, dir, `"hit_ms": 332`, `"hit_ms": 300`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if pose.Slash.Hit != 0.3 {
		t.Errorf("the slash's hit is at %v s, want 0.3", pose.Slash.Hit)
	}
}

func TestAChangedSymbolicLinkTargetIsPlayed(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	path := filepath.Join(dir, "effects", "impact.json")
	target := filepath.Join(t.TempDir(), "impact.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	change(t, dir, "effects/impact.json", `"shake_px": 2,`, `"shake_px": 3.5,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if impact.Feels[impact.Light].Shake != 3.5 {
		t.Errorf("the light shake is %v, want 3.5", impact.Feels[impact.Light].Shake)
	}
}

// A creature's clip in its own folder is read, watched and played, by
// the game's attack too; a mistake in it names the file and keeps what
// was in use.
func TestACreaturesClipIsReadAndWatched(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	const file = "animation/cinderhound/lunge.json"
	change(t, dir, file, `"recover_ms": 400`, `"recover_ms": 500`)
	change(t, dir, file, `"ms": 2600,`, `"ms": 2700,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := creature.EmberLunge.RecoverEnd; got != 2.7 {
		t.Errorf("the Ember Lunge recovers at %v s, want 2.7", got)
	}
	change(t, dir, file, `"windup_ms": 800`, `"windup_ms": 300`)
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "cinderhound") || !strings.Contains(err.Error(), "lunge.json") || !strings.Contains(err.Error(), "400 ms") {
		t.Fatalf("got %v %v, want the telegraph rule naming lunge.json", read, err)
	}
	if creature.EmberLunge.RecoverEnd != 2.7 || creature.EmberLunge.WindUp != 0.8 {
		t.Errorf("a mistake changed the attack: %+v", creature.EmberLunge)
	}
}

// A creature folder may be a symbolic link, just as an individual data
// file may be. Changes to files through it are watched too.
func TestAChangedCreatureFolderSymbolicLinkIsPlayed(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	path := filepath.Join(dir, "animation", "cinderhound")
	target := filepath.Join(t.TempDir(), "cinderhound")
	if err := os.Rename(path, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	const file = "animation/cinderhound/lunge.json"
	change(t, dir, file, `"recover_ms": 400`, `"recover_ms": 500`)
	change(t, dir, file, `"ms": 2600,`, `"ms": 2700,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := creature.EmberLunge.RecoverEnd; got != 2.7 {
		t.Errorf("the Ember Lunge recovers at %v s, want 2.7", got)
	}
}

// Even an empty creature folder changes what ReadClips sees: a known one
// is missing its attack, and an unknown one is a naming mistake.
func TestAnEmptyCreatureFolderIsWatched(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "animation", "wolf"), 0o755); err != nil {
		t.Fatal(err)
	}
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "there is no creature called wolf") {
		t.Fatalf("got %v %v, want the empty unknown folder read and refused", read, err)
	}
}

func TestAMistakeKeepsWhatWasInUse(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	was, shake := pose.Slash.Hit, impact.Feels[impact.Light].Shake
	// A good effect change beside a bad clip: neither is put in use.
	change(t, dir, "effects/impact.json", `"shake_px": 2,`, `"shake_px": 3.5,`)
	change(t, dir, "animation/slash.json", `"hit_ms": 332`, `"hit_ms": 9999`)
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "slash.json") {
		t.Fatalf("got %v %v, want a mistake naming slash.json", read, err)
	}
	if pose.Slash.Hit != was || impact.Feels[impact.Light].Shake != shake {
		t.Errorf("half changed: hit %v, shake %v", pose.Slash.Hit, impact.Feels[impact.Light].Shake)
	}
	if read, err := d.Poll(Every); read || err != nil {
		t.Errorf("the same mistake read again: %v %v", read, err)
	}
	// Mending it puts both in use.
	change(t, dir, "animation/slash.json", `"hit_ms": 9999`, `"hit_ms": 300`)
	change(t, dir, "animation/combo.json", `"hit_ms": 332`, `"hit_ms": 300`)
	change(t, dir, "animation/combo-broken.json", `"hit_ms": 332`, `"hit_ms": 300`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read after the mend: %v %v", read, err)
	}
	if pose.Slash.Hit != 0.3 || impact.Feels[impact.Light].Shake != 3.5 {
		t.Errorf("after the mend: hit %v, shake %v", pose.Slash.Hit, impact.Feels[impact.Light].Shake)
	}
}

func TestAPartLeftOutComesFromTheProgram(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	changeTrack(t, dir, `"hit_ms": 332`, `"hit_ms": 300`)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pose.Slash.Hit != 0.3 {
		t.Fatalf("hit %v", pose.Slash.Hit)
	}
	if err := os.RemoveAll(filepath.Join(dir, "animation")); err != nil {
		t.Fatal(err)
	}
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if pose.Slash.Hit != 0.332 {
		t.Errorf("hit %v, want the built-in 0.332", pose.Slash.Hit)
	}
}

func TestOpenRefusesAMistake(t *testing.T) {
	builtIn(t)
	if _, err := Open(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a folder that is not there was opened")
	}
	dir := copyData(t)
	if err := os.Remove(filepath.Join(dir, "animation", "cast.json")); err != nil {
		t.Fatal(err)
	}
	was := pose.Slash.Hit
	changeTrack(t, dir, `"hit_ms": 332`, `"hit_ms": 300`)
	if _, err := Open(dir); err == nil || !strings.Contains(err.Error(), "cast") {
		t.Errorf("got %v, want a mistake about the missing cast", err)
	}
	if pose.Slash.Hit != was {
		t.Error("a folder with a mistake was put in use")
	}
}

func TestOtherFilesAreNotWatched(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "animation", "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "effects", "old.json"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	d.Poll(Every)
	if read, err := d.Poll(Every); read || err != nil {
		t.Errorf("a file that is not read made the folder be read again: %v %v", read, err)
	}
}

func TestTheViewmodelFileIsReadAndWatched(t *testing.T) {
	t.Cleanup(func() {
		s, _ := viewmodel.BuiltIn()
		viewmodel.Use(s)
	})
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "viewmodel"), 0o755); err != nil {
		t.Fatal(err)
	}
	s, _ := viewmodel.BuiltIn()
	s.Right.Scale = 1.5
	path := filepath.Join(dir, "viewmodel", "viewmodel.json")
	if err := os.WriteFile(path, viewmodel.Write(s), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := viewmodel.Tuned().Right.Scale; got != 1.5 {
		t.Fatalf("right scale %v after Open, want 1.5", got)
	}
	s.Right.Scale = 2
	if err := os.WriteFile(path, viewmodel.Write(s), 0o644); err != nil {
		t.Fatal(err)
	}
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := viewmodel.Tuned().Right.Scale; got != 2 {
		t.Errorf("right scale %v after a change, want 2", got)
	}
}

// The joints of rig v2 are read again from the folder like any other
// key, and a value out of a new joint's range is refused with a mistake
// naming the file and the joint, keeping what was in use.
func TestRigV2JointsAreReadAgain(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	// The slash's second key sets each already (#232): change their values.
	changeTrack(t, dir, `"WristRoll": 10,`, `"WristRoll": 40,`)
	changeTrack(t, dir, `"ChestTwist": 12,`, `"ChestTwist": -20,`)
	changeTrack(t, dir, `"ShoulderUpR": 15,`, `"ShoulderUpR": 10,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	k := pose.Slash.Keys[1]
	for name, want := range map[string]float64{"WristRoll": 40, "ChestTwist": -20, "ShoulderUpR": 10} {
		if v, ok := k.Value(pose.JointNamed(name)); !ok || v != want {
			t.Errorf("%s is %v, %v; want %v", name, v, ok, want)
		}
	}
	change(t, dir, "animation/slash.json", `"WristRoll": 40`, `"WristRoll": 95`)
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "slash.json") || !strings.Contains(err.Error(), "WristRoll") {
		t.Fatalf("got %v %v, want a mistake naming slash.json and WristRoll", read, err)
	}
	if v, _ := pose.Slash.Keys[1].Value(pose.JointNamed("WristRoll")); v != 40 {
		t.Errorf("after the mistake WristRoll is %v, want the last good 40", v)
	}
}

// BladeEdgeR (#220) is read again at a save, in the clip's keys and in
// its first-person block, and a value past its range keeps the last good
// clip with a mistake naming the joint.
func TestTheBladeEdgeIsReadAgain(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	// The second key, third person, and the second first-person key.
	changeTrack(t, dir, `"Wrist": 0,`, `"Wrist": 0, "BladeEdgeR": -150,`)
	changeTrack(t, dir, `"Wrist": -25,`, `"Wrist": -25, "BladeEdgeR": 70,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	j := pose.JointNamed("BladeEdgeR")
	if v, ok := pose.Slash.Keys[1].Value(j); !ok || math.Abs(v+150) > 1e-9 {
		t.Errorf("BladeEdgeR is %v, %v; want -150", v, ok)
	}
	found := false
	for _, k := range pose.Slash.FP {
		if v, ok := k.Value(j); ok && math.Abs(v-70) < 1e-9 {
			found = true
		}
	}
	if !found {
		t.Error("the first-person BladeEdgeR was not read")
	}
	change(t, dir, "animation/slash.json", `"BladeEdgeR": -150`, `"BladeEdgeR": -181`)
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "BladeEdgeR") {
		t.Fatalf("got %v %v, want a mistake naming BladeEdgeR", read, err)
	}
	if v, _ := pose.Slash.Keys[1].Value(j); math.Abs(v+150) > 1e-9 {
		t.Errorf("after the mistake BladeEdgeR is %v, want the last good -150", v)
	}
}

// The effect numbers moved out of the code (#207) are read again on a
// save as impact.json is; a mistake in them keeps the last good ones; and
// a folder made before vfx.json existed still plays, with the built-in
// one.
func TestVFXIsReadAgainOnASave(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	change(t, dir, "effects/vfx.json", `"side_hz": 23`, `"side_hz": 11`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := impact.TunedVFX().Shake.SideHz; got != 11 {
		t.Errorf("side_hz %v, want 11", got)
	}
	change(t, dir, "effects/vfx.json", `"flash_white_share": 0.8`, `"flash_white_share": 2`)
	read, err := settle(t, d)
	if !read || err == nil || !strings.Contains(err.Error(), "vfx.json") || !strings.Contains(err.Error(), "target.flash_white_share") {
		t.Fatalf("got %v %v, want the mistake naming vfx.json", read, err)
	}
	if v := impact.TunedVFX(); v.Shake.SideHz != 11 || v.Target.FlashWhiteShare != 0.8 {
		t.Errorf("a mistake changed what is in use: %+v", v)
	}

	old := copyData(t)
	if err := os.Remove(filepath.Join(old, "effects", "vfx.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(old); err != nil {
		t.Fatalf("a folder with no vfx.json: %v", err)
	}
	if got := impact.TunedVFX().Shake.SideHz; got != 23 {
		t.Errorf("side_hz %v, want the built-in 23", got)
	}
}

// The blending file (#202) is read from the folder and read again when it
// is saved; a mistake in it keeps what was in use, and a mask or a
// crossfade may name only the clips the folder has.
func TestTheBlendingFileIsReadAndWatched(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := pose.Crossfade("slash", "slash"); got != 0.1 {
		t.Fatalf("slash to slash takes %v s, want the file's 0.1", got)
	}
	change(t, dir, "blending/blending.json", `{"from": "slash", "to": "slash", "ms": 100}`, `{"from": "slash", "to": "slash", "ms": 40}`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := pose.Crossfade("slash", "slash"); got != 0.04 {
		t.Errorf("slash to slash takes %v s, want 0.04", got)
	}
	change(t, dir, "blending/blending.json", `"torso": 1,`, `"torso": 0.5,`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := pose.MaskWeight("slash", "torso"); got != 0.5 {
		t.Errorf("the torso's weight is %v, want 0.5", got)
	}
	change(t, dir, "blending/blending.json", `"head": 1`, `"head": 2`)
	if read, err := settle(t, d); !read || err == nil || !strings.Contains(err.Error(), "head is 2") {
		t.Fatalf("a weight of 2 was not refused: %v %v", read, err)
	}
	if got := pose.MaskWeight("slash", "torso"); got != 0.5 {
		t.Errorf("after a mistake the torso's weight is %v, want 0.5 still", got)
	}
	change(t, dir, "blending/blending.json", `"head": 2`, `"head": 1`)
	change(t, dir, "blending/blending.json", `{"from": "slash", "to": "slash", "ms": 40}`, `{"from": "wave", "to": "slash", "ms": 40}`)
	if read, err := settle(t, d); !read || err == nil || !strings.Contains(err.Error(), `"wave"`) {
		t.Fatalf("a clip the folder has not got was not refused: %v %v", read, err)
	}
}

// The movement values (#235) are read from the folder and read again when
// the file is saved; a mistake keeps what was in use, and the blows'
// windows are checked against the folder's clips.
func TestTheFluidityFileIsReadAndWatched(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	d, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := fluidity.Tuned().Combo.BufferMS; got != 140 {
		t.Fatalf("combo.buffer_ms is %v, want the file's 140", got)
	}
	change(t, dir, fluidity.File, `"buffer_ms": 140`, `"buffer_ms": 100`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	if got := fluidity.Tuned().Combo.BufferMS; got != 100 {
		t.Errorf("combo.buffer_ms is %v, want 100", got)
	}
	change(t, dir, fluidity.File, `"next_blow_ms": 140`, `"next_blow_ms": -1`)
	if read, err := settle(t, d); !read || err == nil || !strings.Contains(err.Error(), "buffer.next_blow_ms is -1") {
		t.Fatalf("a buffer of -1 was not refused: %v %v", read, err)
	}
	if got := fluidity.Tuned().Combo.BufferMS; got != 100 {
		t.Errorf("after a mistake combo.buffer_ms is %v, want 100 still", got)
	}
	change(t, dir, fluidity.File, `"next_blow_ms": -1`, `"next_blow_ms": 140`)
	// A cancel that opens at 335 ms is after the built-in slash's hit
	// (332), and before the hit of a slash in the folder that hits at 340.
	change(t, dir, fluidity.File, `"slash_open_ms": 420`, `"slash_open_ms": 335`)
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("not read: %v %v", read, err)
	}
	changeTrack(t, dir, `"hit_ms": 332`, `"hit_ms": 340`)
	if read, err := settle(t, d); !read || err == nil || !strings.Contains(err.Error(), "cancel.slash_open_ms is 335") {
		t.Fatalf("a cancel before the folder's slash's hit was not refused: %v %v", read, err)
	}
}

// slashVersion gives the slash's clip file as a version would hold it,
// with the arm at the hit key turned to 33°.
func slashVersion(t *testing.T) []byte {
	t.Helper()
	a, err := pose.ReadClip("slash.json", pose.WriteClip(pose.Slash))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.KeyJoint(a.KeyAt(a.Hit), pose.JointNamed("ArmR"), 33, pose.Pose{}); err != nil {
		t.Fatal(err)
	}
	return pose.WriteClip(a)
}

// A folder whose animation folder holds versions alone plays the built-in
// clips. The game leaves versions out, even a broken one; the playground
// puts them in use as movements, with -clip's beside them, and a version
// saved into the folder is read from there.
func TestVersionsInADataFolder(t *testing.T) {
	builtIn(t)
	t.Cleanup(func() { _ = pose.UseVersions(nil) })
	was := string(pose.WriteClip(pose.Slash))
	dir := t.TempDir()
	anim := filepath.Join(dir, "animation")
	if err := os.MkdirAll(anim, 0o755); err != nil {
		t.Fatal(err)
	}
	v2 := slashVersion(t)
	if err := os.WriteFile(filepath.Join(anim, "slash_v2.json"), v2, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err != nil {
		t.Fatalf("the game's reader refused a folder of versions: %v", err)
	}
	if string(pose.WriteClip(pose.Slash)) != was || pose.Motions["slash_v2"].Act != nil {
		t.Fatal("the game's reader played the version")
	}
	extra, err := pose.ReadVersion("slash_v3.json", "slash", v2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenPlayground(dir, map[string]*pose.Action{"slash_v3": extra, "slash_v2": extra}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"slash_v2", "slash_v3"} {
		if a := pose.Motions[n].Act; a == nil || a.Version != n {
			t.Errorf("%s is not a movement", n)
		}
	}
	if string(pose.WriteClip(pose.Slash)) != was {
		t.Error("the playground's reader changed the slash")
	}
	broken := []byte(strings.Replace(string(v2), `"layer": "upper"`, `"layer": "sideways"`, 1))
	if err := os.WriteFile(filepath.Join(anim, "slash_bad.json"), broken, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir); err != nil {
		t.Errorf("a broken version stopped the game's reader: %v", err)
	}
	if _, err := OpenPlayground(dir, nil); err == nil || !strings.Contains(err.Error(), "slash_bad.json") {
		t.Errorf("the playground took a broken version: %v", err)
	}
}

// A watched file may change from a version to a new movement with the same
// name, and back. Each settled, valid file replaces the old kind completely.
func TestAChangedFileCanSwitchBetweenVersionAndMove(t *testing.T) {
	builtIn(t)
	if err := pose.UseVersions(nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pose.UseVersions(nil) })
	dir := copyData(t)
	path := filepath.Join(dir, "animation", "slash_review.json")
	version := slashVersion(t)
	if err := os.WriteFile(path, version, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := OpenPlayground(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a := pose.Motions["slash_review"].Act; a == nil || a.Version != "slash_review" {
		t.Fatalf("the initial version is not in use: %+v", pose.Motions["slash_review"])
	}

	move := []byte(strings.Replace(string(version), `"action": "slash"`, `"action": "slash_review"`, 1))
	if err := os.WriteFile(path, move, 0o644); err != nil {
		t.Fatal(err)
	}
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("the replacement movement was not read: %v %v", read, err)
	}
	if m, ok := pose.Motions["slash_review"]; !ok || m.Act != pose.Moves["slash_review"] || m.Act == nil || m.Act.Version != "" {
		t.Fatalf("the replacement movement is not in use: %+v", m)
	}
	if pose.Versions["slash_review"] != nil {
		t.Fatal("the old version stayed in use beside the replacement movement")
	}

	if err := os.WriteFile(path, version, 0o644); err != nil {
		t.Fatal(err)
	}
	if read, err := settle(t, d); !read || err != nil {
		t.Fatalf("the replacement version was not read: %v %v", read, err)
	}
	if a := pose.Motions["slash_review"].Act; a == nil || a.Version != "slash_review" || pose.Moves["slash_review"] != nil {
		t.Fatalf("the replacement version is not in use: %+v", pose.Motions["slash_review"])
	}
}

// Read reads a folder for comparing without putting anything in use.
func TestReadPutsNothingInUse(t *testing.T) {
	builtIn(t)
	dir := copyData(t)
	was := string(pose.WriteClip(pose.Slash))
	path := filepath.Join(dir, "animation", "slash.json")
	if err := os.WriteFile(path, slashVersion(t), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := set.Clips["slash"].Keys[set.Clips["slash"].KeyAt(pose.Slash.Hit)].Value(pose.JointNamed("ArmR")); got != 33 {
		t.Errorf("the folder's slash has the arm at %v", got)
	}
	if string(pose.WriteClip(pose.Slash)) != was {
		t.Error("Read put the folder's slash in use")
	}
}
