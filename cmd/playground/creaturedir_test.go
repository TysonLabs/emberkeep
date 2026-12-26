package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// draftCreature makes a creature's folder that is not built in: the
// Cinderhound's parts under a new name, with the clips named. A clip that
// hits has a hit; one that loops lasts 777 ms, which no frame rate shares
// out evenly.
func draftCreature(t *testing.T, hits, others, loops []string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "draft_hound")
	from := "../../models/creatures/cinderhound"
	files, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(from, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if f.Name() == creature.File {
			b = bytes.Replace(b, []byte(`"name": "Cinderhound"`), []byte(`"name": "Draft Hound"`), 1)
		}
		writeAt(t, filepath.Join(dir, f.Name()), b)
	}
	for _, name := range hits {
		draftClip(t, filepath.Join(dir, clipFolder), name, true, false)
	}
	for _, name := range others {
		draftClip(t, filepath.Join(dir, clipFolder), name, false, false)
	}
	for _, name := range loops {
		draftClip(t, filepath.Join(dir, clipFolder), name, false, true)
	}
	return dir
}

func writeAt(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func draftClip(t *testing.T, dir, name string, hits, loops bool) {
	t.Helper()
	key := func(ms int, head, ahead float64) map[string]any {
		return map[string]any{"ms": ms, "ease": "in-out", "joints": map[string]float64{"head.pitch": head, "root.forward": ahead}}
	}
	c := map[string]any{"$schema_version": 1, "action": name, "layer": "full"}
	if loops {
		c["loop"], c["blend_ms"] = true, 100
		c["keys"] = []any{key(0, 0, 0), key(400, 20, 0), key(777, 0, 0)}
	} else {
		c["phases"] = map[string]int{"windup_ms": 400, "strike_ms": 200, "recover_ms": 237}
		c["hit_ms"] = 400
		c["keys"] = []any{key(0, 0, 0), key(400, 25, 1.5), key(837, 0, 1.5)}
		if hits {
			c["hit"] = map[string]any{"shape": "strip", "length": 3, "width": 1}
		}
	}
	keys := c["keys"].([]any)
	delete(keys[len(keys)-1].(map[string]any), "ease") // the last key eases to nothing
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, filepath.Join(dir, name+".json"), b)
}

