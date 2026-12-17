package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func TestFramesGoFromTheStartToTheEnd(t *testing.T) {
	for _, c := range []struct {
		length float64
		fps, n int
	}{{0.66, 60, 40}, {1, 60, 61}, {1, 30, 31}, {2.6, 30, 79}, {0.01, 60, 1}} {
		got := frameTimes(c.length, c.fps)
		if len(got) != c.n || got[0] != 0 {
			t.Errorf("%v s at %d: %d frames from %v, want %d from 0", c.length, c.fps, len(got), got[0], c.n)
			continue
		}
		if last := got[len(got)-1]; last > c.length+nearly || c.length-last >= 1/float64(c.fps) {
			t.Errorf("%v s at %d: the last frame is at %v", c.length, c.fps, last)
		}
	}
}

func TestFrameNamesSortInOrder(t *testing.T) {
	for _, c := range []struct {
		i, n int
		want string
	}{{0, 40, "frame-0000.png"}, {39, 40, "frame-0039.png"}, {9999, 10000, "frame-9999.png"}, {7, 10001, "frame-00007.png"}} {
		if got := frameName(c.i, c.n); got != c.want {
			t.Errorf("frame %d of %d: %s, want %s", c.i, c.n, got, c.want)
		}
	}
	var names []string
	for i := range 120 {
		names = append(names, frameName(i, 120))
	}
	if !slices.IsSorted(names) {
		t.Error("the names do not sort in frame order")
	}
}

// The slash's frames: 660 ms at 60 a second is 40 frames, and the hit at
// 332 ms falls in the frame at 333 ms, the 21st.
func TestTheSlashsFrames(t *testing.T) {
	v := viewer{clip: newClip(pose.Motions["slash"], pose.Standard)}
	shots, err := v.frameShots(60)
	if err != nil {
		t.Fatal(err)
	}
	if len(shots) != 40 {
		t.Fatalf("%d frames, want 40", len(shots))
	}
	var hits []int
	for i, s := range shots {
		if s.hit {
			hits = append(hits, i)
		}
	}
	if len(hits) != 1 || hits[0] != 20 || math.Abs(shots[20].t-1.0/3) > 1e-12 {
		t.Errorf("HIT on frames %v, want only frame 20, at 333 ms", hits)
	}
	// The window shows that frame as HIT.
	v.jumpForShot(shots[20], 0)
	if phase, hit := v.phase(); phase != "strike" || !hit {
		t.Errorf("frame 20 shows %q, HIT %v; want strike, HIT", phase, hit)
	}
	if _, err := v.frameShots(0); err == nil {
		t.Error("-fps 0 is taken")
	}
}

func TestFrameLimitIsCheckedBeforeAllocatingTheTimes(t *testing.T) {
	a := &pose.Action{WindUp: 1e100, Strike: 1e100, Recover: 1e100}
	v := viewer{clip: &clip{m: pose.Motion{Act: a}}}
	if _, err := v.frameShots(120); err == nil || !strings.Contains(err.Error(), "at most 3600") {
		t.Fatalf("an enormous custom clip gave %v, want the frame-limit error", err)
	}
}

func TestACreaturesAttackFrames(t *testing.T) {
	v := viewer{beast: creature.Animator{Kind: creature.Cinderhound}, motions: creature.MotionNames()}
	v.motion = slices.Index(v.motions, "attack")
	c := v.beastClip()
	shots, err := v.frameShots(30)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(frameTimes(c.Length(), 30)); len(shots) != want {
		t.Fatalf("%d frames, want %d", len(shots), want)
	}
	at := int(math.Round(c.Hit * 30))
	for i, s := range shots {
		if s.hit != (i == at) {
			t.Errorf("frame %d at %v: HIT %v; the hit is at %v", i, s.t, s.hit, c.Hit)
		}
	}
	// A creature's gait, with no clip, is saved for a second.
	v.motion = slices.Index(v.motions, "walk")
	if shots, _ := v.frameShots(60); len(shots) != 61 {
		t.Errorf("the walk: %d frames, want 61", len(shots))
	}
}

func TestTheDefeatFramesCoverItsWholeLoop(t *testing.T) {
	v := viewer{
		beast:   creature.Animator{Kind: creature.Sproutling},
		motions: creature.MotionNames(),
		fx:      preview{defeat: true},
	}
	v.motion = slices.Index(v.motions, "stand")
	shots, err := v.frameShots(20)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(frameTimes(defeatLoop, 20)); len(shots) != want {
		t.Fatalf("the defeat has %d frames, want %d for its %.1f s loop", len(shots), want, defeatLoop)
	}
	if last := shots[len(shots)-1].t; math.Abs(last-defeatLoop) > nearly {
		t.Errorf("the defeat export ends at %v s, want its loop end at %v s", last, defeatLoop)
	}
}

// testFrame is a picture with a pattern that changes with i.
func testFrame(i int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 8, 6))
	for y := range 6 {
		for x := range 8 {
			img.SetRGBA(x, y, color.RGBA{uint8(30 * x), uint8(40 * y), uint8(60 * i), 255})
		}
	}
	return img
}

