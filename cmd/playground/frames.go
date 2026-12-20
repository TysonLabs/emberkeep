package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// -frames-out DIR with -motion saves the window's picture at each frame of
// the movement, from its start to its end, one PNG a frame, and an
// animated GIF of them (issue #131, "Clip export"). The pictures are taken
// as -snap -at takes its moments, so every view the window shows works:
// third person, first person and side by side, the hit preview and a
// creature's clips. See "Exporting a movement" in docs/playground.md.

// frameOptions are what -frames-out, -fps, -slow and -frame-labels ask
// for.
type frameOptions struct {
	dir    string // where to save the frames; "" for none
	fps    int    // frames a second, as the GIF and the video play them
	slow   int    // times as many frames over the same movement: it plays this many times slower
	labels bool   // the window's words, time, part and HIT on each frame
	motion string // the movement asked for (-motion, -move or -vfx)
}

const (
	defaultFPS      = 60
	maxFPS          = 120
	maxExportFrames = 3600 // a minute at 60 frames a second
	frameSteady     = 1.0  // seconds saved of a movement that does not start again, such as a run
	gifName         = "movement.gif"
	videoName       = "movement.mp4"
	maxSlow         = 16
	gifMaxFPS       = 50 // a GIF's frames last a whole 1/100 s, and viewers slow those under 2/100 s
)

// checkFrameOptions checks -frames-out against the other options given:
// it needs -motion, and makes its own pictures, so it does not go with
// -out, -snap, -at or -list; -fps and -frame-labels need it.
func checkFrameOptions(f frameOptions, given []string) error {
	has := func(name string) bool { return slices.Contains(given, name) }
	switch {
	case f.dir == "" && (has("fps") || has("frame-labels") || has("slow")):
		return errors.New("-fps, -slow and -frame-labels go with -frames-out")
	case f.dir == "":
		return nil
	case !(has("motion") || has("move") || has("vfx")) || f.motion == "":
		return errors.New("-frames-out saves a movement's frames: say which with -motion, -move or -vfx")
	}
	for _, other := range []string{"out", "snap", "at", "list", "lineup", "item", "tune"} {
		if has(other) {
			return fmt.Errorf("-frames-out does not go with -%s", other)
		}
	}
	if f.fps < 1 || f.fps > maxFPS {
		return fmt.Errorf("-fps %d: from 1 to %d frames a second", f.fps, maxFPS)
	}
	if f.slow < 1 || f.slow > maxSlow {
		return fmt.Errorf("-slow %d: from 1 to %d", f.slow, maxSlow)
	}
	return nil
}

// frameTimes gives the time of each frame of a movement length seconds
// long, at fps frames a second: from 0 to the end, the end too when it
// falls on a frame.
func frameTimes(length float64, fps int) []float64 {
	if !(length > 0) || fps <= 0 {
		return []float64{0}
	}
	n := int(math.Floor(length*float64(fps)+nearly)) + 1
	out := make([]float64, n)
	for i := range out {
		out[i] = float64(i) / float64(fps)
	}
	return out
}

// frameName is the file of the i'th frame of n: numbered from 0, with
// zeros in front to four figures or as many as the last frame needs, so
// the files sort in order.
func frameName(i, n int) string {
	return fmt.Sprintf("frame-%0*d.png", max(4, len(strconv.Itoa(n-1))), i)
}

// frameShots gives the moments -frames-out pictures: every frame of one
// playing of the movement shown, rate a second of the movement (-fps
// times -slow). A frame is marked HIT when the hit lands after the frame
// before it and no later than it: the frame that crossed it, as the
// window shows it while playing.
func (v *viewer) frameShots(rate int) ([]shot, error) {
	if rate < 1 || rate > maxFPS*maxSlow {
		return nil, fmt.Errorf("-fps %d: from 1 to %d frames a second", rate, maxFPS)
	}
	length, hit := v.frameSpan()
	count := math.Floor(length*float64(rate)+nearly) + 1
	if math.IsInf(count, 0) || count > maxExportFrames {
		return nil, fmt.Errorf("-frames-out: %.0f frames; at most %d: use a lower -fps or -slow", count, maxExportFrames)
	}
	times := frameTimes(length, rate)
	out := make([]shot, len(times))
	for i, t := range times {
		out[i] = shot{t: t, hit: i > 0 && hit(times[i-1], t)}
	}
	return out, nil
}

