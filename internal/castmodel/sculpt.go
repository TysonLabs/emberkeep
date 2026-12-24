package castmodel

import (
	"math"
	"slices"
	"strings"
)

// Part is the voxels of one bone that show together.
type Part struct {
	Bone int
	Show string // "" always, a face, or an extra
	// Quads are the faces, in blocks from the bone's joint.
	Quads []Quad
}

// Quad is one flat face of one colour. Its corners go round it so that it
// is seen from outside.
type Quad struct {
	At     [4][3]float32
	Normal [3]float32
	Colour [3]uint8
	Glow   float32 // 0 to 1: light of its own
	// Shade is each corner's crease, 1 open to 0 deep.
	Shade [4]float32
}

type cell struct{ x, y, z int }

// Sculpt makes the figure's parts, in the order of its bones.
func (f *Figure) Sculpt() []Part {
	type key struct {
		bone int
		show string
	}
	grids := map[key]map[cell]string{}
	var order []key
	for _, p := range f.Shapes {
		for side := range 2 {
			if side == 1 && !p.Mirror {
				break
			}
			q := p
			if side == 1 {
				q.At[0], q.At[3] = -p.At[3], -p.At[0]
				q.Lean[0] = -p.Lean[0]
				if b, ok := strings.CutSuffix(p.Bone, "_l"); ok {
					q.Bone = b + "_r"
				}
			}
			k := key{f.Bones.index[q.Bone], q.Show}
			g := grids[k]
			if g == nil {
				g = map[cell]string{}
				grids[k] = g
				order = append(order, k)
			}
			q.fill(g)
		}
	}
	slices.SortStableFunc(order, func(a, b key) int { return a.bone - b.bone })
	var out []Part
	for _, k := range order {
		if p := (Part{Bone: k.bone, Show: k.show, Quads: f.faces(grids[k], f.Bones.Bones[k.bone].At)}); len(p.Quads) > 0 {
			out = append(out, p)
		}
	}
	return out
}

// fill paints the voxels whose middle is in the shape.
func (p *Shape) fill(g map[cell]string) {
	taper := p.Taper
	if taper == 0 {
		taper = 1
	}
	grow := max(taper, 1)
	var lo, hi [3]int
	for a := range 3 {
		mid, half, off := (p.At[a]+p.At[a+3])/2, (p.At[a+3]-p.At[a])/2, 0.0
		if a != 1 {
			half *= grow
			off = p.Lean[a/2]
		}
		lo[a], hi[a] = int(math.Floor(mid-half+min(off, 0))), int(math.Ceil(mid+half+max(off, 0)))
	}
	for y := lo[1]; y < hi[1]; y++ {
		up := (float64(y) + 0.5 - p.At[1]) / (p.At[4] - p.At[1])
		if up < 0 || up > 1 {
			continue
		}
		wide := 1 + (taper-1)*up
		if wide <= 0 {
			continue
		}
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				var d [3]float64 // from the middle, 1 at the shape's side
				d[0] = (float64(x) + 0.5 - (p.At[0]+p.At[3])/2 - p.Lean[0]*up) / ((p.At[3] - p.At[0]) / 2 * wide)
				d[1] = 2*up - 1
				d[2] = (float64(z) + 0.5 - (p.At[2]+p.At[5])/2 - p.Lean[1]*up) / ((p.At[5] - p.At[2]) / 2 * wide)
				in := false
				switch p.Kind {
				case "box":
					in = math.Abs(d[0]) <= 1 && math.Abs(d[2]) <= 1
				case "ball":
					in = d[0]*d[0]+d[1]*d[1]+d[2]*d[2] <= 1
				case "pebble":
					in = pow4(d[0])+pow4(d[1])+pow4(d[2]) <= 1
				case "pillar":
					in = pow4(d[0])+pow4(d[2]) <= 1
				case "tube_x":
					in = d[1]*d[1]+d[2]*d[2] <= 1 && math.Abs(d[0]) <= 1
				case "tube_y":
					in = d[0]*d[0]+d[2]*d[2] <= 1
				case "tube_z":
					in = d[0]*d[0]+d[1]*d[1] <= 1 && math.Abs(d[2]) <= 1
				}
				if !in {
					continue
				}
				if c := (cell{x, y, z}); p.Colour == none {
					delete(g, c)
				} else {
					g[c] = p.Colour
				}
			}
		}
	}
}

