package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The meadow: what grows on open grass (docs/ground-water.md). Three
// lengths of grass lie over the land in drifts, flowers of one kind stand
// together, clover makes low mats, and here and there is a molehill or a
// ring of toadstools. Before a door and beside a path the grass is
// trodden short.

// meadowKind is what grows on one block of grass.
type meadowKind int

const (
	meadowNone meadowKind = iota
	meadowShort
	meadowTuft
	meadowLong
	meadowClover
	meadowFlowers
	meadowMolehill
	meadowToadstool
)

// meadowTallest is the tallest thing of a meadow, in voxels: under a
// block, so that no small creature and no mark on the ground is hidden.
const meadowTallest = 14

// meadowAt says what grows on the block of grass at (x, y, z). It is
// pure, and nothing grows where a prop of props.go stands.
func meadowAt(w *world.World, x, y, z int) meadowKind {
	if pick(world.Grass, x, z) != nil {
		return meadowNone
	}
	tread := coverTread(w, x, y, z)
	if tread == 0 {
		return meadowNone
	}
	r := chance(x, z, 41)
	if tread == 1 {
		if r < 0.5 {
			return meadowShort
		}
		return meadowNone
	}
	if meadowInRing(w, x, y, z) {
		return meadowToadstool
	}
	if meadowShaded(w, x, y, z) {
		// In the shade of a tree little grows: the wood's own floor is
		// the trees' (docs/ground-water.md).
		switch {
		case r < 0.10:
			return meadowTuft
		case r < 0.22:
			return meadowShort
		case r > 0.99:
			return meadowFlowers
		}
		return meadowNone
	}
	if r > 0.9988 {
		return meadowMolehill
	}
	long := coverNoise(x, z, 9, 42)*0.7 + coverNoise(x, z, 4, 43)*0.3
	bloom := coverNoise(x, z, 8, 44)
	switch {
	case long > 0.64:
		if r < 0.94 {
			return meadowLong
		}
		return meadowFlowers
	case bloom > 0.64 && r < 0.34:
		return meadowFlowers
	case coverNoise(x, z, 5, 45) > 0.74 && r < 0.75:
		return meadowClover
	case long > 0.42:
		switch {
		case r < 0.62:
			return meadowTuft
		case r > 0.985:
			return meadowFlowers
		}
	case r < 0.52:
		return meadowShort
	}
	return meadowNone
}

// meadowShaded reports whether a tree's leaves are over a block.
func meadowShaded(w *world.World, x, y, z int) bool {
	for up := w.Ceiling(x, z) - 1; up > y; up-- {
		if w.At(x, up, z) != world.Air {
			return true
		}
	}
	return false
}

// meadowInRing reports whether a column is one of a ring of toadstools:
// at most one ring a patch, and in few patches. A ring that would run
// over a step, a path or water is not there at all.
func meadowInRing(w *world.World, x, y, z int) bool {
	const wide = 3
	px, pz := floorDiv(x, propSpan), floorDiv(z, propSpan)
	if chance(px*propSpan, pz*propSpan, 46) > 0.22 {
		return false
	}
	mx := px*propSpan + 6 + int(chance(px*propSpan, pz*propSpan, 47)*(propSpan-12))
	mz := pz*propSpan + 6 + int(chance(px*propSpan, pz*propSpan, 48)*(propSpan-12))
	dx, dz := x-mx, z-mz
	if d := dx*dx + dz*dz; d < 6 || d > 11 {
		return false
	}
	for oz := -wide; oz <= wide; oz++ {
		for ox := -wide; ox <= wide; ox++ {
			if w.At(mx+ox, y, mz+oz) != world.Grass || w.At(mx+ox, y+1, mz+oz) != world.Air {
				return false
			}
		}
	}
	return true
}

var (
	meadowGreens = [4]rl.Color{rgb(78, 156, 58), rgb(62, 136, 50), rgb(100, 176, 66), rgb(88, 160, 54)}
	meadowLongs  = [4]rl.Color{rgb(96, 160, 58), rgb(116, 172, 66), rgb(78, 144, 54), rgb(134, 176, 76)}
	meadowSeed   = rgb(206, 190, 120)
	meadowLeaf   = rgb(46, 122, 58)
	meadowLeaf2  = rgb(70, 150, 74)
	meadowPuff   = rgb(236, 214, 226)
	meadowHeart  = rgb(250, 206, 70)
	meadowEarth  = rgb(112, 80, 52)
	meadowEarth2 = rgb(92, 64, 42)
	meadowCap    = rgb(204, 62, 48)
	meadowCap2   = rgb(176, 122, 74)
	meadowStalk  = rgb(238, 226, 202)
)

