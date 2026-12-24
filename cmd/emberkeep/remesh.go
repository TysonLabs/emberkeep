package main

import (
	"context"
	"sync/atomic"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Chunks the server changes (carves, regrowth, other players' building)
// are meshed again on the background mesh workers, not in the frame (issue
// #203; spec vfx_destruction_v1.md section 10). The scene queues them,
// once each however often they change, and meshes at most
// remeshPerFrame() of them at a time. Their meshes are sent to the
// graphics card in a later frame, as they come. Nothing may write to the
// world while chunks are being meshed: the game takes what the server
// says only when the scene is not meshing, and waits for the meshing
// (settle) before it changes the world itself.

// remesher is the chunks waiting to be meshed again, and those being
// meshed.
type remesher struct {
	waiting []([3]int)
	queued  map[[3]int]bool
	job     <-chan mesh.Result
	// doing is the chunks of the job whose meshes have not come, and stop
	// calls it off: the player's own edit does not wait for them (settle).
	// off is how often each was called off running.
	doing map[[3]int]bool
	stop  *atomic.Bool
	off   map[[3]int]int
	// waited is the time this frame spent in settle.
	waited time.Duration
	stale  bool // the job's meshes are of a world the scene forgot
	// spent is the time the main thread spent this frame on chunks
	// meshed again: taking their meshes and sending them to the graphics
	// card, or meshing them itself for the player's own building. most is
	// the most in one frame since mostSince; F3 shows both.
	spent, most time.Duration
	mostSince   time.Time
}

// remeshPerFrame is how many chunks are meshed again at a time, and so
// sent to the graphics card in one frame: 2, or 1 with effects on Low or
// Off.
func remeshPerFrame() int {
	if impact.CurrentQuality() != impact.High {
		return 1
	}
	return 2
}

// queue notes chunks to mesh again from the world. A chunk already
// waiting keeps its place.
func (s *scene) queue(chunks [][3]int) {
	landChanges.Add(1) // the shapes on the ground look at it again (onground.go)
	// The world has changed in these chunks: the cells of detail at the
	// change fall to plain at once, and the others whose light may be
	// old are made again (docs/detail.md, "Edits").
	s.detail.changedIn(chunks, s.slice)
	s.small.m.Forget(chunks)
	r := &s.again
	for _, c := range chunks {
		if r.queued[c] {
			continue
		}
		if r.queued == nil {
			r.queued = map[[3]int]bool{}
		}
		r.queued[c] = true
		r.waiting = append(r.waiting, c)
	}
}

// meshing reports whether chunks are being meshed in the background.
// Nothing may write to the world while they are. A job of fine detail
// does not count: it is called off instead (detailView.callOff), so
// detail never holds the game back. Only a held one does, of a cell
// that was called off again and again (docs/detail.md, "No starving").
func (s *scene) meshing() bool { return s.again.job != nil || s.detail.holding() }

// waiting gives how many chunks wait to be meshed again.
func (s *scene) waiting() int { return len(s.again.waiting) }

// start meshes up to n waiting chunks on the background workers, if none
// are being meshed now.
func (s *scene) start(w *world.World, n int) {
	r := &s.again
	if r.job != nil {
		return
	}
	// A server change can name a chunk covered by the player's own place
	// pop, and a chunk can already be waiting when that pop starts. Keep
	// both out of the background job: its mesh contains the placed blocks
	// and would draw them under the pop. Release meshes the held chunks
	// synchronously when the pop ends.
	if s.pops != nil && len(r.waiting) > 0 {
		waiting := r.waiting
		r.waiting = s.pops.Hold(waiting)
		s.detail.hold(heldBack(waiting, r.waiting))
		if len(r.waiting) != len(waiting) {
			ready := make(map[[3]int]bool, len(r.waiting))
			for _, c := range r.waiting {
				ready[c] = true
			}
			for _, c := range waiting {
				if !ready[c] {
					delete(r.queued, c)
				}
			}
		}
	}
	if len(r.waiting) == 0 {
		return
	}
	n = min(n, len(r.waiting))
	chunks := append([][3]int(nil), r.waiting[:n]...)
	r.waiting = r.waiting[n:]
	for _, c := range chunks {
		delete(r.queued, c)
	}
	s.detail.callOff() // chunks go first
	r.stop, r.doing = new(atomic.Bool), map[[3]int]bool{}
	for _, c := range chunks {
		r.doing[c] = true
	}
	r.job = mesh.BuildAsyncWith(context.Background(), w, chunks, len(chunks), stoppedBuilder(s.look, s.slice, s.detail.dresser(s.look), r.stop.Load))
}

// collect takes the meshes the workers have finished and sends them to
// the graphics card, without waiting for the rest.
func (s *scene) collect() {
	began := time.Now()
	r := &s.again
	defer func() { s.note(time.Since(began)) }()
	for r.job != nil {
		select {
		case m, ok := <-r.job:
			if !ok {
				r.job, r.stale = nil, false
				return
			}
			s.took1(m)
		default:
			return
		}
	}
}

// remeshHeldAfter is how often a chunk is called off running before settle
// waits for it: a chunk must come some time, however fast the player builds.
const remeshHeldAfter = 2

// settle stops the meshing in the background, and calls the jobs of fine
// detail off: the game is about to change the world itself. It takes the
// meshes that are done. The other chunks go back to the front of the queue,
// and their old meshes stay drawn: a click does not wait for a chunk that
// another player changed (docs/fine-building.md, "One click").
func (s *scene) settle() {
	began := time.Now()
	s.detail.callOff() // its jobs read the world too
	r := &s.again
	defer func() { r.waited += time.Since(began) }()
	if r.job == nil {
		return
	}
	hold := false
	for c := range r.doing {
		hold = hold || r.off[c] >= remeshHeldAfter
	}
	if !hold {
		r.stop.Store(true)
	}
	for m := range r.job {
		s.took1(m)
	}
	var again [][3]int
	for c := range r.doing {
		if r.stale {
			break
		}
		if r.off == nil {
			r.off = map[[3]int]int{}
		}
		r.off[c]++
		if r.queued[c] {
			continue
		}
		if r.queued == nil {
			r.queued = map[[3]int]bool{}
		}
		r.queued[c] = true
		again = append(again, c)
	}
	r.waiting = append(again, r.waiting...)
	r.job, r.stale, r.doing = nil, false, nil
}

// took1 takes one chunk's new mesh.
func (s *scene) took1(m mesh.Result) {
	if s.again.stale {
		return
	}
	c := [3]int{m.CX, m.CY, m.CZ}
	delete(s.again.doing, c)
	delete(s.again.off, c)
	s.put(c, m.Mesh)
	if s.props != nil {
		s.props.forget([][3]int{c})
		s.dpieces.forget([][3]int{c})
		s.hpieces.forget([][3]int{c})
		s.quest.pieces.forget([][3]int{c})
	}
	s.life.forget([][3]int{c})
	if s.regrow != nil {
		s.regrow.Drawn(c)
	}
}

// note adds to the main thread's meshing time this frame.
func (s *scene) note(d time.Duration) {
	s.again.spent += d
	s.again.most = max(s.again.most, s.again.spent)
}

// remeshTime gives the main thread's time on chunks meshed again in the
// last frame and the most in a frame over the last few seconds, and
// starts the next frame.
func (s *scene) remeshTime(now time.Time) (last, most time.Duration) {
	r := &s.again
	last, most = r.spent, r.most
	r.spent, r.waited = 0, 0
	if now.Sub(r.mostSince) > 3*time.Second {
		r.most, r.mostSince = 0, now
	}
	return last, most
}

// forgetMeshing drops the waiting chunks, and the meshes of chunks being
// meshed when they come: the scene is forgetting the world.
func (s *scene) forgetMeshing() {
	r := &s.again
	r.waiting, r.queued, r.off = nil, nil, nil
	if r.job != nil {
		r.stale = true
	}
	s.detail.unload() // the detail was of the world that is gone
	s.overlay.Unload()
	s.popOverlay.Unload()
}

// drawRegrow draws the carved blocks growing back, after the world's
// opaque chunks. It gives the mend shimmer, to draw with the other things
// on the ground.
func (s *scene) drawRegrow() *mesh.Mesh {
	if s.regrow == nil || s.regrow.Len() == 0 {
		s.overlay.Unload()
		return nil
	}
	solid, shimmer := s.regrow.Geometry(s.regrowNow)
	s.overlay.Show(solid)
	s.overlay.Draw(s.material, rl.MatrixIdentity())
	return shimmer
}

// regrowLight gives how the blocks that start growing back are lit, as
// the scene's look lights the world.
func (g *game) regrowLight(l look) carving.Light {
	if l == plain {
		return carving.PlainLight
	}
	return carving.LitLight(g.valley)
}

// regrown makes whole, in the game's copy of the world, the blocks that
// have finished growing back at now, and gives the chunks to mesh again.
// Nothing may be meshing the world.
func (g *game) regrown(now float64) [][3]int { return g.regrownAfter(now, nil) }

// regrownAfter is regrown. before, if not nil, is called first when there
// are blocks to make whole: it calls the jobs of fine detail off, which
// read the world.
func (g *game) regrownAfter(now float64, before func()) [][3]int {
	due := g.regrow.Due(now)
	if len(due) == 0 {
		return nil
	}
	if before != nil {
		before()
	}
	carve.Heal(g.valley, due)
	// Each block's own chunk is meshed again even if nothing changed, so
	// that the block stops being drawn on its own (Regrow.Drawn).
	return carve.Chunks(due)
}

// ms gives a time in milliseconds.
func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }

// surface gives the top of the ground at (x, z) under a flat top at y, as
// the carving left it, and whether it is carved there and not growing
// back: the crack ring of a slam lies on it and stays while it is carved.
func (g *game) surface(x, y, z float64) (float64, bool) {
	top, b, carved := carving.Floor(g.valley, x, y, z)
	return top, carved && !g.regrow.Growing(b)
}
