package creature

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// freshKind gives a built-in creature read again, with an attack of its
// own, so a test can edit its clips without changing the game's.
func freshKind(t *testing.T, folder string) *Kind {
	t.Helper()
	kinds, err := BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kinds {
		if k.Folder == folder {
			a := *k.Attack
			if err := k.arm(&a, k.AttackClip); err != nil {
				t.Fatal(err)
			}
			return k
		}
	}
	t.Fatalf("no creature %s", folder)
	return nil
}

// valuesAt gives every joint's value t seconds into a clip, standing.
func valuesAt(k *Kind, c *Clip, t float64) []float64 {
	a := Animator{Kind: k}
	a.Show(Motions["stand"], c, t)
	return a.Values(nil)
}

// A key added between two keys holds the creature as it was there: at the
// key, nothing that is seen changes. (Around it, an easing now runs over
// a shorter stretch, as it does when a person's clip gets a key.)
func TestAnAddedKeyChangesNothingSeen(t *testing.T) {
	k := freshKind(t, "cinderhound")
	c := k.AttackClip
	const at = 0.3
	was := valuesAt(k, c, at)
	before := len(c.Keys)
	var i int
	if err := k.Edit(c, func() (err error) { i, err = k.AddKey(c, at, was); return err }); err != nil {
		t.Fatal(err)
	}
	if len(c.Keys) != before+1 || c.Keys[i].At != at {
		t.Fatalf("the key is not added at %v: %d keys", at, len(c.Keys))
	}
	got := valuesAt(k, c, at)
	for j := range got {
		if math.Abs(got[j]-was[j]) > 1e-9 {
			t.Errorf("at the new key %s is %v, was %v", k.Joints[j].Name, got[j], was[j])
		}
	}
	if err := k.Edit(c, func() error { _, err := k.AddKey(c, at, was); return err }); err == nil {
		t.Error("a second key at the same time is added")
	}
	if err := k.Edit(c, func() error { _, err := k.AddKey(c, 0, was); return err }); err == nil {
		t.Error("a key at the start is added")
	}
}

// A refused change leaves the clip, and its attack, as they were.
func TestARefusedChangeChangesNothing(t *testing.T) {
	k := freshKind(t, "cinderhound")
	c := k.AttackClip
	file := string(k.WriteClip(c))
	windUp := k.Attack.WindUp
	err := k.Edit(c, func() error { return c.EndWindUp(0.3) })
	if err == nil || !strings.Contains(err.Error(), "at least 400 ms") {
		t.Errorf("a 300 ms wind-up: %v", err)
	}
	if string(k.WriteClip(c)) != file || k.Attack.WindUp != windUp {
		t.Error("a refused change changed the clip or the attack")
	}
	head := k.JointNamed("head.pitch")
	if err := k.Edit(c, func() error { return k.KeyJoint(c, 1, head, 90) }); err == nil || !strings.Contains(err.Error(), "from -40 to 30") {
		t.Errorf("the head pitched past its limit: %v", err)
	}
	if err := k.Edit(c, func() error { return k.SetHit(c, 1.0) }); err == nil || !strings.Contains(err.Error(), "ctrl 1") {
		t.Errorf("the attack's hit moved away from the wind-up: %v", err)
	}
	if err := k.Edit(c, func() error { return c.DeleteKey(0) }); err == nil {
		t.Error("the first key is deleted")
	}
	if err := k.Edit(c, func() error { return c.MoveKey(2, c.Keys[4].At) }); err == nil {
		t.Error("a key moved past the next")
	}
	if string(k.WriteClip(c)) != file {
		t.Error("a refused change changed the clip")
	}
}

// An attack that hits after its wind-up (#567) keeps the two apart: its hit
// moves by itself, and the attack with it.
func TestAHitAfterTheWindUpMovesByItself(t *testing.T) {
	k := freshKind(t, "bog_goblin_mage")
	c := k.AttackClip
	if err := k.Edit(c, func() error { return k.SetHit(c, 0.8) }); err != nil {
		t.Fatal(err)
	}
	if c.WindUp != 0.65 || c.Hit != 0.8 || k.Attack.WindUp != 0.8 {
		t.Errorf("the wind-up ends at %v and the hit is at %v; the attack's at %v", c.WindUp, c.Hit, k.Attack.WindUp)
	}
}