// openDraft reads a folder as -creature-dir does, until the test ends.
func openDraft(t *testing.T, dir, data string) *external {
	t.Helper()
	e, err := openExternal(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	outside = e
	t.Cleanup(func() { outside = nil })
	return e
}

// TestCreatureFromAFolder checks that a creature that is not built in is
// read with its clips, and that every name for a clip finds it.
func TestCreatureFromAFolder(t *testing.T) {
	e := openDraft(t, draftCreature(t, []string{"snap"}, []string{"special", "hit"}, []string{"idle"}), "")
	k := e.kind
	if k.Name != "Draft Hound" || creature.Named("draft_hound") != nil {
		t.Fatalf("read %q", k.Name)
	}
	var said bytes.Buffer
	printAnims(&said, k)
	want := "attack\nrun\nstand\nturn\nwalk\nhit\nidle\nsnap\nspecial\nturntable\n"
	if said.String() != want {
		t.Errorf("the clips are listed as %q, want %q", said.String(), want)
	}
	for ask, want := range map[string]string{"attack": "attack", "snap": "attack", "special": "special", "hit": "hit", "walk": "walk", "turntable": turntable} {
		if got, err := resolveAnim(k, k.Name, ask); err != nil || got != want {
			t.Errorf("-anim %s is %q (%v), want %q", ask, got, err, want)
		}
	}
	if c := clipOf(k, "attack"); c != k.Clips["snap"] {
		t.Error("the attack is not the one clip that hits")
	}
	// The window lists the attack once, by that name.
	if got := beastMotions(k); !slices.Contains(got, "attack") || slices.Contains(got, "snap") {
		t.Errorf("the window lists %v", got)
	}
}

// TestCreatureClipNotFound checks that nothing is guessed: an unknown name
// lists what there is, and several clips that hit are named.
func TestCreatureClipNotFound(t *testing.T) {
	k := openDraft(t, draftCreature(t, []string{"snap", "stomp"}, nil, nil), "").kind
	if _, err := resolveAnim(k, k.Name, "special"); err == nil || !strings.Contains(err.Error(), "snap, stomp, turntable") {
		t.Errorf("-anim special: %v", err)
	}
	if _, err := resolveAnim(k, k.Name, "attack"); err == nil || !strings.Contains(err.Error(), "snap, stomp") {
		t.Errorf("-anim attack with two clips that hit: %v", err)
	}
	if slices.Contains(animNames(k), "attack") {
		t.Error("an attack that cannot be told is listed")
	}
	k = openDraft(t, draftCreature(t, []string{"snap", "attack"}, nil, nil), "").kind
	if c, err := attackOf(k); err != nil || c != k.Clips["attack"] {
		t.Errorf("a clip called attack is not the attack (%v)", err)
	}
	k = openDraft(t, draftCreature(t, nil, nil, nil), "").kind
	if _, err := resolveAnim(k, k.Name, "attack"); err == nil {
		t.Error("a creature with no clips has an attack")
	}
}

// TestCreatureFolderMistakes checks that each mistake is named.
func TestCreatureFolderMistakes(t *testing.T) {
	dir := draftCreature(t, nil, nil, nil)
	if err := os.Remove(filepath.Join(dir, "jaw.vox")); err != nil {
		t.Fatal(err)
	}
	broken := draftCreature(t, nil, nil, nil)
	writeAt(t, filepath.Join(broken, creature.File), []byte("{"))
	clip := draftCreature(t, nil, nil, nil)
	writeAt(t, filepath.Join(clip, clipFolder, "special.json"), []byte("{"))
	for path, want := range map[string]string{
		filepath.Join(dir, "none"):        "no such folder",
		filepath.Join(dir, creature.File): "not a folder",
		t.TempDir():                       creature.File,
		dir:                               "jaw.vox",
		broken:                            creature.File,
		clip:                              "special.json",
	} {
		if _, err := openExternal(path, ""); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want it to name %q", path, err, want)
		}
	}
}

// TestCreatureClipsFromData checks which clips win: those of -data's
// folder for the creature, whole, when it is there.
func TestCreatureClipsFromData(t *testing.T) {
	dir, data := draftCreature(t, []string{"snap"}, nil, nil), t.TempDir()
	if k := openDraft(t, dir, data).kind; k.Clips["snap"] == nil {
		t.Error("the creature's own clips are not read when -data has none")
	}
	draftClip(t, filepath.Join(data, "animation", "draft_hound"), "special", false, false)
	if k := openDraft(t, dir, data).kind; k.Clips["special"] == nil || k.Clips["snap"] != nil {
		t.Errorf("with -data's clips it has %v", animNames(k))
	}
}

// TestCreatureFolderStamp checks that a save shows, through a link too,
// and that a mistake keeps the last good creature.
func TestCreatureFolderStamp(t *testing.T) {
	dir := draftCreature(t, []string{"snap"}, nil, nil)
	path, real := filepath.Join(dir, clipFolder, "snap.json"), filepath.Join(t.TempDir(), "elsewhere.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, real, b)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, path); err != nil {
		t.Skip("no links here:", err)
	}
	e := openDraft(t, dir, "")
	was, good := e.stamp(), e.kind
	writeAt(t, real, append(b, '\n', '{'))
	if e.stamp() == was {
		t.Error("a clip changed behind its link, and the stamp is the same")
	}
	if err := e.read(); err == nil || e.kind != good {
		t.Errorf("a broken clip: %v; the last good creature is gone: %v", err, e.kind != good)
	}
}

