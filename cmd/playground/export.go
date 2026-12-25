package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A creature's previews, for a design review (issue #556): a sheet of the
// five views, large (-out-sheet), and any of its clips as a GIF or an MP4
// that plays over and over (-anim NAME with -out-gif and -out-mp4). The
// frames are drawn off the screen, as a sheet is. See "A creature from a
// folder" in docs/playground.md.

// previewOptions are what these flags ask for.
type previewOptions struct {
	creatureDir string
	list        bool   // -list-anims
	anim        string // -anim
	sheet       string // -out-sheet
	gif, mp4    string // -out-gif, -out-mp4
}

func addPreviewFlags(fs *flag.FlagSet) *previewOptions {
	o := &previewOptions{}
	fs.StringVar(&o.creatureDir, "creature-dir", "", "show the creature in this folder (creature.json and its .vox parts, laid out as models/creatures/NAME is, with its clips in an animation folder inside it), in place of -model; nothing is built in")
	fs.BoolVar(&o.list, "list-anims", false, "print every name -anim takes for the creature (-creature-dir or -model), one a line, and exit")
	fs.StringVar(&o.anim, "anim", "", "show this movement or clip: a movement such as walk, attack, a clip by its file's name, or, for a creature, turntable (once round in the -pose stance). With -out-gif or -out-mp4 it is saved; with neither, the window opens on it")
	fs.StringVar(&o.sheet, "out-sheet", "", "save the five views of the character or creature, large, to this PNG file and exit")
	fs.StringVar(&o.gif, "out-gif", "", "with -anim: save the creature's clip as a GIF that loops, to this file, and exit")
	fs.StringVar(&o.mp4, "out-mp4", "", "with -anim: save the creature's clip as an MP4 that joins its start, to this file, and exit; it needs ffmpeg on the PATH")
	return o
}

// exports says whether a clip is to be saved.
func (o *previewOptions) exports() bool { return o.gif != "" || o.mp4 != "" }

// The options that go with each of these. Any other one given is refused,
// so that none is left out without a word.
var (
	withListAnims = []string{"list-anims", "creature-dir", "data", "model", "models"}
	withOutSheet  = []string{"out-sheet", "creature-dir", "data", "model", "models", "pose", "light", "cell", "cam", "focus", "hold", "hands"}
	withExport    = []string{"anim", "out-gif", "out-mp4", "creature-dir", "data", "model", "models", "pose", "light", "cell", "cam", "angle", "fps", "slow"}
	// notOutside do not go with a creature from a folder: they choose
	// another model, or are for a character or the built-in files.
	notOutside = []string{"model", "hands", "base", "then", "item", "lineup", "new", "clip", "vfx", "move", "vfx-sheet", "telegraphs", "silhouettes", "compare", "compare-data",
		"set-key", "add-key", "move-key", "delete-key", "ease", "curve"}
)

