package main

import "github.com/TysonLabs/emberkeep/internal/detail"

// What makes a prop cheap enough for a piece: a piece holds at most
// detail.MaxPieceVoxels voxels and costs at most 700 faces (the budget of
// internal/detail's test). A sculpt is drawn without a thought for either,
// and these two do the rest.

const mostFaces = 700

// mostHalf is the same at level Fine.
const mostHalf = 350

// tooDear says a shape is no piece as it is.
func (h shape) tooDear() bool {
	p, err := detail.ReadPiece(h.name, h.piece())
	if err != nil {
		return true
	}
	full, half := len(p.Quads(false)), len(p.Quads(true))
	return full > mostFaces || half > mostHalf || half > full+full/4
}

// chunky makes a sculpt's large plain parts of cubes 2 voxels wide and tall
// voxels high, so that round things cost a third of the faces. What is
// small stays as it was drawn: a cube that holds any of a colour the prop
// has little of, an eye or a button, is left alone.
func (s *sculpt) chunky(tall, share int) {
	var n [lastCol]int
	for _, c := range s.vox {
		n[c]++
	}
	all := len(s.vox)
	large := func(c col) bool { return n[c]*share >= all && c != ink }
	down := func(y int) int { return (y+1<<10)/tall - 1<<10/tall }
	each := func(q vec, do func(p vec)) {
		for y := range tall {
			for i := range 4 {
				do(vec{q[0]*2 + i&1, q[1]*tall + y, q[2]*2 + i>>1})
			}
		}
	}
	cubes := map[vec]bool{}
	for p := range s.vox {
		cubes[vec{p[0] >> 1, down(p[1]), p[2] >> 1}] = true
	}
	for q := range cubes {
		var in [lastCol]int
		filled, plain := 0, true
		each(q, func(p vec) {
			if c := s.vox[p]; c != none {
				in[c]++
				filled++
				plain = plain && large(c)
			}
		})
		if !plain {
			continue
		}
		most := none
		for c := range lastCol {
			if in[c] > in[most] {
				most = c
			}
		}
		if filled < 2*tall {
			most = none
		}
		each(q, func(p vec) { s.set(p[0], p[1], p[2], most) })
	}
}

// hollow takes boxes out of the inside of a shape until few enough voxels
// are filled. A skin stays round each, so nobody sees it, and a box adds
// only six faces. What a thing stands on or hangs on is not seen either:
// the skin may go there.
func (h shape) hollow() {
	const most = 20 // boxes: a shape that needs more is no piece
	for _, skin := range []int{2, 1} {
		for n := 0; n < most && len(h.vox) > detail.MaxPieceVoxels; n++ {
			lo, hi := h.largestBox(skin)
			if lo == hi {
				break
			}
			for a := range 3 {
				if lo[a] > 0 || !h.unseen(a) || skin == 2 {
					lo[a] += skin
				}
				hi[a] -= skin
			}
			for y := lo[1]; y < hi[1]; y++ {
				for z := lo[2]; z < hi[2]; z++ {
					for x := lo[0]; x < hi[0]; x++ {
						delete(h.vox, vec{x, y, z})
					}
				}
			}
		}
	}
}

// unseen says a prop's lower side along an axis is against the floor or a
// wall.
func (h shape) unseen(axis int) bool {
	return axis == 1 && h.at == floor || axis == 2 && h.at == wall
}

// largestBox gives the box of filled voxels that has most in it once its
// skin is off; two equal corners when there is none. It looks at every
// second place along x and y, which is near enough and eight times as fast.
func (h shape) largestBox(skin int) (lo, hi vec) {
	w, high, d := h.size[0], h.size[1], h.size[2]
	full := make([]bool, w*high*d)
	for p := range h.vox {
		full[(p[1]*d+p[2])*w+p[0]] = true
	}
	best := 0
	solid := make([]bool, w*d)
	run := make([]int, w)
	for y0 := 0; y0 < high; y0 += 2 {
		for i := range solid {
			solid[i] = true
		}
		for y1 := y0 + 1; y1 <= high; y1++ {
			layer := full[(y1-1)*w*d : y1*w*d]
			for i := range solid {
				solid[i] = solid[i] && layer[i]
			}
			tall := y1 - y0 - 2*skin
			if tall <= 0 || tall&1 != 0 && y1 < high {
				continue
			}
			clear(run)
			for z := range d {
				for x := range w {
					if solid[z*w+x] {
						run[x]++
					} else {
						run[x] = 0
					}
				}
				for x0 := 0; x0 < w; x0 += 2 {
					deep := d
					for x1 := x0; x1 < w && run[x1] > 2*skin; x1++ {
						deep = min(deep, run[x1])
						if v := max(0, x1+1-x0-2*skin) * tall * (deep - 2*skin); v > best {
							best = v
							lo, hi = vec{x0, y0, z - deep + 1}, vec{x1 + 1, y1, z + 1}
						}
					}
				}
			}
		}
	}
	return lo, hi
}