// frameSpan gives how long the movement shown plays from its start to its
// end, and whether its hit lands after one time and no later than
// another. An action ends with its recovery, later by the hold when the
// hit is previewed; a stance or a creature's loop goes round once.
func (v *viewer) frameSpan() (length float64, hit func(from, to float64) bool) {
	none := func(_, _ float64) bool { return false }
	if v.beast.Kind != nil {
		if v.fx.defeat {
			return defeatLoop, none
		}
		c := v.beastClip()
		if c == nil {
			return frameSteady, none
		}
		return c.Length(), func(from, to float64) bool {
			return c.Area != nil && !c.Loop && from < c.Hit-nearly && to >= c.Hit-nearly
		}
	}
	switch {
	case v.fx.ability != "": // one playing of an ability effect (#355)
		return abilityLoop(v.fx.ability), none
	case v.clip.m.Next != nil: // a chain (-then): every part, without the rest after
		starts, parts := v.clip.m.PartStarts(), v.clip.m.Parts()
		return starts[len(starts)-1] + parts[len(parts)-1].First(), v.clip.hitBetween
	case v.clip.m.Act != nil:
		return v.clip.phaseEnds()[2], v.clip.hitBetween
	case v.clip.m.Stance != nil || v.clip.period > 0:
		return v.clip.length(), none
	}
	return frameSteady, none
}

// frameWriter saves the frames, and gathers the GIF of them.
type frameWriter struct {
	dir       string
	n, fps    int
	length    float64 // seconds the GIF lasts
	next      int     // the frame to save next
	gifStep   int     // every gifStep'th frame is in the GIF
	gifLength int     // the GIF's length in whole 1/100 s
	anim      gif.GIF
}

// newFrameWriter makes the folder for n frames. A folder that holds
// frames or a GIF already is refused, so a shorter movement never mixes
// with the frames of a longer one before it.
func newFrameWriter(dir string, n, fps int, length float64) (*frameWriter, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	old, err := filepath.Glob(filepath.Join(dir, "frame-*.png"))
	if err != nil {
		return nil, err
	}
	for _, name := range []string{gifName, videoName} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			old = append(old, name)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	if len(old) > 0 {
		return nil, fmt.Errorf("-frames-out %s holds frames already (%s): give an empty folder", dir, filepath.Base(old[0]))
	}
	return &frameWriter{
		dir:       dir,
		n:         n,
		fps:       fps,
		length:    length,
		gifStep:   int(math.Ceil(float64(fps) / gifMaxFPS)),
		gifLength: max(1, int(math.Round(length*100))),
	}, nil
}

// add saves the next frame, and puts it in the GIF when it is one of its
// frames.
func (w *frameWriter) add(img image.Image) error {
	if w.next >= w.n {
		return errors.New("more frames than asked for")
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(w.dir, frameName(w.next, w.n)), b.Bytes(), 0o644); err != nil {
		return err
	}
	if w.next%w.gifStep == 0 {
		// Each GIF frame lasts until the next one is due, or until the
		// movement ends. The end picture itself has no time before the loop
		// begins again, so it remains a PNG but is not another GIF frame.
		start := int(math.Round(float64(w.next) * 100 / float64(w.fps)))
		if start < w.gifLength {
			endAt := math.Min(w.length, float64(w.next+w.gifStep)/float64(w.fps))
			end := int(math.Round(endAt * 100))
			if endAt == w.length {
				end = w.gifLength // a positive movement has at least one GIF tick
			}
			w.anim.Image = append(w.anim.Image, gifFrame(img))
			w.anim.Delay = append(w.anim.Delay, end-start)
		}
	}
	w.next++
	return nil
}

