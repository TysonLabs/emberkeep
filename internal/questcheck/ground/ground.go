// Package ground is where a keeper can walk, for the quest checker (#465,
// internal/questcheck). It is a package of its own because it makes a land
// and a server, which the playground may not reach (internal/boundary):
// cmd/questtool and the tests walk, and the playground's -validate does not.
package ground

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Ground is where a keeper can walk: the Keep with every hidden room open,
// from the way in at the Hearthyard, and the training grounds. The Keep
// stands at the same heights in every land of the Old layout, so one tells of
// all. A place in a quest's file is on the plan of the Keep, also for a Home
// world: where it is there is in worldgen.Land.KeepPlace, and the server's
// tests and the quest robots check that.
type Ground struct {
	keep, grounds *walk
	origin        [3]int // the world's block of a keep place 0, 0, 0
	secrets       worldgen.KeepSecrets
	plot          float64 // from a hearth to the nearest edge of its land
}

// New makes a land of the Old layout and walks all of its Keep. It takes a second or
// two.
func New() (*Ground, error) {
	s, err := server.New(server.Config{Seed: 1, Capacity: 1, OldLayout: true})
	if err != nil {
		return nil, err
	}
	s.OpenEverySecret()
	land := s.Land()
	x, z, ok := land.KeepLanding()
	if !ok {
		return nil, fmt.Errorf("ground: the Keep has no way in")
	}
	g := &Ground{secrets: land.KeepSecrets()}
	gx, gz := land.Grid().Centre(hexgrid.Hex{})
	g.plot = -land.Grid().Outside(hexgrid.Hex{}, gx, gz)
	ox, oy, oz := land.KeepOrigin()
	g.origin = [3]int{ox, oy, oz}
	_, hy, _, _ := land.KeepHearth()
	g.keep = newWalk(s.World(), [3]int{ox, 0, oz}, keep.MustShipped().Reach()+landRound)
	g.keep.from(int(math.Floor(x)), hy+2, int(math.Floor(z)))
	at := server.GroundsStart
	g.grounds = newWalk(s.Grounds(), [3]int{int(at[0]), 0, int(at[2])}, 64)
	g.grounds.from(int(at[0]), int(at[1]), int(at[2]))
	return g, nil
}

// floorFinds is how far down the server looks for the floor of a thing on the
// Causeway or a road, in blocks (quest_place.go).
const floorFinds = 12

// landRound is how much of the land round the Keep the walk has, in blocks.
const landRound = 16

// walk is every cell a keeper's feet can be in, from a start: they walk and
// jump up two blocks, fall any way down, and swim.
type walk struct {
	w      *world.World
	lo     [3]int // the lowest corner of the box looked at
	side   int
	been   []uint64
	places int // how many cells were reached
}

func newWalk(w *world.World, mid [3]int, reach int) *walk {
	k := &walk{w: w, lo: [3]int{mid[0] - reach, 0, mid[2] - reach}, side: 2 * reach}
	k.been = make([]uint64, (k.side*k.side*world.WorldSizeY+63)/64)
	return k
}

func (k *walk) at(x, y, z int) (int, bool) {
	x, z = x-k.lo[0], z-k.lo[2]
	if x < 0 || z < 0 || y < 0 || x >= k.side || z >= k.side || y >= world.WorldSizeY {
		return 0, false
	}
	return (y*k.side+z)*k.side + x, true
}

func (k *walk) reached(x, y, z int) bool {
	i, ok := k.at(x, y, z)
	return ok && k.been[i/64]&(1<<(i%64)) != 0
}

// tall is how many cells high a keeper is.
const tall = 3

// free says whether a keeper's body fits with its feet in the cell.
func (k *walk) free(x, y, z int) bool {
	for h := range tall {
		if k.w.At(x, y+h, z).Solid() {
			return false
		}
	}
	return true
}

// up is the most blocks a jump clears, from one block to the next.
const up = 2

