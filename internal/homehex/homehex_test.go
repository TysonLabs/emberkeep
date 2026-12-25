package homehex

import (
	"fmt"
	"hash/fnv"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const (
	size  = 96 // the test's land reaches this far from the middle
	depth = 32 // and this far under the level ground
	tall  = 96
	body  = 3 // the blocks a player is high
)

var grid, _ = hexgrid.ForAcres(hexgrid.PlotAcres, 0, 0)

func inside(x, z int) bool { return grid.At(float64(x)+0.5, float64(z)+0.5) == hexgrid.Hex{} }

// hills is made-up land, as steep as the game's own.
func hills(seed int) func(x, z int) float64 {
	a, b, c := float64(seed%7)-3, float64(seed%5)-2, float64(seed)
	return func(x, z int) float64 {
		fx, fz := float64(x), float64(z)
		h := 230 + 9*math.Sin(fx/47+c) + 9*math.Cos(fz/41+c*2) + (a*fx+b*fz)*0.06
		return math.Max(188, math.Round(h*64)/64)
	}
}

type column [tall]world.BlockID

// yardLand is the Home Hex and the land beside it, in blocks.
type yardLand struct {
	base int
	jump bool // players jump too: up two blocks
	cols [2 * size][2 * size]column
}

func (l *yardLand) at(x, y, z int) world.BlockID {
	if y < l.base {
		return world.Stone
	}
	if y-l.base >= tall {
		return world.Air
	}
	return l.cols[x+size][z+size][y-l.base]
}

func raise(t testing.TB, seed, stage int) (*Ground, *yardLand) {
	t.Helper()
	land := hills(seed)
	g := NewGround(grid, land, land)
	l := &yardLand{base: g.Level() - depth}
	for x := -size; x < size; x++ {
		for z := -size; z < size; z++ {
			h := int(land(x, z))
			if inside(x, z) {
				h = g.At(x, z)
			}
			for y := range l.cols[0][0] {
				if l.base+y < h {
					l.cols[x+size][z+size][y] = world.Grass
				}
			}
		}
	}
	g.Stamp(stage, func(x, z, y0, y1 int, b world.BlockID) {
		if x < -size || x >= size || z < -size || z >= size || !inside(x, z) {
			return
		}
		if y1 > l.base+tall {
			t.Fatalf("stage %d: %d, %d reaches up to %d", stage, x, z, y1-g.Level())
		}
		for y := max(y0, l.base); y < y1; y++ {
			l.cols[x+size][z+size][y-l.base] = b
		}
	})
	return g, l
}

type step struct{ x, y, z int }

// free reports whether a player's body fits with its feet at s.
func (l *yardLand) free(s step) bool {
	for y := range body {
		if l.at(s.x, s.y+y, s.z).Solid() {
			return false
		}
	}
	return true
}

func (l *yardLand) stands(s step) bool { return l.free(s) && l.at(s.x, s.y-1, s.z).Solid() }

// next lists where a player walks to from s: up one block at most, or down as
// far as it falls.
func (l *yardLand) next(s step, visit func(step)) {
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		n := step{s.x + d[0], s.y, s.z + d[1]}
		if n.x < -size || n.x >= size || n.z < -size || n.z >= size {
			continue
		}
		if up := (step{n.x, s.y + 1, n.z}); l.stands(up) && !l.at(s.x, s.y+body, s.z).Solid() {
			visit(up)
			continue
		}
		if up := (step{n.x, s.y + 2, n.z}); l.jump && l.stands(up) && l.free(step{s.x, s.y + 2, s.z}) {
			visit(up)
		}
		if !l.free(n) {
			continue
		}
		for !l.at(n.x, n.y-1, n.z).Solid() {
			n.y--
		}
		visit(n)
	}
}

// flood gives everywhere a player gets to from a place on foot.
func (l *yardLand) flood(from step) map[step]bool {
	seen := map[step]bool{from: true}
	for at := []step{from}; len(at) > 0; {
		s := at[len(at)-1]
		at = at[:len(at)-1]
		l.next(s, func(n step) {
			if !seen[n] {
				seen[n] = true
				at = append(at, n)
			}
		})
	}
	return seen
}

// home gives the places in seen from which a player walks back to a place.
func (l *yardLand) home(seen map[step]bool, to step) map[step]bool {
	back := map[step][]step{}
	for s := range seen {
		l.next(s, func(n step) { back[n] = append(back[n], s) })
	}
	out := map[step]bool{to: true}
	for at := []step{to}; len(at) > 0; {
		s := at[len(at)-1]
		at = at[:len(at)-1]
		for _, b := range back[s] {
			if !out[b] {
				out[b] = true
				at = append(at, b)
			}
		}
	}
	return out
}

