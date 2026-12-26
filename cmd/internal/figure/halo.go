package figure

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	hitglow "github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The soft glow round a creature's voxels that give off light (#557). A
// voxel is lit as before, by its alpha (alphaGlow). Its halo is a thing
// apart: when a part is read, those of its glowing voxels whose colour has
// an Emission in the voxel editor are gathered into a few spots, and each
// spot has one halo, which its bone carries.
//
// A colour with no Emission has no halo, so a creature made before there
// were halos looks as it did.

const (
	// spotSpan is the longest side of a spot, in blocks: a larger glowing
	// patch is cut into several, so that its light follows its shape.
	spotSpan = 0.6
	// partSpots and creatureSpots are the most spots of one part and of
	// one creature. A part with more has the nearest ones joined; a
	// creature with more keeps its brightest.
	partSpots, creatureSpots = 8, 32
	// looseSpots is how many separate patches of a part are joined one by
	// one. More than that, such as a sprinkle of single voxels, are first
	// gathered by the cubes of space they are in.
	looseSpots = 64

	haloSpill  = 0.12 // how far the faintest halo reaches past its spot, in blocks
	haloBright = 0.22 // and how much further the strongest does
	haloShare  = 0.4  // the opacity of the strongest halo's middle; a faint one keeps more than its share, so that it can be seen
	haloClear  = 0.03 // how far a halo is drawn in front of its spot, in blocks
)

// spot is a patch of glowing voxels of one part, in blocks from the part's
// joint.
type spot struct {
	at       [3]float64 // its middle
	half     float64    // half its longest side
	colour   [3]float64 // from 0 to 255
	strength float64    // from 0 to 1
}

// lit is a glowing voxel: its cell, its colour, and how strong it is.
type lit struct {
	cell     [3]int
	colour   rl.Color
	strength float64
}

// spotsOf gathers the glowing voxels of a part into spots. strength gives
// how strong the light of a cell is, 0 for none, by the cell's place in
// g.cells. The same part always gives the same spots in the same order.
func (g *grid) spotsOf(strength []float32) []spot {
	var all []lit
	place := map[[3]int]int{} // where each lit cell is in all
	for y := range g.ny {
		for z := range g.nz {
			for x := range g.nx {
				i := (y*g.nz+z)*g.nx + x
				if strength[i] > 0 && g.open(x, y, z) {
					place[[3]int{x, y, z}] = len(all)
					all = append(all, lit{[3]int{x, y, z}, g.cells[i], float64(strength[i])})
				}
			}
		}
	}
	span := max(1, int(spotSpan/float64(g.voxel())))
	var groups [][]lit
	for _, p := range patches(all, place) {
		groups = cutUp(groups, p, span)
	}
	for side := 2; len(groups) > looseSpots; side *= 2 {
		groups = byCube(all, side)
	}
	for len(groups) > partSpots {
		groups = joinNearest(groups)
	}
	var out []spot
	for _, p := range groups {
		out = append(out, g.spot(p))
	}
	return out
}

// open says a cell can be seen: one of its six sides has nothing on it.
func (g *grid) open(x, y, z int) bool {
	for _, f := range cubeFaces {
		if !g.filled(x+f.dir[0], y+f.dir[1], z+f.dir[2]) {
			return true
		}
	}
	return false
}

// patches parts the lit cells into those that touch, at a corner too.
func patches(all []lit, place map[[3]int]int) [][]lit {
	var out [][]lit
	seen := make([]bool, len(all))
	for first := range all {
		if seen[first] {
			continue
		}
		seen[first] = true
		var patch []lit
		for todo := []int{first}; len(todo) > 0; {
			i := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			patch = append(patch, all[i])
			c := all[i].cell
			for dy := -1; dy <= 1; dy++ {
				for dz := -1; dz <= 1; dz++ {
					for dx := -1; dx <= 1; dx++ {
						if j, ok := place[[3]int{c[0] + dx, c[1] + dy, c[2] + dz}]; ok && !seen[j] {
							seen[j] = true
							todo = append(todo, j)
						}
					}
				}
			}
		}
		out = append(out, patch)
	}
	return out
}

// box gives the lowest and the highest cell of some lit cells.
func box(p []lit) (lo, hi [3]int) {
	lo, hi = p[0].cell, p[0].cell
	for _, l := range p[1:] {
		for a, v := range l.cell {
			lo[a], hi[a] = min(lo[a], v), max(hi[a], v)
		}
	}
	return lo, hi
}