// check says what is wrong with these options, before anything is read or
// opened.
func (o *previewOptions) check(given []string) error {
	has := func(name string) bool { return slices.Contains(given, name) }
	for _, name := range []string{"creature-dir", "anim", "out-sheet", "out-gif", "out-mp4"} {
		if has(name) && map[string]string{"creature-dir": o.creatureDir, "anim": o.anim, "out-sheet": o.sheet, "out-gif": o.gif, "out-mp4": o.mp4}[name] == "" {
			return fmt.Errorf("-%s is empty: give it a name", name)
		}
	}
	only := func(what string, with []string) error {
		for _, g := range given {
			if !slices.Contains(with, g) {
				return fmt.Errorf("-%s does not go with -%s", what, g)
			}
		}
		return nil
	}
	if o.creatureDir != "" {
		for _, other := range notOutside {
			if has(other) {
				return fmt.Errorf("-creature-dir shows the creature in that folder: it does not go with -%s", other)
			}
		}
	}
	if o.list {
		return only("list-anims", withListAnims)
	}
	if o.sheet != "" {
		if o.anim != "" {
			return errors.New("-out-sheet shows one moment: hold the creature in a clip with -pose, or save the clip with -anim and -out-gif")
		}
		if err := only("out-sheet", withOutSheet); err != nil {
			return err
		}
		return checkOutput("-out-sheet", o.sheet, ".png")
	}
	if o.exports() {
		what := "out-gif"
		if o.gif == "" {
			what = "out-mp4"
		}
		if o.anim == "" {
			return fmt.Errorf("-%s saves a clip: say which with -anim (-list-anims prints them)", what)
		}
		if err := only(what, withExport); err != nil {
			return err
		}
		if has("pose") && o.anim != turntable {
			return fmt.Errorf("-pose with -%s is the stance of -anim %s", what, turntable)
		}
		if o.gif != "" {
			if err := checkOutput("-out-gif", o.gif, ".gif"); err != nil {
				return err
			}
		}
		if o.mp4 != "" {
			return checkOutput("-out-mp4", o.mp4, ".mp4")
		}
		return nil
	}
	if o.anim != "" {
		if has("pose") && o.anim != turntable {
			return errors.New("-pose with -anim is only for turntable")
		}
		if has("motion") {
			return errors.New("-anim and -motion both say what to show: give one")
		}
		for _, other := range []string{"out", "list", "lineup", "item", "vfx", "move", "vfx-sheet", "telegraphs", "silhouettes"} {
			if has(other) {
				return fmt.Errorf("-anim does not go with -%s: it opens the window, or saves the clip with -out-gif or -out-mp4", other)
			}
		}
		if o.anim == turntable && (has("frames-out") || has("check") || has("at")) {
			return errors.New("-anim turntable is saved with -out-gif or -out-mp4")
		}
	}
	return nil
}

// checkOutput says why a file could not be saved, before anything is
// drawn: its name has another ending, its folder is not there, or nothing
// can be written in it.
func checkOutput(flag, path, ending string) error {
	if !strings.EqualFold(filepath.Ext(path), ending) {
		return fmt.Errorf("%s %s: give it a name that ends in %s", flag, path, ending)
	}
	if info, err := os.Stat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%s %s: it is there already, and is not a file", flag, path)
	} else if err == nil {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", flag, err)
		}
		f.Close()
	}
	dir := filepath.Dir(path)
	if err := isFolder(dir); err != nil {
		return fmt.Errorf("%s %s: %s: %w", flag, path, dir, err)
	}
	f, err := os.CreateTemp(dir, ".playground-*")
	if err != nil {
		return fmt.Errorf("%s %s: %w", flag, path, err)
	}
	f.Close()
	return os.Remove(f.Name())
}

const (
	// turnTime is how long a turntable takes to go once round, in seconds.
	turnTime = 4.0
	// exportCell is the size of a clip's picture and sheetCell of a
	// view's on a sheet, in points, when -cell does not give one.
	exportCell = "640x480"
	sheetCell  = "720x720"
	exportSide = 40.0 // where the camera stands with no -angle: three-quarter
)

// clipPlay is a creature's clip to save: how it looks at any moment, and
// how long one playing takes.
type clipPlay struct {
	kind   *creature.Kind
	name   string
	length float64
	at     func(t float64) (a *creature.Animator, yaw float64)
	clip   *creature.Clip // or nil
}

// newClipPlay lays a movement out in time. name is as resolveAnim gives
// it, and stance what a turntable holds.
func newClipPlay(k *creature.Kind, name, stance string) *clipPlay {
	p := &clipPlay{kind: k, name: name}
	if name == turntable {
		held := heldMoment(k, stance)
		p.length = turnTime
		p.at = func(t float64) (*creature.Animator, float64) { return held, 2 * math.Pi * t / turnTime }
		return p
	}
	p.clip = clipOf(k, name)
	l := creature.NewLoop(k, gaitUnder(p.clip, name), p.clip, creature.AttackRest)
	p.length = l.Length()
	p.at = func(t float64) (*creature.Animator, float64) { return l.At(t), 0 }
	return p
}

// figure gives the creature t seconds into the playing.
func (p *clipPlay) figure(model *figure.Model, t float64) *figure.Figure {
	a, yaw := p.at(t)
	stance, lift := a.Stance(nil)
	return &figure.Figure{Model: model, Stance: stance, Lift: lift, X: float32(a.Shift()), Z: float32(a.Side()), Squash: float32(a.Squash()), Yaw: float32(yaw)}
}