// TestPreviewOptions checks what does not go together.
func TestPreviewOptions(t *testing.T) {
	dir := t.TempDir()
	in := func(name string) string { return filepath.Join(dir, name) }
	for _, c := range []struct {
		o     previewOptions
		given string
		want  string // in the error, or "" for none
	}{
		{previewOptions{creatureDir: dir, list: true}, "creature-dir list-anims", ""},
		{previewOptions{creatureDir: dir}, "creature-dir model", "-model"},
		{previewOptions{creatureDir: dir}, "creature-dir set-key", "-set-key"},
		{previewOptions{creatureDir: ""}, "creature-dir", "empty"},
		{previewOptions{list: true}, "list-anims out", "-out"},
		{previewOptions{sheet: in("a.png")}, "out-sheet pose cell", ""},
		{previewOptions{sheet: in("a.png")}, "out-sheet out", "-out"},
		{previewOptions{sheet: in("a.png"), anim: "walk"}, "out-sheet anim", "-pose"},
		{previewOptions{sheet: in("a.gif")}, "out-sheet", ".png"},
		{previewOptions{anim: "walk", gif: in("a.gif"), mp4: in("a.mp4")}, "anim out-gif out-mp4 fps slow angle cam cell light", ""},
		{previewOptions{gif: in("a.gif")}, "out-gif", "-anim"},
		{previewOptions{anim: "walk", gif: in("a.mp4")}, "anim out-gif", ".gif"},
		{previewOptions{anim: "walk", mp4: in("no/a.mp4")}, "anim out-mp4", "no such folder"},
		{previewOptions{anim: "walk", mp4: in("a.mp4")}, "anim out-mp4 frames-out", "-frames-out"},
		{previewOptions{anim: "walk", gif: in("a.gif")}, "anim out-gif pose", "turntable"},
		{previewOptions{anim: turntable, gif: in("a.gif")}, "anim out-gif pose", ""},
		{previewOptions{anim: "walk"}, "anim", ""},
		{previewOptions{anim: "walk"}, "anim motion", "-motion"},
		{previewOptions{anim: "walk"}, "anim out", "-out-gif"},
		{previewOptions{anim: turntable}, "anim frames-out", "-out-gif"},
	} {
		err := c.o.check(strings.Fields(c.given))
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.given, err, c.want)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("the checks left %d files behind", len(left))
	}
}

// TestExportWithoutFFmpeg checks that a missing ffmpeg stops an MP4 alone,
// and not a GIF.
func TestExportWithoutFFmpeg(t *testing.T) {
	was := lookFFmpeg
	lookFFmpeg = func() (string, error) { return "", exec.ErrNotFound }
	defer func() { lookFFmpeg = was }()
	e := exportAsk{previewOptions: previewOptions{anim: "walk", mp4: "a.mp4"}, fps: 60, slow: 1, cellW: 640, cellH: 480}
	if err := e.check(); err == nil || !strings.Contains(err.Error(), "ffmpeg") {
		t.Errorf("only an MP4: %v", err)
	}
	e.gif = "a.gif"
	if err := e.check(); err != nil || e.ffmpeg != "" {
		t.Errorf("with a GIF too: %v", err)
	}
}

// TestLoopTimes checks that a clip's length is kept, whatever the frame
// rate: the frames are a whole number, evenly apart, and a GIF's delays
// add up to the clip.
func TestLoopTimes(t *testing.T) {
	for _, length := range []float64{0.01, 0.777, 1.237, 4, 9.973} {
		for _, fps := range []int{1, 24, 50, 60, 120} {
			n, err := gifFrames(length, fps)
			if err != nil {
				t.Fatal(err)
			}
			total := 0
			for _, d := range gifDelays(length, n) {
				if total += d; d < 2 && n > 1 {
					t.Errorf("%v s at %d: a frame of %d/100 s", length, fps, d)
				}
			}
			if math.Abs(float64(total)-length*100) > 0.501 {
				t.Errorf("%v s at %d: the GIF lasts %d/100 s", length, fps, total)
			}
		}
	}
	args := loopVideoArgs("x", 47, 0.777)
	if got := args[slices.Index(args, "-framerate")+1]; got != "4700000/77700" {
		t.Errorf("47 frames in 0.777 s are played at %s", got)
	}
	if _, err := loopFrames(100, 60); err == nil {
		t.Error("6000 frames are not refused")
	}
}