// meadowRoll is a stream of small numbers for one column: the same every
// time, whatever else is sculpted.
type meadowRoll struct{ h uint32 }

func newMeadowRoll(x, z int) meadowRoll {
	return meadowRoll{uint32(chance(x, z, 49)*0x1000000) | 1}
}

// n gives a number from 0 up to n, not included.
func (r *meadowRoll) n(n int) int {
	r.h ^= r.h << 13
	r.h ^= r.h >> 17
	r.h ^= r.h << 5
	return int(r.h>>4) % n
}

// coverMeadow sculpts the meadow of one column.
func coverMeadow(s *coverSculpt, x, z int) {
	y, b, ok := ground(s.w, x, z)
	if !ok || b != world.Grass {
		return
	}
	kind := meadowAt(s.w, x, y, z)
	mown := s.tended != nil && s.tended(x, z)
	if mown {
		kind = mow(kind)
	}
	if kind == meadowNone {
		return
	}
	r := newMeadowRoll(x, z)
	if !s.fine {
		// From there a short blade is less than a pixel. The drifts keep
		// their shape with fewer, wider blades.
		switch kind {
		case meadowShort, meadowClover:
			return
		case meadowTuft:
			if r.n(5) != 0 {
				return
			}
		case meadowLong:
			if r.n(3) == 0 {
				return
			}
		}
	}
	s.lit(x, y, z)
	m := meadowBrush{s, x, y + 1, z, &r}
	switch kind {
	case meadowShort:
		greens := &meadowGreens
		if mown {
			greens = &tendedGreens
		}
		m.blades(3+r.n(3), 1, 4, 0, greens)
	case meadowTuft:
		m.tuft()
	case meadowLong:
		m.blades(6+r.n(2), 4, 11, 3, &meadowLongs)
	case meadowClover:
		m.clover()
	case meadowFlowers:
		m.flowers()
	case meadowMolehill:
		m.box(3, 0, 4, 13, 2, 13, meadowEarth)
		m.box(5, 2, 5, 11, 4, 11, meadowEarth)
		m.box(7, 4, 6, 10, 5, 9, meadowEarth2)
		m.box(1, 0, 9, 3, 1, 12, meadowEarth2)
		m.box(12, 0, 2, 14, 1, 4, meadowEarth2)
	case meadowToadstool:
		m.toadstools()
	}
}

// meadowBrush sculpts on the top of one block.
type meadowBrush struct {
	s       *coverSculpt
	x, y, z int
	r       *meadowRoll
}

func (m meadowBrush) box(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	m.s.box(m.x, m.y, m.z, [3]int{x0, y0, z0}, [3]int{x1, y1, z1}, c, 1)
}

// blades stands n blades of grass, low to high voxels tall, over the
// block. One in seeds has a tip of seed (0: none). From afar four blades
// are one, twice as wide.
func (m meadowBrush) blades(n, low, high, seeds int, greens *[4]rl.Color) {
	wide := 1
	if !m.s.fine {
		n, wide = (n+1)/4, 2
	}
	// They grow in one or two clumps, not one by one.
	var clump [2][2]int
	for i := range clump {
		clump[i] = [2]int{2 + m.r.n(12), 2 + m.r.n(12)}
	}
	for i := 0; i < n; i++ {
		at := clump[i&1]
		x := min(max(at[0]+m.r.n(6)-3, 0), 16-wide)
		z := min(max(at[1]+m.r.n(6)-3, 0), 16-wide)
		tall := low + m.r.n(high-low+1)
		c := greens[m.r.n(4)]
		if seeds > 0 && m.r.n(seeds) == 0 {
			m.box(x, 0, z, x+wide, tall-2, z+wide, c)
			m.box(x, tall-2, z, x+wide, tall, z+wide, meadowSeed)
			continue
		}
		m.box(x, 0, z, x+wide, tall, z+wide, c)
	}
}

// tuft stands a few blades close together: the tallest in the middle,
// the others leaning out from it.
func (m meadowBrush) tuft() {
	if !m.s.fine {
		m.blades(3, 3, 5, 0, &meadowGreens)
		return
	}
	x, z := 4+m.r.n(8), 4+m.r.n(8)
	c := meadowGreens[m.r.n(4)]
	m.box(x, 0, z, x+1, 4+m.r.n(4), z+1, c)
	for i := 0; i < 3; i++ {
		dx, dz := m.r.n(7)-3, m.r.n(7)-3
		m.box(x+dx, 0, z+dz, x+dx+1, 1+m.r.n(4), z+dz+1, meadowGreens[m.r.n(4)])
	}
}

