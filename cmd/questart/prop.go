package main

import (
	"bytes"
	"fmt"
	"image/color"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/vox"
)

// hold is where a prop's anchor is: the voxel that is put at its place.
type hold uint8

const (
	floor hold = iota // the middle of its foot: it stands there
	wall              // the middle of its back's foot: it is on a wall
	hung              // the middle of its top: it hangs
	mid               // its very middle: it flies, floats or is carried
)

// prop is one thing of a quest.
type prop struct {
	name  string
	quest int    // the first quest that needs it
	what  string // one line for the table in docs/quests/props.md
	at    hold
	// coarse is how many voxels a block has when not 16: only for things so
	// large that nobody sees them near.
	coarse int
	// round is a prop that looks poor in 6 cm cubes: a model at once.
	round bool
	draw  func(s *sculpt)
}

func (p prop) sculpt() *sculpt {
	s := newSculpt()
	p.draw(s)
	return s
}

// shape is a finished prop: its size, its anchor and its voxels from its
// own corner.
type shape struct {
	prop
	size, anchor vec
	vox          map[vec]col
	dear         bool // too many faces or voxels for a piece
}

func (p prop) finish() shape {
	h := p.shape(p.sculpt(), false)
	if h.isModel() {
		return h
	}
	if p.round {
		h.dear = true
		return h
	}
	h.hollow()
	for _, by := range [][2]int{{2, 20}, {4, 20}, {4, 40}} {
		if !h.tooDear() {
			break
		}
		s := p.sculpt()
		s.chunky(by[0], by[1])
		h = p.shape(s, true)
		h.hollow()
	}
	if h.tooDear() {
		// It is too round or too large for a piece: a model, as it was
		// drawn.
		h = p.shape(p.sculpt(), false)
		h.dear = true
	}
	return h
}

// shape measures a sculpt. A chunky one has its anchor between two of its
// 6 cm cubes, which is where level Fine halves a piece from.
func (p prop) shape(s *sculpt, even bool) shape {
	lo, hi := s.bounds()
	out := shape{prop: p, vox: map[vec]col{}}
	for a := range lo {
		out.size[a] = hi[a] - lo[a]
	}
	for q, c := range s.vox {
		out.vox[vec{q[0] - lo[0], q[1] - lo[1], q[2] - lo[2]}] = c
	}
	n := out.size
	switch p.at {
	case floor:
		out.anchor = vec{n[0] / 2, 0, n[2] / 2}
	case wall:
		out.anchor = vec{n[0] / 2, 0, 0}
	case hung:
		out.anchor = vec{n[0] / 2, n[1] - 1, n[2] / 2}
	case mid:
		out.anchor = vec{n[0] / 2, n[1] / 2, n[2] / 2}
	}
	if even {
		for a := range 3 {
			if (out.anchor[a]+lo[a])&1 != 0 && out.anchor[a] > 0 {
				out.anchor[a]--
			}
		}
	}
	return out
}

// isModel says the prop is too large or too round for a piece, or coarser than one: it
// is a .vox file in models/props instead.
func (h shape) isModel() bool {
	return h.dear || h.coarse != 0 || max(h.size[0], h.size[1], h.size[2]) > detail.MaxPieceSide
}

func (h shape) perBlock() int {
	if h.coarse != 0 {
		return h.coarse
	}
	return detail.Voxels
}

// used gives the shape's colours, the commonest first: where two fill as
// much of a 6 cm cube, a piece draws the one that is first.
func (h shape) used() []col {
	var n [lastCol]int
	for _, c := range h.vox {
		n[c]++
	}
	var out []col
	for c := none + 1; c < lastCol; c++ {
		if n[c] > 0 {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return n[out[i]] > n[out[j]] })
	return out
}

const pieceKeys = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// piece writes the shape as a piece file (docs/detail.md).
func (h shape) piece() []byte {
	key := map[col]byte{none: '.'}
	var b bytes.Buffer
	fmt.Fprintf(&b, "{\n  \"$schema_version\": %d,\n  \"name\": %q,\n  \"size\": [%d, %d, %d],\n  \"anchor\": [%d, %d, %d],\n  \"passable\": true,\n  \"palette\": [\n",
		detail.PieceVersion, h.name, h.size[0], h.size[1], h.size[2], h.anchor[0], h.anchor[1], h.anchor[2])
	used := h.used()
	for i, c := range used {
		key[c] = pieceKeys[i]
		d := inks[c]
		fmt.Fprintf(&b, "    {\"key\": \"%c\", \"colour\": \"#%06x\"", key[c], d.rgb)
		if d.glow {
			b.WriteString(`, "glow": true`)
		}
		if d.sway {
			b.WriteString(`, "sway": true`)
		}
		b.WriteString("}")
		if i < len(used)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("  ],\n  \"layers\": [\n")
	for y := range h.size[1] {
		rows := make([]string, h.size[2])
		for z := range h.size[2] {
			row := make([]byte, h.size[0])
			for x := range h.size[0] {
				row[x] = key[h.vox[vec{x, y, z}]]
			}
			rows[z] = `"` + string(row) + `"`
		}
		b.WriteString("    [" + strings.Join(rows, ", ") + "]")
		if y < h.size[1]-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("  ]\n}\n")
	return b.Bytes()
}

// model writes the shape as a .vox file. In the editor Z is up and the
// front looks along -Y, so our x, y and z are its X, Z and -Y. A voxel that
// has all six sides covered is left out: nobody can see it.
func (h shape) model() ([]byte, error) {
	f := &vox.File{Models: []vox.Model{{Size: [3]int{h.size[0], h.size[2], h.size[1]}}}}
	index := map[col]uint8{}
	for i, c := range h.used() {
		index[c] = uint8(i + 1)
		v := c.rgba()
		f.Palette[i+1] = color.RGBA{v.R, v.G, v.B, 255}
		f.Emit[i+1] = inks[c].glow
	}
	m := &f.Models[0]
	for y := range h.size[1] {
		for z := range h.size[2] {
			for x := range h.size[0] {
				c := h.vox[vec{x, y, z}]
				if c == none || h.covered(vec{x, y, z}) {
					continue
				}
				m.Voxels = append(m.Voxels, vox.Voxel{X: uint8(x), Y: uint8(h.size[2] - 1 - z), Z: uint8(y), Colour: index[c]})
			}
		}
	}
	var b bytes.Buffer
	err := vox.Encode(&b, f)
	return b.Bytes(), err
}

func (h shape) covered(p vec) bool {
	for a := range 3 {
		for _, d := range []int{-1, 1} {
			q := p
			q[a] += d
			if h.vox[q] == none {
				return false
			}
		}
	}
	return true
}