// TestLoopGIF checks the GIF's pixels: played back, every frame is the one
// drawn, and a colour that stays keeps its place in the palette.
func TestLoopGIF(t *testing.T) {
	const w, h, n = 40, 30, 5
	frame := func(i int) (*image.RGBA, error) {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				c := color.RGBA{uint8(4 * x), uint8(8 * y / 2), 90, 255}
				if x >= 5*i && x < 5*i+4 && y > 10 && y < 15 {
					c = color.RGBA{255, 120, 0, 255}
				}
				img.SetRGBA(x, y, c)
			}
		}
		return img, nil
	}
	b, err := loopGIF(0.777, n, frame)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) != n || g.LoopCount != 0 {
		t.Fatalf("%d frames, loop count %d", len(g.Image), g.LoopCount)
	}
	shown := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, part := range g.Image {
		for y := part.Rect.Min.Y; y < part.Rect.Max.Y; y++ {
			for x := part.Rect.Min.X; x < part.Rect.Max.X; x++ {
				if c := part.At(x, y); c != (color.RGBA{}) {
					shown.Set(x, y, c)
				}
			}
		}
		want, _ := frame(i)
		for at := range shown.Pix {
			if d := int(shown.Pix[at]) - int(want.Pix[at]); d < -14 || d > 14 {
				t.Fatalf("frame %d: pixel %d is %d, drawn as %d", i, at/4, shown.Pix[at], want.Pix[at])
			}
		}
		if i > 0 && part.Rect.Dx() == w {
			t.Errorf("frame %d holds the whole picture again", i)
		}
	}
}

// TestFitHoldsEveryPoint checks that the camera sees all of a creature in
// every frame of its clips, from every side, and stands no further off
// than it has to.
func TestFitHoldsEveryPoint(t *testing.T) {
	k := openDraft(t, draftCreature(t, []string{"snap"}, nil, []string{"idle"}), "").kind
	model := &figure.Model{Name: k.Name, Rig: k.Rig, Kind: k}
	for _, name := range []string{"attack", "idle", "walk", turntable} {
		points := newClipPlay(k, name, "stand").points(model, 40)
		if len(points) != 40*8*len(boxesOf(k)) {
			t.Fatalf("%s: %d points", name, len(points))
		}
		for _, angle := range []float64{0, 40, 90, 180, 320} {
			const aspect = 4.0 / 3
			s := fit(points, angle, 0.18, aspect)
			full := 0.0
			from, at := s.eye()
			for _, p := range points {
				x, y := project(from, at, p)
				full = math.Max(full, math.Max(math.Abs(x)/aspect, math.Abs(y)))
			}
			if full > 1 || full < 0.8 {
				t.Errorf("%s from %v: the creature reaches %.2f of the way to the edge", name, angle, full)
			}
		}
	}
}

