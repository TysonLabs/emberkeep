package figure

import (
	"image/color"
	"math"

	"github.com/TysonLabs/emberkeep/internal/rig"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Covers draws a pair of first-person arms, and what they hold, on the
// processor: no window and no graphics card. It says how much of the view a
// weapon takes (docs/weapons.md, "The view through its keeper's eyes"), and
// makes sheets to look at.
type Covers struct {
	W, H int
	// Pix is the picture, row by row from the top; where Pix's alpha is 0
	// the world shows.
	Pix []color.NRGBA

	depth []float64
	faces map[*grid]*shell
}

// shell is a part's triangles as the graphics card would have them.
type shell struct {
	pos, nrm []float32
	col      []uint8
}

// NewCovers makes an empty picture.
func NewCovers(w, h int) *Covers {
	return &Covers{W: w, H: h, Pix: make([]color.NRGBA, w*h), depth: make([]float64, w*h), faces: map[*grid]*shell{}}
}

// coversNear is how near the eye the game's camera still draws, in blocks.
const coversNear = 0.01

// Draw draws the arms as FirstPerson.Draw does, on an empty picture, for a
// camera that sees fov degrees up and down.
func (c *Covers) Draw(f *FirstPerson, fov float64) {
	for i := range c.Pix {
		c.Pix[i], c.depth[i] = color.NRGBA{}, math.Inf(1)
	}
	placed := f.place()
	cam := f.Camera()
	focal := float64(c.H) / 2 / math.Tan(fov*math.Pi/360)
	if f.Model.sculpt != nil {
		for bone, g := range f.Model.sculpt.parts() {
			if g != nil && f.Drawn(bone) {
				c.part(g, placed[bone], cam, focal)
			}
		}
		for _, l := range f.Model.sculpt.over {
			if f.Drawn(l.bone) {
				c.part(l.g, placed[l.bone], cam, focal)
			}
		}
	}
	for slot, it := range [slotCount]*Item{MainHand: f.hanging(placed), OffHand: f.off(placed)} {
		if it == nil {
			continue
		}
		at := placed[Slot(slot).bone()].Then(it.at)
		if it.loose != nil {
			at = *it.loose
		}
		if it.shape != nil {
			c.part(it.shape, at, cam, focal)
		}
		for _, p := range it.placedPieces(at) { // a censer's chain and lantern
			c.part(p.g, p.at, cam, focal)
		}
		if it.bow != nil {
			var buf [bowPieces]bowPiece
			for _, p := range it.bow.pieces(&buf) {
				c.part(it.bow.grids[p.shape], at.Then(p.at), cam, focal)
			}
		}
	}
	if f.Worn != nil && !f.Build {
		for _, w := range f.Worn.Worn {
			if w.View != nil {
				c.part(w.of.grid(), cam.Then(*w.View), cam, focal)
			}
		}
	}
	if f.Prop != nil && !f.Build {
		c.part(f.Prop.of.grid(), f.Prop.at(placed), cam, focal)
	}
}

// Hidden says whether the arms hide a place of the view: x and y from -1 to
// 1, right and up.
func (c *Covers) Hidden(x, y float64) bool {
	px, py := int((x+1)/2*float64(c.W)), int((1-y)/2*float64(c.H))
	return px >= 0 && px < c.W && py >= 0 && py < c.H && c.Pix[py*c.W+px].A != 0
}

// Share gives how much of a part of the view the arms hide, 0 to 1. The part
// is from x0 to x1 and y0 to y1, each from -1 to 1, right and up.
func (c *Covers) Share(x0, x1, y0, y1 float64) float64 {
	n, hid := 0, 0
	for py := range c.H {
		y := 1 - 2*(float64(py)+0.5)/float64(c.H)
		if y < y0 || y > y1 {
			continue
		}
		for px := range c.W {
			if x := 2*(float64(px)+0.5)/float64(c.W) - 1; x < x0 || x > x1 {
				continue
			}
			n++
			if c.Pix[py*c.W+px].A != 0 {
				hid++
			}
		}
	}
	if n == 0 {
		return 0
	}
	return float64(hid) / float64(n)
}

func (c *Covers) part(g *grid, at, cam rig.Mat, focal float64) {
	s := c.faces[g]
	if s == nil {
		s = &shell{}
		s.pos, s.nrm, s.col = g.faces()
		c.faces[g] = s
	}
	at = backInto(cam).Then(at)
	o := at.Origin()
	for i := 0; i+8 < len(s.pos); i += 9 {
		n := at.Apply([3]float64{float64(s.nrm[i]), float64(s.nrm[i+1]), float64(s.nrm[i+2])})
		p := make([][3]float64, 0, 4)
		var v [3][3]float64
		for k := range v {
			v[k] = at.Apply([3]float64{float64(s.pos[i+3*k]), float64(s.pos[i+3*k+1]), float64(s.pos[i+3*k+2])})
		}
		// A face turned away is not drawn.
		if (n[0]-o[0])*v[0][0]+(n[1]-o[1])*v[0][1]+(n[2]-o[2])*v[0][2] >= 0 {
			continue
		}
		// What is nearer than the camera draws is cut off.
		for k := range v {
			a, b := v[k], v[(k+1)%3]
			if a[0] >= coversNear {
				p = append(p, a)
			}
			if (a[0] >= coversNear) != (b[0] >= coversNear) {
				t := (coversNear - a[0]) / (b[0] - a[0])
				p = append(p, [3]float64{coversNear, a[1] + t*(b[1]-a[1]), a[2] + t*(b[2]-a[2])})
			}
		}
		col := s.col[i/3*4 : i/3*4+4]
		light := 1.0
		if col[3] != 0 {
			up := (n[1] - o[1]) / math.Max(1e-9, math.Sqrt(sq3(n, o)))
			light = 0.8 + 0.2*up
		}
		out := color.NRGBA{uint8(float64(col[0]) * light), uint8(float64(col[1]) * light), uint8(float64(col[2]) * light), 255}
		for k := 1; k+1 < len(p); k++ {
			c.triangle(p[0], p[k], p[k+1], focal, out)
		}
	}
}

// backInto gives the way from the world into a camera's frame, which only
// turns and moves.
func backInto(cam rig.Mat) rig.Mat {
	turn := rig.Mat{cam[0], cam[3], cam[6], cam[1], cam[4], cam[7], cam[2], cam[5], cam[8], 0, 0, 0}
	return turn.Then(rig.Shift(-cam[9], -cam[10], -cam[11]))
}

func sq3(a, b [3]float64) (v float64) {
	for k := range a {
		v += (a[k] - b[k]) * (a[k] - b[k])
	}
	return v
}

func (c *Covers) triangle(p0, p1, p2 [3]float64, focal float64, col color.NRGBA) {
	var x, y, z [3]float64
	for i, p := range [3][3]float64{p0, p1, p2} {
		z[i] = p[0]
		x[i], y[i] = float64(c.W)/2+focal*p[2]/p[0], float64(c.H)/2-focal*p[1]/p[0]
	}
	area := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
	if area == 0 {
		return
	}
	x0, x1 := int(max(0, min(x[0], x[1], x[2]))), int(min(float64(c.W-1), max(x[0], x[1], x[2])))
	y0, y1 := int(max(0, min(y[0], y[1], y[2]))), int(min(float64(c.H-1), max(y[0], y[1], y[2])))
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			u := ((x[1]-fx)*(y[2]-fy) - (x[2]-fx)*(y[1]-fy)) / area
			v := ((x[2]-fx)*(y[0]-fy) - (x[0]-fx)*(y[2]-fy)) / area
			if u < 0 || v < 0 || u+v > 1 {
				continue
			}
			d := 1 / (u/z[0] + v/z[1] + (1-u-v)/z[2])
			if i := py*c.W + px; d < c.depth[i] {
				c.depth[i], c.Pix[i] = d, col
			}
		}
	}
}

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
