package main

import (
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// posingBeast starts the window on a creature's attack, stopped at a time
// and posing, and puts its clips and attacks back when the test ends.
func posingBeast(t *testing.T, k *creature.Kind, at float64) *viewer {
	t.Helper()
	t.Cleanup(func() {
		clips, err := creature.ReadClips(nil, "")
		if err != nil {
			t.Fatal(err)
		}
		creature.UseClips(clips)
	})
	v := &viewer{
		models:  []figure.Model{{Name: k.Name, Kind: k, Rig: k.Rig}},
		motions: beastMotions(k),
	}
	for i, m := range v.motions {
		if m == "attack" {
			v.motion = i
		}
	}
	v.start()
	v.jump(at)
	v.togglePose()
	if _, _, _, ok := v.beastEditing(); !ok {
		t.Fatalf("not editing the %s's attack", k.Folder)
	}
	return v
}

// beastRowNamed gives the row of a creature's joint by its name.
func beastRowNamed(t *testing.T, v *viewer, name string) row {
	t.Helper()
	for i, r := range v.posed.rows() {
		if r.name() == name {
			v.posed.joint = i
			return r
		}
	}
	t.Fatalf("no row %s", name)
	return row{}
}

// A creature's joint set by hand and keyed is in its clip, at the key
// here; undo takes it back, and redo does it again.
func TestACreaturesJointIsKeyedAndUndone(t *testing.T) {
	k := creature.Cinderhound
	v := posingBeast(t, k, 0.68)
	if n := len(v.posed.rows()); n != len(k.Joints) {
		t.Fatalf("%d rows for %d joints", n, len(k.Joints))
	}
	head := beastRowNamed(t, v, "head.pitch")
	keys := len(k.AttackClip.Keys)
	v.posed.set(head, 500) // kept to the head's limits
	if got := v.posed.value(head); got != 30 {
		t.Errorf("the head pitched to 500 is at %v, want its most, 30", got)
	}
	v.posed.set(head, 12)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatalf("refused: %s", v.ed.note)
	}
	i := k.AttackClip.KeyAt(0.68)
	if got, ok := k.AttackClip.Keys[i].Value(k, head.ch); len(k.AttackClip.Keys) != keys || !ok || got != 12 {
		t.Fatalf("the key at 680 ms sets the head to %v (%v), with %d keys", got, ok, len(k.AttackClip.Keys))
	}
	if keyed, here := v.keySets(head); !keyed || !here {
		t.Error("the panel does not show the head keyed here")
	}
	if names := v.ed.unsaved(); len(names) != 1 || names[0] != "cinderhound/lunge" {
		t.Errorf("unsaved: %v", names)
	}
	v.undoOrRedo(false)
	if got, _ := k.AttackClip.Keys[i].Value(k, head.ch); got == 12 {
		t.Error("undo did not take the key back")
	}
	v.undoOrRedo(true)
	if got, _ := k.AttackClip.Keys[i].Value(k, head.ch); got != 12 {
		t.Errorf("redo gives %v", got)
	}
}

// K at a moment with no key makes one there.
func TestKeyingACreatureBetweenKeysAddsOne(t *testing.T) {
	k := creature.Sproutling
	v := posingBeast(t, k, 0.3)
	keys := len(k.AttackClip.Keys)
	v.keyPose()
	if v.ed.noteBad || len(k.AttackClip.Keys) != keys+1 || k.AttackClip.KeyAt(0.3) < 0 {
		t.Fatalf("no key added at 300 ms: %s", v.ed.note)
	}
	v.keyPose()
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "already here") {
		t.Errorf("a second K with nothing set: %q", v.ed.note)
	}
}

