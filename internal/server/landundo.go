package server

import (
	"bytes"
	"math"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Undo and redo on a player's own land (#459, protocol 28). A step is the
// blocks that the edits of one press of a button changed, each as it was
// and as it became (build.Step), and not the land round them: friends,
// water and later edits change that too. Steps are kept while the player is
// here, and are not saved.

const (
	// maxLandSteps is the most steps a player can undo on their land.
	maxLandSteps = 16
	// maxLandBlocks is the most blocks all of a player's steps may hold,
	// done and undone. The oldest steps go first.
	maxLandBlocks = 1 << 16
)

// landHistory is a player's undo and redo on their land.
type landHistory struct {
	undo, redo []build.Step // the latest last
	// open says that a step is going on, the last of undo: more edits join
	// it. at is where each of its blocks is among its Cells.
	open bool
	at   map[[3]int]int
}

// add keeps the blocks an edit changed: in the step going on, or in a new
// one. What was undone cannot be done again after it.
func (h *landHistory) add(s build.Step) {
	if len(s.Cells) == 0 {
		return
	}
	h.redo = nil
	// A press that alone would pass the limit goes on as another step.
	if n := len(h.undo); !h.open || n == 0 || len(h.undo[n-1].Cells)+len(s.Cells) > maxLandBlocks {
		h.undo = append(h.undo, build.Step{})
		h.open, h.at = true, map[[3]int]int{}
	}
	last := &h.undo[len(h.undo)-1]
	for i, c := range s.Cells {
		if k, ok := h.at[c]; ok {
			last.Now[k] = s.Now[i]
			continue
		}
		h.at[c] = len(last.Cells)
		last.Cells, last.Was, last.Now = append(last.Cells, c), append(last.Was, s.Was[i]), append(last.Now, s.Now[i])
	}
	blocks := 0
	for i := len(h.undo) - 1; i >= 0; i-- {
		if blocks += len(h.undo[i].Cells); blocks > maxLandBlocks || len(h.undo)-i > maxLandSteps {
			h.undo = append([]build.Step(nil), h.undo[i+1:]...)
			break
		}
	}
}

// landStep undoes (back) or redoes the player's last step on their land, by
// build.Step's rules, and moves it to the other list. While something solid
// would come back into a body it does nothing, keeps the step and answers
// with StepAside: a step half done could not be finished later.
func (s *Server) landStep(p *player, back bool, r build.Rules) build.Edit {
	h := &p.landSteps
	from, to, do := &h.undo, &h.redo, build.Step.Back
	if !back {
		from, to, do = to, from, build.Step.Again
	}
	h.open, h.at = false, nil
	if len(*from) == 0 {
		return build.Edit{}
	}
	step := (*from)[len(*from)-1]
	if inTheWay(s.world, step, do, r) {
		p.out = append(p.out, proto.StepAside{})
		return build.Edit{}
	}
	*from, *to = (*from)[:len(*from)-1], append(*to, step)
	return do(step, s.world, r)
}

// inTheWay reports whether a body keeps some of a step from being done. It
// tries the blocks near bodies in a world apart, with the bodies and
// without.
func inTheWay(w *world.World, s build.Step, do func(build.Step, *world.World, build.Rules) build.Edit, r build.Rules) bool {
	near := func(c [3]int) bool {
		for _, k := range r.KeepOut {
			in := true
			for a := range c {
				in = in && c[a] >= int(math.Floor(k.Min[a])) && c[a] < int(math.Ceil(k.Max[a]))
			}
			if in {
				return true
			}
		}
		return false
	}
	var part build.Step
	for i, c := range s.Cells {
		if near(c) {
			part.Cells, part.Was, part.Now = append(part.Cells, c), append(part.Was, s.Was[i]), append(part.Now, s.Now[i])
		}
	}
	if len(part.Cells) == 0 {
		return false
	}
	try := func(r build.Rules) int {
		apart := new(world.World)
		for _, c := range part.Cells {
			apart.CopyCell(c, w, c, 0, world.NoMirror)
		}
		return do(part, apart, r).Changed
	}
	free := r
	free.KeepOut = nil
	return try(r) != try(free)
}

// recorder is the build.May of one request. It keeps every block that may
// be changed as it was when first asked about, and gives the same answer
// when asked again: the land's own is slow.
type recorder struct {
	w     *world.World
	may   build.May
	seen  map[[3]int]bool // the answers
	cells [][3]int        // the blocks that may be changed, and as they were
	was   [][]byte
}

func (r *recorder) allows(x, y, z int) bool {
	c := [3]int{x, y, z}
	ok, seen := r.seen[c]
	if seen {
		return ok
	}
	if r.seen == nil {
		r.seen = map[[3]int]bool{}
	}
	ok = r.may(x, y, z)
	r.seen[c] = ok
	if ok {
		r.cells, r.was = append(r.cells, c), append(r.was, r.w.AppendCell(nil, x, y, z))
	}
	return ok
}

// step gives the blocks that have changed since they were asked about.
func (r *recorder) step() build.Step {
	var s build.Step
	for i, c := range r.cells {
		if now := r.w.AppendCell(nil, c[0], c[1], c[2]); !bytes.Equal(now, r.was[i]) {
			s.Cells, s.Was, s.Now = append(s.Cells, c), append(s.Was, r.was[i]), append(s.Now, now)
		}
	}
	return s
}
