package worldgen

import (
	"fmt"
	"hash/fnv"
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zoneplan"
)

// The Home Hex (#549, docs/home-keep.md) is the Heart of the Home layout.
// Package homehex lays it out; here it becomes blocks. The hearth, the
// landing, the quest board and the arches have one source for both layouts,
// the Keep's functions in keep.go: whoever asks need not know which it is.

var homeGrounds sync.Map // a seed to its *homehex.Ground

// homeGround is the ground of the Home Hex. It depends on the seed alone, so
// it stays as it is when players come.
func (l Land) homeGround() *homehex.Ground {
	if g, ok := homeGrounds.Load(l.Seed); ok {
		return g.(*homehex.Ground)
	}
	cx, cz := homeOrigin()
	land := func(x, z int) float64 {
		return math.Max(dry, natural(l.Seed, float64(cx+x)+0.5, float64(cz+z)+0.5))
	}
	g, _ := homeGrounds.LoadOrStore(l.Seed, homehex.NewGround(l.Grid(), land, func(x, z int) float64 {
		return l.wayEnd(cx+x, cz+z, land(x, z))
	}))
	return g.(*homehex.Ground)
}

// wayEnd is how high a way out ends, at (x, z) on the Home Hex's side where the
// land is high. The path of a zone just beyond goes on from there: where its
// first site is far lower or higher, the way comes to meet it.
func (l Land) wayEnd(x, z int, high float64) float64 {
	g, home := l.Grid(), hexgrid.Hex{}
	full := FreshHome(l.Seed, MaxPlayers)
	for _, h := range home.Neighbours() {
		mx, mz := zoneplan.Middle(g, home, h)
		if math.Hypot(float64(x)+0.5-mx, float64(z)+0.5-mz) > 2 {
			continue
		}
		if dx, dz, walk := zoneDoor(g, full.zoneWalks(h), h, home); walk != nil && !full.inBog(h) {
			own := full.pathHeights(h, dx, dz, walk)
			last := len(own) - 1
			end, room := own[last], trailSteep*max(float64(last-1), 0)
			return min(max(high, end-room), end+room)
		}
	}
	return high
}

// homeOrigin is the column at the Home Hex's middle.
func homeOrigin() (x, z int) { return world.WorldSizeX / 2, world.WorldSizeZ / 2 }

// homeMiddle is where the Central Hearth's embers are.
func (l Land) homeMiddle() (x, y, z int) {
	x, z = homeOrigin()
	return x, l.homeGround().Level(), z
}

// homeColumn is a column of the Home Hex's ground. The paving is laid with
// all that stands there.
func (l Land) homeColumn(x, z int) column {
	cx, cz := homeOrigin()
	return column{height: l.homeGround().At(x-cx, z-cz), top: world.Grass}
}

// buildHomeHex builds what stands in the Home Hex at the Keep's stage. The
// hearth is lit in the middle after this.
func (l Land) buildHomeHex(w *world.World) {
	cx, cz := homeOrigin()
	g := l.Grid()
	l.homeGround().Stamp(int(l.KeepStage), func(x, z, y0, y1 int, b world.BlockID) {
		if x, z := cx+x, cz+z; g.At(float64(x)+0.5, float64(z)+0.5) == (hexgrid.Hex{}) {
			for y := y0; y < y1; y++ {
				w.Set(x, y, z, b)
			}
		}
	})
}

// homeArches is KeepArches in the Home Hex.
func (l Land) homeArches() []KeepArch {
	cx, y, cz := l.homeMiddle()
	var out []KeepArch
	for _, a := range homehex.Arches() {
		w := a.Way()
		out = append(out, KeepArch{
			Name: w.Name, Dungeon: w.Dungeon, Sealed: w.Sealed,
			X0: cx + w.X0, Z0: cz + w.Z0, X1: cx + w.X1, Z1: cz + w.Z1,
			Y0: y + w.Y0, Y1: y + w.Y1,
		})
	}
	return out
}

// homeRev names the Home Hex this land makes, by all its blocks at the Keep's
// stage: a saved world with another one has it made again.
func (l Land) homeRev() string {
	h := fnv.New64a()
	g := l.homeGround()
	for x := -hexReach; x < hexReach; x++ {
		for z := -hexReach; z < hexReach; z++ {
			fmt.Fprint(h, g.At(x, z), " ")
		}
	}
	g.Stamp(int(l.KeepStage), func(x, z, y0, y1 int, b world.BlockID) { fmt.Fprintln(h, x, z, y0, y1, b) })
	return fmt.Sprintf("home-hex/%d/%x", l.KeepStage, h.Sum64())
}

// hexReach is farther from a hexagon's middle than any of its corners, in
// blocks.
const hexReach = 89
