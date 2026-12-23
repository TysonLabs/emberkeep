package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// fires finds the chunk's torches, embers and lanterns: a flame on each
// that burns in the open, a halo, moths, and smoke over a hearth of logs
// and at the top of a flue.
func (m *lifeMaker) fires(chunk [3]int) {
	c := m.w.Chunk(chunk[0], chunk[1], chunk[2])
	if c == nil || c.Glowing() == 0 {
		return
	}
	const n = world.ChunkSize
	for y := chunk[1] * n; y < (chunk[1]+1)*n; y++ {
		for z := chunk[2] * n; z < (chunk[2]+1)*n; z++ {
			for x := chunk[0] * n; x < (chunk[0]+1)*n; x++ {
				b := m.w.At(x, y, z)
				if b != world.Torch && b != world.Embers && b != world.Lantern || m.w.PartAt(x, y, z) != nil {
					continue
				}
				m.fire(x, y, z, b)
			}
		}
	}
}

func (m *lifeMaker) fire(x, y, z int, b world.BlockID) {
	open := m.w.At(x, y+1, z) == world.Air
	mid := [3]float32{float32(x) + 0.5, float32(y), float32(z) + 0.5}
	up := func(d float32) [3]float32 { return [3]float32{mid[0], mid[1] + d, mid[2]} }
	switch b {
	case world.Lantern:
		m.out.Glows = append(m.out.Glows, LifeGlow{At: up(0.4), Size: 3.4})
		if m.rich() && lifeHash(x, y, z, 71) < 0.6 {
			m.moths(x, y, z)
		}
	case world.Torch:
		if !open {
			m.flame(up(0.70), 5, 0.4, 0.15, x, y, z)
			return
		}
		m.flame(up(0.80), 9, 0.8, 0.2, x, y, z)
		m.out.Glows = append(m.out.Glows, LifeGlow{At: up(0.95), Size: 3.4})
		if top, ok := LifeFlue(m.w, x, y, z); ok {
			m.smoke([3]float32{mid[0], float32(top) + 0.1, mid[2]}, 0.7, 0.8, x, y, z)
		}
	case world.Embers:
		if !open {
			return
		}
		m.flame(up(1.05), 16, 1.9, 0.45, x, y, z)
		m.out.Glows = append(m.out.Glows, LifeGlow{At: up(1.6), Size: 5})
		logs := true
		for _, side := range walls {
			d := detail.Sides[side].Normal
			logs = logs && m.w.At(x+d[0], y, z+d[2]) == world.Log
		}
		if logs {
			m.smoke(up(2.4), 0.45, 0.6, x, y, z)
		}
	}
}

func (m *lifeMaker) smoke(at [3]float32, scale, puff float32, x, y, z int) {
	m.out.Smokes = append(m.out.Smokes, LifePuffs{At: at, Scale: scale, Puff: puff, Tint: [3]float32{1, 1, 1}, Phase: 9 * lifeHash(x, y, z, 72)})
}

// flame adds n boxes that are born at the foot, rise, redden and shrink.
// One in six is a spark: small, and it goes twice as high.
func (m *lifeMaker) flame(foot [3]float32, n int, size, spread float32, x, y, z int) {
	if m.quality < detail.Medium {
		n = (n + 1) / 2
	}
	first := lifeHash(x, y, z, 73)
	for i := range n {
		at := foot
		at[0] += (lifeHash(x, y*32+i, z, 74) - 0.5) * spread
		at[2] += (lifeHash(x, y*32+i, z, 75) - 0.5) * spread
		k := lifeInk{rgb: [3]uint8{255, 255, 255}, kind: LifeFire, phase: first + float32(i)/float32(n), amount: size, glow: 1, about: &at}
		if i%6 == 5 {
			k.glow = 2 // a spark
		}
		const h = 0.01 // the shader sizes it: only the signs count
		m.out.box([3]float32{at[0] - h, at[1] - h, at[2] - h}, [3]float32{at[0] + h, at[1] + h, at[2] + h}, &k)
	}
}