// project gives where a point is in a picture: 1 is the top edge.
func project(from, at [3]float32, p [3]float64) (x, y float64) {
	var ahead, off [3]float64
	n := 0.0
	for a := range 3 {
		ahead[a] = float64(at[a] - from[a])
		off[a] = p[a] - float64(from[a])
		n += ahead[a] * ahead[a]
	}
	for a := range 3 {
		ahead[a] /= math.Sqrt(n)
	}
	flat := math.Hypot(ahead[0], ahead[2])
	right := [3]float64{-ahead[2] / flat, 0, ahead[0] / flat}
	up := [3]float64{-ahead[1] * ahead[0] / flat, flat, -ahead[1] * ahead[2] / flat}
	dot := func(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
	tall := dot(off, ahead) * math.Tan(fieldOfView/2*math.Pi/180)
	return dot(off, right) / tall, dot(off, up) / tall
}

// TestTurntableIsOneTurn checks that a turntable goes once round and holds
// its stance.
func TestTurntableIsOneTurn(t *testing.T) {
	p := newClipPlay(creature.Named("cinderhound"), turntable, "attack")
	a, from := p.at(0)
	b, to := p.at(p.length)
	if from != 0 || math.Abs(to-2*math.Pi) > 1e-9 || a != b {
		t.Errorf("it turns from %v to %v", from, to)
	}
}

// TestPreviewFiles runs the playground as a designer does: it writes a
// sheet and a GIF of a creature from a folder. It needs a window, which is
// not shown.
func TestPreviewFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the playground")
	}
	dir, out := draftCreature(t, []string{"snap"}, nil, []string{"idle"}), t.TempDir()
	tool := filepath.Join(out, "playground.exe")
	if said, err := exec.Command("go", "build", "-o", tool, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, said)
	}
	run := func(args ...string) (string, error) {
		said, err := exec.Command(tool, append([]string{"--creature-dir", dir}, args...)...).CombinedOutput()
		return string(said), err
	}
	if said, err := run("-data=", "-list-anims"); err == nil || !strings.Contains(said, "-data") {
		t.Errorf("empty data folder: %v %s", err, said)
	}
	sheet, clip := filepath.Join(out, "sheet.png"), filepath.Join(out, "idle.gif")
	if said, err := run("--out-sheet", sheet, "-cell", "160x120"); err != nil {
		if strings.Contains(said, "could not open a window") {
			t.Skip("no window can be opened here")
		}
		t.Fatalf("%v %s", err, said)
	}
	f, err := os.Open(sheet)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if size, err := png.DecodeConfig(f); err != nil || size.Width != 5*160 {
		t.Errorf("the sheet is %d wide (%v)", size.Width, err)
	}
	if said, err := run("--anim", "idle", "--out-gif", clip, "-cell", "160x120", "-fps", "10"); err != nil {
		t.Fatalf("%v %s", err, said)
	}
	b, err := os.ReadFile(clip)
	if err != nil {
		t.Fatal(err)
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) < 8 || g.Config.Width != 160 {
		t.Errorf("the GIF has %d frames, %d wide", len(g.Image), g.Config.Width)
	}
	// A creature of 128 bones is drawn, and moves (#627).
	dir = filepath.Join("..", "emberkeep", "testdata", "herd", "boss_128")
	if said, err := run("--anim", "move", "--out-gif", clip, "-cell", "160x120", "-fps", "10"); err != nil {
		t.Fatalf("%v %s", err, said)
	}
	if b, err = os.ReadFile(clip); err != nil {
		t.Fatal(err)
	}
	if g, err = gif.DecodeAll(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	if len(g.Image) < 8 || bytes.Equal(g.Image[0].Pix, g.Image[4].Pix) {
		t.Errorf("a creature of 128 bones does not move in its %d frames", len(g.Image))
	}
	dir = draftCreature(t, nil, nil, []string{"idle"})
	if said, err := run("--anim", "bogus", "--out-gif", clip); err == nil || !strings.Contains(said, "idle") {
		t.Errorf("an unknown clip: %v %s", err, said)
	}
}

func TestWindowTurntableHoldsAttack(t *testing.T) {
	k := openDraft(t, draftCreature(t, []string{"snap"}, nil, nil), "").kind
	spinning = true
	defer func() { spinning = false }()
	v := viewer{models: []figure.Model{{Kind: k}}, motions: []string{"attack"}}
	v.start()
	for range 5 {
		if v.beast.Shift() != 1.5 {
			t.Fatalf("at %v s, shift %v, want the hit at 1.5", v.clock, v.beast.Shift())
		}
		v.advance(0.1)
	}
	if v.clock != 0.5 {
		t.Fatal(v.clock)
	}
}

func TestRejectIgnoredPreviewOptions(t *testing.T) {
	for _, flag := range []string{"pose", "hands", "base", "then", "list"} {
		o := previewOptions{creatureDir: t.TempDir(), anim: "walk"}
		if err := o.check([]string{"anim", "creature-dir", flag}); err == nil || !strings.Contains(err.Error(), "-"+flag) {
			t.Errorf("-%s ignored: %v", flag, err)
		}
	}
}

func TestBrokenAnimationFolderReload(t *testing.T) {
	dir := draftCreature(t, nil, nil, nil)
	e := openDraft(t, dir, "")
	good := e.kind
	writeAt(t, filepath.Join(dir, clipFolder), []byte("file"))
	v := &viewer{}
	e.look(v)
	e.look(v)
	if v.dataTrouble == "" || e.kind != good {
		t.Fatal("missing error for animation file in place of folder")
	}
}