// Moving the end of the attack's wind-up moves its hit with it, and the
// attack the server plays takes the new times at once.
func TestTheWindUpMovesTheAttack(t *testing.T) {
	k := freshKind(t, "cinderhound")
	c := k.AttackClip
	open := c.OpenEnd()
	if err := k.Edit(c, func() error { return c.EndWindUp(0.9) }); err != nil {
		t.Fatal(err)
	}
	if c.WindUp != 0.9 || c.Hit != 0.9 || c.OpenEnd() != open {
		t.Errorf("wind-up %v, hit %v, open end %v", c.WindUp, c.Hit, c.OpenEnd())
	}
	if k.Attack.WindUp != 0.9 || k.Act.WindUp != 0.9 {
		t.Errorf("the attack winds up for %v, its action for %v", k.Attack.WindUp, k.Act.WindUp)
	}
	if w := c.Warning(); w != "" {
		t.Errorf("a 900 ms wind-up is warned of: %s", w)
	}
	if err := k.Edit(c, func() error { return c.EndWindUp(0.58) }); err != nil {
		t.Fatal(err)
	}
	if w := c.Warning(); !strings.Contains(w, "580 ms") {
		t.Errorf("a 580 ms wind-up is not warned of: %q", w)
	}
}

// Keys can be keyed, unset, eased, moved and deleted, and State and
// SetState take a clip back exactly.
func TestKeysAreEdited(t *testing.T) {
	k := freshKind(t, "sproutling")
	c := k.AttackClip
	was := c.State()
	file := string(k.WriteClip(c))
	sprout := k.JointNamed("sprout.pitch")
	steps := []func() error{
		func() error { return k.KeyJoint(c, 2, sprout, -20) },
		func() error { return c.UnsetJoint(3, sprout) },
		func() error { return c.SetEase(1, pose.Linear) },
		func() error { return c.MoveKey(2, c.Keys[2].At+0.01) },
		func() error { return c.DeleteKey(4) },
	}
	for i, step := range steps {
		if err := k.Edit(c, step); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if v, ok := c.Keys[2].Value(k, sprout); !ok || v != -20 {
		t.Errorf("the sprout keyed at %v, %v", v, ok)
	}
	if _, ok := c.Keys[3].Value(k, sprout); ok {
		t.Error("the sprout left to what is under is still keyed")
	}
	if err := k.Edit(c, func() error { return c.UnsetJoint(3, sprout) }); err == nil {
		t.Error("a joint the key does not set is unset")
	}
	c.SetState(was)
	if err := k.arm(k.Attack, c); err != nil {
		t.Fatal(err)
	}
	if string(k.WriteClip(c)) != file {
		t.Error("SetState does not take the clip back")
	}
}

// Show gives the same creature at a time however it got there, and the
// values at a key are the key's.
func TestShowIsTheSameEveryTime(t *testing.T) {
	k := freshKind(t, "cinderhound")
	c := k.AttackClip
	var a, b Animator
	a.Kind, b.Kind = k, k
	b.Show(Motions["stand"], c, 1.7)
	b.Show(Motions["stand"], c, 0.68)
	a.Show(Motions["stand"], c, 0.68)
	sa, la := a.Stance(nil)
	sb, lb := b.Stance(nil)
	if la != lb || len(sa) != len(sb) {
		t.Fatal("a different pose for the same time")
	}
	for i := range sa {
		if sa[i] != sb[i] {
			t.Errorf("bone %d differs", i)
		}
	}
	key := c.Keys[c.KeyAt(0.68)]
	vals := a.Values(nil)
	for j := range k.Joints {
		if v, ok := key.Value(k, j); ok && math.Abs(vals[j]-v) > 1e-9 {
			t.Errorf("%s is %v at its key, which sets %v", k.Joints[j].Name, vals[j], v)
		}
	}
	a.Show(Motions["stand"], c, c.Length()+0.1)
	if act, _, _ := a.Attacking(); act != nil {
		t.Error("the attack goes on after its end")
	}
}

// A creature posed by hand turns the bones set, in its file's order, and
// leaves the rest as the clip has them.
func TestPosedTurnsTheBonesSet(t *testing.T) {
	k := freshKind(t, "cinderhound")
	a := Animator{Kind: k}
	a.Show(Motions["stand"], k.AttackClip, 0.4)
	from := a.Values(nil)
	vals := append([]float64(nil), from...)
	yaw, pitch := k.JointNamed("head.yaw"), k.JointNamed("head.pitch")
	vals[yaw], vals[pitch] = 30, -10
	vals[k.JointNamed("root.up")] = 0.5
	still, _ := a.Stance(nil)
	s, lift, _, _, _ := a.Posed(from, vals, nil)
	head := boneOf(k, "head")
	want := rig.Turns{{Axis: rig.Pitch, Angle: -10 * deg}, {Axis: rig.Yaw, Angle: 30 * deg}}
	for i := range want {
		if s[head][i].Axis != want[i].Axis || math.Abs(s[head][i].Angle-want[i].Angle) > 1e-12 {
			t.Errorf("the head turns %v, want %v", s[head], want)
		}
	}
	if math.Abs(lift-(k.Stand+0.5)) > 1e-12 {
		t.Errorf("the root is %v up, want %v", lift, k.Stand+0.5)
	}
	if jaw := boneOf(k, "jaw"); s[jaw] != still[jaw] {
		t.Errorf("the jaw, not set, moved: %v, was %v", s[jaw], still[jaw])
	}
}

// A non-hitting clip may move sideways. Show and a pose set by hand both
// expose that root channel so the playground can place the figure there.
func TestShowAndPosedKeepSidewaysTravel(t *testing.T) {
	k := freshKind(t, "cinderhound")
	c := *k.AttackClip
	c.Name, c.Area, c.Leap = "sidestep", nil, false
	c.SetState(k.AttackClip.State())
	side := k.JointNamed("root.side")
	if err := k.Edit(&c, func() error { return k.KeyJoint(&c, 1, side, 2) }); err != nil {
		t.Fatal(err)
	}

	a := Animator{Kind: k}
	a.Show(Motions["stand"], &c, c.Keys[1].At)
	if got := a.Side(); got != 2 {
		t.Fatalf("the shown side-step is %v blocks right, want 2", got)
	}
	from := a.Values(nil)
	vals := append([]float64(nil), from...)
	vals[side] = -3
	_, _, _, got, _ := a.Posed(from, vals, nil)
	if got != -3 {
		t.Errorf("the posed side-step is %v blocks right, want -3", got)
	}
}

// ReadClips reads a creature's clips from a folder of its own, takes the
// built-in clips for a creature with none there, and refuses a mistake
// with the file's name. UseClips gives the attack its clip's times.
func TestClipsAreReadFromAFolder(t *testing.T) {
	lunge := string(Cinderhound.WriteClip(Cinderhound.AttackClip))
	longer := strings.NewReplacer(`"windup_ms": 800`, `"windup_ms": 900`, `"strike_ms": 1400`, `"strike_ms": 1300`, `"hit_ms": 800`, `"hit_ms": 900`, "\"ms\": 800,", "\"ms\": 900,").Replace(lunge)
	dir := fstest.MapFS{"cinderhound/lunge.json": {Data: []byte(longer)}}
	clips, err := ReadClips(dir, "work/animation")
	if err != nil {
		t.Fatal(err)
	}
	if clips[Cinderhound]["lunge"].WindUp != 0.9 || clips[Sproutling]["hop"].WindUp != 1 {
		t.Errorf("the lunge winds up for %v, the hop for %v", clips[Cinderhound]["lunge"].WindUp, clips[Sproutling]["hop"].WindUp)
	}
	if EmberLunge.WindUp != 0.8 {
		t.Error("ReadClips put the clips in use")
	}
	held := Cinderhound.AttackClip
	UseClips(clips)
	got := EmberLunge.WindUp
	if Cinderhound.AttackClip != held || Cinderhound.Clips["lunge"] != held || held.WindUp != 0.9 {
		t.Error("the clip read is not in the place the old one was, where an editor holds it")
	}
	builtIn, err := ReadClips(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	UseClips(builtIn)
	if got != 0.9 || EmberLunge.WindUp != 0.8 || Cinderhound.Act.WindUp != 0.8 {
		t.Errorf("the Ember Lunge winds up for %v, then %v", got, EmberLunge.WindUp)
	}
	for _, bad := range []struct {
		dir  fstest.MapFS
		want string
	}{
		{fstest.MapFS{"cinderhound/lunge.json": {Data: []byte(strings.Replace(lunge, `"windup_ms": 800`, `"windup_ms": 801`, 1))}}, "work/animation/cinderhound/lunge.json"},
		{fstest.MapFS{"cinderhound/bite.json": {Data: []byte(strings.Replace(lunge, `"action": "lunge"`, `"action": "bite"`, 1))}}, `work/animation/cinderhound: no clip lunge.json for the attack "Ember Lunge"`},
		{fstest.MapFS{"wolf/howl.json": {Data: []byte(lunge)}}, "there is no creature called wolf"},
	} {
		if _, err := ReadClips(bad.dir, "work/animation"); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Errorf("want %q, got %v", bad.want, err)
		}
	}
}

func TestARegularFileIsNotACreatureClipsFolder(t *testing.T) {
	dir := fstest.MapFS{"cinderhound": {Data: []byte("not a folder")}}
	if _, err := ReadClips(dir, "work/animation"); err == nil || !strings.Contains(err.Error(), "work/animation/cinderhound is not a folder") {
		t.Fatalf("got %v, want the creature path refused as not a folder", err)
	}
}