// Everything there is to use, and every way out, is a walk from the landing
// at every stage, without a jump, and nobody walks into a trap.
func TestEverythingIsAWalkFromTheLanding(t *testing.T) {
	t.Parallel()
	for seed := range 40 {
		for stage := range Stages {
			g, l := raise(t, seed, stage)
			start := step{0, g.Level(), Landing}
			if !l.stands(start) {
				t.Fatalf("stage %d: nobody can stand at the landing", stage)
			}
			seen := l.flood(start)
			for i, u := range ways {
				for s := 0; s <= g.half/2+3; s++ { // over the side, onto the land beside it
					x, z := fdiv(s*u[0], 1024), fdiv(s*u[1], 1024)
					ground := g.Level()
					if inside(x, z) {
						ground = g.At(x, z)
					} else {
						ground = int(hills(seed)(x, z))
					}
					if !seen[step{x, ground, z}] {
						t.Fatalf("seed %d, stage %d: way %d is closed %d blocks out", seed, stage, i, s)
					}
				}
			}
			for _, a := range Arches() {
				w := a.Way()
				for x := w.X0; x < w.X1; x++ {
					if s := (step{x, g.Level(), w.Z1 - 3}); !seen[s] {
						t.Errorf("seed %d, stage %d: nobody walks into %s at %v", seed, stage, a.Name, s)
					}
				}
			}
			spots := map[string]Spot{"the board": {Board.At[0], Board.At[1] - 2}, "Pip": Pip, "the trophy hall": {-37, 0}, "the feast hall": {36, 0}, "the plaza": {3, court}}
			for i, p := range append(PlazaPedestals(), HallPedestals()...) {
				spots[fmt.Sprint("pedestal ", i)] = Spot{p.X + 1, p.Z}
			}
			for what, p := range spots {
				if !seen[step{p.X, g.Level(), p.Z}] {
					t.Errorf("seed %d, stage %d: nobody walks to %s", seed, stage, what)
				}
			}
			back := l.home(seen, start)
			for s := range seen {
				if inside(s.x, s.z) && !back[s] {
					t.Fatalf("seed %d, stage %d: nobody walks back from %d, %d, %d over the ground", seed, stage, s.x, s.y-g.Level(), s.z)
				}
			}
		}
	}
}

// Whoever stands somewhere when the Keep is rebuilt either is in a new block,
// and the server moves them, or walks home from there.
func TestARebuildTrapsNobody(t *testing.T) {
	t.Parallel()
	for _, jump := range []bool{false, true} { // who came on foot goes home on foot
		for before := range Stages {
			g, old := raise(t, 3, before)
			start := step{0, g.Level(), Landing}
			old.jump = jump
			seen := old.flood(start)
			for after := before; after < Stages; after++ {
				_, l := raise(t, 3, after)
				if l.jump = jump; !l.stands(start) {
					t.Fatalf("stage %d: the landing is not free", after)
				}
				all := map[step]bool{}
				for s := range seen {
					if !inside(s.x, s.z) || !l.free(s) {
						continue
					}
					for !l.at(s.x, s.y-1, s.z).Solid() {
						s.y--
					}
					if !all[s] {
						for n := range l.flood(s) {
							all[n] = true
						}
					}
				}
				back := l.home(all, start)
				for s := range all {
					if inside(s.x, s.z) && !back[s] {
						t.Fatalf("stage %d to %d, with jumps %v: nobody comes home from %d, %d, %d", before, after, jump, s.x, s.y-g.Level(), s.z)
					}
				}
			}
		}
	}
}

// What players know stays: the board, the arches and the ways are where they
// were, and nothing solid stands on a way or on the hearth's round.
func TestTheWaysAreFreeAtEveryStage(t *testing.T) {
	t.Parallel()
	for stage := range Stages {
		g, l := raise(t, 1, stage)
		for x := -size; x < size; x++ {
			for z := -size; z < size; z++ {
				if !inside(x, z) || !OnWay(x, z) && x*x+z*z > 64 {
					continue
				}
				for y := range 7 {
					if b := l.at(x, g.At(x, z)+y, z); b.Solid() {
						t.Fatalf("stage %d: %v stands on a way at %d, %d, %d", stage, b, x, y, z)
					}
				}
			}
		}
	}
}

// Each stage changes what is seen.
func TestEachStageBuildsSomething(t *testing.T) {
	t.Parallel()
	_, before := raise(t, 1, 0)
	for stage := 1; stage < Stages; stage++ {
		_, l := raise(t, 1, stage)
		n := 0
		for x := range l.cols {
			for z := range l.cols[x] {
				if l.cols[x][z] != before.cols[x][z] {
					n++
				}
			}
		}
		if n < 100 {
			t.Errorf("stage %d changes %d columns", stage, n)
		}
		before = l
	}
}

// The plan is whole numbers from the land's heights on: the same on every
// machine. Run it with GOARCH=amd64 too.
func TestTheLayoutIsTheSameOnEveryMachine(t *testing.T) {
	t.Parallel()
	h := fnv.New64a()
	for seed := range 40 {
		land := func(x, z int) float64 { return float64(200 + roll(fdiv(x, 9), fdiv(z, 9), seed, 20)) }
		g := NewGround(grid, land, land)
		for x := -88; x < 88; x++ {
			for z := -77; z < 77; z++ {
				fmt.Fprint(h, g.At(x, z), " ")
			}
		}
		if seed < Stages {
			g.Stamp(seed, func(x, z, y0, y1 int, b world.BlockID) { fmt.Fprintln(h, x, z, y0, y1, b) })
		}
	}
	t.Logf("%x", h.Sum64())
}

// A path is paved to each arch from the ways, and nothing lies on it, so a
// small child sees where to go at every stage.
func TestAPathLeadsToEachArch(t *testing.T) {
	for stage := range Stages {
		g, l := raise(t, 7, stage)
		y := g.Level()
		for _, a := range Arches() {
			paved, all := 0, 0
			for z := archFace; ; z++ {
				if _, _, _, off := polar(a.At[0], z); off <= 2*wayHalf {
					break
				}
				for x := a.At[0] - 2; x < a.At[0]+2; x++ {
					if all++; l.at(x, y-1, z) != world.Grass {
						paved++
					}
					if !l.free(step{x, y, z}) {
						t.Errorf("stage %d: something stands at %d,%d before the arch %s", stage, x, z, a.Name)
					}
				}
			}
			if all < 12 || paved < all/2 || stage > 0 && paved < all {
				t.Errorf("stage %d: %d of %d columns before the arch %s are paved", stage, paved, all, a.Name)
			}
		}
	}
}
