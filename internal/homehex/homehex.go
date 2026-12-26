// Package homehex lays out the Home Hex (#549, docs/home-keep.md): the one
// safe hexagon in the middle of a world of the Home layout, with the Central
// Hearth and the family's own keep round it, at each stage of its rebuilding
// (package homekeep). It is worked out in whole numbers, so it is the same on
// every machine.
//
// Places are in blocks from the hexagon's middle, x to the east and z to the
// south. A column x, z covers x up to x+1.
package homehex

import (
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Stages is how many stages the Home Keep has, the ruin of stage 0 included.
const Stages = 5

// Sizes, in blocks.
const (
	// Flat is how far from the middle the ground is level. All that is built
	// stands on it, but for lamps, hedges, fences and trees.
	Flat = 48
	// Landing is how far south of the hearth players come into the world, as
	// far as in the Hearthyard.
	Landing = 12

	wayHalf  = 3 // half a way's paving
	wayClear = 9 // doubled: nothing stands nearer to a way's middle line
	wayBank  = 14
	hearthR  = 11 // the paving round the Central Hearth

	archFace  = -26 // the face of the arches' wall
	wallBack  = -35
	wallEnd   = 29 // the curtain, from the middle
	southWall = 28
	hallIn    = 29 // the halls' front and back, from the middle
	hallOut   = 43
	hallHalf  = 11 // half a hall's length
	hallTall  = 9
	court     = 38 // the middle of the Workshop Plaza, south
	courtR    = 9
)

// ways are the directions of the six ways out, in 1024ths: to the middle of
// each side, from the north and round by the east.
var ways = [6][2]int{{0, -1024}, {887, -512}, {887, 512}, {0, 1024}, {-887, 512}, {-887, -512}}

// Spot is the ground a thing stands on: the column at its middle.
type Spot struct{ X, Z int }

// Board is where the quest board stands, at every stage.
var Board = keep.Board{At: [2]int{-11, 17}, Facing: "north"}

// Pip is a free, paved spot beside the landing, for whoever welcomes players.
var Pip = Spot{X: 8, Z: 14}

// Waystone is where the Hearth Waystone stands (#633), and WaystoneArrive
// where one who travels to it comes, at every stage. An Old land has them as
// far from the hearth of its Keep.
var (
	Waystone       = Spot{X: -5, Z: 12}
	WaystoneArrive = Spot{X: -2, Z: 10}
)

// Rack is the middle of the Starter Weapon Rack (#609), at every stage. It
// faces south, to the landing, and is RackWide columns wide and one deep. An
// Old land has it as far from the hearth of its Keep.
var Rack = Spot{X: 6, Z: 9}

// RackWide is how many columns the rack stands over, from west to east.
const RackWide = 5

// Arches are the dungeons' arches, at every stage: those of the Hearthyard,
// smaller, in the wall north of the hearth and facing it.
func Arches() []keep.Arch {
	at := [4]int{-22, -10, 10, 22}
	out := append([]keep.Arch(nil), keep.MustShipped().Arches...)
	for i := range out {
		out[i].At, out[i].Facing = [2]int{at[i], archFace}, "south"
		out[i].Width, out[i].Height, out[i].Depth, out[i].Base = 8, 11, 8, 0
	}
	return out
}

// PlazaPedestals are the pedestals of the Workshop Plaza, from stage 2 on.
func PlazaPedestals() []Spot {
	return []Spot{{-7, court - 4}, {6, court - 4}, {-7, court + 3}, {6, court + 3}}
}

// HallPedestals are those of the Trophy & Keepsake Hall, from stage 3 on.
func HallPedestals() []Spot {
	var out []Spot
	for _, z := range []int{-9, -6, 5, 8} {
		out = append(out, Spot{-39, z}, Spot{-33, z})
	}
	return out
}

// PedestalTall is the height of a pedestal: a thing on show stands on it.
const PedestalTall = 2

// Ground is the Home Hex's ground: level in the middle, and the land's own
// at the sides.
type Ground struct {
	half  int // doubled: from the middle to a side
	ends  [6]int
	level int // 64ths of a block
	land  func(x, z int) int
}

// NewGround works out the ground in the land that would be there without the
// Home Hex: land gives the height of a column, in blocks, and must be dry.
// end gives the same for the end of a way out, at the middle of a side: it is
// not the land's own where the path beyond could not be walked from there.
func NewGround(g hexgrid.Grid, land, end func(x, z int) float64) *Ground {
	fixed := func(h float64) int { return int(h*64 + 0.5) }
	gr := &Ground{half: int(g.Across()), land: func(x, z int) int { return fixed(land(x, z)) }}
	lo, hi := 0, 0
	for i, u := range ways {
		gr.ends[i] = fixed(end(fdiv(gr.half*u[0], 2048), fdiv(gr.half*u[1], 2048)))
		if i == 0 || gr.ends[i] < lo {
			lo = gr.ends[i]
		}
		hi = max(hi, gr.ends[i])
	}
	// Half way between the lowest and the highest side, so that no way out
	// is steeper than it must be.
	gr.level = (lo + hi) / 2 / 64 * 64
	return gr
}

// Level is the height of the level ground: the first free block over it.
func (g *Ground) Level() int { return g.level / 64 }

// At is the height of a column's ground.
func (g *Ground) At(x, z int) int {
	r, s, i, off := polar(x, z)
	if r <= 2*Flat {
		return g.Level()
	}
	// From the level ground out to the side the land's own height comes in.
	t := func(d int) int { return min(1024, 1024*max(0, d-2*Flat)/(g.half-2*Flat)) }
	edge := max(0, g.half-s)
	free := 1024 * (r - 2*Flat) / (r - 2*Flat + edge)
	h := g.level + (g.land(x, z)-g.level)*free/1024
	// A way is as high all across as in its middle, and its banks ease to
	// the ground beside it.
	way := g.level + (g.ends[i]-g.level)*t(s)/1024
	bank := min(1024, 1024*max(0, off-wayClear)/(2*wayBank-wayClear))
	return fdiv(way+(h-way)*bank/1024, 64)
}

// polar gives a column's doubled distance from the middle, and along and off
// the way out that it is nearest to.
func polar(x, z int) (r, along, way, off int) {
	dx, dz := 2*x+1, 2*z+1
	along = -1 << 30
	for i, u := range ways {
		if s := fdiv(dx*u[0]+dz*u[1], 1024); s > along {
			along, way = s, i
			off = abs(fdiv(dz*u[0]-dx*u[1], 1024))
		}
	}
	return isqrt(dx*dx + dz*dz), along, way, off
}

// OnWay reports whether a column is on one of the ways out, where nothing
// stands at any stage.
func OnWay(x, z int) bool { _, _, _, off := polar(x, z); return off < wayClear }

// Stamp lays all that stands in the Home Hex at a stage, as spans of blocks
// from the world's bottom, y1 not included; a later span wins. The hearth's
// own fire is not among them. Spans can reach over the hexagon's sides by a
// tree's boughs: whoever writes them keeps to the hexagon.
func (g *Ground) Stamp(stage int, out func(x, z, y0, y1 int, b world.BlockID)) {
	b := build{stage: stage, ground: g, out: out}
	b.paving()
	b.garden()
	b.walls()
	b.hall(-1, stage >= 3)
	b.hall(1, stage >= 4)
	b.yard()
}

func abs(a int) int { return max(a, -a) }

// fdiv is a divided by b (b > 0), rounded down.
func fdiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// isqrt is the whole part of a square root.
func isqrt(n int) int {
	r := 0
	for b := 1 << 15; b > 0; b >>= 1 {
		if (r+b)*(r+b) <= n {
			r += b
		}
	}
	return r
}