// events gives the playing of the clip's effects and cues (#557): none for
// a movement with no clip.
func (p *clipPlay) events() eventPlay {
	return eventPlay{kind: p.kind, clip: p.clip, pose: func(t float64) *creature.Animator {
		a, _ := p.at(t) // as it is drawn: its breath keeps the loop's own pace
		return a
	}}
}

// eventClock gives the time to show the events at, t seconds into the
// playing: as if the clip had played over and over before, so an effect
// that lasts past the end goes on into the start, and the picture joins.
func (p *clipPlay) eventClock(t float64) float64 {
	if p.clip == nil {
		return t
	}
	return t + p.length*math.Ceil(p.events().lasting()/p.length)
}

// points gives every place the creature fills over n frames, with the
// stars a built-in creature's attack ends in.
func (p *clipPlay) points(model *figure.Model, n int) [][3]float64 {
	boxes := boxesOf(p.kind)
	var out [][3]float64
	for i := range n {
		t := p.length * float64(i) / float64(n)
		who := p.figure(model, t)
		out = filled(who, boxes, out)
		if a := p.kind.Attack; a != nil && p.clip == p.kind.AttackClip && t >= a.WindUp && t <= a.OpenEnd {
			const r = figure.StarPath + figure.StarOutline
			for _, dx := range []float64{-r, r} {
				for _, dz := range []float64{-r, r} {
					out = append(out, [3]float64{float64(who.X) + p.kind.Over[0] + dx, p.kind.Over[1] + figure.StarOutline, dz})
				}
			}
		}
	}
	return out
}

// loopFrames gives how many frames show length seconds, at about fps a
// second: a whole number of them, evenly apart, so that the first follows
// the last as it follows any other. The length itself is not rounded.
func loopFrames(length float64, fps int) (int, error) {
	n := max(1, int(math.Round(length*float64(fps))))
	if n > maxExportFrames {
		return 0, fmt.Errorf("%d frames; at most %d: use a lower -fps or -slow", n, maxExportFrames)
	}
	return n, nil
}

// gifFrames is loopFrames for a GIF, whose frames last at least 2/100 s.
func gifFrames(length float64, fps int) (int, error) {
	n, err := loopFrames(length, min(fps, gifMaxFPS))
	return max(1, min(n, int(math.Round(length*100))/2)), err
}

// exportAsk is one clip to save, checked.
type exportAsk struct {
	previewOptions
	models     string // -models, and whether it was given
	modelsAsk  bool
	model      string // -model
	stance     string // -pose
	fps, slow  int
	sun        float32
	cellW      int
	cellH      int
	cam        *camera // -cam, or nil
	angle      float64
	ffmpeg     string // where it is, or "" for no MP4
	angleGiven bool
}

// check completes the ask with what can be told before a window opens.
func (e *exportAsk) check() error {
	if e.fps < 1 || e.fps > maxFPS {
		return fmt.Errorf("-fps %d: from 1 to %d frames a second", e.fps, maxFPS)
	}
	if e.slow < 1 || e.slow > maxSlow {
		return fmt.Errorf("-slow %d: from 1 to %d", e.slow, maxSlow)
	}
	if _, err := layout(1, e.cellW, e.cellH); err != nil {
		return err
	}
	if !e.angleGiven {
		e.angle = exportSide
	}
	if math.IsNaN(e.angle) || math.IsInf(e.angle, 0) {
		return errors.New("-angle must be a number of degrees")
	}
	if e.mp4 != "" {
		at, err := lookFFmpeg()
		if err != nil {
			if e.gif == "" {
				return errors.New("-out-mp4 needs ffmpeg, and it is not on the PATH: install it, or save a GIF with -out-gif")
			}
			fmt.Fprintf(os.Stderr, "playground: no %s: ffmpeg is not on the PATH; the GIF is still saved\n", e.mp4)
		}
		e.ffmpeg = at
	}
	if outside == nil {
		return nil // the model is found with the window open
	}
	_, err := e.resolve(outside.kind, outside.kind.Name)
	return err
}

