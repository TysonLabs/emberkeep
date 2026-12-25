package smallmap

import (
	"image/color"
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	// WholePer is how many blocks one pixel of the whole map is across.
	WholePer = 2
	// WholeSide is the width and height of the whole map's picture, in
	// pixels: the world is square.
	WholeSide = world.WorldSizeX / WholePer

	tile     = world.ChunkSize / WholePer // a chunk column's side in the picture
	mistStep = 4                          // pixels between two places the mist is worked out at
)

// MistInk is the colour of land the mist hides, and of where there is none.
var MistInk = color.RGBA{107, 115, 138, 255}

// Whole is the picture of the whole world for the map screen (M): north
// up, coloured by each column's top block, trees and builds too, with mist
// over the land nobody has. It is made a chunk column at a time, by Step,
// and one whose blocks change is made again. The zero value is ready.
type Whole struct {
	order []int // the chunk columns still to make, the next one last
	wait  []bool
	begun bool

	// Pixels is the picture, WholeSide by WholeSide, row by row from the
	// north-west. What is not made yet is clear.
	Pixels []color.RGBA
}

// Begun says whether Begin was called since the last Reset.
func (m *Whole) Begun() bool { return m.begun }

// Reset forgets the picture: call it when the world or its land is another.
func (m *Whole) Reset() { *m = Whole{} }

// Begin starts the picture, with the land nearest the column (x, z) first.
func (m *Whole) Begin(x, z float64) {
	const n = world.WorldChunksX * world.WorldChunksZ
	*m = Whole{order: make([]int, n), wait: make([]bool, n), begun: true, Pixels: make([]color.RGBA, WholeSide*WholeSide)}
	for i := range m.order {
		m.order[i], m.wait[i] = i, true
	}
	far := func(i int) float64 {
		cx, cz := i%world.WorldChunksX, i/world.WorldChunksX
		return math.Hypot((float64(cx)+0.5)*world.ChunkSize-x, (float64(cz)+0.5)*world.ChunkSize-z)
	}
	sort.Slice(m.order, func(a, b int) bool { return far(m.order[a]) > far(m.order[b]) })
}

// Forget has the chunks given made again, by chunk coordinates, because
// their blocks changed. It does nothing before Begin.
func (m *Whole) Forget(chunks [][3]int) {
	if !m.begun {
		return
	}
	for _, c := range chunks {
		// The column south of it has its shade from this one's edge.
		for _, cz := range [2]int{c[2], c[2] + 1} {
			if c[0] < 0 || c[0] >= world.WorldChunksX || cz < 0 || cz >= world.WorldChunksZ {
				continue
			}
			if i := cz*world.WorldChunksX + c[0]; !m.wait[i] {
				m.wait[i], m.order = true, append(m.order, i)
			}
		}
	}
}

// Step makes the next chunk column of the picture, and reports whether
// there was one to make. mist gives how much mist hides a place, from 0 to
// 1; nil is none.
func (m *Whole) Step(w *world.World, mist func(x, z float64) float64) bool {
	if len(m.order) == 0 {
		return false
	}
	i := m.order[len(m.order)-1]
	m.order, m.wait[i] = m.order[:len(m.order)-1], false
	m.make(w, i%world.WorldChunksX, i/world.WorldChunksX, mist)
	return true
}

func (m *Whole) make(w *world.World, cx, cz int, mist func(x, z float64) float64) {
	const size = world.ChunkSize
	c := read(w, cx, cz, func(b world.BlockID) bool { return b == world.Air })
	// The mist changes slowly: it is worked out at a few places, and
	// between them it is blended.
	const n = tile/mistStep + 1
	var fog [n][n]float64
	if mist != nil {
		for j := range fog {
			for i := range fog[j] {
				fog[j][i] = mist(float64(cx*size+i*mistStep*WholePer), float64(cz*size+j*mistStep*WholePer))
			}
		}
	}
	for j := range tile {
		for i := range tile {
			var r, g, b, land float64
			for dz := range WholePer {
				for dx := range WholePer {
					x, z := i*WholePer+dx, j*WholePer+dz
					at := z*size + x
					north := 0
					if z > 0 {
						north = int(c.high[at-size])
					} else if cz > 0 {
						north = height(w, cx*size+x, cz*size-1)
					}
					p := Colour(c.top[at], int(c.high[at]), north)
					if p.A == 0 {
						continue
					}
					r, g, b, land = r+float64(p.R), g+float64(p.G), b+float64(p.B), land+1
				}
			}
			out := MistInk
			if land > 0 {
				u, v := float64(i)/mistStep, float64(j)/mistStep
				iu, iv := int(u), int(v)
				fu, fv := u-float64(iu), v-float64(iv)
				f := (fog[iv][iu]*(1-fu)+fog[iv][iu+1]*fu)*(1-fv) + (fog[iv+1][iu]*(1-fu)+fog[iv+1][iu+1]*fu)*fv
				f = max(0, min(1, f))
				blend := func(sum float64, ink uint8) uint8 {
					return uint8(math.Round(sum/land*(1-f) + float64(ink)*f))
				}
				out = color.RGBA{blend(r, MistInk.R), blend(g, MistInk.G), blend(b, MistInk.B), 255}
			}
			m.Pixels[(cz*tile+j)*WholeSide+cx*tile+i] = out
		}
	}
}

// height gives the height of the top face of the column (x, z), trees too,
// or 0 where there is nothing.
func height(w *world.World, x, z int) int {
	for y := w.Ceiling(x, z) - 1; y >= 0; y-- {
		if w.At(x, y, z) != world.Air {
			return y + 1
		}
	}
	return 0
}

// Window gives the part of the world a map shows at a zoom, 1 for all of
// it, as its middle and half its side in blocks: round (x, z), but never
// past the world's edge.
func Window(x, z, zoom float64) (cx, cz, half float64) {
	const all = float64(world.WorldSizeX)
	half = all / 2 / max(1, zoom)
	in := func(v float64) float64 { return max(half, min(all-half, v)) }
	return in(x), in(z), half
}