// A change the creature's checks refuse says why and changes nothing:
// the telegraph rule refuses a wind-up under 400 ms.
func TestACreaturesClipKeepsTheTelegraphRule(t *testing.T) {
	k := creature.Cinderhound
	v := posingBeast(t, k, 0.2)
	file := string(k.WriteClip(k.AttackClip))
	v.beastPhaseKey(1)
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "at least 400 ms") {
		t.Errorf("a 200 ms wind-up: %q", v.ed.note)
	}
	if string(k.WriteClip(k.AttackClip)) != file || v.ed.changed() || len(v.ed.undo) != 0 {
		t.Error("a refused change changed the clip")
	}
	v.jump(0.58)
	v.togglePose()
	v.togglePose()
	v.beastPhaseKey(1)
	if v.ed.noteBad || creature.EmberLunge.WindUp != 0.58 {
		t.Fatalf("a 580 ms wind-up: %q, the attack winds up for %v", v.ed.note, creature.EmberLunge.WindUp)
	}
	words := strings.Join(v.beastClipWords(), "\n")
	if !strings.Contains(words, "warning: lunge winds up for 580 ms") {
		t.Errorf("no warning under 600 ms:\n%s", words)
	}
	v.beastPhaseKey(0)
	if !v.ed.noteBad || !strings.Contains(v.ed.note, "ctrl 1") {
		t.Errorf("the attack's hit moved alone: %q", v.ed.note)
	}
}

// The marks of a creature's clip are its phases, its hit and its keys,
// and stepping stops on them, back as well as on.
func TestACreaturesMarksAndSteps(t *testing.T) {
	k := creature.Cinderhound
	v := posingBeast(t, k, 0)
	v.togglePose()
	var got []float64
	for range 4 {
		v.jump(v.nextMark(v.clock, false))
		got = append(got, math.Round(v.clock*1000))
	}
	if want := []float64{200, 550, 680, 800}; !equalFloats(got, want) {
		t.Errorf("the marks go %v, want %v", got, want)
	}
	if phase, hit := v.phase(); phase != "strike" || !hit {
		t.Errorf("at 800 ms: %q, hit %v", phase, hit)
	}
	v.paused, v.nudge = true, -1
	v.advance(0)
	if math.Abs(v.clock-0.8+stepTime) > 1e-9 {
		t.Errorf("a step back from 800 ms goes to %v", v.clock)
	}
	v.jump(k.AttackClip.Length() + 0.1)
	if phase, _ := v.phase(); phase != "rest" {
		t.Errorf("after the attack: %q", phase)
	}
}

