package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
	"github.com/TysonLabs/emberkeep/cmd/internal/datadir"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// limitFor puts a checks file's edge limit in use for a test.
func limitFor(t *testing.T, deg float64) {
	t.Helper()
	was := animcheck.Current()
	s := was
	s.EdgeLimit = deg
	animcheck.Use(s)
	t.Cleanup(func() { animcheck.Use(was) })
}

// The edge against the path is the angle between the edge and the tip's
// way of travel: 0 along it, 90 across it, 180 the back leading. A tip
// that hardly moves is still, with no angle. Past the checks file's limit
// a frame is over; the limit is the file's, not the code's.
func TestTheEdgeAgainstThePath(t *testing.T) {
	limitFor(t, 15)
	ahead := [3]float64{1, 0, 0}
	from, to := [3]float64{0, 0, 0}, [3]float64{0.1, 0, 0}
	for _, c := range []struct {
		edge [3]float64
		want float64
	}{{ahead, 0}, {[3]float64{0, 1, 0}, 90}, {[3]float64{-1, 0, 0}, 180}, {[3]float64{1, 1, 0}, 45}} {
		e := edgeVsPath(c.edge, from, to, 0.01)
		if !e.ok || e.still || math.Abs(e.deg-c.want) > 1e-9 {
			t.Errorf("edge %v: %+v, want %v°", c.edge, e, c.want)
		}
	}
	if e := edgeVsPath(ahead, from, [3]float64{0.001, 0, 0}, 0.01); !e.still || e.words() != "edge vs path: still" || e.over() {
		t.Errorf("a tip moving 0.1 blocks a second: %+v %q", e, e.words())
	}
	e := edgeVsPath([3]float64{1, 1, 0}, from, to, 0.01)
	if !e.over() || e.words() != "edge vs path: 45° (over 15°)" {
		t.Errorf("45° against 15°: over %v, %q", e.over(), e.words())
	}
	limitFor(t, 50)
	if e.over() || e.words() != "edge vs path: 45°" {
		t.Errorf("45° against 50°: over %v, %q", e.over(), e.words())
	}
}