func TestExportCameraIncludesGIFSamples(t *testing.T) {
	dir := draftCreature(t, nil, nil, nil)
	writeAt(t, filepath.Join(dir, clipFolder, "hop.json"), []byte(`{"$schema_version":1,"action":"hop","layer":"full",
	"phases":{"windup_ms":400,"strike_ms":200,"recover_ms":237},"hit_ms":400,
	"keys":[{"ms":0,"ease":"linear","joints":{"root.forward":0}},
	{"ms":19,"ease":"linear","joints":{"root.forward":0}},
	{"ms":20,"ease":"linear","joints":{"root.forward":8}},
	{"ms":21,"ease":"linear","joints":{"root.forward":0}},
	{"ms":837,"joints":{"root.forward":0}}]}`))
	k := openDraft(t, dir, "").kind
	model := &figure.Model{Kind: k, Rig: k.Rig}
	p := newClipPlay(k, "hop", "stand")
	e := exportAsk{previewOptions: previewOptions{gif: "hop.gif", mp4: "hop.mp4"}, fps: 60, slow: 1, angle: 90, cellW: 480, cellH: 480, ffmpeg: "ffmpeg"}
	n, _ := loopFrames(p.length, e.fps)
	g, _ := gifFrames(p.length, e.fps)
	from, at := e.cameraFor(p, model, n, g).eye()
	for _, point := range p.points(model, g) {
		x, y := project(from, at, point)
		if math.Abs(x) > 1 || math.Abs(y) > 1 {
			t.Fatalf("GIF clipped at %v, %v", x, y)
		}
	}
}

func TestGIFOnlyUsesGIFFrameLimit(t *testing.T) {
	e := exportAsk{previewOptions: previewOptions{gif: "turn.gif", mp4: "turn.mp4"}, fps: 120, slow: 16}
	video, gif, err := e.frameCounts(turnTime * float64(e.slow))
	if err != nil || video != 0 || gif != 3200 {
		t.Fatalf("video %d GIF %d: %v", video, gif, err)
	}
}

func TestBrokenAnimationLinkKeepsLastGood(t *testing.T) {
	dir := draftCreature(t, nil, nil, nil)
	clips := t.TempDir()
	draftClip(t, clips, "snap", true, false)
	if err := os.Symlink(clips, filepath.Join(dir, clipFolder)); err != nil {
		t.Skip(err)
	}
	e := openDraft(t, dir, "")
	good := e.kind
	if err := os.Rename(clips, filepath.Join(filepath.Dir(clips), "moved")); err != nil {
		t.Fatal(err)
	}
	if err := e.read(); err == nil || e.kind != good {
		t.Fatal("dangling animation link silently removed all clips")
	}
}

// addEvents puts events in a clip that draftClip made.
func addEvents(t *testing.T, path string, events ...map[string]any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	c["events"] = events
	if b, err = json.Marshal(c); err != nil {
		t.Fatal(err)
	}
	writeAt(t, path, b)
}

// TestCreatureFolderEffects checks that a clip's event may name an effect
// of the -data folder's own, that a save of it shows, and that a name there
// is not is refused with the names there are (#557).
func TestCreatureFolderEffects(t *testing.T) {
	built, err := impact.BuiltInAbilities()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { impact.UseAbilities(built) })
	dir, own := draftCreature(t, nil, []string{"special"}, nil), t.TempDir()
	addEvents(t, filepath.Join(dir, clipFolder, "special.json"), map[string]any{"ms": 300, "vfx": "test_lob", "bone": "jaw"})
	for _, folder := range []string{"", own} {
		if _, err := openExternal(dir, folder); err == nil || !strings.Contains(err.Error(), `no effect "test_lob"`) || !strings.Contains(err.Error(), "special.json") || !strings.Contains(err.Error(), "arrow") {
			t.Errorf("with -data %q: %v", folder, err)
		}
	}
	b, err := os.ReadFile("../../data/effects/abilities.json")
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]any
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	f["creatures"] = map[string]any{"test_lob": f["cues"].(map[string]any)["flare"]}
	if b, err = json.Marshal(f); err != nil {
		t.Fatal(err)
	}
	writeAt(t, filepath.Join(own, "effects", "abilities.json"), b)
	e := openDraft(t, dir, own)
	if impact.BurstLife("vfx", "test_lob") <= 0 {
		t.Error("the folder's own effect is not in use")
	}
	was := e.stamp()
	writeAt(t, filepath.Join(own, "effects", "abilities.json"), append(b, '\n'))
	if e.stamp() == was {
		t.Error("a save of the effects does not show")
	}

	// A mistake keeps the effects and the creature that were good.
	keeps := func(what, want string) {
		t.Helper()
		good := e.kind
		if err := e.read(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", what, err)
		}
		if e.kind != good || impact.BurstLife("vfx", "test_lob") <= 0 {
			t.Errorf("%s: the last good creature or its effects are gone", what)
		}
	}
	file := filepath.Join(own, "effects", "abilities.json")
	addEvents(t, filepath.Join(dir, clipFolder, "special.json"), map[string]any{"ms": 300, "cue": "glint", "bone": "jaw"})
	cues := f["cues"].(map[string]any)
	f["cues"] = map[string]any{"flare": cues["flare"]}
	fewer, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, file, fewer)
	keeps("a cue with no look", `no look for the cue "glint": flare`)
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(own, "gone.json"), file); err != nil {
		t.Skip("no links here:", err)
	}
	keeps("a link to nothing", "abilities.json")
	writeAt(t, filepath.Join(own, "gone.json"), b)
	// Only abilities.json is used, so another file's mistake is no matter.
	writeAt(t, filepath.Join(own, "effects", "weapons", "crossbow.json"), []byte("{"))
	if err := e.read(); err != nil {
		t.Errorf("mended: %v", err)
	}
}