// clover lays leaves flat on the ground, with a puff of flower on some.
func (m meadowBrush) clover() {
	for i := 0; i < 3; i++ {
		x, z := m.r.n(12), m.r.n(12)
		c := meadowLeaf
		if i == 1 {
			c = meadowLeaf2
		}
		m.box(x, 0, z, x+3+m.r.n(3), 1+i%2, z+3+m.r.n(3), c)
	}
	if m.r.n(3) == 0 {
		x, z := 3+m.r.n(9), 3+m.r.n(9)
		m.box(x, 0, z, x+1, 3, z+1, meadowLeaf2)
		m.box(x-1, 3, z-1, x+1, 5, z+1, meadowPuff)
	}
}

// meadowFlower is one kind of flower.
type meadowFlower struct {
	petal, heart rl.Color
	low, high    int // the stem, in voxels
	shape        int // 0 a daisy's cross, 1 a cup, 2 a spike of bells
}

var meadowFlowerKinds = []meadowFlower{
	{rgb(248, 244, 236), meadowHeart, 3, 6, 0},        // daisies
	{rgb(252, 208, 60), rgb(240, 160, 40), 2, 5, 1},   // buttercups
	{rgb(92, 122, 232), rgb(52, 66, 168), 4, 7, 0},    // cornflowers
	{rgb(228, 62, 48), rgb(60, 36, 44), 5, 8, 1},      // poppies
	{rgb(240, 142, 184), rgb(252, 220, 120), 3, 6, 0}, // pinks
	{rgb(166, 104, 214), rgb(204, 156, 236), 5, 8, 2}, // foxgloves, lilac
	{rgb(250, 240, 214), rgb(238, 200, 120), 2, 4, 1}, // primroses
	{rgb(246, 156, 58), rgb(150, 74, 30), 4, 7, 0},    // marigolds
}

// meadowFlowerOf picks the kind that grows in a drift: one kind for each
// stretch of the land, and now and then a stray from the next.
func meadowFlowerOf(x, z int) meadowFlower {
	stray := int(chance(x, z, 50)*14) - 7
	kx, kz := floorDiv(x+stray+int(coverNoise(x, z, 7, 51)*8), 15), floorDiv(z-stray, 15)
	return meadowFlowerKinds[int(chance(kx, kz, 52)*float32(len(meadowFlowerKinds)))%len(meadowFlowerKinds)]
}

func (m meadowBrush) flowers() {
	f := meadowFlowerOf(m.x, m.z)
	n := 1 + m.r.n(3)
	for i := 0; i < n; i++ {
		x, z := 2+m.r.n(12), 2+m.r.n(12)
		t := f.low + m.r.n(f.high-f.low+1)
		if m.s.fine {
			m.box(x, 0, z, x+1, t, z+1, stem)
		}
		switch {
		case !m.s.fine:
			// From afar: a dab of colour over the grass.
			m.box(x-1, t-1, z-1, x+1, t+1, z+1, f.petal)
		case f.shape == 0:
			m.box(x-1, t, z, x+2, t+1, z+1, f.petal)
			m.box(x, t, z-1, x+1, t+1, z+2, f.petal)
			m.box(x, t+1, z, x+1, t+2, z+1, f.heart)
		case f.shape == 1:
			m.box(x-1, t, z-1, x+1, t+2, z+1, f.petal)
			m.box(x-1, t+2, z, x, t+3, z+1, f.heart)
		default:
			m.box(x-1, t-2, z-1, x+1, t+1, z+1, f.petal)
			m.box(x, t+1, z-1, x+1, t+4, z, f.heart)
		}
	}
	if m.s.fine {
		m.blades(2, 2, 5, 0, &meadowGreens)
	}
}

func (m meadowBrush) toadstools() {
	n := 1 + m.r.n(2)
	for i := 0; i < n; i++ {
		x, z := 3+m.r.n(8), 3+m.r.n(8)
		t := 2 + m.r.n(3)
		cap := meadowCap
		if m.r.n(4) == 0 {
			cap = meadowCap2
		}
		m.box(x, 0, z, x+2, t, z+2, meadowStalk)
		m.box(x-1, t, z-1, x+3, t+2, z+3, cap)
		m.box(x, t+2, z, x+2, t+3, z+2, cap)
		if m.s.fine && cap == meadowCap {
			m.box(x+2, t+2, z+2, x+3, t+3, z+3, meadowStalk) // its spots
			m.box(x-1, t+2, z, x, t+3, z+1, meadowStalk)
		}
	}
}
