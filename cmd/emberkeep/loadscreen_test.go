package main

import (
	"bytes"
	"image/jpeg"
	"testing"
)

func TestTheLoadingBarFillsInOrder(t *testing.T) {
	last := float32(0)
	for _, s := range []loadStep{stepCome, stepDraw, stepNear} {
		for _, part := range []float32{unknown, 0, 0.5, 1, 7} {
			got := loadShare(s, part)
			if got < last || got > 1 {
				t.Errorf("%s at %v: the bar is at %v after %v", s.words(), part, got, last)
			}
			last = got
		}
	}
	if last != 1 {
		t.Errorf("the bar ends at %v, not full", last)
	}
	var l loadScreen
	l.fill(0.6)
	if l.fill(0.2) != 0.6 {
		t.Error("the bar goes back")
	}
	if l.again(); l.fill(0.2) != 0.2 {
		t.Error("the bar of the next world is not empty")
	}
}

func TestTheLoadingPictureFillsAnyWindow(t *testing.T) {
	img, err := jpeg.Decode(bytes.NewReader(loadingPicture))
	if err != nil {
		t.Fatal(err)
	}
	w, h := float32(img.Bounds().Dx()), float32(img.Bounds().Dy())
	for _, win := range [][2]float32{{1280, 720}, {1024, 600}, {3440, 1440}, {900, 1600}} {
		r := covering(w, h, win[0], win[1])
		if r.X < -0.01 || r.Y < -0.01 || r.X+r.Width > w+0.01 || r.Y+r.Height > h+0.01 {
			t.Errorf("window %v: outside the picture: %+v", win, r)
		}
		if d := r.Width/r.Height - win[0]/win[1]; d > 0.01 || d < -0.01 {
			t.Errorf("window %v: the picture is stretched: %+v", win, r)
		}
	}
}

func TestTheComingWorldIsCounted(t *testing.T) {
	c := new(coming)
	if c.part() != unknown {
		t.Error("a world not heard of yet has a known part")
	}
	if _, _, _, _, err := enter(5, c); err != nil {
		t.Fatal(err)
	}
	if c.part() != 1 {
		t.Errorf("a world that has come is at %v, want 1", c.part())
	}
}
