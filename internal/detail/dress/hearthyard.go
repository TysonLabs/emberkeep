package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hearthyard is the recipe of the Hearthyard's middle and its props
// (docs/hearthyard-detail.md): the paving with its trail of emblems, the
// fountain, the market stalls, the quest board, the dungeon arches, the
// benches, and every crate, barrel, cart, lamp, brazier and garden bed of
// the plan. Each is one Place with a tight box, and claims a block only
// while it is the block the plan laid there.
//
// The files: hearthyard_paving.go, hearthyard_fountain.go,
// hearthyard_stall.go, hearthyard_board.go, hearthyard_arch.go,
// hearthyard_props.go; hearthyard_pieces.go holds the sizes of the pieces
// placed, and hearthyard_emblem.go the four pictures.
func init() { detail.RegisterPlace("hearthyard", hearthyard) }

func hearthyard(s detail.Site) []detail.Place {
	if s.Plan == nil || s.Plan.Yard == nil {
		return nil
	}
	var out []detail.Place
	stalls := hearthyardStalls(s)
	for _, p := range stalls {
		out = append(out, p)
	}
	for _, pr := range s.Plan.Yard.Props {
		if p := hearthyardPropNew(pr, s); p != nil {
			out = append(out, p)
		}
	}
	if s.Plan.Board != nil {
		out = append(out, hearthyardBoardNew(*s.Plan.Board, s))
	}
	for _, a := range s.Plan.Arches {
		out = append(out, hearthyardArchNew(a, s))
	}
	for _, f := range s.Plan.Yard.Fountains {
		out = append(out, hearthyardFountainNew(f, s))
	}
	return append(out, hearthyardPavingNew(s, stalls))
}

// hearthyardFrame is where a thing of the plan stands and the way it
// faces: a runs along its face (east, or south), d out of it towards its
// front, y up from its foot, as keep's place does. (x, y, z) is the
// world's block of a = 0, y = 0, d = 0.
type hearthyardFrame struct {
	x, y, z int
	side    int // an index into detail.Sides
}

func hearthyardFrameAt(s detail.Site, at [2]int, base int, facing string) hearthyardFrame {
	side := 4
	switch facing {
	case "north":
		side = 5
	case "east":
		side = 0
	case "west":
		side = 1
	}
	return hearthyardFrame{x: s.X + at[0], y: s.Y + base, z: s.Z + at[1], side: side}
}

// local gives a block's place in the frame.
func (f *hearthyardFrame) local(x, y, z int) (a, up, d int) {
	x, y, z = x-f.x, y-f.y, z-f.z
	switch f.side {
	case 0:
		return z, y, x
	case 1:
		return z, y, -x
	case 5:
		return x, y, -z
	}
	return x, y, z
}

// block gives the world's block at a place in the frame.
func (f *hearthyardFrame) block(a, up, d int) (x, y, z int) {
	switch f.side {
	case 0:
		return f.x + d, f.y + up, f.z + a
	case 1:
		return f.x - d, f.y + up, f.z + a
	case 5:
		return f.x + a, f.y + up, f.z - d
	}
	return f.x + a, f.y + up, f.z + d
}

// box gives the world's box of a box in the frame, hi not included.
func (f *hearthyardFrame) box(a0, a1, y0, y1, d0, d1 int) hearthyardBox {
	x0, by, z0 := f.block(a0, y0, d0)
	x1, ty, z1 := f.block(a1-1, y1-1, d1-1)
	return hearthyardBox{
		lo: [3]int{min(x0, x1), by, min(z0, z1)},
		hi: [3]int{max(x0, x1) + 1, ty + 1, max(z0, z1) + 1},
	}
}

// back is the side opposite the front, and left and right the sides that
// face down and up the a axis.
func (f *hearthyardFrame) back() int { return f.side ^ 1 }
func (f *hearthyardFrame) left() int {
	if along(f.side) == 0 {
		return 1
	}
	return 5
}
func (f *hearthyardFrame) right() int { return f.left() ^ 1 }

