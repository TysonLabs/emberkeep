package main

import (
	"flag"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// versionFile gives the slash's clip file with the arm at its hit key
// turned to 33°.
func versionFile(t *testing.T) []byte {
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

// writeFile writes a file, making its folder.
func writeFile(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// useVersion puts a version of the slash in use for a test.
func useVersion(t *testing.T, name string) {
	t.Helper()
	a, err := pose.ReadVersion(name+".json", "slash", versionFile(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := pose.UseVersions(map[string]*pose.Action{name: a}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pose.UseVersions(nil) })
}

// -clip names a version after its file when the file is named as one, and
// otherwise CLIP_v2 or the next free; it refuses a file of another clip.
func TestClipFlagsNameTheirVersions(t *testing.T) {
	dir := t.TempDir()
	v2 := versionFile(t)
	writeFile(t, filepath.Join(dir, "slash_rekey.json"), v2)
	writeFile(t, filepath.Join(dir, "draft", "slash.json"), v2)
	vs, said, err := readClipFlags([]string{"slash=" + filepath.Join(dir, "slash_rekey.json"), "slash=" + filepath.Join(dir, "draft", "slash.json")}, map[string]bool{"slash_v2": true})
	if err != nil {
		t.Fatal(err)
	}
	if vs["slash_rekey"] == nil || vs["slash_v3"] == nil || len(vs) != 2 {
		t.Errorf("named %v", said)
	}
	for _, bad := range []string{"slash", "chop=" + filepath.Join(dir, "slash_rekey.json"), "walk=" + filepath.Join(dir, "slash_rekey.json"), "slash=" + filepath.Join(dir, "none.json")} {
		if _, _, err := readClipFlags([]string{bad}, nil); err == nil {
			t.Errorf("-clip %s was taken", bad)
		}
	}
}

// Saving a version writes its own file, and only it, into a folder of
// versions; saving a clip there writes every clip, as the folder's clips
// are read whole. The saved folder reads back.
func TestSavingAVersionWritesItsOwnFile(t *testing.T) {
	useVersion(t, "slash_v2")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "animation", "slash_v2.json"), versionFile(t))
	d, err := datadir.OpenPlayground(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	t.Cleanup(func() { devData = nil })
	v := posingIn(t, "slash_v2", 0.332)
	joints[arm].set(&v.posed.pose, 50)
	v.keyPose()
	v.save()
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "animation", "*.json"))
	if len(files) != 1 || filepath.Base(files[0]) != "slash_v2.json" {
		t.Fatalf("saved %v", files)
	}
	b, _ := os.ReadFile(files[0])
	a, err := pose.ReadVersion("slash_v2.json", "slash", b)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := a.Keys[a.KeyAt(0.332)].Value(arm); got != 50 {
		t.Errorf("the saved version's arm is %v", got)
	}
	if got, _ := pose.Slash.Keys[pose.Slash.KeyAt(0.332)].Value(arm); got == 50 {
		t.Error("the slash was changed with its version")
	}
	// A clip saved into a folder of versions brings every clip.
	v = posingIn(t, "slash", 0.332)
	joints[arm].set(&v.posed.pose, 40)
	v.keyPose()
	v.save()
	files, _ = filepath.Glob(filepath.Join(dir, "animation", "*.json"))
	if v.ed.noteBad || len(files) != len(pose.AllClips())+1 {
		t.Errorf("%s; %d files", v.ed.note, len(files))
	}
	if _, err := datadir.Read(dir); err != nil {
		t.Errorf("the saved folder does not read: %v", err)
	}
}

// compareFor starts a compare view of the slash with a version, at a time.
func compareFor(t *testing.T, at float64, mode string) *viewer {
	t.Helper()
	useVersion(t, "slash_v2")
	v := posingIn(t, "slash", at)
	v.togglePose()
	if err := v.startCompare(compareOptions{motion: "slash_v2", mode: mode}); err != nil {
		t.Fatal(err)
	}
	return v
}

// B plays its own clip at A's time; A's state comes back after, the same.
func TestTheCompareViewPlaysBAtAsTime(t *testing.T) {
	v := compareFor(t, 0.332, "")
	aClip, aPose := v.clip, v.anim.Pose()
	var bPose pose.Pose
	var bAct *pose.Action
	v.followB()
	v.asB(func() { bPose, bAct = v.anim.Pose(), v.clip.m.Act })
	if v.clip != aClip || v.anim.Pose() != aPose {
		t.Fatal("A's state changed after B's")
	}
	if bAct == nil || bAct.Version != "slash_v2" {
		t.Fatalf("B plays %v", bAct)
	}
	if math.Abs(bPose.Arm[0]-aPose.Arm[0]) < 0.1 {
		t.Errorf("at the hit B's arm is %v, A's %v: the version is not shown", bPose.Arm[0], aPose.Arm[0])
	}
	// The time moves: B follows.
	v.jump(0.5)
	v.followB()
	var bClock float64
	v.asB(func() { bClock = v.clock; bPose = v.anim.Pose() })
	mo := v.cmp.b.clip.at(0.5)
	want := mo.anim.Pose()
	if bClock != 0.5 || bPose != want {
		t.Error("B is not at A's time")
	}
	if phase, hit := v.phaseB(); phase == "" || hit {
		t.Errorf("B at 500 ms: %q, HIT %v", phase, hit)
	}
	if a, b := v.compareWords(); !strings.HasPrefix(a, "A: slash") || !strings.HasPrefix(b, "B: slash_v2") {
		t.Errorf("labels %q, %q", a, b)
	}
}

// Comparing a data folder puts its clips in use for B alone.
func TestComparingADataFolderPlaysItsClipsForBAlone(t *testing.T) {
	dir := t.TempDir()
	for _, src := range []fs.FS{data.Animation, data.Blending} {
		_ = fs.WalkDir(src, ".", func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			b, _ := fs.ReadFile(src, p)
			writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
			return nil
		})
	}
	writeFile(t, filepath.Join(dir, "animation", "slash.json"), versionFile(t))
	v := posingIn(t, "slash", 0.332)
	v.togglePose()
	was := string(pose.WriteClip(pose.Slash))
	if err := v.startCompare(compareOptions{data: dir}); err != nil {
		t.Fatal(err)
	}
	v.followB()
	var bPose pose.Pose
	v.asB(func() { bPose = v.anim.Pose() })
	if string(pose.WriteClip(pose.Slash)) != was {
		t.Fatal("B's folder stayed in use after B")
	}
	if math.Abs(bPose.Arm[0]-v.anim.Pose().Arm[0]) < 0.1 {
		t.Error("B does not play the folder's slash")
	}
}

