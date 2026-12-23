package dress

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// lifeLine is one washing line, in the Keep's plan: its ends, what hangs
// from the first end to the last, and how it is held.
type lifeLine struct {
	name           string
	x0, z0, x1, z1 float32
	y              float32 // the ground it hangs over, over the plan's base
	high, sag      float32
	posts          int  // 0: from wall to wall
	knots          bool // tied corner to corner, no pegs
	bare           bool // one post is not finished
	small          bool // the mice's
	hung           string
}

// The lines, and the story each one tells: the healer has lost a sock,
// the potter's child helps, the roper has one handkerchief for every dye
// and ties knots, the beekeeper dresses as a bee, the carpenter mends
// with wood, and the mice have the healer's sock.
var lifeLines = []lifeLine{
	{name: "healer", x0: -102, z0: 103.5, x1: -92, z1: 103.5, high: 4.4, sag: 0.7, posts: 2,
		hung: "sheet quilt nightshirt sock_cream sock_cream sock_madder sock_cream sock_cream towel"},
	{name: "potter", x0: 91, z0: 103.5, x1: 101, z1: 103.5, high: 4.4, sag: 0.7, posts: 2,
		hung: "apron towel apron apron_tiny sheet"},
	{name: "roper", x0: 117.5, z0: 23, x1: 117.5, z1: 35, high: 4.4, sag: 0.9, posts: 3, knots: true,
		hung: "hankie_madder hankie_chalk hankie_weld hankie_moss hankie_chalk hankie_teal hankie_woad hankie_chalk hankie_plum hankie_madder hankie_chalk hankie_weld"},
	{name: "beekeeper", x0: -122, z0: 40.5, x1: -112, z1: 40.5, high: 4.4, sag: 0.7, posts: 2,
		hung: "jersey stocking stocking veil sheet jersey"},
	{name: "carpenter", x0: -121, z0: 66.5, x1: -111, z1: 66.5, high: 4.4, sag: 0.7, posts: 2, bare: true,
		hung: "overalls nightshirt towel overalls"},
	{name: "alley", x0: 65, z0: 180.5, x1: 69, z1: 180.5, y: 9.5, high: 1.6, sag: 0.3,
		hung: "petticoat hat_cook"},
	{name: "mice", x0: -43.4, z0: 155.5, x1: -41.9, z1: 155.5, high: 0.62, sag: 0.06, posts: 2, small: true,
		hung: "mouse_shirt mouse_trousers mouse_sock"},
}

func lifeWashing(s *detail.Site) (out []lifeThing) {
	for _, l := range lifeLines {
		x, y, z := float32(s.X), float32(s.Y)+l.y, float32(s.Z)
		l.x0, l.x1, l.z0, l.z1, l.y = l.x0+x, l.x1+x, l.z0+z, l.z1+z, y
		at := [3]int{int(math.Floor(float64(l.x0+l.x1) / 2)), int(math.Floor(float64(y))), int(math.Floor(float64(l.z0+l.z1) / 2))}
		out = append(out, lifeThing{name: "line." + l.name, at: at, draw: func(m *lifeMaker) { m.line(&l) }})
	}
	return out
}

func lifeColour(name string, rgb [3]uint8) detail.Material {
	return detail.Define(detail.MaterialDef{Name: "life." + name, RGB: rgb})
}

var (
	lifeRope = lifeColour("rope", [3]uint8{194, 164, 106})
)

// free reports whether the line's way is free: air from the ground to the
// line, and for its posts the ground under them.
func (m *lifeMaker) free(l *lifeLine) bool {
	steps := int(max(l.x1-l.x0, l.z1-l.z0)*2) + 1
	for i := range steps + 1 {
		u := float32(i) / float32(steps)
		if l.posts == 0 {
			u = 0.08 + 0.84*u // the ends are in the walls
		}
		x, z := int(l.x0+(l.x1-l.x0)*u), int(l.z0+(l.z1-l.z0)*u)
		y := int(math.Floor(float64(l.y)))
		for k := range int(l.high) + 1 {
			if m.w.At(x, y+k, z) != world.Air {
				return false
			}
		}
		if l.posts > 0 && !m.w.Covers(x, y-1, z) {
			return false
		}
	}
	return true
}

