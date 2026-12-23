package main

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/dragon"
)

type v3 = dragon.V3

func sub(a, b v3) v3         { return v3{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func dot(a, b v3) float64    { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func mul(a v3, k float64) v3 { return v3{a[0] * k, a[1] * k, a[2] * k} }
func cross(a, b v3) v3 {
	return v3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func unit(a v3) v3 { return mul(a, 1/math.Max(math.Sqrt(dot(a, a)), 1e-9)) }

// face is one flat face in the world.
type face struct {
	at     [4]v3
	normal v3
	c      v3
	glow   float64
	shade  [4]float64
}

// picture is a round warm room with the dragon in it: a soft light from
// above with shadows, and the fire's own light.
type picture struct {
	w, h  int
	look  look
	faces []face
	fires []v3
}

// over is how many samples a side of a pixel has.
const over = 2

func newPicture(w, h int, l look) *picture { return &picture{w: w * over, h: h * over, look: l} }

func (p *picture) body(parts []dragon.Part, pose dragon.Pose, at v3) {
	for _, part := range parts {
		if !pose.Shows(part.Show) {
			continue
		}
		b := pose.Bones[part.Bone]
		for _, q := range part.Quads {
			f := face{glow: float64(q.Glow) * pose.Glow}
			for i := range 4 {
				c := b.To(v3{float64(q.At[i][0]), float64(q.At[i][1]), float64(q.At[i][2])})
				f.at[i] = v3{c[0] + at[0], c[1] + at[1], c[2] + at[2]}
				f.shade[i] = float64(q.Shade[i])
			}
			f.normal = unit(cross(sub(f.at[1], f.at[0]), sub(f.at[3], f.at[0])))
			for i := range 3 {
				f.c[i] = float64(q.Colour[i]) / 255
			}
			p.faces = append(p.faces, f)
		}
	}
}

func (p *picture) box(lo, hi, c v3, glow float64) {
	for a := range 3 {
		u, v := (a+1)%3, (a+2)%3
		for _, dir := range [2]int{0, 1} {
			f := face{c: c, glow: glow, shade: [4]float64{1, 1, 1, 1}}
			for i, k := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
				if dir == 0 {
					k = [2]int{k[1], k[0]}
				}
				ends := [2]v3{lo, hi}
				f.at[i][a], f.at[i][u], f.at[i][v] = ends[dir][a], ends[k[0]][u], ends[k[1]][v]
			}
			f.normal[a] = float64(2*dir - 1)
			p.faces = append(p.faces, f)
		}
	}
}

// fire stands in for the Heartfire: the scene has its own.
func (p *picture) fire(at v3) {
	p.fires = append(p.fires, v3{at[0], at[1] + 4, at[2]})
	for i := range 90 {
		a := float64(i) * 2.399
		k := float64(i) / 90
		r := 2.3 * (1 - k*k) * math.Sqrt(math.Mod(float64(i)*0.618, 1))
		s := 0.75 * (1 - 0.6*k)
		m := v3{at[0] + r*math.Cos(a), at[1] + 0.5 + 6.2*k, at[2] + r*math.Sin(a)}
		c := v3{1, 0.86 + 0.1*(1-r/2.3), 0.48 + 0.4*(1-r/2.3)}
		p.box(v3{m[0] - s, m[1] - s, m[2] - s}, v3{m[0] + s, m[1] + s, m[2] + s}, c, 1)
	}
}

// keeper is a plain figure 2.95 blocks high, for the size.
func (p *picture) keeper(at v3) {
	b := func(x0, y0, z0, x1, y1, z1 float64, c v3) {
		p.box(v3{at[0] + x0, at[1] + y0, at[2] + z0}, v3{at[0] + x1, at[1] + y1, at[2] + z1}, c, 0)
	}
	b(-0.45, 0, -0.2, -0.05, 1.1, 0.2, v3{0.35, 0.27, 0.24})
	b(0.05, 0, -0.2, 0.45, 1.1, 0.2, v3{0.35, 0.27, 0.24})
	b(-0.5, 1.1, -0.28, 0.5, 2.1, 0.28, v3{0.30, 0.45, 0.62})
	b(-0.8, 1.15, -0.2, -0.5, 2.1, 0.2, v3{0.30, 0.45, 0.62})
	b(0.5, 1.15, -0.2, 0.8, 2.1, 0.2, v3{0.30, 0.45, 0.62})
	b(-0.42, 2.12, -0.4, 0.42, 2.95, 0.4, v3{0.86, 0.66, 0.52})
	b(-0.46, 2.65, -0.45, 0.46, 3.0, 0.45, v3{0.32, 0.2, 0.14})
}

// camera puts places on a picture: x and y in samples, and 1/distance.
type camera struct {
	eye, x, y, z v3
	k, cx, cy    float64
	flat         bool // a far light: no perspective
}

func (c *camera) see(p v3) (x, y, near float64, ok bool) {
	d := sub(p, c.eye)
	z := dot(d, c.z)
	if c.flat {
		return c.cx + dot(d, c.x)*c.k, c.cy - dot(d, c.y)*c.k, 1000 - z, true
	}
	if z < 0.3 {
		return 0, 0, 0, false
	}
	return c.cx + dot(d, c.x)/z*c.k, c.cy - dot(d, c.y)/z*c.k, 1 / z, true
}

func aim(eye, at v3) camera {
	z := unit(sub(at, eye))
	x := unit(cross(z, v3{0, 1, 0}))
	return camera{eye: eye, x: x, y: cross(x, z), z: z}
}

// raster draws every face to a depth buffer, and says which is nearest.
func (p *picture) raster(c *camera, w, h int, hide bool) (depth []float64, which []int32) {
	depth, which = make([]float64, w*h), make([]int32, w*h)
	var wait sync.WaitGroup
	bands := runtime.GOMAXPROCS(0)
	for b := range bands {
		wait.Go(func() {
			top, end := h*b/bands, h*(b+1)/bands
			for n := range p.faces {
				f := &p.faces[n]
				if hide && dot(f.normal, sub(f.at[0], c.eye)) >= 0 {
					continue
				}
				var x, y, z [4]float64
				ok := true
				for i := range 4 {
					var in bool
					x[i], y[i], z[i], in = c.see(f.at[i])
					ok = ok && in
				}
				if !ok {
					continue
				}
				for _, t := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
					i, j, k := t[0], t[1], t[2]
					area := (x[j]-x[i])*(y[k]-y[i]) - (y[j]-y[i])*(x[k]-x[i])
					if math.Abs(area) < 1e-9 {
						continue
					}
					y0, y1 := max(top, int(min(y[i], y[j], y[k]))), min(end-1, int(max(y[i], y[j], y[k])))
					x0, x1 := max(0, int(min(x[i], x[j], x[k]))), min(w-1, int(max(x[i], x[j], x[k])))
					for py := y0; py <= y1; py++ {
						for px := x0; px <= x1; px++ {
							a, b := float64(px)+0.5, float64(py)+0.5
							w0 := ((x[j]-a)*(y[k]-b) - (y[j]-b)*(x[k]-a)) / area
							w1 := ((x[k]-a)*(y[i]-b) - (y[k]-b)*(x[i]-a)) / area
							w2 := 1 - w0 - w1
							if w0 < -1e-9 || w1 < -1e-9 || w2 < -1e-9 {
								continue
							}
							if d := w0*z[i] + w1*z[j] + w2*z[k]; d > depth[py*w+px] {
								depth[py*w+px], which[py*w+px] = d, int32(n+1)
							}
						}
					}
				}
			}
		})
	}
	wait.Wait()
	return depth, which
}

func (p *picture) finish(img *image.RGBA, x0, y0 int) {
	c := aim(p.look.eye, p.look.mid)
	c.cx, c.cy = float64(p.w)/2, float64(p.h)/2
	c.k = c.cy / math.Tan(p.look.lens*math.Pi/360)
	depth, which := p.raster(&c, p.w, p.h, true)

	toLight := unit(v3{-0.5, 1, 0.9})
	const map_ = 1400
	sun := aim(mul(toLight, 100), v3{})
	sun.flat, sun.k, sun.cx, sun.cy = true, map_/76.0, map_/2, map_/2
	dark, _ := p.raster(&sun, map_, map_, false)
	lit := func(at v3) float64 {
		x, y, d, _ := sun.see(at)
		sum := 0.0
		for i := -2; i <= 2; i++ {
			for j := -2; j <= 2; j++ {
				a, b := int(x)+i*2, int(y)+j*2
				if a < 0 || b < 0 || a >= map_ || b >= map_ || dark[b*map_+a] <= d+0.35 {
					sum++
				}
			}
		}
		return sum / 25
	}
	light := func(at, n v3, crease float64) v3 {
		key := math.Max(dot(n, toLight), 0) * lit(at)
		up := 0.5 + 0.5*n[1]
		soft := 0.55 + 0.45*crease
		out := v3{(0.50 + 0.14*up) * soft, (0.47 + 0.14*up) * soft, (0.46 + 0.13*up) * soft}
		for i, k := range (v3{0.56, 0.53, 0.46}) {
			out[i] += k * key
		}
		for _, f := range p.fires {
			d := sub(f, at)
			l := math.Sqrt(dot(d, d))
			k := math.Max(dot(n, d)/l, 0) * 1.25 / (1 + l*l/90) * soft
			out[0] += k
			out[1] += k * 0.80
			out[2] += k * 0.48
		}
		return out
	}
	sum := make([]v3, p.w*p.h)
	var wait sync.WaitGroup
	bands := runtime.GOMAXPROCS(0)
	for b := range bands {
		wait.Go(func() {
			for y := p.h * b / bands; y < p.h*(b+1)/bands; y++ {
				for x := range p.w {
					sx, sy := (float64(x)+0.5-c.cx)/c.k, (c.cy-float64(y)-0.5)/c.k
					ray := v3{c.z[0] + c.x[0]*sx + c.y[0]*sy, c.z[1] + c.x[1]*sx + c.y[1]*sy, c.z[2] + c.x[2]*sx + c.y[2]*sy}
					far := math.Inf(1)
					if d := depth[y*p.w+x]; d > 0 {
						far = 1 / d
					}
					col := v3{0.17, 0.15, 0.20}
					if t := -c.eye[1] / ray[1]; t > 0 && t < far && t < 400 {
						at := v3{c.eye[0] + ray[0]*t, 0, c.eye[2] + ray[2]*t}
						l := light(at, v3{0, 1, 0}, 1)
						r := math.Hypot(at[0], at[2])
						k := math.Exp(-math.Max(r-34, 0) / 26)
						stone := 0.40 + 0.035*float64((int(math.Floor(at[0]/2))+int(math.Floor(at[2]/2)))&1)
						for i, s := range (v3{1, 0.93, 0.86}) {
							col[i] = col[i]*(1-k) + stone*s*l[i]*k
						}
					} else if n := which[y*p.w+x]; n > 0 {
						f := &p.faces[n-1]
						at := v3{c.eye[0] + ray[0]*far, c.eye[1] + ray[1]*far, c.eye[2] + ray[2]*far}
						// Where on the face: its corners' creases go over it.
						u, v := sub(f.at[1], f.at[0]), sub(f.at[3], f.at[0])
						d := sub(at, f.at[0])
						a, b := min(max(dot(d, u)/dot(u, u), 0), 1), min(max(dot(d, v)/dot(v, v), 0), 1)
						crease := (f.shade[0]*(1-a)+f.shade[1]*a)*(1-b) + (f.shade[3]*(1-a)+f.shade[2]*a)*b
						l := light(at, f.normal, crease)
						g := math.Min(f.glow, 1)
						for i := range 3 {
							col[i] = f.c[i] * (l[i]*(1-g) + 1.12*math.Max(f.glow, g))
						}
					}
					sum[y*p.w+x] = col
				}
			}
		})
	}
	wait.Wait()
	for y := range p.h / over {
		for x := range p.w / over {
			var s v3
			for j := range over {
				for i := range over {
					q := sum[(y*over+j)*p.w+x*over+i]
					for a := range 3 {
						s[a] += min(q[a], 1) / (over * over)
					}
				}
			}
			img.SetRGBA(x0+x, y0+y, color.RGBA{uint8(255 * s[0]), uint8(255 * s[1]), uint8(255 * s[2]), 255})
		}
	}
}
