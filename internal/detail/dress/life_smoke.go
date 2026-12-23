package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// lifeStack is one chimney of the Keep's plan: its lowest column, two
// blocks square, and the heights its top is looked for between.
type lifeStack struct {
	house        string
	x, z, lo, hi int
	scale        float32
}

func lifeStacks(s *detail.Site) (out []lifeStack) {
	for _, h := range s.Plan.Yard.Houses {
		if !h.Chimney {
			continue
		}
		x, z := h.Stack()
		k := lifeStack{house: h.Name, x: s.X + x, z: s.Z + z, lo: s.Y + h.Base + h.Walls, hi: s.Y + h.Base + h.Walls + 40, scale: 1}
		if h.Stone {
			k.scale = 1.6
		}
		out = append(out, k)
	}
	return out
}

// lifeHours is a stretch of the day a fire burns this strong.
type lifeHours struct{ from, to, puff float64 }

// lifeFires says when each house's fire burns. The baker's is the first,
// before dawn; the chandler's never goes out; the lamplighter gets up at
// noon.
var lifeFires = map[string][]lifeHours{
	"the baker's house":       {{3.5, 10, 1}, {10, 19, 0.45}},
	"the smith's house":       {{7, 18, 1}},
	"the chandler's house":    {{18, 23, 1}, {23, 18, 0.45}},
	"the herbalist's house":   {{8, 11, 1}, {11, 16, 0.45}, {16, 20, 1}},
	"the healer's house":      {{8, 11, 1}, {11, 16, 0.45}, {16, 20, 1}},
	"the mason's house":       {{6, 8, 1}, {17, 21, 1}},
	"the tanner's house":      {{6, 8, 1}, {17, 21, 1}},
	"the lamplighter's house": {{12, 14, 1}, {14, 18, 0.45}},
}

// lifeWardFires is the ward buildings' day.
var lifeWardFires = []lifeHours{{6, 9, 1}, {9, 17, 0.45}, {17, 22, 1}}

var lifeSmokeTints = map[string][3]float32{
	"the smith's house":     {0.8, 0.8, 0.8},
	"the chandler's house":  {1, 0.95, 0.84}, // honey
	"the herbalist's house": {0.92, 1, 0.92}, // herbs
	"the healer's house":    {0.92, 1, 0.92},
}

// lifeEase is how long, in hours, a fire takes to catch or to die down.
const lifeEase = 0.3

// lifeSince gives how many hours after from it is, 0 to 24.
func lifeSince(hour, from float64) float64 { return math.Mod(math.Mod(hour-from, 24)+24, 24) }

// LifePuffAt gives how strongly a house's chimney smokes at an hour.
func LifePuffAt(house string, hour float64) float64 {
	fires, ok := lifeFires[house]
	if !ok {
		fires = lifeWardFires
	}
	at := func(h float64) float64 {
		for _, f := range fires {
			if lifeSince(h, f.from) < lifeSince(f.to, f.from) {
				return f.puff
			}
		}
		return 0
	}
	// The mean over the ease just gone: no jump at any hour.
	const n = 12
	sum := 0.0
	for i := range n {
		sum += at(hour - lifeEase*(float64(i)+0.5)/n)
	}
	return sum / n
}

// Smokes gives the Keep's chimneys that smoke at an hour. Each chimney's
// top is looked for in the world, so one that was taken down is quiet.
func (l *Life) Smokes(w *world.World, hour float64) (out []LifePuffs) {
	for i, s := range l.stacks {
		puff := LifePuffAt(s.house, hour)
		if puff <= 0 {
			continue
		}
		y := s.hi
		for y >= s.lo && w.At(s.x, y, s.z) != world.KeepStone {
			y--
		}
		if y < s.lo {
			continue
		}
		tint, ok := lifeSmokeTints[s.house]
		if !ok {
			tint = [3]float32{1, 1, 1}
		}
		out = append(out, LifePuffs{At: [3]float32{float32(s.x + 1), float32(y) + 1.4, float32(s.z + 1)}, Scale: s.scale, Puff: float32(puff), Tint: tint, Phase: float32(i) * 2.7})
	}
	return out
}

// LifeSmokeBuf is the one mesh of a column of smoke: twenty-four puffs
// of four boxes, drawn once for each chimney.
func LifeSmokeBuf() *LifeBuf {
	b := &LifeBuf{}
	greys := [3][3]uint8{{226, 220, 210}, {208, 202, 194}, {190, 186, 182}}
	const puffs = 24
	about := [3]float32{}
	for i := range puffs {
		for j := range 4 {
			h := 0.44 - 0.07*float32(j)
			o := [3]float32{(lifeHash(i, j, 0, 91) - 0.5) * 0.8, (lifeHash(i, j, 0, 92) - 0.5) * 0.55, (lifeHash(i, j, 0, 93) - 0.5) * 0.8}
			k := lifeInk{rgb: greys[(i+j)%3], top: [3]uint8{255, 255, 255}, kind: LifeSmoke, phase: float32(i)/puffs + 0.02*lifeHash(i, 0, 0, 94), about: &about}
			b.box([3]float32{o[0] - h, o[1] - h*0.8, o[2] - h}, [3]float32{o[0] + h, o[1] + h*0.8, o[2] + h}, &k)
		}
	}
	return b
}
