package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func givenOf(names ...string) func(string) bool {
	return func(n string) bool { return slices.Contains(names, n) }
}

func TestVFXPicksTheMoveAndItsEffect(t *testing.T) {
	start := picked{model: "1"}
	for _, c := range []struct {
		vfx, move string
		given     []string
		model     string
		want      picked
		says      string
	}{
		{vfx: "swing", want: picked{model: "1", motion: "slash", effects: true}},
		{vfx: "SLAM", want: picked{model: "1", motion: "slam", effects: true}},
		{vfx: "slam", given: []string{"model"}, model: "2", want: picked{model: "2", motion: "slam", effects: true}},
		{vfx: "lunge", want: picked{model: "Cinderhound", motion: "attack", telegraph: true, carves: true}},
		{vfx: "regrow", want: picked{model: "1", motion: "stand", regrow: true}},
		{vfx: "sproutling-land", want: picked{model: "Sproutling", motion: "attack", telegraph: true}},
		{vfx: "lunge", given: []string{"model"}, model: "cinderhound", want: picked{model: "Cinderhound", motion: "attack", telegraph: true, carves: true}},
		{vfx: "lunge", given: []string{"model"}, model: "Sproutling", says: "Cinderhound's"},
		{vfx: "slam", move: "slam", want: picked{model: "1", motion: "slam", effects: true}},
		{vfx: "slam", move: "swing", says: "does not go with it"},
		{vfx: "slam", given: []string{"motion"}, says: "leave out -motion"},
		{vfx: "defeat", want: picked{model: "Sproutling", motion: "stand", defeat: true}},
		{vfx: "break-crate", says: "not built yet"},
		{vfx: "break-crate", says: "not built yet"},
		{vfx: "boom", says: `no effect called "boom"; the effects are swing, slam, lunge, sproutling-land`},
		{move: "swing", want: picked{model: "1", motion: "slash"}},
		{move: "dodge", want: picked{model: "1", motion: "roll"}},
		{move: "lunge", want: picked{model: "Cinderhound", motion: "attack"}},
		{move: "kick", says: "the moves are swing, slam, dodge, lunge"},
	} {
		p := start
		if c.model != "" {
			p.model = c.model
		}
		got, err := pickEffect(c.vfx, c.move, givenOf(c.given...), p)
		if c.says != "" {
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("-vfx %q -move %q: got %v, want an error saying %q", c.vfx, c.move, err, c.says)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("-vfx %q -move %q: got %+v %v, want %+v", c.vfx, c.move, got, err, c.want)
		}
	}
	// Every effect and move plays a movement there is.
	for _, e := range append(slices.Clone(effects), moves...) {
		if e.model == "" {
			if _, ok := pose.Motions[e.motion]; !ok {
				t.Errorf("%s plays %q, which is no movement", e.name, e.motion)
			}
		}
	}
}

func TestALaterLaneRegistersItsEffect(t *testing.T) {
	was, coming := slices.Clone(effects), slices.Clone(comingEffects)
	t.Cleanup(func() { effects, comingEffects = was, coming })
	registerEffect(effect{name: "break-crate", motion: "stand"})
	if _, err := effectNamed("break-crate"); err != nil {
		t.Errorf("a registered effect is refused: %v", err)
	}
	if slices.Contains(comingEffects, "break-crate") {
		t.Error("a registered effect is still coming")
	}
	defer func() {
		if recover() == nil {
			t.Error("an effect registered twice is taken")
		}
	}()
	registerEffect(effect{name: "swing", motion: "slash"})
}

func TestMaterialIsTheGround(t *testing.T) {
	for _, c := range []struct {
		material, ground string
		mGiven, gGiven   bool
		want             world.BlockID
		says             string
	}{
		{ground: "grass", want: world.Grass},
		{ground: "stone", gGiven: true, want: world.Stone},
		{material: "sand", mGiven: true, ground: "grass", want: world.Sand},
		{material: "Planks", mGiven: true, ground: "grass", want: world.Planks},
		{material: "brick", mGiven: true, ground: "brick", gGiven: true, want: world.Brick},
		{material: "dirt", mGiven: true, ground: "stone", gGiven: true, says: "say different grounds"},
		{material: "snow", mGiven: true, ground: "grass", says: "no snow block yet"},
		{material: "lava", mGiven: true, ground: "grass", says: `no material called "lava"`},
		{ground: "lava", gGiven: true, says: `no ground called "lava"`},
	} {
		got, err := pickGround(c.material, c.ground, c.mGiven, c.gGiven)
		if c.says != "" {
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("%+v: got %v, want %q", c, err, c.says)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%+v: got %v %v, want %v", c, got, err, c.want)
		}
	}
	// Every built material is a ground G steps through.
	for _, m := range materials {
		if m.built && !slices.Contains(grounds, m.block) {
			t.Errorf("%s is not among the grounds", m.name)
		}
	}
}

