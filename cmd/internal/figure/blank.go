package figure

import rl "github.com/gen2brain/raylib-go/raylib"

// Blank gives the side, in voxels, of the largest square of one pale glow on
// a face of the weapon. Nothing shades a glow, so a large one is a white
// patch with no drawing in it.
func (it *Item) Blank() int { return it.shape.blank() }

// Blank is Item.Blank for a thing that is worn.
func (w *WornItem) Blank() int { return w.of.grid().blank() }

func (g *grid) blank() int {
	const pale = 150 // the least of red, green and blue in a pale colour
	size := [3]int{g.nx, g.ny, g.nz}
	most := 0
	for axis := range 3 {
		u, v := (axis+1)%3, (axis+2)%3
		for _, side := range []int{-1, 1} {
			for layer := range size[axis] {
				// shows gives the pale glow that shows at a place of the layer.
				shows := func(i, j int) (c rl.Color) {
					var at [3]int
					at[axis], at[u], at[v] = layer, i, j
					if !g.in(at[0], at[1], at[2]) {
						return c
					}
					own := g.cells[(at[1]*g.nz+at[2])*g.nx+at[0]]
					at[axis] += side
					if own.A == alphaGlow && min(own.R, own.G, own.B) >= pale && !g.filled(at[0], at[1], at[2]) {
						c = own
					}
					return c
				}
				// Each place has the side of the square that ends there.
				ends := map[[2]int]int{}
				for i := range size[u] {
					for j := range size[v] {
						c := shows(i, j)
						if c.A == 0 {
							continue
						}
						n := 1
						if c == shows(i-1, j) && c == shows(i, j-1) && c == shows(i-1, j-1) {
							n += min(ends[[2]int{i - 1, j}], ends[[2]int{i, j - 1}], ends[[2]int{i - 1, j - 1}])
						}
						ends[[2]int{i, j}] = n
						most = max(most, n)
					}
				}
			}
		}
	}
	return most
}
