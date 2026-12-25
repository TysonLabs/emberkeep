package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/journal"
)

func TestSlowMomentsAreFound(t *testing.T) {
	run := func(w *slowWatch, frames int, dt float64) (n int, last journal.Slow) {
		for range frames {
			if e, slow := w.pass(dt, true); slow {
				n, last = n+1, e
			}
		}
		return n, last
	}
	var w slowWatch
	if n, _ := run(&w, 1200, 1.0/60); n != 0 {
		t.Errorf("a smooth game is slow %d times", n)
	}
	w = slowWatch{}
	if n, _ := run(&w, 1, 4); n != 0 {
		t.Error("the first frame of a world is a slow moment")
	}
	run(&w, 120, 1.0/60)
	if n, e := run(&w, 1, 0.25); n != 0 || e.FPS != 0 {
		t.Error("one long frame is told before the seconds are full")
	}
	if n, e := run(&w, 330, 1.0/60); n != 1 || e.WorstMS != 250 || e.FPS < 50 {
		t.Errorf("one long frame gives %d moments, %+v", n, e)
	}
	w = slowWatch{}
	if n, e := run(&w, 320, 1.0/20); n != 2 || e.FPS != 20 { // 5 s to settle, and two windows
		t.Errorf("sixteen seconds at 20 frames a second give %d moments, %+v", n, e)
	}
	// Behind another window nothing counts, nor just after it.
	w.pass(3, false)
	if n, _ := run(&w, 1, 3); n != 0 {
		t.Error("the frame after the window came back is a slow moment")
	}
}

func TestSlowMomentsAreWrittenOnlyWithTheSettingOn(t *testing.T) {
	g, _ := marker(t)
	g.slow.path = filepath.Join(t.TempDir(), journal.MomentsFile)
	g.settings.Playtest = false
	for range 400 {
		g.passSlow(0.05, true)
	}
	if g.slow.out != nil {
		t.Fatal("a slow moment is written with the setting off")
	}
	g.settings.Playtest = true
	for range 210 {
		g.passSlow(0.05, true)
	}
	g.endSlow()
	b, err := os.ReadFile(g.slow.path)
	if err != nil {
		t.Fatal(err)
	}
	var e journal.Slow
	if err := json.Unmarshal(b, &e); err != nil || e.Event != journal.EventSlow || e.Seed != g.land.Seed || e.Place == "" || e.FPS != 20 {
		t.Errorf("the line is %s: %v", b, err)
	}
}