// Comparing the same version in two data folders swaps that version's
// clip for B, then restores A's version after B is drawn.
func TestComparingADataFolderPlaysItsVersionForBAlone(t *testing.T) {
	useVersion(t, "slash_v2")
	a := pose.Versions["slash_v2"]
	aAt := a.KeyAt(a.Hit)
	aArm, _ := a.Keys[aAt].Value(pose.JointNamed("ArmR"))

	b, err := pose.ReadVersion("slash_v2.json", "slash", versionFile(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.KeyJoint(b.KeyAt(b.Hit), pose.JointNamed("ArmR"), 55, pose.Pose{}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "animation", "slash_v2.json"), pose.WriteClip(b))

	v := posingIn(t, "slash_v2", 0.332)
	v.togglePose()
	if err := v.startCompare(compareOptions{data: dir}); err != nil {
		t.Fatal(err)
	}
	v.followB()
	var bArm float64
	v.asB(func() { bArm = v.anim.Pose().Arm[0] })
	if math.Abs(bArm-pose.Joints[pose.JointNamed("ArmR")].ToInner(55)) > 1e-6 {
		t.Errorf("B's version arm is %v, want the folder's 55 degrees", bArm)
	}
	if got, _ := a.Keys[a.KeyAt(a.Hit)].Value(pose.JointNamed("ArmR")); got != aArm {
		t.Errorf("B's folder stayed in use: A's version arm is %v, want %v", got, aArm)
	}
}

// Side by side, A has the left half and B the right, or with both views
// the top and the bottom; overlaid, both have the whole window and B is a
// ghost at half strength.
func TestTheCompareRegions(t *testing.T) {
	whole := rl.NewRectangle(0, 0, 1000, 600)
	a, b := compareRegions(whole, thirdView, compareSide)
	if a != rl.NewRectangle(0, 0, 500, 600) || b != rl.NewRectangle(500, 0, 500, 600) {
		t.Errorf("side by side: %v %v", a, b)
	}
	a, b = compareRegions(whole, bothView, compareSide)
	if a != rl.NewRectangle(0, 0, 1000, 300) || b != rl.NewRectangle(0, 300, 1000, 300) {
		t.Errorf("both views: %v %v", a, b)
	}
	a, b = compareRegions(whole, firstView, compareOverlay)
	if a != whole || b != whole {
		t.Errorf("overlaid: %v %v", a, b)
	}
	if ghostTint(true).A != 128 || ghostTint(false) != rl.White {
		t.Error("the ghost is not at half strength")
	}
	v := compareFor(t, 0.2, "overlay")
	if v.cmp.mode != compareOverlay {
		t.Error("-compare-mode overlay")
	}
	v.toggleCompare()
	if v.cmp.mode != compareSide {
		t.Error("Shift C")
	}
}

// The compare options go with a movement and the window's pictures, not
// with a sheet or -check; a mode needs something to compare.
func TestCompareOptions(t *testing.T) {
	for _, c := range []struct {
		o      compareOptions
		motion string
		given  []string
		ok     bool
	}{
		{compareOptions{motion: "slash_v2"}, "slash", []string{"snap", "at"}, true},
		{compareOptions{data: "x", mode: "overlay"}, "slash", []string{"frames-out"}, true},
		{compareOptions{motion: "slash_v2"}, "", nil, false},
		{compareOptions{motion: "slash_v2"}, "slash", []string{"out"}, false},
		{compareOptions{motion: "slash_v2"}, "slash", []string{"check"}, false},
		{compareOptions{mode: "overlay"}, "slash", nil, false},
	} {
		if err := checkCompareOptions(c.o, c.motion, c.given); (err == nil) != c.ok {
			t.Errorf("%+v %q %v: %v", c.o, c.motion, c.given, err)
		}
	}
	v := posingIn(t, "slash", 0.2)
	for _, o := range []compareOptions{{motion: "nothing"}, {motion: "slash", mode: "under"}, {data: t.TempDir() + "/none"}} {
		if err := v.startCompare(o); err == nil {
			t.Errorf("%+v was taken", o)
		}
	}
}

// headlessData gives a -data folder with every clip, in use for a test.
func headlessData(t *testing.T) string {
	t.Helper()
	was := map[*pose.Action]pose.ClipState{}
	for _, a := range pose.AllClips() {
		was[a] = a.State()
	}
	t.Cleanup(func() {
		for a, s := range was {
			a.SetState(s)
		}
		devData = nil
	})
	dir := t.TempDir()
	_ = fs.WalkDir(data.Animation, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, _ := fs.ReadFile(data.Animation, p)
		writeFile(t, filepath.Join(dir, filepath.FromSlash(p)), b)
		return nil
	})
	d, err := datadir.OpenPlayground(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	devData = d
	return dir
}

// readSaved reads the slash saved in a data folder.
func readSaved(t *testing.T, dir string) *pose.Action {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "animation", "slash.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := pose.ReadClip("slash.json", b)
	if err != nil {
		t.Fatalf("the saved slash does not read: %v", err)
	}
	return a
}

// The headless changes go through the window's editor and are saved:
// joints set in a key, a key added that holds the pose, moved, eased with
// a curve, deleted; the first-person keys too.
func TestHeadlessChangesAreSaved(t *testing.T) {
	dir := headlessData(t)
	hit := pose.Slash.KeyAt(0.332)
	// Adding a key holds the pose: the slash at 380 ms is as it was.
	before := posingIn(t, "slash", 0.38).posed.pose
	if _, err := runEdits([]keyEdit{{op: "add-key", clip: "slash", ms: 380}}, "1"); err != nil {
		t.Fatal(err)
	}
	if pose.Slash.KeyAt(0.38) < 0 {
		t.Fatal("no key added")
	}
	after := posingIn(t, "slash", 0.38).posed.pose
	for j := range pose.Joints {
		if d := math.Abs(pose.Joints[j].Value(&after) - pose.Joints[j].Value(&before)); d > 1e-6 {
			t.Errorf("adding a key moved %s by %v", pose.Joints[j].Name, d)
		}
	}
	edits := []keyEdit{
		{op: "set-key", clip: "slash", ms: 332, arg: "WristBend=-30,ElbowR=10"},
		{op: "move-key", clip: "slash", ms: 380, arg: "390"},
		{op: "ease", clip: "slash", ms: 390, arg: "curve"},
		{op: "curve", clip: "slash", ms: 390, arg: "0.1,0.9,0.2,1"},
		{op: "set-key", clip: "slash", fp: true, ms: 332, arg: "ElbowR=20,R_forward=0.05"},
	}
	said, err := runEdits(edits, "1")
	if err != nil {
		t.Fatal(err)
	}
	if len(said) != len(edits)+1 || !strings.Contains(said[len(said)-1], "saved") {
		t.Errorf("said %q", said)
	}
	a := readSaved(t, dir)
	k := a.Keys[hit]
	if v, _ := k.Value(pose.JointNamed("WristBend")); math.Abs(v+30) > 1e-9 {
		t.Errorf("WristBend %v", v)
	}
	if v, _ := k.Value(pose.JointNamed("ElbowR")); v != 10 {
		t.Errorf("ElbowR %v", v)
	}
	i := a.KeyAt(0.39)
	if i < 0 || a.Keys[i].Ease != pose.Curve || a.Keys[i].Handles != [4]float64{0.1, 0.9, 0.2, 1} || a.KeyAt(0.38) >= 0 {
		t.Fatalf("the added key: %d", i)
	}
	fp := a.Track(true).Keys()[a.Track(true).KeyAt(0.332)]
	if v, _ := fp.Value(pose.JointNamed("ElbowR")); v != 20 {
		t.Errorf("first-person ElbowR %v", v)
	}
}

// The last key is editable even though the window clock calls the exact end
// of an action its rest and wraps the exact end of a stance to its start.
func TestHeadlessCanSetTheLastKey(t *testing.T) {
	headlessData(t)
	edits := []keyEdit{
		{op: "set-key", clip: "ready", ms: pose.Ready.Length() * 1000, arg: "ArmR=31"},
		{op: "set-key", clip: "slash", ms: pose.Slash.Length() * 1000, arg: "ArmR=32"},
	}
	if _, err := runEdits(edits, "1"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		a    *pose.Action
		want float64
	}{{pose.Ready, 31}, {pose.Slash, 32}} {
		last := c.a.Keys[len(c.a.Keys)-1]
		if got, _ := last.Value(pose.JointNamed("ArmR")); got != c.want {
			t.Errorf("%s's last key ArmR is %v, want %v", c.a.Name, got, c.want)
		}
	}
}

// A refused change says why and saves nothing: past a joint's limits, a
// key that is there, no key, the first key, a curve past its limits, a
// time outside the clip, a clip that is not there.
func TestARefusedHeadlessChangeSavesNothing(t *testing.T) {
	dir := headlessData(t)
	path := filepath.Join(dir, "animation", "slash.json")
	was, _ := os.ReadFile(path)
	for _, c := range []struct {
		e    keyEdit
		says string
	}{
		{keyEdit{op: "set-key", clip: "slash", ms: 332, arg: "WristBend=-300"}, "past its limits"},
		{keyEdit{op: "set-key", clip: "slash", ms: 332, arg: "Nothing=3"}, "the joints here are"},
		{keyEdit{op: "add-key", clip: "slash", ms: 332}, "a key is already at 332 ms"},
		{keyEdit{op: "delete-key", clip: "slash", ms: 333}, "no key here"},
		{keyEdit{op: "delete-key", clip: "slash", ms: 0}, "the first key stays"},
		{keyEdit{op: "curve", clip: "slash", ms: 332, arg: "0.1,3,0.2,1"}, "from -1 to 2"},
		{keyEdit{op: "ease", clip: "slash", ms: 332, arg: "wobbly"}, "in-out, linear"},
		{keyEdit{op: "set-key", clip: "slash", ms: 9000, arg: "ElbowR=1"}, "not a time of the clip"},
		{keyEdit{op: "add-key", clip: "nothing", ms: 10}, "no clip called"},
		{keyEdit{op: "set-key", clip: "slash", fp: true, ms: 332, arg: "KneeR=10"}, "the joints here are"},
	} {
		// A good change first: it is not saved either.
		_, err := runEdits([]keyEdit{{op: "set-key", clip: "slash", ms: 332, arg: "ElbowR=11"}, c.e}, "1")
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), "nothing was saved") {
			t.Errorf("%+v: %v, want %q", c.e, err, c.says)
		}
		if now, _ := os.ReadFile(path); string(now) != string(was) {
			t.Fatalf("%+v: the file changed", c.e)
		}
	}
}

