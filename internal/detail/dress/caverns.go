package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The caverns (docs/detail-caverns.md): the great hall under the Keep,
// its two tunnels, its two wells and the Ember Root, and the caverns in
// the rock under the players' land.
//
// It is the warm room under the world, and somebody looks after it. The
// rock lies in beds with a shadow line under them and no sharp corner;
// ember grows in the walls as standing ribs and on the shore as pointed
// crystal; the Root winds. Where a keeper would stop, a small hand was
// there first: timber in the tunnels, a kettle still warm, and snails
// painted at a child's height, each crawling towards the nearest way out.
//
// caverns.go holds the places and which blocks they claim;
// caverns_rock.go, caverns_ember.go and caverns_life.go what they draw.

func init() {
	detail.RegisterPlace("caverns", cavernsPlaces)
	detail.RegisterBlock(cavernsEmber{}, world.EmberOre)
}

// Heights of the hall over its floor, in blocks, and other sizes.
const (
	// cavernsHigh is how far over the hall's floor its rock is dressed.
	// Over that it is the plain block, whose tile looks the same from the
	// floor; the ends of the stalactites are dressed at every height.
	cavernsHigh = 64
	// cavernsOut is how far from the Keep's middle a tunnel is dressed:
	// past it the rock is the Chasm's side, the Crag builder's.
	cavernsOut = 258
	// cavernsDeepFrom is how far from the Keep's middle the land's own
	// caverns begin (worldgen: under the plots and the fogged land). They
	// all lie 4 blocks and more under the hall's floor (worldgen.Lift).
	cavernsDeepFrom = 330
	// cavernsRootWide is how far from its middle the Ember Root's own
	// blocks are.
	cavernsRootWide = 17
)

// cavernsSite is the caverns of one world, in the world's blocks.
type cavernsSite struct {
	x, y, z int // the Keep's middle, and the plan's height 0
	plan    *keep.Caverns
	floor   int // the hall's floor: the first block of air
	reach   int // of the hall, from the middle
	top     int // the hall's roof
	root    [2]int
	hasRoot bool
}

func cavernsLay(s detail.Site) *cavernsSite {
	if s.Plan == nil {
		return nil
	}
	reach, _, top, ok := s.Plan.Hall()
	if !ok {
		return nil
	}
	v := &cavernsSite{x: s.X, y: s.Y, z: s.Z, plan: s.Plan.Caverns, reach: reach + 2, top: s.Y + top}
	for _, l := range v.plan.Layers {
		if !l.Water {
			v.floor = s.Y + l.Y[0]
			break
		}
	}
	if r := v.plan.Root; r != nil {
		v.root, v.hasRoot = [2]int{s.X + r.At[0], s.Z + r.At[1]}, true
	}
	return v
}

// cavernsPlace is one place of the caverns.
type cavernsPlace struct {
	name   string
	lo, hi [3]int
	near   bool // plain at Coarse
	claims func(c *detail.Context) bool
	dress  func(c *detail.Context, out *detail.Block)
}

func (p *cavernsPlace) Name() string                               { return p.name }
func (p *cavernsPlace) Bounds() (lo, hi [3]int)                    { return p.lo, p.hi }
func (p *cavernsPlace) Claims(c *detail.Context) bool              { return p.claims(c) }
func (p *cavernsPlace) Dress(c *detail.Context, out *detail.Block) { p.dress(c, out) }

// PlainWhenCoarse: a bed's shadow line and a worn corner are one small
// cube, which 12 cm cannot show, and the rock's tile has cracks that it
// can. The hall's floor and the Root have shapes 12 cm shows well.
func (p *cavernsPlace) PlainWhenCoarse() bool { return p.near }