func TestTheFramesAndTheirGIFAreSaved(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	const n = 7
	const length = 0.11
	w, err := newFrameWriter(dir, n, 60, length)
	if err != nil {
		t.Fatal(err)
	}
	for i := range n {
		if err := w.add(testFrame(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.finish(); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	want := []string{"frame-0000.png", "frame-0001.png", "frame-0002.png", "frame-0003.png", "frame-0004.png", "frame-0005.png", "frame-0006.png", gifName}
	if !slices.Equal(names, want) {
		t.Fatalf("saved %v, want %v", names, want)
	}
	// A known frame reads back as it was, pixel for pixel, and is the same
	// bytes as the same picture saved again.
	b, err := os.ReadFile(filepath.Join(dir, "frame-0003.png"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	src := testFrame(3)
	for y := range 6 {
		for x := range 8 {
			if r1, g1, b1, _ := got.At(x, y).RGBA(); color.RGBAModel.Convert(got.At(x, y)) != src.At(x, y) {
				t.Fatalf("frame 3 at %d,%d is %v %v %v, want %v", x, y, r1>>8, g1>>8, b1>>8, src.At(x, y))
			}
		}
	}
	var again bytes.Buffer
	if err := png.Encode(&again, src); err != nil || !bytes.Equal(again.Bytes(), b) {
		t.Errorf("frame 3 is saved differently each time: %v", err)
	}
	// The GIF: every other frame at 60 a second, half the size, and the
	// delays add up to the movement's time.
	gb, err := os.ReadFile(filepath.Join(dir, gifName))
	if err != nil {
		t.Fatal(err)
	}
	anim, err := gif.DecodeAll(bytes.NewReader(gb))
	if err != nil {
		t.Fatal(err)
	}
	if len(anim.Image) != 4 || anim.Image[0].Rect.Dx() != 4 || anim.Image[0].Rect.Dy() != 3 {
		t.Fatalf("the GIF: %d frames, %v; want 4 of 4x3", len(anim.Image), anim.Image[0].Rect)
	}
	sum := 0
	for _, d := range anim.Delay {
		sum += d
	}
	if sum != 11 {
		t.Errorf("the GIF's delays %v add up to %d/100 s, want the movement's 11", anim.Delay, sum)
	}
	if anim.LoopCount != 0 {
		t.Errorf("the GIF loops %d times, want for ever", anim.LoopCount)
	}
	// The folder is not written over.
	if _, err := newFrameWriter(dir, n, 60, length); err == nil || !strings.Contains(err.Error(), "holds frames already") {
		t.Errorf("a folder with frames: %v", err)
	}
}

func TestGIFStopsWhenTheMovementEnds(t *testing.T) {
	dir := t.TempDir()
	w, err := newFrameWriter(dir, 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if err := w.add(testFrame(i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.finish(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, gifName))
	if err != nil {
		t.Fatal(err)
	}
	anim, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(anim.Image) != 1 || len(anim.Delay) != 1 || anim.Delay[0] != 100 {
		t.Fatalf("one-second GIF has %d images and delays %v, want one image lasting 100/100 s", len(anim.Image), anim.Delay)
	}
}

func TestAFramesColoursAreCopied(t *testing.T) {
	cols := []color.RGBA{{1, 2, 3, 255}, {4, 5, 6, 255}, {7, 8, 9, 255}, {10, 11, 12, 255}, {13, 14, 15, 255}, {16, 17, 18, 255}}
	img := rgbaFrom(cols, 3, 2)
	cols[4] = color.RGBA{} // raylib's memory may be freed and reused after the copy
	if got := img.RGBAAt(1, 1); got != (color.RGBA{13, 14, 15, 255}) {
		t.Errorf("the pixel at 1,1 is %v, want the fifth colour", got)
	}
	if got := img.RGBAAt(2, 0); got != (color.RGBA{7, 8, 9, 255}) {
		t.Errorf("the pixel at 2,0 is %v, want the third colour", got)
	}
}

func TestFrameOptions(t *testing.T) {
	ok := frameOptions{dir: "out", fps: 60, slow: 1, motion: "slash"}
	for _, c := range []struct {
		f     frameOptions
		given []string
		want  string
	}{
		{ok, []string{"frames-out", "motion"}, ""},
		{ok, []string{"frames-out", "motion", "view", "model", "effects"}, ""},
		{ok, []string{"frames-out"}, "-motion"},
		{ok, []string{"frames-out", "motion", "out"}, "-out"},
		{ok, []string{"frames-out", "motion", "snap"}, "-snap"},
		{ok, []string{"frames-out", "motion", "at"}, "-at"},
		{frameOptions{dir: "out", fps: 500, motion: "slash"}, []string{"frames-out", "motion", "fps"}, "-fps 500"},
		{frameOptions{fps: 30}, []string{"fps"}, "go with -frames-out"},
		{frameOptions{fps: 60, slow: 4}, []string{"slow"}, "go with -frames-out"},
		{frameOptions{dir: "out", fps: 60, slow: 4, motion: "slash"}, []string{"frames-out", "motion", "slow"}, ""},
		{frameOptions{dir: "out", fps: 60, slow: 0, motion: "slash"}, []string{"frames-out", "motion", "slow"}, "-slow 0"},
		{frameOptions{dir: "out", fps: 60, slow: 17, motion: "slash"}, []string{"frames-out", "motion", "slow"}, "-slow 17"},
		{frameOptions{dir: "out", fps: 60, slow: 1, motion: "slam"}, []string{"frames-out", "vfx"}, ""},
		{frameOptions{dir: "out", fps: 60, slow: 1, motion: "roll"}, []string{"frames-out", "move"}, ""},
	} {
		err := checkFrameOptions(c.f, c.given)
		if (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%v: %v, want %q", c.given, err, c.want)
		}
	}
}

func TestEmptyMotionDoesNotEnableFrameExport(t *testing.T) {
	f := frameOptions{dir: "out", fps: 60}
	if err := checkFrameOptions(f, []string{"frames-out", "motion"}); err == nil || !strings.Contains(err.Error(), "-motion") {
		t.Fatalf("-frames-out with -motion= gave %v, want the missing-motion error", err)
	}
}