func (m *lifeMaker) line(l *lifeLine) {
	if !m.free(l) {
		return
	}
	long := max(l.x1-l.x0, l.z1-l.z0)
	alongZ := l.z1-l.z0 > l.x1-l.x0
	kind := LifeClothX
	if alongZ {
		kind = LifeClothZ
	}
	// at gives a point u along the line, d blocks across it.
	at := func(u, y, d float32) [3]float32 {
		if alongZ {
			return [3]float32{l.x0 + d, y, l.z0 + u*long}
		}
		return [3]float32{l.x0 + u*long, y, l.z0 + d}
	}
	ground := func(x, z float32) ([3]uint8, uint8) {
		gx, gz := int(x), int(z)
		gy := int(math.Floor(float64(l.y))) - 1
		for gy > 0 && m.w.At(gx, gy, gz) == world.Air {
			gy--
		}
		top, _ := m.light(gx, gy, gz)
		_, lamp := m.light(gx, int(l.y+l.high)-1, gz)
		return top, lamp
	}
	bar := func(c, h [3]float32, rgb [3]uint8) {
		top, lamp := ground(c[0], c[2])
		k := lifeInk{rgb: rgb, top: top, lamp: lamp}
		m.out.box([3]float32{c[0] - h[0], c[1] - h[1], c[2] - h[2]}, [3]float32{c[0] + h[0], c[1] + h[1], c[2] + h[2]}, &k)
	}
	const v = lifeVoxel
	sag := func(u float32) float32 { // in whole voxels
		return float32(math.Round(float64((l.high-l.sag*4*u*(1-u))/v))) * v
	}
	timber, plank := detail.Timber.Def().RGB, detail.Plank.Def().RGB
	thick := float32(1.5 * v)
	if l.small {
		thick = v / 2
	}
	for i := range l.posts {
		u := float32(i) / float32(l.posts-1)
		p := at(u, l.y+l.high/2+v, 0)
		if l.bare && i == l.posts-1 {
			low := at(u, l.y+l.high/3, 0)
			bar(low, [3]float32{thick, l.high / 3, thick}, timber)
			low[1] = l.y + l.high*5/6 + v
			bar(low, [3]float32{thick, l.high/6 + v, thick}, plank)
			tool := at(u, l.y, 0.9)
			m.piece("life_plane", tool[0]-0.6, l.y, tool[2], 1)
		} else {
			bar(p, [3]float32{thick, l.high/2 + v, thick}, timber)
		}
		if !l.small {
			arm := [3]float32{thick, thick, 10 * v}
			if alongZ {
				arm[0], arm[2] = arm[2], arm[0]
			}
			bar(at(u, l.y+l.high+v, 0), arm, timber)
		}
	}
	// The rope, in runs of one height.
	rope := lifeRope.Def().RGB
	n := int(long / v)
	for i := 0; i < n; {
		h := sag((float32(i) + 0.5) / float32(n))
		j := i + 1
		for j < n && sag((float32(j)+0.5)/float32(n)) == h {
			j++
		}
		half := [3]float32{float32(j-i) / 2 * v, v / 2, v / 2}
		if l.small {
			half[1], half[2] = v/4, v/4
		}
		if alongZ {
			half[0], half[2] = half[2], half[0]
		}
		bar(at(float32(i+j)/2/float32(n), l.y+h, 0), half, rope)
		i = j
	}
	// What hangs, with the same gap between.
	names := strings.Fields(l.hung)
	wide := float32(0)
	for _, name := range names {
		if p := m.lib.Piece("life_wash_" + name); p != nil {
			wide += float32(p.Size[0]) * v
		}
	}
	gap := (long - wide) / float32(len(names)+1)
	from := gap
	for i, name := range names {
		p := m.lib.Piece("life_wash_" + name)
		if p == nil {
			continue
		}
		w := float32(p.Size[0]) * v
		u := (from + w/2) / long
		from += w + gap
		top := sag(u) - v/2
		c := at(u, l.y+top, 0)
		day, lamp := ground(c[0], c[2])
		phase := lifeHash(int(c[0]), i, int(c[2]), 95)
		stiff := float32(1)
		if l.small {
			stiff = 0.25
		}
		m.out.cloth(p, c, kind, phase, stiff, day, lamp)
		if l.knots {
			for _, e := range [2]float32{-w/2 + v/2, w/2 - v/2} {
				bar(at(u+e/long, l.y+sag(u+e/long)+v/2, 0), [3]float32{v, v, v}, p.At(0, p.Size[1]-1, 0).Def().RGB)
			}
		} else if !l.small {
			for _, e := range [2]float32{-w/2 + 2*v, w/2 - 2*v} {
				peg := [3]float32{v / 2, 1.5 * v, v}
				if alongZ {
					peg[0], peg[2] = peg[2], peg[0]
				}
				bar(at(u+e/long, l.y+sag(u+e/long), 0), peg, plank)
			}
		}
	}
}

// cloth hangs a piece one voxel thick with the middle of its top edge at
// c: each run of one colour of each row is a box that sways by how far
// down it is, so the top stays on the line.
func (b *LifeBuf) cloth(p *detail.Piece, c [3]float32, kind int, phase, stiff float32, top [3]uint8, lamp uint8) {
	const v = lifeVoxel
	for r := range p.Size[1] {
		y := p.Size[1] - 1 - r
		for i := 0; i < p.Size[0]; {
			mat := p.At(i, y, 0)
			j := i + 1
			for j < p.Size[0] && p.At(j, y, 0) == mat {
				j++
			}
			if mat != detail.Empty {
				k := lifeInk{rgb: mat.Def().RGB, top: top, lamp: lamp, kind: kind, phase: phase, amount: stiff * float32(r) / 24}
				k.west, k.east = p.At(i-1, y, 0) != detail.Empty, p.At(j, y, 0) != detail.Empty
				half := float32(p.Size[0]) / 2
				lo := [3]float32{c[0] + (float32(i)-half)*v, c[1] - float32(r+1)*v, c[2] - v/2}
				hi := [3]float32{c[0] + (float32(j)-half)*v, c[1] - float32(r)*v, c[2] + v/2}
				if kind == LifeClothZ {
					k.west, k.east = false, false
					lo[0], hi[0] = c[0]-v/2, c[0]+v/2
					lo[2], hi[2] = c[2]+(float32(i)-half)*v, c[2]+(float32(j)-half)*v
				}
				b.box(lo, hi, &k)
			}
			i = j
		}
	}
}
