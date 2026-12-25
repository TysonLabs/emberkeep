package worldgen

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// homeAt is FreshHome with the Home Keep at a stage.
func homeAt(seed uint32, players, stage int) Land {
	l := FreshHome(seed, players)
	l.KeepStage = uint8(stage)
	return l
}

// homeNear makes only the Home Hex and the hexagons beside it.
func homeNear(l Land) *world.World {
	w := new(world.World)
	near := hexgrid.Hex{}.Neighbours()
	l.fill(w, append(near[:], hexgrid.Hex{}))
	return w
}

// homeHexWalk gives every place that a player, three blocks high, gets to on
// foot without a jump, within reach blocks of the Home Hex's middle.
func homeHexWalk(w *world.World, from [3]int, reach float64) map[[3]int]bool {
	free := func(x, y, z int) bool {
		return !w.At(x, y, z).Solid() && !w.At(x, y+1, z).Solid() && !w.At(x, y+2, z).Solid()
	}
	cx, cz := homeOrigin()
	seen := map[[3]int]bool{from: true}
	for at := [][3]int{from}; len(at) > 0; {
		s := at[len(at)-1]
		at = at[:len(at)-1]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y, z := s[0]+d[0], s[1], s[2]+d[1]
			if math.Hypot(float64(x-cx), float64(z-cz)) > reach {
				continue
			}
			if w.At(x, y, z).Solid() && free(x, y+1, z) && !w.At(s[0], y+3, s[2]).Solid() {
				y++
			} else if !free(x, y, z) {
				continue
			}
			for y > 0 && !w.At(x, y-1, z).Solid() {
				y--
			}
			if n := [3]int{x, y, z}; !seen[n] {
				seen[n] = true
				at = append(at, n)
			}
		}
	}
	return seen
}

// In the game's own land every way out leads on foot from the landing to well
// into the hexagon beside it, whoever lives there, and everything in the Home
// Hex is where the Keep's functions say.
func TestEveryWayOutOfTheHomeHex(t *testing.T) {
	t.Parallel()
	for seed := range uint32(40) {
		l := homeAt(seed, []int{1, MaxPlayers}[seed%2], int(seed/2)%5)
		w, g := homeNear(l), l.Grid()
		lx, lz, _ := l.KeepLanding()
		cx, cz := homeOrigin()
		seen := homeHexWalk(w, [3]int{int(lx), l.Ground(int(lx), int(lz)), int(lz)}, 92)
		out := map[hexgrid.Hex]bool{}
		for s := range seen {
			// 10 blocks past the middle of the side.
			for _, h := range (hexgrid.Hex{}).Neighbours() {
				nx, nz := g.Centre(h)
				dx, dz := (nx-float64(cx))/g.Across(), (nz-float64(cz))/g.Across()
				px, pz := float64(cx)+dx*(g.Across()/2+10), float64(cz)+dz*(g.Across()/2+10)
				if math.Hypot(float64(s[0])-px, float64(s[2])-pz) < 3 {
					out[h] = true
				}
			}
		}
		if len(out) != 6 {
			t.Errorf("seed %d, %d players, stage %d: the ways out lead only to %v", seed, l.Players, l.KeepStage, out)
		}
		arches := l.KeepArches()
		if len(arches) != 4 {
			t.Fatalf("%d arches", len(arches))
		}
		for _, a := range arches {
			if !seen[[3]int{(a.X0 + a.X1) / 2, a.Y0, a.Z1 - 3}] {
				t.Errorf("seed %d: nobody walks into %s", seed, a.Name)
			}
		}
		bx, by, bz, facing, ok := l.KeepBoard()
		if !ok || facing != "north" || !seen[[3]int{bx, by, bz - 2}] {
			t.Errorf("seed %d: nobody walks to the board at %d, %d, %d", seed, bx, by, bz)
		}
		if x, y, z, ok := l.KeepHearth(); !ok || w.At(x, y, z) != world.Embers {
			t.Errorf("seed %d: no fire at the hearth", seed)
		}
	}
}

// The next stage changes the Home Hex alone, and gives the very land that a
// world made at that stage has.
func TestAStageChangesOnlyTheHomeHex(t *testing.T) {
	t.Parallel()
	for _, to := range []int{1, 2, 3, 4} {
		w := homeAt(testSeed, 6, to-1).Generate()
		before := w.Clone()
		l := homeAt(testSeed, 6, to)
		l.Restamp(w)
		if !w.Same(l.Generate()) {
			t.Errorf("stage %d: the rebuilt land is not the one a new world has", to)
		}
		n := 0
		for x := range world.WorldSizeX {
			for z := range world.WorldSizeZ {
				for y := range max(w.Ceiling(x, z), before.Ceiling(x, z)) {
					if w.At(x, y, z) == before.At(x, y, z) {
						continue
					}
					n++
					if l.HexAt(x, z) != (hexgrid.Hex{}) {
						t.Fatalf("stage %d changes the block at %d, %d, %d outside the Home Hex", to, x, y, z)
					}
				}
			}
		}
		if n == 0 {
			t.Errorf("stage %d changes nothing", to)
		}
		if homeAt(testSeed, 6, to-1).KeepRev() == l.KeepRev() {
			t.Errorf("stage %d has the name of the stage before", to)
		}
	}
}