// TestExportShowsTheClipsEvents checks that a saved clip has its events at
// their times, and that one near the end goes on into the start, so that
// the picture joins (#557).
func TestExportShowsTheClipsEvents(t *testing.T) {
	impact.SetQuality(impact.High)
	dir := draftCreature(t, nil, []string{"special"}, []string{"idle"})
	for _, clip := range []string{"special", "idle"} {
		addEvents(t, filepath.Join(dir, clipFolder, clip+".json"), map[string]any{"ms": 300, "cue": "glint", "bone": "head"}, map[string]any{"ms": 770, "cue": "flare", "bone": "jaw"})
	}
	k := openDraft(t, dir, "").kind
	for _, name := range []string{"special", "idle"} {
		p := newClipPlay(k, name, "stand")
		recent := func(at float64) (n int) {
			now := p.eventClock(at)
			for _, m := range p.events().fired(now, 0) {
				if m.at > now-0.05 {
					n++
				}
			}
			return n
		}
		for _, c := range []struct {
			at   float64
			want int
		}{{0.29, 0}, {0.31, 1}, {0.76, 0}, {0.775, 1}} {
			if got := recent(c.at); got != c.want {
				t.Errorf("%s at %v s: %d events have just started, want %d", name, c.at, got, c.want)
			}
		}
		// The first picture follows the last.
		first, last := p.events().fired(p.eventClock(0), 0), p.events().fired(p.eventClock(p.length), 0)
		if len(first) == 0 || len(first) != len(last) || first[len(first)-1].where != last[len(last)-1].where {
			t.Errorf("%s: %d events show at its start and %d at its end", name, len(first), len(last))
		}
	}
	if p := newClipPlay(k, turntable, "stand"); len(p.events().fired(p.eventClock(1), 0)) != 0 {
		t.Error("a turntable has events")
	}
}

// TestExportEventsAreAtTheDrawnBone checks that an event of a saved clip is
// where its bone is drawn, each time round: the tail sways with the breath,
// which a loop paces for itself (#557).
func TestExportEventsAreAtTheDrawnBone(t *testing.T) {
	dir := draftCreature(t, nil, nil, []string{"idle"})
	addEvents(t, filepath.Join(dir, clipFolder, "idle.json"), map[string]any{"ms": 300, "cue": "glint", "bone": "tail_tip"})
	k := openDraft(t, dir, "").kind
	p := newClipPlay(k, "idle", "stand")
	model := &figure.Model{Kind: k, Rig: k.Rig}
	marks := p.events().fired(p.eventClock(p.length), 0)
	if len(marks) < 2 {
		t.Fatalf("%d events", len(marks))
	}
	for _, m := range marks {
		at, ok := p.figure(model, m.at).Where("tail_tip")
		if !ok || math.Abs(at[0]-m.where[0])+math.Abs(at[1]-m.where[1])+math.Abs(at[2]-m.where[2]) > 1e-6 {
			t.Errorf("the event at %v s is at %v, its bone at %v", m.at, m.where, at)
		}
	}
}