// Ctrl S writes the creature's clip into the -data folder, with every
// clip a new folder needs, and the folder is read back as the game reads
// it.
func TestSavingACreaturesClip(t *testing.T) {
	k := creature.Cinderhound
	v := posingBeast(t, k, 0.68)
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
	t.Cleanup(func() {
		devData = nil
		clips, err := pose.BuiltInClips()
		if err != nil {
			t.Fatal(err)
		}
		pose.UseClips(clips)
	})
	v.posed.set(beastRowNamed(t, v, "jaw.pitch"), -30)
	v.keyPose()
	v.save()
	if v.ed.noteBad || v.ed.changed() {
		t.Fatalf("not saved: %s", v.ed.note)
	}
	saved, err := os.ReadFile(filepath.Join(dir, "animation", "cinderhound", "lunge.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != string(k.WriteClip(k.AttackClip)) || !strings.Contains(string(saved), `"jaw.pitch": -30,`) {
		t.Error("the saved lunge differs from the one edited")
	}
	if _, err := datadir.Open(dir); err != nil {
		t.Fatalf("the saved folder does not read: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "animation", "slash.json")); err != nil {
		t.Errorf("a new animation folder has no people's clips: %v", err)
	}
	if got, _ := k.AttackClip.Keys[k.AttackClip.KeyAt(0.68)].Value(k, k.JointNamed("jaw.pitch")); math.Abs(got+30) > 1e-9 {
		t.Errorf("after the read the jaw is keyed at %v", got)
	}
}

// Each creature row says what + does, mirrored on a left bone.
func TestACreaturesRowSaysItsSign(t *testing.T) {
	v := posingBeast(t, creature.Cinderhound, 0.68)
	for name, want := range map[string]string{
		"head.pitch":        "+ raises the front; -40 to 30",
		"fore_upper_r.roll": "+ tips the right side down; -30 to 30",
		"fore_upper_l.roll": "+ tips the left side down (mirrored); -30 to 30",
		"root.up":           "+ is up, in blocks; -8 to 8",
	} {
		if got := beastRowNamed(t, v, name).sign(); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

// A data reload refreshes the clips offered for a creature. It preserves
// a selected clip that still exists, and stops showing one that was removed.
func TestACreaturesMotionsFollowADataReload(t *testing.T) {
	k := creature.Cinderhound
	clips := k.Clips
	t.Cleanup(func() { k.Clips = clips })
	v := &viewer{
		models:  []figure.Model{{Name: k.Name, Kind: k, Rig: k.Rig}},
		motions: beastMotions(k),
		beast:   creature.Animator{Kind: k},
	}

	c := *k.AttackClip
	c.Name = "sidestep"
	c.SetState(k.AttackClip.State())
	k.Clips = maps.Clone(k.Clips)
	k.Clips[c.Name] = &c
	v.dataReloaded()
	if !slices.Contains(v.motions, c.Name) {
		t.Fatalf("the added clip is not in the movements: %v", v.motions)
	}
	v.motion = slices.Index(v.motions, c.Name)
	v.start()
	v.clock = 0.68
	v.showBeast()
	v.dataReloaded()
	if v.motions[v.motion] != c.Name || v.clock != 0.68 {
		t.Fatalf("reload changed the selected clip or time: %s at %v", v.motions[v.motion], v.clock)
	}
	v.togglePose()
	head := beastRowNamed(t, v, "head.pitch")
	v.posed.set(head, 12)
	up := beastRowNamed(t, v, "root.up")
	if err := k.KeyJoint(&c, c.KeyAt(v.clock), up.ch, 0.5); err != nil {
		t.Fatal(err)
	}
	v.dataReloaded()
	if got := v.posed.value(up); got != 0.5 || v.posed.changed(up) {
		t.Errorf("after reload untouched root.up is %v, changed %v; want the clip's 0.5", got, v.posed.changed(up))
	}
	if got := v.posed.value(head); got != 12 || !v.posed.changed(head) {
		t.Errorf("after reload the hand-set head is %v, changed %v; want 12 kept", got, v.posed.changed(head))
	}

	delete(k.Clips, c.Name)
	v.dataReloaded()
	if v.motions[v.motion] != "stand" {
		t.Errorf("after the selected clip was removed the movement is %q, want stand", v.motions[v.motion])
	}
	want := creature.Animator{Kind: k}
	want.Settle(creature.Motions["stand"])
	if !slices.Equal(v.beast.Values(nil), want.Values(nil)) {
		t.Error("after the selected clip was removed its old pose is still shown")
	}
	if v.posed.on {
		t.Error("after the selected clip was removed its pose editor is still open")
	}
}

func equalFloats(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// -at for the Ember Lunge reaches past its recovery until 2 s after its
// scorch is gone, so the scorch's fade shows (#204); other attacks stop
// at their recovery.
func TestTheLungeCanBeSeenUntilItsScorchIsGone(t *testing.T) {
	a := creature.EmberLunge
	if got, want := attackLasts(a), a.WindUp+7+2; math.Abs(got-want) > 1e-9 {
		t.Errorf("the lunge can be seen for %v s, want %v", got, want)
	}
	if _, _, err := attackTimeNamed(a, "9000"); err != nil {
		t.Errorf("-at 9000: %v", err)
	}
	if _, _, err := attackTimeNamed(a, "9900"); err == nil {
		t.Error("-at 9900 is taken")
	}
	if b := creature.SeedlingHop; attackLasts(b) != b.RecoverEnd {
		t.Errorf("the hop can be seen for %v s, want its recovery's end %v", attackLasts(b), b.RecoverEnd)
	}
}
