package worldgen

import (
	"math"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Dragon's Mountain Keep (#578, docs/mountain.md) is the land of the zone
// "dragons_mountain_keep". Package mountain lays it out; here it becomes
// blocks: the ground in this file, and what is built and carved on it in
// mountain_keep.go. A world keeps the hexagon its mountain was made on
// (WithMountain, MountainHexes), or none: in a land without it nothing here
// makes any land.

// mountainHexes is the mountain's hexagon, held so that a Land can still be
// compared.
type mountainHexes struct {
	at [mountain.MaxHexes]hexgrid.Hex
	n  int
}

// WithMountain gives the land with its mountain on the listed hexagons, at
// most mountain.MaxHexes, in place of any it has.
func (l Land) WithMountain(hexes ...hexgrid.Hex) Land {
	l.mountain = mountainHexes{}
	l.mountain.n = copy(l.mountain.at[:], hexes)
	return l
}

// MountainHexes gives the hexagons the mountain was made on, for
// WithMountain: nil in a land without it.
func (l Land) MountainHexes() []hexgrid.Hex {
	return append([]hexgrid.Hex(nil), l.mountain.at[:l.mountain.n]...)
}

// CheckMountain says what is wrong with hexagons for the mountain of a land
// for a number of players whose other zones are on the hexagons taken, as
// checkZone does.
func CheckMountain(players int, taken, hexes []hexgrid.Hex) error {
	return checkZone("mountain", mountain.MaxHexes, players, taken, hexes)
}

var previewMountain []hexgrid.Hex

// PreviewMountain has every Land made after it by Fresh hold the mountain on
// the listed hexagons. Only a picture or a measurement calls it (-mountain),
// before any world is made: such a world is never saved.
func PreviewMountain(hexes []hexgrid.Hex) { previewMountain = hexes }

// zoneMountain is where the zones built into the game have the mountain.
func zoneMountain() []hexgrid.Hex { return zoneAt(mountain.ZoneID, previewMountain) }

// inMountain reports whether a hexagon is the mountain's. The Heart, a
// player's hexagon and those of the zones before it are never.
func (l Land) inMountain(h hexgrid.Hex) bool {
	return l.mountain.n > 0 && slices.Contains(l.mountain.at[:l.mountain.n], h) && !l.placed(h) && !l.inBog(h) && !l.inMeadow(h) && !l.inCrags(h) && !l.inAmberwood(h)
}

// mountainLand lists the mountain's hexagons.
func (l Land) mountainLand() (out []hexgrid.Hex) {
	for _, h := range l.mountain.at[:l.mountain.n] {
		if l.inMountain(h) {
			out = append(out, h)
		}
	}
	return out
}

type mountainKey struct {
	seed uint32
	at   mountainHexes
}

var mountainPlans sync.Map // mountainKey to *mountain.Plan

// Mountain gives the layout of the mountain, with its encounter sites, or nil
// in a world without it. It is shared: do not change it. It does not depend
// on how many players there are.
func (l Land) Mountain() *mountain.Plan {
	if len(l.mountainLand()) == 0 {
		return nil
	}
	k := mountainKey{l.Seed, l.mountain}
	if p, ok := mountainPlans.Load(k); ok {
		return p.(*mountain.Plan)
	}
	hexes := slices.Clone(l.mountain.at[:l.mountain.n])
	p, _ := mountainPlans.LoadOrStore(k, mountain.New(l.Seed, l.Grid(), hexes, func(x, z float64) float64 {
		return natural(l.Seed, x, z) // as beside the bog
	}, WaterLevel+beachHeight+1))
	return p.(*mountain.Plan)
}

// mountainColumn is a column of the mountain as the rest of the generator
// reads it.
func (l Land) mountainColumn(fx, fz float64) column {
	c := l.Mountain().At(fx, fz)
	return column{height: c.Ground, top: l.mountainTop(c, fx, fz), bridge: c.Floor < c.Ground}
}

// mountainRock is the basalt of a cliff at a height: each column has its own
// shade, paler towards the peaks.
func (l Land) mountainRock(c mountain.Column, y int) world.BlockID {
	if float64(c.Tone) > 0.80-0.004*float64(y-l.Mountain().Yard) {
		return world.BasaltPale
	}
	return world.Basalt
}

// mountainSeam reports whether a seam of embers runs through the rock at a
// place: few of them, and none high up.
func (l Land) mountainSeam(x, y, z int) bool {
	fx, fy, fz := float64(x), float64(y), float64(z)
	n := valueNoise((fx+0.7*fz)/11, fy/9+fz/17, l.Seed+241)
	return math.Abs(n-0.5) < 0.026 && valueNoise((fx-fz)/19, fy/15, l.Seed+242) > 0.56 && y < l.Mountain().Summit+8
}

// mountainTop is what shows on top of a column of the mountain. At the border
// the land's own surface gives way to it block by block.
func (l Land) mountainTop(c mountain.Column, fx, fz float64) world.BlockID {
	x, z := int(fx), int(fz)
	p := l.Mountain()
	if c.Blend < 1 && c.Is != mountain.Path && hash(x, z, l.Seed+243) > float64(c.Blend) {
		return surface(l.Seed, x, z, c.Ground)
	}
	switch c.Is {
	case mountain.Mouth:
		return world.EmberVent
	case mountain.Rock:
		return l.mountainRock(c, c.Ground)
	case mountain.Paved:
		return l.mountainPaving(fx, fz)
	case mountain.Path:
		if hash(x, z, l.Seed+244) > 0.80 {
			return world.AshEarth
		}
		return world.MountainBrickWorn
	}
	// Cracks of embers run out from the vents, but never where keepers fight.
	if walk, _, _ := p.WalkDist(fx, fz); walk > 1 && p.SiteDist(fx, fz) > 1 {
		for _, q := range p.Props {
			if q.Role != mountain.Cone {
				continue
			}
			if d := math.Hypot(fx-q.X, fz-q.Z); d < q.Radius+4 && math.Abs(valueNoise(fx/3.4, fz/3.4, l.Seed+245)-0.5) < 0.09*(1-(d-q.Radius)/5) {
				return world.EmberCrack
			}
		}
	}
	if valueNoise(fx/7, fz/7, l.Seed+246)+0.2*hash(x, z, l.Seed+247) > 0.86 {
		return world.Basalt
	}
	return world.AshEarth
}

// mountainPaving is the floor of the bridge, the courtyard and the summit.
func (l Land) mountainPaving(fx, fz float64) world.BlockID {
	p := l.Mountain()
	x, z := int(fx), int(fz)
	for _, s := range p.Sites {
		d := math.Hypot(fx-s.X, fz-s.Z)
		switch {
		case s.Role == mountain.Bridge && d < 10 && (d > 7.6 && d < 8.8 || d < 2.6):
			return world.DragonScale
		case s.Role == mountain.Court && (d > 12.2 && d < 13.6 || d > 5.4 && d < 6.6):
			return world.DragonScale
		}
	}
	if u := math.Abs(fx - p.X); u < 1.2 { // a spine of scales from the bridge to the gate
		return world.DragonScale
	}
	if hash(x, z, l.Seed+248) > 0.90 {
		return world.MountainBrickWorn
	}
	return world.CourtPaving
}

// replaceMountain makes the mountain's hexagon, when want lists it, of the
// ordinary land that fill laid there, as replaceBog does.
func (l Land) replaceMountain(w *world.World, want map[hexgrid.Hex]bool) {
	g := l.Grid()
	for _, h := range l.mountainLand() {
		if !want[h] {
			continue
		}
		x0, z0, x1, z1 := bounds(g, []hexgrid.Hex{h})
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if g.At(float64(x)+0.5, float64(z)+0.5) != h {
					continue
				}
				for y := w.Ceiling(x, z) - 1; y >= Lift; y-- {
					w.Set(x, y, z, world.Air)
				}
				l.fillMountain(w, x, z)
			}
		}
		l.growMountain(w)
		const n = world.ChunkSize
		w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	}
}