// cutUp cuts a patch in half across its longest side until no piece is
// longer than span cells, and adds the pieces to out.
func cutUp(out [][]lit, p []lit, span int) [][]lit {
	lo, hi := box(p)
	long := 0
	for a := range lo {
		if hi[a]-lo[a] > hi[long]-lo[long] {
			long = a
		}
	}
	if hi[long]-lo[long]+1 <= span {
		return append(out, p)
	}
	mid := (lo[long] + hi[long]) / 2
	var low, high []lit
	for _, l := range p {
		if l.cell[long] <= mid {
			low = append(low, l)
		} else {
			high = append(high, l)
		}
	}
	return cutUp(cutUp(out, low, span), high, span)
}

// byCube gathers lit cells by the cube of space they are in, side cells
// along each side, in the order each cube is first met.
func byCube(all []lit, side int) [][]lit {
	var out [][]lit
	in := map[[3]int]int{}
	for _, l := range all {
		cube := [3]int{l.cell[0] / side, l.cell[1] / side, l.cell[2] / side}
		i, ok := in[cube]
		if !ok {
			i = len(out)
			in[cube] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], l)
	}
	return out
}

// joinNearest joins the two groups whose boxes have the nearest middles.
func joinNearest(groups [][]lit) [][]lit {
	mid := make([][3]int, len(groups)) // twice the middle, to stay whole
	for i, p := range groups {
		lo, hi := box(p)
		mid[i] = [3]int{lo[0] + hi[0], lo[1] + hi[1], lo[2] + hi[2]}
	}
	a, b, least := 0, 1, math.MaxInt
	for i := range mid {
		for j := i + 1; j < len(mid); j++ {
			d := 0
			for k := range mid[i] {
				d += (mid[i][k] - mid[j][k]) * (mid[i][k] - mid[j][k])
			}
			if d < least {
				a, b, least = i, j, d
			}
		}
	}
	groups[a] = append(groups[a], groups[b]...)
	return slices.Delete(groups, b, b+1)
}

// spot makes the spot of a group of lit cells: a stronger cell counts for
// more in its place and its colour.
func (g *grid) spot(p []lit) spot {
	var s spot
	var sum float64
	for _, l := range p {
		sum += l.strength
		for a, v := range [3]uint8{l.colour.R, l.colour.G, l.colour.B} {
			s.at[a] += (float64(l.cell[a]) + 0.5) * l.strength
			s.colour[a] += float64(v) * l.strength
		}
	}
	v := float64(g.voxel())
	for a, joint := range [3]float32{g.px, g.py, g.pz} {
		s.at[a] = (s.at[a]/sum - float64(joint)) * v
		s.colour[a] /= sum
	}
	s.strength = sum / float64(len(p))
	lo, hi := box(p)
	s.half = float64(max(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2])+1) * v / 2
	return s
}

// mirrorSpots gives the spots of a part's mirror.
func mirrorSpots(spots []spot) []spot {
	out := slices.Clone(spots)
	for i := range out {
		out[i].at[2] = -out[i].at[2]
	}
	return out
}

// boneSpot is a spot on the bone that carries it.
type boneSpot struct {
	bone int
	spot
}

// creatureHalos gathers the spots of a creature's parts, in the order of
// its bones, and keeps the brightest when there are too many.
func creatureHalos(bones int, parts map[int]*grid) []boneSpot {
	var out []boneSpot
	for bone := range bones {
		if g := parts[bone]; g != nil {
			for _, s := range g.spots {
				out = append(out, boneSpot{bone, s})
			}
		}
	}
	if len(out) > creatureSpots {
		slices.SortStableFunc(out, func(a, b boneSpot) int {
			switch l, r := a.strength*(a.half+haloSpill), b.strength*(b.half+haloSpill); {
			case l > r:
				return -1
			case l < r:
				return 1
			}
			return 0
		})
		out = out[:creatureSpots]
	}
	return out
}

// Halos adds the character's halos to out, each where its bone is now. A
// creature that grows, squashes or fades takes its halos with it. Only a
// creature has any.
func (f *Figure) Halos(out []hitglow.Halo) []hitglow.Halo {
	if _, halos := f.parts(); len(halos) == 0 || f.Fade >= 1 {
		return out
	}
	return f.halosAt(out, f.place())
}

func (f *Figure) halosAt(out []hitglow.Halo, placed []rig.Mat) []hitglow.Halo {
	all, up := f.size()
	size := all * math.Cbrt(up) // as round as it was, whatever the squash
	_, halos := f.parts()
	for _, s := range halos {
		h := hitglow.Halo{
			At:       placed[s.bone].Apply(s.at),
			Radius:   (s.half + haloSpill + haloBright*s.strength) * size,
			Ahead:    (s.half + haloClear) * size,
			Strength: haloShare * math.Sqrt(s.strength) * float64(1-f.Fade),
		}
		for a, v := range s.colour {
			h.Colour[a] = uint8(math.Round(v))
		}
		out = append(out, h)
	}
	return out
}