func TestCamReadsPresetsAndNumbers(t *testing.T) {
	for _, name := range []string{"third", "TOP", "low", "side"} {
		c, err := parseCam(name)
		if err != nil || c.first {
			t.Errorf("%s: %+v %v", name, c, err)
		}
	}
	if c, _ := parseCam("third"); c.cam != homeCamera {
		t.Errorf("third is %+v, want the window's start camera", c.cam)
	}
	if c, err := parseCam("first"); err != nil || !c.first {
		t.Errorf("first: %+v %v", c, err)
	}
	c, err := parseCam("-90, 30, 10")
	if err != nil {
		t.Fatal(err)
	}
	f := focus{middle: 1, span: 3}
	from, at := f.eyeFor(c.cam)
	d := [3]float64{float64(from[0] - at[0]), float64(from[1] - at[1]), float64(from[2] - at[2])}
	dist := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
	pitch := math.Asin(d[1]/dist) * 180 / math.Pi
	yaw := math.Atan2(d[2], d[0]) * 180 / math.Pi
	if math.Abs(dist-10) > 1e-4 || math.Abs(pitch-30) > 1e-3 || math.Abs(yaw+90) > 1e-3 || c.cam.angle != 270 {
		t.Errorf("-cam -90,30,10 stands %v blocks away at %v degrees up and %v round (angle %v)", dist, pitch, yaw, c.cam.angle)
	}
	// The top view is as far away as the start camera, looking down.
	top, _ := parseCam("top")
	from, at = f.eyeFor(top.cam)
	home, hat := f.eyeFor(homeCamera)
	far := func(a, b [3]float32) float64 {
		return math.Sqrt(float64((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2])))
	}
	if math.Abs(far(from, at)-far(home, hat)/math.Sqrt(1+homeCamera.rise*homeCamera.rise)) > 1e-3 || from[1]-at[1] < 0.9*float32(far(from, at)) {
		t.Errorf("top: from %v at %v", from, at)
	}
	// The mouse and the wheel keep a top view and a distance in blocks.
	if got := top.cam.moved(0, 0, 0); got != top.cam {
		t.Errorf("the top view moved with nothing done: %+v", got)
	}
	if got := c.cam.moved(0, 0, 1); !(got.dist < c.cam.dist) || got.zoom != c.cam.zoom {
		t.Errorf("the wheel did not bring a camera in blocks nearer: %+v", got)
	}
	// The interactive window calls moved even with no mouse input. Every
	// accepted pitch and distance must survive that first update unchanged.
	for _, at := range []string{"0,-10,0.5", "0,85,0.5", "0,85,200"} {
		extreme, err := parseCam(at)
		if err != nil {
			t.Fatal(err)
		}
		if got := extreme.cam.moved(0, 0, 0); got != extreme.cam {
			t.Errorf("-cam %s changes without mouse input: %+v to %+v", at, extreme.cam, got)
		}
	}
	for _, bad := range []string{"near", "1,2", "1,2,3,4", "x,10,5", "0,90,5", "0,-20,5", "0,10,0.1", "0,10,500", "NaN,10,5"} {
		if _, err := parseCam(bad); err == nil {
			t.Errorf("-cam %s is taken", bad)
		}
	}
}

func TestCamGoesWithTheOtherOptions(t *testing.T) {
	third, _ := parseCam("top")
	first, _ := parseCam("first")
	for _, c := range []struct {
		cam   camSpec
		given []string
		view  string
		sheet bool
		says  string
	}{
		{cam: third},
		{cam: third, sheet: true},
		{cam: third, given: []string{"view"}, view: "both"},
		{cam: first},
		{cam: first, given: []string{"view"}, view: "first"},
		{cam: third, given: []string{"angle"}, says: "give one"},
		{cam: first, sheet: true, says: "first-person sheet"},
		{cam: first, given: []string{"view"}, view: "both", says: "different views"},
		{cam: third, given: []string{"view"}, view: "first", says: "shows none"},
	} {
		err := checkCam(c.cam, givenOf(c.given...), c.view, c.sheet)
		if (c.says == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.says)) {
			t.Errorf("%+v: %v, want %q", c, err, c.says)
		}
	}
}