// from walks everywhere from a cell, or from the floor under it.
func (k *walk) from(x, y, z int) {
	for !k.free(x, y, z) && y < world.WorldSizeY {
		y++
	}
	type cell [3]int
	var todo []cell
	// land puts the keeper down from a free cell, to stand or to swim.
	land := func(x, y, z int) {
		for y > 0 && !k.w.At(x, y-1, z).Solid() && !k.w.At(x, y, z).Liquid() {
			y--
		}
		if i, ok := k.at(x, y, z); ok && y > 0 && k.been[i/64]&(1<<(i%64)) == 0 {
			k.been[i/64] |= 1 << (i % 64)
			k.places++
			todo = append(todo, cell{x, y, z})
		}
	}
	land(x, y, z)
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		swims := k.w.At(c[0], c[1], c[2]).Liquid()
		if swims {
			if k.free(c[0], c[1]+1, c[2]) && k.w.At(c[0], c[1]+1, c[2]).Liquid() {
				land(c[0], c[1]+1, c[2])
			}
			if k.free(c[0], c[1]-1, c[2]) {
				land(c[0], c[1]-1, c[2])
			}
		}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, nz := c[0]+d[0], c[2]+d[1]
			if _, ok := k.at(nx, c[1], nz); !ok {
				continue
			}
			for rise := 0; rise <= up; rise++ {
				if rise > 0 && !k.free(c[0], c[1]+rise, c[2]) {
					break // no headroom to jump
				}
				if k.free(nx, c[1]+rise, nz) {
					land(nx, c[1]+rise, nz)
					break
				}
			}
		}
	}
}

// near says whether the keeper can stand within far of a point.
func (k *walk) near(p [3]float64, far float64) bool {
	n := int(math.Ceil(far))
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
	for dy := -n; dy <= n; dy++ {
		for dz := -n; dz <= n; dz++ {
			for dx := -n; dx <= n; dx++ {
				if k.reached(x+dx, y+dy, z+dz) &&
					math.Hypot(math.Hypot(float64(x+dx)+0.5-p[0], float64(z+dz)+0.5-p[2]), float64(y+dy)-p[1]) <= far {
					return true
				}
			}
		}
	}
	return false
}

// hangs gives how far under a point the first floor or water is.
func (k *walk) hangs(p [3]float64) float64 {
	x, y, z := int(math.Floor(p[0])), int(math.Floor(p[1])), int(math.Floor(p[2]))
	for y > 0 && !k.w.At(x, y-1, z).Solid() && !k.w.At(x, y-1, z).Liquid() {
		y--
	}
	return p[1] - float64(y)
}

// Point gives a keep place's point in the world.
func (g *Ground) Point(at [3]float64) [3]float64 {
	return [3]float64{float64(g.origin[0]) + at[0], float64(g.origin[1]) + at[1], float64(g.origin[2]) + at[2]}
}

// Look says what is wrong with a place for a keeper on foot, "" for
// nothing, and whether that is only advice.
func (g *Ground) Look(p quest.Place) (wrong string, advice bool) {
	k, at := g.keep, [3]float64{}
	switch p.In {
	case quest.InKeep:
		if p.ID != "" {
			r, ok := g.secrets.Room(p.ID)
			if !ok {
				return fmt.Sprintf("the Keep has no hidden room %q", p.ID), false
			}
			for x := r.X0; x < r.X1; x++ {
				for z := r.Z0; z < r.Z1; z++ {
					if k.reached(x, r.Y0, z) {
						return "", false
					}
				}
			}
			return fmt.Sprintf("no keeper can walk into the hidden room %q", p.ID), false
		}
		at = g.Point(*p.At)
	case quest.InGrounds:
		k, at = g.grounds, *p.At
	case quest.InHearth:
		if p.At != nil {
			if far := math.Hypot(p.At[0], p.At[2]); far > g.plot {
				return fmt.Sprintf("%.0f blocks from the hearth, and a keeper's own land ends at %.0f", far, g.plot), false
			}
		}
		return "", false
	default:
		return "", false
	}
	if b := k.w.At(int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2]))); b.Solid() {
		return fmt.Sprintf("it is inside a block (%s)", b), false
	}
	if !k.near(at, p.Reach()) {
		return fmt.Sprintf("no keeper can walk to within %g blocks of it", p.Reach()), false
	}
	h := k.hangs(at)
	if p.In == quest.InKeep && h <= floorFinds && math.Hypot(p.At[0], p.At[2]) > float64(keep.MustShipped().Crag.Radius) {
		return "", false // outside the Crag the server puts it on the floor under it
	}
	if h > up {
		return fmt.Sprintf("it hangs %.0f blocks over the floor", h), true
	}
	return "", false
}