// fillMountain lays the ground of one column, and the bridge over it.
func (l Land) fillMountain(w *world.World, x, z int) {
	const deep = 8 // the basalt goes on so far under the lowest ground
	fx, fz := float64(x)+0.5, float64(z)+0.5
	p := l.Mountain()
	c := p.At(fx, fz)
	bare := c.Floor // the lowest ground beside it: what is under that is hidden
	for _, d := range [4][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if n := p.At(fx+d[0], fz+d[1]); n.Floor > 0 {
			bare = min(bare, n.Floor)
		}
	}
	top := l.mountainTop(c, fx, fz)
	over := c.Floor < c.Ground
	if over {
		top = world.AshEarth
	}
	for y := Lift; y < max(c.Floor, WaterLevel); y++ {
		b := world.BlockID(world.Water) // a pond of the land beside it, at the border
		switch {
		case y == c.Floor-1:
			b = top
		case y < c.Floor && (top == world.Grass || top == world.Sand):
			b = blockAt(top, c.Floor, y)
		case y < c.Floor && y >= p.Chasm-deep:
			b = l.mountainRock(c, y)
			if y >= bare && c.Is == mountain.Rock && l.mountainSeam(x, y, z) {
				b = world.EmberCrack
			}
		case y < c.Floor:
			b = world.Stone
		}
		w.Set(x, y, z, b)
	}
	if !over {
		return
	}
	for y := c.Floor; y < c.Ground; y++ {
		switch u, v := math.Abs(fx-p.X), fz-p.Z; {
		case y == c.Ground-1:
			w.Set(x, y, z, l.mountainPaving(fx, fz))
		case y >= c.Ground-mountainArch(u, v, c.Ground-y):
			w.Set(x, y, z, l.mountainWall(x, y, z))
		}
	}
}

// mountainArch is how thick the bridge is at (u, v): two arches, from each
// bank to the great pier under its middle, which is wider at its head and at
// its foot. under is how far below the deck.
func mountainArch(u, v float64, under int) int {
	d := math.Hypot(u, v-mountain.BridgeMiddle)
	if d < 6.4+3.6*math.Exp(-float64(under)/3)+float64(under)/16 {
		return world.WorldSizeY
	}
	mid, half := (mountain.BridgeSouth+mountain.BridgeMiddle+6)/2, (mountain.BridgeSouth-mountain.BridgeMiddle-6)/2
	if v < mountain.BridgeMiddle {
		mid, half = (mountain.BridgeNorth+mountain.BridgeMiddle-6)/2, (mountain.BridgeMiddle-6-mountain.BridgeNorth)/2
	}
	t := math.Abs(v-mid) / half
	return 3 + int(11*t*t*t)
}

// mountainWall is the brick of a wall: worn in patches.
func (l Land) mountainWall(x, y, z int) world.BlockID {
	if valueNoise(float64(x+z)/5, float64(y)/4, l.Seed+249) > 0.62 {
		return world.MountainBrickWorn
	}
	return world.MountainBrick
}
