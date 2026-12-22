package main

import (
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// finished gives a mesher's channel with these chunks waiting in it: true
// for one with something to draw.
func finished(chunks ...bool) <-chan mesh.Result {
	c := make(chan mesh.Result, len(chunks))
	for i, draws := range chunks {
		m := new(mesh.ChunkMesh)
		if draws {
			m.Opaque.Positions = make([]float32, 18)
		}
		c <- mesh.Result{CX: i, Mesh: m}
	}
	return c
}

// uploadFrame takes one frame's meshes with a clock of its own: the first
// mesh with something to draw takes first, and each other one takes each.
func uploadFrame(meshes <-chan mesh.Result, budget, first, each time.Duration) (uploads, []int) {
	clock := time.Unix(0, 0)
	var put []int
	waited := false
	u := takeMeshes(meshes, budget, func() time.Time { return clock }, func(r mesh.Result) {
		put = append(put, r.CX)
		switch {
		case r.Mesh.Opaque.VertexCount() == 0:
		case !waited:
			waited = true
			clock = clock.Add(first)
		default:
			clock = clock.Add(each)
		}
	})
	return u, put
}

// A driver that waits in a frame's first upload must not use up the
// frame's budget: that sent one chunk a frame, and the land took over a
// minute to load.
func TestAWaitInTheFirstUploadIsNotCounted(t *testing.T) {
	const ms = time.Millisecond
	u, put := uploadFrame(finished(false, true, true, true, true, true, true), 4*ms, 16*ms, ms)
	if len(put) != 6 || u.taken != 6 || u.sent != 5 {
		t.Errorf("one frame took %v (%+v), want the empty chunk, the slow one and 4 ms of others", put, u)
	}
	if u.first != 16*ms || u.rest != 4*ms || u.most != 16*ms || u.frames != 1 || u.full != 1 {
		t.Errorf("the frame's times are wrong: %+v", u)
	}
}

// Uploads that are all slow still stop at the budget, so that loading does
// not freeze the camera.
func TestSlowUploadsStopAtTheBudget(t *testing.T) {
	const ms = time.Millisecond
	u, _ := uploadFrame(finished(true, true, true, true, true, true), 12*ms, 5*ms, 5*ms)
	if u.sent != 4 || u.full != 1 {
		t.Errorf("sent %d chunks (full %d), want the first and three more", u.sent, u.full)
	}
}

// A frame ends when no mesh is waiting, whether or not more are to come.
func TestAFrameTakesWhatIsWaiting(t *testing.T) {
	closed := make(chan mesh.Result)
	close(closed)
	for name, c := range map[string]<-chan mesh.Result{"open": finished(), "closed": closed} {
		if u, put := uploadFrame(c, time.Second, 0, 0); len(put) != 0 || u != (uploads{}) {
			t.Errorf("%s: took %v (%+v) from an empty channel", name, put, u)
		}
	}
	if u, _ := uploadFrame(finished(true, false, true), time.Second, 0, 0); u.taken != 3 || u.sent != 2 || u.full != 0 {
		t.Errorf("took %+v, want all three chunks and two sent", u)
	}
}

func TestUploadsAddUp(t *testing.T) {
	const ms = time.Millisecond
	var all uploads
	all.add(uploads{taken: 5, sent: 3, frames: 1, full: 1, first: 16 * ms, rest: 4 * ms, most: 16 * ms})
	all.add(uploads{taken: 2, sent: 1, frames: 1, first: 2 * ms, most: 2 * ms})
	if want := (uploads{7, 4, 2, 1, 18 * ms, 4 * ms, 16 * ms}); all != want {
		t.Errorf("added up to %+v, want %+v", all, want)
	}
	if s := all.String(); !strings.Contains(s, "4 chunks sent to the graphics card in 2 frames (1 used all") || !strings.Contains(s, "18 ms on the first of each frame, 4 ms on the rest, 16.0 ms the longest") {
		t.Errorf("the log says %q", s)
	}
}