// resolve gives the clip asked for, or says why there is none.
func (e *exportAsk) resolve(k *creature.Kind, who string) (*clipPlay, error) {
	if k == nil {
		return nil, fmt.Errorf("-out-gif and -out-mp4 save a creature's clip, and %s is a character: use -motion with -frames-out", who)
	}
	name, err := resolveAnim(k, who, e.anim)
	if err != nil {
		return nil, err
	}
	stance := "stand"
	if name == turntable {
		if stance, err = resolvePose(k, who, e.stance); err != nil {
			return nil, err
		}
	}
	return newClipPlay(k, name, stance), nil
}

// resolvePose is resolveAnim for -pose, which holds one moment.
func resolvePose(k *creature.Kind, who, name string) (string, error) {
	if name == turntable {
		return "", fmt.Errorf("-pose %s: it is a movement, not a stance", turntable)
	}
	name, err := resolveAnim(k, who, name)
	if err != nil {
		return "", fmt.Errorf("-pose: %w", err)
	}
	return name, nil
}

// hiddenModels opens a window that is not shown and reads the models, as a
// sheet does. close frees both.
func hiddenModels(dir string, asked bool) (models []figure.Model, names []string, done func(), err error) {
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(320, 240, "Emberkeep playground")
	if !rl.IsWindowReady() {
		rl.CloseWindow()
		return nil, nil, nil, errors.New("could not open a window to draw in")
	}
	done = func() { figure.Unload(models); rl.CloseWindow() }
	if outside == nil {
		models = append(figure.Load(dir, asked, os.Stderr), figure.LoadCreatures()...)
	}
	if models, err = addExternal(models); err != nil {
		done()
		return nil, nil, nil, err
	}
	for i := range models {
		names = append(names, models[i].Name)
	}
	return models, names, done, nil
}

// listModelAnims prints the names -anim takes for the model asked for.
func listModelAnims(dir string, asked bool, model string) error {
	models, names, done, err := hiddenModels(dir, asked)
	if err != nil {
		return err
	}
	defer done()
	which, err := pickModel(model, names)
	if err != nil {
		return err
	}
	printAnims(os.Stdout, models[which].Kind)
	return nil
}

// Count only frames that will actually be rendered. In particular, a
// missing ffmpeg must not impose the video frame limit on the GIF.
func (e *exportAsk) frameCounts(length float64) (video, gif int, err error) {
	if e.ffmpeg != "" {
		video, err = loopFrames(length, e.fps)
		if err != nil {
			return
		}
	}
	if e.gif != "" {
		gif, err = gifFrames(length, e.fps)
	}
	return
}

// A short movement may fall between video frames but on a GIF frame.
func (e *exportAsk) cameraFor(p *clipPlay, model *figure.Model, n, g int) sight {
	angle, rise := e.angle, homeCamera.rise
	if e.cam != nil {
		angle, rise = e.cam.angle, e.cam.rise
	}
	points := p.points(model, n)
	if g > 0 && g != n {
		points = append(points, p.points(model, g)...)
	}
	see := fit(points, angle, rise, float64(e.cellW)/float64(e.cellH))
	if e.cam != nil && e.cam.dist > 0 {
		see.dist = e.cam.dist
	}
	return see
}