// cavernsPlaces gives the places of the caverns in a world: none in one
// without them.
func cavernsPlaces(s detail.Site) []detail.Place {
	v := cavernsLay(s)
	if v == nil {
		return nil
	}
	r := v.reach
	hall := &cavernsPlace{name: "caverns_hall", near: true,
		lo: [3]int{v.x - r, v.floor - 32, v.z - r}, hi: [3]int{v.x + r, v.top + 4, v.z + r},
		claims: v.claimsHall, dress: v.dressHall}
	far := cavernsOut
	floor := &cavernsPlace{name: "caverns_floor",
		lo: [3]int{v.x - far, v.floor - 8, v.z - far}, hi: [3]int{v.x + far, v.floor + 1, v.z + far},
		claims: v.claimsFloor, dress: v.dressFloor}
	deep := &cavernsPlace{name: "caverns_deep", near: true,
		lo: [3]int{0, 2, 0}, hi: [3]int{world.WorldSizeX, v.floor - 4, world.WorldSizeZ},
		claims: v.claimsDeep, dress: cavernsDressDeep}
	out := []detail.Place{hall, floor, deep}
	if v.hasRoot {
		out = append(out, &cavernsPlace{name: "caverns_root",
			lo:     [3]int{v.root[0] - cavernsRootWide, v.floor, v.root[1] - cavernsRootWide},
			hi:     [3]int{v.root[0] + cavernsRootWide, v.top + 1, v.root[1] + cavernsRootWide},
			claims: v.claimsRoot, dress: v.dressRoot})
	}
	for i := range v.plan.Tunnels {
		t := &v.plan.Tunnels[i]
		w := t.Width/2 + 3
		out = append(out, &cavernsPlace{name: "caverns_tunnel", near: true,
			lo:     [3]int{v.x + min(t.From[0], t.To[0]) - w, v.floor, v.z + min(t.From[1], t.To[1]) - w},
			hi:     [3]int{v.x + max(t.From[0], t.To[0]) + w, v.floor + 33, v.z + max(t.From[1], t.To[1]) + w},
			claims: func(c *detail.Context) bool { return cavernsIsRock(c.Block) && v.inTunnel(t, c.X, c.Z) },
			dress:  func(c *detail.Context, out *detail.Block) { v.dressTunnel(t, c, out) }})
	}
	for i := range v.plan.Wells {
		w := &v.plan.Wells[i]
		h := w.Size/2 + 1
		out = append(out, &cavernsPlace{name: "caverns_well", near: true,
			lo: [3]int{v.x + w.At[0] - h, v.floor, v.z + w.At[1] - h},
			hi: [3]int{v.x + w.At[0] + h, v.y - 2, v.z + w.At[1] + h},
			claims: func(c *detail.Context) bool {
				if c.Block == world.Flagstone {
					_, _, in := cavernsWellAt(w, c.X-v.x, c.Z-v.z)
					return in
				}
				return cavernsIsRock(c.Block) && c.Y >= v.floor+cavernsHigh && !cavernsSpike(c)
			},
			dress: func(c *detail.Context, out *detail.Block) { v.dressWell(w, c, out) }})
	}
	return out
}

func cavernsIsRock(b world.BlockID) bool { return b == world.CragRock || b == world.CragRockDark }

// within reports whether column (x, z) of the world is within r blocks of
// the column's corner (ox, oz).
func cavernsWithin(x, z, ox, oz, r int) bool {
	dx, dz := 2*(x-ox)+1, 2*(z-oz)+1
	return dx*dx+dz*dz <= 4*r*r
}

// cavernsSpike reports whether the block is part of a stalactite, a
// stalagmite or a boulder: a post with three or more sides open.
func cavernsSpike(c *detail.Context) bool { return cavernsSides(c) >= 3 }

// cavernsSides counts the open sides of a block, not up and down.
func cavernsSides(c *detail.Context) int {
	n := 0
	for _, s := range walls {
		if open(c, s) {
			n++
		}
	}
	return n
}

// claimsHall: the hall's rock up to cavernsHigh over its floor, the end
// of every stalactite over that, and the causeway's parapet. The tunnels', the wells'
// and the Root's blocks are their own places'.
func (v *cavernsSite) claimsHall(c *detail.Context) bool {
	if !cavernsWithin(c.X, c.Z, v.x, v.z, v.reach) {
		return false
	}
	switch c.Block {
	case world.KeepStoneDark:
		return c.Y == v.floor
	case world.CragRock:
		if c.Y >= v.floor+cavernsHigh {
			return cavernsSpike(c) && c.Open(0, -1, 0)
		}
		return v.tunnelAt(c.X, c.Y, c.Z) == nil
	}
	return false
}

