package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
)

// One budget for what is made on the frame thread as the camera moves
// (docs/detail.md, "One budget a frame"). Fine detail, the ground cover,
// the props, the forest's floor and the signs of life each make a little
// a frame. Each had a budget of its own, and a frame that spent all of
// them was a long one.

// frameWorkMost is the time a frame may have spent on such work when the
// next piece of it is begun.
const frameWorkMost = 2500 * time.Microsecond

// workKind is one of those that make things on the frame thread.
type workKind int

const (
	workDetail workKind = iota // meshes sent to the card
	workCover                  // rows of ground cover
	workProps                  // patches of props
	workFloor                  // patches of the forest's floor
	workLife                   // patches of the signs of life
	workKinds
)

var workNames = [workKinds]string{"detail meshes", "cover rows", "prop patches", "forest patches", "life patches"}

// frameWork is what this frame has spent of the budget. A nil *frameWork
// is no budget.
type frameWork struct {
	turn  int
	spent [workKinds]time.Duration
	did   [workKinds]int
	// uploads, freed and sent are the card's counts (gpumesh.Count) at
	// the frame's start.
	uploads, freed, bytes int
}

// begin starts a frame's budget.
func (w *frameWork) begin() {
	*w = frameWork{turn: w.turn + 1}
	w.uploads, w.freed, w.bytes = gpumesh.Count()
}

// may reports whether a kind may begin another piece of work this frame:
// while there is budget left, and, so that none waits for ever, once
// whatever the others spent when it is its turn.
func (w *frameWork) may(k workKind) bool {
	if w == nil {
		return true
	}
	if w.did[k] == 0 && w.turn%int(workKinds) == int(k) {
		return true
	}
	var all time.Duration
	for _, s := range w.spent {
		all += s
	}
	return all < frameWorkMost
}

// did1 notes a piece of work that began at a moment and ends now.
func (w *frameWork) did1(k workKind, began time.Time) {
	if w != nil {
		w.spent[k] += time.Since(began)
		w.did[k]++
	}
}

// workLog is what the measured frames of -bench did, all of them and the
// slow ones, to find what makes a frame slow.
type workLog struct{ all, slow workSum }

// slowFrame is the time from which -bench counts a frame as slow.
const slowFrame = 12 * time.Millisecond

type workSum struct {
	frames               int
	spent                [workKinds]time.Duration
	did                  [workKinds]int
	uploads, freed, sent int
	tend                 time.Duration // the frame thread's time on fine detail
}

// add counts a frame that took a time. w must still be that frame's.
func (l *workLog) add(w *frameWork, tend, took time.Duration) {
	up, freed, bytes := gpumesh.Count()
	for _, s := range []*workSum{&l.all, &l.slow} {
		if s == &l.slow && took < slowFrame {
			continue
		}
		s.frames++
		for k := range w.spent {
			s.spent[k] += w.spent[k]
			s.did[k] += w.did[k]
		}
		s.uploads, s.freed, s.sent = s.uploads+up-w.uploads, s.freed+freed-w.freed, s.sent+bytes-w.bytes
		s.tend += tend
	}
}

// report is the part of what -bench prints.
func (l *workLog) report() string {
	var b strings.Builder
	for _, x := range []struct {
		name string
		s    *workSum
	}{{"every frame", &l.all}, {fmt.Sprintf("frames over %v", slowFrame), &l.slow}} {
		fmt.Fprintf(&b, "work in %s (%d): ", x.name, x.s.frames)
		if x.s.frames == 0 {
			b.WriteString("none\n")
			continue
		}
		n := float64(x.s.frames)
		fmt.Fprintf(&b, "%.2f ms on fine detail; meshes %.2f up, %.2f freed, %.0f KB", ms(x.s.tend)/n, float64(x.s.uploads)/n, float64(x.s.freed)/n, float64(x.s.sent)/n/1024)
		for k, name := range workNames {
			fmt.Fprintf(&b, "; %.2f %s %.2f ms", float64(x.s.did[k])/n, name, ms(x.s.spent[k])/n)
		}
		b.WriteString("\n")
	}
	return b.String()
}