// stand places a piece from the block of c. The corner of the box it
// fills that is lowest along a, up and out goes to the voxel (a, up, d)
// of the frame. It faces the frame's front at quarter 0, down the a axis
// at 1, the back at 2 and up the a axis at 3.
func (f *hearthyardFrame) stand(c *detail.Context, out *detail.Block, piece string, a, up, d, quarter int) {
	p := hearthyardPieceSizes[piece]
	if !turns[f.side].with {
		quarter = -quarter
	}
	turn := (turns[f.side].turn + quarter) & 3
	// The box of the turned piece round its anchor (detail.Placement).
	lo, hi := [2]int{-p.ax, -p.az}, [2]int{p.w - 1 - p.ax, p.d - 1 - p.az}
	for range turn {
		lo, hi = [2]int{-hi[1], lo[0]}, [2]int{-lo[1], hi[0]}
	}
	at := [2]int{f.x * detail.Voxels, f.z * detail.Voxels}
	ax := along(f.side) / 2
	at[ax] += a
	if detail.Sides[f.side].Normal[detail.Sides[f.side].Axis] > 0 {
		at[1-ax] += d
	} else {
		at[1-ax] += detail.Voxels - 1 - d - (hi[1-ax] - lo[1-ax])
	}
	out.Place(piece, at[0]-lo[0]-c.X*detail.Voxels, f.y*detail.Voxels+up+p.ay-c.Y*detail.Voxels, at[1]-lo[1]-c.Z*detail.Voxels, turn, false)
}

// hearthyardBox is the box of a Place, and what every Place of the yard
// shares. Its detail is one small cube deep, which 12 cm cubes cannot
// show, so the blocks are their own tiles at Coarse.
type hearthyardBox struct{ lo, hi [3]int }

func (b *hearthyardBox) Name() string            { return "hearthyard" }
func (b *hearthyardBox) Bounds() (lo, hi [3]int) { return b.lo, b.hi }
func (b *hearthyardBox) PlainWhenCoarse() bool   { return true }

// hearthyardCut takes the outermost cube at (a, b) of a side, which must
// be open, and hearthyardSet gives the cube depth in from it a material.
func hearthyardCut(g *detail.Grid, side, a, b int) {
	x, y, z := face(side, a, b, 0)
	g.Set(x, y, z, detail.Empty)
}

func hearthyardSet(g *detail.Grid, side, a, b, depth int, m detail.Material) {
	x, y, z := face(side, a, b, depth)
	g.Set(x, y, z, m)
}

// hearthyardOver paints or cuts every cube of a side's face, if the side
// is open: f gives the material of the cube at (a, b), and whether it is
// cut away, the material then showing behind it.
func hearthyardOver(c *detail.Context, g *detail.Grid, side int, f func(a, b int) (m detail.Material, cut bool)) {
	if !open(c, side) {
		return
	}
	for b := 0; b < detail.Cubes; b++ {
		for a := 0; a < detail.Cubes; a++ {
			m, cut := f(a, b)
			depth := 0
			if cut {
				hearthyardCut(g, side, a, b)
				depth = 1
			}
			if m == detail.Empty {
				continue
			}
			// A cube that another side cut away stays cut.
			if x, y, z := face(side, a, b, depth); g.At(x, y, z) != detail.Empty {
				g.Set(x, y, z, m)
			}
		}
	}
}

// hearthyardPost is a post turned slim: the block's outer cubes are cut
// away on each side that can be seen but in the rows keep holds, a foot,
// a collar or a head, which are of the darker timber.
func hearthyardPost(c *detail.Context, g *detail.Grid, keep func(b int) bool) {
	g.Fill(detail.Timber)
	for b := 0; b < detail.Cubes; b++ {
		held := keep(b)
		for _, side := range walls {
			if !open(c, side) {
				continue
			}
			for a := 0; a < detail.Cubes; a++ {
				if held {
					hearthyardSet(g, side, a, b, 0, detail.TimberDark)
				} else {
					hearthyardCut(g, side, a, b)
				}
			}
		}
	}
}

// hearthyardDefine defines a material of the recipe.
func hearthyardDefine(name string, r, g, b uint8, grain detail.Grain) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "hearthyard." + name, RGB: [3]uint8{r, g, b}, Grain: grain})
}

func hearthyardGlow(name string, r, g, b uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "hearthyard." + name, RGB: [3]uint8{r, g, b}, Glow: true})
}

// hearthyardWithin is keep's within: the doubled offset is in the doubled
// radius.
func hearthyardWithin(dx, dz, r int) bool { return dx*dx+dz*dz <= r*r }

// hearthyardRoot is keep's isqrt: the whole square root, rounded down.
func hearthyardRoot(v int) int {
	r := 0
	for (r+1)*(r+1) <= v {
		r++
	}
	return r
}

// hearthyardInTower reports whether a column stands in one of the plan's
// round towers, down at the yard's ground.
func hearthyardInTower(p *keep.Plan, x, z int) bool {
	for _, t := range p.Towers {
		if t.Base+t.Foot <= 0 && hearthyardWithin(2*(x-t.At[0])+1, 2*(z-t.At[1])+1, 2*t.Radius) {
			return true
		}
	}
	return false
}

// hearthyardIs reports whether the block is of the type and not nothing.
func hearthyardIs(c *detail.Context, b world.BlockID) bool { return b != world.Air && c.Block == b }