// -seed scatters the debris the same way each time; -noshake keeps the
// hold but not the shake; the readout says what is not as the game plays.
func TestSeedAndNoShake(t *testing.T) {
	t.Cleanup(func() { impact.SetQuality(impact.High) })
	thrown := func(fx preview) []impact.Piece {
		c := newClipWith(pose.Motions["slam"], pose.Standard, fx)
		mo := c.at(pose.Slam.HitTime() + 0.05)
		p, _, _ := mo.thrown.Counts()
		if p == 0 {
			t.Fatal("the slam threw nothing up")
		}
		return mo.thrown.Pieces()
	}
	fx := preview{on: true, block: world.Stone, seed: 7}
	if len(thrown(fx)) == 0 {
		t.Fatal("no pieces")
	}
	a := newClipWith(pose.Motions["slam"], pose.Standard, fx).at(0.5)
	b := newClipWith(pose.Motions["slam"], pose.Standard, fx).at(0.5)
	other := fx
	other.seed = 8
	o := newClipWith(pose.Motions["slam"], pose.Standard, other).at(0.5)
	if !sameThrown(a.thrown, b.thrown) || sameThrown(a.thrown, o.thrown) {
		t.Error("a seed does not repeat its debris, or two seeds throw the same")
	}

	quiet := preview{on: true, noshake: true, block: world.Grass}
	if quiet.shakes() || !(preview{on: true}).shakes() || (preview{on: true, reduced: true}).shakes() {
		t.Error("shakes() is wrong")
	}
	if quiet.hold(pose.Slam) == 0 {
		t.Error("-noshake took the hold away")
	}
	impact.SetQuality(impact.Low)
	if got := (preview{on: true, noshake: true, seed: 3, block: world.Stone}).describe(); got != "the hit as the game shows it, on stone, effects low, seed 3, no shake" {
		t.Errorf("describe: %q", got)
	}
}

// sameThrown says whether two Effects threw the same: as a picture of
// them would show, by the colours and the counts, and by a copy of each
// taken on by the same time landing in the same place.
func sameThrown(a, b impact.Effects) bool {
	pa, da, fa := a.Counts()
	pb, db, fb := b.Counts()
	if pa != pb || da != db || fa != fb {
		return false
	}
	return slices.Equal(a.Pieces(), b.Pieces())
}

func TestSlowedFramesAreMoreOverTheSameMovement(t *testing.T) {
	v := viewer{clip: newClip(pose.Motions["slash"], pose.Standard)}
	real, err := v.frameShots(60)
	if err != nil {
		t.Fatal(err)
	}
	slowed, err := v.frameShots(60 * 4)
	if err != nil {
		t.Fatal(err)
	}
	// The same movement, from its start to its end, four frames to each.
	length, _ := v.frameSpan()
	if len(slowed) < 4*(len(real)-1)+1 || slowed[len(slowed)-1].t > length+nearly || length-slowed[len(slowed)-1].t >= 1.0/240 {
		t.Errorf("%d slowed frames ending at %v; %d real; the movement is %v s", len(slowed), slowed[len(slowed)-1].t, len(real), length)
	}
	for i, r := range real {
		if math.Abs(slowed[4*i].t-r.t) > 1e-12 {
			t.Fatalf("slowed frame %d at %v, real frame %d at %v", 4*i, slowed[4*i].t, i, r.t)
		}
	}
	hits := 0
	for _, s := range slowed {
		if s.hit {
			hits++
		}
	}
	if hits != 1 {
		t.Errorf("%d slowed frames are HIT, want 1", hits)
	}
}

func TestTheVideoIsOptional(t *testing.T) {
	was := lookFFmpeg
	t.Cleanup(func() { lookFFmpeg = was })
	dir := t.TempDir()
	lookFFmpeg = func() (string, error) { return "", errors.New("not found") }
	if note := makeVideo(dir, 10, 60); !strings.Contains(note, "not on the PATH") {
		t.Errorf("with no ffmpeg: %q", note)
	}
	lookFFmpeg = func() (string, error) { return filepath.Join(dir, "no-such-ffmpeg"), nil }
	if note := makeVideo(dir, 10, 60); !strings.Contains(note, "ffmpeg failed") {
		t.Errorf("with a broken ffmpeg: %q", note)
	}
	if _, err := os.Stat(filepath.Join(dir, videoName)); err == nil {
		t.Error("a video was made")
	}
	for _, a := range videoArgs("-y", 2, 30) {
		if strings.Contains(a, "movement.mp4") && !filepath.IsAbs(a) {
			t.Errorf("the video's path %q is not absolute: a folder named -y reads as an option", a)
		}
	}
	args := strings.Join(videoArgs("out", 12000, 30), " ")
	for _, want := range []string{"-framerate 30", filepath.Join("out", "frame-%05d.png"), "-pix_fmt yuv420p", filepath.Join("out", videoName), "-nostdin"} {
		if !strings.Contains(args, want) {
			t.Errorf("ffmpeg %s: no %q", args, want)
		}
	}
	// A folder with a video already is refused, as one with frames is.
	if err := os.WriteFile(filepath.Join(dir, videoName), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := newFrameWriter(dir, 2, 60, 1); err == nil || !strings.Contains(err.Error(), videoName) {
		t.Errorf("a folder with a video: %v", err)
	}
}
