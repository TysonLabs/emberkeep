package dragon

import (
	"math"
	"runtime"
	"sync"
)

// paint is a colour of a palette. 0 is air.
type paint uint8

type hue struct {
	c    [3]uint8
	glow float32
}

// grid is a box of voxels. Its voxel 0, 0, 0 has its low corner at lo.
type grid struct {
	per  float64
	lo   [3]int
	n    [3]int
	cell []paint
}

// carve fills a box from its low to its high corner, in blocks, with what of
// says at the middle of each voxel.
func carve(per float64, lo, hi V3, of func(V3) paint) *grid {
	g := &grid{per: per}
	for a := range 3 {
		g.lo[a] = int(math.Floor(lo[a] * per))
		g.n[a] = int(math.Ceil(hi[a]*per)) - g.lo[a]
	}
	g.cell = make([]paint, g.n[0]*g.n[1]*g.n[2])
	var wait sync.WaitGroup
	layer := make(chan int)
	for range runtime.GOMAXPROCS(0) {
		wait.Go(func() {
			for z := range layer {
				i := z * g.n[1] * g.n[0]
				for y := range g.n[1] {
					for x := range g.n[0] {
						g.cell[i] = of(g.middle(x, y, z))
						i++
					}
				}
			}
		})
	}
	for z := range g.n[2] {
		layer <- z
	}
	close(layer)
	wait.Wait()
	return g
}

func (g *grid) middle(x, y, z int) V3 {
	return V3{(float64(g.lo[0]+x) + 0.5) / g.per, (float64(g.lo[1]+y) + 0.5) / g.per, (float64(g.lo[2]+z) + 0.5) / g.per}
}

func (g *grid) at(v [3]int) paint {
	for a := range 3 {
		if v[a] < 0 || v[a] >= g.n[a] {
			return 0
		}
	}
	return g.cell[(v[2]*g.n[1]+v[1])*g.n[0]+v[0]]
}

// faces makes the outside of a grid. Faces of one colour and one shade join
// into larger ones. Only voxels that want says yes to have faces, but every
// voxel hides what is behind it; a nil want takes them all.
func (g *grid) faces(colours []hue, want func(paint) bool) (out []Quad) {
	type face struct {
		c     paint
		shade [4]uint8
	}
	for a := range 3 {
		u, v := (a+1)%3, (a+2)%3
		nu, nv := g.n[u], g.n[v]
		mask := make([]face, nu*nv)
		for _, dir := range [2]int{1, -1} {
			for s := range g.n[a] {
				any := false
				for j := range nv {
					for i := range nu {
						m := &mask[j*nu+i]
						*m = face{}
						var at [3]int
						at[a], at[u], at[v] = s, i, j
						c := g.at(at)
						if c == 0 || want != nil && !want(c) {
							continue
						}
						at[a] += dir
						if g.at(at) != 0 {
							continue
						}
						any = true
						m.c = c
						for n, k := range [4][2]int{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
							b, d, e := at, at, at
							b[u] += k[0]
							d[v] += k[1]
							e[u] += k[0]
							e[v] += k[1]
							fb, fd := g.at(b) != 0, g.at(d) != 0
							open := uint8(3)
							if fb {
								open--
							}
							if fd {
								open--
							}
							if g.at(e) != 0 || fb && fd {
								open--
							}
							m.shade[n] = open
						}
					}
				}
				if !any {
					continue
				}
				for j := range nv {
					for i := range nu {
						m := mask[j*nu+i]
						if m.c == 0 {
							continue
						}
						w, h := 1, 1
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
							clear(mask[(j+y)*nu+i : (j+y)*nu+i+w])
						}
						q := Quad{Colour: colours[m.c].c, Glow: colours[m.c].glow}
						q.Normal[a] = float32(dir)
						for n, k := range [4][2]int{{0, 0}, {w, 0}, {w, h}, {0, h}} {
							var p [3]int
							p[a], p[u], p[v] = s+max(dir, 0), i+k[0], j+k[1]
							to := n
							if dir < 0 {
								to = 3 - n
							}
							for x := range 3 {
								q.At[to][x] = float32(float64(p[x]+g.lo[x]) / g.per)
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

// oval is about how far a place is from an ellipsoid's skin, below 0 inside.
func oval(p, mid, r V3) float64 {
	q := sub(p, mid)
	a := length(V3{q[0] / r[0], q[1] / r[1], q[2] / r[2]})
	b := length(V3{q[0] / (r[0] * r[0]), q[1] / (r[1] * r[1]), q[2] / (r[2] * r[2])})
	if b < 1e-9 {
		return -min(r[0], r[1], r[2])
	}
	return a * (a - 1) / b
}

// limb is how far a place is from a rod with round ends whose radius goes
// from ra to rb, and how far along it the place is, 0 to 1.
func limb(p, a, b V3, ra, rb float64) (d, t float64) {
	ab, ap := sub(b, a), sub(p, a)
	t = clamp(dot(ap, ab)/dot(ab, ab), 0, 1)
	return length(sub(ap, mul(ab, t))) - lerp(ra, rb, t), t
}

// melt joins two shapes softly: k is how wide the soft place is.
func melt(a, b, k float64) float64 {
	h := max(k-math.Abs(a-b), 0) / k
	return min(a, b) - h*h*k/4
}

// scatter is an even number from 0 to 1 for a place on a lattice.
func scatter(x, y, z int) float64 {
	h := uint32(x)*0x8da6b343 ^ uint32(y)*0xd8163841 ^ uint32(z)*0xcb1ab31f
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return float64(h&0xffff) / 0xffff
}

// speck says whether a place is in a round speckle: about one in a cube of
// size, and much of the cubes have one of up to r of the cube.
func speck(p V3, size, much, r float64) bool {
	c := [3]int{int(math.Floor(p[0] / size)), int(math.Floor(p[1] / size)), int(math.Floor(p[2] / size))}
	if scatter(c[0], c[1], c[2]) > much {
		return false
	}
	var d float64
	for a := range 3 {
		mid := 0.35 + 0.3*scatter(c[0]+17*(a+1), c[1], c[2])
		e := p[a]/size - float64(c[a]) - mid
		d += e * e
	}
	k := r * (0.6 + 0.4*scatter(c[0], c[1]+31, c[2]))
	return d < k*k
}