// claimsFloor: the hall's floor and the tunnels', which are the land's
// own stone (the hall stands on it), so that they are of one rock with
// the walls.
func (v *cavernsSite) claimsFloor(c *detail.Context) bool {
	if c.Block != world.Stone || !c.Open(0, 1, 0) {
		return false
	}
	return cavernsWithin(c.X, c.Z, v.x, v.z, v.reach) || v.tunnelAt(c.X, c.Y+1, c.Z) != nil
}

// claimsDeep: the stone of the land's own caverns.
func (v *cavernsSite) claimsDeep(c *detail.Context) bool {
	return c.Block == world.Stone && !cavernsWithin(c.X, c.Z, v.x, v.z, cavernsDeepFrom)
}

func (v *cavernsSite) claimsRoot(c *detail.Context) bool {
	return (c.Block == world.CragRockDark || c.Block == world.EmberOre) && cavernsWithin(c.X, c.Z, v.root[0], v.root[1], cavernsRootWide)
}

// cavernsTunnelWay gives how far column (x, z), from the Keep's middle,
// is from a tunnel's middle line, and how far along it from its outer
// end, in blocks.
func cavernsTunnelWay(t *keep.Tunnel, x, z int) (off, along float64) {
	dx, dz := float64(t.To[0]-t.From[0]), float64(t.To[1]-t.From[1])
	l := math.Sqrt(dx*dx + dz*dz)
	if l == 0 {
		return math.Inf(1), 0
	}
	px, pz := float64(x)+0.5-float64(t.From[0]), float64(z)+0.5-float64(t.From[1])
	return math.Abs(px*dz-pz*dx) / l, (px*dx + pz*dz) / l
}

// inTunnel reports whether the world's column (x, z) is in a tunnel or
// its walls, inside the rock.
func (v *cavernsSite) inTunnel(t *keep.Tunnel, x, z int) bool {
	off, along := cavernsTunnelWay(t, x-v.x, z-v.z)
	if off > float64(t.Width)/2+2 || !cavernsWithin(x, z, v.x, v.z, cavernsOut) {
		return false
	}
	dx, dz := float64(t.To[0]-t.From[0]), float64(t.To[1]-t.From[1])
	return along >= 0 && along <= math.Sqrt(dx*dx+dz*dz)
}

// tunnelAt gives the tunnel block (x, y, z) is in, or nil.
func (v *cavernsSite) tunnelAt(x, y, z int) *keep.Tunnel {
	if y < v.floor || y >= v.floor+33 {
		return nil
	}
	for i := range v.plan.Tunnels {
		if v.inTunnel(&v.plan.Tunnels[i], x, z) {
			return &v.plan.Tunnels[i]
		}
	}
	return nil
}

// cavernsWellAt gives where column (x, z), from the Keep's middle, is in
// a well, from its corner to the north-west (or the north-east, for a
// well west of the middle: its mirror), as keep.Well lays its stair.
func cavernsWellAt(w *keep.Well, x, z int) (u, s int, in bool) {
	u, s = x-(w.At[0]-w.Size/2), z-(w.At[1]-w.Size/2)
	if w.At[0] < 0 {
		u = w.Size - 1 - u
	}
	return u, s, u >= 0 && u < w.Size && s >= 0 && s < w.Size
}

// cavernsWellLane is how wide a well's stair is.
const cavernsWellLane = 3

// cavernsWellDown gives which way a well's stair goes down at u, s (see
// cavernsWellAt), as a step along u or s, and the way to the well's open
// middle; ok is false at a corner, where the stair turns, and off it.
func cavernsWellDown(size, u, s int) (down, in [2]int, ok bool) {
	l, h := cavernsWellLane, size-cavernsWellLane
	midU, midS := u >= l && u < h, s >= l && s < h
	switch {
	case s < l && midU:
		return [2]int{1, 0}, [2]int{0, 1}, true
	case u >= h && midS:
		return [2]int{0, 1}, [2]int{-1, 0}, true
	case s >= h && midU:
		return [2]int{-1, 0}, [2]int{0, -1}, true
	case u < l && midS:
		return [2]int{0, -1}, [2]int{1, 0}, true
	}
	return down, in, false
}

// cavernsSideOf gives the side of a block that faces (dx, dz).
func cavernsSideOf(dx, dz int) int {
	for _, s := range walls {
		if n := detail.Sides[s].Normal; n[0] == dx && n[2] == dz {
			return s
		}
	}
	return -1
}