// export draws the clip and saves it.
func (e *exportAsk) export() error {
	models, names, done, err := hiddenModels(e.models, e.modelsAsk)
	if err != nil {
		return err
	}
	defer done()
	which, err := pickModel(e.model, names)
	if err != nil {
		return err
	}
	model := &models[which]
	p, err := e.resolve(model.Kind, model.Name)
	if err != nil {
		return err
	}
	length := p.length * float64(e.slow)
	n, g, err := e.frameCounts(length)
	if err != nil {
		return err
	}
	st, err := newStage()
	if err != nil {
		return err
	}
	defer st.unload()
	puffs, err := impact.LoadFrames()
	if err != nil {
		return err
	}
	defer puffs.Unload()
	const over = 2 // drawn at twice the size and made smaller, as a sheet's cell is
	shot := rl.LoadRenderTexture(int32(e.cellW*over), int32(e.cellH*over))
	defer rl.UnloadRenderTexture(shot)
	if shot.ID == 0 {
		return errors.New("the graphics card could not make a picture to draw the clip in")
	}

	see := e.cameraFor(p, model, n, g)
	from, at := see.eye()
	frame := func(t float64) (*image.RGBA, error) {
		who := p.figure(model, t)
		who.Sun = e.sun
		s := showFigure(who)
		if p.clip != nil && p.clip == p.kind.AttackClip && t <= p.clip.Length() {
			s.extra = beastCues(p.kind, t, float64(who.X), false, world.Grass, 0, &puffs)
		}
		s.extra = p.events().with(s.extra, p.eventClock(t), 0, &puffs)
		st.draw(shot, s, from, at)
		return readShot(shot, e.cellW, e.cellH)
	}
	// frames gives the i'th of n frames, evenly over the playing.
	frames := func(n int) func(i int) (*image.RGBA, error) {
		return func(i int) (*image.RGBA, error) { return frame(p.length * float64(i) / float64(n)) }
	}
	say := func(path string, n int) {
		slowed := ""
		if e.slow > 1 {
			slowed = fmt.Sprintf(", %d times slower", e.slow)
		}
		fmt.Printf("%s: %s, %s, %.2f s%s, %d frames, %dx%d\n", path, model.Name, e.anim, length, slowed, n, e.cellW, e.cellH)
	}
	if e.gif != "" {
		b, err := loopGIF(length, g, frames(g))
		if err != nil {
			return err
		}
		if err := os.WriteFile(e.gif, b, 0o644); err != nil {
			return fmt.Errorf("-out-gif: %w", err)
		}
		say(e.gif, g)
	}
	if e.ffmpeg != "" {
		if err := loopVideo(e.ffmpeg, e.mp4, length, n, frames(n)); err != nil {
			return fmt.Errorf("-out-mp4: %w", err)
		}
		say(e.mp4, n)
	}
	return nil
}

// readShot reads a picture back from the graphics card, half as large each
// way: each pixel is the mean of four.
func readShot(shot rl.RenderTexture2D, w, h int) (*image.RGBA, error) {
	img := rl.LoadImageFromTexture(shot.Texture)
	if img == nil || int(img.Width) != 2*w || int(img.Height) != 2*h {
		return nil, errors.New("could not read a frame back from the graphics card")
	}
	defer rl.UnloadImage(img)
	cols := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(cols)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		top := (2*h - 1 - 2*y) * 2 * w // a picture drawn into a texture is upside down
		for x := range w {
			a, b, c, d := cols[top+2*x], cols[top+2*x+1], cols[top-2*w+2*x], cols[top-2*w+2*x+1]
			i := out.PixOffset(x, y)
			out.Pix[i] = uint8((int(a.R) + int(b.R) + int(c.R) + int(d.R) + 2) / 4)
			out.Pix[i+1] = uint8((int(a.G) + int(b.G) + int(c.G) + int(d.G) + 2) / 4)
			out.Pix[i+2] = uint8((int(a.B) + int(b.B) + int(c.B) + int(d.B) + 2) / 4)
			out.Pix[i+3] = 255
		}
	}
	return out, nil
}

// loopVideo makes the MP4 of n frames that last length seconds. The frames
// go into a folder of their own, which is taken away again.
func loopVideo(ffmpeg, path string, length float64, n int, frame func(i int) (*image.RGBA, error)) (err error) {
	dir, err := os.MkdirTemp("", "emberkeep-frames-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	quick := png.Encoder{CompressionLevel: png.BestSpeed}
	for i := range n {
		img, err := frame(i)
		if err != nil {
			return err
		}
		var b bytes.Buffer
		if err := quick.Encode(&b, img); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, frameName(i, n)), b.Bytes(), 0o600); err != nil {
			return err
		}
	}
	cmd := exec.Command(ffmpeg, loopVideoArgs(dir, n, length)...)
	if said, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(said))
		return fmt.Errorf("ffmpeg failed (%w) %s", err, msg[:min(len(msg), 300)])
	}
	b, err := os.ReadFile(filepath.Join(dir, videoName))
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// loopVideoArgs are videoArgs for frames that do not fall on a whole
// number a second: the rate is a fraction, so the video lasts as long as
// the clip.
func loopVideoArgs(dir string, n int, length float64) []string {
	args := videoArgs(dir, n, defaultFPS)
	const parts = 100000
	args[slices.Index(args, "-framerate")+1] = strconv.Itoa(n*parts) + "/" + strconv.Itoa(max(1, int(math.Round(length*parts))))
	return args
}
