package detail

import "github.com/TysonLabs/emberkeep/internal/world"

// Cubes is the number of small cubes along each side of a block: 8, so a
// cube is 6.25 cm. It is world.Parts: a dressed block and a parted block
// share one grid.
const Cubes = world.Parts

// Voxels is the number of 3 cm voxels along each side of a block: 16.
// Pieces are modelled in voxels, and a Quad is measured in them.
const Voxels = 2 * Cubes

// Grid is the small cubes of one dressed block, each of one material or
// Empty. The zero Grid is empty. (x, y, z) are 0 to Cubes-1, x east, y up,
// z south, as the world's blocks.
type Grid struct {
	m [Cubes * Cubes * Cubes]Material
}

func gridIndex(x, y, z int) int { return (y*Cubes+z)*Cubes + x }

func inGrid(x, y, z int) bool {
	return x >= 0 && x < Cubes && y >= 0 && y < Cubes && z >= 0 && z < Cubes
}

// At gives the cube at (x, y, z): Empty outside the block.
func (g *Grid) At(x, y, z int) Material {
	if !inGrid(x, y, z) {
		return Empty
	}
	return g.m[gridIndex(x, y, z)]
}

// Set puts material m at (x, y, z). Outside the block it does nothing, so
// a recipe may draw a shape that runs over the edge.
func (g *Grid) Set(x, y, z int, m Material) {
	if inGrid(x, y, z) {
		g.m[gridIndex(x, y, z)] = m
	}
}

// Fill makes the whole block of m.
func (g *Grid) Fill(m Material) {
	for i := range g.m {
		g.m[i] = m
	}
}

// Box puts m in every cube from lo up to hi, hi not included, cut to the
// block.
func (g *Grid) Box(lo, hi [3]int, m Material) {
	for y := max(lo[1], 0); y < min(hi[1], Cubes); y++ {
		for z := max(lo[2], 0); z < min(hi[2], Cubes); z++ {
			for x := max(lo[0], 0); x < min(hi[0], Cubes); x++ {
				g.m[gridIndex(x, y, z)] = m
			}
		}
	}
}

// Count is how many cubes are not Empty.
func (g *Grid) Count() int {
	n := 0
	for _, m := range g.m {
		if m != Empty {
			n++
		}
	}
	return n
}

// Sealed reports whether the layer of cubes on one side of the block is
// full: nothing behind that side can be seen through it. side is an index
// into Sides.
func (g *Grid) Sealed(side int) bool {
	s := &Sides[side]
	var c [3]int
	for v := 0; v < Cubes; v++ {
		for u := 0; u < Cubes; u++ {
			c[s.Axis] = 0
			if s.Normal[s.Axis] > 0 {
				c[s.Axis] = Cubes - 1
			}
			c[s.RightAxis], c[s.UpAxis] = u, v
			if g.m[gridIndex(c[0], c[1], c[2])] == Empty {
				return false
			}
		}
	}
	return true
}

// coarse gives the grid at half its fineness, for Level Coarse (12 cm):
// each group of 2 x 2 x 2 cubes is all of the material most of its cubes
// have (the lowest number wins a tie), or Empty when fewer than half are
// filled.
func (g *Grid) coarse() Grid {
	var out Grid
	for y := 0; y < Cubes; y += 2 {
		for z := 0; z < Cubes; z += 2 {
			for x := 0; x < Cubes; x += 2 {
				var seen [8]Material
				var count [8]int
				kinds, filled := 0, 0
				for i := 0; i < 8; i++ {
					m := g.m[gridIndex(x+i&1, y+i>>1&1, z+i>>2&1)]
					if m == Empty {
						continue
					}
					filled++
					k := 0
					for k < kinds && seen[k] != m {
						k++
					}
					if k == kinds {
						seen[k] = m
						kinds++
					}
					count[k]++
				}
				if filled < 4 {
					continue
				}
				best := 0
				for k := 1; k < kinds; k++ {
					if count[k] > count[best] || count[k] == count[best] && seen[k] < seen[best] {
						best = k
					}
				}
				out.Box([3]int{x, y, z}, [3]int{x + 2, y + 2, z + 2}, seen[best])
			}
		}
	}
	return out
}