// faces makes the outside of a grid, with faces of one colour and one
// shade joined into larger ones.
func (f *Figure) faces(g map[cell]string, joint [3]float64) (out []Quad) {
	if len(g) == 0 {
		return nil
	}
	lo, hi := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}, [3]int{math.MinInt, math.MinInt, math.MinInt}
	for c := range g {
		for a, v := range [3]int{c.x, c.y, c.z} {
			lo[a], hi[a] = min(lo[a], v), max(hi[a], v+1)
		}
	}
	full := func(v [3]int) bool { _, ok := g[cell{v[0], v[1], v[2]}]; return ok }
	type face struct {
		colour string
		shade  [4]uint8
	}
	for a := range 3 {
		u, v := (a+1)%3, (a+2)%3
		nu, nv := hi[u]-lo[u], hi[v]-lo[v]
		mask := make([]face, nu*nv)
		for _, dir := range [2]int{1, -1} {
			for s := lo[a]; s < hi[a]; s++ {
				for j := range nv {
					for i := range nu {
						m := &mask[j*nu+i]
						*m = face{}
						var at [3]int
						at[a], at[u], at[v] = s, lo[u]+i, lo[v]+j
						c, ok := g[cell{at[0], at[1], at[2]}]
						if !ok {
							continue
						}
						at[a] += dir
						if full(at) {
							continue
						}
						m.colour = c
						for n, k := range [4][2]int{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
							var b, d, e = at, at, at
							b[u] += k[0]
							d[v] += k[1]
							e[u] += k[0]
							e[v] += k[1]
							shut := 0
							fb, fd := full(b), full(d)
							if fb {
								shut++
							}
							if fd {
								shut++
							}
							if full(e) || fb && fd {
								shut++
							}
							m.shade[n] = uint8(3 - shut)
						}
					}
				}
				for j := range nv {
					for i := 0; i < nu; i++ {
						m := mask[j*nu+i]
						if m.colour == "" {
							continue
						}
						w, h := 1, 1
						// A crease runs on along a row of like faces.
						if m.shade[0] == m.shade[1] && m.shade[3] == m.shade[2] {
							for i+w < nu && mask[j*nu+i+w] == m {
								w++
							}
						}
						if m.shade[0] == m.shade[3] && m.shade[1] == m.shade[2] {
						grow:
							for j+h < nv {
								for k := range w {
									if mask[(j+h)*nu+i+k] != m {
										break grow
									}
								}
								h++
							}
						}
						for y := range h {
							for x := range w {
								mask[(j+y)*nu+i+x] = face{}
							}
						}
						q := Quad{Colour: RGB(f.Palette[m.colour]), Glow: float32(f.Glow[m.colour])}
						q.Normal[a] = float32(dir)
						for n, k := range [4][2]int{{0, 0}, {w, 0}, {w, h}, {0, h}} {
							var p [3]int
							p[a], p[u], p[v] = s+max(dir, 0), lo[u]+i+k[0], lo[v]+j+k[1]
							to := n
							if dir < 0 {
								to = 3 - n
							}
							for x := range 3 {
								q.At[to][x] = float32((float64(p[x]) - joint[x]) / f.PerBlock)
							}
							q.Shade[to] = float32(m.shade[n]) / 3
						}
						out = append(out, q)
					}
				}
			}
		}
	}
	return out
}

func pow4(v float64) float64 { return v * v * v * v }