// moths adds two moths about a lantern.
func (m *lifeMaker) moths(x, y, z int) {
	for i := range 2 {
		at := [3]float32{float32(x) + 0.5, float32(y) + 0.5, float32(z) + 0.5}
		k := lifeInk{rgb: [3]uint8{246, 226, 176}, kind: LifeMoth, phase: lifeHash(x, y+i*64, z, 76), glow: 1, about: &at}
		m.speck(at, 0.5*lifeVoxel, 0.35*lifeVoxel, 0.9*lifeVoxel, &k)
	}
}

func (m *lifeMaker) speck(at [3]float32, x, y, z float32, k *lifeInk) {
	m.out.box([3]float32{at[0] - x, at[1] - y, at[2] - z}, [3]float32{at[0] + x, at[1] + y, at[2] + z}, k)
}

// LifeFlueLong is how far over a torch the top of a flue may be, and
// lifeFlueLeast how many blocks of it must be walled in all round.
const (
	LifeFlueLong  = 24
	lifeFlueLeast = 3
)

// LifeFlue looks up from a torch at (x, y, z): if it stands at the foot of
// a flue, air walled in on four sides for three blocks at least and then
// open to the sky, it gives the height of the top. So a chimney somebody
// built smokes when there is fire in it. Nothing in the game says so.
func LifeFlue(w *world.World, x, y, z int) (top int, ok bool) {
	walled := func(y int) bool {
		for _, side := range walls {
			d := detail.Sides[side].Normal
			if !w.Covers(x+d[0], y, z+d[2]) {
				return false
			}
		}
		return true
	}
	// The hearth's mouth: up to three blocks open at a side.
	from := y + 1
	for from < y+4 && !walled(from) {
		if w.At(x, from, z) != world.Air {
			return 0, false
		}
		from++
	}
	at := from
	for at < y+LifeFlueLong && w.At(x, at, z) == world.Air && walled(at) {
		at++
	}
	if at-from < lifeFlueLeast || w.At(x, at, z) != world.Air {
		return 0, false
	}
	for y := at; y < w.Ceiling(x, z); y++ {
		if w.At(x, y, z) != world.Air {
			return 0, false // a roof, or a tree
		}
	}
	return at, true
}

// Fireflies: how many columns of a chunk are tried, and the most kept.
const (
	lifeFlyTries = 60
	lifeFlyMost  = 22
)

// fireflies puts a few over the grass, more under trees: on every land,
// and gone from where somebody builds.
func (m *lifeMaker) fireflies(chunk [3]int, grows func(x, z int) bool) {
	const n = world.ChunkSize
	kept := 0
	for i := 0; i < lifeFlyTries && kept < lifeFlyMost; i++ {
		x := chunk[0]*n + int(lifeHash(chunk[0], i, chunk[2], 81)*n)
		z := chunk[2]*n + int(lifeHash(chunk[0], i, chunk[2], 82)*n)
		if grows != nil && !grows(x, z) {
			continue
		}
		y, leaves := m.w.Ceiling(x, z)-1, false
		for ; y >= chunk[1]*n; y-- {
			b := m.w.At(x, y, z)
			if b == world.Leaves {
				leaves = true
			} else if b != world.Air {
				break
			}
		}
		if y < chunk[1]*n || y >= (chunk[1]+1)*n || !m.whole(x, y, z, world.Grass) {
			continue
		}
		if !leaves && lifeHash(x, y, z, 83) > 0.45 {
			continue
		}
		// It wanders a block each way: that much must be free air.
		free := true
		for d := 0; d < 27 && free; d++ {
			free = m.w.At(x+d%3-1, y+1+d/9, z+d/3%3-1) == world.Air
		}
		if !free {
			continue
		}
		kept++
		at := [3]float32{float32(x) + 0.5, float32(y) + 1.7 + 0.8*lifeHash(x, y, z, 84), float32(z) + 0.5}
		k := lifeInk{rgb: [3]uint8{244, 255, 140}, kind: LifeFirefly, phase: lifeHash(x, y, z, 85), glow: 1, about: &at}
		m.speck(at, 1.1*lifeVoxel, 1.1*lifeVoxel, 1.1*lifeVoxel, &k)
	}
}