// rgbaFrom copies a picture's colours, row by row, into a Go image of
// its own, so the colours raylib gave can be freed at once.
func rgbaFrom(cols []color.RGBA, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, c := range cols[:min(len(cols), w*h)] {
		copy(img.Pix[4*i:4*i+4], []uint8{c.R, c.G, c.B, c.A})
	}
	return img
}

// finish saves the GIF, once every frame is saved.
func (w *frameWriter) finish() error {
	if w.next != w.n {
		return fmt.Errorf("%d frames of %d saved", w.next, w.n)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &w.anim); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(w.dir, gifName), b.Bytes(), 0o644)
}

// gifFrame makes a frame of the GIF: half the picture's size, each pixel
// the mean of four, in the 256 colours of the Plan 9 palette (the nearest
// of each, without dither, so a still part of the picture does not
// shimmer).
func gifFrame(img image.Image) *image.Paletted {
	r := img.Bounds()
	w, h := max(1, r.Dx()/2), max(1, r.Dy()/2)
	out := image.NewPaletted(image.Rect(0, 0, w, h), palette.Plan9)
	half := image.NewRGBA(out.Rect)
	for y := range h {
		for x := range w {
			var sum [3]uint32
			n := uint32(0)
			for _, d := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				px, py := r.Min.X+2*x+d[0], r.Min.Y+2*y+d[1]
				if px >= r.Max.X || py >= r.Max.Y {
					continue
				}
				cr, cg, cb, _ := img.At(px, py).RGBA()
				sum[0], sum[1], sum[2] = sum[0]+cr>>8, sum[1]+cg>>8, sum[2]+cb>>8
				n++
			}
			half.SetRGBA(x, y, color.RGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), 255})
		}
	}
	draw.Draw(out, out.Rect, half, image.Point{}, draw.Src)
	return out
}

// lookFFmpeg finds ffmpeg on the PATH. A test puts its own in its place:
// no test needs ffmpeg.
var lookFFmpeg = func() (string, error) { return exec.LookPath("ffmpeg") }

// videoArgs are ffmpeg's arguments to make the MP4 of n frames in a folder,
// played at fps: H.264 in yuv420p, which every player plays, padded to an
// even size as yuv420p needs. -n never writes over a file. The paths are
// made absolute, so a folder named like an option ("-y") is never read as
// one.
func videoArgs(dir string, n, fps int) []string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	frames := filepath.Join(dir, fmt.Sprintf("frame-%%0%dd.png", max(4, len(strconv.Itoa(n-1)))))
	return []string{"-hide_banner", "-loglevel", "error", "-nostdin",
		"-framerate", strconv.Itoa(fps), "-i", frames,
		"-vf", "pad=ceil(iw/2)*2:ceil(ih/2)*2", "-c:v", "libx264", "-pix_fmt", "yuv420p",
		"-n", filepath.Join(dir, videoName)}
}

// makeVideo makes movement.mp4 of the frames saved, when ffmpeg is on the
// PATH, and says what it did. A video is a convenience: with no ffmpeg, or
// when it fails, the PNGs and the GIF are still all there, and it says so.
func makeVideo(dir string, n, fps int) string {
	ffmpeg, err := lookFFmpeg()
	if err != nil {
		return "no " + videoName + ": ffmpeg is not on the PATH (optional)"
	}
	cmd := exec.Command(ffmpeg, videoArgs(dir, n, fps)...)
	var said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &said
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(said.String())
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		return fmt.Sprintf("no %s: ffmpeg failed (%v) %s", videoName, err, msg)
	}
	return "and " + videoName
}
