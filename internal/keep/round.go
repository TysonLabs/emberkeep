package keep

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// A Round is a round part of the Keep as its far view draws it (K4,
// docs/keep.md "The far view"): a tower's body, its cone, a turret or an
// iron spike, as a smooth solid, since cells of 4 blocks lose a cone's
// point and make a slender tower fat. It narrows evenly from Radius at
// Low to Top at High: Top is Radius for a body, 0 for a cone. Places are
// in blocks from the Keep's middle at the Crag's top, as the plan's.
type Round struct {
	X, Z        float64
	Radius, Top float64
	Low, High   float64
	Block       world.BlockID // what it is made of
}

// Rounds gives the round parts of every tower with a cone roof, as Stamp
// lays them: the body from its foot to the top of its stone, the cone
// over its eaves with the iron spike on its tip, and its turrets, each
// with its own cone and spike. A tower with a flat roof or a brazier is
// not given: its battlements and crown are not round. Every block Stamp
// lays for a tower given is within the Round of its column, so the far
// view can draw these instead of those blocks (RoundAt).
func (p *Plan) Rounds() []Round {
	var out []Round
	base := 0.0
	for _, t := range p.Towers {
		if t.Roof != RoofCone {
			continue
		}
		x, z := float64(t.At[0]), float64(t.At[1])
		b := base + float64(t.Base)
		top := b + float64(t.Height)
		roof := world.Slate
		if t.Tiles {
			roof = world.RoofTile
		}
		r := float64(t.Radius)
		out = append(out,
			Round{X: x, Z: z, Radius: r, Top: r, Low: b + float64(min(t.Foot, 0)), High: top, Block: world.KeepStone},
			Round{X: x, Z: z, Radius: r + 2, Top: 0, Low: top, High: top + float64(t.RoofHeight), Block: roof},
			spike(x, z, top+float64(t.RoofHeight)))
		if t.Turrets == 4 {
			tr := max(3, t.Radius/4)
			off := (t.Radius - tr/2) * 7 / 10
			foot, rise := top-float64(2*tr), top+float64(2*tr)
			cone := float64(5*tr + 4)
			for _, s := range [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				cx, cz := float64(t.At[0]+s[0]*off), float64(t.At[1]+s[1]*off)
				out = append(out,
					Round{X: cx, Z: cz, Radius: float64(tr), Top: float64(tr), Low: foot, High: rise, Block: world.KeepStone},
					Round{X: cx, Z: cz, Radius: float64(tr + 1), Top: 0, Low: rise, High: rise + cone, Block: roof},
					spike(cx, cz, rise+cone))
			}
		}
	}
	return out
}

// spike is the iron spike on the tip of a cone at x, z whose point is at y.
func spike(x, z, y float64) Round {
	return Round{X: x, Z: z, Radius: 1, Top: 0.3, Low: y - 1, High: y + finial, Block: world.Iron}
}

// InRound gives whether the block at x, y, z, in blocks from the Keep's
// middle at the Crag's top, is within one of rounds, with a block more
// all round for the whole-block steps Stamp lays a round part in. The far
// view leaves such blocks to the Rounds.
func InRound(rounds []Round) func(x, y, z int) bool {
	if len(rounds) == 0 {
		return func(int, int, int) bool { return false }
	}
	// The rounds over each column, in a grid over them all.
	reachOf := func(r Round) float64 { return max(r.Radius, r.Top) + 1 }
	x0, z0, x1, z1 := 1<<30, 1<<30, -1<<30, -1<<30
	for _, r := range rounds {
		x0, x1 = min(x0, int(r.X-reachOf(r))-1), max(x1, int(r.X+reachOf(r))+1)
		z0, z1 = min(z0, int(r.Z-reachOf(r))-1), max(z1, int(r.Z+reachOf(r))+1)
	}
	wide := x1 - x0 + 1
	cols := make([][]int32, wide*(z1-z0+1))
	for i, r := range rounds {
		for x := int(r.X-reachOf(r)) - 1; x <= int(r.X+reachOf(r))+1; x++ {
			for z := int(r.Z-reachOf(r)) - 1; z <= int(r.Z+reachOf(r))+1; z++ {
				k := (z-z0)*wide + x - x0
				cols[k] = append(cols[k], int32(i))
			}
		}
	}
	return func(x, y, z int) bool {
		if x < x0 || x > x1 || z < z0 || z > z1 {
			return false
		}
		cx, cy, cz := float64(x)+0.5, float64(y)+0.5, float64(z)+0.5
		for _, i := range cols[(z-z0)*wide+x-x0] {
			r := rounds[i]
			if cy < r.Low-1 || cy > r.High+1 {
				continue
			}
			k := min(max((cy-r.Low)/(r.High-r.Low), 0), 1)
			reach := r.Radius + (r.Top-r.Radius)*k + 1
			if dx, dz := cx-r.X, cz-r.Z; dx*dx+dz*dz <= reach*reach {
				return true
			}
		}
		return false
	}
}

// A Panel is a flat part of the Keep on a tower's face as its far view
// draws it: a banner, or a row of a tower's lit window slits. It faces
// out along Out (a unit way across the level) from its middle X, Z, Wide
// across and from Low to High, made of Block. Places are as Round's.
type Panel struct {
	X, Z      float64
	Out       [2]float64
	Wide      float64
	Low, High float64
	Block     world.BlockID
}

// Panels gives the banners of every tower that has them, and the rows of
// window slits of every tower Rounds gives, as Stamp lays them: thin
// things that cells of 4 blocks lose, but that make a tower read far
// away.
func (p *Plan) Panels() []Panel {
	var out []Panel
	for _, t := range p.Towers {
		x, z, r := float64(t.At[0]), float64(t.At[1]), float64(t.Radius)
		b := float64(t.Base)
		if t.Banners > 0 {
			ways := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
			if t.Banners == 1 {
				switch {
				case abs(t.At[0]) > abs(t.At[1]):
					ways = [][2]int{{sign(t.At[0]), 0}}
				case t.At[1] < 0:
					ways = [][2]int{{0, -1}}
				default:
					ways = [][2]int{{0, 1}}
				}
			}
			long := float64(min(max(t.Height/4, 10), 24))
			hang := b + float64(t.Height-8)
			for _, w := range ways {
				// The banner's outer face, a block out from the tower's,
				// across the four columns of its cloth round the middle.
				out = append(out, Panel{X: x + float64(w[0])*(r+1), Z: z + float64(w[1])*(r+1), Out: [2]float64{float64(w[0]), float64(w[1])}, Wide: 4, Low: hang - long, High: hang, Block: world.Banner})
			}
		}
		if t.Roof != RoofCone || t.Radius < 8 {
			continue
		}
		for k := range 8 {
			a := float64(k) * math.Pi / 4
			o := [2]float64{math.Cos(a), math.Sin(a)}
			for y := slitFrom; y+slitTall <= t.Height-8; y += slitEvery {
				out = append(out, Panel{X: x + o[0]*r, Z: z + o[1]*r, Out: o, Wide: 2, Low: b + float64(y), High: b + float64(y+slitTall), Block: world.LitWindow})
			}
		}
	}
	return out
}
