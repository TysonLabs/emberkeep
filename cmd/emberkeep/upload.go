package main

import (
	"fmt"
	"time"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// uploadBudget is how long one frame of loading spends sending new chunk
// meshes to the graphics card, after its first one. A longer budget loads
// sooner; a shorter one keeps the camera smoother while the land loads.
//
// The first mesh sent in a frame does not count. A graphics driver can
// make the first upload of a frame wait for the frame before it. When that
// wait counted, it used up the whole budget: a frame sent one mesh, and a
// land that loads in 5 s took 80 s.
const uploadBudget = 12 * time.Millisecond

// uploads is what sending meshes to the graphics card came to, in one
// frame or over a whole load.
type uploads struct {
	taken  int           // chunks taken from the mesher, with those that have nothing to draw
	sent   int           // chunks sent to the graphics card
	frames int           // frames that sent any
	full   int           // frames that stopped because the budget was spent
	first  time.Duration // spent on the first chunk sent in each frame
	rest   time.Duration // spent on the others
	most   time.Duration // the longest one chunk took
}

// add counts a frame's uploads into a load's.
func (u *uploads) add(f uploads) {
	u.taken += f.taken
	u.sent += f.sent
	u.frames += f.frames
	u.full += f.full
	u.first += f.first
	u.rest += f.rest
	u.most = max(u.most, f.most)
}

// String says it for the log.
func (u uploads) String() string {
	return fmt.Sprintf("%d chunks sent to the graphics card in %d frames (%d used all their time), %.0f ms on the first of each frame, %.0f ms on the rest, %.1f ms the longest",
		u.sent, u.frames, u.full, ms(u.first), ms(u.rest), ms(u.most))
}

// takeMeshes gives put the meshes the background workers have finished,
// until none are waiting or budget is spent. The budget runs from the end
// of the first mesh with something to draw (see uploadBudget).
func takeMeshes(meshes <-chan mesh.Result, budget time.Duration, now func() time.Time, put func(mesh.Result)) uploads {
	var u uploads
	for start := now(); ; {
		began := now()
		if began.Sub(start) >= budget {
			u.full = 1
			return u
		}
		select {
		case r, ok := <-meshes:
			if !ok {
				return u
			}
			put(r)
			u.taken++
			if r.Mesh.Opaque.VertexCount() == 0 && r.Mesh.Water.VertexCount() == 0 {
				continue
			}
			ended := now()
			took := ended.Sub(began)
			u.most = max(u.most, took)
			if u.sent++; u.sent == 1 {
				u.frames, u.first, start = 1, took, ended
			} else {
				u.rest += took
			}
		default:
			return u
		}
	}
}