// The options read the clip, the time and what follows; -set-key takes its
// joints as the next words too.
func TestReadingHeadlessOptions(t *testing.T) {
	var edits []keyEdit
	fs := flag.NewFlagSet("playground", flag.ContinueOnError)
	data := fs.String("data", "", "")
	addEditFlags(fs, &edits)
	if err := parseWithJoints(fs, []string{"-set-key", "fp:slash@332", "WristBend=-30", "ElbowR=4", "-data", "d", "-move-key", "slash@360=370"}, &edits); err != nil {
		t.Fatal(err)
	}
	if *data != "d" || len(edits) != 2 || !edits[0].fp || edits[0].ms != 332 || edits[0].arg != "WristBend=-30,ElbowR=4" || edits[1].arg != "370" {
		t.Fatalf("%+v", edits)
	}
	for _, bad := range [][2]string{{"add-key", "slash"}, {"add-key", "slash@-3"}, {"move-key", "slash@3"}, {"delete-key", "slash@3=4"}} {
		if _, err := readKeyEdit(bad[0], bad[1]); err == nil {
			t.Errorf("-%s %s was taken", bad[0], bad[1])
		}
	}
	if err := checkEditOptions(edits, "", nil); err == nil {
		t.Error("changes with no -data")
	}
	if err := checkEditOptions(edits, "d", []string{"out"}); err == nil {
		t.Error("changes with -out")
	}
	dir := t.TempDir()
	if _, err := newMoveForOptions(dir, "wave", edits, []string{"new", "set-key"}); err == nil {
		t.Error("changes with -new")
	}
	if _, err := os.Stat(filepath.Join(dir, "animation", "wave.json")); !os.IsNotExist(err) {
		t.Errorf("the refused -new command created its file: %v", err)
	}
}
