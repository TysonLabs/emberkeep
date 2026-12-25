package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func TestStampChangesWhenAFileDoes(t *testing.T) {
	dir := t.TempDir()
	if got := stamp(filepath.Join(dir, "nothing")); got != "" {
		t.Errorf("a folder that is not there has the stamp %q", got)
	}
	empty := stamp(dir)
	if empty == "" {
		t.Fatal("an empty folder has no stamp")
	}
	model := filepath.Join(dir, "ranger")
	if err := os.Mkdir(model, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string, at time.Time) {
		t.Helper()
		p := filepath.Join(model, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	day := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	seen := map[string]string{empty: "empty"}
	check := func(what string) string {
		t.Helper()
		s := stamp(dir)
		if was, dup := seen[s]; dup {
			t.Fatalf("after %s the stamp is the same as after %s", what, was)
		}
		seen[s] = what
		return s
	}
	write("model.json", "{}", day)
	one := check("a file was added")
	write("head.vox", "VOX ", day)
	two := check("a second file was added")
	if stamp(dir) != two {
		t.Error("the stamp changed with nothing done")
	}
	write("head.vox", "VOX 2", day)
	check("a file grew")
	write("head.vox", "VOX 2", day.Add(time.Second))
	again := check("a file was written again")
	if err := os.Remove(filepath.Join(model, "head.vox")); err != nil {
		t.Fatal(err)
	}
	// The folder holds what it held with one file: the stamp is that one
	// again, which is a change from the stamp before.
	if got := stamp(dir); got == again || got != one {
		t.Error("with a file taken away the stamp is not what it was with one file")
	}
	// An empty folder is in the stamp by its name.
	if err := os.Mkdir(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	check("an empty folder was added")
	// A file beside the folders is not part of any character.
	before := stamp(dir)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if stamp(dir) != before {
		t.Error("a file that is in no character's folder changed the stamp")
	}
}

// The folder is read again only once it has changed and then stayed still
// for one look.
func TestWatcherWaitsForTheFilesToSettle(t *testing.T) {
	w := watcher{loaded: "a", last: "a"}
	for i, step := range []struct {
		now  string
		want bool
	}{
		{"a", false}, // nothing has changed
		{"b", false}, // changed just now: it may still be being written
		{"c", false}, // still changing
		{"c", true},  // still for one look: read it
		{"c", false}, // already read
		{"a", false}, // changed back
		{"a", true},  // and settled
		{"", false},  // the folder went away
		{"", true},   // and stayed away: read it, to show there is nothing
		{"", false},
	} {
		if got := w.settled(step.now); got != step.want {
			t.Errorf("look %d at %q: read again is %v, want %v", i, step.now, got, step.want)
		}
	}
}

func TestKeepFindsTheCharacterAgain(t *testing.T) {
	names := []string{"Wayfarer", "Ironbound", "Ranger"}
	for _, c := range []struct {
		name string
		was  int
		want int
	}{
		{"Ranger", 0, 2}, // by name, wherever it now is
		{"Gone", 1, 1},   // not there: the same place
		{"Gone", 9, 2},   // not there, and past the end: the last
		{"Gone", -3, 0},  // never below the first
		{"Wayfarer", 2, 0},
	} {
		if got := keep(c.name, names, c.was); got != c.want {
			t.Errorf("keep(%q, was %d) = %d, want %d", c.name, c.was, got, c.want)
		}
	}
	if got := keep("Ranger", []string{"Ranger", "Ranger"}, 1); got != 1 {
		t.Errorf("with duplicate names, keep changed index 1 to %d", got)
	}
}

func TestViewerRestoresChosenCharacterAfterBrokenReload(t *testing.T) {
	v := viewer{model: 3, chosen: "Ranger", trouble: "model.json: unexpected end"}
	v.names = []string{"Wayfarer", "Ironbound", "Emberforged"}
	v.keepChoice()
	if v.model != 2 || v.chosen != "Ranger" {
		t.Fatalf("while Ranger is broken, selection is index %d and choice %q", v.model, v.chosen)
	}
	v.names = append(v.names, "Ranger")
	v.keepChoice()
	if v.model != 3 {
		t.Fatalf("after Ranger was fixed, selection is index %d, want 3", v.model)
	}

	v = viewer{model: 3, chosen: "Ranger", names: []string{"Wayfarer", "Ironbound", "Emberforged", "Archer"}}
	v.keepChoice()
	if v.model != 3 || v.chosen != "Archer" {
		t.Fatalf("after a valid rename, selection is index %d and choice %q", v.model, v.chosen)
	}
}

func TestViewerTakesTheCommandLineHoldChoice(t *testing.T) {
	v := viewer{items: []*figure.Item{{Name: "sword"}, {Name: "shield", Slot: figure.OffHand}}, hold: ownItems}
	for asked, want := range map[string]int{"none": noItems, "own": ownItems, "2": 1, "SWORD": 0} {
		if err := v.chooseHold(asked); err != nil || v.hold != want {
			t.Errorf("-hold %q selected %d, %v; want %d", asked, v.hold, err, want)
		}
	}
	if err := v.chooseHold("spoon"); err == nil {
		t.Error("an unknown -hold item gave no error")
	}
}

func TestViewerKeepsTheSameItemWhenNamesAreDuplicated(t *testing.T) {
	v := viewer{items: []*figure.Item{{Name: "Ranger's weapon"}, {Name: "Ranger's weapon"}}}
	v.restoreHold("Ranger's weapon", 0)
	if v.hold != 0 {
		t.Errorf("after reload the first of two same-named items became item %d", v.hold)
	}
	v.restoreHold("missing", 0)
	if v.hold != ownItems {
		t.Errorf("after the chosen item disappeared, hold is %d, want own items", v.hold)
	}
}

func TestAnItemNeedsASheet(t *testing.T) {
	err := show("", false, "1", "stand", "body", "Plain sword", "own", 1, "", nil, "", ".", false, false, false, thirdView, false, onionOff, preview{}, false, nil, frameOptions{}, windowExtras{})
	if err == nil || !strings.Contains(err.Error(), "-out") {
		t.Fatalf("-item without -out gave %v", err)
	}
}

func TestHomeRestartsTheWholeHitPreview(t *testing.T) {
	v := viewer{fx: onGrass, paused: true}
	v.clip = newClipWith(pose.Motions["slam"], pose.Standard, onGrass)
	v.clock = pose.Slam.HitTime() + tick
	v.show(v.clip.at(v.clock))
	if v.mo.struck == neverStruck {
		t.Fatal("the setup did not reach the hit")
	}
	v.restart()
	pieces, puffs, flashes := v.mo.thrown.Counts()
	if v.clock != 0 || v.paused || v.mo.struck != neverStruck || pieces+puffs+flashes != 0 {
		t.Errorf("Home left clock %v, paused %v, struck %v, effects %d/%d/%d", v.clock, v.paused, v.mo.struck, pieces, puffs, flashes)
	}
}

func TestACreatureRefusesTheHitPreview(t *testing.T) {
	v := viewer{beast: creature.Animator{Kind: creature.Cinderhound}}
	v.preview(onGrass)
	if v.fx.on {
		t.Error("E enabled the hit preview for a creature")
	}
}

func TestViewerStartsAnActionWithoutAnInitialRest(t *testing.T) {
	v := viewer{
		models:  []figure.Model{{Body: pose.Standard}},
		motions: []string{"slash"},
	}
	v.start()
	if act, phase, _, since := v.anim.Acting(); act != pose.Slash || phase != pose.WindUp || since != 0 {
		t.Fatalf("the window started with %v in %s at %v s, want the slash at its start", act, phase, since)
	}
	// -snap draws for about this long before saving. The action must still
	// be visible then, rather than waiting through the inter-action rest.
	for i := 0; i <= snapAfter; i++ {
		v.advance(stepTime)
	}
	if act, _, _, _ := v.anim.Acting(); act != pose.Slash {
		t.Error("the slash is not visible when -snap saves the window")
	}
}

// Playing does not stop at marks as stepping does. The readout still shows
// HIT on the one frame that crosses the hit, for every action with a hit,
// though the hit falls between frames: for the combo's clips, on the one
// frame that crosses each of its hits (#243).
func TestPlayingShowsTheHitAtSixtyFramesPerSecond(t *testing.T) {
	for name, a := range pose.Actions {
		if a.Reach <= 0 {
			continue
		}
		v := viewer{clip: newClip(pose.Motions[name], pose.Standard)}
		hits := 0
		for range int(a.Length()/stepTime) + 2 {
			v.advance(stepTime)
			if _, hit := v.phase(); hit {
				hits++
			}
		}
		if want := 1 + len(laterHits(a)); hits != want {
			t.Errorf("playing %s at 60 frames per second showed HIT on %d frames, want %d", name, hits, want)
		}
	}
}

// Stopped on a frame playing reached, ten steps on and ten back come back
// to it, and stepping shows HIT on the hit alone, even with a key in the
// hit's frame.
func TestSteppingFromAPlayedFrameComesBack(t *testing.T) {
	v := viewer{clip: newClip(pose.Motions["slash"], pose.Standard)}
	for range 20 {
		v.advance(stepTime)
	}
	at := v.clock
	for range 10 {
		v.clock = v.clip.stepFrom(v.clock, false)
	}
	for range 10 {
		v.clock = v.clip.stepFrom(v.clock, true)
	}
	if math.Abs(v.clock-at) > nearly {
		t.Errorf("from %v, ten on and ten back is %v", at, v.clock)
	}
	if _, hit := v.phase(); !hit {
		t.Errorf("back on the played frame %v that crossed the hit, HIT is gone", at)
	}
}

func TestTurnGoesRoundTheEnd(t *testing.T) {
	for _, c := range [][4]int{{0, 1, 3, 1}, {2, 1, 3, 0}, {0, -1, 3, 2}, {1, 0, 3, 1}, {0, -1, 1, 0}} {
		if got := turn(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("turn(%d, %d, %d) = %d, want %d", c[0], c[1], c[2], got, c[3])
		}
	}
}

func TestTheCameraStaysWithinItsLimits(t *testing.T) {
	c := homeCamera
	if c.moved(0, 0, 0) != c {
		t.Error("the camera moved with nothing done")
	}
	if got, want := c.moved(50, 0, 0).angle, homeCamera.angle-50*turnPerPoint; math.Abs(got-want) > 1e-9 {
		t.Errorf("a drag of 50 points turned the camera to %v, want %v", got, want)
	}
	if got, want := c.moved(200, 0, 0).angle, homeCamera.angle-200*turnPerPoint+360; math.Abs(got-want) > 1e-9 {
		t.Errorf("a drag of 200 points turned the camera to %v, want %v", got, want)
	}
	if got := c.moved(0, 50, 0); got.rise <= c.rise {
		t.Error("dragging down did not raise the camera")
	}
	if got := c.moved(0, 0, 1); got.zoom >= c.zoom {
		t.Error("the wheel did not bring the camera nearer")
	}
	for _, far := range [][3]float64{{1e4, 1e7, 500}, {-1e4, -1e7, -500}, {3, -2, 0.4}} {
		got := c.moved(far[0], far[1], far[2])
		if !(got.angle >= 0 && got.angle < 360) || !(got.rise >= minRise && got.rise <= maxRise) || !(got.zoom >= minZoom && got.zoom <= 4) {
			t.Errorf("after moving by %v the camera is %+v", far, got)
		}
	}
	// A nearer camera is nearer, and still looks at the same place.
	f, _ := focusOn("body", pose.Standard)
	far, at := f.eyeAt(40, 0.18, 1)
	near, at2 := f.eyeAt(40, 0.18, 0.5)
	if at != at2 || math.Abs(float64(near[0])*2-float64(far[0])) > 1e-4 {
		t.Errorf("at half the distance the camera is at %v, was %v", near, far)
	}
	if from, _ := f.eye(40); from != far {
		t.Error("eye is not eyeAt at the usual height and distance")
	}
}

// Going from a character to a creature gives the creature's movements, and
// keeps the movement when both have it.
func TestViewerFollowsACreature(t *testing.T) {
	v := viewer{
		models: []figure.Model{{Body: pose.Standard}, {Kind: creature.Cinderhound, Rig: creature.Cinderhound.Rig}},
		items:  []*figure.Item{{Name: "sword"}}, hold: ownItems,
	}
	v.follow()
	at := func(name string) int {
		for i, n := range v.motions {
			if n == name {
				return i
			}
		}
		t.Fatalf("there is no %s in %v", name, v.motions)
		return -1
	}
	if v.motions[v.motion] != "stand" || len(v.motions) != len(pose.Motions) {
		t.Fatalf("a character starts in %q of %d", v.motions[v.motion], len(v.motions))
	}
	v.motion = at("walk")
	v.fx = onGrass
	v.model = 1
	v.follow()
	if v.motions[v.motion] != "walk" || len(v.motions) != len(creature.Motions) || v.beast.Kind != creature.Cinderhound {
		t.Fatalf("the hound is in %q of %d", v.motions[v.motion], len(v.motions))
	}
	if v.fx.on {
		t.Error("the character's hit preview stayed on for the creature")
	}
	v.nextHold()
	if v.hold != ownItems {
		t.Errorf("W changed a creature's hold choice to %d", v.hold)
	}
	v.motion = at("attack")
	v.start()
	if act, _, _ := v.beast.Attacking(); act == nil {
		t.Error("the window does not open on the attack")
	}
	for i := 0; i < 400; i++ {
		v.advance(stepTime)
	}
	if v.clock <= 0 || v.rest < 0 {
		t.Error("the hound did not move on")
	}
	// A character has no creature's attack: it stands.
	v.model = 0
	v.follow()
	v.nextHold()
	if v.hold != 0 {
		t.Errorf("W did not give the character the first item: hold is %d", v.hold)
	}
	if v.motions[v.motion] != "stand" || v.beast.Kind != nil {
		t.Errorf("back on a character it is in %q", v.motions[v.motion])
	}
	// Between two characters the movement carries on.
	v.models = append(v.models, figure.Model{Body: pose.Standard})
	v.motion = at("run")
	v.clock = 3
	v.model = 2
	v.follow()
	if v.motions[v.motion] != "run" || v.clock != 3 {
		t.Error("going to another character started the movement afresh")
	}
}

// The playground's ground for the combo (#243) is its blows': the sweep
// up to the finisher's start at 1000 ms, then the finisher's rectangle;
// and it is bright for 80 ms from each hit.
func TestTheCombosGroundIsEachBlows(t *testing.T) {
	if s := blowShape(pose.Combo, 0.999); s != pose.Combo {
		t.Errorf("at 999 ms the ground is %s's", s.Name)
	}
	if s := blowShape(pose.Combo, 1.0); s.Wide != 3 || s.Reach != 3 || s.Arc != 0 {
		t.Errorf("at 1000 ms the ground is %+v, want the finisher's 3 by 3", s)
	}
	if s := blowShape(pose.ComboBroken, 1.1); s != pose.ComboBroken {
		t.Error("the combo broken shows the finisher's ground")
	}
	for at, want := range map[float64]bool{0.331: false, 0.332: true, 0.411: true, 0.413: false, 0.84: true, 1.45: true, 1.5: false} {
		if got := justHit(pose.Combo, at); got != want {
			t.Errorf("at %v s bright %v, want %v", at, got, want)
		}
	}
}

// A version of the combo is a distinct Action pointer, but it previews
// every rule of the built-in combo it is a version of: all three hits,
// the finisher's ground and all three forward steps.
func TestAComboVersionKeepsTheCombosTimeline(t *testing.T) {
	read := *pose.Combo
	if err := pose.UseVersions(map[string]*pose.Action{"combo_review": &read}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pose.UseVersions(nil); err != nil {
			t.Error(err)
		}
	})

	m := pose.Motions["combo_review"]
	c := newClip(m, pose.Standard)
	if hits := c.hitTimes(); len(hits) != 3 || hits[0] != 0.332 || hits[1] != 0.832 || hits[2] != 1.410 {
		t.Errorf("the combo version's hits are %v", hits)
	}
	if s := blowShape(m.Act, 1.0); s.Wide != 3 || s.Reach != 3 || s.Arc != 0 {
		t.Errorf("the combo version's finisher ground is %+v", s)
	}
	if body := c.at(1.5).body; math.Abs(body[0]-1.5) > 1e-9 || math.Abs(body[1]) > 1e-9 {
		t.Errorf("the combo version stepped to %v, want [1.5 0]", body)
	}
}