// The checks file is read strictly, with its limits, from a -data folder
// too, and a mistake keeps the last good settings.
func TestTheChecksFileIsRead(t *testing.T) {
	s, err := animcheck.BuiltIn()
	if err != nil || s.EdgeLimit != 15 || s.Still <= 0 {
		t.Fatalf("built in: %+v %v", s, err)
	}
	for _, bad := range []string{
		`{"$schema_version": 1, "edge_vs_path_limit_deg": 181, "still_blocks_per_second": 0.5}`,
		`{"$schema_version": 1, "edge_vs_path_limit_deg": 15}`,
		`{"$schema_version": 2, "edge_vs_path_limit_deg": 15, "still_blocks_per_second": 0.5}`,
		`{"$schema_version": 1, "edge_vs_path_limit_deg": 15, "still_blocks_per_second": 0.5, "x": 1}`,
	} {
		if _, err := animcheck.Read("checks.json", []byte(bad)); err == nil {
			t.Errorf("read %s", bad)
		}
	}
	was := animcheck.Current()
	t.Cleanup(func() { animcheck.Use(was) })
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "checks"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "checks", "checks.json")
	if err := os.WriteFile(file, []byte(`{"$schema_version": 1, "edge_vs_path_limit_deg": 25, "still_blocks_per_second": 0.5}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := datadir.OpenPlayground(dir, nil); err != nil {
		t.Fatal(err)
	}
	if got := animcheck.Current().EdgeLimit; got != 25 {
		t.Errorf("the -data folder's limit is %v, want 25", got)
	}
}

// -onion-range takes two times in ms, the first before the second, and
// keeps that part of a playing.
func TestTheOnionRange(t *testing.T) {
	r, err := onionRangeNamed("220,410")
	if err != nil || !r.on || r.String() != "220-410 ms" {
		t.Fatalf("%+v %v", r, err)
	}
	if from, to, ok := r.clip(10, 10.66); !ok || math.Abs(from-10.22) > 1e-9 || math.Abs(to-10.41) > 1e-9 {
		t.Errorf("clipped to %v-%v, %v", from, to, ok)
	}
	if from, to, ok := r.clip(0, 0.3); !ok || from != 0.22 || to != 0.3 {
		t.Errorf("a short playing: %v-%v, %v", from, to, ok)
	}
	for _, bad := range []string{"410,220", "220", "a,b", "-5,100", "100,100"} {
		if _, err := onionRangeNamed(bad); err == nil {
			t.Errorf("-onion-range %q was taken", bad)
		}
	}
	if r, err := onionRangeNamed(""); err != nil || r.on {
		t.Errorf("no range: %+v %v", r, err)
	}
}

// With a range, the paths, their ticks and the keys' ghosts are only those
// of that part of the slash; Shift N sets the range in the window, from
// the moment shown to the moment shown, and clears it.
func TestTheOnionRangeLimitsThePaths(t *testing.T) {
	v := posingSlash(t, 0.15)
	useIronbound(t, v)
	who := v.personNow()
	v.tracePaths(who)
	whole := len(v.onion.main)
	start, _ := v.playing()
	v.onion.span = onionRange{on: true, from: 0.22, to: 0.41}
	v.tracePaths(who)
	if want := int(math.Ceil(0.19/pathStep-nearly)) + 1; len(v.onion.main) != want || len(v.onion.main) >= whole {
		t.Fatalf("%d points in the range, want %d (the whole has %d)", len(v.onion.main), want, whole)
	}
	g := v.ghostAt(who, start+0.22)
	first := g.Tip(figure.MainHand)
	if got := v.onion.main[0]; math.Abs(float64(got.X)-first[0]) > 1e-5 || math.Abs(float64(got.Y)-first[1]) > 1e-5 {
		t.Errorf("the range starts at %v, want the tip at 220 ms, %v", got, first)
	}
	if n := len(v.onion.ticks); n < 11 || n > 12 {
		t.Errorf("%d ticks in 190 ms", n)
	}
	for _, k := range v.onion.keys {
		if k < start+0.22-nearly || k > start+0.41+nearly {
			t.Errorf("a key's ghost at %v is outside the range", k-start)
		}
	}
	// Shift N in the window.
	v.onion.span = onionRange{}
	v.jump(start + 0.22)
	v.setOnionRange()
	if v.onion.setting != 1 || !strings.Contains(v.onionRangeWords(), "from 220 ms") {
		t.Errorf("the first press: %d %q", v.onion.setting, v.onionRangeWords())
	}
	v.jump(start + 0.41)
	v.setOnionRange()
	if !v.onion.span.on || v.onionRangeWords() != " 220-410 ms" {
		t.Errorf("the second press: %+v %q", v.onion.span, v.onionRangeWords())
	}
	v.setOnionRange()
	if v.onion.span.on || v.onionRangeWords() != "" {
		t.Errorf("the third press: %+v", v.onion.span)
	}
}

// A command-line range may be wholly after a short movement. It has no
// intersection with that playing, so neither view draws a point sampled
// after the movement as though it belonged to the requested range.
func TestAnOnionRangeOutsideTheMovementDrawsNoPath(t *testing.T) {
	v := posingSlash(t, 0.15)
	useIronbound(t, v)
	who := v.personNow()
	v.onion.span = onionRange{on: true, from: 10, to: 11}
	v.tracePaths(who)
	if len(v.onion.main) != 0 || len(v.onion.ticks) != 0 || len(v.onion.keys) != 0 {
		t.Fatalf("third-person paths outside the movement: %d points, %d ticks, %d keys", len(v.onion.main), len(v.onion.ticks), len(v.onion.keys))
	}
	_, yaw, pitch := eyeLens(0, 0)
	firstAt := func(p pose.Pose, off pose.Offsets, g pose.Gait) *figure.FirstPerson {
		return viewmodelOf(who, p, off, g, v.fx.reduced, yaw, pitch)
	}
	v.traceFirst(who, firstAt)
	if len(v.onion.fp.main) != 0 || len(v.onion.fp.ticks) != 0 {
		t.Fatalf("first-person paths outside the movement: %d points, %d ticks", len(v.onion.fp.main), len(v.onion.fp.ticks))
	}
}

// The edge against the path at the moment shown follows the moment, in
// both views, and is what the paths' tick at that frame says.
func TestTheEdgeNowFollowsTheMoment(t *testing.T) {
	v := posingSlash(t, 0.15)
	v.posed.on = false
	useIronbound(t, v)
	who := v.personNow()
	start, _ := v.playing()
	v.tracePaths(who)
	seen := map[float64]bool{}
	for _, ms := range []float64{150, 250, 300, 350} {
		v.jump(start + ms/1000)
		e := v.edgeNow(v.personNow())
		if !e.ok {
			t.Fatalf("%v ms: no angle", ms)
		}
		seen[math.Round(e.deg)] = true
		tick := v.onion.angles[int(math.Round(ms/1000/edgeEvery))]
		if math.Abs(tick.deg-e.deg) > 1e-6 || tick.still != e.still {
			t.Errorf("%v ms: the readout says %+v, the tick %+v", ms, e, tick)
		}
	}
	if len(seen) < 2 {
		t.Error("stepping did not change the angle")
	}
}

// A clip may be shown over the supported turn-in-place base. Its world-space
// blade path includes that base's changing facing, so every tracer sample must
// use the facing at the sampled moment rather than the yaw currently shown.
func TestTheEdgePathFollowsATurningBase(t *testing.T) {
	m := pose.Motions["slash"].OnBase(pose.Motions["turn in place"])
	v := &viewer{clip: newClip(m, pose.Standard)}
	v.clock = 0.3
	v.show(v.clip.at(v.clock))
	useIronbound(t, v)
	who := v.personNow()
	const sampled = 0.2
	got, _, _, _, ok := v.thirdTracer(who)(sampled)
	if !ok {
		t.Fatal("the tracer found no blade")
	}
	mo := v.clip.at(sampled)
	wantFigure := *who
	wantFigure.Pose = mo.anim.Pose()
	wantFigure.Yaw = float32(mo.anim.Facing())
	wantFigure.X, wantFigure.Z = float32(mo.body[0]), float32(mo.body[1]) // where the blow's step has carried the body (#235)
	want, _, _ := wantFigure.Blade()
	if d := math.Sqrt((got[0]-want[0])*(got[0]-want[0]) + (got[1]-want[1])*(got[1]-want[1]) + (got[2]-want[2])*(got[2]-want[2])); d > 1e-6 {
		t.Errorf("the tracer's turning-base tip is %v, want %v (gap %v)", got, want, d)
	}
}

// fpClip reads a clip whose first-person keys leave the chest to the
// third-person keys, which turn it, or set it themselves.
func fpClip(t *testing.T, fpJoints string) *pose.Action {
	t.Helper()
	src := `{"$schema_version": 1, "action": "edge", "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "linear", "joints": {}},
    {"ms": 100, "name": "turn", "ease": "linear", "joints": {"ChestTwist": -8, "ArmR": 40}},
    {"ms": 200, "joints": {}}
  ],
  "first_person": {"keys": [
    {"ms": 0, "ease": "linear", "joints": {` + fpJoints + `}},
    {"ms": 200, "joints": {` + fpJoints + `}}
  ]}}`
	a, err := pose.ReadClip("edge.json", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// A first-person key that leaves the chest to a third-person key that
// turns it is warned about, naming the joint and the key; one that sets
// the chest is not; a joint keyed in first person is its own.
func TestFirstPersonKeysThatFollowTheBodyAreWarned(t *testing.T) {
	a := fpClip(t, `"ArmR": 60`)
	w := a.FPBodyWarnings(0.1)
	if len(w) != 1 || !strings.Contains(w[0], "ChestTwist -8") || !strings.Contains(w[0], "key 2 (turn)") {
		t.Errorf("warnings %q", w)
	}
	if s := a.FPSource(pose.JointNamed("ArmR"), 0.1); !s.Own {
		t.Errorf("ArmR is set by the first-person keys: %+v", s)
	}
	if s := a.FPSource(pose.JointNamed("ChestTwist"), 0.1); !s.Third || s.Key != 1 || s.Value != -8 {
		t.Errorf("ChestTwist: %+v", s)
	}
	if s := a.FPSource(pose.JointNamed("NeckNod"), 0.1); s.Own || s.Third {
		t.Errorf("NeckNod follows what is under: %+v", s)
	}
	set := fpClip(t, `"ArmR": 60, "ChestTwist": 0`)
	if w := set.FPBodyWarnings(0.1); len(w) != 0 {
		t.Errorf("a clip that sets the chest: %q", w)
	}
	// The shipped slash keeps design's known warnings (#232): its first
	// person follows the third person's chest at the hit, on purpose. The
	// slam sets the chest and the shoulder blades in every key.
	if w := pose.Slash.FPBodyWarnings(0.332); len(w) != 2 || !strings.Contains(w[0], "ChestTwist -8 from key 5") || !strings.Contains(w[1], "ChestLean 4 from key 5") {
		t.Errorf("the shipped slash: %q", w)
	}
	for _, at := range pose.Slam.Moments(49) {
		if w := pose.Slam.FPBodyWarnings(at); len(w) != 0 {
			t.Errorf("the shipped slam at %v s: %q", at, w)
		}
	}
}

// While the first-person keys are posed (Tab), the panel tags each joint
// they leave with where it comes from: the third-person key, or under.
func TestThePanelNamesWhereAFirstPersonJointComesFrom(t *testing.T) {
	v := posingSlash(t, 0.332)
	chest := row{j: pose.JointNamed("ChestTwist")}
	joints[chest.j].set(&v.posed.pose, -8)
	v.keyPose()
	if v.ed.noteBad {
		t.Fatal(v.ed.note)
	}
	if tag := v.fpTag(chest); tag != "" {
		t.Errorf("the clip's own keys are posed: tag %q", tag)
	}
	v.toggleTrack()
	hit := pose.Slash.KeyAt(0.332)
	if tag := v.fpTag(chest); tag != "3P key "+itoa(hit+1) {
		t.Errorf("ChestTwist's tag %q, want 3P key %d", tag, hit+1)
	}
	if from := v.fpFrom(chest); !strings.Contains(from, "from third-person key") || !strings.Contains(from, "-8") {
		t.Errorf("ChestTwist from %q", from)
	}
	if tag := v.fpTag(row{j: pose.JointNamed("ElbowR")}); tag != "" {
		t.Errorf("ElbowR, keyed in first person, is tagged %q", tag)
	}
	if tag := v.fpTag(row{j: pose.JointNamed("NeckNod")}); tag != "under" {
		t.Errorf("NeckNod's tag %q", tag)
	}
	v.view = firstView
	found := false
	for _, w := range v.windowWarnings() {
		found = found || strings.Contains(w, "ChestTwist")
	}
	if !found {
		t.Errorf("no warning in the window: %q", v.windowWarnings())
	}
}

// useIronbound puts the built-in characters in the window, unloaded, and
// chooses Ironbound, who holds a sword and a shield.
func useIronbound(t *testing.T, v *viewer) {
	t.Helper()
	v.models = figure.Shapes()
	v.names = nil
	for i := range v.models {
		v.names = append(v.names, v.models[i].Name)
		if v.models[i].Name == "Ironbound" {
			v.model = i
		}
	}
	if v.models[v.model].Name != "Ironbound" || v.models[v.model].Shield == nil {
		t.Fatal("no Ironbound with a shield")
	}
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }

// A slam on a character with no shield, or a slash with no sword, warns
// at the top and names a character that has one; Ironbound gives none.
func TestAMissingShieldOrSwordIsWarned(t *testing.T) {
	v := posingIn(t, "slam", 0.1)
	v.posed.on = false
	v.models = append(v.models, figure.Model{Name: "Ironbound", Body: pose.Standard, Weapon: &figure.Item{Name: "sword"}, Shield: &figure.Item{Name: "shield", Slot: figure.OffHand}})
	w := v.gearWarnings()
	if len(w) != 1 || !strings.Contains(w[0], "Wayfarer holds no shield") || !strings.Contains(w[0], "-model Ironbound") {
		t.Errorf("the slam on Wayfarer: %q", w)
	}
	v.view = firstView
	v.clip.m = pose.Motions["slash"]
	w = v.gearWarnings()
	if len(w) != 2 || !strings.Contains(w[0], "no sword") || !strings.Contains(w[1], "first-person shield") {
		t.Errorf("the slash in first person on Wayfarer: %q", w)
	}
	v.model = 1
	if w := v.gearWarnings(); len(w) != 0 {
		t.Errorf("Ironbound: %q", w)
	}
	v.model, v.view = 0, thirdView
	v.clip.m = pose.Motions["stand"]
	if w := v.gearWarnings(); len(w) != 0 {
		t.Errorf("standing in third person: %q", w)
	}
	v.onion.mode = onionPath
	if w := v.gearWarnings(); len(w) != 1 || !strings.Contains(w[0], "edge ticks") {
		t.Errorf("paths with no sword: %q", w)
	}
}

// A handle of the easing graph follows the mouse within the file's
// limits, and the press takes the nearer handle.
func TestACurveHandleStopsAtTheLimits(t *testing.T) {
	box := rl.NewRectangle(100, 100, 140, 140)
	for _, c := range []struct {
		at   rl.Vector2
		x, y float64
	}{
		{graphAt(box, 0.5, 0.5), 0.5, 0.5},
		{rl.NewVector2(0, -1000), 0, 2},
		{rl.NewVector2(1000, 1000), 1, -1},
	} {
		if x, y := graphPoint(box, c.at); math.Abs(x-c.x) > 1e-6 || math.Abs(y-c.y) > 1e-6 {
			t.Errorf("%v: %v, %v; want %v, %v", c.at, x, y, c.x, c.y)
		}
	}
	h := [4]float64{0.42, 0, 0.58, 1}
	if got := handleNear(box, h, graphAt(box, 0.43, 0.02)); got != 1 {
		t.Errorf("near the first: %d", got)
	}
	if got := handleNear(box, h, graphAt(box, 0.58, 0.97)); got != 2 {
		t.Errorf("near the second: %d", got)
	}
	if got := handleNear(box, h, graphAt(box, 0.1, 0.9)); got != 0 {
		t.Errorf("far from both: %d", got)
	}
	if got := dragHandle(h, 2, 3, -5); got != [4]float64{0.42, 0, 1, -1} {
		t.Errorf("dragged past the limits: %v", got)
	}
	if err := pose.CheckHandles(dragHandle(h, 1, -2, 9)); err != nil {
		t.Errorf("a clamped handle is refused: %v", err)
	}
}

// Dragging a handle changes the key's curve at once, so the action plays
// with it; Ctrl Z takes the drag back and Ctrl Y does it again; Ctrl S
// writes the new curve, which the strict reader reads. The same goes for
// a first-person key.
func TestDraggingACurveHandleEditsAndSaves(t *testing.T) {
	for _, fp := range []bool{false, true} {
		v := posingSlash(t, 0.25)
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
		if fp {
			v.toggleTrack()
		}
		a, tm, _ := v.editing()
		tr := v.track(a)
		seg, ok := segmentAt(tr.Keys(), tm)
		if !ok {
			t.Fatal("no segment")
		}
		if err := tr.SetEase(seg.index, pose.Curve); err != nil {
			t.Fatal(err)
		}
		mo := v.clip.at(v.clock)
		playedBefore := mo.anim.Pose()
		snap := snapshot{act: a, clip: a.State(), posed: v.posed.pose, posedOff: v.posed.off, posedFP: v.posed.fp}
		v.curveBefore = &snap
		undos := len(v.ed.undo)
		want := [4]float64{0.05, 1.6, 0.3, 1}
		v.setHandles(a, tr, seg.index, want)
		if got := tr.Keys()[seg.index].Handles; got != want {
			t.Fatalf("fp %v: handles %v", fp, got)
		}
		if len(v.ed.undo) != undos+1 || v.curveBefore != nil {
			t.Errorf("fp %v: one drag is not one change to undo", fp)
		}
		if !fp {
			mo := v.clip.at(v.clock)
			if played := mo.anim.Pose(); played == playedBefore {
				t.Error("the action does not play the new curve")
			}
		}
		v.setHandles(a, tr, seg.index, [4]float64{0.05, 1.7, 0.3, 1}) // the same drag goes on
		if len(v.ed.undo) != undos+1 {
			t.Errorf("fp %v: the drag's second move is a change of its own", fp)
		}
		v.undoOrRedo(false)
		if got := v.track(a).Keys()[seg.index].Handles; got == want || got[1] == 1.7 {
			t.Errorf("fp %v: undone, the handles are %v", fp, got)
		}
		v.undoOrRedo(true)
		v.save()
		if v.ed.noteBad {
			t.Fatalf("fp %v: not saved: %s", fp, v.ed.note)
		}
		file, err := os.ReadFile(filepath.Join(dir, "animation", "slash.json"))
		if err != nil {
			t.Fatal(err)
		}
		saved, err := pose.ReadClip("slash.json", file)
		if err != nil {
			t.Fatalf("fp %v: the strict reader refuses the saved file: %v", fp, err)
		}
		got := saved.Track(fp).Keys()[seg.index]
		if got.Ease != pose.Curve || got.Handles != [4]float64{0.05, 1.7, 0.3, 1} {
			t.Errorf("fp %v: saved %v %v", fp, got.Ease, got.Handles)
		}
		if !bytes.Contains(file, []byte(`"curve": [0.05, 1.7, 0.3, 1]`)) {
			t.Errorf("fp %v: the file does not hold the curve", fp)
		}
	}
}

// A -data reload can land after a handle was grabbed but before it first
// moved. The saved undo snapshot belongs to the Action that the reload
// replaces, so the reload must end that uncommitted drag.
func TestADataReloadCancelsAnUncommittedCurveDrag(t *testing.T) {
	v := posingSlash(t, 0.25)
	v.curveDrag = 1
	v.curveBefore = &snapshot{act: pose.Slash, clip: pose.Slash.State()}
	v.dataReloaded()
	if v.curveDrag != 0 || v.curveBefore != nil {
		t.Errorf("the reload left a stale curve drag: handle %d, snapshot %v", v.curveDrag, v.curveBefore != nil)
	}
}

// -check writes the same JSON every time, at each -at moment or every
// frame, with the window's numbers: the time, the part, HIT, the edge in
// each view, the shield and the fist, the feet and the warnings.
func TestTheChecksFileIsTheSameEachTime(t *testing.T) {
	v := posingIn(t, "slam", 0.1)
	v.posed.on = false
	m := &v.models[v.model]
	m.Rig = pose.Standard.Rig()
	v.view = bothView
	dir := t.TempDir()
	var files [][]byte
	for i := range 2 {
		path := filepath.Join(dir, itoa(i)+".json")
		if err := v.writeCheck(path, nil, windowW, windowH); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, b)
	}
	if !bytes.Equal(files[0], files[1]) {
		t.Error("two runs wrote different files")
	}
	var c checkFile
	if err := json.Unmarshal(files[0], &c); err != nil {
		t.Fatal(err)
	}
	if want := int(math.Floor(pose.Slam.Length()*60+nearly)) + 1; len(c.Frames) != want {
		t.Errorf("%d frames, want %d", len(c.Frames), want)
	}
	hits := 0
	for _, f := range c.Frames {
		if f.Hit {
			hits++
		}
		if f.Third == nil || f.First == nil {
			t.Fatalf("%v ms: a view is missing with -view both", f.MS)
		}
		if f.First.Shield != "none" || f.First.ShieldPct != nil {
			t.Errorf("%v ms: Wayfarer's shield %q", f.MS, f.First.Shield)
		}
	}
	if hits != 1 {
		t.Errorf("%d frames say HIT", hits)
	}
	if len(c.Warnings) == 0 || !strings.Contains(c.Warnings[0], "no shield") {
		t.Errorf("warnings %q", c.Warnings)
	}
	useIronbound(t, v)
	path := filepath.Join(dir, "iron.json")
	if err := v.writeCheck(path, []string{"hit"}, windowW, windowH); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	c = checkFile{}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if f := c.Frames[0].First; len(c.Warnings) != 0 || f.Shield != "on screen" || f.ShieldPct == nil || f.FistHidden == nil || f.FistTried == 0 || f.Edge == nil {
		t.Errorf("Ironbound at the hit: %q %+v", c.Warnings, f)
	}
	path = filepath.Join(dir, "at.json")
	if err := v.writeCheck(path, []string{"hit", "500"}, windowW, windowH); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(path)
	c = checkFile{}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Frames) != 2 || math.Abs(c.Frames[0].MS-pose.Slam.HitTime()*1000) > 1e-6 || !c.Frames[0].Hit || c.Frames[1].MS != 500 {
		t.Errorf("-at hit,500: %+v", c.Frames)
	}
}

// -check goes with a movement and not with the options that make
// pictures; -out -cam first makes a sheet at the -frames moments.
func TestCheckOptions(t *testing.T) {
	has := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, m := range names {
				if m == n {
					return true
				}
			}
			return false
		}
	}
	if err := checkCheckOptions("a.json", "slam", has("check", "view")); err != nil {
		t.Error(err)
	}
	if err := checkCheckOptions("a.json", "", has("check")); err == nil {
		t.Error("-check with no movement was taken")
	}
	for _, o := range []string{"snap", "out", "frames-out"} {
		if err := checkCheckOptions("a.json", "slam", has("check", o)); err == nil || !strings.Contains(err.Error(), "-"+o) {
			t.Errorf("-check with -%s: %v", o, err)
		}
	}
	if got := sheetMoments(4, 0.05); got != "0,50,100,150" {
		t.Errorf("sheet moments %q", got)
	}
}

// -move and -vfx resolve to a movement after the early -check option
// validation, so that validation must accept both documented aliases.
func TestCheckAcceptsMovementAliases(t *testing.T) {
	for _, alias := range []string{"move", "vfx"} {
		has := func(name string) bool { return name == "check" || name == alias }
		if err := checkCheckOptions("a.json", "", has); err != nil {
			t.Errorf("-check with -%s: %v", alias, err)
		}
	}
}
